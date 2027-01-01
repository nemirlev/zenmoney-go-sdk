package api

import (
	"context"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
)

// Sync sends body to the ZenMoney diff endpoint and returns the decoded
// synchronization response. Use this method when the convenience methods do not
// provide enough control over timestamps, force-fetch entities, or changed data.
// A zero request timestamp starts a full sync. All sync methods require a
// positive serverTimestamp in the response, which may equal the previous
// cursor. A missing, null or non-positive timestamp returns ErrInvalidResponse
// and an empty response. Only persist changes and the cursor on success.
func (c *Client) Sync(ctx context.Context, body models.Request) (models.Response, error) {
	return c.internal.Sync(ctx, body)
}

// FullSync retrieves all data available to the authenticated user. It sends a
// zero server timestamp and uses the current time as the client timestamp. Large
// accounts may need a higher response limit configured with WithMaxResponseSize.
func (c *Client) FullSync(ctx context.Context) (models.Response, error) {
	return c.internal.FullSync(ctx)
}

// SyncSince retrieves changes since lastSync. Callers should persist the server
// timestamp returned by a previous response and pass it back as lastSync. The
// time is converted to Unix seconds before it is sent.
func (c *Client) SyncSince(ctx context.Context, lastSync time.Time) (models.Response, error) {
	return c.internal.SyncSince(ctx, lastSync)
}

// ForceSyncEntities requests a full update of entityTypes without accepting an
// explicit incremental cursor. It is retained for source compatibility.
//
// Deprecated: Use ForceSyncEntitiesSince to include changes since a known server timestamp.
func (c *Client) ForceSyncEntities(ctx context.Context, entityTypes ...models.EntityType) (models.Response, error) {
	return c.internal.ForceSyncEntitiesSince(ctx, time.Now(), entityTypes...)
}

// ForceSyncEntitiesSince requests complete snapshots of entityTypes together
// with regular changes since lastSync. Pass the server timestamp from the
// previous response as lastSync. An empty entityTypes list behaves like an
// incremental synchronization.
func (c *Client) ForceSyncEntitiesSince(ctx context.Context, lastSync time.Time, entityTypes ...models.EntityType) (models.Response, error) {
	return c.internal.ForceSyncEntitiesSince(ctx, lastSync, entityTypes...)
}

// SyncTransactions sends the same request as Sync and calls consume once per
// transaction in wire order. The callback runs synchronously with the operation
// context and may retain the transaction. Return an error to stop immediately.
//
// On success the response contains the cursor, other entities and deletions.
// Its Transaction slice is nil. On any failure the response is empty, even if
// some transactions were delivered. Stage changes until success or make replay
// safe, and only advance the cursor after committing all changes.
func (c *Client) SyncTransactions(ctx context.Context, body models.Request, consume func(context.Context, models.Transaction) error) (models.Response, error) {
	return c.internal.SyncTransactions(ctx, body, consume)
}
