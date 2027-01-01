package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/examples/sqlite/sqlitestore"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/nemirlev/zenmoney-go-sdk/v4/syncer"
	"github.com/stretchr/testify/require"
)

func execSQL(t *testing.T, path, statement string) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	_, err = db.ExecContext(t.Context(), statement)
	require.NoError(t, err)
}

func verifySnapshot(t *testing.T, path string, cursor int64, title, id string) {
	t.Helper()
	ctx := t.Context()
	db, err := sql.Open("sqlite", path)
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	store, err := sqlitestore.New(ctx, db)
	require.NoError(t, err)
	cp, err := store.Load(ctx, dataset)
	require.NoError(t, err)
	require.Equal(t, syncer.Checkpoint{Found: true, ServerTimestamp: cursor}, cp)
	var count int
	require.NoError(t, db.QueryRowContext(ctx, "SELECT count(*) FROM entities").Scan(&count))
	require.Equal(t, 3, count)
	require.NoError(t, store.Update(ctx, dataset, cp, func(tx syncer.Tx) error {
		get := func(kind models.EntityType, id string) syncer.Record {
			t.Helper()
			row, found, err := tx.Get(syncer.Key{Type: kind, User: 1, ID: id})
			require.NoError(t, err)
			require.True(t, found)
			return row
		}
		var account models.Account
		require.NoError(t, json.Unmarshal(get("account", "cash").Data, &account))
		require.Equal(t, title, account.Title)
		require.Equal(t, int64(91), get("tag", "food").Changed)
		var transaction models.Transaction
		require.NoError(t, json.Unmarshal(get("transaction", id).Data, &transaction))
		require.Equal(t, id, transaction.ID)
		return nil
	}))
}

func TestRestartAndRollback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sync.db")
	first, err := runOnce(t.Context(), path)
	require.NoError(t, err)
	require.Equal(t, "cursor=100 transaction=old", first)
	verifySnapshot(t, path, 100, "Cash", "old")

	// Reject the last SQL statement, after inserts, an update and a delete.
	execSQL(t, path, `
		CREATE TRIGGER interrupt BEFORE UPDATE ON checkpoints
		BEGIN SELECT RAISE(ABORT, 'injected checkpoint failure'); END`)
	_, err = runOnce(t.Context(), path)
	require.ErrorContains(t, err, "injected checkpoint failure")
	verifySnapshot(t, path, 100, "Cash", "old")

	execSQL(t, path, "DROP TRIGGER interrupt")
	second, err := runOnce(t.Context(), path)
	require.NoError(t, err)
	require.Equal(t, "cursor=200 transaction=new", second)
	verifySnapshot(t, path, 200, "Wallet", "new")
}

func TestStoreIsolationAndCancellation(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "store.db"))
	require.NoError(t, err)
	defer func() { require.NoError(t, db.Close()) }()
	store, err := sqlitestore.New(ctx, db)
	require.NoError(t, err)
	key := syncer.Key{Type: "tag", User: 1, ID: "pending"}
	removal := syncer.Record{Pending: true, Changed: 10}
	missing := syncer.Checkpoint{}
	require.NoError(t, store.Update(ctx, dataset, missing, func(tx syncer.Tx) error {
		require.NoError(t, tx.Put(key, removal))
		return tx.SetCursor(10)
	}))
	require.ErrorIs(t, store.Update(ctx, dataset, missing, func(syncer.Tx) error {
		t.Fatal("stale writer reached callback")
		return nil
	}), syncer.ErrStaleCheckpoint)
	require.NoError(t, store.Update(ctx, "other", missing, func(tx syncer.Tx) error {
		_, found, err := tx.Get(key)
		require.NoError(t, err)
		require.False(t, found)
		return tx.Delete(key)
	}))

	cp := syncer.Checkpoint{Found: true, ServerTimestamp: 10}
	canceled, cancel := context.WithCancel(ctx)
	defer cancel()
	require.ErrorIs(t, store.Update(canceled, dataset, cp, func(tx syncer.Tx) error {
		require.NoError(t, tx.Delete(key))
		require.NoError(t, tx.SetCursor(20))
		cancel()
		return nil
	}), context.Canceled)
	require.NoError(t, store.Update(ctx, dataset, cp, func(tx syncer.Tx) error {
		got, found, err := tx.Get(key)
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, removal, got)
		return nil
	}))
}
