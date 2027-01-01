# ZenMoney SDK Examples

This directory contains examples demonstrating various use cases of the ZenMoney Go SDK.

## Structure

- `basic/` - Basic usage examples showing how to initialize the client and perform simple operations
- `configuration/` - Examples of different client configuration options
- `sync/` - Examples of different synchronization methods
- [`sqlite/`](sqlite/README.md) - Resume a sync from disk using two synthetic responses
- [`transaction/`](transaction/main.go) - Create, edit and remove an expense locally
- `error_handling/` - Examples of proper error handling patterns
- `budget/` - Examples of working with budgets
- `merchant/` - Examples of working with merchants

## Local transaction example

From the repository root, run the [transaction example](transaction/main.go).

```sh
go run ./examples/transaction
```

An in-memory HTTP transport handles every request. No token or network
access is needed. The example creates an expense with `CreateTransaction`,
then uses `Sync` to edit it, mark it deleted and finally remove it permanently.
Each step keeps the ID and uses the previous response's server cursor.

Setting `Deleted` to true keeps a marked transaction. A `models.Deletion`
instructs peers to remove it. Only use the last step when permanent removal
is intended.

## Local SQLite example

Run the [SQLite demo and its tests](sqlite/README.md) in the nested
module. It creates a temporary database and needs no API token.

```sh
cd examples/sqlite
go run .
go test -race ./...
```

## Running the API examples

Follow the [OAuth guide](../docs/oauth.md) to obtain an access token.
From the repository root, enter it at the hidden Bash prompt.
Supply only the token value. The SDK sets the request header.
The examples stop before making a request if `ZENMONEY_TOKEN` is missing.

```bash
read -rsp 'ZenMoney access token: ' ZENMONEY_TOKEN
echo
export ZENMONEY_TOKEN
go run ./examples/sync
unset ZENMONEY_TOKEN
```

[Sync](sync/main.go) prints counts and server timestamps. To try another
example, replace `sync` with `basic`, `budget`, `merchant`, `error_handling`
or `configuration`. The last one only constructs clients. Run examples
privately since some print financial data. Keep tokens and authorization
headers out of source files, logs and shared output.
