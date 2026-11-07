// Which URLs are the Angular app, and which of those must not be indexed.
//
// Unknown paths are not listed here. They 404 (see worker.js and
// wrangler.jsonc `not_found_handling: "404-page"`). Paths below are the
// routes this repo actually registers (apps/togethered-app + @sneat/auth-ui).
// Firebase `/__/auth/*` is a separate zone route and must not be listed.

/** Shared night link: /nights/:spotID/:date. Public; not noindexed. */
export function isPublicNight(pathname) {
  return /^\/nights\/[^/]+\/[^/]+\/?$/.test(pathname);
}

/**
 * Login, account, and private space surfaces. Crawlers may fetch them
 * (robots.txt does not Disallow) and must see noindex.
 */
export function isPrivateApp(pathname) {
  return (
    /^\/login\/?$/.test(pathname) ||
    /^\/my(?:\/.*)?$/.test(pathname) ||
    /^\/signed-out\/?$/.test(pathname) ||
    /^\/sign-in-from-email-link\/?$/.test(pathname) ||
    /^\/sso(?:\/.*)?$/.test(pathname) ||
    /^\/space\/.+$/.test(pathname) ||
    /^\/spaces\/.+$/.test(pathname)
  );
}

export function isAppShell(pathname) {
  return isPublicNight(pathname) || isPrivateApp(pathname);
}
