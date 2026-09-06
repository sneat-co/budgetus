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

Selected happening agreements and asset renewals become per-currency,
per-month and per-member budget lines. Legacy expense flags remain estimates
with explicit provenance; they are not evidence of bilateral agreement.
This document records the three rules the
rest of the extension depends on and must not diverge from: the **cost model**,
**line identity**, and **units**.

The existing projection implementation is in
`libs/extensions/budgetus/runtime/src/lib/budget/budget-projection.ts`.
The financial outlook expansion moves authoritative calculations and
reconciliation into the Budgetus backend. Its regression cases below remain
requirements during that cutover; clients consume the server read model.

## Financial outlook expansion

The [financial outlook architecture and audit](financial-outlook.md) extends this
Feature with source ownership, manual income/expense entries, state separation,
allocation, immutable correction history and the cross-extension roadmap. The
[implementation plan](../../plans/financial-outlook.md) distinguishes the first
additive slice from reconciliation and owner integration follow-ups.

The existing term-normalized monthly cost below is an estimate of regular cost,
not a prediction of cash payment dates. In particular, annual prices spread over
months must not hide their eventual full payment.

The design-only [AI agents idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/financial-life-agents.md) inventories
future background enrichment, proactive explanations, in-app conversation and
external-agent access, including a private Space Bills inbox for auto-forwarding.
No AI behavior is implemented by this Feature expansion. Future agents consume
the same source provenance and use owner commands with existing financial guards;
their proposals are not verified financial facts.

## Problem

A paid happening carries prices, not a budget. Turning one into the other needs
decisions that are easy to get quietly wrong, and wrong in money:

- A price has a **term** (per session, per month, per year) *and* the happening
  has a **cadence** (weekly, fortnightly). Multiplying the two double-counts: a
  €60/month swimming lesson on a weekly slot is €60 a month, not €260.
- A month is not a fixed number of weeks. A per-session price costs more in a
  five-Tuesday month than a four-Tuesday one.
- A happening can carry several prices (a drop-in rate *and* a monthly pass), and
  each agreement chooses one alternative. Summing both overstates the commitment.
- Amounts arrive as integer minor units but are typed and read by humans in major
  units. One conversion in the wrong direction is a 100× error.
- Not every commitment has an amount, and not every term can honestly be turned
  into a monthly figure.

## Behavior

### Cost model

Apply the following calculations only to the selected agreement's terms, where
*quantity* is its explicitly agreed quantity. A legacy unambiguous
`expenseQuantity >= 1` remains a locally recorded estimate using that multiplier;
multiple ambiguous alternative flags require selection and are not summed.
See [pricing options and the agreed deal](financial-outlook.md#pricing-options-and-the-agreed-deal)
for party roles, confirmation, migration and opposite Space perspectives.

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

A term-based commitment spanning *k* months rounds its exact rational window
total once, then distributes whole minor units evenly. Earlier months win ties
for remainder cents. Months sum exactly to the window total and cannot become
negative. This replaces the old final-month remainder rule, which could yield a
negative last month for a sub-cent monthly estimate. Multiplication, division
and aggregate sums are checked before conversion to safe integer output.

The "Regular monthly expenses: X/month" headline sums each regular commitment's
**average** monthly cost, so a per-session price reports a representative month
rather than whichever month the window happens to start in.

### Line identity

`happening:{happeningID}:{priceID}:{occurrenceMonthISO}`, built by
`happeningBudgetLineID()` in the contract.

This is the legacy display identity. Agreement projections must additionally
identify the agreement so two enrollments on the same price cannot collide.
The owner supplies this opaque identity. Catalog alternatives yield no financial
line until selected; clients must not construct matching keys from display rows.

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

Costs are attributed to explicit agreement beneficiaries and assets independently
of who pays or receives. Within an authorized Space, normalized contact addresses
identify one attribution target. Equal allocation is one explicit allocation
mode; exact amounts or shares may be supplied by the owner. Each dimension must
conserve its total, with deterministic minor-unit remainders. A missing dimension
is unattributed; it is not permission to infer financial responsibility.

### Financial parties and activity roles

Being linked to a happening is not the same as owing or receiving money.
Calendarius activity roles (`participant`, `teacher`, `organizer`, `assistant`)
remain distinct from agreement roles (`payer`, `receiver`). The family can pay
for a child while the school receives; the teacher need not be either party.
The server derives each authorized Space's economic perspective from the agreed
terms and explicit party association, never from the logged-in user or a contact's
storage Space. See the architecture annex for sharing and acceptance rules.

The legacy `happening-payers.ts` helper uses participant/roleless links for equal
cost attribution and excludes teacher/organizer/assistant links. Preserve this
only as a labeled legacy attribution estimate during migration; its historical
name does not make it evidence of payment liability or agreement acceptance.
Unknown roles remain disclosed. It must not invent teacher income or overwrite
explicit agreement allocations. The full backend cutover removes live client
business calculations and retains the relevant compatibility regression cases.

### Lines that are shown but not summed

- `no-amount` — the source records no amount (an asset renewal with no premium).
  Rendered as a "set a target" affordance. Setting a target makes it countable.
- `unsupported-term` — priced per hour/day/minute/second. The real amount is
  shown with its real term.

Neither is summed as a fake `0.00`, and both are kept outside the per-currency
rollup so no total can accidentally include them.

## Acceptance Criteria

### AC: honest-outlook

production providers supply persisted records or an
  explicit unavailable/empty state; planned, expected and recorded values are
  distinct and no mixed-currency or expected-plus-actual spending total appears.
### AC: manual-entry-journey

a Space member enters income and a recurring
  expense, saves through HTTPS/DALgo, reaches persisted details, and sees the
  monthly outlook update; another authorized member reads the same values.
### AC: auditable-entry-correction

correcting 1000 to 1200 minor units keeps
  immutable before/after, actor, time and reason; current reads show 1200; replay
  does not create another revision and stale/concurrent input cannot overwrite.
### AC: entry-allocation-conservation

multiple contacts and assets may each
  receive exact allocations; each independent dimension sums exactly to amount,
  duplicate or cross-Space targets are rejected before any write.
### AC: entry-calendar-boundaries

once/monthly dates honor inclusive bounds,
  leap years and anchored end-of-month clamping; actual records cannot recur.
### AC: entry-space-authority

nonmembers and revoked members cannot save or
  replay commands; the current document, history and receipt commit atomically.
### AC: source-completeness

capped, failed, unsupported or cancellation-blind
  source reads are disclosed and never presented as complete spending.
The backend withholds each affected total rather than returning a partial sum.
For unchanged source revisions, complete summaries are identical across detail
page sizes and cursors, including when material facts lie outside the first page.
Web and bot clients use the same owner facade and do not recompute business totals.
### AC: reconciled-effects

future expected/bill/payment/import matching counts
  one economic effect and one cash movement, preserves variance and partial
  residuals, and enforces capacity under concurrent matching.
### AC: shared-expense-semantics

a whole-Space 10000-minor-unit bill yields economic
expense 10000; only an explicitly authorized family cohort with 6000 owed
share yields cash -10000, expense 6000 and receivable 4000. Internal Space
receivables are not external assets of the whole Space. Repayment is not income.

### AC: shared-bill-journey

Two authenticated actors retain isolated private household Spaces and explicitly
join a shared household Space. A real Calendarius electricity occurrence owns
its expected amount and related Assetus property. A Splitus bill links that
occurrence, preserves exact paid/owed contact allocations, and produces a Debtus
obligation visible to both actors. Budgetus explains the source expectation and
recorded bill without adding them into one expense. After repayment, both actors
see the cleared obligation, unchanged economic cost and no repayment income,
including after cold reload. The browser journey exercises real owner endpoints
and stored data, including denied private-Space access.
For both actors, the real outlook API returns the same two-month EUR 220 total
with detail page sizes 1 and 50: EUR 100 for the accepted bill plus EUR 120 for
the following month. Following a detail cursor and settling the receivable do
not change that economic total.

### AC: term-cadence-table

every row of the cost-model table above holds,
  including `term=month` on a weekly slot (charged once a month) and a
  fortnightly cadence with a weekly term (cadence ignored). Each row is driven by
  occurrence dates DERIVED FROM ITS OWN CADENCE; feeding every row the same dense
  set of dates hides exactly the bug this table exists to catch.
### AC: standing-commitment-bills-every-month

a yearly membership, a quarterly
  subscription and a monthly fee charged on the 31st each total their full annual
  cost over a 12-month window.
### AC: active-range-clips-billing

a commitment with `activeToISO` in March
  stops being billed after March, and one with `activeFromISO` in October is not
  billed before October; an annual amount is spread evenly across the clipped
  range.
### AC: agreed-pricing-option

A happening offers EUR 15 per lesson and EUR 40 per month. Selecting monthly
for one agreement yields expense EUR 40 for the payer's Space and income EUR 40
for the authorized receiver's Space, using the same agreement/terms identity.
Four or five scheduled lessons do not change that monthly amount. A different
student choosing per-lesson yields EUR 60 or EUR 75 respectively. Catalog-only
prices and unselected alternatives contribute nothing. Changing the catalog
does not silently change accepted terms. Effective-dated changes cannot overlap,
and a contact reference alone cannot grant cross-Space discovery or confirmation.
The real journey confirms the selection, reloads both authorized perspectives
and rejects a nonparty's access through the same owner endpoints.

### AC: real-occurrences

a per-session price costs more in a five-occurrence
  month than a four-occurrence month, counted from real dates.
### AC: months-sum-to-total

for any commitment and window, the per-month
  figures sum exactly to the window total.
### AC: line-identity

two active agreements selecting the same price produce distinct, stable owner
identities. Two alternative catalog prices alone produce no commitment. Ambiguous
legacy flags are disclosed, never silently summed or interpreted as agreements.
### AC: minor-units-round-trip

`12.34 → 1234 → 12.34` through the edit modal,
  with no cent lost to floating point.
### AC: member-normalization

`contactID@spaceID` and `contactID` land in one
  bucket, and per-member totals sum exactly to the currency total.
### AC: currency-segregation

a space with EUR and USD costs produces two
  rollups; no total mixes them.
### AC: guarded-related

reading participants from a `related` map that has no
  `contactus` key returns no members instead of throwing.
### AC: teacher-does-not-pay

a teacher activity link alone creates no payer, receiver or income. Explicit
agreement parties and allocations take precedence. For legacy estimates only,
participant attribution excludes the teacher and conserves the recorded amount;
it is labeled estimated attribution, not evidence that a child owes payment.
### AC: legacy-links-still-pay

a legacy happening whose contacts carry no `rolesOfItem` retains its previous
attribution estimate with legacy provenance. This creates no acceptance record
and cannot override explicit agreement parties or allocations.
### AC: unknown-role-never-splits

in legacy attribution, an unknown-only role is excluded and disclosed; an
explicit participant role remains eligible for attribution. Neither case asserts
payment liability. New agreements use their explicit financial roles.
### AC: excluded-not-summed

amountless and unsupported-term lines are visible
  and absent from every total.

Covered by `budget-projection.spec.ts` (100% statement/line/function coverage of
the projection module), `happening-payers.spec.ts` (100% statement, branch,
function and line coverage of the payer rule) and
`edit-budget-line-modal.component.spec.ts`.

## Open Questions

- Future AI work: choose the first measured experiment, provider data/retention
  policy and explicitly permitted auto-apply scope. The recommended experiments
  and Bills inbox naming are in the linked Idea; these decisions do not block
  the current deterministic Budgetus implementation. Generic channel and mail
  ingress ownership remains in the Integration Channels Feature.

- ~~Overrides live in `localStorage`; the intended store is Firestore.~~
  **Settled** — see [budget-overrides](../budget-overrides/README.md).
  Overrides are stored per space at
  `/spaces/{spaceID}/ext/budgetus/overrides/{overrideID}`, written over HTTP and
  read via member-gated client Firestore. The projection surface did not change;
  `applyOverrides` gained series-key matching, and the store became an
  Observable seam so a change made by another member reaches an open page.
- Legacy happening attribution remains equal under the source participant rule.
  Manual entries use conserved exact allocations; weighted attendance requires
  source-owned per-occurrence data before that adapter can support it.
- Reconciliation, Splitus/Debtus correction support, cancellation-aware owner
  projection and real-member deployment acceptance remain explicit plan stages.
  They are not covered by the existing projection test suite.
- A standing commitment whose host supplies no `activeFromISO`/`activeToISO`
  keeps being billed to the end of the window even if it has ended. The channel
  now exists; filling it depends on each host knowing the dates.

---
*This document follows the https://specscore.md/feature-specification*
