package syncer_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
	"github.com/nemirlev/zenmoney-go-sdk/v4/models"
	"github.com/nemirlev/zenmoney-go-sdk/v4/syncer"
	"github.com/stretchr/testify/require"
)

var _ syncer.Client = (*api.Client)(nil)

type fakeClient struct {
	resp  models.Response
	err   error
	full  bool
	since time.Time
}

func (c *fakeClient) FullSync(context.Context) (models.Response, error) {
	c.full = true
	return c.resp, c.err
}

func (c *fakeClient) SyncSince(_ context.Context, since time.Time) (models.Response, error) {
	c.since = since
	return c.resp, c.err
}

func TestPullResumesFromCommittedData(t *testing.T) {
	ctx := t.Context()
	data, err := os.ReadFile("../example.json")
	require.NoError(t, err)
	first := new(fakeClient)
	require.NoError(t, json.Unmarshal(data, &first.resp))
	first.resp.Budget = append(first.resp.Budget, models.Budget{User: 826401, Date: "2025-03-01", Tag: models.Null[string]()})
	db := new(syncer.MemoryStore)
	// Each handle shares only the committed database with its predecessor.
	open := func() syncer.Store { return &struct{ syncer.Store }{db} }
	require.NoError(t, syncer.Pull(ctx, first, open(), "family"))
	require.True(t, first.full)
	cp, rows := db.Snapshot("family")
	require.Equal(t, syncer.Checkpoint{Found: true, ServerTimestamp: first.resp.ServerTimestamp}, cp)
	require.Len(t, rows, 12)
	for _, kind := range []models.EntityType{models.EntityTypeCountry, models.EntityTypeInstrument} {
		require.Contains(t, rows, syncer.Key{Type: kind, ID: "7"})
	}
	for _, id := range []string{`["2025-03-01",null]`, `["2025-03-01","00000003-0000-4000-8000-000000000001"]`} {
		require.Contains(t, rows, syncer.Key{Type: models.EntityTypeBudget, User: 826401, ID: id})
	}

	account := first.resp.Account[0]
	account.Title = "Updated"
	account.Changed++
	next := &fakeClient{resp: models.Response{
		ServerTimestamp: 4_294_967_296, Account: []models.Account{account},
	}}
	require.NoError(t, syncer.Pull(ctx, next, open(), "family"))
	require.False(t, next.full)
	require.Equal(t, first.resp.Cursor(), next.since)
	key := syncer.Key{Type: models.EntityTypeAccount, User: account.User, ID: account.ID}
	encoded, err := json.Marshal(account)
	require.NoError(t, err)
	rows[key] = syncer.Record{Changed: account.Changed, Data: encoded}
	cp, updated := db.Snapshot("family")
	require.Equal(t, rows, updated)
	require.Equal(t, next.resp.ServerTimestamp, cp.ServerTimestamp)

	for _, seconds := range []int64{cp.ServerTimestamp, cp.ServerTimestamp + 1} {
		empty := &fakeClient{resp: models.Response{ServerTimestamp: seconds}}
		require.NoError(t, syncer.Pull(ctx, empty, open(), "family"))
		require.Equal(t, next.resp.Cursor(), empty.since)
		last, got := db.Snapshot("family")
		require.Equal(t, seconds, last.ServerTimestamp)
		require.Equal(t, rows, got)
	}
}

func TestPullRejectsIncompleteDiff(t *testing.T) {
	var store syncer.MemoryStore
	ctx := t.Context()
	start := &fakeClient{resp: models.Response{ServerTimestamp: 10}}
	require.NoError(t, syncer.Pull(ctx, start, &store, "one"))
	offline := errors.New("offline")
	for name, client := range map[string]*fakeClient{
		"transport":          {resp: models.Response{ServerTimestamp: 11}, err: offline},
		"missing cursor":     {},
		"older cursor":       {resp: models.Response{ServerTimestamp: 9}},
		"missing ID":         {resp: models.Response{ServerTimestamp: 11, Tag: []models.Tag{{ID: "ok", User: 1}, {User: 1}}}},
		"missing budget tag": {resp: models.Response{ServerTimestamp: 11, Budget: []models.Budget{{User: 1, Date: "2025-03-01"}}}},
		"missing owner":      {resp: models.Response{ServerTimestamp: 11, Transaction: []models.Transaction{{ID: "a"}}}},
	} {
		t.Run(name, func(t *testing.T) {
			err := syncer.Pull(t.Context(), client, &store, "one")
			require.Error(t, err)
			if client.err != nil {
				require.ErrorIs(t, err, client.err)
			}
			cp, rows := store.Snapshot("one")
			require.Equal(t, syncer.Checkpoint{Found: true, ServerTimestamp: 10}, cp)
			require.Empty(t, rows)
		})
	}
}

type wrappedStore struct {
	syncer.Store
	wrap func(syncer.Tx) syncer.Tx
}

func (s wrappedStore) Update(ctx context.Context, ds string, from syncer.Checkpoint, apply func(syncer.Tx) error) error {
	return s.Store.Update(ctx, ds, from, func(tx syncer.Tx) error {
		return apply(s.wrap(tx))
	})
}

type rejectTag struct {
	syncer.Tx
	err error
}

func (tx rejectTag) Put(k syncer.Key, r syncer.Record) error {
	if k.Type == models.EntityTypeTag {
		return tx.err
	}
	return tx.Tx.Put(k, r)
}

func TestPullRollsBackUnsupportedRow(t *testing.T) {
	db := new(syncer.MemoryStore)
	unsupported := errors.New("unsupported entity")
	store := wrappedStore{db, func(tx syncer.Tx) syncer.Tx { return rejectTag{tx, unsupported} }}
	client := &fakeClient{resp: models.Response{
		ServerTimestamp: 11,
		Instrument:      []models.Instrument{{ID: 1}},
		Tag:             []models.Tag{{ID: "a", User: 1}},
	}}
	require.ErrorIs(t, syncer.Pull(t.Context(), client, store, "one"), unsupported)
	cp, rows := db.Snapshot("one")
	require.Zero(t, cp)
	require.Empty(t, rows)
}
