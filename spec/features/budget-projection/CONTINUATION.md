# Budgetus / Debtus / Splitus continuation checkpoint

Parked 2026-09-07 at the user's explicit request to preserve token limits and
RESUMED the same day by a single owner (the codex agent was stopped). This is
an implementation handoff, not a second product specification.
State (2026-09-10): both MVP journeys pass on the contact-offer design and every
repository of the stream is landed on `origin/main` with releases (see
"Landing receipt" below); only stream cleanup remains.

## Landing receipt (2026-09-10)

Every repository of stream `splitus-contactus-invite-local-20260906` is on
`origin/main`; the previous "local-only" instruction was lifted by the founder
on 2026-09-07 ("1 lift").

- Wave 1 (libraries): sneat-core-modules v0.73.0; sneat-go-core v0.69.0;
  sneat-libs 0.27.17 (sneat-apps main has since moved to 0.27.19);
  sneat-ext-contracts calendarius 0.27.8, listus 0.0.10, debtus 0.2.4,
  splitus 0.2.3, budgetus 0.2.7, contactus 0.12.9 (npm and Go tags).
- Wave 2 (extensions): contactus backend v0.4.0 (PR #104); calendarius backend
  v0.10.4/v0.11.0 + npm 0.26.0 (PRs #80, #81); splitus backend v0.2.0 + npm
  0.2.3 (PRs #17, #18); listus main c92537c6 + npm 0.1.6 (later 0.1.7),
  backend tag backend/v0.1.16; debtus main b045d38f (PR #120), backend tag
  backend/v0.2.46, npm 0.2.3 (PR #128, landed f24f0853 on 2026-09-10);
  budgetus backend v0.4.0 + npm 0.6.0 (PR #64, this spec included).
- Wave 3 (composition): sneat-go host PR #1083 landed at c2658bc0, Go CI and
  "Deploy to Cloud Run" green; sneat-apps PR #3516 landed at 9c5ddb06 (pins calendarius 0.26.0, splitus 0.2.3,
  budgetus 0.6.0, debtus 0.2.3; top-level `payment-offer` Space chooser route).
- Tooling landed on the way: sneat-dev/wb PRs #448, #449 (cleanup guard),
  #451 (schema-2 stream state reader), #455/#456 (`deps propagate --undo`
  for superseded and registered-consumer links); Backstage lessons #396,
  #398, #402; sneat-ext-contracts #56 (release-candidate mirrors nx
  major-zero bumps); listus #55/#56/#61 (PR-based publish under a fenced
  main).
- Branch protection: `main` of the six extension repos is fenced with strict
  required checks. debtus (PR #132) requires always-posting "backend gate" /
  "frontend gate" jobs, which is the pattern to copy; the other five require
  only the stack-detection job, peer-range-guard/architecture and WIP because
  path-filtered jobs never post on single-stack PRs (`wb pr land` still
  inspects every candidate check).
- Not done / follow-ups: sneat-go pins listus and debtus backends by
  pseudo-version; re-pin to the tags on the next bump. Economic rollups
  across each party's private Space and `yourParty` in the calendarius
  contract remain non-MVP. Stream worktrees are kept until `wb stream end`.

## Resume progress (2026-09-07, single owner)

- Step 1 DONE: the expanded shared-bill journey passed end to end on the live
  local stack (`tests/splitus/housemates-live.spec.ts` 1/1, receipt
  `test-results/splitus-live/.last-run.json` = passed). Fixes landed locally
  with regression tests: calendarius `bea0619` (day view renders async slots),
  debtus `5de0eb7` (navigator accepts bare same-Space linkage keys),
  sneat-ext-contracts `0d375ee` (repayment receipt accepts `dueDateTask`).
  All three are relinked into the app preview via WB propagate.
- Step 5 DONE (presentation): calendarius `0247ae8` shows monthly recurring
  slots on their anchored day of month (clamped to month end), UI suite
  229/229; charges stay backend-authoritative.
- Steps 2, 3, 4 DONE: bilateral backend verified with DAL tests and grant
  resolution in the charge provider (calendarius `b0243de`, `b681380`,
  merged into the stream at `c02236f`; the earlier charge-test failures were a
  stale base). Owner offer / counterpart `payment-offer` page / contract types
  landed (calendarius `dd1e71b`..`327eb2d`, `b20f1f1`; contracts `3b70d1c`).
  The two-Space journey `frontend/tests/financial-agreements/bilateral-agreement.live.spec.ts`
  PASSED 1/1 on the live stack (runner `/private/tmp/budgetus-run-bilateral.py`,
  log `/private/tmp/budgetus-bilateral-e2e.log`). Host binary now
  `/private/tmp/budgetus-dated-host-bilateral` (built from the stream go.work
  after the merge). See the feature README "Bilateral agreement acceptance".
- Founder redirect (2026-09-07, verbatim): "No manual enter of space id ...
  use invitus or other way to connect same logical contact across multiple
  spaces" and "1 lift" (local-only instruction lifted). Contact-based offers
  implemented and PASSING live: calendarius `a585fda`, `6fb2c82`, `4a5afff`,
  `3e01807`; contactus `0d6acc7` (resolver, worktree
  `financial-reference-contactus-20260906`, PR #104); sneat-go `11a217d4`;
  sneat-apps `8c690a480` (+ `c9b137cdc` helper race fix). Shared regression
  re-passed in the same composition. Host binary
  `/private/tmp/budgetus-dated-host-contactoffer`.
- Landing campaign state: sneat-go-core v0.69.0 and sneat-dev/wb PR #448
  landed; dal-go/dalgo PR #156 green but the target is unfenced (founder
  decision needed); wave 1 (core-modules, contracts PR #53, sneat-libs) in a
  merger lane; waves 2–3 pending. Provider relink script:
  `/private/tmp/budgetus-relink-all.sh` — re-run it after ANY commit in the
  sneat-apps worktree (its pre-commit hook reinstalls published packages).
- Residual non-MVP work: economic rollups across each party's private Space;
  `yourParty` in the published calendarius contract.
- Lessons recorded (Backstage worktree `budgetus-dated-lessons-20260907`,
  commits `4d2c0f4`, `d2e40d5`, unpushed): receipt-parser allowlist drift;
  two persisted same-Space linkage key forms.
- Host rebuild/relaunch helper for :4303 is in the session scratchpad
  (`host-rebuild-launch.py`: `wb run -- go build -o /private/tmp/<name> .` in
  the sneat-go stream worktree, then execve with the private env JSON).
- Founder UX standard captured 2026-09-07: efficient screen use, especially
  on mobile, never at the cost of clarity; whitespace only on landing pages.
Read the owning feature README for product/domain decisions. Resume existing
worktrees and local dependency links; do not restart the repository audit.

## Scope and authority to retain

- Highest priority: regular happening payments. A happening offers alternatives
  (EUR 15 per lesson or EUR 40 monthly); payer and receiver commit to ONE selected
  deal. Each Space sees its own expense/income from the same owner-held terms.
- Backend owns recurrence, financial totals, reconciliation, and authorization.
  UI renders server results; pagination must never change totals.
- Source extensions own facts; Budgetus derives them, never copies schedules.
- All mutations use extension HTTPS APIs and DALgo. No client/direct Firestore writes.
- Due debt/bill/invoice and optional Listus todo share ONE native date-only
  Calendar task, linked reciprocally with Sneat Linkage and stable subpaths.
  Partial repayment retains the task; full repayment completes it. Todo checks
  must never mark source debt paid. Ordinary Listus due items use the same port.
- Real persisted UI acceptance only; no fixtures, intercepted success or financial
  Admin seeds. Private Space isolation remains essential.
- Keep work LOCAL and UNPUBLISHED until MVP ready. Do not spend time on PRs,
  releases or main merges. Preserve every worktree and existing changes.
- AI integrations are ideas/spec hooks only, not implementation. Keep cross-module
  AI ideas in Backstage; bill inbox proposals, explanations, and authorized chat.

## Verified acceptance and remaining work

Passed before due-task expansion: manual income/expense correction with immutable
history and month totals; selected monthly agreement option and history; shared
bill EUR 100 with economic shares 60/40 and asset attribution, repayment with zero
new income, cross-Space invite/privacy and page-independent totals; standalone
Splitus repayment. See README for test paths and details.

Passed new due-task journeys:
- Ordinary Listus: create/cold read, date task, reorder with stable identity,
  reschedule, complete/reopen, clear date while retaining item. Log:
  /private/tmp/listus-dated-task-live.log (1/1).
- Legacy Debtus: fresh contact/transfer EUR 12.34, explicit atomic capability
  adoption, Calendar/Listus date task, cold read, partial EUR 4 to 8.34, full to
  zero, repayment action removed. Test checkpoint 1857a9c; final UI 5538aa7.
  Receipt: Debtus frontend/dist/.playwright/apps/debtus-app-e2e/test-output/.last-run.json
  was independently read as passed with no failed tests.

Expanded shared journey reached and passed all SIX directed persisted Linkage
assertions and cold due-form hydration. It last failed Calendar cold display,
before completing partial/full repayment checks. Same-run diagnostics verified
correct Space/date query and received due slot. CalendarDay template checked
non-reactive weekday.day.slots while rendering slots() signal. Focused fix and
regression are being finalized in the Calendar stream worktree. Do not claim
expanded shared acceptance until rerun passes. Diagnostic /my prewarming is NOT
an acceptable fix. Monthly recurring slots lacking weekdays also appear to be
omitted by groupRecurringSlotsByWeekday; this is a distinct unresolved display
issue, not permission to implement financial recurrence on the client.

Whole MVP's main remaining product slice is bilateral offer/confirmation/revocation
and receiver-Space projections + UI + real two-Space acceptance. Single-Space
recorded_external agreements already work and must remain compatible.

## Prioritized continuation

1. Review the final Calendar agent handoff, link Calendar to the app, restart
   preview after archiving ONLY its generated Vite cache, run expanded shared
   bill due/partial/full repayment journey. Remove diagnostics, retain meaningful
   loaded-state assertion for completed-task absence, document monthly display gap.
2. Review/checkpoint bilateral backend work in its isolated worktree. Contracts
   already have offered/confirmed states and grant types; extend them minimally.
3. Implement reporting-Space grant resolution in the Calendar charge provider:
   reference-only authorized grants -> owner immutable terms -> expense/income
   for the authenticated reporting Space. Budgetus consumes existing charge facts.
   Do not duplicate agreements, catalog pricing or projected transactions.
4. Minimal owner offer + counterpart confirm/revoke UI, then two actual Spaces
   choose the SAME option and prove payer expense and receiver income. Verify
   unauthorized reads/mutations, stale revision, replay, changed terms, revocation,
   no duplicates and history. Reuse existing recorded_external path.
5. Resolve remaining monthly Calendar presentation gap without moving authoritative
   monetary recurrence to UI. Re-run changed-path tests and final composed build.
6. Update feature acceptance evidence and identify residual non-MVP work. Publish
   only after user resumes/changes the current local-only instruction.

Bilateral design boundary for the parked agent: Space parties only for bounded
MVP; do not expose foreign contacts/assets. Owner may create offered terms;
explicit named counterpart authorized in its own Space may read a minimal offer
and confirm only its own party. Confirm immutable TERMS revision, not latest
catalog price: a later catalog edit alone does not invalidate a frozen offer.
Term edits clear confirmation and invalidate stale grants. CAS/replay/history
and current Space role checks are mandatory. No last actor impersonation.

## Worktree inventory at parking start

Later agent checkpoints may supersede the SHA listed here: inspect HEAD/status
and the agent's handoff before changing anything. Canonical clones stay read-only.

- **budgetus**: `78de78ed06e2aa081bd0af9162e1f5e71c70e474`
  - Path: `/Users/alex/projects/sneat-co/budgetus/.worktrees/splitus-contactus-invite-local-20260906`
  - Branch: `stream/splitus-contactus-invite-local-20260906`
  - Dirty at snapshot: M spec/features/budget-projection/README.md
- **apps**: `cb97418c94ae83b85c468fcf6f9b160f3aaa7658`
  - Path: `/Users/alex/projects/sneat-co/sneat-apps/.worktrees/splitus-contactus-invite-local-20260906`
  - Branch: `stream/splitus-contactus-invite-local-20260906`
  - Dirty at snapshot: M tests/splitus/shared-budget-task-links.ts
- **calendar**: `8629da1ef09242388e31e3ad50c34c7fce459d02`
  - Path: `/Users/alex/projects/sneat-co/calendarius/.worktrees/splitus-contactus-invite-local-20260906`
  - Branch: `stream/splitus-contactus-invite-local-20260906`
  - Dirty at snapshot: M frontend/libs/extensions/calendarius/ui/src/lib/components/calendar/components/calendar-day/calendar-day.component.html
 M frontend/libs/extensions/calendarius/ui/src/lib/components/calendar/components/calendar-day/calendar-day.component.spec.ts
- **debtus**: `5538aa7ff029893818a1f0e9c385710fad76f7af`
  - Path: `/Users/alex/projects/sneat-co/debtus/.worktrees/debtus-source-repayment-ui-20260906`
  - Branch: `feature/debtus-source-repayment-ui-20260906`
  - Dirty at snapshot: clean
- **listus**: `0f911826b417767df7ef9944fe9f3737c2dfae9f`
  - Path: `/Users/alex/projects/sneat-co/listus/.worktrees/listus-dated-task-mvp-20260906`
  - Branch: `listus-dated-task-mvp-20260906`
  - Dirty at snapshot: clean
- **contracts**: `486054468af843b9ec7912f3ab8d64a5fe505248`
  - Path: `/Users/alex/projects/sneat-co/sneat-ext-contracts/.worktrees/financial-agreement-provider-union-20260906`
  - Branch: `financial-agreement-provider-union-20260906`
  - Dirty at snapshot: clean
- **core-modules**: `cdf4001d58c940242b49606f20d721c2569f91b0`
  - Path: `/Users/alex/projects/sneat-co/sneat-core-modules/.worktrees/listus-linkage-resolver-20260906`
  - Branch: `listus-linkage-resolver-20260906`
  - Dirty at snapshot: clean
- **host**: `a5e89c0b22d66d8e0141b123930388d51b5444ea`
  - Path: `/Users/alex/projects/sneat-co/sneat-go/.worktrees/splitus-contactus-invite-local-20260906`
  - Branch: `stream/splitus-contactus-invite-local-20260906`
  - Dirty at snapshot: clean
- **core**: `b40613c39e64fb5a96c1c35990ce3f1cc76f6152`
  - Path: `/Users/alex/projects/sneat-co/sneat-go-core/.worktrees/linkage-stable-subpath-mvp-20260906`
  - Branch: `linkage-stable-subpath-mvp-20260906`
  - Dirty at snapshot: clean
- **libs**: `18b0e098bdb2d28ff829a25b22d727ea39c1cfc6`
  - Path: `/Users/alex/projects/sneat-co/sneat-libs/.worktrees/splitus-contactus-invite-local-20260906`
  - Branch: `stream/splitus-contactus-invite-local-20260906`
  - Dirty at snapshot: clean
- **dalgo**: `66c6b2fbce8cea06e3d39823d36ce425141ad4c3`
  - Path: `/Users/alex/projects/dal-go/dalgo/.worktrees/validated-tx-stable-identity-20260907`
  - Branch: `validated-tx-stable-identity-20260907`
  - Dirty at snapshot: clean
- **contactus**: `bdc2931695766d6535718bdf3747f241ac9212c9`
  - Path: `/Users/alex/projects/sneat-co/contactus/.worktrees/splitus-contactus-invite-local-20260906`
  - Branch: `stream/splitus-contactus-invite-local-20260906`
  - Dirty at snapshot: M backend/facade4contactus/create_contact.go
 M backend/facade4contactus/create_contact_test.go
- **splitus**: `a2f8ad8964306437bb4a975373a734def0ceb66c`
  - Path: `/Users/alex/projects/sneat-co/splitus/.worktrees/splitus-contactus-invite-local-20260906`
  - Branch: `stream/splitus-contactus-invite-local-20260906`
  - Dirty at snapshot: clean

Contactus's two dirty company-create backend files predate this wrap-up and are
unrelated: preserve them. Never blanket reset, stash or clean these worktrees.

## Local composition and restart

Use fixed WB `/private/tmp/wb-budgetus-local-links-npm`; released WB could not read
this stream's schema. Source is WB worktree published-rebatch-ack-recovery.
Set `pnpm_config_verify_deps_before_run=warn` AND
`npm_config_verify_deps_before_run=warn` for pnpm and nested test runners. Otherwise
pnpm dependency verification can silently restore published libraries.
Local package realpaths inside .pnpm can be valid WB stages; inspect stage/export.
No pnpm install, go mod tidy or go get merely to repair a linked build.

All composed Go work uses GOWORK at:
/Users/alex/projects/sneat-co/sneat-go/.worktrees/splitus-contactus-invite-local-20260906/go.work
Bilateral agent must use its own temporary copied workspace replacing Calendar;
never mutate this live composition until review/integration.

Serial local provider refresh (no concurrent link changes/test runs):
`CI=true pnpm_config_verify_deps_before_run=warn /private/tmp/wb-budgetus-local-links-npm deps propagate local PROVIDER --to CONSUMER --stream splitus-contactus-invite-local-20260906 --register-consumer`

Preview at https://localhost:4222, log /private/tmp/budgetus-dated-preview-4222.log.
Last start includes Debtus 5538aa7, contracts 4860544, Calendar 8629 (before final
CalendarDay fix). Owned session 69145; recheck actual listener before stopping.
After provider refresh, archive app .angular/cache/22.1.6/sneat-app to private tmp,
then from app worktree run:
`NX_DAEMON=false pnpm_config_verify_deps_before_run=warn /private/tmp/wb-budgetus-local-links-npm run -- pnpm start:sneat-app -- --port=4222`

API https://localhost:4303 uses /private/tmp/budgetus-dated-host-acceptance,
log /private/tmp/budgetus-dated-acceptance-api.log; last session 30641.
Includes host a5e89c0, core-modules cdf4001, Debtus backend 99a021f, contracts
4860544, DALgo 66c6b2. Launch environment is PRIVATE JSON
/private/tmp/budgetus-dated-host-env.json; read with json/os.execve, never parse
whitespace from process environment or print credentials. /health is 404 and is
not a valid readiness probe. Preserve shared emulator data/services (Auth9099,
Firestore8080, project demo-local-sneat-app), baseline API4300 and other previews.

Shared runner: python3 /private/tmp/budgetus-run-dated-shared.py;
log /private/tmp/budgetus-dated-shared-e2e.log. Actual committed spec is app
playwright.splitus-live.config.ts with grep 'shared household budget'; set
E2E_SKIP_WEBSERVER=1, BASE_URL=https://localhost:4222 and API4303/v0/.
Keep traces off. Private credentials remain in tmp, never in this spec or Git:
owner email splitus-e2e-auth.json, owner current password
splitus-e2e-auth-update.json, guest budgetus-nonmember-01a075e2.json.

Debtus UI tests must use Angular Nx executor (direct Vitest lacks JIT setup):
`NX_DAEMON=false pnpm_config_verify_deps_before_run=warn /private/tmp/wb-budgetus-local-links-npm run -- pnpm exec nx test ext-debtus-ui`
34 passed; log /private/tmp/budgetus-due-form-tests.log.
App 37 tests and production build passed before latest provider fixes; do not
misrepresent as final latest-assembled-tree validation. Other evidence:
/private/tmp/budgetus-dated-app-tests.log,
/private/tmp/budgetus-dated-production-build.log,
/private/tmp/budgetus-dated-e2e-types.log,
/private/tmp/budgetus-dated-composition-tests.log.

## Correctness fixes to preserve

- Legacy capability adoption must be explicit and atomic with authorized mutation.
  Reverted unsafe passive-GET activation must not return. Core planning performs
  all reads first and binds one-time apply to original DALgo transaction.
- common4all JSON response preserves existing CORS origin; host sets origin before
  auth handler. Temporary global ResponseWriter wrapper was removed intentionally.
- Calendar Firestore Ref/RelatedRef/Task/Mutation tags are canonical; Go timestamps
  may have 0..9 fractional digits, due-response parser accepts them.
- Source lineID is opaque up to 512 bytes; physical document IDs retain stricter
  existing validation. Persisted Linkage uses module, not extID; Calendar ItemID
  includes @spaceID; embedded item references use stable subpath selectors.
- Source-obligations response source is TOP LEVEL, not latestReceipt.source.
- Due drafts are per obligation; unchanged failed retries reuse operation identity;
  late async results after navigation are discarded. Saved title comes from server.

## Final bilateral parking receipt

Separate worktree:
/Users/alex/projects/sneat-co/calendarius/.worktrees/bilateral-financial-mvp-20260907
Branch agent/bilateral-financial-mvp-20260907, commit c8d30fe
(`feat(calendarius): add bilateral agreement commands`), clean when inspected.
WB checkpoint refs/wb/checkpoints/bilateral-financial-mvp-20260907.
NOT integrated into live host or Calendar stream; NOT reviewed or fully tested.

Five backend files add offered Save for Space parties, minimal ReadOffer,
party Confirm/Revoke and HTTP routes, terms/CAS/fingerprint checks, evidence and
reference-only grants. Agent reports API package tests pass; facade compiles but
two financial-charge tests fail with `financial agreement charge page metadata
is invalid`. Treat claimed existing/baseline attribution as unverified until
comparing the same dependency composition before/after c8d30fe. No new DAL
integration tests were written. Grant create/update behavior is unverified.

Do not integrate this checkpoint on the strength of compilation. First inspect
its changes, then add DAL-backed authorization, two-party confirmation,
CAS/replay, revoke/grant tests. Reporting-Space grant provider, host wiring, UI
and real two-Space E2E remain unfinished. Resume only when the user resumes work.

## Final Calendar parking receipt

Calendar stream HEAD bea061909a2ffe86d57aa5138737bdae7375e4f1, independently
verified clean. Two files only: CalendarDay empty state now uses the same slots()
signal as row rendering; a regression proves received slot/title renders instead
of Nothing scheduled. Agent reports the Angular Nx UI suite passed 222/222.
The live preview still contains the older linked Calendar build. No full shared
E2E rerun was attempted during parking. Relink/restart/rerun is first on resume.
All temporary shared-helper diagnostics were removed. Its only remaining change
at wrap-up is the actual top-level source response assertion correction.
Both implementation agents have stopped; no new parallel work is pending.
