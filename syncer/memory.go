package syncer

import (
	"bytes"
	"context"
	"maps"
	"sync"
)

// MemoryStore is a concurrency-safe in-memory Store for tests and examples.
// Its zero value is ready for use. It copies a dataset on each update.
type MemoryStore struct {
	mu       sync.Mutex
	datasets map[string]memoryTx
}

type memoryTx struct {
	checkpoint Checkpoint
	rows       map[Key]Record
}

// Load reads the last committed checkpoint for dataset.
func (s *MemoryStore) Load(ctx context.Context, dataset string) (Checkpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Checkpoint{}, err
	}
	return s.datasets[dataset].checkpoint, nil
}

// Update stages changes in a private map. Stored Data slices are immutable
// within the store, so unchanged rows can share their backing arrays.
func (s *MemoryStore) Update(ctx context.Context, dataset string, expected Checkpoint, apply func(Tx) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	tx := s.datasets[dataset]
	if tx.checkpoint != expected {
		return ErrStaleCheckpoint
	}
	tx.rows = maps.Clone(tx.rows)
	if tx.rows == nil {
		tx.rows = make(map[Key]Record)
	}
	if err := apply(&tx); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.datasets == nil {
		s.datasets = make(map[string]memoryTx)
	}
	s.datasets[dataset] = tx
	return nil
}

// Snapshot returns independent copies of the committed checkpoint and rows.
func (s *MemoryStore) Snapshot(dataset string) (Checkpoint, map[Key]Record) {
	s.mu.Lock()
	defer s.mu.Unlock()
	tx := s.datasets[dataset]
	rows := make(map[Key]Record, len(tx.rows))
	for key, row := range tx.rows {
		row.Data = bytes.Clone(row.Data)
		rows[key] = row
	}
	return tx.checkpoint, rows
}

func (tx *memoryTx) Get(key Key) (Record, bool, error) {
	row, ok := tx.rows[key]
	row.Data = bytes.Clone(row.Data)
	return row, ok, nil
}

func (tx *memoryTx) Put(key Key, row Record) error {
	row.Data = bytes.Clone(row.Data)
	tx.rows[key] = row
	return nil
}

func (tx *memoryTx) Delete(key Key) error {
	delete(tx.rows, key)
	return nil
}

func (tx *memoryTx) SetCursor(seconds int64) error {
	tx.checkpoint = Checkpoint{ServerTimestamp: seconds, Found: true}
	return nil
}
