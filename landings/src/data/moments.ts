/**
 * ToGethered Moments — concept examples.
 *
 * IMPORTANT: Moments is not built yet. Everything here is an *illustration of
 * the concept*, not a real user contribution. There are deliberately no names,
 * no avatars and no testimonial voice — inventing those would be fabricating
 * social proof for a feature that does not exist. Each card describes the kind
 * of thing a person would share, and the UI labels the section as a preview.
 *
 * Categories mirror the homepage activity selector, so the Moments rotation and
 * the hero selector stay in lockstep.
 *
 * Each moment names its OWN photograph. It used to borrow one from its category
 * by array index, which quietly mislabelled cards whenever the two lists were
 * ordered differently — the Hockey card shipped a football photo that way. A
 * name cannot drift out of order.
 */
import football from '../assets/photos/moments/football.jpg';
import basketball from '../assets/photos/moments/basketball.jpg';
import hockey from '../assets/photos/moments/hockey.jpg';
import catan from '../assets/photos/moments/catan.jpg';
import chess from '../assets/photos/moments/chess.jpg';
import dnd from '../assets/photos/moments/dnd.jpg';
import kitesurfing from '../assets/photos/moments/kitesurfing.jpg';
import windsurfing from '../assets/photos/moments/windsurfing.jpg';
import paddleboarding from '../assets/photos/moments/paddleboarding.jpg';
import hiking from '../assets/photos/moments/hiking.jpg';
import climbing from '../assets/photos/moments/climbing.jpg';
import trailRunning from '../assets/photos/moments/trail-running.jpg';
import roadCycling from '../assets/photos/moments/road-cycling.jpg';
import gravelCycling from '../assets/photos/moments/gravel-cycling.jpg';
import mtb from '../assets/photos/moments/mtb.jpg';

export type MomentKind = 'photo' | 'video' | 'story' | 'scorecard' | 'route' | 'memory';

export interface Moment {
  category: string;
  /** The specific activity, e.g. "Catan". */
  activity: string;
  kind: MomentKind;
  /** What was shared, in the voice of someone describing it later. */
  caption: string;
  /** Small metadata line — season, count, distance. */
  meta: string;
  /** Rotation angle in degrees, for the scrapbook layout. */
  tilt: number;
  /** This moment's own photograph — it must show `activity`. */
  photo: { src: ImageMetadata; alt: string };
}

export const momentKindLabel: Record<MomentKind, string> = {
  photo: 'Photo',
  video: 'Clip',
  story: 'Story',
  scorecard: 'Scorecard',
  route: 'Route',
  memory: 'Memory',
};

export const moments: Moment[] = [
  // Field Games — football, basketball, hockey
  {
    category: 'field-games',
    activity: 'Football',
    kind: 'photo',
    caption: 'The whole side, muddy and grinning, after a game that nearly did not have enough players.',
    meta: '11 turned up · Tuesday',
    tilt: -2.5,
    photo: { src: football, alt: 'Players in an amateur football match on a local pitch' },
  },
  {
    category: 'field-games',
    activity: 'Basketball',
    kind: 'scorecard',
    caption: 'A final score worth keeping, from a court where the teams were picked twenty minutes earlier.',
    meta: 'Pickup · 21–19',
    tilt: 1.8,
    photo: { src: basketball, alt: 'A player driving to the hoop on an outdoor basketball court' },
  },
  {
    category: 'field-games',
    activity: 'Hockey',
    kind: 'video',
    caption: 'Fifteen seconds of a goal nobody filmed on purpose and everybody wanted afterwards.',
    meta: 'Late ice · Thursday',
    tilt: -1.2,
    photo: { src: hockey, alt: 'Ice hockey players converging on the net in a rink' },
  },

  // Board Games — Catan, Chess, D&D
  {
    category: 'board-games',
    activity: 'Catan',
    kind: 'photo',
    caption: 'The board at the exact moment the longest road changed hands.',
    meta: '4 players · games night',
    tilt: 2.2,
    photo: { src: catan, alt: 'Four friends around a table playing a tile-based board game' },
  },
  {
    category: 'board-games',
    activity: 'Chess',
    kind: 'memory',
    caption: 'The first win against someone who had beaten you every week for a month.',
    meta: 'Café spot · regular',
    tilt: -2.8,
    photo: { src: chess, alt: 'Two people mid-game over a wooden chessboard' },
  },
  {
    category: 'board-games',
    activity: 'D&D',
    kind: 'story',
    caption: 'The session write-up that turned a three-hour argument about a door into a legend.',
    meta: 'Campaign · session 14',
    tilt: 1.4,
    photo: { src: dnd, alt: 'People around a tabletop game with miniatures, terrain and dice' },
  },

  // Watersports — kitesurfing, windsurfing, paddleboarding
  {
    category: 'watersports',
    activity: 'Kitesurfing',
    kind: 'photo',
    caption: 'Four kites up on a window that lasted two hours and was very nearly missed.',
    meta: '18 knots · afternoon',
    tilt: -1.6,
    photo: { src: kitesurfing, alt: 'A kitesurfer riding with the kite lines overhead' },
  },
  {
    category: 'watersports',
    activity: 'Windsurfing',
    kind: 'video',
    caption: 'A first proper planing run, filmed from the beach by someone who offered a lift.',
    meta: 'Spot regulars · spring',
    tilt: 2.6,
    photo: { src: windsurfing, alt: 'Four windsurfers with colourful sails crossing a lake' },
  },
  {
    category: 'watersports',
    activity: 'Paddleboarding',
    kind: 'photo',
    caption: 'Flat water, low sun, three boards and nobody in a hurry.',
    meta: 'Dawn paddle · Sunday',
    tilt: -2.1,
    photo: { src: paddleboarding, alt: 'Two people paddleboarding together at sunset' },
  },

  // Outdoor — hiking, climbing, trail running
  {
    category: 'outdoor',
    activity: 'Hiking',
    kind: 'route',
    caption: 'The ridge line, saved and passed on to the next group who asked where it was.',
    meta: '14 km · 7 walkers',
    tilt: 1.9,
    photo: { src: hiking, alt: 'A group of friends hiking together through forest' },
  },
  {
    category: 'outdoor',
    activity: 'Climbing',
    kind: 'memory',
    caption: 'A project finally sent, with the person who belayed it every attempt.',
    meta: 'Crag · after work',
    tilt: -2.4,
    photo: { src: climbing, alt: 'A climber on a rock face while her partner belays her from above' },
  },
  {
    category: 'outdoor',
    activity: 'Trail running',
    kind: 'photo',
    caption: 'Six people at a gate at six in the morning, which is its own achievement.',
    meta: '10 km loop · midweek',
    tilt: 1.1,
    photo: { src: trailRunning, alt: 'A trail runner celebrating mid-stride on a muddy forest path' },
  },

  // Cycling — road, gravel, MTB
  {
    category: 'cycling',
    activity: 'Road',
    kind: 'photo',
    caption: 'The café stop that is, if everyone is honest, the actual reason for the ride.',
    meta: '80 km · 9 riders',
    tilt: -1.9,
    photo: { src: roadCycling, alt: 'A group of cyclists riding together on the road' },
  },
  {
    category: 'cycling',
    activity: 'Gravel',
    kind: 'route',
    caption: 'A loop that turned out far better than the map suggested, shared so others can steal it.',
    meta: '62 km · mixed surface',
    tilt: 2.4,
    photo: { src: gravelCycling, alt: 'A cyclist on a gravel bike riding a stone track through countryside' },
  },
  {
    category: 'cycling',
    activity: 'MTB',
    kind: 'video',
    caption: 'A clean run through the section everyone else walked.',
    meta: 'Trail centre · laps',
    tilt: -1.4,
    photo: { src: mtb, alt: 'Three mountain bikers airborne over a jump on a forest trail' },
  },
];

export const momentsIn = (categorySlug: string): Moment[] =>
  moments.filter((m) => m.category === categorySlug);
