import React, { useEffect, useMemo, useRef, useState } from 'react';
import {
  ArrowDown,
  ArrowUp,
  Bookmark,
  Camera,
  Check,
  ChevronUp,
  Clock,
  Compass,
  Copy,
  FileText,
  Fingerprint,
  Flag,
  Headphones,
  Heart,
  Home,
  Layers,
  Lock,
  Mail,
  MessageCircle,
  Moon,
  MousePointerClick,
  Newspaper,
  Package,
  Pause,
  Play,
  Plus,
  QrCode,
  RotateCcw,
  ScanBarcode,
  Search,
  ShieldCheck,
  ShoppingBag,
  ShoppingCart,
  Smartphone,
  Star,
  Sun,
  Tablet,
  Trash2,
  Truck,
  User,
  Wifi,
  WifiOff,
  X
} from 'lucide-react';
import type { AppProject, Block, PreviewData, Screen } from '../types';
import {
  createCustomDevice,
  FRAME_STYLE_LABELS,
  type DeviceFrameStyle,
  type DeviceGroup,
  type DeviceModel
} from '../data/devices';
import { ProductArtwork, resolveEditorialPhoto, resolveHeroPhoto, STUDIO_PHOTOS } from './StudioArt';

const BLOCK_TYPE_NAMES: Record<string, string> = {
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

interface PhoneCanvasProps {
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

const TabIcon: React.FC<{ name: string; size?: number }> = ({ name, size = 16 }) => {
  switch (name) {
    case 'shopping-bag':
      return <ShoppingBag size={size} />;
    case 'search':
      return <Search size={size} />;
    case 'shopping-cart':
      return <ShoppingCart size={size} />;
    case 'user':
      return <User size={size} />;
    case 'newspaper':
      return <Newspaper size={size} />;
    case 'compass':
      return <Compass size={size} />;
    case 'layers':
      return <Layers size={size} />;
    case 'mail':
      return <Mail size={size} />;
    case 'package':
      return <Package size={size} />;
    case 'file-text':
      return <FileText size={size} />;
    default:
      return <Home size={size} />;
  }
};

export const PhoneCanvas: React.FC<PhoneCanvasProps> = ({
  project,
  screen,
  selectedBlockId,
  previewData,
  demoMode,
  playMode,
  phoneDark,
  device,
  devices,
  initialPickerOpen = false,
  onSelectBlock,
  onSelectScreen,
  onTogglePlayMode,
  onToggleDemoMode,
  onTogglePhoneDark,
  onSelectDevice,
  onAddCustomDevice,
  onDeleteCustomDevice,
  onOpenQRModal,
  onCaptureScreenshot,
  onMoveBlock,
  onDuplicateBlock,
  onDeleteBlock,
  notify
}) => {
  const [cart, setCart] = useState<Record<string, number>>({});
  const [activeCategory, setActiveCategory] = useState<string>('All');
  const [searchQuery, setSearchQuery] = useState('');
  const [activeProductId, setActiveProductId] = useState<string | null>(null);
  const [activePostId, setActivePostId] = useState<string | null>(null);
  const [openFaq, setOpenFaq] = useState<number>(0);
  const [wishlisted, setWishlisted] = useState<Record<string, boolean>>({});
  const [selectedVariant, setSelectedVariant] = useState<string>('Obsidian');
  const [readerScale, setReaderScale] = useState<number>(1);
  const [ttsPlaying, setTtsPlaying] = useState<boolean>(false);
  const [ttsSpeed, setTtsSpeed] = useState<number>(1.0);
  const [countdownTick, setCountdownTick] = useState<number>(0);
  const [activeStoryIdx, setActiveStoryIdx] = useState<number | null>(null);
  const [tabbedFeedTab, setTabbedFeedTab] = useState<Record<string, string>>({});

  // 2026 Viewport Auto-Fit Scaling Engine + Device Picker state
  const stageRef = useRef<HTMLDivElement | null>(null);
  const deviceTriggerRef = useRef<HTMLButtonElement | null>(null);
  const [stageSize, setStageSize] = useState<{ w: number; h: number }>({ w: 920, h: 860 });
  const [zoomMode, setZoomMode] = useState<'fit' | '100'>('fit');
  const [pickerOpen, setPickerOpen] = useState<boolean>(initialPickerOpen);
  const [deviceFilter, setDeviceFilter] = useState('');
  const [deviceGroupTab, setDeviceGroupTab] = useState<'all' | DeviceGroup>('all');
  const [customFormOpen, setCustomFormOpen] = useState(false);
  const [customName, setCustomName] = useState('');
  const [customWidth, setCustomWidth] = useState('412');
  const [customHeight, setCustomHeight] = useState('920');
  const [customStyle, setCustomStyle] = useState<DeviceFrameStyle>('android-punch');
  const [customErr, setCustomErr] = useState('');

  // Escape closes Device Picker popover and restores focus to trigger
  useEffect(() => {
    if (!pickerOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        setPickerOpen(false);
        setCustomFormOpen(false);
        deviceTriggerRef.current?.focus();
      }
    };
    window.addEventListener('keydown', onKeyDown, true);
    return () => window.removeEventListener('keydown', onKeyDown, true);
  }, [pickerOpen]);

  useEffect(() => {
    const el = stageRef.current;
    if (!el) return;
    const update = () => {
      const rect = el.getBoundingClientRect();
      if (rect.width > 0 && rect.height > 0) {
        setStageSize({ w: rect.width, h: rect.height });
      }
    };
    update();
    if (typeof ResizeObserver !== 'undefined') {
      const ro = new ResizeObserver(update);
      ro.observe(el);
      return () => ro.disconnect();
    }
    window.addEventListener('resize', update);
    return () => window.removeEventListener('resize', update);
  }, []);

  const bezelPad = 16; // 6px outer bezel + 2px inner ring on each side
  const outerW = device.width + bezelPad;
  const outerH = device.height + bezelPad;
  const availW = Math.max(260, stageSize.w - 48);
  const availH = Math.max(360, stageSize.h - 116);
  const fitScale = Math.max(0.35, Math.min(1, availW / outerW, availH / outerH));
  const activeScale = zoomMode === 'fit' ? fitScale: 1;
  const fitPct = Math.round(fitScale * 100);
  const isWideViewport = device.width >= 600;
  const isCompact360 = device.width <= 368;

  const filteredDevices = useMemo(() => {
    const q = deviceFilter.trim().toLowerCase();
    return devices.filter((d) => {
      if (deviceGroupTab !== 'all' && d.group !== deviceGroupTab) return false;
      if (!q) return true;
      return (
        d.label.toLowerCase().includes(q) ||
        d.shortLabel.toLowerCase().includes(q) ||
        `${d.width}x${d.height}`.includes(q) ||
        `${d.width}×${d.height}`.includes(q) ||
        (d.tagline || '').toLowerCase().includes(q)
);
    });
  }, [devices, deviceFilter, deviceGroupTab]);

  const customCount = useMemo(() => devices.filter((d) => d.custom).length, [devices]);

  const handleSaveCustomDevice = (e: React.FormEvent) => {
    e.preventDefault();
    const res = createCustomDevice(customName, Number(customWidth), Number(customHeight), customStyle);
    if (res.error || !res.device) {
      setCustomErr(res.error || 'Invalid custom device dimensions.');
      return;
    }
    setCustomErr('');
    onAddCustomDevice(res.device);
    onSelectDevice(res.device.id);
    setCustomName('');
    setCustomFormOpen(false);
    setPickerOpen(false);
    notify(`Added custom device "${res.device.label}" (${res.device.width}×${res.device.height} ${res.device.unit}).`);
  };

  const hasFlashSale = screen.blocks.some((b) => b.visible && b.type === 'flash_sale_countdown');
  useEffect(() => {
    if (!hasFlashSale) return;
    const timer = window.setInterval(() => setCountdownTick((t) => t + 1), 1000);
    return () => window.clearInterval(timer);
  }, [hasFlashSale]);

  const primary = project.theme.primary_hex || '#0284C7';
  const radiusPx = project.theme.radius === 'sharp' ? 6: project.theme.radius === 'pill' ? 18: 12;
  const cardBg = phoneDark ? '#16181f': '#ffffff';
  const subtleBg = phoneDark ? '#1e212a': '#f1f3f6';
  const borderCol = phoneDark ? 'rgba(255,255,255,0.08)': 'rgba(15,23,42,0.08)';
  const mutedText = phoneDark ? '#8b909a': '#64748b';
  const isSerif = project.theme.font_preset === 'Editorial Serif';
  const isGeometric = project.theme.font_preset === 'Geometric Sans';
  const headingFont = isSerif
    ? 'Georgia, Cambria, serif'
: isGeometric
      ? "'Avenir Next', 'Century Gothic', 'Trebuchet MS', sans-serif"
: 'inherit';
  const headingTracking = isSerif ? '-0.01em': isGeometric ? '0.025em': '-0.02em';

  const cartCount = useMemo(() => Object.values(cart).reduce((a, b) => a + b, 0), [cart]);

  const addToCart = (productId: string, name: string) => {
    setCart((prev) => ({...prev, [productId]: (prev[productId] || 0) + 1 }));
    notify(`Added "${name}" to preview cart.`);
  };

  const triggerAction = (block: Block) => {
    if (!playMode) {
      onSelectBlock(block.id);
      return;
    }
    const act = block.action;
    if (!act || act.type === 'none') return;
    if (act.type === 'open_screen' && act.target) {
      onSelectScreen(act.target);
    } else if (act.type === 'open_product') {
      onSelectScreen('product_detail');
    } else if (act.type === 'open_post') {
      onSelectScreen('post_detail');
    } else if (act.type === 'add_to_cart') {
      const p = previewData.products[0];
      if (p) addToCart(p.id, p.name);
    } else if (act.type === 'submit_form') {
      notify('Form submitted in interactive preview.');
    } else if (act.type === 'open_url') {
      notify(`Hybrid checkout handoff → ${act.target || '/checkout'}`);
    }
  };

  const renderBlockContent = (block: Block) => {
    const accent = block.accent || primary;
    const props = (block.props || {}) as Record<string, unknown>;

    switch (block.type) {
      case 'header':
        return (
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '4px 2px' }}>
            <div>
              <div style={{ fontWeight: 700, fontSize: 16, letterSpacing: '-0.02em', fontFamily: headingFont }}>
                {block.title}
              </div>
              {typeof props.subtitle === 'string' && (
                <div style={{ fontSize: 10.5, color: mutedText }}>{props.subtitle}</div>
)}
            </div>
            {typeof props.right_badge === 'string' && (
              <span
                style={{
                  fontSize: 10.5,
                  fontWeight: 600,
                  padding: '4px 10px',
                  borderRadius: 999,
                  background: `${accent}18`,
                  color: accent
                }}
              >
                {props.right_badge}
                {props.right_badge === 'Cart' && cartCount > 0 ? ` (${cartCount})`: ''}
              </span>
)}
          </div>
);

      case 'hero_slider': {
        const heroPhoto = resolveHeroPhoto(project.starter_kit);
        return (
          <div
            style={{
              borderRadius: radiusPx,
              padding: 14,
              minHeight: 132,
              color: '#ffffff',
              position: 'relative',
              overflow: 'hidden',
              display: 'flex',
              flexDirection: 'column',
              justifyContent: 'flex-end',
              background: '#0f131a'
            }}
          >
            <img
              src={heroPhoto}
              alt={block.title}
              loading="lazy"
              decoding="async"
              style={{
                position: 'absolute',
                inset: 0,
                width: '100%',
                height: '100%',
                objectFit: 'cover',
                display: 'block'
              }}
            />
            <div
              style={{
                position: 'absolute',
                inset: 0,
                background: 'linear-gradient(180deg, rgba(8,11,18,0.22) 0%, rgba(8,11,18,0.82) 100%)',
                pointerEvents: 'none'
              }}
            />
            <div style={{ position: 'relative', zIndex: 1 }}>
              {typeof props.badge === 'string' && (
                <span
                  style={{
                    display: 'inline-block',
                    fontSize: 8.5,
                    fontWeight: 700,
                    textTransform: 'uppercase',
                    letterSpacing: '0.07em',
                    padding: '2px 7px',
                    borderRadius: 999,
                    background: `${accent}d8`,
                    color: '#ffffff',
                    marginBottom: 6
                  }}
                >
                  {props.badge}
                </span>
)}
              <div style={{ fontWeight: 700, fontSize: 15.5, lineHeight: 1.22, fontFamily: headingFont }}>
                {block.title}
              </div>
              {typeof props.subtitle === 'string' && (
                <div style={{ fontSize: 11, opacity: 0.9, marginTop: 4, lineHeight: 1.38 }}>{props.subtitle}</div>
)}
              <div
                style={{
                  display: 'inline-block',
                  marginTop: 9,
                  fontSize: 10.5,
                  fontWeight: 600,
                  padding: '5px 11px',
                  borderRadius: 999,
                  background: '#ffffff',
                  color: '#111318'
                }}
              >
                {(props.cta_label as string) || 'Explore'} →
              </div>
            </div>
          </div>
);
      }

      case 'bento_grid': {
        const resolveBentoPhoto = (key?: string, imageUrl?: string): string => {
          if (imageUrl && (imageUrl.startsWith('https://') || imageUrl.startsWith('http://'))) {
            return imageUrl;
          }
          switch (key) {
            case 'headphones':
              return STUDIO_PHOTOS.headphones;
            case 'pourover':
              return STUDIO_PHOTOS.pourover;
            case 'sling':
              return STUDIO_PHOTOS.sling;
            case 'fashion':
              return STUDIO_PHOTOS.fashion;
            case 'grocery':
              return STUDIO_PHOTOS.grocery;
            case 'editorial':
              return STUDIO_PHOTOS.editorial;
            case 'heroDesk':
              return STUDIO_PHOTOS.heroDesk;
            default:
              return STUDIO_PHOTOS.keyboard;
          }
        };
        const primaryTile = (props.primary_tile as { badge?: string; title?: string; meta?: string; photo?: string; image_url?: string } | undefined) || {
          badge: 'FEATURED',
          title: 'Workspace Studio',
          meta: '12 items · New',
          photo: 'keyboard'
        };
        const secondaryTiles = (props.secondary_tiles as Array<{ badge?: string; title?: string; meta?: string; photo?: string; image_url?: string }> | undefined) || [
          { badge: 'AUDIO', title: 'Studio Sound', meta: '$189', photo: 'headphones' },
          { badge: 'CRAFT', title: 'Morning Ritual', meta: '$64', photo: 'pourover' }
        ];
        const tiles = secondaryTiles.slice(0, 2);
        const innerR = Math.max(0, radiusPx - 1);
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 8 }}>
              <span style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont, letterSpacing: headingTracking }}>{block.title}</span>
              <span style={{ fontSize: 10, color: accent, fontWeight: 600 }}>
                {isWideViewport ? '3-Col Bento': 'Bento Grid'}
              </span>
            </div>
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: isWideViewport ? '1.15fr 1fr 1fr': '1.08fr 0.92fr',
                gridTemplateRows: isWideViewport ? '170px': '82px 82px',
                gap: 8
              }}
            >
              {/* Primary Tall / Feature Tile — explicit radius on img & overlay prevents software raster corner bleed */}
              <div
                style={{
                  gridRow: isWideViewport ? 'span 1': 'span 2',
                  borderRadius: radiusPx,
                  clipPath: `inset(0 round ${radiusPx}px)`,
                  position: 'relative',
                  overflow: 'hidden',
                  background: '#0f131a',
                  border: `1px solid ${borderCol}`,
                  display: 'flex',
                  flexDirection: 'column',
                  justifyContent: 'space-between',
                  padding: isCompact360 ? 10: 12,
                  color: '#ffffff'
                }}
              >
                <img
                  src={resolveBentoPhoto(primaryTile.photo, primaryTile.image_url)}
                  alt={primaryTile.title || block.title}
                  loading="lazy"
                  decoding="async"
                  style={{
                    position: 'absolute',
                    inset: 0,
                    width: '100%',
                    height: '100%',
                    objectFit: 'cover',
                    display: 'block',
                    borderRadius: innerR
                  }}
                />
                <div
                  style={{
                    position: 'absolute',
                    inset: 0,
                    background: 'linear-gradient(180deg, rgba(8,11,18,0.18) 0%, rgba(8,11,18,0.86) 100%)',
                    borderRadius: innerR,
                    pointerEvents: 'none'
                  }}
                />
                <span
                  style={{
                    position: 'relative',
                    zIndex: 1,
                    alignSelf: 'flex-start',
                    fontSize: 8,
                    fontWeight: 800,
                    letterSpacing: '0.07em',
                    padding: '2px 7px',
                    borderRadius: 999,
                    background: accent,
                    color: '#ffffff'
                  }}
                >
                  {primaryTile.badge || 'FEATURED'}
                </span>
                <div style={{ position: 'relative', zIndex: 1 }}>
                  <div style={{ fontWeight: 700, fontSize: isCompact360 ? 12.5: 13.5, lineHeight: 1.2, fontFamily: headingFont, letterSpacing: headingTracking }}>
                    {primaryTile.title || 'Workspace Studio'}
                  </div>
                  {primaryTile.meta && (
                    <div style={{ fontSize: 10, opacity: 0.88, marginTop: 2 }}>{primaryTile.meta}</div>
)}
                </div>
              </div>

              {/* 2 Stacked Secondary Tiles (or side-by-side on Tablet / Fold) */}
              {tiles.map((tile, tIdx) => (
                <div
                  key={tIdx}
                  style={{
                    borderRadius: radiusPx,
                    clipPath: `inset(0 round ${radiusPx}px)`,
                    position: 'relative',
                    overflow: 'hidden',
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    display: 'flex',
                    flexDirection: 'column',
                    justifyContent: 'space-between',
                    padding: isCompact360 ? '8px 9px': '9px 10px',
                    color: '#ffffff'
                  }}
                >
                  <img
                    src={resolveBentoPhoto(tile.photo)}
                    alt={tile.title || 'Collection'}
                    loading="lazy"
                    decoding="async"
                    style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                  />
                  <div
                    style={{
                      position: 'absolute',
                      inset: 0,
                      background: 'linear-gradient(180deg, rgba(8,11,18,0.22) 0%, rgba(8,11,18,0.84) 100%)',
                      pointerEvents: 'none'
                    }}
                  />
                  <span
                    style={{
                      position: 'relative',
                      zIndex: 1,
                      alignSelf: 'flex-start',
                      fontSize: 7.5,
                      fontWeight: 700,
                      letterSpacing: '0.06em',
                      padding: '1.5px 6px',
                      borderRadius: 999,
                      background: 'rgba(15,23,42,0.72)',
                      border: `1px solid ${accent}88`,
                      color: '#f8fafc'
                    }}
                  >
                    {tile.badge || 'PICK'}
                  </span>
                  <div style={{ position: 'relative', zIndex: 1 }}>
                    <div style={{ fontWeight: 700, fontSize: isCompact360 ? 11: 12, lineHeight: 1.18 }}>
                      {tile.title || 'Featured'}
                    </div>
                    {tile.meta && (
                      <div style={{ fontSize: 9.5, color: '#bae6fd', fontWeight: 600, marginTop: 1 }}>{tile.meta}</div>
)}
                  </div>
                </div>
))}
            </div>
          </div>
);
      }

      case 'flash_sale_countdown': {
        const baseSecs = Math.max(1, Number(props.hours_remaining) || 11) * 3600 + 24 * 60 + 38;
        const rem = Math.max(0, baseSecs - countdownTick);
        const hh = String(Math.floor(rem / 3600)).padStart(2, '0');
        const mm = String(Math.floor((rem % 3600) / 60)).padStart(2, '0');
        const ss = String(rem % 60).padStart(2, '0');
        return (
          <div
            style={{
              borderRadius: radiusPx,
              padding: '9px 11px',
              background: phoneDark ? 'rgba(56, 189, 248, 0.1)': `${accent}10`,
              border: `1px solid ${accent}40`,
              display: 'flex',
              flexDirection: 'column',
              gap: 5
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
              <span
                style={{
                  fontSize: 8,
                  fontWeight: 800,
                  letterSpacing: '0.06em',
                  padding: '2px 7px',
                  borderRadius: 999,
                  background: accent,
                  color: '#fff',
                  whiteSpace: 'nowrap',
                  flexShrink: 0
                }}
              >
                {(props.badge as string) || 'FLASH SALE'}
              </span>
              <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                <Clock size={11} color={accent} />
                <span
                  className="mono"
                  style={{
                    fontSize: 10.5,
                    fontWeight: 700,
                    fontVariantNumeric: 'tabular-nums',
                    color: accent,
                    padding: '2px 6px',
                    borderRadius: 6,
                    background: cardBg,
                    border: `1px solid ${borderCol}`
                  }}
                >
                  {hh}:{mm}:{ss}
                </span>
              </div>
            </div>
            <div>
              <div style={{ fontWeight: 700, fontSize: 12, lineHeight: 1.25 }}>{block.title}</div>
              {typeof props.subtitle === 'string' && (
                <div style={{ fontSize: 10, color: mutedText, marginTop: 1.5 }}>{props.subtitle}</div>
)}
            </div>
          </div>
);
      }

      case 'category_strip':
        return (
          <div>
            <div style={{ fontWeight: 600, fontSize: 12, marginBottom: 7 }}>{block.title}</div>
            <div style={{ display: 'flex', gap: 6, overflowX: 'auto', paddingBottom: 2 }}>
              <button
                onClick={(e) => {
                  if (playMode) {
                    e.stopPropagation();
                    setActiveCategory('All');
                  }
                }}
                style={{
                  border: `1px solid ${activeCategory === 'All' ? accent: borderCol}`,
                  background: activeCategory === 'All' ? accent: cardBg,
                  color: activeCategory === 'All' ? '#fff': 'inherit',
                  borderRadius: 999,
                  padding: '4px 10px',
                  fontSize: 10.5,
                  fontWeight: 600,
                  whiteSpace: 'nowrap',
                  cursor: 'pointer'
                }}
              >
                All
              </button>
              {previewData.categories.map((cat) => {
                const isSel = activeCategory === cat.name;
                return (
                  <button
                    key={cat.id}
                    onClick={(e) => {
                      if (playMode) {
                        e.stopPropagation();
                        setActiveCategory(cat.name);
                      }
                    }}
                    style={{
                      border: `1px solid ${isSel ? accent: borderCol}`,
                      background: isSel ? accent: cardBg,
                      color: isSel ? '#fff': 'inherit',
                      borderRadius: 999,
                      padding: '4px 10px',
                      fontSize: 10.5,
                      fontWeight: 500,
                      whiteSpace: 'nowrap',
                      cursor: 'pointer'
                    }}
                  >
                    {cat.name}
                  </button>
);
              })}
            </div>
          </div>
);

      case 'product_grid': {
        const limit = isWideViewport ? Math.max(Number(props.limit) || 4, 6): Number(props.limit) || 4;
        const items = previewData.products
.filter((p) => activeCategory === 'All' || p.category === activeCategory)
.slice(0, limit);
        return (
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 7 }}>
              <span style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</span>
              <span style={{ fontSize: 10, color: mutedText, fontWeight: 500 }}>
                {items.length} {items.length === 1 ? 'item': 'items'}{isWideViewport ? ' · 3-col': ''}
              </span>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: isWideViewport ? 'repeat(3, 1fr)': '1fr 1fr', gap: isWideViewport ? 12: 8 }}>
              {items.map((prod) => (
                <div
                  key={prod.id}
                  onClick={(e) => {
                    if (playMode) {
                      e.stopPropagation();
                      setActiveProductId(prod.id);
                      onSelectScreen('product_detail');
                    }
                  }}
                  style={{
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: radiusPx,
                    overflow: 'hidden',
                    display: 'flex',
                    flexDirection: 'column'
                  }}
                >
                  <div style={{ height: 74, position: 'relative', overflow: 'hidden', background: subtleBg }}>
                    {prod.image ? (
                      <img
                        src={prod.image}
                        alt={prod.name}
                        style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover' }}
                      />
): (
                      <ProductArtwork id={prod.id} name={prod.name} category={prod.category} accent={accent} />
)}
                    {prod.badge && (
                      <span
                        style={{
                          position: 'absolute',
                          top: 6,
                          left: 6,
                          zIndex: 1,
                          fontSize: 8.5,
                          fontWeight: 700,
                          padding: '2px 6px',
                          borderRadius: 999,
                          background: 'rgba(17, 19, 24, 0.78)',
                          backdropFilter: 'blur(4px)',
                          color: '#fff'
                        }}
                      >
                        {prod.badge}
                      </span>
)}
                  </div>
                  <div style={{ padding: '7px 8px 8px', display: 'flex', flexDirection: 'column', gap: 5, flex: 1 }}>
                    <div style={{ fontWeight: 600, fontSize: 11, lineHeight: 1.25 }}>{prod.name}</div>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 'auto' }}>
                      <span style={{ fontWeight: 700, fontSize: 11.5, color: accent }}>{prod.price}</span>
                      <button
                        onClick={(e) => {
                          if (playMode) {
                            e.stopPropagation();
                            addToCart(prod.id, prod.name);
                          }
                        }}
                        style={{
                          border: 'none',
                          background: accent,
                          color: '#fff',
                          width: 21,
                          height: 21,
                          borderRadius: 999,
                          fontWeight: 700,
                          fontSize: 13,
                          lineHeight: 1,
                          cursor: 'pointer'
                        }}
                      >
                        +
                      </button>
                    </div>
                  </div>
                </div>
))}
            </div>
          </div>
);
      }

      case 'product_detail': {
        const prod = previewData.products.find((p) => p.id === activeProductId) || previewData.products[0];
        if (!prod) return null;
        const isFav = Boolean(wishlisted[prod.id]);
        const variants = project.starter_kit === 'boutique-fashion' ? ['S', 'M', 'L', 'XL']: ['Obsidian', 'Silver', 'Sand'];
        const currentVar = variants.includes(selectedVariant) ? selectedVariant: variants[0];
        const histogram = [
          { star: 5, pct: 78 },
          { star: 4, pct: 15 },
          { star: 3, pct: 5 },
          { star: 2, pct: 1 },
          { star: 1, pct: 1 }
        ];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            <div style={{ height: 158, borderRadius: radiusPx, overflow: 'hidden', background: subtleBg, position: 'relative' }}>
              {prod.image ? (
                <img src={prod.image} alt={prod.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
): (
                <ProductArtwork id={prod.id} name={prod.name} category={prod.category} accent={accent} />
)}
              <button
                onClick={(e) => {
                  e.stopPropagation();
                  setWishlisted((prev) => ({...prev, [prod.id]: !prev[prod.id] }));
                  notify(isFav ? `Removed ${prod.name} from wishlist.`: `Saved ${prod.name} to wishlist.`);
                }}
                title="Wishlist toggle"
                style={{
                  position: 'absolute',
                  top: 8,
                  right: 8,
                  width: 28,
                  height: 28,
                  borderRadius: 999,
                  border: 'none',
                  background: 'rgba(15, 23, 42, 0.72)',
                  color: isFav ? '#f43f5e': '#ffffff',
                  display: 'grid',
                  placeItems: 'center',
                  cursor: 'pointer'
                }}
              >
                <Heart size={13} fill={isFav ? '#f43f5e': 'none'} />
              </button>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontSize: 10, fontWeight: 700, color: accent, textTransform: 'uppercase' }}>{prod.category}</span>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 3, fontSize: 11, fontWeight: 600, fontVariantNumeric: 'tabular-nums' }}>
                <Star size={11} fill="#f59e0b" color="#f59e0b" /> {prod.rating.toFixed(1)} (128)
              </span>
            </div>
            <div style={{ fontWeight: 700, fontSize: 15.5, fontFamily: headingFont }}>{prod.name}</div>
            <div style={{ display: 'flex', alignItems: 'baseline', gap: 8 }}>
              <span style={{ fontWeight: 700, fontSize: 17.5, color: accent, fontVariantNumeric: 'tabular-nums' }}>{prod.price}</span>
              {prod.regular_price && prod.regular_price !== prod.price && (
                <span style={{ fontSize: 11.5, color: mutedText, textDecoration: 'line-through', fontVariantNumeric: 'tabular-nums' }}>{prod.regular_price}</span>
)}
            </div>

            {/* Interactive Variant Attribute Chips */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
              <span style={{ fontSize: 10, fontWeight: 600, color: mutedText }}>
                {project.starter_kit === 'boutique-fashion' ? 'Size': 'Finish'}: <strong style={{ color: 'inherit' }}>{currentVar}</strong>
              </span>
              <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                {variants.map((v) => {
                  const active = v === currentVar;
                  return (
                    <button
                      key={v}
                      onClick={(e) => {
                        e.stopPropagation();
                        setSelectedVariant(v);
                      }}
                      style={{
                        padding: '4px 10px',
                        borderRadius: 999,
                        border: `1px solid ${active ? accent: borderCol}`,
                        background: active ? `${accent}1a`: cardBg,
                        color: active ? accent: 'inherit',
                        fontSize: 10.5,
                        fontWeight: active ? 700: 500,
                        cursor: 'pointer'
                      }}
                    >
                      {v}
                    </button>
);
                })}
              </div>
            </div>

            <p style={{ fontSize: 11.5, color: mutedText, lineHeight: 1.5 }}>{prod.short_desc}</p>

            {/* Rating Breakdown Histogram (5★ – 1★) */}
            <div
              style={{
                background: cardBg,
                border: `1px solid ${borderCol}`,
                borderRadius: Math.max(8, radiusPx - 2),
                padding: '8px 10px',
                display: 'flex',
                flexDirection: 'column',
                gap: 4
              }}
            >
              <div style={{ fontSize: 10, fontWeight: 700, marginBottom: 1 }}>Rating Breakdown</div>
              {histogram.map((row) => (
                <div key={row.star} style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 9.5, fontVariantNumeric: 'tabular-nums' }}>
                  <span style={{ width: 18, color: mutedText }}>{row.star}★</span>
                  <div style={{ flex: 1, height: 5, borderRadius: 999, background: subtleBg, overflow: 'hidden' }}>
                    <div style={{ width: `${row.pct}%`, height: '100%', background: accent, borderRadius: 999 }} />
                  </div>
                  <span style={{ width: 24, textAlign: 'right', color: mutedText }}>{row.pct}%</span>
                </div>
))}
            </div>

            <button
              onClick={(e) => {
                if (playMode) {
                  e.stopPropagation();
                  addToCart(prod.id, `${prod.name} (${currentVar})`);
                }
              }}
              style={{
                border: 'none',
                background: accent,
                color: '#fff',
                padding: '10px 14px',
                borderRadius: radiusPx,
                fontWeight: 600,
                fontSize: 12,
                cursor: 'pointer'
              }}
            >
              Add to Cart · {prod.price}
            </button>
          </div>
);
      }

      case 'posts_feed': {
        const editorialFallback = resolveEditorialPhoto(project.starter_kit);
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
            <div style={{ display: 'grid', gridTemplateColumns: isWideViewport ? '1fr 1fr': '1fr', gap: 8 }}>
            {previewData.posts.slice(0, Number(props.limit) || 4).map((post, idx) => (
              <div
                key={post.id}
                onClick={(e) => {
                  if (playMode) {
                    e.stopPropagation();
                    setActivePostId(post.id);
                    onSelectScreen('post_detail');
                  }
                }}
                style={{
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: radiusPx,
                  overflow: 'hidden'
                }}
              >
                {idx === 0 && (
                  <div style={{ height: 88, overflow: 'hidden', background: subtleBg }}>
                    <img
                      src={post.image || editorialFallback}
                      alt={post.title}
                      loading="lazy"
                      decoding="async"
                      style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                    />
                  </div>
)}
                <div style={{ padding: 10 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 9.5, color: accent, fontWeight: 600 }}>
                    <span>{post.category}</span>
                    <span style={{ color: mutedText, fontWeight: 500 }}>{post.read_time}</span>
                  </div>
                  <div style={{ fontWeight: 700, fontSize: 12.5, marginTop: 4, lineHeight: 1.3, fontFamily: headingFont }}>
                    {post.title}
                  </div>
                  <div style={{ fontSize: 11, color: mutedText, marginTop: 4, lineHeight: 1.4 }}>{post.excerpt}</div>
                </div>
              </div>
))}
            </div>
          </div>
);
      }

      case 'post_detail': {
        const post = previewData.posts.find((p) => p.id === activePostId) || previewData.posts[0];
        if (!post) return null;
        const ttsEnabled = Boolean(props.enable_tts ?? project.publish.enable_tts);
        const leadImg = post.image || resolveEditorialPhoto(project.starter_kit);
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <span style={{ fontSize: 10, fontWeight: 700, color: accent, textTransform: 'uppercase' }}>{post.category}</span>
              <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    setReaderScale((s) => Math.max(0.85, Number((s - 0.1).toFixed(2))));
                  }}
                  style={{
                    border: `1px solid ${borderCol}`,
                    background: cardBg,
                    color: 'inherit',
                    borderRadius: 999,
                    padding: '2px 7px',
                    fontSize: 9.5,
                    fontWeight: 700,
                    cursor: 'pointer'
                  }}
                >
                  A-
                </button>
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    setReaderScale((s) => Math.min(1.25, Number((s + 0.1).toFixed(2))));
                  }}
                  style={{
                    border: `1px solid ${borderCol}`,
                    background: cardBg,
                    color: 'inherit',
                    borderRadius: 999,
                    padding: '2px 7px',
                    fontSize: 9.5,
                    fontWeight: 700,
                    cursor: 'pointer'
                  }}
                >
                  A+
                </button>
              </div>
            </div>

            <div style={{ fontWeight: 700, fontSize: Math.round(15.5 * readerScale), lineHeight: 1.28, fontFamily: headingFont }}>
              {post.title}
            </div>
            <div style={{ fontSize: 10, color: mutedText }}>
              By {post.author} · {post.date} · {post.read_time}
            </div>

            {/* Optional Frosted "Listen to Article" TTS Mini-Player Pill */}
            {ttsEnabled && (
              <div
                onClick={(e) => e.stopPropagation()}
                style={{
                  borderRadius: 999,
                  padding: '6px 10px',
                  background: phoneDark ? 'rgba(255,255,255,0.08)': 'rgba(15,23,42,0.06)',
                  border: `1px solid ${accent}44`,
                  display: 'flex',
                  alignItems: 'center',
                  gap: 8
                }}
              >
                <button
                  onClick={() => setTtsPlaying((p) => !p)}
                  style={{
                    width: 24,
                    height: 24,
                    borderRadius: 999,
                    border: 'none',
                    background: accent,
                    color: '#fff',
                    display: 'grid',
                    placeItems: 'center',
                    cursor: 'pointer',
                    flexShrink: 0
                  }}
                >
                  {ttsPlaying ? <Pause size={11} />: <Play size={11} />}
                </button>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ fontSize: 10.5, fontWeight: 700, display: 'flex', alignItems: 'center', gap: 4 }}>
                    <Headphones size={10} color={accent} />
                    <span>{ttsPlaying ? 'Playing Article Audio...': 'Listen to Article'}</span>
                  </div>
                  <div style={{ fontSize: 9, color: mutedText }}>3,000-char chunked TTS · Offline ready</div>
                </div>
                <button
                  onClick={() => setTtsSpeed((s) => (s === 1.0 ? 1.25: s === 1.25 ? 1.5: 1.0))}
                  style={{
                    border: `1px solid ${borderCol}`,
                    background: cardBg,
                    color: 'inherit',
                    borderRadius: 999,
                    padding: '2px 7px',
                    fontSize: 9.5,
                    fontWeight: 700,
                    fontVariantNumeric: 'tabular-nums',
                    cursor: 'pointer'
                  }}
                >
                  {ttsSpeed}x
                </button>
              </div>
)}

            <div style={{ height: 116, borderRadius: radiusPx, overflow: 'hidden', background: subtleBg }}>
              <img
                src={leadImg}
                alt={post.title}
                loading="lazy"
                decoding="async"
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
              />
            </div>

            {/* Realistic Native Gutenberg Blocks */}
            <p style={{ fontSize: Math.round(12 * readerScale), lineHeight: 1.58 }}>{post.excerpt}</p>
            <div
              style={{
                borderLeft: `3px solid ${accent}`,
                paddingLeft: 10,
                fontStyle: 'italic',
                fontSize: Math.round(11.5 * readerScale),
                color: mutedText,
                lineHeight: 1.5
              }}
            >
              “Native typography, cached featured images, and thumb-first navigation turn casual blog visitors into daily readers.”
            </div>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 3, fontSize: Math.round(11 * readerScale), color: mutedText }}>
              <span>• Zero N+1 media calls via selective _embed</span>
              <span>• Cached locally for flights and commutes</span>
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', paddingTop: 6, borderTop: `1px solid ${borderCol}` }}>
              <span style={{ fontSize: 9.5, color: mutedText, display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                <Bookmark size={10} color={accent} /> Saved Offline
              </span>
              <span style={{ fontSize: 9.5, color: mutedText, display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                <Flag size={10} /> Report Comment
              </span>
            </div>
          </div>
);
      }

      case 'search_bar': {
        const barcodeEnabled = Boolean(props.enable_barcode ?? project.publish.enable_barcode);
        const recents = Array.isArray(props.recent_searches)
          ? (props.recent_searches as string[])
: ['Keyboard', 'Headphones', 'Pour-Over'];
        const matches = previewData.products.filter(
          (p) => !searchQuery.trim() || p.name.toLowerCase().includes(searchQuery.toLowerCase())
);
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: 7,
                padding: '7px 10px',
                borderRadius: radiusPx,
                background: cardBg,
                border: `1px solid ${borderCol}`
              }}
            >
              <Search size={13} color={mutedText} />
              <input
                style={{ border: 'none', background: 'transparent', color: 'inherit', fontSize: 11.5, width: '100%', outline: 'none' }}
                placeholder={block.title}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                onClick={(e) => e.stopPropagation()}
              />
              {barcodeEnabled && (
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    notify('SKU Barcode lookup calls GET /wp-json/sleek/v1/barcode/{sku}.');
                  }}
                  title="Scan product barcode / SKU"
                  style={{
                    border: 'none',
                    background: `${accent}1a`,
                    color: accent,
                    borderRadius: 7,
                    padding: '3px 6px',
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 3,
                    fontSize: 9.5,
                    fontWeight: 700,
                    cursor: 'pointer'
                  }}
                >
                  <ScanBarcode size={12} />
                  <span>SKU</span>
                </button>
)}
            </div>

            {/* Recent Search Chips */}
            <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap', alignItems: 'center' }}>
              <span style={{ fontSize: 9.5, color: mutedText }}>Recent:</span>
              {recents.map((term) => (
                <button
                  key={term}
                  onClick={(e) => {
                    e.stopPropagation();
                    setSearchQuery(term);
                  }}
                  style={{
                    border: `1px solid ${borderCol}`,
                    background: subtleBg,
                    color: 'inherit',
                    borderRadius: 999,
                    padding: '2px 8px',
                    fontSize: 9.5,
                    cursor: 'pointer'
                  }}
                >
                  {term}
                </button>
))}
            </div>

            {matches.slice(0, 3).map((m) => (
              <div
                key={m.id}
                style={{
                  padding: '8px 10px',
                  borderRadius: 9,
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  display: 'flex',
                  justifyContent: 'space-between',
                  fontSize: 11.5
                }}
              >
                <span style={{ fontWeight: 600 }}>{m.name}</span>
                <span style={{ color: accent, fontWeight: 700 }}>{m.price}</span>
              </div>
))}
          </div>
);
      }

      case 'cart_summary': {
        const entries = Object.entries(cart).filter(([, qty]) => qty > 0);
        const list =
          entries.length > 0
            ? entries.map(([id, qty]) => ({
                prod: previewData.products.find((p) => p.id === id) || previewData.products[0],
                qty
              }))
: previewData.products.slice(0, 2).map((prod) => ({ prod, qty: 1 }));
        const threshold = Number(props.free_shipping_threshold ?? project.publish.free_shipping_threshold ?? 75);
        const subtotalNum = list.reduce((sum, item) => {
          const parsed = parseFloat((item.prod?.price || '0').replace(/[^0-9.]/g, '')) || 0;
          return sum + parsed * item.qty;
        }, 0);
        const remaining = Math.max(0, threshold - subtotalNum);
        const pct = threshold > 0 ? Math.min(100, Math.round((subtotalNum / threshold) * 100)): 100;
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
            {threshold > 0 && (
              <div
                style={{
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: radiusPx,
                  padding: '8px 10px',
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 5
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: 10.5, fontWeight: 600 }}>
                  <span style={{ color: remaining <= 0 ? '#059669': 'inherit' }}>
                    {remaining <= 0
                      ? 'Free Shipping unlocked!'
: `Add $${remaining.toFixed(2)} more for Free Shipping`}
                  </span>
                  <span style={{ fontSize: 9.5, color: mutedText }}>{pct}%</span>
                </div>
                <div style={{ height: 5, borderRadius: 999, background: subtleBg, overflow: 'hidden' }}>
                  <div
                    style={{
                      width: `${pct}%`,
                      height: '100%',
                      borderRadius: 999,
                      background: remaining <= 0 ? '#10b981': accent,
                      transition: 'width 0.25s ease'
                    }}
                  />
                </div>
              </div>
)}
            {list.map(({ prod, qty }) =>
              prod ? (
                <div
                  key={prod.id}
                  style={{
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: radiusPx,
                    padding: 10,
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center'
                  }}
                >
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 11.5 }}>{prod.name}</div>
                    <div style={{ fontSize: 11, color: accent, fontWeight: 700 }}>
                      {prod.price} × {qty}
                    </div>
                  </div>
                  <span style={{ fontSize: 10.5, padding: '3px 8px', borderRadius: 999, background: subtleBg }}>
                    Qty {qty}
                  </span>
                </div>
): null
)}
          </div>
);
      }

      case 'checkout_handoff':
        return (
          <div
            style={{
              background: cardBg,
              border: `1px solid ${borderCol}`,
              borderRadius: radiusPx,
              padding: 12,
              display: 'flex',
              flexDirection: 'column',
              gap: 8
            }}
          >
            <div
              style={{
                background: accent,
                color: '#fff',
                textAlign: 'center',
                padding: '10px 12px',
                borderRadius: Math.max(8, radiusPx - 2),
                fontWeight: 600,
                fontSize: 12
              }}
            >
              {(props.button_label as string) || 'Proceed to Secure Checkout'}
            </div>
            <div style={{ fontSize: 10, color: mutedText, textAlign: 'center' }}>
              {typeof props.note === 'string' && props.note && !/woocommerce store api/i.test(props.note)
                ? props.note
                : 'Secure checkout with full card, wallet & coupon support.'}
            </div>
          </div>
);

      case 'cta_banner':
        return (
          <div
            style={{
              background: cardBg,
              border: `1px solid ${borderCol}`,
              borderRadius: radiusPx,
              padding: 12,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 8
            }}
          >
            <div>
              <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
              {typeof props.subtitle === 'string' && (
                <div style={{ fontSize: 10.5, color: mutedText, marginTop: 2 }}>{props.subtitle}</div>
)}
            </div>
            <span
              style={{
                fontSize: 10.5,
                fontWeight: 600,
                padding: '5px 10px',
                borderRadius: 999,
                background: accent,
                color: '#fff',
                whiteSpace: 'nowrap'
              }}
            >
              {(props.cta_label as string) || 'Open'}
            </span>
          </div>
);

      case 'profile_card': {
        const bioEnabled = Boolean(props.enable_biometric ?? project.publish.enable_biometric);
        const firstProd = previewData.products[0];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div
              style={{
                background: cardBg,
                border: `1px solid ${borderCol}`,
                borderRadius: radiusPx,
                padding: 12,
                display: 'flex',
                alignItems: 'center',
                gap: 10
              }}
            >
              <div
                style={{
                  width: 36,
                  height: 36,
                  borderRadius: 999,
                  background: `${accent}20`,
                  color: accent,
                  display: 'grid',
                  placeItems: 'center',
                  flexShrink: 0
                }}
              >
                <User size={17} />
              </div>
              <div>
                <div style={{ fontWeight: 600, fontSize: 12.5 }}>{block.title}</div>
                <div style={{ fontSize: 10, color: mutedText }}>Hardware Keychain / Keystore JWT</div>
              </div>
            </div>

            {/* 1-Tap Re-Order */}
            {firstProd && (
              <div
                style={{
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: radiusPx,
                  padding: '9px 10px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 8
                }}
              >
                <div style={{ minWidth: 0 }}>
                  <div style={{ fontSize: 9.5, color: mutedText }}>Recent Order #4082</div>
                  <div style={{ fontSize: 11, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {firstProd.name}
                  </div>
                </div>
                <button
                  onClick={(e) => {
                    e.stopPropagation();
                    addToCart(firstProd.id, firstProd.name);
                  }}
                  style={{
                    border: 'none',
                    background: accent,
                    color: '#fff',
                    borderRadius: 999,
                    padding: '4px 9px',
                    fontSize: 10,
                    fontWeight: 600,
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 4,
                    cursor: 'pointer',
                    flexShrink: 0
                  }}
                >
                  <RotateCcw size={10} />
                  <span>Re-Order</span>
                </button>
              </div>
)}

            {/* Saved Offline Articles + Biometric Unlock + Delete Account */}
            <div
              style={{
                background: cardBg,
                border: `1px solid ${borderCol}`,
                borderRadius: radiusPx,
                padding: '8px 10px',
                display: 'flex',
                flexDirection: 'column',
                gap: 7,
                fontSize: 11
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 500 }}>
                  <Bookmark size={12} color={accent} /> Saved Offline Articles
                </span>
                <span style={{ fontSize: 10, color: mutedText, fontVariantNumeric: 'tabular-nums' }}>3 cached</span>
              </div>
              <div style={{ height: 1, background: borderCol }} />
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 500 }}>
                  <Fingerprint size={12} color={accent} /> Biometric Unlock
                </span>
                <span
                  style={{
                    fontSize: 9.5,
                    fontWeight: 700,
                    padding: '1.5px 7px',
                    borderRadius: 999,
                    background: bioEnabled ? `${accent}20`: subtleBg,
                    color: bioEnabled ? accent: mutedText
                  }}
                >
                  {bioEnabled ? 'Face ID ON': 'Optional'}
                </span>
              </div>
              <div style={{ height: 1, background: borderCol }} />
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', color: '#ef4444' }}>
                <span style={{ fontWeight: 600, fontSize: 10.5 }}>Delete Account</span>
                <span style={{ fontSize: 9, opacity: 0.8 }}>10s Re-Auth · 5.1.1(v)</span>
              </div>
            </div>
          </div>
);
      }

      case 'feature_cards': {
        const items = (props.items as Array<{ title: string; meta: string; desc: string }>) || [];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
            <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
            {items.map((it, idx) => (
              <div
                key={idx}
                style={{
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: radiusPx,
                  padding: 10
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', fontWeight: 600, fontSize: 12 }}>
                  <span>{it.title}</span>
                  <span style={{ color: accent }}>{it.meta}</span>
                </div>
                <div style={{ fontSize: 10.5, color: mutedText, marginTop: 3 }}>{it.desc}</div>
              </div>
))}
          </div>
);
      }

      case 'contact_form': {
        const fields = Array.isArray(props.fields) && (props.fields as unknown[]).length > 0
          ? (props.fields as unknown[]).map((f) => String(f))
: ['Name', 'Email', 'Message'];
        return (
          <div
            style={{
              background: cardBg,
              border: `1px solid ${borderCol}`,
              borderRadius: radiusPx,
              padding: 12,
              display: 'flex',
              flexDirection: 'column',
              gap: 7
            }}
          >
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>{block.title}</div>
            {fields.map((f, idx) => (
              <div
                key={`${f}-${idx}`}
                style={{
                  padding: '7px 9px',
                  borderRadius: 7,
                  background: subtleBg,
                  fontSize: 11,
                  color: mutedText
                }}
              >
                {f}
              </div>
))}
            <div
              style={{
                background: accent,
                color: '#fff',
                textAlign: 'center',
                padding: '8px 10px',
                borderRadius: 8,
                fontWeight: 600,
                fontSize: 11.5
              }}
            >
              {(props.button_label as string) || 'Send Inquiry'}
            </div>
          </div>
);
      }

      case 'faq_accordion': {
        const items = (props.items as Array<{ q: string; a: string }>) || [];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
            {items.map((it, idx) => (
              <div
                key={idx}
                onClick={(e) => {
                  if (playMode) {
                    e.stopPropagation();
                    setOpenFaq(openFaq === idx ? -1: idx);
                  }
                }}
                style={{
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: 9,
                  padding: '8px 10px'
                }}
              >
                <div style={{ fontWeight: 600, fontSize: 11.5 }}>{it.q}</div>
                {openFaq === idx && <div style={{ fontSize: 10.5, color: mutedText, marginTop: 4 }}>{it.a}</div>}
              </div>
))}
          </div>
);
      }

      case 'announcement_bar': {
        const msg = (props.message as string) || block.title || 'Free shipping over $75 · SAVE10';
        const code = (props.code as string) || '';
        return (
          <div
            onClick={(e) => {
              if (playMode && code) {
                e.stopPropagation();
                void navigator.clipboard?.writeText(code).catch(() => {});
                notify(`Copied promo code ${code}`);
              }
            }}
            style={{
              background: accent,
              color: '#ffffff',
              borderRadius: Math.min(radiusPx, 10),
              padding: '7px 11px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 8,
              fontSize: 10.5,
              fontWeight: 600
            }}
          >
            <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{msg}</span>
            {code && (
              <span
                className="mono"
                style={{
                  background: 'rgba(255,255,255,0.2)',
                  padding: '2px 6px',
                  borderRadius: 999,
                  fontSize: 9.5,
                  fontWeight: 700,
                  flexShrink: 0
                }}
              >
                {code}
              </span>
)}
          </div>
);
      }

      case 'product_carousel': {
        const items = previewData.products.slice(0, Number(props.limit) || 6);
        const isRecent = block.data_binding === 'woo:recent_viewed' || props.mode === 'recent_viewed';
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <span style={{ fontWeight: 700, fontSize: 12.5 }}>{block.title}</span>
              <span style={{ fontSize: 10, color: accent, fontWeight: 600 }}>
                {isRecent ? 'Auto-hides if empty': 'Swipe →'}
              </span>
            </div>
            <div style={{ display: 'flex', gap: 8, overflowX: 'auto', paddingBottom: 2 }}>
              {items.map((p) => (
                <div
                  key={p.id}
                  onClick={(e) => {
                    if (playMode) {
                      e.stopPropagation();
                      setActiveProductId(p.id);
                      onSelectScreen('product_detail');
                    }
                  }}
                  style={{
                    width: 128,
                    flexShrink: 0,
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: radiusPx,
                    overflow: 'hidden'
                  }}
                >
                  <div style={{ height: 82, background: subtleBg, overflow: 'hidden' }}>
                    {p.image ? (
                      <img src={p.image} alt={p.name} style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
): (
                      <ProductArtwork id={p.id} name={p.name} category={p.category} accent={accent} />
)}
                  </div>
                  <div style={{ padding: 7 }}>
                    <div style={{ fontSize: 10.5, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {p.name}
                    </div>
                    <div style={{ fontSize: 11, fontWeight: 700, color: accent, marginTop: 2 }}>{p.price}</div>
                  </div>
                </div>
))}
            </div>
          </div>
);
      }

      case 'stories_bar': {
        const stories = Array.isArray(props.stories)
          ? (props.stories as Array<{ id?: string; label: string; badge?: string; headline?: string; subtitle?: string; cta_label?: string; color?: string }>)
: [
              { id: 's1', label: 'New Drops', badge: 'NEW', headline: 'Winter Studio Drop', subtitle: 'Fresh essentials.', cta_label: 'Shop Now', color: accent },
              { id: 's2', label: 'Flash Sale', badge: '20% OFF', headline: '48h Deals', subtitle: 'Save 20% today.', cta_label: 'Shop Sale', color: '#E11D48' },
              { id: 's3', label: 'Lookbook', badge: 'GUIDE', headline: 'Calm Setup', subtitle: 'Workspace craft.', cta_label: 'Explore', color: '#0D9488' }
            ];
        const openStory = activeStoryIdx !== null ? stories[activeStoryIdx]: null;
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ display: 'flex', gap: 10, overflowX: 'auto', paddingBottom: 2 }}>
              {stories.map((st, idx) => (
                <button
                  key={st.id || idx}
                  type="button"
                  onClick={(e) => {
                    if (playMode) {
                      e.stopPropagation();
                      setActiveStoryIdx(idx);
                    }
                  }}
                  style={{
                    border: 'none',
                    background: 'transparent',
                    color: 'inherit',
                    display: 'flex',
                    flexDirection: 'column',
                    alignItems: 'center',
                    gap: 4,
                    cursor: 'pointer',
                    flexShrink: 0
                  }}
                >
                  <div
                    style={{
                      width: 52,
                      height: 52,
                      borderRadius: 999,
                      padding: 2.5,
                      border: `2px solid ${st.color || accent}`,
                      display: 'grid',
                      placeItems: 'center'
                    }}
                  >
                    <div
                      style={{
                        width: '100%',
                        height: '100%',
                        borderRadius: 999,
                        background: `${st.color || accent}26`,
                        color: st.color || accent,
                        display: 'grid',
                        placeItems: 'center',
                        fontSize: 10,
                        fontWeight: 800
                      }}
                    >
                      {(st.badge || st.label).slice(0, 4)}
                    </div>
                  </div>
                  <span style={{ fontSize: 9.5, fontWeight: 600, maxWidth: 58, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {st.label}
                  </span>
                </button>
))}
            </div>
            {openStory && (
              <div
                onClick={(e) => e.stopPropagation()}
                style={{
                  borderRadius: radiusPx,
                  background: openStory.color || accent,
                  color: '#fff',
                  padding: 12,
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 6
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontSize: 9.5, fontWeight: 700, opacity: 0.85 }}>{openStory.badge || openStory.label}</span>
                  <button
                    type="button"
                    onClick={() => setActiveStoryIdx(null)}
                    aria-label="Close story preview"
                    style={{ border: 'none', background: 'rgba(255,255,255,0.2)', color: '#fff', borderRadius: 999, width: 20, height: 20, cursor: 'pointer', display: 'grid', placeItems: 'center' }}
                  >
                    <X size={11} />
                  </button>
                </div>
                <div style={{ fontWeight: 700, fontSize: 13 }}>{openStory.headline || openStory.label}</div>
                {openStory.subtitle && <div style={{ fontSize: 11, opacity: 0.9 }}>{openStory.subtitle}</div>}
                <button
                  type="button"
                  onClick={() => {
                    setActiveStoryIdx(null);
                    onSelectScreen('shop');
                  }}
                  style={{ border: 'none', background: '#fff', color: '#111318', borderRadius: 8, padding: '6px 10px', fontSize: 11, fontWeight: 700, cursor: 'pointer', alignSelf: 'flex-start' }}
                >
                  {openStory.cta_label || 'Shop Now'}
                </button>
              </div>
)}
          </div>
);
      }

      case 'tabbed_feed': {
        const tabs = Array.isArray(props.tabs) && props.tabs.length > 0
          ? (props.tabs as string[])
: ['All',...previewData.categories.slice(0, 3).map((c) => c.name)];
        const currentTab = tabbedFeedTab[block.id] || tabs[0];
        const filtered = previewData.products.filter(
          (p) => currentTab === 'All' || p.category.toLowerCase() === currentTab.toLowerCase()
);
        const shown = (filtered.length > 0 ? filtered: previewData.products).slice(0, 2);
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div style={{ fontWeight: 700, fontSize: 12.5 }}>{block.title}</div>
            <div style={{ display: 'flex', gap: 5, overflowX: 'auto' }}>
              {tabs.map((t) => {
                const on = t === currentTab;
                return (
                  <button
                    key={t}
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation();
                      setTabbedFeedTab((prev) => ({...prev, [block.id]: t }));
                    }}
                    style={{
                      border: `1px solid ${on ? accent: borderCol}`,
                      background: on ? accent: cardBg,
                      color: on ? '#fff': 'inherit',
                      borderRadius: 999,
                      padding: '4px 10px',
                      fontSize: 10,
                      fontWeight: 600,
                      cursor: 'pointer',
                      whiteSpace: 'nowrap'
                    }}
                  >
                    {t}
                  </button>
);
              })}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
              {shown.map((p) => (
                <div
                  key={p.id}
                  style={{ background: cardBg, border: `1px solid ${borderCol}`, borderRadius: radiusPx, overflow: 'hidden' }}
                >
                  <div style={{ height: 68, background: subtleBg, overflow: 'hidden' }}>
                    {p.image ? (
                      <img src={p.image} alt={p.name} style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
): (
                      <ProductArtwork id={p.id} name={p.name} category={p.category} accent={accent} />
)}
                  </div>
                  <div style={{ padding: 7 }}>
                    <div style={{ fontSize: 10.5, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{p.name}</div>
                    <div style={{ fontSize: 11, fontWeight: 700, color: accent }}>{p.price}</div>
                  </div>
                </div>
))}
            </div>
          </div>
);
      }

      case 'promo_banner_grid': {
        const layout = (props.layout as string) || '2-up';
        const banners = Array.isArray(props.banners)
          ? (props.banners as Array<{ badge?: string; title: string; subtitle?: string; cta?: string; photo?: string }>)
: [
              { badge: 'LIMITED', title: 'Desk Essentials', subtitle: 'Up to 25% off', cta: 'Shop', photo: 'keyboard' },
              { badge: 'SPONSOR', title: 'Studio Audio', subtitle: 'Free shipping', cta: 'Explore', photo: 'headphones' }
            ];
        const visibleBanners = layout === '1-up' ? banners.slice(0, 1): banners.slice(0, 2);
        return (
          <div style={{ display: 'grid', gridTemplateColumns: layout === '1-up' ? '1fr': '1fr 1fr', gap: 8 }}>
            {visibleBanners.map((bn, idx) => {
              const photoUrl = STUDIO_PHOTOS[(bn.photo as keyof typeof STUDIO_PHOTOS) || (idx === 0 ? 'keyboard': 'headphones')] || STUDIO_PHOTOS.keyboard;
              return (
                <div
                  key={idx}
                  style={{
                    position: 'relative',
                    height: layout === '1-up' ? 112: 98,
                    borderRadius: radiusPx,
                    overflow: 'hidden',
                    border: `1px solid ${borderCol}`
                  }}
                >
                  <img src={photoUrl} alt={bn.title} style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                  <div
                    style={{
                      position: 'absolute',
                      inset: 0,
                      background: 'linear-gradient(180deg, rgba(15,23,42,0.18) 0%, rgba(15,23,42,0.78) 100%)',
                      padding: 9,
                      display: 'flex',
                      flexDirection: 'column',
                      justifyContent: 'space-between',
                      color: '#fff'
                    }}
                  >
                    <span style={{ fontSize: 8.5, fontWeight: 700, letterSpacing: '0.05em', opacity: 0.9 }}>{bn.badge || 'PROMO'}</span>
                    <div>
                      <div style={{ fontSize: 11.5, fontWeight: 700, lineHeight: 1.2 }}>{bn.title}</div>
                      {bn.subtitle && <div style={{ fontSize: 9.5, opacity: 0.85 }}>{bn.subtitle}</div>}
                    </div>
                  </div>
                </div>
);
            })}
          </div>
);
      }

      case 'brand_strip': {
        const brands = Array.isArray(props.brands)
          ? (props.brands as string[])
: ['Nordic', 'Kova', 'Aether', 'Loom', 'Solis'];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ fontWeight: 700, fontSize: 12 }}>{block.title}</div>
            <div style={{ display: 'flex', gap: 6, overflowX: 'auto', paddingBottom: 2 }}>
              {brands.map((br) => (
                <span
                  key={br}
                  style={{
                    padding: '6px 12px',
                    borderRadius: 999,
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    fontSize: 10.5,
                    fontWeight: 700,
                    letterSpacing: '0.03em',
                    whiteSpace: 'nowrap'
                  }}
                >
                  {br}
                </span>
))}
            </div>
          </div>
);
      }

      case 'reviews_carousel': {
        const rawReviews = Array.isArray(props.reviews)
          ? (props.reviews as Array<{ author: string; rating?: number; text?: string; quote?: string; verified?: boolean }>)
          : [];
        const isLiveMode = !demoMode && previewData.live;
        const canShowVerified = demoMode || Boolean(project.source.woo_store_api_ready);
        if (isLiveMode && rawReviews.length === 0) {
          return (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
              <div style={{ fontWeight: 700, fontSize: 12, fontFamily: headingFont, letterSpacing: headingTracking }}>{block.title}</div>
              <div
                style={{
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: radiusPx,
                  padding: 12,
                  fontSize: 11,
                  color: mutedText,
                  lineHeight: 1.45
                }}
              >
                {project.source.woo_store_api_ready
                  ? 'Published WooCommerce product reviews will appear here automatically.'
                  : 'Add custom testimonials in the Inspector to display customer quotes here.'}
              </div>
            </div>
          );
        }
        const reviews =
          rawReviews.length > 0
            ? rawReviews
            : [
                { author: 'Maya R.', rating: 5, text: 'Fast checkout and crisp native layout.', verified: true },
                { author: 'Daniel K.', rating: 5, text: 'Zero lag on older Android phones.', verified: true }
              ];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
            <div style={{ fontWeight: 700, fontSize: 12, fontFamily: headingFont, letterSpacing: headingTracking }}>{block.title}</div>
            <div style={{ display: 'flex', gap: 8, overflowX: 'auto', paddingBottom: 2 }}>
              {reviews.map((rev, idx) => (
                <div
                  key={idx}
                  style={{
                    width: 175,
                    flexShrink: 0,
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: radiusPx,
                    padding: 10,
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 5
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                    {Array.from({ length: rev.rating || 5 }).map((_, s) => (
                      <Star key={s} size={10} fill="#f59e0b" color="#f59e0b" />
                    ))}
                  </div>
                  <div style={{ fontSize: 10.5, color: mutedText, lineHeight: 1.35 }}>&ldquo;{rev.text || rev.quote || ''}&rdquo;</div>
                  <div style={{ fontSize: 9.5, fontWeight: 700 }}>
                    {rev.author} {canShowVerified && rev.verified === true ? '· Verified' : ''}
                  </div>
                </div>
              ))}
            </div>
          </div>
        );
      }

      case 'video_spotlight': {
        const customPoster = typeof props.image_url === 'string' && props.image_url.startsWith('http') ? props.image_url: '';
        const poster = customPoster || resolveHeroPhoto(project.starter_kit);
        const videoUrl = typeof props.video_url === 'string' ? props.video_url.trim(): '';
        const rawSubtitle = typeof props.subtitle === 'string' ? props.subtitle.trim() : '';
        const displaySubtitle =
          videoUrl && (!rawSubtitle || /^paste your youtube or vimeo link$/i.test(rawSubtitle))
            ? 'Watch product walkthrough'
            : rawSubtitle || (videoUrl ? 'Watch product walkthrough' : 'Paste your YouTube or Vimeo link');
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ fontWeight: 700, fontSize: 12, fontFamily: headingFont, letterSpacing: headingTracking }}>{block.title}</div>
            <div
              style={{
                position: 'relative',
                height: 128,
                borderRadius: radiusPx,
                clipPath: `inset(0 round ${radiusPx}px)`,
                overflow: 'hidden',
                border: `1px solid ${borderCol}`
              }}
            >
              <img src={poster} alt={block.title} style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block', borderRadius: Math.max(0, radiusPx - 1) }} />
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  background: 'rgba(8, 12, 20, 0.44)',
                  borderRadius: Math.max(0, radiusPx - 1),
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  justifyContent: 'center',
                  gap: 6,
                  color: '#fff'
                }}
              >
                <div
                  style={{
                    width: 38,
                    height: 38,
                    borderRadius: 999,
                    background: videoUrl ? accent: 'rgba(148,163,184,0.7)',
                    display: 'grid',
                    placeItems: 'center',
                    boxShadow: '0 6px 18px rgba(0,0,0,0.4)'
                  }}
                >
                  <Play size={16} fill="#fff" color="#fff" />
                </div>
                <span style={{ fontSize: 10.5, fontWeight: 600 }}>
                  {displaySubtitle} · {(props.duration as string) || '1:45'}
                </span>
              </div>
            </div>
          </div>
);
      }

      case 'trust_strip': {
        const items = Array.isArray(props.items)
          ? (props.items as Array<{ icon?: string; label: string; sub?: string }>)
: [
              { icon: 'truck', label: 'Free Shipping', sub: 'Over $75' },
              { icon: 'shield', label: '30-Day Returns', sub: 'Hassle-free' },
              { icon: 'clock', label: 'Support 9–6', sub: 'Live chat' }
            ];
        return (
          <div
            style={{
              display: 'grid',
              gridTemplateColumns: `repeat(${Math.min(3, Math.max(1, items.length))}, 1fr)`,
              gap: 6,
              background: cardBg,
              border: `1px solid ${borderCol}`,
              borderRadius: radiusPx,
              padding: '9px 8px'
            }}
          >
            {items.slice(0, 3).map((it, idx) => (
              <div key={idx} style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', textAlign: 'center', gap: 3 }}>
                {it.icon === 'shield' ? (
                  <ShieldCheck size={14} color={accent} />
): it.icon === 'clock' ? (
                  <Clock size={14} color={accent} />
): (
                  <Truck size={14} color={accent} />
)}
                <div style={{ fontSize: 10, fontWeight: 700 }}>{it.label}</div>
                {it.sub && <div style={{ fontSize: 9, color: mutedText }}>{it.sub}</div>}
              </div>
))}
          </div>
);
      }

      case 'spacer_divider': {
        const sz = (props.size as string) || 'md';
        const pad = sz === 'sm' ? 6: sz === 'lg' ? 18: 12;
        const showLine = props.show_divider !== false;
        return (
          <div style={{ padding: `${pad}px 2px` }}>
            {showLine && <div style={{ height: 1, background: borderCol }} />}
          </div>
);
      }

      case 'web_embed':
        return (
          <div style={{ background: cardBg, border: `1px dashed ${borderCol}`, borderRadius: radiusPx, padding: 12 }}>
            <div style={{ fontSize: 9.5, fontWeight: 700, color: accent, letterSpacing: '0.05em' }}>CLEAN WEB PAGE</div>
            <div style={{ fontWeight: 600, fontSize: 12.5, marginTop: 3 }}>{block.title}</div>
            <div style={{ fontSize: 10.5, color: mutedText, marginTop: 3 }}>
              Renders <code>{(props.path as string) || '/about'}</code> without WordPress header/footer chrome.
            </div>
          </div>
);

      default:
        return (
          <div style={{ background: cardBg, border: `1px solid ${borderCol}`, borderRadius: radiusPx, padding: 12 }}>
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>{block.title}</div>
            {typeof props.body === 'string' && <p style={{ fontSize: 11, color: mutedText, marginTop: 4 }}>{props.body}</p>}
          </div>
);
    }
  };

  const hasValidSupportFab = (() => {
    const phoneOk = (v?: string) => {
      const s = (v || '').trim();
      return Boolean(s && /^[+\d\s().-]{7,20}$/.test(s) && s.replace(/\D/g, '').length >= 7);
    };
    const emailOk = (v?: string) => {
      const s = (v || '').trim();
      return Boolean(s && /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(s) && !/[<>'"`]/.test(s));
    };
    return (
      phoneOk(project.publish.support_whatsapp) ||
      phoneOk(project.publish.support_phone) ||
      emailOk(project.publish.support_email)
    );
  })();

  const bezelRadius = device.cornerRadius + 8;
  const innerRingRadius = device.cornerRadius + 2;

  return (
    <div
      ref={stageRef}
      className={`canvas-stage ${zoomMode === '100' ? 'zoom-100': ''}`}
      onClick={() => {
        if (!playMode) onSelectBlock(null);
        if (pickerOpen) setPickerOpen(false);
      }}
    >
      {/* Ambient Mint-Cyan radial spotlight directly behind floating phone */}
      <div className="phone-spotlight" />

      {/* Top HUD Pills (well away from phone bezel) */}
      <button
        className="canvas-hud-left"
        onClick={(e) => {
          e.stopPropagation();
          onToggleDemoMode(!demoMode);
        }}
        title="Click to toggle Live WordPress vs. Sample Data"
      >
        <span className={`status-dot ${demoMode || !previewData.live ? 'muted': ''}`} />
        <span>{demoMode || !previewData.live ? 'Sample Data': previewData.source_label}</span>
        <span style={{ opacity: 0.4 }}>·</span>
        <span style={{ color: 'var(--text)', fontWeight: 600 }}>{screen.title}</span>
        {screen.locked && <Lock size={10} color="var(--warn)" />}
      </button>

      {/* Top-Right Viewport Readout + Clickable Fit / 100% Zoom Toggle HUD */}
      <div className="canvas-hud-right" onClick={(e) => e.stopPropagation()}>
        <span className="hud-device-readout">
          <span style={{ color: 'var(--text)', fontWeight: 600 }}>{device.shortLabel}</span>
          <span style={{ opacity: 0.4 }}>·</span>
          <span className="mono">
            {device.width}×{device.height} {device.unit}
          </span>
        </span>
        <span className="hud-sep" />
        <button
          className="hud-zoom-toggle"
          onClick={() => setZoomMode((m) => (m === 'fit' ? '100': 'fit'))}
          title="Toggle Auto-Fit vs. 100% 1:1 logical pixel scale"
        >
          {zoomMode === 'fit' ? `Fit (${fitPct}%)`: '100%'}
        </button>
      </div>

      {/* Auto-Fit CSS Transform Scaled Real-Viewport Hardware Container */}
      <div
        className="phone-scale-box"
        style={{
          width: Math.round(outerW * activeScale),
          height: Math.round(outerH * activeScale)
        }}
      >
        <div
          className="phone-hardware-wrap"
          style={{
            width: outerW,
            height: outerH,
            transform: `scale(${activeScale})`,
            transformOrigin: 'top left'
          }}
        >
          {device.frameStyle !== 'tablet-fold' && (
            <>
              <div className="phone-side-btn vol-up" />
              <div className="phone-side-btn vol-down" />
              <div className="phone-side-btn power" />
            </>
)}

          <div
            className={`phone-bezel frame-${device.frameStyle}`}
            id="press2app-phone-frame"
            style={{
              width: outerW,
              height: outerH,
              borderRadius: bezelRadius
            }}
            onClick={(e) => e.stopPropagation()}
          >
            <div className="phone-inner-ring" style={{ borderRadius: innerRingRadius }}>
              <div
                className={`phone-screen ${phoneDark ? 'phone-dark': ''}`}
                style={{
                  width: device.width,
                  height: device.height,
                  borderRadius: device.cornerRadius
                }}
              >
                <div
                  className="phone-statusbar"
                  style={{
                    height: device.frameStyle === 'ios-island' ? 38: device.frameStyle === 'tablet-fold' ? 28: 32,
                    padding: device.frameStyle === 'tablet-fold' ? '4px 22px 0': '4px 18px 0'
                  }}
                >
                  <span>9:41</span>
                  {device.frameStyle === 'ios-island' && (
                    <div className="phone-island">
                      <div className="phone-island-lens" />
                    </div>
)}
                  {device.frameStyle === 'android-punch' && (
                    <div className="phone-punchhole">
                      <div className="phone-punchhole-lens" />
                    </div>
)}
                  {device.frameStyle === 'tablet-fold' && <div className="phone-tablet-cam" />}
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                    {demoMode ? <WifiOff size={11} />: <Wifi size={11} />}
                    <span>100%</span>
                  </span>
                </div>

                <div
                  className="phone-scroll"
                  style={{
                    padding: isWideViewport
                      ? `12px 22px ${hasValidSupportFab ? 68 : 20}px`
                      : isCompact360
                        ? `8px 11px ${hasValidSupportFab ? 64 : 16}px`
                        : `10px 14px ${hasValidSupportFab ? 64 : 16}px`,
                    gap: isWideViewport ? 14: 11
                  }}
                >
                  {(() => {
                    const visibleBlocks = screen.blocks.filter((b) => b.visible);
                    return visibleBlocks.map((block, idx) => {
                      const isSelected = !playMode && selectedBlockId === block.id;
                      const presetStyle: React.CSSProperties | undefined =
                        block.style_preset === 'elevated'
                          ? { boxShadow: phoneDark ? '0 6px 18px rgba(0,0,0,0.45)': '0 6px 16px rgba(15,23,42,0.08)', borderRadius: radiusPx }
: block.style_preset === 'editorial'
                            ? { paddingTop: 2, paddingBottom: 2, letterSpacing: '-0.01em' }
: block.style_preset === 'compact'
                              ? { marginTop: -3, marginBottom: -3 }
: undefined;
                      return (
                        <div
                          key={block.id}
                          className={`phone-block-wrap ${!playMode ? 'editable': ''} ${isSelected ? 'selected': ''}`}
                          style={presetStyle}
                          onClick={(e) => {
                            e.stopPropagation();
                            triggerAction(block);
                          }}
                        >
                          {isSelected && (
                            <>
                              <span className="block-selected-tag">
                                {BLOCK_TYPE_NAMES[block.type] || block.type}
                              </span>
                              <div className="block-microbar" onClick={(e) => e.stopPropagation()}>
                                {block.locked && <Lock size={10} color="#f59e0b" style={{ marginRight: 2 }} />}
                                <button onClick={() => onMoveBlock(block.id, -1)} title="Move up" aria-label="Move block up" disabled={idx === 0}>
                                  <ArrowUp size={11} />
                                </button>
                                <button
                                  onClick={() => onMoveBlock(block.id, 1)}
                                  title="Move down"
                                  aria-label="Move block down"
                                  disabled={idx === visibleBlocks.length - 1}
                                >
                                  <ArrowDown size={11} />
                                </button>
                                <button onClick={() => onDuplicateBlock(block.id)} title="Duplicate" aria-label="Duplicate block">
                                  <Copy size={11} />
                                </button>
                                <button onClick={() => onDeleteBlock(block.id)} title="Delete" aria-label="Delete block">
                                  <Trash2 size={11} />
                                </button>
                              </div>
                            </>
)}
                          {renderBlockContent(block)}
                        </div>
);
                    });
                  })()}

                  {screen.blocks.filter((b) => b.visible).length === 0 && (
                    <div style={{ textAlign: 'center', padding: '44px 16px', color: mutedText, fontSize: 12 }}>
                      Empty screen — click <strong>Add Block</strong> on the left sheet.
                    </div>
)}
                </div>

                {/* Optional Floating Support / WhatsApp FAB Preview */}
                {hasValidSupportFab && (
                  <button
                    type="button"
                    aria-label="Contact support"
                    onClick={(e) => {
                      e.stopPropagation();
                      notify('Support FAB opens WhatsApp / Call / Email sheet in exported mobile app.');
                    }}
                    style={{
                      position: 'absolute',
                      right: 12,
                      bottom: 78,
                      width: 38,
                      height: 38,
                      borderRadius: 999,
                      border: 'none',
                      background: '#16a34a',
                      color: '#ffffff',
                      display: 'grid',
                      placeItems: 'center',
                      boxShadow: '0 6px 16px rgba(22, 163, 74, 0.42)',
                      cursor: 'pointer',
                      zIndex: 6
                    }}
                  >
                    <MessageCircle size={17} />
                  </button>
)}

                {(() => {
                  const tabStyle = project.theme.tab_bar_style || 'standard';
                  const cartCount = Object.values(cart).reduce((a, b) => a + b, 0);
                  const tabBarBg = phoneDark ? '#0F141D' : '#FFFFFF';
                  const tabBarBorder = phoneDark ? 'rgba(255,255,255,0.09)' : 'rgba(15,23,42,0.08)';
                  const tabInactive = phoneDark ? '#94A3B8' : '#64748B';
                  const tabActive = phoneDark ? (project.theme.dark_hex || primary) : primary;
                  return (
                    <div
                      className="phone-tabbar"
                      style={{
                        background: tabBarBg,
                        borderTopColor: tabBarBorder,
                        ...(tabStyle === 'floating_pill'
                          ? {
                              margin: '0 10px 6px',
                              borderRadius: 999,
                              height: 48,
                              border: `1px solid ${tabBarBorder}`,
                              boxShadow: phoneDark ? '0 8px 20px rgba(0,0,0,0.45)' : '0 6px 18px rgba(0,0,0,0.12)'
                            }
                          : {})
                      }}
                    >
                      {project.bottom_tabs.map((tab) => {
                        const active = screen.id === tab.screen_id;
                        const isCartTab = tab.screen_id === 'cart' || tab.icon === 'shopping-cart';
                        return (
                          <button
                            key={tab.screen_id}
                            className="phone-tab"
                            style={{
                              color: active ? tabActive : tabInactive,
                              position: 'relative',
                              borderTop: tabStyle === 'top_line' ? `2px solid ${active ? tabActive : 'transparent'}` : undefined,
                              paddingTop: tabStyle === 'top_line' ? 5 : 4
                            }}
                            onClick={() => onSelectScreen(tab.screen_id)}
                          >
                            <span style={{ position: 'relative', display: 'inline-flex' }}>
                              <TabIcon name={tab.icon} size={16} />
                              {isCartTab && cartCount > 0 && (
                                <span
                                  style={{
                                    position: 'absolute',
                                    top: -4,
                                    right: -7,
                                    minWidth: 14,
                                    height: 14,
                                    padding: '0 3px',
                                    borderRadius: 999,
                                    background: '#dc2626',
                                    color: '#ffffff',
                                    fontSize: 8.5,
                                    fontWeight: 700,
                                    display: 'grid',
                                    placeItems: 'center'
                                  }}
                                >
                                  {cartCount > 99 ? '99+': cartCount}
                                </span>
)}
                            </span>
                            <span>{tab.label}</span>
                          </button>
);
                      })}
                    </div>
);
                })()}

                {/* Native Gesture Home Indicator */}
                <div className="phone-home-indicator-wrap">
                  <div
                    className={`phone-home-indicator ${device.frameStyle === 'android-punch' ? 'android-pill': device.frameStyle === 'tablet-fold' ? 'tablet-pill': ''}`}
                  />
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Searchable 14-Model + Custom Device Popover Picker */}
      {pickerOpen && (
        <div
          className="device-popover glass-panel"
          role="dialog"
          aria-label="Device viewport picker"
          onClick={(e) => e.stopPropagation()}
        >
          <div className="device-popover-header">
            <div className="device-search-wrap">
              <Search size={12} color="var(--text-soft)" />
              <input
                className="device-search-input"
                aria-label="Filter device models"
                placeholder={`Filter ${devices.length} real models...`}
                value={deviceFilter}
                onChange={(e) => setDeviceFilter(e.target.value)}
                autoFocus
              />
              {deviceFilter && (
                <button
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 18, height: 18 }}
                  onClick={() => setDeviceFilter('')}
                  aria-label="Clear device filter"
                >
                  <X size={11} />
                </button>
)}
            </div>
            <div className="device-group-tabs">
              {(
                [
                  { id: 'all', label: `All (${devices.length})` },
                  { id: 'android', label: 'Android' },
                  { id: 'apple', label: 'Apple' },
                  { id: 'tablet', label: 'Tablet' },
                  { id: 'custom', label: customCount > 0 ? `Custom (${customCount})`: 'Custom' }
                ] as const
).map((tab) => (
                <button
                  key={tab.id}
                  className={`device-tab-btn ${deviceGroupTab === tab.id ? 'active': ''}`}
                  onClick={() => setDeviceGroupTab(tab.id)}
                >
                  {tab.label}
                </button>
))}
            </div>
          </div>

          <div className="device-list" role="listbox" aria-label="Device viewports">
            {filteredDevices.length === 0 ? (
              <div style={{ padding: '18px 12px', textAlign: 'center', fontSize: 11.5, color: 'var(--text-soft)' }}>
                {deviceGroupTab === 'custom'
                  ? 'No custom devices yet — click "+ Add Custom Device" below.'
: 'No device models match that filter.'}
              </div>
): (
              filteredDevices.map((d) => {
                const isActive = d.id === device.id;
                return (
                  <div
                    key={d.id}
                    className={`device-row ${isActive ? 'active': ''}`}
                    role="option"
                    aria-selected={isActive}
                    tabIndex={0}
                    onClick={() => {
                      onSelectDevice(d.id);
                      setPickerOpen(false);
                      deviceTriggerRef.current?.focus();
                    }}
                    onKeyDown={(e) => {
                      if (e.target !== e.currentTarget) return;
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        onSelectDevice(d.id);
                        setPickerOpen(false);
                        deviceTriggerRef.current?.focus();
                      }
                    }}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0, flex: 1 }}>
                      <span className="device-row-icon">
                        {d.frameStyle === 'tablet-fold' ? <Tablet size={13} />: <Smartphone size={13} />}
                      </span>
                      <div style={{ minWidth: 0, flex: 1 }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
                          <span className="device-row-label">{d.label}</span>
                          {d.tagline && (
                            <span className="device-row-tag">{d.tagline}</span>
)}
                        </div>
                        <div className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                          {d.width} × {d.height} {d.unit} · {d.dpr}
                        </div>
                      </div>
                    </div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                      {isActive && <Check size={13} color="var(--accent)" />}
                      {d.custom && (
                        <button
                          className="device-delete-btn"
                          title={`Remove ${d.label}`}
                          aria-label={`Remove ${d.label}`}
                          onClick={(e) => {
                            e.stopPropagation();
                            onDeleteCustomDevice(d.id);
                          }}
                        >
                          <X size={11} />
                        </button>
)}
                    </div>
                  </div>
);
              })
)}
          </div>

          {/* Inline "+ Add Custom Device" 4-Field Builder */}
          <div className="device-popover-footer">
            {!customFormOpen ? (
              <button
                className="btn btn-sm"
                style={{ width: '100%' }}
                onClick={() => {
                  setCustomFormOpen(true);
                  setCustomErr('');
                }}
              >
                <Plus size={12} />
                <span>Add Custom Device</span>
              </button>
): (
              <form className="custom-device-form" onSubmit={handleSaveCustomDevice}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                  <span className="micro-heading">New Custom Device</span>
                  <button
                    type="button"
                    className="btn btn-ghost btn-icon-sm"
                    style={{ width: 20, height: 20 }}
                    onClick={() => setCustomFormOpen(false)}
                    aria-label="Close custom device form"
                  >
                    <X size={11} />
                  </button>
                </div>
                <input
                  className="input"
                  aria-label="Custom device name"
                  maxLength={48}
                  style={{ height: 28, fontSize: 11.5 }}
                  placeholder="Model name (e.g. Motorola Edge 60)"
                  value={customName}
                  onChange={(e) => setCustomName(e.target.value)}
                  autoFocus
                />
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
                  <input
                    className="input mono"
                    aria-label="Device viewport width"
                    style={{ height: 28, fontSize: 11.5 }}
                    type="number"
                    min={280}
                    max={1200}
                    placeholder="Width (280–1200)"
                    value={customWidth}
                    onChange={(e) => setCustomWidth(e.target.value)}
                  />
                  <input
                    className="input mono"
                    aria-label="Device viewport height"
                    style={{ height: 28, fontSize: 11.5 }}
                    type="number"
                    min={480}
                    max={1600}
                    placeholder="Height (480–1600)"
                    value={customHeight}
                    onChange={(e) => setCustomHeight(e.target.value)}
                  />
                </div>
                <div className="custom-style-pills">
                  {(['android-punch', 'ios-island', 'classic', 'tablet-fold'] as DeviceFrameStyle[]).map((st) => (
                    <button
                      key={st}
                      type="button"
                      className={`device-tab-btn ${customStyle === st ? 'active': ''}`}
                      onClick={() => setCustomStyle(st)}
                    >
                      {FRAME_STYLE_LABELS[st]}
                    </button>
))}
                </div>
                {customErr && <div style={{ fontSize: 10.5, color: 'var(--danger)' }}>{customErr}</div>}
                <button className="btn btn-soft btn-sm" type="submit" style={{ width: '100%' }}>
                  Save Device
                </button>
              </form>
)}
          </div>
        </div>
)}

      {/* Floating Frosted Bottom Canvas Capsule Dock */}
      <div className="canvas-dock" onClick={(e) => e.stopPropagation()}>
        <div className="dock-seg">
          <button className={`dock-btn ${!playMode ? 'active': ''}`} onClick={() => onTogglePlayMode(false)}>
            <MousePointerClick size={12} />
            <span>Edit</span>
          </button>
          <button className={`dock-btn ${playMode ? 'active': ''}`} onClick={() => onTogglePlayMode(true)}>
            <Play size={12} />
            <span>Play</span>
          </button>
        </div>

        <div className="dock-divider" />

        <div className="dock-seg">
          <button
            className={`dock-btn ${!demoMode ? 'active': ''}`}
            onClick={() => onToggleDemoMode(false)}
            title="Live WordPress data"
          >
            <span>Live</span>
          </button>
          <button
            className={`dock-btn ${demoMode ? 'active': ''}`}
            onClick={() => onToggleDemoMode(true)}
            title="Offline demo data"
          >
            <span>Demo</span>
          </button>
        </div>

        <div className="dock-divider" />

        <button
          className="dock-btn"
          onClick={onTogglePhoneDark}
          title="Toggle phone preview Light / Dark"
          aria-label={phoneDark ? 'Switch phone preview to Light mode': 'Switch phone preview to Dark mode'}
        >
          {phoneDark ? <Sun size={13} />: <Moon size={13} />}
        </button>

        <button
          ref={deviceTriggerRef}
          className={`dock-btn ${pickerOpen ? 'active': ''}`}
          onClick={() => setPickerOpen((v) => !v)}
          aria-haspopup="dialog"
          aria-expanded={pickerOpen}
          title="Switch 2026 Android, Apple, Tablet or Custom device viewport"
        >
          {device.frameStyle === 'tablet-fold' ? <Tablet size={12} />: <Smartphone size={12} />}
          <span>{device.shortLabel}</span>
          <ChevronUp size={11} style={{ opacity: 0.7, transform: pickerOpen ? 'rotate(180deg)': 'none', transition: 'transform 0.14s' }} />
        </button>

        <div className="dock-divider" />

        <button className="dock-btn" onClick={onOpenQRModal} title="Preview on real iPhone / Android via Expo Go QR">
          <QrCode size={12} />
          <span>QR</span>
        </button>

        <button
          className="dock-btn"
          onClick={onCaptureScreenshot}
          title="Export 2026 Store Asset Pack (1320×2868, 1080×1920, 1024×500)"
          aria-label="Export store screenshot pack"
        >
          <Camera size={13} />
        </button>
      </div>
    </div>
);
};
