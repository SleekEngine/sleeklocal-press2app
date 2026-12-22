import React from 'react';
import {
  Clock,
  Lock,
  Menu,
  Play,
  Search,
  ShieldCheck,
  ShoppingCart,
  Star,
  Truck,
  X
} from 'lucide-react';
import type { Block } from '../../types';
import { computeMonogram } from '../../utils/projectNaming';
import { resolveCanvasImageUrl, resolveEditorialPhoto, resolveHeroPhoto, resolveLogoImageUrl, STUDIO_PHOTOS } from '../../utils/studioPhotos';
import { buildAccentFill, pickContrastInk } from '../../utils/themeColor';
import type { PhoneBlockRenderContext } from './phoneTypes';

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
        const badgeEl =
          typeof props.right_badge === 'string' && props.right_badge.trim() ? (
            <span
              style={{
                fontSize: 10.5,
                fontWeight: 600,
                padding: '4px 10px',
                borderRadius: 999,
                background: `${accent}18`,
                color: accent,
                flexShrink: 0
              }}
            >
              {props.right_badge}
              {props.right_badge === 'Cart' && cartCount > 0 ? ` (${cartCount})` : ''}
            </span>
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

      case 'hero_slider': {
        const rawCustomUrl = typeof props.image_url === 'string' ? props.image_url.trim() : '';
        const selectedPhotoKey = typeof props.photo === 'string' ? props.photo.trim() : '';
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

        if (heroStyle === 'split_promo') {
          return (
            <div
              style={{
                borderRadius: radiusPx,
                padding: 12,
                background: cardBg,
                border: `1px solid ${borderCol}`,
                display: 'grid',
                gridTemplateColumns: '1.25fr 0.95fr',
                alignItems: 'center',
                gap: 10
              }}
            >
              <div style={{ display: 'flex', flexDirection: 'column', gap: 5, minWidth: 0 }}>
                {typeof props.badge === 'string' && props.badge.trim() && (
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
                    {props.badge}
                  </span>
                )}
                <div style={{ fontWeight: 800, fontSize: 14.5, lineHeight: 1.2, fontFamily: headingFont }}>
                  {block.title}
                </div>
                {typeof props.subtitle === 'string' && (
                  <div style={{ fontSize: 10.2, color: mutedText, lineHeight: 1.38 }}>{props.subtitle}</div>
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
                  {renderAccentLabel(`${(props.cta_label as string) || 'Explore'} →`)}
                </div>
              </div>
              <div
                style={{
                  borderRadius: Math.max(8, radiusPx - 2),
                  overflow: 'hidden',
                  aspectRatio: '0.92',
                  background: subtleBg
                }}
              >
                <img
                  src={heroPhoto}
                  alt={block.title}
                  loading="lazy"
                  decoding="async"
                  style={{ width: '100%', height: '100%', objectFit: imageFit, objectPosition: imageFocal, display: 'block' }}
                />
              </div>
            </div>
          );
        }

        const isFullBleedHero = heroStyle === 'full_bleed';
        const hasSpacingFullBleed = Boolean((props.spacing as { full_bleed?: boolean } | undefined)?.full_bleed);
        const horizPad = isWideViewport ? 22 : isCompact360 ? 11 : 14;
        return (
          <div
            style={{
              borderRadius: isFullBleedHero ? 0 : radiusPx,
              margin: isFullBleedHero && !hasSpacingFullBleed ? `0 -${horizPad}px` : undefined,
              padding: isFullBleedHero ? 16 : heroPad,
              minHeight: isFullBleedHero ? 204 : 138,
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
                objectFit: imageFit,
                objectPosition: imageFocal,
                display: 'block'
              }}
            />
            <div
              style={{
                position: 'absolute',
                inset: 0,
                background: isFullBleedHero
                  ? 'linear-gradient(180deg, rgba(8,11,18,0.12) 0%, rgba(8,11,18,0.45) 50%, rgba(8,11,18,0.88) 100%)'
                  : 'linear-gradient(180deg, rgba(8,11,18,0.22) 0%, rgba(8,11,18,0.82) 100%)',
                pointerEvents: 'none'
              }}
            />
            <div style={{ position: 'relative', zIndex: 1 }}>
              {typeof props.badge === 'string' && props.badge.trim() !== '' && (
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
                  {renderAccentLabel(props.badge as string)}
                </span>
              )}
              <div style={{ fontWeight: 800, fontSize: isFullBleedHero ? 18.5 : 15.5, lineHeight: 1.18, fontFamily: headingFont }}>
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

      case 'posts_feed': {
        const editorialFallback = resolveEditorialPhoto(project.starter_kit);
        const secondaryFallbacks: Record<string, string[]> = {
          'news-magazine': [STUDIO_PHOTOS.editorial, STUDIO_PHOTOS.heroDesk],
          'directory-listings': [STUDIO_PHOTOS.clinic, STUDIO_PHOTOS.editorial],
          'business-services': [STUDIO_PHOTOS.editorial, STUDIO_PHOTOS.heroDesk],
          'courses-lms': [STUDIO_PHOTOS.heroDesk, STUDIO_PHOTOS.editorial],
          'podcast-audio': [STUDIO_PHOTOS.headphones, STUDIO_PHOTOS.editorial],
          'salon-spa-booking': [STUDIO_PHOTOS.salon, STUDIO_PHOTOS.editorial],
          'fitness-gym-club': [STUDIO_PHOTOS.fitness, STUDIO_PHOTOS.heroDesk],
          'events-tickets': [STUDIO_PHOTOS.events, STUDIO_PHOTOS.community],
          'travel-hotel-guide': [STUDIO_PHOTOS.travel, STUDIO_PHOTOS.restaurant],
          'community-club': [STUDIO_PHOTOS.community, STUDIO_PHOTOS.events],
          'nonprofit-charity': [STUDIO_PHOTOS.nonprofit, STUDIO_PHOTOS.grocery],
          'auto-motors': [STUDIO_PHOTOS.auto, STUDIO_PHOTOS.heroDesk],
          'agency-portfolio': [STUDIO_PHOTOS.agency, STUDIO_PHOTOS.heroDesk],
          'electronics-megastore': [STUDIO_PHOTOS.headphones, STUDIO_PHOTOS.keyboard],
          'local-services-marketplace': [STUDIO_PHOTOS.clinic, STUDIO_PHOTOS.realestate]
        };
        const kitPool = secondaryFallbacks[project.starter_kit] || [STUDIO_PHOTOS.editorial, STUDIO_PHOTOS.heroDesk];
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
            <div style={{ display: 'grid', gridTemplateColumns: isWideViewport ? '1fr 1fr': '1fr', gap: 8 }}>
            {previewData.posts.slice(0, Number(props.limit) || 4).map((post, idx) => {
              const secondaryThumb = post.image || kitPool[(idx - 1) % kitPool.length];
              return (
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
                    <div style={{ fontSize: 11, color: mutedText, marginTop: 4, lineHeight: 1.4 }}>{post.excerpt}</div>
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
                  Load More Articles
                </span>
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

      case 'cta_banner':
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
                background: blockAccentBg,
                color: blockAccentInk,
                whiteSpace: 'nowrap'
              }}
            >
              {renderAccentLabel((props.cta_label as string) || 'Open')}
            </span>
          </div>
);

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
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 10, fontWeight: 600, fontSize: 12 }}>
                  <span style={{ minWidth: 0 }}>{it.title}</span>
                  <span style={{ color: accent, flexShrink: 0, fontSize: 11 }}>{it.meta}</span>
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
            {typeof props.subtitle === 'string' && props.subtitle.trim() !== '' && (
              <div style={{ fontSize: 10.5, color: mutedText, marginTop: -3 }}>{props.subtitle}</div>
            )}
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
                background: blockAccentBg,
                color: blockAccentInk,
                textAlign: 'center',
                padding: '8px 10px',
                borderRadius: 8,
                fontWeight: 600,
                fontSize: 11.5
              }}
            >
              {renderAccentLabel((props.button_label as string) || 'Send Inquiry')}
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
              background: blockAccentBg,
              color: blockAccentInk,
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
            <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
              {renderAccentLabel(msg)}
            </span>
            {code && (
              <span
                className="mono"
                style={{
                  background: blockAccentInk === '#FFFFFF' ? 'rgba(255,255,255,0.22)' : 'rgba(15,23,42,0.14)',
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
                  <button
                    type="button"
                    onClick={() => {
                      setActiveStoryIdx(null);
                      onSelectScreen(targetScreenId);
                    }}
                    style={{ border: 'none', background: '#fff', color: '#111318', borderRadius: 8, padding: '6px 10px', fontSize: 11, fontWeight: 700, cursor: 'pointer', alignSelf: 'flex-start' }}
                  >
                    {openStory.cta_label || 'Explore'}
                  </button>
                </div>
              </div>
              );
            })()}
          </div>
);
      }

      case 'video_spotlight': {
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
                <div
                  style={{
                    width: 38,
                    height: 38,
                    borderRadius: 999,
                    background: videoUrl ? blockAccentBg : 'rgba(15,23,42,0.78)',
                    display: 'grid',
                    placeItems: 'center',
                    boxShadow: '0 6px 18px rgba(0,0,0,0.4)'
                  }}
                >
                  <Play size={16} fill={videoUrl ? blockAccentInk : '#fff'} color={videoUrl ? blockAccentInk : '#fff'} />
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
        const pad = sz === 'sm' ? 6: sz === 'lg' ? 18: 12;
        const showLine = props.show_divider !== false;
        return (
          <div style={{ padding: `${pad}px 2px` }}>
            {showLine && <div style={{ height: 1, background: borderCol }} />}
          </div>
);
      }

      case 'web_embed': {
        const rawH = Number(props.height) || 380;
        const previewH = Math.max(92, Math.min(220, Math.round(rawH * 0.42)));
        return (
          <div
            style={{
              background: cardBg,
              border: `1px dashed ${borderCol}`,
              borderRadius: radiusPx,
              padding: 12,
              minHeight: previewH,
              display: 'flex',
              flexDirection: 'column',
              justifyContent: 'center'
            }}
          >
            <div style={{ fontSize: 9.5, fontWeight: 700, color: accent, letterSpacing: '0.05em' }}>CLEAN WEB PAGE</div>
            <div style={{ fontWeight: 600, fontSize: 12.5, marginTop: 3 }}>{block.title}</div>
            <div style={{ fontSize: 10.5, color: mutedText, marginTop: 3 }}>
              Displays <code>{(props.path as string) || (props.url as string) || '/about'}</code> cleanly inside the app ({rawH}px).
            </div>
          </div>
        );
      }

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
