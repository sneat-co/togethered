// Assemble the root-mounted Angular app into the Astro landing distribution.
// The app owns dist/index.html. worker.js serves that shell only for real app
// routes (200, URL kept). Unknown paths are a 404 page, not this shell. The
// marketing home moves to dist/landing.html and public/_redirects rewrites
// exactly `/` to it.
import { access, cp, readFile, rename } from 'node:fs/promises';
import { sep } from 'node:path';

const browser = '../dist/apps/togethered-app/browser';
const dist = './dist';

try {
  await access(`${browser}/index.html`);
} catch {
  throw new Error(
    `App build not found at ${browser}/index.html — run pnpm --dir .. exec nx run togethered-app:build first.`,
  );
}

// Assemble exactly once per astro build: a second run would move the app shell
// over the marketing home.
const home = await readFile(`${dist}/index.html`, 'utf8');
if (home.includes('<togethered-root')) {
  throw new Error(`${dist}/index.html is already the app shell — rerun astro build first.`);
}
await rename(`${dist}/index.html`, `${dist}/landing.html`);

await cp(browser, dist, {
  recursive: true,
  force: true,
  filter: (source) => !source.endsWith(`${sep}index.html`),
});
await cp(`${browser}/index.html`, `${dist}/index.html`, { force: true });
// html_handling 307s /index.html to `/` (the marketing home). The worker
// fetches /app-shell, which serves this file without that redirect.
await cp(`${browser}/index.html`, `${dist}/app-shell.html`, { force: true });

console.log('Assembled ToGethered Angular app into landing dist (shell: index.html, home: landing.html).');
