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
import studioFashionTrench from '../assets/studio/studio-fashion-trench.jpg';
import studioFashionKnit from '../assets/studio/studio-fashion-knit.jpg';
import studioFashionTote from '../assets/studio/studio-fashion-tote.jpg';
import studioGroceryProduce from '../assets/studio/studio-grocery-produce.jpg';
import studioGroceryBakery from '../assets/studio/studio-grocery-bakery.jpg';
import studioGroceryPantry from '../assets/studio/studio-grocery-pantry.jpg';
import studioRestaurantBowl from '../assets/studio/studio-restaurant-bowl.jpg';
import studioRestaurantEspresso from '../assets/studio/studio-restaurant-espresso.jpg';
import studioAutoSuv from '../assets/studio/studio-auto-suv.jpg';
import studioAutoInterior from '../assets/studio/studio-auto-interior.jpg';
import studioServiceCleaning from '../assets/studio/studio-service-cleaning.jpg';
import studioServiceTechnician from '../assets/studio/studio-service-technician.jpg';

export const STUDIO_PHOTOS = {
  commerceHero: studioCommerceHero,
  sneakers: studioSneakers,
  smartwatch: studioSmartwatch,
  realestate: studioRealEstate,
  news: studioNews,
  clinic: studioClinic,
  restaurant: studioRestaurant,
  restaurantBowl: studioRestaurantBowl,
  restaurantEspresso: studioRestaurantEspresso,
  courses: studioCourses,
  podcast: studioPodcast,
  salon: studioSalon,
  fitness: studioFitness,
  events: studioEvents,
  travel: studioTravel,
  community: studioCommunity,
  nonprofit: studioNonprofit,
  auto: studioAuto,
  autoSuv: studioAutoSuv,
  autoInterior: studioAutoInterior,
  agency: studioAgency,
  keyboard: studioKeyboard,
  headphones: studioHeadphones,
  pourover: studioPourover,
  sling: studioSling,
  heroDesk: studioHeroDesk,
  fashion: studioFashion,
  fashionTrench: studioFashionTrench,
  fashionKnit: studioFashionKnit,
  fashionTote: studioFashionTote,
  grocery: studioGrocery,
  groceryProduce: studioGroceryProduce,
  groceryBakery: studioGroceryBakery,
  groceryPantry: studioGroceryPantry,
  serviceCleaning: studioServiceCleaning,
  serviceTechnician: studioServiceTechnician,
  editorial: studioEditorial
} as const;

export const CURATED_PHOTO_GALLERY: Array<{ key: keyof typeof STUDIO_PHOTOS; label: string; niche: string }> = [
  { key: 'commerceHero', label: 'Mega Store Hero', niche: 'Commerce' },
  { key: 'sneakers', label: 'Runner Sneakers', niche: 'Commerce' },
  { key: 'smartwatch', label: 'Titanium Watch', niche: 'Commerce' },
  { key: 'headphones', label: 'Studio Audio', niche: 'Commerce' },
  { key: 'fashion', label: 'Fashion Lookbook', niche: 'Fashion' },
  { key: 'fashionTrench', label: 'Linen Trench Coat', niche: 'Fashion' },
  { key: 'fashionKnit', label: 'Merino Knitwear', niche: 'Fashion' },
  { key: 'fashionTote', label: 'Structured Tote Bag', niche: 'Fashion' },
  { key: 'grocery', label: 'Fresh Market', niche: 'Grocery' },
  { key: 'groceryProduce', label: 'Organic Produce', niche: 'Grocery' },
  { key: 'groceryBakery', label: 'Artisan Sourdough', niche: 'Grocery' },
  { key: 'groceryPantry', label: 'Olive Oil & Pantry', niche: 'Grocery' },
  { key: 'restaurant', label: 'Artisan Kitchen', niche: 'Food' },
  { key: 'restaurantBowl', label: 'Heirloom Harvest Bowl', niche: 'Food' },
  { key: 'restaurantEspresso', label: 'Espresso & Croissant', niche: 'Food' },
  { key: 'realestate', label: 'Modern Villa', niche: 'Real Estate' },
  { key: 'news', label: 'City Skyline', niche: 'News' },
  { key: 'clinic', label: 'Modern Studio & Clinic', niche: 'Business' },
  { key: 'serviceCleaning', label: 'Fresh Cleaned Home', niche: 'Services' },
  { key: 'serviceTechnician', label: 'Smart Home Tech', niche: 'Services' },
  { key: 'courses', label: 'Creative Academy', niche: 'Courses' },
  { key: 'podcast', label: 'Podcast Studio', niche: 'Podcast' },
  { key: 'salon', label: 'Botanical Salon & Spa', niche: 'Salon' },
  { key: 'fitness', label: 'Movement & Gym Studio', niche: 'Fitness' },
  { key: 'events', label: 'Summit Keynote Stage', niche: 'Events' },
  { key: 'travel', label: 'Coastal Boutique Hotel', niche: 'Travel' },
  { key: 'community', label: 'Members Club Lounge', niche: 'Community' },
  { key: 'nonprofit', label: 'Community Harvest Garden', niche: 'Nonprofit' },
  { key: 'auto', label: 'Electric Showroom Coupe', niche: 'Auto' },
  { key: 'autoSuv', label: 'Electric Luxury SUV', niche: 'Auto' },
  { key: 'autoInterior', label: 'Performance Cockpit', niche: 'Auto' },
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
  'fashion-trench': 'fashionTrench',
  fashiontrench: 'fashionTrench',
  'fashion-knit': 'fashionKnit',
  fashionknit: 'fashionKnit',
  'fashion-tote': 'fashionTote',
  fashiontote: 'fashionTote',
  'grocery-quick-add': 'grocery',
  'grocery-produce': 'groceryProduce',
  groceryproduce: 'groceryProduce',
  'grocery-bakery': 'groceryBakery',
  grocerybakery: 'groceryBakery',
  'grocery-pantry': 'groceryPantry',
  grocerypantry: 'groceryPantry',
  'restaurant-bowl': 'restaurantBowl',
  restaurantbowl: 'restaurantBowl',
  'restaurant-espresso': 'restaurantEspresso',
  restaurantespresso: 'restaurantEspresso',
  'auto-suv': 'autoSuv',
  autosuv: 'autoSuv',
  'auto-interior': 'autoInterior',
  autointerior: 'autoInterior',
  'service-cleaning': 'serviceCleaning',
  servicecleaning: 'serviceCleaning',
  'service-technician': 'serviceTechnician',
  servicetechnician: 'serviceTechnician',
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
  'local-services-marketplace': 'serviceCleaning'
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
      return studioServiceCleaning;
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
      return studioServiceCleaning;
    default:
      return studioEditorial;
  }
}

export function resolveCategoryPhoto(catName: string, starterKit?: string, idx = 0): string {
  const lower = (catName || '').toLowerCase();
  if (lower.includes('footwear') || lower.includes('shoe') || lower.includes('sneaker') || lower.includes('runner')) return studioSneakers;
  if (lower.includes('watch') || lower.includes('wearable')) return studioSmartwatch;
  if (lower.includes('audio') || lower.includes('headphone')) return studioHeadphones;
  if (lower.includes('desk') || lower.includes('keyboard') || lower.includes('workstation')) return studioKeyboard;
  if (lower.includes('carry') || lower.includes('sling')) return studioSling;
  if (lower.includes('outerwear') || lower.includes('coat') || lower.includes('trench')) return studioFashionTrench;
  if (lower.includes('knit') || lower.includes('sweater')) return studioFashionKnit;
  if (lower.includes('bag') || lower.includes('tote')) return starterKit === 'boutique-fashion' ? studioFashionTote : studioSling;
  if (lower.includes('new in') || lower.includes('fashion') || lower.includes('apparel')) return studioFashion;
  if (lower.includes('produce') || lower.includes('avocado') || lower.includes('green')) return studioGroceryProduce;
  if (lower.includes('bakery') || lower.includes('bread') || lower.includes('sourdough') || lower.includes('dessert')) return studioGroceryBakery;
  if (lower.includes('dairy') || lower.includes('pantry') || lower.includes('egg') || lower.includes('oil')) return studioGroceryPantry;
  if (lower.includes('wood-fired') || lower.includes('pizza')) return studioRestaurant;
  if (lower.includes('bowl') || lower.includes('salad')) return studioRestaurantBowl;
  if (lower.includes('espresso') || lower.includes('coffee') || lower.includes('drink') || lower.includes('cafe')) return studioRestaurantEspresso;
  if (lower.includes('cleaning') || lower.includes('home care')) return studioServiceCleaning;
  if (lower.includes('electric') && starterKit === 'auto-motors') return studioAuto;
  if (lower.includes('suv')) return studioAutoSuv;
  if (lower.includes('sedan') || lower.includes('luxury') || lower.includes('interior')) return studioAutoInterior;
  if (lower.includes('electrical') || lower.includes('hvac') || lower.includes('plumb') || lower.includes('repair') || lower.includes('tech')) return starterKit === 'local-services-marketplace' ? studioServiceTechnician : studioHeroDesk;
  if (lower.includes('facial') || lower.includes('hair') || lower.includes('nail') || lower.includes('spa') || lower.includes('salon') || lower.includes('massage')) return studioSalon;
  if (lower.includes('hiit') || lower.includes('strength') || lower.includes('yoga') || lower.includes('mobility') || lower.includes('fitness')) return studioFitness;
  if (lower.includes('recovery')) return studioSalon;
  if (lower.includes('podcast') || lower.includes('season') || lower.includes('interview')) return studioPodcast;
  if (lower.includes('accessor')) return studioSling;
  if (lower.includes('food') || lower.includes('dining')) return studioRestaurant;
  const pool = [
    studioSneakers,
    studioSmartwatch,
    studioHeadphones,
    studioKeyboard,
    studioSling,
    studioPourover
  ];
  return pool[idx % pool.length];
}

export function resolveProductPhoto(id: string, name: string, category: string): string | null {
  const exactId = (id || '').trim().toLowerCase();
  // 1. Exact ID matching FIRST so items like p3 (Pour-Over, Category "Desk") never match "desk" -> keyboard!
  switch (exactId) {
    case 'p1':
      return studioKeyboard;
    case 'p2':
      return studioHeadphones;
    case 'p3':
      return studioPourover;
    case 'p4':
      return studioSling;
    case 'p5':
      return studioSneakers;
    case 'p6':
      return studioSmartwatch;
    case 'p7':
      return studioHeroDesk;
    case 'p8':
      return studioCommerceHero;
    case 'f1':
      return studioFashionTrench;
    case 'f2':
      return studioFashionKnit;
    case 'f3':
      return studioFashionTote;
    case 'f4':
      return studioFashion;
    case 'f5':
      return studioSling;
    case 'f6':
      return studioEditorial;
    case 'g1':
      return studioGroceryProduce;
    case 'g2':
      return studioGroceryBakery;
    case 'g3':
      return studioGrocery;
    case 'g4':
      return studioGroceryPantry;
    case 'g5':
      return studioPourover;
    case 'g6':
      return studioGrocery;
    case 'r1':
      return studioRestaurant;
    case 'r2':
      return studioRestaurantEspresso;
    case 'r3':
      return studioRestaurantBowl;
    case 'r4':
      return studioPourover;
    case 'r5':
      return studioGroceryBakery;
    case 'r6':
      return studioRestaurant;
    case 'au1':
      return studioAuto;
    case 'au2':
      return studioAutoSuv;
    case 'au3':
      return studioAutoInterior;
    case 'au4':
      return studioAuto;
    case 'ls1':
      return studioServiceCleaning;
    case 'ls2':
      return studioServiceTechnician;
    case 'ls3':
      return studioServiceTechnician;
    case 'ls4':
      return studioClinic;
  }

  // 2. Semantic name + category matching (check specific subjects like pour-over/coffee before broad category "desk")
  const key = `${exactId} ${name} ${category}`.toLowerCase();
  if (key.includes('ceramic') || key.includes('pour') || key.includes('dripper') || key.includes('espresso') || key.includes('coffee')) {
    return key.includes('iced') || key.includes('tonic') || key.includes('croissant') ? studioRestaurantEspresso : studioPourover;
  }
  if (key.includes('sneaker') || key.includes('runner') || key.includes('footwear') || key.includes('shoe')) return studioSneakers;
  if (key.includes('watch') || key.includes('titanium')) return studioSmartwatch;
  if (key.includes('headphone') || key.includes('anc') || key.includes('audio') || key.includes('speaker')) return studioHeadphones;
  if (key.includes('keyboard') || key.includes('keycap')) return studioKeyboard;
  if (key.includes('dock') || key.includes('hub') || key.includes('monitor') || key.includes('webcam') || key.includes('charger')) return studioHeroDesk;
  if (key.includes('trench') || key.includes('coat') || key.includes('outerwear')) return studioFashionTrench;
  if (key.includes('merino') || key.includes('crewneck') || key.includes('knit') || key.includes('sweater')) return studioFashionKnit;
  if (key.includes('tote')) return studioFashionTote;
  if (key.includes('sling') || key.includes('carry') || key.includes('pack')) return studioSling;
  if (key.includes('cleaning') || key.includes('home reset')) return studioServiceCleaning;
  if (key.includes('electrician') || key.includes('electrical') || key.includes('hvac') || key.includes('thermostat') || key.includes('tune-up')) return studioServiceTechnician;
  if (key.includes('plumbing') || key.includes('leak') || key.includes('drain')) return studioClinic;
  if (key.includes('burrata') || key.includes('bowl') || key.includes('salad')) return studioRestaurantBowl;
  if (key.includes('sourdough') || key.includes('loaf') || key.includes('flatbread') || key.includes('bakery')) return studioGroceryBakery;
  if (key.includes('avocado') || key.includes('tomato') || key.includes('produce') || key.includes('greens')) return studioGroceryProduce;
  if (key.includes('olive') || key.includes('egg') || key.includes('pantry') || key.includes('dairy')) return studioGroceryPantry;
  if (key.includes('pizza') || key.includes('wood-fired')) return studioRestaurant;
  if (key.includes('suv') || key.includes('vanguard') || key.includes('touring')) return studioAutoSuv;
  if (key.includes('interior') || key.includes('cockpit') || key.includes('sedan') || key.includes('solis')) return studioAutoInterior;
  if (exactId.startsWith('au') || key.includes('apex gt') || key.includes('rental') || key.includes('electric')) return studioAuto;
  if (exactId.startsWith('f') || key.includes('trouser') || key.includes('scarf') || key.includes('fashion')) return studioFashion;
  if (exactId.startsWith('g')) return studioGrocery;
  if (exactId.startsWith('r')) return studioRestaurant;
  if (key.includes('desk')) return studioKeyboard;
  if (key.includes('villa') || key.includes('penthouse') || key.includes('loft') || key.includes('real estate')) return studioRealEstate;
  if (exactId.startsWith('n') || key.includes('editorial') || key.includes('news')) return studioNews;
  if (exactId.startsWith('b') || key.includes('sprint') || key.includes('audit') || key.includes('clinic')) return studioClinic;
  if (exactId.startsWith('sa') || key.includes('facial') || key.includes('rosehip') || key.includes('silk bond') || key.includes('spa')) return studioSalon;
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
