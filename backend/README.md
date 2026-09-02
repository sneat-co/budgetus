# budgetus backend

Go service for budgetus. Module path: `github.com/sneat-co/budgetus/backend`
(the module is rooted here in `backend/`, not at the repo root).

## What it does

Budget **overrides**: a member setting a target amount on a budget line, stored
per Space so it follows the member across devices instead of living in one
browser's `localStorage`.

Reads are **not** here. Firestore security rules already grant a Space member a
recursive read under `/spaces/{spaceID}`, so the frontend reads the overrides
collection directly through the client SDK, and only comes to this API to change
something. That split — writes over HTTP, reads via member-gated client
Firestore — is the platform convention, and it is why there is no list or get
route.

## Storage

```
/spaces/{spaceID}/ext/budgetus/overrides/{overrideID}
```

One document per override rather than a single map keyed by line id, so two
members editing two lines in the same second do not overwrite each other.

**The override id is at the SERIES level.** A happening price uses
`happening:{happeningID}:{priceID}` — with no month segment, even though the
projected budget line for that price ends in the month it falls in
(`happening:hap1:single1:2026-01`). A target set on a weekly class in January is
a statement about the class, not about January, so one override covers every
month the series bills in. Asset renewals keep their own line ids
(`asset-renewal:{assetID}:{kind}:{dueOn}`), which are already series-level: a
renewal happens once.

A four-segment happening id is rejected at the write boundary — storing one
would reintroduce the bug the series key exists to fix, where a member had to
re-set the same target every month and watch it lapse in the thirteenth.

Because the id is deterministic and the write is an upsert, **set is
idempotent**: retrying after a dropped response leaves one document holding one
amount.

## Money shape

Currency (ISO 4217 alphabetic) plus an **int64 count of minor units** — 12.34 is
`1234`. Deliberately not `crediterra/money.Amount`: the frontend contract speaks
currency + integer minor units end to end, and a second money shape on this path
is how two halves of a conversion quietly start disagreeing by a factor of 100.

## What is deliberately NOT stored

The frontend's override also carries an `isSurprise` flag, which masks an amount
on screen so a gift is not spoiled. **It never leaves the device that set it.**
Sharing it would tell the server, and every member's client, that a particular
line is a surprise — a bigger leak than the flag prevents. The masking is a
per-device courtesy, not a secret, and the code says so.

## Requirements

- Go 1.26+

## Run

```bash
go run ./cmd/budgetusd        # listens on :8080 (override with BUDGETUS_ADDR)
curl localhost:8080/health    # -> 200 {"status":"ok"}
```

## Build & test

```bash
go build ./...
go test ./...
```

CI runs gofmt, go vet, golangci-lint, the tests and two coverage gates: a
whole-module floor, and **100% statement coverage on the money-adjacent
packages** (`api4budgetus`, `dal4budgetus`, `dbo4budgetus`, `dto4budgetus`,
`facade4budgetus`). Adding a package that carries money means adding it to
`MONEY_PACKAGES` in `.github/workflows/ci.yml`.

## HTTP API

| Method | Path | Purpose |
|---|---|---|
| POST | `/v0/budgetus/overrides_set` | Set one line's target amount (idempotent) |
| POST | `/v0/budgetus/overrides_delete` | Remove one override (succeeds if absent) |

Both require an authenticated caller and enforce Space membership before any
write.

## Layout

```
backend/
├── api4budgetus/       # HTTP handlers + route registration
├── budgetusext/        # Extension() — sneat-go-core extension config
├── cmd/budgetusd/      # main package — HTTP server entrypoint
├── const4budgetus/     # ExtensionID + collection names
├── dal4budgetus/       # record keys and entries
├── dbo4budgetus/       # domain objects (BudgetOverrideDbo, Obligation)
├── dto4budgetus/       # request/response payloads
├── facade4budgetus/    # business logic: validation + membership-gated writes
└── internal/health/    # health-check handler + test
```

## Mounting in the host

The extension is not yet mounted by `sneat-go`. Doing so is three things: a
published `backend/vX.Y.Z` tag, a `require` in `sneat-go/go.mod`, and
`budgetusext.Extension()` in `pkg/sneatgaeapp/host_extensions.go`.
