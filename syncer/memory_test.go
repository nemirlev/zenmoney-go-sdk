package syncer_test

import (
	"context"
	"errors"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
	"github.com/nemirlev/zenmoney-go-sdk/v3/syncer"
	"github.com/stretchr/testify/require"
)

func TestMemoryStore(t *testing.T) {
	var store syncer.MemoryStore
	key := syncer.Key{Type: models.EntityTypeTag, User: 1, ID: "a"}
	data := []byte(`{"id":"a","user":1}`)
	ctx := t.Context()
	missing, err := store.Load(ctx, "one")
	require.NoError(t, err)
	require.Zero(t, missing)
	require.NoError(t, store.Update(ctx, "one", missing, func(tx syncer.Tx) error {
		require.NoError(t, tx.Put(key, syncer.Record{Data: data}))
		row, ok, err := tx.Get(key)
		require.NoError(t, err)
		require.True(t, ok)
		row.Data[0] = 'x'
		return tx.SetCursor(0)
	}))
	data[0] = 'y'
	committed, rows := store.Snapshot("one")
	require.Equal(t, syncer.Checkpoint{Found: true}, committed)
	require.Equal(t, `{"id":"a","user":1}`, string(rows[key].Data))
	rows[key].Data[0] = 'z'

	require.ErrorIs(t, store.Update(ctx, "one", missing, func(syncer.Tx) error {
		t.Fatal("stale update ran")
		return nil
	}), syncer.ErrStaleCheckpoint)
	require.NoError(t, store.Update(ctx, "two", missing, func(tx syncer.Tx) error {
		require.NoError(t, tx.Put(key, syncer.Record{Data: []byte(`{}`)}))
		return tx.SetCursor(23)
	}))
	other, err := store.Load(ctx, "two")
	require.NoError(t, err)
	require.Equal(t, syncer.Checkpoint{Found: true, ServerTimestamp: 23}, other)

	failed := errors.New("write failed")
	for _, cause := range []error{failed, context.Canceled} {
		ctx, cancel := context.WithCancel(t.Context())
		err := store.Update(ctx, "one", committed, func(tx syncer.Tx) error {
			require.NoError(t, tx.Delete(key))
			require.NoError(t, tx.SetCursor(10))
			if cause == context.Canceled {
				cancel()
				return nil
			}
			return cause
		})
		cancel()
		require.ErrorIs(t, err, cause)
		got, rows := store.Snapshot("one")
		require.Equal(t, committed, got)
		require.Equal(t, `{"id":"a","user":1}`, string(rows[key].Data))
	}
}
