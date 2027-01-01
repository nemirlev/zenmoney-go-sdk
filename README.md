# ZenMoney Go SDK

[Русская версия](README.ru.md)

[![Go Reference](https://pkg.go.dev/badge/github.com/nemirlev/zenmoney-go-sdk/v4.svg)](https://pkg.go.dev/github.com/nemirlev/zenmoney-go-sdk/v4)
[![Build and Test](https://img.shields.io/github/actions/workflow/status/nemirlev/zenmoney-go-sdk/test.yml?branch=main)](https://github.com/nemirlev/zenmoney-go-sdk/actions/workflows/test.yml)
![GitHub License](https://img.shields.io/github/license/nemirlev/zenmoney-go-sdk)
![GitHub go.mod Go version (subdirectory of monorepo)](https://img.shields.io/github/go-mod/go-version/nemirlev/zenmoney-go-sdk)
![GitHub tag (latest SemVer)](https://img.shields.io/github/v/tag/nemirlev/zenmoney-go-sdk)
[![codecov](https://codecov.io/gh/nemirlev/zenmoney-go-sdk/graph/badge.svg?token=J2S3N967Q7)](https://codecov.io/gh/nemirlev/zenmoney-go-sdk)

A robust and easy-to-use Go SDK for interacting with the ZenMoney API. This SDK provides a type-safe way to work with
ZenMoney's financial data synchronization API, including accounts, transactions, budgets, and more.

**Upgrading from v3?** Follow the [v4 migration guide](docs/migrating-to-v4.md)
for the new import path, exact decimal amounts and nullable fields.

## Features

- 🚀 Easy-to-use, idiomatic Go API
- 🔒 Built-in retry mechanism with configurable policies
- 🔎 Optional structured diagnostics with `log/slog`
- 💪 Full type safety for all ZenMoney entities
- 🛡️ Comprehensive error handling
- ⚡ Support for all ZenMoney API operations
- 📚 Extensive documentation and examples

## Installation

This guide uses SDK `v4.0.0` and Go 1.27 or newer. Live requests require
a ZenMoney account. Run these commands in an empty directory. Skip the
first command if your project already has a `go.mod` file.

```sh
go mod init example.org/zenmoney-demo
go get github.com/nemirlev/zenmoney-go-sdk/v4@v4.0.0
```

## Quick Start

[Obtain a ZenMoney access token](docs/oauth.md) and enter the raw
`access_token` at the hidden Bash prompt. Keep it out of source files and logs.

```bash
read -rsp 'ZenMoney access token: ' ZENMONEY_TOKEN
echo
export ZENMONEY_TOKEN
```

Save the following program as `main.go` and run `go run .` in the same shell.
It downloads the full snapshot and prints only counts.

```go
package main

import (
	"context"
	"log"
	"os"
	"strings"

	"github.com/nemirlev/zenmoney-go-sdk/v4/api"
)

func main() {
	token := strings.TrimSpace(os.Getenv("ZENMONEY_TOKEN"))
	if token == "" {
		log.Fatal("Set ZENMONEY_TOKEN to your ZenMoney access token before running this program")
	}

	client, err := api.NewClient(token)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	// Perform full sync
	ctx := context.Background()
	resp, err := client.FullSync(ctx)
	if err != nil {
		log.Fatalf("Sync failed: %v", err)
	}

	log.Printf("Received %d accounts and %d transactions", len(resp.Account), len(resp.Transaction))
}
```

For the next read, pass the server cursor to `client.SyncSince(ctx, resp.Cursor())`.
See the [sync example](examples/sync/main.go) and its [run instructions](examples/README.md#running-the-api-examples)
for a complete program. In an application, [save the cursor with the changes](#incremental-sync-with-local-storage).
Run `unset ZENMONEY_TOKEN` when you finish.

## Configuration Options

Pass options after the `token` from the quick start when creating a client.

```go
client, err := api.NewClient(
    token,
    api.WithTimeout(45*time.Second),
    api.WithRetryPolicy(5, 2*time.Second),
    api.WithMaxResponseSize(128 << 20), // 128 MiB
)
```

`WithTimeout` limits the complete SDK operation, including retry waits. Retry
attempts are made only for transport errors; HTTP responses are returned as
typed API errors.

Successful response bodies are limited to 64 MiB by default. Use
`WithMaxResponseSize` when a full synchronization is expected to be larger.

### Exponential backoff

The default is three transport retries with a fixed one-second delay. To
spread retries across clients, use `api.WithExponentialBackoff(4, 200*time.Millisecond, time.Second)`.
After the initial request this allows four retries with uniformly randomized
waits of 100–200 ms, 200–400 ms, 400–800 ms and 500–1,000 ms. The delay
ceiling doubles until it reaches the cap. The base must be positive and
the cap must be at least the base. Cancellation and the SDK deadline stop
the wait. The last of `WithRetryPolicy` and `WithExponentialBackoff` wins.

### Retrying sync writes

By default, the SDK retries transport failures up to three times after the first
attempt, including writes. A connection can fail after ZenMoney has applied
the changes. To avoid replaying a write, configure the client like this.

```go
client, err := api.NewClient(token,
    api.WithRetryPolicy(3, time.Second),
    api.WithWriteRetries(false),
)
```

With this setting the SDK makes one attempt for any `Sync` containing changes
or deletions, even alongside `forceFetch`. Pulls, standalone `forceFetch` and
suggestions still follow the configured retry policy. The options work in either
order. A custom HTTP transport may have its own retries.

If a write has an uncertain outcome, keep the last confirmed cursor. Pull
changes with `SyncSince` from that cursor and match the affected IDs and
deletions against the intended changes. Save the reconciled state and its
cursor together. Resubmit only changes you can confirm are still missing.

### Structured diagnostics

Diagnostics are disabled by default. Pass a standard `slog.Logger` to inspect
request timing, status codes, request IDs, and transport retries:

```go
logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
    Level: slog.LevelDebug,
}))

client, err := api.NewClient(
    token,
    api.WithLogger(logger),
)
```

The logger's handler controls levels, formatting, and output. The SDK never logs
authorization headers or request and response bodies. `DEBUG` records describe
request starts and outcomes; `WARN` records describe scheduled retries.

## Available Operations

- Full synchronization
- Incremental synchronization from a specific timestamp
- Force sync specific entities from a known server timestamp
- Custom sync with specific parameters
- Create a single transaction using a known sync cursor
- Suggestions for categories and operation merchants

### Incremental sync with local storage

Use the optional [syncer package](syncer/README.md) to commit changes
and the server cursor together. Call `Pull` once per refresh. The first
call uses `FullSync` and later calls use `SyncSince`.

```go
var store syncer.MemoryStore
if err := syncer.Pull(ctx, client, &store, "family"); err != nil {
    return err
}
checkpoint, rows := store.Snapshot("family")
log.Printf("Stored %d rows through %d", len(rows), checkpoint.ServerTimestamp)
```

Reuse the store for subsequent calls. The [SQLite example](examples/sqlite/README.md)
shows how to implement a durable `syncer.Store` and resume after a restart.

### Creating a transaction

Use the user, account and instrument IDs from your synced data. The local
constructors `models.NewExpense`, `models.NewIncome` and `models.NewTransfer`
generate one UUID per call. Save the transaction before submitting it so you
can reconcile the same ID after a failure.

```go
tx, err := models.NewExpense(userID, accountID, instrumentID, models.MustParseAmount("4.50"),
    models.WithPayee("Cafe"), models.WithTags(tagID))
if err != nil {
    return err
}
resp, err := client.CreateTransaction(ctx, lastCommitted.ServerTimestamp, tx)
if err != nil {
    return err
}
```

Use `models.ParseAmount` and check its error for amounts entered by users.
`MustParseAmount` is for known literals. Amounts serialize as JSON numbers.

`CreateTransaction` requires a positive cursor and runs `tx.ValidateForWrite()`
before dispatch. You can also call this check explicitly before a custom
`Sync`. The low-level method continues to accept other transaction shapes.

A successful diff may include a competing edit or deletion. Look for
`tx.ID` in `resp.Transaction` and in `resp.Deletion` entries whose object is
`transaction`. Compare the returned version's `Changed`, `Deleted` and field
values with the intended write. Resolve conflicts and apply all other
changes before saving `resp.ServerTimestamp` with the updated state.
After a transport failure, [reconcile from the previous cursor](#retrying-sync-writes)
before resubmitting the same transaction.

### Streaming transactions

For large accounts, `SyncTransactions` accepts the same `models.Request` as
`Sync`. Set `ServerTimestamp` to zero for a full sync or supply the last
confirmed cursor for an incremental sync. This example counts transactions
without keeping them in memory.

```go
var count int
resp, err := client.SyncTransactions(ctx, models.Request{
    CurrentClientTimestamp: time.Now().Unix(),
}, func(ctx context.Context, tx models.Transaction) error {
    count++
    return nil
})
if err != nil {
    return err
}
log.Printf("Received %d transactions and %d deletions", count, len(resp.Deletion))
```

The SDK calls the handler synchronously in response order. You can retain
individual transactions. Use the callback context for blocking work so the
SDK deadline and caller cancellation can interrupt it. Returning an error
stops delivery and propagates that error. The response size limit still
applies to the entire body.

**Treat deliveries as provisional.** A later row, the cursor or the end of
the response may be invalid. Errors return an empty response, including
when some rows were already delivered. Stage rows until success or make
replays safe. On success, `resp.Transaction` is nil. The other entities
and deletions are held in memory and returned with `resp.ServerTimestamp`.
Commit the rows, remaining changes and cursor together.

### Partial suggestions

Use `SuggestPartial` or `SuggestPartialBatch` with `models.SuggestRequest` to
send only selected transaction fields. Nil fields are omitted. Use pointers
for explicit zero values and `[]string{}` for an empty tag list.

```go
suggestion, err := client.SuggestPartial(ctx, models.SuggestRequest{
    Payee: new("Coffee shop"),
})
```

This sends only `{"payee":"Coffee shop"}`. Use `suggestion.Tag.Get()` to
check for returned tags. `Suggest`, `SuggestBatch` and sync writes send
`models.Transaction` records with all required fields. Optional fields
preserve the distinction between absent, null and explicitly set values.

## Error Handling

The SDK provides structured error types for better error handling:

```go
if err != nil {
    var apiErr *api.Error
    if errors.As(err, &apiErr) {
        switch apiErr.Code {
        case api.ErrInvalidToken:
            // Renew credentials and rebuild the client before retrying a read
        case api.ErrInvalidRequest:
            // Check the request or client configuration
        case api.ErrInvalidResponse:
            // Keep the previous state and inspect the request ID
        case api.ErrRateLimit:
            // Respect the API rate limit
        case api.ErrServerError:
            // Handle server error
        case api.ErrNetworkError:
            // Handle network error
        case api.ErrResponseTooLarge:
            // Raise the configured response limit if the payload is expected
        }
    }
}
```

**Migrating v3 callers.** Earlier v3 versions reported malformed JSON and
unexpected field types in successful responses as `ErrInvalidRequest`.
`Sync`, `Suggest` and `SuggestBatch` now return `ErrInvalidResponse` with
`StatusCode` and `RequestID`. Request encoding failures still return
`ErrInvalidRequest` before dispatch. Use `errors.As` to inspect the underlying
JSON error. Its text may contain private data, so log only the SDK error.

HTTP error responses also expose `StatusCode`, `RequestID`, `BodySnippet`, and
`BodyTruncated`. The response body fragment is limited to 8 KiB and is not
included in the error string.

For HTTP 429, `apiErr.RetryAfter` points to the suggested delay from either
delta seconds or an HTTP date. Zero means the wait has elapsed or the server
explicitly sent zero. A missing, invalid, repeated or out-of-range header
leaves it nil. The SDK returns the error immediately. See the
[read-only retry example](api/example_test.go) for a single retry that
respects cancellation and an overall caller deadline.

## Examples

Check out the [examples](./examples) directory for more detailed usage examples:

- [Basic usage](examples/basic/main.go)
- [Configuration options](examples/configuration/main.go)
- [Sync operations](examples/sync/main.go)
- [Create, edit and remove a transaction locally](examples/README.md#local-transaction-example)
- [Error handling](examples/error_handling/main.go)
- [Working with budgets](examples/budget/main.go)
- [Working with merchants](examples/merchant/main.go)

## API Documentation

For detailed API documentation, visit
the [Go package documentation](https://pkg.go.dev/github.com/nemirlev/zenmoney-go-sdk/v4).

For ZenMoney API documentation, visit
the [official API documentation](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API).

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

See the [release guide](docs/releases.md) for CI checks, compatibility rules and publishing steps.

### Updating the diff fixture

`example.json` is a synthetic sample used by `TestResponseMatchesTrackedDiffFixture`.
Keep raw exports and ID mappings outside the repository. Never paste source
values into issues, pull requests, test output or snapshots.

1. Replace logins, email addresses, names, URLs, free text, bank identifiers,
   amounts and dates locally. Use reserved domains such as `example.org`.
2. Map each distinct ID to a synthetic ID of the same format. Reuse it for
   every reference, including IDs in arrays. A partial diff can reference
   entities outside the sample. Keep those references distinct.
3. Compare the two samples locally by JSON path, type, array length, null
   position and groups of paths sharing an ID. Preserve missing keys,
   non-ASCII text, decimal precision, zeros and timestamps beyond 32 bits.
4. Review the sanitized file for remaining private data, then run
   `go test ./models` before staging it.

### Benchmarking full sync

Run the benchmark from the repository root.

```sh
go test -run '^$' -bench FullSync -benchmem ./api
```

The benchmark generates deterministic responses with 1,000, 10,000 and
100,000 transactions (686,526, 6,872,046 and 68,720,046 bytes respectively).
Each iteration calls `FullSync` or `SyncTransactions` with a fresh in-memory
body and a 128 MiB limit, then checks the row count and cursor. Payload
generation is excluded from the timing. The streaming callback counts rows
without retaining them.

One v4 run with Go 1.27.5 on an Apple M4 Max gave the following results.
Allocated bytes are cumulative per operation. Peak memory depends on what
the callback retains and on the size of the other entities.

| Transactions | FullSync MB/op | Streaming MB/op | FullSync ms/op | Streaming ms/op |
| ---: | ---: | ---: | ---: | ---: |
| 1,000 | 3.69 | 0.36 | 2.94 | 3.17 |
| 10,000 | 45.89 | 3.46 | 28.27 | 32.14 |
| 100,000 | 507.65 | 34.42 | 293.16 | 325.83 |

Compare results on the same machine and Go version. Streaming used fewer
bytes in this run and took more time per operation.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- Thanks to the ZenMoney team for providing the API
- Inspired by other excellent Go SDKs in the community
