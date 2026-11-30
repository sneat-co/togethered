import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import { SECTION_IDS, checklistText, howToSteps, sectionsFor } from './game-night-checklist.mjs';

const sourcePath = fileURLToPath(new URL('./game-night-checklist.mjs', import.meta.url));
const source = readFileSync(sourcePath, 'utf8');
const pagePath = fileURLToPath(
  new URL('../pages/[locale]/tools/game-night-checklist.astro', import.meta.url),
);
const pageSource = readFileSync(pagePath, 'utf8');
const cssPath = fileURLToPath(new URL('../styles/global.css', import.meta.url));
const css = readFileSync(cssPath, 'utf8');

function itemIds(locale) {
  return sectionsFor(locale).flatMap((section) => section.items.map((item) => item.id));
}

test('english checklist covers a recurring night, not a one-off party', () => {
  const text = checklistText('en');
  assert.match(text, /Board game night checklist/);
  assert.match(text, /same night each week/i);
  assert.match(text, /same place the group can return to/i);
  assert.match(text, /small turnout: one table/i);
  assert.match(text, /large turnout: a second table/i);
  assert.match(text, /backup game that still works/i);
  assert.match(text, /Who brings which games/);
  assert.match(text, /snacks and drinks/i);
  assert.match(text, /House rules written down/i);
  assert.match(text, /teach a new game/i);
  assert.match(text, /next date agreed before people leave/i);
  assert.doesNotMatch(text, /balloon|playlist|invitation|decoration/i);
});

test('russian checklist covers the same jobs in Russian', () => {
  const text = checklistText('ru');
  assert.match(text, /Чеклист для регулярного вечера настолок/);
  assert.match(text, /Один и тот же день/);
  assert.match(text, /Одно и то же место/);
  assert.match(text, /маленькую явку/);
  assert.match(text, /второй стол/);
  assert.match(text, /Запасная игра/);
  assert.match(text, /Кто какую игру приносит/);
  assert.match(text, /угощение и напитки/);
  assert.match(text, /Правила стола записаны/);
  assert.match(text, /объяснить новую игру/);
  assert.match(text, /Следующая дата названа/);
  assert.doesNotMatch(text, /\b(checklist|backup|snack|turnout|house rules|teach time|headcount)\b/i);
  assert.doesNotMatch(text, /в эту суббота|который можно распечатать чеклист/);
});

test('both locales share section and item ids', () => {
  assert.deepEqual(
    sectionsFor('en').map((section) => section.id),
    [...SECTION_IDS],
  );
  assert.deepEqual(
    sectionsFor('ru').map((section) => section.id),
    [...SECTION_IDS],
  );
  assert.deepEqual(itemIds('en'), itemIds('ru'));
  assert.equal(new Set(itemIds('en')).size, itemIds('en').length);
});

test('checked ids mark only known items', () => {
  const text = checklistText('en', ['same-night', 'next-date', 'not-a-real-item']);
  assert.match(text, /\[x\] The same night each week/);
  assert.match(text, /\[x\] The next date agreed before people leave/);
  assert.match(text, /\[ \] The same place the group can return to/);
  assert.doesNotMatch(text, /not-a-real-item/);
});

test('how-to steps repeat the visible section text', () => {
  const steps = howToSteps('en');
  assert.equal(steps.length, SECTION_IDS.length);
  assert.equal(steps[0].name, 'A stable slot');
  assert.match(steps[0].text, /same night and the same place/);
  assert.match(steps[2].text, /backup game is a shorter game/);
  assert.match(steps[5].text, /agree the next date/i);
});

test('module stays local and does not persist or transmit input', () => {
  const forbidden = [
    'fetch(',
    'XMLHttpRequest',
    'sendBeacon',
    'localStorage',
    'sessionStorage',
    'document.cookie',
    'indexedDB',
    'gtag(',
    'dataLayer',
    'location.assign',
    'location.href',
    'history.pushState',
    'history.replaceState',
    'URLSearchParams',
  ];
  for (const token of forbidden) {
    assert.equal(source.includes(token), false, `module must not contain ${token}`);
  }
});

test('page keeps ticks in the browser and does not claim unshipped features', () => {
  assert.match(pageSource, /localStorage/);
  assert.match(pageSource, /data-game-night-checklist/);
  assert.match(pageSource, /BreadcrumbList/);
  assert.match(pageSource, /'@type': 'WebPage'/);
  assert.match(pageSource, /'@type': 'HowTo'/);
  assert.match(pageSource, /Dungeons &amp; Dragons/);
  assert.match(pageSource, /spot-day/);
  assert.doesNotMatch(pageSource, /fetch\(/);
  assert.doesNotMatch(pageSource, /gtag\(/);
  assert.doesNotMatch(pageSource, /WhatsApp/);
  assert.doesNotMatch(pageSource, /open[\s-]?source/i);
  assert.doesNotMatch(pageSource, /\b(AI|reminder|reminders|reserved seat)\b/);
});

test('print rules hide the site chrome on this page only', () => {
  assert.match(css, /@media print/);
  assert.match(css, /body:has\(\.game-night-checklist\)/);
  assert.match(css, /\.game-night-checklist/);
});
