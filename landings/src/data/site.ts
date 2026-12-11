import { SITE } from '../config';

export interface NavLink {
  label: string;
  href: string;
  external?: boolean;
}

/**
 * Primary navigation, in story order: what it is → what you do → where →
 * how you use it → what you keep.
 *
 * "Chat bots" earns a slot because it is the only surface that exists today,
 * and because the CTA sends people to it — a nav that omitted it would hide the
 * live product behind the promised one.
 */
export const primaryNav: NavLink[] = [
  { label: 'How it works', href: '/how-it-works/' },
  { label: 'Activities', href: '/activities/' },
  { label: 'Spots', href: '/spots/' },
  { label: 'Chat bots', href: '/chat-bots/' },
  { label: 'Moments', href: '/moments/' },
];

export interface FooterGroup {
  title: string;
  links: NavLink[];
}

export const footerGroups: FooterGroup[] = [
  {
    title: 'Product',
    links: [
      { label: 'How it works', href: '/how-it-works/' },
      { label: 'Activities', href: '/activities/' },
      { label: 'Pickup game message', href: '/tools/pickup-game-message/' },
      { label: 'Game night checklist', href: '/tools/game-night-checklist/' },
      { label: 'Spots', href: '/spots/' },
      { label: 'Chat bots', href: '/chat-bots/' },
      { label: 'Telegram meetup bot', href: '/guides/telegram-meetup-bot/' },
      { label: 'Telegram bots for groups', href: '/guides/telegram-group-bots/' },
      { label: 'Telegram poll vs attendance', href: '/guides/telegram-poll-vs-attendance/' },
      { label: 'ToGethered Moments', href: '/moments/' },
    ],
  },
  {
    title: 'When it grows',
    links: [
      { label: 'GameBoard.live', href: 'https://gameboard.live', external: true },
      { label: 'RSVP.express', href: 'https://rsvp.express', external: true },
      { label: 'Eventius', href: 'https://eventius.app', external: true },
    ],
  },
  {
    title: 'About',
    links: [
      { label: 'About ToGethered', href: '/about/' },
      { label: 'Tech stack', href: '/about/tech-stack/' },
      { label: 'Questions', href: '/faq/' },
      { label: 'Privacy', href: '/privacy/' },
      { label: 'Terms', href: '/terms/' },
      { label: 'Sneat Co.', href: SITE.companyUrl, external: true },
    ],
  },
];
