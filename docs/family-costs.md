# Everyday family costs

A parent opens a child’s contact, sees costs by activity for the month,
switches to **All children**, then opens the original calendar activity.
Edits return to details. A regular unit price can travel with an item when
it is bought again. Reuse these facts for a timely heads-up about an
expensive week. No one needs to log each coffee or settle an estimate.

## One cost, several views

- **Expected** and **Confirmed cost** stand side by side. With two children and equal shares, €80 for
  swimming and a €40 related payment show €40 expected and €20 confirmed per
  child. The family sees €80 expected and €40 confirmed. Never add those figures.
  Only the household’s economic share counts. Freeze explicit beneficiary
  allocations at acceptance. Show gross cash paid separately. Sum child
  allocations once and leave adult and unknown shares out of that total.
- Proposed filters include **Must-have**, **Optional** and **Unclassified** independently of
  obligations. A class can be essential without a contract. An optional
  membership can be committed. Never infer priority or savings from a title.
- **Split expense** resolves the selected occurrence to its owner-issued
  agreement, enrollment, charge and economic period. Four lessons covered by
  one monthly fee map to one charge. Recheck Space, revisions and coverage
  on save, preserve legitimate partial payments and reject duplicates. Ask for missing payer, paid amount and economic shares.
  Guests and beneficiaries are not automatically liable. One adult pays a €60 bill and bears a €30 share.
  The other adult bears €30 and owes the payer €30. Repayment adds no expense or income.
- Two units at a regular €2.25 each suggest **about €4.50**. Unpriced items
  remain unknown. A regular price is per existing unit. Keep it when reopening
  the same item. A removed item or a changed unit needs a fresh price. Round
  a line half up once to minor units. Use the existing largest-remainder
  allocation with ID tie breaks so shares exactly match each currency total. Let the household change the regular price explicitly.
  Offer a Budgetus preview, never require checkout. Checking, reopening or
  removing milk does not post an expense. Keep shopping preview-only until a single
  authoritative route and one purchase ID protect both retries and concurrent
  household submissions across modules. No write of actual spending here.

## Ownership and checks

Use the [existing projection](../spec/features/budget-projection/README.md)
and its complete SourceProjection before slicing details. No supplied
projection means unavailable, regardless of which details page is visible. Calendarius owns schedule and agreed price, Splitus owns the
bill, Budgetus owns attribution, Debtus owns outstanding shares. No payment
or stored value. [Paymentus owns money movements](https://github.com/sneat-co/paymentus/tree/main/spec/features/wallet-money-movements).
A future RenewOn source must resolve the same asset renewal before including
it. Surpriseless can explain upcoming collisions from these same facts.

The owner approved “Approve optional shopping prices” on 2026-12-30.
Embed optional currency and regular unit price in minor units on buy items
inside `spaces/{spaceID}/ext/listus/lists/{listID}`. A list of 5 or 100 items
still costs one list read and zero writes on display. Price edits use the
normal save. Guard list size below 1 MB. No shared global document at
100,000 households. No backfill. Further storage requires separate approval.

Only consume authorized summaries by key or already supplied projections.
No display writes or queries, including indirect projection loads. Only
explicit history may query. No new durable monthly summary or priority
storage in this stage. Use explicit child roles, accurate
integer shares by currency and source identity. Withhold affected totals on
missing or stale evidence. Recheck live membership, module permission and
revision on writes. Use the existing Budgetus entry, revision and retry
receipt or Splitus bill, allocation revision and posting intent. Keep one
operation ID per confirmed action across timeout and competing retries.
Check concurrent cross-path saves. A second confirmation must open the original
purchase and a repeat shop must have a distinct identity.
Conflicting payloads fail. Show pending until Debtus confirms posting.
No new lease. Verify the full journeys, isolation, source changes, unknown
prices, mixed currencies, cancellation, stale edits, retries and read counts
with synthetic data. Part of sneat-co/backstage#1016.

Design review dispositions on 30 December 2026. Fixed allocation by preserving
beneficiary shares, duplicate shopping saves by using a preview only, billing
scope by resolving the charge, and read boundaries by restricting display to
keyed or already available data. Clarified reuse, unit changes, rounding,
the two examples and the source of the monthly view.
