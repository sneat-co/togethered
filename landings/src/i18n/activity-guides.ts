/**
 * Optional long-form guides for activity pages that have outgrown the short
 * promo template (intro + four "why it fits" bullets).
 *
 * The activity URL and template family stay the same: [slug].astro renders a
 * guide when getActivityGuide(locale, slug) returns one. Football, basketball
 * and other activity-guide briefs can add entries here without a new route.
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
