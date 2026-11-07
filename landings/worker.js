// Runs only for the paths in wrangler.jsonc `run_worker_first` (app routes and
// /sitemap.xml). Every other URL is a static asset, or a real 404 from
// not_found_handling: "404-page". Do not switch that back to
// single-page-application — it answers 200 with this shell for typos.
import { isAppShell, isPrivateApp } from './app-paths.mjs';

// Same set public/_headers applies to files. Worker responses do not inherit
// _headers, and Firebase popup/redirect sign-in needs the opener policy.
const SECURITY_HEADERS = {
  'X-Content-Type-Options': 'nosniff',
  'X-Frame-Options': 'DENY',
  'Referrer-Policy': 'strict-origin',
  'Permissions-Policy': 'geolocation=(), microphone=(), camera=(), interest-cohort=()',
  'Cross-Origin-Opener-Policy': 'same-origin-allow-popups',
};

export default {
  async fetch(request, env) {
    const url = new URL(request.url);

    if (url.pathname === '/sitemap.xml') {
      return Response.redirect(new URL('/sitemap-index.xml', url.origin), 301);
    }

    if (!isAppShell(url.pathname)) {
      return env.ASSETS.fetch(request);
    }

    // /index.html 307s to `/` (the marketing home) under html_handling, so the
    // shell lives at /app-shell, which serves app-shell.html with no redirect.
    const shell = await env.ASSETS.fetch(new Request(new URL('/app-shell', url.origin), { method: 'GET' }));
    if (!shell.ok || !shell.headers.get('content-type')?.includes('text/html')) return shell;

    const headers = new Headers(shell.headers);
    headers.delete('content-length');
    // /app-shell itself is noindex. Public night responses must not inherit that.
    headers.delete('x-robots-tag');
    for (const [name, value] of Object.entries(SECURITY_HEADERS)) {
      if (!headers.has(name)) headers.set(name, value);
    }

    if (!isPrivateApp(url.pathname)) {
      return new Response(shell.body, { status: 200, headers });
    }

    headers.set('X-Robots-Tag', 'noindex');
    headers.set('Cache-Control', 'no-store');
    const html = await shell.text();
    const body = /<meta\s+[^>]*name=["']robots["']/i.test(html)
      ? html
      : html.replace(/<head[^>]*>/i, (open) => `${open}<meta name="robots" content="noindex">`);
    return new Response(body, { status: 200, headers });
  },
};
