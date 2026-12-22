import React, { useEffect, useState } from 'react';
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
import { ProductArtwork, resolveCanvasImageUrl, resolveEditorialPhoto, resolveHeroPhoto, STUDIO_PHOTOS } from '../../utils/studioPhotos';
import { buildAccentFill } from '../../utils/themeColor';
import type { PhoneBlockRenderContext } from './phoneTypes';

const FlashSaleClock: React.FC<{ hoursRemaining: number; accent: string; cardBg: string; borderCol: string; live: boolean }> = React.memo(
  ({ hoursRemaining, accent, cardBg, borderCol, live }) => {
    const [tick, setTick] = useState(0);
    useEffect(() => {
      if (!live) return;
      const id = window.setInterval(() => setTick((t) => t + 1), 1000);
      return () => window.clearInterval(id);
    }, [live]);
    const baseSecs = Math.max(1, hoursRemaining) * 3600 + 24 * 60 + 38;
    const rem = Math.max(0, baseSecs - tick);
    const hh = String(Math.floor(rem / 3600)).padStart(2, '0');
    const mm = String(Math.floor((rem % 3600) / 60)).padStart(2, '0');
    const ss = String(rem % 60).padStart(2, '0');
    return (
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
    );
  }
);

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
    accentBg,
    accentInk,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    cardPad,
    headingFont,
    headingTracking,
    cart,
    setCart,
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
  const fill = buildAccentFill(project.theme, phoneDark, block.accent);
  const accent = fill.solidHex;
  const blockAccentBg = fill.background;
  const blockAccentInk = fill.ink;
  const blockNeedsScrim = fill.needsScrim;
  const blockScrimBg = fill.scrimBg;
  const props = (block.props || {}) as Record<string, unknown>;
  const renderAccentLabel = (label: React.ReactNode) =>
    blockNeedsScrim ? (
      <span style={{ background: blockScrimBg, padding: '1px 5px', borderRadius: 999 }}>{label}</span>
    ) : (
      label
    );
  switch (block.type) {
      case 'bento_grid': {
        const resolveBentoPhoto = (key?: string, imageUrl?: string): string =>
          resolveCanvasImageUrl(imageUrl, key, ctx.projectMediaMap, STUDIO_PHOTOS.sneakers);
        const liveProds = !demoMode && previewData.products.length >= 3 ? previewData.products : [];
        const rawPrimary = props.primary_tile as { badge?: string; title?: string; meta?: string; photo?: string; image_url?: string } | undefined;
        const primaryTile =
          rawPrimary && (rawPrimary.image_url || rawPrimary.title)
            ? rawPrimary
            : liveProds.length >= 3
              ? {
                  badge: (liveProds[0].badge || 'FEATURED').toUpperCase(),
                  title: liveProds[0].name,
                  meta: liveProds[0].price,
                  image_url: liveProds[0].image
                }
              : {
                  badge: 'FEATURED',
                  title: 'Workspace Studio',
                  meta: '12 items · New',
                  photo: 'keyboard'
                };
        const rawSecondary = props.secondary_tiles as Array<{ badge?: string; title?: string; meta?: string; photo?: string; image_url?: string }> | undefined;
        const secondaryTiles =
          rawSecondary && rawSecondary.length > 0
            ? rawSecondary
            : liveProds.length >= 3
              ? [
                  {
                    badge: (liveProds[1].category || 'DEAL').toUpperCase().slice(0, 12),
                    title: liveProds[1].name,
                    meta: liveProds[1].price,
                    image_url: liveProds[1].image
                  },
                  {
                    badge: (liveProds[2].category || 'TOP').toUpperCase().slice(0, 12),
                    title: liveProds[2].name,
                    meta: liveProds[2].price,
                    image_url: liveProds[2].image
                  }
                ]
              : [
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
                Explore →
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
                    color: blockAccentInk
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
                    src={resolveBentoPhoto(tile.photo, tile.image_url)}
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
        const hoursRem = Math.max(1, Number(props.hours_remaining) || 11);
        return (
          <div
            style={{
              borderRadius: radiusPx,
              padding: `${Math.max(8, cardPad - 2)}px ${cardPad}px`,
              background: phoneDark ? 'rgba(59, 130, 246, 0.12)' : `${accent}12`,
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
                  background: blockAccentBg,
                  color: blockAccentInk,
                  whiteSpace: 'nowrap',
                  flexShrink: 0
                }}
              >
                {renderAccentLabel((props.badge as string) || 'FLASH SALE')}
              </span>
              <FlashSaleClock hoursRemaining={hoursRem} accent={accent} cardBg={cardBg} borderCol={borderCol} live={playMode} />
            </div>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <div style={{ minWidth: 0 }}>
                <div style={{ fontWeight: 700, fontSize: 12, lineHeight: 1.25 }}>{block.title}</div>
                {typeof props.subtitle === 'string' && props.subtitle.trim() !== '' && (
                  <div style={{ fontSize: 10, color: mutedText, marginTop: 1.5 }}>{props.subtitle}</div>
                )}
              </div>
              {typeof props.cta_label === 'string' && props.cta_label.trim() !== '' && (
                <span
                  style={{
                    fontSize: 9.5,
                    fontWeight: 700,
                    padding: '4px 9px',
                    borderRadius: 999,
                    background: blockAccentBg,
                    color: blockAccentInk,
                    whiteSpace: 'nowrap',
                    flexShrink: 0
                  }}
                >
                  {renderAccentLabel(props.cta_label)}
                </span>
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
                  border: `1px solid ${activeCategory === 'All' ? accent : borderCol}`,
                  background: activeCategory === 'All' ? blockAccentBg : cardBg,
                  color: activeCategory === 'All' ? blockAccentInk : 'inherit',
                  borderRadius: 999,
                  padding: '4px 10px',
                  fontSize: 10.5,
                  fontWeight: 600,
                  whiteSpace: 'nowrap',
                  cursor: 'pointer'
                }}
              >
                {activeCategory === 'All' ? renderAccentLabel('All') : 'All'}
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
                      border: `1px solid ${isSel ? accent : borderCol}`,
                      background: isSel ? blockAccentBg : cardBg,
                      color: isSel ? blockAccentInk : 'inherit',
                      borderRadius: 999,
                      padding: '4px 10px',
                      fontSize: 10.5,
                      fontWeight: 500,
                      whiteSpace: 'nowrap',
                      cursor: 'pointer'
                    }}
                  >
                    {isSel ? renderAccentLabel(cat.name) : cat.name}
                  </button>
                );
              })}
            </div>
          </div>
);

      case 'product_grid': {
        const rawLimit = isWideViewport ? Math.max(Number(props.limit) || 6, 6) : Math.max(Number(props.limit) || 4, 4);
        const limit = !isWideViewport && ctx.screen.id === 'home' ? Math.min(rawLimit, 4) : rawLimit;
        const items = previewData.products
          .filter((p) => activeCategory === 'All' || p.category === activeCategory)
          .slice(0, limit);
        return (
          <div>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 7 }}>
              <span style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</span>
              <span style={{ fontSize: 10, color: mutedText, fontWeight: 500 }}>
                {items.length} {items.length === 1 ? 'item' : 'items'}
              </span>
            </div>
            {items.length === 0 ? (
              <div
                style={{
                  textAlign: 'center',
                  padding: '22px 14px',
                  background: cardBg,
                  border: `1px dashed ${borderCol}`,
                  borderRadius: radiusPx,
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  gap: 7,
                  fontSize: 11,
                  color: mutedText
                }}
              >
                <div>No products found{activeCategory !== 'All' ? ` in ${activeCategory}` : ''}.</div>
                {activeCategory !== 'All' && (
                  <button
                    type="button"
                    onClick={(e) => {
                      if (!playMode) return;
                      e.stopPropagation();
                      setActiveCategory('All');
                    }}
                    style={{
                      border: 'none',
                      background: blockAccentBg,
                      color: blockAccentInk,
                      borderRadius: 999,
                      padding: '4px 11px',
                      fontSize: 10,
                      fontWeight: 600,
                      cursor: 'pointer'
                    }}
                  >
                    Show All Products
                  </button>
                )}
              </div>
            ) : (
              <div style={{ display: 'grid', gridTemplateColumns: isWideViewport ? 'repeat(3, 1fr)' : '1fr 1fr', gap: isWideViewport ? 12 : 8 }}>
                {items.map((prod) => {
                  const isFav = Boolean(wishlisted[prod.id]);
                  return (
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
                      <div style={{ height: 82, position: 'relative', overflow: 'hidden', background: subtleBg }}>
                        {prod.image ? (
                          <img
                            src={prod.image}
                            alt={prod.name}
                            loading="lazy"
                            decoding="async"
                            style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover' }}
                          />
                        ) : (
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
                              background: 'rgba(15, 23, 42, 0.88)',
                              color: '#fff'
                            }}
                          >
                            {prod.badge}
                          </span>
                        )}
                        <button
                          type="button"
                          aria-label={`Save ${prod.name} to wishlist`}
                          onClick={(e) => {
                            if (!playMode) return;
                            e.stopPropagation();
                            setWishlisted((prev) => ({ ...prev, [prod.id]: !prev[prod.id] }));
                          }}
                          style={{
                            position: 'absolute',
                            top: 6,
                            right: 6,
                            zIndex: 1,
                            width: 22,
                            height: 22,
                            borderRadius: 999,
                            border: 'none',
                            background: 'rgba(15, 23, 42, 0.65)',
                            color: isFav ? '#f43f5e' : '#ffffff',
                            display: 'grid',
                            placeItems: 'center',
                            cursor: 'pointer'
                          }}
                        >
                          <Heart size={10} fill={isFav ? '#f43f5e' : 'none'} />
                        </button>
                      </div>
                      <div style={{ padding: '7px 8px 8px', display: 'flex', flexDirection: 'column', gap: 4, flex: 1 }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 3, fontSize: 9, color: mutedText, fontWeight: 600 }}>
                          <Star size={9} fill="#f59e0b" color="#f59e0b" />
                          <span>{(prod.rating || 4.8).toFixed(1)}</span>
                          <span style={{ opacity: 0.45 }}>·</span>
                          <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{prod.category}</span>
                        </div>
                        <div style={{ fontWeight: 600, fontSize: 11, lineHeight: 1.25 }}>{prod.name}</div>
                        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 'auto', paddingTop: 2 }}>
                          <div style={{ display: 'flex', alignItems: 'baseline', gap: 4 }}>
                            <span style={{ fontWeight: 700, fontSize: 11.5, color: accent }}>{prod.price}</span>
                            {prod.regular_price && prod.regular_price !== prod.price && (
                              <span style={{ fontSize: 9.5, color: mutedText, textDecoration: 'line-through' }}>
                                {prod.regular_price}
                              </span>
                            )}
                          </div>
                          <button
                            type="button"
                            aria-label={`Add ${prod.name} to cart`}
                            onClick={(e) => {
                              if (playMode) {
                                e.stopPropagation();
                                addToCart(prod.id, prod.name);
                              }
                            }}
                            style={{
                              border: 'none',
                              background: blockAccentBg,
                              color: blockAccentInk,
                              width: 22,
                              height: 22,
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
                  );
                })}
              </div>
            )}
            {props.pagination_style === 'load_more' && (
              <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 3, paddingTop: 4 }}>
                <span
                  style={{
                    padding: '6px 14px',
                    borderRadius: 999,
                    border: `1px solid ${accent}`,
                    background: cardBg,
                    color: accent,
                    fontSize: 10.5,
                    fontWeight: 700
                  }}
                >
                  Load More Products
                </span>
                <span style={{ fontSize: 9, color: mutedText }}>Showing {items.length} of 24</span>
              </div>
            )}
            {props.pagination_style === 'numbered' && (
              <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4, paddingTop: 4 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                  {['‹', '1', '2', '3', '›'].map((tok) => {
                    const isActive = tok === '1';
                    return (
                      <span
                        key={tok}
                        style={{
                          minWidth: 24,
                          height: 24,
                          padding: '0 6px',
                          borderRadius: 7,
                          border: `1px solid ${isActive ? accent : borderCol}`,
                          background: isActive ? blockAccentBg : cardBg,
                          color: isActive ? blockAccentInk : 'inherit',
                          display: 'inline-grid',
                          placeItems: 'center',
                          fontSize: 10,
                          fontWeight: 700,
                          opacity: tok === '‹' ? 0.45 : 1
                        }}
                      >
                        {tok}
                      </span>
                    );
                  })}
                </div>
                <span style={{ fontSize: 9, color: mutedText }}>Page 1 of 3</span>
              </div>
            )}
          </div>
        );
      }

      case 'cart_summary': {
        const curSym = previewData.currency_symbol || '$';
        const sampleDefaults = previewData.products.slice(0, 2);
        const entries = Object.entries(cart).filter(([, qty]) => qty > 0);
        const list = cartTouched
          ? entries
              .map(([id, qty]) => ({
                prod: previewData.products.find((p) => p.id === id),
                qty
              }))
              .filter((x): x is { prod: NonNullable<typeof x.prod>; qty: number } => Boolean(x.prod))
          : sampleDefaults.map((prod) => ({ prod, qty: 1 }));
        const updateCartQty = (prodId: string, delta: number) => {
          setCartTouched(true);
          setCart((prev) => {
            const base: Record<string, number> = cartTouched
              ? { ...prev }
              : Object.fromEntries(sampleDefaults.map((p) => [p.id, 1]));
            const nextQty = Math.max(0, (base[prodId] || 0) + delta);
            if (nextQty === 0) {
              delete base[prodId];
            } else {
              base[prodId] = nextQty;
            }
            return base;
          });
        };
        const threshold = Number(props.free_shipping_threshold ?? project.publish.free_shipping_threshold ?? 75);
        const subtotalNum = list.reduce((sum, item) => {
          const parsed = parseFloat((item.prod?.price || '0').replace(/[^0-9.]/g, '')) || 0;
          return sum + parsed * item.qty;
        }, 0);
        const discountNum = cartCouponApplied ? Math.round(subtotalNum * 0.2 * 100) / 100 : 0;
        const discountedSubtotal = Math.max(0, subtotalNum - discountNum);
        const remaining = Math.max(0, threshold - discountedSubtotal);
        const shippingCost = remaining <= 0 || discountedSubtotal === 0 ? 0 : 6.95;
        const pct = threshold > 0 ? Math.min(100, Math.round((discountedSubtotal / threshold) * 100)) : 100;
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <span style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</span>
              <span style={{ fontSize: 10, color: mutedText }}>{list.reduce((s, it) => s + it.qty, 0)} items</span>
            </div>
            {list.length === 0 ? (
              <div
                style={{
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: radiusPx,
                  padding: '20px 14px',
                  textAlign: 'center',
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  gap: 8
                }}
              >
                <ShoppingCart size={20} color={mutedText} />
                <div style={{ fontWeight: 700, fontSize: 12 }}>Your cart is empty</div>
                <div style={{ fontSize: 10.5, color: mutedText }}>
                  Add items from the catalog to preview totals and delivery progress.
                </div>
                <button
                  type="button"
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    setCartTouched(false);
                    setCart({});
                    setCartCouponApplied(false);
                  }}
                  style={{
                    border: 'none',
                    borderRadius: 999,
                    background: blockAccentBg,
                    color: blockAccentInk,
                    padding: '6px 12px',
                    fontSize: 10.5,
                    fontWeight: 700,
                    cursor: 'pointer'
                  }}
                >
                  Restore Sample Items
                </button>
              </div>
            ) : (
              <>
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
                      <span style={{ color: remaining <= 0 ? '#059669' : 'inherit' }}>
                        {remaining <= 0
                          ? 'Free Delivery unlocked!'
                          : `Add ${curSym}${remaining.toFixed(2)} more for Free Delivery`}
                      </span>
                      <span style={{ fontSize: 9.5, color: mutedText }}>{pct}%</span>
                    </div>
                    <div style={{ height: 5, borderRadius: 999, background: subtleBg, overflow: 'hidden' }}>
                      <div
                        style={{
                          width: `${pct}%`,
                          height: '100%',
                          borderRadius: 999,
                          background: remaining <= 0 ? '#10b981' : blockAccentBg,
                          transition: 'width 0.25s ease'
                        }}
                      />
                    </div>
                  </div>
                )}
                {list.map(({ prod, qty }) => (
                  <div
                    key={prod.id}
                    style={{
                      background: cardBg,
                      border: `1px solid ${borderCol}`,
                      borderRadius: radiusPx,
                      padding: 8,
                      display: 'flex',
                      alignItems: 'center',
                      gap: 9
                    }}
                  >
                    <div style={{ width: 46, height: 46, borderRadius: 8, overflow: 'hidden', background: subtleBg, flexShrink: 0 }}>
                      {prod.image ? (
                        <img src={prod.image} alt={prod.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                      ) : (
                        <ProductArtwork id={prod.id} name={prod.name} category={prod.category} accent={accent} />
                      )}
                    </div>
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <div style={{ fontWeight: 600, fontSize: 11.5, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {prod.name}
                      </div>
                      <div style={{ fontSize: 9.5, color: mutedText, marginTop: 1 }}>{prod.category} · In Stock</div>
                      <div style={{ fontSize: 11.5, color: accent, fontWeight: 700, marginTop: 2 }}>{prod.price}</div>
                    </div>
                    <div
                      style={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 5,
                        background: subtleBg,
                        borderRadius: 999,
                        padding: '2px 5px',
                        border: `1px solid ${borderCol}`
                      }}
                    >
                      <button
                        type="button"
                        aria-label={`Decrease quantity for ${prod.name}`}
                        onClick={(e) => {
                          if (!playMode) return;
                          e.stopPropagation();
                          updateCartQty(prod.id, -1);
                        }}
                        style={{ border: 'none', background: 'transparent', color: 'inherit', width: 18, height: 18, cursor: 'pointer', fontWeight: 700 }}
                      >
                        −
                      </button>
                      <span className="mono" style={{ fontSize: 10.5, fontWeight: 700, minWidth: 12, textAlign: 'center' }}>
                        {qty}
                      </span>
                      <button
                        type="button"
                        aria-label={`Increase quantity for ${prod.name}`}
                        onClick={(e) => {
                          if (!playMode) return;
                          e.stopPropagation();
                          updateCartQty(prod.id, 1);
                        }}
                        style={{ border: 'none', background: 'transparent', color: 'inherit', width: 18, height: 18, cursor: 'pointer', fontWeight: 700 }}
                      >
                        +
                      </button>
                    </div>
                  </div>
                ))}

                {/* Interactive Promo Code Bar + Itemized Totals */}
                <div
                  style={{
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: radiusPx,
                    padding: '9px 10px',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 6,
                    fontSize: 10.5
                  }}
                >
                  <div style={{ display: 'flex', gap: 6 }} onClick={(e) => { if (playMode) e.stopPropagation(); }}>
                    <input
                      aria-label="Promo code"
                      placeholder="Promo code (e.g. MEGA20)"
                      value={cartCoupon}
                      onChange={(e) => setCartCoupon(e.target.value.toUpperCase())}
                      style={{
                        flex: 1,
                        minWidth: 0,
                        background: subtleBg,
                        border: `1px solid ${borderCol}`,
                        borderRadius: 7,
                        padding: '5px 8px',
                        color: 'inherit',
                        fontSize: 10,
                        outline: 'none'
                      }}
                    />
                    <button
                      type="button"
                      onClick={() => {
                        const code = cartCoupon.trim().toUpperCase();
                        if (!code) return;
                        setCartCouponApplied(true);
                        notify(`Applied preview coupon "${code}" (20% off).`);
                      }}
                      style={{
                        border: 'none',
                        padding: '5px 10px',
                        borderRadius: 7,
                        background: `${accent}18`,
                        color: accent,
                        fontWeight: 700,
                        fontSize: 10,
                        cursor: 'pointer'
                      }}
                    >
                      {cartCouponApplied ? 'Applied' : 'Apply'}
                    </button>
                  </div>
                  <div style={{ display: 'flex', justifyContent: 'space-between', color: mutedText }}>
                    <span>Subtotal</span>
                    <span className="mono">{curSym}{subtotalNum.toFixed(2)}</span>
                  </div>
                  {cartCouponApplied && discountNum > 0 && (
                    <div style={{ display: 'flex', justifyContent: 'space-between', color: '#059669', fontWeight: 600 }}>
                      <span>Promo ({cartCoupon || 'MEGA20'})</span>
                      <span className="mono">-{curSym}{discountNum.toFixed(2)}</span>
                    </div>
                  )}
                  <div style={{ display: 'flex', justifyContent: 'space-between', color: mutedText }}>
                    <span>Delivery</span>
                    <span style={{ color: shippingCost === 0 ? '#059669' : 'inherit', fontWeight: 600 }}>
                      {shippingCost === 0 ? 'Free' : `${curSym}${shippingCost.toFixed(2)}`}
                    </span>
                  </div>
                  <div style={{ height: 1, background: borderCol }} />
                  <div style={{ display: 'flex', justifyContent: 'space-between', fontWeight: 700, fontSize: 12 }}>
                    <span>Total</span>
                    <span className="mono" style={{ color: accent }}>
                      {curSym}{(discountedSubtotal + shippingCost).toFixed(2)}
                    </span>
                  </div>
                </div>
              </>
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
                background: blockAccentBg,
                color: blockAccentInk,
                textAlign: 'center',
                padding: '10px 12px',
                borderRadius: Math.max(8, radiusPx - 2),
                fontWeight: 600,
                fontSize: 12
              }}
            >
              {renderAccentLabel((props.button_label as string) || 'Proceed to Secure Checkout')}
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
                {isRecent ? 'Recently viewed' : 'Swipe →'}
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
                      <img src={p.image} alt={p.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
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
        const isPostsFeed = props.feed_kind === 'posts';
        const limit = Math.max(1, Math.min(8, Number(props.limit) || 4));
        const tabs = Array.isArray(props.tabs) && props.tabs.length > 0
          ? (props.tabs as string[])
          : ['All', ...previewData.categories.slice(0, 3).map((c) => c.name)];
        const currentTab = tabbedFeedTab[block.id] || tabs[0];
        const filteredProducts = !isPostsFeed
          ? previewData.products.filter(
              (p) => currentTab === 'All' || p.category.toLowerCase() === currentTab.toLowerCase()
            )
          : [];
        const shownProducts = (filteredProducts.length > 0 ? filteredProducts : previewData.products).slice(0, limit);
        const filteredPosts = isPostsFeed
          ? previewData.posts.filter(
              (p) => currentTab === 'All' || p.category.toLowerCase() === currentTab.toLowerCase()
            )
          : [];
        const shownPosts = (filteredPosts.length > 0 ? filteredPosts : previewData.posts).slice(0, limit);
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
                      if (!playMode) return;
                      e.stopPropagation();
                      setTabbedFeedTab((prev) => ({ ...prev, [block.id]: t }));
                    }}
                    style={{
                      border: `1px solid ${on ? accent : borderCol}`,
                      background: on ? blockAccentBg : cardBg,
                      color: on ? blockAccentInk : 'inherit',
                      borderRadius: 999,
                      padding: '4px 10px',
                      fontSize: 10,
                      fontWeight: 600,
                      cursor: playMode ? 'pointer' : 'default',
                      whiteSpace: 'nowrap'
                    }}
                  >
                    {on ? renderAccentLabel(t) : t}
                  </button>
                );
              })}
            </div>
            {isPostsFeed ? (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
                {shownPosts.map((post) => (
                  <div
                    key={post.id}
                    onClick={(e) => {
                      if (!playMode) return;
                      e.stopPropagation();
                      setActivePostId(post.id);
                      onSelectScreen('post_detail');
                    }}
                    style={{
                      background: cardBg,
                      border: `1px solid ${borderCol}`,
                      borderRadius: radiusPx,
                      padding: 9,
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 3,
                      cursor: playMode ? 'pointer' : 'default'
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 9.5, color: accent, fontWeight: 700 }}>
                      <span>{post.category}</span>
                      <span style={{ color: mutedText, fontWeight: 500 }}>{post.read_time}</span>
                    </div>
                    <div style={{ fontSize: 11.5, fontWeight: 700, lineHeight: 1.28, fontFamily: headingFont }}>{post.title}</div>
                    <div style={{ fontSize: 10, color: mutedText, lineHeight: 1.35, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {post.excerpt}
                    </div>
                  </div>
                ))}
              </div>
            ) : (
              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                {shownProducts.map((p) => (
                  <div
                    key={p.id}
                    onClick={(e) => {
                      if (!playMode) return;
                      e.stopPropagation();
                      setActiveProductId(p.id);
                      onSelectScreen('product_detail');
                    }}
                    style={{
                      background: cardBg,
                      border: `1px solid ${borderCol}`,
                      borderRadius: radiusPx,
                      overflow: 'hidden',
                      cursor: playMode ? 'pointer' : 'default'
                    }}
                  >
                    <div style={{ height: 68, background: subtleBg, overflow: 'hidden' }}>
                      {p.image ? (
                        <img src={p.image} alt={p.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                      ) : (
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
            )}
          </div>
        );
      }

      case 'promo_banner_grid': {
        const layout = (props.layout as string) || '2-up';
        const banners = Array.isArray(props.banners) && props.banners.length > 0
          ? (props.banners as Array<{ badge?: string; title: string; subtitle?: string; cta?: string; photo?: string; image_url?: string }>)
          : [
              { badge: 'LIMITED', title: 'Desk Essentials', subtitle: 'Up to 25% off', cta: 'Shop', photo: 'keyboard' },
              { badge: 'SPONSOR', title: 'Studio Audio', subtitle: 'Free shipping', cta: 'Explore', photo: 'headphones' }
            ];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            {block.title?.trim() && block.title.trim() !== 'Promo Banner Grid' && (
              <div style={{ fontWeight: 700, fontSize: 12 }}>{block.title}</div>
            )}
            <div style={{ display: 'grid', gridTemplateColumns: layout === '1-up' ? '1fr' : '1fr 1fr', gap: 8 }}>
              {banners.map((bn, idx) => {
                const photoUrl = resolveCanvasImageUrl(
                  bn.image_url,
                  bn.photo || (idx % 2 === 0 ? 'keyboard' : 'headphones'),
                  ctx.projectMediaMap,
                  STUDIO_PHOTOS.keyboard
                );
                return (
                  <div
                    key={idx}
                    style={{
                      position: 'relative',
                      height: layout === '1-up' ? 112 : 102,
                      borderRadius: radiusPx,
                      overflow: 'hidden',
                      border: `1px solid ${borderCol}`
                    }}
                  >
                    <img src={photoUrl} alt={bn.title} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                    <div
                      style={{
                        position: 'absolute',
                        inset: 0,
                        background: 'linear-gradient(180deg, rgba(15,23,42,0.18) 0%, rgba(15,23,42,0.82) 100%)',
                        padding: 9,
                        display: 'flex',
                        flexDirection: 'column',
                        justifyContent: 'space-between',
                        color: '#fff'
                      }}
                    >
                      <span style={{ fontSize: 8.5, fontWeight: 700, letterSpacing: '0.05em', opacity: 0.9 }}>{bn.badge || 'PROMO'}</span>
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                        <div style={{ fontSize: 11.5, fontWeight: 700, lineHeight: 1.2 }}>{bn.title}</div>
                        {bn.subtitle && <div style={{ fontSize: 9.5, opacity: 0.85 }}>{bn.subtitle}</div>}
                        {bn.cta && (
                          <span
                            style={{
                              alignSelf: 'flex-start',
                              marginTop: 3,
                              fontSize: 8.8,
                              fontWeight: 700,
                              padding: '2px 7px',
                              borderRadius: 999,
                              background: 'rgba(255,255,255,0.2)',
                              color: '#ffffff'
                            }}
                          >
                            {bn.cta} →
                          </span>
                        )}
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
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
