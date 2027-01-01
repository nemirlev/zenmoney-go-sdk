# Changelog

## [4.0.0](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.4.1...v4.0.0) (2027-01-01)

### ⚠ BREAKING CHANGES

* Switch all SDK imports to `github.com/nemirlev/zenmoney-go-sdk/v4`. See the [v4 migration guide](https://github.com/nemirlev/zenmoney-go-sdk/blob/v4.0.0/docs/migrating-to-v4.md) for updated examples and sync costs.
* Use `models.Amount` for balances, budgets, transaction and reminder amounts, transfer legs and amount hints. Parse decimal text with `models.ParseAmount`. JSON amounts remain unquoted numbers. Rates remain float64.
* Use `models.Field[T]` on [nullable and optional fields](https://github.com/nemirlev/zenmoney-go-sdk/blob/v4.0.0/docs/v4-fields.md). Set values with `models.Value`, send null with `models.Null[T]()` and read with `Get`. A zero Field omits the key. Include explicit nulls when creating a category. Transaction MCC is now preserved.
* Supply an explicit budget tag or `models.Null[string]()` for uncategorized operations. `syncer.Pull` rejects omitted budget tags to avoid overwriting the wrong record.

### 📚 Documentation

* define lossless nullable fields for v4 ([#99](https://github.com/nemirlev/zenmoney-go-sdk/issues/99)) ([493d3a3](https://github.com/nemirlev/zenmoney-go-sdk/commit/493d3a3ccae9b836166bd15201f8dfd7238cd2c3)), closes [#61](https://github.com/nemirlev/zenmoney-go-sdk/issues/61)
* evaluate exact decimal amounts for v4 ([#97](https://github.com/nemirlev/zenmoney-go-sdk/issues/97)) ([288b894](https://github.com/nemirlev/zenmoney-go-sdk/commit/288b894007a8b2d9e7e20dc81713494d0023698e)), closes [#60](https://github.com/nemirlev/zenmoney-go-sdk/issues/60)

## [3.4.1](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.4.0...v3.4.1) (2027-01-01)


### 📚 Documentation

* add a Russian quick start and usage guide ([#96](https://github.com/nemirlev/zenmoney-go-sdk/issues/96)) ([c198508](https://github.com/nemirlev/zenmoney-go-sdk/commit/c1985085657a3391536ea0eed56a244efa2defb2)), closes [#59](https://github.com/nemirlev/zenmoney-go-sdk/issues/59)
* explain ZenMoney OAuth and token renewal ([#95](https://github.com/nemirlev/zenmoney-go-sdk/issues/95)) ([43b53b2](https://github.com/nemirlev/zenmoney-go-sdk/commit/43b53b20243baf716f34d356627dce4200934b61)), closes [#58](https://github.com/nemirlev/zenmoney-go-sdk/issues/58)
* read ZENMONEY_TOKEN in all API examples ([#93](https://github.com/nemirlev/zenmoney-go-sdk/issues/93)) ([65a143d](https://github.com/nemirlev/zenmoney-go-sdk/commit/65a143db66add8a60c96d77c8461ea0e2857ee8a)), closes [#57](https://github.com/nemirlev/zenmoney-go-sdk/issues/57)

## [3.4.0](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.3.0...v3.4.0) (2027-01-01)


### 🚀 Features

* apply permanent deletions after sync updates ([#89](https://github.com/nemirlev/zenmoney-go-sdk/issues/89)) ([0aa9bca](https://github.com/nemirlev/zenmoney-go-sdk/commit/0aa9bca5cb7476a3767de7c0ac4cd2a3b7118022))
* define atomic storage for incremental sync ([#86](https://github.com/nemirlev/zenmoney-go-sdk/issues/86)) ([c367ea8](https://github.com/nemirlev/zenmoney-go-sdk/commit/c367ea8de59c91767d6f60c8259823c9162ebb35))
* expose the sync response cursor in UTC ([#85](https://github.com/nemirlev/zenmoney-go-sdk/issues/85)) ([e2c793e](https://github.com/nemirlev/zenmoney-go-sdk/commit/e2c793e20e478ffdf4f5e34c5e351bd3c7fd9f76))
* resolve pending edits during incremental pulls ([#90](https://github.com/nemirlev/zenmoney-go-sdk/issues/90)) ([2122b94](https://github.com/nemirlev/zenmoney-go-sdk/commit/2122b949690c7c246c2a475c5ab792bae3d65c9e))
* resume incremental pulls from committed server cursors ([#88](https://github.com/nemirlev/zenmoney-go-sdk/issues/88)) ([c60f02f](https://github.com/nemirlev/zenmoney-go-sdk/commit/c60f02fb70986700ae9431888049910a363cafa9))


### 🧪 Testing

* verify sync recovery after interruption and replay ([#91](https://github.com/nemirlev/zenmoney-go-sdk/issues/91)) ([43b459c](https://github.com/nemirlev/zenmoney-go-sdk/commit/43b459cdb06dec5cf677adbefaceaf770f1bcdc8))


### 📚 Documentation

* demonstrate durable incremental sync with SQLite ([#92](https://github.com/nemirlev/zenmoney-go-sdk/issues/92)) ([2912364](https://github.com/nemirlev/zenmoney-go-sdk/commit/29123641dabba86f08711ab45113a3e98360cdcd))

## [3.3.0](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.2.0...v3.3.0) (2027-01-01)


### 🚀 Features

* classify income, expenses and transfers ([#77](https://github.com/nemirlev/zenmoney-go-sdk/issues/77)) ([9b22398](https://github.com/nemirlev/zenmoney-go-sdk/commit/9b22398431f33790dd2f22fdbe35c4e30e756dd9)), closes [#44](https://github.com/nemirlev/zenmoney-go-sdk/issues/44)
* construct expenses with a stable UUID and timestamps ([#80](https://github.com/nemirlev/zenmoney-go-sdk/issues/80)) ([15cf7e1](https://github.com/nemirlev/zenmoney-go-sdk/commit/15cf7e1225bf7af1a4658b5868eebb9874de12c7)), closes [#46](https://github.com/nemirlev/zenmoney-go-sdk/issues/46)
* construct same-account income transactions ([#81](https://github.com/nemirlev/zenmoney-go-sdk/issues/81)) ([06fabff](https://github.com/nemirlev/zenmoney-go-sdk/commit/06fabff5b08fbc379fcfce2b1655532027cb7266)), closes [#47](https://github.com/nemirlev/zenmoney-go-sdk/issues/47)
* construct transfers with explicit source and destination ([#82](https://github.com/nemirlev/zenmoney-go-sdk/issues/82)) ([618f8d7](https://github.com/nemirlev/zenmoney-go-sdk/commit/618f8d7e05d047d624361ebc828171f594bde589)), closes [#48](https://github.com/nemirlev/zenmoney-go-sdk/issues/48)
* submit a single transaction through the diff API ([#83](https://github.com/nemirlev/zenmoney-go-sdk/issues/83)) ([04335dc](https://github.com/nemirlev/zenmoney-go-sdk/commit/04335dc9ca1c7623fc2450792fd941b4492a285c)), closes [#49](https://github.com/nemirlev/zenmoney-go-sdk/issues/49)
* validate complete transactions before writing ([#78](https://github.com/nemirlev/zenmoney-go-sdk/issues/78)) ([77df0bc](https://github.com/nemirlev/zenmoney-go-sdk/commit/77df0bcccd319bb4447fd230ee63922d3d487fee)), closes [#45](https://github.com/nemirlev/zenmoney-go-sdk/issues/45)


### 📚 Documentation

* demonstrate a transaction lifecycle with a local transport ([#84](https://github.com/nemirlev/zenmoney-go-sdk/issues/84)) ([a48815c](https://github.com/nemirlev/zenmoney-go-sdk/commit/a48815cc25f1c2e327d87f8ca1bf51083128d739)), closes [#50](https://github.com/nemirlev/zenmoney-go-sdk/issues/50)

## [3.2.0](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.1.1...v3.2.0) (2027-01-01)


### 🚀 Features

* expose Retry-After on HTTP 429 errors ([#75](https://github.com/nemirlev/zenmoney-go-sdk/issues/75)) ([cae0e47](https://github.com/nemirlev/zenmoney-go-sdk/commit/cae0e47a46594cd642ec604a871e563985ae86df)), closes [#40](https://github.com/nemirlev/zenmoney-go-sdk/issues/40)
* send only supplied fields in partial suggestions ([#72](https://github.com/nemirlev/zenmoney-go-sdk/issues/72)) ([0eda310](https://github.com/nemirlev/zenmoney-go-sdk/commit/0eda310cbb4d7a4179eecf2a82adf52a9af3a0e9)), closes [#38](https://github.com/nemirlev/zenmoney-go-sdk/issues/38)
* stream sync transactions through a callback ([#76](https://github.com/nemirlev/zenmoney-go-sdk/issues/76)) ([e1691ba](https://github.com/nemirlev/zenmoney-go-sdk/commit/e1691baa778718c89da963fd5d5e841ea3b26fd4)), closes [#42](https://github.com/nemirlev/zenmoney-go-sdk/issues/42)
* support capped exponential backoff with jitter ([#74](https://github.com/nemirlev/zenmoney-go-sdk/issues/74)) ([09164e5](https://github.com/nemirlev/zenmoney-go-sdk/commit/09164e5b6ca61c16291bc95414ddf3f752a60a77)), closes [#39](https://github.com/nemirlev/zenmoney-go-sdk/issues/39)


### 🧪 Testing

* benchmark full sync with up to 100k transactions ([#71](https://github.com/nemirlev/zenmoney-go-sdk/issues/71)) ([7721629](https://github.com/nemirlev/zenmoney-go-sdk/commit/7721629bb9b29d6e0b82d522002eaa5b7154a0c1)), closes [#41](https://github.com/nemirlev/zenmoney-go-sdk/issues/41)

## [3.1.1](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.1.0...v3.1.1) (2027-01-01)


### 🧪 Testing

* cover transaction JSON round trips ([#70](https://github.com/nemirlev/zenmoney-go-sdk/issues/70)) ([731876d](https://github.com/nemirlev/zenmoney-go-sdk/commit/731876d69b2ecfdc54d116a3e01db5257c87d12b))
* pseudonymize the tracked diff fixture ([#68](https://github.com/nemirlev/zenmoney-go-sdk/issues/68)) ([d1d3491](https://github.com/nemirlev/zenmoney-go-sdk/commit/d1d349141b0dbf86cd945f70966cf2c43eca6b45))

## [3.1.0](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.0.4...v3.1.0) (2027-01-01)


### 🚀 Features

* allow disabling retries for sync writes ([#67](https://github.com/nemirlev/zenmoney-go-sdk/issues/67)) ([14a80b1](https://github.com/nemirlev/zenmoney-go-sdk/commit/14a80b1d0f7c39d88ad8bdb4b0889d7447fdbdd2))
* distinguish invalid API responses from invalid requests ([#63](https://github.com/nemirlev/zenmoney-go-sdk/issues/63)) ([a228330](https://github.com/nemirlev/zenmoney-go-sdk/commit/a2283303301209a9a24c7dc09a747be87e79dff4))


### 🐛 Bug Fixes

* require a positive server timestamp in sync responses ([#64](https://github.com/nemirlev/zenmoney-go-sdk/issues/64)) ([a2f6058](https://github.com/nemirlev/zenmoney-go-sdk/commit/a2f6058b4b7fb7fd6cb87feeea090e9bebd14f9a))
* validate SuggestBatch result counts ([#66](https://github.com/nemirlev/zenmoney-go-sdk/issues/66)) ([edd1777](https://github.com/nemirlev/zenmoney-go-sdk/commit/edd17773249c2dc2c0aa85bcab93015bbd18ee0a))

## [3.0.4](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.0.3...v3.0.4) (2026-12-31)


### 📚 Documentation

* correct release history and SDK workflow badge ([3f07fc7](https://github.com/nemirlev/zenmoney-go-sdk/commit/3f07fc7454129a31423fa983fa4ff7fac630c8e7))
* explain release approval, compatibility checks and recovery ([0a3bf2b](https://github.com/nemirlev/zenmoney-go-sdk/commit/0a3bf2ba7b11fd63389cf18cfbc0dfad485c6077))


### 👷 Continuous Integration

* check the SDK module path and exported Go API against release tags ([ad4fa38](https://github.com/nemirlev/zenmoney-go-sdk/commit/ad4fa38c2f0548e63783633c47dc427f2839b4e6))
* gate Release Please on tested main commits and CodeQL ([6612797](https://github.com/nemirlev/zenmoney-go-sdk/commit/661279767934a2e650fb21c0c0d9ba9b0b9a2196))
* isolate coverage and check module hygiene and vulnerabilities ([40654ed](https://github.com/nemirlev/zenmoney-go-sdk/commit/40654edcddc31f8c549ebbd9bc8e72fa553015c8))
* pin actions to verified commits and track updates with Dependabot ([76c4211](https://github.com/nemirlev/zenmoney-go-sdk/commit/76c4211968a05142277fa50c134a4c369df40862))
* require owner review for release automation and metadata ([644a350](https://github.com/nemirlev/zenmoney-go-sdk/commit/644a350375799a146213c574f7b075f03ba82387))

## [3.0.3](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.0.2...v3.0.3) (2026-12-31)


### 🛠️ Build System

* require Go 1.27 and update test dependencies ([acbce97](https://github.com/nemirlev/zenmoney-go-sdk/commit/acbce97be2dd9bef41a5b8070f7a9f9b3cc7fb53)), closes [#25](https://github.com/nemirlev/zenmoney-go-sdk/issues/25)

## [3.0.2](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.0.1...v3.0.2) (2026-08-25)


### ⚠️ Breaking Changes

* Change `models.Tag.StaticID` from `string` to `*string` to support JSON `null`. Existing callers that assign a string must now pass a pointer ([3349f93](https://github.com/nemirlev/zenmoney-go-sdk/commit/3349f93a09772469acd473a28780045c7e9d339e)), closes [#26](https://github.com/nemirlev/zenmoney-go-sdk/issues/26)

## [3.0.1](https://github.com/nemirlev/zenmoney-go-sdk/compare/v3.0.0...v3.0.1) (2026-08-22)


### 🐛 Bug Fixes

* **module:** update module path to v3 ([fff1418](https://github.com/nemirlev/zenmoney-go-sdk/commit/fff141892bc2b00573d3f4f01cb086e4893cc182))


### 📚 Documentation

* replace Go Report Card badge ([1852bd5](https://github.com/nemirlev/zenmoney-go-sdk/commit/1852bd53dc4937e47cc7fdc6879c30a8b79b4412))

## [3.0.0](https://github.com/nemirlev/zenmoney-go-sdk/compare/v2.0.7...v3.0.0) (2026-08-22)


### ⚠ BREAKING CHANGES

* v2.0.7 changed Unix timestamps from int to int64 and nullable string fields to pointers.

### 🚀 Features

* add country entity type ([0f784e5](https://github.com/nemirlev/zenmoney-go-sdk/commit/0f784e519ba08ef76157d1b7ffe5480d6538fd0d))
* add optional structured diagnostics ([bd50c3b](https://github.com/nemirlev/zenmoney-go-sdk/commit/bd50c3b38468b90edcd45196e6a4403ff40cf728), [5bd9a99](https://github.com/nemirlev/zenmoney-go-sdk/commit/5bd9a993da303db4a9c2ddd0967adaaa7df9698a))
* expose bounded HTTP error details ([45e9215](https://github.com/nemirlev/zenmoney-go-sdk/commit/45e9215b9dfd0437f1b27db43386c417833ffe9f))
* limit successful response bodies ([f709b9b](https://github.com/nemirlev/zenmoney-go-sdk/commit/f709b9bcf4b15973c7da5b12183d72276f51a44e))


### 🐛 Bug Fixes

* validate and resolve API base URLs ([f75253b](https://github.com/nemirlev/zenmoney-go-sdk/commit/f75253b4183d9da8d5ce992934012c506b600748))


### 🧪 Testing

* audit models against tracked diff fixture ([3703fb0](https://github.com/nemirlev/zenmoney-go-sdk/commit/3703fb04497ac045701cc5c4c0e00d60b4c850d1))
* cover public API delegation ([a8824c2](https://github.com/nemirlev/zenmoney-go-sdk/commit/a8824c2e1e751f9b0419269ef8cb778d30e7e25e))


### 📚 Documentation

* improve public API documentation ([82558ca](https://github.com/nemirlev/zenmoney-go-sdk/commit/82558ca8e1fa1233cd104105b3d2807fa5c3a317))
* mark model alignment as breaking ([5f23be3](https://github.com/nemirlev/zenmoney-go-sdk/commit/5f23be38be9876ec1565aef276e19a173716c3f4))


### 👷 Continuous Integration

* add Codecov components ([694eb7b](https://github.com/nemirlev/zenmoney-go-sdk/commit/694eb7ba530c3843cd96fd42ab9bbd71d4f7b2f9))

## [2.0.7](https://github.com/nemirlev/zenmoney-go-sdk/compare/v2.0.6...v2.0.7) (2026-08-21)


### ⚠️ Breaking Changes

The model alignment in `99b2a5e` contains source-incompatible public API
changes despite being released as a patch version:

* Unix timestamps changed from `int` to `int64`, including sync cursors,
  deletion stamps, entity `Changed` fields, `Transaction.Created`, and
  subscription timestamps.
* `Company.FullTitle` and `Reminder.Comment` changed from `string` to
  `*string` so JSON `null` remains distinguishable from an empty string.
* `User.SubscriptionRenewalDate` changed from `*int` to `*int64`.

Consumers assigning timestamps to `int` variables must convert explicitly or
migrate those variables to `int64`. Consumers reading nullable strings must
check for `nil` before dereferencing them.


### 🐛 Bug Fixes

* align models with current diff schema ([99b2a5e](https://github.com/nemirlev/zenmoney-go-sdk/commit/99b2a5e998afe32433dbb8ef66571ff9305dd3fe))
* **ci:** restore stable Go 1.27 toolchain ([eafc6a8](https://github.com/nemirlev/zenmoney-go-sdk/commit/eafc6a8daf3a0d16e0d9c1a157746f554806cc59))
* expose SDK errors publicly ([c27be4d](https://github.com/nemirlev/zenmoney-go-sdk/commit/c27be4d0dcfecc062728644c57adc15ae18fc7cb))
* make HTTP retries safe and honor timeouts ([93f619e](https://github.com/nemirlev/zenmoney-go-sdk/commit/93f619e931f852c1426b8d1a1ef9117de9fa8401))
* preserve sync cursor when forcing entities ([19b6712](https://github.com/nemirlev/zenmoney-go-sdk/commit/19b6712d1b9f3eb332083a7ca5a4e2f03d2f4565))


### 🚜 Refactor

* keep force sync compatibility at API boundary ([d67863b](https://github.com/nemirlev/zenmoney-go-sdk/commit/d67863b0dff5cb30f61397b7f36ecbe2b7b235e4))


### 📚 Documentation

* update examples for corrected client behavior ([faa68fa](https://github.com/nemirlev/zenmoney-go-sdk/commit/faa68fa0c9ee2d81e69190d0359f923f5c682ea3))


### 👷 Continuous Integration

* test Go 1.26 and 1.27 release candidate ([ef06512](https://github.com/nemirlev/zenmoney-go-sdk/commit/ef06512cd296938c29fdcca63db261c7e6f734ec))

## [2.0.6](https://github.com/nemirlev/zenmoney-go-sdk/compare/v2.0.5...v2.0.6) (2026-08-21)


### 🐛 Bug Fixes

* **ci:** keep CodeQL compatible with Go toolchain ([4df1563](https://github.com/nemirlev/zenmoney-go-sdk/commit/4df1563e4d1b2728fe647b816ae090a58fc4e739))
* **ci:** migrate releases to release-please ([46ca8c0](https://github.com/nemirlev/zenmoney-go-sdk/commit/46ca8c03848ab7b831270b713e0b1a1c10ef197d))


### 👷 Continuous Integration

* always use latest Go patch release ([648fc54](https://github.com/nemirlev/zenmoney-go-sdk/commit/648fc54c66159b6090a637c8b190036615a073f1))


### ⚙️ Miscellaneous Tasks

* update Go dependencies ([93e1110](https://github.com/nemirlev/zenmoney-go-sdk/commit/93e1110ce397ce2b3b65789a273f0955e6646a6b))
* update Go to 1.27 ([bf1fdb3](https://github.com/nemirlev/zenmoney-go-sdk/commit/bf1fdb3cccfeef2c6b046e6b2867e5995b3fa590))

## [2.0.5] - 2026-03-07

### ⚙️ Miscellaneous Tasks

- Update Go version and dependencies
- Update Go version on github actions
- Update CI workflow actions and matrix usage

## [2.0.4] - 2025-01-25

### 🐛 Bug Fixes

- Update SDK imports to v2

## [2.0.3] - 2025-01-22

### 🐛 Bug Fixes

- Update SDK import paths to v2

## [2.0.2] - 2025-01-18

### 🐛 Bug Fixes

- *(module)* Update module path to v2

## [2.0.1] - 2025-01-16

### 🐛 Bug Fixes

- Update branch filters for workflows
- Simplify workflow triggers

### ⚙️ Miscellaneous Tasks

- Update changelog workflow for better auth
- Simplify changelog update message

## [2.0.0] - 2025-01-16

### 🚀 Features

- Add new sync methods and improve API client
- Remove example environment file
- Add examples for ZenMoney SDK usage
- Update README.md
- Add suggestion functionality for transactions
- Add new dependencies and tests

### 🐛 Bug Fixes

- Update release args for GoReleaser

### 🚜 Refactor

- Update module name to zenmoney-go-sdk
- Rename main.go to client.go
- Rename package from zenapi to zenmoney
- [**breaking**] Restructure project and enhance API client
- Move diff request to single file
- *(tests)* Clean up test code and improve error handling

### 🧪 Testing

- Add unit tests for custom error handling

### ⚙️ Miscellaneous Tasks

- Update Go version to 1.23.4
- Update workflow actions to latest versions

## [1.3.3] - 2024-10-10

### 🚀 Features

- Added comments to data structures in system.go
- Added comments to data structures in user.go

### ⚙️ Miscellaneous Tasks

- Update config goreleaser
- Update go releaser

## [1.3.2] - 2024-05-11

### 🚀 Features

- Добавил 'deletion' в response

### ⚙️ Miscellaneous Tasks

- Добавил автоматическую генерацию changelog

## [1.3.1] - 2024-04-29

### 🚀 Features

- Функция SyncSince для получения данных с последней синхронизации
- Добавил сборку, тестыб релизы с помощью github actions
- Обновил версию golang
- Badge codecov
- Добавил конфигурацию для релизера golang

### 🐛 Bug Fixes

- Ошибка в Errorf
- Название токена github

## [1.2.1] - 2023-12-16

### 🚀 Features

- Добавлены новые поля в структуру Transaction

## [1.2.0] - 2023-12-16

### 💼 Other

- Убрал тег omitempty в структурах.
- Поменял тип цвета в структуре tag

## [1.1.0] - 2023-12-06

### 💼 Other

- Обновлен конструктор NewClient для принятия токена в качестве аргумента

## [1.0.0] - 2023-12-05
