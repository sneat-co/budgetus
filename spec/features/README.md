---
format: https://specscore.md/features-index-specification
---

# Features

Feature specifications for **budgetus** — the Sneat extension that turns a
space's real commitments into a budget.

Budgetus deliberately depends on neither assetus nor calendarius. It defines a
data-source seam (`BudgetusDataSource`) and a set of source shapes; the host app
maps its own records into them. The projection maths and the UI live here, the
wiring to real records lives in the host.

## Index

| Feature | Status | Description |
|---------|--------|-------------|
| [Budget projection](budget-projection/README.md) | Implementing | Turns paid happenings and asset renewals into a real budget. |

## Open Questions

- Overrides are held in `localStorage`; the intended store is Firestore at
  `/spaces/{spaceID}/ext/budgetus/overrides/{lineItemId}`.
- The lists half of budgetus (lists, list items, list groups) has no feature
  spec yet — it predates this spec tree.

---
*This document follows the https://specscore.md/features-index-specification*
