/**
 * Regenerate the Open Graph cards into public/og/*.jpg.
 *
 *   pnpm build && pnpm og:generate          # writes public/og/, commit it
 *   node scripts/make-og.mjs --dist         # writes dist/og/, what CI does
 *
 * Serves dist/ itself, so there is no separate server step to forget. Requires
 * Playwright's chromium (`npx playwright install chromium`).
 *
 * Design notes, since they are easy to undo by accident:
 *
 * - Each card is a real page (/og-card/<slug>/), so it uses the site's own
 *   fonts and design tokens and cannot drift from the brand. Hand-authoring an
 *   SVG would fall back to a system serif the moment a token changed.
 * - It is a designed card, not a screenshot of the site. Social previewers do
 *   not screenshot anything for you — they fetch og:image or show nothing — and
 *   at the ~360px a Slack card actually renders, a shrunken page is mush.
 * - JPEG, not PNG: these are photographs. ~70kB against ~840kB, identical.
 * - The slug list comes from the built routes, never a second list that could
 *   drift from src/data.
 *
 * This is deliberately NOT part of `pnpm build`: putting a browser download on
 * the critical path of deploying the site trades a rare human mistake for a
 * recurring infrastructure risk. `scripts/check-og.mjs` covers the human
 * mistake instead, and .github/workflows/og-cards.yml runs this automatically.
 */
import { chromium } from 'playwright';
import sharp from 'sharp';
import { createServer } from 'node:http';
import { createReadStream } from 'node:fs';
import { mkdir, readdir, stat } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../', import.meta.url));
const dist = `${root}dist/`;

// --dist writes straight into the build artefact instead of the repo. CI uses
// it so production cards are always freshly rendered, without committing
// anything; humans omit it and commit the result.
const intoDist = process.argv.includes('--dist');
const outDir = intoDist ? `${dist}og/` : `${root}public/og/`;

const distCards = `${dist}og-card/`;
const slugs = (await readdir(distCards, { withFileTypes: true }).catch(() => []))
  .filter((e) => e.isDirectory())
  .map((e) => e.name);

if (slugs.length === 0) {
  console.error('make-og: no /og-card/* routes in dist — run `pnpm build` first.');
  process.exit(1);
}

await mkdir(outDir, { recursive: true });

const TYPES = {
  '.html': 'text/html', '.css': 'text/css', '.js': 'text/javascript',
  '.webp': 'image/webp', '.jpg': 'image/jpeg', '.png': 'image/png',
  '.svg': 'image/svg+xml', '.woff2': 'font/woff2', '.woff': 'font/woff',
};

// A static server just big enough to render the cards. The pages use absolute
// /_astro/... paths and webfonts, so file:// would not do.
const server = createServer(async (req, res) => {
  let p = decodeURIComponent(req.url.split('?')[0]);
  let file = `${dist}${p.replace(/^\//, '')}`;
  const isDir = await stat(file).then((s) => s.isDirectory()).catch(() => false);
  if (isDir || p.endsWith('/')) file = `${file.replace(/\/$/, '')}/index.html`;
  const ext = file.slice(file.lastIndexOf('.'));
  const ok = await stat(file).then(() => true).catch(() => false);
  if (!ok) {
    res.writeHead(404).end('not found');
    return;
  }
  res.writeHead(200, { 'content-type': TYPES[ext] ?? 'application/octet-stream' });
  createReadStream(file).pipe(res);
});

await new Promise((r) => server.listen(0, '127.0.0.1', r));
const base = `http://127.0.0.1:${server.address().port}`;

const browser = await chromium.launch();
const page = await browser.newPage({ viewport: { width: 1200, height: 630 }, deviceScaleFactor: 1 });

let total = 0;
try {
  for (const slug of slugs) {
    const url = `${base}/og-card/${slug}/`;
    const res = await page.goto(url, { waitUntil: 'networkidle' });
    if (!res || !res.ok()) throw new Error(`${url} -> ${res ? res.status() : 'no response'}`);
    await page.waitForTimeout(250);

    const card = page.locator('#og-card');
    if ((await card.count()) !== 1) throw new Error(`${url} -> no #og-card element`);

    const png = await card.screenshot();
    const info = await sharp(png).jpeg({ quality: 82, mozjpeg: true }).toFile(`${outDir}${slug}.jpg`);
    total += info.size;
    console.log(`  ${slug}.jpg — ${Math.round(info.size / 1024)}kB`);
  }
} finally {
  await browser.close();
  server.close();
}

console.log(`\nmake-og: wrote ${slugs.length} cards to ${intoDist ? 'dist/og/' : 'public/og/'} — ${Math.round(total / 1024)}kB total`);
