/**
 * Opt-in long-form guides that emit Article JSON-LD and an "Updated" line.
 *
 * Dates are set by hand from git history of the pull request that first
 * published the guide content (datePublished) and of the last pull request
 * that changed that page's visible guide copy (dateModified). They are not
 * derived from build time, so a routine deploy does not move them.
 *
 * Keys are locale-independent routes (the same values localeHref() takes).
 * Both /en/… and /ru/… pages share these dates because they carry the same
 * guide, updated together.
 *
 * Sources (committer dates, ISO 8601, from sneat-co/togethered on main):
 *
 *   /how-it-works/
 *     datePublished  2026-11-17T11:01:34Z  merge 9641f5e, PR #122
 *                    (guide content first landed in e343acc the same day;
 *                    98d615a tightened the example to live bot behaviour
 *                    before the merge. The URL itself is older: the short
 *                    page existed from the landings migration in July 2026.
 *                    Article dates describe the long-form guide, not the
 *                    original promo.)
 *     dateModified   2026-11-24T10:44:43Z  merge 2122e39, PR #127
 *                    (internal links added in #126 and #127; #127 is last.)
 *
 *   /activities/dungeons-and-dragons/
 *     datePublished  2026-11-23T11:31:32Z  merge 69a766b, PR #126
 *                    (guide first committed as de1fc0e the same day.)
 *     dateModified   2026-11-24T10:44:43Z  merge 2122e39, PR #127
 *                    (follow-up link text on the D&D guide was updated.)
 *
 *   /activities/board-games/
 *     datePublished  2026-11-24T10:44:43Z  merge 2122e39, PR #127
 *                    (guide first committed as 9ccbd0b the same day.)
 *     dateModified   2026-11-24T10:44:43Z  no later content change.
 */
export const GUIDE_PAGES = {
  '/how-it-works/': {
    datePublished: '2026-11-17T11:01:34Z',
    dateModified: '2026-11-24T10:44:43Z',
  },
  '/activities/dungeons-and-dragons/': {
    datePublished: '2026-11-23T11:31:32Z',
    dateModified: '2026-11-24T10:44:43Z',
  },
  '/activities/board-games/': {
    datePublished: '2026-11-24T10:44:43Z',
    dateModified: '2026-11-24T10:44:43Z',
  },
};

/** @param {string} route locale-independent path, e.g. '/how-it-works/' */
export function getGuideDates(route) {
  return GUIDE_PAGES[route];
}
