---
format: https://specscore.md/feature-specification
status: Implementing
---

# Feature: Budget projection

> [SpecScore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/budgetus/spec/features/budget-projection?op=request-change) |
**Status:** Implementing
**Date:** 2026-09-06
**Owner:** alex
**Source Ideas:** —

## Summary

Budgetus gives a Space a useful view of known income, commitments, recorded
spending, and likely exposure without requiring members to record every
purchase. The picture grows from manual Budgetus entries and facts already
owned by Calendarius, Assetus, Splitus, and Debtus.

Budgetus reads those facts through owner facades and produces one
server-authored outlook. It does not copy their schedules or ledgers. The
result remains useful with partial information and never claims to be a bank
balance or a complete account of spending.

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
  including date boundaries and explicit uncertainty.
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

---
*This document follows the https://specscore.md/feature-specification*
