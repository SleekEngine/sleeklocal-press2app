import type { AppSummary, PreviewData } from '../types';

export const EMPTY_PREVIEW: PreviewData = {
  site_name: 'Nordic Goods',
  site_url: 'offline://sample',
  live: false,
  source_label: 'Sample Data',
  currency_symbol: '$',
  categories: [
    { id: 'desk', name: 'Desk', count: 18, icon: 'monitor' },
    { id: 'audio', name: 'Audio', count: 12, icon: 'headphones' },
    { id: 'home', name: 'Home', count: 21, icon: 'home' }
  ],
  products: [
    {
      id: 'p1',
      name: 'Aero Mechanical Keyboard',
      price: '$129.00',
      regular_price: '$159.00',
      category: 'Desk',
      badge: '20% Off',
      rating: 4.9,
      in_stock: true,
      short_desc: 'CNC aluminum compact keyboard with hot-swap tactile switches.'
    },
    {
      id: 'p2',
      name: 'Studio Monitor Headphones',
      price: '$189.00',
      category: 'Audio',
      badge: 'Bestseller',
      rating: 4.8,
      in_stock: true,
      short_desc: 'Neutral acoustic tuning with 42-hour battery.'
    }
  ],
  posts: [
    {
      id: 'mp1',
      title: 'Designing a Distraction-Free Desk Setup',
      excerpt: 'Three tactile upgrades that turn any corner into a calm workspace.',
      category: 'Journal',
      date: '2026-12-15',
      author: 'Nordic Editorial',
      read_time: '3 min read'
    }
  ]
};

export function toAppSlug(raw: string): string {
  const cleaned = raw
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
  return cleaned || 'my-app';
}

export function pickUniqueAppName(baseName: string, existingApps: AppSummary[]): string {
  const cleanBase = baseName.trim() || 'My Mobile App';
  const takenSlugs = new Set(existingApps.map((a) => a.slug.toLowerCase()));
  const takenNames = new Set(existingApps.map((a) => a.name.trim().toLowerCase()));
  if (!takenSlugs.has(toAppSlug(cleanBase)) && !takenNames.has(cleanBase.toLowerCase())) {
    return cleanBase;
  }
  for (let i = 2; i < 1000; i++) {
    const candidate = `${cleanBase} ${i}`;
    if (!takenSlugs.has(toAppSlug(candidate)) && !takenNames.has(candidate.toLowerCase())) {
      return candidate;
    }
  }
  return `${cleanBase} ${Date.now() % 10000}`;
}
