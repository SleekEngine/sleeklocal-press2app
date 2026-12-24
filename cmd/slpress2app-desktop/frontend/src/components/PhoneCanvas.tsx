import React, { Suspense, useEffect, useMemo, useRef, useState } from 'react';
import {
  ArrowDown,
  ArrowLeft,
  ArrowRight,
  ArrowUp,
  Bookmark,
  Check,
  ChevronRight,
  Copy,
  Heart,
  Lock,
  MessageCircle,
  Moon,
  Share2,
  ShoppingBag,
  Sun,
  Tag,
  Trash2,
  User,
  Wifi,
  WifiOff,
  X
} from 'lucide-react';
import type { Block } from '../types';
import {
  BLOCK_TYPE_NAMES,
  type PhoneBlockRenderContext,
  type PhoneCanvasProps
} from './phone/phoneTypes';
import { renderCommerceBlock } from './phone/PhoneCommerceBlocks';
import { renderBusinessBlock } from './phone/PhoneBusinessBlocks';
import { renderContentBlock } from './phone/PhoneContentBlocks';
import { DesignBottomDock } from './design/DesignBottomDock';
import { NavGlyph } from './design/NavIconPicker';
import { ToggleSwitch } from './StudioControls';
import { resolveDrawerItems, normalizeSystemScreens } from '../utils/systemScreens';
import { computeMonogram } from '../utils/projectNaming';
import { resolveLogoImageUrl } from '../utils/studioPhotos';
import {
  buildAccentFill,
  contrastRatio,
  deepenBrandSurfaceForWhite,
  deriveDarkHex,
  getDensityTokens,
  getSurfaceMoodPalette,
  pickContrastInk,
  resolveBlockSpacing,
  resolveBlockVisualStyle
} from '../utils/themeColor';

const DETAIL_BLOCK_TYPES = new Set(['product_detail', 'post_detail', 'search_bar', 'profile_card']);
const PhoneDetailBlockView = React.lazy(() =>
  import('./phone/PhoneDetailViews').then((m) => ({ default: m.PhoneDetailBlockView }))
);

const PhoneSystemScreenPreview = React.lazy(() =>
  import('./phone/PhoneSystemScreenPreview').then((m) => ({ default: m.PhoneSystemScreenPreview }))
);

const TabIcon: React.FC<{ name: string; size?: number }> = ({ name, size = 16 }) => (
  <NavGlyph name={name} size={size} />
);

type SharedIOHandle = {
  observe: (el: Element, cb: (intersecting: boolean) => void) => () => void;
  disconnect: () => void;
};

function createSharedPhoneIO(getRoot: () => Element | null): SharedIOHandle {
  const callbacks = new Map<Element, (intersecting: boolean) => void>();
  let io: IntersectionObserver | null = null;
  const ensure = () => {
    if (io || typeof IntersectionObserver === 'undefined') return io;
    io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          const cb = callbacks.get(entry.target);
          if (cb) cb(entry.isIntersecting);
        }
      },
      { root: getRoot(), rootMargin: '40px 0px', threshold: 0.01 }
    );
    return io;
  };
  return {
    observe(el, cb) {
      const inst = ensure();
      if (!inst) {
        cb(true);
        return () => {};
      }
      callbacks.set(el, cb);
      inst.observe(el);
      return () => {
        callbacks.delete(el);
        inst.unobserve(el);
      };
    },
    disconnect() {
      callbacks.clear();
      if (io) {
        io.disconnect();
        io = null;
      }
    }
  };
}

function estimateBlockHeight(type: string): number {
  switch (type) {
    case 'announcement_bar':
      return 36;
    case 'header':
      return 56;
    case 'stories_bar':
      return 84;
    case 'category_strip':
      return 58;
    case 'category_grid':
      return 210;
    case 'image_gallery':
      return 220;
    case 'menu_list':
      return 240;
    case 'newsletter_card':
      return 120;
    case 'order_status_card':
      return 64;
    case 'before_after':
      return 216;
    case 'flash_sale_countdown':
      return 92;
    case 'stats_counter':
      return 96;
    case 'hero_slider':
      return 196;
    case 'bento_grid':
      return 236;
    case 'pricing_tiers':
      return 260;
    case 'schedule_timeline':
      return 268;
    case 'booking_slots':
      return 224;
    case 'team_grid':
      return 220;
    case 'product_grid':
      return 340;
    case 'posts_feed':
      return 260;
    case 'video_spotlight':
      return 210;
    default:
      return 160;
  }
}

const LazyPhoneBlock: React.FC<{
  sharedIORef: React.RefObject<SharedIOHandle | null>;
  eager: boolean;
  forceMount: boolean;
  estimatedHeight: number;
  borderCol: string;
  subtleBg: string;
  radiusPx: number;
  render: () => React.ReactNode;
}> = ({ sharedIORef, eager, forceMount, estimatedHeight, borderCol, subtleBg, radiusPx, render }) => {
  const hostRef = useRef<HTMLDivElement | null>(null);
  const lastHeightRef = useRef<number>(estimatedHeight);
  const [inView, setInView] = useState(eager || forceMount);

  useEffect(() => {
    if (eager || forceMount) {
      setInView(true);
      return;
    }
    const el = hostRef.current;
    const handle = sharedIORef.current;
    if (!el || !handle) {
      setInView(true);
      return;
    }
    return handle.observe(el, (intersecting) => {
      if (intersecting) {
        setInView(true);
      } else {
        const h = el.getBoundingClientRect().height;
        if (h > 32) lastHeightRef.current = Math.round(h);
        setInView(false);
      }
    });
  }, [eager, forceMount, sharedIORef]);

  if (eager) {
    return <>{render()}</>;
  }
  const placeholderH = lastHeightRef.current;
  return (
    <div ref={hostRef} style={{ minHeight: inView ? undefined : placeholderH }}>
      {inView ? (
        render()
      ) : (
        <div
          aria-hidden="true"
          style={{
            height: placeholderH,
            borderRadius: radiusPx,
            background: subtleBg,
            border: `1px solid ${borderCol}`,
            opacity: 0.45
          }}
        />
      )}
    </div>
  );
};

export const PhoneCanvas: React.FC<PhoneCanvasProps> = React.memo(({
  project,
  screen,
  activeSystemScreen = null,
  systemSubState,
  onChangeSystemSubState,
  onCloseSystemScreen,
  drawerOpen = false,
  onSetDrawerOpen,
  customIconDataUrl,
  selectedBlockId,
  previewData,
  projectMediaMap = {},
  previewLoading = false,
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
  onGoConnect,
  onMoveBlock,
  onDuplicateBlock,
  onDeleteBlock,
  nextStepGuide,
  onDismissNextStepGuide,
  notify
}) => {
  const [cart, setCart] = useState<Record<string, number>>({});
  const [recentlyAdded, setRecentlyAdded] = useState<Record<string, boolean>>({});
  const addedTimersRef = useRef<Record<string, number>>({});
  const [cartTouched, setCartTouched] = useState(false);
  const [cartCoupon, setCartCoupon] = useState('');
  const [cartCouponApplied, setCartCouponApplied] = useState(false);

  const clearAddedTimers = () => {
    Object.values(addedTimersRef.current).forEach((id) => window.clearTimeout(id));
    addedTimersRef.current = {};
  };

  useEffect(() => {
    return () => {
      clearAddedTimers();
    };
  }, []);

  useEffect(() => {
    clearAddedTimers();
    setCart({});
    setRecentlyAdded({});
    setCartTouched(false);
    setCartCoupon('');
    setCartCouponApplied(false);
    setWishlisted({});
    setActiveCategory('All');
    setSearchQuery('');
    setActiveProductId(null);
    setActivePostId(null);
    setOosNotifyOpen(false);
    setOosSent(false);
    setSupportSheetOpen(false);
    setActiveStoryIdx(null);
  }, [project.slug]);
  const [activeCategory, setActiveCategory] = useState<string>('All');
  const [searchQuery, setSearchQuery] = useState('');
  const [activeProductId, setActiveProductId] = useState<string | null>(null);
  const [activePostId, setActivePostId] = useState<string | null>(null);
  const [openFaq, setOpenFaq] = useState<number>(0);
  const [oosNotifyOpen, setOosNotifyOpen] = useState(false);
  const [oosEmail, setOosEmail] = useState('');
  const [oosSent, setOosSent] = useState(false);
  const [supportSheetOpen, setSupportSheetOpen] = useState(false);
  const [wishlisted, setWishlisted] = useState<Record<string, boolean>>({});
  const [selectedVariant, setSelectedVariant] = useState<string>('Obsidian');
  const [readerScale, setReaderScale] = useState<number>(1);
  const [ttsPlaying, setTtsPlaying] = useState<boolean>(false);
  const [ttsSpeed, setTtsSpeed] = useState<number>(1.0);
  const [activeStoryIdx, setActiveStoryIdx] = useState<number | null>(null);
  const [tabbedFeedTab, setTabbedFeedTab] = useState<Record<string, string>>({});
  const [pdpQty, setPdpQty] = useState<number>(1);
  const [pdpScrolledTitle, setPdpScrolledTitle] = useState<boolean>(false);
  const [postBookmarked, setPostBookmarked] = useState<Record<string, boolean>>({});
  const prevNonDetailScreenRef = useRef<string>('home');

  useEffect(() => {
    if (screen.id !== 'product_detail' && screen.id !== 'post_detail') {
      prevNonDetailScreenRef.current = screen.id;
    }
    setActiveStoryIdx(null);
    setPdpScrolledTitle(false);
    setPdpQty(1);
    setOosNotifyOpen(false);
    setOosSent(false);
    setSupportSheetOpen(false);
  }, [screen.id, project.slug, activeProductId, activePostId]);

  // 2026 Viewport Auto-Fit Scaling Engine + Device Picker state
  const stageRef = useRef<HTMLDivElement | null>(null);
  const phoneScrollRef = useRef<HTMLDivElement | null>(null);
  const sharedIO = useMemo(() => createSharedPhoneIO(() => phoneScrollRef.current), [project.slug, screen.id, activeSystemScreen]);
  const sharedIORef = useRef<SharedIOHandle | null>(sharedIO);
  sharedIORef.current = sharedIO;
  const deviceTriggerRef = useRef<HTMLButtonElement | null>(null);

  useEffect(() => {
    return () => {
      sharedIO.disconnect();
    };
  }, [sharedIO]);
  const [stageSize, setStageSize] = useState<{ w: number; h: number }>({ w: 920, h: 860 });
  const [zoomMode, setZoomMode] = useState<'fit' | '100'>('fit');
  const [pickerOpen, setPickerOpen] = useState<boolean>(initialPickerOpen);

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
  const availH = Math.max(360, stageSize.h - (playMode ? 156 : 124));
  const fitScale = Math.max(0.35, Math.min(1, availW / outerW, availH / outerH));
  const activeScale = zoomMode === 'fit' ? fitScale: 1;
  const fitPct = Math.round(fitScale * 100);
  const isWideViewport = device.width >= 600;
  const isCompact360 = device.width <= 368;

  // Escape dismisses active Story card or selected block cleanly; switching Play -> Edit resets Play overlays.
  useEffect(() => {
    if (!playMode) {
      if (activeStoryIdx !== null) setActiveStoryIdx(null);
      if (oosNotifyOpen) setOosNotifyOpen(false);
      if (supportSheetOpen) setSupportSheetOpen(false);
    }
  }, [playMode, activeStoryIdx, oosNotifyOpen, supportSheetOpen]);

  useEffect(() => {
    if (activeStoryIdx === null && (!selectedBlockId || playMode)) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        const tag = (document.activeElement as HTMLElement | null)?.tagName?.toLowerCase();
        if (tag === 'input' || tag === 'textarea' || tag === 'select') return;
        e.preventDefault();
        if (activeStoryIdx !== null) {
          setActiveStoryIdx(null);
          return;
        }
        if (selectedBlockId && !playMode) {
          onSelectBlock(null);
        }
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [activeStoryIdx, selectedBlockId, playMode, onSelectBlock]);

  // Auto-scroll newly added or selected block cleanly into view inside the phone preview.
  useEffect(() => {
    if (!selectedBlockId || !phoneScrollRef.current || activeSystemScreen) return;
    const targetEl = phoneScrollRef.current.querySelector(`[data-block-id="${CSS.escape(selectedBlockId)}"]`) as HTMLElement | null;
    targetEl?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
  }, [selectedBlockId, screen.id, screen.blocks.length, activeSystemScreen]);

  const effectivePhoneDark = phoneDark;
  const accentFill = buildAccentFill(project.theme, effectivePhoneDark);
  const surfacePalette = getSurfaceMoodPalette(project.theme.surface_mood, effectivePhoneDark);
  const densityTokens = getDensityTokens(project.theme.density);
  // Keep floating 4-action quick-bar buttons >= 24x24 CSS px even when phone scales down at 1020x660
  const toolbarScale = Math.max(1, Math.min(1.45, 0.85 / activeScale));

  const primary = accentFill.solidHex;
  const radiusPx = project.theme.radius === 'sharp' ? 6 : project.theme.radius === 'pill' ? 18 : 12;
  const cardBg = surfacePalette.cardBg;
  const subtleBg = surfacePalette.subtleBg;
  const borderCol = surfacePalette.cardBorder;
  const mutedText = surfacePalette.muted;
  const isSerif = project.theme.font_preset === 'Editorial Serif';
  const isGeometric = project.theme.font_preset === 'Geometric Sans';
  const headingFont = isSerif
    ? 'Georgia, Cambria, serif'
    : isGeometric
      ? "'Avenir Next', 'Century Gothic', 'Trebuchet MS', sans-serif"
      : 'inherit';
  const headingTracking = isSerif ? '-0.01em' : isGeometric ? '0.025em' : '-0.02em';

  const cartCount = useMemo(() => Object.values(cart).reduce((a, b) => a + b, 0), [cart]);

  const addToCart = (productId: string, name: string, quantity = 1) => {
    const qtyDelta = Math.max(1, Math.round(quantity));
    setCartTouched(true);
    setCart((prev) => ({...prev, [productId]: (prev[productId] || 0) + qtyDelta }));
    setRecentlyAdded((prev) => ({ ...prev, [productId]: true }));
    if (addedTimersRef.current[productId]) {
      window.clearTimeout(addedTimersRef.current[productId]);
    }
    addedTimersRef.current[productId] = window.setTimeout(() => {
      delete addedTimersRef.current[productId];
      setRecentlyAdded((prev) => {
        if (!prev[productId]) return prev;
        const next = { ...prev };
        delete next[productId];
        return next;
      });
    }, 1500);
    notify(qtyDelta > 1 ? `Added ${qtyDelta} × "${name}" to preview cart.` : `Added "${name}" to preview cart.`);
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
      const tgt = (act.target || '').trim();
      if (tgt.startsWith('tel:') || tgt.startsWith('mailto:') || tgt.startsWith('https://wa.me/')) {
        notify(`Opens ${tgt} in the phone's native app.`);
      } else {
        notify(`Opens ${tgt || '/checkout'} in-app.`);
      }
    }
  };


  const blockCtx: PhoneBlockRenderContext = {
    project,
    screen,
    previewData,
    projectMediaMap,
    customIconDataUrl,
    demoMode,
    playMode,
    phoneDark,
    device,
    isWideViewport,
    isCompact360,
    primary,
    accentBg: accentFill.background,
    accentInk: accentFill.ink,
    accentNeedsScrim: accentFill.needsScrim,
    accentScrimBg: accentFill.scrimBg,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    cardPad: densityTokens.cardPad,
    cardGap: densityTokens.cardGap,
    heroPad: densityTokens.heroPad,
    headingFont,
    headingTracking,
    cart,
    setCart,
    recentlyAdded,
    cartTouched,
    setCartTouched,
    cartCoupon,
    setCartCoupon,
    cartCouponApplied,
    setCartCouponApplied,
    cartCount,
    activeCategory,
    setActiveCategory,
    searchQuery,
    setSearchQuery,
    activeProductId,
    setActiveProductId,
    activePostId,
    setActivePostId,
    openFaq,
    setOpenFaq,
    wishlisted,
    setWishlisted,
    selectedVariant,
    setSelectedVariant,
    readerScale,
    setReaderScale,
    ttsPlaying,
    setTtsPlaying,
    ttsSpeed,
    setTtsSpeed,
    countdownTick: 0,
    activeStoryIdx,
    setActiveStoryIdx,
    tabbedFeedTab,
    setTabbedFeedTab,
    addToCart,
    triggerAction,
    onOpenDrawer: () => onSetDrawerOpen?.(true),
    onSelectScreen,
    notify
  };

  const renderBlockContent = (block: Block) => {
    const vs = resolveBlockVisualStyle(block.props?.style);
    const effCtx: PhoneBlockRenderContext = vs.hasCustom
      ? {
          ...blockCtx,
          ...(vs.radiusPx !== undefined ? { radiusPx: vs.radiusPx } : {}),
          ...(vs.fontFamily ? { headingFont: vs.fontFamily } : {}),
          ...(vs.bgColor ? { cardBg: vs.bgColor } : {}),
          ...(vs.textColor ? { mutedText: vs.textColor } : {})
        }
      : blockCtx;
    if (DETAIL_BLOCK_TYPES.has(block.type)) {
      return (
        <Suspense fallback={<div style={{ minHeight: 320 }} />}>
          <PhoneDetailBlockView block={block} ctx={effCtx} />
        </Suspense>
      );
    }
    const commerce = renderCommerceBlock(block, effCtx);
    if (commerce !== undefined) return commerce;
    const businessBlock = renderBusinessBlock(block, effCtx);
    if (businessBlock !== undefined) return businessBlock;
    return renderContentBlock(block, effCtx);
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
    const chatUrlOk = (v?: string) => {
      const s = (v || '').trim();
      return Boolean(s && /^https?:\/\/[^\s/$.?#].[^\s]*$/i.test(s) && !/[<>'"`]/.test(s));
    };
    return (
      phoneOk(project.publish.support_whatsapp) ||
      phoneOk(project.publish.support_phone) ||
      emailOk(project.publish.support_email) ||
      chatUrlOk(project.publish.support_chat_url)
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
      {/* Subtle ambient spotlight directly behind floating phone */}
      <div className="phone-spotlight" />

      {/* Auto-Fit / 100%-Zoom Inner Scroll Stage (keeps .canvas-topbar and .canvas-dock fixed) */}
      <div className="canvas-zoom-scroll">
      {activeSystemScreen &&
        activeSystemScreen !== 'splash' &&
        activeSystemScreen !== 'welcome' &&
        onChangeSystemSubState && (() => {
          const pills: Array<{ id: string; label: string; active: boolean; onClick: () => void }> =
            activeSystemScreen === 'auth'
              ? [
                  { id: 'login', label: 'Sign In', active: (systemSubState?.authTab || 'login') === 'login', onClick: () => onChangeSystemSubState({ authTab: 'login' }) },
                  { id: 'register', label: 'Sign Up', active: systemSubState?.authTab === 'register', onClick: () => onChangeSystemSubState({ authTab: 'register' }) },
                  { id: 'forgot', label: 'Reset', active: systemSubState?.authTab === 'forgot', onClick: () => onChangeSystemSubState({ authTab: 'forgot' }) }
                ]
              : activeSystemScreen === 'empty'
                ? [
                    { id: 'cart', label: 'Cart', active: (systemSubState?.emptyTab || 'cart') === 'cart', onClick: () => onChangeSystemSubState({ emptyTab: 'cart' }) },
                    { id: 'search', label: 'Search', active: systemSubState?.emptyTab === 'search', onClick: () => onChangeSystemSubState({ emptyTab: 'search' }) },
                    { id: 'orders', label: 'Orders', active: systemSubState?.emptyTab === 'orders', onClick: () => onChangeSystemSubState({ emptyTab: 'orders' }) },
                    { id: 'wishlist', label: 'Saved', active: systemSubState?.emptyTab === 'wishlist', onClick: () => onChangeSystemSubState({ emptyTab: 'wishlist' }) }
                  ]
                : activeSystemScreen === 'offline'
                  ? [
                      { id: 'offline', label: 'Offline', active: (systemSubState?.offlineTab || 'offline') === 'offline', onClick: () => onChangeSystemSubState({ offlineTab: 'offline' }) },
                      { id: 'not_found', label: '404', active: systemSubState?.offlineTab === 'not_found', onClick: () => onChangeSystemSubState({ offlineTab: 'not_found' }) }
                    ]
                  : [
                      { id: 'hub', label: 'Legal Hub', active: (systemSubState?.legalTab || 'hub') === 'hub', onClick: () => onChangeSystemSubState({ legalTab: 'hub' }) },
                      {
                        id: 'privacy',
                        label: 'Privacy',
                        active: Boolean(
                          systemSubState?.legalTab &&
                            systemSubState.legalTab !== 'hub' &&
                            systemSubState.legalTab !== 'gdpr' &&
                            systemSubState.legalTab !== 'age'
                        ),
                        onClick: () => onChangeSystemSubState({ legalTab: 'privacy' })
                      },
                      { id: 'gdpr', label: 'Cookies', active: systemSubState?.legalTab === 'gdpr', onClick: () => onChangeSystemSubState({ legalTab: 'gdpr' }) },
                      { id: 'age', label: '18+ Gate', active: systemSubState?.legalTab === 'age', onClick: () => onChangeSystemSubState({ legalTab: 'age' }) }
                    ];
          return (
            <div
              className="glass-panel"
              role="tablist"
              aria-label="Built-in screen preview mode"
              onClick={(e) => e.stopPropagation()}
              style={{
                marginBottom: 8,
                zIndex: 11,
                display: 'inline-flex',
                alignItems: 'center',
                gap: 3,
                padding: 3,
                borderRadius: 999,
                flexShrink: 0
              }}
            >
              {pills.map((p) => (
                <button
                  key={p.id}
                  type="button"
                  role="tab"
                  aria-selected={p.active}
                  className={`dock-btn ${p.active ? 'active' : ''}`}
                  style={{ height: 24, padding: '0 10px', borderRadius: 999, fontSize: 11 }}
                  onClick={p.onClick}
                >
                  {p.label}
                </button>
              ))}
            </div>
          );
        })()}
      {playMode && !activeSystemScreen && (
        <div
          style={{
            marginBottom: 8,
            zIndex: 11,
            display: 'inline-flex',
            alignItems: 'center',
            gap: 6,
            padding: '3px 10px',
            borderRadius: 999,
            background: 'var(--accent-soft)',
            border: '1px solid var(--accent-ring)',
            color: 'var(--accent-text)',
            fontSize: 10.5,
            fontWeight: 600,
            pointerEvents: 'none',
            whiteSpace: 'nowrap',
            flexShrink: 0
          }}
        >
          <span className="status-dot" />
          <span>Play Mode — Click phone to test app</span>
        </div>
      )}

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
                className={`phone-screen ${effectivePhoneDark ? 'phone-dark' : ''}`}
                style={(() => {
                  if (activeSystemScreen === 'splash') {
                    const sp = normalizeSystemScreens(project).splash;
                    const splashBgFill =
                      sp.bg_style === 'gradient'
                        ? `linear-gradient(135deg, ${sp.bg_hex}, ${sp.gradient_end_hex || primary})`
                        : sp.bg_hex;
                    return {
                      width: device.width,
                      height: device.height,
                      borderRadius: device.cornerRadius,
                      background: splashBgFill,
                      color: sp.variant === 'light' ? '#0F172A' : '#F8FAFC'
                    };
                  }
                  const revealOpen =
                    drawerOpen &&
                    !activeSystemScreen &&
                    project.theme.drawer_style === 'scale_reveal' &&
                    (project.theme.drawer_enabled ||
                      project.theme.navigation_mode === 'tabs_drawer' ||
                      project.theme.navigation_mode === 'drawer_only');
                  return {
                    width: device.width,
                    height: device.height,
                    borderRadius: device.cornerRadius,
                    background: revealOpen
                      ? effectivePhoneDark
                        ? '#060911'
                        : '#E8EFF9'
                      : surfacePalette.screenBg,
                    color: surfacePalette.text
                  };
                })()}
              >
                <div
                  className={`phone-screen-stage ${
                    drawerOpen &&
                    !activeSystemScreen &&
                    project.theme.drawer_style === 'scale_reveal' &&
                    (project.theme.drawer_enabled ||
                      project.theme.navigation_mode === 'tabs_drawer' ||
                      project.theme.navigation_mode === 'drawer_only')
                      ? project.theme.drawer_side === 'right'
                        ? 'is-scale-reveal-right'
                        : 'is-scale-reveal-left'
                      : ''
                  }`}
                  style={{
                    background: activeSystemScreen === 'splash' ? 'transparent' : surfacePalette.screenBg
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

                {(() => {
                  const pdpBlock = !activeSystemScreen
                    ? screen.blocks.find((b) => b.visible && b.type === 'product_detail')
                    : undefined;
                  const postBlock = !activeSystemScreen
                    ? screen.blocks.find((b) => b.visible && b.type === 'post_detail')
                    : undefined;
                  const isProductDetailScreen =
                    Boolean(pdpBlock) || (!activeSystemScreen && screen.id === 'product_detail');
                  const isPostDetailScreen =
                    !isProductDetailScreen && (Boolean(postBlock) || (!activeSystemScreen && screen.id === 'post_detail'));
                  const pdpProps = (pdpBlock?.props || {}) as Record<string, unknown>;
                  const pdpProduct =
                    previewData.products.find((p) => p.id === activeProductId) || previewData.products[0];
                  const activePost =
                    previewData.posts.find((p) => p.id === activePostId) || previewData.posts[0];
                  const pdpAccentFill = pdpBlock
                    ? buildAccentFill(project.theme, effectivePhoneDark, pdpBlock.accent)
                    : accentFill;
                  const pdpFav = pdpProduct ? Boolean(wishlisted[pdpProduct.id]) : false;
                  const postSaved = activePost ? Boolean(postBookmarked[activePost.id]) : false;
                  const pdpShowStepper = pdpProps.show_qty_stepper !== false;
                  const pdpShowBuyNow = pdpProps.show_buy_now !== false;
                  const pdpInCartQty = pdpProduct ? cart[pdpProduct.id] || 0 : 0;
                  const pdpJustAdded = pdpProduct ? Boolean(recentlyAdded[pdpProduct.id]) : false;
                  const resolveDetailBackTarget = (fallbackId: string) => {
                    const prev = prevNonDetailScreenRef.current;
                    if (prev && prev !== 'product_detail' && prev !== 'post_detail' && project.screens.some((s) => s.id === prev)) {
                      return prev;
                    }
                    if (project.screens.some((s) => s.id === fallbackId)) return fallbackId;
                    return project.screens[0]?.id || 'home';
                  };

                  return (
                    <>
                      {/* Sticky Top PDP Navigation Bar (matches native Stack header 1:1) */}
                      {isProductDetailScreen && pdpProduct && (
                        <div
                          style={{
                            height: 40,
                            flexShrink: 0,
                            padding: '0 10px',
                            display: 'flex',
                            alignItems: 'center',
                            justifyContent: 'space-between',
                            gap: 6,
                            background: surfacePalette.screenBg,
                            borderBottom: pdpScrolledTitle ? `1px solid ${borderCol}` : '1px solid transparent',
                            zIndex: 8
                          }}
                        >
                          <button
                            type="button"
                            aria-label="Go back"
                            onClick={(e) => {
                              e.stopPropagation();
                              if (!playMode) return;
                              onSelectScreen(resolveDetailBackTarget('shop'));
                            }}
                            style={{
                              width: 28,
                              height: 28,
                              borderRadius: 999,
                              border: 'none',
                              background: subtleBg,
                              color: surfacePalette.text,
                              display: 'grid',
                              placeItems: 'center',
                              cursor: playMode ? 'pointer' : 'default',
                              flexShrink: 0
                            }}
                          >
                            <ArrowLeft size={14} />
                          </button>

                          <div
                            style={{
                              flex: 1,
                              minWidth: 0,
                              textAlign: 'center',
                              fontSize: 11.5,
                              fontWeight: 700,
                              color: surfacePalette.text,
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                              whiteSpace: 'nowrap',
                              opacity: pdpScrolledTitle ? 1 : 0,
                              transition: 'opacity 0.16s ease'
                            }}
                          >
                            {pdpProduct.name}
                          </div>

                          <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                            <button
                              type="button"
                              aria-label={pdpFav ? 'Remove from wishlist' : 'Save to wishlist'}
                              onClick={(e) => {
                                e.stopPropagation();
                                if (!playMode) return;
                                setWishlisted((prev) => ({ ...prev, [pdpProduct.id]: !prev[pdpProduct.id] }));
                                notify(pdpFav ? `Removed ${pdpProduct.name} from wishlist.` : `Saved ${pdpProduct.name} to wishlist.`);
                              }}
                              style={{
                                width: 28,
                                height: 28,
                                borderRadius: 999,
                                border: 'none',
                                background: subtleBg,
                                color: pdpFav ? '#f43f5e' : surfacePalette.text,
                                display: 'grid',
                                placeItems: 'center',
                                cursor: playMode ? 'pointer' : 'default'
                              }}
                            >
                              <Heart size={13.5} fill={pdpFav ? '#f43f5e' : 'none'} />
                            </button>
                            <button
                              type="button"
                              aria-label="Share product"
                              onClick={(e) => {
                                e.stopPropagation();
                                if (!playMode) return;
                                notify(`Share sheet ready for "${pdpProduct.name}".`);
                              }}
                              style={{
                                width: 28,
                                height: 28,
                                borderRadius: 999,
                                border: 'none',
                                background: subtleBg,
                                color: surfacePalette.text,
                                display: 'grid',
                                placeItems: 'center',
                                cursor: playMode ? 'pointer' : 'default'
                              }}
                            >
                              <Share2 size={13} />
                            </button>
                            <button
                              type="button"
                              aria-label="Open cart"
                              onClick={(e) => {
                                e.stopPropagation();
                                if (!playMode) return;
                                if (project.screens.some((s) => s.id === 'cart')) {
                                  onSelectScreen('cart');
                                }
                              }}
                              style={{
                                position: 'relative',
                                width: 28,
                                height: 28,
                                borderRadius: 999,
                                border: 'none',
                                background: subtleBg,
                                color: surfacePalette.text,
                                display: 'grid',
                                placeItems: 'center',
                                cursor: playMode ? 'pointer' : 'default'
                              }}
                            >
                              <ShoppingBag size={13} />
                              {cartCount > 0 && (
                                <span
                                  style={{
                                    position: 'absolute',
                                    top: -2,
                                    right: -3,
                                    minWidth: 14,
                                    height: 14,
                                    padding: '0 3px',
                                    borderRadius: 999,
                                    background: pdpAccentFill.solidHex,
                                    color: pdpAccentFill.ink,
                                    fontSize: 8.5,
                                    fontWeight: 800,
                                    display: 'grid',
                                    placeItems: 'center'
                                  }}
                                >
                                  {cartCount > 99 ? '99+' : cartCount}
                                </span>
                              )}
                            </button>
                          </div>
                        </div>
                      )}

                      {/* Sticky Top Post Detail Navigation Bar (matches native Stack header + hides Tab Bar) */}
                      {isPostDetailScreen && (
                        <div
                          style={{
                            height: 40,
                            flexShrink: 0,
                            padding: '0 10px',
                            display: 'flex',
                            alignItems: 'center',
                            justifyContent: 'space-between',
                            gap: 6,
                            background: surfacePalette.screenBg,
                            borderBottom: pdpScrolledTitle ? `1px solid ${borderCol}` : `1px solid ${borderCol}`,
                            zIndex: 8
                          }}
                        >
                          <button
                            type="button"
                            aria-label="Go back"
                            onClick={(e) => {
                              e.stopPropagation();
                              if (!playMode) return;
                              onSelectScreen(resolveDetailBackTarget('home'));
                            }}
                            style={{
                              height: 28,
                              padding: '0 9px 0 6px',
                              borderRadius: 999,
                              border: 'none',
                              background: subtleBg,
                              color: surfacePalette.text,
                              display: 'inline-flex',
                              alignItems: 'center',
                              gap: 4,
                              fontSize: 11,
                              fontWeight: 600,
                              cursor: playMode ? 'pointer' : 'default',
                              flexShrink: 0
                            }}
                          >
                            <ArrowLeft size={13.5} />
                            <span>Back</span>
                          </button>

                          <div
                            style={{
                              flex: 1,
                              minWidth: 0,
                              textAlign: 'center',
                              fontSize: 11.5,
                              fontWeight: 700,
                              color: surfacePalette.text,
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                              whiteSpace: 'nowrap'
                            }}
                          >
                            {pdpScrolledTitle && activePost ? activePost.title : activePost?.category || 'Article'}
                          </div>

                          <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                            <button
                              type="button"
                              aria-label={postSaved ? 'Remove bookmark' : 'Bookmark article'}
                              onClick={(e) => {
                                e.stopPropagation();
                                if (!playMode || !activePost) return;
                                setPostBookmarked((prev) => ({ ...prev, [activePost.id]: !prev[activePost.id] }));
                                notify(postSaved ? 'Removed article bookmark.' : 'Bookmarked article for reading.');
                              }}
                              style={{
                                width: 28,
                                height: 28,
                                borderRadius: 999,
                                border: 'none',
                                background: postSaved ? 'rgba(5, 150, 105, 0.16)' : subtleBg,
                                color: postSaved ? '#059669' : surfacePalette.text,
                                display: 'grid',
                                placeItems: 'center',
                                cursor: playMode ? 'pointer' : 'default'
                              }}
                            >
                              <Bookmark size={13} fill={postSaved ? '#059669' : 'none'} />
                            </button>
                            <button
                              type="button"
                              aria-label="Share article"
                              onClick={(e) => {
                                e.stopPropagation();
                                if (!playMode || !activePost) return;
                                notify(`Share sheet ready for "${activePost.title}".`);
                              }}
                              style={{
                                width: 28,
                                height: 28,
                                borderRadius: 999,
                                border: 'none',
                                background: subtleBg,
                                color: surfacePalette.text,
                                display: 'grid',
                                placeItems: 'center',
                                cursor: playMode ? 'pointer' : 'default'
                              }}
                            >
                              <Share2 size={13} />
                            </button>
                          </div>
                        </div>
                      )}

                {activeSystemScreen ? (
                  <Suspense fallback={<div style={{ flex: 1, display: 'grid', placeItems: 'center', fontSize: 12, color: mutedText }}>Loading screen preview…</div>}>
                    <PhoneSystemScreenPreview
                      project={project}
                      systemScreen={activeSystemScreen}
                      subState={systemSubState}
                      onChangeSubState={onChangeSystemSubState}
                      phoneDark={effectivePhoneDark}
                      customIconDataUrl={customIconDataUrl}
                      projectMediaMap={projectMediaMap}
                      primary={primary}
                      accentBg={accentFill.background}
                      accentInk={accentFill.ink}
                      radiusPx={radiusPx}
                      cardBg={cardBg}
                      subtleBg={subtleBg}
                      borderCol={borderCol}
                      textCol={surfacePalette.text}
                      mutedText={mutedText}
                      headingFont={headingFont}
                      onExitToApp={onCloseSystemScreen}
                      onNotify={notify}
                    />
                  </Suspense>
                ) : (
                <div
                  ref={phoneScrollRef}
                  className="phone-scroll"
                  onScroll={(e) => {
                    if (!isProductDetailScreen && !isPostDetailScreen) return;
                    const past = e.currentTarget.scrollTop > 120;
                    if (past !== pdpScrolledTitle) setPdpScrolledTitle(past);
                  }}
                  style={{
                    padding: (() => {
                      const extraCenterFab =
                        !isProductDetailScreen &&
                        !isPostDetailScreen &&
                        project.theme.navigation_mode !== 'drawer_only' &&
                        project.theme.tab_bar_style === 'center_action'
                          ? 36
                          : 0;
                      const baseBot = isWideViewport
                        ? hasValidSupportFab && !isProductDetailScreen
                          ? 68
                          : 20
                        : hasValidSupportFab && !isProductDetailScreen
                          ? 64
                          : 16;
                      return isWideViewport
                        ? `12px 22px ${baseBot + extraCenterFab}px`
                        : isCompact360
                          ? `8px 11px ${baseBot + extraCenterFab}px`
                          : `10px 14px ${baseBot + extraCenterFab}px`;
                    })(),
                    gap: isWideViewport ? densityTokens.sectionGap + 3 : densityTokens.sectionGap
                  }}
                >
                  {previewLoading && !demoMode ? (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 10, padding: '6px 0' }} aria-label="Loading live WordPress content">
                      <div style={{ fontSize: 10.5, fontWeight: 600, color: mutedText, textAlign: 'center' }}>
                        Syncing live WordPress content…
                      </div>
                      <div style={{ height: 124, borderRadius: radiusPx, background: subtleBg, border: `1px solid ${borderCol}` }} />
                      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8 }}>
                        <div style={{ height: 112, borderRadius: radiusPx, background: subtleBg, border: `1px solid ${borderCol}` }} />
                        <div style={{ height: 112, borderRadius: radiusPx, background: subtleBg, border: `1px solid ${borderCol}` }} />
                      </div>
                      <div style={{ height: 68, borderRadius: radiusPx, background: subtleBg, border: `1px solid ${borderCol}` }} />
                    </div>
                  ) : (() => {
                    const visibleBlocks = screen.blocks.filter((b) => b.visible);
                    const horizPad = isWideViewport ? 22 : isCompact360 ? 11 : 14;
                    return visibleBlocks.map((block, idx) => {
                      const isSelected = !playMode && selectedBlockId === block.id;
                      // Viewport-boundary aware: ALWAYS flip toolbar to bottom edge on index 0 (including 1-block pages!) so it never clips under status bar.
                      const flipToolbarBottom = idx === 0;
                      const presetStyle: React.CSSProperties =
                        block.style_preset === 'elevated'
                          ? { boxShadow: effectivePhoneDark ? '0 6px 18px rgba(0,0,0,0.45)' : '0 6px 16px rgba(15,23,42,0.08)', borderRadius: radiusPx }
                          : block.style_preset === 'editorial'
                            ? { paddingTop: 2, paddingBottom: 2, letterSpacing: '-0.01em' }
                            : block.style_preset === 'compact'
                              ? { marginTop: -3, marginBottom: -3 }
                              : {};
                      const sp = resolveBlockSpacing(block.props?.spacing, horizPad);
                      const vs = resolveBlockVisualStyle(block.props?.style);
                      const mergedWrapStyle: React.CSSProperties | undefined =
                        sp.hasCustom || vs.hasCustom || Object.keys(presetStyle).length > 0
                          ? {
                              ...presetStyle,
                              ...(sp.marginTop !== 0 ? { marginTop: sp.marginTop } : {}),
                              ...(sp.marginBottom !== 0 ? { marginBottom: sp.marginBottom } : {}),
                              ...(sp.marginHorizontal !== 0
                                ? { marginLeft: sp.marginHorizontal, marginRight: sp.marginHorizontal }
                                : {}),
                              ...(sp.paddingVertical !== 0
                                ? { paddingTop: sp.paddingVertical, paddingBottom: sp.paddingVertical }
                                : {}),
                              ...(sp.paddingHorizontal !== 0
                                ? { paddingLeft: sp.paddingHorizontal, paddingRight: sp.paddingHorizontal }
                                : {}),
                              ...(vs.bgColor
                                ? {
                                    background: vs.bgColor,
                                    ...(vs.bgColor !== 'transparent' && sp.paddingVertical === 0 && sp.paddingHorizontal === 0
                                      ? { padding: 8 }
                                      : {})
                                  }
                                : {}),
                              ...(vs.textColor ? { color: vs.textColor } : {}),
                              ...(vs.fontFamily ? { fontFamily: vs.fontFamily } : {}),
                              ...(vs.textAlign ? { textAlign: vs.textAlign } : {}),
                              ...(vs.radiusPx !== undefined ? { borderRadius: vs.radiusPx } : {}),
                              ...(sp.fullBleed ? { borderRadius: 0 } : {})
                            }
                          : undefined;
                      return (
                        <div
                          key={block.id}
                          data-block-id={block.id}
                          className={`phone-block-wrap ${!playMode ? 'editable' : ''} ${isSelected ? 'selected' : ''} ${sp.fullBleed ? 'is-full-bleed' : ''}`}
                          style={mergedWrapStyle}
                        >
                          {isSelected && (
                            <>
                              <span className={`block-selected-tag ${flipToolbarBottom ? 'pos-bottom' : ''}`}>
                                {BLOCK_TYPE_NAMES[block.type] || block.type}
                              </span>
                              <div
                                className={`block-microbar ${flipToolbarBottom ? 'pos-bottom' : ''}`}
                                role="toolbar"
                                aria-label="Selected section actions"
                                style={{
                                  transform: toolbarScale > 1.02 ? `scale(${toolbarScale.toFixed(3)})` : undefined,
                                  transformOrigin: flipToolbarBottom ? 'bottom right' : 'top right'
                                }}
                                onClick={(e) => e.stopPropagation()}
                              >
                                {block.locked && <Lock size={10} color="#f59e0b" style={{ margin: '0 2px' }} />}
                                <button
                                  type="button"
                                  onClick={() => onMoveBlock(block.id, -1)}
                                  title="Move section up"
                                  aria-label="Move section up"
                                  disabled={idx === 0}
                                >
                                  <ArrowUp size={13} />
                                </button>
                                <button
                                  type="button"
                                  onClick={() => onMoveBlock(block.id, 1)}
                                  title="Move section down"
                                  aria-label="Move section down"
                                  disabled={idx === visibleBlocks.length - 1}
                                >
                                  <ArrowDown size={13} />
                                </button>
                                <button
                                  type="button"
                                  onClick={() => onDuplicateBlock(block.id)}
                                  title="Duplicate section"
                                  aria-label="Duplicate section"
                                >
                                  <Copy size={13} />
                                </button>
                                <button
                                  type="button"
                                  className="danger"
                                  onClick={() => onDeleteBlock(block.id)}
                                  title="Delete section"
                                  aria-label="Delete section"
                                >
                                  <Trash2 size={13} />
                                </button>
                              </div>
                            </>
                          )}
                          <div
                            tabIndex={!playMode ? 0 : undefined}
                            aria-label={!playMode ? `Select ${block.title || BLOCK_TYPE_NAMES[block.type] || block.type} section` : undefined}
                            onClick={(e) => {
                              e.stopPropagation();
                              triggerAction(block);
                            }}
                            onKeyDown={(e) => {
                              if (playMode || e.target !== e.currentTarget) return;
                              if (e.key === 'Enter' || e.key === ' ') {
                                e.preventDefault();
                                onSelectBlock(block.id);
                              } else if (e.key === 'Escape' && isSelected) {
                                e.preventDefault();
                                onSelectBlock(null);
                              }
                            }}
                            style={{
                              borderRadius: 'inherit',
                              ...(vs.fontSizeZoom ? { zoom: vs.fontSizeZoom } : {})
                            }}
                          >
                            <LazyPhoneBlock
                              sharedIORef={sharedIORef}
                              eager={idx < 3}
                              forceMount={isSelected}
                              estimatedHeight={estimateBlockHeight(block.type)}
                              borderCol={borderCol}
                              subtleBg={subtleBg}
                              radiusPx={radiusPx}
                              render={() => renderBlockContent(block)}
                            />
                          </div>
                        </div>
                      );
                    });
                  })()}

                  {screen.blocks.filter((b) => b.visible).length === 0 && (
                    <div
                      style={{
                        textAlign: 'center',
                        padding: '40px 16px',
                        color: mutedText,
                        fontSize: 12,
                        borderRadius: radiusPx,
                        border: `1px dashed ${borderCol}`,
                        background: cardBg
                      }}
                    >
                      <div style={{ fontWeight: 600, color: surfacePalette.text, marginBottom: 4 }}>This page is empty</div>
                      <div>Click <strong>+ Add Section</strong> on the left panel to add banners, products, articles, or forms.</div>
                    </div>
                  )}
                </div>
                )}

                {/* Optional Floating Support / WhatsApp FAB Preview (hidden on PDP where sticky buy bar sits) */}
                {!activeSystemScreen && !isProductDetailScreen && hasValidSupportFab && (
                  <button
                    type="button"
                    aria-label="Contact support"
                    onClick={(e) => {
                      e.stopPropagation();
                      if (playMode) {
                        setSupportSheetOpen(true);
                      } else {
                        notify('Support button opens Live Chat, WhatsApp, Call, or Email in your mobile app.');
                      }
                    }}
                    style={{
                      position: 'absolute',
                      right: 12,
                      bottom: project.theme.navigation_mode === 'drawer_only' ? 28 : 78,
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

                {playMode && supportSheetOpen && (
                  <div
                    onClick={(e) => {
                      e.stopPropagation();
                      setSupportSheetOpen(false);
                    }}
                    style={{
                      position: 'fixed',
                      inset: 8,
                      borderRadius: device.cornerRadius,
                      overflow: 'hidden',
                      zIndex: 88,
                      background: 'rgba(2, 6, 23, 0.58)',
                      display: 'flex',
                      alignItems: 'flex-end',
                      justifyContent: 'center'
                    }}
                  >
                    <div
                      onClick={(e) => e.stopPropagation()}
                      style={{
                        width: '100%',
                        background: effectivePhoneDark ? '#111622' : '#ffffff',
                        color: effectivePhoneDark ? '#f8fafc' : '#0f172a',
                        borderTopLeftRadius: 18,
                        borderTopRightRadius: 18,
                        borderBottomLeftRadius: device.cornerRadius,
                        borderBottomRightRadius: device.cornerRadius,
                        padding: '14px 14px 18px',
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 8,
                        boxShadow: '0 -10px 28px rgba(0,0,0,0.35)'
                      }}
                    >
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                        <strong style={{ fontSize: 13 }}>Contact Support</strong>
                        <button
                          type="button"
                          aria-label="Close support sheet"
                          onClick={() => setSupportSheetOpen(false)}
                          style={{ border: 'none', background: 'transparent', color: mutedText, cursor: 'pointer', padding: 2 }}
                        >
                          <X size={15} />
                        </button>
                      </div>
                      {project.publish.support_chat_url && /^https?:\/\//i.test(project.publish.support_chat_url.trim()) && (
                        <button
                          type="button"
                          onClick={() => {
                            setSupportSheetOpen(false);
                            notify(`Opening Live Chat (${project.publish.support_chat_url}) in-app.`);
                          }}
                          style={{
                            height: 36,
                            borderRadius: 10,
                            border: 'none',
                            background: accentFill.background,
                            color: accentFill.ink,
                            fontWeight: 700,
                            fontSize: 11.5,
                            cursor: 'pointer'
                          }}
                        >
                          Live Chat
                        </button>
                      )}
                      {project.publish.support_whatsapp && (
                        <button
                          type="button"
                          onClick={() => {
                            setSupportSheetOpen(false);
                            notify(`Opening WhatsApp (${project.publish.support_whatsapp}).`);
                          }}
                          style={{
                            height: 36,
                            borderRadius: 10,
                            border: 'none',
                            background: '#16a34a',
                            color: '#ffffff',
                            fontWeight: 700,
                            fontSize: 11.5,
                            cursor: 'pointer'
                          }}
                        >
                          Chat on WhatsApp
                        </button>
                      )}
                      {project.publish.support_phone && (
                        <button
                          type="button"
                          onClick={() => {
                            setSupportSheetOpen(false);
                            notify(`Calling ${project.publish.support_phone}.`);
                          }}
                          style={{
                            height: 36,
                            borderRadius: 10,
                            border: `1px solid ${borderCol}`,
                            background: subtleBg,
                            color: 'inherit',
                            fontWeight: 700,
                            fontSize: 11.5,
                            cursor: 'pointer'
                          }}
                        >
                          Call {project.publish.support_phone}
                        </button>
                      )}
                      {project.publish.support_email && (
                        <button
                          type="button"
                          onClick={() => {
                            setSupportSheetOpen(false);
                            notify(`Composing email to ${project.publish.support_email}.`);
                          }}
                          style={{
                            height: 36,
                            borderRadius: 10,
                            border: `1px solid ${borderCol}`,
                            background: subtleBg,
                            color: 'inherit',
                            fontWeight: 700,
                            fontSize: 11.5,
                            cursor: 'pointer'
                          }}
                        >
                          Email {project.publish.support_email}
                        </button>
                      )}
                    </div>
                  </div>
                )}

                {/* Sticky Bottom Purchase Bar on Product Detail (replaces Bottom Tab Bar 1:1) */}
                {isProductDetailScreen && pdpProduct && (
                  <div
                    style={{
                      flexShrink: 0,
                      padding: '8px 10px 6px',
                      background: surfacePalette.screenBg,
                      borderTop: `1px solid ${borderCol}`,
                      display: 'flex',
                      alignItems: 'center',
                      gap: 6,
                      zIndex: 8
                    }}
                  >
                    {pdpShowStepper && pdpProduct.in_stock && (
                      <div
                        style={{
                          display: 'inline-flex',
                          alignItems: 'center',
                          height: 36,
                          borderRadius: 10,
                          border: `1px solid ${borderCol}`,
                          background: cardBg,
                          padding: '0 2px',
                          flexShrink: 0
                        }}
                      >
                        <button
                          type="button"
                          aria-label="Decrease quantity"
                          onClick={(e) => {
                            e.stopPropagation();
                            setPdpQty((q) => Math.max(1, q - 1));
                          }}
                          style={{
                            width: 24,
                            height: 30,
                            border: 'none',
                            background: 'transparent',
                            color: surfacePalette.text,
                            fontWeight: 700,
                            fontSize: 13,
                            cursor: 'pointer'
                          }}
                        >
                          −
                        </button>
                        <span
                          style={{
                            minWidth: 16,
                            textAlign: 'center',
                            fontSize: 11.5,
                            fontWeight: 700,
                            fontVariantNumeric: 'tabular-nums'
                          }}
                        >
                          {pdpQty}
                        </span>
                        <button
                          type="button"
                          aria-label="Increase quantity"
                          onClick={(e) => {
                            e.stopPropagation();
                            setPdpQty((q) => Math.min(20, q + 1));
                          }}
                          style={{
                            width: 24,
                            height: 30,
                            border: 'none',
                            background: 'transparent',
                            color: surfacePalette.text,
                            fontWeight: 700,
                            fontSize: 13,
                            cursor: 'pointer'
                          }}
                        >
                          +
                        </button>
                      </div>
                    )}

                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        if (!playMode) {
                          if (pdpBlock) onSelectBlock(pdpBlock.id);
                          return;
                        }
                        if (!pdpProduct.in_stock) {
                          setOosSent(false);
                          setOosNotifyOpen(true);
                          return;
                        }
                        addToCart(pdpProduct.id, pdpProduct.name, pdpQty);
                      }}
                      style={{
                        flex: 1,
                        height: 36,
                        border: 'none',
                        borderRadius: 10,
                        background: !pdpProduct.in_stock ? pdpAccentFill.background : pdpJustAdded ? '#059669' : pdpAccentFill.background,
                        color: pdpJustAdded ? '#ffffff' : pdpAccentFill.ink,
                        fontWeight: 700,
                        fontSize: pdpShowBuyNow && pdpProduct.in_stock ? 11 : 11.5,
                        display: 'inline-flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 4.5,
                        padding: '0 8px',
                        cursor: 'pointer',
                        whiteSpace: 'nowrap',
                        transition: 'background-color 0.18s ease'
                      }}
                    >
                      {pdpJustAdded ? (
                        <>
                          <Check size={13} strokeWidth={3} />
                          <span>{pdpInCartQty > 0 ? `Added (${pdpInCartQty})` : 'Added'}</span>
                        </>
                      ) : !pdpProduct.in_stock ? (
                        <span>Notify Me When Back in Stock</span>
                      ) : (
                        <span>Add to Cart</span>
                      )}
                    </button>

                    {playMode && oosNotifyOpen && pdpProduct && (
                      <div
                        onClick={(e) => {
                          e.stopPropagation();
                          setOosNotifyOpen(false);
                        }}
                        style={{
                          position: 'fixed',
                          inset: 8,
                          borderRadius: device.cornerRadius,
                          overflow: 'hidden',
                          zIndex: 90,
                          background: 'rgba(2, 6, 23, 0.62)',
                          display: 'flex',
                          alignItems: 'flex-end',
                          justifyContent: 'center'
                        }}
                      >
                        <div
                          onClick={(e) => e.stopPropagation()}
                          style={{
                            width: '100%',
                            background: effectivePhoneDark ? '#111622' : '#ffffff',
                            color: effectivePhoneDark ? '#f8fafc' : '#0f172a',
                            borderTopLeftRadius: 18,
                            borderTopRightRadius: 18,
                            borderBottomLeftRadius: device.cornerRadius,
                            borderBottomRightRadius: device.cornerRadius,
                            padding: '14px 14px 18px',
                            display: 'flex',
                            flexDirection: 'column',
                            gap: 10,
                            boxShadow: '0 -10px 28px rgba(0,0,0,0.35)'
                          }}
                        >
                          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                            <strong style={{ fontSize: 13 }}>Back-in-Stock Alert</strong>
                            <button
                              type="button"
                              aria-label="Close back in stock modal"
                              onClick={() => setOosNotifyOpen(false)}
                              style={{ border: 'none', background: 'transparent', color: mutedText, cursor: 'pointer', padding: 2 }}
                            >
                              <X size={15} />
                            </button>
                          </div>
                          {oosSent ? (
                            <div
                              style={{
                                background: 'rgba(5,150,105,0.12)',
                                border: '1px solid rgba(5,150,105,0.35)',
                                borderRadius: 12,
                                padding: 14,
                                textAlign: 'center',
                                display: 'flex',
                                flexDirection: 'column',
                                alignItems: 'center',
                                gap: 6
                              }}
                            >
                              <span style={{ color: '#059669', fontSize: 12.5, fontWeight: 700 }}>✓ We&apos;ll Notify You</span>
                              <span style={{ fontSize: 10.5, color: mutedText }}>
                                You&apos;ll get an email as soon as {pdpProduct.name} is restocked.
                              </span>
                            </div>
                          ) : (
                            <>
                              <div style={{ fontSize: 10.8, color: mutedText, lineHeight: 1.45 }}>
                                Enter your email to receive a one-time alert when <strong>{pdpProduct.name}</strong> is back in stock.
                              </div>
                              <input
                                type="email"
                                placeholder="you@example.com"
                                value={oosEmail}
                                onChange={(e) => setOosEmail(e.target.value)}
                                style={{
                                  width: '100%',
                                  boxSizing: 'border-box',
                                  height: 34,
                                  padding: '0 10px',
                                  borderRadius: 9,
                                  border: `1px solid ${borderCol}`,
                                  background: subtleBg,
                                  color: 'inherit',
                                  fontSize: 11
                                }}
                              />
                              <button
                                type="button"
                                onClick={() => {
                                  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(oosEmail.trim())) {
                                    notify('Enter a valid email address.');
                                    return;
                                  }
                                  setOosSent(true);
                                  notify(`Saved restock alert for ${pdpProduct.name}.`);
                                }}
                                style={{
                                  height: 36,
                                  borderRadius: 10,
                                  border: 'none',
                                  background: pdpAccentFill.background,
                                  color: pdpAccentFill.ink,
                                  fontWeight: 700,
                                  fontSize: 11.5,
                                  cursor: 'pointer'
                                }}
                              >
                                Notify Me
                              </button>
                            </>
                          )}
                        </div>
                      </div>
                    )}

                    {pdpShowBuyNow && pdpProduct.in_stock && (
                      <button
                        type="button"
                        onClick={(e) => {
                          e.stopPropagation();
                          if (!playMode) {
                            if (pdpBlock) onSelectBlock(pdpBlock.id);
                            return;
                          }
                          addToCart(pdpProduct.id, pdpProduct.name, pdpQty);
                          if (project.screens.some((s) => s.id === 'cart')) {
                            onSelectScreen('cart');
                          }
                          notify(`Proceeding to checkout with "${pdpProduct.name}".`);
                        }}
                        style={{
                          height: 36,
                          padding: '0 10px',
                          borderRadius: 10,
                          border: `1.5px solid ${pdpAccentFill.solidHex}`,
                          background: cardBg,
                          color: pdpAccentFill.solidHex,
                          fontWeight: 700,
                          fontSize: 11,
                          cursor: 'pointer',
                          whiteSpace: 'nowrap',
                          flexShrink: 0
                        }}
                      >
                        Buy Now
                      </button>
                    )}
                  </div>
                )}

                {!isProductDetailScreen &&
                  !isPostDetailScreen &&
                  !(
                    activeSystemScreen &&
                    (activeSystemScreen !== 'legal' ||
                      systemSubState?.legalTab === 'gdpr' ||
                      systemSubState?.legalTab === 'age')
                  ) &&
                  project.theme.navigation_mode !== 'drawer_only' &&
                  (() => {
                    const tabStyle = project.theme.tab_bar_style || 'standard';
                    const tabSurface = project.theme.tab_bar_surface || 'auto';
                    const tabLabels = project.theme.tab_bar_labels || 'always';
                    const darkSafeActive =
                      effectivePhoneDark && contrastRatio(primary, '#151A25') < 4.5
                        ? deriveDarkHex(project.theme.primary_hex || primary)
                        : primary;
                    const brandSurfaceBg = effectivePhoneDark
                      ? deepenBrandSurfaceForWhite(project.theme.primary_hex || primary)
                      : primary;
                    const brandInk = pickContrastInk(brandSurfaceBg);
                    const tabBarBg =
                      tabSurface === 'dark'
                        ? '#0F172A'
                        : tabSurface === 'brand'
                          ? brandSurfaceBg
                          : surfacePalette.tabBg;
                    const tabBarBorder =
                      tabSurface === 'dark'
                        ? 'rgba(255,255,255,0.12)'
                        : tabSurface === 'brand'
                          ? 'transparent'
                          : surfacePalette.tabBorder;
                    const tabActive =
                      tabSurface === 'dark'
                        ? '#FFFFFF'
                        : tabSurface === 'brand'
                          ? brandInk
                          : darkSafeActive;
                    const tabInactive =
                      tabSurface === 'dark'
                        ? '#94A3B8'
                        : tabSurface === 'brand'
                          ? brandInk === '#FFFFFF'
                            ? 'rgba(255,255,255,0.68)'
                            : 'rgba(15,23,42,0.58)'
                          : surfacePalette.muted;
                    const activePillBg =
                      tabSurface === 'dark'
                        ? 'rgba(255,255,255,0.16)'
                        : tabSurface === 'brand'
                          ? brandInk === '#FFFFFF'
                            ? 'rgba(255,255,255,0.22)'
                            : 'rgba(15,23,42,0.14)'
                          : effectivePhoneDark
                            ? 'rgba(255,255,255,0.12)'
                            : `${primary}1A`;
                    const centerIdx = project.bottom_tabs.length >= 3 ? Math.floor(project.bottom_tabs.length / 2) : -1;
                    return (
                      <div
                        className={`phone-tabbar ${
                          tabStyle === 'floating_pill'
                            ? 'is-floating-pill'
                            : tabStyle === 'top_line'
                              ? 'is-top-line'
                              : tabStyle === 'center_action'
                                ? 'is-center-action'
                                : ''
                        } ${tabLabels === 'icons_only' ? 'is-icons-only' : ''}`}
                        style={{
                          background: tabBarBg,
                          borderTopColor: tabBarBorder,
                          ...(tabStyle === 'floating_pill' ? { borderColor: tabBarBorder } : {})
                        }}
                      >
                        {project.bottom_tabs.map((tab, tabIdx) => {
                          const isActionTab = tab.action_type === 'open_drawer' || tab.action_type === 'open_url';
                          const active = !activeSystemScreen && !isActionTab && screen.id === tab.screen_id;
                          const isCartTab = !isActionTab && (tab.screen_id === 'cart' || tab.icon === 'shopping-cart');
                          const isCenterRaised = tabStyle === 'center_action' && tabIdx === centerIdx;
                          const showLabel =
                            tabLabels === 'always' || (tabLabels === 'active_only' && (active || isCenterRaised));
                          return (
                            <button
                              key={`${tab.screen_id}-${tabIdx}`}
                              type="button"
                              className={`phone-tab ${active ? 'is-active' : ''} ${isCenterRaised ? 'is-center-raised' : ''}`}
                              style={{
                                color: active || isCenterRaised ? tabActive : tabInactive,
                                position: 'relative'
                              }}
                              onClick={() => {
                                if (tab.action_type === 'open_drawer') {
                                  onSetDrawerOpen?.(true);
                                  return;
                                }
                                if (tab.action_type === 'open_url') {
                                  notify(`Opens "${tab.action_target || tab.label}" in exported mobile app.`);
                                  return;
                                }
                                onCloseSystemScreen?.();
                                onSelectScreen(tab.screen_id);
                              }}
                            >
                              <span
                                className={isCenterRaised ? 'phone-tab-center-pill' : undefined}
                                style={
                                  isCenterRaised
                                    ? {
                                        position: 'relative',
                                        display: 'grid',
                                        placeItems: 'center',
                                        width: 38,
                                        height: 38,
                                        marginTop: -22,
                                        marginBottom: 2,
                                        borderRadius: 999,
                                        background: tabSurface === 'brand' ? brandInk : accentFill.background,
                                        color: tabSurface === 'brand' ? primary : accentFill.ink,
                                        boxShadow:
                                          tabSurface === 'brand'
                                            ? '0 6px 16px rgba(15, 23, 42, 0.28)'
                                            : `0 6px 16px ${primary}55`,
                                        border:
                                          tabSurface === 'brand'
                                            ? `2.5px solid ${primary}`
                                            : `2.5px solid ${tabBarBg}`
                                      }
                                    : tabStyle === 'active_pill'
                                      ? {
                                          position: 'relative',
                                          display: 'inline-flex',
                                          alignItems: 'center',
                                          justifyContent: 'center',
                                          padding: '3px 12px',
                                          borderRadius: 999,
                                          background: active ? activePillBg : 'transparent',
                                          transition: 'background 0.14s ease'
                                        }
                                      : {
                                          position: 'relative',
                                          display: 'inline-flex',
                                          flexDirection: 'column',
                                          alignItems: 'center',
                                          gap: 2
                                        }
                                }
                              >
                                <TabIcon name={tab.icon} size={isCenterRaised ? 18 : 16} />
                                {tabStyle === 'dot' && !isCenterRaised && (
                                  <span
                                    style={{
                                      width: 4,
                                      height: 4,
                                      borderRadius: 999,
                                      background: active ? tabActive : 'transparent'
                                    }}
                                  />
                                )}
                                {isCartTab && cartCount > 0 && (
                                  <span
                                    style={{
                                      position: 'absolute',
                                      top: isCenterRaised ? -2 : -4,
                                      right: isCenterRaised ? -3 : -7,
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
                                    {cartCount > 99 ? '99+' : cartCount}
                                  </span>
                                )}
                              </span>
                              {showLabel && <span>{tab.label}</span>}
                            </button>
                          );
                        })}
                      </div>
                    );
                  })()}

                {/* Native Gesture Home Indicator */}
                {(() => {
                  const sysHidesTabBar = Boolean(
                    activeSystemScreen &&
                      (activeSystemScreen !== 'legal' ||
                        systemSubState?.legalTab === 'gdpr' ||
                        systemSubState?.legalTab === 'age')
                  );
                  const dockedSurface =
                    !isProductDetailScreen &&
                    !isPostDetailScreen &&
                    !sysHidesTabBar &&
                    project.theme.navigation_mode !== 'drawer_only' &&
                    project.theme.tab_bar_style !== 'floating_pill'
                      ? project.theme.tab_bar_surface || 'auto'
                      : 'auto';
                  const indicatorBg =
                    isProductDetailScreen || isPostDetailScreen || sysHidesTabBar
                      ? activeSystemScreen === 'splash'
                        ? 'transparent'
                        : surfacePalette.screenBg
                      : project.theme.tab_bar_style === 'floating_pill'
                        ? 'transparent'
                        : dockedSurface === 'dark'
                          ? '#0F172A'
                          : dockedSurface === 'brand'
                            ? primary
                            : surfacePalette.tabBg;
                  const lightIndicatorPill =
                    dockedSurface === 'dark' ||
                    (dockedSurface === 'brand' && pickContrastInk(primary) === '#FFFFFF');
                  return (
                    <div
                      className="phone-home-indicator-wrap"
                      style={{
                        background: indicatorBg
                      }}
                    >
                      <div
                        className={`phone-home-indicator ${device.frameStyle === 'android-punch' ? 'android-pill' : device.frameStyle === 'tablet-fold' ? 'tablet-pill' : ''}`}
                        style={
                          activeSystemScreen === 'splash'
                            ? {
                                background:
                                  normalizeSystemScreens(project).splash.variant === 'light'
                                    ? 'rgba(15, 23, 42, 0.28)'
                                    : 'rgba(255, 255, 255, 0.36)'
                              }
                            : lightIndicatorPill
                              ? { background: 'rgba(255, 255, 255, 0.42)' }
                              : undefined
                        }
                      />
                    </div>
                  );
                })()}
                    </>
                  );
                })()}
                </div>

                {/* Live Interactive Slide-Out Navigation Drawer Overlay (sibling to phone-screen-stage for Scale Push) */}
                {!activeSystemScreen &&
                  (project.theme.drawer_enabled ||
                    project.theme.navigation_mode === 'tabs_drawer' ||
                    project.theme.navigation_mode === 'drawer_only') &&
                  drawerOpen &&
                  (() => {
                    const drawerItems = resolveDrawerItems(project);
                    const mainItems = drawerItems.filter((it) => it.section !== 'legal');
                    const legalItems = drawerItems.filter((it) => it.section === 'legal');
                    const showThemeToggle = project.theme.drawer_show_theme_toggle !== false;
                    const isRightDrawer = project.theme.drawer_side === 'right';
                    const drawerStyle =
                      project.theme.drawer_style === 'floating_card' || project.theme.drawer_style === 'scale_reveal'
                        ? project.theme.drawer_style
                        : 'slide_over';
                    const isFloatingCard = drawerStyle === 'floating_card';
                    const isScaleReveal = drawerStyle === 'scale_reveal';
                    const isProfileHeader = project.theme.drawer_header_style === 'profile';
                    const showCategories = Boolean(project.theme.drawer_show_categories);
                    const drawerCats =
                      previewData.categories && previewData.categories.length > 0
                        ? previewData.categories.slice(0, 6).map((c) => c.name)
                        : ['Featured', 'New Arrivals', 'Best Sellers', 'Special Offers'];
                    const catalogTarget = project.screens.some((s) => s.id === 'shop') ? 'shop' : 'home';
                    const rawInitials = (project.publish.icon_initials || '').trim();
                    const monogram =
                      rawInitials && !/^\d+$/.test(rawInitials) ? rawInitials.toUpperCase() : computeMonogram(project.name);
                    return (
                      <div
                        className={`phone-drawer-backdrop ${isRightDrawer ? 'is-right' : ''} ${
                          isFloatingCard ? 'is-floating-card' : isScaleReveal ? 'is-scale-reveal' : ''
                        }`}
                        role="dialog"
                        aria-label="App navigation drawer"
                        onClick={(e) => {
                          e.stopPropagation();
                          onSetDrawerOpen?.(false);
                        }}
                      >
                        <div
                          className={`phone-drawer-panel ${isRightDrawer ? 'is-right' : ''} ${
                            isFloatingCard ? 'is-floating-card' : isScaleReveal ? 'is-scale-reveal' : ''
                          }`}
                          style={{
                            background: isScaleReveal ? (effectivePhoneDark ? '#060911' : '#E8EFF9') : cardBg,
                            color: surfacePalette.text,
                            ...(isFloatingCard
                              ? { borderColor: borderCol }
                              : isRightDrawer
                                ? { borderLeftColor: borderCol }
                                : { borderRightColor: borderCol })
                          }}
                          onClick={(e) => e.stopPropagation()}
                        >
                          {isProfileHeader ? (
                            <div
                              style={{
                                padding: `${device.frameStyle === 'ios-island' ? 40 : 32}px 14px 12px`,
                                borderBottom: `1px solid ${borderCol}`,
                                display: 'flex',
                                flexDirection: 'column',
                                gap: 9
                              }}
                            >
                              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                                <div style={{ display: 'flex', alignItems: 'center', gap: 9, minWidth: 0 }}>
                                  <div
                                    style={{
                                      width: 36,
                                      height: 36,
                                      borderRadius: 999,
                                      background: accentFill.background,
                                      color: accentFill.ink,
                                      display: 'grid',
                                      placeItems: 'center',
                                      flexShrink: 0
                                    }}
                                  >
                                    <User size={17} />
                                  </div>
                                  <div style={{ minWidth: 0 }}>
                                    <div style={{ fontSize: 13, fontWeight: 800, fontFamily: headingFont, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                      Welcome, Guest
                                    </div>
                                    <div style={{ fontSize: 9.8, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                      Sign in to sync orders &amp; favorites
                                    </div>
                                  </div>
                                </div>
                                <button
                                  type="button"
                                  aria-label="Close navigation drawer"
                                  onClick={() => onSetDrawerOpen?.(false)}
                                  style={{
                                    width: 26,
                                    height: 26,
                                    borderRadius: 999,
                                    border: 'none',
                                    background: subtleBg,
                                    color: mutedText,
                                    display: 'grid',
                                    placeItems: 'center',
                                    cursor: 'pointer',
                                    flexShrink: 0
                                  }}
                                >
                                  <X size={13} />
                                </button>
                              </div>
                              <button
                                type="button"
                                onClick={() => {
                                  onSetDrawerOpen?.(false);
                                  notify('Opens native Sign In / Create Account screen.');
                                }}
                                style={{
                                  width: '100%',
                                  padding: '7px 10px',
                                  borderRadius: 9,
                                  border: 'none',
                                  background: accentFill.background,
                                  color: accentFill.ink,
                                  fontSize: 11,
                                  fontWeight: 700,
                                  cursor: 'pointer'
                                }}
                              >
                                Sign In / Create Account
                              </button>
                            </div>
                          ) : (
                            <div
                              style={{
                                padding: `${device.frameStyle === 'ios-island' ? 40 : 32}px 14px 12px`,
                                borderBottom: `1px solid ${borderCol}`,
                                display: 'flex',
                                alignItems: 'center',
                                justifyContent: 'space-between',
                                gap: 10
                              }}
                            >
                              <div style={{ display: 'flex', alignItems: 'center', gap: 9, minWidth: 0, flex: 1 }}>
                                {(() => {
                                  const drawerLogoDisplay =
                                    project.theme.drawer_logo_display === 'logo_only' || project.theme.drawer_logo_display === 'text_only'
                                      ? project.theme.drawer_logo_display
                                      : 'logo_text';
                                  const rawDrawerUrl = (project.theme.drawer_logo_url || '').trim();
                                  const homeScr = project.screens.find((s) => s.id === 'home') || project.screens[0];
                                  const homeHdr = homeScr?.blocks.find((b) => b.type === 'header');
                                  const rawHomeHdrUrl = typeof homeHdr?.props?.logo_url === 'string' ? homeHdr.props.logo_url.trim() : '';
                                  const explicitDrawerUrl = rawDrawerUrl || rawHomeHdrUrl;
                                  const drawerLogoSrc =
                                    resolveLogoImageUrl(explicitDrawerUrl, projectMediaMap) || customIconDataUrl || '';
                                  const subtitleText = (() => {
                                    const rawUrl = (project.source.wp_url || '').trim();
                                    if (rawUrl) {
                                      try {
                                        return new URL(rawUrl).hostname;
                                      } catch {
                                        // ignore
                                      }
                                    }
                                    const sName = (project.source.site_name || '').trim();
                                    if (sName && sName.toLowerCase() !== project.name.trim().toLowerCase()) {
                                      return sName;
                                    }
                                    return 'Navigation Menu';
                                  })();

                                  if (drawerLogoDisplay === 'logo_only') {
                                    return drawerLogoSrc ? (
                                      <img
                                        src={drawerLogoSrc}
                                        alt={project.name}
                                        referrerPolicy="no-referrer"
                                        style={{
                                          maxHeight: 34,
                                          maxWidth: 160,
                                          width: 'auto',
                                          height: 'auto',
                                          borderRadius: 6,
                                          objectFit: 'contain',
                                          display: 'block'
                                        }}
                                      />
                                    ) : (
                                      <div
                                        aria-label={project.name}
                                        style={{
                                          width: 34,
                                          height: 34,
                                          borderRadius: 10,
                                          background: accentFill.background,
                                          color: accentFill.ink,
                                          display: 'grid',
                                          placeItems: 'center',
                                          fontWeight: 800,
                                          fontSize: 12.5,
                                          flexShrink: 0
                                        }}
                                      >
                                        {monogram}
                                      </div>
                                    );
                                  }

                                  return (
                                    <>
                                      {drawerLogoDisplay !== 'text_only' && (
                                        drawerLogoSrc ? (
                                          <img
                                            src={drawerLogoSrc}
                                            alt={project.name}
                                            referrerPolicy="no-referrer"
                                            style={
                                              explicitDrawerUrl
                                                ? {
                                                    height: 30,
                                                    maxWidth: 80,
                                                    width: 'auto',
                                                    borderRadius: 8,
                                                    objectFit: 'contain',
                                                    flexShrink: 0
                                                  }
                                                : {
                                                    width: 34,
                                                    height: 34,
                                                    borderRadius: 10,
                                                    objectFit: 'contain',
                                                    flexShrink: 0
                                                  }
                                            }
                                          />
                                        ) : (
                                          <div
                                            style={{
                                              width: 34,
                                              height: 34,
                                              borderRadius: 10,
                                              background: accentFill.background,
                                              color: accentFill.ink,
                                              display: 'grid',
                                              placeItems: 'center',
                                              fontWeight: 800,
                                              fontSize: 12.5,
                                              flexShrink: 0
                                            }}
                                          >
                                            {monogram}
                                          </div>
                                        )
                                      )}
                                      <div style={{ minWidth: 0 }}>
                                        <div
                                          style={{
                                            fontSize: 13.5,
                                            fontWeight: 800,
                                            fontFamily: headingFont,
                                            overflow: 'hidden',
                                            textOverflow: 'ellipsis',
                                            whiteSpace: 'nowrap'
                                          }}
                                        >
                                          {project.name}
                                        </div>
                                        <div style={{ fontSize: 10, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                          {subtitleText}
                                        </div>
                                      </div>
                                    </>
                                  );
                                })()}
                              </div>
                              <button
                                type="button"
                                aria-label="Close navigation drawer"
                                onClick={() => onSetDrawerOpen?.(false)}
                                style={{
                                  width: 26,
                                  height: 26,
                                  borderRadius: 999,
                                  border: 'none',
                                  background: subtleBg,
                                  color: mutedText,
                                  display: 'grid',
                                  placeItems: 'center',
                                  cursor: 'pointer',
                                  flexShrink: 0
                                }}
                              >
                                <X size={13} />
                              </button>
                            </div>
                          )}

                          <div className="phone-scroll" style={{ padding: '10px 10px', gap: 2 }}>
                            {mainItems.map((item) => {
                              const isCurrent = item.target === screen.id;
                              return (
                                <button
                                  key={item.id}
                                  type="button"
                                  className="phone-drawer-item"
                                  style={{
                                    background: isCurrent ? `${primary}16` : 'transparent',
                                    color: isCurrent ? primary : surfacePalette.text
                                  }}
                                  onClick={() => {
                                    onSetDrawerOpen?.(false);
                                    if (project.screens.some((s) => s.id === item.target)) {
                                      onSelectScreen(item.target);
                                    } else {
                                      notify(`Opens "${item.label}" in the exported app.`);
                                    }
                                  }}
                                >
                                  <span style={{ color: primary, display: 'inline-flex' }}>
                                    <TabIcon name={item.icon || 'layers'} size={14} />
                                  </span>
                                  <span style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                    {item.label}
                                  </span>
                                  <ChevronRight size={12} color={mutedText} />
                                </button>
                              );
                            })}

                            {showCategories && drawerCats.length > 0 && (
                              <div style={{ marginTop: 8, paddingTop: 8, borderTop: `1px solid ${borderCol}`, display: 'flex', flexDirection: 'column', gap: 2 }}>
                                <div style={{ fontSize: 9.5, fontWeight: 700, letterSpacing: '0.07em', textTransform: 'uppercase', color: mutedText, padding: '2px 10px 4px' }}>
                                  Categories
                                </div>
                                {drawerCats.map((catName) => (
                                  <button
                                    key={catName}
                                    type="button"
                                    className="phone-drawer-item"
                                    style={{ color: surfacePalette.text, padding: '7px 10px', fontSize: 11.5 }}
                                    onClick={() => {
                                      onSetDrawerOpen?.(false);
                                      setActiveCategory(catName);
                                      onSelectScreen(catalogTarget);
                                      notify(`Filtered by "${catName}" category.`);
                                    }}
                                  >
                                    <Tag size={12} color={primary} />
                                    <span style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                      {catName}
                                    </span>
                                    <ChevronRight size={11} color={mutedText} />
                                  </button>
                                ))}
                              </div>
                            )}

                            {legalItems.length > 0 && (
                              <div style={{ marginTop: 10, paddingTop: 10, borderTop: `1px solid ${borderCol}`, display: 'flex', flexDirection: 'column', gap: 2 }}>
                                <div style={{ fontSize: 9.5, fontWeight: 700, letterSpacing: '0.07em', textTransform: 'uppercase', color: mutedText, padding: '2px 10px 4px' }}>
                                  Legal &amp; Policies
                                </div>
                                {legalItems.map((item) => (
                                  <button
                                    key={item.id}
                                    type="button"
                                    className="phone-drawer-item"
                                    style={{ color: mutedText, padding: '7px 10px', fontSize: 11.5 }}
                                    onClick={() => {
                                      onSetDrawerOpen?.(false);
                                      notify(`Opens ${item.label} screen in exported app.`);
                                    }}
                                  >
                                    <TabIcon name={item.icon || 'file-text'} size={13} />
                                    <span style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                      {item.label}
                                    </span>
                                  </button>
                                ))}
                              </div>
                            )}
                          </div>

                          {showThemeToggle && (
                            <div
                              style={{
                                padding: '10px 14px',
                                borderTop: `1px solid ${borderCol}`,
                                display: 'flex',
                                alignItems: 'center',
                                justifyContent: 'space-between',
                                gap: 8
                              }}
                            >
                              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7, fontSize: 11.5, fontWeight: 600 }}>
                                {effectivePhoneDark ? <Moon size={13} color={primary} /> : <Sun size={13} color={primary} />}
                                <span>Dark Mode</span>
                              </span>
                              <ToggleSwitch
                                checked={effectivePhoneDark}
                                tone="accent"
                                label="Toggle phone dark appearance"
                                onChange={() => onTogglePhoneDark()}
                              />
                            </div>
                          )}
                        </div>
                      </div>
                    );
                  })()}
              </div>
            </div>
          </div>
        </div>
      </div>
      </div>

      {/* Offline Deterministic 1-Line Next Step Project Guide (dismissible) */}
      {nextStepGuide && (
        <div className="next-step-guide" onClick={(e) => e.stopPropagation()}>
          <span className="status-dot" />
          <button type="button" className="next-step-guide-action" onClick={nextStepGuide.onClick}>
            <span>Next: {nextStepGuide.label}</span>
            <ArrowRight size={11} />
          </button>
          {onDismissNextStepGuide && (
            <button
              type="button"
              className="btn btn-ghost btn-icon-sm"
              style={{ width: 18, height: 18 }}
              aria-label="Dismiss next step guide"
              title="Dismiss"
              onClick={onDismissNextStepGuide}
            >
              <X size={10} />
            </button>
          )}
        </div>
      )}

      <DesignBottomDock
        playMode={playMode}
        demoMode={demoMode}
        previewLive={previewData.live}
        previewSourceLabel={previewData.source_label}
        previewLoading={previewLoading}
        phoneDark={phoneDark}
        zoomMode={zoomMode}
        fitPct={fitPct}
        onToggleZoom={() => setZoomMode((m) => (m === 'fit' ? '100' : 'fit'))}
        device={device}
        devices={devices}
        pickerOpen={pickerOpen}
        setPickerOpen={setPickerOpen}
        deviceTriggerRef={deviceTriggerRef}
        onTogglePlayMode={onTogglePlayMode}
        onToggleDemoMode={onToggleDemoMode}
        onTogglePhoneDark={onTogglePhoneDark}
        onSelectDevice={onSelectDevice}
        onAddCustomDevice={onAddCustomDevice}
        onDeleteCustomDevice={onDeleteCustomDevice}
        onCaptureScreenshot={onCaptureScreenshot}
        hasConnectedSite={project.source.mode !== 'sample' && Boolean((project.source.wp_url || '').trim())}
        onGoConnect={onGoConnect}
        notify={notify}
      />
    </div>
  );
});
