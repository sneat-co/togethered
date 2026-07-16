/**
 * Guard: every page's Open Graph card must actually exist.
 *
 * Runs as part of `pnpm build`, so it also runs in CI — deliberately with no
 * Playwright and no browser. Generating cards during the deploy would put a
 * browser download on the critical path of shipping the site; this only reads
 * the filesystem, so it costs milliseconds and cannot flake.
 *
 * It checks the build artefact, not the repo, so the same invariant holds in
 * both modes: locally the cards come from the commit, in CI they are freshly
 * regenerated. Either way, what ships must be complete.
 *
 * It catches the realistic mistake: someone adds an activity, gets a new
 * /og-card/<slug>/ route and a page pointing at /og/<slug>.jpg, and forgets to
 * run `pnpm og:generate`. Without this, that ships a page whose social card
 * 404s — invisible until someone shares the link.
 *
 * Two directions, because both are real:
 *   missing — a route or a page references a card that is not there  (fatal)
 *   orphan  — a card exists for no route, e.g. a removed activity    (warning)
 */
import { readdir, readFile, access } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';

const dist = fileURLToPath(new URL('../dist/', import.meta.url));
const shippedOg = `${dist}og/`;

const exists = async (p) => access(p).then(() => true).catch(() => false);

/** Every og-card render route that the build produced. */
const routes = (await readdir(`${dist}og-card/`, { withFileTypes: true }).catch(() => []))
  .filter((e) => e.isDirectory())
  .map((e) => e.name);

if (routes.length === 0) {
  console.error('check-og: no /og-card/* routes in dist — did the build run?');
  process.exit(1);
}

/** Every card actually in the build we are about to ship. */
const cards = (await readdir(shippedOg).catch(() => []))
  .filter((f) => f.endsWith('.jpg'))
  .map((f) => f.replace(/\.jpg$/, ''));

const missing = routes.filter((r) => !cards.includes(r));
const orphans = cards.filter((c) => !routes.includes(c));

/** Every og:image an actual built page asks for. */
const pages = [];
const walk = async (dir) => {
  for (const e of await readdir(dir, { withFileTypes: true })) {
    const p = `${dir}${e.name}`;
    if (e.isDirectory()) await walk(`${p}/`);
    else if (e.name.endsWith('.html') && !p.includes('/og-card/')) pages.push(p);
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
