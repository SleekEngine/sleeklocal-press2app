import React, { useId } from 'react';

import studioKeyboard from '../assets/studio/studio-keyboard.jpg';
import studioHeadphones from '../assets/studio/studio-headphones.jpg';
import studioPourover from '../assets/studio/studio-pourover.jpg';
import studioSling from '../assets/studio/studio-sling.jpg';
import studioHeroDesk from '../assets/studio/studio-hero-desk.jpg';
import studioFashion from '../assets/studio/studio-fashion.jpg';
import studioGrocery from '../assets/studio/studio-grocery.jpg';
import studioEditorial from '../assets/studio/studio-editorial.jpg';
import studioCommerceHero from '../assets/studio/studio-commerce-hero.jpg';
import studioSneakers from '../assets/studio/studio-sneakers.jpg';
import studioSmartwatch from '../assets/studio/studio-smartwatch.jpg';
import studioRealEstate from '../assets/studio/studio-realestate.jpg';
import studioNews from '../assets/studio/studio-news.jpg';
import studioClinic from '../assets/studio/studio-clinic.jpg';
import studioRestaurant from '../assets/studio/studio-restaurant.jpg';
import studioCourses from '../assets/studio/studio-courses.jpg';
import studioPodcast from '../assets/studio/studio-podcast.jpg';
import studioSalon from '../assets/studio/studio-salon.jpg';
import studioFitness from '../assets/studio/studio-fitness.jpg';
import studioEvents from '../assets/studio/studio-events.jpg';
import studioTravel from '../assets/studio/studio-travel.jpg';
import studioCommunity from '../assets/studio/studio-community.jpg';
import studioNonprofit from '../assets/studio/studio-nonprofit.jpg';
import studioAuto from '../assets/studio/studio-auto.jpg';
import studioAgency from '../assets/studio/studio-agency.jpg';

export const STUDIO_PHOTOS = {
  commerceHero: studioCommerceHero,
  sneakers: studioSneakers,
  smartwatch: studioSmartwatch,
  realestate: studioRealEstate,
  news: studioNews,
  clinic: studioClinic,
  restaurant: studioRestaurant,
  courses: studioCourses,
  podcast: studioPodcast,
  salon: studioSalon,
  fitness: studioFitness,
  events: studioEvents,
  travel: studioTravel,
  community: studioCommunity,
  nonprofit: studioNonprofit,
  auto: studioAuto,
  agency: studioAgency,
  keyboard: studioKeyboard,
  headphones: studioHeadphones,
  pourover: studioPourover,
  sling: studioSling,
  heroDesk: studioHeroDesk,
  fashion: studioFashion,
  grocery: studioGrocery,
  editorial: studioEditorial
} as const;

export const CURATED_PHOTO_GALLERY: Array<{ key: keyof typeof STUDIO_PHOTOS; label: string; niche: string }> = [
  { key: 'commerceHero', label: 'Mega Store Hero', niche: 'Commerce' },
  { key: 'sneakers', label: 'Runner Sneakers', niche: 'Commerce' },
  { key: 'smartwatch', label: 'Titanium Watch', niche: 'Commerce' },
  { key: 'headphones', label: 'Studio Audio', niche: 'Commerce' },
  { key: 'fashion', label: 'Fashion Lookbook', niche: 'Fashion' },
  { key: 'grocery', label: 'Fresh Market', niche: 'Grocery' },
  { key: 'restaurant', label: 'Artisan Kitchen', niche: 'Food' },
  { key: 'realestate', label: 'Modern Villa', niche: 'Real Estate' },
  { key: 'news', label: 'City Skyline', niche: 'News' },
  { key: 'clinic', label: 'Modern Studio & Clinic', niche: 'Business' },
  { key: 'courses', label: 'Creative Academy', niche: 'Courses' },
  { key: 'podcast', label: 'Podcast Studio', niche: 'Podcast' },
  { key: 'salon', label: 'Botanical Salon & Spa', niche: 'Salon' },
  { key: 'fitness', label: 'Movement & Gym Studio', niche: 'Fitness' },
  { key: 'events', label: 'Summit Keynote Stage', niche: 'Events' },
  { key: 'travel', label: 'Coastal Boutique Hotel', niche: 'Travel' },
  { key: 'community', label: 'Members Club Lounge', niche: 'Community' },
  { key: 'nonprofit', label: 'Community Harvest Garden', niche: 'Nonprofit' },
  { key: 'auto', label: 'Electric Showroom Coupe', niche: 'Auto' },
  { key: 'agency', label: 'Swiss Design Studio', niche: 'Agency' },
  { key: 'pourover', label: 'Specialty Coffee', niche: 'Food' },
  { key: 'keyboard', label: 'Mechanical Desk', niche: 'Commerce' },
  { key: 'sling', label: 'Everyday Carry', niche: 'Commerce' },
  { key: 'heroDesk', label: 'Studio Desk Setup', niche: 'Commerce' },
  { key: 'editorial', label: 'Warm Editorial', niche: 'News' }
];

const STUDIO_PHOTO_ALIASES: Record<string, keyof typeof STUDIO_PHOTOS> = {
  'hero-desk': 'heroDesk',
  herodesk: 'heroDesk',
  'commerce-hero': 'commerceHero',
  commercehero: 'commerceHero',
  'modern-shop': 'commerceHero',
  'boutique-fashion': 'fashion',
  'grocery-quick-add': 'grocery',
  'news-magazine': 'news',
  'business-services': 'clinic',
  'restaurant-cafe': 'restaurant',
  'courses-lms': 'courses',
  'directory-listings': 'realestate',
  'podcast-audio': 'podcast',
  'salon-spa-booking': 'salon',
  'fitness-gym-club': 'fitness',
  'events-tickets': 'events',
  'travel-hotel-guide': 'travel',
  'community-club': 'community',
  'nonprofit-charity': 'nonprofit',
  'auto-motors': 'auto',
  'agency-portfolio': 'agency',
  'electronics-megastore': 'headphones',
  'local-services-marketplace': 'clinic'
};

export function resolveLogoImageUrl(
  logoUrl?: string,
  projectMediaMap?: Record<string, string>
): string {
  const cleanUrl = (logoUrl || '').trim();
  if (cleanUrl.startsWith('local-asset:') && projectMediaMap && projectMediaMap[cleanUrl]) {
    return projectMediaMap[cleanUrl];
  }
  if (/^https?:\/\//i.test(cleanUrl) || cleanUrl.startsWith('data:image/')) {
    return cleanUrl;
  }
  return '';
}

export function resolveCanvasImageUrl(
  imageUrl?: string,
  photoKey?: string,
  projectMediaMap?: Record<string, string>,
  fallbackSrc?: string
): string {
  const cleanUrl = (imageUrl || '').trim();
  if (cleanUrl.startsWith('local-asset:') && projectMediaMap && projectMediaMap[cleanUrl]) {
    return projectMediaMap[cleanUrl];
  }
  if (/^https?:\/\//i.test(cleanUrl) || cleanUrl.startsWith('data:image/')) {
    return cleanUrl;
  }
  const cleanKey = (photoKey || '').trim();
  if (cleanKey) {
    if (cleanKey in STUDIO_PHOTOS) {
      return STUDIO_PHOTOS[cleanKey as keyof typeof STUDIO_PHOTOS];
    }
    const normKey = cleanKey.toLowerCase();
    const alias = STUDIO_PHOTO_ALIASES[normKey];
    if (alias) {
      return STUDIO_PHOTOS[alias];
    }
    const camelMatch = (Object.keys(STUDIO_PHOTOS) as Array<keyof typeof STUDIO_PHOTOS>).find(
      (k) => k.toLowerCase() === normKey.replace(/[-_\s]+/g, '')
    );
    if (camelMatch) {
      return STUDIO_PHOTOS[camelMatch];
    }
  }
  return fallbackSrc || STUDIO_PHOTOS.commerceHero;
}

export function resolveHeroPhoto(starterKit?: string): string {
  switch (starterKit) {
    case 'boutique-fashion':
      return studioFashion;
    case 'grocery-quick-add':
      return studioGrocery;
    case 'restaurant-cafe':
      return studioRestaurant;
    case 'podcast-audio':
      return studioPodcast;
    case 'news-magazine':
      return studioNews;
    case 'business-services':
      return studioClinic;
    case 'courses-lms':
      return studioCourses;
    case 'directory-listings':
      return studioRealEstate;
    case 'salon-spa-booking':
      return studioSalon;
    case 'fitness-gym-club':
      return studioFitness;
    case 'events-tickets':
      return studioEvents;
    case 'travel-hotel-guide':
      return studioTravel;
    case 'community-club':
      return studioCommunity;
    case 'nonprofit-charity':
      return studioNonprofit;
    case 'auto-motors':
      return studioAuto;
    case 'agency-portfolio':
      return studioAgency;
    case 'electronics-megastore':
      return studioHeadphones;
    case 'local-services-marketplace':
      return studioClinic;
    default:
      return studioCommerceHero;
  }
}

export function resolveEditorialPhoto(starterKit?: string): string {
  switch (starterKit) {
    case 'boutique-fashion':
      return studioFashion;
    case 'grocery-quick-add':
      return studioGrocery;
    case 'restaurant-cafe':
      return studioRestaurant;
    case 'directory-listings':
      return studioRealEstate;
    case 'news-magazine':
      return studioNews;
    case 'business-services':
      return studioClinic;
    case 'courses-lms':
      return studioCourses;
    case 'podcast-audio':
      return studioPodcast;
    case 'salon-spa-booking':
      return studioSalon;
    case 'fitness-gym-club':
      return studioFitness;
    case 'events-tickets':
      return studioEvents;
    case 'travel-hotel-guide':
      return studioTravel;
    case 'community-club':
      return studioCommunity;
    case 'nonprofit-charity':
      return studioNonprofit;
    case 'auto-motors':
      return studioAuto;
    case 'agency-portfolio':
      return studioAgency;
    case 'electronics-megastore':
      return studioHeadphones;
    case 'local-services-marketplace':
      return studioClinic;
    default:
      return studioEditorial;
  }
}

export function resolveProductPhoto(id: string, name: string, category: string): string | null {
  const key = `${id} ${name} ${category}`.toLowerCase();
  if (id === 'p5' || key.includes('sneaker') || key.includes('runner') || key.includes('footwear') || key.includes('shoe')) return studioSneakers;
  if (id === 'p6' || key.includes('watch') || key.includes('titanium')) return studioSmartwatch;
  if (id === 'p1' || key.includes('keyboard') || key.includes('desk')) return studioKeyboard;
  if (id === 'p2' || key.includes('headphone') || key.includes('audio')) return studioHeadphones;
  if (id === 'p3' || key.includes('ceramic') || key.includes('pour') || key.includes('coffee') || key.includes('espresso')) return studioPourover;
  if (id === 'p4' || key.includes('sling') || key.includes('carry') || key.includes('pack')) return studioSling;
  if (id === 'ls1' || key.includes('cleaning') || key.includes('home reset')) return studioRealEstate;
  if (id === 'ls2' || key.includes('electrician') || key.includes('electrical')) return studioHeroDesk;
  if (id === 'ls3' || id === 'ls4' || key.includes('hvac') || key.includes('plumbing') || key.includes('leak')) return studioClinic;
  if (id.startsWith('r') || key.includes('pizza') || key.includes('burrata') || key.includes('flatbread') || key.includes('wood-fired') || key.includes('bowl')) return studioRestaurant;
  if (
    id.startsWith('f') ||
    key.includes('trench') ||
    key.includes('merino') ||
    key.includes('tote') ||
    key.includes('trouser') ||
    key.includes('fashion') ||
    key.includes('outerwear') ||
    key.includes('knit')
  ) {
    return studioFashion;
  }
  if (
    id.startsWith('g') ||
    key.includes('avocado') ||
    key.includes('sourdough') ||
    key.includes('egg') ||
    key.includes('olive') ||
    key.includes('produce') ||
    key.includes('bakery') ||
    key.includes('dairy') ||
    key.includes('pantry')
  ) {
    return studioGrocery;
  }
  if (key.includes('villa') || key.includes('penthouse') || key.includes('loft') || key.includes('real estate')) return studioRealEstate;
  if (id.startsWith('n') || key.includes('editorial') || key.includes('news')) return studioNews;
  if (id.startsWith('b') || key.includes('sprint') || key.includes('audit') || key.includes('clinic')) return studioClinic;
  if (id.startsWith('au') || key.includes('apex gt') || key.includes('vanguard') || key.includes('sedan') || key.includes('suv') || key.includes('rental') || key.includes('electric')) return studioAuto;
  if (id.startsWith('sa') || key.includes('facial') || key.includes('rosehip') || key.includes('silk bond') || key.includes('spa')) return studioSalon;
  return null;
}

interface ProductArtworkProps {
  id: string;
  name: string;
  category: string;
  accent?: string;
}

export const ProductArtwork: React.FC<ProductArtworkProps> = ({ id, name, category, accent = '#0284C7' }) => {
  const gradId = useId();
  const photo = resolveProductPhoto(id, name, category);
  if (photo) {
    return (
      <img
        src={photo}
        alt={name}
        loading="lazy"
        decoding="async"
        style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
      />
    );
  }

  return (
    <svg viewBox="0 0 180 112" width="100%" height="100%" preserveAspectRatio="xMidYMid slice">
      <defs>
        <linearGradient id={gradId} x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#1b2029" />
          <stop offset="100%" stopColor="#101319" />
        </linearGradient>
      </defs>
      <rect width="180" height="112" fill={`url(#${gradId})`} />
      <circle cx="90" cy="56" r="30" fill={accent} opacity="0.18" />
      <rect x="64" y="34" width="52" height="44" rx="12" fill="#232936" stroke="rgba(255,255,255,0.16)" />
      <circle cx="90" cy="56" r="11" fill={accent} opacity="0.9" />
    </svg>
  );
};
