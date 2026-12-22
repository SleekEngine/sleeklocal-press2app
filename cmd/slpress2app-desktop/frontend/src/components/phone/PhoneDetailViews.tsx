import React from 'react';
import {
  Bell,
  Bookmark,
  ChevronRight,
  Fingerprint,
  Flag,
  Headphones,
  Heart,
  LifeBuoy,
  Package,
  Pause,
  Play,
  RotateCcw,
  ScanBarcode,
  Search,
  ShieldCheck,
  Star,
  Truck,
  User
} from 'lucide-react';
import type { Block, ProductItem } from '../../types';
import { ProductArtwork, resolveEditorialPhoto } from '../../utils/studioPhotos';
import { buildAccentFill } from '../../utils/themeColor';
import type { PhoneBlockRenderContext } from './phoneTypes';

function resolveSmartVariants(prod: ProductItem, starterKit: string): { label: string; options: string[] } {
  const sig = `${prod.name} ${prod.category}`.toLowerCase();
  if (sig.includes('sneaker') || sig.includes('shoe') || sig.includes('runner') || sig.includes('footwear')) {
    return { label: 'Shoe Size', options: ['US 8', 'US 9', 'US 10', 'US 11'] };
  }
  if (sig.includes('tote') || sig.includes('bag') || sig.includes('sling') || sig.includes('pack')) {
    return { label: 'Color', options: ['Coral', 'Sand', 'Graphite'] };
  }
  if (starterKit === 'boutique-fashion' || sig.includes('trench') || sig.includes('sweater') || sig.includes('trouser') || sig.includes('shirt') || sig.includes('jacket') || sig.includes('fashion')) {
    return { label: 'Size', options: ['S', 'M', 'L', 'XL'] };
  }
  if (starterKit === 'restaurant-cafe' || sig.includes('pizza') || sig.includes('coffee') || sig.includes('espresso') || sig.includes('bowl') || sig.includes('flatbread')) {
    return { label: 'Portion', options: ['Regular', 'Large', 'Share Size'] };
  }
  if (starterKit === 'grocery-quick-add' || sig.includes('avocado') || sig.includes('egg') || sig.includes('sourdough') || sig.includes('olive')) {
    return { label: 'Pack Size', options: ['Single', '2-Pack', 'Family'] };
  }
  return { label: 'Finish', options: ['Titanium', 'Midnight', 'Silver'] };
}

export function renderDetailBlock(block: Block, ctx: PhoneBlockRenderContext): React.ReactNode | undefined {
  const {
    project,
    previewData,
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
  const fill = buildAccentFill(project.theme, phoneDark, block.accent);
  const accent = fill.solidHex;
  const blockAccentBg = fill.background;
  const blockAccentInk = fill.ink;
  const props = (block.props || {}) as Record<string, unknown>;
  switch (block.type) {
      case 'product_detail': {
        const prod = previewData.products.find((p) => p.id === activeProductId) || previewData.products[0];
        if (!prod) {
          return (
            <div style={{ textAlign: 'center', padding: '24px 14px', background: cardBg, border: `1px solid ${borderCol}`, borderRadius: radiusPx, fontSize: 11.5, color: mutedText }}>
              No product selected yet. Connect WooCommerce or pick a Commerce starter kit to preview product details.
            </div>
          );
        }
        const isFav = Boolean(wishlisted[prod.id]);
        const smartVar = resolveSmartVariants(prod, project.starter_kit);
        const variants = smartVar.options;
        const currentVar = variants.includes(selectedVariant) ? selectedVariant : variants[0];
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
                  if (!playMode) return;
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

            {/* Category-Matched Variant Attribute Chips */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
              <span style={{ fontSize: 10, fontWeight: 600, color: mutedText }}>
                {smartVar.label}: <strong style={{ color: 'inherit' }}>{currentVar}</strong>
              </span>
              <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                {variants.map((v) => {
                  const active = v === currentVar;
                  return (
                    <button
                      key={v}
                      onClick={(e) => {
                        if (!playMode) return;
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

            {/* Delivery & Protection Trust Row */}
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: '1fr 1fr',
                gap: 6,
                background: cardBg,
                border: `1px solid ${borderCol}`,
                borderRadius: Math.max(8, radiusPx - 2),
                padding: '7px 9px',
                fontSize: 9.5,
                color: mutedText
              }}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, fontWeight: 600 }}>
                <Truck size={11} color={accent} /> Fast Delivery
              </span>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, fontWeight: 600 }}>
                <ShieldCheck size={11} color={accent} /> Easy 30-Day Returns
              </span>
            </div>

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
                background: blockAccentBg,
                color: blockAccentInk,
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

      case 'post_detail': {
        const post = previewData.posts.find((p) => p.id === activePostId) || previewData.posts[0];
        if (!post) {
          return (
            <div
              style={{
                background: cardBg,
                border: `1px solid ${borderCol}`,
                borderRadius: radiusPx,
                padding: 14,
                display: 'flex',
                flexDirection: 'column',
                gap: 5
              }}
            >
              <div style={{ fontSize: 10, fontWeight: 700, color: accent, textTransform: 'uppercase' }}>Article Reader</div>
              <div style={{ fontWeight: 700, fontSize: 14, fontFamily: headingFont }}>No articles loaded yet</div>
              <div style={{ fontSize: 11, color: mutedText, lineHeight: 1.45 }}>
                Connect your WordPress site or publish a post to preview the full article layout here.
              </div>
            </div>
          );
        }
        const ttsEnabled = Boolean(props.enable_tts ?? project.publish.enable_tts);
        const leadImg = post.image || resolveEditorialPhoto(project.starter_kit);
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <span style={{ fontSize: 10, fontWeight: 700, color: accent, textTransform: 'uppercase' }}>{post.category}</span>
              <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                <button
                  onClick={(e) => {
                    if (!playMode) return;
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
                    if (!playMode) return;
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
                onClick={(e) => { if (playMode) e.stopPropagation(); }}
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
                    background: blockAccentBg,
                    color: blockAccentInk,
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
                  <div style={{ fontSize: 9, color: mutedText }}>Audio narration · Offline ready</div>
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
              <span>• Crisp mobile typography with instant reading controls</span>
              <span>• Saved automatically for offline flights and commutes</span>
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
        const searchPostsMode = (block.data_binding || '').startsWith('wp:') || previewData.products.length === 0;
        const derivedRecents =
          previewData.categories.length > 0
            ? previewData.categories.slice(0, 3).map((c) => c.name)
            : searchPostsMode
              ? ['Latest', 'Guides', 'Featured']
              : ['Sneakers', 'Audio', 'Watches'];
        const recents = Array.isArray(props.recent_searches)
          ? (props.recent_searches as string[])
          : derivedRecents;
        const q = searchQuery.trim().toLowerCase();
        const productMatches = searchPostsMode
          ? []
          : previewData.products.filter((p) => !q || p.name.toLowerCase().includes(q) || p.category.toLowerCase().includes(q));
        const postMatches = searchPostsMode
          ? previewData.posts.filter((p) => !q || p.title.toLowerCase().includes(q) || p.category.toLowerCase().includes(q))
          : [];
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
                placeholder={(typeof props.placeholder === 'string' && props.placeholder.trim()) || block.title}
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                onClick={(e) => { if (playMode) e.stopPropagation(); }}
              />
              {barcodeEnabled && (
                <button
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    notify('Opens the phone camera to scan a product barcode and jump to its page.');
                  }}
                  title="Scan product barcode"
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
                  <span>Scan</span>
                </button>
)}
            </div>

            {/* Recent Search Chips */}
            <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap', alignItems: 'center' }}>
              <span style={{ fontSize: 9.5, color: mutedText }}>Popular:</span>
              {recents.map((term) => (
                <button
                  key={term}
                  onClick={(e) => {
                    if (!playMode) return;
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

            {searchPostsMode ? (
              postMatches.length > 0 ? (
                postMatches.slice(0, 4).map((post) => (
                  <button
                    key={post.id}
                    type="button"
                    onClick={(e) => {
                      if (playMode) {
                        e.stopPropagation();
                        setActivePostId(post.id);
                        onSelectScreen('post_detail');
                      }
                    }}
                    style={{
                      padding: '8px 10px',
                      borderRadius: 9,
                      background: cardBg,
                      border: `1px solid ${borderCol}`,
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 2,
                      textAlign: 'left',
                      color: 'inherit',
                      cursor: 'pointer'
                    }}
                  >
                    <span style={{ fontSize: 9.5, fontWeight: 700, color: accent }}>{post.category} · {post.read_time}</span>
                    <span style={{ fontWeight: 600, fontSize: 11.5 }}>{post.title}</span>
                  </button>
                ))
              ) : (
                <div style={{ fontSize: 11, color: mutedText, padding: '10px 4px', textAlign: 'center' }}>
                  No matching articles for “{searchQuery}”.
                </div>
              )
            ) : productMatches.length > 0 ? (
              productMatches.slice(0, 4).map((m) => (
                <button
                  key={m.id}
                  type="button"
                  onClick={(e) => {
                    if (playMode) {
                      e.stopPropagation();
                      setActiveProductId(m.id);
                      onSelectScreen('product_detail');
                    }
                  }}
                  style={{
                    padding: '8px 10px',
                    borderRadius: 9,
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'center',
                    fontSize: 11.5,
                    color: 'inherit',
                    cursor: 'pointer'
                  }}
                >
                  <span style={{ fontWeight: 600 }}>{m.name}</span>
                  <span style={{ color: accent, fontWeight: 700 }}>{m.price}</span>
                </button>
              ))
            ) : (
              <div style={{ fontSize: 11, color: mutedText, padding: '10px 4px', textAlign: 'center' }}>
                No matching products for “{searchQuery}”.
              </div>
            )}
          </div>
);
      }

      case 'profile_card': {
        const bioEnabled = Boolean(props.enable_biometric ?? project.publish.enable_biometric);
        const firstProd = previewData.products[0];
        const isCommerceApp = Boolean(firstProd || ['modern-shop', 'boutique-fashion', 'grocery-quick-add', 'restaurant-cafe'].includes(project.starter_kit));
        const quickTiles = isCommerceApp
          ? [
              { label: 'Orders', sub: '2 active', icon: <Package size={13} color={accent} /> },
              { label: 'Wishlist', sub: `${Object.values(wishlisted).filter(Boolean).length || 3} saved`, icon: <Heart size={13} color={accent} /> },
              { label: 'Saved', sub: '4 reads', icon: <Bookmark size={13} color={accent} /> },
              { label: 'Support', sub: 'Live help', icon: <LifeBuoy size={13} color={accent} /> }
            ]
          : [
              { label: 'Saved', sub: '4 items', icon: <Bookmark size={13} color={accent} /> },
              { label: 'Alerts', sub: 'Enabled', icon: <Bell size={13} color={accent} /> },
              { label: 'Audio', sub: 'Ready', icon: <Headphones size={13} color={accent} /> },
              { label: 'Support', sub: 'Contact us', icon: <LifeBuoy size={13} color={accent} /> }
            ];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
            {/* Friendly Member Header (Zero Developer Jargon!) */}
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
                  width: 38,
                  height: 38,
                  borderRadius: 999,
                  background: blockAccentBg,
                  color: blockAccentInk,
                  display: 'grid',
                  placeItems: 'center',
                  fontWeight: 700,
                  fontSize: 13,
                  flexShrink: 0
                }}
              >
                AR
              </div>
              <div style={{ flex: 1, minWidth: 0 }}>
                <div style={{ fontWeight: 700, fontSize: 12.5 }}>Alex Rivera</div>
                <div style={{ fontSize: 10, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  alex@{(project.slug || 'member').replace(/[^a-z0-9]/g, '')}.com · Signed in
                </div>
              </div>
              <User size={13} color={mutedText} />
            </div>

            {/* 2x2 Quick Action Tiles */}
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
              {quickTiles.map((tile) => (
                <div
                  key={tile.label}
                  style={{
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: Math.max(8, radiusPx - 2),
                    padding: '8px 10px',
                    display: 'flex',
                    alignItems: 'center',
                    gap: 8
                  }}
                >
                  <span
                    style={{
                      width: 26,
                      height: 26,
                      borderRadius: 8,
                      background: `${accent}16`,
                      display: 'grid',
                      placeItems: 'center',
                      flexShrink: 0
                    }}
                  >
                    {tile.icon}
                  </span>
                  <div style={{ minWidth: 0 }}>
                    <div style={{ fontSize: 11, fontWeight: 600, lineHeight: 1.2 }}>{tile.label}</div>
                    <div style={{ fontSize: 9.5, color: mutedText }}>{tile.sub}</div>
                  </div>
                </div>
              ))}
            </div>

            {/* 1-Tap Re-Order (Commerce Apps Only) */}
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
                  <div style={{ fontSize: 9.5, color: mutedText }}>Recent Order #4082 · Delivered</div>
                  <div style={{ fontSize: 11, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {firstProd.name}
                  </div>
                </div>
                <button
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    addToCart(firstProd.id, firstProd.name);
                  }}
                  style={{
                    border: 'none',
                    background: blockAccentBg,
                    color: blockAccentInk,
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
                  <span>Buy Again</span>
                </button>
              </div>
            )}

            {/* Clean Consumer Settings Rows */}
            <div
              style={{
                background: cardBg,
                border: `1px solid ${borderCol}`,
                borderRadius: radiusPx,
                padding: '9px 11px',
                display: 'flex',
                flexDirection: 'column',
                gap: 8,
                fontSize: 11
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 500 }}>
                  <Bell size={12} color={accent} /> Notifications &amp; Alerts
                </span>
                <ChevronRight size={12} color={mutedText} />
              </div>
              <div style={{ height: 1, background: borderCol }} />
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 500 }}>
                  <Fingerprint size={12} color={accent} /> App Lock (Face ID / Touch ID)
                </span>
                <span
                  style={{
                    fontSize: 9.5,
                    fontWeight: 700,
                    padding: '1.5px 7px',
                    borderRadius: 999,
                    background: bioEnabled ? `${accent}20` : subtleBg,
                    color: bioEnabled ? accent : mutedText
                  }}
                >
                  {bioEnabled ? 'On' : 'Off'}
                </span>
              </div>
              <div style={{ height: 1, background: borderCol }} />
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', color: '#ef4444' }}>
                <span style={{ fontWeight: 600, fontSize: 10.5 }}>Delete Account</span>
                <ChevronRight size={12} color="#ef4444" />
              </div>
            </div>
          </div>
        );
      }

    default:
      return undefined;
  }
}

export const PhoneDetailBlockView: React.FC<{ block: Block; ctx: PhoneBlockRenderContext }> = ({ block, ctx }) => {
  return <>{renderDetailBlock(block, ctx) ?? null}</>;
};
