// Pre-deploy SEO contract for togethered.app.
//
// Builds the Astro landing, then asserts:
//   - the sitemap lists 66 URLs and each has a title, meta description,
//     a self canonical, and an en/ru/x-default hreflang cluster
//   - BreadcrumbList item URLs are localized canonical pages (no unprefixed
//     /activities/… URLs that 301 to /en/), and the last item equals the
//     page canonical
//   - marketing pages are not noindex
//   - wrangler dev: unknown paths 404, /sitemap.xml 301s, auth/account/private
//     app URLs serve the shell with noindex, public night links serve the
//     shell without noindex
import { spawn } from 'node:child_process';
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { isPrivateApp, isPublicNight } from '../app-paths.mjs';
import { GUIDE_PAGES } from '../src/data/guide-pages.mjs';

const root = fileURLToPath(new URL('..', import.meta.url));
const dist = path.join(root, 'dist');
const SITE = 'https://togethered.app';
const EXPECTED_URLS = 74;
const PORT = 8791;
const ORIGIN = `http://127.0.0.1:${PORT}`;

const failures = [];
const fail = (message) => failures.push(message);

function decode(value) {
  return value
    .replace(/&amp;/g, '&')
    .replace(/&quot;/g, '"')
    .replace(/&#39;|&apos;/g, "'")
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>');
}

function tags(html, name) {
  return [...html.matchAll(new RegExp(`<${name}\\b[^>]*>`, 'gi'))].map((match) => match[0]);
}

function attr(tag, name) {
  const match = tag.match(new RegExp(`${name}\\s*=\\s*(?:"([^"]*)"|'([^']*)')`, 'i'));
  return match ? decode(match[1] ?? match[2]) : '';
}

function titleOf(html) {
  const match = html.match(/<title>([^<]*)<\/title>/i);
  return match ? decode(match[1]).trim() : '';
}

function descriptionOf(html) {
  for (const tag of tags(html, 'meta')) {
    if (attr(tag, 'name').toLowerCase() === 'description') return attr(tag, 'content').trim();
  }
  return '';
}

function canonicalOf(html) {
  for (const tag of tags(html, 'link')) {
    if (attr(tag, 'rel').toLowerCase().split(/\s+/).includes('canonical')) return attr(tag, 'href');
  }
  return '';
}

function hreflangOf(html) {
  const out = {};
  for (const tag of tags(html, 'link')) {
    const rel = attr(tag, 'rel').toLowerCase().split(/\s+/);
    if (!rel.includes('alternate')) continue;
    const lang = attr(tag, 'hreflang');
    if (lang) out[lang] = attr(tag, 'href');
  }
  return out;
}

function hasNoindex(html) {
  for (const tag of tags(html, 'meta')) {
    if (attr(tag, 'name').toLowerCase() === 'robots' && /noindex/i.test(attr(tag, 'content'))) return true;
  }
  return false;
}

function anchorHrefs(html) {
  return tags(html, 'a').map((tag) => attr(tag, 'href'));
}

function hasExactHref(html, href) {
  let expected;
  try {
    expected = new URL(href);
  } catch {
    return false;
  }
  return anchorHrefs(html).some((value) => {
    try {
      const url = new URL(value);
      return url.origin === expected.origin && url.pathname === expected.pathname && url.search === expected.search;
    } catch {
      return false;
    }
  });
}

function hasGameboardRuHref(html) {
  return anchorHrefs(html).some((href) => {
    try {
      const url = new URL(href);
      return url.hostname === 'gameboard.live' && (url.pathname === '/ru' || url.pathname.startsWith('/ru/'));
    } catch {
      return false;
    }
  });
}

function urlToFile(loc) {
  const pathname = new URL(loc).pathname;
  if (pathname === '/') return path.join(dist, 'index.html');
  return path.join(dist, pathname.replace(/^\//, ''), 'index.html');
}

function run(command, args) {
  return new Promise((resolve) => {
    const child = spawn(command, args, { cwd: root, stdio: 'inherit' });
    child.on('exit', (code) => resolve(code ?? 1));
  });
}

async function assertBuiltPages() {
  const indexXml = await readFile(path.join(dist, 'sitemap-index.xml'), 'utf8');
  const children = [...indexXml.matchAll(/<loc>([^<]+)<\/loc>/g)].map((match) => match[1].trim());
  if (children.length === 0) fail('sitemap-index.xml has no child sitemaps');

  const locs = [];
  for (const child of children) {
    const name = new URL(child).pathname.split('/').pop();
    const xml = await readFile(path.join(dist, name), 'utf8');
    locs.push(...[...xml.matchAll(/<loc>([^<]+)<\/loc>/g)].map((match) => decode(match[1].trim())));
  }

  if (locs.length !== EXPECTED_URLS) {
    fail(`sitemap has ${locs.length} URLs, expected ${EXPECTED_URLS}`);
  }
  const unique = new Set(locs);
  if (unique.size !== locs.length) fail('sitemap contains duplicate URLs');

  const pages = new Map();
  const titles = new Map();
  const descriptions = new Map();
  for (const loc of locs) {
    if (!loc.startsWith(`${SITE}/`) && loc !== `${SITE}/` && loc !== SITE) {
      fail(`${loc} is not on ${SITE}`);
    }
    let html;
    try {
      html = await readFile(urlToFile(loc), 'utf8');
    } catch {
      fail(`${loc} has no built HTML at ${urlToFile(loc)}`);
      continue;
    }
    const title = titleOf(html);
    const description = descriptionOf(html);
    const canonical = canonicalOf(html);
    const hreflang = hreflangOf(html);
    if (!title) fail(`${loc} has an empty <title>`);
    if (!description) fail(`${loc} has an empty meta description`);
    if (titles.has(title)) fail(`${loc} duplicates the title of ${titles.get(title)}`);
    else titles.set(title, loc);
    if (descriptions.has(description)) fail(`${loc} duplicates the meta description of ${descriptions.get(description)}`);
    else descriptions.set(description, loc);
    if (canonical !== loc) fail(`${loc} canonical is ${canonical || '(missing)'}`);
    for (const lang of ['en', 'ru', 'x-default']) {
      if (!hreflang[lang]) fail(`${loc} is missing hreflang ${lang}`);
    }
    if (hreflang.en && hreflang['x-default'] && hreflang['x-default'] !== hreflang.en) {
      fail(`${loc} x-default ${hreflang['x-default']} is not the English URL ${hreflang.en}`);
    }
    if (hasNoindex(html)) fail(`${loc} is a sitemap URL carrying noindex`);
    const banned = [
      'Activities · ToGethered',
      'Spots · ToGethered',
      'Questions · ToGethered',
      'Занятия · ToGethered',
      'Места · ToGethered',
      'Вопросы · ToGethered',
    ];
    if (banned.includes(title)) fail(`${loc} still has generic title ${title}`);
    pages.set(loc, { html, hreflang, title });
  }

  for (const [loc, page] of pages) {
    for (const lang of ['en', 'ru']) {
      const alt = page.hreflang[lang];
      if (!alt) continue;
      if (!pages.has(alt)) fail(`${loc} hreflang ${lang} points at ${alt}, which is not in the sitemap`);
      else if (pages.get(alt).hreflang.en !== page.hreflang.en || pages.get(alt).hreflang.ru !== page.hreflang.ru) {
        fail(`${loc} and ${alt} do not share the same hreflang pair`);
      }
    }
  }

  const home = pages.get(`${SITE}/`);
  const homeRu = pages.get(`${SITE}/ru/`);
  if (home && home.title !== 'ToGethered — Recurring Meetups & Pickup Games on Telegram') {
    fail(`English home title is ${home.title}`);
  }
  if (homeRu && homeRu.title !== 'ToGethered — Регулярные встречи и дворовые игры в Telegram') {
    fail(`Russian home title is ${homeRu.title}`);
  }
  if (home && !/<h1>[^<]*Telegram/i.test(home.html)) fail('English home H1 does not mention Telegram');
  if (homeRu && !/<h1>[^<]*Telegram/i.test(homeRu.html)) fail('Russian home H1 does not mention Telegram');
  for (const [locale, heading] of [['en', 'How ToGethered is built'], ['ru', 'Технологии ToGethered']]) {
    const loc = `${SITE}/${locale}/about/tech-stack/`;
    const page = pages.get(loc);
    if (!page) fail(`${loc} is missing from the sitemap`);
    else {
      if (!page.html.includes(`<h1>${heading}</h1>`)) fail(`${loc} has no own H1`);
      if (!page.html.includes('AboutPage') || !page.html.includes('BreadcrumbList')) fail(`${loc} has no AboutPage breadcrumbs`);
    }
  }
  if (home && !home.html.includes('Making it effortless to get together.')) {
    fail('English home dropped the slogan');
  }
  if (homeRu && !homeRu.html.includes('Собираться вместе — без лишних хлопот.')) {
    fail('Russian home dropped the slogan');
  }

  const robots = await readFile(path.join(dist, 'robots.txt'), 'utf8');
  if (/^\s*disallow:/im.test(robots)) fail('robots.txt Disallows a path; auth URLs must stay crawlable so noindex is visible');
  if (!robots.includes('Sitemap: https://togethered.app/sitemap-index.xml')) {
    fail('robots.txt is missing the sitemap-index line');
  }

  const llms = await readFile(path.join(dist, 'llms.txt'), 'utf8');
  for (const needle of [
    'https://togethered.app/',
    'https://togethered.app/ru/',
    'Telegram',
    'WhatsApp',
    'no payments',
    'no automatic matching',
    'https://togethered.app/en/about/tech-stack/',
    'https://togethered.app/ru/about/tech-stack/',
  ]) {
    if (!llms.includes(needle)) fail(`llms.txt is missing ${needle}`);
  }
  if (/open[\s-]?source/i.test(llms)) fail('llms.txt claims the product is open source');

  const config = await readFile(path.join(root, 'wrangler.jsonc'), 'utf8');
  if (!/"not_found_handling"\s*:\s*"404-page"/.test(config)) fail('wrangler.jsonc is not using 404-page');
  if (/"not_found_handling"\s*:\s*"single-page-application"/.test(config)) {
    fail('wrangler.jsonc still sets single-page-application');
  }
  const patterns = [...config.matchAll(/"(\/[^"]*)"/g)].map((match) => match[1]);
  const covered = (pathname) =>
    patterns.some((pattern) => {
      const expression = new RegExp(`^${pattern.split('*').map((part) => part.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('.*')}$`);
      return expression.test(pathname);
    });
  for (const pathname of ['/login', '/my', '/space/family/example', '/nights/smoke-spot/2026-08-15', '/sitemap.xml', '/sso/callback']) {
    if (!covered(pathname)) fail(`run_worker_first does not cover ${pathname}`);
  }
  if (covered('/does-not-exist-seo-audit/') || covered('/en/activities/')) {
    fail('run_worker_first covers a marketing or unknown path');
  }
  if (!isPrivateApp('/login') || !isPublicNight('/nights/smoke-spot/2026-08-15') || isPrivateApp('/nights/smoke-spot/2026-08-15')) {
    fail('app path classification drifted');
  }

  assertGuideArticles(pages);
  assertPickupFootball(pages);
  assertPickupBasketball(pages);
  assertGroupHike(pages);
  assertGroupGravel(pages);
  assertTrailRunning(pages);
  assertPickupVolleyball(pages);
  assertYogaGroup(pages);
  assertDanceGroup(pages);
  assertRunningClub(pages);
  assertBreadcrumbUrls(pages);
  assertSpondComparison(pages);
  assertGameNightChecklist(pages);
  assertTelegramMeetupGuide(pages);
  assertTelegramGroupBots(pages);
  assertTelegramPollAttendance(pages);
  console.log(`SEO files: ${pages.size} sitemap URLs checked.`);
}

function routeKey(loc) {
  const pathname = new URL(loc).pathname;
  if (pathname === '/') return '/';
  return pathname.replace(/^\/(en|ru)(?=\/)/, '') || '/';
}

function pageLocale(loc) {
  const pathname = new URL(loc).pathname;
  if (pathname === '/' || pathname === '/en/' || pathname.startsWith('/en/')) return 'en';
  if (pathname === '/ru/' || pathname.startsWith('/ru/')) return 'ru';
  return '';
}

function jsonLdNodes(html) {
  const nodes = [];
  const blocks = [...html.matchAll(/<script\b[^>]*type=["']application\/ld\+json["'][^>]*>([\s\S]*?)<\/script>/gi)];
  for (const block of blocks) {
    let data;
    try {
      data = JSON.parse(block[1]);
    } catch (error) {
      throw new Error(`JSON-LD did not parse: ${error instanceof Error ? error.message : error}`, { cause: error });
    }
    if (data && Array.isArray(data['@graph'])) nodes.push(...data['@graph']);
    else if (data) nodes.push(data);
  }
  return nodes;
}

function isIso8601(value) {
  if (typeof value !== 'string') return false;
  if (!/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?Z$/.test(value)) return false;
  return !Number.isNaN(Date.parse(value));
}

function metaProperty(html, property) {
  for (const tag of tags(html, 'meta')) {
    if (attr(tag, 'property').toLowerCase() === property) return attr(tag, 'content').trim();
  }
  return '';
}

function isArticle(node) {
  const type = node && node['@type'];
  return type === 'Article' || (Array.isArray(type) && type.includes('Article'));
}

function isBreadcrumbList(node) {
  const type = node && node['@type'];
  return type === 'BreadcrumbList' || (Array.isArray(type) && type.includes('BreadcrumbList'));
}

function breadcrumbItemUrl(element) {
  if (!element || typeof element !== 'object') return '';
  const item = element.item;
  if (typeof item === 'string') return item;
  if (item && typeof item === 'object') return item['@id'] || item.url || '';
  return typeof element['@id'] === 'string' ? element['@id'] : '';
}

function normalizeSitePageUrl(url) {
  if (typeof url !== 'string' || !url) return '';
  const page = url.split('#')[0];
  if (page === SITE) return `${SITE}/`;
  return page;
}

function isHomeUrl(url) {
  const page = normalizeSitePageUrl(url);
  return page === `${SITE}/`;
}

/** Breadcrumb URLs must be this page's locale prefix, or the English home. */
function isLocalizedOrHome(url, locale) {
  const page = normalizeSitePageUrl(url);
  if (!page) return false;
  if (isHomeUrl(page)) return true;
  return page === `${SITE}/${locale}/` || page.startsWith(`${SITE}/${locale}/`);
}

function assertBreadcrumbUrls(pages) {
  const sitemap = new Set(pages.keys());
  for (const [loc, page] of pages) {
    let nodes;
    try {
      nodes = jsonLdNodes(page.html);
    } catch (error) {
      fail(`${loc} ${error instanceof Error ? error.message : error}`);
      continue;
    }
    const locale = pageLocale(loc);
    const canonical = canonicalOf(page.html);
    for (const crumb of nodes.filter(isBreadcrumbList)) {
      const elements = [...(crumb.itemListElement || [])].sort(
        (a, b) => (a?.position ?? 0) - (b?.position ?? 0),
      );
      if (!elements.length) {
        fail(`${loc} BreadcrumbList has no items`);
        continue;
      }
      for (const element of elements) {
        const url = breadcrumbItemUrl(element);
        if (!url) {
          fail(`${loc} BreadcrumbList item ${element?.position ?? '?'} has no URL`);
          continue;
        }
        if (!isLocalizedOrHome(url, locale)) {
          fail(
            `${loc} breadcrumb ${url} is missing the /${locale}/ prefix or is not a page in this locale`,
          );
        }
        const pageUrl = normalizeSitePageUrl(url);
        if (!sitemap.has(pageUrl)) {
          fail(`${loc} breadcrumb ${url} is not a sitemap/canonical URL`);
        }
      }
      const last = breadcrumbItemUrl(elements[elements.length - 1]);
      if (last !== canonical) {
        fail(`${loc} final breadcrumb ${last} does not match the canonical ${canonical}`);
      }
    }
  }
}

function assertGameNightChecklist(pages) {
  const en = `${SITE}/en/tools/game-night-checklist/`;
  const ru = `${SITE}/ru/tools/game-night-checklist/`;
  for (const loc of [en, ru]) {
    const page = pages.get(loc);
    if (!page) {
      fail(`${loc} is missing from the sitemap`);
      continue;
    }
    if (!page.html.includes('BreadcrumbList')) fail(`${loc} has no BreadcrumbList`);
    if (!page.html.includes('"@type":"WebPage"') && !page.html.includes('"@type": "WebPage"')) {
      fail(`${loc} has no WebPage JSON-LD`);
    }
    if (!page.html.includes('HowTo')) fail(`${loc} has no HowTo JSON-LD`);
    if (canonicalOf(page.html) !== loc) fail(`${loc} canonical is ${canonicalOf(page.html) || '(missing)'}`);
  }
  const enPage = pages.get(en);
  if (enPage && !enPage.title.includes('Board game night checklist')) {
    fail(`game night checklist title is ${enPage.title}`);
  }
  if (enPage && !descriptionOf(enPage.html).toLowerCase().includes('board game night checklist')) {
    fail('English game night checklist meta description is missing the target keyword');
  }
  const ruPage = pages.get(ru);
  if (ruPage && !ruPage.html.includes('Чеклист для регулярного вечера настолок')) {
    fail('Russian game night checklist is missing its heading');
  }
}

function assertTelegramMeetupGuide(pages) {
  const en = `${SITE}/en/guides/telegram-meetup-bot/`;
  const ru = `${SITE}/ru/guides/telegram-meetup-bot/`;
  for (const loc of [en, ru]) {
    const page = pages.get(loc);
    if (!page) {
      fail(`${loc} is missing from the sitemap`);
      continue;
    }
    if (!page.html.includes('BreadcrumbList')) fail(`${loc} has no BreadcrumbList`);
    if (!page.html.includes('HowTo')) fail(`${loc} has no HowTo JSON-LD`);
    if (!page.html.includes('FAQPage')) fail(`${loc} has no FAQPage JSON-LD`);
    if (!page.html.includes('"@type":"Article"') && !page.html.includes('"@type": "Article"')) {
      fail(`${loc} has no Article JSON-LD`);
    }
    if (canonicalOf(page.html) !== loc) fail(`${loc} canonical is ${canonicalOf(page.html) || '(missing)'}`);
  }
  const enPage = pages.get(en);
  if (enPage && !enPage.title.toLowerCase().includes('telegram meetup bot')) {
    fail(`telegram meetup guide title is ${enPage.title}`);
  }
  if (enPage && !enPage.title.toLowerCase().startsWith('telegram meetup')) {
    fail(`telegram meetup guide title does not lead with the query: ${enPage.title}`);
  }
  if (enPage && !descriptionOf(enPage.html).toLowerCase().includes('telegram meetup')) {
    fail('English telegram meetup guide meta description is missing the target keyword');
  }
  if (
    enPage &&
    descriptionOf(enPage.html) !==
      'Organise a Telegram meetup in the group you already have. Add @ToGetheredBot, type /date, and see who is coming on a live attendance card.'
  ) {
    fail('English telegram meetup guide meta description changed');
  }
  if (enPage && !enPage.html.includes('<h1>Organise a Telegram meetup in the group you already have</h1>')) {
    fail('English telegram meetup guide H1 is missing or changed');
  }
  if (enPage && !enPage.html.includes('How do I run a meetup in Telegram?')) {
    fail('English telegram meetup guide does not answer how to run a meetup in Telegram');
  }
  if (enPage && !enPage.html.includes('/date')) fail('English telegram meetup guide does not mention /date');
  const ruPage = pages.get(ru);
  if (ruPage && !ruPage.html.includes('<h1>Как договориться о встрече в своей группе Telegram</h1>')) {
    fail('Russian telegram meetup guide is missing its heading');
  }
  const chatBots = pages.get(`${SITE}/en/chat-bots/`);
  if (chatBots && !chatBots.html.includes('/en/guides/telegram-meetup-bot/')) {
    fail('English chat-bots page does not link to the telegram meetup guide');
  }
  const how = pages.get(`${SITE}/en/how-it-works/`);
  if (how && !how.html.includes('/en/guides/telegram-meetup-bot/')) {
    fail('English how-it-works page does not link to the telegram meetup guide');
  }
}

function assertTelegramGroupBots(pages) {
  const en = `${SITE}/en/guides/telegram-group-bots/`;
  const ru = `${SITE}/ru/guides/telegram-group-bots/`;
  for (const loc of [en, ru]) {
    const page = pages.get(loc);
    if (!page) {
      fail(`${loc} is missing from the sitemap`);
      continue;
    }
    if (!page.html.includes('BreadcrumbList')) fail(`${loc} has no BreadcrumbList`);
    if (!page.html.includes('FAQPage')) fail(`${loc} has no FAQPage JSON-LD`);
    if (!page.html.includes('HowTo')) fail(`${loc} has no HowTo JSON-LD`);
    if (!page.html.includes('"@type":"Article"') && !page.html.includes('"@type": "Article"')) {
      fail(`${loc} has no Article JSON-LD`);
    }
    if (canonicalOf(page.html) !== loc) fail(`${loc} canonical is ${canonicalOf(page.html) || '(missing)'}`);
  }
  const enPage = pages.get(en);
  if (enPage && !enPage.title.toLowerCase().includes('telegram bots for groups')) {
    fail(`telegram group bots title is ${enPage.title}`);
  }
  if (enPage && !descriptionOf(enPage.html).toLowerCase().includes('telegram bots for groups')) {
    fail('English telegram group bots meta description is missing the target keyword');
  }
  if (enPage) {
    if (!enPage.html.includes('<h1>Telegram bots for groups: what they do and how to add one</h1>')) {
      fail('English telegram group bots H1 is missing or changed');
    }
    for (const heading of [
      'Group management bots',
      'Engagement bots',
      'How to add a bot to a Telegram group',
      'Privacy mode and admin rights',
      'Invite links',
    ]) {
      if (!enPage.html.includes(`>${heading}</h2>`)) {
        fail(`English telegram group bots page is missing heading ${heading}`);
      }
    }
    for (const needle of [
      'up to 12 options',
      'Welcome Message',
      'Aggressive Anti-Spam',
      'Privacy mode',
      're-added',
      'Bot-to-Bot Communication Mode',
      'application programming interface',
      '/date',
      'attendance card',
      '/en/how-it-works/',
      '/en/spots/',
      '/en/chat-bots/',
      '/en/guides/telegram-meetup-bot/',
      '/en/guides/telegram-poll-vs-attendance/',
      '>a group bot for recurring meetups</a>',
      'Are Telegram bots for groups free?',
      'Can a bot manage a Telegram group?',
      'Why can’t my bot read messages?',
      'https://core.telegram.org/bots',
      'https://core.telegram.org/bots/features#privacy-mode',
      'https://core.telegram.org/bots/features#bot-to-bot-communication',
      'https://core.telegram.org/bots/faq#what-messages-will-my-bot-get',
      'https://core.telegram.org/bots/faq#why-doesnt-my-bot-see-messages-from-other-bots',
      'https://telegram.org/faq#q-if-i-add-a-bot-to-my-group-can-it-read-my-messages',
      'https://telegram.org/faq#q-can-i-assign-administrators',
      'https://telegram.org/faq#q-can-i-create-polls-and-quizzes',
      'https://telegram.org/faq#q-what-makes-telegram-groups-cool',
      'https://telegram.org/faq#q-how-do-i-add-more-members-what-39s-an-invite-link',
      'WhatsApp is in plans',
    ]) {
      if (!enPage.html.includes(needle)) fail(`English telegram group bots page is missing ${needle}`);
    }
    const faqQuestions = [...enPage.html.matchAll(/<summary>([^<]+)<\/summary>/g)].map((match) => match[1]);
    for (const question of faqQuestions) {
      if (!enPage.html.includes(`"name":"${question}"`) && !enPage.html.includes(`"name": "${question}"`)) {
        fail(`English telegram group bots FAQ schema is missing visible question ${question}`);
      }
    }
  }
  const ruPage = pages.get(ru);
  if (ruPage && !ruPage.html.includes('Боты для групп в Telegram: что умеют и как добавить')) {
    fail('Russian telegram group bots guide is missing its heading');
  }
  if (ruPage && !ruPage.html.includes('программный интерфейс приложения')) {
    fail('Russian telegram group bots page does not expand API');
  }
  if (ruPage && !ruPage.html.includes('до двенадцати')) {
    fail('Russian telegram group bots page is missing the poll option limit');
  }
  if (ruPage && !ruPage.html.includes('Aggressive Anti-Spam')) {
    fail('Russian telegram group bots page is missing Aggressive Anti-Spam');
  }
  const chatBots = pages.get(`${SITE}/en/chat-bots/`);
  if (chatBots && !chatBots.html.includes('>Telegram bots for groups</a>')) {
    fail('English chat-bots page does not link to the group bots guide with the expected anchor');
  }
  if (chatBots && chatBots.title !== 'Group chat bot for recurring Telegram meetups · ToGethered') {
    fail(`chat-bots title is ${chatBots.title}`);
  }
  if (chatBots && !chatBots.html.includes('<h1>A group chat bot for recurring meetups.</h1>')) {
    fail('English chat-bots H1 changed');
  }
  const meetup = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (meetup && !meetup.html.includes('/en/guides/telegram-group-bots/')) {
    fail('English telegram meetup guide does not link to the group bots guide');
  }
  const faq = pages.get(`${SITE}/en/faq/`);
  if (faq && !faq.html.includes('/en/guides/telegram-group-bots/')) {
    fail('English FAQ does not link to the group bots guide');
  }
  if (faq && !faq.html.includes('>Telegram meetup</a>')) {
    fail('English FAQ does not link to the telegram meetup guide with the anchor “Telegram meetup”');
  }
  if (faq && !faq.html.includes('/en/guides/telegram-meetup-bot/')) {
    fail('English FAQ does not link to the telegram meetup guide');
  }
  const ruMeetup = pages.get(`${SITE}/ru/guides/telegram-meetup-bot/`);
  if (ruMeetup && !ruMeetup.html.includes('/ru/guides/telegram-group-bots/')) {
    fail('Russian telegram meetup guide does not link to the group bots guide');
  }
}

function assertTelegramPollAttendance(pages) {
  const en = `${SITE}/en/guides/telegram-poll-vs-attendance/`;
  const ru = `${SITE}/ru/guides/telegram-poll-vs-attendance/`;
  for (const loc of [en, ru]) {
    const page = pages.get(loc);
    if (!page) {
      fail(`${loc} is missing from the sitemap`);
      continue;
    }
    if (!page.html.includes('BreadcrumbList')) fail(`${loc} has no BreadcrumbList`);
    if (!page.html.includes('FAQPage')) fail(`${loc} has no FAQPage JSON-LD`);
    if (!page.html.includes('"@type":"Article"') && !page.html.includes('"@type": "Article"')) {
      fail(`${loc} has no Article JSON-LD`);
    }
    if (canonicalOf(page.html) !== loc) fail(`${loc} canonical is ${canonicalOf(page.html) || '(missing)'}`);
    if (/open[\s-]?source/i.test(page.html)) fail(`${loc} claims the product is open source`);
  }
  const enPage = pages.get(en);
  if (enPage && !enPage.title.toLowerCase().includes('telegram poll')) {
    fail(`telegram poll attendance title is ${enPage.title}`);
  }
  if (enPage && !enPage.title.toLowerCase().includes('attendance')) {
    fail(`telegram poll attendance title is missing “attendance”: ${enPage.title}`);
  }
  const description = enPage ? descriptionOf(enPage.html).toLowerCase() : '';
  for (const needle of ['telegram poll', 'attendance']) {
    if (enPage && !description.includes(needle)) {
      fail(`English telegram poll attendance meta description is missing “${needle}”`);
    }
  }
  if (enPage) {
    for (const needle of [
      'A <strong>Telegram poll</strong> is Telegram',
      'built-in voting message in a chat',
      'An <strong>intent</strong> is',
      'An <strong>attendance view</strong> is',
      'application programming interface',
      'Coordinated Universal Time',
      '/en/how-it-works/',
      '/en/spots/',
      '/en/chat-bots/',
      '/en/guides/telegram-meetup-bot/',
      '/en/guides/telegram-group-bots/',
      '/en/tools/pickup-game-message/',
      'https://telegram.org/faq#q-can-i-create-polls-and-quizzes',
      'https://telegram.org/blog/polls',
      'https://telegram.org/blog/polls-2-0-vmq',
      'https://core.telegram.org/bots/api#sendpoll',
      'https://core.telegram.org/bots/api#stoppoll',
      'WhatsApp is in plans',
    ]) {
      if (!enPage.html.includes(needle)) fail(`English telegram poll attendance page is missing ${needle}`);
    }
  }
  const ruPage = pages.get(ru);
  if (ruPage && !ruPage.html.includes('Опрос в Telegram или список участников на неделю')) {
    fail('Russian telegram poll attendance guide is missing its heading');
  }
  if (ruPage && !ruPage.html.includes('встроенное сообщение для голосования в чате')) {
    fail('Russian telegram poll attendance page does not define a Telegram poll');
  }
  if (ruPage && !ruPage.html.includes('программный интерфейс приложения')) {
    fail('Russian telegram poll attendance page does not expand API');
  }
  if (ruPage && !ruPage.html.includes('всемирное координированное время')) {
    fail('Russian telegram poll attendance page does not expand UTC');
  }
  const chatBots = pages.get(`${SITE}/en/chat-bots/`);
  if (chatBots && !chatBots.html.includes('>Telegram poll vs attendance</a>')) {
    fail('English chat-bots page does not link to the poll attendance guide');
  }
  const ruChatBots = pages.get(`${SITE}/ru/chat-bots/`);
  if (ruChatBots && !ruChatBots.html.includes('>Опрос в Telegram и список участников</a>')) {
    fail('Russian chat-bots page does not link to the poll attendance guide');
  }
  const groupBots = pages.get(`${SITE}/en/guides/telegram-group-bots/`);
  if (groupBots && !groupBots.html.includes('/en/guides/telegram-poll-vs-attendance/')) {
    fail('English telegram group bots guide does not link to the poll attendance guide');
  }
  const meetup = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (meetup && !meetup.html.includes('/en/guides/telegram-poll-vs-attendance/')) {
    fail('English telegram meetup guide does not link to the poll attendance guide');
  }
  const tool = pages.get(`${SITE}/en/tools/pickup-game-message/`);
  if (tool && !tool.html.includes('>Telegram poll vs attendance</a>')) {
    fail('English pickup game message tool does not link to the poll attendance guide');
  }
  const ruGroupBots = pages.get(`${SITE}/ru/guides/telegram-group-bots/`);
  if (ruGroupBots && !ruGroupBots.html.includes('/ru/guides/telegram-poll-vs-attendance/')) {
    fail('Russian telegram group bots guide does not link to the poll attendance guide');
  }
  const ruMeetup = pages.get(`${SITE}/ru/guides/telegram-meetup-bot/`);
  if (ruMeetup && !ruMeetup.html.includes('/ru/guides/telegram-poll-vs-attendance/')) {
    fail('Russian telegram meetup guide does not link to the poll attendance guide');
  }
  const ruTool = pages.get(`${SITE}/ru/tools/pickup-game-message/`);
  if (ruTool && !ruTool.html.includes('>опрос в Telegram и список участников</a>')) {
    fail('Russian pickup game message tool does not link to the poll attendance guide');
  }
}

function assertPickupBasketball(pages) {
  const en = `${SITE}/en/activities/basketball/`;
  const ru = `${SITE}/ru/activities/basketball/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'Pickup basketball organiser for your weekly run · ToGethered') {
    fail(`basketball title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of ['pickup basketball', 'telegram', 'weekly pickup run', '5v5', '3v3']) {
    if (!description.includes(needle)) fail(`English basketball meta description is missing “${needle}”`);
  }
  if (!enPage.html.includes('<strong>Pickup basketball</strong> is an informal game where whoever turns up at the court')) {
    fail('English basketball page does not define pickup basketball in the opening');
  }
  if (!enPage.html.includes('five players per side') || !enPage.html.includes('three players per side')) {
    fail('English basketball page does not expand 5v5 and 3v3');
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English basketball page does not expand RSVP');
  }
  if (!enPage.html.includes('Coordinated Universal Time')) {
    fail('English basketball page does not expand UTC');
  }
  if (!enPage.html.includes('Run on Tuesday 19:00')) {
    fail('English basketball page is missing the copyable message');
  }
  if (!enPage.html.includes('FAQPage')) fail('English basketball page has no FAQPage JSON-LD');
  if (!enPage.html.includes('WhatsApp is in plans')) {
    fail('English basketball page does not label WhatsApp as planned');
  }
  if (!enPage.html.includes('lift counts only')) {
    fail('English basketball page does not use the lift-counts wording');
  }
  if (!hasExactHref(enPage.html, 'https://gameboard.live/basketball-scoreboard')) {
    fail('English basketball page does not link to GameBoard’s basketball scoreboard');
  }
  if (!enPage.html.includes('GameBoard’s free basketball scoreboard')) {
    fail('English basketball page does not use the basketball scoreboard anchor');
  }
  if (!hasExactHref(enPage.html, 'https://gameboard.live/guides/how-to-keep-score-basketball')) {
    fail('English basketball page does not link to GameBoard’s basketball scorekeeping guide');
  }
  if (/Followers of the court see that area|see that area and seat count/i.test(enPage.html)) {
    fail('English basketball page says followers see the lift area or seat count');
  }
  for (const needle of [
    'Get to ten. Then play.',
    'Four people at the court is a shootaround',
    'The likely headcount is visible before anyone leaves the house.',
    'No organiser required',
    'stop watching the group chat',
    "who's-in message for the court",
    'without a group chat',
    'follow your regular court',
    'sort lifts',
    'See the likely headcount before you travel',
    'Less coordination. More together.',
  ]) {
    if (!enPage.html.includes(needle)) fail(`English basketball page dropped “${needle}”`);
  }
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/tools/pickup-game-message/',
    '/en/activities/',
  ]) {
    if (!enPage.html.includes(href)) fail(`English basketball page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>pickup basketball</h3>') || !hub.html.includes('/en/activities/basketball/')) {
    fail('English activities hub does not link to basketball with the anchor “pickup basketball”');
  }
  for (const slug of ['football', 'hockey']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>pickup basketball</h3>') || !sibling.html.includes('/en/activities/basketball/')) {
      fail(`English ${slug} page does not link to pickup basketball from Also in Field Games`);
    }
  }
  const tool = pages.get(`${SITE}/en/tools/pickup-game-message/`);
  if (!tool || !tool.html.includes('>pickup basketball</a>')) {
    fail('English pickup game message tool does not link to pickup basketball');
  }
  if (canonicalOf(enPage.html) !== en) fail(`basketball canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian basketball canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.html.includes('Дворовый баскетбол')) fail('Russian basketball page is missing «Дворовый баскетбол»');
    if (!ruPage.html.includes('собрать игру в баскетбол') && !ruPage.html.includes('Собрать игру в баскетбол')) {
      fail('Russian basketball page is missing «собрать игру в баскетбол»');
    }
    if (!ruPage.html.includes('стритбол')) fail('Russian basketball page is missing «стритбол»');
    if (!ruPage.html.includes('FAQPage')) fail('Russian basketball page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('всемирное координированное время')) {
      fail('Russian basketball page does not expand UTC');
    }
    if (ruPage.html.includes('Подписанные на площадку видят')) {
      fail('Russian basketball page says followers see the lift area or seat count');
    }
    if (ruPage.html.includes('Пешая площадка')) fail('Russian basketball page still says «Пешая площадка»');
    if (!hasExactHref(ruPage.html, 'https://gameboard.live/basketball-scoreboard')) {
      fail('Russian basketball page does not link to GameBoard’s basketball scoreboard');
    }
    if (!ruPage.html.includes('бесплатное баскетбольное табло GameBoard')) {
      fail('Russian basketball page does not mention the GameBoard basketball scoreboard');
    }
    if (!hasExactHref(ruPage.html, 'https://gameboard.live/guides/how-to-keep-score-basketball')) {
      fail('Russian basketball page does not link to GameBoard’s basketball scorekeeping guide');
    }
    if (hasGameboardRuHref(ruPage.html)) {
      fail('Russian basketball page marks a GameBoard URL as Russian');
    }
    for (const needle of [
      'Наберитесь до десяти',
      'Четверо на площадке',
      'ещё до того, как кто-то вышел из дома',
      'Организатор не нужен',
      'перестают следить за чатом',
      'насколько вероятно, что люди придут',
      'кто будет?',
      'без общего чата',
      'следите за своей площадкой',
      'решайте, кого подвезти',
      'Смотрите вероятное число до выезда',
      'Меньше суеты. Больше вместе.',
    ]) {
      if (!ruPage.html.includes(needle)) fail(`Russian basketball page dropped “${needle}”`);
    }
    const ruHub = pages.get(`${SITE}/ru/activities/`);
    if (!ruHub || !ruHub.html.includes('>собрать игру в баскетбол</h3>')) {
      fail('Russian activities hub does not link with the anchor «собрать игру в баскетбол»');
    }
    for (const slug of ['football', 'hockey']) {
      const sibling = pages.get(`${SITE}/ru/activities/${slug}/`);
      if (!sibling || !sibling.html.includes('>собрать игру в баскетбол</h3>')) {
        fail(`Russian ${slug} page does not link with the anchor «собрать игру в баскетбол»`);
      }
    }
  }
}

function assertPickupFootball(pages) {
  const en = `${SITE}/en/activities/football/`;
  const ru = `${SITE}/ru/activities/football/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'Pickup football organiser for weekly 5-a-side · ToGethered') {
    fail(`football title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of ['pickup football', '5-a-side', 'telegram']) {
    if (!description.includes(needle)) fail(`English football meta description is missing “${needle}”`);
  }
  if (!enPage.html.includes('<strong>Pickup football</strong> is an informal game')) {
    fail('English football page does not define pickup football in the opening');
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English football page does not expand RSVP');
  }
  if (!enPage.html.includes('FAQPage')) fail('English football page has no FAQPage JSON-LD');
  if (!enPage.html.includes('WhatsApp is in plans')) {
    fail('English football page does not label WhatsApp as planned');
  }
  if (
    hasExactHref(enPage.html, 'https://gameboard.live/basketball-scoreboard') ||
    hasExactHref(enPage.html, 'https://gameboard.live/football-scoreboard')
  ) {
    fail('English football page links to a GameBoard scoreboard URL that does not exist for football');
  }
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/tools/pickup-game-message/',
    '/en/activities/',
  ]) {
    if (!enPage.html.includes(href)) fail(`English football page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>pickup football</h3>') || !hub.html.includes('/en/activities/football/')) {
    fail('English activities hub does not link to football with the anchor “pickup football”');
  }
  for (const slug of ['basketball', 'hockey']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>pickup football</h3>') || !sibling.html.includes('/en/activities/football/')) {
      fail(`English ${slug} page does not link to pickup football from Also in Field Games`);
    }
  }
  for (const home of [`${SITE}/`, `${SITE}/en/`]) {
    const page = pages.get(home);
    if (page && !page.html.includes('/en/activities/football/')) {
      fail(`${home} does not link to the pickup football guide`);
    }
  }
  const ruHome = pages.get(`${SITE}/ru/`);
  if (ruHome && !ruHome.html.includes('/ru/activities/football/')) {
    fail('Russian home does not link to the football guide');
  }
  const telegram = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (!telegram || !telegram.html.includes('>Pickup football</a>')) {
    fail('English telegram meetup guide does not link to pickup football');
  }
  const tool = pages.get(`${SITE}/en/tools/pickup-game-message/`);
  if (!tool || !tool.html.includes('>pickup football</a>')) {
    fail('English pickup game message tool does not link to pickup football');
  }
  if (ruPage) {
    if (!ruPage.html.includes('Дворовый футбол')) fail('Russian football page is missing «Дворовый футбол»');
    if (!ruPage.html.includes('мини-футбол')) fail('Russian football page is missing «мини-футбол»');
    if (!ruPage.html.includes('FAQPage')) fail('Russian football page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('>дворовый футбол</h3>') && !pages.get(`${SITE}/ru/activities/`)?.html.includes('>дворовый футбол</h3>')) {
      fail('Russian activities hub does not use the anchor «дворовый футбол»');
    }
  }
  const ruHub = pages.get(`${SITE}/ru/activities/`);
  if (!ruHub || !ruHub.html.includes('>дворовый футбол</h3>')) {
    fail('Russian activities hub does not link with the anchor «дворовый футбол»');
  }
}

function assertGroupHike(pages) {
  const en = `${SITE}/en/activities/hiking/`;
  const ru = `${SITE}/ru/activities/hiking/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'Organise a group hike: meeting point and lifts · ToGethered') {
    fail(`hiking title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of ['group hike', 'hiking group', 'telegram']) {
    if (!description.includes(needle)) fail(`English hiking meta description is missing “${needle}”`);
  }
  if (!enPage.html.includes('<strong>A group hike</strong> is a walk')) {
    fail('English hiking page does not define a group hike in the opening');
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English hiking page does not expand RSVP');
  }
  if (!enPage.html.includes('Coordinated Universal Time')) {
    fail('English hiking page does not expand UTC');
  }
  if (!enPage.html.includes('Saturday hike')) fail('English hiking page is missing the copyable message');
  if (!enPage.html.includes('not a safety or navigation tool')) {
    fail('English hiking page does not say ToGethered is not a safety or navigation tool');
  }
  if (!enPage.html.includes('FAQPage')) fail('English hiking page has no FAQPage JSON-LD');
  if (!enPage.html.includes('WhatsApp is in plans')) {
    fail('English hiking page does not label WhatsApp as planned');
  }
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/activities/',
    'https://weather.metoffice.gov.uk/specialist-forecasts/mountain',
    'https://www.thebmc.co.uk/en/hill-walking-safety',
    'https://www.nps.gov/articles/hiking-safety.htm',
    'https://meteoinfo.ru/',
  ]) {
    if (!enPage.html.includes(href)) fail(`English hiking page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>group hike planning</h3>') || !hub.html.includes('/en/activities/hiking/')) {
    fail('English activities hub does not link to hiking with the anchor “group hike planning”');
  }
  for (const slug of ['trail-running', 'climbing']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>group hike planning</h3>') || !sibling.html.includes('/en/activities/hiking/')) {
      fail(`English ${slug} page does not link to group hike planning from Also in Hiking / Outdoor`);
    }
  }
  const telegram = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (!telegram || !telegram.html.includes('>Group hike planning</a>')) {
    fail('English telegram meetup guide does not link to group hike planning');
  }
  if (canonicalOf(enPage.html) !== en) fail(`hiking canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian hiking canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.html.includes('Поход с друзьями')) fail('Russian hiking page is missing «Поход с друзьями»');
    if (!ruPage.html.includes('организовать поход с друзьями')) {
      fail('Russian hiking page is missing «организовать поход с друзьями»');
    }
    if (!ruPage.html.includes('собрать группу в поход') && !ruPage.html.includes('Собрать группу в поход')) {
      fail('Russian hiking page is missing «собрать группу в поход»');
    }
    if (!ruPage.html.includes('FAQPage')) fail('Russian hiking page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('не инструмент безопасности и не навигатор')) {
      fail('Russian hiking page does not say ToGethered is not a safety or navigation tool');
    }
    const ruHub = pages.get(`${SITE}/ru/activities/`);
    if (!ruHub || !ruHub.html.includes('>собрать группу в поход</h3>')) {
      fail('Russian activities hub does not link with the anchor «собрать группу в поход»');
    }
    for (const slug of ['trail-running', 'climbing']) {
      const sibling = pages.get(`${SITE}/ru/activities/${slug}/`);
      if (!sibling || !sibling.html.includes('>собрать группу в поход</h3>')) {
        fail(`Russian ${slug} page does not link with the anchor «собрать группу в поход»`);
      }
    }
    const ruTelegram = pages.get(`${SITE}/ru/guides/telegram-meetup-bot/`);
    if (!ruTelegram || !ruTelegram.html.includes('>Собрать группу в поход</a>')) {
      fail('Russian telegram meetup guide does not link to the hike guide');
    }
  }
}

function assertGroupGravel(pages) {
  const en = `${SITE}/en/activities/gravel-cycling/`;
  const ru = `${SITE}/ru/activities/gravel-cycling/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'Organise a group gravel ride: start point, route and lifts · ToGethered') {
    fail(`gravel title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of ['group gravel ride', 'telegram']) {
    if (!description.includes(needle)) fail(`English gravel meta description is missing “${needle}”`);
  }
  if (!enPage.html.includes('<strong>A group gravel ride</strong> is a ride')) {
    fail('English gravel page does not define a group gravel ride in the opening');
  }
  if (!enPage.html.includes('unpaved roads and tracks')) {
    fail('English gravel page does not define gravel riding');
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English gravel page does not expand RSVP');
  }
  if (!enPage.html.includes('Coordinated Universal Time')) {
    fail('English gravel page does not expand UTC');
  }
  if (!enPage.html.includes('Sunday gravel ride')) fail('English gravel page is missing the copyable message');
  if (!enPage.html.includes('not a safety or navigation tool')) {
    fail('English gravel page does not say ToGethered is not a safety or navigation tool');
  }
  if (enPage.html.includes('not built yet') || enPage.html.includes('planned, not live yet') || enPage.html.includes('People following the start see the area')) {
    fail('English gravel page mentions an unbuilt feature or claims followers see a lift area');
  }
  if (!enPage.html.includes('FAQPage')) fail('English gravel page has no FAQPage JSON-LD');
  if (!enPage.html.includes('WhatsApp is in plans')) {
    fail('English gravel page does not label WhatsApp as planned');
  }
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/activities/',
    '/en/activities/hiking/',
    'https://www.gov.uk/guidance/the-highway-code/rules-for-cyclists-59-to-82',
    'https://www.nhtsa.gov/road-safety/bicycle-safety',
    'https://www.metoffice.gov.uk/',
    'https://meteoinfo.ru/',
  ]) {
    if (!enPage.html.includes(href)) fail(`English gravel page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>group gravel ride planning</h3>') || !hub.html.includes('/en/activities/gravel-cycling/')) {
    fail('English activities hub does not link to gravel with the anchor “group gravel ride planning”');
  }
  for (const slug of ['cycling', 'mountain-biking']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>group gravel ride planning</h3>') || !sibling.html.includes('/en/activities/gravel-cycling/')) {
      fail(`English ${slug} page does not link to group gravel ride planning from Also in Cycling`);
    }
  }
  const telegram = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (!telegram || !telegram.html.includes('>Group gravel ride planning</a>')) {
    fail('English telegram meetup guide does not link to group gravel ride planning');
  }
  if (canonicalOf(enPage.html) !== en) fail(`gravel canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian gravel canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.html.includes('Групповой гравел-заезд')) fail('Russian gravel page is missing «Групповой гравел-заезд»');
    if (ruPage.html.includes('их ещё нет') || ruPage.html.includes('в планах, ещё не работают') || ruPage.html.includes('видят район и число мест') || ruPage.html.includes('доезжает до начала тропы')) {
      fail('Russian gravel page mentions an unbuilt feature, claims followers see a lift area, or uses the awkward hike line');
    }
    if (!ruPage.html.includes('собрать компанию на гравел') && !ruPage.html.includes('Собрать компанию на гравел')) {
      fail('Russian gravel page is missing «собрать компанию на гравел»');
    }
    if (!ruPage.html.includes('FAQPage')) fail('Russian gravel page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('не инструмент безопасности и не навигатор')) {
      fail('Russian gravel page does not say ToGethered is not a safety or navigation tool');
    }
    const ruHub = pages.get(`${SITE}/ru/activities/`);
    if (!ruHub || !ruHub.html.includes('>собрать компанию на гравел</h3>')) {
      fail('Russian activities hub does not link with the anchor «собрать компанию на гравел»');
    }
    for (const slug of ['cycling', 'mountain-biking']) {
      const sibling = pages.get(`${SITE}/ru/activities/${slug}/`);
      if (!sibling || !sibling.html.includes('>собрать компанию на гравел</h3>')) {
        fail(`Russian ${slug} page does not link with the anchor «собрать компанию на гравел»`);
      }
    }
    const ruTelegram = pages.get(`${SITE}/ru/guides/telegram-meetup-bot/`);
    if (!ruTelegram || !ruTelegram.html.includes('>Собрать компанию на гравел</a>')) {
      fail('Russian telegram meetup guide does not link to the gravel guide');
    }
  }
}

function assertTrailRunning(pages) {
  const en = `${SITE}/en/activities/trail-running/`;
  const ru = `${SITE}/ru/activities/trail-running/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'Organise a trail running group: loop, pace and lifts · ToGethered') {
    fail(`trail running title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of ['trail running group', 'telegram', 'no-drop']) {
    if (!description.includes(needle)) fail(`English trail running meta description is missing “${needle}”`);
  }
  if (!enPage.html.includes('<strong>A trail running group</strong> is a loose group')) {
    fail('English trail running page does not define a trail running group in the opening');
  }
  if (!enPage.html.includes('<strong>no-drop loop</strong>')) {
    fail('English trail running page does not define a no-drop loop in the opening');
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English trail running page does not expand RSVP');
  }
  if (!enPage.html.includes('Coordinated Universal Time')) {
    fail('English trail running page does not expand UTC');
  }
  if (!enPage.html.includes('GPS Exchange Format') || !enPage.html.includes('Global Positioning System')) {
    fail('English trail running page does not expand GPX and GPS');
  }
  if (!enPage.html.includes('Thursday trail run')) fail('English trail running page is missing the copyable message');
  if (!enPage.html.includes('not a safety or navigation tool')) {
    fail('English trail running page does not say ToGethered is not a safety or navigation tool');
  }
  if (!enPage.html.includes('does not run a scheduled reminder')) {
    fail('English trail running page claims a scheduled reminder or omits the limit');
  }
  if (enPage.html.includes('not built yet') || enPage.html.includes('planned, not live yet') || enPage.html.includes('People following the trailhead see the area')) {
    fail('English trail running page mentions an unbuilt feature or claims followers see a lift area');
  }
  if (!enPage.html.includes('FAQPage')) fail('English trail running page has no FAQPage JSON-LD');
  if (!enPage.html.includes('WhatsApp is in plans')) {
    fail('English trail running page does not label WhatsApp as planned');
  }
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/activities/',
    '/en/activities/hiking/',
    '/en/activities/gravel-cycling/',
    'https://t.me/ToGetheredBot',
    'https://www.gov.uk/government/publications/the-countryside-code/the-countryside-code-advice-for-countryside-visitors',
    'https://www.metoffice.gov.uk/',
    'https://weather.metoffice.gov.uk/specialist-forecasts/mountain',
    'https://www.nps.gov/articles/hiking-safety.htm',
    'https://meteoinfo.ru/',
  ]) {
    if (!enPage.html.includes(href)) fail(`English trail running page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>trail running group planning</h3>') || !hub.html.includes('/en/activities/trail-running/')) {
    fail('English activities hub does not link to trail running with the anchor “trail running group planning”');
  }
  for (const slug of ['hiking', 'climbing']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>trail running group planning</h3>') || !sibling.html.includes('/en/activities/trail-running/')) {
      fail(`English ${slug} page does not link to trail running group planning from Also in Hiking / Outdoor`);
    }
  }
  const gravel = pages.get(`${SITE}/en/activities/gravel-cycling/`);
  if (!gravel || !gravel.html.includes('/en/activities/trail-running/') || !gravel.html.includes('>trail running group</a>')) {
    fail('English gravel page does not link to the trail running group guide');
  }
  const telegram = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (!telegram || !telegram.html.includes('>Trail running group planning</a>')) {
    fail('English telegram meetup guide does not link to trail running group planning');
  }
  if (canonicalOf(enPage.html) !== en) fail(`trail running canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian trail running canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.html.includes('Трейлраннинг с компанией')) fail('Russian trail running page is missing «Трейлраннинг с компанией»');
    if (!ruPage.html.includes('собрать группу на трейлраннинг') && !ruPage.html.includes('Собрать группу на трейлраннинг')) {
      fail('Russian trail running page is missing «собрать группу на трейлраннинг»');
    }
    if (!ruPage.html.includes('Круг без отрыва')) fail('Russian trail running page does not define a no-drop loop');
    if (ruPage.html.includes('их ещё нет') || ruPage.html.includes('в планах, ещё не работают') || ruPage.html.includes('видят район и число мест')) {
      fail('Russian trail running page mentions an unbuilt feature or claims followers see a lift area');
    }
    if (!ruPage.html.includes('FAQPage')) fail('Russian trail running page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('не инструмент безопасности и не навигатор')) {
      fail('Russian trail running page does not say ToGethered is not a safety or navigation tool');
    }
    if (!ruPage.html.includes('по расписанию никого не будит')) {
      fail('Russian trail running page claims a scheduled reminder or omits the limit');
    }
    const ruHub = pages.get(`${SITE}/ru/activities/`);
    if (!ruHub || !ruHub.html.includes('>собрать группу на трейлраннинг</h3>')) {
      fail('Russian activities hub does not link with the anchor «собрать группу на трейлраннинг»');
    }
    for (const slug of ['hiking', 'climbing']) {
      const sibling = pages.get(`${SITE}/ru/activities/${slug}/`);
      if (!sibling || !sibling.html.includes('>собрать группу на трейлраннинг</h3>')) {
        fail(`Russian ${slug} page does not link with the anchor «собрать группу на трейлраннинг»`);
      }
    }
    const ruGravel = pages.get(`${SITE}/ru/activities/gravel-cycling/`);
    if (!ruGravel || !ruGravel.html.includes('/ru/activities/trail-running/') || !ruGravel.html.includes('>трейлраннинг с компанией</a>')) {
      fail('Russian gravel page does not link to the trail running guide');
    }
    const ruTelegram = pages.get(`${SITE}/ru/guides/telegram-meetup-bot/`);
    if (!ruTelegram || !ruTelegram.html.includes('>Собрать группу на трейлраннинг</a>')) {
      fail('Russian telegram meetup guide does not link to the trail running guide');
    }
  }
}

function assertPickupVolleyball(pages) {
  const en = `${SITE}/en/activities/volleyball/`;
  const ru = `${SITE}/ru/activities/volleyball/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'Organise a regular pickup volleyball group · ToGethered') {
    fail(`volleyball title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of ['pickup volleyball group', 'organise a regular pickup volleyball group', '4v4', '6v6']) {
    if (!description.includes(needle)) fail(`English volleyball meta description is missing “${needle}”`);
  }
  if (!enPage.html.includes('<strong>A recurring pickup volleyball group</strong> is a loose group')) {
    fail('English volleyball page does not define a recurring pickup volleyball group in the opening');
  }
  if (!enPage.html.includes('<strong>minimum-player threshold</strong>') || !enPage.html.includes('<strong>quorum</strong>')) {
    fail('English volleyball page does not define a minimum-player threshold / quorum in the opening');
  }
  if (!enPage.html.includes('four players per side') || !enPage.html.includes('six players per side')) {
    fail('English volleyball page does not expand 4v4 and 6v6');
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English volleyball page does not expand RSVP');
  }
  if (!enPage.html.includes('Coordinated Universal Time')) {
    fail('English volleyball page does not expand UTC');
  }
  if (!enPage.html.includes('Who’s in for Thursday?')) {
    fail('English volleyball page is missing the copyable message');
  }
  if (!enPage.html.includes('FAQPage')) fail('English volleyball page has no FAQPage JSON-LD');
  if (!enPage.html.includes('WhatsApp is in plans')) {
    fail('English volleyball page does not label WhatsApp as planned');
  }
  if (!enPage.html.includes('does not run a scheduled reminder')) {
    fail('English volleyball page claims a scheduled reminder or omits the limit');
  }
  if (!enPage.html.includes('GameBoard’s free live scoreboard')) {
    fail('English volleyball page does not mention GameBoard’s free live scoreboard');
  }
  if (hasExactHref(enPage.html, 'https://gameboard.live/volleyball-scoreboard')) {
    fail('English volleyball page links to the missing GameBoard volleyball scoreboard URL');
  }
  if (hasExactHref(enPage.html, 'https://gameboard.live/basketball-scoreboard')) {
    fail('English volleyball page links to the basketball scoreboard URL');
  }
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/tools/pickup-game-message/',
    '/en/activities/',
    '/en/activities/basketball/',
    '/en/activities/football/',
  ]) {
    if (!enPage.html.includes(href)) fail(`English volleyball page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>pickup volleyball group</h3>') || !hub.html.includes('/en/activities/volleyball/')) {
    fail('English activities hub does not link to volleyball with the anchor “pickup volleyball group”');
  }
  for (const slug of ['basketball', 'football', 'hockey']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>pickup volleyball group</h3>') || !sibling.html.includes('/en/activities/volleyball/')) {
      fail(`English ${slug} page does not link to pickup volleyball group from Also in Field Games`);
    }
  }
  for (const slug of ['basketball', 'football']) {
    const related = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!related || !related.html.includes('/en/activities/volleyball/')) {
      fail(`English ${slug} page does not link to the volleyball guide in the body`);
    }
  }
  const tool = pages.get(`${SITE}/en/tools/pickup-game-message/`);
  if (!tool || !tool.html.includes('>pickup volleyball</a>')) {
    fail('English pickup game message tool does not link to pickup volleyball');
  }
  if (canonicalOf(enPage.html) !== en) fail(`volleyball canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  const hreflang = hreflangOf(enPage.html);
  if (hreflang.en !== en || hreflang.ru !== ru || hreflang['x-default'] !== en) {
    fail(`English volleyball hreflang is ${JSON.stringify(hreflang)}`);
  }
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian volleyball canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.html.includes('Дворовый волейбол')) fail('Russian volleyball page is missing «Дворовый волейбол»');
    if (!ruPage.html.includes('кворум')) fail('Russian volleyball page does not define кворум');
    if (!ruPage.html.includes('FAQPage')) fail('Russian volleyball page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('всемирное координированное время')) {
      fail('Russian volleyball page does not expand UTC');
    }
    if (!ruPage.html.includes('по расписанию никого не будит')) {
      fail('Russian volleyball page claims a scheduled reminder or omits the limit');
    }
    if (!ruPage.html.includes('бесплатное живое табло GameBoard')) {
      fail('Russian volleyball page does not mention the GameBoard live scoreboard');
    }
    const ruHreflang = hreflangOf(ruPage.html);
    if (ruHreflang.en !== en || ruHreflang.ru !== ru || ruHreflang['x-default'] !== en) {
      fail(`Russian volleyball hreflang is ${JSON.stringify(ruHreflang)}`);
    }
    const ruHub = pages.get(`${SITE}/ru/activities/`);
    if (!ruHub || !ruHub.html.includes('>дворовый волейбол</h3>')) {
      fail('Russian activities hub does not link with the anchor «дворовый волейбол»');
    }
    for (const slug of ['basketball', 'football', 'hockey']) {
      const sibling = pages.get(`${SITE}/ru/activities/${slug}/`);
      if (!sibling || !sibling.html.includes('>дворовый волейбол</h3>')) {
        fail(`Russian ${slug} page does not link with the anchor «дворовый волейбол»`);
      }
    }
  }
}

function assertYogaGroup(pages) {
  const en = `${SITE}/en/activities/yoga/`;
  const ru = `${SITE}/ru/activities/yoga/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'Organise a regular self-organised yoga group · ToGethered') {
    fail(`yoga title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of [
    'how to organise a yoga group',
    'community yoga group',
    'regular yoga group',
  ]) {
    if (!description.includes(needle)) fail(`English yoga meta description is missing “${needle}”`);
  }
  if (!enPage.html.includes('<strong>A self-organised yoga group</strong> is a loose group')) {
    fail('English yoga page does not define a self-organised yoga group in the opening');
  }
  if (!enPage.html.includes('<strong>How to organise a yoga group</strong>')) {
    fail('English yoga page does not define how to organise a yoga group in the opening');
  }
  if (!enPage.html.includes('<strong>community yoga group</strong>')) {
    fail('English yoga page does not define a community yoga group in the opening');
  }
  if (!enPage.html.includes('<strong>regular yoga group</strong>')) {
    fail('English yoga page does not define a regular yoga group in the opening');
  }
  if (!enPage.html.includes('<strong>quorum</strong>')) {
    fail('English yoga page does not define a quorum in the opening');
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English yoga page does not expand RSVP');
  }
  if (!enPage.html.includes('Coordinated Universal Time')) {
    fail('English yoga page does not expand UTC');
  }
  if (!enPage.html.includes('Thursday yoga')) {
    fail('English yoga page is missing the copyable message');
  }
  if (!enPage.html.includes('FAQPage')) fail('English yoga page has no FAQPage JSON-LD');
  if (!enPage.html.includes('does not run a scheduled reminder')) {
    fail('English yoga page claims a scheduled reminder or omits the limit');
  }
  if (!enPage.html.includes('does not take payment')) {
    fail('English yoga page does not say the bot does not take payment');
  }
  if (/WhatsApp/i.test(enPage.html) || /\bAI\b/.test(enPage.html) || /coming soon/i.test(enPage.html)) {
    fail('English yoga page mentions WhatsApp, AI, or coming-soon wording');
  }
  if (!enPage.html.includes('Sneat Co.')) {
    fail('English yoga page is missing the Sneat Co. organisation name');
  }
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/activities/',
    '/en/activities/hiking/',
    '/en/activities/trail-running/',
    'https://t.me/ToGetheredBot',
  ]) {
    if (!enPage.html.includes(href)) fail(`English yoga page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>self-organised yoga group</h3>') || !hub.html.includes('/en/activities/yoga/')) {
    fail('English activities hub does not link to yoga with the anchor “self-organised yoga group”');
  }
  for (const slug of ['hiking', 'climbing', 'trail-running']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>self-organised yoga group</h3>') || !sibling.html.includes('/en/activities/yoga/')) {
      fail(`English ${slug} page does not link to self-organised yoga group from Also in Hiking / Outdoor`);
    }
  }
  const hiking = pages.get(`${SITE}/en/activities/hiking/`);
  if (!hiking || !hiking.html.includes('/en/activities/yoga/') || !hiking.html.includes('>self-organised yoga group</a>')) {
    fail('English hiking page does not link to the yoga guide in the body');
  }
  const trail = pages.get(`${SITE}/en/activities/trail-running/`);
  if (!trail || !trail.html.includes('/en/activities/yoga/') || !trail.html.includes('>self-organised yoga group</a>')) {
    fail('English trail running page does not link to the yoga guide in the body');
  }
  const telegram = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (!telegram || !telegram.html.includes('>Self-organised yoga group</a>')) {
    fail('English telegram meetup guide does not link to the yoga guide');
  }
  if (canonicalOf(enPage.html) !== en) fail(`yoga canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  const hreflang = hreflangOf(enPage.html);
  if (hreflang.en !== en || hreflang.ru !== ru || hreflang['x-default'] !== en) {
    fail(`English yoga hreflang is ${JSON.stringify(hreflang)}`);
  }
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian yoga canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.html.includes('Йога с компанией')) fail('Russian yoga page is missing «Йога с компанией»');
    if (!ruPage.html.includes('кворум')) fail('Russian yoga page does not define кворум');
    if (!ruPage.html.includes('FAQPage')) fail('Russian yoga page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('всемирное координированное время')) {
      fail('Russian yoga page does not expand UTC');
    }
    if (!ruPage.html.includes('по расписанию никого не будит')) {
      fail('Russian yoga page claims a scheduled reminder or omits the limit');
    }
    if (/WhatsApp/i.test(ruPage.html) || /coming soon/i.test(ruPage.html) || ruPage.html.includes('в планах')) {
      fail('Russian yoga page mentions WhatsApp, coming-soon, or planned-feature wording');
    }
    const ruHreflang = hreflangOf(ruPage.html);
    if (ruHreflang.en !== en || ruHreflang.ru !== ru || ruHreflang['x-default'] !== en) {
      fail(`Russian yoga hreflang is ${JSON.stringify(ruHreflang)}`);
    }
    const ruHub = pages.get(`${SITE}/ru/activities/`);
    if (!ruHub || !ruHub.html.includes('>собрать группу на йогу</h3>')) {
      fail('Russian activities hub does not link with the anchor «собрать группу на йогу»');
    }
    for (const slug of ['hiking', 'climbing', 'trail-running']) {
      const sibling = pages.get(`${SITE}/ru/activities/${slug}/`);
      if (!sibling || !sibling.html.includes('>собрать группу на йогу</h3>')) {
        fail(`Russian ${slug} page does not link with the anchor «собрать группу на йогу»`);
      }
    }
  }
}

function assertDanceGroup(pages) {
  const en = `${SITE}/en/activities/dance/`;
  const ru = `${SITE}/ru/activities/dance/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'Community dance classes: run a regular dance group · ToGethered') {
    fail(`dance title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of ['how to organise a dance group', 'community dance classes', 'regular social dance group']) {
    if (!description.includes(needle)) fail(`English dance meta description is missing “${needle}”`);
  }
  for (const [needle, label] of [
    ['<strong>A community dance group</strong> is a loose group', 'a community dance group'],
    ['<strong>Community dance classes</strong>', 'community dance classes'],
    ['<strong>How to organise a dance group</strong>', 'how to organise a dance group'],
    ['<strong>regular social dance group</strong>', 'a regular social dance group'],
    ['<strong>quorum</strong>', 'a quorum'],
  ]) {
    if (!enPage.html.includes(needle)) fail(`English dance page does not define ${label} in the opening`);
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English dance page does not expand RSVP');
  }
  if (!enPage.html.includes('Coordinated Universal Time')) fail('English dance page does not expand UTC');
  if (!enPage.html.includes('Wednesday dance night')) fail('English dance page is missing the copyable message');
  if (!enPage.html.includes('FAQPage')) fail('English dance page has no FAQPage JSON-LD');
  if (!enPage.html.includes('does not run a scheduled reminder')) {
    fail('English dance page claims a scheduled reminder or omits the limit');
  }
  if (!enPage.html.includes('does not take payment')) fail('English dance page does not say the bot does not take payment');
  if (!enPage.html.includes('does not pair dance partners')) {
    fail('English dance page does not say the bot does not pair dance partners');
  }
  if (/WhatsApp/i.test(enPage.html) || /\bAI\b/.test(enPage.html) || /coming soon/i.test(enPage.html)) {
    fail('English dance page mentions WhatsApp, AI, or coming-soon wording');
  }
  if (!enPage.html.includes('Sneat Co.')) fail('English dance page is missing the Sneat Co. organisation name');
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/activities/',
    '/en/activities/yoga/',
    'https://t.me/ToGetheredBot',
  ]) {
    if (!enPage.html.includes(href)) fail(`English dance page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>community dance group</h3>') || !hub.html.includes('/en/activities/dance/')) {
    fail('English activities hub does not link to dance with the anchor “community dance group”');
  }
  for (const slug of ['hiking', 'climbing', 'trail-running', 'yoga']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>community dance group</h3>')) {
      fail(`English ${slug} page does not link to community dance group from Also in Hiking / Outdoor`);
    }
  }
  const yoga = pages.get(`${SITE}/en/activities/yoga/`);
  if (!yoga || !yoga.html.includes('>community dance group</a>')) {
    fail('English yoga page does not link to the dance guide in the body');
  }
  const telegram = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (!telegram || !telegram.html.includes('>Community dance group</a>')) {
    fail('English telegram meetup guide does not link to the dance guide');
  }
  if (canonicalOf(enPage.html) !== en) fail(`dance canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  const hreflang = hreflangOf(enPage.html);
  if (hreflang.en !== en || hreflang.ru !== ru || hreflang['x-default'] !== en) {
    fail(`English dance hreflang is ${JSON.stringify(hreflang)}`);
  }
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian dance canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.html.includes('Танцы с компанией')) fail('Russian dance page is missing «Танцы с компанией»');
    if (!ruPage.html.includes('кворум')) fail('Russian dance page does not define кворум');
    if (!ruPage.html.includes('FAQPage')) fail('Russian dance page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('всемирное координированное время')) fail('Russian dance page does not expand UTC');
    if (!ruPage.html.includes('по расписанию никого не будит')) {
      fail('Russian dance page claims a scheduled reminder or omits the limit');
    }
    if (/WhatsApp/i.test(ruPage.html) || /coming soon/i.test(ruPage.html) || ruPage.html.includes('в планах')) {
      fail('Russian dance page mentions WhatsApp, coming-soon, or planned-feature wording');
    }
    const ruHreflang = hreflangOf(ruPage.html);
    if (ruHreflang.en !== en || ruHreflang.ru !== ru || ruHreflang['x-default'] !== en) {
      fail(`Russian dance hreflang is ${JSON.stringify(ruHreflang)}`);
    }
    const ruHub = pages.get(`${SITE}/ru/activities/`);
    if (!ruHub || !ruHub.html.includes('>собрать группу на танцы</h3>')) {
      fail('Russian activities hub does not link with the anchor «собрать группу на танцы»');
    }
    const ruYoga = pages.get(`${SITE}/ru/activities/yoga/`);
    if (!ruYoga || !ruYoga.html.includes('>танцы с компанией</a>')) {
      fail('Russian yoga page does not link to the dance guide in the body');
    }
  }
}


function assertRunningClub(pages) {
  const en = `${SITE}/en/activities/running/`;
  const ru = `${SITE}/ru/activities/running/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (enPage.title !== 'How to start a running club: a weekly social running group · ToGethered') {
    fail(`running title is ${enPage.title}`);
  }
  const description = descriptionOf(enPage.html).toLowerCase();
  for (const needle of ['how to start a running club', 'recurring running group', 'social running club']) {
    if (!description.includes(needle)) fail(`English running meta description is missing “${needle}”`);
  }
  for (const [needle, label] of [
    ['<strong>A social running club</strong> is a loose group', 'a social running club'],
    ['<strong>A recurring running group</strong>', 'a recurring running group'],
    ['<strong>How to start a running club</strong>', 'how to start a running club'],
    ['<strong>pace group</strong>', 'a pace group'],
    ['<strong>quorum</strong>', 'a quorum'],
  ]) {
    if (!enPage.html.includes(needle)) fail(`English running page does not define ${label} in the opening`);
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English running page does not expand RSVP');
  }
  if (!enPage.html.includes('Coordinated Universal Time')) fail('English running page does not expand UTC');
  if (!enPage.html.includes('Tuesday run — who’s in?')) fail('English running page is missing the copyable message');
  if (!enPage.html.includes('FAQPage')) fail('English running page has no FAQPage JSON-LD');
  if (!enPage.html.includes('does not run a scheduled reminder')) {
    fail('English running page claims a scheduled reminder or omits the limit');
  }
  if (!enPage.html.includes('/en/activities/trail-running/')) {
    fail('English running page does not link to the trail running guide');
  }
  if (/WhatsApp/i.test(enPage.html) || /\bAI\b/.test(enPage.html) || /coming soon/i.test(enPage.html) || /open[- ]source/i.test(enPage.html)) {
    fail('English running page mentions WhatsApp, AI, coming-soon, or open-source wording');
  }
  if (!enPage.html.includes('Sneat Co.')) fail('English running page is missing the Sneat Co. organisation name');
  for (const href of [
    '/en/how-it-works/',
    '/en/spots/',
    '/en/chat-bots/',
    '/en/guides/telegram-meetup-bot/',
    '/en/activities/',
    '/en/activities/hiking/',
    'https://t.me/ToGetheredBot',
  ]) {
    if (!enPage.html.includes(href)) fail(`English running page does not link to ${href}`);
  }
  const hub = pages.get(`${SITE}/en/activities/`);
  if (!hub || !hub.html.includes('>social running club</h3>') || !hub.html.includes('/en/activities/running/')) {
    fail('English activities hub does not link to running with the anchor “social running club”');
  }
  for (const slug of ['hiking', 'climbing', 'trail-running', 'yoga', 'dance']) {
    const sibling = pages.get(`${SITE}/en/activities/${slug}/`);
    if (!sibling || !sibling.html.includes('>social running club</h3>')) {
      fail(`English ${slug} page does not link to social running club from Also in Hiking / Outdoor`);
    }
  }
  const hiking = pages.get(`${SITE}/en/activities/hiking/`);
  if (!hiking || !hiking.html.includes('>social running club</a>')) {
    fail('English hiking page does not link to the running guide in the body');
  }
  const trail = pages.get(`${SITE}/en/activities/trail-running/`);
  if (!trail || !trail.html.includes('>social running club</a>')) {
    fail('English trail running page does not link to the running guide in the body');
  }
  const telegram = pages.get(`${SITE}/en/guides/telegram-meetup-bot/`);
  if (!telegram || !telegram.html.includes('>Social running club</a>')) {
    fail('English telegram meetup guide does not link to the running guide');
  }
  if (canonicalOf(enPage.html) !== en) fail(`running canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  const hreflang = hreflangOf(enPage.html);
  if (hreflang.en !== en || hreflang.ru !== ru || hreflang['x-default'] !== en) {
    fail(`English running hreflang is ${JSON.stringify(hreflang)}`);
  }
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian running canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.html.includes('Беговой клуб для своих')) fail('Russian running page is missing «Беговой клуб для своих»');
    if (!ruPage.html.includes('кворум')) fail('Russian running page does not define кворум');
    if (!ruPage.html.includes('FAQPage')) fail('Russian running page has no FAQPage JSON-LD');
    if (!ruPage.html.includes('всемирное координированное время')) fail('Russian running page does not expand UTC');
    if (!ruPage.html.includes('по расписанию никого не будит')) {
      fail('Russian running page claims a scheduled reminder or omits the limit');
    }
    if (/WhatsApp/i.test(ruPage.html) || /coming soon/i.test(ruPage.html) || ruPage.html.includes('в планах') || /открыт\S* исходн/i.test(ruPage.html)) {
      fail('Russian running page mentions WhatsApp, coming-soon, planned-feature, or open-source wording');
    }
    const ruHreflang = hreflangOf(ruPage.html);
    if (ruHreflang.en !== en || ruHreflang.ru !== ru || ruHreflang['x-default'] !== en) {
      fail(`Russian running hreflang is ${JSON.stringify(ruHreflang)}`);
    }
    const ruHub = pages.get(`${SITE}/ru/activities/`);
    if (!ruHub || !ruHub.html.includes('>создать беговой клуб</h3>')) {
      fail('Russian activities hub does not link with the anchor «создать беговой клуб»');
    }
    const ruHiking = pages.get(`${SITE}/ru/activities/hiking/`);
    if (!ruHiking || !ruHiking.html.includes('>бегового клуба для своих</a>')) {
      fail('Russian hiking page does not link to the running guide in the body');
    }
    const ruTrail = pages.get(`${SITE}/ru/activities/trail-running/`);
    if (!ruTrail || !ruTrail.html.includes('>беговой клуб для своих</a>')) {
      fail('Russian trail running page does not link to the running guide in the body');
    }
  }
}


function assertSpondComparison(pages) {
  const en = `${SITE}/en/compare/spond/`;
  const ru = `${SITE}/ru/compare/spond/`;
  const enPage = pages.get(en);
  const ruPage = pages.get(ru);
  if (!enPage) {
    fail(`${en} is missing from the sitemap`);
    return;
  }
  if (!ruPage) fail(`${ru} is missing from the sitemap`);
  if (!enPage.title.includes('ToGethered vs Spond')) fail(`Spond comparison title is ${enPage.title}`);
  const description = descriptionOf(enPage.html);
  if (!description.includes('ToGethered vs Spond')) fail('English Spond comparison meta description is missing “ToGethered vs Spond”');
  for (const [needle, label] of [
    ['<strong>Spond</strong> is a free app', 'Spond'],
    ['<strong>Spond Club</strong>', 'Spond Club'],
    ['<strong>ToGethered</strong> is a free', 'ToGethered'],
    ['<strong>pickup game</strong>', 'a pickup game'],
  ]) {
    if (!enPage.html.includes(needle)) fail(`English Spond comparison does not define ${label} in the opening`);
  }
  if (!enPage.html.includes('répondez s') || !enPage.html.includes('please reply')) {
    fail('English Spond comparison does not expand RSVP');
  }
  if (!enPage.html.includes('<table')) fail('English Spond comparison has no comparison table');
  if (!enPage.html.includes('FAQPage')) fail('English Spond comparison has no FAQPage JSON-LD');
  if (!enPage.html.includes('When Spond is the better choice')) fail('English Spond comparison does not say when Spond is the better choice');
  if (!enPage.html.includes('does not run a scheduled reminder')) {
    fail('English Spond comparison claims a scheduled reminder or omits the limit');
  }
  for (const src of ['https://www.spond.com/', 'https://help.spond.com/app/en/articles/118091-payments-costs-in-the-spond-app']) {
    if (!enPage.html.includes(src)) fail(`English Spond comparison does not cite ${src}`);
  }
  if (!enPage.html.includes('25 December 2026') || !enPage.html.includes('10 November 2026')) {
    fail('English Spond comparison is missing the dated Spond sources');
  }
  if (/WhatsApp/i.test(enPage.html) || /\bAI\b/.test(enPage.html) || /coming soon|waitlist sign|early access/i.test(enPage.html) || /open[- ]source/i.test(enPage.html)) {
    fail('English Spond comparison mentions WhatsApp, AI, not-ready, or open-source wording');
  }
  if (!enPage.html.includes('Sneat Co.')) fail('English Spond comparison is missing the Sneat Co. organisation name');
  for (const href of ['/en/how-it-works/', '/en/spots/', '/en/guides/telegram-meetup-bot/', '/en/activities/', 'https://t.me/ToGetheredBot']) {
    if (!enPage.html.includes(href)) fail(`English Spond comparison does not link to ${href}`);
  }
  if (!enPage.html.includes('/og/compare-spond.jpg')) fail('English Spond comparison does not use its own OG card');
  for (const from of ['/en/how-it-works/', '/en/guides/telegram-meetup-bot/', '/en/activities/football/']) {
    const page = pages.get(`${SITE}${from}`);
    if (!page || !page.html.includes('href="/en/compare/spond/"')) fail(`English ${from} does not link to /en/compare/spond/`);
  }
  if (canonicalOf(enPage.html) !== en) fail(`Spond comparison canonical is ${canonicalOf(enPage.html) || '(missing)'}`);
  const hreflang = hreflangOf(enPage.html);
  if (hreflang.en !== en || hreflang.ru !== ru || hreflang['x-default'] !== en) {
    fail(`English Spond comparison hreflang is ${JSON.stringify(hreflang)}`);
  }
  if (ruPage) {
    if (canonicalOf(ruPage.html) !== ru) fail(`Russian Spond comparison canonical is ${canonicalOf(ruPage.html) || '(missing)'}`);
    if (!ruPage.title.includes('ToGethered или Spond')) fail(`Russian Spond comparison title is ${ruPage.title}`);
    if (!ruPage.html.includes('<table')) fail('Russian Spond comparison has no comparison table');
    if (!ruPage.html.includes('FAQPage')) fail('Russian Spond comparison has no FAQPage JSON-LD');
    if (!ruPage.html.includes('Когда лучше выбрать Spond')) fail('Russian Spond comparison does not say when Spond is the better choice');
    if (!ruPage.html.includes('по расписанию никого не будит')) {
      fail('Russian Spond comparison claims a scheduled reminder or omits the limit');
    }
    if (!ruPage.html.includes('/og/ru/compare-spond.jpg')) fail('Russian Spond comparison does not use its own OG card');
    if (/WhatsApp/i.test(ruPage.html) || /coming soon/i.test(ruPage.html) || ruPage.html.includes('в планах') || /открыт\S* исходн/i.test(ruPage.html)) {
      fail('Russian Spond comparison mentions WhatsApp, not-ready, planned-feature, or open-source wording');
    }
    const ruHreflang = hreflangOf(ruPage.html);
    if (ruHreflang.en !== en || ruHreflang.ru !== ru || ruHreflang['x-default'] !== en) {
      fail(`Russian Spond comparison hreflang is ${JSON.stringify(ruHreflang)}`);
    }
    for (const from of ['/ru/how-it-works/', '/ru/guides/telegram-meetup-bot/', '/ru/activities/football/']) {
      const page = pages.get(`${SITE}${from}`);
      if (!page || !page.html.includes('href="/ru/compare/spond/"')) fail(`Russian ${from} does not link to /ru/compare/spond/`);
    }
  }
}

function assertGuideArticles(pages) {
  const expectedRoutes = new Set(Object.keys(GUIDE_PAGES));
  let guidePagesSeen = 0;

  for (const [loc, page] of pages) {
    const route = routeKey(loc);
    const expected = GUIDE_PAGES[route]?.[pageLocale(loc)];
    let nodes;
    try {
      nodes = jsonLdNodes(page.html);
    } catch (error) {
      fail(`${loc} ${error instanceof Error ? error.message : error}`);
      continue;
    }
    const articles = nodes.filter(isArticle);
    if (!expected) {
      if (articles.length) fail(`${loc} has an Article JSON-LD node but is not an opted-in guide`);
      continue;
    }
    guidePagesSeen += 1;
    if (articles.length !== 1) {
      fail(`${loc} should have exactly one Article JSON-LD node, found ${articles.length}`);
      continue;
    }
    const article = articles[0];
    if (!isIso8601(article.datePublished) || !isIso8601(article.dateModified)) {
      fail(`${loc} Article dates are not ISO 8601 instants (datePublished=${article.datePublished}, dateModified=${article.dateModified})`);
    } else if (Date.parse(article.datePublished) > Date.parse(article.dateModified)) {
      fail(`${loc} datePublished ${article.datePublished} is after dateModified ${article.dateModified}`);
    }
    if (article.datePublished !== expected.datePublished || article.dateModified !== expected.dateModified) {
      fail(`${loc} Article dates ${article.datePublished} / ${article.dateModified} do not match guide-pages.mjs`);
    }
    const publishedMeta = metaProperty(page.html, 'article:published_time');
    const modifiedMeta = metaProperty(page.html, 'article:modified_time');
    if (publishedMeta !== expected.datePublished) {
      fail(`${loc} article:published_time is ${publishedMeta || '(missing)'}`);
    }
    if (modifiedMeta !== expected.dateModified) {
      fail(`${loc} article:modified_time is ${modifiedMeta || '(missing)'}`);
    }
  }

  const expectedCount = expectedRoutes.size * 2; // en + ru
  if (guidePagesSeen !== expectedCount) {
    fail(`expected ${expectedCount} opted-in guide pages in the sitemap, found ${guidePagesSeen}`);
  }
}


async function withWrangler(check) {
  const state = await mkdtemp(path.join(tmpdir(), 'togethered-wrangler-'));
  const child = spawn(
    'pnpm',
    [
      'exec',
      'wrangler',
      'dev',
      '--config',
      'wrangler.jsonc',
      '--local',
      '--ip',
      '127.0.0.1',
      '--port',
      String(PORT),
      '--inspector-port',
      '0',
      '--show-interactive-dev-session',
      'false',
      '--persist-to',
      state,
      '--log-level',
      'error',
    ],
    { cwd: root, stdio: ['ignore', 'pipe', 'pipe'], env: { ...process.env, CI: '1' } },
  );
  let logs = '';
  const collect = (chunk) => {
    logs += chunk.toString();
    if (logs.length > 20_000) logs = logs.slice(-20_000);
  };
  child.stdout?.on('data', collect);
  child.stderr?.on('data', collect);

  const deadline = Date.now() + 45_000;
  let ready = false;
  while (Date.now() < deadline) {
    if (child.exitCode !== null) break;
    try {
      const probe = await fetch(`${ORIGIN}/robots.txt`);
      if (probe.ok) {
        ready = true;
        break;
      }
    } catch {
      // wrangler is still booting
    }
    await new Promise((resolve) => setTimeout(resolve, 250));
  }
  if (!ready) {
    fail(`wrangler dev did not become ready\n${logs}`);
  } else {
    try {
      await check();
    } catch (error) {
      fail(error instanceof Error ? error.stack ?? error.message : String(error));
    }
  }
  child.kill('SIGTERM');
  await new Promise((resolve) => {
    const timer = setTimeout(() => {
      child.kill('SIGKILL');
      resolve();
    }, 5_000);
    child.on('exit', () => {
      clearTimeout(timer);
      resolve();
    });
  });
  await rm(state, { recursive: true, force: true });
}

async function assertRouting() {
  const marketingHome = await readFile(path.join(dist, 'index.html'));
  const landingPath = path.join(dist, 'landing.html');
  const shellHtml =
    '<!doctype html><html lang="en"><head><meta charset="utf-8"><title>togethered-app</title><base href="/"></head><body><togethered-root></togethered-root></body></html>';
  await writeFile(landingPath, marketingHome);
  await writeFile(path.join(dist, 'index.html'), shellHtml);
  await writeFile(path.join(dist, 'app-shell.html'), shellHtml);

  const navigate = { 'Sec-Fetch-Mode': 'navigate' };
  const get = (pathname, headers = navigate) => fetch(`${ORIGIN}${pathname}`, { headers, redirect: 'manual' });

  try {
    await withWrangler(async () => {
      const unknown = await get('/does-not-exist-seo-audit/');
      const unknownBody = await unknown.text();
      if (unknown.status !== 404) fail(`GET /does-not-exist-seo-audit/ → ${unknown.status}, expected 404`);
      if (unknownBody.includes('<togethered-root>')) fail('unknown path served the Angular shell');
      if (!unknownBody.includes("Nobody's at this spot") && !unknownBody.includes('Nobody&#39;s at this spot')) {
        fail('unknown path did not serve the helpful 404 page');
      }

      const asset = await fetch(`${ORIGIN}/does-not-exist-seo-audit/`, { redirect: 'manual' });
      if (asset.status !== 404) fail(`non-navigation GET /does-not-exist-seo-audit/ → ${asset.status}, expected 404`);

      const russian = await get('/ru/does-not-exist-seo-audit/');
      const russianBody = await russian.text();
      if (russian.status !== 404) fail(`GET /ru/does-not-exist-seo-audit/ → ${russian.status}, expected 404`);
      if (!russianBody.includes('На этом месте никого')) fail('a miss under /ru/ did not serve the Russian 404');

      const llms = await get('/llms.txt');
      if (llms.status !== 200) fail(`GET /llms.txt → ${llms.status}, expected 200`);
      const llmsBody = await llms.text();
      if (!llmsBody.includes('Telegram') || llmsBody.includes('<togethered-root>')) {
        fail('/llms.txt is not the published file');
      }

      const sitemap = await get('/sitemap.xml');
      const location = sitemap.headers.get('location') ?? '';
      if (sitemap.status !== 301 || !location.endsWith('/sitemap-index.xml')) {
        fail(`GET /sitemap.xml → ${sitemap.status} location ${location}, expected 301 to /sitemap-index.xml`);
      }

      const home = await fetch(`${ORIGIN}/`, { headers: navigate });
      const homeBody = await home.text();
      if (home.status !== 200 || homeBody.includes('<togethered-root>') || !homeBody.includes('Recurring meetups')) {
        fail(`GET / → ${home.status}, expected the marketing home`);
      }
      if (/noindex/i.test(home.headers.get('x-robots-tag') ?? '')) fail('marketing home sends X-Robots-Tag noindex');

      const activities = await get('/en/activities/');
      const activitiesBody = await activities.text();
      if (activities.status !== 200 || !activitiesBody.includes('Pickup games, outdoor sessions and hobby meetups')) {
        fail(`GET /en/activities/ → ${activities.status}, expected the marketing page`);
      }
      if (/noindex/i.test(activities.headers.get('x-robots-tag') ?? '')) fail('/en/activities/ sends noindex');

      const night = await get('/nights/smoke-spot/2026-08-15');
      const nightBody = await night.text();
      if (night.status !== 200 || !nightBody.includes('<togethered-root>')) {
        fail(`GET /nights/smoke-spot/2026-08-15 → ${night.status}, expected the app shell`);
      }
      if (/noindex/i.test(night.headers.get('x-robots-tag') ?? '') || /name="robots"[^>]*noindex/i.test(nightBody)) {
        fail('public night link is noindex');
      }
      const nightMiss = await get('/nights/only-one-segment');
      if (nightMiss.status !== 404) fail(`GET /nights/only-one-segment → ${nightMiss.status}, expected 404`);

      const privatePaths = ['/login', '/login/', '/my', '/signed-out', '/sign-in-from-email-link', '/sso', '/sso/callback', '/space/family/example', '/spaces/example/settings/sso'];
      for (const pathname of privatePaths) {
        const response = await get(pathname);
        const body = await response.text();
        const robots = response.headers.get('x-robots-tag') ?? '';
        if (response.status !== 200 || !body.includes('<togethered-root>')) {
          fail(`GET ${pathname} → ${response.status}, expected the app shell`);
          continue;
        }
        if (!/noindex/i.test(robots)) fail(`GET ${pathname} is missing X-Robots-Tag: noindex`);
        if (!/name="robots"[^>]*content="noindex"/i.test(body)) fail(`GET ${pathname} shell is missing meta robots noindex`);
        if (!/same-origin-allow-popups/i.test(response.headers.get('cross-origin-opener-policy') ?? '')) {
          fail(`GET ${pathname} is missing Cross-Origin-Opener-Policy`);
        }
      }

      const rawShell = await get('/app-shell');
      const rawShellBody = await rawShell.text();
      if (rawShell.status !== 200 || !rawShellBody.includes('<togethered-root>')) {
        fail(`GET /app-shell → ${rawShell.status}, expected the shell file`);
      }
      if (!/noindex/i.test(rawShell.headers.get('x-robots-tag') ?? '')) {
        fail('GET /app-shell is missing X-Robots-Tag: noindex');
      }

      const robots = await get('/robots.txt');
      const robotsBody = await robots.text();
      if (/disallow:\s*\/login/i.test(robotsBody)) fail('robots.txt disallows /login');
    });
  } finally {
    await writeFile(path.join(dist, 'index.html'), marketingHome);
    await rm(landingPath, { force: true });
    await rm(path.join(dist, 'app-shell.html'), { force: true });
  }
}

const buildCode = await run('pnpm', ['exec', 'astro', 'build']);
if (buildCode !== 0) process.exit(buildCode);
const localeCode = await run('node', ['scripts/locale-404.mjs']);
if (localeCode !== 0) process.exit(localeCode);

await assertBuiltPages();
await assertRouting();

if (failures.length) {
  console.error(`\nSEO contract failed (${failures.length}):`);
  for (const failure of failures) console.error(`  - ${failure}`);
  process.exit(1);
}
console.log('SEO contract OK.');
