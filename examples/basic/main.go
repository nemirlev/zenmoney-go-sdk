package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/nemirlev/zenmoney-go-sdk/v3/api"
)

func main() {
	token := strings.TrimSpace(os.Getenv("ZENMONEY_TOKEN"))
	if token == "" {
		log.Fatal("Set ZENMONEY_TOKEN to your ZenMoney access token before running this example")
	}

	// Create client with default configuration
	client, err := api.NewClient(token)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Perform full synchronization
	ctx := context.Background()
	resp, err := client.FullSync(ctx)
	if err != nil {
		log.Fatalf("Sync failed: %v", err)
	}

	// Print accounts
	for _, account := range resp.Account {
		if account.Balance != nil {
			fmt.Printf("Account: %s, Balance: %.2f\n", account.Title, *account.Balance)
		}
	}

	// Keep the currency on each side of an exchange.
	instruments := make(map[int]string)
	for _, instrument := range resp.Instrument {
		instruments[instrument.ID] = instrument.ShortTitle
	}
	unit := func(id int) string {
		if name := instruments[id]; name != "" {
			return name
		}
		return fmt.Sprintf("instrument #%d", id)
	}
	for _, tx := range resp.Transaction {
		switch {
		case tx.IsTransfer():
			fmt.Printf("%s  %.2f %s -> %.2f %s\n", tx.Date,
				tx.Outcome, unit(tx.OutcomeInstrument), tx.Income, unit(tx.IncomeInstrument))
		case tx.IsIncome():
			fmt.Printf("%s  +%.2f %s\n", tx.Date, tx.Income, unit(tx.IncomeInstrument))
		case tx.IsExpense():
			fmt.Printf("%s  -%.2f %s\n", tx.Date, tx.Outcome, unit(tx.OutcomeInstrument))
		}
	}
}
