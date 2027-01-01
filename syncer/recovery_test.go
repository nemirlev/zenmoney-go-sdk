package syncer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
	"github.com/nemirlev/zenmoney-go-sdk/v3/syncer"
	"github.com/stretchr/testify/require"
)

// Reconstruct a fresh store using only its last committed state.
func reopen(t *testing.T, db *syncer.MemoryStore) *syncer.MemoryStore {
	t.Helper()
	cp, rows := db.Snapshot("one")
	fresh := new(syncer.MemoryStore)
	require.NoError(t, fresh.Update(t.Context(), "one", syncer.Checkpoint{}, func(tx syncer.Tx) error {
		for key, row := range rows {
			if err := tx.Put(key, row); err != nil {
				return err
			}
		}
		if cp.Found {
			return tx.SetCursor(cp.ServerTimestamp)
		}
		return nil
	}))
	return fresh
}

type interruptedTx struct {
	syncer.Tx
	at     string
	fail   error
	cancel context.CancelFunc
}

func (tx interruptedTx) Get(key syncer.Key) (syncer.Record, bool, error) {
	if tx.at == "read local version" {
		return syncer.Record{}, false, tx.fail
	}
	return tx.Tx.Get(key)
}

func (tx interruptedTx) Put(key syncer.Key, row syncer.Record) error {
	if err := tx.Tx.Put(key, row); err != nil {
		return err
	}
	switch tx.at {
	case "after first write":
		return tx.fail
	case "cancel after write":
		tx.cancel()
	}
	return nil
}

func (tx interruptedTx) Delete(key syncer.Key) error {
	if err := tx.Tx.Delete(key); err != nil {
		return err
	}
	if tx.at == "during deletion" {
		return tx.fail
	}
	return nil
}

func (tx interruptedTx) SetCursor(seconds int64) error {
	if tx.at == "before cursor" {
		return tx.fail
	}
	if err := tx.Tx.SetCursor(seconds); err != nil {
		return err
	}
	switch tx.at {
	case "after staging cursor":
		return tx.fail
	case "cancel before commit":
		tx.cancel()
	}
	return nil
}

func TestPullRecoveryAndReplay(t *testing.T) {
	full := models.Response{ServerTimestamp: 10,
		Tag:         []models.Tag{{ID: "keep", User: 1}, {ID: "edit", User: 1, Changed: 9}},
		Transaction: []models.Transaction{{ID: "remove", User: 1}},
	}
	diff := models.Response{ServerTimestamp: 20,
		Tag:         []models.Tag{{ID: "edit", User: 1, Changed: 15}, {ID: "new", User: 1}},
		Transaction: []models.Transaction{{ID: "soft", User: 1, Deleted: true}},
		Deletion:    []models.Deletion{{Object: "transaction", User: 1, ID: "remove", Stamp: 18}},
	}
	initial := new(syncer.MemoryStore)
	require.NoError(t, syncer.Pull(t.Context(), &fakeClient{resp: full}, initial, "one"))
	before, original := initial.Snapshot("one")
	control := reopen(t, initial)
	require.NoError(t, syncer.Pull(t.Context(), &fakeClient{resp: diff}, control, "one"))
	want, expected := control.Snapshot("one")
	require.Len(t, expected, 4)
	require.NotContains(t, expected, syncer.Key{Type: "transaction", User: 1, ID: "remove"})

	for _, point := range []string{
		"read local version", "after first write", "during deletion", "before cursor",
		"after staging cursor", "cancel after write", "cancel before commit",
	} {
		t.Run(point, func(t *testing.T) {
			db := reopen(t, initial)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			failure := errors.New("storage interrupted")
			broken := wrappedStore{db, func(tx syncer.Tx) syncer.Tx {
				return interruptedTx{Tx: tx, at: point, fail: failure, cancel: cancel}
			}}
			err := syncer.Pull(ctx, &fakeClient{resp: diff}, broken, "one")
			if point == "cancel after write" || point == "cancel before commit" {
				require.ErrorIs(t, err, context.Canceled)
			} else {
				require.ErrorIs(t, err, failure)
			}
			cp, rows := db.Snapshot("one")
			require.Equal(t, before, cp)
			require.Equal(t, original, rows)

			for _, cursor := range []int64{before.ServerTimestamp, want.ServerTimestamp} {
				db = reopen(t, db)
				client := &fakeClient{resp: diff}
				require.NoError(t, syncer.Pull(t.Context(), client, db, "one"))
				require.False(t, client.full)
				require.Equal(t, cursor, client.since.Unix())
				cp, rows := db.Snapshot("one")
				require.Equal(t, want, cp)
				require.Equal(t, expected, rows)
			}
		})
	}
}

type unreadableStore struct {
	syncer.Store
	err error
}

func (s unreadableStore) Load(context.Context, string) (syncer.Checkpoint, error) {
	return syncer.Checkpoint{}, s.err
}

func TestPullStopsBeforeRequest(t *testing.T) {
	failure := errors.New("checkpoint unavailable")
	client := new(fakeClient)
	store := unreadableStore{new(syncer.MemoryStore), failure}
	require.ErrorIs(t, syncer.Pull(t.Context(), client, store, "one"), failure)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, syncer.Pull(ctx, client, store, "one"), context.Canceled)
	require.False(t, client.full)
	require.True(t, client.since.IsZero())
}
