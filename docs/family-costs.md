# Everyday family costs

A parent opens a child’s contact, sees costs by activity for the month,
switches to **All children**, then opens the original calendar activity.
Edits return to details. A regular unit price can travel with an item when
it is bought again. Reuse these facts for a timely heads-up about an
expensive week. No one needs to log each coffee or settle an estimate.

## One cost, several views

- **Expected** and **Paid** stand side by side. With equal shares, €80 for
  swimming and a €40 related payment show €40 expected and €20 paid per
  child. The family sees €80 expected and €40 paid. Never add those figures.
  A partial payment alone says nothing about a balance due.
- Show **Must-have**, **Optional** and **Unclassified** independently of
  obligations. A class can be essential without a contract. An optional
  membership can be committed. Never infer priority or savings from a title.
- **Split expense** opens a draft for one occurrence. Recheck Space, terms
  and source on save. Ask for missing payer, paid amount and economic shares.
  Guests and beneficiaries are not automatically liable. If an adult paid €60
  and owes €30, another responsible adult owing €30 incurs one €30 Debtus
  obligation. Repayment adds no expense or income.
- Two units at a regular €2.25 each suggest **about €4.50**. Unpriced items
  remain unknown. Reuse only compatible units. Keep quantity arithmetic exact
  until line rounding. Let the household change the regular price explicitly.
  Offer a Budgetus preview, never require checkout. Checking, reopening or
  removing milk does not post an expense. Confirm an actual once, through
  Budgetus or Splitus. Do not copy one purchase between those paths.

## Ownership and checks

Use the [existing projection](../spec/features/budget-projection/README.md)
before paging. Calendarius owns schedule and agreed price, Splitus owns the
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
No history query or writes on display. Use explicit child roles, accurate
integer shares by currency and source identity. Withhold affected totals on
missing or stale evidence. Recheck live membership, module permission and
revision on writes. Use the existing Budgetus entry, revision and retry
receipt or Splitus bill, allocation revision and posting intent. Keep one
operation ID per confirmed action across timeout and competing retries.
Conflicting payloads fail. Reconcile pending postings through Debtus once.
No new lease. Verify the full journeys, isolation, source changes, unknown
prices, mixed currencies, cancellation, stale edits, retries and read counts
with synthetic data. Part of sneat-co/backstage#1016.
