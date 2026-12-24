import type {
  AppProject,
  DrawerNavItem,
  LegalPolicyItem,
  LegalPolicyKey,
  SystemScreensConfig,
  WelcomeSlide,
  WPLegalDiscoveryResult
} from '../types';

export interface NormalizedLegalPolicy {
  enabled: boolean;
  mode: 'wp_sync' | 'native_draft';
  title: string;
  wp_slug: string;
  wp_page_id: number;
  public_url: string;
  body: string;
}

export interface NormalizedLegalPolicies {
  company_name: string;
  contact_email: string;
  grievance_officer_name: string;
  grievance_officer_email: string;
  privacy: NormalizedLegalPolicy;
  terms: NormalizedLegalPolicy;
  refunds: NormalizedLegalPolicy;
  shipping: NormalizedLegalPolicy;
  accessibility: NormalizedLegalPolicy;
  imprint: NormalizedLegalPolicy;
}

export interface NormalizedSystemScreens {
  splash: {
    bg_style: 'solid' | 'gradient';
    bg_hex: string;
    gradient_end_hex: string;
    logo_mode: 'auto' | 'monogram' | 'icon';
    tagline: string;
    variant: 'dark' | 'light';
    loader: 'none' | 'spinner' | 'dots';
  };
  welcome: {
    enabled: boolean;
    skip_label: string;
    cta_label: string;
    slides: WelcomeSlide[];
  };
  auth: {
    header_style: 'minimal' | 'branded' | 'centered';
    show_logo: boolean;
    headline: string;
    subtitle: string;
    register_headline: string;
    register_subtitle: string;
    reset_headline: string;
    reset_subtitle: string;
    reset_button: string;
    allow_guest_browse: boolean;
  };
  empty_states: {
    illustration_style: 'icon_badge' | 'minimal' | 'outlined';
    cart: { headline: string; message: string; cta_label: string };
    search: { headline: string; message: string; cta_label: string };
    orders: { headline: string; message: string; cta_label: string };
    wishlist: { headline: string; message: string; cta_label: string };
  };
  offline_not_found: {
    offline_headline: string;
    offline_message: string;
    offline_retry_label: string;
    not_found_headline: string;
    not_found_message: string;
    not_found_cta_label: string;
  };
  legal: NormalizedLegalPolicies;
}

export function buildDefaultDrawerItems(project: AppProject): DrawerNavItem[] {
  const items: DrawerNavItem[] = [];
  const seen = new Set<string>();
  // Prioritize primary bottom-tab pages first, then up to 2 additional primary pages (keeps drawer calm, max 6 main pages).
  const tabIds = new Set(project.bottom_tabs.map((bt) => bt.screen_id));
  const orderedScreens = [
    ...project.screens.filter((s) => s.kind !== 'detail' && tabIds.has(s.id)),
    ...project.screens.filter((s) => s.kind !== 'detail' && !tabIds.has(s.id) && !s.id.includes('_copy'))
  ];
  for (const s of orderedScreens) {
    if (seen.has(s.id) || items.length >= 6) continue;
    seen.add(s.id);
    items.push({
      id: `drw-${s.id}`,
      label: s.title,
      icon: s.icon || 'layers',
      target: s.id,
      section: 'main'
    });
  }
  const hasCommerce = project.screens.some((s) =>
    s.blocks.some((b) => ['product_grid', 'cart_summary', 'checkout_handoff'].includes(b.type))
  );
  if (hasCommerce) {
    items.push(
      { id: 'drw-orders', label: 'My Orders', icon: 'package', target: '/account/orders', section: 'main' },
      { id: 'drw-wishlist', label: 'Saved & Wishlist', icon: 'heart', target: '/account/wishlist', section: 'main' }
    );
  }
  items.push(
    { id: 'drw-privacy', label: 'Privacy Policy', icon: 'shield', target: 'legal:privacy', section: 'legal' },
    { id: 'drw-terms', label: 'Terms of Service', icon: 'file-text', target: 'legal:terms', section: 'legal' }
  );
  if (hasCommerce) {
    items.push({ id: 'drw-refunds', label: 'Refund Policy', icon: 'rotate-ccw', target: 'legal:refunds', section: 'legal' });
  }
  return items;
}

function normalizeLegalPolicyItem(
  src: LegalPolicyItem | undefined,
  mandatory: boolean,
  defaultEnabled: boolean,
  defaultTitle: string,
  defaultSlug: string,
  defaultBody: string,
  httpsSiteBase: string
): NormalizedLegalPolicy {
  const mode: 'wp_sync' | 'native_draft' =
    src?.mode === 'wp_sync' || src?.mode === 'native_draft'
      ? src.mode
      : httpsSiteBase
        ? 'wp_sync'
        : 'native_draft';
  const wpSlug = (src?.wp_slug || '').trim().replace(/^\/+|\/+$/g, '') || defaultSlug;
  const rawUrl = (src?.public_url || '').trim();
  const publicUrl = rawUrl || (httpsSiteBase && mode === 'wp_sync' ? `${httpsSiteBase}/${wpSlug}` : '');
  return {
    enabled: mandatory ? true : src?.enabled !== undefined ? Boolean(src.enabled) : defaultEnabled,
    mode,
    title: (src?.title || '').trim() || defaultTitle,
    wp_slug: wpSlug,
    wp_page_id: typeof src?.wp_page_id === 'number' ? src.wp_page_id : 0,
    public_url: publicUrl,
    body: (src?.body || '').trim() || defaultBody
  };
}

export function countEnabledLegalPolicies(project: AppProject): number {
  const legal = project.system_screens?.legal;
  const hasCommerce = project.screens.some((s) =>
    s.blocks.some(
      (b) =>
        b.visible &&
        ['product_grid', 'product_detail', 'cart_summary', 'checkout_handoff', 'flash_sale_countdown', 'product_carousel'].includes(
          b.type
        )
    )
  );
  let count = 1; // Privacy Policy is always mandatory
  if (legal?.terms?.enabled !== undefined ? Boolean(legal.terms.enabled) : true) count++;
  if (legal?.refunds?.enabled !== undefined ? Boolean(legal.refunds.enabled) : true) count++;
  if (legal?.shipping?.enabled !== undefined ? Boolean(legal.shipping.enabled) : hasCommerce) count++;
  if (legal?.accessibility?.enabled !== undefined ? Boolean(legal.accessibility.enabled) : true) count++;
  if (legal?.imprint?.enabled !== undefined ? Boolean(legal.imprint.enabled) : false) count++;
  return count;
}

export function applyDiscoveredLegalPages(
  project: AppProject,
  discovery: WPLegalDiscoveryResult
): { updated: AppProject; matchedCount: number } {
  const sys = normalizeSystemScreens(project);
  const nextLegal: NormalizedLegalPolicies = {
    ...sys.legal,
    privacy: { ...sys.legal.privacy },
    terms: { ...sys.legal.terms },
    refunds: { ...sys.legal.refunds },
    shipping: { ...sys.legal.shipping },
    accessibility: { ...sys.legal.accessibility },
    imprint: { ...sys.legal.imprint }
  };
  const keys: LegalPolicyKey[] = ['privacy', 'terms', 'refunds', 'shipping', 'accessibility', 'imprint'];
  let matchedCount = 0;
  for (const k of keys) {
    const hit = discovery.matches?.[k];
    if (!hit) continue;
    matchedCount++;
    nextLegal[k] = {
      ...nextLegal[k],
      enabled: true,
      mode: 'wp_sync',
      wp_slug: hit.slug || nextLegal[k].wp_slug,
      wp_page_id: hit.page_id || 0,
      public_url: hit.url || nextLegal[k].public_url,
      title: hit.title || nextLegal[k].title
    };
  }
  const updated: AppProject = {
    ...project,
    system_screens: {
      ...sys,
      legal: nextLegal
    }
  };
  return { updated, matchedCount };
}

export function resolveDrawerItems(project: AppProject): DrawerNavItem[] {
  const configured = project.theme.drawer_items;
  if (Array.isArray(configured)) {
    return configured;
  }
  return buildDefaultDrawerItems(project);
}

export function normalizeSystemScreens(project: AppProject): NormalizedSystemScreens {
  const src: SystemScreensConfig = project.system_screens || {};
  const appName = (project.name || 'My App').trim();
  const primaryHex = project.theme.primary_hex || '#2563EB';
  const splashBgHex = (src.splash?.bg_hex || project.publish.splash_bg || '#090E17').trim() || '#090E17';
  const splashVariant: 'dark' | 'light' =
    src.splash?.variant === 'light' || src.splash?.variant === 'dark'
      ? src.splash.variant
      : splashBgHex.toUpperCase() === '#FFFFFF' || splashBgHex.toUpperCase() === '#FAF8F5'
        ? 'light'
        : 'dark';

  const defaultSlides: WelcomeSlide[] = [
    {
      id: 'slide-1',
      icon: 'sparkles',
      title: `Welcome to ${appName}`,
      subtitle: 'Fast, calm native browsing synced live with your store and stories.',
      photo: 'heroDesk'
    },
    {
      id: 'slide-2',
      icon: 'shopping-bag',
      title: 'Shop & Save Favorites',
      subtitle: 'Add to cart in one tap, save items for later, and check out securely.',
      photo: 'keyboard'
    },
    {
      id: 'slide-3',
      icon: 'bell',
      title: 'Stay in the Loop',
      subtitle: 'Track orders, read offline articles, and catch seasonal drops early.',
      photo: 'headphones'
    }
  ];

  const slides =
    Array.isArray(src.welcome?.slides) && src.welcome!.slides!.length >= 2
      ? src.welcome!.slides!.slice(0, 4)
      : defaultSlides;

  const cleanWP = (project.source?.wp_url || '').trim().replace(/\/+$/, '');
  const httpsSiteBase = /^https:\/\//i.test(cleanWP) ? cleanWP : '';
  const hasCommerce = project.screens.some((s) =>
    s.blocks.some(
      (b) =>
        b.visible &&
        ['product_grid', 'product_detail', 'cart_summary', 'checkout_handoff', 'flash_sale_countdown', 'product_carousel'].includes(
          b.type
        )
    )
  );
  const company = (src.legal?.company_name || project.source?.site_name || appName).trim();
  const contactEmail = (src.legal?.contact_email || project.publish?.support_email || '').trim();
  const contactLine = contactEmail || 'our support team inside the app';

  return {
    splash: {
      bg_style: src.splash?.bg_style === 'gradient' ? 'gradient' : 'solid',
      bg_hex: splashBgHex,
      gradient_end_hex: (src.splash?.gradient_end_hex || primaryHex).trim() || primaryHex,
      logo_mode:
        src.splash?.logo_mode === 'monogram' || src.splash?.logo_mode === 'icon'
          ? src.splash.logo_mode
          : 'auto',
      tagline: src.splash?.tagline ?? '',
      variant: splashVariant,
      loader:
        src.splash?.loader === 'spinner' || src.splash?.loader === 'dots'
          ? src.splash.loader
          : 'none'
    },
    welcome: {
      enabled: Boolean(src.welcome?.enabled),
      skip_label: src.welcome?.skip_label || 'Skip',
      cta_label: src.welcome?.cta_label || 'Get Started',
      slides
    },
    auth: {
      header_style:
        src.auth?.header_style === 'minimal' || src.auth?.header_style === 'centered'
          ? src.auth.header_style
          : 'branded',
      show_logo: src.auth?.show_logo !== false,
      headline: src.auth?.headline || 'Welcome back',
      subtitle: src.auth?.subtitle || 'Sign in to sync your cart, track orders, and manage saved items.',
      register_headline: src.auth?.register_headline || 'Create your account',
      register_subtitle: src.auth?.register_subtitle || 'Enjoy faster checkout, order tracking, and saved favorites.',
      reset_headline: src.auth?.reset_headline || 'Reset Password',
      reset_subtitle: src.auth?.reset_subtitle || 'Enter your account email to receive reset instructions.',
      reset_button: src.auth?.reset_button || 'Send Reset Link',
      allow_guest_browse: src.auth?.allow_guest_browse !== false
    },
    empty_states: {
      illustration_style:
        src.empty_states?.illustration_style === 'minimal' || src.empty_states?.illustration_style === 'outlined'
          ? src.empty_states.illustration_style
          : 'icon_badge',
      cart: {
        headline: src.empty_states?.cart?.headline || 'Your cart is empty',
        message: src.empty_states?.cart?.message || 'Add products from the catalog to start checkout.',
        cta_label: src.empty_states?.cart?.cta_label || 'Browse Catalog'
      },
      search: {
        headline: src.empty_states?.search?.headline || 'No matching results',
        message: src.empty_states?.search?.message || 'Try a shorter keyword or browse popular categories.',
        cta_label: src.empty_states?.search?.cta_label || 'Clear Search'
      },
      orders: {
        headline: src.empty_states?.orders?.headline || 'No orders yet',
        message: src.empty_states?.orders?.message || 'Your completed purchases and live shipment tracking will appear here.',
        cta_label: src.empty_states?.orders?.cta_label || 'Start Shopping'
      },
      wishlist: {
        headline: src.empty_states?.wishlist?.headline || 'Nothing saved yet',
        message: src.empty_states?.wishlist?.message || 'Tap the heart icon on any item to save it for later.',
        cta_label: src.empty_states?.wishlist?.cta_label || 'Explore Picks'
      }
    },
    offline_not_found: {
      offline_headline: src.offline_not_found?.offline_headline || 'Offline Mode',
      offline_message: src.offline_not_found?.offline_message || 'Viewing cached products & articles. Reconnect to refresh.',
      offline_retry_label: src.offline_not_found?.offline_retry_label || 'Retry',
      not_found_headline: src.offline_not_found?.not_found_headline || 'Page not found',
      not_found_message: src.offline_not_found?.not_found_message || "The page or link you opened isn't available in this app.",
      not_found_cta_label: src.offline_not_found?.not_found_cta_label || 'Back to Home'
    },
    legal: {
      company_name: company,
      contact_email: contactEmail,
      grievance_officer_name: (src.legal?.grievance_officer_name || '').trim(),
      grievance_officer_email: (src.legal?.grievance_officer_email || '').trim(),
      privacy: normalizeLegalPolicyItem(
        src.legal?.privacy,
        true,
        true,
        'Privacy Policy',
        'privacy-policy',
        `Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Who We Are\n${company} operates this mobile application to deliver products, articles, and customer account services.\n\n2. Data We Collect\nWe collect only the information you provide directly, such as your name, email address, and order details when you sign in or place an order.\n\n3. Your Privacy Rights & Erasure\nYou may access, update, or permanently delete your account anytime from Profile -> Delete Account, or contact ${contactLine}.`,
        httpsSiteBase
      ),
      terms: normalizeLegalPolicyItem(
        src.legal?.terms,
        false,
        true,
        'Terms of Service',
        'terms',
        `Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Acceptance of Terms\nBy using the ${company} mobile app, you agree to these Terms of Service.\n\n2. Accounts & Acceptable Use\nYou are responsible for keeping your login credentials confidential. Abusive content may be reported and removed.\n\n3. Contact\nQuestions about these terms can be directed to ${contactLine}.`,
        httpsSiteBase
      ),
      refunds: normalizeLegalPolicyItem(
        src.legal?.refunds,
        false,
        true,
        'Refund & Return Policy',
        'refund_returns',
        `Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Returns & Cancellations\nUnused physical items purchased from ${company} may be returned within 30 days of delivery. Pending orders can be cancelled prior to shipment in My Orders.\n\n2. Digital Purchases & App Store Billing\nDigital content billed through Apple In-App Purchase or Google Play Billing is governed by Apple App Store or Google Play refund policies.\n\n3. Contact\nContact ${contactLine} with your order number.`,
        httpsSiteBase
      ),
      shipping: normalizeLegalPolicyItem(
        src.legal?.shipping,
        false,
        hasCommerce,
        'Shipping & Delivery Policy',
        'shipping-policy',
        `Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Processing Times\nOrders placed with ${company} are typically processed within 1–2 business days.\n\n2. Delivery & Tracking\nShipping methods and rates are calculated at checkout, with tracking available inside My Orders.\n\n3. Questions\nContact ${contactLine}.`,
        httpsSiteBase
      ),
      accessibility: normalizeLegalPolicyItem(
        src.legal?.accessibility,
        false,
        true,
        'Accessibility Statement',
        'accessibility',
        `Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Our Commitment (EAA / WCAG 2.2 AA)\n${company} is committed to WCAG 2.2 Level AA and European Accessibility Act (EAA 2025) accessibility.\n\n2. Built-in Features\nSupports dynamic system text scaling, screen reader labels, high-contrast palettes, and >= 44pt touch targets.\n\n3. Accessibility Feedback\nPlease contact ${contactLine} if you encounter any barrier.`,
        httpsSiteBase
      ),
      imprint: normalizeLegalPolicyItem(
        src.legal?.imprint,
        false,
        false,
        'Business Disclosure (Imprint)',
        'imprint',
        `Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\nProvider Information (Impressum / EU Commercial Disclosure)\nBusiness Name: ${company}\nContact: ${contactLine}\nRegistered Address: [Add Street Address, City, Postal Code, Country]\nRegistration / VAT ID: [Add Company Registry & VAT Number if applicable]`,
        httpsSiteBase
      )
    }
  };
}
