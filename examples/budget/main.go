package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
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

	// Get current month's budgets
	resp, err := client.ForceSyncEntitiesSince(
		ctx,
		time.Now().Add(-24*time.Hour),
		models.EntityTypeBudget,
	)
	if err != nil {
		log.Fatalf("Failed to sync budgets: %v", err)
	}

	// Process budgets
	currentMonth := time.Now().Format("2006-01")
	for _, budget := range resp.Budget {
		if strings.HasPrefix(budget.Date, currentMonth+"-") {
			fmt.Printf("Budget for %s:\n", budget.Date)
			fmt.Printf("  Income: %s (Locked: %v)\n", budget.Income, budget.IncomeLock)
			fmt.Printf("  Outcome: %s (Locked: %v)\n", budget.Outcome, budget.OutcomeLock)

			if tag, ok := budget.Tag.Get(); ok {
				fmt.Printf("  Category key: %s\n", tag)
			}
		}
	}
}
