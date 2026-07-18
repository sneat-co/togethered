/**
 * Single source of truth for the locales this site supports.
 *
 * Thin wrapper over @sneat/astro's createI18n: the locale plumbing (localeHref,
 * routeFromPath, hreflang, og paths, getStaticPaths params) is shared across the
 * Sneat landings and lives in the package; this module only declares THIS site's
 * locales and re-exports the bound helpers, so every page reads exactly as
 * before.
 *
 * Adding a locale, end to end (e.g. `de`):
 *   1. add it to `LangCode` and to the `langs` passed to createI18n below. The
 *      `[locale]/*` pages then generate for it automatically (getStaticPaths
 *      uses `localeParams()`).
 *   2. write its data-strings overlay `src/i18n/<code>/data.ts` (a `DataStrings`
 *      against ./content-types.ts) and register it in the `OVERLAY` map in
 *      src/i18n/data.ts.
 *   3. add the locale's strings to every co-located `COPY: Record<LangCode, …>`
 *      block in the pages/components — `astro check` lists exactly which ones.
 * No `worker.js` change is needed for a new *locale*: non-legacy paths fall
 * straight through to the static assets. Its `LEGACY_SECTIONS` list only needs a
 * new entry when you add a new top-level *page/section*, not a language.
 *
 * Why labels and not flag emoji: flags mark countries, not languages, Windows
 * renders none of them, and screen readers announce them unpredictably. The
 * language's own name reads cleanly everywhere. (Full rationale in @sneat/astro.)
 *
 * Font note: the brand faces are Fraunces (display) + Figtree (body),
 * self-hosted via Fontsource. Both ship Cyrillic subsets, so no per-script font
 * gating is needed. If you swap either face, check the subsets first — a face
 * without Cyrillic makes every Russian page fall back to system-ui, a failure
 * visible only in the language you may not read.
 */
import { createI18n, type Lang as SharedLang } from '@sneat/astro/i18n';

export type LangCode = 'en' | 'ru';
export type Lang = SharedLang;

/** English is the default and owns the bare root. */
export const DEFAULT_LOCALE: LangCode = 'en';

export const i18n = createI18n({
  defaultLocale: DEFAULT_LOCALE,
  langs: [
    { code: 'en', label: 'English', short: 'EN', tag: 'en', ogLocale: 'en_GB' },
    { code: 'ru', label: 'Русский', short: 'RU', tag: 'ru', ogLocale: 'ru_RU' },
  ],
});

export const langs = i18n.langs;
// These accept a plain `string` code (not just LangCode): they are also called
// while mapping over `langs`, whose element codes are typed `string` by the
// shared package. Passing a LangCode still type-checks (it is a subset).
export const langByCode = (code: string): Lang => i18n.langByCode(code);
export const localeFromPath = (path: string): LangCode => i18n.localeFromPath(path) as LangCode;
export const routeFromPath = (path: string): string => i18n.routeFromPath(path);
export const localeHref = (code: string, route: string = '/'): string => i18n.localeHref(code, route);
export const ogImageFor = (code: string, slug: string = 'default'): string => i18n.ogImageFor(code, slug);
export const localeParams = (): { params: { locale: LangCode } }[] =>
  i18n.localeParams() as { params: { locale: LangCode } }[];
