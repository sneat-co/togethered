/**
 * Canonical site constants.
 *
 * The headline and tagline are canonical marketing assets defined by the
 * ToGethered spec (backstage: spec/ideas/togethered.md). Do not paraphrase them
 * here — if they change, they change in the spec first.
 */
export const SITE = {
  name: 'ToGethered',
  domain: 'togethered.app',
  url: 'https://togethered.app',

  /** Canonical headline. */
  headline: 'Making it effortless to get together.',
  /** Canonical tagline. */
  tagline: 'Less coordination. More together.',
  /** Canonical primary call to action. */
  cta: 'Get ToGethered',
  /** Compact header call to action for narrow phone viewports. */
  navCtaShort: 'Open',

  description:
    'Recurring meetups and pickup games on Telegram — pickup sports, outdoor sessions, hobby communities and casual get-togethers.',

  botUrl: 'https://t.me/ToGetheredBot',

  /**
   * Other spellings people search for the brand under (Search Console):
   * the lower-case name, the spoken form, common misspellings and the
   * Russian transliterations. Emitted as schema.org alternateName.
   */
  alternateNames: ['Togethered', 'Together Ed', 'Gethered', 'Togader', 'Тугедер', 'Тогезер'],
  /** The brand mark (two overlapping circles), served from public/. */
  logoPath: '/favicon.svg',
  companyUrl: 'https://sneat.co',

  /**
   * GA4 measurement id. Property 544328311 under the Sneat account
   * (134258358) — provisioned in the 2026-07-06 GA4 rollout, before this site
   * existed, which is why it sat unwired. Canonical map:
   * sneat-ops/data/ga-properties.json.
   *
   * Set to null to switch analytics off entirely: the component then renders
   * nothing at all, rather than loading a tag that does nothing.
   */
  gaId: 'G-4MFDMSE5NR' as string | null,
} as const;
