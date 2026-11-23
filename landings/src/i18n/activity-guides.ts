/**
 * Optional long-form guides for activity pages that have outgrown the short
 * promo template (intro + four "why it fits" bullets).
 *
 * The activity URL and template family stay the same: [slug].astro renders a
 * guide when getActivityGuide(locale, slug) returns one. Football, basketball
 * and other activity-guide briefs can add entries here without a new route.
 */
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
  /** Paragraphs after the opening definition; may contain simple inline HTML. */
  followUp: string[];
  sectionsHeading: string;
  sections: ActivityGuideSection[];
  faqHeading: string;
  faqs: ActivityGuideFaq[];
}

export function getActivityGuide(locale: LangCode, slug: string): ActivityGuide | undefined {
  if (slug !== 'dungeons-and-dragons') return undefined;
  return locale === 'ru' ? dndGuideRu(locale) : dndGuideEn(locale);
}

function dndGuideEn(locale: LangCode): ActivityGuide {
  const howItWorks = localeHref(locale, '/how-it-works/');
  const spots = localeHref(locale, '/spots/');
  const chatBots = localeHref(locale, '/chat-bots/');
  const activities = localeHref(locale, '/activities/');
  const boardGames = localeHref(locale, '/activities/board-games/');
  const faq = localeHref(locale, '/faq/');

  return {
    followUp: [
      'That table — the same few people, meeting for months — is what usually dies when the calendar slips, not the plot.',
      `ToGethered is a free <a href="${chatBots}">Telegram bot</a> that helps a regular group keep meeting: each player posts an <strong>intent</strong> — a plan to be at the <a href="${spots}">spot</a> that night, with how likely they are — and everyone can see the likely table without the DM chasing the chat. See <a href="${howItWorks}">how recurring meetups work</a>, browse other <a href="${activities}">activities</a>, or go back to <a href="${boardGames}">board game nights</a>.`,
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

  return {
    followUp: [
      'Именно такой стол — одни и те же несколько человек, месяцами — обычно и гибнет, когда срывается календарь, а не сюжет.',
      `ToGethered — бесплатный <a href="${chatBots}">бот в Telegram</a>, который помогает постоянной группе встречаться снова и снова: каждый игрок публикует <strong>план</strong> — намерение быть в этот вечер на <a href="${spots}">месте</a>, с тем, насколько это вероятно, — и все видят вероятный стол, а мастеру не приходится никого гонять по чату. Как устроены <a href="${howItWorks}">регулярные встречи без организатора</a>, какие ещё есть <a href="${activities}">занятия</a>, и как рядом живут <a href="${boardGames}">настольные вечера</a>.`,
    ],
    sectionsHeading: 'Как собирать партию на D&D регулярно',
    sections: [
      {
        heading: 'Выберите постоянный слот',
        paragraphs: [
          'Сначала договоритесь о постоянном вечере и постоянном месте — сюжет 12-й сессии подождёт. Для кампании обычно берут каждую неделю; раз в две недели тоже работает, если расписания тугие. Главное — тот же вечер и тот же стол, чтобы календарь не пересобирать каждую неделю заново.',
          `В ToGethered это место так и называется — <a href="${spots}">место</a>: квартира, кафе, комната в клубе или чей-то обеденный стол. Кто-то из группы добавляет его один раз в Telegram-боте, и оно остаётся от сессии к сессии. Игроки, которые подписались на место (можно ограничить дни, когда вы реально играете), узнают, когда кто-то публикует план. Новое событие каждую неделю создавать не нужно.`,
        ],
      },
      {
        heading: 'Договоритесь о кворуме — и что делать, если кто-то не может',
        paragraphs: [
          'До старта кампании решите, за каким минимумом вы садитесь за стол — например мастер плюс трое игроков — и что делаете, если людей не хватает. Частые договорённости: играть тем составом, который есть; провести ваншот или побочную историю; сменить вечер на <a href="' +
            boardGames +
            '">настолки</a>; или отменить и сохранить следующую постоянную сессию.',
          'Это договорённости группы, а не правила, которые бот за вас применяет. ToGethered даёт <strong>день на месте</strong>: все планы на этот вечер и насколько каждый вероятен. Тогда вы применяете уже согласованное правило, а не изобретаете его в чате в половине седьмого.',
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
          'Для решения «играем / не играем» к кворуму считайте «скорее всего» и «точно», а входите ли в него «может быть» — решите заранее всей группой. Не ждите, что «может быть» в последнюю минуту станет «точно», если вы договорились играть только полным столом.',
        ],
      },
      {
        heading: 'Сообщение, которое можно вставить в групповой чат',
        paragraphs: [
          'Когда нужно коротко пнуть чат, в котором вы и так переписываетесь, хватит одной реплики. Это пример, а не настоящая группа и не настоящий адрес:',
        ],
        template: {
          text: 'Сессия 12, четверг 19:00 за привычным столом — кто в деле?\nПожалуйста, отметьте план в ToGethered (точно / скорее всего / может быть / нет) до вторника вечером.',
        },
      },
      {
        heading: 'На нулевой сессии договоритесь и о расписании, не только о сюжете',
        paragraphs: [
          'Нулевая сессия — разговор, который группа D&amp;D часто проводит до кампании: о тоне, персонажах и правилах стола. Заодно зафиксируйте календарь: постоянный вечер, место, кворум, точку «играем / не играем» и что делать, если кто-то не может. Запишите договорённость один раз, чтобы не пересобирать её каждый раз, когда у игрока вылез конфликт.',
        ],
      },
      {
        heading: 'Кто принимает у себя и кто везёт книги или снеки',
        paragraphs: [
          `Если вы чередуете квартиры, напишите в чате, кто принимает в эту сессию. Если кому-то везти через город книги, миниатюры или угощение, к своему плану можно добавить <strong>подвоз</strong>: что нужно подвезти или что есть свободные места, из какого района и сколько мест. Все, кто идёт, это видят и договариваются сами. ToGethered никого не сводит автоматически, маршруты не строит и деньги не считает — короткая версия есть в <a href="${faq}">FAQ</a>.`,
        ],
      },
    ],
    faqHeading: 'Вопросы',
    faqs: [
      {
        q: 'Как запланировать сессию D&D для постоянной группы?',
        a: 'Договоритесь о постоянном вечере и месте, и пусть каждый игрок опубликует в ToGethered план на эту дату — что он будет на месте, и насколько это вероятно. День на месте показывает вероятный стол, и никому не нужно гонять группу по чату.',
      },
      {
        q: 'Что делать, если игрок не может прийти?',
        a: 'Договоритесь об этом на нулевой сессии, а не в тот же вечер. Частые варианты: играть меньшим составом, провести ваншот, сменить вечер на настолки или отменить. Перед точкой «играем / не играем» посмотрите день на месте — есть ли ещё кворум.',
      },
      {
        q: 'Как относиться к «может быть»?',
        a: 'Как к неуверенности, а не как к «да». В ToGethered «может быть» уведомляет тех, кто подписан на место, так же, как «скорее всего» и «точно», и игрок может потом передумать. Для решения «играем / не играем» заранее решите, входит ли «может быть» в ваш минимум за столом.',
      },
      {
        q: 'Должен ли мастер гоняться за ответами?',
        a: 'Нет. Каждый игрок публикует свой план сам. Мастер может открыть день на месте и увидеть, кто скорее всего сядет за стол, — как и все остальные. ToGethered как раз для того, чтобы регулярной группе не нужен был организатор, который каждую неделю создаёт событие и собирает ответы.',
      },
      {
        q: 'Что такое ToGethered, в одном предложении?',
        a: 'ToGethered — бесплатный бот в Telegram для регулярных неформальных встреч: подписываешься на место, пишешь, насколько вероятно, что будешь, и видишь, кто ещё собирается.',
      },
    ],
  };
}
