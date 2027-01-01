package main

import (
	"context"
	"log"

	"github.com/nemirlev/zenmoney-go-sdk/v3/api"
	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
)

func main() {
	client, err := api.NewClient("your-token-here")
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Example 1: Full sync
	fullSyncResp, err := client.FullSync(ctx)
	if err != nil {
		log.Fatalf("Full sync failed: %v", err)
	}

	// This example only reports counts. In a persistent application apply
	// all rows and deletions and save the cursor in the same transaction.
	// Stop on failure and resume from the last committed cursor.
	report(fullSyncResp)

	// Example 2: Sync since timestamp
	syncResp, err := client.SyncSince(ctx, fullSyncResp.Cursor())
	if err != nil {
		log.Fatalf("Sync since failed: %v", err)
	}

	report(syncResp)

	// Example 3: Force sync specific entities
	forceSyncResp, err := client.ForceSyncEntitiesSince(
		ctx,
		syncResp.Cursor(),
		models.EntityTypeAccount,
		models.EntityTypeTransaction,
	)
	if err != nil {
		log.Fatalf("Force sync failed: %v", err)
	}

	report(forceSyncResp)
}

func report(resp models.Response) {
	log.Printf("Through %v received %d transactions and %d deletions",
		resp.Cursor(), len(resp.Transaction), len(resp.Deletion))
}
