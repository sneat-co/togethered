/**
 * Guard: every page's Open Graph card must actually exist.
 *
 * Runs as part of `pnpm build`, so it also runs in CI — deliberately with no
 * Playwright and no browser. It only reads the filesystem, so it costs
 * milliseconds and cannot flake.
 *
 * It checks the build artefact, not the repo, so the same invariant holds in
 * both modes: locally the cards come from the commit, in CI they are freshly
 * regenerated. Either way, what ships must be complete.
 *
 * It catches the realistic mistake: someone adds an activity or a locale, gets
 * new /og-card/** render routes and pages pointing at /og/**.jpg, and forgets
 * to run `pnpm og:generate`. Without this, that ships a page whose social card
 * 404s — invisible until someone shares the link.
 *
 * The assembled Angular shell is not one of those pages. `assemble-app.mjs`
 * writes it to dist/index.html and, because Cloudflare html_handling 307s
 * /index.html to the marketing home, also to dist/app-shell.html. worker.js
 * fetches /app-shell. Neither copy is a marketing page, and neither has a card.
 *
 * Cards nest by locale: English at /og/<slug>.jpg, others at
 * /og/<locale>/<slug>.jpg, mirroring the /og-card/** render routes. Discovery
 * is recursive so both levels are covered.
 *
 * Two directions, because both are real:
 *   missing — a route or a page references a card that is not there  (fatal)
 *   orphan  — a card exists for no route, e.g. a removed activity    (warning)
 */
import { readdir, readFile, access } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';

const dist = fileURLToPath(new URL('../dist/', import.meta.url));

const exists = async (p) => access(p).then(() => true).catch(() => false);

/** Recurse a tree, returning leaf paths relative to `base` that match `keep`. */
async function walkRel(base, keep, dir = base, prefix = '') {
  const out = [];
  for (const e of await readdir(dir, { withFileTypes: true }).catch(() => [])) {
    const rel = prefix ? `${prefix}/${e.name}` : e.name;
    if (e.isDirectory()) out.push(...(await walkRel(base, keep, `${dir}${e.name}/`, rel)));
    else if (keep(rel)) out.push(rel);
  }
  return out;
}

/** Every og-card render route (a dir with an index.html), relative to og-card/. */
async function collectRoutes(dir, prefix = '') {
  const out = [];
  for (const e of await readdir(dir, { withFileTypes: true }).catch(() => [])) {
    if (!e.isDirectory()) continue;
    const rel = prefix ? `${prefix}/${e.name}` : e.name;
    if (await exists(`${dir}${e.name}/index.html`)) out.push(rel);
    else out.push(...(await collectRoutes(`${dir}${e.name}/`, rel)));
  }
  return out;
}

const routes = await collectRoutes(`${dist}og-card/`);

if (routes.length === 0) {
  console.error('check-og: no /og-card/* routes in dist — did the build run?');
  process.exit(1);
}

/** Every card actually in the build, relative to og/ and without .jpg. */
const cards = (await walkRel(`${dist}og/`, (r) => r.endsWith('.jpg'))).map((r) =>
  r.replace(/\.jpg$/, ''),
);

const missing = routes.filter((r) => !cards.includes(r));
const orphans = cards.filter((c) => !routes.includes(c));

/** Every og:image an actual built page asks for. */
const pages = [];
// Shell copies are app documents, not marketing pages. See the file header.
const appShells = new Set([`${dist}index.html`, `${dist}app-shell.html`]);
const walk = async (dir) => {
  for (const e of await readdir(dir, { withFileTypes: true })) {
    const p = `${dir}${e.name}`;
    if (e.isDirectory()) await walk(`${p}/`);
    else if (e.name.endsWith('.html') && !p.includes('/og-card/') && !appShells.has(p)) pages.push(p);
  }
};
await walk(dist);

const broken = [];
for (const page of pages) {
  const html = await readFile(page, 'utf8');
  const m = html.match(/property="og:image" content="([^"]+)"/);
  if (!m) {
    broken.push(`${page.replace(dist, '/')} — no og:image at all`);
    continue;
  }
  const file = m[1].replace(/^https?:\/\/[^/]+/, '');
  if (!(await exists(`${dist}${file.replace(/^\//, '')}`))) {
    broken.push(`${page.replace(dist, '/')} — og:image ${file} does not exist`);
  }
}

for (const o of orphans) console.warn(`check-og: warning — /og/${o}.jpg has no matching route`);

if (missing.length || broken.length) {
  console.error('\ncheck-og: FAILED\n');
  for (const m of missing) console.error(`  missing card: /og/${m}.jpg (route /og-card/${m}/ exists)`);
  for (const b of broken) console.error(`  ${b}`);
  console.error('\n  Fix: pnpm og:generate  (regenerates public/og/ from the og-card routes)\n');
  process.exit(1);
}

console.log(`check-og: ${routes.length} cards, ${pages.length} pages — all og:image targets exist`);
