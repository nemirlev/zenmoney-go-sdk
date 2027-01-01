// Package sqlitestore implements syncer.Store using database/sql and SQLite.
package sqlitestore

import (
	"context"
	"database/sql"
	"errors"

	"github.com/nemirlev/zenmoney-go-sdk/v3/syncer"
)

// Store binds the sync tables to a caller-owned SQLite database.
type Store struct {
	db *sql.DB
}

var _ syncer.Store = (*Store)(nil)

// New creates any missing tables. The caller opens and closes db.
func New(ctx context.Context, db *sql.DB) (*Store, error) {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS checkpoints (
			dataset TEXT PRIMARY KEY NOT NULL,
			server_timestamp INTEGER NOT NULL
		);
		CREATE TABLE IF NOT EXISTS entities (
			dataset TEXT NOT NULL,
			kind TEXT NOT NULL,
			owner INTEGER NOT NULL,
			id TEXT NOT NULL,
			changed INTEGER NOT NULL,
			data BLOB,
			pending INTEGER NOT NULL,
			PRIMARY KEY (dataset, kind, owner, id)
		);`)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

type querier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func load(ctx context.Context, q querier, dataset string) (syncer.Checkpoint, error) {
	var seconds int64
	err := q.QueryRowContext(ctx,
		"SELECT server_timestamp FROM checkpoints WHERE dataset = ?", dataset).Scan(&seconds)
	if errors.Is(err, sql.ErrNoRows) {
		return syncer.Checkpoint{}, nil
	}
	if err != nil {
		return syncer.Checkpoint{}, err
	}
	return syncer.Checkpoint{Found: true, ServerTimestamp: seconds}, nil
}

// Load reads the most recently committed server timestamp.
func (s *Store) Load(ctx context.Context, dataset string) (syncer.Checkpoint, error) {
	return load(ctx, s.db, dataset)
}

// Update rechecks the checkpoint and applies all writes on one transaction.
func (s *Store) Update(ctx context.Context, dataset string, expected syncer.Checkpoint, apply func(syncer.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	current, err := load(ctx, tx, dataset)
	if err != nil {
		return err
	}
	if current != expected {
		return syncer.ErrStaleCheckpoint
	}
	if err := apply(&transaction{ctx: ctx, tx: tx, dataset: dataset}); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return tx.Commit()
}

type transaction struct {
	ctx     context.Context
	tx      *sql.Tx
	dataset string
}

func (t *transaction) Get(k syncer.Key) (syncer.Record, bool, error) {
	var row syncer.Record
	var data []byte
	err := t.tx.QueryRowContext(t.ctx, `
		SELECT changed, data, pending FROM entities
		WHERE dataset = ? AND kind = ? AND owner = ? AND id = ?`,
		t.dataset, k.Type, k.User, k.ID).Scan(&row.Changed, &data, &row.Pending)
	if errors.Is(err, sql.ErrNoRows) {
		return syncer.Record{}, false, nil
	}
	if err != nil {
		return syncer.Record{}, false, err
	}
	row.Data = data
	return row, true, nil
}

func (t *transaction) Put(k syncer.Key, row syncer.Record) error {
	_, err := t.tx.ExecContext(t.ctx, `
		INSERT INTO entities (dataset, kind, owner, id, changed, data, pending)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (dataset, kind, owner, id) DO UPDATE SET
			changed = excluded.changed, data = excluded.data, pending = excluded.pending`,
		t.dataset, k.Type, k.User, k.ID, row.Changed, []byte(row.Data), row.Pending)
	return err
}

func (t *transaction) Delete(k syncer.Key) error {
	_, err := t.tx.ExecContext(t.ctx, `
		DELETE FROM entities WHERE dataset = ? AND kind = ? AND owner = ? AND id = ?`,
		t.dataset, k.Type, k.User, k.ID)
	return err
}

func (t *transaction) SetCursor(seconds int64) error {
	_, err := t.tx.ExecContext(t.ctx, `
		INSERT INTO checkpoints (dataset, server_timestamp) VALUES (?, ?)
		ON CONFLICT (dataset) DO UPDATE SET server_timestamp = excluded.server_timestamp`,
		t.dataset, seconds)
	return err
}
