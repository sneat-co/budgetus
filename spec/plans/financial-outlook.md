---
format: https://specscore.org/plan-specification
status: Executing
---

# Plan: Source-owned financial outlook

**Status:** Executing
**Source Feature:** budget-projection
**Date:** 2026-09-06
**Owner:** alex
**Supersedes:** —

## Summary

Deliver an honest financial outlook from a few known facts while retaining owner
sources and exact money. The [architecture annex](../features/budget-projection/financial-outlook.md)
contains the inventory, terminology, integration matrix, security and migration
choices. This plan does not claim the entire future financial system is delivered
by its first slice.

## Journey

1. Open Budget in an authorized Space: persisted facts or an honest empty/source
   error state appears without demonstration data.
2. Enter salary and mortgage: HTTPS saves through DALgo; the returned ID opens
   details. Another Space member can read the same persisted current record.
3. Do nothing else: the outlook derives future monthly occurrences automatically.
4. Add a planned one-off or recorded actual: each appears in its own state group,
   with dates, currency and source; no expectation/actual double-counted total.
5. Attribute to multiple contacts/assets: independent allocations conserve each
   dimension. Correct 10 to 12: details show 12, history shows both and actor/time.
6. Close the tab: no extra write. Reopen a deep link: current record/history load
   from its Space path. Retry a timed-out save: exactly one revision exists.
7. Open a recurring paid happening: real dates and participant quantity explain
   the forecast without creating a second schedule. A property relationship
   remains on the happening and is visible through its source link.
   For a lesson offering EUR 15 per attendance or EUR 40 per month, select one
   option for the agreement. The payer sees the selected expected expense;
   the authorized receiver sees the same deal as expected income. The unused
   alternative contributes nothing. A second student can choose the other option.
8. Two accounts have separate private household Spaces. The second accepts an
   invitation to an explicitly shared household Space; neither gains access to
   the other's private finances. Both see the shared electricity commitment.
9. Record its EUR 100 bill in Splitus against the EUR 120 expected occurrence,
   with the first contact paying 100 and economic shares 60/40. Both actors see
   the bill, its source property and the same Debtus obligation. Budgetus shows
   expected and recorded figures separately, with a EUR -20 variance where the
   source match is valid, and no EUR 220 spending total.
10. Record repayment of EUR 40 through Debtus. Both actors see the cleared debt;
    Budgetus still shows EUR 100 whole-Space expense, contact shares 60/40 and
    zero new income. Close and reopen both views: persisted state is unchanged.

These stages require persisted UI acceptance before they can be called complete.
Extend the existing Sneat.app Splitus housemates browser test; unit/integration
tests do not substitute for that journey. Shared-Space membership is explicit;
the current Debtus same-Space party contract is not relaxed for the test.

## Approach

Preserve the existing projection and override contracts. Add manual entries only
for facts without another owner, improve honest UI and audit foundations first,
then integrate source projections and the shared-bill journey. Recurring happening
payments are the priority; general bank reconciliation remains a later stage.
Use separate WB worktrees for backend, frontend and documentation, review their
combined candidate, validate once, land and clean through one WB merger lane.
No direct Firestore writes: backend data access is DALgo; frontend mutations are
HTTPS and authorized reads use the existing Space services.

AI remains design-only by explicit founder instruction. The
[financial-life agents Idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/financial-life-agents.md) records background
enrichment, conversational/external tools and a private per-Space Bills inbox for
automatic mail forwarding. Add interface comments explaining reuse of source
provenance and owner authorization/audit/replay; implement no AI calls, inbox,
agent tools, inferred financial facts or automation in this plan.

## Tasks

### Task 1: Repository audit and architecture

**Id:** task-1

**Status:** in_progress
**Verifies:** budget-projection#ac:honest-outlook

Inventory actual money/storage/contracts/tests across owners, record the source
matrix and terminology, then independently review the architecture before final
integration. Document current limits rather than calling planned channels or
source corrections implemented.

### Task 2: Manual-entry backend and atomic history

**Id:** task-2

**Status:** in_progress
**Verifies:** budget-projection#ac:auditable-entry-correction, budget-projection#ac:entry-space-authority, budget-projection#ac:entry-allocation-conservation

Add entry DTO/DBO/DALgo/facade/HTTPS route, exact bounded money, once/monthly
validation, same-Space target validation, revision compare-and-set, immutable
before/after snapshots and operation receipts. Check authority on every replay.
Tests must cover trusted owner/admin success, ordinary-member denial and
revoked/demoted actor denial including replay, conflicting replay, stale writes,
rollback on history/receipt failure, real dates, overflow and allocation totals.
Existing money-package coverage floors remain in force.

Depends on Task 1 design contract. Additive collection requires no existing-data
backfill. No client writes and no direct backend Firestore SDK.

### Task 3: Persisted first-use outlook and correction journey

**Id:** task-3

**Status:** in_progress
**Verifies:** budget-projection#ac:manual-entry-journey, budget-projection#ac:honest-outlook, budget-projection#ac:entry-calendar-boundaries, budget-projection#ac:auditable-entry-correction, budget-projection#ac:partial-is-useful, budget-projection#ac:states-stay-separate

Replace live demo binding with truthful source status. Add real current-entry
reads and HTTPS saves; create to details to edit/history navigation; exact decimal
input; distinct planned/expected/recorded per-currency income/expense outlook.
Manual and owner source costs remain separate: a same-looking mortgage in both
sources displays provenance/overlap warning and no combined net. Source failures
and query caps expose complete/partial/unavailable status. Retain drafts on error,
stable operation identity on retry and disabled pending
submission. Test recurring income/expense, month ends/leap years, safe totals,
state segregation, history and provider wiring.

Depends on Task 2 wire contract; host backend pin/release and deployed rules are
required for real persisted UI acceptance. Unavailable source data must not
prevent manual records from being useful.

### Task 4: Existing override audit and source honesty

**Id:** task-4

**Status:** in_progress
**Note:** Immutable override history implemented; legacy operation guards and history viewer remain.
**Evidence:** https://github.com/sneat-co/budgetus/pull/57
**Verifies:** budget-projection#ac:auditable-entry-correction, budget-projection#ac:source-completeness

Apply immutable history/CAS/replay to legacy shared target correction paths,
including delete history and earliest-known legacy snapshots. Preserve documented
local-target migration consent and per-device surprise behavior. Audit monthly
average labels and disclosure of source caps/cancellation limitations. Do not
claim untouched source records have new audit coverage.

Implemented subset: DALgo-atomic before/after override history, delete/recreate
revision continuity, optional reason and immediate same-value retry no-ops.
The compatible old contract still has no expected revision or operation ID;
delayed-request protection and the override-history viewer remain required before
this task is complete. Manual-entry correction already uses both guards.

### Task 5: Calendarius owner projection

**Id:** task-5

**Status:** in_progress
**Note:** Shared recurring source reader and Calendarius cancellation writer correction are being implemented before release.
**Verifies:** budget-projection#ac:real-occurrences, budget-projection#ac:source-completeness, budget-projection#ac:agreed-pricing-option, budget-projection#ac:one-selected-price, budget-projection#ac:coverage-without-charge, budget-projection#ac:subject-coverage-is-exact

Align Go/TypeScript recurrence vocabulary through owner contracts. Add bounded
occurrence/adjustment query, stable slot occurrence identity, source revision and
completeness. Test multiple same-day slots, multiple participants, cancellations,
skipped dates, holidays, moved occurrences, exceptional price, month boundaries
and term-priced versus attendance-priced charges. Missing charge policy is
explicit, not guessed. Separate monthly normalized cost from known due exposure.

Priority clarified by the founder on 2026-09-06: “Regular happening payments are
the most important part”. This slice now gates release, ahead of expanding manual
recording. Standalone Budgetus and Sneat.app consume the same backend outlook;
the backend reads Calendarius through its owner contract and recurrence
implementation. Existing calendar-day documents are queried
by their document IDs, because persisted Go documents have no `date` field.
Cancelled attendance does not imply a waived charge; affected scheduled estimates
must disclose the unknown financial effect. Fix the existing-day cancellation
writer in Calendarius itself, without teaching Budgetus a competing legacy field.

Depends on reviewed Calendarius pricing/cancellation policy. No duplicated
Budgetus schedule or stored projected transaction.

The founder's later pricing clarification is a release requirement: offers are
alternatives, and both sides commit to the same selected deal. Add owner-held
agreement identity, selected option/revision, effective dates, explicit financial
parties and audited confirmation semantics before finalizing the shared contract.
Reuse source references and collection facades; do not add `incomeQuantity` or
two independently mutable copies. Backend commands must enforce authorized
party/Space associations, revision conflicts, nonoverlapping option changes and
replay. Report externally recorded acceptance honestly. Catalog updates leave
accepted terms unchanged until a separately accepted change.

Test four versus five lessons for per-attendance selection, unchanged EUR 40
monthly selection, different students choosing different options, opposite
authorized Space perspectives on one identity, unknown legacy selection,
unauthorized cross-Space discovery, catalog corrections, effective-dated option
changes and exact agreement-level expected-to-actual matching. Extend the real
browser journey with choice, confirmation, refresh and counterparty visibility;
no UI acceptance can pass on catalog flags standing in for an agreement.

### Task 6: Splitus/Debtus read integration and owner corrections

**Id:** task-6

**Status:** in_progress
**Note:** Real two-account invitation and private-Space isolation browser test passed. Full bill, repayment and Budgetus journey remains in progress; verified owner occurrence identity and unique expected-to-actual replacement are required before acceptance.
**Evidence:** https://github.com/sneat-co/budgetus/pull/60, https://github.com/sneat-co/sneat-apps/pull/3514
**Verifies:** budget-projection#ac:shared-expense-semantics, budget-projection#ac:shared-bill-journey, budget-projection#ac:captured-current-variance, budget-projection#ac:repayment-is-not-income, budget-projection#ac:paging-independent, budget-projection#ac:incomplete-withholds, budget-projection#ac:source-explained

Consume public paid/owed bill projections and authorized Debtus status/activity;
keep posting attention visible. Cross-boundary tests assert whole-Space
economic expense 100 and exclude intra-Space receivables from external Space net.
Only with an explicitly authorized family cohort do they assert cash 100,
economic expense 60, receivable 40; repayment produces zero income in both views. Extend the owner correction
protocol before supporting edits to posted shared bills: immutable revision,
settled cash preserved, principal delta/credit and replay receipt. Do not bypass
current unsupported-revision guards.

Depends on source identity and owner public contracts. Cross-Space participant
visibility requires explicit authorized sharing, not record copying.

Extend `sneat-apps/tests/splitus/housemates-live.spec.ts` to walk the two-account
invitation, private-Space isolation, Calendarius occurrence/property link, exact
60/40 split, Debtus repayment and Budgetus source/actual views. Source setup uses
real HTTPS owner APIs and DALgo persistence; UI response interception is excluded.
The existing test covers a bill and debt link in one Space but does not yet prove
this expanded journey. Current paid-minus-owed is the original bill balance,
not a remaining receivable after settlement; current outstanding comes from
Debtus. Posted-bill corrections remain a separate owner follow-up.

An explicitly source-linked actual bill must replace its covered expectation
in the effective outlook, while retaining the expected baseline and variance.
Use the Calendarius-issued occurrence identity within its owning Space and
happening; never construct or parse that opaque identity in Budgetus or Splitus.
Only a unique, verified source match may replace an expectation. Unknown,
ambiguous, or duplicate bill links remain visibly unresolved and prevent a
claim of a complete combined total. A September bill cannot suppress October's
commitment. This direct owner-link resolution is required in this slice;
the broader bank/payment allocation protocol in Task 7 remains future work.

Authoritative matching and effective totals run in the Budgetus backend, not
`financial-occurrence-reconciliation.ts` in a client. Reuse the public full bill
DTO behind a bounded Splitus owner read facade instead of adding a competing
financial record or scanning Splitus storage. The authenticated actor authorizes
the read; it does not change whole-Space totals to that actor's personal share.
Return provenance, exact allocations, baseline/actual resolution and incomplete
source states. Port the client financial regression cases to the backend and
cut every live consumer over to the server response; UI retains formatting,
navigation and syntactic input checks. Business previews use the same server
rules. This is the shared platform boundary for every app and extension,
including Telegram and future AI clients. No copied source schedules are persisted.

Verify that page sizes 1 and 50 return identical full-window summaries for the
same source revisions, including facts outside the first detail page. Capped
or failed source reads must withhold affected totals instead of returning
partial sums. Preserve separate manual planned/expected/actual states and
calendar-month economic periods; do not imply unknown cash payment dates.
Assert that every monthly expected baseline agrees with its contribution to the
window total before and after bill reconciliation. Exercise timestamp offsets
at month boundaries and keep expense rankings currency-specific. Owner paging
must disclose whether a consistent snapshot was read; a brief-only digest cannot
certify underlying price or calendar-day changes. Capture accepted source asset
and contact-role provenance in the bill transaction, and verify that later source
relationship changes do not rewrite historical attribution.

**Annotation Amendment:** actor=codex; at=2026-09-06T11:49:32Z; reason=Record real invitation acceptance and the direct source resolution review gap; before_sha256=516001523354a089305c2f4b0788a9ecfe45e85ba6eb9dcd780f8f0a5a127a92
### Task 7: Reconciliation and import-ready effect contracts

**Id:** task-7

**Status:** planning
**Verifies:** budget-projection#ac:reconciled-effects, budget-projection#ac:transfer-is-neutral

Add audited many-to-many matching allocations and transactional capacity guards.
Separate expected/incurred/due/paid/posted dates; tests cover full and partial
matches, split payments, manual unmatch, concurrent capacity, refunds, reversals,
provider replay/correction and unchanged economic classification on settlement.
Only then expose a reconciled combined outlook. Verify that an owner-classified transfer contributes to neither income nor
expense. Publish reusable wire primitives
through sneat-ext-contracts when there is a real second consumer.

Bank connectivity, exchange rates and automated matching remain future work.
Future channels invoke owner APIs after review; no provider-specific transport.

### Task 8: Real acceptance, release and cleanup

**Id:** task-8

**Status:** planning
**Verifies:** budget-projection#ac:manual-entry-journey, budget-projection#ac:entry-space-authority, budget-projection#ac:source-completeness, budget-projection#ac:due-obligation-link, budget-projection#ac:one-due-task-identity

Run the actual create/read/correct/history flow through the app, host HTTPS API,
DALgo and Firestore emulator with real persisted test records, not intercepted
UI responses. Exercise a second authorized member and a denied nonmember; record
which mechanisms ran. Exercise the Dated task MVP journey in the Feature,
including the canonical due date and shared task identity across Listus and
Calendarius. Verify non-two-decimal legacy data is not reinterpreted.
Review diffs including deletions; publish/pin authored backend/frontend artifacts
without an unapproved major release. Verify exact remote target, target CI and
runtime receipt; retire all effort worktrees/branches through WB.

The client-authority retirement crosses a pre-1.0 compatibility boundary and
must ship as one provider-first dependency wave:

1. Publish `@sneat/extension-budgetus-contract@0.3.0`. Its public service no
   longer requires the client rollup subscriptions and exposes optional local
   courtesy masking separately from financial state. Verify the exact registry
   artifact before advancing consumers.
2. Build the paired runtime and UI against that registry artifact, with their
   contract peer range set to `>=0.3.0 <0.4.0`. Publish
   `@sneat/extension-budgetus@0.6.0` and
   `@sneat/extension-budgetus-ui@0.6.0`; verify both registry artifacts before
   updating an application. The two packages are a compatibility pair even
   though the UI does not import the runtime directly.
3. Update standalone Budgetus and every Sneat.app consumer to all three exact
   compatible package lines together, remove the retired host adapters, and run
   their builds and persisted journeys before landing the consumer wave.

The existing `^0.2.x` contract and `^0.5.x` runtime/UI ranges remain a coherent
old line: npm caret semantics do not admit the new `0.3.0` or `0.6.0` lines.
Do not publish either `0.6.0` package until the provider is available and the
paired candidate compiles. Because the repository publish workflow releases the
runtime and UI sequentially rather than atomically, do not advance consumers
until both registry receipts exist. If either publish or paired validation
fails, leave consumers on the old coherent line; do not widen peers or mix old
UI with the retired runtime interface.

Do not label the whole journey complete if only local tests pass. Record exact
nonterminal state and any external runtime blocker.

### Task 9: Existing projection correctness and regression coverage

**Id:** task-9
**Status:** in_progress
**Verifies:** budget-projection#ac:term-cadence-table, budget-projection#ac:standing-commitment-bills-every-month, budget-projection#ac:active-range-clips-billing, budget-projection#ac:months-sum-to-total, budget-projection#ac:line-identity, budget-projection#ac:minor-units-round-trip, budget-projection#ac:member-normalization, budget-projection#ac:currency-segregation, budget-projection#ac:guarded-related, budget-projection#ac:teacher-does-not-pay, budget-projection#ac:legacy-links-still-pay, budget-projection#ac:unknown-role-never-splits, budget-projection#ac:excluded-not-summed

Use exact rational intermediates and checked output/sums; distribute rounded
window cents without a negative final month. Retain active standing commitments
without requiring attendance in the selected window. Reject invalid quantities,
term lengths and unbounded windows. Run existing projection/attribution/override
regressions so corrections do not change source identities or member semantics.
This changes only derived cost estimates; no persisted source facts migrate.

## Open Questions

No founder decision blocks the additive first slice. Product questions and
future source semantics stay in the owning Feature. Production document counts,
deployed writer versions and runtime acceptance are evidence to collect, not
assumed empty datasets.

---
*This document follows the https://specscore.org/plan-specification*
