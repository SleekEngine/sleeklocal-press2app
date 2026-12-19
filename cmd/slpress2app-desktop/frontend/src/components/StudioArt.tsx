import React from 'react';
import type { Screen } from '../types';

import studioKeyboard from '../assets/studio/studio-keyboard.jpg';
import studioHeadphones from '../assets/studio/studio-headphones.jpg';
import studioPourover from '../assets/studio/studio-pourover.jpg';
import studioSling from '../assets/studio/studio-sling.jpg';
import studioHeroDesk from '../assets/studio/studio-hero-desk.jpg';
import studioFashion from '../assets/studio/studio-fashion.jpg';
import studioGrocery from '../assets/studio/studio-grocery.jpg';
import studioEditorial from '../assets/studio/studio-editorial.jpg';

export const STUDIO_PHOTOS = {
  keyboard: studioKeyboard,
  headphones: studioHeadphones,
  pourover: studioPourover,
  sling: studioSling,
  heroDesk: studioHeroDesk,
  fashion: studioFashion,
  grocery: studioGrocery,
  editorial: studioEditorial
} as const;

export function resolveHeroPhoto(starterKit?: string): string {
  switch (starterKit) {
    case 'boutique-fashion':
      return studioFashion;
    case 'grocery-quick-add':
      return studioGrocery;
    case 'restaurant-cafe':
      return studioPourover;
    case 'podcast-audio':
      return studioHeadphones;
    case 'news-magazine':
    case 'business-services':
    case 'courses-lms':
      return studioEditorial;
    default:
      return studioHeroDesk;
  }
}

export function resolveEditorialPhoto(starterKit?: string): string {
  if (starterKit === 'boutique-fashion') return studioFashion;
  if (starterKit === 'grocery-quick-add') return studioGrocery;
  return studioEditorial;
}

export function resolveProductPhoto(id: string, name: string, category: string): string | null {
  const key = `${id} ${name} ${category}`.toLowerCase();
  if (id === 'p1' || key.includes('keyboard') || key.includes('desk')) return studioKeyboard;
  if (id === 'p2' || key.includes('headphone') || key.includes('audio')) return studioHeadphones;
  if (id === 'p3' || key.includes('ceramic') || key.includes('pour') || key.includes('coffee')) return studioPourover;
  if (id === 'p4' || key.includes('sling') || key.includes('carry') || key.includes('pack')) return studioSling;
  if (
    id.startsWith('f') ||
    key.includes('trench') ||
    key.includes('merino') ||
    key.includes('tote') ||
    key.includes('trouser') ||
    key.includes('fashion') ||
    key.includes('outerwear') ||
    key.includes('knit')
  ) {
    return studioFashion;
  }
  if (
    id.startsWith('g') ||
    key.includes('avocado') ||
    key.includes('sourdough') ||
    key.includes('egg') ||
    key.includes('olive') ||
    key.includes('produce') ||
    key.includes('bakery') ||
    key.includes('dairy') ||
    key.includes('pantry')
  ) {
    return studioGrocery;
  }
  if (
    id.startsWith('n') ||
    id.startsWith('b') ||
    key.includes('membership') ||
    key.includes('sprint') ||
    key.includes('audit') ||
    key.includes('editorial')
  ) {
    return studioEditorial;
  }
  return null;
}

interface ProductArtworkProps {
  id: string;
  name: string;
  category: string;
  accent?: string;
}

/**
 * Renders pre-optimized Nano Banana 3 studio photography (173.7 KB total, lazy + async)
 * with a clean minimal SVG fallback strictly for unknown/custom product IDs.
 */
export const ProductArtwork: React.FC<ProductArtworkProps> = ({ id, name, category, accent = '#0284C7' }) => {
  const photo = resolveProductPhoto(id, name, category);
  if (photo) {
    return (
      <img
        src={photo}
        alt={name}
        loading="lazy"
        decoding="async"
        style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
      />
    );
  }

  return (
    <svg viewBox="0 0 180 112" width="100%" height="100%" preserveAspectRatio="xMidYMid slice">
      <defs>
        <linearGradient id="defBg" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#1b2029" />
          <stop offset="100%" stopColor="#101319" />
        </linearGradient>
      </defs>
      <rect width="180" height="112" fill="url(#defBg)" />
      <circle cx="90" cy="56" r="30" fill={accent} opacity="0.18" />
      <rect x="64" y="34" width="52" height="44" rx="12" fill="#232936" stroke="rgba(255,255,255,0.16)" />
      <circle cx="90" cy="56" r="11" fill={accent} opacity="0.9" />
    </svg>
  );
};

/**
 * Photographic Studio-Lit Gradient Stages + Peeking Hardware Mini-Phones for the 6 Starter Kits.
 */
export const StarterMiniPreview: React.FC<{ kitId: string }> = ({ kitId }) => {
  const stageBackgrounds: Record<string, string> = {
    'modern-shop': 'linear-gradient(145deg, #091d32 0%, #093b60 55%, #0284c7 100%)',
    'boutique-fashion': 'linear-gradient(145deg, #2b211b 0%, #5c4536 55%, #b8987b 100%)',
    'grocery-quick-add': 'linear-gradient(145deg, #07291e 0%, #0b5d44 55%, #10b981 100%)',
    'news-magazine': 'linear-gradient(145deg, #11141c 0%, #242b38 58%, #475569 100%)',
    'business-services': 'linear-gradient(145deg, #0e1a33 0%, #1c3d72 58%, #38bdf8 100%)',
    'restaurant-cafe': 'linear-gradient(145deg, #2b1810 0%, #6b351e 55%, #d97706 100%)',
    'courses-lms': 'linear-gradient(145deg, #101734 0%, #243b7a 55%, #0ea5e9 100%)',
    'directory-listings': 'linear-gradient(145deg, #0b2429 0%, #0f5662 55%, #14b8a6 100%)',
    'podcast-audio': 'linear-gradient(145deg, #171326 0%, #2f2552 55%, #38bdf8 100%)',
    'blank-canvas': 'radial-gradient(circle at 50% 62%, rgba(56, 189, 248, 0.14) 0%, rgba(15, 23, 42, 0.08) 70%)'
  };

  const bg = stageBackgrounds[kitId] || stageBackgrounds['blank-canvas'];

  const phoneShellStyle: React.CSSProperties = {
    width: 156,
    height: 114,
    borderRadius: '18px 18px 0 0',
    padding: '4px 4px 0',
    background: 'linear-gradient(145deg, #475060 0%, #161922 45%, #2b313e 100%)',
    boxShadow: '0 14px 32px rgba(0, 0, 0, 0.45), inset 0 1px 0 rgba(255, 255, 255, 0.28)',
    display: 'flex',
    flexDirection: 'column'
  };

  if (kitId === 'blank-canvas') {
    return (
      <div className="starter-stage" style={{ background: bg }}>
        <div
          style={{
            width: 146,
            height: 108,
            borderRadius: '18px 18px 0 0',
            border: '1.5px dashed var(--glass-border-strong)',
            borderBottom: 'none',
            background: 'var(--recessed-bg)',
            display: 'grid',
            placeItems: 'center'
          }}
        >
          <div
            style={{
              width: 30,
              height: 30,
              borderRadius: 999,
              border: '1px solid var(--glass-border-strong)',
              background: 'var(--glass-bg)',
              display: 'grid',
              placeItems: 'center',
              color: 'var(--text-muted)',
              fontSize: 16,
              fontWeight: 500
            }}
          >
            +
          </div>
        </div>
        <span className="starter-use-cue">Use Kit →</span>
      </div>
    );
  }

  return (
    <div className="starter-stage" style={{ background: bg }}>
      <div style={phoneShellStyle}>
        {kitId === 'modern-shop' && (
          <div
            style={{
              flex: 1,
              borderRadius: '14px 14px 0 0',
              background: '#f8fafc',
              padding: '5px 6px 4px',
              display: 'flex',
              flexDirection: 'column',
              gap: 4.5,
              color: '#0f172a',
              overflow: 'hidden'
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontSize: 7.5, fontWeight: 800 }}>Nordic Goods</span>
              <span style={{ width: 22, height: 5, borderRadius: 9, background: '#111318' }} />
              <span style={{ fontSize: 6.5, fontWeight: 700, color: '#0284c7' }}>Cart</span>
            </div>
            <div style={{ borderRadius: 7, height: 32, position: 'relative', overflow: 'hidden' }}>
              <img
                src={studioHeroDesk}
                alt="Modern Shop Hero"
                loading="lazy"
                decoding="async"
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
              />
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  background: 'linear-gradient(180deg, rgba(9,14,23,0.12), rgba(9,14,23,0.75))',
                  padding: '4px 6px',
                  display: 'flex',
                  flexDirection: 'column',
                  justifyContent: 'flex-end',
                  color: '#fff'
                }}
              >
                <div style={{ fontSize: 7, fontWeight: 700, lineHeight: 1.1 }}>Everyday Calm</div>
              </div>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 4.5, flex: 1 }}>
              <div style={{ borderRadius: 6, background: '#fff', border: '1px solid #e2e8f0', overflow: 'hidden', display: 'flex', flexDirection: 'column' }}>
                <img
                  src={studioKeyboard}
                  alt="Keyboard"
                  loading="lazy"
                  decoding="async"
                  style={{ width: '100%', height: 28, objectFit: 'cover', display: 'block' }}
                />
                <div style={{ padding: '2.5px 4px', display: 'flex', justifyContent: 'space-between', fontSize: 6, fontWeight: 700 }}>
                  <span>Keyboard</span>
                  <span style={{ color: '#0284c7' }}>$129</span>
                </div>
              </div>
              <div style={{ borderRadius: 6, background: '#fff', border: '1px solid #e2e8f0', overflow: 'hidden', display: 'flex', flexDirection: 'column' }}>
                <img
                  src={studioHeadphones}
                  alt="Headphones"
                  loading="lazy"
                  decoding="async"
                  style={{ width: '100%', height: 28, objectFit: 'cover', display: 'block' }}
                />
                <div style={{ padding: '2.5px 4px', display: 'flex', justifyContent: 'space-between', fontSize: 6, fontWeight: 700 }}>
                  <span>Audio</span>
                  <span style={{ color: '#0284c7' }}>$189</span>
                </div>
              </div>
            </div>
          </div>
        )}

        {kitId === 'boutique-fashion' && (
          <div
            style={{
              flex: 1,
              borderRadius: '14px 14px 0 0',
              background: '#faf6f0',
              padding: '5px 6px 4px',
              display: 'flex',
              flexDirection: 'column',
              gap: 4.5,
              color: '#231d19',
              overflow: 'hidden'
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontFamily: 'Georgia, serif', fontSize: 7.5, fontWeight: 700, letterSpacing: '0.07em' }}>
                ATELIER NORD
              </span>
              <span style={{ fontSize: 6.5, color: '#7c624f', fontWeight: 600 }}>Lookbook</span>
            </div>
            <div style={{ flex: 1, borderRadius: 8, position: 'relative', overflow: 'hidden' }}>
              <img
                src={studioFashion}
                alt="Boutique Fashion"
                loading="lazy"
                decoding="async"
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
              />
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  background: 'linear-gradient(180deg, rgba(24,18,14,0.08) 25%, rgba(24,18,14,0.78) 100%)',
                  padding: 6,
                  display: 'flex',
                  flexDirection: 'column',
                  justifyContent: 'flex-end',
                  color: '#fff'
                }}
              >
                <span style={{ fontSize: 5.5, letterSpacing: '0.08em', opacity: 0.85 }}>AUTUMN CAPSULE</span>
                <div style={{ fontFamily: 'Georgia, serif', fontSize: 8.5, fontWeight: 700 }}>Linen Trench · $168</div>
              </div>
            </div>
          </div>
        )}

        {kitId === 'grocery-quick-add' && (
          <div
            style={{
              flex: 1,
              borderRadius: '14px 14px 0 0',
              background: '#ffffff',
              padding: '5px 6px 4px',
              display: 'flex',
              flexDirection: 'column',
              gap: 4.5,
              color: '#0f172a',
              overflow: 'hidden'
            }}
          >
            <div style={{ display: 'flex', gap: 3 }}>
              <span style={{ padding: '1.5px 6px', borderRadius: 99, background: '#10b981', color: '#fff', fontSize: 6, fontWeight: 700 }}>
                Fresh
              </span>
              <span style={{ padding: '1.5px 6px', borderRadius: 99, background: '#f1f5f9', color: '#475569', fontSize: 6, fontWeight: 600 }}>
                Bakery
              </span>
              <span style={{ padding: '1.5px 6px', borderRadius: 99, background: '#f1f5f9', color: '#475569', fontSize: 6, fontWeight: 600 }}>
                25m
              </span>
            </div>
            <div style={{ height: 42, borderRadius: 7, overflow: 'hidden', position: 'relative' }}>
              <img
                src={studioGrocery}
                alt="Fresh Market"
                loading="lazy"
                decoding="async"
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
              />
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  background: 'linear-gradient(180deg, transparent 35%, rgba(6,24,16,0.75) 100%)',
                  padding: '4px 6px',
                  display: 'flex',
                  alignItems: 'flex-end',
                  justifyContent: 'space-between',
                  color: '#fff',
                  fontSize: 6.5,
                  fontWeight: 700
                }}
              >
                <span>Organic Produce</span>
                <span>$4.99</span>
              </div>
            </div>
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                padding: '3.5px 5px',
                borderRadius: 6,
                background: '#f8fafc',
                border: '1px solid #edf2f7',
                fontSize: 6.5,
                fontWeight: 600
              }}
            >
              <span>Sourdough Loaf</span>
              <span style={{ color: '#059669', fontWeight: 700 }}>$6.50 +</span>
            </div>
          </div>
        )}

        {kitId === 'news-magazine' && (
          <div
            style={{
              flex: 1,
              borderRadius: '14px 14px 0 0',
              background: '#ffffff',
              padding: '5px 6px 4px',
              display: 'flex',
              flexDirection: 'column',
              gap: 4.5,
              color: '#111318',
              overflow: 'hidden'
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', borderBottom: '1px solid #e2e8f0', paddingBottom: 2 }}>
              <span style={{ fontFamily: 'Georgia, serif', fontSize: 8.5, fontWeight: 700 }}>Signal Daily</span>
              <span style={{ fontSize: 5.8, color: '#0284c7', fontWeight: 700 }}>TTS · Offline</span>
            </div>
            <div style={{ flex: 1, borderRadius: 7, position: 'relative', overflow: 'hidden' }}>
              <img
                src={studioEditorial}
                alt="Editorial Lead"
                loading="lazy"
                decoding="async"
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
              />
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  background: 'linear-gradient(180deg, rgba(10,14,22,0.12) 20%, rgba(10,14,22,0.85) 100%)',
                  padding: 6,
                  display: 'flex',
                  flexDirection: 'column',
                  justifyContent: 'flex-end',
                  color: '#fff'
                }}
              >
                <span style={{ fontSize: 5.5, color: '#38bdf8', fontWeight: 700 }}>TECH · 5 MIN</span>
                <div style={{ fontFamily: 'Georgia, serif', fontSize: 7.5, fontWeight: 700, lineHeight: 1.2 }}>
                  Publishers Go Native
                </div>
              </div>
            </div>
          </div>
        )}

        {kitId === 'business-services' && (
          <div
            style={{
              flex: 1,
              borderRadius: '14px 14px 0 0',
              background: '#ffffff',
              padding: '5px 6px 4px',
              display: 'flex',
              flexDirection: 'column',
              gap: 4.5,
              color: '#0f172a',
              overflow: 'hidden'
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontSize: 7.5, fontWeight: 800 }}>Harbor Studio</span>
              <span style={{ padding: '1.5px 6px', borderRadius: 99, background: '#e0f2fe', color: '#0369a1', fontSize: 6, fontWeight: 700 }}>
                Book Call
              </span>
            </div>
            <div style={{ height: 42, borderRadius: 7, overflow: 'hidden', position: 'relative' }}>
              <img
                src={studioEditorial}
                alt="Studio Workspace"
                loading="lazy"
                decoding="async"
                style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
              />
              <div
                style={{
                  position: 'absolute',
                  inset: 0,
                  background: 'linear-gradient(180deg, transparent 25%, rgba(14,26,51,0.82) 100%)',
                  padding: '4px 6px',
                  display: 'flex',
                  alignItems: 'flex-end',
                  color: '#fff',
                  fontSize: 6.5,
                  fontWeight: 700
                }}
              >
                Client Portal &amp; Sprints
              </div>
            </div>
            <div style={{ borderRadius: 6, padding: '3.5px 5px', background: '#f8fafc', border: '1px solid #e2e8f0', display: 'flex', justifyContent: 'space-between', fontSize: 6.5, fontWeight: 700 }}>
              <span>UX Sprint</span>
              <span style={{ color: '#0284c7' }}>$490</span>
            </div>
          </div>
        )}

        {kitId === 'restaurant-cafe' && (
          <div style={{ flex: 1, borderRadius: '14px 14px 0 0', background: '#fffaf5', padding: '5px 6px 4px', display: 'flex', flexDirection: 'column', gap: 4, color: '#1c1917', overflow: 'hidden' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontSize: 7.5, fontWeight: 800 }}>Hearth Cafe</span>
              <span style={{ padding: '1.5px 5px', borderRadius: 99, background: '#fef3c7', color: '#b45309', fontSize: 5.8, fontWeight: 700 }}>15m Pickup</span>
            </div>
            <div style={{ height: 42, borderRadius: 7, overflow: 'hidden', position: 'relative' }}>
              <img src={studioPourover} alt="Cafe Pour Over" loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 35%', display: 'block' }} />
              <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, transparent 25%, rgba(28,15,8,0.82) 100%)', padding: '4px 6px', display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', color: '#fff', fontSize: 6.5, fontWeight: 700 }}>
                <span>Single Origin</span>
                <span>$5.50 +</span>
              </div>
            </div>
            <div style={{ display: 'flex', gap: 3 }}>
              <span style={{ padding: '1.5px 5px', borderRadius: 99, background: '#d97706', color: '#fff', fontSize: 5.8, fontWeight: 700 }}>Coffee</span>
              <span style={{ padding: '1.5px 5px', borderRadius: 99, background: '#f5f5f4', color: '#57534e', fontSize: 5.8, fontWeight: 600 }}>Brunch</span>
              <span style={{ padding: '1.5px 5px', borderRadius: 99, background: '#f5f5f4', color: '#57534e', fontSize: 5.8, fontWeight: 600 }}>Notes</span>
            </div>
          </div>
        )}

        {kitId === 'courses-lms' && (
          <div style={{ flex: 1, borderRadius: '14px 14px 0 0', background: '#f8fafc', padding: '5px 6px 4px', display: 'flex', flexDirection: 'column', gap: 4, color: '#0f172a', overflow: 'hidden' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontSize: 7.5, fontWeight: 800 }}>Academy LMS</span>
              <span style={{ fontSize: 6, color: '#0284c7', fontWeight: 700 }}>68% Done</span>
            </div>
            <div style={{ height: 4, borderRadius: 99, background: '#e2e8f0', overflow: 'hidden' }}>
              <div style={{ width: '68%', height: '100%', background: '#0284c7', borderRadius: 99 }} />
            </div>
            <div style={{ height: 38, borderRadius: 7, overflow: 'hidden', position: 'relative' }}>
              <img src={studioEditorial} alt="Course Module" loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'center 25%', display: 'block' }} />
              <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(15,23,42,0.15), rgba(15,23,42,0.82))', padding: '4px 6px', display: 'flex', alignItems: 'flex-end', color: '#fff', fontSize: 6.5, fontWeight: 700 }}>
                Module 4 · Offline + TTS
              </div>
            </div>
            <div style={{ borderRadius: 5, padding: '2.5px 5px', background: '#fff', border: '1px solid #e2e8f0', display: 'flex', justifyContent: 'space-between', fontSize: 6, fontWeight: 600 }}>
              <span>14 / 20 Lessons</span>
              <span style={{ color: '#0284c7' }}>Resume</span>
            </div>
          </div>
        )}

        {kitId === 'directory-listings' && (
          <div style={{ flex: 1, borderRadius: '14px 14px 0 0', background: '#ffffff', padding: '5px 6px 4px', display: 'flex', flexDirection: 'column', gap: 4, color: '#0f172a', overflow: 'hidden' }}>
            <div style={{ borderRadius: 6, padding: '2.5px 5px', background: '#f1f5f9', border: '1px solid #cbd5e1', fontSize: 6, color: '#64748b' }}>
              Search studios, spaces...
            </div>
            <div style={{ height: 40, borderRadius: 7, overflow: 'hidden', position: 'relative' }}>
              <img src={studioHeroDesk} alt="Directory Space" loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', objectPosition: 'right center', display: 'block' }} />
              <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, transparent 25%, rgba(11,36,41,0.84) 100%)', padding: '4px 6px', display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', color: '#fff', fontSize: 6.3, fontWeight: 700 }}>
                <span>Northside Loft</span>
                <span style={{ color: '#5eead4' }}>4.9 ★</span>
              </div>
            </div>
            <div style={{ display: 'flex', gap: 3 }}>
              <span style={{ padding: '1.5px 5px', borderRadius: 99, background: '#0d9488', color: '#fff', fontSize: 5.8, fontWeight: 700 }}>Custom Fields</span>
              <span style={{ padding: '1.5px 5px', borderRadius: 99, background: '#f1f5f9', color: '#475569', fontSize: 5.8, fontWeight: 600 }}>Inquire</span>
            </div>
          </div>
        )}

        {kitId === 'podcast-audio' && (
          <div style={{ flex: 1, borderRadius: '14px 14px 0 0', background: '#0f1118', padding: '5px 6px 4px', display: 'flex', flexDirection: 'column', gap: 4, color: '#f8fafc', overflow: 'hidden' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontSize: 7.5, fontWeight: 800 }}>Calm Audio</span>
              <span style={{ fontSize: 5.8, color: '#38bdf8', fontWeight: 700 }}>Audio</span>
            </div>
            <div style={{ height: 40, borderRadius: 7, overflow: 'hidden', position: 'relative' }}>
              <img src={studioHeadphones} alt="Podcast Show" loading="lazy" decoding="async" style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }} />
              <div style={{ position: 'absolute', inset: 0, background: 'linear-gradient(180deg, rgba(15,17,24,0.12), rgba(15,17,24,0.88))', padding: '4px 6px', display: 'flex', alignItems: 'flex-end', color: '#fff', fontSize: 6.4, fontWeight: 700 }}>
                Ep. 48 · Calm Software
              </div>
            </div>
            <div style={{ borderRadius: 6, padding: '3px 5px', background: 'rgba(56,189,248,0.16)', border: '1px solid rgba(56,189,248,0.32)', display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: 6, fontWeight: 700, color: '#7dd3fc' }}>
              <span>▶ 18:24 / 42:00</span>
              <span>1.25×</span>
            </div>
          </div>
        )}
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
