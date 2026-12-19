import React from 'react';
import {
  Clock,
  Heart,
  Lock,
  Plus,
  ShieldCheck,
  ShoppingCart,
  Star
} from 'lucide-react';
import type { Block } from '../../types';
import { ProductArtwork, resolveEditorialPhoto, resolveHeroPhoto, STUDIO_PHOTOS } from '../StudioArt';
import type { PhoneBlockRenderContext } from './phoneTypes';

export function renderCommerceBlock(block: Block, ctx: PhoneBlockRenderContext): React.ReactNode | undefined {
  const {
    project,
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
  } = ctx;
  const accent = block.accent || primary;
  const props = (block.props || {}) as Record<string, unknown>;
  switch (block.type) {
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

    default:
      return undefined;
  }
}
