/**
 * Cross-cutting UI chrome strings — the bits of text that are not page copy but
 * appear in shared components (skip link, language switcher, nav aria, the
 * .sketch label, the default CTA band). Page- and section-specific prose lives
 * in its own copy file next to this one.
 */
import type { LangCode } from '../languages';

export interface UiCopy {
  /** The visually-hidden skip-to-content link. */
  skipToContent: string;
  /** aria-label on the language switcher. */
  langLabel: string;
  /** aria-label on the primary nav. */
  navPrimaryAria: string;
  /** Default .sketch tag — "Illustration · not a screenshot". */
  sketchLabel: string;
  /** Default CTA band heading + copy (overridable per page via props). */
  ctaBandHeading: string;
  ctaBandCopy: string;
}

export const uiCopy: Record<LangCode, UiCopy> = {
  en: {
    skipToContent: 'Skip to content',
    langLabel: 'Language',
    navPrimaryAria: 'Primary',
    sketchLabel: 'Illustration · not a screenshot',
    ctaBandHeading: 'Spending time together matters.',
    ctaBandCopy:
      'Everything else here is just plumbing. Pick a spot, say when you are going, and let the people who would have come anyway find you.',
  },
  ru: {
    skipToContent: 'Перейти к содержимому',
    langLabel: 'Язык',
    navPrimaryAria: 'Основное меню',
    sketchLabel: 'Иллюстрация · не скриншот',
    ctaBandHeading: 'Время вместе — это важно.',
    ctaBandCopy:
      'Всё остальное здесь — просто механика. Выбери место, скажи, когда придёшь, и пусть тебя найдут те, кто и так собирался.',
  },
};
