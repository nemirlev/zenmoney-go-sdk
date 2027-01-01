package syncer_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/nemirlev/zenmoney-go-sdk/v4/syncer"
	"github.com/stretchr/testify/require"
)

func TestMixedDeletions(t *testing.T) {
	var store syncer.MemoryStore
	ctx := t.Context()
	full := &fakeClient{resp: models.Response{
		ServerTimestamp: 10,
		Tag:             []models.Tag{{ID: "a", User: 1}},
		Transaction:     []models.Transaction{{ID: "a", User: 1}, {ID: "a", User: 2}, {ID: "b", User: 1}},
	}}
	require.NoError(t, syncer.Pull(ctx, full, &store, "one"))
	remove := models.Deletion{Object: "transaction", User: 1, ID: "a", Stamp: 12}
	next := &fakeClient{resp: models.Response{
		ServerTimestamp: 12,
		Transaction: []models.Transaction{
			{ID: "a", User: 1, Changed: 11},
			{ID: "b", User: 1, Changed: 11, Deleted: true},
		},
		ReminderMarker: []models.ReminderMarker{{ID: "a", User: 1, State: "deleted", Changed: 11}},
		Deletion:       []models.Deletion{remove, remove, {Object: "tag", ID: "missing", User: 1}},
	}}
	for range 2 {
		require.NoError(t, syncer.Pull(ctx, next, &store, "one"))
		cp, rows := store.Snapshot("one")
		require.Equal(t, int64(12), cp.ServerTimestamp)
		require.Len(t, rows, 4)
		require.NotContains(t, rows, syncer.Key{Type: "transaction", User: 1, ID: "a"})
		require.Contains(t, rows, syncer.Key{Type: "transaction", User: 2, ID: "a"})
		require.Contains(t, rows, syncer.Key{Type: "tag", User: 1, ID: "a"})
		var tx models.Transaction
		require.NoError(t, json.Unmarshal(rows[syncer.Key{Type: "transaction", User: 1, ID: "b"}].Data, &tx))
		require.Equal(t, next.resp.Transaction[1], tx)
		var marker models.ReminderMarker
		require.NoError(t, json.Unmarshal(rows[syncer.Key{Type: "reminderMarker", User: 1, ID: "a"}].Data, &marker))
		require.Equal(t, next.resp.ReminderMarker[0], marker)
	}
}

type rejectDelete struct {
	syncer.Tx
	err error
}

func (tx rejectDelete) Delete(syncer.Key) error { return tx.err }

func TestDeletionFailureRollsBackDiff(t *testing.T) {
	db := new(syncer.MemoryStore)
	ctx := t.Context()
	full := &fakeClient{resp: models.Response{
		ServerTimestamp: 1, Tag: []models.Tag{{ID: "a", User: 1}},
	}}
	require.NoError(t, syncer.Pull(ctx, full, db, "one"))
	before, original := db.Snapshot("one")
	failed := errors.New("delete failed")
	for _, d := range []models.Deletion{
		{Object: "tag", User: 1, ID: "a"},
		{Object: "other", User: 1, ID: "a"},
		{Object: "tag", User: 1},
		{Object: "tag", ID: "a"},
	} {
		diff := &fakeClient{resp: models.Response{
			ServerTimestamp: 2, Tag: []models.Tag{{ID: "b", User: 1}},
			Deletion: []models.Deletion{d},
		}}
		store := wrappedStore{db, func(tx syncer.Tx) syncer.Tx { return rejectDelete{tx, failed} }}
		err := syncer.Pull(ctx, diff, store, "one")
		require.Error(t, err)
		if d.Object == "tag" && d.ID != "" && d.User != 0 {
			require.ErrorIs(t, err, failed)
		} else {
			require.NotErrorIs(t, err, failed)
		}
		after, rows := db.Snapshot("one")
		require.Equal(t, before, after)
		require.Equal(t, original, rows)
	}
}
