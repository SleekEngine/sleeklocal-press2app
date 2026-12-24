import type React from 'react';
import type { AppProject, Block, LegalPolicyKey, PreviewData, Screen, SystemScreenId } from '../../types';
import type { DeviceModel } from '../../data/devices';

export interface SystemScreenSubState {
  welcomeSlideIdx: number;
  authTab: 'login' | 'register' | 'forgot';
  emptyTab: 'cart' | 'search' | 'orders' | 'wishlist';
  offlineTab: 'offline' | 'not_found';
  legalTab: 'hub' | LegalPolicyKey | 'gdpr' | 'age';
}

export const BLOCK_TYPE_NAMES: Record<string, string> = {
  header: 'App Header',
  hero_slider: 'Hero Banner',
  bento_grid: 'Bento Collection Grid',
  flash_sale_countdown: 'Flash Sale Countdown',
  category_strip: 'Category Strip',
  product_grid: 'Product Grid',
  product_detail: 'Product Detail',
  search_bar: 'Live Search',
  cart_summary: 'Cart Summary',
  checkout_handoff: 'Safe Checkout',
  posts_feed: 'Blog Feed',
  post_detail: 'Article Reader',
  profile_card: 'Customer Profile',
  cta_banner: 'Promo Card',
  rich_text: 'Rich Text',
  feature_cards: 'Service Cards',
  contact_form: 'Contact Form',
  faq_accordion: 'FAQ Accordion',
  web_embed: 'Web Page Block',
  announcement_bar: 'Announcement Bar',
  product_carousel: 'Product Carousel',
  stories_bar: 'Stories Bar',
  tabbed_feed: 'Tabbed Feed',
  promo_banner_grid: 'Promo Banner Grid',
  brand_strip: 'Brand Strip',
  reviews_carousel: 'Reviews Carousel',
  video_spotlight: 'Video Spotlight',
  trust_strip: 'Trust Strip',
  spacer_divider: 'Spacer / Divider',
  pricing_tiers: 'Pricing Tiers',
  booking_slots: 'Booking Slots',
  team_grid: 'Team Grid',
  location_hours: 'Location & Hours',
  stats_counter: 'Stats Counter',
  loyalty_card: 'Loyalty Pass',
  schedule_timeline: 'Schedule Timeline',
  legal_links: 'Legal & Privacy',
  quick_action_grid: 'Quick Action Grid',
  listing_cards: 'Listing Cards',
  category_grid: 'Category Grid',
  image_gallery: 'Image Gallery & Lightbox',
  menu_list: 'Menu & Service List',
  newsletter_card: 'Newsletter Sign-Up',
  order_status_card: 'Active Order Tracker',
  before_after: 'Before & After Slider'
};

export interface PhoneCanvasProps {
  project: AppProject;
  screen: Screen;
  activeSystemScreen?: SystemScreenId | null;
  systemSubState?: SystemScreenSubState;
  onChangeSystemSubState?: (patch: Partial<SystemScreenSubState>) => void;
  onCloseSystemScreen?: () => void;
  drawerOpen?: boolean;
  onSetDrawerOpen?: (open: boolean) => void;
  customIconDataUrl?: string;
  selectedBlockId: string | null;
  previewData: PreviewData;
  projectMediaMap?: Record<string, string>;
  previewLoading?: boolean;
  demoMode: boolean;
  playMode: boolean;
  phoneDark: boolean;
  device: DeviceModel;
  devices: DeviceModel[];
  initialPickerOpen?: boolean;
  onSelectBlock: (blockId: string | null) => void;
  onSelectScreen: (screenId: string) => void;
  onTogglePlayMode: (play: boolean) => void;
  onToggleDemoMode: (demo: boolean) => void;
  onTogglePhoneDark: () => void;
  onSelectDevice: (deviceId: string) => void;
  onAddCustomDevice: (device: DeviceModel) => void;
  onDeleteCustomDevice: (deviceId: string) => void;
  onOpenQRModal: () => void;
  onCaptureScreenshot: () => void;
  onGoConnect?: () => void;
  onMoveBlock: (blockId: string, delta: -1 | 1) => void;
  onDuplicateBlock: (blockId: string) => void;
  onDeleteBlock: (blockId: string) => void;
  nextStepGuide?: { label: string; onClick: () => void } | null;
  onDismissNextStepGuide?: () => void;
  notify: (msg: string) => void;
}

export interface PhoneBlockRenderContext {
  project: AppProject;
  screen: Screen;
  previewData: PreviewData;
  projectMediaMap: Record<string, string>;
  customIconDataUrl?: string;
  demoMode: boolean;
  playMode: boolean;
  phoneDark: boolean;
  device: DeviceModel;
  isWideViewport: boolean;
  isCompact360: boolean;
  primary: string;
  accentBg: string;
  accentInk: string;
  accentNeedsScrim: boolean;
  accentScrimBg: string;
  radiusPx: number;
  cardBg: string;
  subtleBg: string;
  borderCol: string;
  mutedText: string;
  cardPad: number;
  cardGap: number;
  heroPad: number;
  headingFont: string;
  headingTracking: string;
  cart: Record<string, number>;
  setCart: React.Dispatch<React.SetStateAction<Record<string, number>>>;
  recentlyAdded: Record<string, boolean>;
  cartTouched: boolean;
  setCartTouched: React.Dispatch<React.SetStateAction<boolean>>;
  cartCoupon: string;
  setCartCoupon: React.Dispatch<React.SetStateAction<string>>;
  cartCouponApplied: boolean;
  setCartCouponApplied: React.Dispatch<React.SetStateAction<boolean>>;
  cartCount: number;
  activeCategory: string;
  setActiveCategory: React.Dispatch<React.SetStateAction<string>>;
  searchQuery: string;
  setSearchQuery: React.Dispatch<React.SetStateAction<string>>;
  activeProductId: string | null;
  setActiveProductId: React.Dispatch<React.SetStateAction<string | null>>;
  activePostId: string | null;
  setActivePostId: React.Dispatch<React.SetStateAction<string | null>>;
  openFaq: number;
  setOpenFaq: React.Dispatch<React.SetStateAction<number>>;
  wishlisted: Record<string, boolean>;
  setWishlisted: React.Dispatch<React.SetStateAction<Record<string, boolean>>>;
  selectedVariant: string;
  setSelectedVariant: React.Dispatch<React.SetStateAction<string>>;
  readerScale: number;
  setReaderScale: React.Dispatch<React.SetStateAction<number>>;
  ttsPlaying: boolean;
  setTtsPlaying: React.Dispatch<React.SetStateAction<boolean>>;
  ttsSpeed: number;
  setTtsSpeed: React.Dispatch<React.SetStateAction<number>>;
  countdownTick: number;
  activeStoryIdx: number | null;
  setActiveStoryIdx: React.Dispatch<React.SetStateAction<number | null>>;
  tabbedFeedTab: Record<string, string>;
  setTabbedFeedTab: React.Dispatch<React.SetStateAction<Record<string, string>>>;
  addToCart: (productId: string, name: string, quantity?: number) => void;
  triggerAction: (block: Block) => void;
  onOpenDrawer?: () => void;
  onSelectScreen: (screenId: string) => void;
  notify: (msg: string) => void;
}
