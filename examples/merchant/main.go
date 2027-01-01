package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v3/api"
	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
)

func main() {
	token := strings.TrimSpace(os.Getenv("ZENMONEY_TOKEN"))
	if token == "" {
		log.Fatal("Set ZENMONEY_TOKEN to your ZenMoney access token before running this example")
	}

	client, err := api.NewClient(token)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Sync merchants
	resp, err := client.ForceSyncEntitiesSince(
		ctx,
		time.Now().Add(-24*time.Hour),
		models.EntityTypeMerchant,
	)
	if err != nil {
		log.Fatalf("Failed to sync merchants: %v", err)
	}

	// Process and display merchants
	for _, merchant := range resp.Merchant {
		fmt.Printf("Merchant: %s\n", merchant.Title)
		fmt.Printf("  ID: %s\n", merchant.ID)
		fmt.Printf("  Last changed: %v\n",
			time.Unix(merchant.Changed, 0).Format(time.RFC3339))
	}
}
