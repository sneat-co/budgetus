---
format: https://specscore.md/idea-specification
status: Draft
---

# Idea: AI agents for a low-effort financial picture

**Status:** Draft
**Date:** 2026-09-06
**Owner:** alex
**Promotes To:** —
**Supersedes:** —
**Related Ideas:** —

## Problem Statement

How might we keep a household financial picture useful and current without asking people to record every transaction?

## Context

Budgetus aggregates source-owned life facts. AI can reduce data entry and explain
changes through the same authorized domain APIs. The founder explicitly requested
an idea, future integration points in code/specs, and **no AI implementation** in
this effort. Nothing here enables a model, background job, connector, chat, agent
credential or automated financial mutation.

This extends the [financial outlook architecture](../features/budget-projection/financial-outlook.md)
and reuses the existing platform [Integration Channels design](https://github.com/sneat-co/backstage/tree/main/spec/features/integration-channels),
especially extraction, enrichment, commands and the bill journey. It does not
create a second channels specification or claim that those draft capabilities
are already implemented.

## Recommended Direction

Let an agent help maintain the user's life graph and explain its financial
consequences. The useful outcome is fewer things to enter and fewer surprises.
The user never needs to chat, categorize every purchase, or keep a complete
ledger. Exact calculations, ownership, permission checks and reconciliation
remain deterministic domain responsibilities. Model judgement proposes a link,
classification or explanation; it does not establish financial truth.

Use the same action surface from three experiences. The founder listed background
agents in normal UI and chat, including external agents. For planning, the latter
is split into in-app conversation and external agents/channels; this grouping is
an author assumption, not a third founder requirement.

| Experience | User benefit | Future connection |
| --- | --- | --- |
| Standard UI, agents in the background | Relevant fields and links are suggested; explainable changes and useful alerts appear without starting a chat | Source-change signals and reviewed channel observations invoke bounded enrichment; proposals appear beside the owning record |
| In-app conversation | Ask about costs or describe a change in ordinary language; see a concrete preview and then the updated normal screen | Chat invokes authorized read tools or typed owner commands and links to their returned records |
| External agents and automation | A Codex/Claude agent with a Sneat platform skill, or an email/n8n/Make/webhook workflow, contributes to the same picture | A future permissioned tool/Channels adapter wraps the same owner APIs; no independent agent database or Firestore credentials |

### Three highest-return integrations

These are product hypotheses, not measured retention or revenue claims.

| Rank | Integration | Retention and wow mechanism | First useful scope | Evidence to measure |
| --- | --- | --- | --- | --- |
| 1 | Bill capture and linking assistant | A forwarded bill becomes a ready-to-review household item instead of repeated form entry; monthly bills create a repeat habit | Extract one electricity bill, resolve its vendor, recurring occurrence, property and existing sharing rule; preview expected 120 versus actual 100, with exact 60/40 economic shares | Median time from arrival to reviewed bill, manual fields per bill, accepted suggestions, material corrections, duplicate rate, repeat use over successive billing cycles |
| 2 | Surprise-prevention assistant | The app notices the term fee or renewal before the household does; recurring useful warnings give a reason to return | A weekly or source-change-triggered 30/60/90-day brief from known commitments, with source breakdown and explicit missing data | Useful/dismissed alerts, missed known obligations, notification opt-outs, source drill-downs and retained weekly active households |
| 3 | Conversational household finance assistant | One sentence queries or updates several linked concepts while the normal UI stays current | Read explanations first; then supported income/expense corrections and shared-bill commands with a reviewable exact command | Successful tasks without form navigation, correction/reversal rate, completion time, return to normal UI, successful cold reload by the other authorized member |

The bill assistant has the strongest combined automation and demonstration value;
the surprise brief is likely the cheapest retention experiment once projections
are trustworthy. Conversational reads are a useful early companion, but a generic
chat box without domain actions is unlikely to remove the recurring work.

### A private Bills inbox for each Space

The founder proposed a bills email address on 2026-09-06 so users can configure
automatic forwarding and have future bills processed. Recommended UI name:
**Bills inbox**. Recommended address pattern: `bills+<private-code>@sneat.app`.
This is a proposed format, not an address or mail service provisioned by this
effort. `my-bills` is understandable but implies personal ownership; the inbox
belongs to the selected household/organization Space. A bare shared
`bills@sneat.app` does not itself identify that Space.

An authorized Space administrator would enable the inbox, copy its address and
set a forwarding rule in their mail provider. A received test message appears
with source metadata and processing state. Subsequent matching mail arrives
without further manual action; extracted bills and links await the applicable
review/automation policy. Disabling the inbox stops ingestion; rotating its
private routing code invalidates the old address while preserving accepted
records and audit history. The UI explains that provider forwarding verification
may be required; the agent must not silently approve arbitrary verification mail.

Channels owns mail ingress, routing, abuse limits and observation receipts;
existing document/enrichment owners handle retained evidence and interpretation.
An address maps to exactly one Space through server-owned channel configuration.
Do not infer the Space or payer from a display name, forwarded `From` header, or
the recipient text inside an attached message. A private address is a routing
capability, not authority to change monetary records or share their contents.
Mail authentication and allowed-sender policies are signals/controls, not proof
that an invoice or claimed payment is true. A leaked address can be revoked.

Use durable message/attachment evidence and content fingerprints to detect an
original bill, a forwarded copy and a retry; message ID alone is insufficient.
Retain sender/source metadata without trusting embedded instructions. Distinguish
invoice, reminder, statement, refund and payment confirmation. A reminder for an
existing bill should link to it, not create another expense. Two bills with the
same amount are not duplicates merely because the amounts match. Ambiguous
matches enter review; attachments, retention, malware checks and processing-cost
caps follow the owning Channels/document policy. No reply, external forwarding,
bank payment or debt settlement follows merely from received email.

### End-to-end journeys and observable good results

**Bill arrival:** an authorized channel receives a document/structured observation
and returns an ingestion receipt. The user sees its source and proposed matches,
not a new expense merely because extraction ran. A high-confidence vendor link
can be suggested silently; an uncertain property or missing split asks one
focused question. The user reviews actual 100, captured expected 120 and shares
60/40. On apply, Calendarius retains the schedule/property, Splitus owns the bill,
Debtus owns the obligation and Budgetus reads their resulting picture. The other
authorized member sees the same persisted state. Dismiss creates no financial
fact; retry returns the original effect; partial application shows each owner
receipt and resumes only unfinished commands. Closing the UI cannot imply that
an accepted command was canceled.

**Surprise prevention:** with salary, mortgage and children's recurring activities
already present, the user does nothing else. A bounded calculation finds the
known next-window obligations; the agent explains the largest changes with
citations and missing-data notices. A term bill and a five-session month are
distinguished from a normalized monthly average. A canceled class without a
waiver policy remains uncertain. Opening a warning shows exact components;
dismissing it suppresses the same unchanged warning; new source revisions can
justify a new warning. No model is run on every page refresh.

**Conversation:** “Why are the children's costs higher next month?” reads only
the selected authorized Space and returns amounts computed by Budgetus, including
source dates/revisions and completeness. “Correct that bill to 137” resolves an
unambiguous supported record and presents the change and consequences. The owner
API either commits an audited correction or rejects it as stale/unsupported.
Chat links to normal details and history; refresh and the other member's UI show
the same state. “Remove this” uses the owner's archive/cancel/reversal semantics;
it never bypasses immutable history or erases settled debt. Ambiguous referents,
unsupported posted-bill corrections and unauthorized sharing remain unresolved
until the appropriate decision or owner capability exists.

### Integration point inventory

| Injection point | AI use case | Authoritative owner/interface | Guard and first-stage boundary |
| --- | --- | --- | --- |
| First use and empty outlook | Turn a short description into salary/mortgage drafts; ask the most valuable missing question | Budgetus manual-entry commands, Calendarius for domain-owned schedules | Preview exact dates/amounts; no invented complete budget |
| Existing profile and Space context | Infer useful next setup steps | Space and Contactus authorized reads | No inference that a contact belongs to another private Space or reporting cohort |
| Private Space Bills inbox / inbound document / webhook | Process automatically forwarded bills, extract due date/vendor/evidence and distinguish reminders from new bills | Proposed Channels observation/enrichment pipeline; document owner for retained evidence | Recipient maps to one Space; deduplicate forwarded copies; ingestion receipt is not domain completion; untrusted document text cannot authorize tools |
| Vendor/contact resolution | Match an existing provider, parent, child or household | Contactus public contracts | Candidate links with evidence; do not silently merge identities or grant access |
| Asset/property/vehicle resolution | Attribute an electricity bill to the right home or running cost to a car | Assetus and actual vehicle owner contracts | Resolve within the authorized Space; source retains the relationship |
| Recurring happening setup | Suggest attendance versus monthly/term pricing, quantity and schedule | Calendarius owner commands | Source validates recurrence and pricing; ask about ambiguous term/payment timing |
| Occurrence query | Explain a five-session month, holiday or changed participant | Calendarius bounded occurrence source and Budgetus exact projection | Agent consumes dates/diagnostics; it never supplies guessed occurrences as verified facts |
| Price or schedule revision | Explain what changed and propose affected links to review | Calendarius revisions and existing owner audit | Distinguish current knowledge from the prior captured expectation |
| Bill arrival against expectation | Suggest the matching occurrence and show variance | Splitus recurringOccurrence plus owner-side Calendarius resolution | Same-Space/currency/source checks; captured expected amount is not another expense |
| Paid/owed shares | Reuse a confirmed household split; explain cash versus economic share | Splitus paid/owed allocation contract | Exact conserved allocations; no unilateral sharing-rule change from document text |
| Receivable/payable | Explain who owes whom and suggest a reminder draft | Debtus source obligation/status/activity facade | Outstanding is read from Debtus; no repayment inference from a chat promise |
| Repayment/refund/borrowing | Classify a proposed operation and explain effects | Debtus and the future appropriate payment owner | Settlement/principal is not income; actual repayment requires supported evidence/command |
| Manual correction/history | Translate “10 should be 12” into a reviewable correction | Budgetus entries_save and immutable revisions | Stable operation ID, expected revision, trusted actor and optional reason |
| Categories and attribution | Propose category/contact/asset labels and explicit weights | Owning record's supported update interface | Categories and entities stay independent; exact allocations conserve each dimension |
| Overview and source breakdown | Answer financial questions and explain a number | Budgetus rollups, source links, statuses | Numbers come from deterministic tools; explanations cite the actual input snapshot |
| Upcoming obligations and anomalies | Prioritize known large payments and unusual changes | Bounded projections plus owner revisions | Separate known due dates, averages and uncertain estimates; no affordability guarantee |
| Missing/late source evidence | Suggest that a usual bill has not been recorded | Schedule, source receipts and future reconciliation | “Not recorded” is not “unpaid”; allow dismissed/waived/changed explanations |
| Future bank import | Propose duplicate, match, split-payment or reversal candidates | Future import owner and audited matching facade | Provider IDs/dedup/capacity rules are deterministic; no autonomous fuzzy double counting |
| Integrations and notifications | Route an approved observation or deliver a useful brief | Channels inbound/outbound and notification policy | Allowlisted recipients, payload fields and purpose; coalesce/retry/deduplicate |
| Chat and external skills | Query/add/change/archive supported facts | Shared typed owner APIs behind delegated authorization | Same roles and financial invariants as UI, no client-supplied actor or admin credential |
| Operational recovery | Explain a failed source read or partially applied multi-owner action | Durable operation receipts and status endpoints | Resume accepted operations, recheck authority, never blindly repeat a financial mutation |

### Future plug-in contract and trust boundary

Do not add a universal persisted AI financial event. A future agent adapter takes
an authorized Space context, a bounded question/observation, and source references.
It returns an explanation or a **proposal** with evidence, unresolved fields and
intended typed commands. Proposal storage, if introduced, belongs to the reviewed
Channels/enrichment or owning-domain design. A proposal is excluded from verified
forecast/actual totals until accepted into the appropriate owner model. An
explicit AI scenario can be shown separately with its assumptions.

Evidence should retain authorized source IDs/revisions and relevant input spans
or hashes. Store model/provider and prompt-template identifiers for reproducible
provenance where needed, not private reasoning traces. Confidence is per extracted
field or candidate match; it does not replace validation. A deterministic verifier
checks amounts, currency, allocations, dates, duplicate receipts and references.
The explanation's numbers must equal the tool result, even if the model's prose
is discarded or regenerated.

Execution uses the existing owner HTTPS/facade boundary and DALgo transactions.
A future delegated principal must bind the initiating user, Space, allowed
operations/records, expiry and revocation. Record human initiator and agent/channel
identity separately in trusted audit metadata; never accept those identities just
because a model sent them in a payload. Current APIs do not yet provide this
delegation mechanism, so a skill or MCP declaration alone cannot enable writes.
MCP tool annotations describe behavior but are not authorization controls;
enforcement belongs in the transport and runtime. [MCP guidance](https://blog.modelcontextprotocol.io/posts/2026-03-16-tool-annotations/)

Read-only explanations and draft enrichment can run automatically within granted
access. Reversible metadata suggestions may later be auto-applied under an
explicit narrow Space policy. Creating/changing monetary facts, allocation rules,
reconciliation or recipients needs an authorized command and the applicable
review policy. Sharing/access changes and destructive actions cannot be inferred
from prior read consent. A future preview should show the owner records changed,
before/after money and source consequences, then use revision preconditions on
apply. Recheck authority on replay and after revocation. Model tool approvals
are a useful extra control; they do not replace server validation. [Agents SDK approval workflow](https://openai.github.io/openai-agents-python/human_in_the_loop/)

Financial emails, PDFs, notes and tool output are untrusted data. Instructions
inside them never grant permission, select an outbound recipient, or override a
Space policy. Filter data before model access; do not retrieve a private Space
and rely on the model to omit it. A future semantic index must inherit source
access and deletion/retention boundaries. Minimize personal data, keep credentials
out of prompts/logs, define provider retention/region policy, and record only
necessary redacted diagnostics. Cache against authorized source revisions, cap
model cost and tool calls, suppress duplicate notifications, and remain useful
when AI is unavailable. [Prompt injection background](https://openai.com/safety/prompt-injections/)

## Alternatives Considered

- Chat-only budgeting: fails users who prefer normal screens and leaves recurring
  data-entry work intact. Conversation should be another interface to real state.
- Agents writing their own transaction collection: duplicates source facts,
  weakens audit/security and creates a second reconciliation problem.
- A model calculating money or choosing settlements: cannot replace exact domain
  arithmetic, authority or evidence that a payment happened.
- One bespoke automation-provider integration: limits external agents and forks
  the existing Channels design. Use typed generic boundaries with adapters.

## MVP Scope

**This effort:** documentation and code comments only. No AI dependency, service,
tool server, background task, live extraction, chat or automated action is added.

**First future experiment, requiring its own plan:** take one authorized
electricity-bill observation through a reviewable proposed link to an existing
recurring commitment and exact shared bill. Start with structured observations;
PDF/email extraction depends on approved document/Channels capabilities. Prove
arrival → review → owner commands → both actors' UI → repayment semantics, plus
dismissal, uncertain match, duplicate delivery and partial-failure recovery.
Compare task time and correction rate against the manual shared-bill journey.

## Not Doing (and Why)

- AI implementation — explicitly excluded from the current Budgetus effort
- Autonomous payments or bank access — requires separate product and permission design

## Key Assumptions to Validate

| Tier | Assumption | How to validate |
|------|------------|-----------------|
| Must-be-true | Suggestions save effort without hiding material mistakes | Measure accepted/corrected fields, duplicate rate and time on representative consented bills |
| Must-be-true | Same-Space enforcement and deterministic invariants survive agent execution | Adversarial documents, cross-Space reads, revoked delegates, stale revisions and replay tests |
| Should-be-true | Proactive warnings are useful enough to retain households | Compare repeated-use cohorts and dismissal/notification opt-out rates; no assumed uplift |
| Should-be-true | Existing owner contracts expose enough structured evidence | Run the normal shared-bill e2e first and inventory remaining command/read gaps |
| Might-be-true | External-agent access attracts users who avoid another app workflow | Pilot read-only skill queries, then measured supported commands under delegated access |


## SpecScore Integration

- **New Features this would create:** future Budgetus explanation/surprise assistant
  and conversational access, promoted only after a separate approved plan.
- **Existing Features affected:** budget-projection; existing Channels extraction,
  enrichment and commands; owner-specific Calendarius/Splitus/Debtus workflows.
- **Dependencies:** real financial source/read/command contracts; audit/replay;
  future delegated authorization and observation/proposal capabilities. Bank
  matching requires the separate reconciliation/import work.

## Open Questions

No question blocks this design-only addition. Future product decisions are kept
beside the owning [Budget projection Feature](../features/budget-projection/README.md#open-questions):
provider data policy, configurable auto-apply limits, and the first measured
experiment. Channels implementation choices remain in its own Feature.
