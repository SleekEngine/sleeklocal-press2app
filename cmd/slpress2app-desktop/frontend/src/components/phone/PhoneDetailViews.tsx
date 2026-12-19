import React from 'react';
import {
  Bookmark,
  Check,
  Fingerprint,
  Flag,
  Headphones,
  Heart,
  Pause,
  Play,
  RotateCcw,
  ScanBarcode,
  Search,
  Star,
  Trash2,
  User
} from 'lucide-react';
import type { Block } from '../../types';
import { ProductArtwork, resolveEditorialPhoto } from '../StudioArt';
import type { PhoneBlockRenderContext } from './phoneTypes';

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
  const accent = block.accent || primary;
  const props = (block.props || {}) as Record<string, unknown>;
  switch (block.type) {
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

    default:
      return undefined;
  }
}
