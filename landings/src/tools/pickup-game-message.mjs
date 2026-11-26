/**
 * Pure pickup-game message templates.
 *
 * This module must stay side-effect free and browser-safe: no fetch, no
 * storage, no cookies, no URL writes, and no analytics. The landing page
 * renders a static default in HTML (so the tool works with JavaScript off)
 * and re-runs these functions in the browser when the form changes.
 */

/** @typedef {'en' | 'ru'} Locale */
/** @typedef {'first-call' | 'reminder' | 'short' | 'game-on' | 'game-off'} Variant */

/** @type {Variant[]} */
export const VARIANTS = ['first-call', 'reminder', 'short', 'game-on', 'game-off'];

export const WEEKDAY_ORDER = [
  'monday',
  'tuesday',
  'wednesday',
  'thursday',
  'friday',
  'saturday',
  'sunday',
];

export const WEEKDAY_LABELS = {
  en: {
    monday: 'Monday',
    tuesday: 'Tuesday',
    wednesday: 'Wednesday',
    thursday: 'Thursday',
    friday: 'Friday',
    saturday: 'Saturday',
    sunday: 'Sunday',
  },
  ru: {
    monday: 'понедельник',
    tuesday: 'вторник',
    wednesday: 'среда',
    thursday: 'четверг',
    friday: 'пятница',
    saturday: 'суббота',
    sunday: 'воскресенье',
  },
};

/** Russian "this <weekday>" with the correct gender and accusative. */
const RU_THIS_DAY = {
  monday: 'в этот понедельник',
  tuesday: 'в этот вторник',
  wednesday: 'в эту среду',
  thursday: 'в этот четверг',
  friday: 'в эту пятницу',
  saturday: 'в эту субботу',
  sunday: 'в это воскресенье',
};

/**
 * @param {Locale} locale
 * @returns {Record<string, unknown>}
 */
export function defaultInput(locale) {
  if (locale === 'ru') {
    return {
      sport: 'Футбол',
      weekday: 'saturday',
      time: '18:00',
      place: 'обычном поле',
      minPlayers: 10,
      maxPlayers: 14,
      haveSoFar: 8,
      bring: 'мяч и светлую или тёмную футболку',
      replyWording: 'напишите «буду» / «может быть» / «не смогу»',
    };
  }
  return {
    sport: 'Football',
    weekday: 'saturday',
    time: '18:00',
    place: 'the usual pitch',
    minPlayers: 10,
    maxPlayers: 14,
    haveSoFar: 8,
    bring: 'a ball and a light or dark shirt',
    replyWording: 'reply IN / MAYBE / OUT',
  };
}

/**
 * @param {Record<string, unknown>} raw
 * @returns {{
 *   sport: string,
 *   weekday: string,
 *   time: string,
 *   place: string,
 *   minPlayers: number | undefined,
 *   maxPlayers: number | undefined,
 *   haveSoFar: number | undefined,
 *   bring: string,
 *   replyWording: string,
 * }}
 */
export function normalizeInput(raw) {
  const text = (value) => (typeof value === 'string' ? value.trim() : '');
  const int = (value) => {
    if (value === undefined || value === null || value === '') return undefined;
    const n = typeof value === 'number' ? value : Number(String(value).trim());
    if (!Number.isFinite(n)) return undefined;
    return Math.trunc(n);
  };
  return {
    sport: text(raw.sport) || 'Football',
    weekday: text(raw.weekday) || 'saturday',
    time: text(raw.time) || '18:00',
    place: text(raw.place),
    minPlayers: int(raw.minPlayers),
    maxPlayers: int(raw.maxPlayers),
    haveSoFar: int(raw.haveSoFar),
    bring: text(raw.bring),
    replyWording: text(raw.replyWording),
  };
}

/**
 * @param {ReturnType<typeof normalizeInput>} input
 * @param {Locale} locale
 */
function sportMid(input, locale) {
  const sport = input.sport;
  if (locale === 'ru') return sport.toLocaleLowerCase('ru-RU');
  return sport.toLocaleLowerCase('en-GB');
}

/**
 * @param {string} weekday
 * @param {Locale} locale
 */
export function weekdayLabel(weekday, locale) {
  return WEEKDAY_LABELS[locale][weekday] ?? WEEKDAY_LABELS[locale].saturday;
}

/**
 * @param {string} place
 * @param {Locale} locale
 */
function atPlace(place, locale) {
  if (!place) return '';
  if (locale === 'ru') {
    if (/^(на|в|во|у|к|ко|около|возле)\s/i.test(place)) return place;
    return `на ${place}`;
  }
  if (/^(at|in|on|by)\s/i.test(place)) return place;
  return `at ${place}`;
}

/**
 * @param {ReturnType<typeof normalizeInput>} input
 * @param {Locale} locale
 * @param {'this-day' | 'tomorrow'} when
 */
function whenWhere(input, locale, when) {
  const day = weekdayLabel(input.weekday, locale);
  const time = input.time;
  const place = atPlace(input.place, locale);
  const tail = [time, place].filter(Boolean).join(locale === 'ru' ? ' ' : ' ');
  if (locale === 'ru') {
    const timePlace = tail ? ` в ${input.time}${place ? ` ${place}` : ''}` : '';
    if (when === 'tomorrow') return `завтра (${day})${timePlace}`;
    return `${RU_THIS_DAY[input.weekday] ?? RU_THIS_DAY.saturday}${timePlace}`;
  }
  const timePlace = tail ? ` at ${input.time}${place ? ` ${place}` : ''}` : '';
  if (when === 'tomorrow') return `tomorrow (${day})${timePlace}`;
  return `this ${day}${timePlace}`;
}

/**
 * @param {ReturnType<typeof normalizeInput>} input
 * @param {Locale} locale
 */
function capacityLine(input, locale, { still = false } = {}) {
  const min = input.minPlayers;
  const max = input.maxPlayers;
  if (min === undefined && max === undefined) return '';
  if (locale === 'ru') {
    if (min !== undefined && max !== undefined) {
      return still
        ? `По-прежнему нужно минимум ${min} игроков (не больше ${max}).`
        : `Нужно минимум ${min} игроков (не больше ${max}).`;
    }
    if (min !== undefined) {
      return still ? `По-прежнему нужно минимум ${min} игроков.` : `Нужно минимум ${min} игроков.`;
    }
    return `Не больше ${max} игроков.`;
  }
  if (min !== undefined && max !== undefined) {
    return still
      ? `We still need at least ${min} to play (up to ${max}).`
      : `Looking for at least ${min} players (up to ${max}).`;
  }
  if (min !== undefined) {
    return still ? `We still need at least ${min} to play.` : `Looking for at least ${min} players.`;
  }
  return `Up to ${max} players.`;
}

/**
 * @param {ReturnType<typeof normalizeInput>} input
 * @param {Locale} locale
 */
function bringLine(input, locale) {
  if (!input.bring) return '';
  return locale === 'ru' ? `Возьмите ${input.bring}.` : `Bring ${input.bring}.`;
}

/**
 * @param {ReturnType<typeof normalizeInput>} input
 * @param {Locale} locale
 * @param {'ask' | 'if-not' | 'if-can'} kind
 */
function replyLine(input, locale, kind) {
  if (!input.replyWording) return '';
  const wording = input.replyWording;
  if (locale === 'ru') {
    if (kind === 'if-not') return `Если ещё не ответили, ${wording}.`;
    if (kind === 'if-can') return `Если можете прийти, ${wording}.`;
    return `Кто будет? ${capitalize(wording)}.`;
  }
  if (kind === 'if-not') return `If you have not already, please ${wording}.`;
  if (kind === 'if-can') return `If you can make it, please ${wording}.`;
  return `Who's in? Please ${wording}.`;
}

function capitalize(text) {
  if (!text) return text;
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/**
 * @param {ReturnType<typeof normalizeInput>} input
 */
export function shortfall(input) {
  if (input.haveSoFar !== undefined && input.minPlayers !== undefined) {
    return Math.max(0, input.minPlayers - input.haveSoFar);
  }
  return 2;
}

function joinParagraphs(parts) {
  return parts
    .map((part) => part.trim())
    .filter(Boolean)
    .join('\n\n');
}

/**
 * @param {Record<string, unknown>} raw
 * @param {Variant} variant
 * @param {Locale} locale
 */
export function buildMessage(raw, variant, locale) {
  const input = normalizeInput(raw);
  const sport = input.sport;
  const mid = sportMid(input, locale);
  const now = whenWhere(input, locale, 'this-day');
  const tomorrow = whenWhere(input, locale, 'tomorrow');

  if (variant === 'first-call') {
    const second = [capacityLine(input, locale), bringLine(input, locale)].filter(Boolean).join(' ');
    if (locale === 'ru') {
      return joinParagraphs([`${sport} ${now}.`, second, replyLine(input, locale, 'ask')]);
    }
    return joinParagraphs([`${sport} ${now}.`, second, replyLine(input, locale, 'ask')]);
  }

  if (variant === 'reminder') {
    const second = [capacityLine(input, locale, { still: true }), bringLine(input, locale)]
      .filter(Boolean)
      .join(' ');
    if (locale === 'ru') {
      return joinParagraphs([`Напоминание: ${mid} ${tomorrow}.`, second, replyLine(input, locale, 'if-not')]);
    }
    return joinParagraphs([
      `Reminder: ${mid} ${tomorrow}.`,
      second,
      replyLine(input, locale, 'if-not'),
    ]);
  }

  if (variant === 'short') {
    const need = shortfall(input);
    let body;
    if (locale === 'ru') {
      if (input.haveSoFar !== undefined && input.minPlayers !== undefined && need > 0) {
        body = `Сейчас ${input.haveSoFar}, нужно ещё ${need}, чтобы набрать минимум ${input.minPlayers}.`;
      } else if (need === 0 && input.minPlayers !== undefined) {
        body =
          input.maxPlayers !== undefined && input.haveSoFar !== undefined && input.haveSoFar < input.maxPlayers
            ? `Минимум ${input.minPlayers} уже есть, но ещё есть места — до ${input.maxPlayers}.`
            : `Минимум ${input.minPlayers} уже есть. Если хотите присоединиться, напишите.`;
      } else if (input.minPlayers !== undefined) {
        body = `Нужно ещё ${need}, чтобы набрать минимум ${input.minPlayers}.`;
      } else {
        body = `Нужно ещё ${need} игрока.`;
      }
      return joinParagraphs([
        `Не хватает людей на ${mid} ${now}.`,
        body,
        replyLine(input, locale, 'if-can'),
      ]);
    }
    if (input.haveSoFar !== undefined && input.minPlayers !== undefined && need > 0) {
      body = `We have ${input.haveSoFar} so far and need ${need} more to reach the minimum of ${input.minPlayers}.`;
    } else if (need === 0 && input.minPlayers !== undefined) {
      body =
        input.maxPlayers !== undefined && input.haveSoFar !== undefined && input.haveSoFar < input.maxPlayers
          ? `We have reached the minimum of ${input.minPlayers}, and there is still room (up to ${input.maxPlayers}).`
          : `We have reached the minimum of ${input.minPlayers}. You can still join if you want to.`;
    } else if (input.minPlayers !== undefined) {
      body = `We still need ${need} more to reach the minimum of ${input.minPlayers}.`;
    } else {
      body = `We still need ${need} more players.`;
    }
    return joinParagraphs([
      `We're short for ${mid} ${now}.`,
      body,
      replyLine(input, locale, 'if-can'),
    ]);
  }

  if (variant === 'game-on') {
    const minBit =
      input.minPlayers !== undefined
        ? locale === 'ru'
          ? `Игроков достаточно (минимум был ${input.minPlayers}).`
          : `We have enough players (the minimum was ${input.minPlayers}).`
        : locale === 'ru'
          ? 'Игра состоится.'
          : 'We have enough players.';
    const second = [minBit, bringLine(input, locale)].filter(Boolean).join(' ');
    if (locale === 'ru') {
      return joinParagraphs([`Игра состоится: ${mid} ${now}.`, second, 'До встречи на месте.']);
    }
    return joinParagraphs([`Game is on: ${mid} ${now}.`, second, 'See you there.']);
  }

  if (variant === 'game-off') {
    const reason =
      input.minPlayers !== undefined
        ? locale === 'ru'
          ? `Мы не набрали минимум ${input.minPlayers} игроков. Спасибо всем, кто ответил, — попробуем на следующей неделе.`
          : `We did not reach the minimum of ${input.minPlayers} players. Thanks to everyone who replied — we will try again next week.`
        : locale === 'ru'
          ? 'Игра отменяется. Спасибо всем, кто ответил, — попробуем на следующей неделе.'
          : 'The game is cancelled. Thanks to everyone who replied — we will try again next week.';
    if (locale === 'ru') {
      return joinParagraphs([`Игра не состоится: ${mid} ${now} отменяется.`, reason]);
    }
    return joinParagraphs([`Game is off: ${mid} ${now} is cancelled.`, reason]);
  }

  throw new Error(`Unknown variant: ${variant}`);
}

/**
 * @param {Record<string, unknown>} raw
 * @param {Locale} locale
 * @returns {Record<Variant, string>}
 */
export function buildMessages(raw, locale) {
  /** @type {Record<string, string>} */
  const out = {};
  for (const variant of VARIANTS) {
    out[variant] = buildMessage(raw, variant, locale);
  }
  return /** @type {Record<Variant, string>} */ (out);
}
