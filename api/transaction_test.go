package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestCreateTransaction(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tx, err := models.NewExpense(42, "cash", 1, models.MustParseAmount("5"), models.WithPayee("Cafe"))
		require.NoError(t, err)
		time.Sleep(time.Minute) // The send timestamp is independent of creation.
		wantBody, err := json.Marshal(models.Request{
			CurrentClientTimestamp: time.Now().Unix(), ServerTimestamp: 100,
			Transaction: []models.Transaction{tx},
		})
		require.NoError(t, err)
		conflict := tx
		conflict.Changed++
		conflict.Outcome = models.MustParseAmount("7")
		want := models.Response{
			ServerTimestamp: 101,
			Transaction:     []models.Transaction{conflict, {ID: "other"}},
			Deletion:        []models.Deletion{{Object: "transaction", ID: "removed"}},
			Account:         []models.Account{{ID: "cash"}},
		}
		reply, err := json.Marshal(want)
		require.NoError(t, err)
		calls := 0
		httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			calls++
			require.Equal(t, http.MethodPost, req.Method)
			require.Equal(t, "/v8/diff/", req.URL.Path)
			data, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			require.JSONEq(t, string(wantBody), string(data))
			return jsonResponse(string(reply)), nil
		})}
		client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
		require.NoError(t, err)
		got, err := client.CreateTransaction(t.Context(), 100, tx)
		require.NoError(t, err)
		require.Equal(t, want, got)
		require.Equal(t, 1, calls)
	})
}

func TestCreateTransactionBeforeDispatch(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected dispatch")
		return nil, nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)
	tx, err := models.NewExpense(42, "cash", 1, models.MustParseAmount("5"))
	require.NoError(t, err)
	bad := tx
	bad.Outcome = models.MustParseAmount("-1")
	for _, tt := range []struct {
		cursor int64
		tx     models.Transaction
		field  string
	}{
		{0, tx, "serverTimestamp"},
		{-1, tx, "serverTimestamp"},
		{100, models.Transaction{}, "id"},
		{100, bad, "outcome"},
	} {
		got, err := client.CreateTransaction(t.Context(), tt.cursor, tt.tx)
		require.Zero(t, got)
		var sdkErr *api.Error
		require.ErrorAs(t, err, &sdkErr)
		require.Equal(t, api.ErrInvalidRequest, sdkErr.Code)
		require.ErrorContains(t, err, tt.field)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	got, err := client.CreateTransaction(ctx, 100, tx)
	require.ErrorIs(t, err, context.Canceled)
	require.Zero(t, got)
}

func TestCreateTransactionAmbiguousFailure(t *testing.T) {
	tx, err := models.NewExpense(42, "cash", 1, models.MustParseAmount("5"))
	require.NoError(t, err)
	for _, tt := range []struct {
		retry    bool
		attempts int
	}{{false, 1}, {true, 3}} {
		var bodies [][]byte
		httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			data, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			bodies = append(bodies, data)
			return nil, io.ErrUnexpectedEOF // The server might already have applied the write.
		})}
		client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient),
			api.WithRetryPolicy(2, 0), api.WithWriteRetries(tt.retry))
		require.NoError(t, err)
		got, err := client.CreateTransaction(t.Context(), 100, tx)
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.Zero(t, got)
		require.Len(t, bodies, tt.attempts)
		var sent models.Request
		require.NoError(t, json.Unmarshal(bodies[0], &sent))
		require.Equal(t, []models.Transaction{tx}, sent.Transaction)
		for _, data := range bodies[1:] {
			require.Equal(t, bodies[0], data)
		}
	}
}
