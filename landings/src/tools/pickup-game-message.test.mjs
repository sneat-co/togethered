import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import test from 'node:test';
import {
  VARIANTS,
  buildMessage,
  buildMessages,
  defaultInput,
  normalizeInput,
  shortfall,
} from './pickup-game-message.mjs';

const sourcePath = fileURLToPath(new URL('./pickup-game-message.mjs', import.meta.url));
const source = readFileSync(sourcePath, 'utf8');

test('default English first call is a usable football group message', () => {
  const text = buildMessage(defaultInput('en'), 'first-call', 'en');
  assert.match(text, /Football this Saturday at 18:00 at the usual pitch/);
  assert.match(text, /at least 10 players \(up to 14\)/);
  assert.match(text, /Bring a ball and a light or dark shirt/);
  assert.match(text, /Who's in\? Please reply IN \/ MAYBE \/ OUT/);
});

test('default English reminder is the day before', () => {
  const text = buildMessage(defaultInput('en'), 'reminder', 'en');
  assert.match(text, /^Reminder: football tomorrow \(Saturday\) at 18:00 at the usual pitch/);
  assert.match(text, /We still need at least 10 to play \(up to 14\)/);
});

test('short variant uses the computed shortfall', () => {
  const input = defaultInput('en');
  assert.equal(shortfall(normalizeInput(input)), 2);
  const text = buildMessage(input, 'short', 'en');
  assert.match(text, /We're short for football this Saturday at 18:00 at the usual pitch/);
  assert.match(text, /We have 8 so far and need 2 more to reach the minimum of 10/);
});

test('game is on and game is off variants', () => {
  const on = buildMessage(defaultInput('en'), 'game-on', 'en');
  const off = buildMessage(defaultInput('en'), 'game-off', 'en');
  assert.match(on, /^Game is on: football this Saturday at 18:00 at the usual pitch/);
  assert.match(on, /the minimum was 10/);
  assert.match(off, /^Game is off: football this Saturday at 18:00 at the usual pitch is cancelled/);
  assert.match(off, /did not reach the minimum of 10/);
});

test('optional max and bring are omitted when empty', () => {
  const input = { ...defaultInput('en'), maxPlayers: '', bring: '  ' };
  const text = buildMessage(input, 'first-call', 'en');
  assert.match(text, /Looking for at least 10 players\./);
  assert.doesNotMatch(text, /up to/);
  assert.doesNotMatch(text, /Bring /);
});

test('place already starting with at is not doubled', () => {
  const text = buildMessage({ ...defaultInput('en'), place: 'at Riverside Park courts' }, 'first-call', 'en');
  assert.match(text, /at Riverside Park courts/);
  assert.doesNotMatch(text, /at at /);
});

test('buildMessages returns every variant', () => {
  const messages = buildMessages(defaultInput('en'), 'en');
  assert.deepEqual(Object.keys(messages), VARIANTS);
  for (const variant of VARIANTS) {
    assert.ok(messages[variant].length > 20, variant);
  }
});

test('default Russian first call is natural and grammatically declined', () => {
  const text = buildMessage(defaultInput('ru'), 'first-call', 'ru');
  assert.match(text, /Футбол в эту субботу в 18:00 на обычном поле/);
  assert.match(text, /Нужно минимум 10 игроков \(не больше 14\)/);
  assert.match(text, /Возьмите мяч и светлую или тёмную футболку/);
  assert.match(text, /напишите «буду» \/ «может быть» \/ «не смогу»/i);
  assert.doesNotMatch(text, /в эту суббота/);
});

test('Russian short and off variants', () => {
  const short = buildMessage(defaultInput('ru'), 'short', 'ru');
  const off = buildMessage(defaultInput('ru'), 'game-off', 'ru');
  assert.match(short, /Не хватает людей на футбол в эту субботу/);
  assert.match(short, /Сейчас 8, нужно ещё 2, чтобы набрать минимум 10/);
  assert.match(off, /Игра не состоится: футбол в эту субботу/);
});

test('source stays local and does not persist or transmit input', () => {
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
