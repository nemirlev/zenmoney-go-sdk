// Package client provides internal implementation of ZenMoney API client
package client

import (
	"bytes"
	"context"
	"encoding/json"
	stdErrors "errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v3/errors"
	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
)

const maxHTTPErrorBodySnippet int64 = 8 << 10

// RetryPolicy controls SDK retries after transport failures.
type RetryPolicy struct {
	Attempts    int
	WaitTime    time.Duration
	MaxWaitTime time.Duration
	Exponential bool
	RetryWrites bool
}

// delay calculates the wait before a zero-based retry, without shared state.
func (p RetryPolicy) delay(retry int, draw func(time.Duration) time.Duration) time.Duration {
	ceiling := p.WaitTime
	if !p.Exponential {
		return ceiling
	}
	for ; retry > 0; retry-- {
		if ceiling > p.MaxWaitTime/2 {
			ceiling = p.MaxWaitTime
			break
		}
		ceiling *= 2
	}
	// Subtracting from the ceiling also works at the largest Duration.
	return ceiling - draw(ceiling/2+1)
}

// Client represents internal implementation of ZenMoney API client
type Client struct {
	baseURL         *url.URL
	token           string
	httpClient      *http.Client
	timeout         time.Duration
	retryPolicy     RetryPolicy
	maxResponseSize int64
	logger          *slog.Logger
}

// NewClient creates a new instance of the internal API client
func NewClient(token string, baseURL string, httpClient *http.Client, timeout time.Duration, retryPolicy RetryPolicy, maxResponseSize int64, logger *slog.Logger) (*Client, error) {
	if token == "" {
		return nil, errors.New(errors.ErrInvalidToken, "token is not provided", nil)
	}
	if httpClient == nil {
		return nil, errors.New(errors.ErrInvalidRequest, "HTTP client is nil", nil)
	}
	if timeout < 0 {
		return nil, errors.New(errors.ErrInvalidRequest, "timeout must not be negative", nil)
	}
	if retryPolicy.Attempts < 0 || retryPolicy.Attempts == math.MaxInt {
		return nil, errors.New(errors.ErrInvalidRequest, "retry attempts must be non-negative and less than math.MaxInt", nil)
	}
	if retryPolicy.WaitTime < 0 {
		return nil, errors.New(errors.ErrInvalidRequest, "retry wait time must not be negative", nil)
	}
	if retryPolicy.Exponential && (retryPolicy.WaitTime == 0 || retryPolicy.MaxWaitTime < retryPolicy.WaitTime) {
		return nil, errors.New(errors.ErrInvalidRequest, "backoff requires a positive base delay and a cap at least as large", nil)
	}
	if maxResponseSize <= 0 || maxResponseSize == math.MaxInt64 {
		return nil, errors.New(errors.ErrInvalidRequest, "maximum response size must be positive and less than math.MaxInt64", nil)
	}
	parsedBaseURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, errors.New(errors.ErrInvalidRequest, "base URL is invalid", err)
	}
	if parsedBaseURL.Scheme != "http" && parsedBaseURL.Scheme != "https" {
		return nil, errors.New(errors.ErrInvalidRequest, "base URL must use HTTP or HTTPS", nil)
	}
	if parsedBaseURL.Host == "" {
		return nil, errors.New(errors.ErrInvalidRequest, "base URL must be absolute and include a host", nil)
	}
	if parsedBaseURL.RawQuery != "" || parsedBaseURL.Fragment != "" {
		return nil, errors.New(errors.ErrInvalidRequest, "base URL must not include a query or fragment", nil)
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	return &Client{
		baseURL:         parsedBaseURL,
		token:           token,
		httpClient:      httpClient,
		timeout:         timeout,
		retryPolicy:     retryPolicy,
		maxResponseSize: maxResponseSize,
		logger:          logger,
	}, nil
}

// sendRequest posts JSON and optionally validates the decoded result.
// Validation messages must be safe to display without exposing response data.
func (c *Client) sendRequest(ctx context.Context, endpoint string, body, result any, validate func() error) error {
	return c.doRequest(ctx, endpoint, body, func(_ context.Context, resp *http.Response, reader io.Reader) error {
		resBody, err := io.ReadAll(reader)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(resBody, result); err != nil {
			return invalidResponse(resp, "failed to decode response", err)
		}
		if validate != nil {
			if err := validate(); err != nil {
				return invalidResponse(resp, err.Error(), nil)
			}
		}
		return nil
	})
}

type responseDecoder func(context.Context, *http.Response, io.Reader) error

func (c *Client) doRequest(ctx context.Context, endpoint string, body any, decode responseDecoder) error {
	const method = http.MethodPost
	if ctx == nil {
		return errors.New(errors.ErrInvalidRequest, "context is nil", nil)
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return errors.New(errors.ErrInvalidRequest, "failed to marshal request body", err)
	}

	requestCtx := ctx
	cancel := func() {}
	if c.timeout > 0 {
		requestCtx, cancel = context.WithTimeout(ctx, c.timeout)
	}
	defer cancel()

	retries := c.retryPolicy.Attempts
	if diff, ok := body.(models.Request); ok && !c.retryPolicy.RetryWrites && hasWrites(diff) {
		retries = 0
	}
	maxAttempts := retries + 1
	for attempt := 0; attempt <= retries; attempt++ {
		if err := requestCtx.Err(); err != nil {
			return errors.New(errors.ErrNetworkError, "request context ended", err)
		}
		attemptNumber := attempt + 1
		requestURL := c.baseURL.JoinPath(endpoint)
		req, err := http.NewRequestWithContext(
			requestCtx,
			method,
			requestURL.String(),
			bytes.NewReader(jsonBody),
		)
		if err != nil {
			return errors.New(errors.ErrInvalidRequest, "failed to create request", err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+c.token)

		startedAt := time.Now()
		c.logger.LogAttrs(
			requestCtx,
			slog.LevelDebug,
			"ZenMoney HTTP request started",
			slog.String("method", method),
			slog.String("endpoint", endpoint),
			slog.Int("attempt", attemptNumber),
			slog.Int("max_attempts", maxAttempts),
		)

		resp, requestErr := c.httpClient.Do(req)
		if requestErr == nil {
			responseErr := readResponse(requestCtx, resp, c.maxResponseSize, decode)
			attrs := []slog.Attr{
				slog.String("method", method),
				slog.String("endpoint", endpoint),
				slog.Int("attempt", attemptNumber),
				slog.Int("max_attempts", maxAttempts),
				slog.Duration("duration", time.Since(startedAt)),
				slog.Int("status_code", responseStatusCode(resp)),
				slog.String("request_id", responseRequestID(responseHeader(resp))),
				slog.String("outcome", "success"),
			}
			if responseErr != nil {
				attrs[len(attrs)-1] = slog.String("outcome", "error")
				var sdkErr *errors.Error
				if stdErrors.As(responseErr, &sdkErr) {
					attrs = append(attrs, slog.String("error_code", string(sdkErr.Code)))
				}
			}
			c.logger.LogAttrs(requestCtx, slog.LevelDebug, "ZenMoney HTTP request completed", attrs...)

			return responseErr
		}
		closeResponse(resp)

		if requestCtx.Err() != nil {
			c.logTransportFailure(requestCtx, method, endpoint, attemptNumber, maxAttempts, startedAt, "context_ended")
			return errors.New(errors.ErrNetworkError, "request context ended", requestCtx.Err())
		}
		if attempt == retries {
			c.logTransportFailure(requestCtx, method, endpoint, attemptNumber, maxAttempts, startedAt, "error")
			message := "failed to send request"
			if attempt > 0 {
				message += " after retries"
			}
			return errors.New(errors.ErrNetworkError, message, requestErr)
		}

		wait := c.retryPolicy.delay(attempt, rand.N[time.Duration])
		c.logger.LogAttrs(
			requestCtx,
			slog.LevelWarn,
			"ZenMoney HTTP request retry scheduled",
			slog.String("method", method),
			slog.String("endpoint", endpoint),
			slog.Int("attempt", attemptNumber),
			slog.Int("max_attempts", maxAttempts),
			slog.Duration("retry_wait", wait),
		)

		if err := waitForRetry(requestCtx, wait); err != nil {
			return errors.New(errors.ErrNetworkError, "retry interrupted", err)
		}
	}

	panic("unreachable")
}

func (c *Client) logTransportFailure(ctx context.Context, method string, endpoint string, attempt int, maxAttempts int, startedAt time.Time, outcome string) {
	c.logger.LogAttrs(
		ctx,
		slog.LevelDebug,
		"ZenMoney HTTP request completed",
		slog.String("method", method),
		slog.String("endpoint", endpoint),
		slog.Int("attempt", attempt),
		slog.Int("max_attempts", maxAttempts),
		slog.Duration("duration", time.Since(startedAt)),
		slog.String("outcome", outcome),
		slog.String("error_code", string(errors.ErrNetworkError)),
	)
}

func responseStatusCode(resp *http.Response) int {
	if resp == nil {
		return 0
	}

	return resp.StatusCode
}

func responseHeader(resp *http.Response) http.Header {
	if resp == nil {
		return nil
	}

	return resp.Header
}

func waitForRetry(ctx context.Context, waitTime time.Duration) error {
	if waitTime == 0 {
		return ctx.Err()
	}

	timer := time.NewTimer(waitTime)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func readResponse(ctx context.Context, resp *http.Response, maxResponseSize int64, decode responseDecoder) (err error) {
	if resp == nil {
		return errors.New(errors.ErrNetworkError, "got nil response", nil)
	}
	if resp.Body == nil {
		return errors.New(errors.ErrNetworkError, "got response with nil body", nil)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return readHTTPError(resp)
	}

	defer func() {
		closeErr := resp.Body.Close()
		if err != nil {
			return
		}
		if closeErr != nil {
			err = errors.New(errors.ErrNetworkError, "failed to close response body", closeErr)
		} else if ctx.Err() != nil {
			err = errors.New(errors.ErrNetworkError, "request context ended", ctx.Err())
		}
	}()

	body := &responseReader{ctx: ctx, reader: io.LimitedReader{R: resp.Body, N: maxResponseSize + 1}}
	err = decode(ctx, resp, body)
	if body.err != nil {
		return body.err
	}
	return err
}

// Keep read failures distinct from JSON errors even if a decoder reads ahead
// or consumes the final bytes returned alongside an error.
type responseReader struct {
	ctx    context.Context
	reader io.LimitedReader
	err    error
}

func (r *responseReader) Read(p []byte) (int, error) {
	if r.err != nil {
		return 0, r.err
	}
	if err := r.ctx.Err(); err != nil {
		r.err = errors.New(errors.ErrNetworkError, "request context ended", err)
		return 0, r.err
	}
	n, err := r.reader.Read(p)
	switch {
	case err != nil && err != io.EOF:
		r.err = errors.New(errors.ErrNetworkError, "failed to read response body", err)
	case r.reader.N == 0:
		r.err = errors.New(errors.ErrResponseTooLarge, "response body exceeds configured limit", nil)
	default:
		return n, err
	}
	return 0, r.err
}

func invalidResponse(resp *http.Response, message string, cause error) error {
	return &errors.Error{
		Code:       errors.ErrInvalidResponse,
		Message:    message,
		Err:        cause,
		StatusCode: resp.StatusCode,
		RequestID:  responseRequestID(resp.Header),
	}
}

func readHTTPError(resp *http.Response) error {
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxHTTPErrorBodySnippet+1))
	truncated := int64(len(body)) > maxHTTPErrorBodySnippet
	if truncated {
		body = body[:maxHTTPErrorBodySnippet]
	}
	closeErr := resp.Body.Close()

	cause := readErr
	if cause == nil {
		cause = closeErr
	}

	var retryAfter *time.Duration
	if resp.StatusCode == http.StatusTooManyRequests {
		if values := resp.Header.Values("Retry-After"); len(values) == 1 {
			retryAfter = parseRetryAfter(values[0], time.Now())
		}
	}
	return &errors.Error{
		Code:          errorCodeForStatus(resp.StatusCode),
		Message:       fmt.Sprintf("server returned error status: %d", resp.StatusCode),
		Err:           cause,
		StatusCode:    resp.StatusCode,
		BodySnippet:   strings.ToValidUTF8(string(body), "\uFFFD"),
		BodyTruncated: truncated,
		RequestID:     responseRequestID(resp.Header),
		RetryAfter:    retryAfter,
	}
}

func parseRetryAfter(value string, now time.Time) *time.Duration {
	value = strings.Trim(value, " \t")
	if seconds, err := strconv.ParseUint(value, 10, 64); err == nil {
		if seconds > math.MaxInt64/uint64(time.Second) {
			return nil
		}
		return new(time.Duration(seconds) * time.Second)
	}
	date, err := http.ParseTime(value)
	if err != nil || date.After(now.Add(math.MaxInt64)) {
		return nil
	}
	return new(max(date.Sub(now), 0))
}

func responseRequestID(header http.Header) string {
	for _, name := range []string{"X-Request-ID", "Request-ID"} {
		if value := header.Get(name); value != "" {
			return value
		}
	}

	return ""
}

func closeResponse(resp *http.Response) {
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
}

func errorCodeForStatus(statusCode int) errors.ErrorCode {
	switch statusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return errors.ErrInvalidToken
	case http.StatusTooManyRequests:
		return errors.ErrRateLimit
	default:
		if statusCode >= http.StatusInternalServerError {
			return errors.ErrServerError
		}
		return errors.ErrInvalidRequest
	}
}

// Timestamps and forceFetch alone only request data.
func hasWrites(r models.Request) bool {
	return len(r.Instrument) > 0 || len(r.Country) > 0 || len(r.Company) > 0 ||
		len(r.User) > 0 || len(r.Account) > 0 || len(r.Tag) > 0 ||
		len(r.Merchant) > 0 || len(r.Budget) > 0 || len(r.Reminder) > 0 ||
		len(r.ReminderMarker) > 0 || len(r.Transaction) > 0 || len(r.Deletion) > 0
}

// Sync sends a synchronization request to ZenMoney API with the provided parameters
func (c *Client) Sync(ctx context.Context, body models.Request) (models.Response, error) {
	// Shadow the public int64 during decoding to distinguish missing or null
	// timestamps from an explicit zero without decoding the diff twice.
	var result struct {
		models.Response
		ServerTimestamp *int64 `json:"serverTimestamp"`
	}
	validate := func() error {
		return validateTimestamp(result.ServerTimestamp)
	}
	if err := c.sendRequest(ctx, "diff/", body, &result, validate); err != nil {
		return models.Response{}, err
	}

	result.Response.ServerTimestamp = *result.ServerTimestamp
	return result.Response, nil
}

func validateTimestamp(timestamp *int64) error {
	if timestamp == nil {
		return stdErrors.New("missing or null serverTimestamp")
	}
	if *timestamp <= 0 {
		return stdErrors.New("serverTimestamp must be positive")
	}
	return nil
}

// FullSync performs a full synchronization with ZenMoney API, retrieving all available data
func (c *Client) FullSync(ctx context.Context) (models.Response, error) {
	body := models.Request{
		CurrentClientTimestamp: time.Now().Unix(),
		ServerTimestamp:        0,
	}

	return c.Sync(ctx, body)
}

// SyncSince performs a synchronization with ZenMoney API from the specified timestamp
func (c *Client) SyncSince(ctx context.Context, lastSync time.Time) (models.Response, error) {
	body := models.Request{
		CurrentClientTimestamp: time.Now().Unix(),
		ServerTimestamp:        lastSync.Unix(),
	}

	return c.Sync(ctx, body)
}

// ForceSyncEntitiesSince requests all specified entities and regular changes
// since the server timestamp returned by the previous synchronization.
func (c *Client) ForceSyncEntitiesSince(ctx context.Context, lastSync time.Time, entityTypes ...models.EntityType) (models.Response, error) {
	body := models.Request{
		CurrentClientTimestamp: time.Now().Unix(),
		ServerTimestamp:        lastSync.Unix(),
		ForceFetch:             entityTypes,
	}

	return c.Sync(ctx, body)
}

// Suggest sends a full transaction to the suggest endpoint.
func (c *Client) Suggest(ctx context.Context, transaction models.Transaction) (models.Transaction, error) {
	return c.suggest(ctx, transaction)
}

// SuggestPartial sends only the supplied transaction fields.
func (c *Client) SuggestPartial(ctx context.Context, request models.SuggestRequest) (models.Transaction, error) {
	return c.suggest(ctx, request)
}

func (c *Client) suggest(ctx context.Context, transaction any) (models.Transaction, error) {
	var result models.Transaction
	if err := c.sendRequest(ctx, "suggest/", transaction, &result, nil); err != nil {
		return models.Transaction{}, err
	}

	return result, nil
}

// SuggestBatch sends a batch suggestion request to the ZenMoney API for multiple transactions.
func (c *Client) SuggestBatch(ctx context.Context, transactions []models.Transaction) ([]models.Transaction, error) {
	return c.suggestBatch(ctx, transactions, len(transactions))
}

// SuggestPartialBatch sends partial transactions to the same batch endpoint.
func (c *Client) SuggestPartialBatch(ctx context.Context, requests []models.SuggestRequest) ([]models.Transaction, error) {
	return c.suggestBatch(ctx, requests, len(requests))
}

func (c *Client) suggestBatch(ctx context.Context, body any, count int) ([]models.Transaction, error) {
	var result []models.Transaction
	validate := func() error {
		if len(result) != count {
			return fmt.Errorf("expected %d suggestions, got %d", count, len(result))
		}
		return nil
	}
	if err := c.sendRequest(ctx, "suggest/", body, &result, validate); err != nil {
		return nil, err
	}

	return result, nil
}
