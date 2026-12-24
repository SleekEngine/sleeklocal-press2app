import React, { useEffect, useRef, useState } from 'react';
import {
  ArrowLeft,
  ArrowUpDown,
  Check,
  CheckCircle2,
  ChevronRight,
  Clock,
  Heart,
  LayoutGrid,
  List,
  Lock,
  Minus,
  Package,
  Plus,
  ShieldCheck,
  ShoppingBag,
  ShoppingCart,
  SlidersHorizontal,
  Star,
  Trash2,
  X
} from 'lucide-react';
import type { Block, ProductItem } from '../../types';
import { ProductArtwork, resolveCanvasImageUrl, resolveCategoryPhoto, resolveEditorialPhoto, resolveHeroPhoto, resolveProductPhoto, STUDIO_PHOTOS } from '../../utils/studioPhotos';
import { buildAccentFill } from '../../utils/themeColor';
import type { PhoneBlockRenderContext } from './phoneTypes';

const StudioProductQuickAddButton: React.FC<{
  productId: string;
  productName: string;
  ctx: PhoneBlockRenderContext;
  blockAccentBg: string;
  blockAccentInk: string;
  compact?: boolean;
}> = ({ productId, productName, ctx, blockAccentBg, blockAccentInk, compact = false }) => {
  const { playMode, cart, setCart, setCartTouched, recentlyAdded, addToCart, notify } = ctx;
  const inCartQty = cart[productId] || 0;
  const justAdded = Boolean(recentlyAdded[productId]);
  const btnHeight = compact ? 22 : 24;

  const handleDecrement = (e: React.MouseEvent) => {
    if (!playMode) return;
    e.stopPropagation();
    const cur = cart[productId] || 0;
    setCartTouched(true);
    setCart((prev) => {
      const existing = prev[productId] || 0;
      if (existing <= 1) {
        const next = { ...prev };
        delete next[productId];
        return next;
      }
      return { ...prev, [productId]: existing - 1 };
    });
    if (cur <= 1) {
      notify(`Removed "${productName}" from preview cart.`);
    }
  };

  const handleIncrement = (e: React.MouseEvent) => {
    if (!playMode) return;
    e.stopPropagation();
    addToCart(productId, productName);
  };

  if (playMode && inCartQty >= 1) {
    return (
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          height: btnHeight,
          minWidth: compact ? 60 : 66,
          borderRadius: 999,
          background: '#059669',
          color: '#FFFFFF',
          display: 'inline-flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          padding: '0 2px',
          flexShrink: 0,
          boxShadow: justAdded ? '0 0 0 2.5px rgba(5, 150, 105, 0.28)' : 'none',
          transition: 'background-color 0.18s ease, box-shadow 0.18s ease'
        }}
      >
        <button
          type="button"
          aria-label={
            inCartQty === 1
              ? `Remove ${productName} from cart`
              : `Decrease quantity of ${productName}`
          }
          title={inCartQty === 1 ? 'Remove from cart' : 'Decrease quantity'}
          onClick={handleDecrement}
          style={{
            border: 'none',
            background: 'transparent',
            color: '#FFFFFF',
            width: compact ? 18 : 20,
            height: btnHeight - 2,
            borderRadius: 999,
            display: 'grid',
            placeItems: 'center',
            padding: 0,
            cursor: 'pointer'
          }}
        >
          <Minus size={compact ? 10 : 11} strokeWidth={2.8} />
        </button>
        <span
          className="mono"
          style={{
            minWidth: 16,
            textAlign: 'center',
            fontSize: compact ? 10 : 10.5,
            fontWeight: 800,
            lineHeight: 1,
            color: '#FFFFFF',
            fontVariantNumeric: 'tabular-nums'
          }}
        >
          {inCartQty}
        </span>
        <button
          type="button"
          aria-label={`Increase quantity of ${productName}`}
          title="Increase quantity"
          onClick={handleIncrement}
          style={{
            border: 'none',
            background: 'transparent',
            color: '#FFFFFF',
            width: compact ? 18 : 20,
            height: btnHeight - 2,
            borderRadius: 999,
            display: 'grid',
            placeItems: 'center',
            padding: 0,
            cursor: 'pointer'
          }}
        >
          <Plus size={compact ? 10 : 11} strokeWidth={2.8} />
        </button>
      </div>
    );
  }

  return (
    <button
      type="button"
      aria-label={`Add ${productName} to cart`}
      title="Add to cart"
      onClick={handleIncrement}
      style={{
        border: 'none',
        background: blockAccentBg,
        color: blockAccentInk,
        width: btnHeight,
        height: btnHeight,
        padding: 0,
        borderRadius: 999,
        fontWeight: 700,
        fontSize: 11,
        lineHeight: 1,
        display: 'inline-flex',
        alignItems: 'center',
        justifyContent: 'center',
        flexShrink: 0,
        cursor: playMode ? 'pointer' : 'default',
        transition: 'background-color 0.18s ease, transform 0.18s ease'
      }}
    >
      <Plus size={compact ? 12 : 13} strokeWidth={2.75} />
    </button>
  );
};

const StudioProductGridBlock: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
}> = ({ block, ctx, accent, blockAccentBg, blockAccentInk }) => {
  const {
    previewData,
    playMode,
    isWideViewport,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    headingFont,
    cart,
    recentlyAdded,
    activeCategory,
    setActiveCategory,
    setActiveProductId,
    wishlisted,
    setWishlisted,
    addToCart,
    onSelectScreen
  } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const rawLimit = isWideViewport ? Math.max(Number(props.limit) || 6, 6) : Math.max(Number(props.limit) || 4, 4);
  const baseLimit = !isWideViewport && ctx.screen.id === 'home' ? Math.min(rawLimit, 4) : rawLimit;
  const paginationStyle = props.pagination_style === 'load_more' || props.pagination_style === 'numbered' ? props.pagination_style : 'infinite';

  const [extraCount, setExtraCount] = useState(0);
  const [pageIdx, setPageIdx] = useState(1);
  const [sortMode, setSortMode] = useState<'featured' | 'price_asc' | 'price_desc' | 'rating'>('featured');
  const [onSaleOnly, setOnSaleOnly] = useState(false);
  const [inStockOnly, setInStockOnly] = useState(false);
  const [viewMode, setViewMode] = useState<'grid' | 'list'>('grid');
  const [filterSheetOpen, setFilterSheetOpen] = useState(false);
  const [pricePreset, setPricePreset] = useState<'all' | 'under50' | '50_150' | 'over150'>('all');
  const [minPriceVal, setMinPriceVal] = useState('');
  const [maxPriceVal, setMaxPriceVal] = useState('');
  const [selectedAttrs, setSelectedAttrs] = useState<Record<string, string>>({});

  useEffect(() => {
    setExtraCount(0);
    setPageIdx(1);
  }, [activeCategory, block.id, paginationStyle, sortMode, onSaleOnly, inStockOnly, pricePreset, minPriceVal, maxPriceVal, selectedAttrs]);

  useEffect(() => {
    if (!playMode) {
      setFilterSheetOpen(false);
    }
  }, [playMode]);

  useEffect(() => {
    setFilterSheetOpen(false);
  }, [ctx.screen.id, ctx.project.slug]);

  const showToolbar = (ctx.screen.id !== 'home' && props.show_sort !== false) || props.show_sort === true;
  const showFilterBtn =
    typeof props.show_filter_sheet === 'boolean'
      ? props.show_filter_sheet
      : block.data_binding === 'woo:all' || block.data_binding === 'woo:featured' || showToolbar;
  const parsePriceNum = (priceStr?: string) => parseFloat((priceStr || '0').replace(/[^0-9.]/g, '')) || 0;

  // Derive top 2 store attribute facets from preview products (with realistic Commerce fallback)
  const storeAttributeFacets: Array<{ name: string; options: string[] }> = (() => {
    const map = new Map<string, Set<string>>();
    for (const prod of previewData.products) {
      for (const attr of prod.attributes || []) {
        if (!attr.name || !attr.options?.length) continue;
        if (!map.has(attr.name)) map.set(attr.name, new Set<string>());
        attr.options.forEach((opt) => map.get(attr.name)!.add(opt));
      }
    }
    const derived = Array.from(map.entries())
      .slice(0, 2)
      .map(([name, set]) => ({ name, options: Array.from(set).slice(0, 6) }));
    if (derived.length > 0) return derived;
    return [
      { name: 'Color', options: ['Black', 'Sand', 'Navy', 'Coral'] },
      { name: 'Size', options: ['S', 'M', 'L', 'XL'] }
    ];
  })();

  const activeFilterCount =
    (pricePreset !== 'all' || minPriceVal.trim() !== '' || maxPriceVal.trim() !== '' ? 1 : 0) +
    (onSaleOnly ? 1 : 0) +
    (inStockOnly ? 1 : 0) +
    Object.values(selectedAttrs).filter(Boolean).length;

  const effMin = minPriceVal.trim() !== '' ? parseFloat(minPriceVal) : pricePreset === '50_150' ? 50 : pricePreset === 'over150' ? 150 : null;
  const effMax = maxPriceVal.trim() !== '' ? parseFloat(maxPriceVal) : pricePreset === 'under50' ? 50 : pricePreset === '50_150' ? 150 : null;

  const filtered = previewData.products
    .filter((p) => activeCategory === 'All' || p.category === activeCategory)
    .filter((p) => !onSaleOnly || Boolean(p.regular_price && p.regular_price !== p.price) || /sale|off|%/i.test(p.badge || ''))
    .filter((p) => !inStockOnly || p.in_stock !== false)
    .filter((p) => {
      const price = parsePriceNum(p.price);
      if (effMin !== null && Number.isFinite(effMin) && price < effMin) return false;
      if (effMax !== null && Number.isFinite(effMax) && price > effMax) return false;
      return true;
    })
    .filter((p) => {
      const chosenEntries = Object.entries(selectedAttrs).filter(([, v]) => Boolean(v));
      if (chosenEntries.length === 0) return true;
      if (!p.attributes || p.attributes.length === 0) return true;
      return chosenEntries.every(([attrName, val]) =>
        p.attributes!.some(
          (a) =>
            a.name.toLowerCase() === attrName.toLowerCase() &&
            a.options.some((opt) => opt.toLowerCase() === val.toLowerCase())
        )
      );
    })
    .slice()
    .sort((a, b) => {
      if (sortMode === 'price_asc') return parsePriceNum(a.price) - parsePriceNum(b.price);
      if (sortMode === 'price_desc') return parsePriceNum(b.price) - parsePriceNum(a.price);
      if (sortMode === 'rating') return (b.rating || 4.8) - (a.rating || 4.8);
      return 0;
    });
  const sortLabels: Record<typeof sortMode, string> = {
    featured: 'Featured',
    price_asc: 'Price: Low-High',
    price_desc: 'Price: High-Low',
    rating: 'Top Rated'
  };
  const nextSort = () => {
    const order: Array<typeof sortMode> = ['featured', 'price_asc', 'price_desc', 'rating'];
    setSortMode(order[(order.indexOf(sortMode) + 1) % order.length]);
  };
  // Build deterministic extended preview pool when pagination is enabled so Play Mode pagination visibly advances pages/items
  const fullPool: Array<ProductItem & { _key: string }> = (() => {
    if (filtered.length === 0) return [];
    const base = filtered.map((p) => ({ ...p, _key: p.id }));
    if (paginationStyle === 'infinite' || base.length >= baseLimit * 3) return base;
    const expanded: Array<ProductItem & { _key: string }> = [...base];
    const targetLen = Math.min(18, baseLimit * 3);
    const editionSuffixes = ['Edition II', 'Studio Pack', 'Pro Series', 'Limited'];
    let idx = 0;
    while (expanded.length < targetLen) {
      const src = base[idx % base.length];
      const suffix = editionSuffixes[Math.floor(idx / base.length) % editionSuffixes.length];
      expanded.push({
        ...src,
        name: `${src.name} (${suffix})`,
        _key: `${src.id}-pg-${expanded.length}`
      });
      idx += 1;
    }
    return expanded;
  })();

  const totalPages = Math.max(1, Math.min(3, Math.ceil(fullPool.length / Math.max(1, baseLimit))));
  const safePage = Math.min(pageIdx, totalPages);
  const items =
    paginationStyle === 'numbered'
      ? fullPool.slice((safePage - 1) * baseLimit, safePage * baseLimit)
      : paginationStyle === 'load_more'
        ? fullPool.slice(0, Math.min(fullPool.length, baseLimit + extraCount))
        : filtered.slice(0, baseLimit).map((p) => ({ ...p, _key: p.id }));

  const canLoadMore = paginationStyle === 'load_more' && items.length < fullPool.length;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: showToolbar ? 6 : 7 }}>
        <span style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</span>
        <span style={{ fontSize: 10, color: mutedText, fontWeight: 500 }}>
          {items.length} {items.length === 1 ? 'item' : 'items'}
        </span>
      </div>
      {(showToolbar || showFilterBtn) && (
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            gap: 5,
            marginBottom: 8,
            flexWrap: 'wrap'
          }}
        >
          {showFilterBtn && (
            <button
              type="button"
              aria-label="Open product filters"
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setFilterSheetOpen(true);
              }}
              style={{
                border: `1px solid ${activeFilterCount > 0 ? accent : borderCol}`,
                background: activeFilterCount > 0 ? blockAccentBg : cardBg,
                color: activeFilterCount > 0 ? blockAccentInk : 'inherit',
                borderRadius: 999,
                padding: '3.5px 9px',
                fontSize: 9.5,
                fontWeight: 700,
                display: 'inline-flex',
                alignItems: 'center',
                gap: 4,
                cursor: playMode ? 'pointer' : 'default'
              }}
            >
              <SlidersHorizontal size={9.5} />
              <span>{activeFilterCount > 0 ? `Filters (${activeFilterCount})` : 'Filters'}</span>
            </button>
          )}
          {showToolbar && (
            <>
          <button
            type="button"
            aria-label="Cycle product sort order"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              nextSort();
            }}
            style={{
              border: `1px solid ${sortMode !== 'featured' ? accent : borderCol}`,
              background: sortMode !== 'featured' ? `${accent}18` : cardBg,
              color: sortMode !== 'featured' ? accent : 'inherit',
              borderRadius: 999,
              padding: '3.5px 8px',
              fontSize: 9.5,
              fontWeight: 700,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 3.5,
              cursor: playMode ? 'pointer' : 'default'
            }}
          >
            <ArrowUpDown size={9.5} />
            <span>{sortLabels[sortMode]}</span>
          </button>
          <button
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              setOnSaleOnly((v) => !v);
            }}
            style={{
              border: `1px solid ${onSaleOnly ? '#dc2626' : borderCol}`,
              background: onSaleOnly ? '#dc2626' : cardBg,
              color: onSaleOnly ? '#ffffff' : 'inherit',
              borderRadius: 999,
              padding: '3.5px 8px',
              fontSize: 9.5,
              fontWeight: 700,
              cursor: playMode ? 'pointer' : 'default'
            }}
          >
            On Sale
          </button>
          <button
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              setInStockOnly((v) => !v);
            }}
            style={{
              border: `1px solid ${inStockOnly ? '#059669' : borderCol}`,
              background: inStockOnly ? '#059669' : cardBg,
              color: inStockOnly ? '#ffffff' : 'inherit',
              borderRadius: 999,
              padding: '3.5px 8px',
              fontSize: 9.5,
              fontWeight: 700,
              cursor: playMode ? 'pointer' : 'default'
            }}
          >
            In Stock
          </button>
          <div
            style={{
              marginLeft: 'auto',
              display: 'inline-flex',
              border: `1px solid ${borderCol}`,
              background: cardBg,
              borderRadius: 8,
              overflow: 'hidden'
            }}
          >
            <button
              type="button"
              aria-label="Grid view"
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setViewMode('grid');
              }}
              style={{
                border: 'none',
                width: 24,
                height: 22,
                background: viewMode === 'grid' ? blockAccentBg : 'transparent',
                color: viewMode === 'grid' ? blockAccentInk : mutedText,
                display: 'grid',
                placeItems: 'center',
                cursor: playMode ? 'pointer' : 'default'
              }}
            >
              <LayoutGrid size={11} />
            </button>
            <button
              type="button"
              aria-label="List view"
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setViewMode('list');
              }}
              style={{
                border: 'none',
                width: 24,
                height: 22,
                background: viewMode === 'list' ? blockAccentBg : 'transparent',
                color: viewMode === 'list' ? blockAccentInk : mutedText,
                display: 'grid',
                placeItems: 'center',
                cursor: playMode ? 'pointer' : 'default'
              }}
            >
              <List size={11} />
            </button>
          </div>
            </>
          )}
        </div>
      )}
      {playMode && filterSheetOpen && (
        <div
          onClick={(e) => {
            e.stopPropagation();
            setFilterSheetOpen(false);
          }}
          style={{
            position: 'fixed',
            inset: 8,
            borderRadius: ctx.device.cornerRadius,
            overflow: 'hidden',
            zIndex: 82,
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
              maxHeight: '82%',
              overflowY: 'auto',
              background: ctx.phoneDark ? '#111622' : '#ffffff',
              color: ctx.phoneDark ? '#f8fafc' : '#0f172a',
              borderTopLeftRadius: 18,
              borderTopRightRadius: 18,
              borderBottomLeftRadius: ctx.device.cornerRadius,
              borderBottomRightRadius: ctx.device.cornerRadius,
              padding: '14px 14px 16px',
              display: 'flex',
              flexDirection: 'column',
              gap: 11,
              boxShadow: '0 -12px 30px rgba(0,0,0,0.35)'
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                <SlidersHorizontal size={13} color={accent} />
                <strong style={{ fontSize: 13 }}>Filter Products</strong>
                {activeFilterCount > 0 && (
                  <span style={{ fontSize: 9.5, fontWeight: 800, padding: '1px 6px', borderRadius: 999, background: `${accent}20`, color: accent }}>
                    {activeFilterCount} active
                  </span>
                )}
              </div>
              <button
                type="button"
                aria-label="Close filter sheet"
                onClick={() => setFilterSheetOpen(false)}
                style={{ border: 'none', background: 'transparent', color: mutedText, cursor: 'pointer', padding: 2 }}
              >
                <X size={15} />
              </button>
            </div>

            {/* Price Presets + Min/Max */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              <span style={{ fontSize: 10.5, fontWeight: 700 }}>Price Range</span>
              <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap' }}>
                {(
                  [
                    { id: 'all', label: 'All' },
                    { id: 'under50', label: 'Under $50' },
                    { id: '50_150', label: '$50–$150' },
                    { id: 'over150', label: '$150+' }
                  ] as const
                ).map((pr) => {
                  const on = pricePreset === pr.id && !minPriceVal && !maxPriceVal;
                  return (
                    <button
                      key={pr.id}
                      type="button"
                      onClick={() => {
                        setPricePreset(pr.id);
                        setMinPriceVal('');
                        setMaxPriceVal('');
                      }}
                      style={{
                        border: `1px solid ${on ? accent : borderCol}`,
                        background: on ? blockAccentBg : subtleBg,
                        color: on ? blockAccentInk : 'inherit',
                        borderRadius: 999,
                        padding: '4px 9px',
                        fontSize: 10,
                        fontWeight: 700,
                        cursor: 'pointer'
                      }}
                    >
                      {pr.label}
                    </button>
                  );
                })}
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
                <input
                  type="number"
                  placeholder="Min ($)"
                  value={minPriceVal}
                  onChange={(e) => {
                    setMinPriceVal(e.target.value);
                    setPricePreset('all');
                  }}
                  style={{
                    width: '100%',
                    boxSizing: 'border-box',
                    padding: '6px 8px',
                    borderRadius: 8,
                    border: `1px solid ${borderCol}`,
                    background: subtleBg,
                    color: 'inherit',
                    fontSize: 10.5
                  }}
                />
                <input
                  type="number"
                  placeholder="Max ($)"
                  value={maxPriceVal}
                  onChange={(e) => {
                    setMaxPriceVal(e.target.value);
                    setPricePreset('all');
                  }}
                  style={{
                    width: '100%',
                    boxSizing: 'border-box',
                    padding: '6px 8px',
                    borderRadius: 8,
                    border: `1px solid ${borderCol}`,
                    background: subtleBg,
                    color: 'inherit',
                    fontSize: 10.5
                  }}
                />
              </div>
            </div>

            {/* Availability & Deals Toggles */}
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
              <button
                type="button"
                onClick={() => setOnSaleOnly((v) => !v)}
                style={{
                  border: `1px solid ${onSaleOnly ? '#dc2626' : borderCol}`,
                  background: onSaleOnly ? 'rgba(220,38,38,0.14)' : subtleBg,
                  color: onSaleOnly ? '#dc2626' : 'inherit',
                  borderRadius: 10,
                  padding: '7px 9px',
                  fontSize: 10.5,
                  fontWeight: 700,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  cursor: 'pointer'
                }}
              >
                <span>On Sale Only</span>
                {onSaleOnly && <Check size={12} />}
              </button>
              <button
                type="button"
                onClick={() => setInStockOnly((v) => !v)}
                style={{
                  border: `1px solid ${inStockOnly ? '#059669' : borderCol}`,
                  background: inStockOnly ? 'rgba(5,150,105,0.14)' : subtleBg,
                  color: inStockOnly ? '#059669' : 'inherit',
                  borderRadius: 10,
                  padding: '7px 9px',
                  fontSize: 10.5,
                  fontWeight: 700,
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  cursor: 'pointer'
                }}
              >
                <span>In Stock Only</span>
                {inStockOnly && <Check size={12} />}
              </button>
            </div>

            {/* Top 2 WooCommerce Store Attributes */}
            {storeAttributeFacets.map((facet) => (
              <div key={facet.name} style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                <span style={{ fontSize: 10.5, fontWeight: 700 }}>{facet.name}</span>
                <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap' }}>
                  {facet.options.map((opt) => {
                    const active = selectedAttrs[facet.name] === opt;
                    return (
                      <button
                        key={opt}
                        type="button"
                        onClick={() =>
                          setSelectedAttrs((prev) => ({
                            ...prev,
                            [facet.name]: active ? '' : opt
                          }))
                        }
                        style={{
                          border: `1px solid ${active ? accent : borderCol}`,
                          background: active ? blockAccentBg : subtleBg,
                          color: active ? blockAccentInk : 'inherit',
                          borderRadius: 8,
                          padding: '4px 9px',
                          fontSize: 10,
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
            ))}

            {/* Footer Actions */}
            <div style={{ display: 'flex', gap: 8, paddingTop: 4, borderTop: `1px solid ${borderCol}` }}>
              <button
                type="button"
                onClick={() => {
                  setPricePreset('all');
                  setMinPriceVal('');
                  setMaxPriceVal('');
                  setOnSaleOnly(false);
                  setInStockOnly(false);
                  setSelectedAttrs({});
                }}
                style={{
                  flex: 1,
                  height: 34,
                  borderRadius: 10,
                  border: `1px solid ${borderCol}`,
                  background: subtleBg,
                  color: 'inherit',
                  fontSize: 11,
                  fontWeight: 700,
                  cursor: 'pointer'
                }}
              >
                Clear All
              </button>
              <button
                type="button"
                onClick={() => setFilterSheetOpen(false)}
                style={{
                  flex: 1.5,
                  height: 34,
                  borderRadius: 10,
                  border: 'none',
                  background: blockAccentBg,
                  color: blockAccentInk,
                  fontSize: 11,
                  fontWeight: 700,
                  cursor: 'pointer'
                }}
              >
                Apply Filters ({filtered.length})
              </button>
            </div>
          </div>
        </div>
      )}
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
      ) : viewMode === 'list' ? (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {items.map((prod) => {
            const isFav = Boolean(wishlisted[prod.id]);
            const inCartQty = cart[prod.id] || 0;
            const justAdded = Boolean(recentlyAdded[prod.id]);
            const confirmed = justAdded || inCartQty > 0;
            return (
              <div
                key={prod._key}
                onClick={(e) => {
                  if (playMode) {
                    e.stopPropagation();
                    if (block.action?.type === 'open_screen' && block.action?.target) {
                      onSelectScreen(block.action.target);
                      return;
                    }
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
                  alignItems: 'center',
                  gap: 9,
                  padding: 7,
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                <div style={{ width: 66, height: 66, borderRadius: Math.max(6, radiusPx - 3), position: 'relative', overflow: 'hidden', background: subtleBg, flexShrink: 0 }}>
                  {prod.image ? (
                    <img src={prod.image} alt={prod.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                  ) : (
                    <ProductArtwork id={prod.id} name={prod.name} category={prod.category} accent={accent} />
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
                      top: 4,
                      right: 4,
                      width: 20,
                      height: 20,
                      borderRadius: 999,
                      border: 'none',
                      background: 'rgba(15, 23, 42, 0.65)',
                      color: isFav ? '#f43f5e' : '#ffffff',
                      display: 'grid',
                      placeItems: 'center',
                      cursor: 'pointer'
                    }}
                  >
                    <Heart size={9.5} fill={isFav ? '#f43f5e' : 'none'} />
                  </button>
                </div>
                <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', gap: 3 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 3, fontSize: 9, color: mutedText, fontWeight: 600 }}>
                    <Star size={9} fill="#f59e0b" color="#f59e0b" />
                    <span>{(prod.rating || 4.8).toFixed(1)}</span>
                    <span style={{ opacity: 0.45 }}>·</span>
                    <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{prod.category}</span>
                  </div>
                  <div style={{ fontWeight: 600, fontSize: 11.5, lineHeight: 1.25 }}>{prod.name}</div>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4, marginTop: 2 }}>
                    <div style={{ display: 'flex', alignItems: 'baseline', gap: 4, minWidth: 0, flexWrap: 'wrap' }}>
                      <span style={{ fontWeight: 700, fontSize: 12, color: accent }}>{prod.price}</span>
                      {prod.regular_price && prod.regular_price !== prod.price && (
                        <span style={{ fontSize: 9.5, color: mutedText, textDecoration: 'line-through' }}>
                          {prod.regular_price}
                        </span>
                      )}
                    </div>
                    <StudioProductQuickAddButton
                      productId={prod.id}
                      productName={prod.name}
                      ctx={ctx}
                      blockAccentBg={blockAccentBg}
                      blockAccentInk={blockAccentInk}
                    />
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      ) : (
        <div style={{ display: 'grid', gridTemplateColumns: isWideViewport ? 'repeat(3, 1fr)' : '1fr 1fr', gap: isWideViewport ? 12 : 8 }}>
          {items.map((prod) => {
            const isFav = Boolean(wishlisted[prod.id]);
            const inCartQty = cart[prod.id] || 0;
            const justAdded = Boolean(recentlyAdded[prod.id]);
            const confirmed = justAdded || inCartQty > 0;
            return (
              <div
                key={prod._key}
                onClick={(e) => {
                  if (playMode) {
                    e.stopPropagation();
                    if (block.action?.type === 'open_screen' && block.action?.target) {
                      onSelectScreen(block.action.target);
                      return;
                    }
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
                  flexDirection: 'column',
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                <div style={{ ...(isWideViewport ? { aspectRatio: '4 / 3' } : { height: 92 }), position: 'relative', overflow: 'hidden', background: subtleBg }}>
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
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4, marginTop: 'auto', paddingTop: 2 }}>
                    <div style={{ display: 'flex', alignItems: 'baseline', gap: 3, minWidth: 0, overflow: 'hidden' }}>
                      <span style={{ fontWeight: 700, fontSize: 11.5, color: accent, whiteSpace: 'nowrap' }}>{prod.price}</span>
                      {prod.regular_price && prod.regular_price !== prod.price && inCartQty === 0 && (
                        <span style={{ fontSize: 9.5, color: mutedText, textDecoration: 'line-through', whiteSpace: 'nowrap' }}>
                          {prod.regular_price}
                        </span>
                      )}
                    </div>
                    <StudioProductQuickAddButton
                      productId={prod.id}
                      productName={prod.name}
                      ctx={ctx}
                      blockAccentBg={blockAccentBg}
                      blockAccentInk={blockAccentInk}
                    />
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}
      {paginationStyle === 'load_more' && fullPool.length > 0 && (
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 3, paddingTop: 6 }}>
          <button
            type="button"
            disabled={!canLoadMore && playMode}
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              if (canLoadMore) {
                setExtraCount((c) => c + baseLimit);
              }
            }}
            style={{
              padding: '6px 14px',
              borderRadius: 999,
              border: `1px solid ${canLoadMore || !playMode ? accent : borderCol}`,
              background: cardBg,
              color: canLoadMore || !playMode ? accent : mutedText,
              fontSize: 10.5,
              fontWeight: 700,
              cursor: playMode && canLoadMore ? 'pointer' : 'default',
              opacity: playMode && !canLoadMore ? 0.65 : 1
            }}
          >
            {canLoadMore || !playMode ? 'Load More Products' : 'All Products Loaded'}
          </button>
          <span style={{ fontSize: 9, color: mutedText }}>
            Showing {items.length} of {fullPool.length}
          </span>
        </div>
      )}
      {paginationStyle === 'numbered' && fullPool.length > 0 && (
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4, paddingTop: 6 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
            <button
              type="button"
              aria-label="Previous page"
              disabled={safePage <= 1}
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setPageIdx((p) => Math.max(1, p - 1));
              }}
              style={{
                minWidth: 24,
                height: 24,
                padding: '0 6px',
                borderRadius: 7,
                border: `1px solid ${borderCol}`,
                background: cardBg,
                color: 'inherit',
                display: 'inline-grid',
                placeItems: 'center',
                fontSize: 10,
                fontWeight: 700,
                opacity: safePage <= 1 ? 0.45 : 1,
                cursor: playMode && safePage > 1 ? 'pointer' : 'default'
              }}
            >
              ‹
            </button>
            {Array.from({ length: totalPages }, (_, i) => i + 1).map((num) => {
              const isActive = num === safePage;
              return (
                <button
                  key={num}
                  type="button"
                  aria-label={`Page ${num}`}
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    setPageIdx(num);
                  }}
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
                    cursor: playMode ? 'pointer' : 'default'
                  }}
                >
                  {num}
                </button>
              );
            })}
            <button
              type="button"
              aria-label="Next page"
              disabled={safePage >= totalPages}
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setPageIdx((p) => Math.min(totalPages, p + 1));
              }}
              style={{
                minWidth: 24,
                height: 24,
                padding: '0 6px',
                borderRadius: 7,
                border: `1px solid ${borderCol}`,
                background: cardBg,
                color: 'inherit',
                display: 'inline-grid',
                placeItems: 'center',
                fontSize: 10,
                fontWeight: 700,
                opacity: safePage >= totalPages ? 0.45 : 1,
                cursor: playMode && safePage < totalPages ? 'pointer' : 'default'
              }}
            >
              ›
            </button>
          </div>
          <span style={{ fontSize: 9, color: mutedText }}>
            Page {safePage} of {totalPages}
          </span>
        </div>
      )}
    </div>
  );
};

const StudioCartSummaryCard: React.FC<{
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
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    headingFont,
    cart,
    setCart,
    cartTouched,
    setCartTouched,
    cartCoupon,
    setCartCoupon,
    cartCouponApplied,
    setCartCouponApplied,
    notify
  } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const defaultPromoCode = (() => {
    if (typeof props.promo_placeholder === 'string' && props.promo_placeholder.trim()) {
      const clean = props.promo_placeholder.trim().toUpperCase();
      if (clean !== 'NOVA20' && clean !== 'HEARTH10') {
        return clean;
      }
    }
    switch (project.starter_kit) {
      case 'boutique-fashion':
        return 'STYLE15';
      case 'grocery-quick-add':
        return 'FRESH10';
      case 'electronics-megastore':
        return 'TECH15';
      case 'restaurant-cafe':
        return 'WELCOME10';
      default:
        return 'SAVE20';
    }
  })();
  const [couponError, setCouponError] = useState('');
  const [appliedCode, setAppliedCode] = useState(defaultPromoCode);
  const [orderNotes, setOrderNotes] = useState('');
  const orderNotesEnabled = Boolean(props.order_notes_enabled);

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

  const removeItem = (prodId: string, name: string) => {
    setCartTouched(true);
    setCart((prev) => {
      const base: Record<string, number> = cartTouched
        ? { ...prev }
        : Object.fromEntries(sampleDefaults.map((p) => [p.id, 1]));
      delete base[prodId];
      return base;
    });
    notify(`Removed "${name}" from preview cart.`);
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
              setCouponError('');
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
                gap: 8
              }}
            >
              <div style={{ width: 44, height: 44, borderRadius: 8, overflow: 'hidden', background: subtleBg, flexShrink: 0 }}>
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
              <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
                <div
                  style={{
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 4,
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
                    style={{ border: 'none', background: 'transparent', color: 'inherit', width: 18, height: 18, cursor: playMode ? 'pointer' : 'default', fontWeight: 700 }}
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
                    style={{ border: 'none', background: 'transparent', color: 'inherit', width: 18, height: 18, cursor: playMode ? 'pointer' : 'default', fontWeight: 700 }}
                  >
                    +
                  </button>
                </div>
                <button
                  type="button"
                  aria-label={`Remove ${prod.name} from cart`}
                  title="Remove item"
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    removeItem(prod.id, prod.name);
                  }}
                  style={{
                    width: 24,
                    height: 24,
                    borderRadius: 7,
                    border: `1px solid ${borderCol}`,
                    background: subtleBg,
                    color: mutedText,
                    display: 'grid',
                    placeItems: 'center',
                    cursor: playMode ? 'pointer' : 'default'
                  }}
                >
                  <Trash2 size={11.5} />
                </button>
              </div>
            </div>
          ))}

          {orderNotesEnabled && (
            <div
              style={{
                background: cardBg,
                border: `1px solid ${borderCol}`,
                borderRadius: radiusPx,
                padding: '9px 10px',
                display: 'flex',
                flexDirection: 'column',
                gap: 5
              }}
              onClick={(e) => {
                if (playMode) e.stopPropagation();
              }}
            >
              <label style={{ fontSize: 10, fontWeight: 700, color: mutedText }}>
                Kitchen / Order Notes
              </label>
              <textarea
                rows={2}
                readOnly={!playMode}
                aria-label="Order notes"
                placeholder="Allergies, spice level, or preparation instructions..."
                value={orderNotes}
                onChange={(e) => setOrderNotes(e.target.value)}
                style={{
                  width: '100%',
                  resize: 'none',
                  background: subtleBg,
                  border: `1px solid ${borderCol}`,
                  borderRadius: 7,
                  padding: '6px 8px',
                  color: 'inherit',
                  fontSize: 10,
                  outline: 'none',
                  fontFamily: 'inherit'
                }}
              />
            </div>
          )}

          {/* Interactive Promo Code Bar + Removable Emerald Chip + Itemized Totals */}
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
                placeholder={`Promo code (e.g. ${defaultPromoCode})`}
                value={cartCoupon}
                onChange={(e) => {
                  setCartCoupon(e.target.value.toUpperCase());
                  if (couponError) setCouponError('');
                }}
                style={{
                  flex: 1,
                  minWidth: 0,
                  background: subtleBg,
                  border: `1px solid ${couponError ? '#ef4444' : borderCol}`,
                  borderRadius: 7,
                  padding: '5px 8px',
                  color: 'inherit',
                  fontSize: 10,
                  outline: 'none'
                }}
              />
              <button
                type="button"
                onClick={(e) => {
                  if (!playMode) return;
                  e.stopPropagation();
                  const code = cartCoupon.trim().toUpperCase();
                  if (!code) {
                    setCouponError('Enter a promo code first.');
                    return;
                  }
                  setCouponError('');
                  setAppliedCode(code);
                  setCartCouponApplied(true);
                  notify(`Applied coupon "${code}" (20% off).`);
                }}
                style={{
                  border: 'none',
                  padding: '5px 10px',
                  borderRadius: 7,
                  background: cartCouponApplied ? '#059669' : `${accent}18`,
                  color: cartCouponApplied ? '#ffffff' : accent,
                  fontWeight: 700,
                  fontSize: 10,
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: 3.5,
                  cursor: playMode ? 'pointer' : 'default',
                  transition: 'background-color 0.18s ease'
                }}
              >
                {cartCouponApplied ? (
                  <>
                    <Check size={11} strokeWidth={3} />
                    <span>Applied</span>
                  </>
                ) : (
                  <span>Apply</span>
                )}
              </button>
            </div>
            {couponError && (
              <div style={{ fontSize: 9.8, color: '#ef4444', fontWeight: 600 }}>{couponError}</div>
            )}
            {cartCouponApplied && (
              <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                <span
                  style={{
                    display: 'inline-flex',
                    alignItems: 'center',
                    gap: 5,
                    padding: '3px 8px',
                    borderRadius: 999,
                    background: 'rgba(5, 150, 105, 0.14)',
                    border: '1px solid rgba(5, 150, 105, 0.35)',
                    color: '#059669',
                    fontSize: 9.8,
                    fontWeight: 700
                  }}
                >
                  <Check size={10} strokeWidth={3} />
                  <span>{appliedCode || cartCoupon || 'SAVE20'} · -20%</span>
                  <button
                    type="button"
                    aria-label={`Remove promo code ${appliedCode || cartCoupon || 'SAVE20'}`}
                    onClick={(e) => {
                      if (!playMode) return;
                      e.stopPropagation();
                      setCartCouponApplied(false);
                      setCartCoupon('');
                      notify('Removed promo code.');
                    }}
                    style={{
                      border: 'none',
                      background: 'transparent',
                      color: '#059669',
                      padding: 0,
                      display: 'inline-grid',
                      placeItems: 'center',
                      cursor: 'pointer'
                    }}
                  >
                    <X size={11} />
                  </button>
                </span>
              </div>
            )}
            <div style={{ display: 'flex', justifyContent: 'space-between', color: mutedText }}>
              <span>Subtotal</span>
              <span className="mono">{curSym}{subtotalNum.toFixed(2)}</span>
            </div>
            {cartCouponApplied && discountNum > 0 && (
              <div style={{ display: 'flex', justifyContent: 'space-between', color: '#059669', fontWeight: 600 }}>
                <span>Promo ({appliedCode || cartCoupon || 'SAVE20'})</span>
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
};

const StudioCheckoutHandoffCard: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
  renderAccentLabel: (label: React.ReactNode) => React.ReactNode;
}> = ({ block, ctx, accent, blockAccentBg, blockAccentInk, renderAccentLabel }) => {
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
    cart,
    setCart,
    cartTouched,
    setCartTouched,
    cartCoupon,
    setCartCoupon,
    cartCouponApplied,
    setCartCouponApplied,
    onSelectScreen,
    notify
  } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const [receiptOpen, setReceiptOpen] = useState(false);

  useEffect(() => {
    if (!playMode && receiptOpen) setReceiptOpen(false);
  }, [playMode, receiptOpen]);

  useEffect(() => {
    setReceiptOpen(false);
  }, [ctx.screen.id, ctx.project.slug]);

  const curSym = previewData.currency_symbol || '$';
  const sampleDefaults = previewData.products.slice(0, 2);
  const entries = Object.entries(cart).filter(([, qty]) => qty > 0);
  const items = cartTouched
    ? entries
        .map(([id, qty]) => ({
          prod: previewData.products.find((p) => p.id === id),
          qty
        }))
        .filter((x): x is { prod: NonNullable<typeof x.prod>; qty: number } => Boolean(x.prod))
    : sampleDefaults.map((prod) => ({ prod, qty: 1 }));
  const subtotalNum = items.reduce((sum, it) => {
    const parsed = parseFloat((it.prod.price || '0').replace(/[^0-9.]/g, '')) || 0;
    return sum + parsed * it.qty;
  }, 0);
  const discountNum = cartCouponApplied ? Math.round(subtotalNum * 0.2 * 100) / 100 : 0;
  const totalNum = Math.max(0, subtotalNum - discountNum);
  const itemCount = items.reduce((s, it) => s + it.qty, 0);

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
      <button
        type="button"
        onClick={(e) => {
          if (!playMode) return;
          e.stopPropagation();
          setReceiptOpen(true);
          notify('Simulated checkout opened — Order #4082 confirmed.');
        }}
        style={{
          border: 'none',
          background: blockAccentBg,
          color: blockAccentInk,
          textAlign: 'center',
          padding: '10px 12px',
          borderRadius: Math.max(8, radiusPx - 2),
          fontWeight: 700,
          fontSize: 12,
          cursor: playMode ? 'pointer' : 'default'
        }}
      >
        {renderAccentLabel((props.button_label as string) || 'Proceed to Secure Checkout')}
      </button>
      <div style={{ fontSize: 10, color: mutedText, textAlign: 'center' }}>
        {typeof props.note === 'string' && props.note && !/woocommerce store api/i.test(props.note)
          ? props.note
          : 'Secure checkout with full card, wallet & coupon support.'}
      </div>

      {playMode && receiptOpen && (
        <div
          onClick={(e) => {
            e.stopPropagation();
            setReceiptOpen(false);
          }}
          style={{
            position: 'fixed',
            inset: 8,
            borderRadius: device.cornerRadius,
            overflow: 'hidden',
            zIndex: 85,
            background: 'rgba(2, 6, 23, 0.64)',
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
              padding: 15,
              display: 'flex',
              flexDirection: 'column',
              gap: 10,
              boxShadow: '0 -12px 30px rgba(0,0,0,0.35)'
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontSize: 11, fontWeight: 700, color: mutedText, display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                <ShoppingBag size={12} color={accent} /> Simulated Checkout
              </span>
              <button
                type="button"
                aria-label="Close checkout receipt"
                onClick={() => setReceiptOpen(false)}
                style={{ border: 'none', background: 'transparent', color: mutedText, cursor: 'pointer', padding: 2 }}
              >
                <X size={15} />
              </button>
            </div>

            <div
              style={{
                background: 'rgba(5, 150, 105, 0.12)',
                border: '1px solid rgba(5, 150, 105, 0.32)',
                borderRadius: 12,
                padding: '12px 12px',
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                textAlign: 'center',
                gap: 4
              }}
            >
              <div
                style={{
                  width: 34,
                  height: 34,
                  borderRadius: 999,
                  background: '#059669',
                  color: '#ffffff',
                  display: 'grid',
                  placeItems: 'center'
                }}
              >
                <Check size={18} strokeWidth={3} />
              </div>
              <div style={{ fontWeight: 800, fontSize: 14, color: '#059669' }}>Order Confirmed</div>
              <div style={{ fontSize: 10.5, color: mutedText }}>
                Demo Order <strong style={{ color: 'inherit' }}>#4082</strong> · {itemCount || 1} {itemCount === 1 ? 'item' : 'items'}
              </div>
            </div>

            <div
              style={{
                background: subtleBg,
                border: `1px solid ${borderCol}`,
                borderRadius: 10,
                padding: '9px 10px',
                display: 'flex',
                flexDirection: 'column',
                gap: 5,
                fontSize: 10.5
              }}
            >
              {items.slice(0, 3).map(({ prod, qty }) => {
                const unitPrice = parseFloat((prod.price || '0').replace(/[^0-9.]/g, '')) || 0;
                const lineSubtotal = unitPrice * qty;
                return (
                  <div key={prod.id} style={{ display: 'flex', justifyContent: 'space-between', gap: 8 }}>
                    <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {qty} × {prod.name}
                    </span>
                    <span className="mono" style={{ fontWeight: 600, flexShrink: 0 }}>
                      {curSym}{lineSubtotal.toFixed(2)}
                    </span>
                  </div>
                );
              })}
              {cartCouponApplied && discountNum > 0 && (
                <div style={{ display: 'flex', justifyContent: 'space-between', color: '#059669', fontWeight: 600 }}>
                  <span>Promo ({cartCoupon || 'SAVE20'})</span>
                  <span className="mono">-{curSym}{discountNum.toFixed(2)}</span>
                </div>
              )}
              <div style={{ height: 1, background: borderCol }} />
              <div style={{ display: 'flex', justifyContent: 'space-between', fontWeight: 800, fontSize: 12 }}>
                <span>Total Paid</span>
                <span className="mono" style={{ color: accent }}>{curSym}{totalNum.toFixed(2)}</span>
              </div>
            </div>

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
              <button
                type="button"
                onClick={() => {
                  setReceiptOpen(false);
                  const shopTarget = project.screens.some((s) => s.id === 'shop') ? 'shop' : project.screens[0]?.id || 'home';
                  onSelectScreen(shopTarget);
                }}
                style={{
                  border: 'none',
                  background: blockAccentBg,
                  color: blockAccentInk,
                  borderRadius: 9,
                  padding: '8px 10px',
                  fontSize: 11,
                  fontWeight: 700,
                  cursor: 'pointer'
                }}
              >
                Continue Shopping
              </button>
              <button
                type="button"
                onClick={() => {
                  setCartTouched(true);
                  setCart({});
                  setCartCoupon('');
                  setCartCouponApplied(false);
                  setReceiptOpen(false);
                  notify('Cleared preview cart.');
                }}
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
                Clear Cart
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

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
    const tileStyle: React.CSSProperties = {
      minWidth: 22,
      textAlign: 'center',
      fontSize: 10.5,
      fontWeight: 800,
      fontVariantNumeric: 'tabular-nums',
      color: accent,
      padding: '2.5px 5px',
      borderRadius: 6,
      background: cardBg,
      border: `1px solid ${borderCol}`
    };
    return (
      <div style={{ display: 'flex', alignItems: 'center', gap: 3, flexShrink: 0 }}>
        <Clock size={11} color={accent} style={{ marginRight: 2 }} />
        <span className="mono" style={tileStyle}>{hh}</span>
        <span style={{ fontSize: 10, fontWeight: 800, color: accent }}>:</span>
        <span className="mono" style={tileStyle}>{mm}</span>
        <span style={{ fontSize: 10, fontWeight: 800, color: accent }}>:</span>
        <span className="mono" style={tileStyle}>{ss}</span>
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
                      <div
                        style={{
                          display: 'inline-block',
                          fontSize: 9.5,
                          color: '#ffffff',
                          background: 'rgba(15, 23, 42, 0.58)',
                          padding: '1px 6px',
                          borderRadius: 999,
                          fontWeight: 700,
                          marginTop: 2
                        }}
                      >
                        {tile.meta}
                      </div>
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
              background: phoneDark ? `${accent}1C` : `${accent}12`,
              border: `1px solid ${accent}40`,
              display: 'flex',
              flexDirection: 'column',
              gap: 6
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

      case 'category_strip': {
        const layoutStyle =
          props.layout_style === 'photo_circles' || props.layout_style === 'photo_cards'
            ? props.layout_style
            : 'pills';
        const resolveCatPhoto = (catName: string, idx: number): string => {
          const matchedProd = previewData.products.find(
            (p) => p.image && p.category.toLowerCase() === catName.toLowerCase()
          );
          if (matchedProd?.image) return matchedProd.image;
          return resolveCategoryPhoto(catName, project.starter_kit, idx);
        };
        const scrollFadeStyle: React.CSSProperties = isCompact360
          ? {
              maskImage: 'linear-gradient(90deg, #000 0%, #000 88%, transparent 100%)',
              WebkitMaskImage: 'linear-gradient(90deg, #000 0%, #000 88%, transparent 100%)',
              paddingRight: 16
            }
          : {};
        const catItems = [{ id: 'all', name: 'All' }, ...previewData.categories];

        if (layoutStyle === 'photo_circles') {
          return (
            <div>
              <div style={{ fontWeight: 700, fontSize: 12, marginBottom: 8 }}>{block.title}</div>
              <div style={{ display: 'flex', gap: 10, overflowX: 'auto', paddingBottom: 3, ...scrollFadeStyle }}>
                {catItems.map((cat, idx) => {
                  const isSel = activeCategory === cat.name;
                  const imgSrc = cat.id === 'all' ? resolveHeroPhoto(project.starter_kit) : resolveCatPhoto(cat.name, idx);
                  return (
                    <button
                      key={cat.id}
                      type="button"
                      onClick={(e) => {
                        if (playMode) {
                          e.stopPropagation();
                          setActiveCategory(cat.name);
                        }
                      }}
                      style={{
                        border: 'none',
                        background: 'transparent',
                        color: 'inherit',
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'center',
                        gap: 5,
                        padding: 0,
                        flexShrink: 0,
                        width: 62,
                        cursor: 'pointer'
                      }}
                    >
                      <div
                        style={{
                          width: 56,
                          height: 56,
                          borderRadius: 999,
                          padding: 2,
                          border: `2px solid ${isSel ? accent : borderCol}`,
                          overflow: 'hidden',
                          background: subtleBg
                        }}
                      >
                        <img
                          src={imgSrc}
                          alt={cat.name}
                          loading="lazy"
                          decoding="async"
                          style={{ width: '100%', height: '100%', borderRadius: 999, objectFit: 'cover', display: 'block' }}
                        />
                      </div>
                      <span
                        style={{
                          fontSize: 9.8,
                          fontWeight: isSel ? 700 : 600,
                          color: isSel ? accent : 'inherit',
                          maxWidth: 62,
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap'
                        }}
                      >
                        {cat.name}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>
          );
        }

        if (layoutStyle === 'photo_cards') {
          return (
            <div>
              <div style={{ fontWeight: 700, fontSize: 12, marginBottom: 8 }}>{block.title}</div>
              <div style={{ display: 'flex', gap: 8, overflowX: 'auto', paddingBottom: 3, ...scrollFadeStyle }}>
                {catItems.map((cat, idx) => {
                  const isSel = activeCategory === cat.name;
                  const imgSrc = cat.id === 'all' ? resolveHeroPhoto(project.starter_kit) : resolveCatPhoto(cat.name, idx);
                  return (
                    <button
                      key={cat.id}
                      type="button"
                      onClick={(e) => {
                        if (playMode) {
                          e.stopPropagation();
                          setActiveCategory(cat.name);
                        }
                      }}
                      style={{
                        position: 'relative',
                        width: 116,
                        height: 72,
                        borderRadius: Math.max(8, radiusPx - 2),
                        overflow: 'hidden',
                        border: isSel ? `2px solid ${accent}` : `1px solid ${borderCol}`,
                        padding: 0,
                        flexShrink: 0,
                        cursor: 'pointer',
                        background: '#0f131a',
                        textAlign: 'left'
                      }}
                    >
                      <img
                        src={imgSrc}
                        alt={cat.name}
                        loading="lazy"
                        decoding="async"
                        style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                      />
                      <div
                        style={{
                          position: 'absolute',
                          inset: 0,
                          background: 'linear-gradient(180deg, rgba(8,11,18,0.1) 0%, rgba(8,11,18,0.82) 100%)'
                        }}
                      />
                      <span
                        style={{
                          position: 'absolute',
                          left: 8,
                          right: 8,
                          bottom: 7,
                          color: '#ffffff',
                          fontSize: 10.5,
                          fontWeight: 700,
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap'
                        }}
                      >
                        {cat.name}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>
          );
        }

        return (
          <div>
            <div style={{ fontWeight: 600, fontSize: 12, marginBottom: 7 }}>{block.title}</div>
            <div style={{ display: 'flex', gap: 6, overflowX: 'auto', paddingBottom: 2, ...scrollFadeStyle }}>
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
      }

      case 'product_grid':
        return (
          <StudioProductGridBlock
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
          />
        );

      case 'cart_summary':
        return (
          <StudioCartSummaryCard
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
          />
        );

      case 'checkout_handoff':
        return (
          <StudioCheckoutHandoffCard
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
            renderAccentLabel={renderAccentLabel}
          />
        );

      case 'product_carousel': {
        const isCartUpsell =
          ctx.screen.id === 'cart' ||
          block.id.includes('upsell') ||
          Boolean(props.exclude_cart_items);
        const activeCartIds = new Set<string>(
          ctx.cartTouched
            ? Object.entries(cart).filter(([, q]) => q > 0).map(([id]) => id)
            : previewData.products.slice(0, 2).map((p) => p.id)
        );
        const candidateProducts = isCartUpsell
          ? previewData.products.filter((p) => !activeCartIds.has(p.id))
          : previewData.products;
        const items = (candidateProducts.length > 0 ? candidateProducts : previewData.products).slice(0, Number(props.limit) || 6);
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
              {items.map((p) => {
                const isFav = Boolean(wishlisted[p.id]);
                const inCartQty = cart[p.id] || 0;
                const justAdded = Boolean(recentlyAdded[p.id]);
                const confirmed = justAdded || inCartQty > 0;
                return (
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
                      overflow: 'hidden',
                      cursor: playMode ? 'pointer' : 'default'
                    }}
                  >
                    <div style={{ height: 82, position: 'relative', background: subtleBg, overflow: 'hidden' }}>
                      {p.image ? (
                        <img src={p.image} alt={p.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                      ) : (
                        <ProductArtwork id={p.id} name={p.name} category={p.category} accent={accent} />
                      )}
                      <button
                        type="button"
                        aria-label={`Save ${p.name} to wishlist`}
                        onClick={(e) => {
                          if (!playMode) return;
                          e.stopPropagation();
                          setWishlisted((prev) => ({ ...prev, [p.id]: !prev[p.id] }));
                        }}
                        style={{
                          position: 'absolute',
                          top: 5,
                          right: 5,
                          width: 21,
                          height: 21,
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
                    <div style={{ padding: 7, display: 'flex', flexDirection: 'column', gap: 3 }}>
                      <div style={{ fontSize: 10.5, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {p.name}
                      </div>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                        <span style={{ fontSize: 11, fontWeight: 700, color: accent, whiteSpace: 'nowrap' }}>{p.price}</span>
                        <StudioProductQuickAddButton
                          productId={p.id}
                          productName={p.name}
                          ctx={ctx}
                          blockAccentBg={blockAccentBg}
                          blockAccentInk={blockAccentInk}
                          compact
                        />
                      </div>
                    </div>
                  </div>
                );
              })}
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
              <div style={{ display: 'grid', gridTemplateColumns: isWideViewport ? 'repeat(3, 1fr)' : '1fr 1fr', gap: isWideViewport ? 10 : 7 }}>
                {shownProducts.map((p) => {
                  const isFav = Boolean(wishlisted[p.id]);
                  const inCartQty = cart[p.id] || 0;
                  const justAdded = Boolean(recentlyAdded[p.id]);
                  const confirmed = justAdded || inCartQty > 0;
                  return (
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
                      <div style={{ height: 68, position: 'relative', background: subtleBg, overflow: 'hidden' }}>
                        {p.image ? (
                          <img src={p.image} alt={p.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                        ) : (
                          <ProductArtwork id={p.id} name={p.name} category={p.category} accent={accent} />
                        )}
                        <button
                          type="button"
                          aria-label={`Save ${p.name} to wishlist`}
                          onClick={(e) => {
                            if (!playMode) return;
                            e.stopPropagation();
                            setWishlisted((prev) => ({ ...prev, [p.id]: !prev[p.id] }));
                          }}
                          style={{
                            position: 'absolute',
                            top: 5,
                            right: 5,
                            width: 21,
                            height: 21,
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
                      <div style={{ padding: 7, display: 'flex', flexDirection: 'column', gap: 3 }}>
                        <div style={{ fontSize: 10.5, fontWeight: 600, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{p.name}</div>
                        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                          <span style={{ fontSize: 11, fontWeight: 700, color: accent, whiteSpace: 'nowrap' }}>{p.price}</span>
                          <StudioProductQuickAddButton
                            productId={p.id}
                            productName={p.name}
                            ctx={ctx}
                            blockAccentBg={blockAccentBg}
                            blockAccentInk={blockAccentInk}
                            compact
                          />
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        );
      }

      case 'promo_banner_grid': {
        const layout = (props.layout as string) || '2-up';
        const banners = Array.isArray(props.banners) && props.banners.length > 0
          ? (props.banners as Array<{ badge?: string; title: string; subtitle?: string; cta?: string; photo?: string; image_url?: string; target?: string }>)
          : [
              { badge: 'LIMITED', title: 'Desk Essentials', subtitle: 'Up to 25% off', cta: 'Shop', photo: 'keyboard' },
              { badge: 'SPONSOR', title: 'Studio Audio', subtitle: 'Free shipping', cta: 'Explore', photo: 'headphones' }
            ];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            {block.title?.trim() && (
              <div style={{ fontWeight: 700, fontSize: 12, fontFamily: headingFont }}>{block.title}</div>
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
                    onClick={(e) => {
                      if (!playMode) return;
                      if (bn.target && project.screens.some((s) => s.id === bn.target)) {
                        e.stopPropagation();
                        onSelectScreen(bn.target);
                      }
                    }}
                    style={{
                      position: 'relative',
                      height: layout === '1-up' ? 112 : 102,
                      borderRadius: radiusPx,
                      overflow: 'hidden',
                      border: `1px solid ${borderCol}`,
                      cursor: playMode ? 'pointer' : 'default'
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
        const rawBrands = Array.isArray(props.brands)
          ? (props.brands as Array<string | { name?: string; logo_url?: string; image_url?: string; photo?: string }>)
          : ['Nordic', 'Kova', 'Aether', 'Loom', 'Solis'];
        const brandLogos = (props.brand_logos && typeof props.brand_logos === 'object'
          ? (props.brand_logos as Record<string, string>)
          : {});
        const normalized = rawBrands
          .map((item) => {
            if (typeof item === 'string') {
              const logoUrl = brandLogos[item] || '';
              return { name: item, imageUrl: logoUrl, photo: '' };
            }
            return {
              name: item?.name || 'Brand',
              imageUrl: item?.logo_url || item?.image_url || brandLogos[item?.name || ''] || '',
              photo: item?.photo || ''
            };
          })
          .filter((b) => b.name.trim() !== '');
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ fontWeight: 700, fontSize: 12, fontFamily: headingFont }}>{block.title}</div>
            <div style={{ display: 'flex', gap: 7, overflowX: 'auto', paddingBottom: 2 }}>
              {normalized.map((br, idx) => {
                const logoSrc = br.imageUrl || br.photo ? resolveCanvasImageUrl(br.imageUrl, br.photo, ctx.projectMediaMap) : '';
                return (
                  <div
                    key={`${br.name}-${idx}`}
                    style={{
                      padding: logoSrc ? '5px 10px' : '6px 12px',
                      borderRadius: Math.max(8, radiusPx - 2),
                      background: cardBg,
                      border: `1px solid ${borderCol}`,
                      display: 'inline-flex',
                      alignItems: 'center',
                      gap: 6,
                      flexShrink: 0
                    }}
                  >
                    {logoSrc && (
                      <img
                        src={logoSrc}
                        alt={br.name}
                        loading="lazy"
                        decoding="async"
                        style={{ height: 18, maxWidth: 46, width: 'auto', objectFit: 'contain', display: 'block', borderRadius: 3 }}
                      />
                    )}
                    <span
                      style={{
                        fontSize: 10.5,
                        fontWeight: 700,
                        letterSpacing: '0.03em',
                        whiteSpace: 'nowrap'
                      }}
                    >
                      {br.name}
                    </span>
                  </div>
                );
              })}
            </div>
          </div>
        );
      }

      case 'reviews_carousel': {
        const rawReviews = Array.isArray(props.reviews)
          ? (props.reviews as Array<{ author: string; rating?: number; text?: string; quote?: string; verified?: boolean; date?: string }>)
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
                { author: 'Maya R.', rating: 5, text: 'Fast checkout and crisp native layout.', verified: true, date: '2 days ago' },
                { author: 'Daniel K.', rating: 5, text: 'Zero lag on older Android phones.', verified: true, date: '1 week ago' }
              ];
        const avgRating = (
          reviews.reduce((sum, r) => sum + Math.min(5, Math.max(1, Number(r.rating) || 5)), 0) /
          Math.max(1, reviews.length)
        ).toFixed(1);
        const makeInitials = (name: string) =>
          (name || 'C')
            .split(/\s+/)
            .map((w) => w[0] || '')
            .join('')
            .slice(0, 2)
            .toUpperCase();
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
              <div style={{ fontWeight: 700, fontSize: 12, fontFamily: headingFont, letterSpacing: headingTracking }}>{block.title}</div>
              <span
                style={{
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: 3.5,
                  fontSize: 9.5,
                  fontWeight: 700,
                  color: accent,
                  background: `${accent}16`,
                  padding: '2px 7px',
                  borderRadius: 999
                }}
              >
                <Star size={9.5} fill="#f59e0b" color="#f59e0b" />
                <span>{avgRating} · {canShowVerified ? 'Verified Reviews' : 'Customer Reviews'}</span>
              </span>
            </div>
            <div style={{ display: 'flex', gap: 8, overflowX: 'auto', paddingBottom: 2 }}>
              {reviews.map((rev, idx) => (
                <div
                  key={idx}
                  style={{
                    width: 192,
                    flexShrink: 0,
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: radiusPx,
                    padding: 10,
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 6
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                    <div
                      style={{
                        width: 24,
                        height: 24,
                        borderRadius: 999,
                        background: `${accent}20`,
                        color: accent,
                        fontSize: 9.5,
                        fontWeight: 800,
                        display: 'grid',
                        placeItems: 'center',
                        flexShrink: 0
                      }}
                    >
                      {makeInitials(rev.author)}
                    </div>
                    <div style={{ minWidth: 0, flex: 1 }}>
                      <div style={{ fontSize: 10, fontWeight: 700, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {rev.author}
                      </div>
                      <div style={{ fontSize: 8.8, color: mutedText }}>
                        {rev.date || (idx === 0 ? '2 days ago' : '1 week ago')}
                        {canShowVerified && rev.verified === true ? ' · Verified' : ''}
                      </div>
                    </div>
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 2 }}>
                    {Array.from({ length: rev.rating || 5 }).map((_, s) => (
                      <Star key={s} size={9.5} fill="#f59e0b" color="#f59e0b" />
                    ))}
                  </div>
                  <div style={{ fontSize: 10.5, color: mutedText, lineHeight: 1.38 }}>&ldquo;{rev.text || rev.quote || ''}&rdquo;</div>
                </div>
              ))}
            </div>
          </div>
        );
      }

    case 'category_grid':
      return (
        <StudioCategoryGridBlock
          block={block}
          ctx={ctx}
          accent={accent}
          blockAccentBg={blockAccentBg}
          blockAccentInk={blockAccentInk}
        />
      );

    case 'menu_list':
      return (
        <StudioMenuListBlock
          block={block}
          ctx={ctx}
          accent={accent}
          blockAccentBg={blockAccentBg}
          blockAccentInk={blockAccentInk}
        />
      );

    case 'order_status_card':
      return (
        <StudioOrderStatusCardBlock
          block={block}
          ctx={ctx}
          accent={accent}
        />
      );

    default:
      return undefined;
  }
}

const StudioCategoryGridBlock: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
}> = ({ block, ctx, accent }) => {
  const { previewData, playMode, isWideViewport, radiusPx, cardBg, subtleBg, borderCol, mutedText, headingFont, setActiveCategory, onSelectScreen } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const cols = isWideViewport ? 3 : Number(props.columns) === 3 ? 3 : 2;
  const cardStyle = props.card_style === 'clean_tile' ? 'clean_tile' : 'photo_overlay';
  const showCount = props.show_count !== false;
  const showSubcategories = props.show_subcategories !== false;
  const isWP = (block.data_binding || '').toLowerCase().startsWith('wp:');

  const [drillParent, setDrillParent] = useState<{ id: string; name: string } | null>(null);

  const baseCategories = (previewData.categories.length > 0
    ? previewData.categories
    : [
        { id: 'c1', name: 'Footwear', count: 14, icon: 'grid' },
        { id: 'c2', name: 'Watches', count: 9, icon: 'clock' },
        { id: 'c3', name: 'Audio', count: 11, icon: 'headphones' },
        { id: 'c4', name: 'Desk', count: 7, icon: 'monitor' }
      ]).map((c, idx) => ({
    ...c,
    photo: c.image || resolveCategoryPhoto(c.name, ctx.project.starter_kit, idx)
  }));

  const displayedItems = drillParent
    ? [
        { id: `${drillParent.id}-all`, name: `All ${drillParent.name}`, count: 8, photo: resolveCategoryPhoto(drillParent.name, ctx.project.starter_kit, 0), isLeaf: true },
        { id: `${drillParent.id}-new`, name: `New in ${drillParent.name}`, count: 4, photo: resolveCategoryPhoto(drillParent.name, ctx.project.starter_kit, 1), isLeaf: true },
        { id: `${drillParent.id}-best`, name: `Best Sellers`, count: 5, photo: STUDIO_PHOTOS.commerceHero, isLeaf: true },
        { id: `${drillParent.id}-sale`, name: `Limited Offers`, count: 3, photo: STUDIO_PHOTOS.sling, isLeaf: true }
      ]
    : baseCategories.map((c, i) => ({
        id: c.id,
        name: c.name,
        count: c.count,
        photo: c.photo,
        isLeaf: !showSubcategories || i > 1
      }));

  const openCategoryTarget = (catName: string) => {
    setActiveCategory(catName);
    const targetScreen = isWP
      ? ctx.project.screens.find((s) => s.id === 'blog' || s.id === 'topics' || s.blocks.some((b) => b.type === 'posts_feed'))?.id || 'home'
      : ctx.project.screens.find((s) => s.id === 'shop' || s.blocks.some((b) => b.type === 'product_grid'))?.id || 'shop';
    onSelectScreen(targetScreen);
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
        <span style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title || 'Categories'}</span>
        {drillParent && (
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              setDrillParent(null);
            }}
            style={{
              border: 'none',
              background: subtleBg,
              color: accent,
              borderRadius: 999,
              padding: '3px 8px',
              fontSize: 9.5,
              fontWeight: 700,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 3,
              cursor: 'pointer'
            }}
          >
            <ArrowLeft size={9.5} />
            <span>All Categories</span>
          </button>
        )}
      </div>
      <div style={{ display: 'grid', gridTemplateColumns: `repeat(${cols}, 1fr)`, gap: 8 }}>
        {displayedItems.map((cat) => (
          <button
            key={cat.id}
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              if (!cat.isLeaf && showSubcategories && !drillParent) {
                setDrillParent({ id: cat.id, name: cat.name });
                return;
              }
              openCategoryTarget(drillParent ? drillParent.name : cat.name);
            }}
            style={{
              border: `1px solid ${borderCol}`,
              borderRadius: radiusPx,
              overflow: 'hidden',
              background: cardBg,
              padding: 0,
              textAlign: 'left',
              cursor: playMode ? 'pointer' : 'default',
              display: 'flex',
              flexDirection: 'column'
            }}
          >
            {cardStyle === 'photo_overlay' ? (
              <div style={{ position: 'relative', height: cols === 3 ? 76 : 94, width: '100%', background: subtleBg }}>
                <img src={cat.photo} alt={cat.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(9,14,23,0.12) 0%, rgba(9,14,23,0.78) 100%)' }} />
                {showCount && (
                  <span
                    style={{
                      position: 'absolute',
                      top: 6,
                      right: 6,
                      fontSize: 8.5,
                      fontWeight: 700,
                      padding: '1.5px 6px',
                      borderRadius: 999,
                      background: 'rgba(15,23,42,0.74)',
                      color: '#ffffff',
                      fontVariantNumeric: 'tabular-nums'
                    }}
                  >
                    {cat.count}
                  </span>
                )}
                <div style={{ position: 'absolute', left: 8, right: 8, bottom: 7, display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                  <span style={{ color: '#ffffff', fontWeight: 700, fontSize: cols === 3 ? 10 : 11.2, lineHeight: 1.2, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {cat.name}
                  </span>
                  {!cat.isLeaf && showSubcategories && !drillParent && <ChevronRight size={11} color="#ffffff" />}
                </div>
              </div>
            ) : (
              <>
                <div style={{ height: cols === 3 ? 58 : 72, width: '100%', background: subtleBg, overflow: 'hidden' }}>
                  <img src={cat.photo} alt={cat.name} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                </div>
                <div style={{ padding: '7px 8px', display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                  <div style={{ minWidth: 0 }}>
                    <div style={{ fontWeight: 700, fontSize: cols === 3 ? 10 : 11, color: 'inherit', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {cat.name}
                    </div>
                    {showCount && (
                      <div style={{ fontSize: 9, color: mutedText, fontVariantNumeric: 'tabular-nums' }}>
                        {cat.count} items
                      </div>
                    )}
                  </div>
                  {!cat.isLeaf && showSubcategories && !drillParent && <ChevronRight size={11} color={mutedText} />}
                </div>
              </>
            )}
          </button>
        ))}
      </div>
    </div>
  );
};

const StudioMenuListBlock: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
}> = ({ block, ctx, accent, blockAccentBg, blockAccentInk }) => {
  const { previewData, projectMediaMap, playMode, radiusPx, cardBg, subtleBg, borderCol, mutedText, headingFont, addToCart, onSelectScreen, notify } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const isWoo = (block.data_binding || '').toLowerCase().startsWith('woo:');
  const showPhotos = props.show_photos !== false;
  const buttonAction = props.button_action === 'book' ? 'book' : 'quick_add';
  const [addedRowMap, setAddedRowMap] = useState<Record<string, boolean>>({});
  const addedRowTimersRef = useRef<Record<string, number>>({});

  useEffect(() => {
    const timers = addedRowTimersRef.current;
    return () => {
      Object.values(timers).forEach((id) => window.clearTimeout(id));
    };
  }, []);

  type MenuRow = { id: string; title: string; price: string; tag?: string; desc?: string; photoSrc?: string };
  const rows: MenuRow[] = isWoo
    ? previewData.products.slice(0, 6).map((p) => ({
        id: p.id,
        title: p.name,
        price: p.price,
        tag: p.badge || p.category,
        desc: p.short_desc,
        photoSrc: p.image || resolveProductPhoto(p.id, p.name, p.category) || resolveHeroPhoto(ctx.project.starter_kit)
      }))
    : (Array.isArray(props.items) && (props.items as unknown[]).length > 0
        ? (props.items as Array<{ title?: string; price?: string; tag?: string; desc?: string; photo?: string; image_url?: string }>)
        : [
            { title: 'Signature Pour-Over Flight', price: '$14', tag: '15 min', desc: 'Three single-origin seasonal roasts brewed tableside.', photo: 'pourover' },
            { title: 'Artisan Sourdough Tartine', price: '$16', tag: 'Vegan', desc: 'Whipped cashew ricotta, roasted figs, and thyme honey.', photo: 'restaurant' },
            { title: 'Botanical Scalp & Glow Ritual', price: '$85', tag: '45 min', desc: 'Deep steam infusion with cold-pressed rosemary oil.', photo: 'salon' }
          ]
      ).map((it, idx) => ({
        id: `menu-${idx}`,
        title: it.title || `Menu Item ${idx + 1}`,
        price: it.price || '$18',
        tag: it.tag || '',
        desc: it.desc || '',
        photoSrc: resolveCanvasImageUrl(it.image_url, it.photo, projectMediaMap) || resolveEditorialPhoto(it.photo || 'restaurant')
      }));

  const handleRowAction = (row: MenuRow) => {
    if (!playMode) return;
    if (buttonAction === 'book') {
      const bookScreen = ctx.project.screens.find((s) => s.id === 'book' || s.blocks.some((b) => b.type === 'booking_slots'))?.id;
      if (bookScreen) {
        onSelectScreen(bookScreen);
      }
      notify(`Selected "${row.title}" for booking.`);
      return;
    }
    if (isWoo) {
      addToCart(row.id, row.title, 1);
    } else {
      addToCart(row.id, row.title, 1);
    }
    setAddedRowMap((prev) => ({ ...prev, [row.id]: true }));
    if (addedRowTimersRef.current[row.id]) {
      window.clearTimeout(addedRowTimersRef.current[row.id]);
    }
    addedRowTimersRef.current[row.id] = window.setTimeout(() => {
      delete addedRowTimersRef.current[row.id];
      setAddedRowMap((prev) => {
        const next = { ...prev };
        delete next[row.id];
        return next;
      });
    }, 1600);
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
      <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title || 'Menu & Services'}</div>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
        {rows.map((row) => {
          const confirmed = Boolean(addedRowMap[row.id]);
          return (
            <div
              key={row.id}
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
              {showPhotos && (
                <div style={{ width: 64, height: 64, borderRadius: Math.max(8, radiusPx - 3), overflow: 'hidden', background: subtleBg, flexShrink: 0 }}>
                  {row.photoSrc ? (
                    <img src={row.photoSrc} alt={row.title} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
                  ) : null}
                </div>
              )}
              <div style={{ flex: 1, minWidth: 0, display: 'flex', flexDirection: 'column', gap: 2.5 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 5, flexWrap: 'wrap' }}>
                  <span style={{ fontWeight: 700, fontSize: 11.2, lineHeight: 1.2 }}>{row.title}</span>
                  {row.tag && (
                    <span
                      style={{
                        fontSize: 8.5,
                        fontWeight: 700,
                        padding: '1.5px 6px',
                        borderRadius: 999,
                        background: `${accent}18`,
                        color: accent
                      }}
                    >
                      {row.tag}
                    </span>
                  )}
                </div>
                {row.desc && (
                  <div style={{ fontSize: 9.8, color: mutedText, lineHeight: 1.32, display: '-webkit-box', WebkitLineClamp: 2, WebkitBoxOrient: 'vertical', overflow: 'hidden' }}>
                    {row.desc}
                  </div>
                )}
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 2 }}>
                  <span style={{ fontWeight: 800, fontSize: 12, color: accent, fontVariantNumeric: 'tabular-nums' }}>{row.price}</span>
                  {buttonAction === 'book' ? (
                    <button
                      type="button"
                      onClick={(e) => {
                        if (!playMode) return;
                        e.stopPropagation();
                        handleRowAction(row);
                      }}
                      style={{
                        border: 'none',
                        background: blockAccentBg,
                        color: blockAccentInk,
                        borderRadius: 999,
                        padding: '4px 10px',
                        fontSize: 9.8,
                        fontWeight: 700,
                        cursor: playMode ? 'pointer' : 'default'
                      }}
                    >
                      Book
                    </button>
                  ) : (
                    <StudioProductQuickAddButton
                      productId={row.id}
                      productName={row.title}
                      ctx={ctx}
                      blockAccentBg={blockAccentBg}
                      blockAccentInk={blockAccentInk}
                    />
                  )}
                </div>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
};

const StudioOrderStatusCardBlock: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
}> = ({ block, ctx, accent }) => {
  const { playMode, radiusPx, cardBg, subtleBg, borderCol, mutedText, notify } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const previewState = props.preview_state === 'shipped' ? 'shipped' : props.preview_state === 'hidden' ? 'hidden' : 'processing';
  const label = typeof props.label === 'string' && props.label.trim() ? props.label.trim() : 'Order #4082';

  if (previewState === 'hidden') {
    if (playMode) return null;
    return (
      <div
        style={{
          padding: '8px 11px',
          borderRadius: radiusPx,
          border: `1px dashed ${borderCol}`,
          background: subtleBg,
          fontSize: 10,
          color: mutedText,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between'
        }}
      >
        <span>Active Order Tracker (Hidden when customer has no active order)</span>
      </div>
    );
  }

  const isShipped = previewState === 'shipped';
  const dotColor = isShipped ? '#059669' : '#f59e0b';
  const statusText = isShipped ? 'Shipped · Arriving Tomorrow' : 'Processing · Preparing Dispatch';

  return (
    <button
      type="button"
      onClick={(e) => {
        if (!playMode) return;
        e.stopPropagation();
        notify(`Opening live order tracking for ${label}.`);
      }}
      style={{
        width: '100%',
        border: `1px solid ${accent}45`,
        background: cardBg,
        borderRadius: radiusPx,
        padding: '9px 11px',
        display: 'flex',
        alignItems: 'center',
        gap: 9,
        textAlign: 'left',
        cursor: playMode ? 'pointer' : 'default'
      }}
    >
      <div
        style={{
          width: 30,
          height: 30,
          borderRadius: 999,
          background: `${accent}18`,
          color: accent,
          display: 'grid',
          placeItems: 'center',
          flexShrink: 0,
          position: 'relative'
        }}
      >
        <Package size={14} />
        <span
          style={{
            position: 'absolute',
            top: 1,
            right: 1,
            width: 7,
            height: 7,
            borderRadius: 999,
            background: dotColor,
            border: `1.5px solid ${cardBg}`
          }}
        />
      </div>
      <div style={{ flex: 1, minWidth: 0 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
          <span style={{ fontWeight: 700, fontSize: 11.2 }}>{label}</span>
          <span style={{ fontSize: 9, fontWeight: 700, color: dotColor }}>· {isShipped ? 'Shipped' : 'Processing'}</span>
        </div>
        <div style={{ fontSize: 9.8, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
          {statusText} → Track Order
        </div>
      </div>
      <ChevronRight size={14} color={accent} />
    </button>
  );
};
