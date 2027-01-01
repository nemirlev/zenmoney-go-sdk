# Local sync storage

Use a separate dataset name for each synchronized account or family.
Keep that name stable across restarts. The optional `syncer` package depends
only on the standard library and SDK models. The HTTP client knows nothing
about your database.

## Writing a Store adapter

1. Index checkpoints by dataset and rows by (dataset, type, user, ID).
   Return a zero `Checkpoint` from `Load` when the checkpoint is absent.
   Propagate read errors so a failed read cannot trigger a full sync.
2. In `Update`, start a write transaction. Compare the stored checkpoint
   with `expected`, including `Found`. Serialize writers or use equivalent
   isolation to prevent concurrent changes between the check and commit.
   Return `ErrStaleCheckpoint` on a mismatch.
3. Bind every `Tx` operation to that transaction and dataset. Upsert
   complete records by key. Missing rows are a successful delete. Copy
   retained JSON bytes and return independent bytes on reads.
4. Call the callback once. On success, check the context and commit all
   edits together. Roll back on any error or cancellation. Wrap errors
   with `%w` so the application can identify their cause.

`MemoryStore` demonstrates these rules and provides `Snapshot` for tests.
Its zero value starts empty. Use durable storage for recovery across
process restarts.
