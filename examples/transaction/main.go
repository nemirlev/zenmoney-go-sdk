// This example runs entirely in memory. It needs no credentials.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
)

func main() {
	server := &localDiff{cursor: 100}
	if err := run(context.Background(), server, server.cursor); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, transport http.RoundTripper, cursor int64) error {
	client, err := api.NewClient("local-example",
		api.WithBaseURL("https://example.invalid/v8/"),
		api.WithHTTPClient(&http.Client{Transport: transport}),
		api.WithWriteRetries(false))
	if err != nil {
		return err
	}

	tx, err := models.NewExpense(42, "cash", 1, models.MustParseAmount("4.50"), models.WithPayee("Cafe"))
	if err != nil {
		return err
	}
	resp, err := client.CreateTransaction(ctx, cursor, tx)
	if err != nil {
		return err
	}
	// This server returns only a cursor. In a real store, reconcile conflicts
	// and commit all returned changes together with each new cursor.
	cursor = resp.ServerTimestamp
	fmt.Printf("Created %s for %s (cursor %d)\n", tx.ID, tx.Outcome, cursor)

	// Simulate one second between actions. Use the actual time of each edit
	// in an application. Keep the original ID and creation timestamp.
	tx.Changed++
	tx.Outcome = models.MustParseAmount("5.25")
	resp, err = client.Sync(ctx, models.Request{
		CurrentClientTimestamp: tx.Changed,
		ServerTimestamp:        cursor,
		Transaction:            []models.Transaction{tx},
	})
	if err != nil {
		return err
	}
	cursor = resp.ServerTimestamp
	fmt.Printf("Edited %s to %s (cursor %d)\n", tx.ID, tx.Outcome, cursor)

	// A soft deletion is an edit. The record still exists with deleted=true.
	tx.Changed++
	tx.Deleted = true
	resp, err = client.Sync(ctx, models.Request{
		CurrentClientTimestamp: tx.Changed,
		ServerTimestamp:        cursor,
		Transaction:            []models.Transaction{tx},
	})
	if err != nil {
		return err
	}
	cursor = resp.ServerTimestamp
	fmt.Printf("Marked %s deleted (cursor %d)\n", tx.ID, cursor)

	// Only send a Deletion for permanent removal. Peers receiving this entry
	// must remove their local copy. Do not send the transaction alongside it.
	stamp := tx.Changed + 1
	resp, err = client.Sync(ctx, models.Request{
		CurrentClientTimestamp: stamp,
		ServerTimestamp:        cursor,
		Deletion: []models.Deletion{{
			Object: "transaction", ID: tx.ID, User: tx.User, Stamp: stamp,
		}},
	})
	if err != nil {
		return err
	}
	fmt.Printf("Permanently removed %s (cursor %d)\n", tx.ID, resp.ServerTimestamp)
	return nil
}

// localDiff records the requests from this sequential demo and issues cursors
// independently of the client clock. No request leaves this process.
type localDiff struct {
	mu       sync.Mutex
	cursor   int64
	requests []models.Request
}

func (s *localDiff) RoundTrip(req *http.Request) (*http.Response, error) {
	defer func() { _ = req.Body.Close() }()
	var body models.Request
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if body.ServerTimestamp != s.cursor {
		return nil, fmt.Errorf("expected cursor %d, received %d", s.cursor, body.ServerTimestamp)
	}
	s.requests = append(s.requests, body)
	s.cursor += 17
	return &http.Response{
		StatusCode: http.StatusOK,
		Body:       io.NopCloser(strings.NewReader(fmt.Sprintf(`{"serverTimestamp":%d}`, s.cursor))),
	}, nil
}
