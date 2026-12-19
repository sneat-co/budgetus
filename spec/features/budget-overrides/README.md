---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Budget overrides

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-overrides?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-overrides?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-overrides?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-overrides?op=request-change) |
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
- **Newest `updatedAt` wins**, which is what the prompt promises, so both sides
  carry one: local writes are stamped when they are made, and the shared
  document's backend stamp is surfaced through the store's read. A local edit
  made this morning therefore beats a target somebody set in the space last
  week, instead of being discarded for the crime of being local.

  One case cannot be decided by comparison: a target written before stamping
  existed has no timestamp and none can be invented for it. **There the space
  wins** — its copy was written deliberately through the backend and other
  members may already be planning against it, while the unstamped local one is
  of unknown age and visible to nobody. The result reports each skip and its
  reason, so a genuinely newer local edit is re-enterable rather than lost
  without trace.

- **Only against a shared store.** Both entry points refuse unless the bound
  store reports `isShared`. Run against the default per-device store, an import
  reads its own output: it finds every local target already present, imports
  nothing, reports a clean run, and burns the one-shot marker — after which the
  real migration can never be offered, because the marker says this device was
  already asked.
- A **one-shot marker per space and device** records that the question was
  asked, on both a completed import and an explicit decline.
- **Local surprise flags are not migrated.** They are the only copy of a
  per-device preference, so the local entry survives the import minus its
  amount.

### Rollout state

The default binding stays the per-device store, so **no target leaves anyone's
device** until a host opts into the shared store and mounts the backend
extension. Nothing becomes visible to a space at this point.

What does change for existing users, at the moment a host bumps its pin, is
month-row behaviour — and it is worth saying plainly rather than filing under
"no user-visible change":

- A target set from now on is saved under the **series key**, so it applies to
  every month of that series instead of only the month it was set in. That is
  the fix, and it is a behaviour change.
- Targets **already saved** were written under per-month line ids. They keep
  working, for their own month only, because exact-id matching is tried first.
  So a member who had set twelve monthly targets sees no change, while their
  next edit covers the whole series.
- The edit modal now seeds the **monthly** figure rather than the raw per-term
  amount, so a yearly commitment no longer offers its annual price as a monthly
  target.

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
  survive locally and are not imported.
- **ac:migration-newest-wins** — a local target stamped after the space's is
  imported and replaces it; one stamped before it is kept out and reported as
  skipped; an unstamped local target loses to a stamped shared one; instants are
  compared as instants, not as strings.
- **ac:migration-refuses-local-store** — against the default per-device store,
  the import is never offered, an attempted import or dismiss throws, and the
  one-shot marker is NOT written, so the real migration stays offerable once a
  shared store is bound.
- **ac:ambiguous-key-refused** — an override key whose happening id or price id
  contains `:` is refused by both stores with a message naming that cause,
  before anything is stored or posted.
- **ac:monthly-seed** — the edit modal seeds a yearly commitment's monthly cost,
  not its annual price.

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
- **No cardinality cap.** Nothing limits how many override documents a space can
  hold, so a client looping over lines could write one per line per month and
  the member's own budget page pays for reading them all back. The write path is
  member-gated, so this is a self-inflicted cost rather than an attack surface,
  but a per-space ceiling enforced at `overrides_set` is the obvious guard and
  does not exist yet.
- `ValidateOverrideID`'s document-id rules (printable ASCII, no `/`, not `.` or
  `..`, not the reserved `__*__` form) are properties of a Firestore document
  id, not of budgetus. They belong in `sneat-go-core` where every extension
  writing a keyed sub-collection document can reach them.
- `LocalOverridesStorage`, the migration service and the import card are
  product-neutral — nothing in them is about budgets. They are the general
  "per-device store, then offer to share it with the space" pattern, and belong
  in `sneat-libs` behind an injected key-prefix token once a second consumer
  appears.

---
*This document follows the https://specscore.org/feature-specification*
