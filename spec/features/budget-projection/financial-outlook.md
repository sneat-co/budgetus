# Budgetus financial outlook: architecture and repository audit

Date: 2026-09-06. This is the architecture annex of [Budget projection](README.md),
not a second feature specification. Implementation is tracked in the
[staged plan](../../plans/financial-outlook.md). Findings below describe inspected
source code, not proof of production deployment or existing customer data.

## Product and journey

“Give users a useful high-level financial picture with minimal manual work and
help them avoid financial surprises.” The user can enter salary and mortgage,
then see known income, commitments and their difference without entering every
purchase. Missing information remains visible. This is neither a bank balance
nor a claim about total disposable income. Envelope budgets are optional later.

| Stage | Observable good result |
| --- | --- |
| Open a Space's Budget | Persisted facts or an honest empty/error state; no demonstration money |
| Enter salary and mortgage | Each saves over authenticated HTTPS, opens its details, and appears for another authorized Space member |
| Do nothing else | The outlook derives the next months from these facts without another entry or a copied schedule |
| Add a planned one-off | It appears under planned amounts on its intended date, separate from expected commitments |
| Record an actual expense | Recorded spending changes; it is not silently added to the same expected cost |
| Attribute a cost | Contacts and assets are independent, conserved allocation dimensions; category remains independent |
| View a priced happening | Budgetus explains the source price, participants and occurrences, including any known limitations |
| Share a bill | Splitus owns paid/owed allocations; Debtus owns resulting receivable/payable; Budgetus displays distinct cash and economic effects |
| Correct EUR 10 to EUR 12 | Current amount becomes EUR 12; history retains both values, actor, time and optional reason |
| Close or inspect history | Closing changes nothing; a deep link reloads the persisted current record and history without router-state dependence |

Form drafts may be filled before authentication; submission requires a signed-in
Space member. A route inside a Space still needs its authenticated membership
context. Pending writes disable submission, failures retain drafts, retries use
the same operation ID, and success navigates to the returned record ID.

## Audit inventory and evidence

Paths are relative to sibling repositories under `sneat-co/` unless qualified.
The audit examined backend models, contracts, facades, host wiring, rules,
frontend runtime/UI, tests, and existing specs. No production financial
documents were enumerated or modified; data population and deployed writer
versions remain rollout checks, not assumptions.

| Area | Existing implementation | Implication |
| --- | --- | --- |
| Budgetus projection | `budgetus/libs/extensions/budgetus/runtime/src/lib/budget/{budget-projection,budgetus-source-types,happening-payers}.ts` | Existing client-derived monthly cost and attribution; preserve its validated behavior while moving authoritative computation to the backend |
| Budgetus contract | `sneat-ext-contracts/libs/budgetus/src/dto/budget.ts` | `IMoney` is safe integer minor units; existing UI assumes two decimal places; no actual-transaction model |
| Budgetus persistence | `budgetus/backend/{dbo4budgetus/budget_override.go,facade4budgetus/overrides.go,dal4budgetus/override_entry.go}` | Space-owned target overrides; current set overwrites and delete erases; timestamps alone are not history |
| Unused obligation | `budgetus/backend/dbo4budgetus/obligation.go` | Direction plus `money.Amount`, validation only; no collection, API, schedule, state, attribution or history |
| Standalone wiring | `budgetus/libs/extensions/budgetus/runtime/src/lib/provide-budgetus.ts` | Initially defaults to `DemoBudgetusDataSource`; unacceptable for live financial UI |
| Host sources | `sneat-apps/apps/sneat-app/src/app/budgetus/{sneat-app-budgetus-data-source,happening-occurrences}.ts` | Real Assetus/Calendarius reads, no copied projected transactions; cancellation adjustments ignored; some queries capped at 100 |
| Host backend | `sneat-go/pkg/sneatmain/sneat_main.go`, `sneat-go/go.mod` | Budgetus extension already mounted; dependency update needed to expose new backend release |
| Shared Go money | `crediterra/money.Amount`, `strongo/decimal.Decimal64p2`; `sneat-go-core/models/dbmodels/with_primary_currency.go` | Reuse checked minor units; currency preferences are not an accounting model |
| Splitus contract | `sneat-ext-contracts/splitus/contract4splitus/bill_v1.go` | Separate exact paid/owed allocation totals; EUR/GBP/USD decimal-string wire format |
| Splitus writes | `splitus/backend/{models4splitus/models.go,app4splitus/service.go,app4splitus/posting_worker.go}` | Bill, immutable allocation revision and posting intent are atomic; Debtus bridge is retryable; later public revisions unsupported |
| Debtus source port | `sneat-ext-contracts/debtus/contract4debtus/source_obligations.go` | Exact signed minor-unit strings, source identity, principal/outstanding/repaid/credit, immutable activities |
| Debtus authority | `debtus/backend/debtus/facade4debtus/{source_obligations,source_obligation_core_authority,transfer_repayment_facade}.go` | Initial source posting and repayment have replay receipts and current authorization checks; later corrections explicitly rejected |
| Debtus storage | `debtus/backend/debtus/models4debtus/{transfer,transfer_source,source_obligations}.go` | Legacy authoritative root `/transfers`; new Space-scoped source/pair/activity projections. Do not scan root transfers from Budgetus clients |
| Auditing precedents | Splitus immutable allocation revisions; Debtus source activities/operation receipts | Current record plus immutable revisions is compatible with DALgo; no generic core audit framework found |
| Rules | `sneat-firebase/firebase/firestore.rules` | Recursive Space membership reads; no client Firestore writes. Deployed rules must be verified separately |
| Tests/specs | Budgetus projection/store/modal/facade tests; Splitus `dalgo_integration_test.go`; Debtus `source_obligations*_test.go`; Budgetus existing two Features | Strong local primitives, but no complete financial outlook/reconciliation journey yet |

Existing roadmap material in `backstage/docs/roadmaps/budget-tab-mvp.md` and
`budgetus-debtus-integration.md` is historical context. This owning Feature
records current implementation decisions; open Budgetus questions stay here.

## Domain decisions

1. **Source fact:** an owner-authored price, contract, bill, asset cost or debt.
   It is not inherently spending. A published offer is not an accepted obligation.
2. **Planned effect:** an intention, such as a possible car purchase. Show separately
   from commitments unless the user deliberately chooses a scenario including it.
3. **Expected effect:** a known or estimated obligation/income with projected dates.
4. **Incurred economic expense/income:** the household's economic share of a bill
   or earning. Its incurred date can differ from due and payment dates.
5. **Actual cash movement:** money leaving/entering an account or payment method.
   It is not automatically income/expense. Internal transfers and principal
   settlements belong here but do not increase economic spending/income.
6. **Imported transaction:** external evidence of a cash movement, carrying provider
   identity and revisions; it can corroborate an existing movement without adding it.
7. **Debt/receivable:** principal and outstanding obligations owned by Debtus.
8. **Adjustment:** an auditable correction or reversal, linked to what it changes.
9. **Projection/aggregate:** reproducible read result, never an authoritative ledger.

No universal persisted `FinancialEvent` is introduced. A common *financial
effect read contract* may describe these dimensions, but cannot replace their
owners' different lifecycles. Existing `IMoney`, source IDs and source-specific
ports are extended at their boundaries. Shared cross-extension wire primitives
belong in `sneat-ext-contracts`; implementations stay in owner repositories and
the host binds ports. `sneat-go` remains composition only.

Budgetus may own a **manual financial entry** when no other extension owns the
fact: salary, mortgage, a known major one-off. This is a source fact, not a copied
Calendarius schedule. Existing `Obligation` is insufficient as a persisted
record: it has no identity, state, schedule or metadata, and its two directions
do not distinguish income from loan principal. The initial entry schema uses
the existing Budgetus minor-unit convention rather than inventing another
money conversion. It is deliberately restricted to income/expense; it must not
be used to enter transfers, borrowing, or repayments as income.

The first manual `actual` entry means **recorded income/expense**, with no claim
to bank verification or a full incurred-versus-cash ledger. Expected, planned
and recorded totals remain separate until explicit matching is implemented.
The UI must not total expected plus recorded as one expenditure figure.

## Source ownership and integration matrix

| Extension/product | Financial facts and owner | Budgetus access | Stage | Risks / explicit exclusions |
| --- | --- | --- | --- | --- |
| Budgetus | Manual salary/rental income, mortgage, major expenses, planning targets | Own Space entry reads and derived projection | First slice | Never copy an already-owned fact; targets are scenarios, not actual spending |
| Calendarius | Happening prices, recurrence, participants, status, day adjustments | Shared contract-based reader, stable slot occurrence IDs and bounded day queries | Priority MVP, before release | Per-month price is not per-attendance; canceled session may still be chargeable under source terms |
| Contactus (Contactius product) | Contacts/vendors/relationships, no money | Contract refs to Space contacts | MVP attribution | Participant, beneficiary and payer are distinct; never infer debt from attribution |
| Assetus / Motorius | Assets, float purchase/estimated values, utility monthly cost, digital renewal cost, fuel records, renewal dates | Assetus public renewal/asset source contracts | Existing renewals; amounts after normalization | Motorius repo is a landing; vehicle storage is Assetus. Do not sum asset valuation or opaque totals as spending |
| Splitus | Incurred bill, paid and owed allocations, immutable initial revision, posting receipt | Public bill projection with current source revision and linked Calendarius occurrence | Shared-bill MVP journey | Gross paid differs from economic share; no second Budgetus expense; public corrections currently unsupported |
| Debtus | Payables/receivables, principal, repayment and immutable activities | Authorized source-status/activity port | Next integrated slice | Never client-scan legacy root transfers; settlements and borrowing are not income |
| RenewOn | Persisted renewal date, optional float amount/currency, payment risk, asset/document links | Reviewed owner renewal projection | Future | Normalize money first; deduplicate linked Assetus/Calendarius obligations |
| Paymentus | Collection terms, prepayment, commitments, payment/provider/refund lifecycle | Accepted commitment and settlement evidence port | Future | Not household financial authority; payment does not determine economic classification |
| Eventius | Confirmed booking terms, per-asset/per-person price and source links | Confirmed payer obligation projection | Future | Offers, cancellation and refund lifecycle; avoid counting Paymentus settlement twice |
| Bookius | Reservations, payer/charge/refund refs, settlement receipts | Public settlement/refund projection | Future | Operational checkout state and secrets excluded |
| Competios | Server-authored accepted participation prices, offer versions | Owner acceptance facts linked to Bookius settlement | Future | An offer alone is not an obligation; virtual game currency excluded |
| Togethered | Outings through Paymentus/Calendarius/Bookius ports | Consume owners above | Future | No direct duplicated outing expense |
| Schoolus / kids activities | Mostly schedule/registration surfaces | Calendarius price/Paymentus source when available | Future | Do not invent tuition records from product names |
| Sportius / sportus | Sports records; separate legacy user-owned equipment prices in sportus | Assetus migration prerequisite | Excluded now | Legacy user ownership and equipment valuation not household transactions |
| Yardius / Colivius / housing | Shared-living/property workflows composed from sources | Assetus, Calendarius, Splitus | Future | No second housing-cost authority |
| Listus | Shopping/task lists; no canonical realized financial fact found | Potential planned purchase link | Excluded now | A shopping-list item is not spending |
| Docus, Formius, Remindius | Documents, forms, reminders | Evidence or navigation refs | Future evidence only | No financial truth inferred from raw document/form text |
| Trackus, Localius, Hospitalius, Sportius | No canonical financial source identified in inspected code | None until owner has committed monetary facts | Excluded now | Product relevance is not implemented data |
| Taxus | Calculator/landing, no persisted household tax obligation | Future reviewed Space-owned tax fact | Excluded now | Calculation is not an actual tax bill |
| Logistus, Companius, Sourcer/work commerce | Business/operational domains, some commercial prices | Explicit business-Space owner projection only | Future | Do not mix product billing, quotes, platform wallets or credits into household totals |
| Other games, wallets, Sneat platform commerce, sneat-payments | Virtual currency or storefront/Stripe catalog | None for household MVP | Excluded | Account/platform revenue is a separate product context |
| Integration Channels | Draft specs, no implementation module | Future reviewed owner result, never raw transport observation | Future | Provider-neutral; no n8n/Make/Zapier-specific model |

Additional monetary evidence: `assetus/backend/extras4assetus/`,
`assetus/backend/dbo4assetus/vehicle_record_dbo.go`,
`renewon/backend/renewon/dto4renewon/renewal.go`,
`paymentus/backend/paymentus/{terms,commitment}.go`,
`eventius/backend/eventius/{terms,booking}.go`,
`bookius/backend/models4bookius/competition_entry.go`.

## Data, identity and audit

### Reporting scope and visibility

The default reporting entity is the entire Space, not the current user or an
inferred family. If a housemates Space contains two families, its full restaurant
expense is EUR 100. A EUR 60 family-specific view is valid only after an explicit,
authorized reporting cohort maps the relevant contact allocations. The Splitus
example below assumes that mapping; the first slice does not infer it. Do not
sum contact and asset slices together or infer cohorts from who paid.

Existing recursive rules expose current records AND history to all Space members.
The create/edit flow must say so explicitly before saving salary or other data.
Initial mutations require existing trusted owner/admin authority, with
member-wide reads retained. No hidden-per-user promise is offered. Restricted
salary audiences would require a separately reviewed rules/authority contract;
an UI toggle cannot provide confidentiality under current rules.

All new current records are below `/spaces/{spaceID}/ext/budgetus/entries/{id}`.
The path is ownership; `createdBy`, `updatedBy`, beneficiaries, payer and vendor
do not grant access. Never accept a caller's actor identity as authenticated.

Initial entry fields: title, direction (`income|expense`), state
(`planned|expected|actual`), amountMinor, currency, frequency (`once|monthly`),
startDate, optional endDate, category, allocations, archived, revision and server
audit metadata. Actual entries must be once. Archive is a revision, not erase.
State is immutable after creation: correcting an expected amount does not
promote it into an actual. Recording actual income/expense creates distinct
evidence. Until matching exists, these groups stay separate, and users see that
matching and overlap resolution are unavailable. Manual and external source
amounts are not added into one claimed complete position.

There is no bank account balance claim. Unknown amounts are absent source values,
never fabricated zero; manual source entries require a positive amount; a zero planning target remains
a deliberate override value.

`POST /v0/budgetus/entries_save` adds entryID, operationID, expectedRevision and
optional reason. Current trusted owner/admin role (with membership) and referenced Space contacts/assets
are checked inside the transaction. New records require expectedRevision=0;
updates require the exact current revision. A stale write conflicts and retains
the draft. No last-write-wins financial corrections.

The same transaction writes the current document, immutable
`entries/{id}/revisions/{revision}`, and
`entries/{id}/operations/{operationID}`. A revision retains before/after, actor,
server time, reason, operation identity and schema/source context. The receipt
binds a canonical fingerprint to the original response. Identical retries return
that response without another change; changed input with the same operation ID
conflicts. Current authorization is checked even on replay. All transaction
reads precede writes. Failure to append history must roll back the current write.

Backend code uses DALgo `dal.DB`/transactions and `dal4` key constructors
exclusively; no direct Firestore/Admin SDK access in feature code. Frontend
mutations use `SneatApiService` HTTPS exclusively. Review imports/write-call
census and test DALgo transaction rollback as acceptance gates.

Entry/operation IDs, title, category, reason and allocation list lengths are
bounded at the API. Fingerprinting has a server-owned schema version and
canonical encoding; stable replay includes the originally returned revision/time.
Receipt retention lasts as long as the entry history so a delayed retry cannot
become a new write. Malformed payloads return validation errors; stale revision
and reused-operation conflicts are distinct from unavailable storage. Unknown
JSON fields must not silently become unbound business semantics.

History queries are per-record, ordered and bounded with explicit truncation;
pagination remains the next scale step. Normal reads use only current documents.
No full event-sourcing replay is required. Existing overrides receive immutable
before/after history in this slice; old overwritten values cannot be reconstructed.
The first retained legacy snapshot must be labeled as the earliest available
history, never an invented creation history. Archive hides a record from current totals
but is not hard deletion. Financial history remains readable to all Space members.
Retention/export/erasure policy is a product follow-up before broad rollout; no
promise of automatic history erasure is made.

### Existing override compatibility

The existing target-override endpoints keep their payloads and member authority,
adding an optional reason. A DALgo transaction now writes the override and an
audit head at `overrideAudit/{overrideID}`, with immutable snapshots below
`overrideAudit/{overrideID}/revisions/{revision}` (all under the Budgetus Space
extension). Keeping the head outside `overrides` preserves revision continuity
after deletion and recreation without polluting normal override queries.

Identical immediate sets and already-absent deletes are no-ops. A changed set
retains before/after; deletion retains before with no after. Failure to store
history rolls back the entire mutation. The first change to a legacy override
retains its earliest available before snapshot, without inventing earlier edits.

This compatibility contract has no operation identity or expected revision.
A delayed old request can therefore overwrite a newer target, although that
change is now auditable. Do not advertise exactly-once retries or compare-and-set
for legacy target edits. Adding those requires a coordinated caller/contract
cutover; new manual entries already require both guards. Existing override
history inspection in the UI remains a follow-up, distinct from the implemented
manual-entry history journey.

## Money and allocation

No floating-point money input arithmetic. Parse decimal text exactly to integer
minor units; reject excess precision, unsafe integers and overflow before both
persistence and aggregation. Initial manual currency support is EUR, GBP and
USD, whose exponent is two. Existing formatter assumptions make silently adding
JPY or three-decimal currencies unsafe. Future shared money metadata must define
currency exponent with checked adapters; do not reinterpret existing Decimal64p2
documents. Never sum currencies or use an implicit exchange rate. Future FX
results carry rate, source, as-of time and original amounts.

Category and attribution are independent. `allocations.contacts` and
`allocations.assets` are optional groups of `{id, amountMinor}`. Within each
present group IDs are unique and amounts sum exactly to the record amount; each
group allocates the *same* expense along a different axis, so group totals are
never added together. Missing groups mean unattributed, not split across everyone.
IDs resolve inside the owning Space. Cross-Space references need a separate
authorized sharing contract, not truncation of `contactID@spaceID`.

For income, contact allocations identify attributed earners/beneficiaries and
asset allocations identify earning assets; for expense they identify cost
beneficiaries/objects. Neither identifies the cash payer. Category is optional
bounded user text in this slice, not an invented universal taxonomy.

Exact amounts are persisted. Percentages and integer shares may be input helpers
later: convert using exact rational arithmetic and deterministic largest
remainders with stable-ID tie breaking. Persist the resulting minor amounts and
the allocation intent; never store independent rounded percentages that fail to
conserve the total. A paid-by field is cash responsibility, not beneficiary
allocation. Current legacy happening `memberIDs` is equal attribution under the
existing participant rule; it must not create debts or imply who actually paid.

## Calendarius projection and payment timing

### Pricing options and the agreed deal

Founder clarification on 2026-09-06: a happening may offer EUR 15 per lesson
**or** EUR 40 per month. Student/family and teacher/school commit to the same
selected deal, on opposite sides. This supersedes the earlier design treating
all expense-marked price options as additive commitments.

Separate the happening's **price options** from its **agreements**. An option is
an offer; it creates no expected expense or income by itself. An agreement
selects exactly one option for its enrollment and effective interval. Different
students can choose different options. An explicitly agreed additional service
can have a separate agreement; an unselected alternative is never an add-on.

Calendarius owns the happening agreement and its lifecycle. Budgetus reads it
through the owner facade; it stores neither a second agreement nor a copied
payment schedule. Shared wire vocabulary belongs in `sneat-ext-contracts`.
Existing Paymentus `PrepayCommitment` owns payment collection against terms;
its one-participant lifecycle is not a bilateral recurring enrollment agreement.
Extend owner contracts with the missing selection/party semantics, retaining
Paymentus references for eventual collection rather than creating a parallel
payment ledger. Generic linkage supplies addresses and relationship links, not
financial authority.

An agreement has a stable identity, source happening reference, selected price
ID and accepted revision/terms, payer and receiver parties, effective dates,
beneficiary/asset attribution, and auditable confirmation state. Retaining the
accepted terms is evidence of the deal, not a synchronized copy of the catalog.
Editing an advertised option must not rewrite existing agreements. Switching
options creates an effective-dated revision with a nonoverlapping boundary;
proration or retroactive cancellation charges require explicit terms. Unsupported
boundary policies are disclosed rather than guessed.

Payer/receiver are financial roles on the agreement. Teacher/student/organizer
are activity roles; a guardian may pay and the school may receive. Beneficiaries
and Splitus economic shares remain independent. For the ordinary lesson-fee
agreement, the family has expected expense and the receiver's business Space
has expected income from the **same agreement and occurrence**. If the school
separately remunerates its teacher, that is a second agreement at its own terms.
Cash direction alone must never reclassify loan principal, transfers or Debtus
settlement as economic income/expense.
If both economic parties belong to the same reporting Space, the internal
movement does not inflate that Space's economic expense and income.

Party contact addresses do not establish economic Space ownership. A vendor
contact stored in the family Space is still an external receiver. A verified
party-to-Space association and explicit sharing grant are required before the
other Space can discover/read the agreement. Membership in either Space does
not grant access to the other's calendar, contacts or other agreements. Both
authorized perspectives resolve the same owner revision; any discovery index
stores references and grants only, not independently editable price facts.

An externally agreed deal may be recorded by one authorized party without
requiring the counterparty to create an account. Mark its evidence as reported;
do not fabricate the other party's digital acceptance or populate their Space.
When both sides confirm in-app, each confirmation binds the same terms revision.
A proposal alone remains outside committed totals. These confirmation and
sharing details are architecture decisions, not claims of implemented flows.

Legacy `expenseQuantity` flags retain their historical provenance as locally
recorded expense estimates, not bilateral acceptance. Where several alternative
prices are flagged and the selected deal is unknown, show a needs-selection
diagnostic and withhold the ambiguous total; do not sum alternatives, select the
cheapest, or fabricate agreements. Migration must not erase old flags/history.

### Occurrences and amounts

Keep source schedules in Calendarius. Stable effect identity should include
owner Space, happening, agreement and charge period or slot/occurrence date;
two sessions on one date are two occurrences. Accepted terms/revision are
provenance, not a reason to recreate an already reconciled charge when revised.
The existing display row identity remains happening/price/month.
A new agreement-aware identity must distinguish two enrollments on the same
price. Legacy series overrides must not be copied onto each agreement and
multiply the original target; unresolved target allocation needs explicit review.
A monthly summary row must never be used as an imported-payment matching key.

Per-attendance price multiplies exact qualifying occurrence count and selected
participant quantity. Fixed monthly/term/season prices must not multiply by the
weekly cadence. Cancellations, holidays, skipped dates and exceptional prices
belong to the source owner. A canceled class can still incur a nonrefundable
charge: require an explicit source charge policy, not merely a calendar flag.
Prepayment changes payment timing, not the underlying activity's occurrence.

Existing term normalization (including 52/12 for weekly prices and spreading an
annual fee across months) is a **monthly cost estimate**, not a due-date forecast.
Keep that useful comparison view but label it accordingly. A EUR 600 annual
payment due next month is EUR 600 upcoming cash exposure even when its average
monthly cost is EUR 50. An unknown due date stays unknown.

The audited host expansion ignored day adjustments and some Go-persisted cadence
anchors. The priority replacement is one shared reader used by standalone
Budgetus and Sneat.app, with stable happening/slot/scheduled-date identities and
bounded calendar-day document-ID queries. A real authenticated Firebase SDK read
returned September day documents without a persisted `date` field after an HTTPS
cancellation; querying an assumed `date` field would omit them. No day-by-day
point-read fanout or stored Budgetus schedule is required. The former host helper
must be removed when its behavior and regression tests move to the shared reader.
Future server-side recurrence remains owned by Calendarius.

The reader retains cancellation-affected scheduled cost with an explicit unknown
fee effect, and discloses that moved-in occurrences whose original dates lie
outside the query window cannot yet be discovered. It is a current-knowledge cost
estimate, not an exact 30/60/90-day payment prediction or reconciliation boundary.
Legacy briefs missing their related contacts need bounded full-record fallback;
otherwise existing attributed costs would silently move into the Shared bucket.

Calendarius backend `backend/v0.10.1` records post-create price set/delete changes
under each happening's `priceRevisions/{revision}`, with the prior and current
prices, trusted actor, timestamp and optional reason. The first change of a
legacy record is labeled earliest known. Term changes preserve price identity
and are audited. Happening creation and separate slot-level pricing commands
are outside that history coverage; no missing historical revisions are invented.

Manual monthly entries are a simpler explicit schedule: anchor to startDate's
day, clamp to the last day of short months, return to the anchor next month;
inclusive start/end, calendar dates independent of browser timezone. A February
clamp must not move a March 31 payment to March 28. Dates use the ISO Gregorian
calendar. An edit produces a new source revision; projections are explicitly
current-knowledge views, not frozen historical forecasts. As-of comparison later
reads retained revisions. Future occurrence identity binds entry, scheduled date
and schedule revision so matching cannot silently retarget after an anchor edit. This rule is stated in UI.

## Reconciliation and bank readiness

Reconciliation is a relation between evidence and economic/cash effects, not a
state toggle that changes an estimate into a bank transaction. A group may link
an expected occurrence, bill, actual payment and imported transaction. Preserve
each source identity/revision and distinct expected/incurred/due/paid/posted dates.

For electricity: EUR 120 expectation, EUR 137 bill due September 18, EUR 137
payment September 22 and EUR 137 import describe related stages. Economic
spending is EUR 137, cash outflow EUR 137; the EUR 120 remains variance evidence.
Matching is explicit by source occurrence or confirmed user decision. Merchant,
amount and nearby date can propose a match, never prove one. A paid bill must not
leave the fully matched expectation counted as another commitment.

Future reconciliation records are Space-scoped, revisioned and audited. Each
link allocates an exact amount in one currency; sums cannot exceed evidence or
effect capacity. Partial payments leave a residual commitment, overpayments are
explicit credit/unmatched amounts, and split bank movements can fund multiple
effects. Transactional reservation documents enforce uniqueness/capacity under
concurrent matching. Matching/unmatching rechecks source revisions; no greedy
auto-match can silently absorb unrelated transactions.

Import identity is `(provider, connection, account, externalTransactionID)` with
provider revision/correction identity. Preserve importedAt, transactionDate,
postingDate, original amount/currency, merchant/counterparty, source evidence and
provider status. Pending-to-posted replacement, reversal and refund are separate
explicit transitions. A hash heuristic is a duplicate *candidate* when an
external ID is absent; identical amounts/dates are not proof of duplication.
Imports do not overwrite manual evidence. Refunds reverse the original economic
category where linked, rather than inflate income; unmatched refunds stay visible.

No bank import is implemented in the first slice. Until reconciliation ships,
expected/planned/actual views remain separate and the product must say matching
is unavailable. It must not market their combined net as a reconciled position.

## Splitus and Debtus accounting

For a EUR 100 restaurant bill with our share EUR 60 and another family's EUR 40:

| Effect | At payment | At EUR 40 repayment |
| --- | ---: | ---: |
| Our cash | -100 | +40 |
| Our economic expense | 60 | 0 |
| Our receivable | +40 | -40 |
| Our income | 0 | 0 |

Read Splitus paid allocations for cash responsibility, owed allocations for
economic cost, and Debtus status for outstanding receivables. Keep source
allocation revision and posting status visible; a pending/attention posting is
not a confirmed debt receipt. Do not create a Budgetus mirror transaction.
For another family, their own authorized view shows expense/payable EUR 40;
cross-Space party mapping needs consent and must not expose private records.

The shared-bill browser acceptance uses two private household Spaces and a third,
explicitly shared household Space. Invitation acceptance binds the second user's
contact in that shared Space; it does not grant either actor access to the other's
private finances. This honors the current Debtus contract requiring obligation
parties to be in the source Space. A bill's existing `recurringOccurrence` points
to the Calendarius happening that owns the live property relationship. When the
bill is accepted, Splitus captures the owner-resolved asset and contact-role links
alongside its price provenance. This small immutable acceptance snapshot is
necessary for auditability: moving a happening to another property later must
not move a historical bill's cost. It is not a synchronized copy of the schedule.
Whole-Space expense is 100; contact views show owed shares 60/40. Paid-minus-owed
describes the original bill balance, while current outstanding must come from
Debtus after repayments. Captured expected amount and current scheduled estimates
are labeled distinctly if the source price has since changed.

Borrowing EUR 1,000 increases cash and principal payable, not income. Loan
repayment splits principal from interest/fees; only the latter are expenses.
Current source debt APIs reject interest-bearing repayment and public later
revisions: retain that refusal until owner-level correction semantics are built.
Corrections after repayment must preserve historical cash and adjust outstanding
principal/credit explicitly, never delete settled transfers.

## Backend authority for outlook and reconciliation

This applies the platform-wide rule confirmed on 6 September 2026: every
Sneat app and extension keeps business rules in its owning backend. Budgetus,
Splitus, Debtus, Bookius and Calendarius are examples, not exceptions or the
limit of this rule. Web, mobile, Telegram and future AI clients share the same
owner facades. Clients may format, sort and group loaded visible information;
they must not implement business calculations or infer authoritative results
from a page of records. Syntactic input checks do not replace server validation;
business previews, such as proposed allocation amounts, also use the backend.

The Budgetus backend owns financial matching, effective amounts, allocations,
override application and per-currency outlook totals. The initial client-side
reconciliation implementation was withdrawn after review of this boundary.
Existing client projection tests supply migration cases; they do not justify
maintaining a second authoritative implementation in each client.

The client sends a Space and bounded calendar-month window. It never supplies trusted
candidate amounts, computed matches, allocation totals or membership claims.
Budgetus obtains source facts through the owning extensions' public Go facades,
with authenticated actor context. All persistence access uses DALgo. The host
repository only mounts endpoints and supplies implementations of those ports.
The response contains effective figures, source references, expected baselines,
resolution state and completeness. UI, chat and future external agents consume
the same response; the client formats and presents it rather than deciding what
counts as spending.

This is a derived read operation, not an instruction to create Budgetus copies
of Calendarius schedules or Splitus bills. No derived transaction collection or
aggregate cache is introduced. Reconciliation mutations added later must use
audited server commands with source-revision and allocation-capacity guards.

An accepted Splitus bill retains server-resolved price IDs, price revisions,
expected amounts, asset IDs and normalized contact-role links as immutable
acceptance provenance. The bill command resolves
these through Calendarius inside its authorized transaction; the client cannot
assert them. This bounded snapshot explains the accepted bill and is not a
second schedule. Matching also identifies the covered agreement and price effect:
adding another enrollment on the same price must not let the original bill
suppress both agreements. Older bills without this snapshot remain readable and require an
unambiguous compatible source effect before replacing an expectation. A later
revision of the same price retains the accepted bill, with captured and current
baselines shown separately; it does not recreate the settled expectation.
Captured source contact roles explain the accepted expectation; the bill's
paid and owed allocations continue to determine payment responsibility and
economic shares. Missing legacy attribution snapshots must be disclosed, never
silently reconstructed from a source's current relationships as historical fact.

Calendarius exposes selected agreement terms and occurrence facts through an
owner read port, preserving active bounds, per-occurrence contacts, cancellations
and adjustment uncertainty. Budgetus derives term-normalized economic cost from
those facts, with expense/income perspective authorized by the owner. Offered
alternatives are never summed; separate active agreements may be additive. An
unsupported term stays visible with its exclusion reason. Owner query chunking
must not become a rounding boundary: normalize and allocate a standing price
over the whole requested window after identifying each source fact once.
The owner returns the same opaque occurrence identity for selection, acceptance
and projection. Price identity is a separate dimension of reconciliation;
Budgetus must not manufacture a different occurrence ID for each reader.

Space totals remain Space totals regardless of who views them. A shared-Space
bill costs that Space EUR 100; its participants' EUR 60/EUR 40 allocations are
separate dimensions. An authenticated viewer's share must not silently replace
the Space's expense. Intra-Space receivables/payables are displayed separately
and do not become external Space income or expense when settled.

Owner queries and bill pages are bounded. A limit, missing provider or failed
source remains visible and prevents a complete-total claim. A collection of
separately authorized reads must not be described as a single transactional
snapshot: preserve source revisions and observation metadata, and refuse
uncertain matches. Where one consistent snapshot is needed, expose owner ports
that participate in a caller-owned DALgo read transaction.

The initial Calendarius and Assetus ports explicitly report
`snapshotConsistent`. A cursorless result that contains every relevant owner
record read in one DALgo transaction can report true. Exhausting several pages
does not prove a stable snapshot: a hash of Calendarius briefs does not cover
calendar-day cancellations or every underlying source revision. The bounded
MVP therefore withholds affected aggregates when a multi-page owner read cannot
prove consistency, while preserving source details and its diagnostic. A future
owner-wide financial revision, advanced by every relevant mutation, can make
complete traversal safe without copying schedules into Budgetus.

Summary scope and detail pagination are independent. The server computes each
summary from all authorized facts matching the requested Space and window before
slicing detail rows. Changing page size or following a cursor must not change a
summary for the same source revisions. A source scan cap or failure withholds
the affected total and explains why it is unavailable; a partial sum must not
occupy a total field. Detail cursors are bound to the query and source revision
basis, or explicitly report that the data changed and require a fresh read.
Tests compare page sizes 1 and 50 with material facts outside the first page,
and exercise capped sources, concurrent changes and revoked membership.
Monthly, contact and asset summaries use the same financial effects as the
whole-window summary, including expected baselines retained after reconciliation.
Timestamp-based month assignment uses the same UTC boundary as query inclusion
until an authoritative Space financial timezone is available. Expense rankings
remain separate by currency; raw amounts in different currencies are not comparable.
Incomplete bill reads also withhold recorded-actual totals and derived rankings;
an incomplete calendar read alone does not invalidate a separately complete
recorded-bill total.

The initial request uses `spaceID`, `fromMonthISO`, `months` (1 through 12),
`pageSize` and an optional `cursor`. A calendar-month economic outlook is not a
30-day cash forecast: term costs without known due dates must not imply payment
dates. Manual planned, expected and actual income/expense remain separately
typed. Unrelated manual expectations and actuals are not automatically netted.

The cutover inventory includes the client projection service, source adapters,
target application, manual-entry calculation, Splitus aggregation, standalone
Budgetus composition and the Sneat.app adapter. Preserve supported recurrence,
rounding, cancellation uncertainty and contact/asset attribution cases in
backend tests. Do not remove financial behavior merely to make this move easier.
Retain only presentation responsibilities in the client once its corresponding
backend path is verified; do not ship a client reconciliation fallback.

## Queries, security, migration and channels

Each source result needs a state (`complete|partial|unavailable|unsupported`),
window, source identity/revision where available, cap/cursor diagnostic and
computation time. A partial source yields a named partial-data notice, not zero.
A manual-only net is labeled precisely as known manual income minus known manual
expenses; it is never disposable income or a bank balance. Unavailable external
sources cannot silently be substituted with demo or stale cached money.

Normal current-entry reads are bounded per Space and must report truncation.
Date-window queries can split one-offs (`startDate` range) from monthly entries
(`startDate <= windowEnd`, with endDate filtering and pagination). Document-ID
pagination permits an initial bounded scan; it must not imply a complete Space
total if the cap is reached. Future composite indexes follow actual query shapes,
not speculative dimensions. History/operations are excluded from dashboard reads.

Owner source queries and read ports are preferred over broad client scans.
Start without persisted aggregates. If measurements require caching, each cache
records window, currency, source revisions, calculation schema, computedAt and
completeness; owner change invalidates it, TTL bounds missed invalidation, and a
full recomputation remains available. Caches never own facts or drive debt writes.

Firestore reads inherit Space membership; all writes use trusted HTTPS/DALgo
facades. Referenced contacts/assets require same-Space existence checks. Do not
trust client-paidBy or recorder fields for authorization. No raw financial
payloads in logs, public cache keys or telemetry. Membership revocation must deny
reads/writes/replay; verify rules in an emulator and deployed environment before
claiming security acceptance. A source failure is not a zero expense.

The first entry collection is additive. Existing local targets and shared
overrides retain their documented compatibility; no silent upload of local
surprise preferences. No production backfill or destructive rewrite is authorized
by this schema addition. Before an eventual migration: inventory deployed writer
versions and schema counts without exporting payloads, dry-run checked conversions,
backup, reject ambiguous units/currencies, keep a migration receipt and verify
totals. Legacy history begins with a labeled snapshot, not fabricated revisions.

Integration Channels currently live only in
`backstage/spec/features/integration-channels/` and its bill enrichment journey.
Future transport stores observations and receipts; semantic review invokes the
relevant owner API. Budgetus consumes committed owner results with observation,
extractor/schema revision and source links. No dependency on a particular
automation provider and no invoice-to-payment inference.

Future AI adapters are specified in the [financial-life agents Idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/financial-life-agents.md).
They can enrich observations, explain bounded projections and propose typed
owner commands through UI, chat or external skills. Source IDs/revisions,
completeness, deterministic totals and immutable owner receipts are the plug-in
boundary. An AI proposal cannot become a verified amount, paid bill, settlement
or cross-Space permission simply by appearing in a tool response. A future
Space-specific Bills inbox supports automatic forwarding through Channels;
mail arrival is observation intake, not authority to create financial effects.
Only documentation/comments are added now; no AI provider, tool server, agent
identity, ingestion service or automated mutation is implemented.

## Non-goals and decisions still requiring evidence

Not a complete ledger, tax advice, zero-based budget, automatic bank connector,
exchange-rate engine, virtual-currency wallet, or duplicate source database.
No production-data completeness claim follows from repository tests.

No founder question blocks the additive first slice. Deployment evidence,
real-member end-to-end acceptance, source correction support, cancellation charge
policy, pagination completeness and cross-Space sharing remain explicit stages
in the owning Feature and plan, not hidden implementation assumptions.


## Concurrent Debtus/Splitus verification

At review on 2026-09-06, refreshed remote Debtus `origin/main` was
`16d9f5510a64361d9d2f6e0a4f2d9e3e94a390a9` (source repayment facade landed
in PR #121; ownership cutover in PR #119). Active
`feature/debtus-source-repayment-ui-20260906` (PR #120) changes the repayment UI,
service and navigation. `fix/debtus-source-repayment-v0-route-20260906` adds the
`/v0/api4debtus/source-obligation-repayment` alias and route tests. Neither changes
the audited source-obligation model or its later-revision refusal.

Refreshed Splitus `origin/main` was
`7ed3fdc2a0fb2d31356eebf85c7d567c98648278`; its active
`feature/splitus-housemates-shell` modifies the standalone app/Space journey,
not bill models or facades. These are time-bound observations: recheck heads and
public contracts immediately before implementing the next integration slice.
Budgetus work does not mutate these active worktrees or assume an unmerged UI is
already available to consumers.
