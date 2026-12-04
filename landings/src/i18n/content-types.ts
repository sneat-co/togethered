/**
 * The translatable-string contracts for the data modules.
 *
 * The English data modules under src/data/ are the structural source of truth
 * (slugs, emoji, photo imports, category membership, handoff ids, tilts). They
 * are NOT edited for i18n. Instead each locale supplies a *strings overlay*
 * keyed by the stable identifier (slug / id / English activity label), and
 * src/i18n/data.ts merges structure + overlay into the rich objects the
 * components already consume.
 *
 * These records are strict (every key required), so `astro check` fails the
 * moment a locale is missing a translation — that is the parity guarantee.
 * English overlays exist too (a passthrough of the current copy), so the merge
 * is uniform and there is a single place to read each locale's words.
 */

export interface CategoryStrings {
  /** Selector label. */
  name: string;
  /** One-line emotional promise. */
  lead: string;
  /** Supporting copy under the hero. */
  copy: string;
  /** Concrete gatherings, shown as chips. */
  examples: string[];
  /** Illustrative overlay on the hero photo. */
  overlay: { count: string; activity: string; lift: string };
  /** Alt text for the category's three photos, most-hero-worthy first. */
  photoAlts: [string, string, string];
}

export interface ActivityStrings {
  name: string;
  tagline: string;
  intro: string;
  why: [string, string, string, string];
  seoTitle: string;
  seoDescription: string;
  /** Descriptive hub/sibling link text; optional even in locales that have it in English. */
  linkAnchor?: string;
  /** Short label for sentence-insertion tools. Optional; falls back to `name`. */
  messageLabel?: string;
}

export interface MomentStrings {
  /** The specific activity label, e.g. "Catan" → «Катан». */
  activity: string;
  caption: string;
  meta: string;
  photoAlt: string;
}

export interface EcosystemStrings {
  role: string;
  blurb: string;
  carries: string[];
}

/** Marketing strings that live in src/config.ts (the rest of SITE is structural). */
export interface SiteStrings {
  headline: string;
  tagline: string;
  cta: string;
  navCtaShort: string;
  description: string;
}

/** A nav/footer link label, plus the footer group titles + chrome. */
export interface NavStrings {
  /** Primary-nav labels, keyed by the link's locale-independent route. */
  primary: Record<string, string>;
  /** Footer group titles, keyed by a stable group id. */
  footerTitles: { product: string; ecosystem: string; about: string };
  /** Footer link labels, keyed by locale-independent route or absolute URL. */
  footerLinks: Record<string, string>;
  /** Footer wordmark blurb, shown after the tagline. */
  footerBlurb: string;
  /** Footer bottom-right line, e.g. "Part of the Sneat ecosystem". */
  ecosystemLine: string;
}

/**
 * The complete strings overlay one locale must supply for the data modules.
 * Keyed by stable identifier; every key required.
 */
export interface DataStrings {
  categories: Record<string, CategoryStrings>;
  activities: Record<string, ActivityStrings>;
  /** Keyed by the English activity label (unique across the moments list). */
  moments: Record<string, MomentStrings>;
  ecosystem: Record<string, EcosystemStrings>;
  momentKindLabels: Record<'photo' | 'video' | 'story' | 'scorecard' | 'route' | 'memory', string>;
  site: SiteStrings;
  nav: NavStrings;
  /** Alt text for the interior page-hero photos, keyed by page-photo id. */
  pagePhotoAlts: Record<string, string>;
}
