---
format: https://specscore.md/feature-specification
status: Implementing
---

# Feature: Budget overrides

> [SpecScore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-overrides?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-overrides?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-overrides?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-overrides?op=request-change) |
**Status:** Implementing
**Date:** 2026-09-02
**Owner:** alex
**Source Ideas:** —

## Summary

Member-set target amounts on budget lines, stored per space.

A budget line's projected amount is what the source says it costs. An
**override** is what a member says they intend to spend on it instead — the
number the rollup should plan against, and the only way to make an amountless
line (an asset renewal with no premium recorded) countable at all.

This document records the three decisions the rest of the extension depends on
and must not diverge from: **where overrides are stored**, **what is shared and
what is not**, and **what key an override is filed under**.

## Problem

Overrides began in `localStorage`. That has three consequences, and only the
first is obvious:

- A target set on a laptop is invisible on a phone, and invisible to everyone
  else in the space. A household budget that only one browser can see is not a
  household budget.
- The store was **synchronous**, so nothing could notify a page that an override
  had changed anywhere but in the current tab. The projection service kept a
  payload-free `overridesChanged$` subject purely to force a re-derive after a
  local write — a shape that could not, even in principle, carry a change made
  by another member.
- The key was the **budget line id**, and a happening line id ends in the month
  it falls in. A weekly class produces twelve lines a year, so a target set in
  January applied to January alone: the member re-set the same number every
  month, and it lapsed in the thirteenth.

## Behavior

### Decision: storage is a per-space sub-collection

Overrides live at:

```
/spaces/{spaceID}/ext/budgetus/overrides/{overrideID}
```

**One document per override**, not a single map document keyed by line id. Two
members editing two different lines in the same second must not overwrite each
other, and a map document makes that a coin toss.

**Writes go over HTTP; reads do not.** Firestore security rules grant a space
member a recursive read under `/spaces/{spaceID}` and grant no write at all, so
the frontend reads the collection directly through the client SDK and calls the
backend only to change something. That split is the platform convention.

Two routes, both authenticated and both enforcing space membership before any
write:

| Method | Path | Purpose |
|---|---|---|
| POST | `/v0/budgetus/overrides_set` | Set one line's target amount |
| POST | `/v0/budgetus/overrides_delete` | Remove one override |

Because the id is chosen by the caller and the write is an upsert, **set is
idempotent**: a client retrying after a dropped response leaves one document
holding one amount, not two targets on one line.

Money on this path is **currency plus an int64 count of minor units** (12.34 is
`1234`), matching the frontend's one units convention. Deliberately not
`crediterra/money.Amount`: a second money shape on the same path is how two
halves of a conversion start disagreeing by a factor of 100.

### Decision: only the target amount is shared

An override patch has two halves, and they are treated differently:

- **`targetAmount` is shared** with the space. It is the number the budget plans
  against, so every member and every device must see the same one.
- **`isSurprise` stays on the device that set it.** It masks an amount on screen
  so a gift is not spoiled.

Surprise masking is a **per-device courtesy, not a secret**, and the code says so
in as many words. It stops an amount appearing while somebody is looking over
your shoulder. It hides nothing from anyone: every member of the space can read
the target, the amount it overrides, and the line it belongs to. Keeping the flag
local is not what protects the surprise — it is that uploading "this line is a
gift" would tell the server, and every other member's client, exactly which lines
someone wanted unseen. That is a bigger leak than the flag prevents.

The shared record therefore has **no** `isSurprise` field, and the store that
shares targets merges local flags over shared targets on read.

### Decision: the override key is at series level

An override is keyed by **override key**, which is not always the id of the line
it applies to.

| Line kind | Line id | Override key |
|---|---|---|
| Happening price | `happening:{happeningID}:{priceID}:{occurrenceMonthISO}` | `happening:{happeningID}:{priceID}` |
| Asset renewal | `asset-renewal:{assetID}:{kind}:{dueOn}` | unchanged — already series level |

A target set on a weekly class in January is a statement about the class, not
about January, so **one key covers every month the series bills in**. An asset
renewal names one event that happens once, so its line id is already the right
grain.

The backend refuses a four-segment happening id at the write boundary. Storing
one would reintroduce exactly the bug this decision exists to end.

When applying overrides, two keys can match one line and they are tried in this
order:

1. **The line's own id** — how renewals match, and how overrides saved before
   this decision (under the full per-month happening id) still match.
2. **The line's series key.**

Exact wins, because it is the more specific statement: a member who once set a
target for January alone still gets that number in January, while the series
target covers every other month. The two never silently blend.

### Migration from per-device storage

Explicit, never silent. Moving somebody's private notes into a shared space is
not a housekeeping detail that can be done on their behalf.

- The prompt copy **must** say that targets become visible to space members. It
  lives beside the code that acts on the answer, not in a template.
- **Newest `UpdatedAt` wins.** A target already in the space came through the
  backend, which stamps it; a local copy has been sitting unstamped on one
  device since before the space had a store. The space's is the newer edit, so a
  local target is imported only where the space holds none.
- A **one-shot marker per space and device** records that the question was
  asked, on both a completed import and an explicit decline.
- **Local surprise flags are not migrated.** They are the only copy of a
  per-device preference, so the local entry survives the import minus its
  amount.

### Rollout state

Nothing user-visible changes when this lands, and that is intended. The default
binding is still the per-device store: nothing in it reaches a server, so nothing
in it can fail on a route a host has not mounted. A host opts into the shared
store — and mounts the backend extension — separately.

## Acceptance Criteria

- **ac:series-key-covers-every-month** — one override under
  `happening:{happeningID}:{priceID}` applies to all twelve monthly lines that
  price produces in a twelve-month window.
- **ac:series-key-does-not-leak** — a series override reaches neither another
  price of the same happening nor the same price of another happening.
- **ac:renewal-matches-exactly** — an asset renewal matches on its own line id,
  and two renewals of one asset never share an override.
- **ac:exact-beats-series** — where both a per-month key and a series key exist,
  the per-month one wins for its own month and the series key covers the rest.
- **ac:idempotent-set** — applying the same set request twice leaves one
  document holding the requested amount.
- **ac:membership-enforced** — a non-member's set is refused and writes nothing;
  a non-member's delete is refused and removes nothing.
- **ac:caps-rejected** — a negative target, a target above the cap, a missing or
  malformed currency, and a four-segment happening id are each refused before
  anything reaches storage.
- **ac:surprise-never-shared** — a patch carrying `isSurprise` posts nothing to
  the backend; a shared document is never read back as carrying one.
- **ac:overrides-stream-redrives** — the budget re-derives when the overrides
  stream emits, including for a change this tab did not make.
- **ac:migration-is-explicit** — nothing is imported without an explicit yes;
  the prompt states that targets become visible to space members; surprise flags
  survive locally and are not imported; the space's existing target wins.

Covered by `budget-override-keys.spec.ts`, the series-key precedence block in
`budget-projection.spec.ts`, the two overrides-store specs, the projection
service spec, the migration service spec, and 100% statement coverage of the Go
packages `api4budgetus`, `dal4budgetus`, `dbo4budgetus`, `dto4budgetus` and
`facade4budgetus`.

## Open Questions

- The contract has no "clear this target" method, so `overrides_delete` has no
  UI. `BudgetusProjectionService.clearOverride()` is the correct caller and is
  tested, but a remove-target affordance needs a contract addition first.
- The shared store cannot be the default until a host has the budgetus backend
  mounted in its API. Until then a member who wants their targets on two devices
  cannot have them.
- The import prompt component is not mounted anywhere. The workspace's module
  boundaries stop a `layer:ui` library from reaching the migration service in
  `layer:runtime`, so the host — the only layer that may see both — wires it.

---
*This document follows the https://specscore.md/feature-specification*
