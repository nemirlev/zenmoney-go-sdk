# Migrating from v3 to v4

## Upgrade imports

Use Go 1.27 or newer. Replace `github.com/nemirlev/zenmoney-go-sdk/v3`
with `github.com/nemirlev/zenmoney-go-sdk/v4` in imports, including
`api`, `models`, `errors` and `syncer`. Update any module replacements too.

```sh
go get github.com/nemirlev/zenmoney-go-sdk/v4@v4.0.0
go mod tidy
go test ./...
```

v3 and v4 can coexist in one program, but their Go types are distinct.
The ZenMoney HTTP API is still v8. Authentication and cursors have not changed.

## Pass decimal amounts

Use decimal text from the original source. Amounts represent major units
and still travel as JSON numbers. The [amount guide](v4-amounts.md) lists
affected fields, numeric bounds, rounding rules and float64 conversion limits.

```go
// v3 used models.NewExpense(userID, accountID, instrumentID, 4.50).
amount, err := models.ParseAmount("4.50")
if err != nil {
    return err
}
tx, err := models.NewExpense(userID, accountID, instrumentID, amount)
if err != nil {
    return err
}
tx.Outcome, err = tx.Outcome.Add(models.MustParseAmount("0.75"))
if err != nil {
    return err
}
fmt.Println(tx.Outcome) // 5.25
```

Use `Amount{}` for zero and `MustParseAmount` only for known literals.
Replace arithmetic operators with `Add` and `Sub`, and comparisons with
`Cmp`, `Sign` or `IsZero`. Only combine values in the same instrument.
`Round(places)` is explicit. Use `String()` or `%s` for display and add
currency-specific padding in the UI. Both transfer legs take Amount.
Exchange rates remain float64.

## Preserve field presence

Check the [field list](v4-fields.md) when updating struct literals. For
example, `Account.Balance` changes from `*float64` to `Field[Amount]`.

```go
if balance, ok := account.Balance.Get(); ok {
    fmt.Println(balance) // includes zero
} else if account.Balance.IsNull() {
    fmt.Println("null balance")
} else {
    fmt.Println("balance absent")
}
```

| Intent | Example |
| --- | --- |
| Leave a key absent | Leave the field at its zero value, or assign `models.Field[string]{}` to `tx.Payee` |
| Send null | `tx.Payee = models.Null[string]()` |
| Set an empty value | `tx.Payee = models.Value("")` |
| Send an empty array | `tx.Tag = models.Value([]string{})` |
| Supply a partial hint | `models.SuggestRequest{Outcome: new(amount)}` |

For a new transaction the constructors initialize nullable schema members
to null unless supplied. `WithTags()` sets an empty list. When creating a
user category, explicitly set `StaticID: models.Null[string]()` and supply
the other required members, including nulls. For edits, decode into a fresh
record before changing individual fields. Preserve the ID, advance `Changed`
and reconcile the resulting diff. An absent key has no implied patch semantics.

## Local data and sync

Decode original stored JSON directly into v4 types. A previous v3 re-encode
may already have rounded amounts, discarded transaction MCC or turned a
missing field into a zero or null. If the distinction matters, reconcile
pending local edits first and fetch a fresh snapshot into a separate dataset.
Keep the old data and cursor until the replacement commits successfully.

Budget keys still encode `[date, tag]`. Set `Tag: models.Null[string]()` for
uncategorized operations. A missing tag now fails `syncer.Pull` before the
cursor advances. The all-zero UUID continues to identify a monthly total.

## Sync cost

To compare releases, run this from each checkout.

```sh
go test ./api -run '^$' -bench '^BenchmarkFullSync(Stream)?$/^10000$' -benchtime=3x -benchmem
```

One Go 1.27.5 darwin/arm64 run with 10,000 synthetic transactions and the
same 6,872,046-byte JSON payload on both versions gave the following results.
Bytes are total allocations per operation. Timings vary with the machine.

| Method | v3.4.1 | v4.0.0 |
| --- | --- | --- |
| FullSync | 20 ms, 29.2 MB | 30 ms, 45.9 MB |
| SyncTransactions | 22 ms, 1.9 MB | 31 ms, 3.5 MB |

Use [streaming](../README.md#streaming-transactions) for large histories when
you can process rows incrementally. Commit only after the whole request succeeds.
