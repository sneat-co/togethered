import { defineConfig } from 'astro/config';
import sitemap from '@astrojs/sitemap';
import { createSitemapConfig } from '@sneat/astro/scripts/sitemap.mjs';

// English is the default and its home is the bare root `/` (which `/en/` 301s
// to); every sitemap entry carries the whole hreflang cluster (en, ru,
// x-default). The shared factory derives all of that from the locale set and
// excludes the non-pages (/og-card, the redirecting /en/, and the noindex
// nested /ru/404/) — keep the locale set here in step with src/i18n/languages.ts.
const SITE_URL = 'https://togethered.app';

export default defineConfig({
  site: SITE_URL,
  trailingSlash: 'always',
  build: { format: 'directory' },
  integrations: [
    sitemap(
      createSitemapConfig({
        site: SITE_URL,
        locales: ['en', 'ru'],
        defaultLocale: 'en',
      }),
    ),
  ],
});
