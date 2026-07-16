/**
 * Sibling products ToGethered hands off to.
 *
 * ToGethered owns exactly one question: *who wants to gather here, and when?*
 * Everything heavier is an escalation path, never the default experience.
 * Positioning here must stay consistent with the backstage feature spec
 * (spec/features/eventius/mini-products/togethered) and with sneat.co.
 */
export interface EcosystemProduct {
  id: string;
  name: string;
  href: string;
  emoji: string;
  /** Three-word role, used in the handoff ladder. */
  role: string;
  /** What it takes over, in the user's language. */
  blurb: string;
  /** What ToGethered carries across when you escalate. */
  carries: string[];
}

export const ecosystem: Record<string, EcosystemProduct> = {
  gameboard: {
    id: 'gameboard',
    name: 'GameBoard.live',
    href: 'https://gameboard.live',
    emoji: '🎮',
    role: 'runs the game',
    blurb:
      'When the gathering turns into an actual match, start a live scoreboard anyone can follow — on a phone, a tablet or the big screen.',
    carries: ['the players', 'the location', 'the date and time'],
  },
  rsvp: {
    id: 'rsvp',
    name: 'RSVP.express',
    href: 'https://rsvp.express',
    emoji: '✅',
    role: 'confirms the plan',
    // Category-neutral on purpose: this blurb is shown under every category, so
    // a concrete example ("a bigger games night") reads wrong under football.
    blurb:
      'When an informal gathering becomes structured — a tournament, a fixture, anything people must commit to — swap ambient "probably" for firm, countable RSVPs.',
    carries: ['who was already interested', 'the spot', 'the date and time'],
  },
  eventius: {
    id: 'eventius',
    name: 'Eventius',
    href: 'https://eventius.app',
    emoji: '🎉',
    role: 'runs the whole event',
    blurb:
      'When the occasion outgrows a gathering entirely, it graduates to full planning: invitations, schedules, who brings what, tasks and budget.',
    carries: ['the people', 'the place', 'the plan so far'],
  },
};
