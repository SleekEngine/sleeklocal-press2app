import React from 'react';
import {
  Clock,
  Lock,
  Play,
  ShieldCheck,
  ShoppingCart,
  Star,
  Truck,
  X
} from 'lucide-react';
import type { Block } from '../../types';
import { resolveEditorialPhoto, resolveHeroPhoto, STUDIO_PHOTOS } from '../StudioArt';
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
      case 'header':
        return (
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '4px 2px' }}>
            <div>
              <div style={{ fontWeight: 700, fontSize: 16, letterSpacing: '-0.02em', fontFamily: headingFont }}>
                {block.title}
              </div>
              {typeof props.subtitle === 'string' && (
                <div style={{ fontSize: 10.5, color: mutedText }}>{props.subtitle}</div>
)}
            </div>
            {typeof props.right_badge === 'string' && (
              <span
                style={{
                  fontSize: 10.5,
                  fontWeight: 600,
                  padding: '4px 10px',
                  borderRadius: 999,
                  background: `${accent}18`,
                  color: accent
                }}
              >
                {props.right_badge}
                {props.right_badge === 'Cart' && cartCount > 0 ? ` (${cartCount})`: ''}
              </span>
)}
          </div>
);

      case 'hero_slider': {
        const heroPhoto = resolveHeroPhoto(project.starter_kit);
        return (
          <div
            style={{
              borderRadius: radiusPx,
              padding: 14,
              minHeight: 132,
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
                objectFit: 'cover',
                display: 'block'
              }}
            />
            <div
              style={{
                position: 'absolute',
                inset: 0,
                background: 'linear-gradient(180deg, rgba(8,11,18,0.22) 0%, rgba(8,11,18,0.82) 100%)',
                pointerEvents: 'none'
              }}
            />
            <div style={{ position: 'relative', zIndex: 1 }}>
              {typeof props.badge === 'string' && (
                <span
                  style={{
                    display: 'inline-block',
                    fontSize: 8.5,
                    fontWeight: 700,
                    textTransform: 'uppercase',
                    letterSpacing: '0.07em',
                    padding: '2px 7px',
                    borderRadius: 999,
                    background: `${accent}d8`,
                    color: '#ffffff',
                    marginBottom: 6
                  }}
                >
                  {props.badge}
                </span>
)}
              <div style={{ fontWeight: 700, fontSize: 15.5, lineHeight: 1.22, fontFamily: headingFont }}>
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
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div style={{ fontWeight: 600, fontSize: 12 }}>{block.title}</div>
            <div style={{ display: 'grid', gridTemplateColumns: isWideViewport ? '1fr 1fr': '1fr', gap: 8 }}>
            {previewData.posts.slice(0, Number(props.limit) || 4).map((post, idx) => (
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
                {idx === 0 && (
                  <div style={{ height: 88, overflow: 'hidden', background: subtleBg }}>
                    <img
                      src={post.image || editorialFallback}
                      alt={post.title}
                      loading="lazy"
                      decoding="async"
                      style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                    />
                  </div>
)}
                <div style={{ padding: 10 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 9.5, color: accent, fontWeight: 600 }}>
                    <span>{post.category}</span>
                    <span style={{ color: mutedText, fontWeight: 500 }}>{post.read_time}</span>
                  </div>
                  <div style={{ fontWeight: 700, fontSize: 12.5, marginTop: 4, lineHeight: 1.3, fontFamily: headingFont }}>
                    {post.title}
                  </div>
                  <div style={{ fontSize: 11, color: mutedText, marginTop: 4, lineHeight: 1.4 }}>{post.excerpt}</div>
                </div>
              </div>
))}
            </div>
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
              padding: 12,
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
                background: accent,
                color: '#fff',
                whiteSpace: 'nowrap'
              }}
            >
              {(props.cta_label as string) || 'Open'}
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
                <div style={{ display: 'flex', justifyContent: 'space-between', fontWeight: 600, fontSize: 12 }}>
                  <span>{it.title}</span>
                  <span style={{ color: accent }}>{it.meta}</span>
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
                background: accent,
                color: '#fff',
                textAlign: 'center',
                padding: '8px 10px',
                borderRadius: 8,
                fontWeight: 600,
                fontSize: 11.5
              }}
            >
              {(props.button_label as string) || 'Send Inquiry'}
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
              background: accent,
              color: '#ffffff',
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
            <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{msg}</span>
            {code && (
              <span
                className="mono"
                style={{
                  background: 'rgba(255,255,255,0.2)',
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
          ? (props.stories as Array<{ id?: string; label: string; badge?: string; headline?: string; subtitle?: string; cta_label?: string; color?: string }>)
: [
              { id: 's1', label: 'New Drops', badge: 'NEW', headline: 'Winter Studio Drop', subtitle: 'Fresh essentials.', cta_label: 'Shop Now', color: accent },
              { id: 's2', label: 'Flash Sale', badge: '20% OFF', headline: '48h Deals', subtitle: 'Save 20% today.', cta_label: 'Shop Sale', color: '#E11D48' },
              { id: 's3', label: 'Lookbook', badge: 'GUIDE', headline: 'Calm Setup', subtitle: 'Workspace craft.', cta_label: 'Explore', color: '#0D9488' }
            ];
        const openStory = activeStoryIdx !== null ? stories[activeStoryIdx]: null;
        return (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ display: 'flex', gap: 10, overflowX: 'auto', paddingBottom: 2 }}>
              {stories.map((st, idx) => (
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
                  </div>
                  <span style={{ fontSize: 9.5, fontWeight: 600, maxWidth: 58, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {st.label}
                  </span>
                </button>
))}
            </div>
            {openStory && (
              <div
                onClick={(e) => e.stopPropagation()}
                style={{
                  borderRadius: radiusPx,
                  background: openStory.color || accent,
                  color: '#fff',
                  padding: 12,
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 6
                }}
              >
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontSize: 9.5, fontWeight: 700, opacity: 0.85 }}>{openStory.badge || openStory.label}</span>
                  <button
                    type="button"
                    onClick={() => setActiveStoryIdx(null)}
                    aria-label="Close story preview"
                    style={{ border: 'none', background: 'rgba(255,255,255,0.2)', color: '#fff', borderRadius: 999, width: 20, height: 20, cursor: 'pointer', display: 'grid', placeItems: 'center' }}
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
                    onSelectScreen('shop');
                  }}
                  style={{ border: 'none', background: '#fff', color: '#111318', borderRadius: 8, padding: '6px 10px', fontSize: 11, fontWeight: 700, cursor: 'pointer', alignSelf: 'flex-start' }}
                >
                  {openStory.cta_label || 'Shop Now'}
                </button>
              </div>
)}
          </div>
);
      }

      case 'video_spotlight': {
        const customPoster = typeof props.image_url === 'string' && props.image_url.startsWith('http') ? props.image_url: '';
        const poster = customPoster || resolveHeroPhoto(project.starter_kit);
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
              <img src={poster} alt={block.title} style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block', borderRadius: Math.max(0, radiusPx - 1) }} />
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
                    background: videoUrl ? accent: 'rgba(148,163,184,0.7)',
                    display: 'grid',
                    placeItems: 'center',
                    boxShadow: '0 6px 18px rgba(0,0,0,0.4)'
                  }}
                >
                  <Play size={16} fill="#fff" color="#fff" />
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
): it.icon === 'clock' ? (
                  <Clock size={14} color={accent} />
): (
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

      case 'web_embed':
        return (
          <div style={{ background: cardBg, border: `1px dashed ${borderCol}`, borderRadius: radiusPx, padding: 12 }}>
            <div style={{ fontSize: 9.5, fontWeight: 700, color: accent, letterSpacing: '0.05em' }}>CLEAN WEB PAGE</div>
            <div style={{ fontWeight: 600, fontSize: 12.5, marginTop: 3 }}>{block.title}</div>
            <div style={{ fontSize: 10.5, color: mutedText, marginTop: 3 }}>
              Renders <code>{(props.path as string) || '/about'}</code> without WordPress header/footer chrome.
            </div>
          </div>
);

      default:
        return (
          <div style={{ background: cardBg, border: `1px solid ${borderCol}`, borderRadius: radiusPx, padding: 12 }}>
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>{block.title}</div>
            {typeof props.body === 'string' && <p style={{ fontSize: 11, color: mutedText, marginTop: 4 }}>{props.body}</p>}
          </div>
        );
    }
}
