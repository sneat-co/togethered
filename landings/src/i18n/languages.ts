/**
 * Single source of truth for the locales this site supports.
 *
 * Consumed by LangSwitcher (the header control), BaseLayout (html lang,
 * og:locale, hreflang alternates) and every page that builds a cross-locale
 * URL. Add a locale here once and those surfaces follow.
 *
 * Adding a locale, end to end (e.g. `de`):
 *   1. add it to `LangCode` and to `langs` below. The `[locale]/*` pages then
 *      generate for it automatically (getStaticPaths uses `localeParams()`).
 *   2. write its data-strings overlay `src/i18n/<code>/data.ts` (a `DataStrings`
 *      against ./content-types.ts) and register it in the `OVERLAY` map in
 *      src/i18n/data.ts.
 *   3. add the locale's strings to every co-located `COPY: Record<LangCode, …>`
 *      block in the pages/components — `astro check` lists exactly which ones,
 *      because each Record<LangCode> becomes incomplete until you do.
 * No `worker.js` change is needed for a new *locale*: it has no locale
 * allow-list — non-legacy paths fall straight through to the static assets. Its
 * `LEGACY_SECTIONS` list only needs a new entry when you add a new top-level
 * *page/section* (so its old unprefixed URL 301s to `/en/…`), not a language.
 * The type-checker is what makes this safe — the copy layer is an explicit
 * contract rather than a loose record precisely so a half-added locale fails
 * the build instead of shipping English in disguise.
 *
 * Why labels and not flag emoji: flags mark countries, not languages (Russian
 * is spoken well beyond Russia; no English flag is neutral), Windows renders
 * none of them at all, and screen readers announce them unpredictably. The
 * language's own name reads cleanly everywhere.
 *
 * Font note: the brand faces are Fraunces (display) + Figtree (body),
 * self-hosted via Fontsource. Both ship Cyrillic subsets, so no per-script font
 * gating is needed. If you swap either face, check the subsets first — a face
 * without Cyrillic makes every Russian page fall back to system-ui, a failure
 * visible only in the language you may not read.
 */

export type LangCode = 'en' | 'ru';

export interface Lang {
  code: LangCode;
  /** The language's name in its own language. Never a flag, never a code. */
  label: string;
  /**
   * 2-letter badge for the switcher on narrow screens, where the native label
   * doesn't fit. Latin letters on purpose («РУ» would be unreadable to the very
   * non-Russian speaker most likely to be hunting for this control).
   */
  short: string;
  /** BCP 47 tag, for lang=/hreflang= attributes. */
  tag: string;
  /** og:locale wants the underscored territory form. */
  ogLocale: string;
}

/** English is the default and owns the bare root. */
export const DEFAULT_LOCALE: LangCode = 'en';

export const langs: Lang[] = [
  { code: 'en', label: 'English', short: 'EN', tag: 'en', ogLocale: 'en_GB' },
  { code: 'ru', label: 'Русский', short: 'RU', tag: 'ru', ogLocale: 'ru_RU' },
];

export const langByCode = (code: LangCode): Lang =>
  langs.find((l) => l.code === code) ?? langs[0];

/** Matches a leading locale segment, and only a whole segment. */
const LOCALE_PREFIX = new RegExp(
  `^/(${langs.map((l) => l.code).join('|')})(?=/|$)`,
);

/**
 * Detect the locale from a pathname: "/ru/privacy/" → "ru", "/" → "en".
 * Only an exact locale segment counts.
 */
export function localeFromPath(path: string): LangCode {
  return (path.match(LOCALE_PREFIX)?.[1] as LangCode) ?? DEFAULT_LOCALE;
}

/**
 * Strip the locale prefix to get the locale-independent route.
 * "/en/privacy/" → "/privacy/", "/ru/" → "/", "/" → "/".
 */
export function routeFromPath(path: string): string {
  return path.replace(LOCALE_PREFIX, '') || '/';
}

/**
 * Build the URL for a route in a given locale.
 *
 * The one asymmetry: the English *home* is the bare root `/`, not `/en/` — that
 * is the canonical front door and `/en/` 301s to it (see worker.js). Every
 * other page, English included, carries its locale prefix: `/en/privacy/`,
 * `/ru/privacy/`. That English prefix is load-bearing: the `/{locale}/*`
 * subtree is what separates landing space from the (dormant, root-mounted) app.
 */
export function localeHref(code: LangCode, route: string = '/'): string {
  const r = route.startsWith('/') ? route : `/${route}`;
  if (code === DEFAULT_LOCALE && r === '/') return '/';
  return `/${code}${r === '/' ? '/' : r}`;
}

/**
 * The Open Graph card URL for a page. English cards keep the flat
 * `/og/<slug>.jpg` path (so links shared before Russian existed still resolve);
 * other locales nest under `/og/<locale>/<slug>.jpg`. Rendered by the
 * /og-card/* routes and screenshotted by scripts/make-og.mjs.
 */
export const ogImageFor = (code: LangCode, slug: string = 'default'): string =>
  code === DEFAULT_LOCALE ? `/og/${slug}.jpg` : `/og/${code}/${slug}.jpg`;

/**
 * The `[locale]` values getStaticPaths should emit — every locale.
 *
 * A function, not a shared const array: Astro attaches per-route metadata to the
 * param objects returned by getStaticPaths, so two routes returning the *same*
 * object references corrupt each other's lookup (NoMatchingStaticPathFound).
 * Each route must get its own fresh objects.
 */
export const localeParams = () => langs.map((l) => ({ params: { locale: l.code } }));
