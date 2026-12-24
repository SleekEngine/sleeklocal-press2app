import type { Block, Screen } from '../types';

export interface InnerPageTemplate {
  id: string;
  defaultScreenId: string;
  name: string;
  icon: string;
  description: string;
  buildBlocks: (appName: string) => Block[];
}

function mkBlock(partial: Omit<Block, 'id' | 'accent' | 'visible' | 'locked'> & { accent?: string }): Block {
  return {
    id: `blk-${Math.random().toString(36).slice(2, 8)}`,
    accent: '',
    visible: true,
    locked: false,
    ...partial
  };
}

export const INNER_PAGE_TEMPLATES: InnerPageTemplate[] = [
  {
    id: 'categories-archive',
    defaultScreenId: 'categories',
    name: 'Categories / Collections Archive',
    icon: 'grid',
    description: 'Search bar, visual 2-column category grid with subcategory drill-down, and featured promo banners',
    buildBlocks: () => [
      mkBlock({
        type: 'header',
        title: 'Categories',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: { subtitle: 'Browse collections & departments' }
      }),
      mkBlock({
        type: 'search_bar',
        title: 'Search products & categories...',
        data_binding: 'woo:search',
        style_preset: 'minimal',
        action: { type: 'open_product', target: 'product_detail' },
        props: { recent_searches: ['New Arrivals', 'Audio', 'Workspace'] }
      }),
      mkBlock({
        type: 'category_grid',
        title: 'Shop by Category',
        data_binding: 'woo:categories',
        style_preset: 'minimal',
        action: { type: 'open_screen', target: 'shop' },
        props: {
          columns: 2,
          card_style: 'photo_overlay',
          show_count: true,
          show_subcategories: true
        }
      }),
      mkBlock({
        type: 'promo_banner_grid',
        title: 'Featured Collections',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'open_screen', target: 'shop' },
        props: {
          layout: '2-up',
          banners: [
            { badge: 'NEW', title: 'Desk Essentials', subtitle: 'Up to 20% off', cta: 'Shop', photo: 'keyboard' },
            { badge: 'EDIT', title: 'Audio Picks', subtitle: 'Free shipping', cta: 'Explore', photo: 'headphones' }
          ]
        }
      })
    ]
  },
  {
    id: 'about-us-team',
    defaultScreenId: 'about',
    name: 'About Us & Team',
    icon: 'user',
    description: 'Hero intro, key metrics, team grid, and location & opening hours',
    buildBlocks: (appName) => [
      mkBlock({
        type: 'header',
        title: `About ${appName}`,
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: { subtitle: 'Our story, mission & specialists' }
      }),
      mkBlock({
        type: 'hero_slider',
        title: `Crafted Around People`,
        data_binding: 'custom',
        style_preset: 'elevated',
        action: { type: 'none', target: '' },
        props: {
          badge: 'OUR STORY',
          subtitle: 'Dedicated specialists delivering thoughtful, modern experiences every day.',
          cta_label: 'Meet the Team',
          photo: 'clinic'
        }
      }),
      mkBlock({
        type: 'stats_counter',
        title: 'Impact & Trust',
        data_binding: 'custom',
        style_preset: 'elevated',
        action: { type: 'none', target: '' },
        props: {
          items: [
            { value: '12K+', label: 'Clients', sub: 'Served since 2019' },
            { value: '4.9★', label: 'Rating', sub: 'Verified reviews' },
            { value: '18', label: 'Specialists', sub: 'On-site team' }
          ]
        }
      }),
      mkBlock({
        type: 'team_grid',
        title: 'Meet Our Leadership',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: {
          layout: 'grid',
          members: [
            { name: 'Dr. Elena Vance', role: 'Founder & Director', meta: '4.9★ · 14 yrs', initials: 'EV' },
            { name: 'Marcus Thorne', role: 'Head of Operations', meta: '4.9★ · 10 yrs', initials: 'MT' },
            { name: 'Nadia Chen', role: 'Lead Specialist', meta: '5.0★ · 9 yrs', initials: 'NC' },
            { name: 'Jordan Park', role: 'Client Care Lead', meta: '4.8★ · 7 yrs', initials: 'JP' }
          ]
        }
      }),
      mkBlock({
        type: 'location_hours',
        title: 'Visit Our Studio',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: {
          status_label: 'Open Now',
          is_open: true,
          address: '420 Market St, Suite 300, San Francisco, CA',
          phone: '+1 (415) 555-0192',
          map_query: '420 Market St San Francisco CA',
          hours: [
            { day: 'Mon – Fri', time: '8:30 AM – 7:00 PM' },
            { day: 'Saturday', time: '9:00 AM – 5:00 PM' }
          ]
        }
      })
    ]
  },
  {
    id: 'pricing-membership',
    defaultScreenId: 'pricing',
    name: 'Pricing & Membership',
    icon: 'layers',
    description: 'Plan tier cards, guarantees strip, billing FAQ, and promo banner',
    buildBlocks: () => [
      mkBlock({
        type: 'header',
        title: 'Plans & Membership',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: { subtitle: 'Simple transparent tiers, cancel anytime' }
      }),
      mkBlock({
        type: 'pricing_tiers',
        title: 'Choose Your Plan',
        data_binding: 'custom',
        style_preset: 'elevated',
        action: { type: 'none', target: '' },
        props: {
          subtitle: 'Every tier includes instant mobile booking and member perks',
          tiers: [
            {
              name: 'Essential',
              price: '$29',
              cycle: '/month',
              badge: 'STARTER',
              featured: false,
              features: ['4 monthly sessions', 'Standard booking access', 'Email support'],
              cta_label: 'Start Essential'
            },
            {
              name: 'Pro All-Access',
              price: '$59',
              cycle: '/month',
              badge: 'MOST POPULAR',
              featured: true,
              features: ['Unlimited access & classes', '2 guest passes per month', 'Priority scheduling & perks'],
              cta_label: 'Join Pro'
            }
          ]
        }
      }),
      mkBlock({
        type: 'trust_strip',
        title: 'Membership Guarantees',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: {
          items: [
            { icon: 'shield', label: 'No Lock-In', sub: 'Pause anytime' },
            { icon: 'clock', label: 'Instant Access', sub: 'Active today' },
            { icon: 'star', label: 'Member Perks', sub: 'Save 15%' }
          ]
        }
      }),
      mkBlock({
        type: 'faq_accordion',
        title: 'Billing & Plan FAQ',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: {
          items: [
            { q: 'Can I pause or switch plans later?', a: 'Yes — upgrade, downgrade, or pause anytime before your next renewal.' },
            { q: 'Are guest passes included?', a: 'Pro All-Access includes two complimentary guest passes every month.' }
          ]
        }
      }),
      mkBlock({
        type: 'cta_banner',
        title: 'Need a Team or Corporate Plan?',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: { subtitle: 'Volume pricing available for teams of 5 or more.', cta_label: 'Contact Sales' }
      })
    ]
  },
  {
    id: 'book-appointment',
    defaultScreenId: 'book',
    name: 'Book Appointment',
    icon: 'mail',
    description: 'Interactive date & time slots, studio hours/directions, and notes form',
    buildBlocks: () => [
      mkBlock({
        type: 'header',
        title: 'Book Appointment',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: { subtitle: 'Pick a time slot for instant confirmation' }
      }),
      mkBlock({
        type: 'booking_slots',
        title: 'Select Date & Time',
        data_binding: 'custom',
        style_preset: 'elevated',
        action: { type: 'submit_form', target: 'booking' },
        props: {
          subtitle: 'Real-time availability · Free rescheduling up to 24h before',
          service_label: '45-Min Session',
          dates: ['Today', 'Tomorrow', 'Thu 14', 'Fri 15', 'Sat 16'],
          slots: ['9:30 AM', '11:00 AM', '1:30 PM', '3:00 PM', '4:30 PM', '6:00 PM'],
          button_label: 'Confirm Booking',
          booking_url: ''
        }
      }),
      mkBlock({
        type: 'location_hours',
        title: 'Location & Directions',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: {
          status_label: 'Open Now',
          is_open: true,
          address: '420 Market St, Suite 300, San Francisco, CA',
          phone: '+1 (415) 555-0192',
          map_query: '420 Market St San Francisco CA',
          hours: [
            { day: 'Mon – Fri', time: '8:30 AM – 7:00 PM' },
            { day: 'Saturday', time: '9:00 AM – 5:00 PM' }
          ]
        }
      }),
      mkBlock({
        type: 'contact_form',
        title: 'Special Requests or Questions',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'submit_form', target: 'booking_notes' },
        props: {
          subtitle: 'Share preferences, accessibility needs, or referral notes.',
          button_label: 'Send Note',
          fields: ['Name', 'Email', 'Message']
        }
      })
    ]
  },
  {
    id: 'help-faq-support',
    defaultScreenId: 'support',
    name: 'Help, FAQ & Support',
    icon: 'search',
    description: 'Quick search, expandable FAQ accordion, support form, and legal links',
    buildBlocks: () => [
      mkBlock({
        type: 'header',
        title: 'Help & Support',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: { subtitle: 'Fast answers & direct human support' }
      }),
      mkBlock({
        type: 'search_bar',
        title: 'Search help articles & topics...',
        data_binding: 'wp:search',
        style_preset: 'minimal',
        action: { type: 'open_post', target: 'post_detail' },
        props: { recent_searches: ['Orders', 'Returns', 'Account'] }
      }),
      mkBlock({
        type: 'faq_accordion',
        title: 'Popular Questions',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: {
          items: [
            { q: 'How quickly does support respond?', a: 'Our team replies within 1 business day directly to your email.' },
            { q: 'How do I reschedule or cancel?', a: 'Open your account tab or message us below at least 24 hours in advance.' },
            { q: 'Can I delete my account and data?', a: 'Yes — open Delete Account below or under Profile -> Privacy at any time.' }
          ]
        }
      }),
      mkBlock({
        type: 'contact_form',
        title: 'Message Support',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'submit_form', target: 'support' },
        props: {
          subtitle: 'We reply within one business day.',
          button_label: 'Send Support Request',
          fields: ['Name', 'Email', 'Message']
        }
      }),
      mkBlock({
        type: 'legal_links',
        title: 'Policies & Account Rights',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: {
          show_privacy: true,
          show_terms: true,
          show_refunds: true,
          show_accessibility: true,
          show_cookie_settings: true,
          show_delete_account: true
        }
      })
    ]
  },
  {
    id: 'legal-policies-hub',
    defaultScreenId: 'policies',
    name: 'Legal & Policies Hub',
    icon: 'file-text',
    description: 'Store-compliant legal links, business disclosure, and account deletion button',
    buildBlocks: (appName) => [
      mkBlock({
        type: 'header',
        title: 'Legal & Policies',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: { subtitle: 'Privacy, terms, accessibility & data controls' }
      }),
      mkBlock({
        type: 'legal_links',
        title: 'Policies & Privacy Controls',
        data_binding: 'custom',
        style_preset: 'elevated',
        action: { type: 'none', target: '' },
        props: {
          subtitle: 'Tap any document below to read the latest native policy or adjust consent.',
          show_privacy: true,
          show_terms: true,
          show_refunds: true,
          show_accessibility: true,
          show_cookie_settings: true,
          show_delete_account: true
        }
      }),
      mkBlock({
        type: 'rich_text',
        title: 'Business Disclosure',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'none', target: '' },
        props: {
          subtitle: 'PUBLISHER & COMPLIANCE INFORMATION',
          body: `${appName} respects your privacy and complies with EU Cookie Consent (GDPR), US Privacy Opt-Out (CCPA), India Privacy Notice (DPDP), and Accessibility (WCAG 2.2 AA) guidelines. Update your registered business address and Privacy Officer contact under System Screens → Legal & Policies.`
        }
      }),
      mkBlock({
        type: 'cta_banner',
        title: 'Data Access & Account Deletion',
        data_binding: 'custom',
        style_preset: 'minimal',
        action: { type: 'open_screen', target: 'profile' },
        props: {
          subtitle: 'Manage consent preferences or request permanent account erasure directly in-app.',
          cta_label: 'Manage Account'
        }
      })
    ]
  }
];

export function instantiateInnerPageTemplate(
  tpl: InnerPageTemplate,
  existingScreens: Screen[],
  appName: string
): Screen {
  let id = tpl.defaultScreenId;
  let suffix = 2;
  while (existingScreens.some((s) => s.id === id)) {
    id = `${tpl.defaultScreenId}_${suffix++}`;
  }
  return {
    id,
    title: suffix > 2 ? `${tpl.name} ${suffix - 1}` : tpl.name,
    icon: tpl.icon,
    kind: 'tab',
    locked: false,
    blocks: tpl.buildBlocks(appName || 'My App')
  };
}
