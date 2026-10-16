# Togethered

Togethered product and implementation repository. It contains the Angular/Ionic
app and the Go backend implementation for the Togethered extension.

It is the frontend counterpart to [`sneat-mod-template`](https://github.com/sneat-co/sneat-mod-template)
(which scaffolds the Go module/backend).

## Repo model

Sneat extensions use the repository naming convention from
[`sneat-specs/standards/repo-naming.md`](https://github.com/sneat-co/sneat-specs/blob/main/standards/repo-naming.md):

- `<id>` — product / implementation / app repo. This is what this template
  creates.
- `sneat-ext-contracts` — the central public contract repo containing stable
  cross-repo boundaries for extension families.

Repo names and package names are different on purpose:

- repo: `ext-<id>`
- published frontend contract package: `@sneat/extension-<id>-contract`

For example:

```text
gameboard      # private product/app/implementation repo
ext-gameboard  # public extension-definition repo
```

Public frontend contracts are published from sibling libraries in
`sneat-ext-contracts`:

```text
libs/<id>/
```

Togethered consumes the published
`@sneat/extension-togethered-contract` package from
`sneat-ext-contracts/libs/togethered`. This implementation repo keeps only
deployable app code and implementation internals.

The `@sneat/extension-togethered-internal` and
`@sneat/extension-togethered-shared` libraries are workspace-private. They are
built for the Togethered app and are not npm release targets.

## Stack

- **Nx** workspace (`@nx/angular` 22)
- **Angular 21** + **Ionic 8**
- **Firebase** auth via the shared Sneat platform packages (`@sneat/app`,
  `@sneat/auth-ui`, …)
- **Vitest** unit tests, **Playwright** e2e

## Backend ownership

The Go module is rooted at `backend/` with module path
`github.com/sneat-co/togethered/backend`.

- Core domain/application code and ports live in `backend/facade4togd`,
  `backend/models4togd`, `backend/delayed4togd`, and related core packages.
- Concrete non-bot platform adapters and contract-backed cross-extension
  adapters live in `backend/integration4togd`.
- No Togethered backend package may import another extension implementation
  module. Cross-extension dependencies must be public `ext-<id>/backend`
  contracts or injected consumer-owned ports; only Sneat-Go binds concrete
  implementations.
- Bot delivery lives centrally in
  [`sneat-bots/extensions/togethered`](https://github.com/sneat-co/sneat-bots/tree/main/extensions/togethered).
- `sneat-go/pkg/modules/togethered` is executable composition only.

See [`backend/README.md`](backend/README.md) and the shared
[extension backend architecture](https://github.com/sneat-co/sneat-specs/blob/main/standards/extension-backend-architecture.md).

## Layout

```
apps/
  togethered-app/        # the Ionic app (composition root)
  togethered-app-e2e/    # Playwright e2e
libs/extensions/togethered/
  internal/            # @sneat/extension-togethered-internal   — service impls + provideTogetheredInternal()
  shared/              # @sneat/extension-togethered-shared     — pages/components
landings/              # static Astro marketing site (the public apex) — see docs/HOSTING.md
```

## Wiring extension services (DI)

Consumers depend only on **`contract`** tokens; the **`internal`** lib binds those
tokens to implementations. There are two places to bind, and the choice matters
for startup cost. Full rationale in the
[frontend-apps standard](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/frontend-apps.md).

**1. Root register function — `provideTogetheredInternal()` (default).** One function
binds **every** always-on contract token; the app calls it once at bootstrap
(`apps/togethered-app/src/main.ts`). Single wiring call, single audit site, no
unbound-token crashes.

```ts
// libs/extensions/togethered/internal/src/lib/provide-togethered-internal.ts
export function provideTogetheredInternal(): Provider[] {
  return [ListService, { provide: TOGETHERED_SERVICE, useExisting: ListService }];
}
```

**2. Lazy, route-scoped providers (for heavy, route-only capabilities).** When a
capability is reached on **one route** and drags in a **heavy or cross-extension
dependency** (e.g. a sibling extension's service that is *not* `providedIn:'root'`),
do **not** bind it at root — a user who never opens that route would pay for it.
Ship a route bundle whose `providers` create a child injector, so those services
load **only when the route activates**. `internal` may import `shared`, so the
route can lazy-load the shared page while the page still injects only the token:

```ts
// libs/extensions/togethered/internal/src/lib/provide-togethered-<feature>.ts
export function provideTogethered<Feature>(): Provider[] {
  return [
    HeavyDep,                                       // not providedIn:'root'
    <Feature>Service,
    { provide: <FEATURE>_SERVICE, useExisting: <Feature>Service },
  ];
}

export const template<Feature>Routes: Route[] = [
  {
    path: '<feature>/:id',
    providers: [...provideTogethered<Feature>()],     // route-scoped, lazy
    loadComponent: () =>
      import('@sneat/extension-togethered-shared').then((m) => m.<Feature>PageComponent),
  },
];
```

The host mounts `...template<Feature>Routes` under its space shell; the same export
serves both `togethered-app` and the main Sneat app. Rule of thumb: **bind in
`provideTogetheredInternal()` by default; move a binding to a route-scoped bundle
when it is used on one route only *and* pulls in a heavy/cross-extension dep.**

## Create a new extension

Clone this template into your `<id>` product/app repo, then run the rename script
with your extension id (a single lowercase token):

```sh
./customize.sh gameboard
pnpm install                       # reconcile the renamed workspace packages
pnpm exec nx build gameboard-app   # verify
```

`customize.sh` renames `template → <id>` across the workspace (app, libs,
package names, symbols, selectors, `appId`/title) **without** corrupting Angular
keywords like `templateUrl`, inline `template:`, or `<ng-template>`. It removes
itself when done.

If the extension needs a public definition repo, create `ext-<id>` separately
with:

```text
typespec/
backend/
frontend/
```

Add the new family contract to `sneat-ext-contracts/libs/<id>` and consume the
published `@sneat/extension-<id>-contract` package from the implementation repo.

### Adjust these placeholders after scaffolding

`customize.sh` cannot know your product's domain or per-property IDs, so set
these by hand:

- **Google Analytics (landing)** — replace the `G-XXXXXXXXXX` placeholder in
  `GA_MEASUREMENT_ID` at the top of `landings/src/layouts/BaseLayout.astro` with
  your domain's GA4 Measurement ID. Look it up (or add a new property) in
  [`sneat-ops/data/ga-properties.json`](https://github.com/sneat-co/sneat-ops/blob/main/data/ga-properties.json),
  keyed by domain. **Until you replace it, GA is inert** — the tag is not loaded
  and nothing is recorded. Drop the `privacyHref` prop if your landing has no
  `/privacy` page. See [Analytics](#analytics-ga4) below.
- **Google Analytics (app)** — add `googleAnalytics: { measurementId: 'G-…' }`
  to `apps/<id>-app/src/environments/environment.ts` (use the **same** ID as the
  landing — the app reports to the same per-domain property, tagged
  `surface=app`). This activates the gtag GA4 backend that the standard Sneat
  providers already wire via `provideSneatAnalytics`. Requires the platform libs
  at a version that carries the field (`@sneat/core >= 0.22.0`); bump first if
  the app is pinned older.
- **Domain** — replace the `example.com` placeholders in `landings/` (see
  `docs/HOSTING.md`) and the app's title/`appId` (mostly handled by
  `customize.sh`).

## Develop

```sh
pnpm install
pnpm exec nx serve togethered-app          # dev server
pnpm exec nx build togethered-app          # production build -> dist/apps/togethered-app/browser
pnpm exec nx run-many -t lint test build
```

## Landing site (`landings/`)

A static **Astro** marketing site that owns the public apex domain. The Angular
app is mounted at the **root of the same origin**; an assets-only Cloudflare Worker
(no script; `landings/public/_redirects` + SPA fallback) serves the landing for
real files and the app shell for everything else. `pnpm build` produces the
combined distribution. The scaffold is apex-only by default with `example.com`
placeholders. See the routing model in [`docs/HOSTING.md`](docs/HOSTING.md).

```sh
cd landings && pnpm install && pnpm dev
```

**Deploy = the GitHub Action, not your laptop.** Trigger the **"Deploy landings +
app (Cloudflare)"** workflow (`gh workflow run "Deploy landings + app (Cloudflare)"
-R sneat-co/<id> --ref main`); it uses **org-level** Cloudflare credentials via the
shared `sneat-co/cicd` workflow, so no per-repo secrets or local `wrangler login`
are needed. Local `wrangler deploy` is only a fallback.

**Read [`docs/HOSTING.md`](docs/HOSTING.md) before deploying** — it covers the
Action, custom domains, the apex-only recommendation, how to add a `www → apex`
redirect (a zone Redirect Rule, *not* a worker), and the exact Cloudflare token
scopes each step needs. Reference implementations: `surpriseless` and `requoter`.

### Analytics (GA4)

The landing ships with `src/components/GoogleAnalytics.astro` — the ecosystem's
standard GA4 tag with **Consent Mode v2**, geo-gated so the EU/EEA + UK see a
consent banner (analytics denied until accepted) while everyone else is measured
immediately; Google Signals and ad personalization are off (measure-only, never
for ads). It is already imported into `BaseLayout.astro` and renders on every
page **once you set a real ID** — see
[Adjust these placeholders after scaffolding](#adjust-these-placeholders-after-scaffolding).
The landing and its Angular app share one Measurement ID (one per-domain
property), so the landing→app funnel stays intact and in-app hits are tagged
`surface=app`.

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

### Outbound

| ID | Source | Target | Channel | Trigger | Payload | Acquisition role | Status | Evidence |
|---|---|---|---|---|---|---|---|---|
| FC-togethered-eventius-01 | togethered | eventius | outing-locks-to-formal-event | Host promotes a locked outing to a formal event | Happening (`kind=event`) | internal | planned | [feature spec](https://github.com/sneat-co/backstage/blob/main/spec/features/eventius/mini-products/togethered/README.md) — explicitly out of MVP |
| FC-togethered-calendarius-01 | togethered | calendarius | spot-day-to-calendar | Someone posts an intent for a spot-day | Happening on the participant's calendar | acquires:sneat-app — spot regular | planned | [`togethered` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/togethered.md) lists it under "Aspirational (not built)" |
| FC-togethered-contactus-01 | togethered | contactus | co-presence-to-relationship-graph | Someone posts an intent that overlaps another's | `linkage` co-attendee edge + contactus person | retains:sneat-app — regular | planned | [`togethered` idea](https://github.com/sneat-co/backstage/blob/main/spec/ideas/togethered.md) lists the write-back under "Aspirational (not built)" |
