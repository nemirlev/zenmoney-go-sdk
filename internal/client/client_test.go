package client

import (
	"context"
	"encoding/json"
	stdErrors "errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/errors"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

const testMaxResponseSize int64 = 64 << 20

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func setupTestServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *Client) {
	server := httptest.NewServer(handler)

	client, err := NewClient(
		"test-token",
		server.URL+"/",
		&http.Client{},
		time.Second,
		RetryPolicy{WaitTime: time.Second},
		testMaxResponseSize,
		nil,
	)
	require.NoError(t, err)

	return server, client
}

func TestNewClient(t *testing.T) {
	t.Run("successfully creates client", func(t *testing.T) {
		client, err := NewClient(
			"test-token",
			"https://api.test.com/",
			&http.Client{},
			time.Second,
			RetryPolicy{Attempts: 3, WaitTime: time.Second},
			testMaxResponseSize,
			nil,
		)
		require.NoError(t, err)
		require.NotNil(t, client)
	})

	t.Run("fails with empty token", func(t *testing.T) {
		client, err := NewClient(
			"",
			"https://api.test.com/",
			&http.Client{},
			time.Second,
			RetryPolicy{Attempts: 3, WaitTime: time.Second},
			testMaxResponseSize,
			nil,
		)
		require.Error(t, err)
		require.Nil(t, client)
		require.Equal(t, errors.ErrInvalidToken, err.(*errors.Error).Code)
	})

	t.Run("joins endpoint with base URL path", func(t *testing.T) {
		httpClient := &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				require.Equal(t, "https", req.URL.Scheme)
				require.Equal(t, "api.test.com", req.URL.Host)
				require.Equal(t, "/custom/v8/diff/", req.URL.Path)
				return &http.Response{
					StatusCode: http.StatusOK,
					Body: io.NopCloser(strings.NewReader(
						`{"serverTimestamp":1642300800}`,
					)),
					Header: make(http.Header),
				}, nil
			}),
		}

		client, err := NewClient(
			"test-token",
			"https://api.test.com/custom/v8",
			httpClient,
			time.Second,
			RetryPolicy{},
			testMaxResponseSize,
			nil,
		)
		require.NoError(t, err)

		_, err = client.FullSync(context.Background())
		require.NoError(t, err)
	})

	t.Run("validates transport settings", func(t *testing.T) {
		tests := []struct {
			name            string
			httpClient      *http.Client
			timeout         time.Duration
			retryAttempts   int
			retryWaitTime   time.Duration
			maxResponseSize int64
		}{
			{
				name:            "nil HTTP client",
				timeout:         time.Second,
				retryAttempts:   1,
				retryWaitTime:   time.Second,
				maxResponseSize: testMaxResponseSize,
			},
			{
				name:            "negative timeout",
				httpClient:      &http.Client{},
				timeout:         -time.Second,
				retryAttempts:   1,
				retryWaitTime:   time.Second,
				maxResponseSize: testMaxResponseSize,
			},
			{
				name:            "negative retry attempts",
				httpClient:      &http.Client{},
				timeout:         time.Second,
				retryAttempts:   -1,
				retryWaitTime:   time.Second,
				maxResponseSize: testMaxResponseSize,
			},
			{
				name:            "negative retry wait",
				httpClient:      &http.Client{},
				timeout:         time.Second,
				retryAttempts:   1,
				retryWaitTime:   -time.Second,
				maxResponseSize: testMaxResponseSize,
			},
			{
				name:            "invalid response size limit",
				httpClient:      &http.Client{},
				timeout:         time.Second,
				retryAttempts:   1,
				retryWaitTime:   time.Second,
				maxResponseSize: 0,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				client, err := NewClient(
					"test-token",
					"https://api.test.com/",
					tt.httpClient,
					tt.timeout,
					RetryPolicy{Attempts: tt.retryAttempts, WaitTime: tt.retryWaitTime},
					tt.maxResponseSize,
					nil,
				)

				require.Nil(t, client)
				require.Error(t, err)
				require.Equal(t, errors.ErrInvalidRequest, err.(*errors.Error).Code)
			})
		}
	})
}

func TestSync(t *testing.T) {
	t.Run("successful sync", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.Equal(t, "/diff/", r.URL.Path)

			require.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
			require.Equal(t, "application/json", r.Header.Get("Content-Type"))

			var reqBody models.Request
			require.NoError(t, json.NewDecoder(r.Body).Decode(&reqBody))
			require.Greater(t, reqBody.CurrentClientTimestamp, int64(0))
			require.Equal(t, int64(1642300700), reqBody.ServerTimestamp)

			response := models.Response{
				ServerTimestamp: 1642300800,
				Instrument: []models.Instrument{
					{
						ID:         1,
						Title:      "US Dollar",
						ShortTitle: "USD",
						Symbol:     "$",
						Rate:       74.5,
						Changed:    1642300700,
					},
				},
			}
			err := json.NewEncoder(w).Encode(response)
			require.NoError(t, err)
		})
		defer server.Close()

		resp, err := client.Sync(context.Background(), models.Request{
			CurrentClientTimestamp: time.Now().Unix(),
			ServerTimestamp:        1642300700,
		})

		require.NoError(t, err)
		require.Equal(t, int64(1642300800), resp.ServerTimestamp)
		require.Len(t, resp.Instrument, 1)
		require.Equal(t, "USD", resp.Instrument[0].ShortTitle)
	})

	t.Run("handles network error", func(t *testing.T) {
		httpClient := &http.Client{
			Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, stdErrors.New("network unavailable")
			}),
		}
		client, err := NewClient(
			"test-token",
			"https://api.test.com/",
			httpClient,
			time.Second,
			RetryPolicy{WaitTime: time.Second},
			testMaxResponseSize,
			nil,
		)
		require.NoError(t, err)

		_, err = client.Sync(context.Background(), models.Request{})
		require.Error(t, err)
		apiErr, ok := err.(*errors.Error)
		require.True(t, ok)
		require.Equal(t, errors.ErrNetworkError, apiErr.Code)
	})

	t.Run("retries with a fresh request body", func(t *testing.T) {
		var requestBodies []string
		httpClient := &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(req.Body)
				require.NoError(t, err)
				requestBodies = append(requestBodies, string(body))

				if len(requestBodies) == 1 {
					return nil, stdErrors.New("temporary network error")
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body: io.NopCloser(strings.NewReader(
						`{"serverTimestamp":1642300800}`,
					)),
					Header: make(http.Header),
				}, nil
			}),
		}
		client, err := NewClient(
			"test-token",
			"https://api.test.com/",
			httpClient,
			time.Second,
			RetryPolicy{Attempts: 1},
			testMaxResponseSize,
			nil,
		)
		require.NoError(t, err)

		resp, err := client.Sync(context.Background(), models.Request{
			CurrentClientTimestamp: 1642300700,
			ServerTimestamp:        1642300600,
		})

		require.NoError(t, err)
		require.Equal(t, int64(1642300800), resp.ServerTimestamp)
		require.Len(t, requestBodies, 2)
		require.NotEmpty(t, requestBodies[0])
		require.Equal(t, requestBodies[0], requestBodies[1])
	})

	t.Run("interrupts retry wait when context is canceled", func(t *testing.T) {
		httpClient := &http.Client{
			Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return nil, stdErrors.New("temporary network error")
			}),
		}
		client, err := NewClient(
			"test-token",
			"https://api.test.com/",
			httpClient,
			5*time.Second,
			RetryPolicy{Attempts: 3, WaitTime: 5 * time.Second},
			testMaxResponseSize,
			nil,
		)
		require.NoError(t, err)

		ctx, cancel := context.WithCancel(context.Background())
		timer := time.AfterFunc(20*time.Millisecond, cancel)
		defer timer.Stop()
		started := time.Now()

		_, err = client.Sync(ctx, models.Request{})

		require.ErrorIs(t, err, context.Canceled)
		require.Less(t, time.Since(started), 500*time.Millisecond)
	})

	t.Run("applies configured timeout to the whole operation", func(t *testing.T) {
		httpClient := &http.Client{
			Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				<-req.Context().Done()
				return nil, req.Context().Err()
			}),
		}
		client, err := NewClient(
			"test-token",
			"https://api.test.com/",
			httpClient,
			20*time.Millisecond,
			RetryPolicy{Attempts: 3, WaitTime: time.Second},
			testMaxResponseSize,
			nil,
		)
		require.NoError(t, err)
		started := time.Now()

		_, err = client.Sync(context.Background(), models.Request{})

		require.ErrorIs(t, err, context.DeadlineExceeded)
		require.Less(t, time.Since(started), 500*time.Millisecond)
	})

	t.Run("classifies HTTP status errors", func(t *testing.T) {
		tests := []struct {
			statusCode int
			errorCode  errors.ErrorCode
		}{
			{statusCode: http.StatusBadRequest, errorCode: errors.ErrInvalidRequest},
			{statusCode: http.StatusUnauthorized, errorCode: errors.ErrInvalidToken},
			{statusCode: http.StatusForbidden, errorCode: errors.ErrInvalidToken},
			{statusCode: http.StatusTooManyRequests, errorCode: errors.ErrRateLimit},
			{statusCode: http.StatusInternalServerError, errorCode: errors.ErrServerError},
		}

		for _, tt := range tests {
			t.Run(http.StatusText(tt.statusCode), func(t *testing.T) {
				httpClient := &http.Client{
					Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
						return &http.Response{
							StatusCode: tt.statusCode,
							Body:       io.NopCloser(strings.NewReader(`{}`)),
							Header:     make(http.Header),
						}, nil
					}),
				}
				client, err := NewClient(
					"test-token",
					"https://api.test.com/",
					httpClient,
					time.Second,
					RetryPolicy{},
					testMaxResponseSize,
					nil,
				)
				require.NoError(t, err)

				_, err = client.Sync(context.Background(), models.Request{})

				var apiErr *errors.Error
				require.ErrorAs(t, err, &apiErr)
				require.Equal(t, tt.errorCode, apiErr.Code)
				require.Equal(t, tt.statusCode, apiErr.StatusCode)
			})
		}
	})

	t.Run("includes bounded HTTP error details", func(t *testing.T) {
		responseBody := strings.Repeat("x", int(maxHTTPErrorBodySnippet)+100)
		httpClient := &http.Client{
			Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: http.StatusBadGateway,
					Body:       io.NopCloser(strings.NewReader(responseBody)),
					Header: http.Header{
						"X-Request-Id": []string{"request-123"},
					},
				}, nil
			}),
		}
		client, err := NewClient(
			"test-token",
			"https://api.test.com/",
			httpClient,
			time.Second,
			RetryPolicy{},
			testMaxResponseSize,
			nil,
		)
		require.NoError(t, err)

		_, err = client.Sync(context.Background(), models.Request{})

		var apiErr *errors.Error
		require.ErrorAs(t, err, &apiErr)
		require.Equal(t, http.StatusBadGateway, apiErr.StatusCode)
		require.Equal(t, "request-123", apiErr.RequestID)
		require.Equal(t, strings.Repeat("x", int(maxHTTPErrorBodySnippet)), apiErr.BodySnippet)
		require.True(t, apiErr.BodyTruncated)
		require.NotContains(t, apiErr.Error(), apiErr.BodySnippet)
	})

	t.Run("enforces successful response body limit", func(t *testing.T) {
		responseBody := `{"serverTimestamp":1642300800}`
		tests := []struct {
			name    string
			limit   int64
			wantErr bool
		}{
			{name: "exact limit", limit: int64(len(responseBody))},
			{name: "over limit", limit: int64(len(responseBody) - 1), wantErr: true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				httpClient := &http.Client{
					Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
						return &http.Response{
							StatusCode: http.StatusOK,
							Body:       io.NopCloser(strings.NewReader(responseBody)),
							Header:     make(http.Header),
						}, nil
					}),
				}
				client, err := NewClient(
					"test-token",
					"https://api.test.com/",
					httpClient,
					time.Second,
					RetryPolicy{},
					tt.limit,
					nil,
				)
				require.NoError(t, err)

				_, err = client.Sync(context.Background(), models.Request{})
				if !tt.wantErr {
					require.NoError(t, err)
					return
				}

				var apiErr *errors.Error
				require.ErrorAs(t, err, &apiErr)
				require.Equal(t, errors.ErrResponseTooLarge, apiErr.Code)
			})
		}
	})

	t.Run("rejects nil context", func(t *testing.T) {
		client, err := NewClient(
			"test-token",
			"https://api.test.com/",
			&http.Client{},
			time.Second,
			RetryPolicy{},
			testMaxResponseSize,
			nil,
		)
		require.NoError(t, err)

		_, err = client.Sync(nil, models.Request{}) //nolint:staticcheck // Verify defensive validation.

		var apiErr *errors.Error
		require.ErrorAs(t, err, &apiErr)
		require.Equal(t, errors.ErrInvalidRequest, apiErr.Code)
	})

	t.Run("handles server error", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		defer server.Close()

		_, err := client.Sync(context.Background(), models.Request{})
		require.Error(t, err)
		apiErr, ok := err.(*errors.Error)
		require.True(t, ok)
		require.Equal(t, errors.ErrServerError, apiErr.Code)
	})

	t.Run("handles invalid JSON response", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte(`invalid json`))
			require.NoError(t, err)
		})
		defer server.Close()

		_, err := client.Sync(context.Background(), models.Request{})
		require.Error(t, err)
		apiErr, ok := err.(*errors.Error)
		require.True(t, ok)
		require.Equal(t, errors.ErrInvalidResponse, apiErr.Code)
	})
}

func TestSuggest(t *testing.T) {
	t.Run("successful suggestion", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.Equal(t, "/suggest/", r.URL.Path)

			var reqTx models.Transaction
			require.NoError(t, json.NewDecoder(r.Body).Decode(&reqTx))
			require.Equal(t, models.Value("McDonalds"), reqTx.Payee)

			suggestion := models.Transaction{
				Payee:    models.Value("McDonalds"),
				Merchant: models.Value("mcdonalds-1"),
				Tag:      models.Value([]string{"food", "fast-food"}),
			}
			err := json.NewEncoder(w).Encode(suggestion)
			require.NoError(t, err)
		})
		defer server.Close()

		tx := models.Transaction{
			Payee: models.Value("McDonalds"),
		}

		suggestion, err := client.Suggest(context.Background(), tx)
		require.NoError(t, err)
		require.Equal(t, models.Value("McDonalds"), suggestion.Payee)
		require.Equal(t, models.Value("mcdonalds-1"), suggestion.Merchant)
		require.Equal(t, models.Value([]string{"food", "fast-food"}), suggestion.Tag)
	})

	t.Run("handles server error", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
		})
		defer server.Close()

		_, err := client.Suggest(context.Background(), models.Transaction{})
		require.Error(t, err)
		apiErr, ok := err.(*errors.Error)
		require.True(t, ok)
		require.Equal(t, errors.ErrInvalidRequest, apiErr.Code)
	})
}

func TestSuggestBatch(t *testing.T) {
	t.Run("successful batch suggestion", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.Equal(t, "/suggest/", r.URL.Path)

			var reqTxs []models.Transaction
			require.NoError(t, json.NewDecoder(r.Body).Decode(&reqTxs))
			require.Len(t, reqTxs, 2)
			require.Equal(t, models.Value("McDonalds"), reqTxs[0].Payee)
			require.Equal(t, models.Value("Starbucks"), reqTxs[1].Payee)

			suggestions := []models.Transaction{
				{
					Payee:    models.Value("McDonalds"),
					Merchant: models.Value("mcdonalds-1"),
					Tag:      models.Value([]string{"food", "fast-food"}),
				},
				{
					Payee:    models.Value("Starbucks"),
					Merchant: models.Value("starbucks-1"),
					Tag:      models.Value([]string{"food", "coffee"}),
				},
			}
			err := json.NewEncoder(w).Encode(suggestions)
			require.NoError(t, err)
		})
		defer server.Close()

		txs := []models.Transaction{
			{Payee: models.Value("McDonalds")},
			{Payee: models.Value("Starbucks")},
		}

		suggestions, err := client.SuggestBatch(context.Background(), txs)
		require.NoError(t, err)
		require.Len(t, suggestions, 2)
		require.Equal(t, models.Value("McDonalds"), suggestions[0].Payee)
		require.Equal(t, models.Value("mcdonalds-1"), suggestions[0].Merchant)
		require.Equal(t, models.Value([]string{"food", "fast-food"}), suggestions[0].Tag)
		require.Equal(t, models.Value("Starbucks"), suggestions[1].Payee)
		require.Equal(t, models.Value("starbucks-1"), suggestions[1].Merchant)
		require.Equal(t, models.Value([]string{"food", "coffee"}), suggestions[1].Tag)
	})

	t.Run("handles empty batch", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			err := json.NewEncoder(w).Encode([]models.Transaction{})
			require.NoError(t, err)
		})
		defer server.Close()

		suggestions, err := client.SuggestBatch(context.Background(), []models.Transaction{})
		require.NoError(t, err)
		require.Empty(t, suggestions)
	})
}

func TestFullSync(t *testing.T) {
	t.Run("successful full sync with correct request", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.Equal(t, "/diff/", r.URL.Path)

			var req models.Request
			err := json.NewDecoder(r.Body).Decode(&req)
			require.NoError(t, err)

			require.Equal(t, int64(0), req.ServerTimestamp)
			require.Greater(t, req.CurrentClientTimestamp, int64(0))
			require.LessOrEqual(t, req.CurrentClientTimestamp, time.Now().Unix())

			// Возвращаем тестовый ответ
			resp := models.Response{
				ServerTimestamp: time.Now().Unix(),
				User: []models.User{
					{
						ID:      1,
						Login:   "testuser",
						Changed: time.Now().Unix(),
					},
				},
			}
			err = json.NewEncoder(w).Encode(resp)
			require.NoError(t, err)
		})
		defer server.Close()

		resp, err := client.FullSync(context.Background())
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Greater(t, resp.ServerTimestamp, int64(0))
		require.Len(t, resp.User, 1)
		require.Equal(t, "testuser", resp.User[0].Login)
	})

	t.Run("handles server error", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		})
		defer server.Close()

		_, err := client.FullSync(context.Background())
		require.Error(t, err)
	})
}

func TestSyncSince(t *testing.T) {
	t.Run("successful sync since timestamp", func(t *testing.T) {
		lastSync := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.Equal(t, "/diff/", r.URL.Path)

			var req models.Request
			err := json.NewDecoder(r.Body).Decode(&req)
			require.NoError(t, err)

			require.Equal(t, lastSync.Unix(), req.ServerTimestamp)
			require.Greater(t, req.CurrentClientTimestamp, lastSync.Unix())

			resp := models.Response{
				ServerTimestamp: time.Now().Unix(),
				Transaction: []models.Transaction{
					{
						ID:      "test-tx-1",
						Changed: time.Now().Unix(),
					},
				},
			}
			err = json.NewEncoder(w).Encode(resp)
			require.NoError(t, err)
		})
		defer server.Close()

		resp, err := client.SyncSince(context.Background(), lastSync)
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Len(t, resp.Transaction, 1)
		require.Equal(t, "test-tx-1", resp.Transaction[0].ID)
	})

	t.Run("handles invalid response", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			_, err := w.Write([]byte("invalid json"))
			require.NoError(t, err)
		})
		defer server.Close()

		_, err := client.SyncSince(context.Background(), time.Now())
		require.Error(t, err)
	})
}

func TestForceSyncEntitiesSince(t *testing.T) {
	t.Run("preserves the previous server timestamp", func(t *testing.T) {
		lastSync := time.Date(2024, 6, 15, 12, 30, 0, 0, time.UTC)
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			var req models.Request
			err := json.NewDecoder(r.Body).Decode(&req)
			require.NoError(t, err)
			require.Equal(t, lastSync.Unix(), req.ServerTimestamp)
			require.Equal(t, []models.EntityType{
				models.EntityTypeTransaction,
				models.EntityTypeAccount,
			}, req.ForceFetch)

			err = json.NewEncoder(w).Encode(models.Response{
				ServerTimestamp: lastSync.Add(time.Minute).Unix(),
			})
			require.NoError(t, err)
		})
		defer server.Close()

		resp, err := client.ForceSyncEntitiesSince(
			context.Background(),
			lastSync,
			models.EntityTypeTransaction,
			models.EntityTypeAccount,
		)

		require.NoError(t, err)
		require.Equal(t, lastSync.Add(time.Minute).Unix(), resp.ServerTimestamp)
	})

	t.Run("successful force sync with multiple entities", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, http.MethodPost, r.Method)
			require.Equal(t, "/diff/", r.URL.Path)

			var req models.Request
			err := json.NewDecoder(r.Body).Decode(&req)
			require.NoError(t, err)

			require.Contains(t, req.ForceFetch, models.EntityTypeTransaction)
			require.Contains(t, req.ForceFetch, models.EntityTypeAccount)
			require.Len(t, req.ForceFetch, 2)

			resp := models.Response{
				ServerTimestamp: time.Now().Unix(),
				Transaction: []models.Transaction{
					{
						ID:      "forced-tx-1",
						Changed: time.Now().Unix(),
					},
				},
				Account: []models.Account{
					{
						ID:      "forced-acc-1",
						Changed: time.Now().Unix(),
					},
				},
			}
			err = json.NewEncoder(w).Encode(resp)
			require.NoError(t, err)
		})
		defer server.Close()

		resp, err := client.ForceSyncEntitiesSince(
			context.Background(),
			time.Now(),
			models.EntityTypeTransaction,
			models.EntityTypeAccount,
		)
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Len(t, resp.Transaction, 1)
		require.Equal(t, "forced-tx-1", resp.Transaction[0].ID)
		require.Len(t, resp.Account, 1)
		require.Equal(t, "forced-acc-1", resp.Account[0].ID)
	})

	t.Run("successful force sync with empty entities", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			var req models.Request
			err := json.NewDecoder(r.Body).Decode(&req)
			require.NoError(t, err)
			require.Empty(t, req.ForceFetch)

			resp := models.Response{
				ServerTimestamp: time.Now().Unix(),
			}
			err = json.NewEncoder(w).Encode(resp)
			require.NoError(t, err)
		})
		defer server.Close()

		resp, err := client.ForceSyncEntitiesSince(context.Background(), time.Now())
		require.NoError(t, err)
		require.NotNil(t, resp)
		require.Greater(t, resp.ServerTimestamp, int64(0))
	})

	t.Run("handles context cancellation", func(t *testing.T) {
		server, client := setupTestServer(t, func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(100 * time.Millisecond)
		})
		defer server.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		_, err := client.ForceSyncEntitiesSince(ctx, time.Now(), models.EntityTypeTransaction)
		require.Error(t, err)
	})
}
