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
if (failures.length) {
  console.error(`Smoke failed for ${base}:\n${failures.map((failure) => `  - ${failure}`).join('\n')}`);
  process.exit(1);
}
console.log(`Smoke OK: ${base} preserves landing routes and serves public-night app routes.`);
