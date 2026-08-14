import assert from 'node:assert/strict';
import test from 'node:test';
import worker, { isReservedMarketingPath } from '../worker.js';

const request = (path, method = 'GET') => new Request(`https://togethered.app${path}`, { method });
const landing = '<html><title>ToGethered</title></html>';
const app = '<html><body><togethered-root></togethered-root></body></html>';

function assets({ missingShell = false } = {}) {
  return {
    fetch(input) {
      const path = new URL(input.url).pathname;
      if (path === '/index.app.html') return new Response(missingShell ? 'missing shell' : app, { status: missingShell ? 503 : 200 });
      if (path === '/' || path === '/en/' || path === '/ru/') return new Response(landing, { status: 200 });
      return new Response('not found', { status: 404 });
    },
  };
}

test('reserves every marketing namespace instead of handing it to Angular', () => {
  for (const path of ['/', '/en/', '/ru/missing/', '/og-card/example/', '/_astro/a.js', '/robots.txt']) {
    assert.equal(isReservedMarketingPath(path), true, path);
  }
  assert.equal(isReservedMarketingPath('/nights/spot/2026-08-15'), false);
  assert.equal(isReservedMarketingPath('/login'), false);
});

test('serves known marketing assets and root-mounted app deep links separately', async () => {
  const env = { ASSETS: assets() };
  const home = await worker.fetch(request('/'), env);
  assert.match(await home.text(), /ToGethered/);

  const night = await worker.fetch(request('/nights/spot/2026-08-15'), env);
  assert.equal(night.status, 200);
  assert.match(await night.text(), /<togethered-root>/);
  assert.equal(night.headers.get('cross-origin-opener-policy'), 'same-origin-allow-popups');

  const missingRu = await worker.fetch(request('/ru/missing/'), env);
  assert.equal(missingRu.status, 404);
  const post = await worker.fetch(request('/nights/spot/2026-08-15', 'POST'), env);
  assert.equal(post.status, 404);

  const head = await worker.fetch(request('/nights/spot/2026-08-15', 'HEAD'), env);
  assert.equal(head.status, 200);
  assert.equal(await head.text(), '');
});

test('fails closed when app assembly did not provide its shell', async () => {
  const response = await worker.fetch(request('/nights/spot/2026-08-15'), { ASSETS: assets({ missingShell: true }) });
  assert.equal(response.status, 503);
  assert.equal(await response.text(), 'missing shell');
});
