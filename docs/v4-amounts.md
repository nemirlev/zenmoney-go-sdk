# Exact amounts in v4

Use an SDK-owned, immutable `models.Amount` with a finite decimal value and a
useful zero value. Parse the JSON number directly and emit an unquoted number.
Preserve the value across a read and write, even if the spelling changes
(`19.90` → `19.9`). The [API](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#transaction)
describes doubles, so the SDK cannot restore precision lost at the server or
promise exact arithmetic there. This decision leaves v3 unchanged.

## Evidence

Run the [prototype](../internal/v4model/amount_test.go) from the repository root.

```sh
go test ./internal/v4model -run Amount -bench Amount -benchmem
```

| Input in major units | v3 float64 re-encoded | int64 minor units | Decimal re-encoded |
| --- | --- | --- | --- |
| JPY 1250 | 1250 | 1250 | 1250 |
| USD 19.90 | 19.9 | 1990 | 19.9 |
| KWD 2.345 | 2.345 | 2345 | 2.345 |
| 1e-8 at eight places | 1e-8 | 1 | 0.00000001 |
| 1.005 at two places | 1.005 | inexact | 1.005 |
| 90071992547409.93 at two places | 90071992547409.94 | 9007199254740993 | 90071992547409.93 |
| 92233720368547758.08 at two places | 92233720368547760 | overflow | 92233720368547758.08 |

* Binary64 uses eight bytes, supports Go operators and often prints the
  original decimal. Adding 0.10 ten thousand times misses 1000. Integers
  above 2⁵³ can also lose units.
* Scaled integers also take eight bytes and give exactly 100000 cents in that
  sum. Each instrument needs a known scale. The instrument model supplies no
  such field. A universal scale of eight places reduces the positive ceiling
  to 92233720368.54775807. Conversion and arithmetic need overflow checks.
* Decimal addition gives exactly 1000 without consulting a currency table.
  The reference codec uses standard-library `math/big.Rat` for correctness.
  One Go 1.27.5 darwin/arm64 run for decoding and encoding `12345.67` took
  550 ns and 408 B (26 allocations) versus 158 ns and 8 B (one allocation)
  for float64. This measures a single number. Keep a compact decimal string
  on the sync path and defer big-number work to arithmetic. No new module
  dependency or third-party type in the public API is needed.

## Scope and rounding

Apply Amount to account `balance`, `startBalance`, `creditLimit`, budget,
reminder, reminder marker and transaction `income` and `outcome`, transaction
`opIncome` and `opOutcome`, and their suggestion and constructor inputs.
Keep each transfer leg in its own instrument. Only add values in the same
instrument. Exchange rates (`Instrument.Rate`), interest percentages and
coordinates remain float64. Never silently derive one transfer leg from a rate.

Never round while decoding, adding or encoding. At an explicit settlement
boundary choose the instrument's scale and round once to nearest, ties away
from zero (±1.005 → ±1.01 at two places). This is an SDK choice, not a claim
about server rounding. Reject unsupported precision or overflow. A repeating
quotient such as 1/3 requires an explicit rounding decision before encoding.
The prototype bounds token length and exponent before allocating big numbers.
In v4 enforce limits on the expanded result too and exercise both boundaries.

A pointer balance distinguishes `null` from zero but turns a missing key into
`null`. Pair Amount with the presence tracking in [#61](https://github.com/nemirlev/zenmoney-go-sdk/issues/61)
for nullable fields. A required amount must reject JSON `null`.

## Migration and implementation

In v3 a caller could pass `19.90` directly to `models.NewExpense`. The
proposed v4 call parses the original text at the application boundary.

```go
amount, err := models.ParseAmount("19.90")
if err != nil {
    return err
}
tx, err := models.NewExpense(userID, accountID, instrumentID, amount)
```

For an existing v3 value, use
`models.ParseAmount(strconv.FormatFloat(old.Outcome, 'f', -1, 64))` as a
best-effort bridge. Prefer re-reading original JSON or decimal database text
when precision matters. Persist amounts as decimal text or exact numeric
columns. Replace comparisons with zero with `amount.IsZero()` or `amount.Sign()`.

Land the codec, arithmetic, validation, transaction helpers, examples and
module path together in the [major release](releases.md#compatibility).
Check full-sync costs, malformed numeric input and migration of saved records
before publishing. Keep the v3 tags available for callers that need more time.
