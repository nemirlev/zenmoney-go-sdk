# Field presence in v4

A diff edit must preserve every other **modeled** field of a complete record.
Use a value field `Field[T]` with the JSON option `omitzero` wherever absence
or null has meaning. Leave required fields such as transaction IDs, dates,
`deleted`, `income` and `outcome` as ordinary values. A required zero must be
sent. A missing required key is an incomplete record, not a patch instruction.
Unknown keys are outside this guarantee.

## Transaction audit

The [transaction schema](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#transaction),
[tracked diff](../example.json) and [v3 round trips](../models/transaction_json_test.go)
cover different cases. The fixture has a deleted record with a null
`outcomeAccount`, zero operational amounts, null operational instruments,
null tags and a false hold. It lacks a transaction MCC. Synthetic inputs expose
losses hidden by that combination.

| Transaction keys for Field | v3 behavior and v4 write considerations |
| --- | --- |
| `payee`, `originalPayee`, `hold`, `opIncome`, `opOutcome` | Missing and null become empty text, false or zero. Preserve the difference. Keep each operational amount paired with its instrument. |
| `comment`, `merchant`, `reminderMarker`, `opIncomeInstrument`, `opOutcomeInstrument`, `latitude`, `longitude`, `tag` | Nil pointers and slices emit null for absent keys. Empty lists, empty strings and zero coordinates are values. |
| `mcc` | v3 drops it entirely. Model the nullable transaction code separately from Merchant.MCC. |
| `outcomeAccount` | Nullable in the fixture despite the documented account requirement. Preserve it on read. Require two nonblank accounts for live writes. |
| `source`, `viewed`, `qrCode`, `incomeBankID`, `outcomeBankID` | SDK/fixture extensions outside the published schema. Preserve presence without inventing defaults or assuming the server accepts null. |

## Other editable entities

The [entity definitions](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#account)
mark nullable properties with a question mark or describe conditional
requirements. The last column also covers SDK extensions absent from those
definitions. Re-encoding the full fixture through v3 adds exactly two keys,
`tag.archive: false` and `merchant.mcc: null`.

| Entity | Nullable or conditional fields for Field | Semantics and additional fields for Field |
| --- | --- | --- |
| Account | `role`, `instrument`, `company`, `syncID`, `balance`, `startBalance`, `creditLimit`, `savings`, `capitalization`, `percent`, `startDate`, `endDateOffset`, `endDateOffsetInterval`, `payoffStep`, `payoffInterval` | Zero balance differs from unknown. Loan and deposit terms depend on type. Preserve `private` and `balanceCorrectionType` when supplied. |
| Tag | `parent`, `icon`, `picture`, `color`, `required` | Null required counts as mandatory, false does not. Track `archive` and `staticId`. For a user category send explicit null for staticId ([#26](https://github.com/nemirlev/zenmoney-go-sdk/issues/26)). |
| Merchant | — | Track `mcc` even though the fixture omits it. |
| Budget | `tag` | Null means uncategorized, the all-zero UUID means the monthly total. An absent tag cannot identify a budget. Keep zero amounts and false locks, which can delete a budget. Track `isIncomeForecast` and `isOutcomeForecast`. |
| Reminder | `tag`, `merchant`, `payee`, `comment`, `interval`, `step`, `points`, `endDate` | Null interval means no recurrence. Null end date means no end. v3 turns null step into zero. |
| ReminderMarker | `tag`, `merchant`, `payee`, `comment` | v3 turns null comment into empty text. Track `isForecast`. |

Read-only system entities and the diff envelope are outside this change.
The field list defines what to preserve. It does not establish that a server
accepts every state when creating an entity.

## Contract and migration

| Go expression | JSON member | Read |
| --- | --- | --- |
| `models.Field[bool]{}` | absent | `!f.IsSet()` |
| `models.Null[bool]()` | `"hold":null` | `f.IsNull()` |
| `models.Value(false)` | `"hold":false` | `v, ok := f.Get()` yields false, true |

Decode each record into a fresh value. Go leaves fields untouched for missing
keys when reusing an existing destination. For a [diff](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#diff)
write, edit the fetched record, advance `Changed` and validate required fields.
Set explicit nulls where the server requires them on creation. Omitting a key
does not guarantee that the server retains its old value.

```go
// v3
tx.Comment = new("edited")
tx.Tag = []string{}

// v4, after decoding the same original record
tx.Comment = models.Value("edited")
tx.Tag = models.Value([]string{}) // explicit empty list
tx.Payee = models.Null[string]()  // intentional null
if hold, ok := tx.Hold.Get(); ok && hold {
    // The transaction is on hold.
}
```

A v3 nil pointer cannot tell you whether the original key was absent.
Re-read the original JSON when possible. Otherwise decide explicitly per
field. Avoid bulk converting nil to a clear operation.

[Suggest](https://github.com/zenmoney/ZenPlugins/wiki/ZenMoney-API#suggest)
accepts a subset and can return a partial transaction. Keep `SuggestRequest`
as a separate input for `SuggestPartial` and `SuggestPartialBatch`. Nil omits a
hint. Non-nil pointers and non-nil empty tag slices send explicit values.
Never use a suggestion response as a complete diff write. Merge selected
hints into the original record instead.

## Verification and rollout

Run `go test ./models ./internal/v4model` for the
[prototype](../internal/v4model/field_test.go). It overlays representative
fields on the tracked transaction, edits only the comment and compares every
JSON member for four input states. It also checks the other six entities.

For the major release, move the wrapper into models, apply it to the listed
fields, add transaction MCC and use [Amount](v4-amounts.md) for monetary
values. Update constructors, validation, budget identity in syncer, examples
and tests together. Verify the fixture and synthetic records against the
public v4 models. Keep all incompatible declarations out of v3.
