/**
 * Photographs for the interior page heroes.
 *
 * Separate from `categories` in activities.ts on purpose: those belong to an
 * activity and rotate with the selector, whereas these belong to a page and are
 * the LCP image on it. Same rule as everywhere else — people above the fold,
 * never the software.
 *
 * Sourcing and licences: PHOTO_CREDITS.md.
 */
import spots from '../assets/photos/page-spots.jpg';
import howItWorks from '../assets/photos/page-how-it-works.jpg';
import moments from '../assets/photos/page-moments.jpg';
import telegram from '../assets/photos/page-telegram.jpg';
import ideaBand from '../assets/photos/page-idea-band.jpg';

export interface PagePhoto {
  src: ImageMetadata;
  alt: string;
}

export const pagePhotos = {
  spots: {
    src: spots,
    alt: 'People playing basketball on beachside courts at golden hour — a place a neighbourhood returns to',
  },
  howItWorks: {
    src: howItWorks,
    alt: 'Friends meeting up together before heading off',
  },
  moments: {
    src: moments,
    alt: 'Friends laughing together in the evening light',
  },
  telegram: {
    src: telegram,
    alt: 'Friends together outdoors, sorting out a plan',
  },
  /*
   * Chosen for composition as much as subject: silhouetted players mid-frame,
   * a calm sky top-left for the headline, and empty sand across the bottom
   * third where the cards land — with no building or wall to collide with the
   * first card. It is also a pickup game at a spot, which is the product.
   */
  ideaBand: {
    src: ideaBand,
    alt: 'Silhouettes of people playing beach volleyball together at sunset',
  },
} satisfies Record<string, PagePhoto>;
