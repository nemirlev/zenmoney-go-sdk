# Local sync storage

Use a separate dataset name for each synchronized account or family.
Keep that name stable across restarts. The optional `syncer` package depends
only on the standard library and SDK models. The HTTP client knows nothing
about your database.

## Pulling changes

Call `syncer.Pull(ctx, client, store, dataset)` with an `*api.Client`.
Serialize pulls for each dataset, including across processes. Two
responses can share a timestamp. The checkpoint comparison detects a
different cursor but cannot distinguish two writes at the same second.

The first request fetches a full snapshot. Later calls fetch only changes
since the last committed response. Rows absent from a diff stay in place.
System entities have user zero and decimal IDs. Budgets use the JSON
encoding of `[date, tag]` as their ID. An explicit `null` tag identifies
uncategorized operations. An omitted tag leaves the key incomplete, so the
pull fails without advancing the cursor. Decode each record's `Data` into
a fresh SDK model.

The SDK timeout covers the request. Pass a context with a deadline to
bound storage operations too. A missing, nonpositive or regressing server
timestamp fails the pull. An empty diff can still advance the cursor.

## Deletions

Store transactions with `Deleted == true` and reminder markers with
`State == "deleted"` as complete rows. Exclude these rows from active
views. A later update can restore them.

Apply entity updates first, then [permanent deletions](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#diff-object).
For the same key a permanent deletion wins. Match the dataset, object
type, user and ID exactly. Removing an absent row succeeds. Only accounts,
tags, merchants, reminders, reminder markers and transactions have user
IDs and object IDs for permanent deletion. An unknown or incomplete key
aborts the whole pull.

## Pending local edits

Use `Store.Update` to save a local edit under its original key without
changing the checkpoint. Set `Record.Pending`, store the JSON model in
`Data` and copy its Unix `changed` value to `Changed`. For a pending
permanent removal, store nil data with the deletion stamp. Pull only
downloads changes. Uploading and acknowledging edits is up to the caller.

For each matching key, a pending edit competes with the remote
`changed` value or permanent deletion `stamp`. When the diff also
updates a permanently deleted key, compare only the final deletion
with the pending edit. The last deletion entry supplies its stamp.

| Versions | Result |
| --- | --- |
| No pending edit | Apply the server change |
| Both positive, local newer | Retain the pending edit |
| Both positive, remote newer | Replace the edit or remove the row |
| Equal or either nonpositive | Keep byte-identical data pending, otherwise abort with a conflict |

Use `errors.As(err, &conflict)` with `var conflict *syncer.ConflictError`
to inspect the key and both records. Keep their contents private. The
entire pull rolled back. To accept the server version, start a new
`Update`, confirm that the local edit still matches `conflict.Local`,
then put `conflict.Remote` or delete the key if its data is nil.
Alternatively save a reconciled pending edit with its new change time.
Leave the checkpoint unchanged and call `Pull` again. See the
[resolution test](conflict_test.go) for a single-writer example.

## Recovery after interruption

On cancellation, a failed request or a storage error, stop processing
the response. Keep the durable store intact. After fixing the cause,
reopen the same dataset and call `Pull` with a fresh context. It loads
the last committed checkpoint. This also handles a crash just after
commit, when the caller never saw the successful return.

Never save the failed response's timestamp separately. A rollback must
leave the old cursor and all old rows together. Replaying a diff upserts
the same keys and removes already missing rows safely. The
[recovery tests](recovery_test.go) exercise failures before and after
staging the cursor, during writes and deletions, and on cancellation.

## Writing a Store adapter

1. Index checkpoints by dataset and rows by (dataset, type, user, ID).
   Return a zero `Checkpoint` from `Load` when the checkpoint is absent.
   Propagate read errors so a failed read cannot trigger a full sync.
2. In `Update`, start a write transaction. Compare the stored checkpoint
   with `expected`, including `Found`. Serialize writers or use equivalent
   isolation to prevent concurrent changes between the check and commit.
   Return `ErrStaleCheckpoint` on a mismatch.
3. Bind every `Tx` operation to that transaction and dataset. Upsert
   complete records by key, including pending flags and nil data for
   pending removals. Missing rows are a successful delete. Copy
   retained JSON bytes and return independent bytes on reads.
4. Call the callback once. On success, check the context and commit all
   edits together. Roll back on any error or cancellation. Wrap errors
   with `%w` so the application can identify their cause.

`MemoryStore` demonstrates these rules and provides `Snapshot` for tests.
Its zero value starts empty. Use durable storage for recovery across
process restarts.
