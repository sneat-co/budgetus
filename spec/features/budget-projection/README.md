---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Budget projection

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=request-change) |
**Status:** Implementing
**Date:** 2026-09-06
**Owner:** alex
**Source Ideas:** —

## Summary

Budgetus gives a Space a useful view of known income, commitments, recorded
spending, and likely exposure without requiring members to record every
purchase. The picture grows from manual Budgetus entries and facts already
owned by Calendarius, Assetus, Splitus, and Debtus.

Selected happening agreements and asset renewals become per-currency,
per-month and per-member budget lines. Legacy expense flags remain estimates
with explicit provenance; they are not evidence of bilateral agreement.

Budgetus reads those facts through owner facades and produces one
server-authored outlook. It does not copy their schedules or ledgers. The
result remains useful with partial information and never claims to be a bank
balance or a complete account of spending.

Authoritative calculation and reconciliation live in the Budgetus backend
(`backend/projection4budgetus`). Clients consume that server read model and do
not recompute business totals. The cost model, line identity, and units below
remain requirements of that cutover.

The [financial outlook architecture and audit](financial-outlook.md) records the
2026-09-06 source inventory and extends this Feature with source ownership,
manual income and expense entries, state separation, allocation, immutable
correction history, and the cross-extension roadmap. The
[implementation plan](../../plans/financial-outlook.md) distinguishes the first
additive slice from reconciliation and owner-integration follow-ups. The annex
describes the code inspected on that date, including the client projection that
this cutover removed.

The term-normalized monthly cost below is an estimate of regular cost, not a
prediction of cash payment dates. In particular, annual prices spread over
months must not hide their eventual full payment.

The design-only [AI agents idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/financial-life-agents.md)
inventories future background enrichment, proactive explanations, in-app
conversation and external-agent access, including a private Space Bills inbox
for auto-forwarding. No AI behavior is implemented by this Feature. Future
agents consume the same source provenance and use owner commands with existing
financial guards; their proposals are not verified financial facts.

## End-to-end journey

1. A member records salary and mortgage and immediately sees known expected
   income and expense, separated by currency.
2. Paid activities and renewals already managed by the Space add expected
   commitments with links back to their owning records.
3. A Splitus bill records the actual payment for a known commitment. Budgetus
   matches its immutable source identity and uses the actual amount for that
   economic period rather than adding expected and actual together.
4. Debtus records another party's repayment. The receivable falls to zero;
   Budgetus keeps the original economic expense and adds no income.
5. When any source is incomplete, valid independent details remain visible but
   affected totals are unavailable and the UI says information may be missing.

Observable good result: every total comes from the complete server query for
the requested Space and period. Changing the explanation page size or cursor
does not change it.

## Ownership and authority

- Calendarius owns happenings, occurrences, cancellations, price options,
  selected agreements, and effective intervals.
- Assetus owns assets and renewal facts.
- Splitus owns bills, payments, economic shares, and captured source identity.
- Debtus owns obligations, receivables, and settlement progress.
- Budgetus owns manual entries, targets, audit revisions, and the composed
  outlook response.

All records are Space bounded. The backend authorizes the actor and performs
recurrence, allocation, reconciliation, arithmetic, completeness, and
aggregation. Web, mobile, bot, and other clients render the response and may
sort or group only the visible rows. All money uses integer minor units and no
total mixes currencies.

### Due financial obligations on the calendar

An issued unpaid bill or invoice is a payable or receivable owned by Debtus. It
is distinct from an expected bill or commitment whose invoice has not been
issued, and from the existing Splitus bill, which records an actual payment and
its economic shares. Debtus remains authoritative for principal, partial
settlement, outstanding balance, status, and every financial transition.

When an obligation has a due date, Debtus can create and maintain a generic
linked Calendarius happening so the date appears in the calendar and todo
views. Calendarius does not import Debtus models or learn financial semantics.
The Calendar-owned happening contains a generic owner link, stable source,
obligation and installment identity, and the presentation data needed to
navigate back to the obligation. It carries no price and does not copy the
amount, currency, balance, or settlement state, so Budgetus cannot count it as
another financial effect. The generic link grants no write authority over the
Debtus record.

A due date is a date-only calendar fact. It is neither midnight in an inferred
timezone nor an all-day event with a 24-hour duration. Owner lifecycle commands
must create, reschedule, and retire the linked happening idempotently through a
generic backend facade. Completing the todo presentation cannot mark the debt
paid or bypass Debtus mutation authority; settlement in Debtus drives the
appropriate linked-happening state. Implementation of this integration is
pending while the existing generic happening support is verified.

A normal Listus item with a due date can use the same pattern: the item links to
one canonical date-only Calendarius happening instead of maintaining a second
editable due date. Debtus may optionally place an unpaid obligation or
installment in a selected Listus todo list. This placement is a view of the same
source obligation, not a requirement that every Debtus obligation pass through
Listus.

The Debtus-created Listus item and its Calendarius happening carry the same
stable source, obligation and installment identity. Owner lifecycle commands
reuse those identities so retries do not create parallel todo items or calendar
rows. A canonical Calendar happening may link both the Debtus obligation and
the Listus item; it must not be duplicated once for each extension reference.

Ordinary Listus items retain their normal active/done behavior. A
source-managed financial item needs a guarded completion path: checking it in
Listus may navigate to or invoke a generic owner action, but cannot directly
confirm payment or independently mark the obligation settled. Debtus confirms
the financial mutation and then updates the linked Listus and Calendarius
presentations. Today Listus items have only active/done status and no due-date,
source-link, uniqueness, or source-managed-completion fields, while the current
completion facade directly rewrites item status. Those reusable contract and
completion guards remain implementation work.

## Cost model

Apply the following calculations only to the selected agreement's terms, where
*quantity* is its explicitly agreed quantity. A legacy unambiguous
`expenseQuantity >= 1` remains a recorded estimate using that multiplier;
multiple ambiguous alternative flags require selection and are not summed.
See [pricing options and the agreed deal](financial-outlook.md#pricing-options-and-the-agreed-deal)
for party roles, confirmation, migration, and opposite Space perspectives.

The backend applies these rules to owner-issued periods
(`AllocateTermCost` and `ProjectFinancialCommitments` in
`backend/projection4budgetus`). It does not multiply a price term by the
happening cadence, and it does not invent occurrence dates.

| `term.unit` | monthly cost | cadence |
|---|---|---|
| `single` | `amount x quantity x occurrences in that month` | **drives the cost** |
| `week` | `amount x quantity x (52/12) / term.length` | ignored |
| `month` | `amount x quantity / term.length` | ignored |
| `quarter` | `amount x quantity / (3 x term.length)` | ignored |
| `year` | `amount x quantity / (12 x term.length)` | ignored |
| `day`, `hour`, `minute`, `second`, or an unknown unit | **excluded** — shown with its real term, never summed | ignored |

Term multiplication is **never** combined with occurrence expansion. `single` is
the only term whose cost scales with how often the thing happens, and so the
only one that reads occurrence dates.

Occurrence counts come from **real occurrence dates** supplied by the owner, not
from extrapolating the cadence. That is what makes a five-session month cost
more than a four-session one.

**Which months a price bills in depends on its term:**

- `single` bills only in the months the happening **actually occurs** in.
- Every other term is a **standing commitment**: it bills in every month of the
  window it is in force, whatever the cadence. An active standing commitment
  remains visible when no attendance date falls in the window.

Which months a standing commitment is in force comes from its **active range**
(`activeFromISO`..`activeToISO`), clipped to the window, as owner-issued
periods. A membership that starts in March or ends in September bills exactly
those months. A one-off bills only in its own month.

When the owner supplies no range, the commitment is in force for the whole
requested window. The fallback cannot be "first to last occurrence month": a
yearly commitment has exactly one occurrence in a twelve-month window, so that
rule would bill 1/12 of its real cost. The trade-off is that without a range a
commitment that has quietly ended keeps being billed, so an owner that knows
the end date must send it.

Billing a term price only in months-with-occurrences understates the budget by
the sparseness of the cadence: an annual membership would show 1/12 of its
cost, a quarterly one 4/12, and a monthly fee billed on the 31st would skip
months that have no 31st.

### Rounding

All arithmetic is in integer minor units; rounding is **half-up**.

A term-based commitment spanning *k* months rounds its exact rational window
total once, then distributes whole minor units evenly. Earlier months win ties
for remainder cents. Months sum exactly to the window total and cannot become
negative. This replaces the old final-month remainder rule, which could yield a
negative last month for a sub-cent monthly estimate. Multiplication, division,
and aggregate sums are checked before conversion to a safe integer.

The combined expected headline in [Manual facts](#manual-facts) is a separate
per-currency position. It is not an average of whichever month the window
starts in, and it does not replace the conserved window total of a standing
commitment.

## Line identity

`happening:{happeningID}:{priceID}:{occurrenceMonthISO}`, built by
`happeningBudgetLineID()` in the contract, is the legacy display identity.
Agreement projections must additionally identify the agreement so two
enrollments on the same price cannot collide. The owner supplies this opaque
identity. Catalog alternatives yield no financial line until selected; clients
must not construct matching keys from display rows.

Overrides are **not** keyed by the month-specific id. An override key drops the
month (`happening:{happeningID}:{priceID}`) so one target covers every month a
series bills in; see [budget-overrides](../budget-overrides/README.md). A line
id still matches an override exactly, which is how renewals — and overrides
saved before that decision — keep working.

Asset renewals use `asset-renewal:{assetID}:{kind}:{dueOn}` — kind and due date
included so two renewals of the same asset never share an id.

## Units and attribution

`IMoney.value` is an **integer number of minor units**: €12.34 is `1234`. This
matches the backend wire form (`money.Amount` / `decimal.Decimal64p2`).

There is exactly one convention. Conversion happens only at the edges:

- Rendering: `value | decimal64p2 | currency: currency`.
- The edit modal: seed `÷100`, save `×100` (rounded, because `12.34 * 100` is
  `1233.9999999999998` in binary floating point).

Rollups are segregated **per currency**; amounts are never summed across
currencies.

Costs are attributed to explicit agreement beneficiaries and assets
independently of who pays or receives. Within an authorized Space, normalized
contact addresses identify one attribution target. Equal allocation is one
explicit allocation mode; exact amounts or shares may be supplied by the owner.
Each dimension must conserve its total, with deterministic minor-unit
remainders. A missing dimension is unattributed; it is not permission to infer
financial responsibility.

### Financial parties and activity roles

Being linked to a happening is not the same as owing or receiving money.
Calendarius activity roles (`participant`, `teacher`, `organizer`, `assistant`)
remain distinct from agreement roles (`payer`, `receiver`). The family can pay
for a child while the school receives; the teacher need not be either party.
The server derives each authorized Space's economic perspective from the agreed
terms and explicit party association, never from the logged-in user or a
contact's storage Space. See the architecture annex for sharing and acceptance
rules.

The former client `happening-payers.ts` helper was removed with the
backend-authoritative cutover. Its compatibility rules remain. Participant and
roleless links are a labeled legacy attribution estimate and exclude
teacher, organizer, and assistant links. That historical behavior is not
evidence of payment liability or agreement acceptance. Unknown roles remain
disclosed. Legacy attribution must not invent teacher income or overwrite
explicit agreement allocations.

### Lines that are shown but not summed

- `no-amount` — the source records no amount (an asset renewal with no premium).
  Rendered as a "set a target" affordance. Setting a target makes it countable.
- `unsupported-term` — priced per hour, day, minute, or second. The real amount
  is shown with its real term.

Neither is summed as a fake `0.00`, and both are kept outside the per-currency
rollup so no total can accidentally include them.

## Manual facts

A manual entry is income or expense in one of three separate states: planned,
expected, or actual. An actual entry occurs once. Monthly entries use an
anchored day of month, clamped to the real month end, within an inclusive date
range. Contact and asset allocations conserve the amount exactly. Corrections
retain immutable revisions.

The three states are not reconciled with each other. Debt settlement is not a
manual income category: repayment changes a Debtus receivable or payable and
does not create income or expense.

### Combined expected headline

The server combines manual expected facts with source-owned known expected
facts per currency. It reports expected income, expected commitments, and their
difference as the expected position. It never includes planned, actual, or
effective values in this headline.

When manual and connected records both contribute to the same direction and
currency, matching is unavailable and the response warns that they may overlap.
Opposite directions cannot describe the same effect: manual salary plus a
Calendarius class expense does not trigger that warning. An incomplete input or
unsafe aggregate makes all affected headline amounts unavailable.

## Source-owned commitments

Calendarius supplies owner-issued occurrence rows and selected agreement
charges. Budgetus never recreates recurrence from cadence. Occurrence evidence
explains scheduled count, quantity, date adjustments, cancellations, and
financial uncertainty across the requested outlook window.

A catalog may offer €15 per lesson or €40 per month. These are alternatives,
not additive commitments. One option must be selected for an agreement before
it becomes authoritative; Budgetus never chooses or sums catalog options.

Two journeys remain distinct:

- **Record an existing agreement** records terms the reporting Space already
  knows. It can immediately add an expected expense for that Space without
  claiming another person or Space accepted it.
- **Bilateral agreement** will record confirmation by the other party. Receiver
  income appears only in an explicitly authorized Space perspective. This is
  future work and is not claimed by the current MVP.

### Coverage is independent of charges

An owner-issued coverage fact says which happening or subject scope is governed
by a verified agreement. Coverage remains authoritative outside the effective
interval: an ended agreement emits no future charge but its old catalog price
must not reappear as a phantom expense; a future agreement emits nothing before
it starts without reviving catalog pricing.

Whole-happening coverage can govern the whole happening. Subject coverage
suppresses only facts whose subject identity is fully proven. Partial overlap or
missing subject proof remains ambiguous and makes the affected total
unavailable. The existence of one emitted charge never proves wider coverage.

Coverage is repeated consistently on each owner page and bound into the source
snapshot digest. A changed snapshot invalidates later cursors.

## Expected, actual, and reconciliation

An agreement charge is an expected economic effect. A Splitus bill is an actual
payment and allocation. A Debtus record is an obligation and its settlement.
They are related facts, not interchangeable transactions.

Reconciliation requires the immutable identity captured when the bill was
accepted: owner Space, agreement, enrollment, charge, occurrence, temporal
basis, economic period, direction, and invoice eligibility. Matching by title,
merchant, current amount, or price alone is insufficient.

If an accepted bill records expected €120 and actual €100, then the owner later
corrects the expectation to €130, Budgetus shows:

- recorded actual €100;
- expected when recorded €120 and captured variance −€20;
- current expected €130 and current variance −€30;
- effective expense €100, never €230.

The captured amount and attribution remain immutable history. Current owner
values remain separately visible. Principal repayment, borrowing, receivable
settlement, and same-Space transfer are neither income nor expense. Payer
expense and receiver income appear only when supplied by the owner source;
Budgetus never infers direction from participant roles.

## Completeness and paging

The response separates full-window summaries from paginated explanation rows.
Currency, month, contact, and asset totals are calculated before detail paging.

Completeness is tracked for manual entries, Calendarius commitments and
agreements, Splitus bills, Assetus renewals, attribution, and reconciliation.
When a source is capped, fails, or changes during cursor replay:

- independent valid details can remain visible;
- affected expected, actual, effective, contact, or asset totals are omitted;
- an omitted amount means unavailable, not zero;
- a complete empty source returns explicit zero or an honest empty state;
- the UI says that some information could not be loaded.

## Acceptance Criteria

- **ac:partial-is-useful** — salary and mortgage alone provide value without
  requiring daily spending entry.
- **ac:states-stay-separate** — planned, expected, and actual manual values are
  separate by currency and month.
- **ac:real-occurrences** — per-attendance costs use owner-issued occurrences,
  including date boundaries and explicit uncertainty. A per-session price costs
  more in a five-occurrence month than a four-occurrence month, counted from
  real dates.
- **ac:one-selected-price** — catalog alternatives are never guessed or summed.
- **ac:coverage-without-charge** — ended and future agreements do not emit
  out-of-range charges or resurrect governed catalog prices.
- **ac:subject-coverage-is-exact** — one child's selected agreement cannot hide
  another child's unresolved price.
- **ac:captured-current-variance** — corrections preserve the captured baseline
  and show current variance without double counting.
- **ac:repayment-is-not-income** — Debtus repayment changes outstanding state
  without changing the expense or income totals.
- **ac:transfer-is-neutral** — an owner-classified transfer contributes to
  neither income nor expense.
- **ac:due-obligation-link** — a dated unpaid obligation appears as a generic
  date-only happening without copying money or allowing todo completion to
  settle it.
- **ac:one-due-task-identity** — an optional Listus payment task and its Calendar
  representation reuse one source-obligation-installment identity and one
  canonical due date without duplicate rows.
- **ac:paging-independent** — page size 1, page size 50, and later cursors have
  identical full-window currency, month, contact, and asset summaries.
- **ac:incomplete-withholds** — incomplete sources never turn a detail page into
  a total or an unavailable amount into zero.
- **ac:source-explained** — detail retains the owner link, source identity,
  occurrence evidence, allocations, and history needed to explain a figure.

- **ac:honest-outlook** — production providers supply persisted records or an
  explicit unavailable or empty state; planned, expected, and recorded values
  stay distinct, and no mixed-currency or expected-plus-actual spending total
  appears.
- **ac:manual-entry-journey** — a Space member enters income and a recurring
  expense, saves through HTTPS/DALgo, reaches persisted details, and sees the
  monthly outlook update; another authorized member reads the same values.
- **ac:auditable-entry-correction** — correcting 1000 to 1200 minor units keeps
  immutable before/after, actor, time, and reason; current reads show 1200;
  replay does not create another revision, and stale or concurrent input cannot
  overwrite.
- **ac:entry-allocation-conservation** — multiple contacts and assets may each
  receive exact allocations; each independent dimension sums exactly to the
  amount, and duplicate or cross-Space targets are rejected before any write.
- **ac:entry-calendar-boundaries** — once and monthly dates honor inclusive
  bounds, leap years, and anchored end-of-month clamping; actual records cannot
  recur.
- **ac:entry-space-authority** — nonmembers and revoked members cannot save or
  replay commands; the current document, history, and receipt commit atomically.
- **ac:source-completeness** — capped, failed, unsupported, or
  cancellation-blind source reads are disclosed and never presented as complete
  spending. The backend withholds each affected total rather than returning a
  partial sum. For unchanged source revisions, complete summaries are identical
  across detail page sizes and cursors, including when material facts lie
  outside the first page. Web and bot clients use the same owner facade and do
  not recompute business totals.
- **ac:reconciled-effects** — expected, bill, payment, and import matching
  counts one economic effect and one cash movement, preserves variance and
  partial residuals, and enforces capacity under concurrent matching.
- **ac:shared-expense-semantics** — a whole-Space 10000-minor-unit bill yields
  economic expense 10000; only an explicitly authorized family cohort with a
  6000 owed share yields cash -10000, expense 6000, and receivable 4000.
  Internal Space receivables are not external assets of the whole Space.
  Repayment is not income.
- **ac:shared-bill-journey** — two authenticated actors retain isolated private
  household Spaces and explicitly join a shared household Space. A real
  Calendarius electricity occurrence owns its expected amount and related
  Assetus property. A Splitus bill links that occurrence, preserves exact
  paid/owed contact allocations, and produces a Debtus obligation visible to
  both actors. Budgetus explains the source expectation and recorded bill
  without adding them into one expense. After repayment, both actors see the
  cleared obligation, unchanged economic cost, and no repayment income,
  including after cold reload. The browser journey exercises real owner
  endpoints and stored data, including denied private-Space access. For both
  actors, the real outlook API returns the same two-month EUR 220 total with
  detail page sizes 1 and 50: EUR 100 for the accepted bill plus EUR 120 for
  the following month. Following a detail cursor and settling the receivable
  do not change that economic total.
- **ac:term-cadence-table** — every row of the cost-model table holds, including
  `term=month` on a weekly slot (charged once a month) and a fortnightly cadence
  with a weekly term (cadence ignored). Each row is driven by occurrence dates
  derived from its own cadence; feeding every row the same dense set of dates
  hides the bug this table exists to catch.
- **ac:standing-commitment-bills-every-month** — a yearly membership, a
  quarterly subscription, and a monthly fee charged on the 31st each total
  their full annual cost over a 12-month window.
- **ac:active-range-clips-billing** — a commitment with `activeToISO` in March
  stops being billed after March, and one with `activeFromISO` in October is
  not billed before October; an annual amount is spread evenly across the
  clipped range.
- **ac:agreed-pricing-option** — a happening offers EUR 15 per lesson and EUR 40
  per month. Selecting monthly for one agreement yields expense EUR 40 for the
  payer's Space and income EUR 40 for the authorized receiver's Space, using
  the same agreement and terms identity. Four or five scheduled lessons do not
  change that monthly amount. A different student choosing per-lesson yields
  EUR 60 or EUR 75 respectively. Catalog-only prices and unselected
  alternatives contribute nothing. Changing the catalog does not silently
  change accepted terms. Effective-dated changes cannot overlap, and a contact
  reference alone cannot grant cross-Space discovery or confirmation. The real
  journey confirms the selection, reloads both authorized perspectives, and
  rejects a nonparty's access through the same owner endpoints.
- **ac:months-sum-to-total** — for any commitment and window, the per-month
  figures sum exactly to the window total.
- **ac:line-identity** — two active agreements selecting the same price produce
  distinct, stable owner identities. Two alternative catalog prices alone
  produce no commitment. Ambiguous legacy flags are disclosed, never silently
  summed or interpreted as agreements.
- **ac:minor-units-round-trip** — `12.34 → 1234 → 12.34` through the edit
  modal, with no cent lost to floating point.
- **ac:member-normalization** — `contactID@spaceID` and `contactID` land in one
  bucket, and per-member totals sum exactly to the currency total.
- **ac:currency-segregation** — a Space with EUR and USD costs produces two
  rollups; no total mixes them.
- **ac:guarded-related** — reading participants from a `related` map that has no
  `contactus` key returns no members instead of throwing.
- **ac:teacher-does-not-pay** — a teacher activity link alone creates no payer,
  receiver, or income. Explicit agreement parties and allocations take
  precedence. For legacy estimates only, participant attribution excludes the
  teacher and conserves the recorded amount; it is labeled estimated
  attribution, not evidence that a child owes payment.
- **ac:legacy-links-still-pay** — a legacy happening whose contacts carry no
  `rolesOfItem` retains its previous attribution estimate with legacy
  provenance. This creates no acceptance record and cannot override explicit
  agreement parties or allocations.
- **ac:unknown-role-never-splits** — in legacy attribution, an unknown-only role
  is excluded and disclosed; an explicit participant role remains eligible for
  attribution. Neither case asserts payment liability. New agreements use their
  explicit financial roles.
- **ac:excluded-not-summed** — amountless and unsupported-term lines are visible
  and absent from every total.

Standing-commitment arithmetic is covered by `backend/projection4budgetus`
(`term_cost_test.go`, `financial_commitments_test.go`, and the outlook tests).
Override keys remain covered by `budget-override-keys.spec.ts`, and the edit
modal by `edit-budget-line-modal.component.spec.ts`. The client modules
`budget-projection.ts` and `happening-payers.ts` were removed when the outlook
became server-authored; the requirements above still apply.

## Dated task MVP implementation journey

The dated Listus and Debtus task integration is required for this MVP. Its
implementation and browser acceptance are pending; the financial journeys
below do not establish completion of this additional scope.

1. A Space member adds an ordinary Listus to-do with a due date. After saving,
   the item remains in its list and one date-only task appears on that day in
   Calendarius without another user action. Cold reads retain the relationship;
   no time, duration, or financial charge is invented.
2. The member changes the date. The same happening appears on the new day and
   disappears from the old day. Removing the date removes the calendar
   placement without deleting the Listus item. Completing and reopening an
   ordinary item updates its linked task consistently.
3. A member gives an existing Debtus obligation a due date and optionally
   selects a Listus to-do list. Debtus, Listus, and Calendarius link to the same
   obligation/task identity. Retrying the operation creates no additional item
   or happening. The list placement is optional, not a prerequisite for a debt
   to appear in the calendar.
   Standard Sneat Linkage stores reciprocal Debtus-to-happening and
   Listus-item-to-happening relationships: the happening links back to both
   owners. A dedicated source identity used for idempotency does not replace
   these relationships. Acceptance must resolve both backlinks to their real
   source records, including the particular embedded Listus item.
   The approved Linkage extension adds an optional `ItemRef.subPath` to the
   real containing document reference. Listus uses `/items/@id=<itemID>`;
   Debtus resolves `/latestReceipt/obligations/@lineID=<lineID>` against its
   current source state. These are stable-key selectors, never array positions
   or arbitrary executable JSONPath. The owner verifies exactly one match and
   current access; failure cannot silently fall back to the containing document.
   Existing document-only references retain their representation. Relationships
   to different sub-items coexist under standard Linkage `subPaths`, while
   `relatedIDs` distinguish the full reference. Mutable Debtus line linkage
   must not rewrite immutable financial receipts.
4. Opening the payment task from either surface reaches the authorized Debtus
   payment flow. A partial repayment leaves the task open. Final repayment
   completes it on both surfaces after cold reload, while Budgetus income and
   economic expense remain unchanged. A plain completion API request cannot
   bypass the financial owner. A nonmember cannot read or mutate the task.
5. Removing a list placement preserves the debt and its calendar obligation.
   Cancelling or correcting the source follows its audited owner lifecycle;
   hiding a task cannot cancel money owed. A reopened source obligation must
   not retain a misleading completed task.

Implementation order and verification:

- Shared contracts and Calendarius: generic linked task identity, date-only
  validation, transaction-aware mutation, revision/replay rules, existing
  calendar read/index integration, and generic source navigation. Verify real
  dates, rescheduling, source authorization, idempotency, and rollback.
- Listus: ordinary due-date commands and UI, optional source-managed placement,
  and completion guards. Verify ordinary done/reopen, removal, duplicate
  placement, and refusal of source-managed completion through ordinary APIs.
- Debtus: due-date commands and UI, optional list placement, and partial/full
  settlement integration. Verify source authority, immutable change history,
  retries, and atomic failure across the owner ports.
- Host and browser acceptance: bind implementations through public contracts;
  run both journeys above with real authenticated HTTPS writes and cold reads.
  Extend the shared-bill journey to retain its contacts, asset, membership, and
  Budgetus neutrality assertions. No seeded financial fixtures or intercepted
  successful responses count as acceptance.

Existing records remain readable without new links. The integration adds links
when a due date or placement is explicitly saved; it does not infer dates from
service periods, silently backfill every debt, or reinterpret a paid Splitus
bill as an unpaid vendor invoice.

## Linked-task implementation checkpoint

The local shared Linkage implementation adds optional stable `ItemRef.subPath`
selectors and preserves existing document-reference serialization. Nested
relationship entries live under the containing document's `subPaths` map.
Physical-document search indexes remain compatible; additional exact subpath
indexes distinguish embedded items. Owner resolvers are bound to request
contexts, perform authorization and exact selection, and return staged DALgo
updates. Unknown resolvers, malformed selectors, and unauthorized spaces fail
closed without falling back to the containing document.

The complete Linkage package suite passes locally, including parent/sibling
preservation, independent embedded-role correction, JSON round trips, malformed
paths, orphan indexes, owner dispatch, and cross-space refusal. Calendar native
date-only task planning and ordinary-mutation guards also pass local backend
checks. These are implementation checkpoints, not completed browser acceptance:
Listus ordinary due editing, Debtus placement/settlement orchestration, and host
navigation must still be verified together through the persisted journeys above.

## Due-task integration checkpoint (2026-09-07)

The local composed implementation now writes Debtus, optional Listus todo, and
native date-only Calendarius task links in one DALgo transaction. Source-line
identities remain opaque and retain the financial contract's 512-byte boundary.
DALgo transaction wrappers now preserve stable identity, with regression tests
for non-comparable adapter internals; prepared writes remain bound to their
original transaction.

The integrated app passes 37 unit tests and its production build. The Calendar
reader passes 20 focused tests, including Space-qualified reference handling and
cross-Space rejection. The real Listus due-task journey passes: create and cold
reload an item, save its date, display the exact Calendar task, reorder without
changing its identity, reschedule, cold-read the canonical date, complete,
reopen, and clear the date while retaining the item.

Debtus UI passes 34 tests, including independent saved reminder drafts,
unchanged-request retry identity, and rejection of late responses after route
changes. Core and Debtus tests verify explicit legacy capability adoption is
atomic with the due-date change: unauthorized parties cannot enable it, a failed
Calendar write rolls back activation, and passive reads cannot restore a removed
capability. The real legacy-debt browser journey passed: fresh contact and
transfer, explicit capability adoption, dated Calendar/Listus links, cold reload,
partial repayment, full repayment, and removal of the repayment action. The
expanded shared-bill browser journey passed on 2026-09-07 after three
composed-stack fixes (see below); unit/build results were never reported as
acceptance.

### Expanded shared-bill acceptance (2026-09-07)

The integrated Sneat.app journey `tests/splitus/housemates-live.spec.ts` now
also proves the due-task expansion on the real local stack: the owner adds a
dated payment reminder to the EUR 40 receivable from the Debtus settlement
page, all six directed persisted Linkage assertions hold across the Debtus
source line, the Calendar task and the Listus item, the Calendar day view
renders the task and clicking it opens the exact Debtus source obligation, a
EUR 1.23 partial repayment leaves EUR 38.77 outstanding with the task still
active, and the full repayment completes the task while the day view keeps
showing the monthly "Shared home electricity" happening as its loaded-state
proof. Playwright receipt: `test-results/splitus-live/.last-run.json` in the
app worktree reads `passed` with no failed tests (1/1, 12.1 s).

Three defects blocked that run and are fixed locally with regression tests:

- Calendar's day view rendered a non-reactive slot list, so asynchronously
  loaded due tasks showed "Nothing scheduled" (calendarius `bea0619`).
- The Debtus calendar-task navigator matched only `id@spaceID` linkage keys
  while Calendar persists the canonical bare same-Space id, so the click never
  navigated (debtus `5de0eb7`; both forms resolve, foreign Spaces never do).
- The shared repayment-receipt parser rejected the `dueDateTask` field that
  the status read already accepted, so an applied partial repayment surfaced as
  an invalid receipt (sneat-ext-contracts `0d375ee`).

Monthly recurring happenings without weekdays were also omitted from the day
view. They are now grouped separately and shown on their anchored day of month,
clamped to the month end, as presentation only (calendarius `0247ae8`);
occurrences and charges stay backend-authoritative. Calendar UI suite 229/229,
Debtus UI 36/36, Debtus contract 49/49.

See [continuation checkpoint](CONTINUATION.md) for exact local worktrees,
evidence, remaining implementation, and restart instructions.

## Validation state

Landed 2026-09-10: every repository of the stream is on `origin/main` with
releases (budgetus backend v0.4.0, @sneat/extension-budgetus 0.6.0); the
per-repository receipt is in `CONTINUATION.md` ("Landing receipt").

Local automated validation covers manual month boundaries and allocations,
income/expense/transfer separation, immutable expected/actual reconciliation,
Debtus repayment neutrality, agreement coverage for ended, future,
whole-happening and subject scopes, incomplete-source withholding, cursor
snapshot checks, and page-independent summaries. The paired Budgetus runtime
and UI compile locally, and the Budgetus UI test suite passes.

Three persisted browser journeys have additional local evidence:

- `tests/budgetus/manual-entry-live.spec.ts` creates a fresh family Space through
  HTTPS, then uses the UI to record monthly expected salary of EUR 2,000 and a
  one-time expected expense of EUR 10. It corrects the expense to EUR 12, cold
  reloads the detail page, proves revision 1 still contains EUR 10 and revision
  2 contains EUR 12, and verifies the full-window server outlook and rendered UI
  show EUR 6,000 expected income, EUR 12 expected expense, and EUR 5,988 expected
  position. It passed locally without direct financial writes, response
  interception, or fixture data.
- The standalone Splitus browser journey at
  `apps/splitus-app-e2e/src/authenticated-journey.spec.ts` proves two members can
  join a housemates Space, persist a EUR 100 shared bill with EUR 60/EUR 40
  economic shares, partially and fully repay the EUR 40 receivable, and cold
  reload the settled state. The backend outlook check proves repayment leaves
  Budgetus income at zero and does not change the original economic expense.

- The integrated Sneat.app journey at
  `tests/splitus/housemates-live.spec.ts` creates a fresh shared Space and proves
  that the guest cannot access it before accepting an invitation. It also
  proves that each actor's private Space remains isolated before and after the
  guest joins. A known Calendarius commitment supplies the exact EUR 120 monthly
  charge. The UI records a EUR 100 shared bill with EUR 60/EUR 40 contact
  allocations and EUR 100 asset attribution. Budgetus then shows EUR 100 for
  the reconciled current month and EUR 120 for the next month. Debtus repayment
  reduces the EUR 40 receivable to zero; both actors can cold-read the settled
  result, while the backend keeps income at zero. Page sizes 1 and 50 and the
  next cursor return identical full-window totals. The real local journey passed
  1/1 in 7.9 seconds without intercepted responses or fake financial records.

The Calendarius selected-option browser journey at
`tests/financial-agreements/selected-payment-option.live.spec.ts` also passed
1/1 in 2.7 seconds. It selects one monthly price for an existing agreement,
cold reloads the saved terms, corrects them, and proves the earlier revision is
retained in history. These changes are locally validated but unpublished.
### Bilateral agreement acceptance (2026-09-07)

Founder decisions (verbatim, 2026-09-07): "No manual enter of space id. We
have standard way of linking contacts between spaces. We should use invitus or
other way to connect same logical contact across multiple spaces", and the
earlier local-only instruction is lifted ("1 lift").

The contact-based two-Space Calendarius journey
`frontend/tests/financial-agreements/bilateral-agreement.live.spec.ts` passed
1/1 on the live local stack (runner `/private/tmp/budgetus-run-bilateral.py`,
log `/private/tmp/budgetus-bilateral-e2e.log`, 9.0s) after the contact-offer
rewrite, and the shared-bill regression `tests/splitus/housemates-live.spec.ts`
passed 1/1 in the same composition. Journey: the owner Space creates a person
contact and a personal invite with member role `customer`; the counterpart
user claims it, which links `contact.userID` without granting membership of
the owner Space. The owner opens the happening, chooses the price, "Our Space
receives", picks the contact in the standard contact picker, switches to
"Offer for confirmation" and offers; the card shows "Offered to <contact> ·
awaiting confirmation" and Confirm our side / Copy offer link / Withdraw. The
counterpart signs in, opens the space-agnostic `/payment-offer` link, picks
their own family Space in the chooser, sees "Your Space pays EUR 40.00" and
Offered, confirms, sees Confirmed. The charge query returns the same charge
identity in both Spaces (expense for the counterpart, income for the owner);
the counterpart's revoke returns the agreement to Offered and empties its
charges; a non-member read of the owner's agreement is denied. A contact
without a linked user gets an "Invite <contact> to Sneat.app" row instead of
confirm actions.

Backend: contact parties are authorised through the
`FinancialAgreementContactUserResolver` port implemented by Contactus
(`facade4contactus.ContactUserResolver`, contactus `0d6acc7`) and wired by the
host (sneat-go `11a217d4`); grants carry the party; the offer view exposes
`yourParty` (calendarius `b0243de`, `b681380`, `3e01807`). UI: calendarius
`a585fda`, `6fb2c82`, `4a5afff`; sneat-apps top-level `payment-offer` Space
chooser `8c690a480`. Calendar UI suite 236/236, runtime 25/25, runtime
production build green.

Residual (primary agent's assumptions, not founder rulings): economic rollups
across each party's private Space; `yourParty` still needs to reach the
published `@sneat/extension-calendarius-contract`; landing of all 13 stream
worktrees is in progress (see CONTINUATION.md).

## Open Questions

- A future effective position requires explicit manual-to-source
  reconciliation. It must not add expected and actual facts together.
- Bank imports need immutable external identity, duplicate detection,
  corrections/reversals, and matching to these source effects. Import is not in
  this MVP.
- Exchange-rate reporting is future work; currencies remain separate.
- Future AI work: choose the first measured experiment, provider data and
  retention policy, and explicitly permitted auto-apply scope. The recommended
  experiments and Bills inbox naming are in the linked Idea; these decisions do
  not block the current deterministic Budgetus implementation. Generic channel
  and mail ingress ownership remains in the Integration Channels Feature.
- Legacy happening attribution remains equal under the source participant rule.
  Manual entries use conserved exact allocations; weighted attendance requires
  source-owned per-occurrence data before that adapter can support it.
- A standing commitment whose owner supplies no `activeFromISO`/`activeToISO`
  keeps being billed through the requested window, including months with no
  attendance date. The channel for an active range exists; filling it depends
  on each owner knowing the dates.
- Cancellation-aware owner projection, and any acceptance still listed as
  residual in [CONTINUATION.md](CONTINUATION.md), remain open. Projection unit
  tests do not close those stages.

---
*This document follows the https://specscore.org/feature-specification*
