package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	stdErrors "errors"
	"log/slog"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestNewClientReturnsPublicError(t *testing.T) {
	_, err := api.NewClient("")

	var apiErr *api.Error
	require.True(t, stdErrors.As(err, &apiErr))
	require.Equal(t, api.ErrInvalidToken, apiErr.Code)
}

func TestInvalidResponse(t *testing.T) {
	const privateNumber = "123456789012345678901234567890"
	tests := []struct {
		name, body  string
		syntaxError bool
		call        func(*api.Client) error
	}{
		{
			name: "sync wrong timestamp type",
			body: `{"serverTimestamp":"private-value"}`,
			call: func(c *api.Client) error {
				_, err := c.Sync(context.Background(), models.Request{})
				return err
			},
		},
		{
			name:        "suggest malformed JSON",
			body:        `{"payee":"private-value",`,
			syntaxError: true,
			call: func(c *api.Client) error {
				_, err := c.Suggest(context.Background(), models.Transaction{})
				return err
			},
		},
		{
			name: "batch number out of range",
			body: `[{"payee":"private-value","changed":` + privateNumber + `}]`,
			call: func(c *api.Client) error {
				_, err := c.SuggestBatch(context.Background(), []models.Transaction{{}})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				resp := jsonResponse(tt.body)
				resp.Header.Set("X-Request-ID", "request-123")
				return resp, nil
			})}
			client, err := api.NewClient("secret-token", api.WithHTTPClient(httpClient), api.WithLogger(logger))
			require.NoError(t, err)

			err = tt.call(client)
			var apiErr *api.Error
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, api.ErrInvalidResponse, apiErr.Code)
			require.Equal(t, http.StatusOK, apiErr.StatusCode)
			require.Equal(t, "request-123", apiErr.RequestID)
			require.Empty(t, apiErr.BodySnippet)
			if tt.syntaxError {
				var cause *json.SyntaxError
				require.ErrorAs(t, err, &cause)
			} else {
				var cause *json.UnmarshalTypeError
				require.ErrorAs(t, err, &cause)
			}
			require.Contains(t, logs.String(), `"error_code":"INVALID_RESPONSE"`)
			for _, secret := range []string{"private-value", privateNumber, "secret-token", "Authorization"} {
				require.NotContains(t, err.Error(), secret)
				require.NotContains(t, logs.String(), secret)
			}
		})
	}
}

func TestRequestEncodingFailure(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("invalid request reached the transport")
		return nil, nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	_, err = client.Suggest(context.Background(), models.Transaction{Latitude: models.Value(math.NaN())})
	var apiErr *api.Error
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, api.ErrInvalidRequest, apiErr.Code)
	require.Zero(t, apiErr.StatusCode)
	require.Empty(t, apiErr.RequestID)
	var cause *json.UnsupportedValueError
	require.ErrorAs(t, err, &cause)
}

func TestRateLimitRetryAfter(t *testing.T) {
	for _, tt := range []struct {
		name   string
		values []string
		want   *time.Duration
	}{
		{"missing", nil, nil},
		{"malformed", []string{"later"}, nil},
		{"repeated", []string{"10", "20"}, nil},
		{"immediate", []string{"0"}, new(time.Duration)},
		{"delay", []string{"15"}, new(15 * time.Second)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			attempts := 0
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				attempts++
				resp := jsonResponse("slow down")
				resp.StatusCode = http.StatusTooManyRequests
				resp.Header.Set("X-Request-ID", "limit-123")
				for _, value := range tt.values {
					resp.Header.Add("Retry-After", value)
				}
				return resp, nil
			})}
			client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
			require.NoError(t, err)
			_, err = client.FullSync(t.Context())

			var apiErr *api.Error
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, api.ErrRateLimit, apiErr.Code)
			require.Equal(t, http.StatusTooManyRequests, apiErr.StatusCode)
			require.Equal(t, "limit-123", apiErr.RequestID)
			require.Equal(t, "slow down", apiErr.BodySnippet)
			require.Equal(t, tt.want, apiErr.RetryAfter)
			require.Equal(t, 1, attempts)
		})
	}
}
