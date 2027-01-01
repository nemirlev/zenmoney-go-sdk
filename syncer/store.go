// Package syncer provides optional local storage for ZenMoney diffs.
// A dataset is a caller-chosen stable name for one synchronized account
// or family. Never reuse a dataset for a different source.
package syncer

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
)

// Checkpoint identifies the last committed response. Found distinguishes a
// missing checkpoint (the zero value) from a stored timestamp, even zero.
type Checkpoint struct {
	ServerTimestamp int64
	Found           bool
}

// Key identifies an entity within one dataset. System rows use user zero
// and decimal IDs. User rows use their owner and ID. Budget IDs encode
// the pair [date, tag] as JSON because budgets have no ID field.
type Key struct {
	Type models.EntityType
	User int
	ID   string
}

// Record holds a JSON-encoded SDK model and its changed timestamp in Unix
// seconds. Changed is zero if no version is available. Set Pending for an
// unsent edit. A pending permanent deletion uses nil Data and its deletion
// stamp as Changed. Keep the pending record until resolved or uploaded.
type Record struct {
	Changed int64
	Data    json.RawMessage
	Pending bool
}

// ErrStaleCheckpoint means another pull committed a different cursor
// while this response was in flight. Reload the checkpoint and pull again.
var ErrStaleCheckpoint = errors.New("syncer: checkpoint changed")

// Store isolates datasets. Load returns a zero Checkpoint for a new dataset.
//
// Update must check expected against the current checkpoint inside a write
// transaction and return ErrStaleCheckpoint on mismatch. Run apply once,
// publishing all edits and the cursor together only on success. Roll back on
// callback error, cancellation or commit failure. Preserve underlying errors.
// The callback must use only its Tx to access the store.
type Store interface {
	Load(ctx context.Context, dataset string) (Checkpoint, error)
	Update(ctx context.Context, dataset string, expected Checkpoint, apply func(Tx) error) error
}

// Tx operates on a single dataset for the lifetime of an Update callback.
// Get sees staged edits and returns an independent copy. Put replaces a row
// by key and must copy any retained data. Delete of a missing key succeeds.
// Propagate any method error from the callback to abort the transaction.
type Tx interface {
	Get(Key) (Record, bool, error)
	Put(Key, Record) error
	Delete(Key) error
	SetCursor(serverTimestamp int64) error
}
