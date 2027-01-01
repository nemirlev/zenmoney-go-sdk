package api_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
)

func exampleToken() string {
	token := strings.TrimSpace(os.Getenv("ZENMONEY_TOKEN"))
	if token == "" {
		log.Fatal("Set ZENMONEY_TOKEN to your ZenMoney access token before running this example")
	}
	return token
}

func ExampleNewClient() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	client, err := api.NewClient(
		exampleToken(),
		api.WithTimeout(45*time.Second),
		api.WithRetryPolicy(2, time.Second),
		api.WithLogger(logger),
	)
	if err != nil {
		log.Print(err)
		return
	}

	_ = client
}

func ExampleClient_FullSync() {
	client, err := api.NewClient(exampleToken())
	if err != nil {
		log.Print(err)
		return
	}

	response, err := client.FullSync(context.Background())
	if err != nil {
		log.Print(err)
		return
	}

	_ = response.ServerTimestamp
}

func ExampleClient_Sync() {
	client, err := api.NewClient(exampleToken())
	if err != nil {
		log.Print(err)
		return
	}

	response, err := client.Sync(context.Background(), models.Request{
		CurrentClientTimestamp: time.Now().Unix(),
		ServerTimestamp:        0,
	})
	if err != nil {
		log.Print(err)
		return
	}

	_ = response.ServerTimestamp
}

func ExampleClient_SyncSince() {
	client, err := api.NewClient(exampleToken())
	if err != nil {
		log.Print(err)
		return
	}

	lastSync := time.Unix(1_700_000_000, 0)
	response, err := client.SyncSince(context.Background(), lastSync)
	if err != nil {
		log.Print(err)
		return
	}

	_ = response.ServerTimestamp
}

func ExampleClient_ForceSyncEntitiesSince() {
	client, err := api.NewClient(exampleToken())
	if err != nil {
		log.Print(err)
		return
	}

	lastSync := time.Unix(1_700_000_000, 0)
	response, err := client.ForceSyncEntitiesSince(
		context.Background(),
		lastSync,
		models.EntityTypeAccount,
		models.EntityTypeTransaction,
	)
	if err != nil {
		log.Print(err)
		return
	}

	_ = response.ServerTimestamp
}

func ExampleClient_Suggest() {
	client, err := api.NewClient(exampleToken())
	if err != nil {
		log.Print(err)
		return
	}

	suggestion, err := client.Suggest(context.Background(), models.Transaction{
		Payee: models.Value("Coffee shop"),
	})
	if err != nil {
		log.Print(err)
		return
	}

	_ = suggestion
}

func ExampleClient_SuggestBatch() {
	client, err := api.NewClient(exampleToken())
	if err != nil {
		log.Print(err)
		return
	}

	suggestions, err := client.SuggestBatch(context.Background(), []models.Transaction{
		{Payee: models.Value("Coffee shop")},
		{Payee: models.Value("Grocery store")},
	})
	if err != nil {
		log.Print(err)
		return
	}

	_ = suggestions
}

func ExampleClient_SuggestPartial() {
	// Use a stand-in for the ZenMoney endpoint so this example runs offline.
	httpClient := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		fmt.Println(string(body))
		return jsonResponse(`{"tag":["food"]}`), nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	if err != nil {
		log.Print(err)
		return
	}

	suggestion, err := client.SuggestPartial(context.Background(), models.SuggestRequest{
		Payee: new("Coffee shop"),
	})
	if err != nil {
		log.Print(err)
		return
	}
	tags, _ := suggestion.Tag.Get()
	fmt.Println(tags)
	// Output:
	// {"payee":"Coffee shop"}
	// [food]
}

func ExampleError_retryAfter() {
	// Simulate a rate limit followed by a successful read.
	calls := 0
	httpClient := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			resp := jsonResponse(`{}`)
			resp.StatusCode = http.StatusTooManyRequests
			resp.Header.Set("Retry-After", "0")
			return resp, nil
		}
		return jsonResponse(`{"serverTimestamp":1700000000}`), nil
	})}
	client, err := api.NewClient("test-token", api.WithHTTPClient(httpClient))
	if err != nil {
		log.Print(err)
		return
	}

	// Bound both reads and the wait with a single caller deadline.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := client.FullSync(ctx)
	var apiErr *api.Error
	if errors.As(err, &apiErr) && apiErr.Code == api.ErrRateLimit && apiErr.RetryAfter != nil {
		timer := time.NewTimer(*apiErr.RetryAfter)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			log.Print(ctx.Err())
			return
		case <-timer.C:
			resp, err = client.FullSync(ctx)
		}
	}
	if err != nil {
		log.Print(err)
		return
	}
	fmt.Println(resp.ServerTimestamp)
	// Output: 1700000000
}
