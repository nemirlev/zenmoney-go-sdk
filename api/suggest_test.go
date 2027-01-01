package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

func TestSuggestUsesPublicClient(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			require.Equal(t, http.MethodPost, req.Method)
			require.Equal(t, "/v8/suggest/", req.URL.Path)

			var got models.Transaction
			require.NoError(t, json.NewDecoder(req.Body).Decode(&got))
			require.Equal(t, models.Value("Coffee shop"), got.Payee)

			return jsonResponse(`{"payee":"Coffee shop","tag":["food"]}`), nil
		}),
	}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	suggestion, err := client.Suggest(context.Background(), models.Transaction{Payee: models.Value("Coffee shop")})

	require.NoError(t, err)
	require.Equal(t, models.Value("Coffee shop"), suggestion.Payee)
	require.Equal(t, models.Value([]string{"food"}), suggestion.Tag)
}

func TestSuggestBatchPreservesOrder(t *testing.T) {
	httpClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			var got []models.Transaction
			require.NoError(t, json.NewDecoder(req.Body).Decode(&got))
			require.Equal(t, []models.Field[string]{models.Value("First"), models.Value("Second")}, []models.Field[string]{got[0].Payee, got[1].Payee})

			return jsonResponse(`[{"payee":"First","tag":["one"]},{"payee":"Second","tag":["two"]}]`), nil
		}),
	}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	suggestions, err := client.SuggestBatch(context.Background(), []models.Transaction{
		{Payee: models.Value("First")},
		{Payee: models.Value("Second")},
	})

	require.NoError(t, err)
	require.Len(t, suggestions, 2)
	require.Equal(t, []models.Field[string]{models.Value("First"), models.Value("Second")}, []models.Field[string]{suggestions[0].Payee, suggestions[1].Payee})
}

func TestSuggestBatchRejectsMismatchedCounts(t *testing.T) {
	input := []models.Transaction{{Payee: models.Value("private-input")}, {Payee: models.Value("second")}}
	tests := []struct {
		name, body string
		count      int
	}{
		{"short", `[{"payee":"private-result"}]`, 1},
		{"long", `[{}, {}, {"payee":"private-result"}]`, 3},
		{"null", `null`, 0},
		{"empty", `[]`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				resp := jsonResponse(tt.body)
				resp.Header.Set("X-Request-ID", "batch-123")
				return resp, nil
			})}
			client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient), api.WithLogger(logger))
			require.NoError(t, err)

			got, err := client.SuggestBatch(context.Background(), input)
			require.Nil(t, got)
			var apiErr *api.Error
			require.ErrorAs(t, err, &apiErr)
			require.Equal(t, api.ErrInvalidResponse, apiErr.Code)
			require.Equal(t, http.StatusOK, apiErr.StatusCode)
			require.Equal(t, "batch-123", apiErr.RequestID)
			require.ErrorContains(t, err, fmt.Sprintf("expected 2 suggestions, got %d", tt.count))
			require.Empty(t, apiErr.BodySnippet)
			require.NotContains(t, err.Error(), "private-")
			require.NotContains(t, logs.String(), "private-")
			require.Contains(t, logs.String(), `"error_code":"INVALID_RESPONSE"`)
		})
	}
}

func TestSuggestBatchEmptyInput(t *testing.T) {
	for _, body := range []string{`[]`, `null`} {
		t.Run(body, func(t *testing.T) {
			httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return jsonResponse(body), nil
			})}
			client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
			require.NoError(t, err)

			got, err := client.SuggestBatch(context.Background(), []models.Transaction{})
			require.NoError(t, err)
			require.Empty(t, got)
			require.Equal(t, body == "null", got == nil)
		})
	}
}

func TestSuggestPartialSendsOnlyPayee(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, http.MethodPost, req.Method)
		require.Equal(t, "/v8/suggest/", req.URL.Path)
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		require.Equal(t, `{"payee":"Coffee shop"}`, string(body))
		return jsonResponse(`{"tag":["food"]}`), nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	got, err := client.SuggestPartial(t.Context(), models.SuggestRequest{Payee: new("Coffee shop")})
	require.NoError(t, err)
	require.Equal(t, models.Value([]string{"food"}), got.Tag)
}

func TestSuggestPartialBatchPreservesFieldsAndOrder(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, "/v8/suggest/", req.URL.Path)
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		require.JSONEq(t, `[{"payee":"First"},{"payee":"Second","income":0,"hold":false,"tag":[],"comment":""}]`, string(body))
		return jsonResponse(`[{"tag":["one"]},{"tag":["two"]}]`), nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	got, err := client.SuggestPartialBatch(t.Context(), []models.SuggestRequest{
		{Payee: new("First")},
		{Payee: new("Second"), Income: new(models.Amount), Hold: new(false), Tag: []string{}, Comment: new("")},
	})
	require.NoError(t, err)
	require.Equal(t, []models.Transaction{{Tag: models.Value([]string{"one"})}, {Tag: models.Value([]string{"two"})}}, got)
}

func TestSuggestPartialBatchChecksCount(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return jsonResponse(`[]`), nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	require.NoError(t, err)

	got, err := client.SuggestPartialBatch(t.Context(), []models.SuggestRequest{{Payee: new("First")}})
	require.Nil(t, got)
	var sdkErr *api.Error
	require.ErrorAs(t, err, &sdkErr)
	require.Equal(t, api.ErrInvalidResponse, sdkErr.Code)
}
