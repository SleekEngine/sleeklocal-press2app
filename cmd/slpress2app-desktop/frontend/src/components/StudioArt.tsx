import React, { useEffect, useRef, useState } from 'react';
import type { Screen } from '../types';

// Lazy-load starter kit preview JPEGs on demand so DesignStudio and shared chunks
// never eagerly bundle or retain decoded kit gallery bitmaps in memory.
const KIT_PREVIEW_LOADERS = import.meta.glob<{ default: string }>('../assets/kits/*.jpg');
const kitPreviewUrlCache = new Map<string, string>();

const KIT_PREVIEW_ALTS: Record<string, string> = {
  'modern-shop': 'Modern Shop home screen preview',
  'boutique-fashion': 'Boutique Fashion home screen preview',
  'grocery-quick-add': 'Grocery Quick-Add home screen preview',
  'news-magazine': 'News & Magazine home screen preview',
  'business-services': 'Business & Clinic home screen preview',
  'restaurant-cafe': 'Restaurant & Cafe home screen preview',
  'courses-lms': 'Courses & Academy home screen preview',
  'directory-listings': 'Real Estate & Listings home screen preview',
  'podcast-audio': 'Podcast & Audio home screen preview',
  'salon-spa-booking': 'Salon & Spa home screen preview',
  'fitness-gym-club': 'Fitness & Gym Club home screen preview',
  'events-tickets': 'Events & Tickets home screen preview',
  'travel-hotel-guide': 'Travel & Hotel home screen preview',
  'community-club': 'Community & Club home screen preview',
  'nonprofit-charity': 'Nonprofit & Charity home screen preview',
  'auto-motors': 'Auto & Motors home screen preview',
  'agency-portfolio': 'Agency & Portfolio home screen preview',
  'electronics-megastore': 'Electronics & Mega Store home screen preview',
  'local-services-marketplace': 'Local Services & Marketplace home screen preview'
};

function resolveKitPreviewLoader(kitId: string): (() => Promise<{ default: string }>) | undefined {
  return (
    KIT_PREVIEW_LOADERS[`../assets/kits/${kitId}.jpg`] ||
    KIT_PREVIEW_LOADERS['../assets/kits/modern-shop.jpg']
  );
}

/**
 * Studio-Lit Gradient Stages + Peeking Phone Frames displaying real rendered home screens for all 20 Starter Kits.
 */
export const StarterMiniPreview: React.FC<{ kitId: string }> = ({ kitId }) => {
  const stageBackgrounds: Record<string, string> = {
    'blank-canvas': 'linear-gradient(145deg, rgba(37, 99, 235, 0.14) 0%, rgba(15, 23, 42, 0.06) 100%)',
    'modern-shop': 'linear-gradient(145deg, #172554 0%, #2563eb 55%, #7c3aed 100%)',
    'boutique-fashion': 'linear-gradient(145deg, #4c0519 0%, #9f1239 55%, #e11d48 100%)',
    'grocery-quick-add': 'linear-gradient(145deg, #064e3b 0%, #059669 55%, #10b981 100%)',
    'news-magazine': 'linear-gradient(145deg, #431407 0%, #9a3412 58%, #ea580c 100%)',
    'business-services': 'linear-gradient(145deg, #042f2e 0%, #0f766e 58%, #14b8a6 100%)',
    'restaurant-cafe': 'linear-gradient(145deg, #451a03 0%, #b45309 55%, #f59e0b 100%)',
    'courses-lms': 'linear-gradient(145deg, #1e1b4b 0%, #4338ca 55%, #7c3aed 100%)',
    'directory-listings': 'linear-gradient(145deg, #082f49 0%, #0369a1 55%, #0ea5e9 100%)',
    'podcast-audio': 'linear-gradient(145deg, #1e1038 0%, #6d28d9 55%, #e11d48 100%)',
    'salon-spa-booking': 'linear-gradient(145deg, #500724 0%, #be185d 55%, #fb7185 100%)',
    'fitness-gym-club': 'linear-gradient(145deg, #042f2e 0%, #059669 55%, #06b6d4 100%)',
    'events-tickets': 'linear-gradient(145deg, #1e1b4b 0%, #4f46e5 55%, #9333ea 100%)',
    'travel-hotel-guide': 'linear-gradient(145deg, #042f2e 0%, #0f766e 55%, #0284c7 100%)',
    'community-club': 'linear-gradient(145deg, #172554 0%, #2563eb 55%, #38bdf8 100%)',
    'nonprofit-charity': 'linear-gradient(145deg, #451a03 0%, #b45309 55%, #059669 100%)',
    'auto-motors': 'linear-gradient(145deg, #0f172a 0%, #1e293b 50%, #dc2626 100%)',
    'agency-portfolio': 'linear-gradient(145deg, #090d16 0%, #3b0764 55%, #6d28d9 100%)',
    'electronics-megastore': 'linear-gradient(145deg, #0f172a 0%, #1d4ed8 55%, #0284c7 100%)',
    'local-services-marketplace': 'linear-gradient(145deg, #083344 0%, #0e7490 55%, #06b6d4 100%)'
  };

  const bg = stageBackgrounds[kitId] || stageBackgrounds['blank-canvas'];

  const effectiveId = KIT_PREVIEW_ALTS[kitId] ? kitId : 'modern-shop';
  const altText = KIT_PREVIEW_ALTS[effectiveId] || 'Starter kit home screen preview';
  const stageRef = useRef<HTMLDivElement | null>(null);
  const [inView, setInView] = useState<boolean>(false);
  const [imgSrc, setImgSrc] = useState<string>('');

  useEffect(() => {
    if (kitId === 'blank-canvas') return;
    const el = stageRef.current;
    if (!el || typeof IntersectionObserver === 'undefined') {
      setInView(true);
      return;
    }
    const io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          setInView(entry.isIntersecting);
        }
      },
      { rootMargin: '60px 0px', threshold: 0.01 }
    );
    io.observe(el);
    return () => io.disconnect();
  }, [kitId]);

  useEffect(() => {
    if (kitId === 'blank-canvas') return;
    if (!inView) {
      setImgSrc('');
      return;
    }
    const cached = kitPreviewUrlCache.get(effectiveId);
    if (cached) {
      setImgSrc(cached);
      return;
    }
    const loader = resolveKitPreviewLoader(effectiveId);
    if (!loader) return;
    let cancelled = false;
    void loader()
      .then((mod) => {
        if (!mod?.default) return;
        kitPreviewUrlCache.set(effectiveId, mod.default);
        if (!cancelled) setImgSrc(mod.default);
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, [kitId, effectiveId, inView]);

  if (kitId === 'blank-canvas') {
    return (
      <div className="starter-stage" style={{ background: bg }}>
        <div
          style={{
            width: 190,
            height: 158,
            borderRadius: '22px 22px 0 0',
            border: '1.5px dashed var(--control-border)',
            borderBottom: 'none',
            background: 'var(--recessed-bg)',
            padding: '8px 10px 6px',
            display: 'flex',
            flexDirection: 'column',
            gap: 7
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <span style={{ fontSize: 7.5, fontWeight: 700, color: 'var(--text-muted)' }}>My App</span>
            <span style={{ width: 28, height: 4.5, borderRadius: 99, background: 'var(--control-border)', opacity: 0.45 }} />
            <span style={{ fontSize: 6.5, color: 'var(--accent)', fontWeight: 700 }}>Clean</span>
          </div>
          <div
            style={{
              flex: 1,
              borderRadius: 11,
              border: '1px dashed var(--control-border)',
              background: 'var(--glass-bg)',
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 5
            }}
          >
            <div
              style={{
                width: 26,
                height: 26,
                borderRadius: 999,
                background: 'var(--accent-soft)',
                color: 'var(--accent)',
                display: 'grid',
                placeItems: 'center',
                fontSize: 15,
                fontWeight: 700
              }}
            >
              +
            </div>
            <span style={{ fontSize: 7.5, fontWeight: 700, color: 'var(--text)' }}>Start From Scratch</span>
            <span style={{ fontSize: 6, color: 'var(--text-soft)' }}>Add any block or WordPress feed</span>
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
            <div style={{ height: 18, borderRadius: 6, background: 'var(--glass-bg)', border: '1px dashed var(--glass-border)' }} />
            <div style={{ height: 18, borderRadius: 6, background: 'var(--glass-bg)', border: '1px dashed var(--glass-border)' }} />
          </div>
        </div>
        <span className="starter-use-cue">Start Blank →</span>
      </div>
    );
  }

  return (
    <div ref={stageRef} className="starter-stage" style={{ background: bg }}>
      <div
        style={{
          width: 194,
          height: 162,
          borderRadius: '22px 22px 0 0',
          padding: '5px 5px 0',
          background: 'linear-gradient(145deg, #475060 0%, #161922 45%, #2b313e 100%)',
          boxShadow: '0 14px 30px rgba(0, 0, 0, 0.42), inset 0 1px 0 rgba(255, 255, 255, 0.28)',
          display: 'flex',
          flexDirection: 'column'
        }}
      >
        <div
          style={{
            flex: 1,
            borderRadius: '17px 17px 0 0',
            overflow: 'hidden',
            background: '#0f172a'
          }}
        >
          {imgSrc ? (
            <img
              src={imgSrc}
              alt={altText}
              loading="lazy"
              decoding="async"
              style={{
                width: '100%',
                height: '100%',
                objectFit: 'cover',
                objectPosition: 'top center',
                display: 'block'
              }}
            />
          ) : null}
        </div>
      </div>
      <span className="starter-use-cue">Use Kit →</span>
    </div>
  );
};

/**
 * Live 2x2 Visual Mini-Screen Thumbnail for the Floating Left Sheet in 2. Design.
 * Dynamically reflects the app's actual current Primary Brand Color live!
 */
export const MiniScreenThumbnail: React.FC<{ screen: Screen; primaryHex: string; dark?: boolean; studioDark?: boolean }> = ({
  screen,
  primaryHex,
  dark = false,
  studioDark = false
}) => {
  const effectiveDark = dark || studioDark;
  const bg = effectiveDark ? '#141822' : '#ffffff';
  const card = effectiveDark ? '#1f2533' : '#f1f5f9';
  const line = effectiveDark ? 'rgba(255,255,255,0.22)' : 'rgba(15,23,42,0.18)';

  const renderWire = () => {
    switch (screen.id) {
      case 'home':
        return (
          <>
            <div style={{ height: 19, borderRadius: 4, background: `linear-gradient(135deg, ${primaryHex}, #111318)` }} />
            <div style={{ display: 'flex', gap: 3 }}>
              <div style={{ width: 16, height: 5, borderRadius: 99, background: primaryHex }} />
              <div style={{ width: 14, height: 5, borderRadius: 99, background: card }} />
              <div style={{ width: 14, height: 5, borderRadius: 99, background: card }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 3, flex: 1 }}>
              <div style={{ borderRadius: 4, background: card }} />
              <div style={{ borderRadius: 4, background: card }} />
            </div>
          </>
        );
      case 'shop':
      case 'services':
        return (
          <>
            <div style={{ display: 'flex', gap: 3 }}>
              <div style={{ width: 18, height: 5, borderRadius: 99, background: primaryHex }} />
              <div style={{ width: 16, height: 5, borderRadius: 99, background: card }} />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 3, flex: 1 }}>
              <div style={{ borderRadius: 4, background: card }} />
              <div style={{ borderRadius: 4, background: card }} />
              <div style={{ borderRadius: 4, background: card }} />
              <div style={{ borderRadius: 4, background: card }} />
            </div>
          </>
        );
      case 'search':
        return (
          <>
            <div style={{ height: 10, borderRadius: 5, border: `1px solid ${primaryHex}`, background: card }} />
            <div style={{ height: 9, borderRadius: 4, background: card }} />
            <div style={{ height: 9, borderRadius: 4, background: card }} />
            <div style={{ height: 9, borderRadius: 4, background: card }} />
          </>
        );
      case 'cart':
        return (
          <>
            <div style={{ height: 13, borderRadius: 4, background: card }} />
            <div style={{ height: 13, borderRadius: 4, background: card }} />
            <div style={{ marginTop: 'auto', height: 11, borderRadius: 5, background: primaryHex }} />
          </>
        );
      default:
        return (
          <>
            <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
              <div style={{ width: 12, height: 12, borderRadius: 99, background: `${primaryHex}33`, border: `1px solid ${primaryHex}` }} />
              <div style={{ flex: 1, height: 5, borderRadius: 9, background: line }} />
            </div>
            <div style={{ height: 12, borderRadius: 4, background: card }} />
            <div style={{ height: 12, borderRadius: 4, background: card }} />
          </>
        );
    }
  };

  return (
    <div
      style={{
        height: 62,
        borderRadius: 7,
        background: bg,
        border: '1px solid var(--glass-border)',
        padding: 5,
        display: 'flex',
        flexDirection: 'column',
        gap: 3.5,
        overflow: 'hidden'
      }}
    >
      {renderWire()}
    </div>
  );
};
