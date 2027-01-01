package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v3/api"
	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
	"github.com/stretchr/testify/require"
)

func TestWriteRetriesAfterAmbiguousFailure(t *testing.T) {
	write := models.Request{Deletion: []models.Deletion{{Object: "transaction", ID: "tx-1"}}}
	tests := []struct {
		name     string
		opts     []api.Option
		attempts int
	}{
		{"v3 default", nil, 4},
		{"custom policy", []api.Option{api.WithRetryPolicy(1, 0)}, 2},
		{"disabled", []api.Option{api.WithRetryPolicy(3, 0), api.WithWriteRetries(false)}, 1},
		{"disabled before policy", []api.Option{api.WithWriteRetries(false), api.WithRetryPolicy(3, 0)}, 1},
		{"re-enabled", []api.Option{api.WithWriteRetries(false), api.WithWriteRetries(true), api.WithRetryPolicy(1, 0)}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Exercise the real default retry delays using a virtual clock.
			synctest.Test(t, func(t *testing.T) {
				attempts := 0
				httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					attempts++
					body, err := io.ReadAll(req.Body)
					require.NoError(t, err)
					var sent models.Request
					require.NoError(t, json.Unmarshal(body, &sent))
					require.Equal(t, write, sent)
					return nil, io.ErrUnexpectedEOF
				})}
				var logs bytes.Buffer
				logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
				opts := append(tt.opts, api.WithHTTPClient(httpClient), api.WithLogger(logger))
				client, err := api.NewClient("test-token", opts...)
				require.NoError(t, err)

				got, err := client.Sync(context.Background(), write)
				require.ErrorIs(t, err, io.ErrUnexpectedEOF)
				var apiErr *api.Error
				require.ErrorAs(t, err, &apiErr)
				require.Equal(t, api.ErrNetworkError, apiErr.Code)
				require.Equal(t, models.Response{}, got)
				require.Equal(t, tt.attempts, attempts)
				if attempts == 1 {
					require.Contains(t, logs.String(), `"max_attempts":1`)
					require.NotContains(t, logs.String(), "retry scheduled")
				}
			})
		})
	}
}

func TestWriteRetryScope(t *testing.T) {
	attempts := 0
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts++
		return nil, io.ErrUnexpectedEOF
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient),
		api.WithWriteRetries(false), api.WithRetryPolicy(2, 0))
	require.NoError(t, err)
	ctx := context.Background()

	writes := map[string]models.Request{
		"instrument":     {Instrument: []models.Instrument{{}}},
		"country":        {Country: []models.Country{{}}},
		"company":        {Company: []models.Company{{}}},
		"user":           {User: []models.User{{}}},
		"account":        {Account: []models.Account{{}}},
		"tag":            {Tag: []models.Tag{{}}},
		"merchant":       {Merchant: []models.Merchant{{}}},
		"budget":         {Budget: []models.Budget{{}}},
		"reminder":       {Reminder: []models.Reminder{{}}},
		"reminderMarker": {ReminderMarker: []models.ReminderMarker{{}}},
		"transaction":    {Transaction: []models.Transaction{{}}},
		"deletion":       {Deletion: []models.Deletion{{}}},
		"mixed":          {ForceFetch: []models.EntityType{models.EntityTypeTag}, Transaction: []models.Transaction{{}}},
	}
	for name, write := range writes {
		t.Run(name, func(t *testing.T) {
			attempts = 0
			_, err := client.Sync(ctx, write)
			require.ErrorIs(t, err, io.ErrUnexpectedEOF)
			require.Equal(t, 1, attempts)
		})
	}

	reads := map[string]func() error{
		"full sync": func() error {
			_, err := client.FullSync(ctx)
			return err
		},
		"incremental": func() error {
			_, err := client.SyncSince(ctx, time.Unix(100, 0))
			return err
		},
		"empty changes": func() error {
			_, err := client.Sync(ctx, models.Request{Transaction: []models.Transaction{}, Deletion: []models.Deletion{}})
			return err
		},
		"forceFetch": func() error {
			_, err := client.ForceSyncEntitiesSince(ctx, time.Unix(100, 0), models.EntityTypeTag)
			return err
		},
		"suggest": func() error {
			_, err := client.Suggest(ctx, models.Transaction{})
			return err
		},
		"suggest batch": func() error {
			_, err := client.SuggestBatch(ctx, []models.Transaction{{}})
			return err
		},
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) {
			attempts = 0
			require.ErrorIs(t, read(), io.ErrUnexpectedEOF)
			require.Equal(t, 3, attempts)
		})
	}
}

func TestCancellationStopsWriteRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	attempts := 0
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		attempts++
		_, err := io.Copy(io.Discard, req.Body)
		require.NoError(t, err)
		cancel()
		return nil, io.ErrUnexpectedEOF
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient), api.WithRetryPolicy(3, 0))
	require.NoError(t, err)

	_, err = client.Sync(ctx, models.Request{Transaction: []models.Transaction{{ID: "tx-1"}}})
	require.ErrorIs(t, err, context.Canceled)
	require.Equal(t, 1, attempts)
}

func TestExponentialBackoffOptions(t *testing.T) {
	for _, opt := range []api.Option{
		api.WithExponentialBackoff(-1, 1, 2),
		api.WithExponentialBackoff(math.MaxInt, 1, 2),
		api.WithExponentialBackoff(2, 0, 1),
		api.WithExponentialBackoff(2, -1, 1),
		api.WithExponentialBackoff(2, 1, 0),
		api.WithExponentialBackoff(2, 10, 9),
	} {
		client, err := api.NewClient("test-token", opt)
		require.Nil(t, client)
		var sdkErr *api.Error
		require.ErrorAs(t, err, &sdkErr)
		require.Equal(t, api.ErrInvalidRequest, sdkErr.Code)
	}
}

func TestBackoffRetryScope(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var times []time.Time
		httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			times = append(times, time.Now())
			return nil, io.ErrUnexpectedEOF
		})}
		backoff := api.WithExponentialBackoff(3, time.Second, 3*time.Second)
		client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient),
			api.WithWriteRetries(false), api.WithRetryPolicy(0, 0), backoff)
		require.NoError(t, err)
		_, err = client.FullSync(t.Context())
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.Len(t, times, 4)
		for i, ceiling := range []time.Duration{time.Second, 2 * time.Second, 3 * time.Second} {
			wait := times[i+1].Sub(times[i])
			require.GreaterOrEqual(t, wait, ceiling/2)
			require.LessOrEqual(t, wait, ceiling)
		}

		times = nil
		_, err = client.Sync(t.Context(), models.Request{Deletion: []models.Deletion{{ID: "tx"}}})
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.Len(t, times, 1)

		times = nil
		client, err = api.NewClient("test-token", api.WithHTTPClient(httpClient),
			backoff, api.WithRetryPolicy(1, time.Second))
		require.NoError(t, err)
		_, err = client.FullSync(t.Context())
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.Len(t, times, 2)
		require.Equal(t, time.Second, times[1].Sub(times[0]))
	})
}

func TestBackoffStopsDuringWait(t *testing.T) {
	for _, stop := range []error{context.Canceled, context.DeadlineExceeded} {
		t.Run(stop.Error(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				attempts := 0
				httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
					attempts++
					return nil, io.ErrUnexpectedEOF
				})}
				client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient),
					api.WithTimeout(2*time.Second), api.WithExponentialBackoff(3, time.Minute, time.Hour))
				require.NoError(t, err)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				if stop == context.Canceled {
					time.AfterFunc(time.Second, cancel)
				}
				_, err = client.FullSync(ctx)
				require.ErrorIs(t, err, stop)
				require.Equal(t, 1, attempts)
			})
		})
	}
}

func TestConcurrentBackoff(t *testing.T) {
	var attempts atomic.Int32
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		attempts.Add(1)
		return nil, io.ErrUnexpectedEOF
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient),
		api.WithExponentialBackoff(2, time.Nanosecond, 10*time.Nanosecond))
	require.NoError(t, err)

	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if _, err := client.FullSync(t.Context()); !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Errorf("unexpected sync error: %v", err)
			}
		})
	}
	wg.Wait()
	require.Equal(t, int32(30), attempts.Load())
}
