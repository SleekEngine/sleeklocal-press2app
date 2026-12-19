import type React from 'react';
import type { AppProject, Block, PreviewData, Screen } from '../../types';
import type { DeviceModel } from '../../data/devices';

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
  spacer_divider: 'Spacer / Divider'
};

export interface PhoneCanvasProps {
  project: AppProject;
  screen: Screen;
  selectedBlockId: string | null;
  previewData: PreviewData;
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
  onMoveBlock: (blockId: string, delta: -1 | 1) => void;
  onDuplicateBlock: (blockId: string) => void;
  onDeleteBlock: (blockId: string) => void;
  notify: (msg: string) => void;
}

export interface PhoneBlockRenderContext {
  project: AppProject;
  screen: Screen;
  previewData: PreviewData;
  demoMode: boolean;
  playMode: boolean;
  phoneDark: boolean;
  device: DeviceModel;
  isWideViewport: boolean;
  isCompact360: boolean;
  primary: string;
  radiusPx: number;
  cardBg: string;
  subtleBg: string;
  borderCol: string;
  mutedText: string;
  headingFont: string;
  headingTracking: string;
  cart: Record<string, number>;
  setCart: React.Dispatch<React.SetStateAction<Record<string, number>>>;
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
  addToCart: (productId: string, name: string) => void;
  triggerAction: (block: Block) => void;
  onSelectScreen: (screenId: string) => void;
  notify: (msg: string) => void;
}
