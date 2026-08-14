// The togethered.app origin serves two deliberately separate surfaces:
// marketing/static content (Astro) and a root-mounted Angular application.
// Static assets win first; only a GET/HEAD asset miss outside the reserved
// marketing namespace receives index.app.html, so a deep public-night link
// survives a cold browser load without turning typoed marketing URLs into app.
import { redirectLegacy, localizedNotFound } from '@sneat/astro/scripts/worker.mjs';

const LEGACY_SECTIONS = [
  'how-it-works', 'spots', 'chat-bots', 'moments', 'about', 'faq', 'privacy',
  'terms', 'activities',
];
const APP_SHELL_HEADERS = {
  // Firebase redirect/popup continuations need to retain the opener channel.
  'Cross-Origin-Opener-Policy': 'same-origin-allow-popups',
  'Referrer-Policy': 'strict-origin',
};

export function isReservedMarketingPath(pathname) {
  const path = pathname.length > 1 ? pathname.replace(/\/+$/, '') : pathname;
  if (path === '/') return true;
  if (path === '/en' || path.startsWith('/en/')) return true;
  if (path === '/ru' || path.startsWith('/ru/')) return true;
  if (path === '/og-card' || path.startsWith('/og-card/')) return true;
  if (path === '/og' || path.startsWith('/og/')) return true;
  if (path === '/_astro' || path.startsWith('/_astro/')) return true;
  if (path === '/.well-known' || path.startsWith('/.well-known/')) return true;
  if (path === '/robots.txt' || path === '/manifest.webmanifest') return true;
  if (path === '/favicon.ico' || path === '/favicon.svg') return true;
  return /^\/sitemap[-\w]*\.xml$/.test(path);
}

async function appShell(request, env, url) {
  let shell = await env.ASSETS.fetch(new Request(new URL('/index.app.html', url.origin), request));
  if (shell.status >= 301 && shell.status <= 308) {
    const location = shell.headers.get('location');
    if (location) shell = await env.ASSETS.fetch(new Request(new URL(location, url.origin), request));
  }
  // Do not manufacture an HTML 200 when the assembled app shell is absent or
  // unavailable. That masks a broken deploy as a blank app; preserve the asset
  // error response exactly so Cloudflare observability records the real fault.
  if (!shell.ok) return shell;
  const headers = new Headers(shell.headers);
  for (const [name, value] of Object.entries(APP_SHELL_HEADERS)) headers.set(name, value);
  return new Response(request.method === 'HEAD' ? null : shell.body, { status: 200, headers });
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    const legacy = redirectLegacy(url, { sections: LEGACY_SECTIONS, defaultLocale: 'en' });
    if (legacy) return legacy;

    const asset = await env.ASSETS.fetch(request);
    if (asset.status !== 404) return asset;
    if (request.method !== 'GET' && request.method !== 'HEAD') return asset;
    if (isReservedMarketingPath(url.pathname)) {
      return localizedNotFound(asset, request, env, url, { locales: ['ru'] });
    }
    return appShell(request, env, url);
  },
};
