// Assemble the root-mounted Angular app into the Astro landing distribution.
// The marketing home remains dist/index.html; the Worker serves the app's
// index.app.html shell only for non-marketing application routes.
import { access, cp } from 'node:fs/promises';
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

await cp(browser, dist, {
  recursive: true,
  force: true,
  filter: (source) => !source.endsWith(`${sep}index.html`),
});
await cp(`${browser}/index.html`, `${dist}/index.app.html`, { force: true });

console.log('Assembled ToGethered Angular app into landing dist (index.app.html).');
