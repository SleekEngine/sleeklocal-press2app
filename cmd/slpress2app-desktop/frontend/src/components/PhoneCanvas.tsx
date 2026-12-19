import React, { useEffect, useMemo, useRef, useState } from 'react';
import {
  ArrowDown,
  ArrowUp,
  Compass,
  Copy,
  FileText,
  Home,
  Layers,
  Lock,
  Mail,
  MessageCircle,
  Newspaper,
  Package,
  Search,
  ShoppingBag,
  ShoppingCart,
  Trash2,
  User,
  Wifi,
  WifiOff
} from 'lucide-react';
import type { Block } from '../types';
import {
  BLOCK_TYPE_NAMES,
  type PhoneBlockRenderContext,
  type PhoneCanvasProps
} from './phone/phoneTypes';
import { renderCommerceBlock } from './phone/PhoneCommerceBlocks';
import { renderDetailBlock } from './phone/PhoneDetailViews';
import { renderContentBlock } from './phone/PhoneContentBlocks';
import { DesignBottomDock } from './design/DesignBottomDock';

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


  const blockCtx: PhoneBlockRenderContext = {
    project,
    screen,
    previewData,
    demoMode,
    playMode,
    phoneDark,
    device,
    isWideViewport,
    isCompact360,
    primary,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    headingFont,
    headingTracking,
    cart,
    setCart,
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
    countdownTick,
    activeStoryIdx,
    setActiveStoryIdx,
    tabbedFeedTab,
    setTabbedFeedTab,
    addToCart,
    triggerAction,
    onSelectScreen,
    notify
  };

  const renderBlockContent = (block: Block) => {
    const detail = renderDetailBlock(block, blockCtx);
    if (detail !== undefined) return detail;
    const commerce = renderCommerceBlock(block, blockCtx);
    if (commerce !== undefined) return commerce;
    return renderContentBlock(block, blockCtx);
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


      <DesignBottomDock
        playMode={playMode}
        demoMode={demoMode}
        phoneDark={phoneDark}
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
        onOpenQRModal={onOpenQRModal}
        onCaptureScreenshot={onCaptureScreenshot}
        notify={notify}
      />
    </div>
  );
};
