import React, { useEffect, useMemo, useRef, useState } from 'react';
import {
  Bell,
  Bookmark,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  ChevronUp,
  Copy,
  Edit3,
  Fingerprint,
  Flag,
  Headphones,
  Heart,
  LifeBuoy,
  Package,
  Pause,
  Play,
  Plus,
  RotateCcw,
  ScanBarcode,
  Search,
  ShieldCheck,
  Star,
  Truck,
  User,
  X
} from 'lucide-react';
import type { Block, ProductAttributeItem, ProductItem, ProductReviewItem, ProductSpecItem } from '../../types';
import { ProductArtwork, resolveCanvasImageUrl, resolveEditorialPhoto, resolveProductPhoto } from '../../utils/studioPhotos';
import { buildAccentFill } from '../../utils/themeColor';
import type { PhoneBlockRenderContext } from './phoneTypes';

const PDP_COLOR_SWATCH_MAP: Record<string, string> = {
  black: '#111827',
  white: '#F8FAFC',
  navy: '#1E3A8A',
  blue: '#2563EB',
  cobalt: '#1D4ED8',
  coral: '#F97316',
  red: '#DC2626',
  crimson: '#B91C1C',
  rose: '#F43F5E',
  pink: '#EC4899',
  emerald: '#059669',
  green: '#16A34A',
  sage: '#84A98C',
  olive: '#65A30D',
  gold: '#D97706',
  amber: '#F59E0B',
  yellow: '#EAB308',
  orange: '#EA580C',
  purple: '#7C3AED',
  violet: '#8B5CF6',
  lavender: '#A78BFA',
  teal: '#0D9488',
  cyan: '#06B6D4',
  mint: '#34D399',
  brown: '#78350F',
  tan: '#D2B48C',
  beige: '#E5D3B3',
  sand: '#D6C5A9',
  cream: '#FFFDD0',
  camel: '#C19A6B',
  ivory: '#FFFFF0',
  charcoal: '#374151',
  graphite: '#4B5563',
  slate: '#64748B',
  silver: '#CBD5E1',
  titanium: '#94A3B8',
  gray: '#6B7280',
  grey: '#6B7280',
  khaki: '#BDB76B',
  burgundy: '#800020',
  maroon: '#7F1D1D',
  indigo: '#4F46E5',
  peach: '#FDBA74',
  terracotta: '#C2410C',
  espresso: '#3B2314'
};

function isColorAttrName(name: string, slug?: string): boolean {
  const key = `${name} ${slug || ''}`.toLowerCase();
  return key.includes('color') || key.includes('colour') || key.includes('finish') || key.includes('shade');
}

function resolveColorSwatchHex(opt: string): string | null {
  const raw = opt.trim();
  if (/^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(raw)) return raw;
  const lower = raw.toLowerCase();
  if (PDP_COLOR_SWATCH_MAP[lower]) return PDP_COLOR_SWATCH_MAP[lower];
  for (const w of lower.split(/[\s/_-]+/)) {
    if (PDP_COLOR_SWATCH_MAP[w]) return PDP_COLOR_SWATCH_MAP[w];
  }
  return null;
}

function isLightSwatchHex(hex: string): boolean {
  const clean = hex.replace('#', '');
  const full = clean.length === 3 ? clean[0] + clean[0] + clean[1] + clean[1] + clean[2] + clean[2] : clean;
  if (full.length !== 6) return false;
  const r = parseInt(full.slice(0, 2), 16);
  const g = parseInt(full.slice(2, 4), 16);
  const b = parseInt(full.slice(4, 6), 16);
  return (0.299 * r + 0.587 * g + 0.114 * b) / 255 > 0.68;
}

function parsePriceNumber(raw?: string): number {
  if (!raw) return 0;
  const cleaned = raw.replace(/[^0-9.]/g, '');
  const n = parseFloat(cleaned);
  return Number.isFinite(n) ? n : 0;
}

function resolveSmartVariantGroups(prod: ProductItem, starterKit: string): ProductAttributeItem[] {
  if (prod.attributes && prod.attributes.length > 0) {
    return prod.attributes;
  }
  const sig = `${prod.name} ${prod.category}`.toLowerCase();
  if (sig.includes('sneaker') || sig.includes('shoe') || sig.includes('runner') || sig.includes('footwear')) {
    return [
      { name: 'Color', slug: 'pa_color', options: ['Coral', 'Cobalt', 'Charcoal', 'Sand'] },
      { name: 'Shoe Size', slug: 'pa_size', options: ['US 8', 'US 9', 'US 10', 'US 11'] }
    ];
  }
  if (sig.includes('tote') || sig.includes('bag') || sig.includes('sling') || sig.includes('pack')) {
    return [{ name: 'Color', slug: 'pa_color', options: ['Coral', 'Sand', 'Graphite'] }];
  }
  if (starterKit === 'boutique-fashion' || sig.includes('trench') || sig.includes('sweater') || sig.includes('trouser') || sig.includes('shirt') || sig.includes('jacket') || sig.includes('fashion')) {
    return [
      { name: 'Color', slug: 'pa_color', options: ['Sand', 'Charcoal', 'Olive'] },
      { name: 'Size', slug: 'pa_size', options: ['S', 'M', 'L', 'XL'] }
    ];
  }
  if (starterKit === 'restaurant-cafe' || sig.includes('pizza') || sig.includes('coffee') || sig.includes('espresso') || sig.includes('bowl') || sig.includes('flatbread')) {
    return [{ name: 'Portion', options: ['Regular', 'Large', 'Share Size'] }];
  }
  if (starterKit === 'grocery-quick-add' || sig.includes('avocado') || sig.includes('egg') || sig.includes('sourdough') || sig.includes('olive')) {
    return [{ name: 'Pack Size', options: ['Single', '2-Pack', 'Family'] }];
  }
  return [{ name: 'Finish', slug: 'pa_color', options: ['Titanium', 'Black', 'Silver'] }];
}

const ProductDetailPreview: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
}> = ({ block, ctx, accent, blockAccentBg, blockAccentInk }) => {
  const {
    project,
    previewData,
    projectMediaMap,
    playMode,
    phoneDark,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    headingFont,
    recentlyAdded,
    activeProductId,
    setActiveProductId,
    setSelectedVariant,
    addToCart,
    notify
  } = ctx;

  const props = (block.props || {}) as Record<string, unknown>;
  const pdpPreset =
    props.pdp_preset === 'editorial' ? 'editorial' : props.pdp_preset === 'compact' ? 'compact' : 'classic';
  const detailsStyle = props.details_style === 'accordion' ? 'accordion' : 'tabs';
  const showSpecs = props.show_specs !== false;
  const showReviews = props.show_reviews !== false;
  const showRelated = props.show_related !== false;
  const showRecent = props.show_recent !== false;
  const showTrustBar = props.show_trust_bar !== false;
  const showSkuStock = props.show_sku_stock !== false;
  const showSizeGuide = props.show_size_guide === true;
  const sizeGuideSlug =
    typeof props.size_guide_slug === 'string' && props.size_guide_slug.trim()
      ? props.size_guide_slug.trim()
      : 'size-guide';
  const trustLine1 =
    typeof props.trust_item_1 === 'string' && props.trust_item_1.trim()
      ? props.trust_item_1.trim()
      : 'Free shipping on qualifying orders';
  const trustLine2 =
    typeof props.trust_item_2 === 'string' && props.trust_item_2.trim()
      ? props.trust_item_2.trim()
      : '30-day easy returns · Secure checkout';

  const prod = previewData.products.find((p) => p.id === activeProductId) || previewData.products[0];

  const [activePhotoIdx, setActivePhotoIdx] = useState(0);
  const [lightboxOpen, setLightboxOpen] = useState(false);
  const [sizeGuideOpen, setSizeGuideOpen] = useState(false);
  const [skuCopied, setSkuCopied] = useState(false);
  const [chosenAttrs, setChosenAttrs] = useState<Record<string, string>>({});
  const [activeTab, setActiveTab] = useState<'description' | 'specs' | 'reviews'>('description');
  const [openAccordions, setOpenAccordions] = useState<Record<string, boolean>>({
    description: true,
    specs: false,
    reviews: true
  });
  const [writeReviewOpen, setWriteReviewOpen] = useState(false);
  const [draftRating, setDraftRating] = useState(5);
  const [draftName, setDraftName] = useState('');
  const [draftText, setDraftText] = useState('');
  const [reviewSubmitted, setReviewSubmitted] = useState(false);
  const [customReviewsByProduct, setCustomReviewsByProduct] = useState<Record<string, ProductReviewItem[]>>({});
  const reviewsRef = useRef<HTMLDivElement | null>(null);
  const skuTimerRef = useRef<number | null>(null);
  const reviewScrollTimerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (skuTimerRef.current !== null) window.clearTimeout(skuTimerRef.current);
      if (reviewScrollTimerRef.current !== null) window.clearTimeout(reviewScrollTimerRef.current);
    };
  }, []);

  useEffect(() => {
    if (!playMode) {
      setLightboxOpen(false);
      setSizeGuideOpen(false);
      setWriteReviewOpen(false);
    }
  }, [playMode]);

  useEffect(() => {
    setLightboxOpen(false);
    setSizeGuideOpen(false);
    setWriteReviewOpen(false);
    setReviewSubmitted(false);
    setActivePhotoIdx(0);
    setChosenAttrs({});
  }, [prod?.id, ctx.screen.id, ctx.project.slug]);

  useEffect(() => {
    setCustomReviewsByProduct({});
  }, [ctx.project.slug]);

  const customReviews = prod ? (customReviewsByProduct[prod.id] || []) : [];

  const galleryUrls = useMemo(() => {
    if (!prod) return [] as string[];
    const list: string[] = [];
    if (prod.gallery && prod.gallery.length > 0) {
      for (const entry of prod.gallery) {
        const resolved = resolveCanvasImageUrl(entry, entry, projectMediaMap);
        if (resolved && !list.includes(resolved)) list.push(resolved);
      }
    }
    if (list.length === 0) {
      if (prod.image) {
        list.push(prod.image);
      } else {
        const fallback = resolveProductPhoto(prod.id, prod.name, prod.category);
        if (fallback) list.push(fallback);
      }
    }
    return list;
  }, [prod, projectMediaMap]);

  if (!prod) {
    return (
      <div style={{ textAlign: 'center', padding: '24px 14px', background: cardBg, border: `1px solid ${borderCol}`, borderRadius: radiusPx, fontSize: 11.5, color: mutedText }}>
        No product selected yet. Connect WooCommerce or pick a Commerce starter kit to preview product details.
      </div>
    );
  }

  const safePhotoIdx = Math.min(activePhotoIdx, Math.max(0, galleryUrls.length - 1));
  const currentHeroSrc = galleryUrls[safePhotoIdx] || '';
  const attrGroups = resolveSmartVariantGroups(prod, project.starter_kit);
  const priceNum = parsePriceNumber(prod.price);
  const regularNum = parsePriceNumber(prod.regular_price);
  const salePct = regularNum > priceNum && regularNum > 0 ? Math.round(((regularNum - priceNum) / regularNum) * 100) : 0;

  const skuText = prod.sku || `SKU-${String(prod.id || '').toUpperCase()}-26`;
  const reviewCount = (prod.rating_count || 128) + customReviews.length;
  const specRows: ProductSpecItem[] =
    prod.specs && prod.specs.length > 0
      ? prod.specs
      : [
          { label: 'Category', value: prod.category },
          { label: 'SKU', value: skuText },
          ...attrGroups.map((a) => ({ label: a.name, value: a.options.join(', ') }))
        ];

  const baseReviews: ProductReviewItem[] =
    prod.reviews && prod.reviews.length > 0
      ? prod.reviews
      : [
          {
            reviewer: 'Marcus Vance',
            rating: 5,
            date: 'Dec 18, 2026',
            verified: true,
            text: `Superb quality and exact sizing. The ${prod.name} arrived fast and feels built to last.`
          },
          {
            reviewer: 'Aisha Rahman',
            rating: 5,
            date: 'Dec 09, 2026',
            verified: true,
            text: 'Clean materials and great everyday comfort. Would gladly order again.'
          }
        ];
  const allReviews = [...customReviews, ...baseReviews];

  const histogram = [
    { star: 5, pct: 78 },
    { star: 4, pct: 15 },
    { star: 3, pct: 5 },
    { star: 2, pct: 1 },
    { star: 1, pct: 1 }
  ];

  const siblingProducts = previewData.products.filter((p) => p.id !== prod.id);
  const relatedProducts = siblingProducts.slice(0, 4);
  const recentProducts = siblingProducts.slice(1, 5).length > 0 ? siblingProducts.slice(1, 5) : siblingProducts.slice(0, 3);

  const heroHeight = pdpPreset === 'editorial' ? 296 : pdpPreset === 'compact' ? 186 : 248;
  const heroEdgeStyle: React.CSSProperties =
    pdpPreset === 'editorial'
      ? { marginLeft: -14, marginRight: -14, marginTop: -10, borderRadius: 0 }
      : { borderRadius: radiusPx };

  const rawDesc = String(prod.description || prod.short_description || prod.short_desc || '');
  const descLines = rawDesc.split('\n').map((l) => l.trim()).filter(Boolean);
  const descParagraphs = descLines.filter((l) => !l.startsWith('•') && !l.startsWith('- '));
  const descBullets = descLines
    .filter((l) => l.startsWith('•') || l.startsWith('- '))
    .map((l) => l.replace(/^[•-]\s*/, ''));

  const handleCopySku = (e: React.MouseEvent) => {
    if (!playMode) return;
    e.stopPropagation();
    try {
      void navigator.clipboard?.writeText(skuText);
    } catch {
      // Ignore clipboard unavailability in preview
    }
    setSkuCopied(true);
    notify(`Copied SKU ${skuText}`);
    if (skuTimerRef.current !== null) window.clearTimeout(skuTimerRef.current);
    skuTimerRef.current = window.setTimeout(() => {
      skuTimerRef.current = null;
      setSkuCopied(false);
    }, 1600);
  };

  const jumpToReviews = (e: React.MouseEvent) => {
    if (!playMode || !showReviews) return;
    e.stopPropagation();
    setActiveTab('reviews');
    setOpenAccordions((prev) => ({ ...prev, reviews: true }));
    if (reviewScrollTimerRef.current !== null) window.clearTimeout(reviewScrollTimerRef.current);
    reviewScrollTimerRef.current = window.setTimeout(() => {
      reviewScrollTimerRef.current = null;
      reviewsRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }, 40);
  };

  const availableSections: Array<{ id: 'description' | 'specs' | 'reviews'; label: string }> = [
    { id: 'description', label: 'Description' },
    ...(showSpecs ? [{ id: 'specs' as const, label: `Specs (${specRows.length})` }] : []),
    ...(showReviews ? [{ id: 'reviews' as const, label: `Reviews (${reviewCount})` }] : [])
  ];

  const renderDescriptionSection = () => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6, paddingTop: 8 }}>
      {descParagraphs.map((para, i) => (
        <p key={i} style={{ margin: 0, fontSize: 11.5, color: mutedText, lineHeight: 1.55 }}>
          {para}
        </p>
      ))}
      {descBullets.length > 0 && (
        <ul style={{ margin: '2px 0 0', paddingLeft: 16, display: 'flex', flexDirection: 'column', gap: 4 }}>
          {descBullets.map((item, i) => (
            <li key={i} style={{ fontSize: 11, color: mutedText, lineHeight: 1.45 }}>
              {item}
            </li>
          ))}
        </ul>
      )}
    </div>
  );

  const renderSpecsSection = () => (
    <div
      style={{
        marginTop: 8,
        border: `1px solid ${borderCol}`,
        borderRadius: Math.max(8, radiusPx - 2),
        overflow: 'hidden'
      }}
    >
      {specRows.map((row, idx) => (
        <div
          key={`${row.label}-${idx}`}
          style={{
            display: 'grid',
            gridTemplateColumns: '42% 1fr',
            gap: 8,
            padding: '7px 10px',
            fontSize: 10.5,
            background: idx % 2 === 0 ? cardBg : subtleBg,
            borderTop: idx === 0 ? 'none' : `1px solid ${borderCol}`
          }}
        >
          <span style={{ fontWeight: 700 }}>{row.label}</span>
          <span style={{ color: mutedText }}>{row.value}</span>
        </div>
      ))}
    </div>
  );

  const renderReviewsSection = () => (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8, paddingTop: 8 }}>
      <div
        style={{
          background: cardBg,
          border: `1px solid ${borderCol}`,
          borderRadius: Math.max(8, radiusPx - 2),
          padding: '9px 10px',
          display: 'flex',
          flexDirection: 'column',
          gap: 7
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
            <span style={{ fontSize: 20, fontWeight: 800, fontVariantNumeric: 'tabular-nums' }}>
              {prod.rating.toFixed(1)}
            </span>
            <div>
              <div style={{ display: 'flex', gap: 1.5 }}>
                {[1, 2, 3, 4, 5].map((s) => (
                  <Star key={s} size={10} fill="#f59e0b" color="#f59e0b" />
                ))}
              </div>
              <div style={{ fontSize: 9.5, color: mutedText }}>{reviewCount} reviews</div>
            </div>
          </div>
          <button
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              setReviewSubmitted(false);
              setWriteReviewOpen(true);
            }}
            style={{
              border: 'none',
              background: blockAccentBg,
              color: blockAccentInk,
              borderRadius: 8,
              padding: '5px 9px',
              fontSize: 10,
              fontWeight: 700,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 4,
              cursor: 'pointer'
            }}
          >
            <Edit3 size={10} />
            <span>Write a Review</span>
          </button>
        </div>

        <div style={{ display: 'flex', flexDirection: 'column', gap: 3.5 }}>
          {histogram.map((row) => (
            <div key={row.star} style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 9.5, fontVariantNumeric: 'tabular-nums' }}>
              <span style={{ width: 18, color: mutedText }}>{row.star}★</span>
              <div style={{ flex: 1, height: 5, borderRadius: 999, background: subtleBg, overflow: 'hidden' }}>
                <div style={{ width: `${row.pct}%`, height: '100%', background: '#f59e0b', borderRadius: 999 }} />
              </div>
              <span style={{ width: 24, textAlign: 'right', color: mutedText }}>{row.pct}%</span>
            </div>
          ))}
        </div>
      </div>

      <div style={{ display: 'flex', flexDirection: 'column', borderTop: `1px solid ${borderCol}` }}>
        {allReviews.map((rev, idx) => (
          <div
            key={`${rev.reviewer}-${idx}`}
            style={{
              padding: '8px 0',
              borderBottom: `1px solid ${borderCol}`,
              display: 'flex',
              flexDirection: 'column',
              gap: 3
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 5, minWidth: 0 }}>
                <span style={{ fontSize: 11, fontWeight: 700, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {rev.reviewer}
                </span>
                {rev.verified && (
                  <span
                    style={{
                      display: 'inline-flex',
                      alignItems: 'center',
                      gap: 2.5,
                      fontSize: 8.5,
                      fontWeight: 700,
                      color: '#059669',
                      background: 'rgba(5,150,105,0.14)',
                      padding: '1px 5px',
                      borderRadius: 999,
                      flexShrink: 0
                    }}
                  >
                    <CheckCircle2 size={8.5} /> Verified
                  </span>
                )}
              </div>
              <span style={{ fontSize: 9.5, color: mutedText, flexShrink: 0 }}>{rev.date}</span>
            </div>
            <div style={{ display: 'flex', gap: 1.5 }}>
              {[1, 2, 3, 4, 5].map((s) => (
                <Star
                  key={s}
                  size={9.5}
                  fill={s <= rev.rating ? '#f59e0b' : 'none'}
                  color={s <= rev.rating ? '#f59e0b' : mutedText}
                />
              ))}
            </div>
            <div style={{ fontSize: 10.5, color: mutedText, lineHeight: 1.45 }}>{rev.text}</div>
          </div>
        ))}
      </div>
    </div>
  );

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 11 }}>
      {/* Hero Gallery + Counter + Thumbnails */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
        <div
          onClick={(e) => {
            if (!playMode) return;
            e.stopPropagation();
            setLightboxOpen(true);
          }}
          style={{
            height: heroHeight,
            overflow: 'hidden',
            background: subtleBg,
            position: 'relative',
            cursor: playMode ? 'zoom-in' : 'default',
            ...heroEdgeStyle
          }}
        >
          {currentHeroSrc ? (
            <img
              src={currentHeroSrc}
              alt={prod.name}
              loading="lazy"
              decoding="async"
              style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
            />
          ) : (
            <ProductArtwork id={prod.id} name={prod.name} category={prod.category} accent={accent} />
          )}

          {salePct > 0 && (
            <span
              style={{
                position: 'absolute',
                top: 10,
                left: 10,
                background: '#dc2626',
                color: '#ffffff',
                fontSize: 10,
                fontWeight: 800,
                padding: '3px 8px',
                borderRadius: 999,
                fontVariantNumeric: 'tabular-nums'
              }}
            >
              -{salePct}%
            </span>
          )}

          {galleryUrls.length > 1 && (
            <span
              style={{
                position: 'absolute',
                bottom: 10,
                right: 10,
                background: 'rgba(15, 23, 42, 0.72)',
                color: '#ffffff',
                fontSize: 9.5,
                fontWeight: 700,
                padding: '2.5px 8px',
                borderRadius: 999,
                fontVariantNumeric: 'tabular-nums'
              }}
            >
              {safePhotoIdx + 1} / {galleryUrls.length}
            </span>
          )}
        </div>

        {galleryUrls.length > 1 && (
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <div style={{ display: 'flex', gap: 6, overflowX: 'auto' }}>
              {galleryUrls.map((src, idx) => {
                const active = idx === safePhotoIdx;
                return (
                  <button
                    key={`${src}-${idx}`}
                    type="button"
                    aria-label={`View photo ${idx + 1}`}
                    onClick={(e) => {
                      e.stopPropagation();
                      setActivePhotoIdx(idx);
                    }}
                    style={{
                      width: 44,
                      height: 44,
                      padding: 0,
                      borderRadius: 8,
                      overflow: 'hidden',
                      border: `2px solid ${active ? accent : borderCol}`,
                      opacity: active ? 1 : 0.7,
                      cursor: 'pointer',
                      flexShrink: 0,
                      background: subtleBg
                    }}
                  >
                    <img src={src} alt="" loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                  </button>
                );
              })}
            </div>
            <div style={{ display: 'flex', gap: 4, flexShrink: 0 }}>
              {galleryUrls.map((_, idx) => (
                <span
                  key={idx}
                  style={{
                    width: idx === safePhotoIdx ? 14 : 5,
                    height: 5,
                    borderRadius: 999,
                    background: idx === safePhotoIdx ? accent : borderCol
                  }}
                />
              ))}
            </div>
          </div>
        )}
      </div>

      {/* Above-the-Fold Identity, Stock, SKU, Title, Rating & Price */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
        <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 5 }}>
          <span
            style={{
              fontSize: 9.5,
              fontWeight: 700,
              color: mutedText,
              background: subtleBg,
              padding: '2.5px 7px',
              borderRadius: 999,
              textTransform: 'uppercase'
            }}
          >
            {prod.category}
          </span>
          {showSkuStock && (
            <>
              <span
                style={{
                  fontSize: 9.5,
                  fontWeight: 700,
                  padding: '2.5px 7px',
                  borderRadius: 999,
                  background: !prod.in_stock
                    ? 'rgba(220,38,38,0.14)'
                    : prod.stock_quantity && prod.stock_quantity <= 10
                      ? 'rgba(217,119,6,0.14)'
                      : 'rgba(5,150,105,0.14)',
                  color: !prod.in_stock
                    ? '#dc2626'
                    : prod.stock_quantity && prod.stock_quantity <= 10
                      ? '#d97706'
                      : '#059669'
                }}
              >
                {!prod.in_stock
                  ? 'Out of Stock'
                  : prod.stock_quantity && prod.stock_quantity <= 10
                    ? `Only ${prod.stock_quantity} left`
                    : 'In Stock'}
              </span>
              <button
                type="button"
                onClick={handleCopySku}
                style={{
                  border: 'none',
                  background: skuCopied ? 'rgba(5,150,105,0.14)' : subtleBg,
                  color: skuCopied ? '#059669' : mutedText,
                  fontSize: 9.5,
                  fontWeight: 600,
                  padding: '2.5px 7px',
                  borderRadius: 999,
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: 3.5,
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                {skuCopied ? <Check size={9.5} strokeWidth={3} /> : <Copy size={9} />}
                <span>{skuCopied ? 'Copied' : `SKU: ${skuText}`}</span>
              </button>
            </>
          )}
        </div>

        <div style={{ fontWeight: 800, fontSize: 16.5, lineHeight: 1.25, fontFamily: headingFont }}>
          {prod.name}
        </div>

        {showReviews && (
          <button
            type="button"
            onClick={jumpToReviews}
            style={{
              border: 'none',
              background: 'transparent',
              padding: 0,
              alignSelf: 'flex-start',
              display: 'inline-flex',
              alignItems: 'center',
              gap: 4,
              fontSize: 11,
              color: 'inherit',
              cursor: playMode ? 'pointer' : 'default'
            }}
          >
            <Star size={11.5} fill="#f59e0b" color="#f59e0b" />
            <strong style={{ fontVariantNumeric: 'tabular-nums' }}>{prod.rating.toFixed(1)}</strong>
            <span style={{ color: mutedText }}>({reviewCount} reviews)</span>
            <ChevronRight size={11} color={mutedText} />
          </button>
        )}

        <div style={{ display: 'flex', alignItems: 'baseline', gap: 7, flexWrap: 'wrap' }}>
          <span style={{ fontWeight: 800, fontSize: 19, color: accent, fontVariantNumeric: 'tabular-nums' }}>
            {prod.price}
          </span>
          {prod.regular_price && prod.regular_price !== prod.price && (
            <span style={{ fontSize: 12, color: mutedText, textDecoration: 'line-through', fontVariantNumeric: 'tabular-nums' }}>
              {prod.regular_price}
            </span>
          )}
          {salePct > 0 && (
            <span
              style={{
                fontSize: 10,
                fontWeight: 800,
                color: '#059669',
                background: 'rgba(5,150,105,0.14)',
                padding: '2px 6px',
                borderRadius: 5,
                fontVariantNumeric: 'tabular-nums'
              }}
            >
              Save {salePct}%
            </span>
          )}
        </div>

        <p style={{ margin: 0, fontSize: 11.5, color: mutedText, lineHeight: 1.5 }}>
          {prod.short_description || prod.short_desc}
        </p>
      </div>

      {/* Smart Color Circles & Variation Swatches */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
        {attrGroups.map((group, gIdx) => {
          const currentVal = chosenAttrs[group.name] || group.options[0];
          const colorMode = isColorAttrName(group.name, group.slug);
          const isSizeGroup = /size|fit|length|dimension/i.test(`${group.name} ${group.slug || ''}`);
          const hasAnySizeGroup = attrGroups.some((g) => /size|fit|length|dimension/i.test(`${g.name} ${g.slug || ''}`));
          const showGuideHere = showSizeGuide && (isSizeGroup || (!hasAnySizeGroup && gIdx === 0));
          return (
            <div key={group.name} style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                <span style={{ fontSize: 10.5, fontWeight: 700 }}>
                  {group.name}: <span style={{ fontWeight: 500, color: mutedText }}>{currentVal}</span>
                </span>
                {showGuideHere && (
                  <button
                    type="button"
                    onClick={(e) => {
                      if (!playMode) return;
                      e.stopPropagation();
                      setSizeGuideOpen(true);
                    }}
                    style={{
                      border: 'none',
                      background: 'transparent',
                      padding: 0,
                      color: accent,
                      fontSize: 10,
                      fontWeight: 700,
                      display: 'inline-flex',
                      alignItems: 'center',
                      gap: 1.5,
                      cursor: playMode ? 'pointer' : 'default'
                    }}
                  >
                    <span>Size Guide</span>
                    <ChevronRight size={10.5} />
                  </button>
                )}
              </div>
              <div style={{ display: 'flex', gap: 6.5, flexWrap: 'wrap', alignItems: 'center' }}>
                {group.options.map((opt) => {
                  const active = opt === currentVal;
                  const hex = colorMode ? resolveColorSwatchHex(opt) : null;
                  if (hex) {
                    const light = isLightSwatchHex(hex);
                    return (
                      <button
                        key={opt}
                        type="button"
                        title={opt}
                        aria-label={`${group.name}: ${opt}`}
                        onClick={(e) => {
                          e.stopPropagation();
                          setChosenAttrs((prev) => ({ ...prev, [group.name]: opt }));
                          setSelectedVariant(opt);
                        }}
                        style={{
                          width: 28,
                          height: 28,
                          borderRadius: 999,
                          padding: 2,
                          border: `2px solid ${active ? accent : borderCol}`,
                          background: 'transparent',
                          display: 'grid',
                          placeItems: 'center',
                          cursor: 'pointer'
                        }}
                      >
                        <span
                          style={{
                            width: 20,
                            height: 20,
                            borderRadius: 999,
                            background: hex,
                            border: light ? '1px solid rgba(15,23,42,0.18)' : 'none',
                            display: 'grid',
                            placeItems: 'center'
                          }}
                        >
                          {active && <Check size={11} strokeWidth={3} color={light ? '#0f172a' : '#ffffff'} />}
                        </span>
                      </button>
                    );
                  }
                  return (
                    <button
                      key={opt}
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        setChosenAttrs((prev) => ({ ...prev, [group.name]: opt }));
                        setSelectedVariant(opt);
                      }}
                      style={{
                        padding: '5px 10px',
                        borderRadius: 8,
                        border: `1.5px solid ${active ? accent : borderCol}`,
                        background: active ? blockAccentBg : cardBg,
                        color: active ? blockAccentInk : 'inherit',
                        fontSize: 10.5,
                        fontWeight: active ? 700 : 500,
                        cursor: 'pointer'
                      }}
                    >
                      {opt}
                    </button>
                  );
                })}
              </div>
            </div>
          );
        })}
      </div>

      {/* Customizable Delivery & Trust Bar */}
      {showTrustBar && (
        <div
          style={{
            display: 'flex',
            flexDirection: 'column',
            gap: 5,
            background: subtleBg,
            border: `1px solid ${borderCol}`,
            borderRadius: Math.max(8, radiusPx - 2),
            padding: '8px 10px',
            fontSize: 10.5
          }}
        >
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 600 }}>
            <Truck size={12} color={accent} style={{ flexShrink: 0 }} />
            <span>{trustLine1}</span>
          </span>
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, color: mutedText }}>
            <ShieldCheck size={12} color={accent} style={{ flexShrink: 0 }} />
            <span>{trustLine2}</span>
          </span>
        </div>
      )}

      {/* Rich Details: Interactive Tabs or Accordion */}
      <div ref={reviewsRef} style={{ borderTop: `1px solid ${borderCol}`, paddingTop: 10 }}>
        {detailsStyle === 'tabs' ? (
          <div>
            <div style={{ display: 'flex', borderBottom: `1px solid ${borderCol}` }}>
              {availableSections.map((tab) => {
                const active = activeTab === tab.id;
                return (
                  <button
                    key={tab.id}
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation();
                      setActiveTab(tab.id);
                    }}
                    style={{
                      flex: 1,
                      border: 'none',
                      borderBottom: `2px solid ${active ? accent : 'transparent'}`,
                      background: 'transparent',
                      color: active ? accent : mutedText,
                      padding: '6px 4px',
                      fontSize: 10.5,
                      fontWeight: active ? 700 : 600,
                      cursor: 'pointer'
                    }}
                  >
                    {tab.label}
                  </button>
                );
              })}
            </div>
            {activeTab === 'description' && renderDescriptionSection()}
            {activeTab === 'specs' && showSpecs && renderSpecsSection()}
            {activeTab === 'reviews' && showReviews && renderReviewsSection()}
          </div>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column' }}>
            {availableSections.map((sec) => {
              const isOpen = Boolean(openAccordions[sec.id]);
              return (
                <div key={sec.id} style={{ borderBottom: `1px solid ${borderCol}`, padding: '7px 0' }}>
                  <button
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation();
                      setOpenAccordions((prev) => ({ ...prev, [sec.id]: !prev[sec.id] }));
                    }}
                    style={{
                      width: '100%',
                      border: 'none',
                      background: 'transparent',
                      color: 'inherit',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      padding: '2px 0',
                      fontSize: 11.5,
                      fontWeight: 700,
                      cursor: 'pointer'
                    }}
                  >
                    <span>{sec.label}</span>
                    {isOpen ? <ChevronUp size={13} color={mutedText} /> : <ChevronDown size={13} color={mutedText} />}
                  </button>
                  {isOpen && (
                    <div>
                      {sec.id === 'description' && renderDescriptionSection()}
                      {sec.id === 'specs' && renderSpecsSection()}
                      {sec.id === 'reviews' && renderReviewsSection()}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>

      {/* Related Products Carousel with + -> Emerald Check Quick-Add */}
      {showRelated && relatedProducts.length > 0 && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 7, paddingTop: 2 }}>
          <div style={{ fontSize: 12.5, fontWeight: 800, fontFamily: headingFont }}>You May Also Like</div>
          <div style={{ display: 'flex', gap: 8, overflowX: 'auto', paddingBottom: 2 }}>
            {relatedProducts.map((rp) => {
              const added = Boolean(recentlyAdded[rp.id]);
              return (
                <div
                  key={rp.id}
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    setActiveProductId(rp.id);
                    setActivePhotoIdx(0);
                  }}
                  style={{
                    width: 120,
                    flexShrink: 0,
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: Math.max(8, radiusPx - 2),
                    overflow: 'hidden',
                    cursor: playMode ? 'pointer' : 'default'
                  }}
                >
                  <div style={{ height: 84, position: 'relative', background: subtleBg }}>
                    {rp.image ? (
                      <img src={rp.image} alt={rp.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                    ) : (
                      <ProductArtwork id={rp.id} name={rp.name} category={rp.category} accent={accent} />
                    )}
                    <button
                      type="button"
                      aria-label={`Quick add ${rp.name}`}
                      onClick={(e) => {
                        if (!playMode) return;
                        e.stopPropagation();
                        addToCart(rp.id, rp.name);
                      }}
                      style={{
                        position: 'absolute',
                        right: 6,
                        bottom: 6,
                        width: 24,
                        height: 24,
                        borderRadius: 999,
                        border: 'none',
                        background: added ? '#059669' : blockAccentBg,
                        color: added ? '#ffffff' : blockAccentInk,
                        display: 'grid',
                        placeItems: 'center',
                        cursor: 'pointer',
                        transition: 'background-color 0.18s ease'
                      }}
                    >
                      {added ? <Check size={12} strokeWidth={3} /> : <Plus size={12} strokeWidth={2.5} />}
                    </button>
                  </div>
                  <div style={{ padding: '6px 7px', display: 'flex', flexDirection: 'column', gap: 2 }}>
                    <div style={{ fontSize: 10, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {rp.name}
                    </div>
                    <div style={{ fontSize: 10.5, fontWeight: 800, color: accent, fontVariantNumeric: 'tabular-nums' }}>
                      {rp.price}
                    </div>
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      )}

      {/* Recently Viewed Strip */}
      {showRecent && recentProducts.length > 0 && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6, paddingBottom: 4 }}>
          <div style={{ fontSize: 11.5, fontWeight: 700, color: mutedText }}>Recently Viewed</div>
          <div style={{ display: 'flex', gap: 7, overflowX: 'auto' }}>
            {recentProducts.map((rp) => (
              <button
                key={`rec-${rp.id}`}
                type="button"
                onClick={(e) => {
                  if (!playMode) return;
                  e.stopPropagation();
                  setActiveProductId(rp.id);
                  setActivePhotoIdx(0);
                }}
                style={{
                  width: 92,
                  flexShrink: 0,
                  padding: 0,
                  textAlign: 'left',
                  background: cardBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: 8,
                  overflow: 'hidden',
                  color: 'inherit',
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                <div style={{ height: 58, background: subtleBg }}>
                  {rp.image ? (
                    <img src={rp.image} alt={rp.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover' }} />
                  ) : (
                    <ProductArtwork id={rp.id} name={rp.name} category={rp.category} accent={accent} />
                  )}
                </div>
                <div style={{ padding: '4px 6px' }}>
                  <div style={{ fontSize: 9, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {rp.name}
                  </div>
                  <div style={{ fontSize: 9.5, fontWeight: 700, color: accent, fontVariantNumeric: 'tabular-nums' }}>
                    {rp.price}
                  </div>
                </div>
              </button>
            ))}
          </div>
        </div>
      )}

      {/* Play Mode Fullscreen Lightbox Overlay */}
      {playMode && lightboxOpen && currentHeroSrc && (
        <div
          onClick={(e) => {
            e.stopPropagation();
            setLightboxOpen(false);
          }}
          style={{
            position: 'fixed',
            inset: 8,
            borderRadius: ctx.device.cornerRadius,
            overflow: 'hidden',
            zIndex: 80,
            background: 'rgba(2, 6, 23, 0.92)',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            padding: 16,
            gap: 12
          }}
        >
          <div style={{ width: '100%', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span style={{ color: '#ffffff', fontSize: 11, fontWeight: 700, background: 'rgba(255,255,255,0.16)', padding: '3px 9px', borderRadius: 999 }}>
              {safePhotoIdx + 1} / {galleryUrls.length}
            </span>
            <button
              type="button"
              aria-label="Close lightbox"
              onClick={(e) => {
                e.stopPropagation();
                setLightboxOpen(false);
              }}
              style={{ width: 30, height: 30, borderRadius: 999, border: 'none', background: 'rgba(255,255,255,0.18)', color: '#ffffff', display: 'grid', placeItems: 'center', cursor: 'pointer' }}
            >
              <X size={15} />
            </button>
          </div>
          <img
            src={currentHeroSrc}
            alt={prod.name}
            onClick={(e) => e.stopPropagation()}
            style={{ maxWidth: '100%', maxHeight: '72%', objectFit: 'contain', borderRadius: 10 }}
          />
          {galleryUrls.length > 1 && (
            <div style={{ display: 'flex', gap: 10 }} onClick={(e) => e.stopPropagation()}>
              <button
                type="button"
                aria-label="Previous photo"
                onClick={() => setActivePhotoIdx((i) => (i - 1 + galleryUrls.length) % galleryUrls.length)}
                style={{ width: 32, height: 32, borderRadius: 999, border: 'none', background: 'rgba(255,255,255,0.18)', color: '#ffffff', display: 'grid', placeItems: 'center', cursor: 'pointer' }}
              >
                <ChevronLeft size={16} />
              </button>
              <button
                type="button"
                aria-label="Next photo"
                onClick={() => setActivePhotoIdx((i) => (i + 1) % galleryUrls.length)}
                style={{ width: 32, height: 32, borderRadius: 999, border: 'none', background: 'rgba(255,255,255,0.18)', color: '#ffffff', display: 'grid', placeItems: 'center', cursor: 'pointer' }}
              >
                <ChevronRight size={16} />
              </button>
            </div>
          )}
        </div>
      )}

      {/* Play Mode Size Guide Modal Sheet (clipped cleanly inside phone screen) */}
      {playMode && sizeGuideOpen && (() => {
        const isFootwear = /(sneaker|shoe|boot|runner|trainer|footwear|loafer|sandal|slipper)/i.test(
          `${prod.name} ${prod.category} ${prod.id}`
        );
        const guideHeaders = isFootwear
          ? ['US', 'UK', 'EU', 'Foot Length (cm)']
          : ['Size', 'US', 'EU', 'Chest (cm)'];
        const guideRows = isFootwear
          ? [
              ['7', '6', '40', '25.0'],
              ['8', '7', '41', '26.0'],
              ['9', '8', '42.5', '27.0'],
              ['10', '9', '44', '28.0'],
              ['11', '10', '45', '29.0'],
              ['12', '11', '46', '30.0']
            ]
          : [
              ['S', '4–6', '34–36', '86–91'],
              ['M', '8–10', '38–40', '94–99'],
              ['L', '12–14', '42–44', '102–107'],
              ['XL', '16', '46', '110–116']
            ];
        return (
        <div
          onClick={(e) => {
            e.stopPropagation();
            setSizeGuideOpen(false);
          }}
          style={{
            position: 'fixed',
            inset: 8,
            borderRadius: ctx.device.cornerRadius,
            overflow: 'hidden',
            zIndex: 84,
            background: 'rgba(2, 6, 23, 0.6)',
            display: 'flex',
            alignItems: 'flex-end',
            justifyContent: 'center'
          }}
        >
          <div
            onClick={(e) => e.stopPropagation()}
            style={{
              width: '100%',
              background: phoneDark ? '#111622' : '#ffffff',
              color: phoneDark ? '#f8fafc' : '#0f172a',
              borderTopLeftRadius: 18,
              borderTopRightRadius: 18,
              borderBottomLeftRadius: ctx.device.cornerRadius,
              borderBottomRightRadius: ctx.device.cornerRadius,
              padding: '14px 14px 18px',
              display: 'flex',
              flexDirection: 'column',
              gap: 10,
              boxShadow: '0 -10px 28px rgba(0,0,0,0.35)'
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <div>
                <strong style={{ fontSize: 13 }}>{isFootwear ? 'Footwear Size Guide' : 'Size Guide'}</strong>
                <div style={{ fontSize: 9.5, color: mutedText }}>Synced from WordPress /{sizeGuideSlug}</div>
              </div>
              <button
                type="button"
                aria-label="Close size guide"
                onClick={() => setSizeGuideOpen(false)}
                style={{ border: 'none', background: 'transparent', color: mutedText, cursor: 'pointer', padding: 2 }}
              >
                <X size={15} />
              </button>
            </div>
            <div style={{ border: `1px solid ${borderCol}`, borderRadius: 10, overflow: 'hidden', fontSize: 10 }}>
              <div style={{ display: 'grid', gridTemplateColumns: isFootwear ? '0.8fr 0.8fr 0.9fr 1.5fr' : '1fr 1fr 1fr 1fr', background: subtleBg, fontWeight: 700, padding: '6px 8px' }}>
                {guideHeaders.map((h) => (
                  <span key={h}>{h}</span>
                ))}
              </div>
              {guideRows.map((row, rIdx) => (
                <div
                  key={row[0]}
                  style={{
                    display: 'grid',
                    gridTemplateColumns: isFootwear ? '0.8fr 0.8fr 0.9fr 1.5fr' : '1fr 1fr 1fr 1fr',
                    padding: '6px 8px',
                    borderTop: `1px solid ${borderCol}`,
                    background: rIdx % 2 === 0 ? cardBg : subtleBg,
                    fontVariantNumeric: 'tabular-nums'
                  }}
                >
                  <strong>{row[0]}</strong>
                  <span>{row[1]}</span>
                  <span>{row[2]}</span>
                  <span>{row[3]}</span>
                </div>
              ))}
            </div>
            <div style={{ fontSize: 9.8, color: mutedText, lineHeight: 1.4 }}>
              {isFootwear
                ? `Tip: Measure heel-to-toe in cm; between sizes, choose the next half size up. Live app syncs /${sizeGuideSlug} automatically.`
                : `Tip: Between sizes? Size up for a relaxed fit. Live app renders your WordPress /${sizeGuideSlug} page automatically.`}
            </div>
          </div>
        </div>
        );
      })()}

      {/* Play Mode Write-a-Review Modal (clipped cleanly inside phone screen corners) */}
      {playMode && writeReviewOpen && (
        <div
          onClick={(e) => {
            e.stopPropagation();
            setWriteReviewOpen(false);
          }}
          style={{
            position: 'fixed',
            inset: 8,
            borderRadius: ctx.device.cornerRadius,
            overflow: 'hidden',
            zIndex: 85,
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
              background: phoneDark ? '#111622' : '#ffffff',
              color: phoneDark ? '#f8fafc' : '#0f172a',
              borderTopLeftRadius: 18,
              borderTopRightRadius: 18,
              borderBottomLeftRadius: ctx.device.cornerRadius,
              borderBottomRightRadius: ctx.device.cornerRadius,
              padding: '14px 14px 18px',
              display: 'flex',
              flexDirection: 'column',
              gap: 10,
              boxShadow: '0 -10px 28px rgba(0,0,0,0.35)'
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <strong style={{ fontSize: 13 }}>Write a Review</strong>
              <button
                type="button"
                aria-label="Close review modal"
                onClick={() => setWriteReviewOpen(false)}
                style={{ border: 'none', background: 'transparent', color: mutedText, cursor: 'pointer', padding: 2 }}
              >
                <X size={15} />
              </button>
            </div>

            {reviewSubmitted ? (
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
                <CheckCircle2 size={24} color="#059669" />
                <strong style={{ color: '#059669', fontSize: 12.5 }}>Review Submitted</strong>
                <span style={{ fontSize: 10.5, color: mutedText }}>
                  Your {draftRating}★ review was added to this preview.
                </span>
                <button
                  type="button"
                  onClick={() => setWriteReviewOpen(false)}
                  style={{
                    border: 'none',
                    background: '#059669',
                    color: '#ffffff',
                    borderRadius: 8,
                    padding: '6px 14px',
                    fontSize: 11,
                    fontWeight: 700,
                    cursor: 'pointer',
                    marginTop: 4
                  }}
                >
                  Done
                </button>
              </div>
            ) : (
              <>
                <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                  {[1, 2, 3, 4, 5].map((s) => (
                    <button
                      key={s}
                      type="button"
                      aria-label={`Rate ${s} stars`}
                      onClick={() => setDraftRating(s)}
                      style={{ border: 'none', background: 'transparent', padding: 2, cursor: 'pointer' }}
                    >
                      <Star
                        size={20}
                        fill={s <= draftRating ? '#f59e0b' : 'none'}
                        color={s <= draftRating ? '#f59e0b' : mutedText}
                      />
                    </button>
                  ))}
                  <span style={{ fontSize: 10.5, color: mutedText, marginLeft: 4 }}>{draftRating} / 5</span>
                </div>
                <input
                  type="text"
                  value={draftName}
                  onChange={(e) => setDraftName(e.target.value)}
                  placeholder="Your name"
                  style={{
                    width: '100%',
                    padding: '7px 9px',
                    borderRadius: 8,
                    border: `1px solid ${borderCol}`,
                    background: cardBg,
                    color: 'inherit',
                    fontSize: 11,
                    boxSizing: 'border-box'
                  }}
                />
                <textarea
                  rows={3}
                  value={draftText}
                  onChange={(e) => setDraftText(e.target.value)}
                  placeholder="Share fit, material, or delivery feedback..."
                  style={{
                    width: '100%',
                    padding: '7px 9px',
                    borderRadius: 8,
                    border: `1px solid ${borderCol}`,
                    background: cardBg,
                    color: 'inherit',
                    fontSize: 11,
                    resize: 'none',
                    boxSizing: 'border-box',
                    fontFamily: 'inherit'
                  }}
                />
                <button
                  type="button"
                  onClick={() => {
                    const text = draftText.trim() || 'Great build quality, comfortable fit, and quick delivery!';
                    const name = draftName.trim() || 'Verified Shopper';
                    setCustomReviewsByProduct((prev) => ({
                      ...prev,
                      [prod.id]: [
                        {
                          reviewer: name,
                          rating: draftRating,
                          date: 'Just now',
                          verified: true,
                          text
                        },
                        ...(prev[prod.id] || [])
                      ]
                    }));
                    setDraftText('');
                    setReviewSubmitted(true);
                    notify('Review submitted in interactive preview.');
                  }}
                  style={{
                    border: 'none',
                    background: blockAccentBg,
                    color: blockAccentInk,
                    borderRadius: 9,
                    padding: '9px 12px',
                    fontSize: 11.5,
                    fontWeight: 700,
                    cursor: 'pointer'
                  }}
                >
                  Submit Review
                </button>
              </>
            )}
          </div>
        </div>
      )}
    </div>
  );
};

const StudioPostDetailBody: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
}> = ({ block, ctx, accent, blockAccentBg, blockAccentInk }) => {
  const {
    project,
    previewData,
    playMode,
    phoneDark,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    headingFont,
    activePostId,
    readerScale,
    setReaderScale,
    ttsPlaying,
    setTtsPlaying,
    ttsSpeed,
    setTtsSpeed,
    notify
  } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const [savedOffline, setSavedOffline] = useState(true);
  const [reported, setReported] = useState(false);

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
  const showFontControls = props.show_font_controls !== false;
  const showUgcReport = props.show_ugc_report !== false;
  const leadImg = post.image || resolveEditorialPhoto(project.starter_kit);
  const relatedPosts = previewData.posts.filter((p) => p.id !== post.id).slice(0, 2);
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <span style={{ fontSize: 10, fontWeight: 700, color: accent, textTransform: 'uppercase' }}>{post.category}</span>
        {showFontControls && (
        <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
          <button
            type="button"
            disabled={readerScale <= 0.85}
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
              opacity: readerScale <= 0.85 ? 0.45 : 1,
              cursor: playMode && readerScale > 0.85 ? 'pointer' : 'default'
            }}
          >
            A-
          </button>
          <button
            type="button"
            disabled={readerScale >= 1.25}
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
              opacity: readerScale >= 1.25 ? 0.45 : 1,
              cursor: playMode && readerScale < 1.25 ? 'pointer' : 'default'
            }}
          >
            A+
          </button>
        </div>
        )}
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
          onClick={(e) => {
            if (playMode) e.stopPropagation();
          }}
          style={{
            borderRadius: 999,
            padding: '6px 10px',
            background: phoneDark ? 'rgba(255,255,255,0.08)' : 'rgba(15,23,42,0.06)',
            border: `1px solid ${accent}44`,
            display: 'flex',
            alignItems: 'center',
            gap: 8
          }}
        >
          <button
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              setTtsPlaying((p) => !p);
            }}
            style={{
              width: 24,
              height: 24,
              borderRadius: 999,
              border: 'none',
              background: blockAccentBg,
              color: blockAccentInk,
              display: 'grid',
              placeItems: 'center',
              cursor: playMode ? 'pointer' : 'default',
              flexShrink: 0
            }}
          >
            {ttsPlaying ? <Pause size={11} /> : <Play size={11} />}
          </button>
          <div style={{ flex: 1, minWidth: 0 }}>
            <div style={{ fontSize: 10.5, fontWeight: 700, display: 'flex', alignItems: 'center', gap: 4 }}>
              <Headphones size={10} color={accent} />
              <span>{ttsPlaying ? 'Playing Article Audio...' : 'Listen to Article'}</span>
            </div>
            <div style={{ fontSize: 9, color: mutedText }}>Audio narration · Offline ready</div>
          </div>
          <button
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              setTtsSpeed((s) => (s === 1.0 ? 1.25 : s === 1.25 ? 1.5 : 1.0));
            }}
            style={{
              border: `1px solid ${borderCol}`,
              background: cardBg,
              color: 'inherit',
              borderRadius: 999,
              padding: '2px 7px',
              fontSize: 9.5,
              fontWeight: 700,
              fontVariantNumeric: 'tabular-nums',
              cursor: playMode ? 'pointer' : 'default'
            }}
          >
            {ttsSpeed}x
          </button>
        </div>
      )}

      <div style={{ height: 132, borderRadius: radiusPx, overflow: 'hidden', background: subtleBg }}>
        <img
          src={leadImg}
          alt={post.title}
          loading="lazy"
          decoding="async"
          style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
        />
      </div>

      {/* Realistic Native Gutenberg Blocks */}
      <p style={{ margin: 0, fontSize: Math.round(12 * readerScale), lineHeight: 1.58 }}>{post.excerpt}</p>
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
        <button
          type="button"
          onClick={(e) => {
            if (!playMode) return;
            e.stopPropagation();
            const next = !savedOffline;
            setSavedOffline(next);
            notify(next ? 'Saved article for offline reading.' : 'Removed article from offline cache.');
          }}
          style={{
            border: 'none',
            background: 'transparent',
            padding: '2px 0',
            fontSize: 9.8,
            fontWeight: 600,
            color: savedOffline ? '#059669' : mutedText,
            display: 'inline-flex',
            alignItems: 'center',
            gap: 4,
            cursor: playMode ? 'pointer' : 'default'
          }}
        >
          {savedOffline ? <Check size={10} strokeWidth={3} /> : <Bookmark size={10} color={accent} />}
          <span>{savedOffline ? 'Saved Offline' : 'Save Offline'}</span>
        </button>
        {showUgcReport && (
        <button
          type="button"
          onClick={(e) => {
            if (!playMode) return;
            e.stopPropagation();
            setReported(true);
            notify('Report submitted for moderation review.');
          }}
          style={{
            border: 'none',
            background: 'transparent',
            padding: '2px 0',
            fontSize: 9.8,
            fontWeight: 600,
            color: reported ? '#059669' : mutedText,
            display: 'inline-flex',
            alignItems: 'center',
            gap: 4,
            cursor: playMode ? 'pointer' : 'default'
          }}
        >
          {reported ? <Check size={10} strokeWidth={3} /> : <Flag size={10} />}
          <span>{reported ? 'Reported' : 'Report Comment'}</span>
        </button>
        )}
      </div>

      {/* Realistic Comments Preview Card */}
      <div
        style={{
          background: cardBg,
          border: `1px solid ${borderCol}`,
          borderRadius: radiusPx,
          padding: 10,
          display: 'flex',
          flexDirection: 'column',
          gap: 7
        }}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span style={{ fontWeight: 700, fontSize: 11.5 }}>Reader Comments (2)</span>
          <span style={{ fontSize: 9.5, color: accent, fontWeight: 600 }}>Threaded</span>
        </div>
        {[
          { initials: 'MK', author: 'Maya Kim', date: '2h ago', text: 'Loved the practical breakdown — saved this offline for my flight.' },
          { initials: 'DR', author: 'David Reyes', date: '5h ago', text: 'Super crisp reading experience in dark mode too.' }
        ].map((c) => (
          <div
            key={c.author}
            style={{
              display: 'flex',
              gap: 7,
              paddingTop: 6,
              borderTop: `1px solid ${borderCol}`
            }}
          >
            <span
              style={{
                width: 22,
                height: 22,
                borderRadius: 999,
                background: `${accent}20`,
                color: accent,
                fontSize: 9,
                fontWeight: 800,
                display: 'grid',
                placeItems: 'center',
                flexShrink: 0
              }}
            >
              {c.initials}
            </span>
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 9.8 }}>
                <strong>{c.author}</strong>
                <span style={{ color: mutedText }}>{c.date}</span>
              </div>
              <div style={{ fontSize: 10.2, color: mutedText, lineHeight: 1.4, marginTop: 2 }}>{c.text}</div>
            </div>
          </div>
        ))}
      </div>

      {/* Related Articles With Thumbnails */}
      {relatedPosts.length > 0 && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          <div style={{ fontWeight: 700, fontSize: 11.5, fontFamily: headingFont }}>Related Articles</div>
          {relatedPosts.map((rp) => {
            const rpImg = rp.image || resolveEditorialPhoto(project.starter_kit);
            return (
              <button
                key={rp.id}
                type="button"
                onClick={(e) => {
                  if (!playMode) return;
                  e.stopPropagation();
                  ctx.setActivePostId(rp.id);
                }}
                style={{
                  border: `1px solid ${borderCol}`,
                  background: cardBg,
                  color: 'inherit',
                  borderRadius: radiusPx,
                  padding: 8,
                  display: 'flex',
                  alignItems: 'center',
                  gap: 9,
                  textAlign: 'left',
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                <img
                  src={rpImg}
                  alt={rp.title}
                  loading="lazy"
                  decoding="async"
                  style={{ width: 46, height: 46, borderRadius: 7, objectFit: 'cover', flexShrink: 0, background: subtleBg }}
                />
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ fontSize: 9, fontWeight: 700, color: accent }}>{rp.category} · {rp.read_time}</div>
                  <div style={{ fontSize: 11, fontWeight: 700, lineHeight: 1.28, marginTop: 1 }}>{rp.title}</div>
                </div>
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
};

const StudioProfileCardPreview: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
}> = ({ block, ctx, accent, blockAccentBg, blockAccentInk }) => {
  const {
    project,
    previewData,
    playMode,
    phoneDark,
    device,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    recentlyAdded,
    wishlisted,
    setWishlisted,
    addToCart,
    setActiveProductId,
    onSelectScreen,
    notify
  } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const initialBio = Boolean(props.enable_biometric ?? project.publish.enable_biometric);
  const [appLockOn, setAppLockOn] = useState(initialBio);
  const [notifsOn, setNotifsOn] = useState(true);
  const [activeSheet, setActiveSheet] = useState<
    null | 'orders' | 'saved' | 'rewards' | 'support' | 'sign_out' | 'delete_account'
  >(null);
  const [supportSent, setSupportSent] = useState(false);

  useEffect(() => {
    setAppLockOn(initialBio);
  }, [initialBio]);

  useEffect(() => {
    if (!playMode && activeSheet) setActiveSheet(null);
  }, [playMode, activeSheet]);

  useEffect(() => {
    setActiveSheet(null);
  }, [ctx.screen.id, ctx.project.slug]);

  const siblingLoyaltyBlock =
    ctx.screen.blocks.find((b) => b.visible && b.type === 'loyalty_card') ||
    project.screens.flatMap((s) => s.blocks).find((b) => b.visible && b.type === 'loyalty_card');
  const loyaltyPointsLabel =
    typeof siblingLoyaltyBlock?.props?.points_label === 'string' && siblingLoyaltyBlock.props.points_label.trim()
      ? siblingLoyaltyBlock.props.points_label.trim()
      : '320 pts';
  const loyaltyTierLabel =
    typeof siblingLoyaltyBlock?.props?.tier === 'string' && siblingLoyaltyBlock.props.tier.trim()
      ? siblingLoyaltyBlock.props.tier
          .trim()
          .toLowerCase()
          .replace(/\b\w/g, (c) => c.toUpperCase())
      : 'Member';

  const firstProd = previewData.products[0];
  const isCommerceApp = Boolean(
    ['modern-shop', 'boutique-fashion', 'grocery-quick-add', 'restaurant-cafe', 'electronics-megastore'].includes(
      project.starter_kit
    ) || project.screens.some((s) => s.id === 'cart')
  );
  const isBookingOrServiceApp = !isCommerceApp && [
    'fitness-gym-club',
    'salon-spa-booking',
    'business-services',
    'local-services-marketplace',
    'auto-motors',
    'events-tickets',
    'travel-hotel-guide',
    'directory-listings'
  ].includes(project.starter_kit);
  const savedProductIds = Object.entries(wishlisted)
    .filter(([, isFav]) => Boolean(isFav))
    .map(([id]) => id);
  const savedProducts = previewData.products.filter((p) => wishlisted[p.id]);
  const savedCount = savedProductIds.length;

  const quickTiles: Array<{
    key: 'orders' | 'saved' | 'rewards' | 'support';
    label: string;
    sub: string;
    icon: React.ReactNode;
  }> = isCommerceApp
    ? [
        { key: 'orders', label: 'Orders', sub: '2 active', icon: <Package size={13} color={accent} /> },
        { key: 'saved', label: 'Saved', sub: `${savedCount} saved`, icon: <Heart size={13} color={accent} /> },
        { key: 'rewards', label: 'Rewards', sub: loyaltyPointsLabel, icon: <Star size={13} color={accent} /> },
        { key: 'support', label: 'Support', sub: 'Live help', icon: <LifeBuoy size={13} color={accent} /> }
      ]
    : isBookingOrServiceApp
      ? [
          { key: 'orders', label: 'My Bookings', sub: '2 upcoming', icon: <Package size={13} color={accent} /> },
          { key: 'saved', label: 'Check-Ins', sub: '14-day streak', icon: <Check size={13} color={accent} /> },
          { key: 'rewards', label: 'Passes', sub: 'Active pass', icon: <Star size={13} color={accent} /> },
          { key: 'support', label: 'Support', sub: 'Live help', icon: <LifeBuoy size={13} color={accent} /> }
        ]
      : [
          { key: 'saved', label: 'Saved', sub: `${savedCount} saved`, icon: <Bookmark size={13} color={accent} /> },
          { key: 'rewards', label: 'Alerts', sub: notifsOn ? 'Enabled' : 'Paused', icon: <Bell size={13} color={accent} /> },
          {
            key: 'orders',
            label: project.starter_kit === 'podcast-audio' ? 'Audio Queue' : 'Offline',
            sub: project.starter_kit === 'podcast-audio' ? 'Ready' : 'Cached locally',
            icon: project.starter_kit === 'podcast-audio' ? <Headphones size={13} color={accent} /> : <Bookmark size={13} color={accent} />
          },
          { key: 'support', label: 'Support', sub: 'Contact us', icon: <LifeBuoy size={13} color={accent} /> }
        ];

  return (
    <div
      onClick={(e) => {
        if (playMode) e.stopPropagation();
      }}
      style={{ display: 'flex', flexDirection: 'column', gap: 9 }}
    >
      {/* Friendly Member Header */}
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
            alex@{(project.name || project.slug || 'member').toLowerCase().replace(/[^a-z0-9]/g, '') || 'member'}.com · Signed in
          </div>
        </div>
        <User size={13} color={mutedText} />
      </div>

      {/* Interactive 2x2 Quick Action Tiles */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
        {quickTiles.map((tile) => (
          <button
            key={tile.label}
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              setSupportSent(false);
              setActiveSheet(tile.key);
            }}
            style={{
              background: cardBg,
              border: `1px solid ${borderCol}`,
              borderRadius: Math.max(8, radiusPx - 2),
              padding: '8px 10px',
              display: 'flex',
              alignItems: 'center',
              gap: 8,
              textAlign: 'left',
              color: 'inherit',
              cursor: playMode ? 'pointer' : 'default'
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
          </button>
        ))}
      </div>

      {/* 1-Tap Re-Order (Commerce Apps Only) */}
      {isCommerceApp && firstProd && (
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
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              addToCart(firstProd.id, firstProd.name);
            }}
            style={{
              border: 'none',
              background: recentlyAdded[firstProd.id] ? '#059669' : blockAccentBg,
              color: recentlyAdded[firstProd.id] ? '#ffffff' : blockAccentInk,
              borderRadius: 999,
              padding: '4px 9px',
              fontSize: 10,
              fontWeight: 600,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 4,
              cursor: playMode ? 'pointer' : 'default',
              flexShrink: 0,
              transition: 'background-color 0.18s ease'
            }}
          >
            {recentlyAdded[firstProd.id] ? <Check size={10} strokeWidth={3} /> : <RotateCcw size={10} />}
            <span>{recentlyAdded[firstProd.id] ? 'Added' : 'Buy Again'}</span>
          </button>
        </div>
      )}

      {/* Interactive Consumer Settings Rows */}
      <div
        style={{
          background: cardBg,
          border: `1px solid ${borderCol}`,
          borderRadius: radiusPx,
          padding: '6px 11px',
          display: 'flex',
          flexDirection: 'column',
          fontSize: 11
        }}
      >
        <button
          type="button"
          onClick={(e) => {
            if (!playMode) return;
            e.stopPropagation();
            const next = !notifsOn;
            setNotifsOn(next);
            notify(next ? 'Notifications & Alerts enabled.' : 'Notifications & Alerts muted.');
          }}
          style={{
            border: 'none',
            background: 'transparent',
            color: 'inherit',
            padding: '7px 0',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            cursor: playMode ? 'pointer' : 'default'
          }}
        >
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 500 }}>
            <Bell size={12} color={accent} /> Notifications &amp; Alerts
          </span>
          <span
            style={{
              fontSize: 9.5,
              fontWeight: 700,
              padding: '1.5px 7px',
              borderRadius: 999,
              background: notifsOn ? 'rgba(5, 150, 105, 0.16)' : subtleBg,
              color: notifsOn ? '#059669' : mutedText
            }}
          >
            {notifsOn ? 'On' : 'Off'}
          </span>
        </button>
        <div style={{ height: 1, background: borderCol }} />
        <button
          type="button"
          role="switch"
          aria-checked={appLockOn}
          onClick={(e) => {
            if (!playMode) return;
            e.stopPropagation();
            const next = !appLockOn;
            setAppLockOn(next);
            notify(next ? 'App Lock (Face ID / Touch ID) enabled.' : 'App Lock turned off.');
          }}
          style={{
            border: 'none',
            background: 'transparent',
            color: 'inherit',
            padding: '7px 0',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            cursor: playMode ? 'pointer' : 'default'
          }}
        >
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 500 }}>
            <Fingerprint size={12} color={accent} /> App Lock (Face ID / Touch ID)
          </span>
          <span
            style={{
              fontSize: 9.5,
              fontWeight: 700,
              padding: '2px 8px',
              borderRadius: 999,
              background: appLockOn ? '#059669' : subtleBg,
              color: appLockOn ? '#ffffff' : mutedText,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 3,
              transition: 'background-color 0.18s ease'
            }}
          >
            {appLockOn && <Check size={9.5} strokeWidth={3} />}
            <span>{appLockOn ? 'On' : 'Off'}</span>
          </span>
        </button>
        <div style={{ height: 1, background: borderCol }} />
        <button
          type="button"
          onClick={(e) => {
            if (!playMode) return;
            e.stopPropagation();
            setActiveSheet('sign_out');
          }}
          style={{
            border: 'none',
            background: 'transparent',
            color: 'inherit',
            padding: '7px 0',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            cursor: playMode ? 'pointer' : 'default'
          }}
        >
          <span style={{ fontWeight: 500 }}>Sign Out</span>
          <ChevronRight size={12} color={mutedText} />
        </button>
        {!ctx.screen.blocks.some(
          (b) => b.visible && b.type === 'legal_links' && b.props?.show_delete_account !== false
        ) && (
          <>
            <div style={{ height: 1, background: borderCol }} />
            <button
              type="button"
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setActiveSheet('delete_account');
              }}
              style={{
                border: 'none',
                background: 'transparent',
                padding: '7px 0',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                color: phoneDark ? '#f87171' : '#dc2626',
                cursor: playMode ? 'pointer' : 'default'
              }}
            >
              <span style={{ fontWeight: 600, fontSize: 10.5 }}>Delete Account</span>
              <ChevronRight size={12} color={phoneDark ? '#f87171' : '#dc2626'} />
            </button>
          </>
        )}
      </div>

      {/* Interactive Play Mode Profile Detail Sheet */}
      {playMode && activeSheet && (
        <div
          onClick={(e) => {
            e.stopPropagation();
            setActiveSheet(null);
          }}
          style={{
            position: 'fixed',
            inset: 8,
            borderRadius: device.cornerRadius,
            overflow: 'hidden',
            zIndex: 85,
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
              background: phoneDark ? '#111622' : '#ffffff',
              color: phoneDark ? '#f8fafc' : '#0f172a',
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
              <strong style={{ fontSize: 13 }}>
                {activeSheet === 'orders'
                  ? isCommerceApp
                    ? 'My Orders'
                    : 'Recent Activity'
                  : activeSheet === 'saved'
                    ? `Saved Items (${savedCount})`
                    : activeSheet === 'rewards'
                      ? isCommerceApp
                        ? 'Member Rewards'
                        : 'Notification Alerts'
                      : activeSheet === 'support'
                        ? 'Customer Support'
                        : activeSheet === 'sign_out'
                          ? 'Sign Out?'
                          : 'Delete Account?'}
              </strong>
              <button
                type="button"
                aria-label="Close sheet"
                onClick={() => setActiveSheet(null)}
                style={{ border: 'none', background: 'transparent', color: mutedText, cursor: 'pointer', padding: 2 }}
              >
                <X size={15} />
              </button>
            </div>

            {activeSheet === 'orders' && (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
                {[
                  { id: '#4082', status: 'Delivered', color: '#059669', meta: `${firstProd?.name || 'Order summary'} · ${firstProd?.price || '$89.00'}` },
                  { id: '#4079', status: 'In Transit', color: accent, meta: '2 items · Arriving tomorrow' }
                ].map((ord) => (
                  <div
                    key={ord.id}
                    style={{
                      background: subtleBg,
                      border: `1px solid ${borderCol}`,
                      borderRadius: 10,
                      padding: '9px 10px',
                      display: 'flex',
                      justifyContent: 'space-between',
                      alignItems: 'center',
                      gap: 8
                    }}
                  >
                    <div style={{ minWidth: 0 }}>
                      <div style={{ fontSize: 11.5, fontWeight: 700 }}>Order {ord.id}</div>
                      <div style={{ fontSize: 10, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {ord.meta}
                      </div>
                    </div>
                    <span
                      style={{
                        fontSize: 9.5,
                        fontWeight: 700,
                        padding: '2px 7px',
                        borderRadius: 999,
                        background: `${ord.color}20`,
                        color: ord.color,
                        flexShrink: 0
                      }}
                    >
                      {ord.status}
                    </span>
                  </div>
                ))}
              </div>
            )}

            {activeSheet === 'saved' && (
              savedProducts.length > 0 ? (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 7, maxHeight: 220, overflowY: 'auto' }}>
                  {savedProducts.map((p) => (
                    <div
                      key={p.id}
                      style={{
                        background: subtleBg,
                        border: `1px solid ${borderCol}`,
                        borderRadius: 10,
                        padding: '8px 9px',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'space-between',
                        gap: 8
                      }}
                    >
                      <button
                        type="button"
                        onClick={() => {
                          setActiveSheet(null);
                          setActiveProductId(p.id);
                          onSelectScreen('product_detail');
                        }}
                        style={{ border: 'none', background: 'transparent', color: 'inherit', textAlign: 'left', flex: 1, minWidth: 0, cursor: 'pointer', padding: 0 }}
                      >
                        <div style={{ fontSize: 11, fontWeight: 700, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{p.name}</div>
                        <div style={{ fontSize: 10, color: accent, fontWeight: 700 }}>{p.price}</div>
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          setWishlisted((prev) => ({ ...prev, [p.id]: false }));
                          notify(`Removed "${p.name}" from saved items.`);
                        }}
                        style={{
                          border: `1px solid ${borderCol}`,
                          background: cardBg,
                          color: mutedText,
                          borderRadius: 7,
                          padding: '4px 8px',
                          fontSize: 9.8,
                          fontWeight: 600,
                          cursor: 'pointer'
                        }}
                      >
                        Remove
                      </button>
                    </div>
                  ))}
                </div>
              ) : (
                <div style={{ textAlign: 'center', padding: '12px 8px', fontSize: 11, color: mutedText, display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 8 }}>
                  <Heart size={20} color={mutedText} />
                  <span>No saved items yet. Tap the heart icon on any product to save it here.</span>
                  <button
                    type="button"
                    onClick={() => {
                      setActiveSheet(null);
                      const target = project.screens.some((s) => s.id === 'shop') ? 'shop' : project.screens[0]?.id || 'home';
                      onSelectScreen(target);
                    }}
                    style={{
                      border: 'none',
                      background: blockAccentBg,
                      color: blockAccentInk,
                      borderRadius: 8,
                      padding: '6px 12px',
                      fontSize: 10.5,
                      fontWeight: 700,
                      cursor: 'pointer'
                    }}
                  >
                    Browse Items
                  </button>
                </div>
              )
            )}

            {activeSheet === 'rewards' && (
              <div style={{ background: subtleBg, border: `1px solid ${borderCol}`, borderRadius: 10, padding: 11, display: 'flex', flexDirection: 'column', gap: 5 }}>
                <div style={{ fontSize: 12, fontWeight: 700 }}>
                  {isCommerceApp ? `${loyaltyTierLabel} · ${loyaltyPointsLabel}` : 'Real-Time App Alerts'}
                </div>
                <div style={{ fontSize: 10.5, color: mutedText, lineHeight: 1.45 }}>
                  {isCommerceApp
                    ? 'Earn points on every order and unlock exclusive member discounts.'
                    : 'Get instant push notifications for new stories, drops, and replies.'}
                </div>
              </div>
            )}

            {activeSheet === 'support' && (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                <div style={{ fontSize: 10.5, color: mutedText }}>
                  Need help with an order or account? Send a quick message to our team.
                </div>
                <button
                  type="button"
                  onClick={() => {
                    setSupportSent(true);
                    notify('Support request sent in interactive preview.');
                  }}
                  style={{
                    border: 'none',
                    background: supportSent ? '#059669' : blockAccentBg,
                    color: supportSent ? '#ffffff' : blockAccentInk,
                    borderRadius: 9,
                    padding: '9px 12px',
                    fontSize: 11,
                    fontWeight: 700,
                    display: 'inline-flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    gap: 5,
                    cursor: 'pointer'
                  }}
                >
                  {supportSent ? (
                    <>
                      <Check size={12.5} strokeWidth={3} />
                      <span>Support Ticket Sent</span>
                    </>
                  ) : (
                    <span>Contact Support Team</span>
                  )}
                </button>
              </div>
            )}

            {(activeSheet === 'sign_out' || activeSheet === 'delete_account') && (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
                <div style={{ fontSize: 10.5, color: mutedText, lineHeight: 1.45 }}>
                  {activeSheet === 'sign_out'
                    ? 'You will be signed out of this preview session and returned to the sign-in screen in the exported app.'
                    : 'In your exported app, this opens the Store-compliant self-service Account Deletion screen with confirmation.'}
                </div>
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                  <button
                    type="button"
                    onClick={() => setActiveSheet(null)}
                    style={{
                      border: `1px solid ${borderCol}`,
                      background: cardBg,
                      color: 'inherit',
                      borderRadius: 9,
                      padding: '8px 10px',
                      fontSize: 11,
                      fontWeight: 700,
                      cursor: 'pointer'
                    }}
                  >
                    Cancel
                  </button>
                  <button
                    type="button"
                    onClick={() => {
                      setActiveSheet(null);
                      notify(
                        activeSheet === 'sign_out'
                          ? 'Signed out in interactive preview.'
                          : 'Opened self-service Account Deletion flow (preview).'
                      );
                    }}
                    style={{
                      border: 'none',
                      background: activeSheet === 'delete_account' ? '#dc2626' : blockAccentBg,
                      color: activeSheet === 'delete_account' ? '#ffffff' : blockAccentInk,
                      borderRadius: 9,
                      padding: '8px 10px',
                      fontSize: 11,
                      fontWeight: 700,
                      cursor: 'pointer'
                    }}
                  >
                    {activeSheet === 'sign_out' ? 'Sign Out' : 'Continue'}
                  </button>
                </div>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
};

export function renderDetailBlock(block: Block, ctx: PhoneBlockRenderContext): React.ReactNode | undefined {
  const {
    project,
    previewData,
    playMode,
    phoneDark,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    cart,
    recentlyAdded,
    searchQuery,
    setSearchQuery,
    setActiveProductId,
    setActivePostId,
    addToCart,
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
        return (
          <ProductDetailPreview
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
          />
        );
      }

      case 'post_detail': {
        return (
          <StudioPostDetailBody
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
          />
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
              {searchQuery.length > 0 && (
                <button
                  type="button"
                  aria-label="Clear search"
                  onClick={(e) => {
                    e.stopPropagation();
                    setSearchQuery('');
                  }}
                  style={{
                    border: 'none',
                    background: subtleBg,
                    color: mutedText,
                    width: 18,
                    height: 18,
                    borderRadius: 999,
                    display: 'grid',
                    placeItems: 'center',
                    cursor: 'pointer',
                    flexShrink: 0
                  }}
                >
                  <X size={11} />
                </button>
              )}
              {barcodeEnabled && (
                <button
                  type="button"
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
                  type="button"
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
                postMatches.slice(0, 4).map((post) => {
                  const thumb = post.image || resolveEditorialPhoto(project.starter_kit);
                  return (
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
                        padding: '8px 9px',
                        borderRadius: 9,
                        background: cardBg,
                        border: `1px solid ${borderCol}`,
                        display: 'flex',
                        alignItems: 'center',
                        gap: 9,
                        textAlign: 'left',
                        color: 'inherit',
                        cursor: playMode ? 'pointer' : 'default'
                      }}
                    >
                      <img
                        src={thumb}
                        alt={post.title}
                        loading="lazy"
                        decoding="async"
                        style={{ width: 42, height: 42, borderRadius: 7, objectFit: 'cover', flexShrink: 0, background: subtleBg }}
                      />
                      <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', gap: 2 }}>
                        <span style={{ fontSize: 9.5, fontWeight: 700, color: accent }}>{post.category} · {post.read_time}</span>
                        <span style={{ fontWeight: 600, fontSize: 11.2, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{post.title}</span>
                      </div>
                    </button>
                  );
                })
              ) : (
                <div style={{ fontSize: 11, color: mutedText, padding: '10px 4px', textAlign: 'center' }}>
                  No matching articles for “{searchQuery}”.
                </div>
              )
            ) : productMatches.length > 0 ? (
              productMatches.slice(0, 4).map((m) => {
                const inCartQty = cart[m.id] || 0;
                const justAdded = Boolean(recentlyAdded[m.id]);
                const confirmed = justAdded || inCartQty > 0;
                return (
                  <div
                    key={m.id}
                    onClick={(e) => {
                      if (playMode) {
                        e.stopPropagation();
                        setActiveProductId(m.id);
                        onSelectScreen('product_detail');
                      }
                    }}
                    style={{
                      padding: '7px 9px',
                      borderRadius: 9,
                      background: cardBg,
                      border: `1px solid ${borderCol}`,
                      display: 'flex',
                      alignItems: 'center',
                      gap: 9,
                      fontSize: 11.5,
                      color: 'inherit',
                      cursor: playMode ? 'pointer' : 'default'
                    }}
                  >
                    <div style={{ width: 40, height: 40, borderRadius: 7, overflow: 'hidden', background: subtleBg, flexShrink: 0 }}>
                      {m.image ? (
                        <img src={m.image} alt={m.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                      ) : (
                        <ProductArtwork id={m.id} name={m.name} category={m.category} accent={accent} />
                      )}
                    </div>
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <div style={{ fontWeight: 600, fontSize: 11.2, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{m.name}</div>
                      <div style={{ color: accent, fontWeight: 700, fontSize: 11 }}>{m.price}</div>
                    </div>
                    <button
                      type="button"
                      aria-label={`Add ${m.name} to cart`}
                      onClick={(e) => {
                        if (!playMode) return;
                        e.stopPropagation();
                        addToCart(m.id, m.name);
                      }}
                      style={{
                        border: 'none',
                        background: confirmed ? '#059669' : blockAccentBg,
                        color: confirmed ? '#ffffff' : blockAccentInk,
                        minWidth: inCartQty > 1 ? 30 : 24,
                        height: 24,
                        padding: inCartQty > 1 ? '0 6px' : 0,
                        borderRadius: 999,
                        fontWeight: 700,
                        fontSize: 10,
                        display: 'inline-flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 2,
                        cursor: playMode ? 'pointer' : 'default',
                        flexShrink: 0,
                        transition: 'background-color 0.18s ease'
                      }}
                    >
                      {confirmed ? (
                        <>
                          <Check size={11.5} strokeWidth={3} />
                          {inCartQty > 1 && <span style={{ fontSize: 9 }}>{inCartQty}</span>}
                        </>
                      ) : (
                        <Plus size={12.5} strokeWidth={2.75} />
                      )}
                    </button>
                  </div>
                );
              })
            ) : (
              <div style={{ fontSize: 11, color: mutedText, padding: '10px 4px', textAlign: 'center' }}>
                No matching products for “{searchQuery}”.
              </div>
            )}
          </div>
        );
      }

      case 'profile_card':
        return (
          <StudioProfileCardPreview
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
          />
        );

    default:
      return undefined;
  }
}

export const PhoneDetailBlockView: React.FC<{ block: Block; ctx: PhoneBlockRenderContext }> = ({ block, ctx }) => {
  return <>{renderDetailBlock(block, ctx) ?? null}</>;
};
