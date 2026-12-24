/**
 * The content spine of the site.
 *
 * Two levels, deliberately:
 *
 *   Category — the five things people say they love doing. Drives the homepage
 *              selector: photo, copy, overlays, examples and handoffs all key
 *              off the selected category. Adding a sixth is: add an entry here,
 *              drop three photos in public/assets/photos/, done. No component
 *              changes, no page changes.
 *
 *   Activity — one searchable thing a person actually does ("kitesurfing").
 *              Each one gets its own page at /activities/<slug>/ for organic
 *              discovery. This list is meant to grow long; the category list
 *              is meant to stay short.
 *
 * Every activity belongs to exactly one category, so a category page can list
 * its activities and an activity page can offer its siblings, without either
 * hard-coding the other.
 */
import { ecosystem, type EcosystemProduct } from './ecosystem';

// Photographs are imported (not referenced from /public) so that Astro emits
// responsive, optimised WebP variants at build time. See PHOTO_CREDITS.md for
// sourcing and licences.
import fieldGames1 from '../assets/photos/field-games-1.jpg';
import fieldGames2 from '../assets/photos/field-games-2.jpg';
import fieldGames3 from '../assets/photos/field-games-3.jpg';
import watersports1 from '../assets/photos/watersports-1.jpg';
import watersports2 from '../assets/photos/watersports-2.jpg';
import watersports3 from '../assets/photos/watersports-3.jpg';
import boardGames1 from '../assets/photos/board-games-1.jpg';
import boardGames2 from '../assets/photos/board-games-2.jpg';
import boardGames3 from '../assets/photos/board-games-3.jpg';
import outdoor1 from '../assets/photos/outdoor-1.jpg';
import outdoor2 from '../assets/photos/outdoor-2.jpg';
import outdoor3 from '../assets/photos/outdoor-3.jpg';
import cycling1 from '../assets/photos/cycling-1.jpg';
import cycling2 from '../assets/photos/cycling-2.jpg';
import cycling3 from '../assets/photos/cycling-3.jpg';

/** An illustrative overlay shown over the hero photo. */
export interface CategoryOverlay {
  /** Ambient headcount, e.g. "6 likely". */
  count: string;
  /** What they're there for. */
  activity: string;
  /** A lift signal — MVP lift coordination is human and transparent. */
  lift: string;
}

export interface Category {
  slug: string;
  /** Label in the selector. */
  name: string;
  emoji: string;
  /** The one-line emotional promise for this category. */
  lead: string;
  /** Supporting copy shown under the hero when selected. */
  copy: string;
  /** Concrete gatherings, shown as chips. */
  examples: string[];
  /** Illustrative signal overlaid on the hero photo. */
  overlay: CategoryOverlay;
  /** Ecosystem handoffs relevant to this category, in escalation order. */
  handoffs: EcosystemProduct[];
  /**
   * Photographs for this category, most-hero-worthy first.
   *   [0] the homepage hero when this category is selected
   *   [1] the category card on /activities/
   *   [2] the activity pages in this category
   * Only [0] is loaded eagerly, and only for the initially-selected category.
   */
  photos: CategoryPhoto[];
}

export interface CategoryPhoto {
  src: ImageMetadata;
  alt: string;
}

export interface Activity {
  slug: string;
  name: string;
  category: string;
  emoji: string;
  /** Page hero line. */
  tagline: string;
  /** Opening paragraph — why this activity is hard to coordinate. */
  intro: string;
  /** Why ToGethered fits, in the canonical use-case voice. */
  why: string[];
  seoTitle: string;
  seoDescription: string;
  /**
   * Descriptive link text used on the activities hub and sibling cards.
   * Falls back to `name` when omitted.
   */
  linkAnchor?: string;
  /**
   * Short label for a tool that inserts the activity into a sentence.
   * Falls back to `name`. Keeps "Football" in the pickup-message generator
   * when the page title is the longer "Pickup football".
   */
  messageLabel?: string;
}

export const categories: Category[] = [
  {
    slug: 'field-games',
    name: 'Field Games',
    emoji: '⚽',
    lead: 'A game only happens when enough people turn up.',
    copy:
      'Nobody wants to be the one nagging the group chat again. Say you are in, watch the number build, and when there are enough of you — play.',
    examples: ['Tuesday 5-a-side', 'Sunday pickup basketball', 'Weekly volleyball', 'Winter hockey'],
    overlay: { count: '8 likely', activity: 'Basketball · 18:00', lift: '2 seats from Northside' },
    // The full ladder, and the clearest example of it: a kickabout becomes a
    // match (GameBoard.live), a match becomes a fixture people must commit to
    // (RSVP.express), and a fixture becomes a cup with rounds, venues and a
    // schedule (Eventius).
    handoffs: [ecosystem.gameboard, ecosystem.rsvp, ecosystem.eventius],
    photos: [
      { src: fieldGames1, alt: 'Players in bibs mid-game on a neighbourhood pitch, one striking the ball towards goal' },
      { src: fieldGames2, alt: 'Four friends playing basketball together on an outdoor court' },
      { src: fieldGames3, alt: 'Kids playing a street football game together' },
    ],
  },
  {
    slug: 'watersports',
    name: 'Watersports',
    emoji: '🪁',
    lead: 'The wind picks the day. You just need to find your people.',
    copy:
      'Conditions turn on a few hours notice, the gear barely fits in one car, and the good window is gone by the time a group chat agrees. Post the spot and your time, and see who else is already going.',
    examples: ['Kite session when it blows', 'Dawn paddle', 'Windsurf window', 'Open-water swim'],
    overlay: { count: '5 likely', activity: 'Kitesurfing · 14:00', lift: 'Need a lift — board + kite' },
    handoffs: [ecosystem.rsvp],
    photos: [
      { src: watersports1, alt: 'A group out on the water together during a kitesurfing session' },
      { src: watersports2, alt: 'Three friends paddleboarding together along a marina' },
      { src: watersports3, alt: 'Five friends standing together on the beach with their kiteboards' },
    ],
  },
  {
    slug: 'board-games',
    name: 'Board Games',
    emoji: '🎲',
    lead: 'A table forms the moment four people say yes.',
    copy:
      'The regular games night dies of scheduling, not of interest. Keep it alive with a standing spot and a light signal — no poll, no thread, no chasing.',
    examples: ['Catan night', 'Chess at the café', 'D&D campaign', 'Learn-to-play evening'],
    overlay: { count: '4 likely', activity: 'Board games · 19:30', lift: 'Bringing the big box' },
    // A games night that grows into a tournament needs both rungs: firm numbers
    // first (RSVP.express), then real planning — rounds, tables, timings —
    // which is Eventius's job.
    handoffs: [ecosystem.rsvp, ecosystem.eventius],
    photos: [
      { src: boardGames1, alt: 'Two friends playing a tabletop roleplaying game together at a table' },
      { src: boardGames2, alt: 'A group of friends sitting on the floor playing a game together' },
      { src: boardGames3, alt: 'Friends laughing around a stacking-block game' },
    ],
  },
  {
    slug: 'outdoor',
    name: 'Hiking / Outdoor',
    emoji: '🥾',
    lead: 'One meeting point. Everyone else can be flexible.',
    copy:
      'Some will commit weeks ahead, some decide on Friday night, and both are fine. Attendance stays loose while the trailhead, the timing and who needs a lift stay clear.',
    examples: ['Saturday ridge walk', 'Evening climbing session', 'Trail run loop', 'Park yoga'],
    overlay: { count: '7 likely', activity: 'Hiking · 08:00', lift: '3 seats from the station' },
    handoffs: [ecosystem.rsvp],
    photos: [
      { src: outdoor1, alt: 'Hikers pausing together at a mountain viewpoint' },
      { src: outdoor2, alt: 'A group of friends walking a ridge together with backpacks' },
      { src: outdoor3, alt: 'Five friends laughing together on a forest trail' },
    ],
  },
  {
    slug: 'cycling',
    name: 'Cycling',
    emoji: '🚴',
    lead: 'Same road, same time — just more wheels.',
    copy:
      'The regular ride should not need a weekly poll. Set the spot, say when you are rolling out, and let the people who ride your pace find it.',
    examples: ['Sunday road ride', 'Gravel loop', 'MTB laps after work', 'Coffee ride'],
    overlay: { count: '9 likely', activity: 'Gravel · 09:00', lift: 'Rack space for 2 bikes' },
    handoffs: [ecosystem.rsvp],
    photos: [
      { src: cycling1, alt: 'Four friends riding bikes together along a riverside path' },
      { src: cycling2, alt: 'A group of cyclists resting together during a ride' },
      { src: cycling3, alt: 'Five mountain bikers regrouping together above a valley' },
    ],
  },
];

export const activities: Activity[] = [
  // ---- Field Games -------------------------------------------------------
  {
    slug: 'basketball',
    name: 'Pickup basketball',
    category: 'field-games',
    emoji: '🏀',
    tagline: 'Get to ten. Then play.',
    intro:
      'Pickup basketball lives or dies on headcount. Four people at the court is a shootaround; ten is a game. The problem is nobody knows which one they are driving across town for.',
    why: [
      'The likely headcount is visible before anyone leaves the house.',
      'No organiser required — anyone can say they are going and the rest follow.',
      'Regulars subscribe to the court once and stop watching the group chat.',
      'Someone with a car can offer the two spare seats without a separate thread. The group card shows lift counts only, not those seats.',
    ],
    seoTitle: 'Pickup basketball organiser for your weekly run',
    seoDescription:
      'Telegram pickup basketball: weekly pickup run, 5v5/3v3, without a group chat. See the likely headcount before you travel, follow your regular court, sort lifts.',
    linkAnchor: 'pickup basketball',
  },
  {
    slug: 'football',
    name: 'Pickup football',
    category: 'field-games',
    emoji: '⚽',
    tagline: 'A weekly 5-a-side, without running a club.',
    intro:
      'Pickup football is an informal game where whoever turns up plays, with no fixed team or league.',
    why: [
      'The usual pitch stays as a spot, so regulars follow it once instead of restarting the chat.',
      'Five levels — no, unlikely, maybe, likely, yes — so a maybe is not counted as a yes.',
      'In a Telegram group tied to that pitch, the live card shows who is going.',
      'Sides, the ball and the booking stay with the group. A firm guest list is only if it becomes a fixture.',
    ],
    seoTitle: 'Pickup football organiser for weekly 5-a-side',
    seoDescription:
      'Organise weekly pickup football and 5-a-side in Telegram: how many players you need, a group-chat message, and when to call the game on or off.',
    linkAnchor: 'pickup football',
    messageLabel: 'Football',
  },
  {
    slug: 'hockey',
    name: 'Hockey',
    category: 'field-games',
    emoji: '🏒',
    tagline: 'Ice time is booked. Bodies are the hard part.',
    intro:
      'Hockey has a fixed slot and a hard minimum. Short a goalie and the whole session is wasted — and you find out at the rink.',
    why: [
      'A hard minimum is visible early, while there is still time to fix it.',
      'Gaps are obvious to everyone, not just to whoever booked the ice.',
      'Gear is bulky — lift offers sit right on the session.',
      'Regulars follow the rink and get pinged only for their nights.',
    ],
    seoTitle: 'Pickup hockey — fill the roster before the ice time',
    seoDescription:
      'Fill a pickup hockey session without chasing people. See the likely roster early, sort lifts for the gear, and skate. Less coordination. More together.',
  },
  {
    slug: 'volleyball',
    name: 'Pickup volleyball',
    category: 'field-games',
    emoji: '🏐',
    tagline: 'Get to eight. Then play.',
    intro:
      'A recurring pickup volleyball group is a loose group that plays volleyball on a repeating slot, with no club and no fixed roster.',
    why: [
      'The usual court or net stays as a spot, so regulars follow it once instead of restarting the chat.',
      'Five levels — no, unlikely, maybe, likely, yes — so a maybe is not counted as a yes.',
      'In a Telegram group tied to that court, the live card shows who is going.',
      'Sides, the ball and any gym booking stay with the group. A firm guest list is only if it becomes a fixture.',
    ],
    seoTitle: 'Organise a regular pickup volleyball group',
    seoDescription:
      'How to organise a regular pickup volleyball group: 4v4 or 6v6, 8–12 players, a standing court, and a minimum so nobody finds an empty net.',
    linkAnchor: 'pickup volleyball group',
    messageLabel: 'Volleyball',
  },

  // ---- Watersports -------------------------------------------------------
  {
    slug: 'kitesurfing',
    name: 'Kitesurfing',
    category: 'watersports',
    emoji: '🪁',
    tagline: 'When it blows, you have hours — not days.',
    intro:
      'The forecast turns, the window is short, and the question is always the same: is anyone else going, and can someone take my kit?',
    why: [
      'Weather decides the day, so a standing spot beats a scheduled event every time.',
      'You can see who is already committed before you commit yourself.',
      'Kites and boards need a big car — lift offers and requests sit on the session.',
      'Never rig alone: a launch buddy is a safety matter, not a nicety.',
    ],
    seoTitle: 'Kitesurfing — find the session and the lift',
    seoDescription:
      'Coordinate kitesurfing around the wind window. See who is heading to the spot, sort a lift for the kit, and never rig alone. Less coordination. More together.',
  },
  {
    slug: 'windsurfing',
    name: 'Windsurfing',
    category: 'watersports',
    emoji: '🌊',
    tagline: 'The right spot for today’s wind.',
    intro:
      'Conditions pick the spot, not the calendar. The people who read the forecast the same way you do are the people you want to find.',
    why: [
      'Conditions and spot choice decide whether a session happens at all.',
      'Follow several spots and let the wind decide which one lights up.',
      'Rig-sharing and lifts are visible on the day.',
      'No host, no invitations — just who is going where.',
    ],
    seoTitle: 'Windsurfing — pick the spot, find the people',
    seoDescription:
      'Windsurfing coordination that follows the wind. Post your spot and window, see who else is going, and sort the kit. Less coordination. More together.',
  },
  {
    slug: 'paddleboarding',
    name: 'Paddleboarding',
    category: 'watersports',
    emoji: '🏄',
    tagline: 'A flat morning is better shared.',
    intro:
      'Paddleboarding is easy to do alone and much better with two or three others — if anyone knew you were going.',
    why: [
      'Signal a shared time window at the right spot without organising anything.',
      'Regulars converge on the calm mornings without a thread.',
      'Boards take space — lift offers make the difference.',
      'Company on open water is a safety margin as well as a pleasure.',
    ],
    seoTitle: 'Paddleboarding — find people on the water',
    seoDescription:
      'Find people for a paddle. Post the spot and your window, see who else is out, and share the drive. Less coordination. More together.',
  },
  {
    slug: 'open-water-swimming',
    name: 'Open-water swimming',
    category: 'watersports',
    emoji: '🏊',
    tagline: 'Never swim it alone.',
    intro:
      'Cold water rewards regulars and punishes solo improvisation. The swim you want is the one where two other people are already in.',
    why: [
      'A shared time window at a known spot, without a formal club.',
      'Regulars produce a signal every week, not once a season.',
      'Coarse presence tells you the spot is active before you sign in.',
      'A buddy in the water is the whole point.',
    ],
    seoTitle: 'Open-water swimming — find your regulars',
    seoDescription:
      'Open-water swimming with company. Follow your spot, see who is in, and never swim alone. Less coordination. More together.',
  },

  // ---- Board Games -------------------------------------------------------
  {
    slug: 'board-games',
    name: 'Board game nights',
    category: 'board-games',
    emoji: '🎲',
    tagline: 'Keep the table alive.',
    intro:
      'A board game night is a regular get-together where the same loose group meets to play tabletop games at a home, café or club. A table is one group playing one game together.',
    why: [
      'A casual recurring community needs just enough visibility to know a table will form.',
      'Interest is visible without anyone hosting.',
      'A standing spot — a café, a flat, a club — that regulars can return to.',
      'Grow into a proper tournament only when it deserves one.',
    ],
    seoTitle: 'Board game night organiser: keep a regular games night going',
    seoDescription:
      'Organise a recurring board game night: a standing place, a go/no-go cut-off, and who is likely at the table — in the ToGethered Telegram bot.',
    linkAnchor: 'board game night guide',
  },
  {
    slug: 'chess',
    name: 'Chess',
    category: 'board-games',
    emoji: '♟️',
    tagline: 'One opponent is enough.',
    intro:
      'Chess needs the smallest possible gathering — two people, one table — which is exactly why a whole event feels absurd.',
    why: [
      'The lightest possible signal for the lightest possible gathering.',
      'A café or club as a standing spot, open to anyone who follows it.',
      'Newcomers can see the spot is active before they walk in.',
      'Escalate to RSVP.express only for an actual tournament.',
    ],
    seoTitle: 'Chess meetups — find an opponent at your spot',
    seoDescription:
      'Find a game of chess nearby. Follow a café or club, see when people are playing, and turn up. Less coordination. More together.',
  },
  {
    slug: 'dungeons-and-dragons',
    name: 'D&D and tabletop RPGs',
    category: 'board-games',
    emoji: '🐉',
    tagline: 'The campaign dies of scheduling, not of plot.',
    intro:
      'Dungeons & Dragons (D&D) is a tabletop roleplaying game (TTRPG) where a Dungeon Master (DM) runs the story for a small group of players over repeated sessions. A campaign is that series of sessions with the same group.',
    why: [
      'Recurring by nature — exactly the shape ToGethered is built for.',
      'The group sees the likely table forming without the DM chasing anyone.',
      'A standing spot and a standing night, with flexible reality on top.',
      'Optional lift coordination for whoever hauls the books.',
    ],
    seoTitle: 'D&D scheduling for a regular group: keep the campaign going',
    seoDescription:
      'Keep a Dungeons & Dragons (D&D) campaign meeting: pick a standing night, agree a quorum, and see who is likely at the table — in the ToGethered Telegram bot.',
    linkAnchor: 'D&D group scheduling',
  },

  // ---- Outdoor -----------------------------------------------------------
  {
    slug: 'hiking',
    name: 'Group hike',
    category: 'outdoor',
    emoji: '🥾',
    tagline: 'A regular day, a clear meeting point, and room for the forecast.',
    intro:
      'A group hike is a walk that a loose group of friends takes together, usually on the same weekday, with no club and no fixed list of who must come.',
    why: [
      'The meeting point stays as a spot, so regulars follow it once instead of restarting the chat.',
      'Five levels — no, unlikely, maybe, likely, yes — so a maybe on the forecast is not counted as a yes.',
      'In a Telegram group tied to that meeting point, the live card shows who is going.',
      'A lift to the trailhead is a note on the plan. The group card shows how many lifts are offered and how many people need one.',
    ],
    seoTitle: 'Organise a group hike: meeting point and lifts',
    seoDescription:
      'Organise a group hike in Telegram: a clear meeting point, who in the hiking group is still a maybe, a lift share to the trailhead, and a weather go/no-go.',
    linkAnchor: 'group hike planning',
  },
  {
    slug: 'climbing',
    name: 'Climbing',
    category: 'outdoor',
    emoji: '🧗',
    tagline: 'You cannot belay yourself.',
    intro:
      'Climbing has a hard minimum of two, and a partner who cancels is the end of the session — not an inconvenience.',
    why: [
      'A recurring outdoor session without creating a formal event each time.',
      'Partner-finding is the entire problem, and presence is the entire answer.',
      'Follow a crag or a wall and see when regulars are on.',
      'Gear and lifts coordinate in the open.',
    ],
    seoTitle: 'Climbing partners — find who is at the wall',
    seoDescription:
      'Find climbing partners at your wall or crag. See who is likely on, sort the lift, and climb. Less coordination. More together.',
  },
  {
    slug: 'trail-running',
    name: 'Trail running group',
    category: 'outdoor',
    emoji: '🏃',
    tagline: 'A regular loop, a public trailhead, and room for a maybe.',
    intro:
      'A trail running group is a loose group of friends who run the same trail loop on a regular day, with no club and no fixed list of who must come.',
    why: [
      'Recurring outdoor communities gather without a host-and-guest hierarchy.',
      'Turning up is easier when the likely group is visible the night before.',
      'Follow a loop or a park and get pinged only on your days.',
      'Pace and distance sit in the note, so nobody is surprised.',
    ],
    seoTitle: 'Organise a trail running group: loop, pace and lifts',
    seoDescription:
      'Organise a trail running group in Telegram: a weekly loop and public trailhead, who is still a maybe, a no-drop regroup, and lifts without home addresses.',
    linkAnchor: 'trail running group planning',
  },
  {
    slug: 'yoga',
    name: 'Yoga group',
    category: 'outdoor',
    emoji: '🧘',
    tagline: 'Same day, same mats, and a clear yes or maybe.',
    intro:
      'A self-organised yoga group is a loose group that practises yoga together on a repeating slot, with no studio membership and no fixed roster.',
    why: [
      'The usual park, hall or shared room stays as a spot, so regulars follow it once instead of restarting the chat.',
      'Five levels — no, unlikely, maybe, likely, yes — so a maybe is not counted as a yes.',
      'In a Telegram group tied to that place, the live card shows who is coming.',
      'Mats, the session itself and any hall booking stay with the group. A firm guest list is only if it becomes a booked class.',
    ],
    seoTitle: 'Organise a regular self-organised yoga group',
    seoDescription:
      'How to organise a yoga group: a self-organised yoga group, a community yoga group and a regular yoga group, with a standing park or hall and who is coming.',
    linkAnchor: 'self-organised yoga group',
  },
  {
    slug: 'dance',
    name: 'Community dance group',
    category: 'outdoor',
    emoji: '💃',
    tagline: 'Same night, same floor, and a clear yes or maybe.',
    intro:
      'A community dance group is a loose group of neighbours or friends who dance together on a repeating night, with no studio membership and no fixed roster.',
    why: [
      'The usual hall, studio or park stays as a spot, so regulars follow it once instead of restarting the chat.',
      'Five levels — no, unlikely, maybe, likely, yes — so a maybe is not counted as a dance partner who will turn up.',
      'In a Telegram group tied to that place, the live card shows who is coming.',
      'Music, teaching and any hall booking stay with the group. A firm guest list is only if it becomes a booked class.',
    ],
    seoTitle: 'Community dance classes: run a regular dance group',
    seoDescription:
      'How to organise a dance group: community dance classes and a regular social dance group, with a standing hall or studio, a minimum, and who is coming.',
    linkAnchor: 'community dance group',
  },

  {
    slug: 'running',
    name: 'Social running club',
    category: 'outdoor',
    emoji: '🏃‍♀️',
    tagline: 'Same gate, same loop, and a pace group for everyone.',
    intro:
      'A social running club is a loose group of friends, colleagues or neighbours who meet to run a 5K or 10K loop through a park or along city streets on a set weekday, with no membership and no race entry.',
    why: [
      'The usual meeting point stays as a spot, so regular runners follow it once instead of restarting the chat.',
      'Five levels — no, unlikely, maybe, likely, yes — so a maybe is not counted as someone who will be at the start.',
      'In a Telegram group tied to that meeting point, the live card shows who is coming and the note can say which pace group.',
      'Routes, pace groups and who leads them stay with the runners.',
    ],
    seoTitle: 'How to start a running club: a weekly social running group',
    seoDescription:
      'How to start a running club: a recurring running group and social running club with a fixed meeting point, pace groups, a minimum turnout, and who is coming.',
    linkAnchor: 'social running club',
  },

  // ---- Cycling -----------------------------------------------------------
  {
    slug: 'cycling',
    name: 'Road cycling',
    category: 'cycling',
    emoji: '🚴',
    tagline: 'The regular ride, without the weekly poll.',
    intro:
      'A club run has a committee. A group of mates who ride on Sundays has a group chat that everyone has muted.',
    why: [
      'Regular road groups converge without repeated noisy polls.',
      'Roll-out time and place are stated once and stay put.',
      'Pace goes in the note so the right people show up.',
      'Recurring by default — which is exactly how riding actually works.',
    ],
    seoTitle: 'Road cycling groups — keep the regular ride rolling',
    seoDescription:
      'Keep a regular road ride going without a weekly poll. Set the roll-out, see who is in, and ride. Less coordination. More together.',
  },
  {
    slug: 'gravel-cycling',
    name: 'Group gravel ride',
    category: 'cycling',
    emoji: '🚲',
    tagline: 'A regular day, a public start, and room for the weather.',
    intro:
      'A group gravel ride is a ride a loose group of friends takes together — gravel riding, which means cycling on unpaved roads and tracks — usually on the same weekday, with no club and no fixed list of who must come.',
    why: [
      'The start stays as a spot, so regulars follow it once instead of restarting the chat.',
      'Five levels — no, unlikely, maybe, likely, yes — so a maybe on the forecast is not counted as a yes.',
      'In a Telegram group tied to that start, the live card shows who is going. The route link stays in the chat; the card does not show it.',
      'A lift to the start is a note on the plan, and bike-rack space goes in that same note. The group card shows how many lifts are offered and how many people need one.',
    ],
    seoTitle: 'Organise a group gravel ride: start point, route and lifts',
    seoDescription:
      'Organise a group gravel ride in Telegram: a public start, who is still a maybe, a route link the group already uses, and a lift with bike-rack space.',
    linkAnchor: 'group gravel ride planning',
  },
  {
    slug: 'mountain-biking',
    name: 'Mountain biking',
    category: 'cycling',
    emoji: '⛰️',
    tagline: 'Laps are better with three.',
    intro:
      'Riding trails alone is fine until it is not. A group of three is more fun, safer, and takes almost no organising — if anyone knows you are going.',
    why: [
      'After-work laps need a signal, not a plan.',
      'Follow a trail centre and see when it is busy with your people.',
      'Bikes need rack space — lift offers sit on the session.',
      'Recurring, informal, no host: the natural shape of trail riding.',
    ],
    seoTitle: 'Mountain biking — find people for the laps',
    seoDescription:
      'Find people to ride trails with. Follow a trail centre, see who is on, sort rack space. Less coordination. More together.',
  },
];

// ---- Derived helpers -------------------------------------------------------

export const getCategory = (slug: string): Category | undefined =>
  categories.find((c) => c.slug === slug);

export const activitiesIn = (categorySlug: string): Activity[] =>
  activities.filter((a) => a.category === categorySlug);
