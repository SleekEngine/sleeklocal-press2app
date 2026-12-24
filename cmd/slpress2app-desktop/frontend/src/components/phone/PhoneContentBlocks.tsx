import React, { useEffect, useRef, useState } from 'react';
import {
  Check,
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Clock,
  ExternalLink,
  Globe,
  Lock,
  Mail,
  Menu,
  Pause,
  Play,
  Search,
  ShieldCheck,
  ShoppingCart,
  Star,
  Truck,
  X
} from 'lucide-react';
import type { Block, PostItem } from '../../types';
import { computeMonogram } from '../../utils/projectNaming';
import { resolveCanvasImageUrl, resolveEditorialPhoto, resolveHeroPhoto, resolveLogoImageUrl, STUDIO_PHOTOS } from '../../utils/studioPhotos';
import { buildAccentFill, pickContrastInk } from '../../utils/themeColor';
import { NavGlyph } from '../design/NavIconPicker';
import type { PhoneBlockRenderContext } from './phoneTypes';

interface HeroSlideItem {
  title?: string;
  subtitle?: string;
  badge?: string;
  cta_label?: string;
  image_url?: string;
  photo?: string;
  action_target?: string;
}

const StudioHeroSliderBlock: React.FC<{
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
    isWideViewport,
    isCompact360,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    heroPad,
    headingFont,
    onSelectScreen
  } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const rawSlides = Array.isArray(props.slides)
    ? (props.slides as HeroSlideItem[]).filter((s) => s && typeof s === 'object').slice(0, 5)
    : [];
  const slides: HeroSlideItem[] =
    rawSlides.length > 0
      ? rawSlides
      : [
          {
            title: block.title,
            subtitle: typeof props.subtitle === 'string' ? props.subtitle : '',
            badge: typeof props.badge === 'string' ? props.badge : '',
            cta_label: typeof props.cta_label === 'string' ? props.cta_label : 'Explore',
            image_url: typeof props.image_url === 'string' ? props.image_url : '',
            photo: typeof props.photo === 'string' ? props.photo : ''
          }
        ];
  const [slideIdx, setSlideIdx] = useState(0);
  useEffect(() => {
    if (slideIdx >= slides.length) setSlideIdx(0);
  }, [slideIdx, slides.length]);

  const activeSlide = slides[Math.min(slideIdx, slides.length - 1)] || slides[0];
  const rawCustomUrl = typeof activeSlide.image_url === 'string' ? activeSlide.image_url.trim() : '';
  const selectedPhotoKey = typeof activeSlide.photo === 'string' ? activeSlide.photo.trim() : '';
  const hasExplicitImage =
    rawCustomUrl.startsWith('local-asset:') ||
    /^https?:\/\//i.test(rawCustomUrl) ||
    rawCustomUrl.startsWith('data:image/') ||
    (selectedPhotoKey && selectedPhotoKey in STUDIO_PHOTOS);
  const liveFallbackHero =
    !hasExplicitImage && previewData.live && previewData.products.length > 0 && previewData.products[0].image
      ? previewData.products[0].image
      : '';
  const heroPhoto = resolveCanvasImageUrl(
    rawCustomUrl,
    selectedPhotoKey,
    ctx.projectMediaMap,
    liveFallbackHero || resolveHeroPhoto(project.starter_kit)
  );
  const imageFit: React.CSSProperties['objectFit'] = props.image_fit === 'contain' ? 'contain' : 'cover';
  const imageFocal: React.CSSProperties['objectPosition'] =
    props.image_focal === 'top' ? 'center top' : props.image_focal === 'bottom' ? 'center bottom' : 'center center';
  const heroStyle =
    props.hero_style === 'full_bleed' || props.hero_style === 'split_promo' ? props.hero_style : 'card';
  const slideTitle = (activeSlide.title && activeSlide.title.trim()) || block.title;
  const slideSubtitle = typeof activeSlide.subtitle === 'string' ? activeSlide.subtitle : '';
  const slideBadge = typeof activeSlide.badge === 'string' ? activeSlide.badge.trim() : '';
  const slideCta = (activeSlide.cta_label && activeSlide.cta_label.trim()) || 'Explore';

  const handleSlideTap = (e: React.MouseEvent) => {
    if (!playMode) return;
    const target = (activeSlide.action_target || '').trim();
    if (target && project.screens.some((s) => s.id === target)) {
      e.stopPropagation();
      onSelectScreen(target);
    }
  };

  const renderDots = (lightSurface = false) =>
    slides.length > 1 ? (
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          gap: 5,
          marginTop: lightSurface ? 6 : 0
        }}
      >
        {slides.map((_, idx) => {
          const active = idx === slideIdx;
          return (
            <button
              key={idx}
              type="button"
              aria-label={`Slide ${idx + 1} of ${slides.length}`}
              onClick={(e) => {
                e.stopPropagation();
                setSlideIdx(idx);
              }}
              style={{
                width: active ? 16 : 6,
                height: 6,
                borderRadius: 999,
                border: 'none',
                padding: 0,
                background: active
                  ? lightSurface
                    ? accent
                    : '#ffffff'
                  : lightSurface
                    ? borderCol
                    : 'rgba(255,255,255,0.42)',
                cursor: 'pointer',
                transition: 'width 0.18s ease'
              }}
            />
          );
        })}
      </div>
    ) : null;

  if (heroStyle === 'split_promo') {
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
        <div
          onClick={handleSlideTap}
          style={{
            borderRadius: radiusPx,
            padding: 12,
            background: cardBg,
            border: `1px solid ${borderCol}`,
            display: 'grid',
            gridTemplateColumns: '1.25fr 0.95fr',
            alignItems: 'center',
            gap: 10,
            maxHeight: isWideViewport ? 220 : undefined,
            overflow: 'hidden',
            position: 'relative'
          }}
        >
          <div style={{ display: 'flex', flexDirection: 'column', gap: 5, minWidth: 0 }}>
            {slideBadge && (
              <span
                style={{
                  alignSelf: 'flex-start',
                  fontSize: 8.5,
                  fontWeight: 700,
                  textTransform: 'uppercase',
                  letterSpacing: '0.07em',
                  padding: '2px 7px',
                  borderRadius: 999,
                  background: `${accent}18`,
                  color: accent
                }}
              >
                {slideBadge}
              </span>
            )}
            <div style={{ fontWeight: 800, fontSize: 14.5, lineHeight: 1.2, fontFamily: headingFont }}>
              {slideTitle}
            </div>
            {slideSubtitle && (
              <div style={{ fontSize: 10.2, color: mutedText, lineHeight: 1.38 }}>{slideSubtitle}</div>
            )}
            <div
              style={{
                alignSelf: 'flex-start',
                marginTop: 4,
                fontSize: 10,
                fontWeight: 700,
                padding: '5px 10px',
                borderRadius: 999,
                background: blockAccentBg,
                color: blockAccentInk
              }}
            >
              {renderAccentLabel(`${slideCta} →`)}
            </div>
          </div>
          <div
            style={{
              borderRadius: Math.max(8, radiusPx - 2),
              overflow: 'hidden',
              aspectRatio: isWideViewport ? '1.25' : '0.92',
              maxHeight: isWideViewport ? 192 : undefined,
              background: subtleBg,
              position: 'relative'
            }}
          >
            <img
              src={heroPhoto}
              alt={slideTitle}
              loading="lazy"
              decoding="async"
              style={{ width: '100%', height: '100%', objectFit: imageFit, objectPosition: imageFocal, display: 'block' }}
            />
            {phoneDark && (
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  background: 'radial-gradient(circle at center, rgba(15,23,42,0.04) 42%, rgba(9,12,20,0.42) 100%)',
                  pointerEvents: 'none'
                }}
              />
            )}
          </div>
        </div>
        {renderDots(true)}
      </div>
    );
  }

  const isFullBleedHero = heroStyle === 'full_bleed';
  const hasSpacingFullBleed = Boolean((props.spacing as { full_bleed?: boolean } | undefined)?.full_bleed);
  const horizPad = isWideViewport ? 22 : isCompact360 ? 11 : 14;
  return (
    <div
      onClick={handleSlideTap}
      style={{
        borderRadius: isFullBleedHero ? 0 : radiusPx,
        margin: isFullBleedHero && !hasSpacingFullBleed ? `0 -${horizPad}px` : undefined,
        padding: isFullBleedHero ? 16 : heroPad,
        minHeight: isFullBleedHero ? 204 : 142,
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
        alt={slideTitle}
        loading="lazy"
        decoding="async"
        style={{
          position: 'absolute',
          inset: 0,
          width: '100%',
          height: '100%',
          objectFit: imageFit,
          objectPosition: imageFocal,
          display: 'block'
        }}
      />
      <div
        style={{
          position: 'absolute',
          inset: 0,
          background: phoneDark
            ? 'radial-gradient(circle at 65% 32%, rgba(8,11,18,0.16) 0%, rgba(8,11,18,0.52) 55%, rgba(8,11,18,0.9) 100%)'
            : isFullBleedHero
              ? 'linear-gradient(180deg, rgba(8,11,18,0.12) 0%, rgba(8,11,18,0.45) 50%, rgba(8,11,18,0.88) 100%)'
              : 'linear-gradient(180deg, rgba(8,11,18,0.22) 0%, rgba(8,11,18,0.82) 100%)',
          pointerEvents: 'none'
        }}
      />
      {slides.length > 1 && (
        <div
          style={{
            position: 'absolute',
            top: 8,
            right: 8,
            zIndex: 2,
            display: 'flex',
            alignItems: 'center',
            gap: 4
          }}
        >
          <button
            type="button"
            aria-label="Previous slide"
            onClick={(e) => {
              e.stopPropagation();
              setSlideIdx((i) => (i - 1 + slides.length) % slides.length);
            }}
            style={{
              width: 22,
              height: 22,
              borderRadius: 999,
              border: 'none',
              background: 'rgba(15,23,42,0.58)',
              color: '#ffffff',
              display: 'grid',
              placeItems: 'center',
              cursor: 'pointer'
            }}
          >
            <ChevronLeft size={12} />
          </button>
          <button
            type="button"
            aria-label="Next slide"
            onClick={(e) => {
              e.stopPropagation();
              setSlideIdx((i) => (i + 1) % slides.length);
            }}
            style={{
              width: 22,
              height: 22,
              borderRadius: 999,
              border: 'none',
              background: 'rgba(15,23,42,0.58)',
              color: '#ffffff',
              display: 'grid',
              placeItems: 'center',
              cursor: 'pointer'
            }}
          >
            <ChevronRight size={12} />
          </button>
        </div>
      )}
      <div style={{ position: 'relative', zIndex: 1 }}>
        {slideBadge !== '' && (
          <span
            style={{
              display: 'inline-block',
              fontSize: 8.5,
              fontWeight: 700,
              textTransform: 'uppercase',
              letterSpacing: '0.07em',
              padding: '2px 7px',
              borderRadius: 999,
              background: blockAccentBg,
              color: blockAccentInk,
              marginBottom: 6
            }}
          >
            {renderAccentLabel(slideBadge)}
          </span>
        )}
        <div style={{ fontWeight: 800, fontSize: isFullBleedHero ? 18.5 : 15.5, lineHeight: 1.18, fontFamily: headingFont }}>
          {slideTitle}
        </div>
        {slideSubtitle && (
          <div style={{ fontSize: 11, opacity: 0.9, marginTop: 4, lineHeight: 1.38 }}>{slideSubtitle}</div>
        )}
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 9, gap: 8 }}>
          <div
            style={{
              display: 'inline-block',
              fontSize: 10.5,
              fontWeight: 600,
              padding: '5px 11px',
              borderRadius: 999,
              background: '#ffffff',
              color: '#111318'
            }}
          >
            {slideCta} →
          </div>
          {renderDots(false)}
        </div>
      </div>
    </div>
  );
};

const StudioAnnouncementBarCard: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  blockAccentBg: string;
  blockAccentInk: string;
  renderAccentLabel: (label: React.ReactNode) => React.ReactNode;
}> = ({ block, ctx, blockAccentBg, blockAccentInk, renderAccentLabel }) => {
  const { playMode, radiusPx, borderCol, mutedText, notify } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const msg = (props.message as string) || block.title || 'Free shipping over $75 · SAVE10';
  const code = (props.code as string) || '';
  const dismissible = props.dismissible !== false;
  const [dismissed, setDismissed] = useState(false);
  const [copied, setCopied] = useState(false);
  const copyTimerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (copyTimerRef.current !== null) window.clearTimeout(copyTimerRef.current);
    };
  }, []);

  useEffect(() => {
    if (!playMode && dismissed) setDismissed(false);
  }, [playMode, dismissed]);

  if (playMode && dismissed) {
    return (
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          border: `1px dashed ${borderCol}`,
          borderRadius: Math.min(radiusPx, 10),
          padding: '5px 10px',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          fontSize: 9.8,
          color: mutedText
        }}
      >
        <span>Announcement dismissed</span>
        <button
          type="button"
          onClick={() => setDismissed(false)}
          style={{ border: 'none', background: 'transparent', color: 'inherit', fontWeight: 700, textDecoration: 'underline', cursor: 'pointer', fontSize: 9.8 }}
        >
          Restore
        </button>
      </div>
    );
  }

  return (
    <div
      onClick={(e) => {
        if (playMode && code) {
          e.stopPropagation();
          void navigator.clipboard?.writeText(code).catch(() => {});
          setCopied(true);
          notify(`Copied promo code ${code}`);
          if (copyTimerRef.current !== null) window.clearTimeout(copyTimerRef.current);
          copyTimerRef.current = window.setTimeout(() => {
            copyTimerRef.current = null;
            setCopied(false);
          }, 1600);
        }
      }}
      style={{
        background: blockAccentBg,
        color: blockAccentInk,
        borderRadius: Math.min(radiusPx, 10),
        padding: '7px 10px',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        gap: 6,
        fontSize: 10.5,
        fontWeight: 600
      }}
    >
      <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', flex: 1 }}>
        {renderAccentLabel(msg)}
      </span>
      {code && (
        <span
          className="mono"
          style={{
            background: copied
              ? '#059669'
              : blockAccentInk === '#FFFFFF'
                ? 'rgba(255,255,255,0.22)'
                : 'rgba(15,23,42,0.14)',
            color: copied ? '#ffffff' : blockAccentInk,
            padding: '2px 7px',
            borderRadius: 999,
            fontSize: 9.5,
            fontWeight: 700,
            flexShrink: 0,
            display: 'inline-flex',
            alignItems: 'center',
            gap: 3
          }}
        >
          {copied && <Check size={9.5} strokeWidth={3} />}
          <span>{copied ? 'Copied' : code}</span>
        </span>
      )}
      {dismissible && (
        <button
          type="button"
          aria-label="Dismiss announcement"
          onClick={(e) => {
            if (!playMode) return;
            e.stopPropagation();
            setDismissed(true);
          }}
          style={{
            border: 'none',
            background: 'transparent',
            color: blockAccentInk,
            opacity: 0.82,
            width: 18,
            height: 18,
            padding: 0,
            display: 'grid',
            placeItems: 'center',
            cursor: playMode ? 'pointer' : 'default',
            flexShrink: 0
          }}
        >
          <X size={12} />
        </button>
      )}
    </div>
  );
};

function renderLightweightMarkdown(text: string, accent: string, mutedText: string): React.ReactNode {
  const renderInline = (line: string, keyPrefix: string) => {
    const tokens = line.split(/(\*\*[^*]+\*\*|\*[^*]+\*|\[[^\]]+\]\(https?:\/\/[^)]+\))/g);
    return tokens.map((tok, i) => {
      if (tok.startsWith('**') && tok.endsWith('**') && tok.length > 4) {
        return <strong key={`${keyPrefix}-${i}`} style={{ fontWeight: 700, color: 'inherit' }}>{tok.slice(2, -2)}</strong>;
      }
      if (tok.startsWith('*') && tok.endsWith('*') && tok.length > 2) {
        return <em key={`${keyPrefix}-${i}`}>{tok.slice(1, -1)}</em>;
      }
      const linkMatch = tok.match(/^\[([^\]]+)\]\((https?:\/\/[^)]+)\)$/);
      if (linkMatch) {
        return (
          <span key={`${keyPrefix}-${i}`} style={{ color: accent, fontWeight: 600, textDecoration: 'underline' }}>
            {linkMatch[1]}
          </span>
        );
      }
      return <React.Fragment key={`${keyPrefix}-${i}`}>{tok}</React.Fragment>;
    });
  };

  const lines = text.split(/\r?\n/);
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 5, marginTop: 4 }}>
      {lines.map((rawLine, idx) => {
        const line = rawLine.trim();
        if (!line) return <div key={idx} style={{ height: 3 }} />;
        if (line.startsWith('## ')) {
          return (
            <div key={idx} style={{ fontWeight: 700, fontSize: 12.2, marginTop: 3 }}>
              {renderInline(line.slice(3), `h2-${idx}`)}
            </div>
          );
        }
        if (line.startsWith('- ') || line.startsWith('• ')) {
          return (
            <div key={idx} style={{ display: 'flex', gap: 6, fontSize: 11, color: mutedText, lineHeight: 1.45 }}>
              <span style={{ color: accent, fontWeight: 800 }}>•</span>
              <span style={{ flex: 1 }}>{renderInline(line.slice(2), `li-${idx}`)}</span>
            </div>
          );
        }
        return (
          <p key={idx} style={{ margin: 0, fontSize: 11, color: mutedText, lineHeight: 1.48 }}>
            {renderInline(line, `p-${idx}`)}
          </p>
        );
      })}
    </div>
  );
}

const StudioPostsFeedBlock: React.FC<{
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
    isWideViewport,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    headingFont,
    setActivePostId,
    onSelectScreen
  } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const baseLimit = Math.max(1, Number(props.limit) || 4);
  const paginationStyle = props.pagination_style === 'load_more' || props.pagination_style === 'numbered' ? props.pagination_style : 'infinite';

  const [extraCount, setExtraCount] = useState(0);
  const [pageIdx, setPageIdx] = useState(1);

  useEffect(() => {
    setExtraCount(0);
    setPageIdx(1);
  }, [block.id, paginationStyle]);

  const editorialFallback = resolveEditorialPhoto(project.starter_kit);
  const secondaryFallbacks: Record<string, string[]> = {
    'news-magazine': [STUDIO_PHOTOS.editorial, STUDIO_PHOTOS.heroDesk],
    'directory-listings': [STUDIO_PHOTOS.travel, STUDIO_PHOTOS.editorial],
    'business-services': [STUDIO_PHOTOS.editorial, STUDIO_PHOTOS.heroDesk],
    'courses-lms': [STUDIO_PHOTOS.heroDesk, STUDIO_PHOTOS.agency],
    'podcast-audio': [STUDIO_PHOTOS.heroDesk, STUDIO_PHOTOS.editorial],
    'salon-spa-booking': [STUDIO_PHOTOS.salon, STUDIO_PHOTOS.editorial],
    'fitness-gym-club': [STUDIO_PHOTOS.salon, STUDIO_PHOTOS.editorial],
    'events-tickets': [STUDIO_PHOTOS.events, STUDIO_PHOTOS.community],
    'travel-hotel-guide': [STUDIO_PHOTOS.travel, STUDIO_PHOTOS.restaurant],
    'community-club': [STUDIO_PHOTOS.community, STUDIO_PHOTOS.events],
    'nonprofit-charity': [STUDIO_PHOTOS.nonprofit, STUDIO_PHOTOS.groceryProduce],
    'auto-motors': [STUDIO_PHOTOS.autoSuv, STUDIO_PHOTOS.autoInterior],
    'agency-portfolio': [STUDIO_PHOTOS.agency, STUDIO_PHOTOS.heroDesk],
    'electronics-megastore': [STUDIO_PHOTOS.keyboard, STUDIO_PHOTOS.heroDesk],
    'local-services-marketplace': [STUDIO_PHOTOS.serviceTechnician, STUDIO_PHOTOS.serviceCleaning]
  };
  const kitPool = secondaryFallbacks[project.starter_kit] || [STUDIO_PHOTOS.editorial, STUDIO_PHOTOS.heroDesk];

  const fullPool: Array<PostItem & { _key: string }> = (() => {
    const base = previewData.posts.map((p) => ({ ...p, _key: p.id }));
    if (base.length === 0 || paginationStyle === 'infinite' || base.length >= baseLimit * 3) return base;
    const expanded: Array<PostItem & { _key: string }> = [...base];
    const targetLen = Math.min(12, baseLimit * 3);
    const suffixes = ['Part 2', 'Deep Dive', 'Field Notes'];
    let i = 0;
    while (expanded.length < targetLen) {
      const src = base[i % base.length];
      const tag = suffixes[Math.floor(i / base.length) % suffixes.length];
      expanded.push({ ...src, title: `${src.title} — ${tag}`, _key: `${src.id}-pg-${expanded.length}` });
      i += 1;
    }
    return expanded;
  })();

  const totalPages = Math.max(1, Math.min(3, Math.ceil(fullPool.length / Math.max(1, baseLimit))));
  const safePage = Math.min(pageIdx, totalPages);
  const shownPosts =
    paginationStyle === 'numbered'
      ? fullPool.slice((safePage - 1) * baseLimit, safePage * baseLimit)
      : paginationStyle === 'load_more'
        ? fullPool.slice(0, Math.min(fullPool.length, baseLimit + extraCount))
        : previewData.posts.slice(0, baseLimit).map((p) => ({ ...p, _key: p.id }));

  const canLoadMore = paginationStyle === 'load_more' && shownPosts.length < fullPool.length;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
      <div style={{ display: 'grid', gridTemplateColumns: isWideViewport ? '1fr 1fr' : '1fr', gap: 8 }}>
        {shownPosts.map((post, idx) => {
          const secondaryThumb = post.image || kitPool[(idx - 1 + kitPool.length) % kitPool.length];
          return (
            <div
              key={post._key}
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
                overflow: 'hidden',
                cursor: playMode ? 'pointer' : 'default'
              }}
            >
              {idx === 0 ? (
                <div style={{ height: 112, overflow: 'hidden', background: subtleBg }}>
                  <img
                    src={post.image || editorialFallback}
                    alt={post.title}
                    loading="lazy"
                    decoding="async"
                    style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                  />
                </div>
              ) : null}
              <div style={{ padding: 10, display: 'flex', gap: 9, alignItems: 'flex-start' }}>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 9.5, color: accent, fontWeight: 600 }}>
                    <span>{post.category}</span>
                    <span style={{ color: mutedText, fontWeight: 500 }}>{post.read_time}</span>
                  </div>
                  <div style={{ fontWeight: 700, fontSize: 12.5, marginTop: 4, lineHeight: 1.3, fontFamily: headingFont }}>
                    {post.title}
                  </div>
                  {props.show_excerpt !== false && (
                    <div style={{ fontSize: 11, color: mutedText, marginTop: 4, lineHeight: 1.4 }}>{post.excerpt}</div>
                  )}
                </div>
                {idx > 0 && secondaryThumb ? (
                  <img
                    src={secondaryThumb}
                    alt={post.title}
                    loading="lazy"
                    decoding="async"
                    style={{ width: 68, height: 68, borderRadius: Math.max(6, radiusPx - 4), objectFit: 'cover', flexShrink: 0, display: 'block', background: subtleBg }}
                  />
                ) : null}
              </div>
            </div>
          );
        })}
      </div>
      {paginationStyle === 'load_more' && fullPool.length > 0 && (
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 3, paddingTop: 4 }}>
          <button
            type="button"
            disabled={!canLoadMore && playMode}
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              if (canLoadMore) setExtraCount((c) => c + baseLimit);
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
            {canLoadMore || !playMode ? 'Load More Articles' : 'All Articles Loaded'}
          </button>
          <span style={{ fontSize: 9, color: mutedText }}>
            Showing {shownPosts.length} of {fullPool.length}
          </span>
        </div>
      )}
      {paginationStyle === 'numbered' && fullPool.length > 0 && (
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4, paddingTop: 4 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
            <button
              type="button"
              aria-label="Previous articles page"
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
                  aria-label={`Articles page ${num}`}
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
              aria-label="Next articles page"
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

const StudioContactFormCard: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  blockAccentBg: string;
  blockAccentInk: string;
  renderAccentLabel: (label: React.ReactNode) => React.ReactNode;
}> = ({ block, ctx, blockAccentBg, blockAccentInk, renderAccentLabel }) => {
  const { playMode, radiusPx, cardBg, subtleBg, borderCol, mutedText, notify } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const fields =
    Array.isArray(props.fields) && (props.fields as unknown[]).length > 0
      ? (props.fields as unknown[]).map((f) => String(f))
      : ['Name', 'Email', 'Message'];

  const [values, setValues] = useState<Record<number, string>>({});
  const [formError, setFormError] = useState('');
  const [sent, setSent] = useState(false);

  useEffect(() => {
    if (!sent) return;
    const id = window.setTimeout(() => setSent(false), 2000);
    return () => window.clearTimeout(id);
  }, [sent]);

  const handleSubmit = (e: React.MouseEvent | React.FormEvent) => {
    if (!playMode) return;
    e.preventDefault();
    e.stopPropagation();
    const missing: string[] = [];
    for (let i = 0; i < fields.length; i++) {
      const label = fields[i];
      const val = (values[i] || '').trim();
      const lower = label.toLowerCase();
      if (!val && (lower.includes('name') || lower.includes('email') || lower.includes('message') || lower.includes('inquir') || i < 3)) {
        missing.push(label);
      } else if (val && lower.includes('email') && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(val)) {
        setFormError('Please enter a valid email address.');
        return;
      }
    }
    if (missing.length > 0) {
      setFormError(`Please fill in: ${missing.join(', ')}.`);
      return;
    }
    setFormError('');
    setSent(true);
    setValues({});
    notify('Message sent in interactive preview.');
  };

  return (
    <div
      onClick={(e) => {
        if (playMode) e.stopPropagation();
      }}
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
      {typeof props.subtitle === 'string' && props.subtitle.trim() !== '' && (
        <div style={{ fontSize: 10.5, color: mutedText, marginTop: -3 }}>{props.subtitle}</div>
      )}
      {fields.map((f, idx) => {
        const lower = f.toLowerCase();
        const isTextarea = lower.includes('message') || lower.includes('note') || lower.includes('detail') || lower.includes('inquir') || lower.includes('comment');
        const val = values[idx] || '';
        const fieldStyle: React.CSSProperties = {
          width: '100%',
          boxSizing: 'border-box',
          padding: '7px 9px',
          borderRadius: 7,
          background: subtleBg,
          border: `1px solid ${formError && !val.trim() ? '#ef4444' : borderCol}`,
          fontSize: 11,
          color: 'inherit',
          outline: 'none',
          fontFamily: 'inherit'
        };
        if (!playMode) {
          return (
            <div
              key={`${f}-${idx}`}
              style={{
                padding: '7px 9px',
                borderRadius: 7,
                background: subtleBg,
                fontSize: 11,
                color: mutedText,
                minHeight: isTextarea ? 48 : undefined
              }}
            >
              {f}
            </div>
          );
        }
        return isTextarea ? (
          <textarea
            key={`${f}-${idx}`}
            aria-label={f}
            placeholder={f}
            rows={3}
            value={val}
            onChange={(e) => {
              setValues((prev) => ({ ...prev, [idx]: e.target.value }));
              if (formError) setFormError('');
            }}
            style={{ ...fieldStyle, resize: 'none' }}
          />
        ) : (
          <input
            key={`${f}-${idx}`}
            type={lower.includes('email') ? 'email' : lower.includes('phone') ? 'tel' : 'text'}
            aria-label={f}
            placeholder={f}
            value={val}
            onChange={(e) => {
              setValues((prev) => ({ ...prev, [idx]: e.target.value }));
              if (formError) setFormError('');
            }}
            style={fieldStyle}
          />
        );
      })}
      {playMode && formError && (
        <div style={{ fontSize: 9.8, color: '#ef4444', fontWeight: 600 }}>{formError}</div>
      )}
      <button
        type="button"
        onClick={handleSubmit}
        style={{
          border: 'none',
          background: sent ? '#059669' : blockAccentBg,
          color: sent ? '#ffffff' : blockAccentInk,
          textAlign: 'center',
          padding: '8px 10px',
          borderRadius: 8,
          fontWeight: 700,
          fontSize: 11.5,
          display: 'inline-flex',
          alignItems: 'center',
          justifyContent: 'center',
          gap: 5,
          cursor: playMode ? 'pointer' : 'default',
          transition: 'background-color 0.18s ease'
        }}
      >
        {sent ? (
          <>
            <Check size={13} strokeWidth={3} />
            <span>Message Sent</span>
          </>
        ) : (
          renderAccentLabel((props.button_label as string) || 'Send Inquiry')
        )}
      </button>
    </div>
  );
};

const StudioVideoSpotlightCard: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
}> = ({ block, ctx, accent, blockAccentBg, blockAccentInk }) => {
  const { project, playMode, phoneDark, device, radiusPx, borderCol, mutedText, headingFont, headingTracking, notify } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const [modalOpen, setModalOpen] = useState(false);
  const [playing, setPlaying] = useState(true);
  const [progress, setProgress] = useState(28);

  useEffect(() => {
    if (!playMode && modalOpen) setModalOpen(false);
  }, [playMode, modalOpen]);

  useEffect(() => {
    if (!modalOpen || !playing) return;
    const id = window.setInterval(() => {
      setProgress((p) => (p >= 100 ? 0 : p + 4));
    }, 600);
    return () => window.clearInterval(id);
  }, [modalOpen, playing]);

  const rawPoster = typeof props.image_url === 'string' ? props.image_url.trim() : '';
  const poster = resolveCanvasImageUrl(
    rawPoster,
    typeof props.photo === 'string' ? props.photo : '',
    ctx.projectMediaMap,
    resolveHeroPhoto(project.starter_kit)
  );
  const posterFit: React.CSSProperties['objectFit'] = props.image_fit === 'contain' ? 'contain' : 'cover';
  const posterFocal: React.CSSProperties['objectPosition'] =
    props.image_focal === 'top' ? 'center top' : props.image_focal === 'bottom' ? 'center bottom' : 'center center';
  const videoUrl = typeof props.video_url === 'string' ? props.video_url.trim() : '';
  const duration = (props.duration as string) || '1:45';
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
        <img src={poster} alt={block.title} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: posterFit, objectPosition: posterFocal, display: 'block', borderRadius: Math.max(0, radiusPx - 1) }} />
        {typeof props.badge === 'string' && props.badge.trim() !== '' && (
          <span
            style={{
              position: 'absolute',
              top: 8,
              left: 8,
              zIndex: 2,
              fontSize: 8.5,
              fontWeight: 800,
              letterSpacing: '0.06em',
              padding: '2px 7px',
              borderRadius: 999,
              background: 'rgba(9, 14, 23, 0.72)',
              color: '#38bdf8'
            }}
          >
            {props.badge}
          </span>
        )}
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
          <button
            type="button"
            aria-label={`Play ${block.title}`}
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              setPlaying(true);
              setProgress(24);
              setModalOpen(true);
            }}
            style={{
              width: 38,
              height: 38,
              borderRadius: 999,
              border: 'none',
              background: videoUrl ? blockAccentBg : 'rgba(15,23,42,0.78)',
              display: 'grid',
              placeItems: 'center',
              boxShadow: '0 6px 18px rgba(0,0,0,0.4)',
              cursor: playMode ? 'pointer' : 'default'
            }}
          >
            <Play size={16} fill={videoUrl ? blockAccentInk : '#fff'} color={videoUrl ? blockAccentInk : '#fff'} />
          </button>
          <span style={{ fontSize: 10.5, fontWeight: 600 }}>
            {displaySubtitle} · {duration}
          </span>
        </div>
      </div>

      {playMode && modalOpen && (
        <div
          onClick={(e) => {
            e.stopPropagation();
            setModalOpen(false);
          }}
          style={{
            position: 'fixed',
            inset: 8,
            borderRadius: device.cornerRadius,
            overflow: 'hidden',
            zIndex: 85,
            background: 'rgba(2, 6, 23, 0.88)',
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'center',
            padding: 14,
            gap: 10
          }}
        >
          <div
            onClick={(e) => e.stopPropagation()}
            style={{
              background: phoneDark ? '#111622' : '#0f172a',
              color: '#f8fafc',
              borderRadius: 14,
              overflow: 'hidden',
              border: '1px solid rgba(255,255,255,0.12)',
              display: 'flex',
              flexDirection: 'column'
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', padding: '9px 11px', borderBottom: '1px solid rgba(255,255,255,0.1)' }}>
              <span style={{ fontSize: 11.5, fontWeight: 700, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                {block.title}
              </span>
              <button
                type="button"
                aria-label="Close video preview"
                onClick={() => setModalOpen(false)}
                style={{ border: 'none', background: 'rgba(255,255,255,0.14)', color: '#ffffff', width: 24, height: 24, borderRadius: 999, display: 'grid', placeItems: 'center', cursor: 'pointer', flexShrink: 0 }}
              >
                <X size={13} />
              </button>
            </div>
            <div style={{ position: 'relative', height: 178, background: '#020617' }}>
              <img src={poster} alt={block.title} style={{ width: '100%', height: '100%', objectFit: 'cover', opacity: 0.72 }} />
              <div style={{ position: 'absolute', inset: 0, display: 'grid', placeItems: 'center' }}>
                <button
                  type="button"
                  aria-label={playing ? 'Pause preview' : 'Play preview'}
                  onClick={() => setPlaying((p) => !p)}
                  style={{
                    width: 44,
                    height: 44,
                    borderRadius: 999,
                    border: 'none',
                    background: blockAccentBg,
                    color: blockAccentInk,
                    display: 'grid',
                    placeItems: 'center',
                    cursor: 'pointer'
                  }}
                >
                  {playing ? <Pause size={18} /> : <Play size={18} fill={blockAccentInk} />}
                </button>
              </div>
              <div style={{ position: 'absolute', left: 10, right: 10, bottom: 10, display: 'flex', flexDirection: 'column', gap: 4 }}>
                <div style={{ height: 4, borderRadius: 999, background: 'rgba(255,255,255,0.25)', overflow: 'hidden' }}>
                  <div style={{ width: `${progress}%`, height: '100%', background: accent, transition: 'width 0.3s linear' }} />
                </div>
                <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 9.5, color: 'rgba(255,255,255,0.85)', fontVariantNumeric: 'tabular-nums' }}>
                  <span>{playing ? 'Playing preview' : 'Paused'}</span>
                  <span>{duration}</span>
                </div>
              </div>
            </div>
            <div style={{ padding: '9px 11px', display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
              <span style={{ fontSize: 10, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                {videoUrl || 'In-app video player preview'}
              </span>
              <button
                type="button"
                onClick={() => {
                  notify(videoUrl ? `Opens ${videoUrl} in native browser.` : 'Add a YouTube or Vimeo link in the inspector.');
                }}
                style={{
                  border: 'none',
                  background: 'rgba(255,255,255,0.14)',
                  color: '#ffffff',
                  borderRadius: 7,
                  padding: '5px 8px',
                  fontSize: 10,
                  fontWeight: 700,
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: 4,
                  cursor: 'pointer',
                  flexShrink: 0
                }}
              >
                <ExternalLink size={11} />
                <span>Open Full Video</span>
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};

export function renderContentBlock(block: Block, ctx: PhoneBlockRenderContext): React.ReactNode {
  const {
    project,
    previewData,
    playMode,
    phoneDark,
    device,
    isWideViewport,
    isCompact360,
    primary,
    accentBg,
    accentInk,
    accentNeedsScrim,
    accentScrimBg,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    cardPad,
    heroPad,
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
  const blockNeedsScrim = fill.needsScrim;
  const blockScrimBg = fill.scrimBg;
  const props = (block.props || {}) as Record<string, unknown>;
  const renderAccentLabel = (label: React.ReactNode) =>
    blockNeedsScrim ? (
      <span style={{ background: blockScrimBg, padding: '1px 6px', borderRadius: 999 }}>{label}</span>
    ) : (
      label
    );
  switch (block.type) {
      case 'header': {
        const hasDrawer =
          Boolean(project.theme.drawer_enabled) ||
          project.theme.navigation_mode === 'tabs_drawer' ||
          project.theme.navigation_mode === 'drawer_only';
        const drawerOnRight = project.theme.drawer_side === 'right';
        const headerStyle =
          props.header_style === 'search' || props.header_style === 'editorial' ? props.header_style : 'standard';
        const logoDisplay =
          props.logo_display === 'logo_text' || props.logo_display === 'logo_only' ? props.logo_display : 'text';
        const rawLogoUrl = typeof props.logo_url === 'string' ? props.logo_url.trim() : '';
        const headerLogoSrc =
          logoDisplay !== 'text'
            ? resolveLogoImageUrl(rawLogoUrl, ctx.projectMediaMap) || ctx.customIconDataUrl || ''
            : '';
        const rawInit = (project.publish.icon_initials || '').trim();
        const headerMonogram = rawInit && !/^\d+$/.test(rawInit) ? rawInit.toUpperCase() : computeMonogram(project.name);
        const renderHeaderLogo = (mode: 'logo_text' | 'logo_only', centered = false) => {
          const isOnly = mode === 'logo_only';
          if (headerLogoSrc) {
            return (
              <img
                src={headerLogoSrc}
                alt={block.title}
                aria-label={isOnly ? block.title : undefined}
                referrerPolicy="no-referrer"
                style={{
                  height: isOnly ? 30 : 26,
                  maxWidth: isOnly ? 150 : 88,
                  width: 'auto',
                  borderRadius: 6,
                  objectFit: 'contain',
                  display: 'block',
                  flexShrink: 0,
                  margin: centered ? '0 auto' : undefined
                }}
              />
            );
          }
          const size = isOnly ? 30 : 26;
          return (
            <div
              aria-label={isOnly ? block.title : undefined}
              style={{
                width: size,
                height: size,
                borderRadius: 6,
                background: blockAccentBg,
                color: blockAccentInk,
                display: 'grid',
                placeItems: 'center',
                fontWeight: 800,
                fontSize: isOnly ? 11.5 : 10,
                flexShrink: 0,
                margin: centered ? '0 auto' : undefined
              }}
            >
              {headerMonogram}
            </div>
          );
        };
        const searchPlaceholder =
          typeof props.search_placeholder === 'string' && props.search_placeholder.trim()
            ? props.search_placeholder.trim()
            : 'Search products, brands, or topics...';
        const menuBtn = hasDrawer ? (
          <button
            type="button"
            aria-label="Open navigation menu"
            title={playMode ? 'Open navigation drawer' : 'Preview navigation drawer'}
            onClick={(e) => {
              e.stopPropagation();
              ctx.onOpenDrawer?.();
            }}
            style={{
              width: 30,
              height: 30,
              borderRadius: 9,
              border: `1px solid ${borderCol}`,
              background: cardBg,
              color: phoneDark ? '#f1f2f6' : '#111318',
              display: 'grid',
              placeItems: 'center',
              cursor: 'pointer',
              flexShrink: 0
            }}
          >
            <Menu size={15} />
          </button>
        ) : null;
        const rawRightBadge = typeof props.right_badge === 'string' ? props.right_badge.trim() : '';
        const isCartBadge =
          block.action?.target === 'cart' ||
          /\b(cart|bag|order)\b/i.test(rawRightBadge);
        const badgeEl = rawRightBadge ? (
          <button
            type="button"
            onClick={(e) => {
              if (!playMode) return;
              e.stopPropagation();
              if (block.action?.type === 'open_screen' && block.action.target) {
                onSelectScreen(block.action.target);
              } else if (isCartBadge && project.screens.some((s) => s.id === 'cart')) {
                onSelectScreen('cart');
              } else {
                triggerAction(block);
              }
            }}
            style={{
              border: 'none',
              fontSize: 10.5,
              fontWeight: 600,
              padding: '4px 10px',
              borderRadius: 999,
              background: `${accent}18`,
              color: accent,
              flexShrink: 0,
              cursor: playMode ? 'pointer' : 'default'
            }}
          >
            {rawRightBadge}
            {isCartBadge && cartCount > 0 ? ` (${cartCount})` : ''}
          </button>
        ) : null;

        if (headerStyle === 'editorial') {
          return (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 4, padding: '4px 2px 8px', borderBottom: `1px solid ${borderCol}` }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                <div style={{ width: 32, display: 'flex', justifyContent: 'flex-start' }}>{!drawerOnRight && menuBtn}</div>
                <div style={{ flex: 1, minWidth: 0, textAlign: 'center', display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 2 }}>
                  {typeof props.subtitle === 'string' && props.subtitle.trim() && (
                    <div
                      style={{
                        fontSize: 8.5,
                        fontWeight: 700,
                        letterSpacing: '0.1em',
                        textTransform: 'uppercase',
                        color: accent,
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap',
                        maxWidth: '100%'
                      }}
                    >
                      {props.subtitle}
                    </div>
                  )}
                  {logoDisplay === 'logo_only' ? (
                    renderHeaderLogo('logo_only', true)
                  ) : (
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'center', gap: 6, maxWidth: '100%' }}>
                      {logoDisplay === 'logo_text' && renderHeaderLogo('logo_text')}
                      <div
                        style={{
                          fontWeight: 800,
                          fontSize: 17,
                          letterSpacing: '-0.02em',
                          fontFamily: headingFont,
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap'
                        }}
                      >
                        {block.title}
                      </div>
                    </div>
                  )}
                </div>
                <div style={{ minWidth: 32, display: 'flex', alignItems: 'center', justifyContent: 'flex-end', gap: 4 }}>
                  {badgeEl}
                  {drawerOnRight && menuBtn}
                </div>
              </div>
            </div>
          );
        }

        if (headerStyle === 'search') {
          const searchTarget = project.screens.some((s) => s.id === 'search')
            ? 'search'
            : project.screens.find((s) => s.id === 'shop' || s.blocks.some((b) => b.type === 'product_grid' || b.type === 'posts_feed'))?.id ||
              project.screens[0]?.id ||
              'home';
          return (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8, padding: '4px 2px' }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0, flex: 1 }}>
                  {!drawerOnRight && menuBtn}
                  {logoDisplay === 'logo_only' ? (
                    renderHeaderLogo('logo_only')
                  ) : (
                    <>
                      {logoDisplay === 'logo_text' && renderHeaderLogo('logo_text')}
                      <div style={{ minWidth: 0 }}>
                        <div style={{ fontWeight: 800, fontSize: 15.5, letterSpacing: '-0.02em', fontFamily: headingFont, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                          {block.title}
                        </div>
                        {typeof props.subtitle === 'string' && props.subtitle.trim() && (
                          <div style={{ fontSize: 10, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{props.subtitle}</div>
                        )}
                      </div>
                    </>
                  )}
                </div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexShrink: 0 }}>
                  {badgeEl}
                  {drawerOnRight && menuBtn}
                </div>
              </div>
              <button
                type="button"
                onClick={(e) => {
                  if (!playMode) return;
                  e.stopPropagation();
                  onSelectScreen(searchTarget);
                }}
                style={{
                  width: '100%',
                  display: 'flex',
                  alignItems: 'center',
                  gap: 7,
                  padding: '8px 11px',
                  borderRadius: 999,
                  border: `1px solid ${borderCol}`,
                  background: cardBg,
                  color: mutedText,
                  fontSize: 11,
                  textAlign: 'left',
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                <Search size={13} color={accent} style={{ flexShrink: 0 }} />
                <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{searchPlaceholder}</span>
              </button>
            </div>
          );
        }

        return (
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '4px 2px', gap: 8 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8, minWidth: 0, flex: 1 }}>
              {!drawerOnRight && menuBtn}
              {logoDisplay === 'logo_only' ? (
                renderHeaderLogo('logo_only')
              ) : (
                <>
                  {logoDisplay === 'logo_text' && renderHeaderLogo('logo_text')}
                  <div style={{ minWidth: 0 }}>
                    <div style={{ fontWeight: 700, fontSize: 16, letterSpacing: '-0.02em', fontFamily: headingFont, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {block.title}
                    </div>
                    {typeof props.subtitle === 'string' && (
                      <div style={{ fontSize: 10.5, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{props.subtitle}</div>
                    )}
                  </div>
                </>
              )}
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexShrink: 0 }}>
              {badgeEl}
              {drawerOnRight && menuBtn}
            </div>
          </div>
        );
      }

      case 'hero_slider':
        return (
          <StudioHeroSliderBlock
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
            renderAccentLabel={renderAccentLabel}
          />
        );

      case 'posts_feed':
        return (
          <StudioPostsFeedBlock
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
          />
        );

      case 'cta_banner': {
        const ctaPreset =
          props.cta_preset === 'gradient_card' || props.cta_preset === 'soft_split' || props.cta_preset === 'minimal_bar'
            ? props.cta_preset
            : 'soft_split';
        const ctaLabel = (props.cta_label as string) || 'Open';
        if (ctaPreset === 'gradient_card') {
          return (
            <div
              style={{
                background: blockAccentBg,
                color: blockAccentInk,
                borderRadius: radiusPx + 2,
                padding: cardPad + 3,
                display: 'flex',
                flexDirection: 'column',
                gap: 7
              }}
            >
              <div style={{ fontWeight: 800, fontSize: 13.5, fontFamily: headingFont }}>{renderAccentLabel(block.title)}</div>
              {typeof props.subtitle === 'string' && props.subtitle.trim() !== '' && (
                <div style={{ fontSize: 10.8, opacity: 0.9, lineHeight: 1.4 }}>{props.subtitle}</div>
              )}
              <span
                style={{
                  alignSelf: 'flex-start',
                  marginTop: 2,
                  fontSize: 10.5,
                  fontWeight: 700,
                  padding: '5px 12px',
                  borderRadius: 999,
                  background: blockAccentInk === '#FFFFFF' ? '#ffffff' : '#0f172a',
                  color: blockAccentInk === '#FFFFFF' ? '#0f172a' : '#ffffff'
                }}
              >
                {ctaLabel} →
              </span>
            </div>
          );
        }
        if (ctaPreset === 'minimal_bar') {
          return (
            <div
              style={{
                background: subtleBg,
                border: `1px solid ${borderCol}`,
                borderLeft: `3px solid ${accent}`,
                borderRadius: Math.max(8, radiusPx - 2),
                padding: '9px 11px',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 8
              }}
            >
              <div style={{ minWidth: 0 }}>
                <div style={{ fontWeight: 700, fontSize: 11.8 }}>{block.title}</div>
                {typeof props.subtitle === 'string' && props.subtitle.trim() !== '' && (
                  <div style={{ fontSize: 10, color: mutedText, marginTop: 1 }}>{props.subtitle}</div>
                )}
              </div>
              <span style={{ fontSize: 10.5, fontWeight: 700, color: accent, whiteSpace: 'nowrap', flexShrink: 0 }}>
                {ctaLabel} →
              </span>
            </div>
          );
        }
        return (
          <div
            style={{
              background: cardBg,
              border: `1px solid ${borderCol}`,
              borderRadius: radiusPx,
              padding: cardPad,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 10
            }}
          >
            <div style={{ minWidth: 0 }}>
              <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
              {typeof props.subtitle === 'string' && props.subtitle.trim() !== '' && (
                <div style={{ fontSize: 10.5, color: mutedText, marginTop: 2, lineHeight: 1.38 }}>{props.subtitle}</div>
              )}
            </div>
            <span
              style={{
                fontSize: 10.5,
                fontWeight: 700,
                padding: '6px 11px',
                borderRadius: 999,
                background: blockAccentBg,
                color: blockAccentInk,
                whiteSpace: 'nowrap',
                flexShrink: 0
              }}
            >
              {renderAccentLabel(ctaLabel)}
            </span>
          </div>
        );
      }

      case 'feature_cards': {
        type FeatureCardItem = {
          title: string;
          meta?: string;
          desc?: string;
          icon?: string;
          category?: string;
          photo?: string;
          image_url?: string;
          target?: string;
        };
        const allItems = (props.items as FeatureCardItem[]) || [];
        const hasCatStripOnPage = ctx.screen.blocks.some((b) => b.visible && (b.type === 'category_strip' || b.type === 'categories_bar'));
        const filteredItems =
          hasCatStripOnPage && activeCategory && activeCategory !== 'All'
            ? allItems.filter((it) => {
                const needle = activeCategory.toLowerCase();
                if (it.category && it.category.toLowerCase() === needle) return true;
                const hay = `${it.title || ''} ${it.desc || ''} ${it.meta || ''}`.toLowerCase();
                return hay.includes(needle) || hay.includes(needle.replace(/s$/, ''));
              })
            : allItems;
        const shownItems = filteredItems.length > 0 ? filteredItems : allItems;
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
              <div style={{ fontWeight: 700, fontSize: 12, fontFamily: headingFont }}>{block.title}</div>
              {hasCatStripOnPage && activeCategory !== 'All' && (
                <span style={{ fontSize: 9.5, fontWeight: 700, color: accent }}>{activeCategory}</span>
              )}
            </div>
            {shownItems.map((it, idx) => {
              const thumbSrc = it.image_url || it.photo ? resolveCanvasImageUrl(it.image_url, it.photo, ctx.projectMediaMap) : '';
              return (
                <div
                  key={idx}
                  onClick={(e) => {
                    if (!playMode) return;
                    if (it.target && project.screens.some((s) => s.id === it.target)) {
                      e.stopPropagation();
                      onSelectScreen(it.target);
                    }
                  }}
                  style={{
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: radiusPx,
                    padding: 10,
                    display: 'flex',
                    alignItems: 'center',
                    gap: 9,
                    cursor: playMode && it.target ? 'pointer' : 'default'
                  }}
                >
                  {thumbSrc ? (
                    <img
                      src={thumbSrc}
                      alt={it.title}
                      loading="lazy"
                      decoding="async"
                      style={{ width: 40, height: 40, borderRadius: 8, objectFit: 'cover', flexShrink: 0, background: subtleBg }}
                    />
                  ) : (
                    <span
                      style={{
                        width: 32,
                        height: 32,
                        borderRadius: 9,
                        background: `${accent}18`,
                        color: accent,
                        display: 'grid',
                        placeItems: 'center',
                        flexShrink: 0
                      }}
                    >
                      <NavGlyph name={it.icon || 'sparkles'} size={15} />
                    </span>
                  )}
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 8, fontWeight: 700, fontSize: 11.8 }}>
                      <span style={{ minWidth: 0 }}>{it.title}</span>
                      {it.meta && <span style={{ color: accent, flexShrink: 0, fontSize: 10.5, fontWeight: 700 }}>{it.meta}</span>}
                    </div>
                    {it.desc && <div style={{ fontSize: 10.2, color: mutedText, marginTop: 2.5, lineHeight: 1.38 }}>{it.desc}</div>}
                  </div>
                  {it.target && <ChevronRight size={13} color={mutedText} style={{ flexShrink: 0 }} />}
                </div>
              );
            })}
          </div>
        );
      }

      case 'contact_form':
        return (
          <StudioContactFormCard
            block={block}
            ctx={ctx}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
            renderAccentLabel={renderAccentLabel}
          />
        );

      case 'faq_accordion': {
        const items = (props.items as Array<{ q: string; a: string }>) || [];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
            {items.map((it, idx) => {
              const isOpen = openFaq === idx;
              return (
                <div
                  key={idx}
                  style={{
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: 9,
                    overflow: 'hidden'
                  }}
                >
                  <button
                    type="button"
                    aria-expanded={isOpen}
                    onClick={(e) => {
                      if (playMode) {
                        e.stopPropagation();
                        setOpenFaq(isOpen ? -1 : idx);
                      }
                    }}
                    style={{
                      width: '100%',
                      border: 'none',
                      background: 'transparent',
                      color: 'inherit',
                      padding: '9px 10px',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 8,
                      textAlign: 'left',
                      cursor: playMode ? 'pointer' : 'default'
                    }}
                  >
                    <span style={{ fontWeight: 600, fontSize: 11.5, lineHeight: 1.3 }}>{it.q}</span>
                    <ChevronDown
                      size={14}
                      color={mutedText}
                      style={{
                        flexShrink: 0,
                        transform: isOpen ? 'rotate(180deg)' : 'rotate(0deg)',
                        transition: 'transform 0.18s ease'
                      }}
                    />
                  </button>
                  {isOpen && (
                    <div
                      style={{
                        fontSize: 10.5,
                        color: mutedText,
                        lineHeight: 1.45,
                        padding: '0 10px 9px'
                      }}
                    >
                      {it.a}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        );
      }

      case 'announcement_bar':
        return (
          <StudioAnnouncementBarCard
            block={block}
            ctx={ctx}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
            renderAccentLabel={renderAccentLabel}
          />
        );

      case 'stories_bar': {
        const stories = Array.isArray(props.stories)
          ? (props.stories as Array<{ id?: string; label: string; badge?: string; headline?: string; subtitle?: string; cta_label?: string; photo?: string; image_url?: string; target?: string; color?: string }>)
: [
              { id: 's1', label: 'New Drops', badge: 'NEW', headline: 'Winter Studio Drop', subtitle: 'Fresh essentials.', cta_label: 'Explore', photo: 'commerceHero', target: project.screens[0]?.id || 'home', color: accent },
              { id: 's2', label: 'Flash Sale', badge: '20% OFF', headline: '48h Deals', subtitle: 'Save 20% today.', cta_label: 'Shop Sale', photo: 'sneakers', target: project.screens[1]?.id || 'home', color: '#E11D48' },
              { id: 's3', label: 'Lookbook', badge: 'GUIDE', headline: 'Calm Setup', subtitle: 'Workspace craft.', cta_label: 'Explore', photo: 'smartwatch', target: project.screens[0]?.id || 'home', color: '#0D9488' }
            ];
        const openStory = activeStoryIdx !== null ? stories[activeStoryIdx]: null;
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ display: 'flex', gap: 10, overflowX: 'auto', paddingBottom: 2 }}>
              {stories.map((st, idx) => {
                const thumbSrc =
                  st.image_url || st.photo
                    ? resolveCanvasImageUrl(st.image_url, st.photo, ctx.projectMediaMap)
                    : '';
                return (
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
                    {thumbSrc ? (
                      <img
                        src={thumbSrc}
                        alt={st.label}
                        loading="lazy"
                        decoding="async"
                        style={{ width: '100%', height: '100%', borderRadius: 999, objectFit: 'cover', display: 'block' }}
                      />
                    ) : (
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
                    )}
                  </div>
                  <span style={{ fontSize: 9.5, fontWeight: 600, maxWidth: 58, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {st.label}
                  </span>
                </button>
              );})}
            </div>
            {openStory && (() => {
              const storyBgSrc =
                openStory.image_url || openStory.photo
                  ? resolveCanvasImageUrl(openStory.image_url, openStory.photo, ctx.projectMediaMap)
                  : '';
              const targetScreenId =
                openStory.target && project.screens.some((s) => s.id === openStory.target)
                  ? openStory.target
                  : project.screens[0]?.id || 'home';
              return (
              <div
                onClick={(e) => { if (playMode) e.stopPropagation(); }}
                style={{
                  position: 'relative',
                  overflow: 'hidden',
                  borderRadius: radiusPx,
                  background: openStory.color || accent,
                  color: storyBgSrc ? '#FFFFFF' : pickContrastInk(openStory.color || accent),
                  padding: 12,
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 6
                }}
              >
                {storyBgSrc && (
                  <>
                    <img
                      src={storyBgSrc}
                      alt={openStory.headline || openStory.label}
                      loading="lazy"
                      decoding="async"
                      style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                    />
                    <div style={{ position: 'absolute', inset: 0, background: 'rgba(9,14,23,0.62)' }} />
                  </>
                )}
                <div style={{ position: 'relative', zIndex: 1, display: 'flex', flexDirection: 'column', gap: 6 }}>
                  <div style={{ display: 'flex', gap: 4 }}>
                    {stories.map((_, barIdx) => (
                      <div
                        key={barIdx}
                        style={{
                          flex: 1,
                          height: 2.5,
                          borderRadius: 999,
                          background: activeStoryIdx !== null && barIdx <= activeStoryIdx ? '#ffffff' : 'rgba(255,255,255,0.32)'
                        }}
                      />
                    ))}
                  </div>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <span style={{ fontSize: 9.5, fontWeight: 700, opacity: 0.9 }}>{openStory.badge || openStory.label}</span>
                    <button
                      type="button"
                      onClick={() => setActiveStoryIdx(null)}
                      aria-label="Close story preview"
                      style={{ border: 'none', background: 'rgba(255,255,255,0.22)', color: '#fff', borderRadius: 999, width: 20, height: 20, cursor: 'pointer', display: 'grid', placeItems: 'center' }}
                    >
                      <X size={11} />
                    </button>
                  </div>
                  <div style={{ fontWeight: 700, fontSize: 13 }}>{openStory.headline || openStory.label}</div>
                  {openStory.subtitle && <div style={{ fontSize: 11, opacity: 0.9 }}>{openStory.subtitle}</div>}
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, marginTop: 2 }}>
                    <button
                      type="button"
                      onClick={() => {
                        setActiveStoryIdx(null);
                        onSelectScreen(targetScreenId);
                      }}
                      style={{ border: 'none', background: '#fff', color: '#111318', borderRadius: 8, padding: '6px 10px', fontSize: 11, fontWeight: 700, cursor: 'pointer' }}
                    >
                      {openStory.cta_label || 'Explore'}
                    </button>
                    {stories.length > 1 && (
                      <div style={{ display: 'inline-flex', gap: 5 }}>
                        <button
                          type="button"
                          aria-label="Previous story"
                          onClick={() => setActiveStoryIdx((i) => (i !== null && i > 0 ? i - 1 : stories.length - 1))}
                          style={{ border: 'none', background: 'rgba(255,255,255,0.22)', color: '#fff', borderRadius: 7, padding: '4px 8px', fontSize: 10, fontWeight: 700, cursor: 'pointer' }}
                        >
                          ‹ Prev
                        </button>
                        <button
                          type="button"
                          aria-label="Next story"
                          onClick={() => setActiveStoryIdx((i) => (i !== null && i + 1 < stories.length ? i + 1 : null))}
                          style={{ border: 'none', background: 'rgba(255,255,255,0.28)', color: '#fff', borderRadius: 7, padding: '4px 8px', fontSize: 10, fontWeight: 700, cursor: 'pointer' }}
                        >
                          {activeStoryIdx !== null && activeStoryIdx + 1 < stories.length ? 'Next ›' : 'Done'}
                        </button>
                      </div>
                    )}
                  </div>
                </div>
              </div>
              );
            })()}
          </div>
);
      }

      case 'video_spotlight':
        return (
          <StudioVideoSpotlightCard
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
          />
        );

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
                ) : it.icon === 'clock' ? (
                  <Clock size={14} color={accent} />
                ) : it.icon === 'star' ? (
                  <Star size={14} color={accent} />
                ) : it.icon === 'lock' ? (
                  <Lock size={14} color={accent} />
                ) : (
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
        const pad = sz === 'sm' ? 6 : sz === 'lg' ? 18 : 12;
        const divStyle =
          props.divider_style === 'space' || props.divider_style === 'hairline' || props.divider_style === 'dashed'
            ? props.divider_style
            : props.show_divider === false
              ? 'space'
              : 'hairline';
        const label = typeof props.label === 'string' ? props.label.trim() : '';
        if (divStyle === 'space' && !label) {
          return <div style={{ padding: `${pad}px 2px` }} />;
        }
        const lineBorder = divStyle === 'dashed' ? `1px dashed ${borderCol}` : `1px solid ${borderCol}`;
        return (
          <div style={{ padding: `${pad}px 2px`, display: 'flex', alignItems: 'center', gap: 8 }}>
            {divStyle !== 'space' && <div style={{ flex: 1, borderTop: lineBorder }} />}
            {label && (
              <span style={{ fontSize: 9.5, fontWeight: 700, letterSpacing: '0.06em', textTransform: 'uppercase', color: mutedText, whiteSpace: 'nowrap' }}>
                {label}
              </span>
            )}
            {divStyle !== 'space' && <div style={{ flex: 1, borderTop: lineBorder }} />}
          </div>
        );
      }

      case 'web_embed': {
        const rawH = Number(props.height) || 380;
        const previewH = Math.max(112, Math.min(200, Math.round(rawH * 0.4)));
        const rawPath = (props.path as string) || (props.url as string) || '/about';
        const hideChrome = props.hide_chrome !== false;
        const hostLabel = project.source.wp_url
          ? project.source.wp_url.replace(/^https?:\/\//i, '').replace(/\/+$/, '')
          : 'your-wordpress-site.com';
        const displayUrl = /^https?:\/\//i.test(rawPath)
          ? rawPath.replace(/^https?:\/\//i, '')
          : `${hostLabel}${rawPath.startsWith('/') ? rawPath : `/${rawPath}`}`;
        return (
          <div
            style={{
              background: cardBg,
              border: `1px solid ${borderCol}`,
              borderRadius: radiusPx,
              overflow: 'hidden',
              display: 'flex',
              flexDirection: 'column'
            }}
          >
            {/* Browser Frame Top Chrome */}
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: 6,
                padding: '7px 9px',
                background: subtleBg,
                borderBottom: `1px solid ${borderCol}`
              }}
            >
              <div
                style={{
                  flex: 1,
                  minWidth: 0,
                  display: 'flex',
                  alignItems: 'center',
                  gap: 5,
                  padding: '3.5px 8px',
                  borderRadius: 999,
                  background: cardBg,
                  border: `1px solid ${borderCol}`
                }}
              >
                <Lock size={9.5} color="#059669" style={{ flexShrink: 0 }} />
                <span className="mono" style={{ fontSize: 9.2, color: mutedText, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {displayUrl}
                </span>
              </div>
              <span
                style={{
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: 3,
                  fontSize: 9,
                  fontWeight: 700,
                  color: accent,
                  background: `${accent}16`,
                  padding: '3px 7px',
                  borderRadius: 999,
                  flexShrink: 0
                }}
              >
                <ExternalLink size={9.5} />
                <span>Open</span>
              </span>
            </div>
            {/* Clean Embedded Page Skeleton Preview */}
            <div
              style={{
                padding: 11,
                minHeight: previewH,
                display: 'flex',
                flexDirection: 'column',
                justifyContent: 'space-between',
                gap: 8
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
                <span
                  style={{
                    fontSize: 8.5,
                    fontWeight: 700,
                    padding: '2px 6px',
                    borderRadius: 999,
                    background: hideChrome ? 'rgba(5,150,105,0.14)' : subtleBg,
                    color: hideChrome ? '#059669' : mutedText,
                    whiteSpace: 'nowrap'
                  }}
                >
                  {hideChrome ? 'Header/Footer Hidden' : 'Full Web Page'}
                </span>
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                <div style={{ height: 34, borderRadius: 7, background: subtleBg, border: `1px solid ${borderCol}`, display: 'flex', alignItems: 'center', padding: '0 9px', gap: 7 }}>
                  <Globe size={13} color={accent} />
                  <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 4 }}>
                    <div style={{ height: 5, width: '62%', borderRadius: 999, background: borderCol }} />
                    <div style={{ height: 4, width: '40%', borderRadius: 999, background: borderCol, opacity: 0.65 }} />
                  </div>
                </div>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <div style={{ height: 5, width: '92%', borderRadius: 999, background: subtleBg }} />
                  <div style={{ height: 5, width: '78%', borderRadius: 999, background: subtleBg }} />
                  <div style={{ height: 5, width: '56%', borderRadius: 999, background: subtleBg }} />
                </div>
              </div>
              <div style={{ fontSize: 9.5, color: mutedText }}>
                Renders live web page inside app ({rawH}px height)
              </div>
            </div>
          </div>
        );
      }

      case 'rich_text': {
        const body = typeof props.body === 'string' ? props.body : '';
        const wpPageSlug = typeof props.wp_page_slug === 'string' ? props.wp_page_slug.trim() : '';
        return (
          <div style={{ background: cardBg, border: `1px solid ${borderCol}`, borderRadius: radiusPx, padding: 12 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
              {typeof props.subtitle === 'string' && props.subtitle.trim() !== '' ? (
                <div style={{ fontSize: 9.5, fontWeight: 700, color: accent, letterSpacing: '0.04em', marginBottom: 2 }}>
                  {props.subtitle}
                </div>
              ) : <span />}
              {wpPageSlug && (
                <span
                  style={{
                    fontSize: 8.5,
                    fontWeight: 700,
                    padding: '1.5px 6px',
                    borderRadius: 999,
                    background: `${accent}16`,
                    color: accent
                  }}
                >
                  WP Page: /{wpPageSlug}
                </span>
              )}
            </div>
            <div style={{ fontWeight: 700, fontSize: 13, fontFamily: headingFont }}>{block.title}</div>
            {body ? renderLightweightMarkdown(body, accent, mutedText) : (
              <p style={{ fontSize: 11, color: mutedText, margin: '4px 0 0' }}>
                {wpPageSlug ? `Syncs formatted content from WordPress page /${wpPageSlug}.` : 'Add formatted text with headings, bold, and bullet lists.'}
              </p>
            )}
          </div>
        );
      }

      case 'image_gallery':
        return (
          <StudioImageGalleryBlock
            block={block}
            ctx={ctx}
            accent={accent}
          />
        );

      case 'newsletter_card':
        return (
          <StudioNewsletterCardBlock
            block={block}
            ctx={ctx}
            accent={accent}
            blockAccentBg={blockAccentBg}
            blockAccentInk={blockAccentInk}
          />
        );

      case 'before_after':
        return (
          <StudioBeforeAfterBlock
            block={block}
            ctx={ctx}
            accent={accent}
          />
        );

      default:
        return (
          <div style={{ background: cardBg, border: `1px solid ${borderCol}`, borderRadius: radiusPx, padding: 12 }}>
            {typeof props.subtitle === 'string' && props.subtitle.trim() !== '' && (
              <div style={{ fontSize: 9.5, fontWeight: 700, color: accent, letterSpacing: '0.04em', marginBottom: 2 }}>
                {props.subtitle}
              </div>
            )}
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>{block.title}</div>
            {typeof props.body === 'string' && <p style={{ fontSize: 11, color: mutedText, marginTop: 4 }}>{props.body}</p>}
          </div>
        );
    }
}

const StudioImageGalleryBlock: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
}> = ({ block, ctx }) => {
  const { projectMediaMap, playMode, radiusPx, subtleBg, borderCol, mutedText, headingFont } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const layout = props.layout === 'grid_3' ? 'grid_3' : props.layout === 'strip' ? 'strip' : 'grid_2';
  const aspect = props.aspect === 'portrait' ? 'portrait' : props.aspect === 'wide' ? 'wide' : 'square';
  const [lightboxIdx, setLightboxIdx] = useState<number | null>(null);

  useEffect(() => {
    if (!playMode && lightboxIdx !== null) {
      setLightboxIdx(null);
    }
  }, [playMode, lightboxIdx]);

  useEffect(() => {
    setLightboxIdx(null);
  }, [ctx.screen.id, ctx.project.slug]);

  const rawItems = Array.isArray(props.items) && (props.items as unknown[]).length > 0
    ? (props.items as Array<{ photo?: string; image_url?: string; caption?: string }>)
    : [
        { photo: 'hero-desk', caption: 'Studio Desk Collection' },
        { photo: 'keyboard', caption: 'Precision Tactile Craft' },
        { photo: 'headphones', caption: 'Acoustic Focus Series' },
        { photo: 'pourover', caption: 'Morning Ritual Pieces' }
      ];

  const items = rawItems.map((it, idx) => ({
    src: resolveCanvasImageUrl(it.image_url, it.photo, projectMediaMap) || resolveEditorialPhoto(it.photo || 'editorial'),
    caption: it.caption || `Photo ${idx + 1}`
  }));

  const aspectCSS = aspect === 'portrait' ? '3 / 4' : aspect === 'wide' ? '16 / 10' : '1 / 1';

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <span style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title || 'Photo Gallery'}</span>
        <span style={{ fontSize: 9.5, color: mutedText }}>{items.length} photos</span>
      </div>
      {layout === 'strip' ? (
        <div style={{ display: 'flex', gap: 8, overflowX: 'auto', paddingBottom: 2 }}>
          {items.map((it, idx) => (
            <button
              key={idx}
              type="button"
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setLightboxIdx(idx);
              }}
              style={{
                width: aspect === 'wide' ? 168 : 118,
                flexShrink: 0,
                padding: 0,
                border: `1px solid ${borderCol}`,
                borderRadius: radiusPx,
                overflow: 'hidden',
                background: subtleBg,
                cursor: playMode ? 'zoom-in' : 'default'
              }}
            >
              <div style={{ aspectRatio: aspectCSS, width: '100%' }}>
                <img src={it.src} alt={it.caption} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
              </div>
            </button>
          ))}
        </div>
      ) : (
        <div style={{ display: 'grid', gridTemplateColumns: layout === 'grid_3' ? 'repeat(3, 1fr)' : 'repeat(2, 1fr)', gap: 7 }}>
          {items.map((it, idx) => (
            <button
              key={idx}
              type="button"
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setLightboxIdx(idx);
              }}
              style={{
                padding: 0,
                border: `1px solid ${borderCol}`,
                borderRadius: Math.max(8, radiusPx - 2),
                overflow: 'hidden',
                background: subtleBg,
                position: 'relative',
                cursor: playMode ? 'zoom-in' : 'default'
              }}
            >
              <div style={{ aspectRatio: aspectCSS, width: '100%' }}>
                <img src={it.src} alt={it.caption} loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
              </div>
            </button>
          ))}
        </div>
      )}

      {playMode && lightboxIdx !== null && items[lightboxIdx] && (
        <div
          onClick={(e) => {
            e.stopPropagation();
            setLightboxIdx(null);
          }}
          style={{
            position: 'fixed',
            inset: 8,
            borderRadius: ctx.device.cornerRadius,
            overflow: 'hidden',
            zIndex: 86,
            background: 'rgba(2, 6, 23, 0.94)',
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'space-between',
            padding: 16,
            gap: 10
          }}
        >
          <div style={{ width: '100%', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span style={{ color: '#ffffff', fontSize: 11, fontWeight: 700, background: 'rgba(255,255,255,0.16)', padding: '3px 9px', borderRadius: 999, fontVariantNumeric: 'tabular-nums' }}>
              {lightboxIdx + 1} / {items.length}
            </span>
            <button
              type="button"
              aria-label="Close gallery lightbox"
              onClick={(e) => {
                e.stopPropagation();
                setLightboxIdx(null);
              }}
              style={{ width: 30, height: 30, borderRadius: 999, border: 'none', background: 'rgba(255,255,255,0.18)', color: '#ffffff', display: 'grid', placeItems: 'center', cursor: 'pointer' }}
            >
              <X size={15} />
            </button>
          </div>
          <img
            src={items[lightboxIdx].src}
            alt={items[lightboxIdx].caption}
            onClick={(e) => e.stopPropagation()}
            style={{ maxWidth: '100%', maxHeight: '68%', objectFit: 'contain', borderRadius: 10 }}
          />
          <div style={{ width: '100%', display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 8 }} onClick={(e) => e.stopPropagation()}>
            {items[lightboxIdx].caption && (
              <div style={{ color: 'rgba(255,255,255,0.9)', fontSize: 11, textAlign: 'center' }}>{items[lightboxIdx].caption}</div>
            )}
            {items.length > 1 && (
              <div style={{ display: 'flex', gap: 10 }}>
                <button
                  type="button"
                  aria-label="Previous gallery photo"
                  onClick={() => setLightboxIdx((i) => (i === null ? 0 : (i - 1 + items.length) % items.length))}
                  style={{ width: 32, height: 32, borderRadius: 999, border: 'none', background: 'rgba(255,255,255,0.18)', color: '#ffffff', display: 'grid', placeItems: 'center', cursor: 'pointer' }}
                >
                  <ChevronLeft size={16} />
                </button>
                <button
                  type="button"
                  aria-label="Next gallery photo"
                  onClick={() => setLightboxIdx((i) => (i === null ? 0 : (i + 1) % items.length))}
                  style={{ width: 32, height: 32, borderRadius: 999, border: 'none', background: 'rgba(255,255,255,0.18)', color: '#ffffff', display: 'grid', placeItems: 'center', cursor: 'pointer' }}
                >
                  <ChevronRight size={16} />
                </button>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
};

const StudioNewsletterCardBlock: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  blockAccentBg: string;
  blockAccentInk: string;
}> = ({ block, ctx, accent, blockAccentBg, blockAccentInk }) => {
  const { playMode, phoneDark, radiusPx, cardBg, subtleBg, borderCol, mutedText, headingFont, notify } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const incentive =
    typeof props.incentive === 'string' && props.incentive.trim()
      ? props.incentive.trim()
      : 'Get 10% off your first order & early access to new drops.';
  const buttonLabel =
    typeof props.button_label === 'string' && props.button_label.trim() ? props.button_label.trim() : 'Subscribe';
  const isGradient = props.card_style === 'brand_gradient';

  const [email, setEmail] = useState('');
  const [errorMsg, setErrorMsg] = useState('');
  const [subscribed, setSubscribed] = useState(false);

  const handleSubscribe = (e: React.FormEvent | React.MouseEvent) => {
    if (!playMode) return;
    e.preventDefault();
    e.stopPropagation();
    const clean = email.trim();
    if (!clean || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(clean)) {
      setErrorMsg('Please enter a valid email address.');
      return;
    }
    setErrorMsg('');
    setSubscribed(true);
    setEmail('');
    notify(`Subscribed ${clean} to newsletter updates.`);
  };

  return (
    <form
      onSubmit={handleSubscribe}
      onClick={(e) => {
        if (playMode) e.stopPropagation();
      }}
      style={{
        background: isGradient ? blockAccentBg : phoneDark ? `${accent}1A` : `${accent}10`,
        border: `1px solid ${isGradient ? 'transparent' : `${accent}3A`}`,
        borderRadius: radiusPx + 2,
        padding: 13,
        display: 'flex',
        flexDirection: 'column',
        gap: 7,
        color: isGradient ? blockAccentInk : 'inherit'
      }}
    >
      <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
        <Mail size={13} color={isGradient ? blockAccentInk : accent} />
        <span style={{ fontWeight: 800, fontSize: 12.5, fontFamily: headingFont }}>{block.title || 'Join Our Newsletter'}</span>
      </div>
      <div style={{ fontSize: 10.5, color: isGradient ? blockAccentInk : mutedText, opacity: isGradient ? 0.9 : 1, lineHeight: 1.4 }}>
        {incentive}
      </div>
      {subscribed ? (
        <div
          style={{
            display: 'inline-flex',
            alignItems: 'center',
            gap: 6,
            padding: '7px 11px',
            borderRadius: 999,
            background: '#059669',
            color: '#ffffff',
            fontSize: 11,
            fontWeight: 700,
            alignSelf: 'flex-start'
          }}
        >
          <Check size={12.5} strokeWidth={3} />
          <span>Subscribed</span>
        </div>
      ) : (
        <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
          {playMode ? (
            <input
              type="email"
              placeholder="Enter your email"
              value={email}
              onChange={(e) => {
                setEmail(e.target.value);
                if (errorMsg) setErrorMsg('');
              }}
              style={{
                flex: 1,
                minWidth: 0,
                height: 32,
                padding: '0 10px',
                borderRadius: 999,
                border: `1px solid ${errorMsg ? '#ef4444' : isGradient ? 'rgba(255,255,255,0.35)' : borderCol}`,
                background: isGradient ? 'rgba(255,255,255,0.95)' : cardBg,
                color: isGradient ? '#0f172a' : 'inherit',
                fontSize: 10.8,
                outline: 'none'
              }}
            />
          ) : (
            <div
              style={{
                flex: 1,
                height: 32,
                padding: '0 10px',
                borderRadius: 999,
                border: `1px solid ${isGradient ? 'rgba(255,255,255,0.35)' : borderCol}`,
                background: isGradient ? 'rgba(255,255,255,0.92)' : subtleBg,
                color: isGradient ? '#475569' : mutedText,
                fontSize: 10.5,
                display: 'flex',
                alignItems: 'center'
              }}
            >
              Enter your email
            </div>
          )}
          <button
            type="submit"
            onClick={handleSubscribe}
            style={{
              height: 32,
              padding: '0 13px',
              borderRadius: 999,
              border: 'none',
              background: isGradient ? '#0f172a' : blockAccentBg,
              color: isGradient ? '#ffffff' : blockAccentInk,
              fontSize: 10.5,
              fontWeight: 700,
              cursor: playMode ? 'pointer' : 'default',
              flexShrink: 0
            }}
          >
            {buttonLabel}
          </button>
        </div>
      )}
      {errorMsg && (
        <div style={{ fontSize: 9.8, fontWeight: 600, color: isGradient ? '#fef08a' : '#dc2626' }}>{errorMsg}</div>
      )}
    </form>
  );
};

const StudioBeforeAfterBlock: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
}> = ({ block, ctx, accent }) => {
  const { projectMediaMap, playMode, radiusPx, subtleBg, borderCol, mutedText, headingFont } = ctx;
  const props = (block.props || {}) as Record<string, unknown>;
  const beforeLabel = typeof props.before_label === 'string' && props.before_label.trim() ? props.before_label.trim() : 'Before';
  const afterLabel = typeof props.after_label === 'string' && props.after_label.trim() ? props.after_label.trim() : 'After';
  const caption = typeof props.caption === 'string' ? props.caption.trim() : '';

  const beforeSrc =
    resolveCanvasImageUrl(
      typeof props.before_image_url === 'string' ? props.before_image_url : '',
      typeof props.before_photo === 'string' ? props.before_photo : 'salon',
      projectMediaMap
    ) || STUDIO_PHOTOS.salon;
  const afterSrc =
    resolveCanvasImageUrl(
      typeof props.after_image_url === 'string' ? props.after_image_url : '',
      typeof props.after_photo === 'string' ? props.after_photo : 'editorial',
      projectMediaMap
    ) || STUDIO_PHOTOS.editorial;

  const [ratio, setRatio] = useState(0.5);
  const draggingRef = useRef(false);
  const frameRef = useRef<HTMLDivElement | null>(null);

  const updateFromClientX = (clientX: number) => {
    const rect = frameRef.current?.getBoundingClientRect();
    if (!rect || rect.width <= 0) return;
    const next = Math.max(0.06, Math.min(0.94, (clientX - rect.left) / rect.width));
    setRatio(next);
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      {block.title && (
        <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
      )}
      <div
        ref={frameRef}
        onPointerDown={(e) => {
          if (!playMode) return;
          e.stopPropagation();
          draggingRef.current = true;
          try {
            (e.currentTarget as HTMLDivElement).setPointerCapture(e.pointerId);
          } catch {
            // ignore
          }
          updateFromClientX(e.clientX);
        }}
        onPointerMove={(e) => {
          if (!playMode || !draggingRef.current) return;
          e.stopPropagation();
          updateFromClientX(e.clientX);
        }}
        onPointerUp={(e) => {
          if (!playMode) return;
          e.stopPropagation();
          draggingRef.current = false;
        }}
        onClick={(e) => {
          if (playMode) {
            e.stopPropagation();
            updateFromClientX(e.clientX);
          }
        }}
        style={{
          position: 'relative',
          height: 186,
          width: '100%',
          borderRadius: radiusPx,
          overflow: 'hidden',
          border: `1px solid ${borderCol}`,
          background: subtleBg,
          userSelect: 'none',
          touchAction: 'none',
          cursor: playMode ? 'ew-resize' : 'default'
        }}
      >
        {/* Base Layer: After Photo */}
        <img
          src={afterSrc}
          alt={afterLabel}
          draggable={false}
          style={{ position: 'absolute', inset: 0, width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
        />

        {/* Clipped Overlay: Before Photo */}
        <div
          style={{
            position: 'absolute',
            inset: 0,
            clipPath: `inset(0 ${Math.round((1 - ratio) * 100)}% 0 0)`
          }}
        >
          <img
            src={beforeSrc}
            alt={beforeLabel}
            draggable={false}
            style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block', filter: 'saturate(0.72) contrast(0.92)' }}
          />
        </div>

        {/* Corner Labels */}
        <span
          style={{
            position: 'absolute',
            top: 9,
            left: 9,
            padding: '2.5px 8px',
            borderRadius: 999,
            background: 'rgba(15,23,42,0.74)',
            color: '#ffffff',
            fontSize: 9.5,
            fontWeight: 700,
            pointerEvents: 'none'
          }}
        >
          {beforeLabel}
        </span>
        <span
          style={{
            position: 'absolute',
            top: 9,
            right: 9,
            padding: '2.5px 8px',
            borderRadius: 999,
            background: 'rgba(15,23,42,0.74)',
            color: '#ffffff',
            fontSize: 9.5,
            fontWeight: 700,
            pointerEvents: 'none'
          }}
        >
          {afterLabel}
        </span>

        {/* Draggable Divider Line & Circular ‹ › Handle */}
        <div
          style={{
            position: 'absolute',
            top: 0,
            bottom: 0,
            left: `${ratio * 100}%`,
            width: 2,
            marginLeft: -1,
            background: '#ffffff',
            boxShadow: '0 0 8px rgba(0,0,0,0.45)',
            pointerEvents: 'none'
          }}
        />
        <div
          style={{
            position: 'absolute',
            top: '50%',
            left: `${ratio * 100}%`,
            transform: 'translate(-50%, -50%)',
            width: 32,
            height: 32,
            borderRadius: 999,
            background: accent,
            color: pickContrastInk(accent),
            border: '2px solid #ffffff',
            boxShadow: '0 4px 12px rgba(0,0,0,0.38)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            gap: 0,
            pointerEvents: 'none'
          }}
        >
          <ChevronLeft size={12} strokeWidth={2.75} />
          <ChevronRight size={12} strokeWidth={2.75} />
        </div>
      </div>
      {caption && (
        <div style={{ fontSize: 10, color: mutedText, lineHeight: 1.4 }}>{caption}</div>
      )}
    </div>
  );
};
