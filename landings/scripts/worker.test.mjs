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

test('proxies Firebase Auth helpers before assets or SPA fallback', async (t) => {
  const originalFetch = globalThis.fetch;
  let upstream;
  let init;
  globalThis.fetch = async (input, options) => {
    upstream = new URL(input);
    init = options;
    return new Response('firebase handler', {
      status: 307,
      headers: { location: 'https://accounts.example.test/continue' },
    });
  };
  t.after(() => { globalThis.fetch = originalFetch; });

  const authPost = new Request('https://togethered.app/__/auth/handler?eventId=event', {
    method: 'POST',
    headers: { host: 'togethered.app', 'content-type': 'application/x-www-form-urlencoded' },
    body: 'code=one',
  });
  const response = await worker.fetch(authPost, { ASSETS: { fetch: () => assert.fail('auth must not reach assets') } });

  assert.equal(upstream.href, 'https://sneat-eur3-1.firebaseapp.com/__/auth/handler?eventId=event');
  assert.equal(init.method, 'POST');
  assert.equal(init.headers.get('host'), null);
  assert.equal(init.redirect, 'manual');
  assert.equal(await new Response(init.body).text(), 'code=one');
  assert.equal(response.status, 307);
  assert.equal(response.headers.get('location'), 'https://accounts.example.test/continue');
  assert.equal(await response.text(), 'firebase handler');

  await worker.fetch(request('/__/auth/iframe?apiKey=public-key'), { ASSETS: { fetch: () => assert.fail('auth must not reach assets') } });
  assert.equal(upstream.href, 'https://sneat-eur3-1.firebaseapp.com/__/auth/iframe?apiKey=public-key');
  assert.equal(init.method, 'GET');
  assert.equal(init.body, undefined);
});

test('fails closed when app assembly did not provide its shell', async () => {
  const response = await worker.fetch(request('/nights/spot/2026-08-15'), { ASSETS: assets({ missingShell: true }) });
  assert.equal(response.status, 503);
  assert.equal(await response.text(), 'missing shell');
});
