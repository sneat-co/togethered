/**
 * Locale registry — the RU-readiness scaffold.
 *
 * ⚠️ NOT YET WIRED. Phase 1 of the sneat-sites → togethered migration ships the
 * site English-only at its existing unprefixed URLs (/how-it-works/, /spots/,
 * /activities/<slug>/ …) with static hosting — a zero-churn cutover. This file
 * is the foundation the Russian phase builds on; nothing imports it yet, so it
 * is deliberately inert.
 *
 * The Russian phase (see spec/features/togethered-migration-i18n/ and the repo
 * README) does all of this together, so indexed URLs move exactly once, at the
 * moment RU actually ships:
 *
 *   1. add `ru` to `langs` below
 *   2. add `en`/`ru` to RESERVED_LOCALES in a landings/worker.js edge router
 *      (folded in from sneat-ext-template) and switch wrangler `main` to it
 *   3. restructure src/pages into a `[locale]/` subtree (getStaticPaths per
 *      locale) with the English home kept at the bare root `/`
 *   4. lift the inline page/component prose into an i18n copy contract, en +ru
 *   5. translate
 *
 * Why labels, never flag emoji: flags mark countries, not languages (Russian is
 * spoken well beyond Russia; no English flag is neutral), Windows renders none
 * of them, and screen readers announce them unpredictably. The language's own
 * name reads cleanly everywhere.
 *
 * Font note: the site's brand faces are Fraunces + Figtree (self-hosted via
 * Fontsource). Confirm both ship Cyrillic subsets before RU goes live, or every
 * Russian page silently falls back to a system font — a failure only visible in
 * the language you may not read.
 */

export type LangCode = 'en' | 'ru';

export interface Lang {
  code: LangCode;
  /** The language's name in its own language. Never a flag, never a code. */
  label: string;
  /** 2-letter badge for narrow screens (Latin letters, on purpose). */
  short: string;
  /** BCP 47 tag, for lang=/hreflang= attributes. */
  tag: string;
  /** og:locale wants the underscored territory form. */
  ogLocale: string;
}

/** English is the default and owns the bare root. */
export const DEFAULT_LOCALE: LangCode = 'en';

/**
 * Phase 1: English only. The Russian phase adds
 *   { code: 'ru', label: 'Русский', short: 'RU', tag: 'ru', ogLocale: 'ru_RU' }
 * here (and completes steps 2–5 above).
 */
export const langs: Lang[] = [
  { code: 'en', label: 'English', short: 'EN', tag: 'en', ogLocale: 'en_GB' },
];

export const langByCode = (code: LangCode): Lang =>
  langs.find((l) => l.code === code) ?? langs[0];
