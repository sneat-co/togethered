// Edge router for the togethered.app landing.
//
// When Russian shipped, English moved from unprefixed URLs (/how-it-works/, …)
// to /en/* so the /{locale}/* subtree could separate the locales cleanly. This
// Worker keeps the old links alive: it 301s every legacy unprefixed public URL
// to its /en/ twin, and folds /en/ back to the canonical root /. Everything
// else — the real /en/* and /ru/* pages, and every static asset — is served
// straight from the build.
//
// There is no application shell to fall back to (the Angular app in this repo is
// dormant), so an asset miss just 404s via the assets `not_found_handling`.
//
// KEEP `LEGACY_SECTIONS` in sync with the top-level landing routes, and the
// locale set in sync with `langs` in src/i18n/languages.ts.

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

function redirect(url, pathname) {
  url.pathname = pathname;
  return Response.redirect(url.toString(), 301);
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    const p = url.pathname;
    // Match without a trailing slash; keep the bare root as-is.
    const bare = p.length > 1 ? p.replace(/\/+$/, '') : p;
    const seg = bare.split('/')[1] || '';

    // English home is the canonical root, so /en and /en/ 301 there.
    if (bare === '/en') return redirect(url, '/');

    // Legacy unprefixed section (and any sub-path) -> /en/<...>/, trailing slash
    // preserved to match the site's `trailingSlash: 'always'` convention.
    if (LEGACY_SECTIONS.includes(seg)) return redirect(url, `/en${bare}/`);

    const res = await env.ASSETS.fetch(request);

    // A dead link under /ru/* should land on the Russian 404, not the English
    // one Cloudflare serves by default. Keep the 404 status; only swap the body.
    if (res.status === 404 && bare.startsWith('/ru/')) {
      const ru404 = await env.ASSETS.fetch(new Request(new URL('/ru/404/', url.origin), request));
      return new Response(ru404.body, { status: 404, headers: ru404.headers });
    }

    return res;
  },
};
