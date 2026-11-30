/**
 * Plain text for the recurring board-game night checklist.
 *
 * Side-effect free and browser-safe: no fetch, no storage, no cookies, no URL
 * writes, and no analytics. The page renders these sections in HTML (so the
 * list still prints with JavaScript off) and calls checklistText() when the
 * reader copies the list. Tick persistence lives in the page, not here.
 */

/** @typedef {'en' | 'ru'} Locale */

/**
 * @typedef {object} ChecklistItem
 * @property {string} id
 * @property {string} label
 */

/**
 * @typedef {object} ChecklistSection
 * @property {string} id
 * @property {string} heading
 * @property {string} text
 * @property {ChecklistItem[]} items
 */

/** @type {const} */
export const SECTION_IDS = ['slot', 'headcount', 'backup', 'brings', 'rules', 'close'];

const COPY = {
  en: {
    title: 'Board game night checklist',
    sections: {
      slot: {
        heading: 'A stable slot',
        text: 'A stable slot is the same night and the same place. Weekly is the usual rhythm; every fortnight works when diaries are tight. The point is that nobody renegotiates the calendar each week.',
        items: [
          { id: 'same-night', label: 'The same night each week, or the same night every fortnight' },
          { id: 'same-place', label: 'The same place the group can return to' },
          { id: 'start-time', label: 'A start time people already know' },
        ],
      },
      headcount: {
        heading: 'A small turnout and a large one',
        text: 'A table is one group playing one game. Plan a small turnout as one table, and a large turnout as a second table: a second group playing another game, not extra chairs pulled up to the first.',
        items: [
          { id: 'small-turnout', label: 'A plan for a small turnout: one table' },
          { id: 'second-table', label: 'A plan for a large turnout: a second table' },
          { id: 'second-table-space', label: 'Chairs and table space if that second table forms' },
        ],
      },
      backup: {
        heading: 'A backup game for a low turnout',
        text: 'A backup game is a shorter game that still works when only a few people arrive. A quiet night can still be a games night.',
        items: [
          { id: 'backup-game', label: 'A backup game that still works with a few people' },
          { id: 'main-game', label: 'The main game, for the night when enough people come' },
        ],
      },
      brings: {
        heading: 'Who brings the games and the snacks',
        text: 'Agree who brings which games, and who brings snacks and drinks, before the night. That matters more when a box is large, or when you meet away from the person who owns the games.',
        items: [
          { id: 'who-games', label: 'Who brings which games' },
          { id: 'who-snacks', label: 'Who brings snacks and drinks' },
          { id: 'who-hosts', label: 'Who is hosting, if the place rotates' },
        ],
      },
      rules: {
        heading: 'House rules and teach time',
        text: 'House rules are the table’s own agreements, such as how long a turn may run. Teach time is time set aside to explain a game before you play it, with a cut-off so the explanation does not take the evening.',
        items: [
          { id: 'house-rules', label: 'House rules written down, including how long a turn may run' },
          { id: 'teach-time', label: 'Time set aside to teach a new game before you start' },
          { id: 'teach-cutoff', label: 'A cut-off so teaching does not take the whole night' },
        ],
      },
      close: {
        heading: 'Close the night with the next date',
        text: 'Before anyone leaves, agree the next date. That single habit is what keeps a games night recurring.',
        items: [
          { id: 'next-date', label: 'The next date agreed before people leave' },
          { id: 'next-brings', label: 'Who brings which games next time' },
          { id: 'leave-tidy', label: 'The place left as you found it' },
        ],
      },
    },
  },
  ru: {
    title: 'Чеклист для регулярного вечера настолок',
    sections: {
      slot: {
        heading: 'Постоянный слот',
        text: 'Постоянный слот — один и тот же вечер и одно и то же место. Обычно играют каждую неделю; раз в две недели тоже работает, если расписания тугие. Смысл в том, чтобы не пересобирать календарь каждую неделю.',
        items: [
          { id: 'same-night', label: 'Один и тот же день: каждую неделю или раз в две недели' },
          { id: 'same-place', label: 'Одно и то же место, куда компания возвращается' },
          { id: 'start-time', label: 'Время начала, которое все уже знают' },
        ],
      },
      headcount: {
        heading: 'Маленький состав и большой',
        text: 'Игровой стол — это одна группа, которая играет в одну игру. Маленькая явка — это один стол. Большая может означать второй стол: вторая компания играет в другую игру, а не лишние стулья у первого стола.',
        items: [
          { id: 'small-turnout', label: 'План на маленькую явку: один игровой стол' },
          { id: 'second-table', label: 'План на большую явку: второй стол' },
          { id: 'second-table-space', label: 'Стулья и место, если второй стол соберётся' },
        ],
      },
      backup: {
        heading: 'Запасная игра, если пришло мало',
        text: 'Запасная игра — короткая игра, которая всё ещё идёт, когда пришло всего несколько человек. Тихий вечер тоже может быть вечером настолок.',
        items: [
          { id: 'backup-game', label: 'Запасная игра, которая идёт и при малом составе' },
          { id: 'main-game', label: 'Основная игра — на вечер, когда людей достаточно' },
        ],
      },
      brings: {
        heading: 'Кто приносит игры и угощение',
        text: 'До вечера стоит договориться, кто какую игру везёт и кто берёт угощение и напитки. Это важнее, когда коробка большая или компания играет не дома у того, чья это игра.',
        items: [
          { id: 'who-games', label: 'Кто какую игру приносит' },
          { id: 'who-snacks', label: 'Кто приносит угощение и напитки' },
          { id: 'who-hosts', label: 'Кто принимает у себя, если место чередуется' },
        ],
      },
      rules: {
        heading: 'Правила стола и время на объяснение',
        text: 'Правила стола — договорённости этой компании, например сколько может длиться ход. Время на объяснение — пауза, чтобы разобрать игру до партии, с границей, чтобы объяснение не съело весь вечер.',
        items: [
          { id: 'house-rules', label: 'Правила стола записаны, в том числе сколько длится ход' },
          { id: 'teach-time', label: 'Есть время объяснить новую игру до старта' },
          { id: 'teach-cutoff', label: 'Есть граница, после которой объяснение не съедает вечер' },
        ],
      },
      close: {
        heading: 'Закрыть вечер следующей датой',
        text: 'Прежде чем все разойдутся, следующая дата уже названа. Именно эта привычка делает вечер регулярным.',
        items: [
          { id: 'next-date', label: 'Следующая дата названа до того, как люди разошлись' },
          { id: 'next-brings', label: 'Кто что приносит в следующий раз' },
          { id: 'leave-tidy', label: 'Место оставлено таким, каким его нашли' },
        ],
      },
    },
  },
};

/**
 * @param {string} locale
 * @returns {Locale}
 */
function normalizeLocale(locale) {
  return locale === 'ru' ? 'ru' : 'en';
}

/**
 * @param {string} locale
 * @returns {ChecklistSection[]}
 */
export function sectionsFor(locale) {
  const copy = COPY[normalizeLocale(locale)];
  return SECTION_IDS.map((id) => ({ id, ...copy.sections[id] }));
}

/**
 * Plain-text checklist. Checked ids render as [x]; everything else as [ ].
 * Unknown ids are ignored.
 *
 * @param {string} locale
 * @param {Iterable<string>} [checkedIds]
 * @returns {string}
 */
export function checklistText(locale, checkedIds = []) {
  const checked = new Set(checkedIds);
  const copy = COPY[normalizeLocale(locale)];
  const lines = [copy.title, ''];
  for (const id of SECTION_IDS) {
    const section = copy.sections[id];
    lines.push(section.heading);
    for (const item of section.items) {
      lines.push(`${checked.has(item.id) ? '[x]' : '[ ]'} ${item.label}`);
    }
    lines.push('');
  }
  return `${lines.join('\n').trim()}\n`;
}

/**
 * HowTo steps whose text is the visible section sentence plus the item labels.
 *
 * @param {string} locale
 * @returns {{ name: string, text: string }[]}
 */
export function howToSteps(locale) {
  return sectionsFor(locale).map((section) => ({
    name: section.heading,
    text: `${section.text} ${section.items.map((item) => item.label).join('. ')}.`,
  }));
}
