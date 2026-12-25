---
format: https://specscore.org/feature-specification
status: Stable
---

# Feature: ToGethered site migration + i18n

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/togethered-migration-i18n?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/togethered-migration-i18n?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/togethered-migration-i18n?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-co/togethered/spec/features/togethered-migration-i18n?op=request-change) |
**Status:** Stable
**Source Ideas:** —

## Summary

Migrate the togethered.app marketing site from `sneat-co/sneat-sites`
(`websites/togethered.app/`) into this repo's `landings/`, and add
internationalisation for two languages — English (default) and Russian.

The work is deliberately split into two phases so a live, indexed site is never
put at risk and its URLs move at most once:

- **Phase 1 (done): English migration.** The site is imported into `landings/`
  intact and served English-only at its existing unprefixed URLs with the same
  static Cloudflare hosting. A zero-churn cutover.
- **Phase 2 (done, shipped 2026-07-17): Russian.** The `/en/*` + `/ru/*` URL
  scheme is live via an edge-router `worker.js`, inline prose lives in an
  `en`/`ru` copy contract, and every page is translated at full parity — all in
  one phase, so URLs moved once. English data modules stay untouched; Russian is
  a type-enforced additive overlay (`src/i18n/ru/data.ts`), so `astro check`
  fails on any missing translation. Founder approved as-is; copy may be refined
  in place later.

## Problem

ToGethered's marketing site lived as a sub-folder of the monorepo
`sneat-co/sneat-sites`. To become a first-class Sneat extension product it needs
its own repo (`sneat-co/togethered`), scaffolded from `sneat-ext-template`, and
it needs to reach Russian-speaking users, who are a core audience.

The site is live and indexed on `togethered.app` (+ `www`), so the migration
cannot afford an outage or an avoidable loss of SEO equity. The site is also
large and prose-rich (10 pages plus ~19 generated activity SEO pages, ~6–9k
words), so a full Russian translation is a substantial, reviewable effort rather
than a scaffold — which is why it is sequenced last.

## Behavior

### Repo shape

The repo is scaffolded from `sneat-ext-template` via `customize.sh togethered`.
The Angular app (`apps/togethered-app`) and the `libs/extensions/togethered/*`
triad exist but are **dormant** — not built or served. Only `landings/` is built
and deployed today. Deploy is landing-only: a push touching `landings/**` runs
`.github/workflows/deploy-landings.yml` (the shared `sneat-co/cicd` cf-deploy
reusable workflow) and ships the static Astro build to the `togethered-app`
Cloudflare worker, which owns the `togethered.app` + `www.togethered.app` custom
domains.

The site keeps its own bespoke, photography-led design (Fraunces + Figtree; warm
paper / pine / gold tokens; 17 components; a per-activity OG-card pipeline). The
template's generic landing skeleton is discarded, not adopted.

### Phase 1 — English migration (done)

The site serves English at its established unprefixed URLs (`/`,
`/how-it-works/`, `/spots/`, `/activities/<slug>/`, …). Russian is scaffolded but
inert: `landings/src/i18n/languages.ts` defines the locale registry with English
only in `langs`, and nothing imports it yet.

### Phase 2 — Russian (done, shipped 2026-07-17)

Done together so indexed URLs moved exactly once:

1. Add `ru` to `langs` in `src/i18n/languages.ts`.
2. Fold an edge-router `worker.js` in from `sneat-ext-template/landings/`
   (`RESERVED_LOCALES = ['en','ru']`); switch `wrangler.jsonc` to
   `main: worker.js` with `run_worker_first`. The worker 301s every legacy
   unprefixed URL to its `/en/` twin and `/en/` → `/`.
3. Restructure `src/pages` into a `[locale]/` subtree (`getStaticPaths` per
   locale, including the `[slug]` activity pages), keeping the English home at
   the bare root `/`.
4. Lift the inline page + component prose into an `en`/`ru` copy contract (a
   TypeScript interface, so `astro check` fails on any missing Russian string),
   and locale-key the data modules (`activities`, `moments`, `ecosystem`,
   `site`, `config`). Add `LangSwitcher.astro` and en/ru `hreflang` + `og:locale`
   to `BaseLayout`.
5. Translate every page at full parity. Founder reviews before it ships.

OG cards may stay English-rendered and be reused across locales initially;
per-locale card text is a later follow-up.

## Acceptance Criteria

**AC-001 — English migration is zero-churn.**
Given the live English site on `togethered.app`,
When Phase 1 deploys from this repo,
Then every previously indexed URL still answers `200` at the same path with the
same English content, and `www.togethered.app` still serves.

**AC-002 — Landing-only deploy.**
Given the Angular app and libs triad are dormant,
When `.github/workflows/deploy-landings.yml` runs,
Then it builds and ships only `landings/` (no Nx/app build, no root install) to
the `togethered-app` worker.

**AC-003 — Build integrity gate.**
Given a landing build,
When `pnpm build` runs,
Then `astro check` is clean and `check-og` passes (every page's `og:image`
target exists), or the build fails.

**AC-004 — Russian is scaffolded, not falsely advertised.**
Given Phase 1 ships English-only,
When a user or crawler inspects the site,
Then no `/ru/*` URL, `ru` `hreflang`, or language-switcher entry is exposed until
Phase 2 ships real Russian content.

**AC-005 — URLs move at most once (Phase 2).**
Given the `/en/*` + `/ru/*` scheme is introduced in Phase 2,
When a legacy unprefixed URL is requested,
Then it `301`s to its `/en/` twin, and the English home stays at `/`.

**AC-006 — Full Russian parity is type-enforced (Phase 2).**
Given the `en`/`ru` copy contract,
When any Russian string is missing,
Then `astro check` fails, so a half-translated page cannot ship.

## Open Questions

- **URL scheme.** Resolved: shipped the founder-chosen `/en/* + /ru/*` scheme;
  legacy unprefixed English URLs 301 to their `/en/` twin via `worker.js`.
- **Per-locale OG cards.** Shipped English-rendered cards reused across both
  locales. Rendering Russian cards is a possible later refinement.
- **Russian copy review.** Approved as-is at ship time; a native-speaker pass
  can refine wording in place (the `ru` overlay + co-located page COPY blocks).

---
*This document follows the https://specscore.org/feature-specification*
