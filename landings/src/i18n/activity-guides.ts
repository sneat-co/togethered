/**
 * Optional long-form guides for activity pages that have outgrown the short
 * promo template (intro + four "why it fits" bullets).
 *
 * The activity URL and template family stay the same: [slug].astro renders a
 * guide when getActivityGuide(locale, slug) returns one. Another activity
 * page can add an entry here without a new route.
 */
import { SITE } from '../config';
import { localeHref, type LangCode } from './languages';

export interface ActivityGuideFaq {
  q: string;
  a: string;
}

export interface ActivityGuideSection {
  heading: string;
  paragraphs: string[];
  template?: { text: string };
}

export interface ActivityGuide {
  /**
   * Optional HTML lede that replaces the plain activity intro.
   * Use it when the first paragraph needs links. May contain simple inline HTML.
   */
  openingHtml?: string;
  /** Paragraphs after the opening definition; may contain simple inline HTML. */
  followUp: string[];
  sectionsHeading: string;
  sections: ActivityGuideSection[];
  faqHeading: string;
  faqs: ActivityGuideFaq[];
}

export function getActivityGuide(locale: LangCode, slug: string): ActivityGuide | undefined {
  if (slug === 'dungeons-and-dragons') {
    return locale === 'ru' ? dndGuideRu(locale) : dndGuideEn(locale);
  }
  if (slug === 'board-games') {
    return locale === 'ru' ? boardGamesGuideRu(locale) : boardGamesGuideEn(locale);
  }
  if (slug === 'football') {
    return locale === 'ru' ? footballGuideRu(locale) : footballGuideEn(locale);
  }
  if (slug === 'basketball') {
    return locale === 'ru' ? basketballGuideRu(locale) : basketballGuideEn(locale);
  }
  if (slug === 'hiking') {
    return locale === 'ru' ? hikingGuideRu(locale) : hikingGuideEn(locale);
  }
  if (slug === 'gravel-cycling') {
    return locale === 'ru' ? gravelGuideRu(locale) : gravelGuideEn(locale);
  }
  if (slug === 'trail-running') {
    return locale === 'ru' ? trailGuideRu(locale) : trailGuideEn(locale);
  }
  if (slug === 'volleyball') {
    return locale === 'ru' ? volleyballGuideRu(locale) : volleyballGuideEn(locale);
  }
  if (slug === 'yoga') {
    return locale === 'ru' ? yogaGuideRu(locale) : yogaGuideEn(locale);
  }
  if (slug === 'dance') {
    return locale === 'ru' ? danceGuideRu(locale) : danceGuideEn(locale);
  }
  if (slug === 'running') {
    return locale === 'ru' ? runningGuideRu(locale) : runningGuideEn(locale);
  }
  return undefined;
}

function dndGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const boardGames = localeHref(locale, '/activities/board-games/');
  const faq = localeHref(locale, '/faq/');
  const checklist = localeHref(locale, '/tools/game-night-checklist/');

  return {
    followUp: [
      'That table — the same few people, meeting for months — is what usually dies when the calendar slips, not the plot.',
      `ToGethered is a free <a href="${chatBots}">Telegram bot</a> that helps a regular group keep meeting: each player posts an <strong>intent</strong> — a plan to be at the <a href="${spots}">spot</a> that night, with how likely they are — and everyone can see the likely table without the DM chasing the chat. See <a href="${howItWorks}">how recurring meetups work</a>, browse other <a href="${activities}">activities</a>, or the <a href="${boardGames}">board game night guide</a>.`,
    ],
    sectionsHeading: 'How to keep a D&D campaign meeting regularly',
    sections: [
      {
        heading: 'Pick a standing slot',
        paragraphs: [
          'Agree a regular night and a regular place before you worry about Session 12’s plot. Weekly is the usual rhythm for a campaign; fortnightly works if diaries are tight. The important part is the same night and the same table, so nobody has to re-negotiate the calendar every week.',
          `In ToGethered that place is a <a href="${spots}">spot</a>: a flat, a café, a club room, or whoever’s dining table. One of the group adds it once in the Telegram bot, and it stays there session after session. Players who follow the spot — you can filter to the days you actually play — hear when someone posts a plan. Nobody has to create a new event each week.`,
        ],
      },
      {
        heading: 'Agree a quorum, and what happens when someone can’t make it',
        paragraphs: [
          'Before the campaign starts, agree the minimum table you will run with — for example the DM plus three players — and what you do when you are short. Common agreements are: play on with whoever can make it; run a one-shot or a side quest; switch the evening to a <a href="' +
            boardGames +
            '">board game night</a>; or cancel and keep the next standing session.',
          'These are group agreements, not rules the bot enforces. What ToGethered gives you is the <strong>spot-day</strong>: everyone’s intents for that night, with how likely each person is, so you can apply the rule you already agreed instead of rediscovering it in the group chat at half past six.',
          `When the agreement is to switch the evening to a board game, the free <a href="${checklist}">board game night checklist</a> covers a backup game, teach time, and agreeing the next date.`,
        ],
      },
      {
        heading: 'Set a go/no-go cut-off',
        paragraphs: [
          'Pick a time, a day or two before the session, when you will look at the likely table and decide. If the quorum is not there by then, you cancel or switch plans while people can still use the evening. Post or update your intent before that cut-off so the picture is honest.',
        ],
      },
      {
        heading: 'Treat “maybe” as useful information',
        paragraphs: [
          `A maybe is not a polite yes. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I might make it if work finishes” is real information. Only maybe, likely and yes notify people following the spot; no and unlikely stay quiet. Change your mind when you know more — that is expected, not rude. The <a href="${faq}">FAQ</a> covers the scale in more detail.`,
          'For the go/no-go, count likely and yes toward the quorum, and decide as a group whether maybes count. Don’t wait for a maybe to become a yes at the last minute if your rule was to play only with a full table.',
        ],
      },
      {
        heading: 'A message you can paste into the group chat',
        paragraphs: [
          'When you want a nudge in the chat you already use, a short line is enough. This is an illustration, not a real group or place:',
        ],
        template: {
          text: 'Session 12, Thursday 19:00 at the usual table — who’s in?\nPlease post your plan in ToGethered (yes / likely / maybe / no) before Tuesday evening.',
        },
      },
      {
        heading: 'Use session zero to set the schedule, not just the story',
        paragraphs: [
          'Session zero is the conversation a D&amp;D group often has before a campaign, to agree tone, characters and table expectations. Use it for the calendar too: the standing night, the place, the quorum, the cut-off, and what happens when someone is away. Write the agreement down once so you are not renegotiating it every time a player has a clash.',
        ],
      },
      {
        heading: 'Who hosts, and who brings snacks or books',
        paragraphs: [
          `If you rotate flats, say who is hosting that session in the group chat. If someone is carrying the books, miniatures or snacks across town, they can add a <strong>lift</strong> on their intent: that they need a ride or can offer seats, from which area, and how many seats. Everyone going can see it and sort it out themselves. ToGethered does not pair people automatically, plan a route, or handle money — the <a href="${faq}">FAQ</a> has the short version.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How do you schedule a D&D session with a regular group?',
        a: 'Agree a standing night and place, then have each player post an intent for that date in ToGethered — a plan to be at the spot, with how likely they are. The spot-day shows the likely table, so you are not chasing the group chat.',
      },
      {
        q: 'What should we do when a player can’t make it?',
        a: 'Agree this at session zero, not on the night. Common options are to play on with a smaller table, run a one-shot, switch to a board game night, or cancel. Use the spot-day before your cut-off to see whether you still have quorum.',
      },
      {
        q: 'How should we treat a “maybe”?',
        a: 'Treat it as uncertain, not as a yes. In ToGethered, maybe notifies people following the spot, the same way likely and yes do, and the player can change it later. For a go/no-go, decide in advance whether maybes count toward your minimum table.',
      },
      {
        q: 'Does the Dungeon Master have to chase RSVPs?',
        a: 'No. Each player posts their own plan. The DM can open the spot-day to see who is likely at the table, the same as everyone else. ToGethered is built so a recurring group does not need someone to host an event and chase replies every week.',
      },
      {
        q: 'What is ToGethered, in one sentence?',
        a: 'ToGethered is a free Telegram bot for recurring informal gatherings: you follow a spot, post how likely you are to be there, and see who else is coming.',
      },
    ],
  };
}

function dndGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const boardGames = localeHref(locale, '/activities/board-games/');
  const faq = localeHref(locale, '/faq/');
  const checklist = localeHref(locale, '/tools/game-night-checklist/');
  const bot = SITE.botUrl;

  return {
    openingHtml: `<strong>ДнД</strong> (D&amp;D, Dungeons &amp; Dragons) — настольная ролевая игра: небольшая группа садится за стол, а мастер ведёт историю. <strong>Сессия</strong> — одна встреча партии, то есть одной и той же компании игроков, обычно вечером. <strong>Мастер</strong> (ДМ, Dungeon Master) — тот, кто ведёт сессию: описывает мир и решает, что происходит дальше. <strong>Кворум</strong> — минимальное число игроков, при котором сессия всё ещё идёт, а не отменяется. Постоянный слот и кто скорее всего придёт видны в бесплатном <a href="${bot}">Telegram-боте ToGethered</a>; рядом — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${boardGames}">вечер настолок</a>, если партии не хватает, и <a href="${checklist}">чеклист вечера настолок</a>.`,
    followUp: [
      'Кампания — это серия таких сессий с одной и той же партией. Обычно она затихает не из-за сюжета, а потому что разъезжается календарь: вечер каждый раз собирают заново, и стол тихо распадается.',
      `В <a href="${chatBots}">Telegram-боте</a> каждый игрок сам публикует <strong>план</strong> — будет ли он в этот вечер на <a href="${spots}">месте</a> и насколько это вероятно. <strong>День на месте</strong> собирает эти планы и показывает, кто скорее всего сядет за стол, так что мастеру не нужно вытягивать ответы из чата. Так устроены <a href="${howItWorks}">регулярные встречи без организатора</a>; другие <a href="${activities}">занятия</a> собраны отдельно.`,
    ],
    sectionsHeading: 'Как держать ДнД сессию каждую неделю',
    sections: [
      {
        heading: 'Закрепите постоянный слот',
        paragraphs: [
          'Сначала договоритесь, когда проходит сессия ДнД и где вы садитесь, — сюжет двенадцатой сессии подождёт. Расписание ДнД обычно стоит на одном вечере в неделю; раз в две недели тоже нормально, если недели и так плотные. Главное — тот же вечер и тот же стол, чтобы не пересобирать дату каждый раз заново.',
          `В ToGethered это место так и называется — <a href="${spots}">место</a>: квартира, кафе, комната в клубе или чей-то обеденный стол. Кто-то из группы добавляет его один раз в Telegram-боте, и оно остаётся от сессии к сессии. Игроки, которые подписались на место (можно ограничить дни, когда вы реально играете), узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно.`,
        ],
      },
      {
        heading: 'Договоритесь о кворуме',
        paragraphs: [
          'До старта кампании решите, за каким минимумом вы садитесь за стол — например мастер плюс трое игроков — и что делаете, если людей не хватает. Частые договорённости: играть тем составом, который есть; провести ваншот (one-shot, отдельную короткую историю вне кампании) или побочную историю; сменить вечер на <a href="' +
            boardGames +
            '">настолки</a>; или отменить и сохранить следующую постоянную сессию.',
          'Это договорённости группы, а не правила, которые бот применяет за вас. ToGethered даёт <strong>день на месте</strong>: все планы на этот вечер и насколько каждый вероятен. Тогда вы применяете уже согласованное правило, а не изобретаете его в чате в половине седьмого.',
          `Если вечером решено переключиться на настолки, бесплатный <a href="${checklist}">чеклист вечера настолок</a> закрывает запасную игру, время на объяснение и следующую дату.`,
        ],
      },
      {
        heading: 'Если мастер или игрок не может прийти',
        paragraphs: [
          'Игрок, который выпадает из сессии, — это вопрос кворума: играете меньшим составом, берёте ваншот, уходите в настолки или отменяете и держите следующий постоянный слот. Решите это заранее, а не когда до вечера остался час.',
          `Если не может мастер (ДМ, Dungeon Master), обычная сессия кампании чаще всего не идёт: историю ведёт именно он. Частые варианты — оставить тот же слот на следующей неделе, провести сессию с гостевым мастером, если в партии такой есть, или сменить вечер на <a href="${boardGames}">настолки</a> и не разбирать кампанию в чате. Бот сессию не отменяет и кворум не считает: день на месте показывает, кто отметил план и насколько это вероятно, а решение остаётся за группой.`,
        ],
      },
      {
        heading: 'Поставьте точку «играем / не играем»',
        paragraphs: [
          'Выберите момент за день-два до сессии, когда вы посмотрите на вероятный стол и решите. Если кворума нет, отмените или смените план, пока у людей ещё есть вечер. Публикуйте или обновляйте свой план до этой точки, чтобы картина была честной.',
        ],
      },
      {
        heading: 'Считайте «может быть» полезной информацией',
        paragraphs: [
          `«Может быть» — это не вежливое «да». В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «успею, если вовремя закончу работу» — это настоящая информация. Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на место; «нет» и «вряд ли» остаются тихими. Передумать, когда узнаешь больше, — это нормально, а не невежливо. Подробнее шкала разобрана в <a href="${faq}">FAQ</a>.`,
          'Для решения «играем / не играем» к кворуму считайте «скорее всего» и «точно», а входит ли в него «может быть» — решите заранее всей группой. Не ждите, что «может быть» в последнюю минуту станет «точно», если вы договорились играть только полным столом.',
        ],
      },
      {
        heading: 'Сообщение, которое можно вставить в групповой чат',
        paragraphs: [
          'Когда нужно коротко напомнить в чате, где вы и так переписываетесь, хватит одной реплики. Это пример, а не настоящая группа и не настоящий адрес:',
        ],
        template: {
          text: 'ДнД сессия 12, четверг 19:00 за привычным столом — кто в деле?\nПожалуйста, отметьте план в ToGethered (точно / скорее всего / может быть / нет) до вторника вечером.',
        },
      },
      {
        heading: 'На нулевой сессии договоритесь и о расписании, не только о сюжете',
        paragraphs: [
          'Нулевая сессия (session zero) — разговор, который партия часто проводит до кампании: о тоне, персонажах и правилах стола. Заодно зафиксируйте календарь: постоянный вечер, место, кворум, точку «играем / не играем» и что делать, если не может игрок или мастер. Запишите договорённость один раз, чтобы не пересобирать её каждый раз, когда у кого-то вылез конфликт.',
        ],
      },
      {
        heading: 'Кто принимает у себя и кто везёт книги или снеки',
        paragraphs: [
          `Если вы чередуете квартиры, напишите в чате, кто принимает в эту сессию. Если кому-то везти через город книги, миниатюры или угощение, к своему плану можно добавить <strong>подвоз</strong>: что нужно подвезти или что есть свободные места, из какого района и сколько мест. Все, кто идёт, это видят и договариваются сами. ToGethered никого не сводит автоматически, маршруты не строит и деньги не считает — короткая версия есть в <a href="${faq}">FAQ</a>.`,
        ],
      },
    ],
    faqHeading: 'ДнД сессия: частые вопросы',
    faqs: [
      {
        q: 'Как собрать партию на регулярную ДнД сессию?',
        a: 'Договоритесь о постоянном вечере и месте, и пусть каждый игрок опубликует в ToGethered план на эту дату — будет ли он там и насколько это вероятно. День на месте показывает, кто скорее всего сядет за стол, и никому не нужно гонять группу по чату.',
      },
      {
        q: 'Что делать, если мастер или игрок не может прийти?',
        a: 'Договоритесь об этом на нулевой сессии, а не в тот же вечер. Если не хватает игрока, частые варианты — играть меньшим составом, провести ваншот, сменить вечер на настолки или отменить. Если не может мастер, кампанию обычно переносят на тот же слот или отдают вечер гостевому мастеру либо настолкам. Перед точкой «играем / не играем» посмотрите день на месте: бот показывает планы, а решение остаётся за группой.',
      },
      {
        q: 'Как относиться к «может быть»?',
        a: 'Как к неуверенности, а не как к «да». В ToGethered «может быть» уведомляет тех, кто подписан на место, так же, как «скорее всего» и «точно», и игрок может потом передумать. Для решения «играем / не играем» заранее решите, входит ли «может быть» в ваш минимум за столом.',
      },
      {
        q: 'Должен ли мастер собирать ответы в чате?',
        a: 'Нет. Каждый игрок публикует свой план сам. Мастер открывает день на месте и видит, кто скорее всего придёт, — как и все остальные. ToGethered как раз для того, чтобы регулярной группе не нужен был организатор, который каждую неделю создаёт событие и собирает ответы.',
      },
      {
        q: 'Что такое ToGethered, в одном предложении?',
        a: 'ToGethered — бесплатный бот в Telegram для регулярных неформальных встреч: подписываешься на место, пишешь, насколько вероятно, что будешь, и видишь, кто ещё собирается.',
      },
    ],
  };
}

function boardGamesGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const dnd = localeHref(locale, '/activities/dungeons-and-dragons/');
  const chess = localeHref(locale, '/activities/chess/');
  const faq = localeHref(locale, '/faq/');
  const checklist = localeHref(locale, '/tools/game-night-checklist/');

  return {
    followUp: [
      'Everyone wants the games night to continue. Nobody wants to run the poll that keeps it alive. So it quietly stops.',
      `ToGethered is a free <a href="${chatBots}">Telegram bot</a> that helps a regular group keep meeting: each person posts an <strong>intent</strong> — a plan to be at the <a href="${spots}">spot</a> that night, with how likely they are — and everyone can see whether a table is likely to form, without anyone hosting a weekly poll. See <a href="${howItWorks}">how recurring meetups work</a>, browse other <a href="${activities}">activities</a>, or go to <a href="${dnd}">D&amp;D group scheduling</a> and <a href="${chess}">chess meetups</a>.`,
    ],
    sectionsHeading: 'How to keep a regular board game night going',
    sections: [
      {
        heading: 'Pick a standing slot and a standing place',
        paragraphs: [
          'Agree a regular night and a regular place before you worry about which game comes out of the cupboard. Weekly is the usual rhythm; fortnightly works if diaries are tight. The important part is the same night and the same place, so nobody has to re-negotiate the calendar every week.',
          `That place might be someone’s dining table, a café that does not mind a long game, or a club room. In ToGethered it is a <a href="${spots}">spot</a>: one of the group adds it once in the Telegram bot, and it stays there week after week. People who follow the spot — you can filter to the days you actually play — hear when someone posts a plan. Nobody has to create a new event each week.`,
          `The free printable <a href="${checklist}">board game night checklist</a> puts that on one page: the slot, a small night and a large one, who brings what, and the next date.`,
        ],
      },
      {
        heading: 'One table or two, and games that flex',
        paragraphs: [
          'A table is one group playing one game. Some nights one table is enough; some nights a second table forms if more people turn up, or if one group wants a short game and another wants a longer one. Pick at least one game that still works if the group is smaller or larger than you hoped, so the night does not depend on an exact headcount.',
          'ToGethered does not assign seats or choose the games. What it gives you is the <strong>spot-day</strong>: everyone’s intents for that night, with how likely each person is, so you can see whether one table, two tables, or a quieter evening is forming.',
        ],
      },
      {
        heading: 'Set a go/no-go cut-off',
        paragraphs: [
          'Pick a time, a day or two before the night, when you will look at the likely turnout and decide. If there are not enough people for a good table by then, you cancel or keep it to whoever was already coming, while others can still use the evening. Post or update your intent before that cut-off so the picture is honest.',
        ],
      },
      {
        heading: 'Treat “maybe” as a light intention, not a reserved seat',
        paragraphs: [
          `An intent in ToGethered is a light plan with how likely you are — no, unlikely, maybe, likely, yes — not a reserved seat at a particular game. A maybe is useful information (“I might make it if work finishes”), not a polite yes. Only maybe, likely and yes notify people following the spot; no and unlikely stay quiet. Change your mind when you know more — that is expected, not rude. The <a href="${faq}">FAQ</a> covers the scale in more detail.`,
          'If a night actually needs a fixed guest list or reserved seats — a tournament, a ticketed table — that is when the group graduates to RSVP.express, as the handoff on this page already describes. For a regular games night, the five-level scale is enough.',
        ],
      },
      {
        heading: 'A message you can paste into the group chat',
        paragraphs: [
          'When you want a nudge in the chat you already use, a short line is enough. This is an illustration, not a real group or place:',
        ],
        template: {
          text: 'Games night Thursday 19:00 at the usual café — who’s in?\nPlease post your plan in ToGethered (yes / likely / maybe / no) before Tuesday evening.',
        },
      },
      {
        heading: 'Who brings which games',
        paragraphs: [
          `Agree in the group chat who is bringing the games, especially if one box is large or if you are meeting at a café. If someone is carrying a heavy collection across town, they can add a <strong>lift</strong> on their intent: that they need a ride or can offer seats, from which area, and how many seats. Everyone going can see it and sort it out themselves. ToGethered does not pair people automatically, plan a route, or handle money — the <a href="${faq}">FAQ</a> has the short version.`,
        ],
      },
      {
        heading: 'Keep the night going when the usual organiser is away',
        paragraphs: [
          `A regular games night should not depend on one person sending the weekly reminder. In ToGethered the spot stays, and each person posts their own plan. If the person who usually nudges the group is away, anyone who follows the spot can still post an intent and open the spot-day. That is the point of a <a href="${howItWorks}">recurring meetup without an organiser</a>.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How do you organise a regular board game night?',
        a: 'Agree a standing night and place, then have each person post an intent for that date in ToGethered — a plan to be at the spot, with how likely they are. The spot-day shows whether a table is likely to form, so nobody has to run a weekly poll.',
      },
      {
        q: 'How many people do you need for a games night?',
        a: 'Enough for at least one table — one group playing one game — and, if more people come, a second table can form. Choose games that still work if turnout is lighter or heavier than you hoped. ToGethered shows how likely people are; it does not set a minimum or assign seats.',
      },
      {
        q: 'What is the difference between a maybe and a reserved seat?',
        a: 'A maybe in ToGethered is a light intention, not a reserved seat. It tells the group you might come, and you can change it later. Reserved seats and a firm guest list belong to a different kind of evening — a tournament or a ticketed table — which is when RSVP.express is the better tool.',
      },
      {
        q: 'What if the person who usually organises can’t make it?',
        a: 'The night can still happen. The spot stays, and anyone who follows it can post a plan and see who else is coming. ToGethered is built so a recurring group does not need one person to host an event and chase replies every week.',
      },
      {
        q: 'Should we play at home, at a café, or at a club?',
        a: 'Any of those can be the standing place, as long as it is the same one the group can return to. Add it once as a spot in the Telegram bot, and keep using it.',
      },
    ],
  };
}

function boardGamesGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const dnd = localeHref(locale, '/activities/dungeons-and-dragons/');
  const chess = localeHref(locale, '/activities/chess/');
  const faq = localeHref(locale, '/faq/');
  const checklist = localeHref(locale, '/tools/game-night-checklist/');

  return {
    followUp: [
      'Все хотят, чтобы вечер игр продолжался. Никто не хочет вести опрос, который его держит. Так он тихо и затухает.',
      `ToGethered — бесплатный <a href="${chatBots}">бот в Telegram</a>, который помогает постоянной компании встречаться снова и снова: каждый публикует <strong>план</strong> — намерение быть в этот вечер на <a href="${spots}">месте</a>, с тем, насколько это вероятно, — и все видят, собирается ли стол, без еженедельного опроса. Как устроены <a href="${howItWorks}">регулярные встречи без организатора</a>, какие ещё есть <a href="${activities}">занятия</a>, а рядом — <a href="${dnd}">расписание группы D&amp;D</a> и <a href="${chess}">шахматные встречи</a>.`,
    ],
    sectionsHeading: 'Как сохранить регулярный вечер настолок',
    sections: [
      {
        heading: 'Выберите постоянный слот и постоянное место',
        paragraphs: [
          'Сначала договоритесь о постоянном вечере и постоянном месте — какая игра выйдет из коробки, можно решить потом. Обычно играют каждую неделю; раз в две недели тоже работает, если расписания тугие. Главное — тот же вечер и то же место, чтобы календарь не пересобирать каждую неделю заново.',
          `Это может быть чей-то обеденный стол, кафе, которому не мешает длинная партия, или комната в клубе. В ToGethered это <a href="${spots}">место</a>: кто-то из компании добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Те, кто подписался на место (можно ограничить дни, когда вы реально играете), узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно.`,
          `Бесплатный <a href="${checklist}">чеклист вечера настолок</a>, который можно распечатать, собирает это в один список: постоянный вечер и место, тихий и многолюдный вечер, кто что приносит и следующая дата.`,
        ],
      },
      {
        heading: 'Один игровой стол или два — и игры, которые подстраиваются',
        paragraphs: [
          'Игровой стол — это одна группа, которая играет в одну игру. Иногда хватает одного стола; иногда собирается второй, если людей больше, или если одна компания хочет короткую игру, а другая — длинную. Возьмите хотя бы одну игру, которая живёт и при меньшем, и при большем составе, чтобы вечер не зависел от точного числа игроков.',
          'ToGethered не рассаживает по местам и не выбирает игры. Он даёт <strong>день на месте</strong>: все планы на этот вечер и насколько каждый вероятен. Тогда видно, собирается один стол, два или более тихий вечер.',
        ],
      },
      {
        heading: 'Поставьте точку «играем / не играем»',
        paragraphs: [
          'Выберите момент за день-два до вечера, когда вы посмотрите на вероятную явку и решите. Если к хорошему столу людей не хватает, отмените или оставьте вечер тем, кто уже собирался, пока у остальных ещё есть планы. Публикуйте или обновляйте свой план до этой точки, чтобы картина была честной.',
        ],
      },
      {
        heading: 'Считайте «может быть» лёгким намерением, а не забронированным местом',
        paragraphs: [
          `План в ToGethered — это лёгкое намерение со шкалой вероятности: нет, вряд ли, может быть, скорее всего, точно, — а не забронированное место за конкретной игрой. «Может быть» — полезная информация («успею, если вовремя закончу работу»), а не вежливое «да». Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на место; «нет» и «вряд ли» остаются тихими. Передумать, когда узнаешь больше, — это нормально, а не невежливо. Подробнее шкала разобрана в <a href="${faq}">FAQ</a>.`,
          'Если вечеру действительно нужен твёрдый список гостей или забронированные места — турнир, стол по билетам, — тогда компания вырастает до RSVP.express, как уже сказано в блоке на этой странице. Для обычного вечера настолок пяти уровней достаточно.',
        ],
      },
      {
        heading: 'Сообщение, которое можно вставить в групповой чат',
        paragraphs: [
          'Когда нужно коротко пнуть чат, в котором вы и так переписываетесь, хватит одной реплики. Это пример, а не настоящая компания и не настоящий адрес:',
        ],
        template: {
          text: 'Вечер настолок, четверг 19:00 в привычном кафе — кто в деле?\nПожалуйста, отметьте план в ToGethered (точно / скорее всего / может быть / нет) до вторника вечером.',
        },
      },
      {
        heading: 'Кто какую игру приносит',
        paragraphs: [
          `Договоритесь в чате, кто какие игры везёт, особенно если коробка большая или вы встречаетесь в кафе. Если кому-то тащить через город тяжёлую коллекцию, к своему плану можно добавить <strong>подвоз</strong>: что нужно подвезти или что есть свободные места, из какого района и сколько мест. Все, кто идёт, это видят и договариваются сами. ToGethered никого не сводит автоматически, маршруты не строит и деньги не считает — короткая версия есть в <a href="${faq}">FAQ</a>.`,
        ],
      },
      {
        heading: 'Как сохранить вечер, если обычного организатора нет',
        paragraphs: [
          `Регулярный вечер настолок не должен держаться на одном человеке, который каждую неделю пишет напоминание. В ToGethered место остаётся, и каждый публикует свой план сам. Если того, кто обычно подталкивает компанию, нет, любой, кто подписан на место, всё равно может опубликовать план и открыть день на месте. В этом и смысл <a href="${howItWorks}">регулярной встречи без организатора</a>.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Как организовать регулярный вечер настольных игр?',
        a: 'Договоритесь о постоянном вечере и месте, и пусть каждый опубликует в ToGethered план на эту дату — что он будет на месте, и насколько это вероятно. День на месте показывает, собирается ли стол, и никому не нужно вести еженедельный опрос.',
      },
      {
        q: 'Сколько людей нужно на вечер настолок?',
        a: 'Достаточно для хотя бы одного игрового стола — одной группы в одну игру, — а если людей больше, может собраться второй. Берите игры, которые живут и при меньшей, и при большей явке. ToGethered показывает, насколько люди вероятны; минимум он не ставит и места не рассаживает.',
      },
      {
        q: 'Чем «может быть» отличается от забронированного места?',
        a: '«Может быть» в ToGethered — это лёгкое намерение, а не забронированное место. Оно говорит компании, что ты, возможно, придёшь, и его можно потом изменить. Забронированные места и твёрдый список гостей — это уже другой вечер, турнир или стол по билетам, и тогда лучше подходит RSVP.express.',
      },
      {
        q: 'Что, если человек, который обычно всё организует, не может прийти?',
        a: 'Вечер всё равно может состояться. Место остаётся, и любой, кто на него подписан, может опубликовать план и увидеть, кто ещё собирается. ToGethered как раз для того, чтобы регулярной компании не нужен был один человек, который каждую неделю создаёт событие и собирает ответы.',
      },
      {
        q: 'Где лучше играть — дома, в кафе или в клубе?',
        a: 'Подойдёт любое из этих мест, если это одно и то же место, куда компания может возвращаться. Добавьте его один раз как место в Telegram-боте и продолжайте им пользоваться.',
      },
    ],
  };
}

function footballGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const tool = localeHref(locale, '/tools/pickup-game-message/');
  const faq = localeHref(locale, '/faq/');
  const spondCompare = localeHref(locale, '/compare/spond/');
  const basketball = localeHref(locale, '/activities/basketball/');
  const hockey = localeHref(locale, '/activities/hockey/');

  return {
    openingHtml: `<strong>Pickup football</strong> is an informal game where whoever turns up plays, with no fixed team or league. ToGethered keeps that weekly kickabout — often a 5-a-side — going today in a free <a href="${chatBots}">Telegram bot</a>: the usual pitch is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the casual football group can see the likely headcount without a new poll. <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, a free <a href="${tool}">pickup game message</a> for the football group chat, and the other <a href="${activities}">activities</a>.`,
    followUp: [
      'The game usually fades in the chat, not on the pitch. Someone asks who is in, a few people say yes, a few say maybe, and by kick-off nobody knows whether to book the cage or stay home.',
      `The same headcount question shows up for <a href="${basketball}">pickup basketball</a>, <a href="${localeHref(locale, '/activities/volleyball/')}">pickup volleyball</a> and <a href="${hockey}">hockey</a>. What follows is the practical version for a casual football group: how many players, a standing pitch, a message you can copy, a cut-off, and who brings the ball. Those steps are useful on their own. The bot is there when you want the headcount to live outside the thread.`,
    ],
    sectionsHeading: 'How to keep a weekly pickup football game going',
    sections: [
      {
        heading: 'How many players for 5-a-side and 7-a-side',
        paragraphs: [
          'These are common arrangements among casual groups, not a measured average and not a rule the bot enforces. For 5-a-side, five a side — usually including a goalkeeper — means ten players fill both teams. A common approach is to look for twelve, so the game still happens if two people drop, and to play four-a-side if the pitch is already booked and you are short. A park kickabout often just starts with whoever is there.',
          'For 7-a-side, seven a side means fourteen to fill both teams. Groups that hire a larger pitch often drop to six- or five-a-side rather than cancel, when the booking allows it. Agree the number you will actually play with, including what you do when you are one or two short. ToGethered does not set that minimum, pick the sides, or call the game off for you. It shows how likely people are, so you can apply the number you already agreed.',
        ],
      },
      {
        heading: 'Pick a standing time and a pitch',
        paragraphs: [
          'Agree the same weekday and the same kick-off before you argue about who plays in goal. Weekly is the usual rhythm for a casual group; fortnightly works if diaries are tight. The pitch might be a hired cage — an enclosed small pitch — or a park pitch with no booking at all. Use a general name. “The usual pitch” is enough. Do not publish a private address or a real group’s home ground on a public page.',
          `In ToGethered that pitch is a <a href="${spots}">spot</a>: someone adds it once in the Telegram bot, and it stays there week after week. People who follow it can limit that to the weekdays they actually play, and they hear when someone posts a plan. Nobody has to create a new event each week. You can look at a public spot-day without an account and see how many people are coming, not their names. Posting an intent, or following the pitch, needs an account — the <a href="${faq}">FAQ</a> explains why.`,
          `Once a Telegram group is bound to that one pitch, <code>/date</code> posts or refreshes a live card for the day you play. The day is resolved in UTC, not in local time; the <a href="${groupGuide}">Telegram meetup bot guide</a> lists the exact words the command accepts. The card does not set a minimum, pick sides, or chase replies. Tapping I’m going or Maybe on the card does not save an answer. It opens a private chat, and the intent is posted only if you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. When the spot is added, the bot can also offer a link to today’s or tomorrow’s game to paste into the chat. Someone who is not signed in sees the count, not the names.`,
        ],
      },
      {
        heading: 'A message for the football group chat',
        paragraphs: [
          'When you still want a line in the chat you already use, keep it short. This is an illustration, not a real group or a real pitch:',
        ],
        template: {
          text: 'Who’s in for Thursday?\n19:00 at the usual pitch — 5-a-side.\nWe need 10 to fill both sides (a couple of extras helps).\nPlease reply by Wednesday 12:00: yes / maybe / no.\nLight shirt or dark shirt. One of us brings the ball.',
        },
      },
      {
        heading: 'Paste it, or let the bot hold the headcount',
        paragraphs: [
          `A free <a href="${tool}">pickup game message</a> fills in a first call, a reminder, a we’re-short note, or a game-on / game-off line from details you type. It runs in the browser and does not store or send the message. Paste it into the group chat the casual football group already uses. ToGethered posts in Telegram today. WhatsApp is in plans, with no date, and the bot will not send this message for you.`,
          'Post the message at a time people already expect, and say the cut-off in the first one. If you are short, say how many more you need. If the game is off, say so in the same chat, early enough that people can change their evening.',
          `If your group is weighing a team app against the chat it already uses, <a href="${spondCompare}">ToGethered vs Spond</a> compares the two for casual pickup games.`,
        ],
      },
      {
        heading: 'Set a go/no-go cut-off',
        paragraphs: [
          'Pick a moment when you will look at the likely numbers and decide. For a Thursday evening game, Wednesday lunchtime is a common choice, because people can still change their plans. A park kickabout with nothing booked can wait until the morning of the game. If you hire a pitch, set the cut-off early enough that you can still release it under the terms you agreed with whoever runs the pitch. Those terms are theirs. This page cannot state them.',
          `ToGethered does not cancel the game. Before the cut-off, open the <strong>spot-day</strong> — everyone’s intents for that pitch on that date — or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “4 going (1 likely) · 2 maybe”. Those figures describe the card, not a real group. Count yes and likely toward your minimum, and decide in advance whether maybes count. If you are short of the number you agreed, say the game is off, or say exactly how many more people you need.`,
        ],
      },
      {
        heading: 'What to do with “maybe”',
        paragraphs: [
          `A maybe is not a polite yes, and it is not a reserved place on a side. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I can come if I leave work on time” is real information. Only maybe, likely and yes notify people following the pitch; no and unlikely stay quiet. Change your mind when you know more. That is expected, not rude. The <a href="${faq}">FAQ</a> covers the scale.`,
          'Before the cut-off, send a short check to the people who said maybe. One line is enough. Do not hold the booking open for a maybe that was never going to become a yes, if your rule was to play only with full sides. If the game later becomes a fixture people must commit to, that is the RSVP.express handoff already on this page. A weekly kickabout does not need a firm guest list.',
        ],
      },
      {
        heading: 'Sides, bibs, the ball, and who books the pitch',
        paragraphs: [
          'Split sides after people have actually arrived. A common approach is two captains picking in turn, or light shirts against dark shirts, or bibs if someone brought them. Agree in the chat who brings the ball, and whose bag the bibs live in. ToGethered does not pick sides, assign bibs, name a referee, or book the pitch.',
          'One person holds a hired pitch: the contact with the pitch operator, and the payment you settle between yourselves. Rotate that job so it does not become a permanent organiser. The bot does not take payment. A free park pitch needs a meeting point more than a booking — “the near goal”, not a street address.',
          `If someone is hauling the ball and a bag of bibs across town, they can add a <strong>lift</strong> on their intent: that they need a ride or can offer seats, from which area, and how many seats. The group card shows how many lifts are offered and how many people need one, not the details. ToGethered does not pair people, plan a route, or handle money. The <a href="${faq}">FAQ</a> has the short version.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How many players do you need for 5-a-side?',
        a: 'Common practice is five a side, usually including a goalkeeper, so ten players fill both teams. A common approach is to look for twelve so two dropouts still leave a game, and to play four-a-side if the pitch is already booked and you are short. That is a group agreement, not a statistic, and ToGethered does not set the minimum.',
      },
      {
        q: 'How do you organise a weekly pickup football game?',
        a: 'Keep one weekday, one kick-off and one pitch. Each person posts an intent in ToGethered — how likely they are to be there — and you read the spot-day before a cut-off you agreed. The Telegram bot can show that headcount on a group card. It does not book the pitch or pick the sides.',
      },
      {
        q: 'What should a football group-chat message say?',
        a: 'Day, time, a general place name, how many players you need, and when you will decide. “Who’s in for Thursday?” plus a reply-by time is enough. Say whether people should bring a ball or a light and dark shirt.',
      },
      {
        q: 'How should a casual football group treat a maybe?',
        a: 'Treat it as uncertain, not as a yes. In ToGethered, maybe notifies people following the pitch, the same way likely and yes do, and the person can change it later. Decide before the cut-off whether maybes count toward your minimum.',
      },
      {
        q: 'Does ToGethered pick the sides or book the pitch?',
        a: 'No. The group splits sides after people arrive, and one person holds any pitch booking and the payment you settle yourselves. The bot shows who is likely to come, and a lift note if someone is carrying the ball and bibs. It does not take payment, assign bibs, or choose teams.',
      },
    ],
  };
}

function footballGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const tool = localeHref(locale, '/tools/pickup-game-message/');
  const faq = localeHref(locale, '/faq/');
  const spondCompare = localeHref(locale, '/compare/spond/');
  const basketball = localeHref(locale, '/activities/basketball/');
  const hockey = localeHref(locale, '/activities/hockey/');

  return {
    openingHtml: `<strong>Дворовый футбол</strong> — это неформальная игра, где играют те, кто пришёл: постоянного состава и лиги нет. Собрать команду на мини-футбол каждую неделю сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a> ToGethered: привычная площадка — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и видно, сколько нас скорее всего будет, без нового опроса. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой, бесплатный <a href="${tool}">шаблон сообщения для дворовой игры</a>, если текст ты по-прежнему пишешь сам, и остальные <a href="${activities}">занятия</a>.`,
    followUp: [
      'Обычно такой сбор затихает не на поле, а в чате. Кто-то пишет «кто будет в четверг?», несколько человек отвечают «да», несколько — «может быть», и к игре никто не знает, бронировать площадку или остаться дома.',
      `Тот же вопрос с явкой есть у <a href="${basketball}">дворового баскетбола</a>, <a href="${localeHref(locale, '/activities/volleyball/')}">дворового волейбола</a> и <a href="${hockey}">хоккея</a>. Ниже — практическая версия для дворового футбола: сколько игроков, постоянная площадка, сообщение, которое можно скопировать, точка решения и кто несёт мяч. Этим шагам бот не обязателен. Он пригождается, когда явку хочется видеть на карточке, а не вычитывать из чата.`,
    ],
    sectionsHeading: 'Как каждую неделю собирать команду на мини-футбол',
    sections: [
      {
        heading: 'Сколько игроков нужно на 5 на 5 и на 7 на 7',
        paragraphs: [
          'Это обычная практика дворовых компаний, а не статистика и не правило, которое применяет бот. На мини-футбол 5 на 5 выходят по пять человек в команде, обычно вместе с вратарём: десять игроков заполняют обе стороны. Часто зовут двенадцать — тогда игра жива, если двое не придут, — а если площадка уже забронирована и людей меньше, играют 4 на 4. Во дворе или в парке нередко начинают тем составом, который есть.',
          'На 7 на 7 по семь человек в команде, то есть четырнадцать, чтобы заполнить обе стороны. Если поле побольше и бронь это позволяет, часто играют 6 на 6 или 5 на 5, а не отменяют игру. Договоритесь, при каком числе вы всё-таки играете и что делаете, когда не хватает одного-двух. ToGethered этот минимум не задаёт, составы не делит и игру за вас не отменяет. Он показывает, насколько люди вероятны, чтобы вы применили уже согласованное число.',
        ],
      },
      {
        heading: 'Постоянный вечер и постоянная площадка',
        paragraphs: [
          'Сначала договоритесь об одном и том же дне недели и одном и том же времени — кто встанет в ворота, можно решить на месте. Обычно играют каждую неделю; раз в две недели тоже нормально, если недели плотные. Площадка может быть арендованной клеткой — небольшим закрытым полем — или парковым полем без брони. Хватит общего названия вроде «привычная площадка». Не публикуйте частный адрес и не привязывайте настоящую компанию к настоящей площадке на открытой странице.',
          `В ToGethered эта площадка — <a href="${spots}">место</a>: кто-то добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Те, кто подписался, могут ограничить подписку днями, когда реально играют, и узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно. Публичный день на месте можно открыть без аккаунта: видно, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться на площадку, аккаунт нужен — почему, написано в <a href="${faq}">вопросах</a>.`,
          `Когда группа в Telegram привязана к этой одной площадке, команда <code>/date</code> публикует или обновляет живую карточку на день игры. День считается по UTC, а не по местному времени; точные слова команды — в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка минимум не задаёт, составы не делит и ответы не выпрашивает. Кнопки I’m going и Maybe ответ не сохраняют: они открывают личный чат, и план появится, только если ты сам дойдёшь до конца шага через <code>/togethered</code> или <code>/menu</code>. Когда место добавлено, бот может предложить ссылку на сегодняшнюю или завтрашнюю игру — её можно вставить в чат. Без входа видно число, а не имена.`,
        ],
      },
      {
        heading: 'Сообщение в футбольный чат',
        paragraphs: [
          'Если короткая реплика в чате, которым вы и так пользуетесь, всё ещё нужна — пусть она будет короткой. Это пример, а не настоящая компания и не настоящая площадка:',
        ],
        template: {
          text: 'Кто будет в четверг?\n19:00 на привычной площадке — мини-футбол, 5 на 5.\nЧтобы заполнить обе стороны, нужно 10 (пара запасных не помешает).\nОтветьте, пожалуйста, до среды 12:00: точно / может быть / нет.\nСветлая или тёмная футболка. Мяч берёт кто-то один.',
        },
      },
      {
        heading: 'Вставь текст сам или отдай явку боту',
        paragraphs: [
          `Бесплатный <a href="${tool}">шаблон сообщения для дворовой игры</a> собирает первый сбор, напоминание, короткую просьбу, что людей не хватает, или строку «игра будет» / «игры не будет» по тем данным, которые ты вводишь. Он работает в браузере и не сохраняет и не отправляет сообщение. Вставь его в тот групповой чат, которым компания уже пользуется. Сегодня ToGethered пишет в Telegram. WhatsApp в планах, без даты, и это сообщение бот за тебя не отправит.`,
          'Пиши в то время, когда в чат и так заглядывают, и крайний срок поставь уже в первом сообщении. Если людей не хватает, скажи, сколько ещё нужно. Если игры не будет, напиши об этом в том же чате, пока вечер ещё можно переиграть.',
          `Если компания выбирает между командным приложением и привычным чатом, <a href="${spondCompare}">ToGethered или Spond</a> сравнивает их для дворовых игр.`,
        ],
      },
      {
        heading: 'Поставьте точку «играем / не играем»',
        paragraphs: [
          'Выберите момент, когда вы смотрите на вероятное число и решаете. Для игры в четверг вечером часто берут обед среды: у людей ещё есть время изменить планы. Парковая игра без брони может подождать до утра того же дня. Если площадку арендуете, поставьте точку достаточно рано, чтобы успеть её отменить на тех условиях, о которых вы договорились с площадкой. Эти условия — их, и эта страница их не формулирует.',
          'ToGethered игру не отменяет. До этой точки открой <strong>день на месте</strong> — все планы на эту площадку в эту дату — или карточку в группе. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно, в форме «4 going (1 likely) · 2 maybe». Эти цифры описывают карточку, а не настоящую компанию. К вашему минимуму считайте «точно» и «скорее всего», а входит ли в него «может быть» — решите заранее. Если до согласованного числа не хватает, напишите, что игры не будет, или сколько ещё людей нужно.',
        ],
      },
      {
        heading: 'Что делать с «может быть»',
        paragraphs: [
          `«Может быть» — это не вежливое «да» и не забронированное место в составе. В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «приду, если вовремя уйду с работы» — настоящая информация. Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на площадку; «нет» и «вряд ли» остаются тихими. Передумать, когда узнаешь больше, — нормально, а не невежливо. Шкала разобрана в <a href="${faq}">вопросах</a>.`,
          'До точки «играем / не играем» напиши коротко тем, кто ответил «может быть». Одной реплики достаточно. Не держи бронь в надежде, что «может быть» в последнюю минуту станет «точно», если вы договорились играть только полными составами. Если дворовый матч позже станет игрой, куда нужно твёрдо записаться, для этого уже есть переход к RSVP.express — он показан на этой странице. Еженедельному сбору твёрдый список гостей не нужен.',
        ],
      },
      {
        heading: 'Составы, манишки, мяч и кто бронирует поле',
        paragraphs: [
          'Делите составы, когда люди уже пришли. Обычный способ — два капитана набирают по очереди, или светлые футболки против тёмных, или манишки, если их кто-то принёс. В чате договоритесь, кто несёт мяч и в чьей сумке лежат манишки. ToGethered составы не делит, манишки не раздаёт, судью не назначает и поле не бронирует.',
          'Арендованную площадку держит один человек: он на связи с площадкой, а оплату вы закрываете между собой. Эту роль лучше передавать по кругу, чтобы она не стала постоянной должностью. Бот деньги не принимает. Для свободного поля в парке важнее точка сбора, чем бронь: «ближние ворота», а не адрес дома.',
          `Если кому-то тащить через город мяч и пакет с манишками, к своему плану можно добавить <strong>подвоз</strong>: нужно подвезти или есть свободные места, из какого района и сколько мест. На карточке в группе видно, сколько предложений подвезти и сколько запросов, без подробностей. ToGethered никого не сводит, маршруты не строит и деньги не считает. Короткая версия — в <a href="${faq}">вопросах</a>.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Сколько игроков нужно на мини-футбол 5 на 5?',
        a: 'По обычной практике — по пять человек в команде, обычно вместе с вратарём, то есть десять, чтобы заполнить обе стороны. Часто зовут двенадцать, чтобы игра состоялась, если двое не придут, и играют 4 на 4, если площадка уже забронирована, а людей меньше. Это договорённость группы, не статистика, и ToGethered минимум не задаёт.',
      },
      {
        q: 'Как собрать команду на мини-футбол каждую неделю?',
        a: 'Оставьте один день недели, одно время и одну площадку. Каждый публикует в ToGethered план — насколько вероятно, что придёт, — а до заранее выбранной точки «играем / не играем» вы смотрите день на месте. Карточка в Telegram-группе может показать это число. Поле бот не бронирует и составы не делит.',
      },
      {
        q: 'Что писать в чат, когда зовёшь на игру?',
        a: 'День, время, общее название места, сколько игроков нужно и когда вы решите. «Кто будет в четверг?» и срок ответа — этого достаточно. Напиши, нужно ли нести мяч и светлую или тёмную футболку.',
      },
      {
        q: 'Как относиться к ответу «может быть»?',
        a: 'Как к неуверенности, а не как к «да». В ToGethered «может быть» уведомляет тех, кто подписан на площадку, так же, как «скорее всего» и «точно», и ответ можно потом изменить. До точки «играем / не играем» решите, входит ли «может быть» в ваш минимум.',
      },
      {
        q: 'ToGethered делит составы или бронирует поле?',
        a: 'Нет. Составы компания делит, когда люди уже пришли, а бронь и оплату между собой держит кто-то один. Бот показывает, кто скорее всего придёт, и заметку о подвозе, если кто-то несёт мяч и манишки. Деньги он не принимает, манишки не раздаёт и команды не выбирает.',
      },
    ],
  };
}

function basketballGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const tool = localeHref(locale, '/tools/pickup-game-message/');
  const faq = localeHref(locale, '/faq/');
  const football = localeHref(locale, '/activities/football/');
  const hockey = localeHref(locale, '/activities/hockey/');
  const scoreboard = 'https://gameboard.live/basketball-scoreboard';
  const keepScore = 'https://gameboard.live/guides/how-to-keep-score-basketball';

  return {
    openingHtml: `<strong>Pickup basketball</strong> is an informal game where whoever turns up at the court splits into teams, with no club and no fixed roster. ToGethered keeps that weekly pickup run going today in a free <a href="${chatBots}">Telegram bot</a>: the usual court is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the pickup basketball group can see the likely number without a new poll. <strong>5v5</strong> means five players per side, <strong>3v3</strong> means three players per side, and <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, a free <a href="${tool}">pickup game message</a> for the basketball group chat, and the other <a href="${activities}">activities</a>.`,
    followUp: [
      'Pickup basketball lives or dies on headcount. Four people at the court is a shootaround; ten is a game. The problem is nobody knows which one they are driving across town for. The weekly aim is to get enough players to the court. Less coordination. More together.',
      'A weekly run fades in the thread, not at the hoop. By late afternoon the yeses, the maybes and the people who never answered are in one pile, and someone still has to decide whether to leave the house.',
      `The same missing number shows up for <a href="${football}">pickup football</a>, <a href="${localeHref(locale, '/activities/volleyball/')}">pickup volleyball</a> and <a href="${hockey}">hockey</a>. What follows is how to organise pickup basketball for a weekly pickup run: how many players, a standing court, a line for the basketball group chat, a cut-off before anyone travels, winners staying on, and who brings the ball. You can use those steps with no account. The bot is how that number sits on a card instead of in the thread.`,
    ],
    sectionsHeading: 'How to keep a weekly pickup basketball run going',
    sections: [
      {
        heading: 'How many players for full-court 5v5 and half-court 3v3',
        paragraphs: [
          'Treat the numbers below as common practice among casual groups. They are not a survey result, and the bot does not enforce them. A full court of 5v5 (five players per side) needs ten people to fill both teams. A common approach is to look for twelve, so two can sit a game out and the run still starts if two do not come. With eight or nine, groups often play four a side on the full court, or move to one hoop.',
          'Half-court 3v3 (three players per side) needs six people to fill both sides. That is the usual shape on a single hoop. With four or five, a common approach is two a side, or to wait a few minutes for one more. With two or three, do not pretend you have teams. A common approach is 21, a shooting game played to twenty-one points, usually with one ball and no fixed sides, or a shootaround, where people just shoot and there is nothing to win. Agree which of those you will do before anyone crosses town for it.',
          'ToGethered does not choose that minimum, split the teams, or call the run off. It shows how likely people are, so the group can apply the number it already agreed.',
        ],
      },
      {
        heading: 'Pick a standing evening and a court',
        paragraphs: [
          'Agree the same weekday and the same tip-off before you argue about who brings the ball. A Tuesday evening is a common choice after work. A weekend morning works when weeknights are already full. Weekly is the usual rhythm. Fortnightly works if diaries are tight. There are two kinds of court, and they need different decisions. A public outdoor court has no booking: you turn up and share the hoops with whoever else is there. An indoor hall is booked and paid for: one person holds the slot, and the group settles the cost among themselves. In any chat you might forward, a general name is enough. “The usual outdoor court” or “the indoor hall” will do. Do not publish a private address, a door code, or a real group’s home gym on a public page.',
          `In ToGethered that court is a <a href="${spots}">spot</a>. Someone adds it once in the Telegram bot, and it stays there week after week. You are not creating a new event every Tuesday. People who follow the court can limit that to the weekdays they actually play, and they hear when someone posts a plan. You can open a public spot-day with no account and see how many people are coming, not their names. Posting an intent, or following the court, needs an account. The <a href="${faq}">FAQ</a> explains why.`,
          `Bind one Telegram group to that one court, then type <code>/date</code> for the day of the run. The command posts a live card, or refreshes the card already in the chat. It does not create a new event. The day is read in UTC (Coordinated Universal Time), not in the court’s local time. The <a href="${groupGuide}">Telegram meetup bot guide</a> lists the words the command accepts. The card will not decide that you have enough people, split the teams, or chase anyone who has stayed quiet. The buttons I’m going and Maybe do not store a reply. They open a private chat, and the intent exists only after you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. Adding the court can also offer a link to today’s or tomorrow’s run, which you paste into the chat yourself. A person who is not signed in sees how many people are coming, not who they are.`,
        ],
      },
      {
        heading: 'A message for the basketball group chat',
        paragraphs: [
          'When the chat you already use still needs one line, keep it to the facts. This is an illustration, not a real group or a real court:',
        ],
        template: {
          text: 'Run on Tuesday 19:00 — who’s in?\nUsual outdoor court. Full-court 5v5 if we have 10; half-court 3v3 if we have 6.\nPlease reply by Monday 18:00: yes / maybe / no.\nUnder 6, it’s 21 or a shootaround — say if that trip is still worth it.\nOne of us brings the ball.',
        },
      },
      {
        heading: 'Paste it, or keep the number on the card',
        paragraphs: [
          `A free <a href="${tool}">pickup game message</a> fills in a first call, a reminder, a we’re-short note, or a run-on / run-off line from details you type. It runs in the browser and does not store or send the message. Paste it into the basketball group chat. ToGethered posts in Telegram today. WhatsApp is in plans, with no date, and the bot will not send this message for you.`,
          'Post it when people already look at the chat, and put the cut-off in the first message. If you are short, say how many more you need and which smaller game you will play. If the run is off, say so in that same chat before anyone has left home.',
        ],
      },
      {
        heading: 'Set a go/no-go before anyone travels',
        paragraphs: [
          'Pick a moment when you will look at the likely numbers and decide whether the trip is worth it. For a Tuesday 19:00 run, Monday evening is a common choice, because people can still change the next day. A court you can walk to can wait until the afternoon of the run. If someone has paid for an indoor hall, set the cut-off early enough to release the booking on the terms you agreed with the hall. Those terms belong to the hall. This page cannot state them.',
          'Agree the smallest number you will travel for, and keep that number stable. A common approach: ten before you call it full-court 5v5, six before you call it half-court 3v3, and below that only if you have already agreed that 21 or a shootaround is worth the trip. A walkable court can use a lower bar than a drive across town. ToGethered does not cancel the run and does not know your minimum.',
          'Before the cut-off, open the <strong>spot-day</strong> — everyone’s intents for that court on that date — or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “4 going (1 likely) · 2 maybe”. Those figures describe the card, not a real group. Count yes and likely toward your minimum, and decide in advance whether maybes count. If you are short, say the run is off, or name the smaller game and how many more people you still need.',
        ],
      },
      {
        heading: 'What to do with “maybe”',
        paragraphs: [
          `A maybe is not a polite yes, and it is not a place held on a team. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I can make it if the last meeting ends on time” is real information. Only maybe, likely and yes notify people following the court; no and unlikely stay quiet. Change your mind when you know more. That is expected, not rude. The <a href="${faq}">FAQ</a> covers the scale.`,
          'Before the cut-off, one line to the people who said maybe is enough. Do not hold an indoor booking open for a maybe that was never going to become a yes, if your rule was to travel only with full sides. If the run later becomes a fixture people must commit to, that is the RSVP.express handoff already on this page. A weekly pickup run does not need a firm guest list.',
        ],
      },
      {
        heading: 'Winners stay, next game up, and picking teams',
        paragraphs: [
          'On a public outdoor court you often share the hoop. A common approach, once more people are waiting than one game can hold, is winners stay: the side that just won keeps the court, and the next group comes on. That waiting group is often called next. On a full court, next is usually five players. On a half court, it is usually three. If several groups are waiting, the usual courtesy is one game and then you rotate off, rather than one side holding the hoop all evening. A booked hall is different: you already have the floor for the slot, so you rotate substitutes inside your own group instead of treating other people in the building as next.',
          'Agree that rule in the chat before you arrive, so you are not inventing it on the sideline. Pick the teams once people are actually there. A common approach is two captains choosing in turn, or light shirts against dark shirts. ToGethered does not pick teams, keep a next-game queue, or decide who stays on. The spot-day tells you how many people are likely to be there, which is what you need in order to know whether a next group will exist at all.',
          `Once people are on the court, keeping score is a separate job from organising the run. If you want to keep score for pickup basketball, use <a href="${scoreboard}" rel="noopener">GameBoard’s free basketball scoreboard</a>. GameBoard also has a guide on <a href="${keepScore}" rel="noopener">how to keep score in basketball</a>. ToGethered does not keep the score.`,
        ],
      },
      {
        heading: 'Who brings the ball, and who pays for the hall',
        paragraphs: [
          'Name, in the chat, who brings a ball that is pumped, and rotate that job so it does not settle on one person forever. An indoor hall adds a second job: one person is the contact with the hall and pays the invoice, and everyone else pays them back in whatever way the group already uses. The bot does not take payment, hold a booking, or chase the people who owe a share. A public outdoor court needs a meeting point more than a booking. “The near hoop” is enough. A street address is not.',
          `If the ball has to come across town, that person can add a <strong>lift</strong> on their intent: that they need a ride or can offer seats, from which area, and how many seats. The group card shows lift counts only: how many lifts are offered and how many people need one, not the details. ToGethered does not pair people, plan a route, or handle money. The <a href="${faq}">FAQ</a> has the short version.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How many players do you need for pickup basketball?',
        a: 'Common practice for a full court is 5v5, five players per side, so ten people fill both teams. A half court is usually 3v3, three players per side, so six fill both sides. With fewer, groups often play 21, a shooting game to twenty-one points, or a shootaround. That is a group agreement, not a statistic, and ToGethered does not set the minimum.',
      },
      {
        q: 'How do you organise a weekly pickup basketball run?',
        a: 'Keep one weekday, one tip-off and one court. Each person posts an intent in ToGethered — how likely they are to be there — and you read the spot-day before a cut-off you agreed, including the smallest number worth travelling for. The Telegram bot can show that number on a group card. It does not book a hall or pick the teams.',
      },
      {
        q: 'What should a basketball group-chat message say?',
        a: 'Day, time, a general court name, whether you are aiming for a full court or a half court, how many people you need, and when you will decide. “Run on Tuesday 19:00 — who’s in?” plus a reply-by time is enough. Say who is bringing the ball.',
      },
      {
        q: 'How should a pickup basketball group treat a maybe?',
        a: 'Treat it as uncertain, not as a yes. In ToGethered, maybe notifies people following the court, the same way likely and yes do, and the person can change it later. Decide before the cut-off whether maybes count toward the number you will travel for.',
      },
      {
        q: 'Does ToGethered pick the teams or book the hall?',
        a: 'No. The group picks teams after people arrive, and one person holds any hall booking and the payment you settle yourselves. The bot shows who is likely to come, and a lift note if someone is carrying the ball. The group card shows lift counts only. It does not take payment or run a winners-stay queue.',
      },
    ],
  };
}

function basketballGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const tool = localeHref(locale, '/tools/pickup-game-message/');
  const faq = localeHref(locale, '/faq/');
  const football = localeHref(locale, '/activities/football/');
  const hockey = localeHref(locale, '/activities/hockey/');
  const scoreboard = 'https://gameboard.live/basketball-scoreboard';
  const keepScore = 'https://gameboard.live/guides/how-to-keep-score-basketball';

  return {
    openingHtml: `<strong>Дворовый баскетбол</strong> — это неформальная игра, где на площадку приходят кто смог и делятся на команды: клуба и постоянного состава нет. Собрать игру в баскетбол каждую неделю сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a> ToGethered: привычная площадка — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и видно, сколько нас скорее всего будет, без нового опроса. <strong>5 на 5</strong> — по пять игроков в команде, <strong>3 на 3</strong> — по три; уличный 3 на 3 чаще называют <strong>стритболом</strong>. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой, бесплатный <a href="${tool}">шаблон сообщения для дворовой игры</a>, если текст ты по-прежнему пишешь сам, и остальные <a href="${activities}">занятия</a>.`,
    followUp: [
      'Дворовый баскетбол держится на явке. Четверо на площадке — это разминка; десять — уже игра. Беда в том, что никто не знает, ради чего именно едет через весь город. Каждую неделю нужно собрать достаточно игроков на площадку — следите за своей площадкой и решайте, кого подвезти. Смотрите вероятное число до выезда. Меньше суеты. Больше вместе.',
      'Обычно такой сбор рассыпается не на площадке, а в переписке. К вечеру «точно», «может быть» и молчание уже в одной куче, и кто-то всё равно должен решить, выходить ли из дома.',
      `Тот же вопрос с числом есть у <a href="${football}">дворового футбола</a>, <a href="${localeHref(locale, '/activities/volleyball/')}">дворового волейбола</a> и <a href="${hockey}">хоккея</a>. Ниже — как собрать игру в баскетбол, если компания хочет выходить каждую неделю: сколько игроков на всю площадку и на стритбол, постоянный вечер, сообщение в чат, точка «едем / не едем», кто остаётся на кольце и кто несёт мяч. Эти шаги работают и без бота. Бот нужен тогда, когда число хочется открыть на карточке, а не собирать по репликам.`,
    ],
    sectionsHeading: 'Как каждую неделю собирать игру в баскетбол',
    sections: [
      {
        heading: 'Сколько игроков на всю площадку и на стритбол',
        paragraphs: [
          'Числа ниже — обычная практика дворовых компаний, а не результат опроса и не правило, которое применяет бот. На всю площадку выходят 5 на 5, по пять человек в команде: десять игроков заполняют обе стороны. Часто зовут двенадцать — двое могут передохнуть, и сбор жив, если двое не придут. Если вас восемь или девять, нередко играют по четверо на всю площадку или уходят на одно кольцо.',
          'Стритбол — это 3 на 3 на половине площадки, по три человека в команде: шестерых хватает, чтобы заполнить обе стороны. Так обычно играют на одном кольце. Если вас четверо или пятеро, часто играют два на два или ждут пару минут ещё одного. Если двое или трое, не делайте вид, что есть составы. Обычный выход — игра «21», броски до двадцати одного очка, как правило одним мячом и без постоянных команд, или просто броски, где нечего выигрывать. Договоритесь, какой из этих вариантов ваш, до того как кто-то поедет через город.',
          'ToGethered этот минимум не выбирает, составы не делит и сбор за вас не отменяет. Он показывает, насколько вероятно, что люди придут, чтобы компания применила уже согласованное число.',
        ],
      },
      {
        heading: 'Постоянный вечер и постоянная площадка',
        paragraphs: [
          'Сначала договоритесь об одном и том же дне недели и одном и том же времени — кто несёт мяч, можно решить следом. Вечер вторника — обычный ритм после работы. Утро выходного подходит, если будни и так заняты. Обычно играют каждую неделю; раз в две недели тоже нормально, если недели плотные. Площадки бывают двух видов, и решения у них разные. Уличная площадка без брони: пришли и делите кольца с теми, кто уже там. Зал бронируют и оплачивают: слот держит один человек, а деньги компания закрывает между собой. В чате, который могут переслать, хватит общего названия: «привычная уличная площадка» или «зал». Не публикуйте частный адрес, код от двери и не ставьте на открытую страницу настоящую компанию вместе с её залом.',
          `В ToGethered эта площадка — <a href="${spots}">место</a>. Кто-то добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Новое событие каждый вторник создавать не нужно. Те, кто подписался, могут ограничить подписку днями, когда реально играют, и узнают, когда кто-то публикует план. Публичный день на месте можно открыть без аккаунта: видно, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться на площадку, аккаунт нужен — почему, написано в <a href="${faq}">вопросах</a>.`,
          `Привяжи одну группу в Telegram к этой одной площадке и напиши <code>/date</code> на день сбора. Команда публикует живую карточку или обновляет ту, что уже висит в чате. Новое событие она не создаёт. День считается по UTC (всемирное координированное время), а не по местному времени площадки. Точные слова команды — в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка не решает, что вас достаточно, составы не делит и молчунов не тормошит. Кнопки I’m going и Maybe ответ не сохраняют: они открывают личный чат, и план появится, только если ты сам дойдёшь до конца шага через <code>/togethered</code> или <code>/menu</code>. Когда место добавлено, бот может предложить ссылку на сегодняшний или завтрашний сбор — её вставляешь в чат сам. Без входа видно число, а не имена.`,
        ],
      },
      {
        heading: 'Сообщение в баскетбольный чат',
        paragraphs: [
          'Если в чате, которым вы и так пользуетесь, всё ещё нужна одна реплика — пусть в ней будут только факты. Это пример, а не настоящая компания и не настоящая площадка:',
        ],
        template: {
          text: 'Сбор во вторник в 19:00 — кто будет?\nПривычная уличная площадка. 5 на 5 на всю площадку, если нас 10; стритбол 3 на 3, если нас 6.\nОтветьте, пожалуйста, до понедельника 18:00: точно / может быть / нет.\nЕсли меньше шести — игра «21» или просто броски. Напишите, стоит ли тогда ехать.\nМяч берёт кто-то один.',
        },
      },
      {
        heading: 'Вставь текст или оставь число на карточке',
        paragraphs: [
          `Бесплатный <a href="${tool}">шаблон сообщения для дворовой игры</a> собирает первый сбор, напоминание, короткую просьбу, что людей не хватает, или строку «сбор будет» / «сбора не будет» по тем данным, которые ты вводишь. Он работает в браузере и не сохраняет и не отправляет сообщение. Вставь его в баскетбольный чат. Сегодня ToGethered пишет в Telegram. WhatsApp в планах, без даты, и это сообщение бот за тебя не отправит.`,
          'Пиши тогда, когда в чат и так заглядывают, и крайний срок поставь уже в первом сообщении. Если людей не хватает, скажи, сколько ещё нужно и во что тогда играете. Если сбора не будет, напиши об этом в том же чате, пока никто не вышел из дома.',
        ],
      },
      {
        heading: 'Поставьте точку «едем / не едем»',
        paragraphs: [
          'Выберите момент, когда вы смотрите на вероятное число и решаете, стоит ли ехать. Для сбора во вторник в 19:00 часто берут вечер понедельника: следующий день ещё можно переиграть. До площадки, до которой можно дойти пешком, решение может подождать до дня сбора. Если зал уже оплачен, поставьте точку достаточно рано, чтобы успеть отменить бронь на тех условиях, о которых вы договорились с залом. Эти условия — их, и эта страница их не формулирует.',
          'Заранее зафиксируйте наименьшее число, ради которого вы вообще едете, и не меняйте его каждую неделю. Обычный ориентир: десять, чтобы назвать это 5 на 5 на всю площадку; шесть — для стритбола 3 на 3; меньше — только если вы уже согласились, что игра «21» или просто броски стоят поездки. Площадка, до которой можно дойти пешком, может жить с меньшим порогом, чем дорога через город. ToGethered сбор не отменяет и ваш минимум не знает.',
          'До этой точки открой <strong>день на месте</strong> — все планы на эту площадку в эту дату — или карточку в группе. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно, в форме «4 going (1 likely) · 2 maybe». Эти цифры описывают карточку, а не настоящую компанию. К вашему минимуму считайте «точно» и «скорее всего», а входит ли в него «может быть» — решите заранее. Если до числа не хватает, напишите, что сбора не будет, или назовите игру поменьше и сколько людей ещё нужно.',
        ],
      },
      {
        heading: 'Что делать с «может быть»',
        paragraphs: [
          `«Может быть» — это не вежливое «да» и не занятое место в составе. В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «успею, если последняя планёрка кончится вовремя» — настоящая информация. Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на площадку; «нет» и «вряд ли» остаются тихими. Передумать, когда узнаешь больше, — нормально, а не невежливо. Шкала разобрана в <a href="${faq}">вопросах</a>.`,
          'До точки «едем / не едем» хватит одной реплики тем, кто ответил «может быть». Не держи оплаченный зал в надежде, что «может быть» в последнюю минуту станет «точно», если вы договорились ехать только полными составами. Если дворовый сбор позже станет игрой, куда нужно твёрдо записаться, для этого уже есть переход к RSVP.express — он показан на этой странице. Еженедельному сбору твёрдый список гостей не нужен.',
        ],
      },
      {
        heading: 'Победители остаются, и как делят составы',
        paragraphs: [
          'На уличной площадке кольцо часто общее. Когда ждущих больше, чем влезает в одну игру, обычная договорённость — победители остаются: сторона, которая только что выиграла, держит площадку, а следующая группа выходит на них. На всю площадку в этой следующей группе обычно пять человек, на половине — трое. Если таких групп несколько, вежливый порядок — одна игра, и вы уступаете кольцо, а не держите его весь вечер. С залом иначе: площадка на этот слот уже ваша, поэтому запасные крутятся внутри своей компании, а не считаются «следующими» вместе с чужими людьми в здании.',
          'Эту договорённость лучше написать в чате до выхода, чтобы не придумывать её уже у кольца. Составы делите, когда люди уже пришли. Обычный способ — два капитана набирают по очереди или светлые майки против тёмных. ToGethered составы не делит, очередь на следующую игру не ведёт и не решает, кто остаётся. День на месте показывает, сколько людей скорее всего будет, — по этому числу и видно, появится ли следующая группа вообще.',
          `Когда люди уже на площадке, счёт — отдельная задача, не сбор компании. Если нужно вести счёт на дворовом баскетболе, можно взять <a href="${scoreboard}" rel="noopener">бесплатное баскетбольное табло GameBoard</a>. У GameBoard есть гид: <a href="${keepScore}" rel="noopener">как вести счёт в баскетболе</a>. Счёт ToGethered не ведёт.`,
        ],
      },
      {
        heading: 'Кто несёт мяч и кто платит за зал',
        paragraphs: [
          'В чате назовите, кто несёт накачанный мяч, и передавайте эту роль по кругу, чтобы она не прилипла к одному человеку. У зала есть вторая роль: один человек на связи с залом и оплачивает счёт, а остальные возвращают ему долю так, как компания уже привыкла. Бот деньги не принимает, бронь не держит и должников не ищет. Уличной площадке важнее точка сбора, чем бронь: «ближнее кольцо», а не адрес дома.',
          `Если мяч нужно везти через город, к своему плану можно добавить <strong>подвоз</strong>: нужно подвезти или есть свободные места, из какого района и сколько мест. На карточке в группе — только счёт подвоза: сколько предложений подвезти и сколько запросов, без подробностей. ToGethered никого не сводит, маршруты не строит и деньги не считает. Короткая версия — в <a href="${faq}">вопросах</a>.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Сколько игроков нужно, чтобы собрать игру в баскетбол?',
        a: 'По обычной практике на всю площадку выходят 5 на 5, по пять человек в команде, то есть десять, чтобы заполнить обе стороны. Стритбол — это 3 на 3 на половине, по три человека, то есть шесть. Если людей меньше, часто играют в «21» — броски до двадцати одного очка — или просто бросают. Это договорённость компании, не статистика, и ToGethered минимум не задаёт.',
      },
      {
        q: 'Как каждую неделю собирать игру в баскетбол?',
        a: 'Оставьте один день недели, одно время и одну площадку. Каждый публикует в ToGethered план — насколько вероятно, что придёт, — а до заранее выбранной точки «едем / не едем» вы смотрите день на месте, включая наименьшее число, ради которого стоит ехать. Карточка в Telegram-группе может показать это число. Зал бот не бронирует и составы не делит.',
      },
      {
        q: 'Что писать в баскетбольный чат?',
        a: 'День, время, общее название площадки, вся она или половина, сколько людей нужно и когда вы решите. «Сбор во вторник в 19:00 — кто будет?» и срок ответа — этого достаточно. Напиши, кто несёт мяч.',
      },
      {
        q: 'Как относиться к ответу «может быть»?',
        a: 'Как к неуверенности, а не как к «да». В ToGethered «может быть» уведомляет тех, кто подписан на площадку, так же, как «скорее всего» и «точно», и ответ можно потом изменить. До точки «едем / не едем» решите, входит ли «может быть» в число, ради которого вы едете.',
      },
      {
        q: 'ToGethered делит составы или бронирует зал?',
        a: 'Нет. Составы компания делит, когда люди уже пришли, а бронь зала и оплату между собой держит кто-то один. Бот показывает, кто скорее всего придёт, и заметку о подвозе, если кто-то везёт мяч. На карточке — только счёт подвоза. Деньги он не принимает и очередь «победители остаются» не ведёт.',
      },
    ],
  };
}

function hikingGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const climbing = localeHref(locale, '/activities/climbing/');
  const trailRunning = localeHref(locale, '/activities/trail-running/');
  const yoga = localeHref(locale, '/activities/yoga/');
  const running = localeHref(locale, '/activities/running/');
  const metOffice = 'https://weather.metoffice.gov.uk/specialist-forecasts/mountain';
  const bmc = 'https://www.thebmc.co.uk/en/hill-walking-safety';
  const nps = 'https://www.nps.gov/articles/hiking-safety.htm';
  const hydromet = 'https://meteoinfo.ru/';

  return {
    openingHtml: `<strong>A group hike</strong> is a walk that a loose group of friends takes together, usually on the same weekday, with no club and no fixed list of who must come. ToGethered keeps that hike going today in a free <a href="${chatBots}">Telegram bot</a>: the meeting point is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the hiking group can see who is likely in without a new poll. <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, and the other <a href="${activities}">activities</a>.`,
    followUp: [
      'The hike usually fades in the chat, not on the trail. Someone asks who is in, a few people say yes, a few say they will decide when they see the forecast, and by Friday night nobody knows whether to drive to the trailhead.',
      `The same loose attendance shows up for <a href="${climbing}">climbing</a>, <a href="${trailRunning}">trail running</a>, a <a href="${yoga}">self-organised yoga group</a> and a <a href="${running}">social running club</a>. What follows is hiking group planning you can use on its own: a standing day, a public meeting point, maybes, a weather cut-off, lifts, a message you can copy, and what each person brings. The bot is there when you want that headcount to live outside the thread.`,
    ],
    sectionsHeading: 'How to organise a regular group hike',
    sections: [
      {
        heading: 'Pick a regular day and a clear meeting point',
        paragraphs: [
          'Agree the same weekday and the same start time before you argue about the route. A Saturday morning is a common choice for an informal group. A short local walk can sit on a weekday evening. Fortnightly works if diaries are tight. The group hike meeting point has to be obvious to someone who has not been before, and it has to be public. “The car park at the trailhead” or “the bus stop the route already names” is the shape of it. In any chat you might forward, a general name is enough. Do not publish a private address, a gate code, or a real group’s home trail on a public page.',
          `In ToGethered that meeting point is a <a href="${spots}">spot</a>: someone adds it once in the Telegram bot, and it stays there week after week. People who follow it can limit that to the weekdays they actually walk, and they hear when someone posts a plan. Nobody has to create a new event each week. You can look at a public spot-day without an account and see how many people are coming, not their names. Posting an intent, or following the meeting point, needs an account — the <a href="${faq}">questions</a> explain why.`,
          `Once a Telegram group is bound to that one spot, <code>/date</code> posts or refreshes a live card for the day you walk. The day is resolved in UTC (Coordinated Universal Time), not in local time. The <a href="${groupGuide}">Telegram meetup bot guide</a> lists the exact words the command accepts. The card does not check the weather, set a minimum, or chase replies. Tapping I’m going or Maybe on the card does not save an answer. It opens a private chat, and the intent is posted only if you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. When the spot is added, the bot can also offer a link to today’s or tomorrow’s hike to paste into the chat. Someone who is not signed in sees the count, not the names.`,
        ],
      },
      {
        heading: 'Maybes, and people who wait for the forecast',
        paragraphs: [
          `A maybe is not a polite yes, and it is not a promise to be at the trailhead. People who decide when they see the forecast should say maybe, not yes. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I’ll come if the morning is dry” is real information. Only maybe, likely and yes notify people following the meeting point; no and unlikely stay quiet. Change your mind when the forecast is in. That is expected, not rude. The <a href="${faq}">questions</a> cover the scale.`,
          'Before the cut-off, one line to the people who said maybe is enough. Do not hold the hike open for a maybe that was never going to become a yes, if you had already agreed you needed a fuller group. If the walk later becomes a booked trip people must commit to, that is the RSVP.express handoff already on this page. A regular informal hike does not need a firm guest list.',
        ],
      },
      {
        heading: 'Set a go/no-go for the weather',
        paragraphs: [
          'Pick a time when you will look at the forecast and the likely numbers and decide. For a Saturday morning hike, Friday evening is a common choice: the overnight forecast is in, and people can still change the morning. A short local walk with nothing booked can wait until that morning. If you have paid for a minibus or a car park, set the cut-off early enough to cancel on the terms you agreed with whoever you paid. Those terms are theirs. This page cannot state them.',
          'ToGethered does not read the forecast and does not cancel the hike. Before the cut-off, check the official weather for where you are walking, and open the <strong>spot-day</strong> — everyone’s intents for that meeting point on that date — or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “4 going (1 likely) · 2 maybe”. Those figures describe the card, not a real group. Agree in advance how many people make the hike worth doing, whether maybes count, and who will say so in the chat if it is off. The bot does not set that number.',
        ],
      },
      {
        heading: 'Share lifts to the trailhead',
        paragraphs: [
          `Trailheads are often a drive from where people live. Sharing a lift — car-sharing to the trailhead for people who were already going, not a ride-share service — is a common way an informal group gets there. Someone who can offer seats, or who needs a ride, adds a <strong>lift</strong> on their intent: which area they are leaving from, and how many seats. The group card shows lift counts only: how many offers and how many needs. ToGethered does not pair people, plan a route, or handle money. Chip in for fuel if that is your arrangement; it stays between you. The <a href="${faq}">questions</a> have the short version.`,
        ],
      },
      {
        heading: 'A message for the weekend hiking group chat',
        paragraphs: [
          'The weekend hiking group chat still needs one short line when you want a nudge where people already look. This is an illustration, not a real group or a real trailhead:',
        ],
        template: {
          text: 'Saturday hike — who’s in?\n08:30 at the car park at the trailhead.\nReply by Friday 18:00: yes / maybe / no.\nMaybe means you will decide on the forecast.\nSay if you can offer a lift or need one.',
        },
      },
      {
        heading: 'Paste it into the chat you already use',
        paragraphs: [
          'ToGethered posts in Telegram today. WhatsApp is in plans, with no date, and the bot will not send this message for you. Paste the line into the chat the group already uses. Say the cut-off in the first message. If the hike is off, say so in that same chat, early enough that people can change the morning.',
        ],
      },
      {
        heading: 'What each person brings',
        paragraphs: [
          'Agree in the chat what each person brings for this route: water, a layer for wind or rain, and food for the time you expect to be out. If one person is carrying the map, or a small first-aid kit for the group, name that once so it is not left at home. ToGethered does not build a kit list and does not check what anyone packed. What a harder day needs on top of that depends on the route and the forecast. That sits with the official advice below, not in the bot.',
        ],
      },
      {
        heading: 'Check the official advice',
        paragraphs: [
          `Before you leave, check the official weather and the official trail advice for where you are walking. In the United Kingdom, the <a href="${metOffice}" rel="noopener">Met Office mountain forecast</a> covers hill weather, and the <a href="${bmc}" rel="noopener">British Mountaineering Council</a> publishes hill-walking safety notes. In a national park in the United States, the <a href="${nps}" rel="noopener">National Park Service Hike Smart</a> page is the public safety note. In Russia, the <a href="${hydromet}" rel="noopener">Hydrometeorological Center of Russia</a> publishes the forecast. Those pages are theirs. ToGethered does not check the weather, the route, or your kit, and it will not navigate you off a hill. It is not a safety or navigation tool.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How do you organise a group hike?',
        a: 'Agree one weekday, one start time and one public meeting point. Each person posts an intent in ToGethered — how likely they are to be there — and you read the spot-day before a weather cut-off you agreed. The Telegram bot can show that on a group card. It does not read the forecast or cancel the hike.',
      },
      {
        q: 'Where should the hiking group meet?',
        a: 'Somewhere public and obvious, such as the car park at the trailhead. Keep a general name. Do not put a private address or a real group’s home trail on a public page. In ToGethered that place is a spot you add once.',
      },
      {
        q: 'How should a hiking group treat a maybe?',
        a: 'Treat it as uncertain, not as a yes. People who are waiting on the forecast should say maybe, then update it. In ToGethered, maybe notifies people following the meeting point, the same way likely and yes do. Decide before the cut-off whether maybes count.',
      },
      {
        q: 'How do you share a lift to the trailhead?',
        a: 'On your intent, say you need a ride or can offer seats, from which area, and how many seats. The group card shows how many offers and how many needs, not the details. ToGethered does not pair people, plan the drive, or take money.',
      },
      {
        q: 'Does ToGethered check the weather or the route?',
        a: 'No. You check the official forecast and trail advice for where you are walking, and the group decides the go/no-go. ToGethered shows who is likely to come, and a lift note if someone is driving. It is not a safety or navigation tool.',
      },
    ],
  };
}

function hikingGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const climbing = localeHref(locale, '/activities/climbing/');
  const trailRunning = localeHref(locale, '/activities/trail-running/');
  const yoga = localeHref(locale, '/activities/yoga/');
  const running = localeHref(locale, '/activities/running/');
  const metOffice = 'https://weather.metoffice.gov.uk/specialist-forecasts/mountain';
  const bmc = 'https://www.thebmc.co.uk/en/hill-walking-safety';
  const nps = 'https://www.nps.gov/articles/hiking-safety.htm';
  const hydromet = 'https://meteoinfo.ru/';

  return {
    openingHtml: `<strong>Поход с друзьями</strong> — это выход, куда собирается свободная компания, обычно в один и тот же день, без клуба и без твёрдого списка, кто обязан прийти. Собрать группу в поход сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a>: точка сбора — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и видно, кто скорее всего идёт, без нового опроса. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой и остальные <a href="${activities}">занятия</a>.`,
    followUp: [
      'Обычно такой выход затихает не на тропе, а в чате. Кто-то пишет «кто идёт в субботу?», несколько человек отвечают «да», несколько — «посмотрю прогноз», и к вечеру пятницы никто не знает, ехать ли к началу маршрута.',
      `Тот же вопрос с гибкой явкой есть у <a href="${climbing}">скалолазания</a>, <a href="${trailRunning}">трейлраннинга</a>, <a href="${yoga}">йоги с компанией</a> и <a href="${running}">бегового клуба для своих</a>. Ниже — как организовать поход с друзьями на практике: постоянный день, понятная точка сбора, «может быть», точка «идём / не идём» по погоде, подвоз, сообщение, которое можно скопировать, и кто что берёт. Этим шагам бот не обязателен. Он пригождается, когда явку хочется видеть на карточке, а не вычитывать из чата.`,
    ],
    sectionsHeading: 'Как собрать группу в поход',
    sections: [
      {
        heading: 'Постоянный день и ясная точка сбора',
        paragraphs: [
          'Сначала договоритесь об одном и том же дне недели и одном и том же времени выхода — маршрут можно выбрать, когда уже ясно, кто идёт. Субботнее утро — обычный ритм для свободной компании. Короткий круг рядом с домом может стоять и в будний вечер. Раз в две недели тоже нормально, если недели плотные. Точка сбора должна быть понятна тому, кто там ещё не был, и стоять на виду, а не во дворе за калиткой. «Парковка у начала тропы» или «остановка, которую маршрут и так называет» — такого названия достаточно. В чате, который могут переслать, хватит этого общего названия. Не публикуйте частный адрес или код от калитки и не ставьте на открытую страницу настоящую компанию вместе с её маршрутом.',
          `В ToGethered эта точка сбора — <a href="${spots}">место</a>: кто-то добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Те, кто подписался, могут ограничить подписку днями, когда реально ходят, и узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно. Публичный день на месте можно открыть без аккаунта: видно, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться на точку сбора, аккаунт нужен — почему, написано в <a href="${faq}">вопросах</a>.`,
          `Когда группа в Telegram привязана к этому одному месту, команда <code>/date</code> публикует или обновляет живую карточку на день выхода. День считается по UTC (всемирное координированное время), а не по местному. Точные слова команды — в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка погоду не смотрит, минимум не задаёт и ответы не выпрашивает. Кнопки I’m going и Maybe ответ не сохраняют: они открывают личный чат, и план появится, только если ты сам дойдёшь до конца шага через <code>/togethered</code> или <code>/menu</code>. Когда место добавлено, бот может предложить ссылку на сегодняшний или завтрашний выход — её можно вставить в чат. Без входа видно число, а не имена.`,
        ],
      },
      {
        heading: '«Может быть» и те, кто ждёт прогноз',
        paragraphs: [
          `«Может быть» — это не вежливое «да» и не обещание стоять у начала тропы. Кто решит, только увидев прогноз, так и пишет: «может быть», а не «точно». В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «приду, если утро будет сухое» — настоящая информация. Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на точку сбора; «нет» и «вряд ли» остаются тихими. Передумать, когда прогноз уже есть, — нормально, а не невежливо. Шкала разобрана в <a href="${faq}">вопросах</a>.`,
          'До точки «идём / не идём» хватит одной реплики тем, кто ответил «может быть». Не откладывай решение в надежде, что «может быть» в последнюю минуту станет «точно», если вы уже договорились идти более полным составом. Если прогулка позже станет поездкой, куда нужно твёрдо записаться, для этого уже есть переход к RSVP.express — он показан на этой странице. Регулярному походу с друзьями твёрдый список гостей не нужен.',
        ],
      },
      {
        heading: 'Поставьте точку «идём / не идём»',
        paragraphs: [
          'Выберите момент, когда вы смотрите прогноз и вероятное число и решаете. Для субботнего утра часто берут вечер пятницы: ночной прогноз уже есть, и утро ещё можно переиграть. Короткий выход рядом с домом, без оплаты, может подождать до самого утра. Если вы уже заплатили за микроавтобус или парковку, поставьте точку достаточно рано, чтобы успеть отменить на тех условиях, о которых вы договорились с тем, кому платили. Эти условия — их, и эта страница их не формулирует.',
          'ToGethered прогноз не читает и поход за вас не отменяет. До этой точки посмотри официальную погоду там, куда идёшь, и открой <strong>день на месте</strong> — все планы на эту точку сбора в эту дату — или карточку в группе. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно, в форме «4 going (1 likely) · 2 maybe». Эти цифры описывают карточку, а не настоящую компанию. Заранее решите, при каком числе выход ещё имеет смысл, входит ли в него «может быть» и кто напишет в чат, если похода не будет. Это число бот не задаёт.',
        ],
      },
      {
        heading: 'Подвоз до начала тропы',
        paragraphs: [
          `До начала тропы часто ещё ехать. Подвоз — это доехать одной машиной тем, кто и так туда собирался, а не сервис попуток. Кто может взять пассажиров или кому нужно место, добавляет к своему плану <strong>подвоз</strong>: из какого района выезжает и сколько мест. На карточке в группе — только счёт: сколько предложений подвезти и сколько запросов. ToGethered никого не сводит, маршруты не строит и деньги не считает. Скинуться на бензин — если так договорились; это между вами. Короткая версия — в <a href="${faq}">вопросах</a>.`,
        ],
      },
      {
        heading: 'Сообщение в чат на выходные',
        paragraphs: [
          'Если в чате, где вы и так собираете субботний поход, нужна короткая реплика — пусть она будет короткой. Это пример, а не настоящая компания и не настоящее начало тропы:',
        ],
        template: {
          text: 'Субботний поход — кто идёт?\n08:30, парковка у начала тропы.\nОтветьте, пожалуйста, до пятницы 18:00: точно / может быть / нет.\n«Может быть» значит: решу по прогнозу.\nНапишите, если можете подвезти или вам нужно место в машине.',
        },
      },
      {
        heading: 'Вставь текст в чат, который уже есть',
        paragraphs: [
          'Сегодня ToGethered пишет в Telegram. WhatsApp в планах, без даты, и это сообщение бот за тебя не отправит. Вставь текст в тот чат, которым компания уже пользуется. Крайний срок поставь уже в первом сообщении. Если похода не будет, напиши об этом в том же чате, пока утро ещё можно переиграть.',
        ],
      },
      {
        heading: 'Кто что берёт с собой',
        paragraphs: [
          'В чате договоритесь, что каждый берёт на этот маршрут сам: воду, слой от ветра или дождя и еду на то время, которое собираетесь быть на ходу. Если карту или небольшую аптечку на компанию несёт один человек, напишите это один раз, чтобы это не осталось дома. ToGethered список вещей не составляет и не проверяет, что у кого в рюкзаке. Что нужно сверх этого на более серьёзный день, зависит от маршрута и прогноза. Это уже официальные советы ниже, а не функция бота.',
        ],
      },
      {
        heading: 'Официальный прогноз',
        paragraphs: [
          `Перед выходом смотри официальный прогноз и советы по тропе там, куда идёшь. По России прогноз публикует <a href="${hydromet}" rel="noopener">Гидрометцентр России</a>. Для холмов Великобритании горный прогноз есть у <a href="${metOffice}" rel="noopener">Met Office</a>, а заметки по безопасности на холмах — у <a href="${bmc}" rel="noopener">British Mountaineering Council</a>. Для национальных парков Соединённых Штатов National Park Service публикует <a href="${nps}" rel="noopener">Hike Smart</a>. Это их страницы. ToGethered погоду не читает, маршрут не ведёт и снаряжение не проверяет. С холма он тебя не выведет. Это не инструмент безопасности и не навигатор.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Как собрать группу в поход?',
        a: 'Оставьте один день недели, одно время выхода и одну публичную точку сбора. Каждый публикует в ToGethered план — насколько вероятно, что придёт, — а до заранее выбранной точки «идём / не идём» вы смотрите день на месте. Карточка в Telegram-группе может показать это число. Прогноз бот не читает и поход не отменяет.',
      },
      {
        q: 'Где назначить точку сбора?',
        a: 'Там, где публично и понятно без объяснений, например на парковке у начала тропы. Хватит общего названия. Не ставьте на открытую страницу частный адрес и не привязывайте настоящую компанию к настоящему маршруту. В ToGethered это место, которое добавляют один раз.',
      },
      {
        q: 'Как относиться к «может быть», если человек ждёт прогноз?',
        a: 'Как к неуверенности, а не как к «да». Кто ждёт прогноз, так и отмечает «может быть», а потом обновляет ответ. В ToGethered «может быть» уведомляет тех, кто подписан на точку сбора, так же, как «скорее всего» и «точно». До точки «идём / не идём» решите, входит ли «может быть» в ваше число.',
      },
      {
        q: 'Как договориться, кто подвезёт до начала тропы?',
        a: 'В плане напиши, что тебе нужно место или что можешь подвезти, из какого района и сколько мест. На карточке в группе — сколько предложений и сколько запросов, без подробностей. ToGethered никого не сводит, дорогу не строит и деньги не берёт.',
      },
      {
        q: 'ToGethered смотрит прогноз или ведёт по маршруту?',
        a: 'Нет. Официальный прогноз и советы по тропе смотришь сам, там, куда идёшь, а «идём / не идём» решает компания. Бот показывает, кто скорее всего придёт, и заметку о подвозе, если кто-то едет на машине. Это не инструмент безопасности и не навигатор.',
      },
    ],
  };
}

function gravelGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const cycling = localeHref(locale, '/activities/cycling/');
  const mtb = localeHref(locale, '/activities/mountain-biking/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const trailRunning = localeHref(locale, '/activities/trail-running/');
  const highway = 'https://www.gov.uk/guidance/the-highway-code/rules-for-cyclists-59-to-82';
  const nhtsa = 'https://www.nhtsa.gov/road-safety/bicycle-safety';
  const metOffice = 'https://www.metoffice.gov.uk/';
  const hydromet = 'https://meteoinfo.ru/';

  return {
    openingHtml: `<strong>A group gravel ride</strong> is a ride a loose group of friends takes together — gravel riding, which means cycling on unpaved roads and tracks — usually on the same weekday, with no club and no fixed list of who must come. ToGethered keeps that ride going today in a free <a href="${chatBots}">Telegram bot</a>: the start is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the gravel riding group can see who is likely in without a new poll. <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, and the other <a href="${activities}">activities</a>.`,
    followUp: [
      'The ride usually fades in the chat, not on the gravel. Someone asks who is in, a few people say yes, a few say they will decide when they see the forecast, and by Saturday evening nobody knows whether to drive to the start.',
      `The same loose attendance shows up for <a href="${cycling}">road cycling</a> and <a href="${mtb}">mountain biking</a>. What follows is how to organise a gravel ride on its own: a standing day, a public start, the route link the group already has, pace and surface, regroup points, maybes, a weather cut-off, lifts, a message you can copy, and what each rider brings. The bot is there when you want that headcount to live outside the thread.`,
    ],
    sectionsHeading: 'How to organise a regular group gravel ride',
    sections: [
      {
        heading: 'Pick a regular day and a clear start',
        paragraphs: [
          'Agree the same weekday and the same roll-out time before you argue about the loop. A Sunday morning is a common choice for an informal group. A short local ride can sit on a weekday evening. Fortnightly works if diaries are tight. The gravel ride meeting point has to be obvious to someone who has not been before, and it has to be public. “The café car park at the edge of town” is the shape of it. In any chat you might forward, a general name is enough. Do not publish a private address, a gate code, or a real group’s home loop on a public page.',
          `In ToGethered that start is a <a href="${spots}">spot</a>: someone adds it once in the Telegram bot, and it stays there week after week. People who follow it can limit that to the weekdays they actually ride, and they hear when someone posts a plan. Nobody has to create a new event each week. You can look at a public spot-day without an account and see how many people are coming, not their names. Posting an intent, or following the start, needs an account — the <a href="${faq}">questions</a> explain why.`,
          `Once a Telegram group is bound to that one spot, <code>/date</code> posts or refreshes a live card for the day you ride. The day is resolved in UTC (Coordinated Universal Time), not in local time. The <a href="${groupGuide}">Telegram meetup bot guide</a> lists the exact words the command accepts. The card does not check the weather, store a route, set a minimum, or chase replies. Tapping I’m going or Maybe on the card does not save an answer. It opens a private chat, and the intent is posted only if you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. When the spot is added, the bot can also offer a link to today’s or tomorrow’s ride to paste into the chat. Someone who is not signed in sees the count, not the names.`,
        ],
      },
      {
        heading: 'Share the route the group already has',
        paragraphs: [
          'A gravel riding group usually already has a route: a file, or a page on a service they use. Share that as a link in the chat. Say the surface in the same message, so someone can decide before they travel. “The loop we already ride”, plus the link, is enough. Do not paste a private track, a gate code, or a real group’s home loop onto a public page.',
          'ToGethered does not plan the route, host the file, or show a map. You can also put the same link in the note on your plan — a short clarification stored with that plan. The live group card does not show the note. It shows who is going. Someone who is not signed in sees the count, not the link. The link people will open still belongs in the chat.',
        ],
      },
      {
        heading: 'Say the pace, the distance and the surface',
        paragraphs: [
          'State the pace, the distance and the surface before anyone leaves the house, so people can self-select. A social gravel ride is the easy end of that: a pace where people can still talk, on a distance the group already knows it can finish, on the surface you actually expect — gravel, a farm track, a quiet lane. Someone who wants a faster day can decide not to come. That is the point of saying it.',
          'These are group agreements, not filters the bot applies. ToGethered does not match riders by pace and does not measure a ride. Write the three things in the chat message. If you also put them in the note on your plan, the group card still will not show that note.',
        ],
      },
      {
        heading: 'Regroup points, and no-drop or drop',
        paragraphs: [
          'Agree where you will stop and wait, and whether the ride waits for everyone. A no-drop gravel ride waits: nobody is left to find the way alone. A drop ride lets faster riders continue, and the group meets again at a point you named in advance. Name those regroup points in general terms — “the bridge the route already uses”, “the village the group already stops in” — not a street address, and not a real group’s real stop on a public page.',
          'Write the choice in the chat. ToGethered does not wait for riders, split the group, or call anyone dropped. If the ride is no-drop, say who is keeping an eye on the back. If it is a drop ride, say the next regroup so a slower rider is not guessing.',
        ],
      },
      {
        heading: 'Maybes, and a weather go/no-go',
        paragraphs: [
          `A maybe is not a polite yes, and it is not a promise to be at the start. People who decide when they see the forecast should say maybe, not yes. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I’ll come if the morning is dry” is real information. Only maybe, likely and yes notify people following the start; no and unlikely stay quiet. Change your mind when the forecast is in. That is expected, not rude. The <a href="${faq}">questions</a> cover the scale.`,
          'Pick a time when you will look at the forecast and the likely numbers and decide. For a Sunday morning ride, Saturday evening is a common choice: the overnight forecast is in, and people can still change the morning. A short local ride with nothing booked can wait until that morning. If you have paid for a café booking or a car park, set the cut-off early enough to cancel on the terms you agreed with whoever you paid. Those terms are theirs. This page cannot state them.',
          'ToGethered does not read the forecast and does not cancel the ride. Before the cut-off, check the official weather for where you are riding, and open the <strong>spot-day</strong> — everyone’s intents for that start on that date — or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “4 going (1 likely) · 2 maybe”. Those figures describe the card, not a real group. Agree in advance whether maybes count, and who will say so in the chat if the ride is off. The bot does not set that rule. One line to the people who said maybe is enough. Do not hold the ride open for a maybe that was never going to become a yes. If the ride later becomes a booked trip people must commit to, that is the RSVP.express handoff already on this page. A regular informal ride does not need a firm guest list.',
        ],
      },
      {
        heading: 'Lifts and bike-rack space to the start',
        paragraphs: [
          `The start is often a drive from where people live. A bike-rack lift to the ride start — a car for people who were already going, with room for the bikes, not a ride-share service — is a common way an informal group gets there. Someone who can offer seats, or who needs a ride, adds a <strong>lift</strong> on their intent: which area they are leaving from, how many seats, and a note. Bike-rack space is not its own counter. Write it in that note, for example that the car has room for two bikes. The group card shows lift counts only: how many offers and how many needs, not the note. ToGethered does not pair people, plan the drive, or handle money. Chip in for fuel if that is your arrangement; it stays between you. The <a href="${faq}">questions</a> have the short version. A <a href="${hiking}">group hike</a> uses the same lift note when the trailhead is a drive away, and so does a <a href="${trailRunning}">trail running group</a>.`,
        ],
      },
      {
        heading: 'A message for the gravel riding group chat',
        paragraphs: [
          'The gravel riding group chat still needs one short line when you want a nudge where people already look. This is an illustration, not a real group or a real start:',
        ],
        template: {
          text: 'Sunday gravel ride — who’s in?\n09:00 at the café car park at the edge of town.\nSocial pace, about the distance we usually ride, mixed gravel and quiet lanes. No-drop: we wait.\nRoute link in this chat.\nReply by Saturday 18:00: yes / maybe / no.\nMaybe means you will decide on the forecast.\nSay if you can offer a lift, need one, or have rack space.',
        },
      },
      {
        heading: 'Paste it into the chat you already use',
        paragraphs: [
          'ToGethered posts in Telegram today. WhatsApp is in plans, with no date, and the bot will not send this message for you. Paste the line into the chat the group already uses. Say the cut-off in the first message. If the ride is off, say so in that same chat, early enough that people can change the morning.',
        ],
      },
      {
        heading: 'What each rider brings',
        paragraphs: [
          'Agree in the chat what each rider brings. For a gravel ride that usually means a spare inner tube, or plugs if the tyre has no inner tube, a way to inflate it, a multi-tool, water, and a layer if the forecast asks for one. If you might still be out when the light goes, bring lights. If one person is carrying a pump for the group, name that once so it is not left at home. ToGethered does not build a kit list and does not check what anyone packed.',
        ],
      },
      {
        heading: 'Check the official advice',
        paragraphs: [
          `Before you roll, check the official weather and the road rules for where you are riding. In England, Scotland and Wales, the <a href="${highway}" rel="noopener">Highway Code’s rules for cyclists</a> are the public guidance on lights, being seen, and riding in a group. In the United States, the <a href="${nhtsa}" rel="noopener">National Highway Traffic Safety Administration</a> publishes bicycle safety notes; state and local rules can differ, so check those too. For the forecast, the <a href="${metOffice}" rel="noopener">Met Office</a> covers the United Kingdom, and the <a href="${hydromet}" rel="noopener">Hydrometeorological Center of Russia</a> publishes the forecast in Russia. Those pages are theirs. This page does not restate the rules. ToGethered does not check the weather, the route, or your kit, and it will not navigate you. It is not a safety or navigation tool.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How do you organise a gravel ride?',
        a: 'Agree one weekday, one roll-out time and one public start. Share the route as a link the group already uses, and say the pace, distance and surface so people can decide. Each person posts an intent in ToGethered — how likely they are to be there — and you read the spot-day before a weather cut-off you agreed. The Telegram bot can show that on a group card. It does not store the route or cancel the ride.',
      },
      {
        q: 'Where should the gravel ride meeting point be?',
        a: 'Somewhere public and obvious, such as the café car park at the edge of town. Keep a general name. Do not put a private address or a real group’s home loop on a public page. In ToGethered that place is a spot you add once.',
      },
      {
        q: 'How should a gravel riding group share the route?',
        a: 'Paste a link to the route file or the route page the group already uses into the chat. ToGethered does not plan the route, host the file, or show a map. A note on your plan can hold the same link, and the group card does not display that note.',
      },
      {
        q: 'What is a no-drop gravel ride?',
        a: 'A no-drop gravel ride waits for everyone, so nobody is left to find the way alone. A drop ride lets faster riders continue and meet again at a regroup point you named in advance. That is a group agreement. ToGethered does not enforce it.',
      },
      {
        q: 'Does ToGethered plan the route or check that the ride is safe?',
        a: 'No. You share a route you already have, check the official forecast and the road rules where you are riding, and the group decides the go/no-go. ToGethered shows who is likely to come. A lift, including rack space, is a note on the plan. The group card shows how many lifts are offered and how many people need one, not that note. It is not a safety or navigation tool.',
      },
    ],
  };
}

function gravelGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const cycling = localeHref(locale, '/activities/cycling/');
  const mtb = localeHref(locale, '/activities/mountain-biking/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const trailRunning = localeHref(locale, '/activities/trail-running/');
  const highway = 'https://www.gov.uk/guidance/the-highway-code/rules-for-cyclists-59-to-82';
  const nhtsa = 'https://www.nhtsa.gov/road-safety/bicycle-safety';
  const metOffice = 'https://www.metoffice.gov.uk/';
  const hydromet = 'https://meteoinfo.ru/';

  return {
    openingHtml: `<strong>Групповой гравел-заезд</strong> — это когда свободная компания едет вместе по грунтовым дорогам и грунтовкам, обычно в один и тот же день, без клуба и без твёрдого списка, кто обязан приехать. Гравел — это езда на велосипеде по таким дорогам. Собрать компанию на гравел сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a>: точка старта — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и видно, кто скорее всего едет, без нового опроса. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой и остальные <a href="${activities}">занятия</a>.`,
    followUp: [
      'Обычно такой заезд затихает не на дороге, а в чате. Кто-то пишет «кто едет в воскресенье?», несколько человек отвечают «да», несколько — «посмотрю прогноз», и к вечеру субботы никто не знает, ехать ли на старт.',
      `Тот же вопрос с гибкой явкой есть у <a href="${cycling}">шоссейного велоспорта</a> и <a href="${mtb}">маунтинбайка</a>. Ниже — как организовать групповой гравел-заезд на практике: постоянный день, понятный старт, ссылка на маршрут, темп и покрытие, точки, где группа собирается снова, «может быть», точка «едем / не едем» по погоде, подвоз, сообщение, которое можно скопировать, и кто что берёт. Этим шагам бот не обязателен. Он пригождается, когда явку хочется видеть на карточке, а не вычитывать из чата.`,
    ],
    sectionsHeading: 'Как организовать групповой гравел-заезд',
    sections: [
      {
        heading: 'Постоянный день и ясный старт',
        paragraphs: [
          'Сначала договоритесь об одном и том же дне недели и одном и том же времени выезда — петлю можно выбрать, когда уже ясно, кто едет. Воскресное утро — обычный ритм для свободной компании. Короткий круг рядом с домом может стоять и в будний вечер. Раз в две недели тоже нормально, если недели плотные. Старт должен быть понятен тому, кто там ещё не был, и стоять на виду. «Парковка у кафе на выезде из города» — такого названия достаточно. В чате, который могут переслать, хватит этого общего названия. Не публикуйте частный адрес или код от калитки и не ставьте на открытую страницу настоящую компанию вместе с её кругом.',
          `В ToGethered этот старт — <a href="${spots}">место</a>: кто-то добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Те, кто подписался, могут ограничить подписку днями, когда реально ездят, и узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно. Публичный день на месте можно открыть без аккаунта: видно, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться на старт, аккаунт нужен — почему, написано в <a href="${faq}">вопросах</a>.`,
          `Когда группа в Telegram привязана к этому одному месту, команда <code>/date</code> публикует или обновляет живую карточку на день заезда. День считается по UTC (всемирное координированное время), а не по местному. Точные слова команды — в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка погоду не смотрит, маршрут не хранит, минимум не задаёт и ответы не выпрашивает. Кнопки I’m going и Maybe ответ не сохраняют: они открывают личный чат, и план появится, только если ты сам дойдёшь до конца шага через <code>/togethered</code> или <code>/menu</code>. Когда место добавлено, бот может предложить ссылку на сегодняшний или завтрашний заезд — её можно вставить в чат. Без входа видно число, а не имена.`,
        ],
      },
      {
        heading: 'Ссылка на маршрут, который уже есть',
        paragraphs: [
          'У компании на гравел маршрут обычно уже есть: файл или страница сервиса, которым вы и так пользуетесь. Поделитесь этой ссылкой в чате и там же напишите, какое покрытие. «Круг, который мы и так катаем», плюс ссылка — этого достаточно. Не выкладывайте на открытую страницу закрытую дорогу или код от калитки и не привязывайте настоящую компанию к её настоящему кругу.',
          'ToGethered маршрут не строит, файл не хранит и карту не показывает. Ту же ссылку можно дописать в заметку к своему плану — короткое пояснение, которое лежит вместе с планом. Живая карточка в группе эту заметку не показывает. На ней видно, кто едет. Без входа видно число, а не ссылку. Ссылку, по которой откроют маршрут, всё равно оставьте в чате.',
        ],
      },
      {
        heading: 'Темп, дистанция и покрытие',
        paragraphs: [
          'Напишите темп, дистанцию и покрытие до того, как кто-то выедет из дома, — чтобы люди сами решили, их это заезд или нет. Спокойный групповой гравел — это лёгкий край: темп, на котором ещё можно разговаривать, дистанция, которую компания и так доезжает, и покрытие, которое вы реально ждёте, — грунт, полевая дорога, тихий асфальт. Кто хочет быстрее, может не ехать. Именно поэтому это пишут до выезда.',
          'Это договорённости компании, а не фильтры, которые применяет бот. ToGethered людей по темпу не подбирает и заезд не измеряет. Три вещи пишите в сообщении в чат. Если продублировать их в заметке к плану, карточка в группе эту заметку всё равно не покажет.',
        ],
      },
      {
        heading: 'Где собираться по дороге, и едете ли вы без отрыва',
        paragraphs: [
          'Договоритесь, где останавливаетесь и ждёте, и ждёт ли заезд всех. Заезд без отрыва (no-drop) ждёт: никто не остаётся один искать дорогу. Заезд с отрывом (drop) отпускает тех, кто быстрее, а группа снова встречается в точке, которую назвали заранее. Эти точки называйте общо — «мост, который маршрут и так использует», «деревня, где вы и так останавливаетесь», — не адресом улицы и не настоящей остановкой настоящей компании на открытой странице.',
          'Выбор напишите в чат. ToGethered никого не ждёт, группу не делит и никого «оторванным» не объявляет. Если едете без отрыва, напишите, кто смотрит за хвостом. Если с отрывом — где следующая встреча, чтобы тот, кто медленнее, не гадал.',
        ],
      },
      {
        heading: '«Может быть» и точка «едем / не едем»',
        paragraphs: [
          `«Может быть» — это не вежливое «да» и не обещание стоять на старте. Кто решит, только увидев прогноз, так и пишет: «может быть», а не «точно». В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «приеду, если утро будет сухое» — настоящая информация. Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на старт; «нет» и «вряд ли» остаются тихими. Передумать, когда прогноз уже есть, — нормально, а не невежливо. Шкала разобрана в <a href="${faq}">вопросах</a>.`,
          'Выберите момент, когда вы смотрите прогноз и вероятное число и решаете. Для воскресного утра часто берут вечер субботы: ночной прогноз уже есть, и утро ещё можно переиграть. Короткий круг рядом с домом, без оплаты, может подождать до самого утра. Если вы уже заплатили за стол в кафе или за парковку, поставьте точку достаточно рано, чтобы успеть отменить на тех условиях, о которых вы договорились с тем, кому платили. Эти условия — их, и эта страница их не формулирует.',
          'ToGethered прогноз не читает и заезд за вас не отменяет. До этой точки посмотри официальную погоду там, куда едешь, и открой <strong>день на месте</strong> — все планы на этот старт в эту дату — или карточку в группе. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно, в форме «4 going (1 likely) · 2 maybe». Эти цифры описывают карточку, а не настоящую компанию. Заранее решите, входит ли «может быть» в ваше число и кто напишет в чат, если заезда не будет. Это правило бот не задаёт. До точки «едем / не едем» хватит одной реплики тем, кто ответил «может быть». Не откладывай решение в надежде, что «может быть» в последнюю минуту станет «точно». Если заезд позже станет поездкой, куда нужно твёрдо записаться, для этого уже есть переход к RSVP.express — он показан на этой странице. Регулярному гравелу с компанией твёрдый список гостей не нужен.',
        ],
      },
      {
        heading: 'Подвоз и место на багажнике',
        paragraphs: [
          `До старта часто ещё ехать. Подвоз — это доехать одной машиной тем, кто и так туда собирался, а не сервис попуток, и велосипедам нужно место на багажнике. Кто может взять пассажиров или кому нужно место, добавляет к своему плану <strong>подвоз</strong>: из какого района выезжает, сколько мест и заметку. Место под велосипед — не отдельный счётчик. Напиши его в этой заметке, например что в машине есть багажник на два велосипеда. На карточке в группе — только счёт: сколько предложений подвезти и сколько запросов, без заметки. ToGethered никого не сводит, дорогу не строит и деньги не считает. Скинуться на бензин — если так договорились; это между вами. Короткая версия — в <a href="${faq}">вопросах</a>. <a href="${hiking}">Поход с друзьями</a> пользуется той же заметкой о подвозе, когда до начала тропы ещё ехать, и <a href="${trailRunning}">трейлраннинг с компанией</a> — тоже.`,
        ],
      },
      {
        heading: 'Сообщение в чат',
        paragraphs: [
          'Если в чате, где вы и так собираете воскресный гравел, нужна короткая реплика — пусть она будет короткой. Это пример, а не настоящая компания и не настоящий старт:',
        ],
        template: {
          text: 'Воскресный гравел — кто едет?\n09:00, парковка у кафе на выезде из города.\nСпокойный темп, примерно наша обычная дистанция, грунт и тихие дороги. Без отрыва: ждём всех.\nСсылка на маршрут — в этом чате.\nОтветьте, пожалуйста, до субботы 18:00: точно / может быть / нет.\n«Может быть» значит: решу по прогнозу.\nНапишите, если можете подвезти, вам нужно место или на багажнике есть место для велосипеда.',
        },
      },
      {
        heading: 'Вставь текст в чат, который уже есть',
        paragraphs: [
          'Сегодня ToGethered пишет в Telegram. WhatsApp в планах, без даты, и это сообщение бот за тебя не отправит. Вставь текст в тот чат, которым компания уже пользуется. Крайний срок поставь уже в первом сообщении. Если заезда не будет, напиши об этом в том же чате, пока утро ещё можно переиграть.',
        ],
      },
      {
        heading: 'Что берёт каждый',
        paragraphs: [
          'В чате договоритесь, что каждый берёт сам. На гравел это обычно запасная камера или ремонтные жгуты для бескамерной покрышки, чем её накачать, мультитул, вода и слой одежды, если прогноз этого просит. Если можете задержаться до темноты — берите фонари. Если насос на компанию везёт один человек, напишите это один раз, чтобы он не остался дома. ToGethered список вещей не составляет и не проверяет, что у кого в сумке.',
        ],
      },
      {
        heading: 'Официальные правила и прогноз',
        paragraphs: [
          `Перед выездом посмотри официальный прогноз и правила дороги там, где едешь. Для Англии, Шотландии и Уэльса публичные правила для велосипедистов — в <a href="${highway}" rel="noopener">Highway Code</a>: свет, как быть заметным и как ехать группой. В Соединённых Штатах заметки по безопасности публикует <a href="${nhtsa}" rel="noopener">National Highway Traffic Safety Administration</a>; правила штата и города могут отличаться, их тоже стоит проверить. Прогноз по Великобритании есть у <a href="${metOffice}" rel="noopener">Met Office</a>, по России — у <a href="${hydromet}" rel="noopener">Гидрометцентра России</a>. Это их страницы. Правила эта страница не пересказывает. ToGethered погоду не читает, маршрут не ведёт и снаряжение не проверяет. По дороге он тебя не проведёт. Это не инструмент безопасности и не навигатор.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Как собрать компанию на гравел?',
        a: 'Оставьте один день недели, одно время выезда и одну публичную точку старта. Маршрут отдайте ссылкой, которая у компании уже есть, и напишите темп, дистанцию и покрытие, чтобы люди сами решили. Каждый публикует в ToGethered план — насколько вероятно, что приедет, — а до заранее выбранной точки «едем / не едем» вы смотрите день на месте. Карточка в Telegram-группе может показать это число. Маршрут бот не хранит и заезд не отменяет.',
      },
      {
        q: 'Где назначить старт группового гравел-заезда?',
        a: 'Там, где публично и понятно без объяснений, например на парковке у кафе на выезде из города. Хватит общего названия. Не ставьте на открытую страницу частный адрес и не привязывайте настоящую компанию к настоящему кругу. В ToGethered это место, которое добавляют один раз.',
      },
      {
        q: 'Как поделиться маршрутом?',
        a: 'Вставь в чат ссылку на файл маршрута или на страницу, которой компания уже пользуется. ToGethered маршрут не строит, файл не хранит и карту не показывает. Ту же ссылку можно положить в заметку к плану, и карточка в группе эту заметку не показывает.',
      },
      {
        q: 'Что такое заезд без отрыва?',
        a: 'Заезд без отрыва (no-drop) ждёт каждого, чтобы никто не остался один искать дорогу. Заезд с отрывом (drop) отпускает тех, кто быстрее, и они встречаются снова в заранее названной точке. Это договорённость компании. ToGethered её не применяет.',
      },
      {
        q: 'ToGethered строит маршрут или следит, безопасен ли заезд?',
        a: 'Нет. Маршрут, который у вас уже есть, вы отдаёте сами, официальный прогноз и правила дороги смотрите там, где едете, а «едем / не едем» решает компания. Бот показывает, кто скорее всего приедет. Подвоз, в том числе место на багажнике, — заметка в плане. На карточке в группе — сколько предложений подвезти и сколько запросов, без этой заметки. Это не инструмент безопасности и не навигатор.',
      },
    ],
  };
}

function trailGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const gravel = localeHref(locale, '/activities/gravel-cycling/');
  const yoga = localeHref(locale, '/activities/yoga/');
  const running = localeHref(locale, '/activities/running/');
  const bot = SITE.botUrl;
  const countryside =
    'https://www.gov.uk/government/publications/the-countryside-code/the-countryside-code-advice-for-countryside-visitors';
  const metOffice = 'https://www.metoffice.gov.uk/';
  const mountain = 'https://weather.metoffice.gov.uk/specialist-forecasts/mountain';
  const nps = 'https://www.nps.gov/articles/hiking-safety.htm';
  const hydromet = 'https://meteoinfo.ru/';

  return {
    openingHtml: `<strong>A trail running group</strong> is a loose group of friends who run the same trail loop on a regular day — a weekly trail run group, with no club and no fixed list of who must come. A <strong>no-drop loop</strong> is that run when the group waits at agreed points, so a slower runner is not left to find the way alone. ToGethered keeps the loop going today in a free <a href="${chatBots}">Telegram bot</a>, <a href="${bot}">@ToGetheredBot</a>: the trailhead is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the group can see the running group attendance without a new poll. <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, and the other <a href="${activities}">activities</a>. A <a href="${hiking}">group hike</a>, a <a href="${gravel}">group gravel ride</a> and a <a href="${yoga}">self-organised yoga group</a> are the neighbouring guides. For city, park and road runs with pace groups and a fixed meeting point, see the <a href="${running}">social running club</a>.`,
    followUp: [
      'The run usually fades in the chat, not on the trail. Someone asks who is in, a few people say yes, a few say they will see how they slept, and by the evening before nobody knows whether to set the alarm or drive to the trailhead.',
      'What follows is how to organise a trail running group on its own: finding runners without spam, a standing trailhead, distance and climb, a minimum, pace and no-drop points, a definite yes against a maybe, lifts that keep home addresses out of the chat, and a short reminder you can paste. The bot is there when you want that attendance on a card instead of in the thread.',
    ],
    sectionsHeading: 'How to organise a trail running group',
    sections: [
      {
        heading: 'Finding runners, without the spam',
        paragraphs: [
          'How to start a running group, when the running is on trails, is one chat you already have and a slot that stays put. Begin with people who already run with you, or who would actually set an alarm. Say the weekday, the start time and the kind of loop, and ask who wants that as a standing thing. One message in that chat is enough.',
          'Keeping the group open is not the same as posting the call into every other chat you can find. Unrelated groups mute that, and a stranger’s chat is not a noticeboard. A new runner joins because the trailhead and the time stay the same, or because someone already in the group brings a friend. Do not publish a real group’s member list, a private chat link, or a home address on a public page.',
          `ToGethered does not send invitations, and it does not message people who have not chosen to follow the trailhead. There is no guest list to maintain. Someone who follows the trailhead can post their own intent. A public <strong>spot-day</strong> — everyone’s intents for that trailhead on that date — shows how many people are coming, not their names, to a visitor who is not signed in. Posting an intent, or following the trailhead, needs an account. The <a href="${faq}">questions</a> explain why.`,
        ],
      },
      {
        heading: 'A regular trailhead, distance, elevation and start time',
        paragraphs: [
          'Agree the same weekday and the same start time before you argue about a new loop. A weekday dawn suits a short loop the group already knows. A Saturday morning suits a longer one. Fortnightly works if diaries are tight. The trailhead has to be obvious to someone who has not been before, and it has to be public. “The car park the loop already starts from” is the shape of it. In any chat you might forward, that general name is enough. Do not publish a private address, a gate code, or a real group’s home loop on a public page.',
          'State the distance and the elevation — the climb, in metres — in the same breath as the time, so people can self-select before they set an alarm. “About the distance we usually run, with the usual climb” is enough when the loop is one you already share. A faster or hillier day can wait for another week. Saying it is how the right people turn up.',
          `In ToGethered that trailhead is a <a href="${spots}">spot</a>: someone adds it once in the Telegram bot, and it stays there week after week. People who follow it can limit that to the weekdays they actually run, and they hear when someone posts a plan. Nobody has to create a new event each week.`,
          `Once a Telegram running group is bound to that one trailhead, <code>/date</code> posts or refreshes a live card for the day you run. The day is resolved in UTC (Coordinated Universal Time), not in local time. The <a href="${groupGuide}">Telegram meetup bot guide</a> lists the exact words the command accepts. The card does not check the weather, store a loop, set a minimum, or chase replies. Tapping I’m going or Maybe on the card does not save an answer. It opens a private chat, and the intent is posted only if you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. When the spot is added, the bot can also offer a link to today’s or tomorrow’s run to paste into the chat. Someone who is not signed in sees the count, not the names.`,
          'If the group already has a route file, share it as a link in the chat. GPX (GPS Exchange Format) is a common file for a route recorded with GPS (the Global Positioning System). A page on a service you already use is the other usual shape. “The loop we already run”, plus the link, is enough. Do not paste a private track, a gate code, or a real group’s home loop onto a public page. ToGethered does not plan the loop, host the file, or show a map. You can put the same link in the note on your plan — a short clarification stored with that plan. The live group card does not show the note. The link people will open still belongs in the chat.',
        ],
      },
      {
        heading: 'A minimum, pace groups, and where a no-drop loop waits',
        paragraphs: [
          'Agree the smallest number that makes the run worth doing, before anyone sets an alarm. For a social dawn loop, two is a common floor, so nobody is out alone on a trail they do not know. A longer loop with more climb can wait for three. That number is the group’s. ToGethered does not set it, and the card will not cancel the run when you are short. Count a yes toward the minimum. Likely is a leaning yes, not a definite one. A maybe is still deciding.',
          'Say the pace in plain language, in the same message as the distance and the climb. A conversational pace is one where people can still talk. A steadier effort is a different run, and someone who wants that can sit this one out. If you run as more than one pace group, say so: the groups can split after the start and meet again at the next point you named.',
          'A no-drop trail run waits. Name the regroup points in advance, in general terms — “the junction the loop already uses”, “the gate the group already stops at” — not a street address, and not a real group’s real stop on a public page. A slower runner should not be left to navigate an unfamiliar trail alone. Write the choice in the chat, and say who is keeping an eye on the back. ToGethered does not wait for runners, split the group, or call anyone dropped.',
        ],
      },
      {
        heading: 'Definite, likely and maybe',
        paragraphs: [
          `A yes is definite: you are coming. A maybe is not a polite yes, and it is not a promise to be at the trailhead. People who decide when they see how they slept, or when they see the forecast, should say maybe, not yes. Likely sits between them. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I’ll come if the morning is dry” is real information. Only maybe, likely and yes notify people following the trailhead; no and unlikely stay quiet. Change your mind when you know more. That is expected, not rude. The <a href="${faq}">questions</a> cover the scale.`,
          'Pick a time when you will look at the forecast and the likely numbers and decide. For a Thursday dawn run, Wednesday evening is a common choice: people can still change the morning. A short local loop with nothing booked can wait until that morning. If you have paid for a minibus or a car park, set the cut-off early enough to cancel on the terms you agreed with whoever you paid. Those terms are theirs. This page cannot state them.',
          'ToGethered does not read the forecast and does not cancel the run. Before the cut-off, check the official weather for where you are running, and open the spot-day or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “4 going (1 likely) · 2 maybe”. Those figures describe the card, not a real group. Agree in advance whether maybes count toward your minimum, and who will say so in the chat if the run is off. The bot does not set that rule. One line to the people who said maybe is enough. Do not hold the run open for a maybe that was never going to become a yes. If the run later becomes a booked trip people must commit to, that is the RSVP.express handoff already on this page. A regular informal loop does not need a firm guest list.',
        ],
      },
      {
        heading: 'Lifts to the trailhead, without a home address',
        paragraphs: [
          `Trailheads are often a drive from where people live, and the early bus has not started. A lift — a car for people who were already going, not a ride-share service — is a common way an informal group gets there. Someone who can offer seats, or who needs a ride, adds a <strong>lift</strong> on their intent: which area they are leaving from, how many seats, and a note. An area is the side of town, not a house. Do not put a home address, a house postcode, or a gate code in the group chat or on a public page. The group card shows lift counts only: how many offers and how many needs, not the note and not an address. ToGethered does not pair people, plan the drive, or handle money. Chip in for fuel if that is your arrangement; it stays between you. The <a href="${faq}">questions</a> have the short version. A <a href="${hiking}">group hike</a> and a <a href="${gravel}">group gravel ride</a> use the same lift note when the start is a drive away.`,
        ],
      },
      {
        heading: 'A reminder the evening before',
        paragraphs: [
          `The organiser’s chase is the part that burns out. A simple reminder is one short line in the chat the group already uses, the evening before, with the trailhead, the start time, the distance and the cut-off. ToGethered does not send that line, and it does not run a scheduled reminder. It also does not read the thread and decide who still needs a nudge. What is live is the follow: people who follow the trailhead hear when someone posts maybe, likely or yes, and they can limit that to the weekdays they actually run. No and unlikely stay quiet. The card does not chase replies.`,
          `If the person who usually writes the line is away, anyone who follows the trailhead can still post an intent and open the spot-day. That is the point of a <a href="${howItWorks}">recurring meetup without an organiser</a>. The headcount is already outside the thread, on the card, for anyone in the group to read.`,
        ],
      },
      {
        heading: 'A message for the trail running group chat',
        paragraphs: [
          'The trail running group chat still needs one short line when you want a nudge where people already look. This is an illustration, not a real group or a real trailhead:',
        ],
        template: {
          text: 'Thursday trail run — who’s in?\n06:30 at the car park the loop already starts from.\nAbout our usual distance and climb. Conversational pace. No-drop: we wait at the regroups.\nRoute link in this chat.\nReply by Wednesday 18:00: yes / maybe / no.\nYes means you are coming. Maybe means you will decide on sleep or the forecast.\nSay if you can offer a lift or need one, and which area you leave from — not a home address.',
        },
      },
      {
        heading: 'Paste it into the chat you already use',
        paragraphs: [
          'ToGethered posts in Telegram today. WhatsApp is in plans, with no date, and the bot will not send this message for you. Paste the line into the chat the group already uses. Say the cut-off in the first message. If the run is off, say so in that same chat, early enough that people can change the morning.',
        ],
      },
      {
        heading: 'What each runner brings',
        paragraphs: [
          'Agree in the chat what each person brings for this loop: water, a layer for wind or rain, and shoes you already trust on mud. If it will still be dark at the start, bring a torch. If one person is carrying a small first-aid kit for the group, or has the route on a watch, name that once so it is not left at home. ToGethered does not build a kit list and does not check what anyone packed. What a harder day needs on top of that depends on the loop and the forecast. That sits with the official advice below, not in the bot.',
        ],
      },
      {
        heading: 'Check the official advice',
        paragraphs: [
          `Before you leave, check the official weather and the access rules for where you are running. In England and Wales, the <a href="${countryside}" rel="noopener">Countryside Code</a> is the public note on sharing paths, leaving gates as you find them, and not blocking a gateway when you park. In the United Kingdom, the <a href="${metOffice}" rel="noopener">Met Office</a> publishes the forecast, and its <a href="${mountain}" rel="noopener">mountain forecast</a> is the specialist one when the loop is on a hill. In a national park in the United States, the <a href="${nps}" rel="noopener">National Park Service Hike Smart</a> page is the public note on trail hazards; a park can also publish its own rule about running, so check that park. In Russia, the <a href="${hydromet}" rel="noopener">Hydrometeorological Center of Russia</a> publishes the forecast. Those pages are theirs. ToGethered does not check the weather, the loop, or your kit, and it will not navigate you. It is not a safety or navigation tool.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How do you organise a trail running group?',
        a: 'Agree one weekday, one start time and one public trailhead. Say the distance, the climb and the pace so people can decide, and whether the run is no-drop. Each person posts an intent in ToGethered — how likely they are to be there — and you read the spot-day before a cut-off you agreed. The Telegram bot can show that on a group card. It does not set the minimum or send a reminder.',
      },
      {
        q: 'How do you find runners for a weekly trail run group without spamming chats?',
        a: 'Start with people who already run, in one chat you already have. A new person joins because the trailhead and the time stay put, or because someone brings a friend. ToGethered does not send invitations and does not message people who have not followed the trailhead. Do not paste the same call into unrelated groups.',
      },
      {
        q: 'What is a no-drop trail run?',
        a: 'A no-drop trail run waits at regroup points you named in advance, so a slower runner is not left to find the way alone. Pace groups can split and meet at the next point. That is a group agreement. ToGethered does not enforce it.',
      },
      {
        q: 'How should running group attendance treat a maybe?',
        a: 'Treat a yes as definite and a maybe as uncertain. Likely sits between them and is not the same as a yes. People waiting on sleep or the forecast should say maybe, then update it. On the group card, going is yes and likely together, and maybe is counted on its own. Decide before the cut-off whether maybes count toward your minimum.',
      },
      {
        q: 'Does ToGethered remind people, share addresses, or navigate the loop?',
        a: 'No. You paste a short reminder into the chat you already use. People who follow the trailhead hear when someone posts maybe, likely or yes. A lift is an area and a seat count on your plan. The group card shows how many lifts are offered and how many people need one, not a home address. ToGethered does not check the weather or the route. It is not a safety or navigation tool.',
      },
    ],
  };
}

function trailGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const gravel = localeHref(locale, '/activities/gravel-cycling/');
  const yoga = localeHref(locale, '/activities/yoga/');
  const running = localeHref(locale, '/activities/running/');
  const bot = SITE.botUrl;
  const countryside =
    'https://www.gov.uk/government/publications/the-countryside-code/the-countryside-code-advice-for-countryside-visitors';
  const metOffice = 'https://www.metoffice.gov.uk/';
  const mountain = 'https://weather.metoffice.gov.uk/specialist-forecasts/mountain';
  const nps = 'https://www.nps.gov/articles/hiking-safety.htm';
  const hydromet = 'https://meteoinfo.ru/';

  return {
    openingHtml: `<strong>Трейлраннинг с компанией</strong> — это когда свободная компания бегает один и тот же круг по тропе в постоянный день: еженедельная группа, без клуба и без твёрдого списка, кто обязан прийти. <strong>Круг без отрыва</strong> (no-drop) — это такая пробежка, где группа ждёт на заранее названных точках, и тот, кто медленнее, не остаётся один искать тропу. Собрать группу на трейлраннинг сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a> <a href="${bot}">@ToGetheredBot</a>: старт — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и явку группы видно без нового опроса. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой и остальные <a href="${activities}">занятия</a>. Рядом по теме — <a href="${hiking}">поход с друзьями</a>, <a href="${gravel}">групповой гравел-заезд</a> и <a href="${yoga}">йога с компанией</a>. О пробежках по городу, парку и шоссе, с группами по темпу и постоянным местом встречи, — <a href="${running}">беговой клуб для своих</a>.`,
    followUp: [
      'Обычно такой выход затихает не на тропе, а в чате. Кто-то пишет «кто бежит в четверг?», несколько человек отвечают «да», несколько — «посмотрю, как посплю», и к вечеру накануне никто не знает, ставить ли будильник и ехать ли к началу тропы.',
      'Ниже — как собрать группу на трейлраннинг на практике: где найти людей и не спамить, постоянный старт, дистанция и набор высоты, минимум, темп и точки, где ждёте, «точно» и «может быть», подвоз без домашнего адреса и короткое напоминание, которое можно скопировать. Этим шагам бот не обязателен. Он пригождается, когда явку хочется видеть на карточке, а не вычитывать из чата.',
    ],
    sectionsHeading: 'Как собрать группу на трейлраннинг',
    sections: [
      {
        heading: 'Где найти людей и не спамить чаты',
        paragraphs: [
          'Собрать беговую компанию на тропе — это один чат, который уже есть, и слот, который не прыгает. Начни с тех, кто и так бегает с тобой или реально поставит будильник. Напиши день, время старта и какой это круг, и спроси, кому это нужно каждую неделю. Одного сообщения в этом чате достаточно.',
          'Открытая компания — это не объявление в каждом чужом чате, до которого дотягивается рука. Такие сообщения глушат, а чужой чат — не доска объявлений. Новый человек приходит, потому что старт и время стоят на месте, или потому что кто-то из своих привёл друга. Не публикуй на открытой странице список участников настоящей компании, ссылку на закрытый чат или домашний адрес.',
          `ToGethered приглашений не рассылает и не пишет тем, кто сам не подписался на старт. Списка гостей тут нет. Кто подписан на старт, может опубликовать свой план. Публичный <strong>день на месте</strong> — все планы на этот старт в эту дату — без входа показывает, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться, аккаунт нужен. Почему — в <a href="${faq}">вопросах</a>.`,
        ],
      },
      {
        heading: 'Постоянный старт, дистанция, набор высоты и время',
        paragraphs: [
          'Сначала договоритесь об одном и том же дне недели и одном и том же времени старта — новый круг можно выбрать, когда уже ясно, кто бежит. Рассвет в будний день подходит короткому кругу, который компания и так знает. Субботнее утро — более длинному. Раз в две недели тоже нормально, если недели плотные. Старт должен быть понятен тому, кто там ещё не был, и стоять на виду. «Парковка, с которой наш круг и так начинается» — такого названия достаточно. В чате, который могут переслать, хватит этого общего названия. Не публикуйте частный адрес или код от калитки и не ставьте на открытую страницу настоящую компанию вместе с её кругом.',
          'Дистанцию и набор высоты — подъём, в метрах — напишите вместе со временем, чтобы люди сами решили, их это утро или нет, до будильника. «Примерно наша обычная дистанция и обычный набор» — этого достаточно, если круг уже общий. День побыстрее или покруче может подождать до другой недели. Именно поэтому это пишут заранее.',
          `В ToGethered этот старт — <a href="${spots}">место</a>: кто-то добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Те, кто подписался, могут ограничить подписку днями, когда реально бегают, и узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно.`,
          `Когда беговая группа в Telegram привязана к этому одному старту, команда <code>/date</code> публикует или обновляет живую карточку на день пробежки. День считается по UTC (всемирное координированное время), а не по местному. Точные слова команды — в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка погоду не смотрит, круг не хранит, минимум не задаёт и ответы не выпрашивает. Кнопки I’m going и Maybe ответ не сохраняют: они открывают личный чат, и план появится, только если ты сам дойдёшь до конца шага через <code>/togethered</code> или <code>/menu</code>. Когда место добавлено, бот может предложить ссылку на сегодняшнюю или завтрашнюю пробежку — её можно вставить в чат. Без входа видно число, а не имена.`,
          'Если у компании уже есть файл маршрута, поделитесь ссылкой в чате. GPX (GPS Exchange Format, формат обмена GPS) — обычный файл маршрута, записанного с GPS (глобальная система позиционирования). Другой привычный вид — страница сервиса, которым вы и так пользуетесь. «Круг, который мы и так бегаем», плюс ссылка — этого достаточно. Не выкладывайте на открытую страницу закрытую тропу или код от калитки и не привязывайте настоящую компанию к её настоящему кругу. ToGethered круг не строит, файл не хранит и карту не показывает. Ту же ссылку можно дописать в заметку к своему плану — короткое пояснение, которое лежит вместе с планом. Живая карточка в группе эту заметку не показывает. Ссылку, по которой откроют круг, всё равно оставьте в чате.',
        ],
      },
      {
        heading: 'Минимум, темп и где ждёт круг без отрыва',
        paragraphs: [
          'Договоритесь о наименьшем числе, ради которого ещё стоит выходить, — до того, как кто-то поставит будильник. Для спокойного круга на рассвете часто хватает двоих: так никто не остаётся один на тропе, которую не знает. Более длинный круг с большим набором может подождать троих. Это число задаёт компания. ToGethered его не задаёт, и карточка не отменит пробежку, если людей меньше. В минимум входит «точно». «Скорее всего» — это склонность прийти, а не твёрдое «да». «Может быть» — человек ещё решает.',
          'Темп напишите обычными словами, в том же сообщении, что дистанцию и набор. Разговорный темп — тот, на котором ещё можно говорить. Более быстрый темп — другая пробежка, и кто хочет именно его, может в этот раз не выходить. Если бежите несколькими темповыми группами, так и напишите: после старта можно разделиться и снова встретиться в следующей точке, которую назвали заранее.',
          'Пробежка без отрыва (no-drop) ждёт. Точки, где собираетесь снова, назовите заранее и общо — «развилка, которую круг и так использует», «калитка, у которой вы и так останавливаетесь», — не адресом улицы и не настоящей остановкой настоящей компании на открытой странице. Тот, кто медленнее, не должен остаться один разбираться с незнакомой тропой. Выбор напишите в чат и напишите, кто смотрит за хвостом. ToGethered никого не ждёт, группу не делит и никого «оторванным» не объявляет.',
        ],
      },
      {
        heading: '«Точно», «скорее всего» и «может быть»',
        paragraphs: [
          `«Точно» — это твёрдое «да»: ты бежишь. «Может быть» — не вежливое «да» и не обещание стоять у начала тропы. Кто решит, только поняв, как поспал, или только увидев прогноз, так и пишет: «может быть», а не «точно». «Скорее всего» — между ними. В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «приду, если утро будет сухое» — настоящая информация. Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на старт; «нет» и «вряд ли» остаются тихими. Передумать, когда уже ясно, — нормально, а не невежливо. Шкала разобрана в <a href="${faq}">вопросах</a>.`,
          'Выберите момент, когда вы смотрите прогноз и вероятное число и решаете. Для четвергового рассвета часто берут вечер среды: утро ещё можно переиграть. Короткий круг рядом с домом, без оплаты, может подождать до самого утра. Если вы уже заплатили за микроавтобус или парковку, поставьте точку достаточно рано, чтобы успеть отменить на тех условиях, о которых вы договорились с тем, кому платили. Эти условия — их, и эта страница их не формулирует.',
          'ToGethered прогноз не читает и пробежку за вас не отменяет. До этой точки посмотри официальную погоду там, куда бежишь, и открой день на месте или карточку в группе. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно, в форме «4 going (1 likely) · 2 maybe». Эти цифры описывают карточку, а не настоящую компанию. Заранее решите, входит ли «может быть» в ваше число и кто напишет в чат, если пробежки не будет. Это правило бот не задаёт. До решения хватит одной реплики тем, кто ответил «может быть». Не откладывай выход в надежде, что «может быть» в последнюю минуту станет «точно». Если пробежка позже станет поездкой, куда нужно твёрдо записаться, для этого уже есть переход к RSVP.express — он показан на этой странице. Регулярному кругу с компанией твёрдый список гостей не нужен.',
        ],
      },
      {
        heading: 'Подвоз до начала тропы — без домашнего адреса',
        paragraphs: [
          `До начала тропы часто ещё ехать, а ранний автобус ещё не ходит. Подвоз — это доехать одной машиной тем, кто и так туда собирался, а не сервис попуток. Кто может взять пассажиров или кому нужно место, добавляет к своему плану <strong>подвоз</strong>: из какого района выезжает, сколько мест и заметку. Район — это сторона города, не дом. Не пишите в групповой чат и не ставьте на открытую страницу домашний адрес, почтовый индекс дома или код от калитки. На карточке в группе — только счёт: сколько предложений подвезти и сколько запросов, без заметки и без адреса. ToGethered никого не сводит, дорогу не строит и деньги не считает. Скинуться на бензин — если так договорились; это между вами. Короткая версия — в <a href="${faq}">вопросах</a>. Той же заметкой пользуются <a href="${hiking}">поход с друзьями</a> и <a href="${gravel}">групповой гравел-заезд</a>, когда до старта ещё ехать.`,
        ],
      },
      {
        heading: 'Напоминание накануне',
        paragraphs: [
          'Выгорает обычно тот, кто всех догоняет сообщениями. Простое напоминание — одна короткая реплика в чате, которым компания уже пользуется, вечером накануне: старт, время, дистанция и крайний срок. ToGethered эту реплику не отправляет и по расписанию никого не будит. Переписку он не читает и сам не решает, кого ещё надо толкнуть. Что уже работает — подписка: те, кто подписан на старт, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно», и могут ограничить это днями, когда реально бегают. «Нет» и «вряд ли» остаются тихими. Карточка ответы не выпрашивает.',
          `Если тот, кто обычно пишет эту реплику, в отъезде, план может опубликовать любой, кто подписан на старт, и открыть день на месте. В этом смысл <a href="${howItWorks}">регулярной встречи без организатора</a>. Сколько вас будет, уже лежит не в переписке, а на карточке — её может прочитать любой в группе.`,
        ],
      },
      {
        heading: 'Сообщение в чат',
        paragraphs: [
          'Если в чате, где вы и так собираете четверговый трейл, нужна короткая реплика — пусть она будет короткой. Это пример, а не настоящая компания и не настоящее начало тропы:',
        ],
        template: {
          text: 'Четверговый трейл — кто бежит?\n06:30, парковка, с которой наш круг и так начинается.\nПримерно наша обычная дистанция и набор. Темп, на котором ещё можно разговаривать. Без отрыва: ждём на точках сбора.\nСсылка на маршрут — в этом чате.\nОтветьте, пожалуйста, до среды 18:00: точно / может быть / нет.\n«Точно» значит: я бегу. «Может быть» значит: решу по сну или по прогнозу.\nНапишите, если можете подвезти или вам нужно место, и из какого района выезжаете — не домашний адрес.',
        },
      },
      {
        heading: 'Вставь текст в чат, который уже есть',
        paragraphs: [
          'Сегодня ToGethered пишет в Telegram. WhatsApp в планах, без даты, и это сообщение бот за тебя не отправит. Вставь текст в тот чат, которым компания уже пользуется. Крайний срок поставь уже в первом сообщении. Если пробежки не будет, напиши об этом в том же чате, пока утро ещё можно переиграть.',
        ],
      },
      {
        heading: 'Что берёт каждый',
        paragraphs: [
          'В чате договоритесь, что каждый берёт на этот круг сам: воду, слой от ветра или дождя и обувь, которой уже доверяешь на грязи. Если на старте ещё темно — бери фонарь. Если небольшую аптечку на компанию или маршрут на часах везёт один человек, напишите это один раз, чтобы это не осталось дома. ToGethered список вещей не составляет и не проверяет, что у кого в рюкзаке. Что нужно сверх этого на более серьёзный день, зависит от круга и прогноза. Это уже официальные советы ниже, а не функция бота.',
        ],
      },
      {
        heading: 'Официальный прогноз и правила',
        paragraphs: [
          `Перед выходом смотри официальный прогноз и правила доступа там, куда бежишь. Для Англии и Уэльса публичная заметка о том, как делить тропы, оставлять калитки как нашёл и не перекрывать въезд парковкой, — это <a href="${countryside}" rel="noopener">Countryside Code</a>. Прогноз по Великобритании есть у <a href="${metOffice}" rel="noopener">Met Office</a>, а если круг идёт по холмам — горный прогноз на <a href="${mountain}" rel="noopener">отдельной странице</a>. Для национальных парков Соединённых Штатов National Park Service публикует <a href="${nps}" rel="noopener">Hike Smart</a> — заметку об опасностях на тропе; у парка может быть и своё правило про бег, его тоже стоит открыть. По России прогноз публикует <a href="${hydromet}" rel="noopener">Гидрометцентр России</a>. Это их страницы. ToGethered погоду не читает, круг не ведёт и снаряжение не проверяет. По тропе он тебя не проведёт. Это не инструмент безопасности и не навигатор.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Как собрать группу на трейлраннинг?',
        a: 'Оставьте один день недели, одно время старта и одну публичную точку старта. Напишите дистанцию, набор высоты и темп, чтобы люди сами решили, и бежите ли вы без отрыва. Каждый публикует в ToGethered план — насколько вероятно, что придёт, — а до заранее выбранного срока вы смотрите день на месте. Карточка в Telegram-группе может показать это число. Минимум бот не задаёт и напоминание не рассылает.',
      },
      {
        q: 'Как найти людей на еженедельный трейл и не спамить чужие чаты?',
        a: 'Начни с тех, кто уже бегает, в одном чате, который уже есть. Новый человек приходит, потому что старт и время стоят на месте, или потому что кто-то привёл друга. ToGethered приглашений не шлёт и не пишет тем, кто не подписан на старт. Одно и то же объявление в чужие чаты вставлять не нужно.',
      },
      {
        q: 'Что такое трейл без отрыва?',
        a: 'Трейл без отрыва (no-drop) ждёт на точках, которые назвали заранее, чтобы тот, кто медленнее, не остался один искать тропу. Темповые группы могут разделиться и встретиться на следующей точке. Это договорённость компании. ToGethered её не применяет.',
      },
      {
        q: 'Как на явке отличить «точно» от «может быть»?',
        a: '«Точно» — твёрдое «да», «может быть» — неуверенность. «Скорее всего» между ними и это не то же самое, что «точно». Кто ждёт сон или прогноз, отмечает «может быть», а потом обновляет ответ. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно. До выбранного срока решите, входит ли «может быть» в ваше число.',
      },
      {
        q: 'ToGethered напоминает, показывает адреса или ведёт по кругу?',
        a: 'Нет. Короткое напоминание ты вставляешь в чат, которым компания уже пользуется. Те, кто подписан на старт, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно». Подвоз — это район и число мест в плане. На карточке в группе — сколько предложений подвезти и сколько запросов, без домашнего адреса. Погоду и маршрут бот не проверяет. Это не инструмент безопасности и не навигатор.',
      },
    ],
  };
}

function volleyballGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const tool = localeHref(locale, '/tools/pickup-game-message/');
  const faq = localeHref(locale, '/faq/');
  const basketball = localeHref(locale, '/activities/basketball/');
  const football = localeHref(locale, '/activities/football/');
  const gameboard = 'https://gameboard.live/';

  return {
    openingHtml: `<strong>A recurring pickup volleyball group</strong> is a loose group that plays volleyball on a repeating slot, with no club and no fixed roster. <strong>Pickup volleyball</strong> is an informal game where whoever turns up at the net plays, with no league. A <strong>weekly volleyball group</strong> is that same group when the slot is once a week. A <strong>minimum-player threshold</strong>, also called a <strong>quorum</strong>, is the smallest number of players the group will play with, so nobody turns up to an empty court. ToGethered keeps that group going today in a free <a href="${chatBots}">Telegram bot</a>: the usual court is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the group can see the likely headcount without a new poll. <strong>4v4</strong> means four players per side, <strong>6v6</strong> means six players per side, and <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, a free <a href="${tool}">pickup game message</a> for the volleyball group chat, and the other <a href="${activities}">activities</a>.`,
    followUp: [
      'The game usually fades in the chat, not at the net. Someone asks who is in, a few people say yes, a few say maybe, and by the evening nobody knows whether to book the gym or stay home.',
      `The same missing number shows up for <a href="${basketball}">pickup basketball</a> and <a href="${football}">pickup football</a>. What follows is how to organise a regular pickup volleyball group: finding enough players, a repeatable slot and court, a minimum so nobody arrives at an empty net, who is coming, a reminder, and what to do when someone drops at the last minute. Those steps are useful on their own. The bot is there when you want the headcount to live outside the thread.`,
    ],
    sectionsHeading: 'How to organise a regular pickup volleyball group',
    sections: [
      {
        heading: 'Finding enough players for 4v4 and 6v6',
        paragraphs: [
          'Treat the numbers below as common arrangements among casual groups. They are not a measured average, and the bot does not enforce them. Indoor 6v6 (six players per side) needs twelve people to fill both teams. A common approach is to look for twelve to fourteen, so the game still happens if one or two people drop. Recreational 4v4 (four players per side) needs eight people to fill both sides, and a common approach is to look for eight to ten. Beach or park volleyball is often 4v4, or two a side if that is what the group already plays. Agree the number you will actually play with, including what you do when you are one or two short. Eight to twelve players is the usual range a weekly group aims for: eight fills 4v4, twelve fills 6v6.',
          'Start with people who already play with you, or who would actually travel to the court. Say the weekday, the time and whether you are aiming for 4v4 or 6v6, and ask who wants that as a standing thing. One message in a chat you already have is enough. Do not publish a real group’s member list, a private chat link, or a home address on a public page. ToGethered does not send invitations, and it does not set that minimum or pick the sides. It shows how likely people are, so you can apply the number you already agreed.',
        ],
      },
      {
        heading: 'Pick a repeatable slot and a court',
        paragraphs: [
          'Agree the same weekday and the same start time before you argue about who brings the ball. Weekly is the usual rhythm for a regular volleyball group; fortnightly works if diaries are tight. There are two kinds of court, and they need different decisions. An indoor gym is booked and paid for: one person holds the slot, and the group settles the cost among themselves. A beach or park net often has no booking: you turn up and share the net with whoever else is there, and weather can still call it off. In any chat you might forward, a general name is enough. “The usual indoor gym” or “the park net” will do. Do not publish a private address, a door code, or a real group’s home gym on a public page.',
          `In ToGethered that court is a <a href="${spots}">spot</a>: someone adds it once in the Telegram bot, and it stays there week after week. People who follow it can limit that to the weekdays they actually play, and they hear when someone posts a plan. Nobody has to create a new event each week. You can look at a public spot-day without an account and see how many people are coming, not their names. Posting an intent, or following the court, needs an account — the <a href="${faq}">FAQ</a> explains why.`,
          `Once a Telegram group is bound to that one court, <code>/date</code> posts or refreshes a live card for the day you play. The day is resolved in UTC (Coordinated Universal Time), not in local time; the <a href="${groupGuide}">Telegram meetup bot guide</a> lists the exact words the command accepts. The card does not set a minimum, pick sides, or chase replies. Tapping I’m going or Maybe on the card does not save an answer. It opens a private chat, and the intent is posted only if you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. When the spot is added, the bot can also offer a link to today’s or tomorrow’s game to paste into the chat. Someone who is not signed in sees the count, not the names.`,
        ],
      },
      {
        heading: 'Set a minimum-player threshold',
        paragraphs: [
          'Agree the smallest number you will play with, and keep that number stable. A common approach: eight before you call it 4v4, twelve before you call it 6v6, and below that only if you have already agreed a smaller game is worth the trip. A walkable park net can use a lower bar than a booked gym across town. The threshold is the group’s. ToGethered does not set it, and the card will not cancel the game when you are short.',
          'Pick a moment when you will look at the likely numbers and decide. For a Thursday evening game, Wednesday lunchtime is a common choice, because people can still change their plans. A park net with nothing booked can wait until the morning of the game. If you hire a gym, set the cut-off early enough that you can still release it under the terms you agreed with whoever runs the hall. Those terms are theirs. This page cannot state them.',
          'ToGethered does not cancel the game. Before the cut-off, open the <strong>spot-day</strong> — everyone’s intents for that court on that date — or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “4 going (1 likely) · 2 maybe”. Those figures describe the card, not a real group. Count yes and likely toward your minimum, and decide in advance whether maybes count. If you are short of the number you agreed, say the game is off, or say exactly how many more people you need, or name the smaller game you will play instead.',
        ],
      },
      {
        heading: 'Track who is coming',
        paragraphs: [
          `In the chat you already use, people often reply yes, likely, maybe, or can’t make it. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I can come if I leave work on time” is real information. A yes is definite. Likely sits between yes and maybe. A maybe is not a polite yes, and it is not a reserved place on a side. Can’t make it is no or unlikely. Only maybe, likely and yes notify people following the court; no and unlikely stay quiet. Change your mind when you know more. That is expected, not rude. The <a href="${faq}">FAQ</a> covers the scale.`,
          'Before the cut-off, send a short check to the people who said maybe. One line is enough. Do not hold a gym booking open for a maybe that was never going to become a yes, if your rule was to play only with full sides. If the game later becomes a fixture people must commit to, that is the RSVP.express handoff already on this page. A weekly volleyball group does not need a firm guest list.',
        ],
      },
      {
        heading: 'Reminders, without a scheduled ping',
        paragraphs: [
          `A simple reminder is one short line in the chat the group already uses, the day before, with the court, the start time, the format and the cut-off. ToGethered does not send that line, and it does not run a scheduled reminder. It also does not read the thread and decide who still needs a nudge. What is live is the follow: people who follow the court hear when someone posts maybe, likely or yes, and they can limit that to the weekdays they actually play. No and unlikely stay quiet. The card does not chase replies.`,
          `If the person who usually writes the line is away, anyone who follows the court can still post an intent and open the spot-day. That is the point of a <a href="${howItWorks}">recurring meetup without an organiser</a>. The headcount is already outside the thread, on the card, for anyone in the group to read.`,
        ],
      },
      {
        heading: 'When someone drops at the last minute',
        paragraphs: [
          'Ask people to change their intent as soon as they know they cannot come, rather than going quiet. A last-minute no is more useful than a yes that never arrives. If you drop below the number you agreed, the common options are: play 4v4 instead of 6v6; play with whoever is there if the group already agreed a smaller game; or call it off in the same chat, early enough that people can change their evening. ToGethered does not pick a substitute, message a reserve list, or call the game off for you. It shows the updated intents, so the group can apply the rule it already wrote down.',
        ],
      },
      {
        heading: 'A message for the volleyball group chat',
        paragraphs: [
          'When you still want a line in the chat you already use, keep it short. This is an illustration, not a real group or a real court:',
        ],
        template: {
          text: 'Who’s in for Thursday?\n19:00 at the usual indoor gym — 6v6 if we have 12; 4v4 if we have 8.\nPlease reply by Wednesday 12:00: yes / likely / maybe / can’t make it.\nUnder 8, we call it off unless we already agreed a smaller game.\nOne of us brings the ball.',
        },
      },
      {
        heading: 'Paste it, or let the bot hold the headcount',
        paragraphs: [
          `A free <a href="${tool}">pickup game message</a> fills in a first call, a reminder, a we’re-short note, or a game-on / game-off line from details you type. It runs in the browser and does not store or send the message. Paste it into the group chat the volleyball group already uses. ToGethered posts in Telegram today. WhatsApp is in plans, with no date, and the bot will not send this message for you.`,
          'Post the message at a time people already expect, and say the cut-off in the first one. If you are short, say how many more you need and which smaller game you will play. If the game is off, say so in the same chat, early enough that people can change their evening.',
        ],
      },
      {
        heading: 'Sides, the ball, and who books the gym',
        paragraphs: [
          'Split sides after people have actually arrived. A common approach is two captains picking in turn, or mixing regulars so the sides stay even. Agree in the chat who brings a ball that is pumped, and who holds any gym booking. ToGethered does not pick sides, book the court, or take payment. A park or beach net needs a meeting point more than a booking — “the net nearest the path”, not a street address.',
          `If someone is hauling the ball and a bag of kit across town, they can add a <strong>lift</strong> on their intent: that they need a ride or can offer seats, from which area, and how many seats. The group card shows how many lifts are offered and how many people need one, not the details. ToGethered does not pair people, plan a route, or handle money. The <a href="${faq}">FAQ</a> has the short version.`,
        ],
      },
      {
        heading: 'Keeping score, once the game is on',
        paragraphs: [
          `ToGethered organises the game: the players, the session, and who is coming. If the group wants to keep score on a phone or a court display, they can use <a href="${gameboard}" rel="noopener">GameBoard’s free live scoreboard</a>. GameBoard.live lists a free plan for casual games, with a live scoreboard you run from a phone and a big-screen view for a television or projector. ToGethered does not keep the score.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How many players do you need for pickup volleyball?',
        a: 'Common practice for 6v6 is six players per side, so twelve people fill both teams. 4v4 is four players per side, so eight fill both sides. A weekly group often looks for eight to twelve, depending on the format. That is a group agreement, not a statistic, and ToGethered does not set the minimum.',
      },
      {
        q: 'How do you organise a regular pickup volleyball group?',
        a: 'Keep one weekday, one start time and one court — an indoor gym, or a beach or park net. Agree a minimum-player threshold so nobody turns up to an empty court. Each person posts an intent in ToGethered — how likely they are to be there — and you read the spot-day before a cut-off you agreed. The Telegram bot can show that headcount on a group card. It does not book the gym or pick the sides.',
      },
      {
        q: 'What should a volleyball group-chat message say?',
        a: 'Day, time, a general court name, whether you are aiming for 4v4 or 6v6, how many players you need, and when you will decide. “Who’s in for Thursday?” plus a reply-by time is enough. Say who is bringing the ball.',
      },
      {
        q: 'How should a weekly volleyball group treat a maybe?',
        a: 'Treat it as uncertain, not as a yes. In ToGethered, maybe notifies people following the court, the same way likely and yes do, and the person can change it later. Can’t make it is no or unlikely. Decide before the cut-off whether maybes count toward your minimum.',
      },
      {
        q: 'Does ToGethered remind people, pick sides, or keep the score?',
        a: 'No. You paste a short reminder into the chat you already use. People who follow the court hear when someone posts maybe, likely or yes. The group splits sides after people arrive, and one person holds any gym booking. If you want a live score on a phone or a court display, GameBoard.live is the sister product for that. ToGethered organises who is coming.',
      },
    ],
  };
}

function volleyballGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const tool = localeHref(locale, '/tools/pickup-game-message/');
  const faq = localeHref(locale, '/faq/');
  const basketball = localeHref(locale, '/activities/basketball/');
  const football = localeHref(locale, '/activities/football/');
  const gameboard = 'https://gameboard.live/';

  return {
    openingHtml: `<strong>Регулярная дворовая группа по волейболу</strong> — это свободная компания, которая играет в волейбол в повторяющийся слот: клуба и постоянного состава нет. <strong>Дворовый волейбол</strong> — неформальная игра, где играют те, кто пришёл к сетке, без лиги. <strong>Еженедельная группа по волейболу</strong> — та же компания, если слот раз в неделю. <strong>Минимум игроков</strong>, или <strong>кворум</strong>, — наименьшее число людей, при котором компания всё-таки играет, чтобы никто не пришёл к пустой площадке. Собрать такую группу сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a> ToGethered: привычная площадка — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и видно, сколько нас скорее всего будет, без нового опроса. <strong>4 на 4</strong> — по четыре игрока в команде, <strong>6 на 6</strong> — по шесть. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой, бесплатный <a href="${tool}">шаблон сообщения для дворовой игры</a>, если текст ты по-прежнему пишешь сам, и остальные <a href="${activities}">занятия</a>.`,
    followUp: [
      'Обычно такой сбор затихает не у сетки, а в чате. Кто-то пишет «кто будет в четверг?», несколько человек отвечают «да», несколько — «может быть», и к вечеру никто не знает, бронировать зал или остаться дома.',
      `Тот же вопрос с числом есть у <a href="${basketball}">дворового баскетбола</a> и <a href="${football}">дворового футбола</a>. Ниже — как собрать регулярную дворовую группу по волейболу: где взять игроков, постоянный слот и площадка, минимум, чтобы никто не пришёл к пустой сетке, кто идёт, напоминание и что делать, если кто-то сорвался в последний момент. Этим шагам бот не обязателен. Он пригождается, когда явку хочется видеть на карточке, а не вычитывать из чата.`,
    ],
    sectionsHeading: 'Как собрать регулярную дворовую группу по волейболу',
    sections: [
      {
        heading: 'Сколько игроков нужно на 4 на 4 и на 6 на 6',
        paragraphs: [
          'Числа ниже — обычная практика дворовых компаний, а не статистика и не правило, которое применяет бот. В зале 6 на 6 — по шесть человек в команде: двенадцать игроков заполняют обе стороны. Часто зовут двенадцать–четырнадцать, чтобы игра жила, если один-двое не придут. На 4 на 4 — по четыре человека в команде: восьмерых хватает, чтобы заполнить обе стороны, и часто зовут восемь–десять. На пляже или в парке нередко играют 4 на 4 или двое на двое, если компания уже так играет. Договоритесь, при каком числе вы всё-таки играете и что делаете, когда не хватает одного-двух. Восемь–двенадцать игроков — обычный ориентир еженедельной группы: восемь закрывают 4 на 4, двенадцать — 6 на 6.',
          'Начни с тех, кто уже играет с вами или кто реально поедет на площадку. Напиши день недели, время и целитесь ли вы в 4 на 4 или в 6 на 6, и спроси, кому это подходит как постоянный сбор. Одной реплики в чате, который уже есть, достаточно. Не публикуйте список участников настоящей компании, ссылку на закрытый чат и домашний адрес на открытой странице. ToGethered приглашений не шлёт, этот минимум не задаёт и составы не делит. Он показывает, насколько люди вероятны, чтобы вы применили уже согласованное число.',
        ],
      },
      {
        heading: 'Постоянный слот и постоянная площадка',
        paragraphs: [
          'Сначала договоритесь об одном и том же дне недели и одном и том же времени — кто несёт мяч, можно решить следом. Обычно играют каждую неделю; раз в две недели тоже нормально, если недели плотные. Площадки бывают двух видов, и решения у них разные. Зал бронируют и оплачивают: слот держит один человек, а деньги компания закрывает между собой. Сетка на пляже или в парке часто без брони: пришли и делите её с теми, кто уже там, а погода ещё может всё отменить. В чате, который могут переслать, хватит общего названия: «привычный зал» или «сетка в парке». Не публикуйте частный адрес, код от двери и не ставьте на открытую страницу настоящую компанию вместе с её залом.',
          `В ToGethered эта площадка — <a href="${spots}">место</a>: кто-то добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Те, кто подписался, могут ограничить подписку днями, когда реально играют, и узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно. Публичный день на месте можно открыть без аккаунта: видно, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться на площадку, аккаунт нужен — почему, написано в <a href="${faq}">вопросах</a>.`,
          `Когда группа в Telegram привязана к этой одной площадке, команда <code>/date</code> публикует или обновляет живую карточку на день игры. День считается по UTC (всемирное координированное время), а не по местному времени; точные слова команды — в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка минимум не задаёт, составы не делит и ответы не выпрашивает. Кнопки I’m going и Maybe ответ не сохраняют: они открывают личный чат, и план появится, только если ты сам дойдёшь до конца шага через <code>/togethered</code> или <code>/menu</code>. Когда место добавлено, бот может предложить ссылку на сегодняшнюю или завтрашнюю игру — её можно вставить в чат. Без входа видно число, а не имена.`,
        ],
      },
      {
        heading: 'Поставьте минимум игроков',
        paragraphs: [
          'Заранее зафиксируйте наименьшее число, при котором вы вообще играете, и не меняйте его каждую неделю. Обычный ориентир: восемь, чтобы назвать это 4 на 4; двенадцать — для 6 на 6; меньше — только если вы уже согласились, что игра поменьше стоит поездки. Сетка в парке, до которой можно дойти пешком, может жить с меньшим порогом, чем арендованный зал через город. Этот порог — ваш. ToGethered его не задаёт, и карточка игру не отменит, если людей не хватает.',
          'Выберите момент, когда вы смотрите на вероятное число и решаете. Для игры в четверг вечером часто берут обед среды: у людей ещё есть время изменить планы. Сетка в парке без брони может подождать до утра того же дня. Если зал арендуете, поставьте точку достаточно рано, чтобы успеть её отменить на тех условиях, о которых вы договорились с залом. Эти условия — их, и эта страница их не формулирует.',
          'ToGethered игру не отменяет. До этой точки открой <strong>день на месте</strong> — все планы на эту площадку в эту дату — или карточку в группе. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно, в форме «4 going (1 likely) · 2 maybe». Эти цифры описывают карточку, а не настоящую компанию. К вашему минимуму считайте «точно» и «скорее всего», а входит ли в него «может быть» — решите заранее. Если до согласованного числа не хватает, напишите, что игры не будет, сколько ещё людей нужно, или назовите игру поменьше.',
        ],
      },
      {
        heading: 'Кто идёт: точно, скорее всего, может быть, не смогу',
        paragraphs: [
          `В чате люди часто отвечают «точно», «скорее всего», «может быть» или «не смогу». В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «приду, если вовремя уйду с работы» — настоящая информация. «Точно» — твёрдое «да». «Скорее всего» между «точно» и «может быть». «Может быть» — это не вежливое «да» и не забронированное место в составе. «Не смогу» — это «нет» или «вряд ли». Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на площадку; «нет» и «вряд ли» остаются тихими. Передумать, когда узнаешь больше, — нормально, а не невежливо. Шкала разобрана в <a href="${faq}">вопросах</a>.`,
          'До точки «играем / не играем» напиши коротко тем, кто ответил «может быть». Одной реплики достаточно. Не держи бронь зала в надежде, что «может быть» в последнюю минуту станет «точно», если вы договорились играть только полными составами. Если дворовый сбор позже станет игрой, куда нужно твёрдо записаться, для этого уже есть переход к RSVP.express — он показан на этой странице. Еженедельной группе твёрдый список гостей не нужен.',
        ],
      },
      {
        heading: 'Напоминание, без пинга по расписанию',
        paragraphs: [
          'Короткое напоминание — одна реплика в чате, которым компания уже пользуется, накануне: площадка, время, формат и крайний срок. ToGethered эту реплику не отправляет и по расписанию никого не будит. Он также не читает переписку и не решает, кого ещё нужно поторопить. Живое здесь — подписка: те, кто следит за площадкой, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно», и могут ограничить это днями, когда реально играют. «Нет» и «вряд ли» остаются тихими. Карточка ответы не выпрашивает.',
          `Если тот, кто обычно пишет эту реплику, в отъезде, любой, кто подписан на площадку, всё равно может опубликовать план и открыть день на месте. В этом и смысл <a href="${howItWorks}">регулярных встреч без организатора</a>. Число уже не в переписке, а на карточке — его может открыть любой в группе.`,
        ],
      },
      {
        heading: 'Если кто-то сорвался в последний момент',
        paragraphs: [
          'Попросите менять план, как только ясно, что прийти не получится, а не пропадать. «Нет» в последний момент полезнее, чем «точно», которое так и не пришло. Если вас стало меньше согласованного числа, обычные выходы такие: играть 4 на 4 вместо 6 на 6; играть тем составом, который есть, если компания уже договорилась об игре поменьше; или объявить в том же чате, что игры не будет, пока вечер ещё можно переиграть. ToGethered запасного не ищет, резервный список не ведёт и игру за вас не отменяет. Он показывает обновлённые планы, чтобы компания применила правило, которое уже записала.',
        ],
      },
      {
        heading: 'Сообщение в волейбольный чат',
        paragraphs: [
          'Если короткая реплика в чате, которым вы и так пользуетесь, всё ещё нужна — пусть она будет короткой. Это пример, а не настоящая компания и не настоящая площадка:',
        ],
        template: {
          text: 'Кто будет в четверг?\n19:00 в привычном зале — 6 на 6, если нас 12; 4 на 4, если нас 8.\nОтветьте, пожалуйста, до среды 12:00: точно / скорее всего / может быть / не смогу.\nЕсли меньше восьми — игры не будет, если мы заранее не договорились об игре поменьше.\nМяч берёт кто-то один.',
        },
      },
      {
        heading: 'Вставь текст сам или отдай явку боту',
        paragraphs: [
          `Бесплатный <a href="${tool}">шаблон сообщения для дворовой игры</a> собирает первый сбор, напоминание, короткую просьбу, что людей не хватает, или строку «игра будет» / «игры не будет» по тем данным, которые ты вводишь. Он работает в браузере и не сохраняет и не отправляет сообщение. Вставь его в тот групповой чат, которым компания уже пользуется. Сегодня ToGethered пишет в Telegram. WhatsApp в планах, без даты, и это сообщение бот за тебя не отправит.`,
          'Пиши в то время, когда в чат и так заглядывают, и крайний срок поставь уже в первом сообщении. Если людей не хватает, скажи, сколько ещё нужно и во что тогда играете. Если игры не будет, напиши об этом в том же чате, пока вечер ещё можно переиграть.',
        ],
      },
      {
        heading: 'Составы, мяч и кто бронирует зал',
        paragraphs: [
          'Делите составы, когда люди уже пришли. Обычный способ — два капитана набирают по очереди или перемешать завсегдатаев, чтобы стороны были ровнее. В чате договоритесь, кто несёт накачанный мяч и кто держит бронь зала. ToGethered составы не делит, площадку не бронирует и деньги не принимает. Сетке в парке или на пляже важнее точка сбора, чем бронь: «сетка ближе к дорожке», а не адрес дома.',
          `Если кому-то тащить через город мяч и сумку, к своему плану можно добавить <strong>подвоз</strong>: нужно подвезти или есть свободные места, из какого района и сколько мест. На карточке в группе видно, сколько предложений подвезти и сколько запросов, без подробностей. ToGethered никого не сводит, маршруты не строит и деньги не считает. Короткая версия — в <a href="${faq}">вопросах</a>.`,
        ],
      },
      {
        heading: 'Счёт, когда игра уже началась',
        paragraphs: [
          `ToGethered собирает игру: игроков, сессию и кто придёт. Если компании нужен счёт на телефоне или на экране у площадки, можно взять <a href="${gameboard}" rel="noopener">бесплатное живое табло GameBoard</a>. На GameBoard.live есть бесплатный план для любительских игр: живое табло с телефона и режим большого экрана для телевизора или проектора. Счёт ToGethered не ведёт.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Сколько игроков нужно на дворовый волейбол?',
        a: 'По обычной практике на 6 на 6 выходят по шесть человек в команде, то есть двенадцать, чтобы заполнить обе стороны. На 4 на 4 — по четыре, то есть восемь. Еженедельная группа часто зовёт от восьми до двенадцати, смотря какой формат. Это договорённость группы, не статистика, и ToGethered минимум не задаёт.',
      },
      {
        q: 'Как собрать регулярную дворовую группу по волейболу?',
        a: 'Оставьте один день недели, одно время и одну площадку — зал или сетку на пляже либо в парке. Договоритесь о минимуме игроков, чтобы никто не пришёл к пустой сетке. Каждый публикует в ToGethered план — насколько вероятно, что придёт, — а до заранее выбранной точки «играем / не играем» вы смотрите день на месте. Карточка в Telegram-группе может показать это число. Зал бот не бронирует и составы не делит.',
      },
      {
        q: 'Что писать в волейбольный чат?',
        a: 'День, время, общее название площадки, 4 на 4 или 6 на 6, сколько игроков нужно и когда вы решите. «Кто будет в четверг?» и срок ответа — этого достаточно. Напиши, кто несёт мяч.',
      },
      {
        q: 'Как относиться к ответу «может быть»?',
        a: 'Как к неуверенности, а не как к «да». В ToGethered «может быть» уведомляет тех, кто подписан на площадку, так же, как «скорее всего» и «точно», и ответ можно потом изменить. «Не смогу» — это «нет» или «вряд ли». До точки «играем / не играем» решите, входит ли «может быть» в ваш минимум.',
      },
      {
        q: 'ToGethered напоминает, делит составы или ведёт счёт?',
        a: 'Нет. Короткое напоминание ты вставляешь в чат, которым компания уже пользуется. Те, кто подписан на площадку, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно». Составы компания делит, когда люди уже пришли, а бронь зала держит кто-то один. Если нужен живой счёт на телефоне или на экране у площадки, для этого есть GameBoard.live. ToGethered собирает, кто придёт.',
      },
    ],
  };
}

function yogaGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const trailRunning = localeHref(locale, '/activities/trail-running/');
  const dance = localeHref(locale, '/activities/dance/');
  const bot = SITE.botUrl;

  return {
    openingHtml: `<strong>A self-organised yoga group</strong> is a loose group that practises yoga together on a repeating slot, with no studio membership and no fixed roster. <strong>How to organise a yoga group</strong> is the practical work of keeping that slot alive: who is coming, where you meet, and whether the session is worth holding. A <strong>community yoga group</strong> is the same idea when the people are neighbours, colleagues or friends who keep coming back, not a paid class with a teacher on a payroll. A <strong>regular yoga group</strong> is that group when the day and time stay put, week after week. A <strong>minimum</strong>, also called a <strong>quorum</strong>, is the smallest number that makes the session worthwhile, or that makes an informal split of a hall cost fair. ToGethered keeps that group going today in a free <a href="${chatBots}">Telegram bot</a>, <a href="${bot}">@ToGetheredBot</a>: the usual park, hall or shared room is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the group can see who is coming without a new poll. <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, and the other <a href="${activities}">activities</a>. A <a href="${hiking}">group hike</a> and a <a href="${trailRunning}">trail running group</a> are the neighbouring outdoor guides, and a <a href="${dance}">community dance group</a> keeps the same weekly rhythm in a hall or studio.`,
    followUp: [
      'The session usually fades in the chat, not on the mat. Someone asks who is in, a few people say yes, a few say maybe, and by the evening nobody knows whether to book the hall, carry extra mats, or stay home.',
      'What follows is how to organise a regular yoga group on its own: finding regulars, a consistent day, time and venue, a minimum so the session is worth holding, a definite yes against a maybe, and a reminder that does not turn into a noisy thread. Those steps are useful on their own. The bot is there when you want that attendance to live outside the thread.',
    ],
    sectionsHeading: 'How to organise a regular self-organised yoga group',
    sections: [
      {
        heading: 'Finding regulars, without the spam',
        paragraphs: [
          'Start with people who already practise with you, or who would actually travel to the park or the hall. Say the weekday, the time and whether you meet outdoors or indoors, and ask who wants that as a standing thing. One message in a chat you already have is enough.',
          'Keeping the group open is not the same as posting the call into every other chat you can find. Unrelated groups mute that, and a stranger’s chat is not a noticeboard. A new person joins because the place and the time stay the same, or because someone already in the group brings a friend. Do not publish a real group’s member list, a private chat link, or a home address on a public page.',
          `ToGethered does not send invitations, and it does not message people who have not chosen to follow the place. There is no guest list to maintain. Someone who follows the place can post their own intent. A public <strong>spot-day</strong> — everyone’s intents for that place on that date — shows how many people are coming, not their names, to a visitor who is not signed in. Posting an intent, or following the place, needs an account. The <a href="${faq}">FAQ</a> explains why.`,
        ],
      },
      {
        heading: 'Pick a consistent day, time and venue',
        paragraphs: [
          'Agree the same weekday and the same start time before you argue about who brings spare mats. Weekly is the usual rhythm for a regular yoga group; fortnightly works if diaries are tight. There are three common venues, and they need different decisions. A park or other outdoor space often has no booking: you turn up, share the grass with whoever else is there, and weather can still call it off. A community hall is booked: one person holds the slot, and the group settles any cost among themselves. A shared space — a spare room at work, a friend’s living room, a club room — needs a host who can actually open the door that day. In any chat you might forward, a general name is enough. “The usual park”, “the community hall” or “the shared room” will do. Do not publish a private address, a door code, or a real group’s home studio on a public page.',
          `In ToGethered that place is a <a href="${spots}">spot</a>: someone adds it once in the Telegram bot, and it stays there week after week. People who follow it can limit that to the weekdays they actually practise, and they hear when someone posts a plan. Nobody has to create a new event each week.`,
          `Once a Telegram group is bound to that one place, <code>/date</code> posts or refreshes a live card for the day you practise. The day is resolved in UTC (Coordinated Universal Time), not in local time. The <a href="${groupGuide}">Telegram meetup bot guide</a> lists the exact words the command accepts. The card does not book a hall, set a minimum, or chase replies. Tapping I’m going or Maybe on the card does not save an answer. It opens a private chat, and the intent is posted only if you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. When the spot is added, the bot can also offer a link to today’s or tomorrow’s session to paste into the chat. Someone who is not signed in sees the count, not the names.`,
        ],
      },
      {
        heading: 'Set a minimum so the session is worth holding',
        paragraphs: [
          'Agree the smallest number that makes the session worthwhile, and keep that number stable. For a park session, two or three is a common floor, so nobody turns up alone with a mat. For a booked hall, the floor is often higher, because the group is splitting a cost informally and a near-empty room is a wasted booking. That number is the group’s. ToGethered does not set it, and the card will not cancel the session when you are short. The bot does not take payment, hold a booking, or split a hall fee. If you hire a room, one person is the contact with whoever runs it, and everyone else pays them back in whatever way the group already uses.',
          'Pick a moment when you will look at the likely numbers and decide. For a Thursday evening session, Wednesday lunchtime is a common choice, because people can still change their plans. A park with nothing booked can wait until the morning of the session. If you hire a hall, set the cut-off early enough that you can still release it under the terms you agreed with whoever runs the hall. Those terms are theirs. This page cannot state them.',
          'ToGethered does not cancel the session. Before the cut-off, open the spot-day or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “4 going (1 likely) · 2 maybe”. Those figures describe the card, not a real group. Count yes and likely toward your minimum, and decide in advance whether maybes count. If you are short of the number you agreed, say the session is off, or say exactly how many more people you need.',
        ],
      },
      {
        heading: 'Know who is actually coming',
        paragraphs: [
          `In the chat you already use, people often reply yes, likely, maybe, or can’t make it. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I can come if I leave work on time” is real information. A yes is definite. Likely sits between yes and maybe. A maybe is not a polite yes, and it is not a reserved mat. Can’t make it is no or unlikely. Only maybe, likely and yes notify people following the place; no and unlikely stay quiet. Change your mind when you know more. That is expected, not rude. The <a href="${faq}">FAQ</a> covers the scale.`,
          'Before the cut-off, send a short check to the people who said maybe. One line is enough. Do not hold a hall booking open for a maybe that was never going to become a yes, if your rule was to meet only with the minimum you agreed. If the session later becomes a booked class people must commit to, that is the RSVP.express handoff already on this page. A regular yoga group does not need a firm guest list.',
        ],
      },
      {
        heading: 'Reminders, without a noisy chat thread',
        paragraphs: [
          `A simple reminder is one short line in the chat the group already uses, the day before, with the place, the start time and the cut-off. ToGethered does not send that line, and it does not run a scheduled reminder. It also does not read the thread and decide who still needs a nudge. What is live is the follow: people who follow the place hear when someone posts maybe, likely or yes, and they can limit that to the weekdays they actually practise. No and unlikely stay quiet. The card does not chase replies. That is how the headcount stays out of a thread of “who’s in?” messages.`,
          `If the person who usually writes the line is away, anyone who follows the place can still post an intent and open the spot-day. That is the point of a <a href="${howItWorks}">recurring meetup without an organiser</a>. The attendance is already outside the thread, on the card, for anyone in the group to read.`,
        ],
      },
      {
        heading: 'When the weather or a dropout changes the plan',
        paragraphs: [
          'Ask people to change their intent as soon as they know they cannot come, rather than going quiet. A last-minute no is more useful than a yes that never arrives. A park session can move indoors, or be called off, when the weather is poor — check the official forecast for where you meet, and say the go/no-go in the same chat, early enough that people can change their evening. ToGethered does not read the forecast, pick a substitute, or call the session off for you. It shows the updated intents, so the group can apply the rule it already wrote down. It is not a safety tool, and it does not teach the poses.',
        ],
      },
      {
        heading: 'A message for the yoga group chat',
        paragraphs: [
          'When you still want a line in the chat you already use, keep it short. This is an illustration, not a real group or a real place:',
        ],
        template: {
          text: 'Thursday yoga — who’s in?\n19:00 at the usual park, or the community hall if it is wet.\nPlease reply by Wednesday 12:00: yes / likely / maybe / can’t make it.\nWe meet if we have the minimum we agreed. Bring your own mat.\nSay if you can offer a spare mat.',
        },
      },
      {
        heading: 'Paste it into the chat you already use',
        paragraphs: [
          'ToGethered posts in Telegram today, and the bot will not send this message for you. Paste the line into the chat the yoga group already uses. Say the cut-off in the first message. If the session is off, say so in that same chat, early enough that people can change their evening.',
        ],
      },
      {
        heading: 'Mats, the hall, and who opens the door',
        paragraphs: [
          'Agree in the chat who brings spare mats, who holds any hall booking, and who can open a shared room. Rotate those jobs so they do not settle on one person forever. ToGethered does not book the hall, collect a fee, or check who packed a mat. A park needs a meeting point more than a booking — “the grass by the usual tree”, not a street address.',
          `If someone is carrying spare mats across town, they can add a <strong>lift</strong> on their intent: that they need a ride or can offer seats, from which area, and how many seats. The group card shows how many lifts are offered and how many people need one, not the details. ToGethered does not pair people, plan a route, or handle money. The <a href="${faq}">FAQ</a> has the short version.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How do you organise a yoga group that meets regularly?',
        a: 'Keep one weekday, one start time and one place — a park, a community hall, or a shared room. Agree a minimum so the session is worth holding, and so a hall cost can be split informally if you hired a room. Each person posts an intent in ToGethered — how likely they are to be there — and you read the spot-day before a cut-off you agreed. The Telegram bot can show that attendance on a group card. It does not book the hall or take payment.',
      },
      {
        q: 'What is a self-organised yoga group?',
        a: 'A self-organised yoga group is a loose group that practises yoga together on a repeating slot, with no studio membership and no fixed roster. A community yoga group is the same idea among people who keep coming back. A regular yoga group is that group when the day and time stay put.',
      },
      {
        q: 'How many people do you need for a community yoga group?',
        a: 'That is a group agreement, not a statistic. A park session can go ahead with two or three. A booked hall often needs a higher floor, because the group is splitting a cost among themselves. ToGethered does not set the minimum.',
      },
      {
        q: 'How should a regular yoga group treat a maybe?',
        a: 'Treat it as uncertain, not as a yes. In ToGethered, maybe notifies people following the place, the same way likely and yes do, and the person can change it later. Can’t make it is no or unlikely. Decide before the cut-off whether maybes count toward your minimum.',
      },
      {
        q: 'Does ToGethered remind people, book a hall, or take payment?',
        a: 'No. You paste a short reminder into the chat you already use. People who follow the place hear when someone posts maybe, likely or yes. One person holds any hall booking, and the group settles any cost among themselves. ToGethered does not send a scheduled reminder, book a room, or take payment.',
      },
    ],
  };
}

function yogaGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const trailRunning = localeHref(locale, '/activities/trail-running/');
  const dance = localeHref(locale, '/activities/dance/');
  const bot = SITE.botUrl;

  return {
    openingHtml: `<strong>Самостоятельная группа по йоге</strong> — свободная компания, которая занимается йогой в повторяющийся слот: абонемента в студию и постоянного состава нет. <strong>Как собрать группу на йогу</strong> — это практическая работа, чтобы слот жил: кто придёт, где встречаетесь и стоит ли вообще проводить занятие. <strong>Йога с компанией</strong> — та же идея, когда люди — соседи, коллеги или друзья, которые возвращаются снова, а не платный класс с преподавателем в штате. <strong>Регулярная группа по йоге</strong> — та же компания, если день и время не прыгают от недели к неделе. <strong>Минимум</strong>, или <strong>кворум</strong>, — наименьшее число людей, при котором занятие стоит проводить, или при котором неформально делить стоимость зала ещё честно. Собрать такую группу сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a> ToGethered, <a href="${bot}">@ToGetheredBot</a>: привычный парк, зал или общая комната — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и видно, кто придёт, без нового опроса. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой и остальные <a href="${activities}">занятия</a>. Рядом по теме — <a href="${hiking}">поход с друзьями</a>, <a href="${trailRunning}">трейлраннинг с компанией</a> и <a href="${dance}">танцы с компанией</a> — тот же недельный ритм, только в зале или студии.`,
    followUp: [
      'Обычно такое занятие затихает не на коврике, а в чате. Кто-то пишет «кто будет?», несколько человек отвечают «да», несколько — «может быть», и к вечеру никто не знает, бронировать зал, нести запасные коврики или остаться дома.',
      'Ниже — как собрать регулярную группу по йоге на практике: где взять завсегдатаев, постоянный день, время и место, минимум, чтобы занятие стоило проводить, «точно» и «может быть», и напоминание, которое не превращается в шумную переписку. Этим шагам бот не обязателен. Он пригождается, когда явку хочется видеть на карточке, а не вычитывать из чата.',
    ],
    sectionsHeading: 'Как собрать регулярную самостоятельную группу по йоге',
    sections: [
      {
        heading: 'Где взять завсегдатаев и не спамить',
        paragraphs: [
          'Начни с тех, кто уже занимается с вами или кто реально доедет до парка или зала. Напиши день недели, время и встречаетесь ли вы на улице или в помещении, и спроси, кому это подходит как постоянный сбор. Одной реплики в чате, который уже есть, достаточно.',
          'Открытая компания — это не то же самое, что кидать объявление во все чужие чаты. Такие чаты это глушат, и чужая переписка — не доска объявлений. Новый человек приходит, потому что место и время не меняются, или потому что кто-то из своих приводит друга. Не публикуйте список участников настоящей компании, ссылку на закрытый чат и домашний адрес на открытой странице.',
          `ToGethered приглашений не шлёт и не пишет тем, кто сам не подписался на место. Списка гостей вести не нужно. Кто подписан на место, может сам опубликовать план. Публичный <strong>день на месте</strong> — все планы на это место в эту дату — показывает гостю без входа, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться на место, аккаунт нужен. Почему — написано в <a href="${faq}">вопросах</a>.`,
        ],
      },
      {
        heading: 'Постоянный день, время и место',
        paragraphs: [
          'Сначала договоритесь об одном и том же дне недели и одном и том же времени — кто несёт запасные коврики, можно решить следом. Обычно занимаются каждую неделю; раз в две недели тоже нормально, если недели плотные. Места бывают трёх видов, и решения у них разные. Парк или другая площадка на улице часто без брони: пришли, делите траву с теми, кто уже там, а погода ещё может всё отменить. Зал бронируют: слот держит один человек, а любую стоимость компания закрывает между собой. Общая комната — свободный кабинет на работе, гостиная у друга, клубная — нужен хозяин, который в этот день реально откроет дверь. В чате, который могут переслать, хватит общего названия: «привычный парк», «зал» или «общая комната». Не публикуйте частный адрес, код от двери и не ставьте на открытую страницу настоящую компанию вместе с её студией.',
          `В ToGethered это место — <a href="${spots}">место</a>: кто-то добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Те, кто подписался, могут ограничить подписку днями, когда реально занимаются, и узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно.`,
          `Когда группа в Telegram привязана к этому одному месту, команда <code>/date</code> публикует или обновляет живую карточку на день занятия. День считается по UTC (всемирное координированное время), а не по местному времени; точные слова команды — в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка зал не бронирует, минимум не задаёт и ответы не выпрашивает. Кнопки I’m going и Maybe ответ не сохраняют: они открывают личный чат, и план появится, только если ты сам дойдёшь до конца шага через <code>/togethered</code> или <code>/menu</code>. Когда место добавлено, бот может предложить ссылку на сегодняшнее или завтрашнее занятие — её можно вставить в чат. Без входа видно число, а не имена.`,
        ],
      },
      {
        heading: 'Поставьте минимум, чтобы занятие стоило проводить',
        paragraphs: [
          'Заранее зафиксируйте наименьшее число, при котором занятие вообще имеет смысл, и не меняйте его каждую неделю. Для парка обычный пол — двое или трое, чтобы никто не пришёл один с ковриком. Для арендованного зала порог часто выше: компания неформально делит стоимость, и почти пустая комната — зря потраченная бронь. Этот порог — ваш. ToGethered его не задаёт, и карточка занятие не отменит, если людей не хватает. Бот деньги не принимает, бронь не держит и стоимость зала не делит. Если комнату снимаете, один человек на связи с теми, кто её сдаёт, а остальные возвращают ему долю так, как компания уже привыкла.',
          'Выберите момент, когда вы смотрите на вероятное число и решаете. Для занятия в четверг вечером часто берут обед среды: у людей ещё есть время изменить планы. Парк без брони может подождать до утра того же дня. Если зал арендуете, поставьте точку достаточно рано, чтобы успеть её отменить на тех условиях, о которых вы договорились с залом. Эти условия — их, и эта страница их не формулирует.',
          'ToGethered занятие не отменяет. До этой точки открой день на месте или карточку в группе. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно, в форме «4 going (1 likely) · 2 maybe». Эти цифры описывают карточку, а не настоящую компанию. К вашему минимуму считайте «точно» и «скорее всего», а входит ли в него «может быть» — решите заранее. Если до согласованного числа не хватает, напишите, что занятия не будет, или сколько ещё людей нужно.',
        ],
      },
      {
        heading: 'Кто идёт: точно, скорее всего, может быть, не смогу',
        paragraphs: [
          `В чате люди часто отвечают «точно», «скорее всего», «может быть» или «не смогу». В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «приду, если вовремя уйду с работы» — настоящая информация. «Точно» — твёрдое «да». «Скорее всего» между «точно» и «может быть». «Может быть» — это не вежливое «да» и не забронированный коврик. «Не смогу» — это «нет» или «вряд ли». Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на место; «нет» и «вряд ли» остаются тихими. Передумать, когда узнаешь больше, — нормально, а не невежливо. Шкала разобрана в <a href="${faq}">вопросах</a>.`,
          'До точки «занимаемся / не занимаемся» напиши коротко тем, кто ответил «может быть». Одной реплики достаточно. Не держи бронь зала в надежде, что «может быть» в последнюю минуту станет «точно», если вы договорились встречаться только при согласованном минимуме. Если сбор позже станет платным классом, куда нужно твёрдо записаться, для этого уже есть переход к RSVP.express — он показан на этой странице. Регулярной группе твёрдый список гостей не нужен.',
        ],
      },
      {
        heading: 'Напоминание, без шумной переписки',
        paragraphs: [
          'Короткое напоминание — одна реплика в чате, которым компания уже пользуется, накануне: место, время и крайний срок. ToGethered эту реплику не отправляет и по расписанию никого не будит. Он также не читает переписку и не решает, кого ещё нужно поторопить. Живое здесь — подписка: те, кто следит за местом, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно», и могут ограничить это днями, когда реально занимаются. «Нет» и «вряд ли» остаются тихими. Карточка ответы не выпрашивает. Так явка живёт не в ленте «кто будет?».',
          `Если тот, кто обычно пишет эту реплику, в отъезде, любой, кто подписан на место, всё равно может опубликовать план и открыть день на месте. В этом и смысл <a href="${howItWorks}">регулярных встреч без организатора</a>. Явка уже не в переписке, а на карточке — её может открыть любой в группе.`,
        ],
      },
      {
        heading: 'Если погода или кто-то сорвался меняет план',
        paragraphs: [
          'Попросите менять план, как только ясно, что прийти не получится, а не пропадать. «Нет» в последний момент полезнее, чем «точно», которое так и не пришло. Занятие в парке можно перенести в помещение или отменить, если погода плохая: посмотрите официальный прогноз там, где встречаетесь, и напишите решение в том же чате, пока вечер ещё можно переиграть. ToGethered прогноз не читает, запасного не ищет и занятие за вас не отменяет. Он показывает обновлённые планы, чтобы компания применила правило, которое уже записала. Это не инструмент безопасности, и позы он не учит.',
        ],
      },
      {
        heading: 'Сообщение в чат группы по йоге',
        paragraphs: [
          'Если короткая реплика в чате, которым вы и так пользуетесь, всё ещё нужна — пусть она будет короткой. Это пример, а не настоящая компания и не настоящее место:',
        ],
        template: {
          text: 'Йога в четверг — кто будет?\n19:00 в привычном парке, или в зале, если мокро.\nОтветьте, пожалуйста, до среды 12:00: точно / скорее всего / может быть / не смогу.\nВстречаемся, если нас не меньше согласованного минимума. Коврик свой.\nНапиши, если можешь дать запасной коврик.',
        },
      },
      {
        heading: 'Вставь текст в чат, которым уже пользуетесь',
        paragraphs: [
          'Сегодня ToGethered пишет в Telegram, и это сообщение бот за тебя не отправит. Вставь текст в тот чат, которым компания уже пользуется. Крайний срок поставь уже в первом сообщении. Если занятия не будет, напиши об этом в том же чате, пока вечер ещё можно переиграть.',
        ],
      },
      {
        heading: 'Коврики, зал и кто открывает дверь',
        paragraphs: [
          'В чате договоритесь, кто несёт запасные коврики, кто держит бронь зала и кто может открыть общую комнату. Передавайте эти роли по кругу, чтобы они не прилипли к одному человеку. ToGethered зал не бронирует, взнос не собирает и не проверяет, взял ли кто коврик. Парку важнее точка сбора, чем бронь: «трава у привычного дерева», а не адрес дома.',
          `Если кому-то тащить через город запасные коврики, к своему плану можно добавить <strong>подвоз</strong>: нужно подвезти или есть свободные места, из какого района и сколько мест. На карточке в группе видно, сколько предложений подвезти и сколько запросов, без подробностей. ToGethered никого не сводит, маршруты не строит и деньги не считает. Короткая версия — в <a href="${faq}">вопросах</a>.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Как собрать группу на йогу, чтобы она встречалась регулярно?',
        a: 'Оставьте один день недели, одно время и одно место — парк, зал или общую комнату. Договоритесь о минимуме, чтобы занятие стоило проводить, и чтобы стоимость зала можно было неформально разделить, если комнату снимали. Каждый публикует в ToGethered план — насколько вероятно, что придёт, — а до заранее выбранной точки вы смотрите день на месте. Карточка в Telegram-группе может показать эту явку. Зал бот не бронирует и деньги не принимает.',
      },
      {
        q: 'Что такое самостоятельная группа по йоге?',
        a: 'Самостоятельная группа по йоге — свободная компания, которая занимается йогой в повторяющийся слот: абонемента в студию и постоянного состава нет. Йога с компанией — та же идея среди людей, которые возвращаются снова. Регулярная группа по йоге — та же компания, если день и время не прыгают.',
      },
      {
        q: 'Сколько людей нужно компании, чтобы заниматься йогой вместе?',
        a: 'Это договорённость группы, не статистика. Занятие в парке может состояться вдвоём или втроём. Для арендованного зала порог часто выше, потому что стоимость делят между собой. ToGethered минимум не задаёт.',
      },
      {
        q: 'Как относиться к ответу «может быть»?',
        a: 'Как к неуверенности, а не как к «да». В ToGethered «может быть» уведомляет тех, кто подписан на место, так же, как «скорее всего» и «точно», и ответ можно потом изменить. «Не смогу» — это «нет» или «вряд ли». До точки «занимаемся / не занимаемся» решите, входит ли «может быть» в ваш минимум.',
      },
      {
        q: 'ToGethered напоминает, бронирует зал или принимает оплату?',
        a: 'Нет. Короткое напоминание ты вставляешь в чат, которым компания уже пользуется. Те, кто подписан на место, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно». Бронь зала держит кто-то один, а любую стоимость компания закрывает между собой. ToGethered по расписанию никого не будит, комнату не бронирует и деньги не принимает.',
      },
    ],
  };
}

function danceGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const yoga = localeHref(locale, '/activities/yoga/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const bot = SITE.botUrl;

  return {
    openingHtml: `<strong>A community dance group</strong> is a loose group of neighbours or friends who dance together on a repeating night, with no studio membership and no fixed roster. <strong>Community dance classes</strong> are the sessions that group runs for itself: someone who knows the steps walks the others through them, or the music goes on and people dance. <strong>How to organise a dance group</strong> is the practical work of keeping that night alive: who is coming, where you meet, and whether the session is worth running. A <strong>regular social dance group</strong> is that group when the night and the time stay put, week after week, and people come as much to dance with each other as to learn. In a partner dance, the <strong>lead</strong> and the <strong>follow</strong> are the two roles in each couple. A <strong>minimum</strong>, also called a <strong>quorum</strong>, is the smallest number that makes the session worthwhile — enough people and partners, or enough to share a hall fee fairly. ToGethered keeps that group going today in a free <a href="${chatBots}">Telegram bot</a>, <a href="${bot}">@ToGetheredBot</a>: the usual hall, studio or park is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the group can see who is coming without a new poll. <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, and the other <a href="${activities}">activities</a>. A <a href="${yoga}">self-organised yoga group</a> and a <a href="${hiking}">group hike</a> are the neighbouring guides.`,
    followUp: [
      'The night usually fades in the chat, not on the floor. Someone asks who is in, a few people say yes, a few say maybe, and by the afternoon nobody knows whether to book the hall, bring the speaker, or whether there will be anyone to partner with.',
      'What follows is how to organise a regular social dance group on its own: finding regulars and partners, a consistent night, time and venue, a minimum so the session is worth running, a definite yes against a maybe, and a reminder that keeps the night going when the usual organiser is away. Those steps are useful on their own. The bot is there when you want that attendance to live outside the thread.',
    ],
    sectionsHeading: 'How to organise a regular community dance group',
    sections: [
      {
        heading: 'Finding regulars and dance partners',
        paragraphs: [
          'Start with people who already dance with you, or who would actually travel to the hall on a weeknight. Say the style, the night, the time and the venue, and ask who wants that as a standing thing. One message in a chat you already have is enough, and you do not need a paid event listing to find the first few regulars.',
          'For a partner dance, ask people to say whether they usually lead, follow or are happy to do both, and whether they are coming with a partner. That is information for the group, kept in the group’s own chat. Keeping the group open is not the same as posting the call into every chat you can find. A new person joins because the night and the place stay the same, or because a regular brings a friend. Do not publish a real group’s member list, a private chat link, or a home address on a public page.',
          `ToGethered does not send invitations, and it does not message anyone who has not chosen to follow the place. It does not pair dance partners or balance leads and follows. Anyone who follows the place can post their own plan. A public <strong>spot-day</strong> — everyone’s intents for that place on that date — shows a signed-out visitor how many people are coming, not their names. Posting an intent or following a place needs an account. The <a href="${faq}">FAQ</a> explains why.`,
        ],
      },
      {
        heading: 'Pick a consistent night, time and venue',
        paragraphs: [
          'Agree the same weekday and the same start time before you argue about the playlist. Weekly is the usual rhythm for a regular social dance group; every other week works if diaries are tight. There are three common venues, and they need different decisions. A community hall is booked: one person holds the slot, and the group settles any cost among themselves. A studio is usually hired by the hour from whoever runs it, on their terms. A park or other outdoor space often has no booking, works for some styles in summer, and weather can still call it off. In any chat you might forward, a general name is enough. “The community hall”, “the usual studio” or “the bandstand in the park” will do. Do not publish a private address, a door code, or a real group’s home venue on a public page.',
          `In ToGethered that place is a <a href="${spots}">spot</a>: someone adds it once in the Telegram bot, and it stays there week after week. People who follow it can limit that to the weekdays they actually dance, and they hear when someone posts a plan. Nobody has to create a new event each week.`,
          `Once a Telegram group is bound to that one place, <code>/date</code> posts or refreshes a live card for the night you dance. The day is resolved in UTC (Coordinated Universal Time), not in local time. The <a href="${groupGuide}">Telegram meetup bot guide</a> lists the exact words the command accepts. The card does not book a hall, set a minimum, or chase replies. Tapping I’m going or Maybe on the card does not save an answer. It opens a private chat, and the intent is posted only if you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. When the spot is added, the bot can also offer a link to today’s or tomorrow’s session to paste into the chat. Someone who is not signed in sees the count, not the names.`,
        ],
      },
      {
        heading: 'Set a minimum so the session is worth running',
        paragraphs: [
          'Agree the smallest number that makes the night worthwhile, and keep that number stable. For a partner dance, think in couples as well as heads: an odd number or a room of only leads can still work if people rotate, but say what your group will accept. For a hired hall or studio, the floor is often higher, because the group is splitting a cost informally and a near-empty room is a wasted booking. That number is the group’s. ToGethered does not set it, and the card will not cancel the session when you are short. The bot does not take payment, hold a booking, or split a hall fee. If you hire a room, one person is the contact with whoever runs it, and everyone else pays them back in whatever way the group already uses.',
          'Pick a moment when you will look at the likely numbers and decide. For a Wednesday evening session, Tuesday evening or Wednesday lunchtime is a common choice, because people can still change their plans. If you hire a hall or studio, set the cut-off early enough that you can still release it under the terms you agreed with whoever runs it. Those terms are theirs. This page cannot state them.',
          'Before the cut-off, open the spot-day or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “6 going (2 likely) · 3 maybe”. Those figures describe the card, not a real group. Count yes and likely toward your minimum, and decide in advance whether maybes count. If you are short of the number you agreed, say the session is off, or say exactly how many more people — or partners — you need.',
        ],
      },
      {
        heading: 'Know who is actually coming',
        paragraphs: [
          `In the chat you already use, people often reply yes, likely, maybe, or can’t make it. ToGethered uses five levels — no, unlikely, maybe, likely, yes — because “I can come if my partner is free” is real information. A yes is definite. Likely sits between yes and maybe. A maybe is not a polite yes, and it is not a promised partner for someone else. Can’t make it is no or unlikely. Only maybe, likely and yes notify people following the place; no and unlikely stay quiet. Change your mind when you know more. That is expected, not rude. The <a href="${faq}">FAQ</a> covers the scale.`,
          'All of that sits in one shared view — the spot-day and the group card — instead of being scattered through group-chat scrollback. Before the cut-off, send a short check to the people who said maybe. One line is enough. If the session later becomes a paid class people must commit to, that is the RSVP.express handoff already on this page. A regular social dance group does not need a firm guest list.',
        ],
      },
      {
        heading: 'Reminders, and keeping the night going without the usual organiser',
        paragraphs: [
          `A simple reminder is one short line in the chat the group already uses, the day before, with the place, the start time and the cut-off. ToGethered does not send that line, and it does not run a scheduled reminder. It also does not read the thread and decide who still needs a nudge. What is live is the follow: people who follow the place hear when someone posts maybe, likely or yes, and they can limit that to the weekdays they actually dance. No and unlikely stay quiet. The card does not chase replies.`,
          `If the person who usually writes the line, holds the hall key or runs the music is away, anyone who follows the place can still post an intent and open the spot-day. That is the point of a <a href="${howItWorks}">recurring meetup without an organiser</a>: the attendance is already outside the thread, on the card, for anyone in the group to read. Agree in the chat who covers the booking, the key and the speaker that week, and rotate those jobs so a weekly or fortnightly night does not depend on one person.`,
        ],
      },
      {
        heading: 'A message for the dance group chat',
        paragraphs: [
          'When you still want a line in the chat you already use, keep it short. This is an illustration, not a real group or a real place:',
        ],
        template: {
          text: 'Wednesday dance night — who’s in?\n19:30 at the community hall.\nPlease reply by Tuesday 20:00: yes / likely / maybe / can’t make it — and lead, follow or either.\nWe go ahead if we have the minimum we agreed.\nSay if you can bring the speaker.',
        },
      },
      {
        heading: 'Paste it into the chat you already use',
        paragraphs: [
          'ToGethered posts in Telegram today, and the bot will not send this message for you. Paste the line into the chat the dance group already uses. Say the cut-off in the first message. If the session is off, say so in that same chat, early enough that people can change their evening.',
          `If someone is carrying the speaker across town, or needs a ride home after a late session, they can add a <strong>lift</strong> on their intent: that they need a ride or can offer seats, from which area, and how many seats. The group card shows how many lifts are offered and how many people need one, not the details. ToGethered does not pair people, plan a route, or handle money. It is not a safety tool, and it does not teach the steps.`,
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How do you organise a dance group that meets regularly?',
        a: 'Keep one weekday, one start time and one place — a community hall, a studio, or a park in good weather. Agree a minimum so the night is worth running, with enough partners, and so a hall fee can be split informally if you hired a room. Each person posts an intent in ToGethered — how likely they are to be there — and you read the spot-day before a cut-off you agreed. The Telegram bot can show that attendance on a group card. It does not book the hall or take payment.',
      },
      {
        q: 'What are community dance classes?',
        a: 'Community dance classes are sessions a community dance group runs for itself: someone who knows the steps walks the others through them, or the music goes on and people dance. A regular social dance group is that group when the night and the time stay put.',
      },
      {
        q: 'How many people do you need for a social dance group?',
        a: 'That is a group agreement, not a statistic. A partner dance needs enough couples, or people happy to rotate. A hired hall or studio often needs a higher floor, because the group is splitting a cost among themselves. ToGethered does not set the minimum.',
      },
      {
        q: 'Does ToGethered find dance partners?',
        a: 'No. It does not pair partners or balance leads and follows. People can say in the group chat whether they lead, follow or both, and the spot-day shows who is coming.',
      },
      {
        q: 'Does ToGethered remind people, book a hall, or take payment?',
        a: 'No. You paste a short reminder into the chat you already use. People who follow the place hear when someone posts maybe, likely or yes. One person holds any hall booking, and the group settles any cost among themselves. ToGethered does not send a scheduled reminder, book a room, or take payment.',
      },
    ],
  };
}

function danceGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const yoga = localeHref(locale, '/activities/yoga/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const bot = SITE.botUrl;

  return {
    openingHtml: `<strong>Танцы с компанией</strong> — свободная компания соседей или друзей, которая танцует вместе в повторяющийся вечер: абонемента в студию и постоянного состава нет. <strong>Танцевальные занятия для своих</strong> — это вечера, которые такая компания проводит сама: кто-то, кто знает шаги, показывает их остальным, или просто включают музыку и танцуют. <strong>Как собрать группу на танцы</strong> — это практическая работа, чтобы вечер жил: кто придёт, где встречаетесь и стоит ли вообще проводить занятие. <strong>Регулярная танцевальная группа</strong> — та же компания, если день и время не прыгают от недели к неделе, а люди приходят не только учиться, но и потанцевать друг с другом. В парном танце <strong>ведущий</strong> и <strong>ведомый</strong> — две роли в каждой паре. <strong>Минимум</strong>, или <strong>кворум</strong>, — наименьшее число людей, при котором вечер стоит проводить: хватает людей и пар, или стоимость зала можно честно разделить. Собрать такую группу сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a> ToGethered, <a href="${bot}">@ToGetheredBot</a>: привычный зал, студия или парк — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и видно, кто придёт, без нового опроса. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой и остальные <a href="${activities}">занятия</a>. Рядом по теме — <a href="${yoga}">йога с компанией</a> и <a href="${hiking}">поход с друзьями</a>.`,
    followUp: [
      'Обычно такой вечер затихает не на паркете, а в чате. Кто-то пишет «кто будет?», несколько человек отвечают «да», несколько — «может быть», и к обеду никто не знает, бронировать зал, нести колонку и будет ли с кем встать в пару.',
      'Ниже — как собрать регулярную танцевальную группу на практике: где взять завсегдатаев и партнёров, постоянный вечер, время и место, минимум, чтобы занятие стоило проводить, «точно» и «может быть», и напоминание, которое держит вечер живым, даже когда обычного организатора нет. Этим шагам бот не обязателен. Он пригождается, когда явку хочется видеть на карточке, а не вычитывать из чата.',
    ],
    sectionsHeading: 'Как собрать регулярную группу на танцы',
    sections: [
      {
        heading: 'Где взять завсегдатаев и партнёров',
        paragraphs: [
          'Начни с тех, кто уже танцует с тобой или кто реально доедет до зала в будний вечер. Напиши стиль, день, время и место и спроси, кому это подходит как постоянный сбор. Одной реплики в чате, который уже есть, достаточно — платная афиша, чтобы найти первых завсегдатаев, не нужна.',
          'Для парного танца попроси написать, кто обычно ведёт, кто ведомый, а кому всё равно, и придёт ли человек со своей парой. Это информация для компании, и живёт она в её собственном чате. Открытая компания — это не то же самое, что кидать объявление во все чужие чаты. Новый человек приходит, потому что вечер и место не меняются, или потому что кто-то из своих приводит друга. Не публикуй список участников настоящей компании, ссылку на закрытый чат и домашний адрес на открытой странице.',
          `ToGethered приглашений не шлёт и не пишет тем, кто сам не подписался на место. Пары он не подбирает и ведущих с ведомыми не уравнивает. Кто подписан на место, может сам опубликовать план. Публичный <strong>день на месте</strong> — все планы на это место в эту дату — показывает гостю без входа, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться на место, аккаунт нужен. Почему — написано в <a href="${faq}">вопросах</a>.`,
        ],
      },
      {
        heading: 'Постоянный вечер, время и место',
        paragraphs: [
          'Сначала договоритесь об одном и том же дне недели и одном и том же времени — плейлист можно обсудить следом. Обычно встречаются каждую неделю; раз в две недели тоже нормально, если недели плотные. Места бывают трёх видов, и решения у них разные. Зал в доме культуры или общественном центре бронируют: слот держит один человек, а любую стоимость компания закрывает между собой. Студию обычно снимают по часам у тех, кто её держит, на их условиях. Парк или другая площадка на улице часто без брони, летом подходит для части стилей, а погода ещё может всё отменить. В чате, который могут переслать, хватит общего названия: «зал», «привычная студия» или «площадка в парке». Не публикуй частный адрес, код от двери и не ставь на открытую страницу настоящую компанию вместе с её залом.',
          `В ToGethered это место — <a href="${spots}">место</a>: кто-то добавляет его один раз в Telegram-боте, и оно остаётся от недели к неделе. Те, кто подписался, могут ограничить подписку днями, когда реально танцуют, и узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно.`,
          `Когда группа в Telegram привязана к этому одному месту, команда <code>/date</code> публикует или обновляет живую карточку на вечер занятия. День считается по UTC (всемирное координированное время), а не по местному времени; точные слова команды — в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка зал не бронирует, минимум не задаёт и ответы не выпрашивает. Кнопки I’m going и Maybe ответ не сохраняют: они открывают личный чат, и план появится, только если ты сам дойдёшь до конца шага через <code>/togethered</code> или <code>/menu</code>. Когда место добавлено, бот может предложить ссылку на сегодняшнее или завтрашнее занятие — её можно вставить в чат. Без входа видно число, а не имена.`,
        ],
      },
      {
        heading: 'Поставь минимум, чтобы вечер стоило проводить',
        paragraphs: [
          'Заранее зафиксируйте наименьшее число, при котором вечер вообще имеет смысл, и не меняйте его каждую неделю. Для парного танца считайте не только людей, но и пары: нечётное число или одни ведущие ещё могут сработать, если меняться партнёрами, но скажите, что ваша компания готова принять. Для арендованного зала или студии порог часто выше: компания неформально делит стоимость, и почти пустой зал — зря потраченная бронь. Этот порог — ваш. ToGethered его не задаёт, и карточка занятие не отменит, если людей не хватает. Бот деньги не принимает, бронь не держит и стоимость зала не делит. Если зал снимаете, один человек на связи с теми, кто его сдаёт, а остальные возвращают ему долю так, как компания уже привыкла.',
          'Выберите момент, когда вы смотрите на вероятное число и решаете. Для занятия в среду вечером часто берут вечер вторника или обед среды: у людей ещё есть время изменить планы. Если зал или студию арендуете, поставьте точку достаточно рано, чтобы успеть отменить бронь на тех условиях, о которых вы договорились. Эти условия — их, и эта страница их не формулирует.',
          'До этой точки открой день на месте или карточку в группе. На карточке «going» складывает «точно» и «скорее всего», а «может быть» считается отдельно, в форме «6 going (2 likely) · 3 maybe». Эти цифры описывают карточку, а не настоящую компанию. К вашему минимуму считайте «точно» и «скорее всего», а входит ли в него «может быть» — решите заранее. Если до согласованного числа не хватает, напишите, что занятия не будет, или сколько ещё людей — или партнёров — нужно.',
        ],
      },
      {
        heading: 'Кто идёт: точно, скорее всего, может быть, не смогу',
        paragraphs: [
          `В чате люди часто отвечают «точно», «скорее всего», «может быть» или «не смогу». В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — потому что «приду, если партнёр свободен» — настоящая информация. «Точно» — твёрдое «да». «Скорее всего» между «точно» и «может быть». «Может быть» — это не вежливое «да» и не обещанный кому-то партнёр. «Не смогу» — это «нет» или «вряд ли». Только «может быть», «скорее всего» и «точно» уведомляют тех, кто подписан на место; «нет» и «вряд ли» остаются тихими. Передумать, когда узнаешь больше, — нормально, а не невежливо. Шкала разобрана в <a href="${faq}">вопросах</a>.`,
          'Всё это видно в одном общем месте — на дне на месте и на карточке в группе, — а не теряется в ленте чата. До точки «танцуем / не танцуем» напиши коротко тем, кто ответил «может быть». Одной реплики достаточно. Если сбор позже станет платным классом, куда нужно твёрдо записаться, для этого уже есть переход к RSVP.express — он показан на этой странице. Регулярной танцевальной группе твёрдый список гостей не нужен.',
        ],
      },
      {
        heading: 'Напоминание и вечер без обычного организатора',
        paragraphs: [
          'Короткое напоминание — одна реплика в чате, которым компания уже пользуется, накануне: место, время и крайний срок. ToGethered эту реплику не отправляет и по расписанию никого не будит. Он также не читает переписку и не решает, кого ещё нужно поторопить. Живое здесь — подписка: те, кто следит за местом, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно», и могут ограничить это днями, когда реально танцуют. «Нет» и «вряд ли» остаются тихими. Карточка ответы не выпрашивает.',
          `Если тот, кто обычно пишет эту реплику, держит ключ от зала или отвечает за музыку, в отъезде, любой, кто подписан на место, всё равно может опубликовать план и открыть день на месте. В этом и смысл <a href="${howItWorks}">регулярных встреч без организатора</a>: явка уже не в переписке, а на карточке — её может открыть любой в группе. Договоритесь в чате, кто на этой неделе отвечает за бронь, ключ и колонку, и передавайте эти роли по кругу, чтобы еженедельный или двухнедельный вечер не держался на одном человеке.`,
        ],
      },
      {
        heading: 'Сообщение в чат танцевальной группы',
        paragraphs: [
          'Если короткая реплика в чате, которым вы и так пользуетесь, всё ещё нужна — пусть она будет короткой. Это пример, а не настоящая компания и не настоящее место:',
        ],
        template: {
          text: 'Танцы в среду — кто будет?\n19:30 в зале.\nОтветьте, пожалуйста, до вторника 20:00: точно / скорее всего / может быть / не смогу — и веду, ведомый или всё равно.\nСобираемся, если нас не меньше согласованного минимума.\nНапиши, если можешь взять колонку.',
        },
      },
      {
        heading: 'Вставь текст в чат, которым уже пользуетесь',
        paragraphs: [
          'Сегодня ToGethered пишет в Telegram, и это сообщение бот за тебя не отправит. Вставь текст в тот чат, которым компания уже пользуется. Крайний срок поставь уже в первом сообщении. Если занятия не будет, напиши об этом в том же чате, пока вечер ещё можно переиграть.',
          `Если кому-то везти колонку через город или нужно добраться домой после позднего вечера, к своему плану можно добавить <strong>подвоз</strong>: нужно подвезти или есть свободные места, из какого района и сколько мест. На карточке в группе видно, сколько предложений подвезти и сколько запросов, без подробностей. ToGethered никого не сводит, маршруты не строит и деньги не считает. Это не инструмент безопасности, и шагам он не учит.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Как собрать группу на танцы, чтобы она встречалась регулярно?',
        a: 'Оставьте один день недели, одно время и одно место — зал, студию или парк в хорошую погоду. Договоритесь о минимуме, чтобы вечер стоило проводить и хватало партнёров, и чтобы стоимость зала можно было неформально разделить, если его снимали. Каждый публикует в ToGethered план — насколько вероятно, что придёт, — а до заранее выбранной точки вы смотрите день на месте. Карточка в Telegram-группе может показать эту явку. Зал бот не бронирует и деньги не принимает.',
      },
      {
        q: 'Что такое танцевальные занятия для своих?',
        a: 'Это вечера, которые танцевальная компания проводит сама: кто-то, кто знает шаги, показывает их остальным, или просто включают музыку и танцуют. Регулярная танцевальная группа — та же компания, если день и время не прыгают.',
      },
      {
        q: 'Сколько людей нужно танцевальной группе?',
        a: 'Это договорённость компании, не статистика. Парному танцу нужно достаточно пар или людей, готовых меняться партнёрами. Для арендованного зала или студии порог часто выше, потому что стоимость делят между собой. ToGethered минимум не задаёт.',
      },
      {
        q: 'ToGethered подбирает партнёров для танцев?',
        a: 'Нет. Пары он не подбирает и ведущих с ведомыми не уравнивает. В чате компании можно написать, кто ведёт, кто ведомый, а кому всё равно, а день на месте показывает, кто придёт.',
      },
      {
        q: 'ToGethered напоминает, бронирует зал или принимает оплату?',
        a: 'Нет. Короткое напоминание ты вставляешь в чат, которым компания уже пользуется. Те, кто подписан на место, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно». Бронь зала держит кто-то один, а любую стоимость компания закрывает между собой. ToGethered по расписанию никого не будит, зал не бронирует и деньги не принимает.',
      },
    ],
  };
}

function runningGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const trailRunning = localeHref(locale, '/activities/trail-running/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const bot = SITE.botUrl;

  return {
    openingHtml: `<strong>A social running club</strong> is a loose group of friends, colleagues or neighbours who meet to run together on a set weekday, usually a 5K or 10K loop through a park, along a river path or on quiet city streets, with no membership and no race entry. <strong>A recurring running group</strong> is that club when the day, the start time and the meeting point stay the same from week to week, so nobody has to send a fresh invitation each time. <strong>How to start a running club</strong> like that is mostly a short list of decisions made once: where you meet, which route you run, how you split into pace groups, and how many people it takes for the run to go ahead. A <strong>pace group</strong> is a smaller group inside the run that keeps one pace, so a first-timer on the 5K and a regular chasing a 10K personal best both have company. A <strong>bag drop</strong> is a place to leave a coat, a rucksack or a change of clothes while you run, such as a café counter or a boot of a car by the start. A <strong>minimum</strong>, also called a <strong>quorum</strong>, is the smallest turnout at which the run goes ahead, which for many groups simply means nobody ends up running alone. ToGethered keeps a group like this going today in a free <a href="${chatBots}">Telegram bot</a>, <a href="${bot}">@ToGetheredBot</a>: the meeting point is a <a href="${spots}">spot</a>, each person posts an <strong>intent</strong> (a plan to be there, and how likely they are), and the group can see who is coming without a new poll. <strong>RSVP</strong> (répondez s'il vous plaît, “please reply”) is the word the bot uses for the private step where you post that intent; it does not send invitations. See <a href="${howItWorks}">how recurring meetups work</a>, the <a href="${groupGuide}">Telegram meetup bot guide</a> for the live group card, and the other <a href="${activities}">activities</a>. If you run trail loops with climbs and lifts to the trailhead, the <a href="${trailRunning}">trail running group</a> guide covers that, and a <a href="${hiking}">group hike</a> is the walking neighbour.`,
    followUp: [
      'Most weekly runs do not stop because people stop wanting to run. They stop because the chat goes quiet. Someone writes “still on for Tuesday?”, two people react, one says “maybe if work is ok”, and by Monday night nobody knows whether three people or eight will be at the park gate, or who will run with the slowest person.',
      'What follows works without any app: where to find regular runners, a fixed day, route and meeting point, pace groups and a minimum turnout, an honest count of who is in, and a reminder that keeps the run going when the usual organiser is away. The bot helps when you want that count on one card instead of spread through the chat.',
    ],
    sectionsHeading: 'How to start a social running club that meets every week',
    sections: [
      {
        heading: 'Finding regular runners without a paid directory',
        paragraphs: [
          'Start with people who already run near you: colleagues who jog at lunch, neighbours you see on the river path, friends who keep saying they want to get back into running. Tell them the day, the time, the meeting point and roughly how far you go, and ask who would like that to become a weekly thing. One message in a chat you already share is enough, and you do not need a paid listing on a meetup directory to find the first few regulars.',
          'Say the pace and the distance in plain words. “About 6:30 per kilometre, 5K, we regroup at the bridge” tells a newcomer more than “easy social run”. People decide more readily when they know they will not be dropped halfway. A new runner usually joins because the day and the start stay the same, or because a regular brings them along. You do not need to post the call in every chat you can find, and a real group’s member list, a private chat link or anyone’s home address should never go on a public page.',
          `ToGethered does not send invitations, and it does not message anyone who has not chosen to follow the meeting point. It does not match runners by pace. Anyone who follows the meeting point can post their own plan. A public <strong>spot-day</strong> — everyone’s intents for that place on that date — shows a signed-out visitor how many people are coming, not their names. Posting an intent or following a place needs an account. The <a href="${faq}">FAQ</a> explains why.`,
        ],
      },
      {
        heading: 'A fixed day, time, route and meeting point',
        paragraphs: [
          'Pick one weekday and one start time and leave them alone. Tuesday or Wednesday evenings and Saturday mornings are common, but the day that suits your own people matters more than the day that sounds right. Choose a meeting point that is easy to describe and easy to reach: a park gate, a café on the corner, the steps by the footbridge. Then settle the route. A short loop of about 5K works for mixed groups because slower runners are never far from the start, and a longer 10K route can branch off for those who want it.',
          'Agree where bags go. Some cafés let a regular group leave bags behind the counter if the group buys coffee afterwards; otherwise a car parked by the start works, or people bring only what they can carry. Say whether there is coffee or breakfast afterwards, because for a social running club that part is often why people keep coming.',
          `In ToGethered the meeting point is a <a href="${spots}">spot</a>: someone adds it once in the Telegram bot, and it stays there week after week. People who follow it can limit that to the weekdays they actually run, and they hear when someone posts a plan. Nobody has to set up a new event each week.`,
          `Once a Telegram group is bound to that one place, <code>/date</code> posts or refreshes a live card for the day you run. The day is resolved in UTC (Coordinated Universal Time), not in local time. The <a href="${groupGuide}">Telegram meetup bot guide</a> lists the exact words the command accepts. The card does not choose a route, set a minimum, or chase replies. Tapping I’m going or Maybe on the card does not save an answer. It opens a private chat, and the intent is posted only if you finish that step yourself with <code>/togethered</code> or <code>/menu</code>. When the spot is added, the bot can also offer a link to today’s or tomorrow’s run to paste into the chat. Someone who is not signed in sees the count, not the names.`,
        ],
      },
      {
        heading: 'Pace groups, and a minimum so nobody runs alone',
        paragraphs: [
          'A social running club usually has more than one pace. Split into two or three pace groups before you set off, and name someone in each who knows the route and waits at the agreed points, such as the bridge, the bandstand or the halfway mark. Write the paces down in the message: for example a steady group around 7:00 per kilometre and a faster group nearer 5:30. Regroup at the end, so the run finishes together even if it split in the middle.',
          'Agree the smallest turnout at which the run goes ahead. For many groups that is two, because the point is that nobody runs alone; a group with several pace groups may want more, so each pace has company. That number belongs to the group. ToGethered does not set it, and the card will not cancel a run when you are short.',
          'Pick a moment to look at the numbers. For a Tuesday 19:00 run, Monday evening or Tuesday lunchtime gives people time to change plans. Open the spot-day or the group card. On the card, “going” is yes and likely together, and maybe is counted on its own, in the shape “5 going (1 likely) · 2 maybe”. Those figures describe the card, not a real group. Count yes and likely toward your minimum, and decide in advance whether maybes count. If the faster pace group has nobody yet, say so, so the one fast runner knows they may end up on their own.',
        ],
      },
      {
        heading: 'Who is in, maybe, or out, in one shared view',
        paragraphs: [
          `In the chat you already use, people answer with “in”, “probably”, “maybe if it stops raining” or “can’t this week”. ToGethered uses five levels — no, unlikely, maybe, likely, yes — so a maybe stays a maybe instead of being read as a yes. A yes is definite. Likely sits between yes and maybe. Can’t make it is no or unlikely. Only maybe, likely and yes notify people following the meeting point; no and unlikely stay quiet. Changing your mind when plans shift is expected. The <a href="${faq}">FAQ</a> covers the scale.`,
          'All of those answers sit in one shared view, the spot-day and the group card, instead of being spread through days of chat. Before the cut-off, a short check with the people who said maybe is enough. The note on an intent can carry a detail such as “10K pace group” or “5K only, then coffee”.',
        ],
      },
      {
        heading: 'Reminders, and keeping the weekly run going when the organiser is away',
        paragraphs: [
          'A useful reminder is one short line in the group chat, the day before, with the meeting point, the start time, the route and the cut-off. ToGethered does not send that line, and it does not run a scheduled reminder. It also does not read the thread and decide who still needs a nudge. What is live is the follow: people who follow the meeting point hear when someone posts maybe, likely or yes, and they can limit that to the weekdays they actually run. No and unlikely stay quiet. The card does not chase replies.',
          `When the person who usually writes that line is on holiday, ill or just busy, the run should still happen. Anyone who follows the meeting point can post an intent and open the spot-day, so the count is already there for whoever turns up first. That is the idea behind a <a href="${howItWorks}">recurring meetup without an organiser</a>. Agree in the chat who leads each pace group that week, and take turns, so the weekly run does not depend on one person.`,
        ],
      },
      {
        heading: 'A message for the running group chat',
        paragraphs: [
          'When you still want a line in the chat, keep it short. This is an illustration, not a real group or a real place:',
        ],
        template: {
          text: 'Tuesday run — who’s in?\n19:00 at the park gate, 5K loop (10K for anyone who wants it).\nTwo pace groups: steady around 7:00/km, faster around 5:30/km. We regroup at the bridge.\nBags behind the café counter, coffee after.\nReply by Tuesday 12:00: yes / likely / maybe / can’t make it — and which pace.',
        },
      },
      {
        heading: 'Paste it into the chat you already use',
        paragraphs: [
          'ToGethered posts in Telegram today, and the bot will not send this message for you. Paste it into the chat the running group already uses, with the cut-off in the first message. If the run is off because of ice, a storm or too few people, say so in that same chat early enough for people to change their evening.',
          'If someone drives to the meeting point and has spare seats, they can add a <strong>lift</strong> on their intent: that they can offer seats or need a ride, from which area, and how many seats. The group card shows how many lifts are offered and how many people need one, not the details. ToGethered does not pair people, plan a route, track a run, or handle money. It is not a safety or navigation tool, and it does not coach.',
        ],
      },
    ],
    faqHeading: 'Questions',
    faqs: [
      {
        q: 'How do you start a running club that meets every week?',
        a: 'Ask a few people who already run near you, then fix one weekday, one start time, one meeting point and one route, such as a 5K park loop. Agree pace groups and a minimum turnout, and read who is coming before a cut-off you agreed. In ToGethered the meeting point is a spot, each runner posts an intent, and the Telegram group card shows the count.',
      },
      {
        q: 'What is a social running club?',
        a: 'A social running club is a loose group that meets to run together on a set day, often a 5K or 10K loop in a park or on city streets, sometimes with coffee afterwards. It has no membership, coach or race entry, and people come as much for the company as for the training.',
      },
      {
        q: 'How is this different from a trail running group?',
        a: 'This guide is about city, park and road runs: a fixed meeting point, pace groups, a bag drop or coffee afterwards. The trail running group guide covers trail loops, distance and climb, terrain, no-drop regroup points and lifts to the trailhead.',
      },
      {
        q: 'How many people do you need for a weekly social run?',
        a: 'That is the group’s own decision, not a statistic. Many groups treat two as enough so nobody runs alone, and a group with several pace groups may want more. ToGethered does not set the minimum.',
      },
      {
        q: 'Does ToGethered send reminders or split runners into pace groups?',
        a: 'No. You paste a short reminder into the chat you already use. People who follow the meeting point hear when someone posts maybe, likely or yes. Pace groups are agreed by the runners themselves. ToGethered does not send a scheduled reminder, sort people by pace, or take payment.',
      },
    ],
  };
}

function runningGuideRu(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const groupGuide = localeHref(locale, '/guides/telegram-meetup-bot/');
  const faq = localeHref(locale, '/faq/');
  const trailRunning = localeHref(locale, '/activities/trail-running/');
  const hiking = localeHref(locale, '/activities/hiking/');
  const bot = SITE.botUrl;

  return {
    openingHtml: `<strong>Беговой клуб для своих</strong> — свободная компания друзей, коллег или соседей, которая собирается побегать вместе в постоянный день недели: обычно круг на 5 или 10 км по парку, вдоль набережной или по тихим городским улицам, без членских взносов и без заявки на забег. <strong>Регулярная беговая группа</strong> — тот же клуб, если день, время старта и место встречи не меняются от недели к неделе, и каждый раз заново никого звать не нужно. <strong>Как создать беговой клуб</strong> такого формата — это в основном несколько решений, которые принимают один раз: где встречаться, каким маршрутом бежать, как делиться на группы по темпу и сколько людей нужно, чтобы пробежка состоялась. <strong>Группа по темпу</strong> (pace group) — небольшая часть общей компании, которая держит один темп: так и новичок на пятёрке, и завсегдатай, который бежит десятку на личный рекорд, бегут не одни. <strong>Место для вещей</strong> — стойка кафе, багажник машины у старта или другое место, где можно оставить куртку, рюкзак или сменную одежду на время пробежки. <strong>Минимум</strong>, или <strong>кворум</strong>, — наименьшее число участников, при котором пробежка состоится; для многих компаний это просто значит, что никто не побежит в одиночку. Держать такую компанию сегодня помогает бесплатный <a href="${chatBots}">Telegram-бот</a> ToGethered, <a href="${bot}">@ToGetheredBot</a>: место встречи — это <a href="${spots}">место</a>, каждый публикует <strong>план</strong> (будет ли он там и насколько это вероятно), и видно, кто придёт, без нового опроса. <strong>RSVP</strong> (répondez s'il vous plaît, «ответьте, пожалуйста») — так бот называет шаг в личном чате, где ты публикуешь этот план; приглашений он не рассылает. Дальше — <a href="${howItWorks}">как устроены регулярные встречи</a>, <a href="${groupGuide}">гид по боту в группе</a> с живой карточкой и остальные <a href="${activities}">занятия</a>. Если вы бегаете круги по тропам, с набором высоты и подвозом к старту, об этом — <a href="${trailRunning}">трейлраннинг с компанией</a>, а рядом по теме ещё <a href="${hiking}">поход с друзьями</a>.`,
    followUp: [
      'Еженедельные пробежки чаще всего затухают не потому, что людям расхотелось бегать, а потому, что замолкает чат. Кто-то пишет «во вторник бежим?», двое ставят реакцию, один отвечает «может, если на работе отпустят», и к вечеру понедельника никто не знает, придут к воротам парка трое или восемь и кто побежит с самым медленным.',
      'Дальше — то, что работает и без всякого приложения: где найти постоянных бегунов, постоянный день, маршрут и место встречи, группы по темпу и минимум участников, честный подсчёт, кто будет, и напоминание, которое держит пробежку живой, даже когда обычного организатора нет. Бот пригодится, когда этот подсчёт хочется видеть на одной карточке, а не вычитывать из переписки.',
    ],
    sectionsHeading: 'Как создать беговой клуб, который собирается каждую неделю',
    sections: [
      {
        heading: 'Где найти постоянных бегунов без платной афиши',
        paragraphs: [
          'Начни с тех, кто уже бегает рядом: коллеги, которые выходят на пробежку в обед, соседи, которых ты встречаешь на набережной, друзья, которые давно собираются вернуться к бегу. Напиши им день, время, место встречи и примерную дистанцию и спроси, кому это подходит как еженедельная пробежка. Одной реплики в общем чате достаточно — платное объявление на сайте встреч, чтобы найти первых постоянных участников, не нужно.',
          'Темп и дистанцию называй простыми словами. «Примерно 6:30 на километр, 5 км, у моста собираемся вместе» скажет новичку больше, чем «лёгкая пробежка для всех». Люди охотнее соглашаются, когда знают, что их не бросят на полпути. Новый человек обычно приходит, потому что день и место старта не меняются, или потому что его приводит кто-то из своих. Рассылать объявление по всем чужим чатам не нужно, а список участников настоящей компании, ссылку на закрытый чат и чей-либо домашний адрес нельзя выкладывать на открытой странице.',
          `ToGethered приглашений не шлёт и не пишет тем, кто сам не подписался на место встречи. По темпу он бегунов не подбирает. Кто подписан на место, может сам опубликовать план. Публичный <strong>день на месте</strong> — все планы на это место в эту дату — показывает гостю без входа, сколько людей придёт, но не их имена. Чтобы опубликовать план или подписаться на место, аккаунт нужен. Почему — написано в <a href="${faq}">вопросах</a>.`,
        ],
      },
      {
        heading: 'Постоянный день, время, маршрут и место встречи',
        paragraphs: [
          'Выбери один день недели и одно время старта и больше их не двигай. Часто бегают вечером во вторник или среду и утром в субботу, но важнее день, который подходит именно твоим людям. Место встречи должно быть легко назвать и легко найти: ворота парка, кафе на углу, ступеньки у пешеходного моста. Потом договоритесь о маршруте. Короткий круг примерно на 5 км удобен для смешанной компании: медленные бегуны не уходят далеко от старта, а те, кому хочется больше, могут уйти на десятку по ответвлению.',
          'Решите, куда девать вещи. Некоторые кафе разрешают постоянной компании оставить сумки за стойкой, если после пробежки все берут кофе; иначе подойдёт машина у старта, или каждый берёт только то, что может нести с собой. Сразу скажи, будет ли после пробежки кофе или завтрак: в беговом клубе для своих именно ради этого люди часто и возвращаются.',
          `В ToGethered место встречи — это <a href="${spots}">место</a>: кто-то один раз добавляет его в Telegram-боте, и оно остаётся там неделю за неделей. Те, кто на него подписан, могут ограничить подписку днями, когда они действительно бегают, и узнают, когда кто-то публикует план. Каждую неделю заводить новое событие не нужно.`,
          `Когда группа в Telegram привязана к одному такому месту, <code>/date</code> публикует или обновляет живую карточку на день пробежки. День определяется по UTC (всемирное координированное время), а не по местному времени. Какие слова принимает команда, перечислено в <a href="${groupGuide}">гиде по боту в группе</a>. Карточка не выбирает маршрут, не задаёт минимум и не торопит с ответами. Нажатие «Иду» или «Может быть» на карточке само по себе ответ не сохраняет: открывается личный чат, и план публикуется, только если ты сам закончишь этот шаг через <code>/togethered</code> или <code>/menu</code>. При добавлении места бот может ещё предложить ссылку на сегодняшнюю или завтрашнюю пробежку, чтобы вставить её в чат. Без входа видно количество, а не имена.`,
        ],
      },
      {
        heading: 'Группы по темпу и минимум, чтобы никто не бежал один',
        paragraphs: [
          'В беговом клубе для своих обычно больше одного темпа. Перед стартом разделитесь на две-три группы по темпу и в каждой назовите человека, который знает маршрут и ждёт остальных в условленных точках: у моста, у ротонды, на середине круга. Темп лучше сразу написать в сообщении, например спокойная группа около 7:00 на километр и быстрая ближе к 5:30. В конце собирайтесь вместе, чтобы пробежка закончилась общей компанией, даже если по дороге вы разделились.',
          'Договоритесь, при каком наименьшем числе участников пробежка состоится. Для многих компаний хватает двоих, ведь главное — чтобы никто не бежал один; если групп по темпу несколько, может понадобиться больше, чтобы в каждом темпе было с кем бежать. Это число выбирает сама компания. ToGethered его не задаёт и не отменяет пробежку, если людей не хватает.',
          'Выбери момент, когда посмотришь на цифры. Для пробежки во вторник в 19:00 подойдёт вечер понедельника или обед вторника: у людей ещё будет время переиграть планы. Открой день на месте или карточку в группе. На карточке «идут» — это «точно» и «скорее всего» вместе, а «может быть» считается отдельно, например «5 идут (1 скорее всего) · 2 может быть». Эти цифры описывают карточку, а не настоящую компанию. Считай «точно» и «скорее всего» в минимум и заранее реши, учитывать ли «может быть». Если в быстрой группе пока никого нет, так и напиши, чтобы единственный быстрый бегун знал, что может оказаться один.',
        ],
      },
      {
        heading: 'Кто будет, кто «может быть», а кто нет — в одном месте',
        paragraphs: [
          `В привычном чате отвечают по-разному: «буду», «скорее всего», «может, если дождь кончится», «на этой неделе не смогу». В ToGethered пять уровней — нет, вряд ли, может быть, скорее всего, точно, — поэтому «может быть» так и остаётся «может быть», а не превращается в «да». «Точно» — окончательный ответ. «Скорее всего» — между «точно» и «может быть». «Не смогу» — это «нет» или «вряд ли». Подписчикам места встречи приходят только «может быть», «скорее всего» и «точно»; «нет» и «вряд ли» проходят тихо. Если планы поменялись, поменять ответ — нормально. Шкала описана в <a href="${faq}">вопросах</a>.`,
          'Все эти ответы собраны в одном месте — на дне на месте и на карточке в группе, — а не разбросаны по переписке за несколько дней. Перед крайним сроком достаточно коротко уточнить у тех, кто ответил «может быть». В заметке к плану можно указать деталь, например «десятка» или «только пятёрка, потом кофе».',
        ],
      },
      {
        heading: 'Напоминание и как сохранить еженедельную пробежку, когда организатора нет',
        paragraphs: [
          'Полезное напоминание — одна короткая строка в чате компании накануне: место встречи, время старта, маршрут и крайний срок ответа. ToGethered эту строку не отправляет и по расписанию никого не будит. Он и не читает переписку, чтобы решить, кого ещё нужно поторопить. Работает другое: подписка. Те, кто подписан на место встречи, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно», и могут ограничить это днями, когда они действительно бегают. «Нет» и «вряд ли» проходят тихо. Карточка ответы не выпрашивает.',
          `Если тот, кто обычно пишет эту строку, в отпуске, болеет или просто занят, пробежка всё равно должна состояться. Любой, кто подписан на место встречи, может опубликовать план и открыть день на месте, так что подсчёт уже готов для того, кто придёт первым. В этом и смысл <a href="${howItWorks}">регулярных встреч без организатора</a>. Договоритесь в чате, кто на этой неделе ведёт каждую группу по темпу, и меняйтесь, чтобы еженедельная пробежка не держалась на одном человеке.`,
        ],
      },
      {
        heading: 'Сообщение для бегового чата',
        paragraphs: [
          'Если строка в чате всё-таки нужна, пусть она будет короткой. Это пример, а не настоящая компания и не настоящее место:',
        ],
        template: {
          text: 'Пробежка во вторник — кто бежит?\n19:00 у ворот парка, круг 5 км (кому хочется — 10 км).\nДве группы: спокойная около 7:00/км, быстрая около 5:30/км. У моста собираемся вместе.\nВещи можно оставить за стойкой кафе, после — кофе.\nОтветьте до вторника 12:00: точно / скорее всего / может быть / не смогу — и в каком темпе.',
        },
      },
      {
        heading: 'Вставь текст в чат, которым уже пользуетесь',
        paragraphs: [
          'Сегодня ToGethered пишет в Telegram, и это сообщение бот за тебя не отправит. Вставь текст в чат, которым беговая компания уже пользуется, и поставь крайний срок уже в первом сообщении. Если пробежка отменяется из-за гололёда, непогоды или нехватки людей, напиши об этом в том же чате, пока вечер ещё можно переиграть.',
          'Если кто-то едет к месту встречи на машине и у него есть свободные места, к своему плану можно добавить <strong>подвоз</strong>: есть свободные места или нужно подвезти, из какого района и сколько мест. На карточке в группе видно, сколько предложений подвезти и сколько запросов, без подробностей. ToGethered никого не сводит, маршруты не строит, пробежку не записывает и деньги не считает. Это не инструмент безопасности или навигации, и тренировки он не ведёт.',
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Как создать беговой клуб, который собирается каждую неделю?',
        a: 'Позови нескольких человек, которые уже бегают рядом, и закрепи один день недели, одно время старта, одно место встречи и один маршрут, например круг по парку на 5 км. Договоритесь о группах по темпу и минимуме участников и посмотри, кто придёт, до согласованного крайнего срока. В ToGethered место встречи — это место, каждый бегун публикует план, а карточка в группе Telegram показывает количество.',
      },
      {
        q: 'Что такое беговой клуб для своих?',
        a: 'Это свободная компания, которая собирается побегать вместе в постоянный день, часто круг на 5 или 10 км по парку или городским улицам, иногда с кофе после. Взносов, тренера и заявки на забег нет, и приходят туда не только ради тренировки, но и ради компании.',
      },
      {
        q: 'Чем это отличается от трейлраннинга с компанией?',
        a: 'Здесь речь о пробежках по городу, парку и шоссе: постоянное место встречи, группы по темпу, место для вещей или кофе после. Страница про трейлраннинг с компанией — о кругах по тропам, дистанции и наборе высоты, покрытии, точках, где группа ждёт отставших, и подвозе к старту.',
      },
      {
        q: 'Сколько людей нужно для еженедельной пробежки?',
        a: 'Это решение самой компании, не статистика. Многие считают, что двоих достаточно, чтобы никто не бежал один, а если групп по темпу несколько, может понадобиться больше. ToGethered минимум не задаёт.',
      },
      {
        q: 'ToGethered присылает напоминания или делит бегунов по темпу?',
        a: 'Нет. Короткое напоминание ты вставляешь в чат, которым компания уже пользуется. Те, кто подписан на место встречи, узнают, когда кто-то публикует «может быть», «скорее всего» или «точно». О группах по темпу бегуны договариваются сами. ToGethered по расписанию никого не будит, по темпу никого не распределяет и деньги не принимает.',
      },
    ],
  };
}
