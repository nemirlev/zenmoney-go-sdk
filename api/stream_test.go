package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"testing/iotest"
	"testing/synctest"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

type streamBody struct {
	io.Reader
	closes   int
	closeErr error
}

func (b *streamBody) Close() error {
	b.closes++
	return b.closeErr
}

func streamClient(t *testing.T, body *streamBody, opts ...api.Option) *api.Client {
	t.Helper()
	calls := 0
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		calls++
		require.Equal(t, 1, calls, "a partially consumed response must never be replayed")
		require.Equal(t, "/v8/diff/", req.URL.Path)
		resp := &http.Response{StatusCode: http.StatusOK, Body: body, Header: make(http.Header)}
		resp.Header.Set("X-Request-ID", "stream-123")
		return resp, nil
	})}
	client, err := api.NewClient("test-token", append(opts, api.WithHTTPClient(httpClient))...)
	require.NoError(t, err)
	t.Cleanup(func() { require.Equal(t, 1, body.closes) })
	return client
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

func TestSyncTransactionsDeliversBeforeReadingTail(t *testing.T) {
	var rows []models.Transaction
	head := `{"account":[{"id":"a"}],"transaction":[{"id":"one","tag":["x"],"comment":"first"},`
	tail := strings.NewReader(`{"id":"two","tag":["y"]}],"future":{"nested":[{}]},"deletion":[{"object":"transaction","id":"old"}],"serverTimestamp":123}`)
	body := &streamBody{Reader: io.MultiReader(strings.NewReader(head), readFunc(func(p []byte) (int, error) {
		require.NotEmpty(t, rows, "read the rest of the response before delivering the first row")
		return tail.Read(p)
	}))}
	client := streamClient(t, body)
	resp, err := client.SyncTransactions(t.Context(), models.Request{}, func(ctx context.Context, tx models.Transaction) error {
		_, hasDeadline := ctx.Deadline()
		require.True(t, hasDeadline)
		rows = append(rows, tx)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, []models.Transaction{
		{ID: "one", Tag: models.Value([]string{"x"}), Comment: models.Value("first")},
		{ID: "two", Tag: models.Value([]string{"y"})},
	}, rows)
	require.Equal(t, models.Response{
		ServerTimestamp: 123,
		Account:         []models.Account{{ID: "a"}},
		Deletion:        []models.Deletion{{Object: "transaction", ID: "old"}},
	}, resp)
}

func TestSyncTransactionsMatchesFixture(t *testing.T) {
	data, err := os.ReadFile("../example.json")
	require.NoError(t, err)
	var want models.Response
	require.NoError(t, json.Unmarshal(data, &want))
	body := &streamBody{Reader: iotest.OneByteReader(strings.NewReader(string(data)))}
	client := streamClient(t, body, api.WithMaxResponseSize(int64(len(data))))
	var rows []models.Transaction
	got, err := client.SyncTransactions(t.Context(), models.Request{}, func(_ context.Context, tx models.Transaction) error {
		rows = append(rows, tx)
		return nil
	})
	require.NoError(t, err)
	require.Nil(t, got.Transaction)
	got.Transaction = rows
	require.Equal(t, want, got)
}

func TestSyncTransactionsValidation(t *testing.T) {
	for _, tt := range []struct {
		name, data string
		rows       int
		ok         bool
	}{
		{"empty array", `{"transaction":[],"serverTimestamp":1}`, 0, true},
		{"no array", `{"serverTimestamp":1}  `, 0, true},
		{"early timestamp", `{"serverTimestamp":1,"transaction":[{}]}`, 1, true},
		{"truncated array", `{"serverTimestamp":1,"transaction":[{},{"id":`, 1, false},
		{"truncated object", `{"serverTimestamp":1,"transaction":[{}]`, 1, false},
		{"wrong row type", `{"serverTimestamp":1,"transaction":[{},"private-value"]}`, 1, false},
		{"null row", `{"serverTimestamp":1,"transaction":[null]}`, 0, false},
		{"wrong array type", `{"serverTimestamp":1,"transaction":{}}`, 0, false},
		{"bad entity", `{"serverTimestamp":1,"transaction":[{}],"account":false}`, 1, false},
		{"missing cursor", `{"transaction":[{}]}`, 1, false},
		{"null cursor", `{"transaction":[{}],"serverTimestamp":null}`, 1, false},
		{"negative cursor", `{"serverTimestamp":-1}`, 0, false},
		{"zero cursor", `{"serverTimestamp":0}`, 0, false},
		{"wrong cursor type", `{"serverTimestamp":"private-value"}`, 0, false},
		{"trailing data", `{"serverTimestamp":1,"transaction":[{}]} {}`, 1, false},
		{"trailing garbage", `{"serverTimestamp":1} !`, 0, false},
		{"not an object", `[]`, 0, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := streamClient(t, &streamBody{Reader: strings.NewReader(tt.data)})
			rows := 0
			got, err := client.SyncTransactions(t.Context(), models.Request{}, func(context.Context, models.Transaction) error {
				rows++
				return nil
			})
			require.Equal(t, tt.rows, rows)
			if tt.ok {
				require.NoError(t, err)
				require.Equal(t, models.Response{ServerTimestamp: 1}, got)
				return
			}
			require.Equal(t, models.Response{}, got)
			var apiErr *api.Error
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, api.ErrInvalidResponse, apiErr.Code)
			require.Equal(t, http.StatusOK, apiErr.StatusCode)
			require.Equal(t, "stream-123", apiErr.RequestID)
			require.NotContains(t, err.Error(), "private-value")
		})
	}
}

func TestSyncTransactionsStopsEarly(t *testing.T) {
	const prefix = `{"serverTimestamp":1,"transaction":[{},`
	for _, stop := range []error{errors.New("consumer failed"), context.Canceled} {
		t.Run(stop.Error(), func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			body := &streamBody{Reader: io.MultiReader(strings.NewReader(prefix), iotest.ErrReader(errors.New("unexpected read")))}
			client := streamClient(t, body)
			got, err := client.SyncTransactions(ctx, models.Request{}, func(context.Context, models.Transaction) error {
				if stop == context.Canceled {
					cancel()
					return nil
				}
				return stop
			})
			require.ErrorIs(t, err, stop)
			require.Equal(t, models.Response{}, got)
		})
	}
}

func TestSyncTransactionsDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		body := &streamBody{Reader: strings.NewReader(`{"serverTimestamp":1,"transaction":[{},{}]}`)}
		client := streamClient(t, body, api.WithTimeout(time.Second))
		rows := 0
		got, err := client.SyncTransactions(t.Context(), models.Request{}, func(ctx context.Context, _ models.Transaction) error {
			rows++
			<-ctx.Done()
			return nil
		})
		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.Equal(t, 1, rows)
		require.Equal(t, models.Response{}, got)
	})
}

func TestSyncTransactionsBodyFailures(t *testing.T) {
	const data = `{"serverTimestamp":1,"transaction":[{}]}`
	failure := errors.New("I/O failure")
	for _, tt := range []struct {
		name string
		body *streamBody
		code api.ErrorCode
	}{
		{"over limit in whitespace", &streamBody{Reader: strings.NewReader(data + " ")}, api.ErrResponseTooLarge},
		{"read failure after object", &streamBody{Reader: io.MultiReader(strings.NewReader(data), iotest.ErrReader(failure))}, api.ErrNetworkError},
		{"close failure", &streamBody{Reader: strings.NewReader(data), closeErr: failure}, api.ErrNetworkError},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := streamClient(t, tt.body, api.WithMaxResponseSize(int64(len(data))))
			got, err := client.SyncTransactions(t.Context(), models.Request{}, func(context.Context, models.Transaction) error {
				return nil
			})
			require.Equal(t, models.Response{}, got)
			var apiErr *api.Error
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, tt.code, apiErr.Code)
			if tt.code == api.ErrNetworkError {
				require.ErrorIs(t, err, failure)
			}
		})
	}
}

func TestSyncTransactionsRequestAndHTTPError(t *testing.T) {
	want := models.Request{ServerTimestamp: 10, CurrentClientTimestamp: 100, ForceFetch: []models.EntityType{models.EntityTypeAccount}}
	body := &streamBody{Reader: strings.NewReader("slow down")}
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var got models.Request
		require.NoError(t, json.NewDecoder(req.Body).Decode(&got))
		require.Equal(t, want, got)
		return &http.Response{StatusCode: http.StatusTooManyRequests, Body: body}, nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	_, err = client.SyncTransactions(t.Context(), want, nil)
	var apiErr *api.Error
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, api.ErrInvalidRequest, apiErr.Code)
	require.Zero(t, body.closes)

	got, err := client.SyncTransactions(t.Context(), want, func(context.Context, models.Transaction) error {
		t.Fatal("unexpected transaction")
		return nil
	})
	require.ErrorAs(t, err, &apiErr)
	require.Equal(t, api.ErrRateLimit, apiErr.Code)
	require.Equal(t, models.Response{}, got)
	require.Equal(t, 1, body.closes)
}

func TestSyncTransactionsClosesOnConsumerPanic(t *testing.T) {
	body := &streamBody{Reader: strings.NewReader(`{"transaction":[{}],"serverTimestamp":1}`)}
	client := streamClient(t, body)
	require.PanicsWithValue(t, "consumer panic", func() {
		_, _ = client.SyncTransactions(t.Context(), models.Request{}, func(context.Context, models.Transaction) error {
			panic("consumer panic")
		})
	})
}
