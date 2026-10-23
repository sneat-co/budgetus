# Budgetus

Budgetus is a private Sneat extension workspace. It contains the Angular/Ionic
application plus the private runtime and UI layers; its public integration API
is [`@sneat/extension-budgetus-contract`](https://www.npmjs.com/package/@sneat/extension-budgetus-contract),
owned and published by [`ext-budgetus`](https://github.com/sneat-co/ext-budgetus).

## Stack

- **Nx** workspace (`@nx/angular` 22)
- **Angular 21** + **Ionic 8**
- **Firebase** auth via the shared Sneat platform packages (`@sneat/app`,
  `@sneat/auth-ui`, …)
- **Vitest** unit tests, **Playwright** e2e

## Layout

```
apps/
  budgetus-app/        # the Ionic app (composition root)
  budgetus-app-e2e/    # Playwright e2e
libs/extensions/budgetus/
  runtime/             # @sneat/extension-budgetus            — service impls + provideBudgetus()
  ui/                  # @sneat/extension-budgetus-ui         — routes/pages/components
landings/              # static Astro marketing site (the public apex) — see docs/HOSTING.md
```

## Wiring extension services (DI)

Consumers depend only on the public **contract** package; the private **runtime** lib binds those
tokens to implementations. There are two places to bind, and the choice matters
for startup cost. Full rationale in the
[frontend-apps standard](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/frontend-apps.md).

**1. Root register function — `provideBudgetus()` (default).** One function
binds **every** always-on contract token; the app calls it once at bootstrap
(`apps/budgetus-app/src/main.ts`). Single wiring call, single audit site, no
unbound-token crashes.

```ts
// libs/extensions/budgetus/runtime/src/lib/provide-budgetus.ts
export function provideBudgetus(): Provider[] {
  return [ListService, { provide: BUDGETUS_SERVICE, useExisting: ListService }];
}
```

**2. Lazy, route-scoped providers (for heavy, route-only capabilities).** When a
capability is reached on **one route** and drags in a **heavy or cross-extension
dependency** (e.g. a sibling extension's service that is *not* `providedIn:'root'`),
do **not** bind it at root — a user who never opens that route would pay for it.
Ship a route bundle whose `providers` create a child injector, so those services
load **only when the route activates**. The UI can lazy-load its page while the
page still injects only the public contract token:

```ts
// libs/extensions/budgetus/runtime/src/lib/provide-budgetus-<feature>.ts
export function provideBudgetus<Feature>(): Provider[] {
  return [
    HeavyDep,                                       // not providedIn:'root'
    <Feature>Service,
    { provide: <FEATURE>_SERVICE, useExisting: <Feature>Service },
  ];
}

export const budgetusFeatureRoutes: Route[] = [
  {
    path: '<feature>/:id',
    providers: [...provideBudgetus<Feature>()],     // route-scoped, lazy
    loadComponent: () =>
      import('@sneat/extension-budgetus-ui').then((m) => m.<Feature>PageComponent),
  },
];
```

The host mounts `...budgetusFeatureRoutes` under its space shell; the same export
serves both `budgetus-app` and the main Sneat app. Rule of thumb: **bind in
`provideBudgetus()` by default; move a binding to a route-scoped bundle
when it is used on one route only *and* pulls in a heavy/cross-extension dep.**

## Develop

```sh
pnpm install
pnpm exec nx serve budgetus-app          # dev server
pnpm exec nx build budgetus-app          # production build -> dist/apps/budgetus-app/browser
pnpm exec nx run-many -t lint test build
```

## Landing site (`landings/`)

A static **Astro** marketing site that owns the public apex domain. The Angular
app is mounted at the **root of the same origin**; Cloudflare static
assets (no Worker script: `landings/public/_redirects` + the SPA fallback) serve
the landing at `/`, `/{locale}/*` and static files, and the app shell for
everything else. `pnpm build` produces the
combined distribution. The scaffold is apex-only by default with `example.com`
placeholders. See the routing model in [`docs/HOSTING.md`](docs/HOSTING.md).

```sh
cd landings && pnpm install && pnpm dev
```

**Read [`docs/HOSTING.md`](docs/HOSTING.md) before deploying** — it covers custom
domains, the apex-only recommendation, how to add a `www → apex` redirect (a zone
Redirect Rule, *not* a worker), and the exact Cloudflare token scopes each step
needs. Reference implementations: `surpriseless` and `requoter`.

## Notes

- The app's `appId` is cast `as SneatApp` because the placeholder id isn't in
  `@sneat/core`'s `SneatApp` union. Once your id is registered (or `SneatApp`
  accepts any string), the cast can be dropped.
- Dependency updates are managed by Renovate via `.github/renovate.json`
  (`extends: github>sneat-co/sneat-renovate-nx`).

## Standards

This is a **Sneat extension** — build it against the shared platform standards:

- **[Sneat extension standards](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/README.md)** — backend wiring, frontend apps, and UX conventions.
- **[Frontend UX standards](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/README.md)** — cards, buttons, lists, page layout, forms, modals, and loading/empty/error states.
- **[Screen flows & the UI component checklist](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/flows.md)** — read **before** building any form, page, or wizard: it covers how screens connect (entry → action → exit) so they don't end up orphaned.

## Funnel channels

Runtime user-flow hand-offs this product takes part in — how it feeds, and is
fed by, the rest of the Sneat ecosystem. Canonical map (all products, chains
and statuses): [backstage `docs/architecture/funnel-map.md`](https://github.com/sneat-co/backstage/blob/main/docs/architecture/funnel-map.md); [the record format](https://github.com/sneat-co/backstage/blob/main/docs/standards/funnel-channels-format.md).

These are **not** spec dependencies — see this product's backstage Idea doc
(`Related Ideas`) for those. Rows are verbatim excerpts of the canonical map;
edit them there, not here.

### Inbound

| ID | Source | Target | Channel | Trigger | Payload | Acquisition role | Status | Evidence |
|---|---|---|---|---|---|---|---|---|
| FC-school-portal-budgetus-01 | school-portal | budgetus | priced-lessons-to-family-budget | School bills a parent for a term | Budget line (recurring fee) | acquires:sneat-app — parent | planned | ADR 0021 §4 graduated bridge; no code |
| FC-calendarius-budgetus-01 | calendarius | budgetus | priced-happening-to-budget-line | User puts a price on a happening | Budget line (dated amount) | retains:sneat-app — budgeter | building | [budgetus `budget-projection`](https://github.com/sneat-co/budgetus/blob/main/spec/features/budget-projection/README.md) `Implementing`; PR #41 and #44 merged; host wiring code-complete in open `sneat-apps` PR #3503 — **see note B1** |
| FC-assetus-budgetus-01 | assetus | budgetus | renewal-to-budget-line | User records an asset renewal with a cost | Recurring budget line | retains:sneat-app — owner | building | Same projection code; `getRenewals` in assetus, bound by the data source in open `sneat-apps` PR #3503 — **see note B1** |
