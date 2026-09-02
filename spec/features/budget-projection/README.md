---
format: https://specscore.md/feature-specification
status: Implementing
---

# Feature: Budget projection

> [SpecScore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=request-change) |
**Status:** Implementing
**Date:** 2026-09-01
**Owner:** alex
**Source Ideas:** —

## Summary

Turns paid happenings and asset renewals into a real budget.

Expense-flagged happening prices and asset renewals become per-currency,
per-month and per-member budget lines. This document records the three rules the
rest of the extension depends on and must not diverge from: the **cost model**,
**line identity**, and **units**.

Implemented in
`libs/extensions/budgetus/runtime/src/lib/budget/budget-projection.ts`.

## Problem

A paid happening carries prices, not a budget. Turning one into the other needs
decisions that are easy to get quietly wrong, and wrong in money:

- A price has a **term** (per session, per month, per year) *and* the happening
  has a **cadence** (weekly, fortnightly). Multiplying the two double-counts: a
  €60/month swimming lesson on a weekly slot is €60 a month, not €260.
- A month is not a fixed number of weeks. A per-session price costs more in a
  five-Tuesday month than a four-Tuesday one.
- A happening can carry several prices (a drop-in rate *and* a monthly pass), and
  the user may flag either or both as an expense.
- Amounts arrive as integer minor units but are typed and read by humans in major
  units. One conversion in the wrong direction is a 100× error.
- Not every commitment has an amount, and not every term can honestly be turned
  into a monthly figure.

## Behavior

### Cost model

For each price with `expenseQuantity >= 1` (the expense flag; a value above 1 is
treated as a multiplier), where *quantity* is that value:

| `term.unit` | monthly cost | cadence |
|---|---|---|
| `single` | `amount x quantity x occurrences in that month` | **drives the cost** |
| `week` | `amount x quantity x (52/12) / term.length` | ignored |
| `month` | `amount x quantity / term.length` | ignored |
| `quarter` | `amount x quantity / (3 x term.length)` | ignored |
| `year` | `amount x quantity / (12 x term.length)` | ignored |
| `day`, `hour`, `minute`, `second`, or an unknown unit | **excluded** — shown with its real term, never summed | ignored |

Term multiplication is **never** combined with occurrence expansion. `single` is
the only term whose cost genuinely scales with how often the thing happens, and
so the only one that reads occurrence dates.

Occurrence counts come from **real occurrence dates** supplied by the data
source, not from extrapolating the cadence — that is what makes a five-session
month cost more than a four-session one.

**Which months a price bills in depends on its term**, and the two rules are not
the same:

- `single` bills only in the months the happening **actually occurs** in — that
  is what makes a five-session month cost more than a four-session one.
- Every other term is a **standing commitment**: you pay per unit of time, so it
  bills in every month of the window it is in force, whatever the cadence.

Which months a standing commitment is in force comes from its **active range**
(`activeFromISO`..`activeToISO` on the source item), clipped to the window — so a
membership that starts in March or ends in September bills exactly those months.
A one-off bills only in its own month.

When the host supplies no range, the commitment is treated as in force for the
whole window. The fallback cannot instead be "first to last occurrence month":
a yearly commitment has exactly ONE occurrence in a twelve-month window, so that
rule would bill 1/12 of its real cost — the very error this rule exists to
prevent. The trade-off is that without a range a commitment that has quietly
ended keeps being billed, so a host that knows the end date should always send
it.

Billing a term price only in months-with-occurrences understates the budget by
exactly the sparseness of the cadence — an annual membership would show 1/12 of
its cost, a quarterly one 4/12, and a monthly one billed on the 31st would skip
the five months that have no 31st.

### Rounding

All arithmetic is in integer minor units; rounding is **half-up**.

A term-based commitment spanning *k* months carries the same nominal figure in
every month except the last, which absorbs the remainder, so the months always
sum **exactly** to the window total. Without this, twelve independently-rounded
months can drift up to six cents away from the annual figure printed beside them.

The "Regular monthly expenses: X/month" headline sums each regular commitment's
**average** monthly cost, so a per-session price reports a representative month
rather than whichever month the window happens to start in.

### Line identity

`happening:{happeningID}:{priceID}:{occurrenceMonthISO}`, built by
`happeningBudgetLineID()` in the contract.

`priceID` is backend-stable, so a happening with several flagged prices yields
one stable line per price per month.

Overrides are **not** keyed by this id. An override key drops the month
(`happening:{happeningID}:{priceID}`) so one target covers every month a series
bills in; see [budget-overrides](../budget-overrides/README.md). A line id
still matches an override exactly, which is how renewals — and overrides saved
before that decision — keep working.

Asset renewals use `asset-renewal:{assetID}:{kind}:{dueOn}` — kind and due date
included so two renewals of the same asset never share an id.

Overrides saved before this scheme are **not** carried over. The localStorage key
is versioned (`budgetus:overrides:v2:{spaceID}`) and the v1 key is never read, so
there is nothing for a legacy-id lookup to find; the projection deliberately has
no such fallback rather than dead code that reads like a compatibility path.
Demo-era happening overrides in particular predate per-price identity and cannot
be mapped onto a specific price.

### Units

`IMoney.value` is an **integer number of minor units**: €12.34 is `1234`. This
matches the backend wire form (`money.Amount` / `decimal.Decimal64p2`).

There is exactly one convention. Conversion happens only at the edges:

- Rendering: `value | decimal64p2 | currency: currency`.
- The edit modal: seed `÷100`, save `×100` (rounded, because `12.34 * 100` is
  `1233.9999999999998` in binary floating point).

### Currency and members

Rollups are segregated **per currency**; amounts are never summed across
currencies.

Costs are attributed to the happening's **payers** (see below). Contact ids
arriving in the long `contactID@spaceID` form are normalized, so one person never
lands in two buckets. A cost shared by several payers is split equally, with the
odd minor units going to the first members by id so the parts sum exactly back to
the total. A cost with no payers goes to a **Shared** bucket.

### Who pays

Being linked to a happening is **not** the same as owing money for it.
calendarius records why each contact is linked — `rolesOfItem` carries a role
from its closed vocabulary: `participant` (the default), `teacher`, `organizer`,
`assistant`.

> A €40 guitar lesson with one child **and their teacher** linked to it costs
> that child €40. Splitting it evenly across everyone linked shows €20 each and
> bills the teacher for the lesson they teach.

The rule, implemented in
`libs/extensions/budgetus/runtime/src/lib/budget/happening-payers.ts` and applied
by hosts through `budgetPayerContactIDsFromRelated`:

| roles on the link | pays? |
|---|---|
| none at all | **yes** — every happening written before the vocabulary existed |
| includes `participant` | **yes** |
| all of them in {`teacher`, `organizer`, `assistant`} | no |
| anything else (an unknown role, a blank one) | no, **and reported** |

Excluding a contact does **not** reduce the total — it re-splits the same money
across fewer people. So a wrong exclusion overcharges the others just as a wrong
inclusion undercharges them, and the rule never guesses: a role this build cannot
interpret makes its holder a non-payer *and* is reported on every line the
happening produces (`IProjectedBudgetLineItem.unrecognizedRoleLinks`), so the
split is visibly incomplete rather than quietly wrong. `participant` beside an
unknown role still pays — an uninterpretable extra role cannot revoke an explicit
statement that this person owes a share.

Matching is exact and case-sensitive. The backend stores these lower-case
literals and refuses anything else, so `Participant` is not a participant with
unusual capitalisation; it is data no calendarius client wrote.

The rule lives in the projection, never in a host: two implementations of "who
pays" are two chances for the budget page and the member page to charge different
people. A host maps records into source items; it does not decide who a cost
belongs to.

### Lines that are shown but not summed

- `no-amount` — the source records no amount (an asset renewal with no premium).
  Rendered as a "set a target" affordance. Setting a target makes it countable.
- `unsupported-term` — priced per hour/day/minute/second. The real amount is
  shown with its real term.

Neither is summed as a fake `0.00`, and both are kept outside the per-currency
rollup so no total can accidentally include them.

## Acceptance Criteria

- **ac:term-cadence-table** — every row of the cost-model table above holds,
  including `term=month` on a weekly slot (charged once a month) and a
  fortnightly cadence with a weekly term (cadence ignored). Each row is driven by
  occurrence dates DERIVED FROM ITS OWN CADENCE; feeding every row the same dense
  set of dates hides exactly the bug this table exists to catch.
- **ac:standing-commitment-bills-every-month** — a yearly membership, a quarterly
  subscription and a monthly fee charged on the 31st each total their full annual
  cost over a 12-month window.
- **ac:active-range-clips-billing** — a commitment with `activeToISO` in March
  stops being billed after March, and one with `activeFromISO` in October is not
  billed before October; an annual amount is spread evenly across the clipped
  range.
- **ac:real-occurrences** — a per-session price costs more in a five-occurrence
  month than a four-occurrence month, counted from real dates.
- **ac:months-sum-to-total** — for any commitment and window, the per-month
  figures sum exactly to the window total.
- **ac:line-identity** — a happening with two expense-flagged prices produces two
  distinct, stable lines per month; unflagged prices produce none.
- **ac:minor-units-round-trip** — `12.34 → 1234 → 12.34` through the edit modal,
  with no cent lost to floating point.
- **ac:member-normalization** — `contactID@spaceID` and `contactID` land in one
  bucket, and per-member totals sum exactly to the currency total.
- **ac:currency-segregation** — a space with EUR and USD costs produces two
  rollups; no total mixes them.
- **ac:guarded-related** — reading participants from a `related` map that has no
  `contactus` key returns no members instead of throwing.
- **ac:teacher-does-not-pay** — a €40 lesson linked to one child and their
  teacher charges the child €40; add a second child and it is €20 each, teacher
  or not. A lesson linked only to its teacher shows its full €40 in the
  **Shared** bucket, split across nobody.
- **ac:legacy-links-still-pay** — a happening whose contacts carry no
  `rolesOfItem` at all attributes exactly as it did before roles existed.
- **ac:unknown-role-never-splits** — a contact holding a role outside the
  vocabulary is excluded from the split and reported on every line the happening
  produces; a contact holding `participant` beside an unknown role still pays.
- **ac:excluded-not-summed** — amountless and unsupported-term lines are visible
  and absent from every total.

Covered by `budget-projection.spec.ts` (100% statement/line/function coverage of
the projection module), `happening-payers.spec.ts` (100% statement, branch,
function and line coverage of the payer rule) and
`edit-budget-line-modal.component.spec.ts`.

## Open Questions

- ~~Overrides live in `localStorage`; the intended store is Firestore.~~
  **Settled** — see [budget-overrides](../budget-overrides/README.md).
  Overrides are stored per space at
  `/spaces/{spaceID}/ext/budgetus/overrides/{overrideID}`, written over HTTP and
  read via member-gated client Firestore. The projection surface did not change;
  `applyOverrides` gained series-key matching, and the store became an
  Observable seam so a change made by another member reaches an open page.
- Per-member attribution splits a shared cost equally. A household may want
  weighted shares (one child attends twice as often); that needs per-occurrence
  attendance, which the source does not carry today.
- A standing commitment whose host supplies no `activeFromISO`/`activeToISO`
  keeps being billed to the end of the window even if it has ended. The channel
  now exists; filling it depends on each host knowing the dates.

---
*This document follows the https://specscore.md/feature-specification*
