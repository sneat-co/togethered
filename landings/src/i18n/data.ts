/**
 * Localized views of the (English, structural) data modules.
 *
 * `getX(locale)` returns the same rich objects the components already consume —
 * `Category[]`, `Activity[]`, `Moment[]`, … — with every translatable string
 * swapped for the requested locale's. English is derived from the source
 * modules as-is; other locales come from a strict strings overlay (see
 * ./content-types.ts and ./ru/data.ts), so a missing translation is a type
 * error, not a silent English fallback.
 *
 * Structure (slugs, emoji, photo imports, hrefs, tilts) is never duplicated —
 * only the words are per-locale.
 */
import {
  categories as enCategories,
  activities as enActivities,
  type Category,
  type Activity,
} from '../data/activities';
import {
  moments as enMoments,
  momentKindLabel as enMomentKindLabel,
  type Moment,
  type MomentKind,
} from '../data/moments';
import { ecosystem as enEcosystem, type EcosystemProduct } from '../data/ecosystem';
import { pagePhotos as enPagePhotos, type PagePhoto } from '../data/page-photos';
import { primaryNav as enPrimaryNav, footerGroups as enFooterGroups, type NavLink } from '../data/site';
import { SITE } from '../config';
import { localeHref, type LangCode } from './languages';
import type { DataStrings, SiteStrings } from './content-types';
import { ruData } from './ru/data';

/** Per-locale strings overlays. English is derived from the source modules. */
const OVERLAY: Record<Exclude<LangCode, 'en'>, DataStrings> = { ru: ruData };

// ---- Categories ------------------------------------------------------------

export function getCategories(locale: LangCode): Category[] {
  if (locale === 'en') return enCategories;
  const o = OVERLAY[locale].categories;
  const eco = getEcosystem(locale);
  return enCategories.map((c) => {
    const s = o[c.slug];
    return {
      ...c,
      name: s.name,
      lead: s.lead,
      copy: s.copy,
      examples: s.examples,
      overlay: s.overlay,
      // Handoffs reference the (English) ecosystem objects — relocalize them.
      handoffs: c.handoffs.map((h) => eco[h.id] ?? h),
      photos: c.photos.map((p, i) => ({ ...p, alt: s.photoAlts[i] })),
    };
  });
}

export const getCategory = (locale: LangCode, slug: string): Category | undefined =>
  getCategories(locale).find((c) => c.slug === slug);

// ---- Activities ------------------------------------------------------------

export function getActivities(locale: LangCode): Activity[] {
  if (locale === 'en') return enActivities;
  const o = OVERLAY[locale].activities;
  return enActivities.map((a) => {
    const s = o[a.slug];
    return {
      ...a,
      name: s.name,
      tagline: s.tagline,
      intro: s.intro,
      why: s.why,
      seoTitle: s.seoTitle,
      seoDescription: s.seoDescription,
      linkAnchor: s.linkAnchor,
      messageLabel: s.messageLabel ?? a.messageLabel,
    };
  });
}

export const getActivity = (locale: LangCode, slug: string): Activity | undefined =>
  getActivities(locale).find((a) => a.slug === slug);

export const activitiesIn = (locale: LangCode, categorySlug: string): Activity[] =>
  getActivities(locale).filter((a) => a.category === categorySlug);

// ---- Moments ---------------------------------------------------------------

export function getMoments(locale: LangCode): Moment[] {
  if (locale === 'en') return enMoments;
  const o = OVERLAY[locale].moments;
  return enMoments.map((m) => {
    const s = o[m.activity];
    return { ...m, activity: s.activity, caption: s.caption, meta: s.meta, photo: { ...m.photo, alt: s.photoAlt } };
  });
}

export const momentsIn = (locale: LangCode, categorySlug: string): Moment[] =>
  getMoments(locale).filter((m) => m.category === categorySlug);

export function momentKindLabel(locale: LangCode): Record<MomentKind, string> {
  if (locale === 'en') return enMomentKindLabel;
  return OVERLAY[locale].momentKindLabels;
}

// ---- Ecosystem -------------------------------------------------------------

export function getEcosystem(locale: LangCode): Record<string, EcosystemProduct> {
  if (locale === 'en') return enEcosystem;
  const o = OVERLAY[locale].ecosystem;
  const out: Record<string, EcosystemProduct> = {};
  for (const [id, p] of Object.entries(enEcosystem)) {
    out[id] = { ...p, role: o[id].role, blurb: o[id].blurb, carries: o[id].carries };
  }
  return out;
}

// ---- Page-hero photos ------------------------------------------------------

export function getPagePhotos(locale: LangCode): Record<string, PagePhoto> {
  if (locale === 'en') return enPagePhotos;
  const o = OVERLAY[locale].pagePhotoAlts;
  const out: Record<string, PagePhoto> = {};
  for (const [id, p] of Object.entries(enPagePhotos)) {
    out[id] = { ...p, alt: o[id] ?? p.alt };
  }
  return out;
}

// ---- Site marketing strings (config.ts) ------------------------------------

export interface LocalizedSite {
  name: string;
  domain: string;
  url: string;
  headline: string;
  tagline: string;
  cta: string;
  navCtaShort: string;
  description: string;
  botUrl: string;
  companyUrl: string;
  gaId: string | null;
}

export function getSite(locale: LangCode): LocalizedSite {
  const s: SiteStrings =
    locale === 'en'
      ? {
          headline: SITE.headline,
          tagline: SITE.tagline,
          cta: SITE.cta,
          navCtaShort: SITE.navCtaShort,
          description: SITE.description,
        }
      : OVERLAY[locale].site;
  return {
    name: SITE.name,
    domain: SITE.domain,
    url: SITE.url,
    botUrl: SITE.botUrl,
    companyUrl: SITE.companyUrl,
    gaId: SITE.gaId,
    headline: s.headline,
    tagline: s.tagline,
    cta: s.cta,
    navCtaShort: s.navCtaShort,
    description: s.description,
  };
}

// ---- Nav + footer (labels translated, hrefs localized) ---------------------

export function getPrimaryNav(locale: LangCode): NavLink[] {
  const o = locale === 'en' ? null : OVERLAY[locale].nav;
  return enPrimaryNav.map((link) => ({
    label: o ? o.primary[link.href] ?? link.label : link.label,
    href: link.external ? link.href : localeHref(locale, link.href),
    external: link.external,
  }));
}

export interface FooterGroupLocalized {
  title: string;
  links: NavLink[];
}

export function getFooterGroups(locale: LangCode): FooterGroupLocalized[] {
  const o = locale === 'en' ? null : OVERLAY[locale].nav;
  const titleFor = (i: number, fallback: string) =>
    o ? [o.footerTitles.product, o.footerTitles.ecosystem, o.footerTitles.about][i] ?? fallback : fallback;
  return enFooterGroups.map((group, i) => ({
    title: titleFor(i, group.title),
    links: group.links.map((link) => ({
      label: o ? o.footerLinks[link.href] ?? link.label : link.label,
      href: link.external ? link.href : localeHref(locale, link.href),
      external: link.external,
    })),
  }));
}

export interface FooterChrome {
  blurb: string;
  ecosystemLine: string;
}

export function getFooterChrome(locale: LangCode): FooterChrome {
  if (locale === 'en') {
    return {
      blurb: 'Made for the gatherings that happen again and again.',
      ecosystemLine: 'Part of the Sneat ecosystem',
    };
  }
  const o = OVERLAY[locale].nav;
  return { blurb: o.footerBlurb, ecosystemLine: o.ecosystemLine };
}
