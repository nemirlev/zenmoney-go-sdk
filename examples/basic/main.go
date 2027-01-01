package main

import (
	"context"
	"fmt"
	"log"

	"github.com/nemirlev/zenmoney-go-sdk/v3/api"
)

func main() {
	// Create client with default configuration
	client, err := api.NewClient("your-token-here")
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
