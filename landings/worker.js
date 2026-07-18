// Edge router for the togethered.app landing.
//
// When Russian shipped, English moved from unprefixed URLs (/how-it-works/, …)
// to /en/* so the /{locale}/* subtree could separate the locales cleanly. This
// Worker keeps the old links alive: it 301s every legacy unprefixed public URL
// to its /en/ twin, and folds /en/ back to the canonical root /. A dead link
// under /ru/* lands on the Russian 404, not the English one. Everything else —
// the real /en/* and /ru/* pages, and every static asset — is served straight
// from the build. The mechanics live in @sneat/astro/scripts/worker.mjs; this
// file only declares togethered's legacy sections and locale set.
//
// KEEP `LEGACY_SECTIONS` in sync with the top-level landing routes, and the
// locale set in sync with `langs` in src/i18n/languages.ts.
import { redirectLegacy, localizedNotFound } from '@sneat/astro/scripts/worker.mjs';

// Unprefixed public sections that now live under /en/. A leading path segment
// equal to one of these (e.g. /activities or /activities/kitesurfing) is legacy.
const LEGACY_SECTIONS = [
  'how-it-works',
  'spots',
  'chat-bots',
  'moments',
  'about',
  'faq',
  'privacy',
  'terms',
  'activities',
];

export default {
  async fetch(request, env) {
    const url = new URL(request.url);

    const legacy = redirectLegacy(url, { sections: LEGACY_SECTIONS, defaultLocale: 'en' });
    if (legacy) return legacy;

    const res = await env.ASSETS.fetch(request);
    return localizedNotFound(res, request, env, url, { locales: ['ru'] });
  },
};
