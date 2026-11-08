// Proves the single togethered.app origin preserves marketing while serving
// deep public-night links through the root-mounted Angular shell.
const base = (process.argv[2] || 'https://togethered.app').replace(/\/$/, '');
const get = async (path) => {
  const response = await fetch(base + path);
  return { response, body: response.status < 400 ? await response.text() : '' };
};
const isApp = (body) => /<togethered-root>/.test(body);
const isLanding = (body) => /ToGethered/i.test(body) && !isApp(body);

const checks = [
  ['/', isLanding, 'marketing landing'],
  ['/en/', isLanding, 'English marketing landing'],
  ['/ru/', isLanding, 'Russian marketing landing'],
  ['/nights/smoke-spot/2026-08-15', isApp, 'public-night Angular shell'],
  ['/login', isApp, 'login Angular shell'],
];
const failures = [];
for (const [path, predicate, label] of checks) {
  const { response, body } = await get(path);
  if (response.status !== 200 || !predicate(body)) {
    failures.push(`GET ${path} → ${response.status}; expected ${label}`);
  }
}
const missing = await fetch(base + '/does-not-exist-seo-audit/', { redirect: 'manual' });
const missingBody = await missing.text();
if (
  missing.status !== 404 ||
  isApp(missingBody) ||
  (!missingBody.includes("Nobody's at this spot") && !missingBody.includes('Nobody&#39;s at this spot'))
) {
  failures.push(`GET /does-not-exist-seo-audit/ → ${missing.status}; expected a helpful 404, not the app shell`);
}
// Firebase's OAuth handler needs query parameters to complete a real sign-in,
// so this is a routing marker rather than an OAuth attempt: it must reach the
// upstream helper, never a 404 or the Angular shell.
const authHelper = await fetch(base + '/__/auth/handler', { redirect: 'manual' });
const authBody = await authHelper.text();
const isFirebaseAuthHelper =
  authBody.includes('nonce="firebase-auth-helper"') ||
  authBody.includes('fireauth.oauthhelper.widget.initialize();');
if (authHelper.status !== 200 || !isFirebaseAuthHelper || isApp(authBody)) {
  failures.push(`GET /__/auth/handler → ${authHelper.status}; expected a marked Firebase Auth helper 200, not app shell`);
}
if (failures.length) {
  console.error(`Smoke failed for ${base}:\n${failures.map((failure) => `  - ${failure}`).join('\n')}`);
  process.exit(1);
}
console.log(`Smoke OK: ${base} preserves landing routes and serves public-night app routes.`);
