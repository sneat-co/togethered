import { defineConfig } from 'astro/config';
import sitemap from '@astrojs/sitemap';

// hreflang for the sitemap. Kept dependency-free (this config can't cleanly
// import the TS i18n helpers), so the tiny locale maths is inlined here — keep
// it in step with src/i18n/languages.ts. English is the default and its home is
// the bare root `/`, not `/en/` (which 301s to `/`), so every alternate cluster
// points at `/` for the English home rather than `/en/`.
const SITE_URL = 'https://togethered.app';
const routeOf = (path) => path.replace(/^\/(en|ru)(?=\/|$)/, '') || '/';
const hrefOf = (loc, route) => {
  const r = route.startsWith('/') ? route : `/${route}`;
  if (loc === 'en' && r === '/') return '/';
  return `/${loc}${r === '/' ? '/' : r}`;
};
const abs = (p) => new URL(p, SITE_URL).href;

export default defineConfig({
  site: SITE_URL,
  trailingSlash: 'always',
  build: { format: 'directory' },
  integrations: [
    sitemap({
      // /og-card/ is the render source for the Open Graph images, not a page.
      // `/en/` is a duplicate of the canonical `/` and 301s there, and the
      // Russian /ru/404/ is a noindex utility page — none belong in the sitemap.
      // (Astro auto-excludes the root 404 but not a nested one.)
      filter: (page) =>
        !page.includes('/og-card') && !/\/en\/$/.test(page) && !/\/404\/$/.test(page),
      // Every entry carries the whole hreflang cluster (en, ru, x-default),
      // with the English home as `/`.
      serialize(item) {
        const route = routeOf(new URL(item.url).pathname);
        item.links = [
          { lang: 'en', url: abs(hrefOf('en', route)) },
          { lang: 'ru', url: abs(hrefOf('ru', route)) },
          { lang: 'x-default', url: abs(hrefOf('en', route)) },
        ];
        return item;
      },
    }),
  ],
});
