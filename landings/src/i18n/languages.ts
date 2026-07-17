/**
 * Single source of truth for the locales this site supports.
 *
 * Consumed by LangSwitcher (the header control), BaseLayout (html lang,
 * og:locale, hreflang alternates) and every page that builds a cross-locale
 * URL. Add a locale here once and those surfaces follow.
 *
 * ⚠️ Adding a locale here is NOT enough to make it reachable. `worker.js` keeps
 * its own RESERVED_LOCALES list, and any locale missing from it falls through
 * the edge router — so a brand-new `/xx/` would 404 as an asset miss rather
 * than serve. The two lists must be kept in sync by hand: worker.js is
 * deliberately dependency-free and cannot import this file.
 *
 * Adding a locale, end to end:
 *   1. add it to `langs` below
 *   2. add it to RESERVED_LOCALES in worker.js
 *   3. write its strings in src/i18n/content/<code>.ts against the contracts
 *   4. register it in src/i18n/content/index.ts and src/i18n/copy/index.ts
 * The type-checker will tell you exactly which strings you still owe — that is
 * the main reason the copy layer is an explicit contract rather than a loose
 * record.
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
 * The `[locale]` values getStaticPaths should emit — every locale.
 *
 * A function, not a shared const array: Astro attaches per-route metadata to the
 * param objects returned by getStaticPaths, so two routes returning the *same*
 * object references corrupt each other's lookup (NoMatchingStaticPathFound).
 * Each route must get its own fresh objects.
 */
export const localeParams = () => langs.map((l) => ({ params: { locale: l.code } }));
