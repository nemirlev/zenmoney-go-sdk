// Run from this directory with go run . to simulate two application starts.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/examples/sqlite/sqlitestore"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/nemirlev/zenmoney-go-sdk/v4/syncer"
	_ "modernc.org/sqlite"
)

const dataset = "demo"

// The fake server only knows two responses. No token or network is needed.
type syntheticClient struct{}

func (syntheticClient) FullSync(context.Context) (models.Response, error) {
	return models.Response{
		ServerTimestamp: 100,
		Account:         []models.Account{{ID: "cash", User: 1, Changed: 90, Title: "Cash"}},
		Tag:             []models.Tag{{ID: "food", User: 1, Changed: 91, Title: "Food"}},
		Transaction:     []models.Transaction{{ID: "old", User: 1, Changed: 92}},
	}, nil
}

func (syntheticClient) SyncSince(_ context.Context, since time.Time) (models.Response, error) {
	if since.Unix() != 100 {
		return models.Response{}, fmt.Errorf("unexpected cursor %d", since.Unix())
	}
	return models.Response{
		ServerTimestamp: 200,
		Account:         []models.Account{{ID: "cash", User: 1, Changed: 140, Title: "Wallet"}},
		Transaction:     []models.Transaction{{ID: "new", User: 1, Changed: 150}},
		Deletion:        []models.Deletion{{Object: "transaction", User: 1, ID: "old", Stamp: 160}},
	}, nil
}

// Each run gets a new connection and recovers its cursor from disk.
func runOnce(ctx context.Context, path string) (string, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return "", err
	}
	defer func() { _ = db.Close() }()
	store, err := sqlitestore.New(ctx, db)
	if err != nil {
		return "", err
	}
	if err := syncer.Pull(ctx, syntheticClient{}, store, dataset); err != nil {
		return "", err
	}
	cp, err := store.Load(ctx, dataset)
	if err != nil {
		return "", err
	}
	var id string
	err = db.QueryRowContext(ctx,
		"SELECT id FROM entities WHERE dataset = ? AND kind = 'transaction'", dataset).Scan(&id)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("cursor=%d transaction=%s", cp.ServerTimestamp, id), nil
}

func demo(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "zenmoney-sync-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "sync.db")
	for i := 1; i <= 2; i++ {
		result, err := runOnce(ctx, path)
		if err != nil {
			return err
		}
		fmt.Printf("Run %d  %s\n", i, result)
	}
	return nil
}

func main() {
	if err := demo(context.Background()); err != nil {
		log.Fatal(err)
	}
}
