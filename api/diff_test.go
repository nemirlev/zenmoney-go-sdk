package api_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestForceSyncEntitiesSincePreservesCursor(t *testing.T) {
	lastSync := time.Date(2024, 6, 15, 12, 30, 0, 0, time.UTC)
	httpClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			var body models.Request
			require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
			require.Equal(t, lastSync.Unix(), body.ServerTimestamp)
			require.Equal(t, []models.EntityType{
				models.EntityTypeTransaction,
				models.EntityTypeAccount,
			}, body.ForceFetch)

			return &http.Response{
				StatusCode: http.StatusOK,
				Body: io.NopCloser(strings.NewReader(
					`{"serverTimestamp":1718454660}`,
				)),
				Header: make(http.Header),
			}, nil
		}),
	}
	client, err := api.NewClient(
		"test-token",
		api.WithHTTPClient(httpClient),
		api.WithRetryPolicy(0, 0),
	)
	require.NoError(t, err)

	response, err := client.ForceSyncEntitiesSince(
		context.Background(),
		lastSync,
		models.EntityTypeTransaction,
		models.EntityTypeAccount,
	)

	require.NoError(t, err)
	require.Equal(t, int64(1718454660), response.ServerTimestamp)
}

func TestSyncSendsProvidedRequest(t *testing.T) {
	want := models.Request{
		CurrentClientTimestamp: 1_718_455_000,
		ServerTimestamp:        1_718_450_000,
		ForceFetch:             []models.EntityType{models.EntityTypeAccount},
	}
	httpClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			require.Equal(t, http.MethodPost, req.Method)
			require.Equal(t, "/v8/diff/", req.URL.Path)

			var got models.Request
			require.NoError(t, json.NewDecoder(req.Body).Decode(&got))
			require.Equal(t, want, got)

			return jsonResponse(`{"serverTimestamp":1718456000}`), nil
		}),
	}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	response, err := client.Sync(context.Background(), want)

	require.NoError(t, err)
	require.Equal(t, int64(1_718_456_000), response.ServerTimestamp)
}

func TestSyncSinceUsesPreviousTimestamp(t *testing.T) {
	previous := models.Response{ServerTimestamp: 4_294_967_296}
	httpClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			var got models.Request
			require.NoError(t, json.NewDecoder(req.Body).Decode(&got))
			require.Equal(t, previous.ServerTimestamp, got.ServerTimestamp)
			require.Greater(t, got.CurrentClientTimestamp, int64(0))

			return jsonResponse(`{"serverTimestamp":4294967297}`), nil
		}),
	}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	response, err := client.SyncSince(context.Background(), previous.Cursor())

	require.NoError(t, err)
	require.Equal(t, int64(4_294_967_297), response.ServerTimestamp)
}

func TestForceSyncEntitiesCompatibilityWrapper(t *testing.T) {
	var requestBody models.Request
	httpClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			require.NoError(t, json.NewDecoder(req.Body).Decode(&requestBody))

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"serverTimestamp":1718454660}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}
	client, err := api.NewClient(
		"test-token",
		api.WithHTTPClient(httpClient),
		api.WithRetryPolicy(0, 0),
	)
	require.NoError(t, err)
	startedAt := time.Now()

	_, err = client.ForceSyncEntities( //nolint:staticcheck // Verify the v2 compatibility wrapper.
		context.Background(),
		models.EntityTypeTransaction,
	)

	require.NoError(t, err)
	require.Equal(t, []models.EntityType{models.EntityTypeTransaction}, requestBody.ForceFetch)
	require.WithinDuration(
		t,
		startedAt,
		time.Unix(requestBody.ServerTimestamp, 0),
		time.Second,
	)
}

func jsonResponse(body string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestSyncResponseTimestamp(t *testing.T) {
	tests := []struct {
		name, body string
		want       models.Response
		wantError  string
	}{
		{name: "null response", body: `null`, wantError: "missing or null"},
		{name: "empty object", body: `{}`, wantError: "missing or null"},
		{name: "missing with changes", body: `{"transaction":[{"id":"test"}]}`, wantError: "missing or null"},
		{name: "null with changes", body: `{"serverTimestamp":null,"transaction":[{"id":"test"}]}`, wantError: "missing or null"},
		{name: "explicit zero", body: `{"serverTimestamp":0,"transaction":[{"id":"test"}]}`, wantError: "positive"},
		{name: "negative", body: `{"serverTimestamp":-1}`, wantError: "positive"},
		{name: "unchanged", body: `{"serverTimestamp":100}`, want: models.Response{ServerTimestamp: 100}},
		{name: "timestamp only", body: `{"serverTimestamp":101}`, want: models.Response{ServerTimestamp: 101}},
		{
			name: "with changes",
			body: `{"serverTimestamp":102,"transaction":[{"id":"test"}]}`,
			want: models.Response{ServerTimestamp: 102, Transaction: []models.Transaction{{ID: "test"}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				resp := jsonResponse(tt.body)
				resp.Header.Set("Request-ID", "sync-123")
				return resp, nil
			})}
			client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
			require.NoError(t, err)

			got, err := client.SyncSince(context.Background(), time.Unix(100, 0))
			require.Equal(t, tt.want, got)
			if tt.wantError == "" {
				require.NoError(t, err)
				return
			}
			var apiErr *api.Error
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, api.ErrInvalidResponse, apiErr.Code)
			require.Equal(t, http.StatusOK, apiErr.StatusCode)
			require.Equal(t, "sync-123", apiErr.RequestID)
			require.ErrorContains(t, err, "serverTimestamp")
			require.ErrorContains(t, err, tt.wantError)
		})
	}
}

func TestFullSyncSendsZeroTimestamp(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		var body map[string]int64
		require.NoError(t, json.NewDecoder(req.Body).Decode(&body))
		require.Contains(t, body, "serverTimestamp")
		require.Zero(t, body["serverTimestamp"])
		return jsonResponse(`{"serverTimestamp":100}`), nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	got, err := client.FullSync(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(100), got.ServerTimestamp)
}
