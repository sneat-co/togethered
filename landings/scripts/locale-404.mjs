// Cloudflare's 404-page handling serves the nearest file named 404.html.
// Astro emits the Russian page as dist/ru/404/index.html, which is the
// browsable /ru/404/ URL but is not named 404.html, so a miss under /ru/
// would otherwise fall through to the English root 404.html.
import { access, copyFile } from 'node:fs/promises';
import { fileURLToPath, pathToFileURL } from 'node:url';

const dist = fileURLToPath(new URL('../dist/', import.meta.url));

export async function copyLocale404() {
  const source = `${dist}ru/404/index.html`;
  await access(source);
  await copyFile(source, `${dist}ru/404.html`);
  console.log('locale-404: dist/ru/404.html copied for misses under /ru/.');
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  await copyLocale404();
}
