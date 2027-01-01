/**
 * Opt-in long-form guides that emit Article JSON-LD and an "Updated" line.
 *
 * Dates are set by hand from git history and are not derived from build time,
 * so a routine deploy does not move them.
 *
 * datePublished is when each URL first served content on main (following the
 * July 2026 landings migration and the /en + /ru move). dateModified is the
 * last pull request that changed that page's visible guide copy.
 *
 * Keys are locale-independent routes (the same values localeHref() takes).
 * English and Russian can differ: /en/… follows the unprefixed July URLs;
 * /ru/… first went live when Russian routing landed on main the next day.
 *
 * Sources (committer dates converted to UTC ISO 8601, sneat-co/togethered,
 * first-parent of main):
 *
 *   English (/en/how-it-works/, /en/activities/dungeons-and-dragons/,
 *            /en/activities/board-games/, /en/activities/football/)
 *     datePublished  2026-07-16T08:59:19Z  2b8719e70aae7a91ca6952f0b1935de9f19284e1
 *                    (committer 2026-07-16T09:59:19+01:00). This commit is on
 *                    first-parent of main and first served the pages at the
 *                    unprefixed paths /how-it-works/, /activities/board-games/
 *                    and /activities/dungeons-and-dragons/. Those paths were
 *                    renamed to /en/… when Russian routing landed.
 *
 *   Russian (/ru/how-it-works/, /ru/activities/dungeons-and-dragons/,
 *            /ru/activities/board-games/, /ru/activities/football/)
 *     datePublished  2026-07-17T17:45:41Z  1997b286e73f48f5caac362e64e8eba5f90fcb2d
 *                    (committer 2026-07-17T18:45:41+01:00), "Merge branch
 *                    'feat/i18n-russian'". This is the first first-parent
 *                    commit on main that contains
 *                    60176cb15ab23105159c349efa4dc737bf2b0095, which moved
 *                    pages to /en/… and /ru/… . 60176cb itself is not on
 *                    first-parent of main.
 *
 *   How it works (both locales)
 *     dateModified   2026-12-03T10:36:10Z  1c38e78e23ce88ae62589c2f9595f661f26b41fc
 *                    (committer 2026-12-03T10:36:10Z). The intro gained a
 *                    link to the Telegram meetup bot guide. Earlier
 *                    dateModified was 2026-11-24T10:44:43Z, merge 2122e39,
 *                    PR #127.
 *
 *   Board games (both locales) and English D&D
 *     dateModified   2026-11-30T10:48:39Z  9de46dc8c2f8786fdd74ba5b5e3765122fe719d0
 *                    (committer 2026-11-30T10:48:39Z). Those guides gained a
 *                    link to the free game-night checklist.
 *
 *   Russian D&D only (/ru/activities/dungeons-and-dragons/)
 *     dateModified   2026-12-02T10:45:07Z
 *                    Russian title, H1 and guide rewritten around «ДнД сессия».
 *                    English D&D stays on MODIFIED_ACTIVITY_GUIDES.
 *                    The value is that commit's committer timestamp (UTC).
 *
 *   Football (/en/activities/football/ and /ru/activities/football/)
 *     datePublished  same July dates as the other activity pages. The slug
 *                    has been on the activities list since 2b8719e (English)
 *                    and the /ru/ routes since 1997b28.
 *     dateModified   2026-12-04T10:51:40Z  b2ee1291c28cec44a3258706cc06bafc6421881d
 *                    (committer 2026-12-04T10:51:40Z). The lift sentence now
 *                    matches the bot: followers see the area and seat count,
 *                    and the group card shows counts only. The guide itself
 *                    landed in bfa73f3 (2026-12-04T10:43:37Z).
 *
 *   Hiking (/en/activities/hiking/ and /ru/activities/hiking/)
 *     datePublished  same July dates. The slug has been on the activities
 *                    list since 2b8719e (English) and the /ru/ routes since
 *                    1997b28.
 *     dateModified   2026-12-07T10:41:40Z  ff9c91bc7275d4f57d04b69967b20fac7a9c6f24
 *                    (committer 2026-12-07T10:41:40Z). The short promo became
 *                    the group hike guide: meeting point, maybes, a weather
 *                    go/no-go, lifts, and a copyable chat message.
 *
 *   Basketball (/en/activities/basketball/ and /ru/activities/basketball/)
 *     datePublished  same July dates. The slug has been on the activities
 *                    list since 2b8719e (English) and the /ru/ routes since
 *                    1997b28.
 *     dateModified   2026-12-28T10:45:49Z  cd7081df55a67003d5f7e4b76916a8fc100b2402
 *                    (committer 2026-12-28T10:45:49Z). The on-the-day section
 *                    gained an in-text link to GameBoard’s basketball
 *                    scoreboard, and a second link to GameBoard’s guide on
 *                    keeping score. Earlier dateModified was
 *                    2026-12-10T11:17:45Z,
 *                    f3cb352f3ecdb4cd99644fde042cea0405b5dbe5. If a squash
 *                    onto main changes the committer timestamp, move
 *                    dateModified to that instant.
 *
 *   Telegram meetup bot (/en/guides/telegram-meetup-bot/ and
 *                        /ru/guides/telegram-meetup-bot/)
 *     datePublished  2026-12-03T10:36:10Z  1c38e78e23ce88ae62589c2f9595f661f26b41fc
 *                    (committer 2026-12-03T10:36:10Z). First ship of this URL.
 *                    Both locales land together. If a squash onto main changes
 *                    the committer timestamp, move both dates to that instant.
 *     dateModified   2027-01-01T10:41:06Z  dcb023ede71baff861a124ba92608374c3677cba
 *                    (committer 2027-01-01T10:41:06Z). The marketer review
 *                    wording was applied to the opening, meta description,
 *                    Russian title and H1, and the how-to section. Earlier
 *                    dateModified was 2027-01-01T10:36:40Z, a79e2e6. If a
 *                    squash onto main changes the committer timestamp,
 *                    move dateModified to that instant.
 *
 *   Telegram group bots (/en/guides/telegram-group-bots/ and
 *                        /ru/guides/telegram-group-bots/)
 *     datePublished  2026-12-09T10:43:48Z  73a395903188e09c4f08c52ab1b42c73088ed5b2
 *     dateModified   2027-01-01T10:41:06Z  dcb023ede71baff861a124ba92608374c3677cba
 *                    (committer 2027-01-01T10:41:06Z). The invite-links
 *                    note was replaced with the marketer review wording,
 *                    including the verified Invite-button sentence. Earlier
 *                    dateModified was 2027-01-01T10:36:40Z, a79e2e6, and
 *                    before that 2026-12-30T10:45:13Z. If a squash onto main
 *                    changes the committer timestamp, move dateModified to
 *                    that instant.
 *
 *   Telegram poll vs attendance (/en/guides/telegram-poll-vs-attendance/ and
 *                                /ru/guides/telegram-poll-vs-attendance/)
 *     datePublished  2026-12-11T10:48:00Z  7cc1addf0fff282eb991dbb000ab173d5d0b6330
 *     dateModified   same instant. Both locales first ship together in
 *                    that commit (committer 2026-12-11T10:48:00Z). If a
 *                    squash onto main changes the committer timestamp,
 *                    move both dates to that instant.
 *
 *   Gravel (/en/activities/gravel-cycling/ and /ru/activities/gravel-cycling/)
 *     datePublished  same July dates. The slug has been on the activities
 *                    list since 2b8719e (English) and the /ru/ routes since
 *                    1997b28.
 *     dateModified   2026-12-18T10:47:30Z  add18664c827c697c4c4e6e3800a81414a372241
 *                    (committer 2026-12-18T10:47:30Z). The lift sentence now
 *                    links to the trail running guide. Earlier dateModified
 *                    was 2026-12-08T10:58:09Z,
 *                    555da94af1cd766394f123dec4b62c23dbbb901b.
 *
 *   Trail running (/en/activities/trail-running/ and
 *                  /ru/activities/trail-running/)
 *     datePublished  same July dates. The slug has been on the activities
 *                    list since 2b8719e (English) and the /ru/ routes since
 *                    1997b28.
 *     dateModified   2026-12-18T10:47:30Z  add18664c827c697c4c4e6e3800a81414a372241
 *                    (committer 2026-12-18T10:47:30Z). The short promo became
 *                    the trail running group guide.
 *
 *   Volleyball (/en/activities/volleyball/ and /ru/activities/volleyball/)
 *     datePublished  2026-12-21T10:37:50Z  66e42cbafabbd3664036db4f551e4cf54d079a7b
 *                    (committer 2026-12-21T10:37:50Z). First ship of this URL.
 *                    Both locales land together. If a squash onto main changes
 *                    the committer timestamp, move both dates to that instant.
 *     dateModified   same instant as datePublished.
 *
 *   Hiking (/en/activities/hiking/ and /ru/activities/hiking/)
 *     dateModified   2026-12-22T10:34:26Z  41c9d37a02caee3d5c717d1b3390d11b5e82cba5
 *                    (committer 2026-12-22T10:34:26Z). The follow-up gained a
 *                    link to the yoga guide. Earlier dateModified was
 *                    2026-12-07T10:41:40Z, ff9c91bc7275d4f57d04b69967b20fac7a9c6f24.
 *
 *   Trail running (/en/activities/trail-running/ and
 *                  /ru/activities/trail-running/)
 *     dateModified   2026-12-22T10:34:26Z  41c9d37a02caee3d5c717d1b3390d11b5e82cba5
 *                    (committer 2026-12-22T10:34:26Z). The opening gained a
 *                    link to the yoga guide. Earlier dateModified was
 *                    2026-12-18T10:47:30Z, add18664c827c697c4c4e6e3800a81414a372241.
 *
 *   Yoga (/en/activities/yoga/ and /ru/activities/yoga/)
 *     datePublished  2026-12-22T10:34:26Z  41c9d37a02caee3d5c717d1b3390d11b5e82cba5
 *                    (committer 2026-12-22T10:34:26Z). First ship of this URL.
 *                    Both locales land together. If a squash onto main changes
 *                    the committer timestamp, move both dates to that instant.
 *     dateModified   same instant as datePublished.
 *
 *   Yoga (/en/activities/yoga/ and /ru/activities/yoga/)
 *     dateModified   2026-12-23T10:41:21Z  2605705ed98869f99caf4f5cb183cb643253fb12
 *                    The opening gained a link to the dance guide. Earlier
 *                    dateModified was 2026-12-22T10:34:26Z,
 *                    41c9d37a02caee3d5c717d1b3390d11b5e82cba5.
 *
 *   Dance (/en/activities/dance/ and /ru/activities/dance/)
 *     datePublished  2026-12-23T10:41:21Z  2605705ed98869f99caf4f5cb183cb643253fb12
 *                    First ship of this URL. Both locales land together. If a
 *                    squash onto main changes the committer timestamp, move
 *                    both dates to that instant.
 *     dateModified   same instant as datePublished.
 *
 *   Hiking (/en/activities/hiking/ and /ru/activities/hiking/)
 *     dateModified   2026-12-24T10:35:45Z  28af9c24fecf8504f91cc851a652c120537bb590
 *                    The follow-up gained a link to the running guide. Earlier
 *                    dateModified was 2026-12-22T10:34:26Z,
 *                    41c9d37a02caee3d5c717d1b3390d11b5e82cba5.
 *
 *   Trail running (/en/activities/trail-running/ and
 *                  /ru/activities/trail-running/)
 *     dateModified   2026-12-24T10:35:45Z  28af9c24fecf8504f91cc851a652c120537bb590
 *                    The opening gained a link to the running guide. Earlier
 *                    dateModified was 2026-12-22T10:34:26Z,
 *                    41c9d37a02caee3d5c717d1b3390d11b5e82cba5.
 *
 *   Running (/en/activities/running/ and /ru/activities/running/)
 *     datePublished  2026-12-24T10:35:45Z  28af9c24fecf8504f91cc851a652c120537bb590
 *                    First ship of this URL. Both locales land together. If a
 *                    squash onto main changes the committer timestamp, move
 *                    both dates to that instant.
 *     dateModified   same instant as datePublished.

 *
 *   How it works (/en/how-it-works/ and /ru/how-it-works/)
 *     dateModified   2026-12-25T10:34:48Z  efb9d8d1f26e530c11e80971d0f09cd15a0be8ff
 *                    The "differs from event tools" section gained a link to
 *                    the Spond comparison. Earlier dateModified was
 *                    2026-12-03T10:36:10Z.
 *
 *   Football (/en/activities/football/ and /ru/activities/football/)
 *     dateModified   2026-12-25T10:34:48Z  efb9d8d1f26e530c11e80971d0f09cd15a0be8ff
 *                    The paste section gained a link to the Spond comparison.
 *                    Earlier dateModified was 2026-12-04T10:51:40Z.
 *
 *   Spond comparison (/en/compare/spond/ and /ru/compare/spond/)
 *     datePublished  2026-12-25T10:34:48Z  efb9d8d1f26e530c11e80971d0f09cd15a0be8ff
 *                    First ship of this URL. Both locales land together. If a
 *                    squash onto main changes the committer timestamp, move
 *                    both dates to that instant.
 *     dateModified   same instant as datePublished.
 */
const MODIFIED_ACTIVITY_GUIDES = '2026-11-30T10:48:39Z';
const MODIFIED_DND_RU = '2026-12-02T10:45:07Z';
const MODIFIED_BASKETBALL = '2026-12-28T10:45:49Z';
const PUBLISHED_MEETUP_BOT = '2026-12-03T10:36:10Z';
const MODIFIED_MEETUP_BOT = '2027-01-01T10:41:06Z';
const PUBLISHED_GROUP_BOTS = '2026-12-09T10:43:48Z';
const MODIFIED_GROUP_BOTS = '2027-01-01T10:41:06Z';
const PUBLISHED_POLL_ATTENDANCE = '2026-12-11T10:48:00Z';
const MODIFIED_GRAVEL = '2026-12-18T10:47:30Z';
const PUBLISHED_VOLLEYBALL = '2026-12-21T10:37:50Z';
const PUBLISHED_YOGA = '2026-12-22T10:34:26Z';
const MODIFIED_YOGA = '2026-12-23T10:41:21Z';
const PUBLISHED_DANCE = '2026-12-23T10:41:21Z';
const MODIFIED_RUNNING_LINK = '2026-12-24T10:35:45Z';
const PUBLISHED_RUNNING = '2026-12-24T10:35:45Z';
const MODIFIED_SPOND_LINK = '2026-12-25T10:34:48Z';
const PUBLISHED_SPOND = '2026-12-25T10:34:48Z';
const PUBLISHED_EN = '2026-07-16T08:59:19Z';
const PUBLISHED_RU = '2026-07-17T17:45:41Z';

function localeDates(datePublished, dateModified) {
  return { datePublished, dateModified };
}

export const GUIDE_PAGES = {
  '/how-it-works/': {
    en: localeDates(PUBLISHED_EN, MODIFIED_SPOND_LINK),
    ru: localeDates(PUBLISHED_RU, MODIFIED_SPOND_LINK),
  },
  '/activities/dungeons-and-dragons/': {
    en: localeDates(PUBLISHED_EN, MODIFIED_ACTIVITY_GUIDES),
    ru: localeDates(PUBLISHED_RU, MODIFIED_DND_RU),
  },
  '/activities/board-games/': {
    en: localeDates(PUBLISHED_EN, MODIFIED_ACTIVITY_GUIDES),
    ru: localeDates(PUBLISHED_RU, MODIFIED_ACTIVITY_GUIDES),
  },
  '/activities/football/': {
    en: localeDates(PUBLISHED_EN, MODIFIED_SPOND_LINK),
    ru: localeDates(PUBLISHED_RU, MODIFIED_SPOND_LINK),
  },
  '/activities/hiking/': {
    en: localeDates(PUBLISHED_EN, MODIFIED_RUNNING_LINK),
    ru: localeDates(PUBLISHED_RU, MODIFIED_RUNNING_LINK),
  },
  '/activities/basketball/': {
    en: localeDates(PUBLISHED_EN, MODIFIED_BASKETBALL),
    ru: localeDates(PUBLISHED_RU, MODIFIED_BASKETBALL),
  },
  '/guides/telegram-meetup-bot/': {
    en: localeDates(PUBLISHED_MEETUP_BOT, MODIFIED_MEETUP_BOT),
    ru: localeDates(PUBLISHED_MEETUP_BOT, MODIFIED_MEETUP_BOT),
  },
  '/guides/telegram-group-bots/': {
    en: localeDates(PUBLISHED_GROUP_BOTS, MODIFIED_GROUP_BOTS),
    ru: localeDates(PUBLISHED_GROUP_BOTS, MODIFIED_GROUP_BOTS),
  },
  '/guides/telegram-poll-vs-attendance/': {
    en: localeDates(PUBLISHED_POLL_ATTENDANCE, PUBLISHED_POLL_ATTENDANCE),
    ru: localeDates(PUBLISHED_POLL_ATTENDANCE, PUBLISHED_POLL_ATTENDANCE),
  },
  '/activities/gravel-cycling/': {
    en: localeDates(PUBLISHED_EN, MODIFIED_GRAVEL),
    ru: localeDates(PUBLISHED_RU, MODIFIED_GRAVEL),
  },
  '/activities/trail-running/': {
    en: localeDates(PUBLISHED_EN, MODIFIED_RUNNING_LINK),
    ru: localeDates(PUBLISHED_RU, MODIFIED_RUNNING_LINK),
  },
  '/activities/volleyball/': {
    en: localeDates(PUBLISHED_VOLLEYBALL, PUBLISHED_VOLLEYBALL),
    ru: localeDates(PUBLISHED_VOLLEYBALL, PUBLISHED_VOLLEYBALL),
  },
  '/activities/yoga/': {
    en: localeDates(PUBLISHED_YOGA, MODIFIED_YOGA),
    ru: localeDates(PUBLISHED_YOGA, MODIFIED_YOGA),
  },
  '/activities/dance/': {
    en: localeDates(PUBLISHED_DANCE, PUBLISHED_DANCE),
    ru: localeDates(PUBLISHED_DANCE, PUBLISHED_DANCE),
  },
  '/compare/spond/': {
    en: localeDates(PUBLISHED_SPOND, PUBLISHED_SPOND),
    ru: localeDates(PUBLISHED_SPOND, PUBLISHED_SPOND),
  },
  '/activities/running/': {
    en: localeDates(PUBLISHED_RUNNING, PUBLISHED_RUNNING),
    ru: localeDates(PUBLISHED_RUNNING, PUBLISHED_RUNNING),
  },
};

/**
 * @param {string} route locale-independent path, e.g. '/how-it-works/'
 * @param {'en' | 'ru'} locale
 */
export function getGuideDates(route, locale) {
  return GUIDE_PAGES[route]?.[locale];
}
