package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
)

func main() {
	token := strings.TrimSpace(os.Getenv("ZENMONEY_TOKEN"))
	if token == "" {
		log.Fatal("Set ZENMONEY_TOKEN to your ZenMoney access token before running this example")
	}

	// Example 1: Client with custom timeout and retry policy
	client1, err := api.NewClient(
		token,
		api.WithTimeout(45*time.Second),
		api.WithRetryPolicy(5, 2*time.Second),
	)
	if err != nil {
		log.Fatalf("Failed to create client1: %v", err)
	}

	// Example 2: Client with custom HTTP client and base URL
	client2, err := api.NewClient(
		token,
		api.WithBaseURL("https://custom-api.zenmoney.ru/v8/"),
		api.WithHTTPClient(&http.Client{
			Timeout: 30 * time.Second,
		}),
		api.WithLogger(slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
			Level: slog.LevelDebug,
		}))),
	)
	if err != nil {
		log.Fatalf("Failed to create client2: %v", err)
	}

	// Use clients...
	_ = client1
	_ = client2

	log.Print("Clients created successfully")
}
