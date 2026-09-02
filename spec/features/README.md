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
| [Budget overrides](budget-overrides/README.md) | Implementing | Member-set target amounts on budget lines, stored per space. |

## Open Questions

- The shared overrides store is built but is not the default binding: a host
  opts in once it has the budgetus backend mounted in its API. Until then a
  member's targets stay on one device.
- The lists half of budgetus (lists, list items, list groups) has no feature
  spec yet — it predates this spec tree.

---
*This document follows the https://specscore.md/features-index-specification*
