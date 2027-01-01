# Resuming a pull with SQLite

From the repository root, use Go 1.27 or later to run the example and
its tests. The SQLite driver is confined to this nested module. Its
`replace` directive builds the SDK from the checkout. The first build
may download Go modules. The demo uses synthetic responses and needs
no credentials or ZenMoney connection.

```sh
cd examples/sqlite
go run .
go test -race ./...
```

The root `go test ./...` skips nested modules. Run the test command
above from this directory after changing the example.

```text
Run 1  cursor=100 transaction=old
Run 2  cursor=200 transaction=new
```

Each run opens and closes the same temporary database. The first pull
creates an account, a tag and a transaction. The second resumes at 100,
renames the account, removes the old transaction and inserts the new one.
The tag survives even though the second response omits it. The program
removes its temporary directory on exit.

## Reusing the adapter

Open a SQLite database with `database/sql`, pass it to
[`sqlitestore.New(ctx, db)`](sqlitestore/store.go) and call
`syncer.Pull(ctx, client, store, dataset)`. Keep the database file and
dataset name stable across restarts. The application owns the connection
pool. Serialize pulls for a dataset and close the pool on shutdown.

The adapter checks the expected checkpoint inside a SQL transaction.
Every upsert, deletion and cursor write uses that transaction. The
[rollback test](main_test.go) injects a SQLite error on the cursor
update, reopens the file to verify the old snapshot, then retries from
the previous checkpoint. See the [storage contract](../../syncer/README.md)
for entity keys, pending edits and recovery.
