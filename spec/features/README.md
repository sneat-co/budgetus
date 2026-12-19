---
format: https://specscore.org/features-index-specification
---

# Features

Feature specifications for **budgetus** — the Sneat extension that turns a
space's real commitments into a budget.

Budgetus composes Space-owned financial facts through backend owner facades.
Calendarius, Assetus, Splitus and Debtus retain their own records; the Budgetus
backend performs the projection and returns complete or explicitly unavailable
summaries. Clients render those summaries and never recreate the financial
rules.

## Index

| Feature | Status | Description |
|---------|--------|-------------|
| [Budget projection](budget-projection/README.md) | Implementing | Budgetus gives a Space a useful view of known income, commitments, recorded spending, and likely exposure without requiring members to record every purchase. The picture grows from manual Budgetus entries and facts already owned by Calendarius, Assetus, Splitus, and Debtus. |
| [Budget overrides](budget-overrides/README.md) | Implementing | Member-set target amounts on budget lines, stored per space. |

## Open Questions

- The shared overrides store is built but is not the default binding: a host
  opts in once it has the budgetus backend mounted in its API. Until then a
  member's targets stay on one device.
- The lists half of budgetus (lists, list items, list groups) has no feature
  spec yet — it predates this spec tree.

---
*This document follows the https://specscore.org/features-index-specification*
