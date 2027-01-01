package syncer_test

import (
	"encoding/json"
	"testing"

	"github.com/nemirlev/zenmoney-go-sdk/v3/models"
	"github.com/nemirlev/zenmoney-go-sdk/v3/syncer"
	"github.com/stretchr/testify/require"
)

func TestPendingVersionPolicy(t *testing.T) {
	key := syncer.Key{Type: models.EntityTypeTag, User: 1, ID: "a"}
	for _, tc := range []struct {
		name                      string
		local, remote             int64
		localDelete, remoteDelete bool
		want                      string
	}{
		{"newer local", 5, 3, false, false, "local"},
		{"newer remote", 3, 5, false, false, "remote"},
		{"equal versions", 5, 5, false, false, "conflict"},
		{"no local version", 0, 5, false, false, "conflict"},
		{"no remote version", 5, 0, false, false, "conflict"},
		{"older deletion", 5, 3, false, true, "local"},
		{"newer deletion", 3, 5, false, true, "deleted"},
		{"missing deletion stamp", 3, 0, false, true, "conflict"},
		{"equal deletion stamp", 3, 3, false, true, "conflict"},
		{"pending removal", 5, 3, true, false, "local"},
		{"remote supersedes removal", 3, 5, true, false, "remote"},
		{"matching removals", 5, 5, true, true, "local"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			var store syncer.MemoryStore
			local := syncer.Record{Pending: true, Changed: tc.local}
			if !tc.localDelete {
				data, err := json.Marshal(models.Tag{User: 1, ID: "a", Title: "local", Changed: tc.local})
				require.NoError(t, err)
				local.Data = data
			}
			require.NoError(t, store.Update(ctx, "one", syncer.Checkpoint{}, func(tx syncer.Tx) error {
				require.NoError(t, tx.Put(key, local))
				return tx.SetCursor(1)
			}))

			tag := models.Tag{User: 1, ID: "a", Title: "remote", Changed: tc.remote}
			resp := models.Response{ServerTimestamp: 10,
				Account: []models.Account{{User: 1, ID: "a"}},
				Tag:     []models.Tag{tag},
			}
			remote := syncer.Record{Changed: tc.remote}
			if tc.remoteDelete {
				// An intermediate update must not discard the pending edit.
				resp.Tag[0].Changed = 9
				resp.Deletion = []models.Deletion{{Object: "tag", ID: "a", User: 1, Stamp: tc.remote}}
			} else {
				data, err := json.Marshal(tag)
				require.NoError(t, err)
				remote.Data = data
			}

			for range 2 {
				err := syncer.Pull(ctx, &fakeClient{resp: resp}, &store, "one")
				cp, rows := store.Snapshot("one")
				if tc.want == "conflict" {
					var conflict *syncer.ConflictError
					require.ErrorAs(t, err, &conflict)
					require.Equal(t, &syncer.ConflictError{Key: key, Local: local, Remote: remote}, conflict)
					require.NotContains(t, err.Error(), "local")
					require.Equal(t, map[syncer.Key]syncer.Record{key: local}, rows)
					require.Equal(t, int64(1), cp.ServerTimestamp)
					continue
				}
				require.NoError(t, err)
				require.Equal(t, int64(10), cp.ServerTimestamp)
				require.Contains(t, rows, syncer.Key{Type: "account", User: 1, ID: "a"})
				switch tc.want {
				case "local":
					require.Equal(t, local, rows[key])
				case "remote":
					require.Equal(t, remote, rows[key])
				case "deleted":
					require.NotContains(t, rows, key)
				}
			}
		})
	}
}

func TestResolveConflictAndRetry(t *testing.T) {
	ctx := t.Context()
	var store syncer.MemoryStore
	key := syncer.Key{Type: "transaction", User: 1, ID: "a"}
	require.NoError(t, store.Update(ctx, "one", syncer.Checkpoint{}, func(tx syncer.Tx) error {
		return tx.Put(key, syncer.Record{Pending: true, Changed: 5, Data: []byte(`{"user":1,"id":"a","changed":5}`)})
	}))
	client := &fakeClient{resp: models.Response{
		ServerTimestamp: 10,
		Transaction:     []models.Transaction{{User: 1, ID: "a", Changed: 5, Deleted: true}},
	}}
	var conflict *syncer.ConflictError
	require.ErrorAs(t, syncer.Pull(ctx, client, &store, "one"), &conflict)
	// The caller chooses the server row. The next pull still starts from
	// the original checkpoint so the rest of the response is applied.
	require.NoError(t, store.Update(ctx, "one", syncer.Checkpoint{}, func(tx syncer.Tx) error {
		return tx.Put(conflict.Key, conflict.Remote)
	}))
	require.NoError(t, syncer.Pull(ctx, client, &store, "one"))
	cp, rows := store.Snapshot("one")
	require.Equal(t, int64(10), cp.ServerTimestamp)
	require.Equal(t, conflict.Remote, rows[key])
}
