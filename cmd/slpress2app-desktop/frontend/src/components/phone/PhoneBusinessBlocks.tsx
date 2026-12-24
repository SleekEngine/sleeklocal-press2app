import React, { useState } from 'react';
import {
  Calendar,
  Check,
  ChevronRight,
  Clock,
  FileText,
  Heart,
  Lock,
  MapPin,
  Navigation,
  Phone,
  RotateCcw,
  ShieldCheck,
  SlidersHorizontal,
  Trash2
} from 'lucide-react';
import type { Block } from '../../types';
import { resolveCanvasImageUrl, STUDIO_PHOTOS } from '../../utils/studioPhotos';
import { buildAccentFill, contrastRatio, deriveDarkHex, pickContrastInk } from '../../utils/themeColor';
import { NavGlyph } from '../design/NavIconPicker';
import type { PhoneBlockRenderContext } from './phoneTypes';

function safeInkOnWhite(hex: string): string {
  if (/^#[0-9a-fA-F]{6}$/.test(hex) && contrastRatio(hex, '#FFFFFF') >= 4.8) {
    return hex;
  }
  const r = parseInt(hex.slice(1, 3), 16) || 0;
  const g = parseInt(hex.slice(3, 5), 16) || 0;
  const b = parseInt(hex.slice(5, 7), 16) || 0;
  if (g > r && g >= b) return '#065F46';
  return '#0F172A';
}

function safeDarkModeAccent(rawHex: string, fallbackDarkAccent: string): string {
  const hex = /^#[0-9a-fA-F]{6}$/.test(rawHex) ? rawHex : fallbackDarkAccent;
  if (contrastRatio(hex, '#141925') >= 6.0) return hex;
  const lifted = deriveDarkHex(hex);
  if (contrastRatio(lifted, '#141925') >= 6.0) return lifted;
  // Blend lifted color slightly toward #FFFFFF until contrast on dark surface >= 6.0
  const base = /^#[0-9a-fA-F]{6}$/.test(lifted) ? lifted : fallbackDarkAccent;
  const r = parseInt(base.slice(1, 3), 16) || 148;
  const g = parseInt(base.slice(3, 5), 16) || 163;
  const b = parseInt(base.slice(5, 7), 16) || 184;
  for (const t of [0.22, 0.36, 0.5, 0.65]) {
    const nr = Math.round(r + (255 - r) * t);
    const ng = Math.round(g + (255 - g) * t);
    const nb = Math.round(b + (255 - b) * t);
    const cand = `#${nr.toString(16).padStart(2, '0')}${ng.toString(16).padStart(2, '0')}${nb.toString(16).padStart(2, '0')}`;
    if (contrastRatio(cand, '#141925') >= 6.0) return cand;
  }
  return fallbackDarkAccent;
}

function computeLocalOpenStatus(hours: Array<{ day?: string; time?: string }>, fallbackOpen: boolean): { isOpen: boolean; label: string } {
  if (!Array.isArray(hours) || hours.length === 0) {
    return { isOpen: fallbackOpen, label: fallbackOpen ? 'Open Now' : 'Closed' };
  }
  const now = new Date();
  const dayNames = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat'];
  const todayIdx = now.getDay();
  const nowMins = now.getHours() * 60 + now.getMinutes();
  const parseTime = (t: string): number | null => {
    const m = t.trim().match(/^(\d{1,2})(?::(\d{2}))?\s*(am|pm)?$/i);
    if (!m) return null;
    let hr = parseInt(m[1], 10);
    const mn = m[2] ? parseInt(m[2], 10) : 0;
    const ap = (m[3] || '').toLowerCase();
    if (ap === 'pm' && hr < 12) hr += 12;
    if (ap === 'am' && hr === 12) hr = 0;
    return hr * 60 + mn;
  };
  const dayMatches = (dayStr: string): boolean => {
    const low = dayStr.toLowerCase();
    if (low.includes('daily') || low.includes('every') || low.includes('24')) return true;
    const range = low.match(/(sun|mon|tue|wed|thu|fri|sat)[a-z]*\s*[-–to]+\s*(sun|mon|tue|wed|thu|fri|sat)/i);
    if (range) {
      const a = dayNames.indexOf(range[1].slice(0, 3).toLowerCase());
      const b = dayNames.indexOf(range[2].slice(0, 3).toLowerCase());
      if (a >= 0 && b >= 0) {
        return a <= b ? todayIdx >= a && todayIdx <= b : todayIdx >= a || todayIdx <= b;
      }
    }
    return low.includes(dayNames[todayIdx]);
  };
  for (const row of hours) {
    if (!row.day || !row.time || !dayMatches(row.day)) continue;
    const lowTime = row.time.toLowerCase();
    if (lowTime.includes('closed')) return { isOpen: false, label: 'Closed Today' };
    if (lowTime.includes('24')) return { isOpen: true, label: 'Open 24 Hours' };
    const parts = row.time.split(/[-–]/);
    if (parts.length === 2) {
      const start = parseTime(parts[0]);
      const end = parseTime(parts[1]);
      if (start !== null && end !== null) {
        const openNow = end >= start ? nowMins >= start && nowMins < end : nowMins >= start || nowMins < end;
        return { isOpen: openNow, label: openNow ? 'Open Now' : 'Closed Now' };
      }
    }
  }
  return { isOpen: fallbackOpen, label: fallbackOpen ? 'Open Now' : 'Closed' };
}

interface InteractiveBookingProps {
  block: Block;
  accent: string;
  accentBg: string;
  accentInk: string;
  radiusPx: number;
  cardBg: string;
  subtleBg: string;
  borderCol: string;
  mutedText: string;
  headingFont: string;
  playMode: boolean;
  isCompact360: boolean;
  notify: (msg: string) => void;
}

const StudioBookingSlotsCard: React.FC<InteractiveBookingProps> = ({
  block,
  accent,
  accentBg,
  accentInk,
  radiusPx,
  cardBg,
  subtleBg,
  borderCol,
  mutedText,
  headingFont,
  playMode,
  isCompact360,
  notify
}) => {
  const props = (block.props || {}) as Record<string, unknown>;
  const dates = Array.isArray(props.dates) && (props.dates as unknown[]).length > 0
    ? (props.dates as unknown[]).map(String)
    : ['Today', 'Tomorrow', 'Thu 14', 'Fri 15', 'Sat 16'];
  const slots = Array.isArray(props.slots) && (props.slots as unknown[]).length > 0
    ? (props.slots as unknown[]).map(String)
    : ['9:30 AM', '11:00 AM', '1:30 PM', '3:00 PM', '4:30 PM'];
  const [selectedDate, setSelectedDate] = useState(0);
  const [selectedSlot, setSelectedSlot] = useState(0);
  const [guestName, setGuestName] = useState('');
  const [guestEmail, setGuestEmail] = useState('');
  const [guestNotes, setGuestNotes] = useState('');
  const [bookingError, setBookingError] = useState('');
  const [confirmed, setConfirmed] = useState(false);

  const safeDate = dates[Math.min(selectedDate, dates.length - 1)] || dates[0];
  const safeSlot = slots[Math.min(selectedSlot, slots.length - 1)] || slots[0];
  const bookingUrl = typeof props.booking_url === 'string' ? props.booking_url.trim() : '';
  const hasBookingLink = /^https?:\/\//i.test(bookingUrl);
  const serviceLabel = typeof props.service_label === 'string' ? props.service_label : '';
  const subtitle = typeof props.subtitle === 'string' ? props.subtitle : '';
  const buttonLabel = typeof props.button_label === 'string' ? props.button_label : 'Request Appointment';

  const handleConfirmBooking = (e: React.MouseEvent) => {
    if (!playMode) return;
    e.stopPropagation();
    const cleanName = guestName.trim();
    const cleanEmail = guestEmail.trim();
    if (!cleanName || !cleanEmail) {
      setBookingError('Enter your name and email to request this slot.');
      return;
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(cleanEmail)) {
      setBookingError('Enter a valid email address.');
      return;
    }
    setBookingError('');
    setConfirmed(true);
    notify(`Booking request sent for ${safeDate} at ${safeSlot}.`);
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
        padding: 11,
        display: 'flex',
        flexDirection: 'column',
        gap: 8
      }}
    >
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 6 }}>
        <div style={{ minWidth: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 5, flexWrap: 'wrap' }}>
            <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
            <span
              style={{
                fontSize: 8.5,
                fontWeight: 700,
                padding: '1.5px 6px',
                borderRadius: 999,
                background: hasBookingLink ? 'rgba(5,150,105,0.14)' : subtleBg,
                color: hasBookingLink ? '#059669' : mutedText,
                border: `1px solid ${hasBookingLink ? 'rgba(5,150,105,0.3)' : borderCol}`
              }}
            >
              {hasBookingLink ? 'Instant Booking Link' : 'Booking Request'}
            </span>
          </div>
          {subtitle && <div style={{ fontSize: 10, color: mutedText, marginTop: 2 }}>{subtitle}</div>}
        </div>
        {serviceLabel && (
          <span
            style={{
              fontSize: 9.5,
              fontWeight: 700,
              padding: '3px 7px',
              borderRadius: 999,
              background: `${accent}18`,
              color: accent,
              flexShrink: 0,
              display: 'inline-flex',
              alignItems: 'center',
              gap: 3
            }}
          >
            <Calendar size={10} />
            <span>{serviceLabel}</span>
          </span>
        )}
      </div>

      <div style={{ display: 'flex', gap: 5, overflowX: 'auto', paddingBottom: 2 }}>
        {dates.map((d, idx) => {
          const on = idx === Math.min(selectedDate, dates.length - 1);
          return (
            <button
              key={`${d}-${idx}`}
              type="button"
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setSelectedDate(idx);
                setConfirmed(false);
              }}
              style={{
                border: `1px solid ${on ? accent : borderCol}`,
                background: on ? accent : subtleBg,
                color: on ? pickContrastInk(accent) : 'inherit',
                borderRadius: 999,
                padding: '4px 9px',
                fontSize: 10,
                fontWeight: 700,
                cursor: playMode ? 'pointer' : 'default',
                flexShrink: 0
              }}
            >
              {d}
            </button>
          );
        })}
      </div>

      <div style={{ display: 'grid', gridTemplateColumns: slots.length === 4 ? 'repeat(2, minmax(0, 1fr))' : 'repeat(3, minmax(0, 1fr))', gap: 5 }}>
        {slots.map((slot, idx) => {
          const on = idx === Math.min(selectedSlot, slots.length - 1);
          return (
            <button
              key={`${slot}-${idx}`}
              type="button"
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                setSelectedSlot(idx);
                setConfirmed(false);
              }}
              style={{
                border: `1px solid ${on ? accent : borderCol}`,
                background: on ? `${accent}18` : subtleBg,
                color: on ? accent : 'inherit',
                borderRadius: 8,
                padding: '5px 4px',
                fontSize: 10,
                fontWeight: 700,
                fontVariantNumeric: 'tabular-nums',
                cursor: playMode ? 'pointer' : 'default'
              }}
            >
              {slot}
            </button>
          );
        })}
      </div>

      {!hasBookingLink && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
          <div
            style={{
              display: 'grid',
              gridTemplateColumns: isCompact360 ? '1fr' : '1fr 1fr',
              gap: 5
            }}
          >
            <input
              type="text"
              readOnly={!playMode}
              aria-label="Your name"
              placeholder="Your name"
              value={guestName}
              onChange={(e) => {
                setGuestName(e.target.value);
                if (bookingError) setBookingError('');
                if (confirmed) setConfirmed(false);
              }}
              style={{
                width: '100%',
                minWidth: 0,
                boxSizing: 'border-box',
                padding: '6px 8px',
                borderRadius: 7,
                border: `1px solid ${bookingError && !guestName.trim() ? '#ef4444' : borderCol}`,
                background: subtleBg,
                color: 'inherit',
                fontSize: 10.5,
                outline: 'none'
              }}
            />
            <input
              type="email"
              readOnly={!playMode}
              aria-label="Your email"
              placeholder="Email address"
              value={guestEmail}
              onChange={(e) => {
                setGuestEmail(e.target.value);
                if (bookingError) setBookingError('');
                if (confirmed) setConfirmed(false);
              }}
              style={{
                width: '100%',
                minWidth: 0,
                boxSizing: 'border-box',
                padding: '6px 8px',
                borderRadius: 7,
                border: `1px solid ${bookingError && !guestEmail.trim() ? '#ef4444' : borderCol}`,
                background: subtleBg,
                color: 'inherit',
                fontSize: 10.5,
                outline: 'none'
              }}
            />
          </div>
          {playMode && (
            <input
              type="text"
              aria-label="Notes (optional)"
              placeholder="Notes or special requests (optional)"
              value={guestNotes}
              onChange={(e) => setGuestNotes(e.target.value)}
              style={{
                width: '100%',
                boxSizing: 'border-box',
                padding: '6px 8px',
                borderRadius: 7,
                border: `1px solid ${borderCol}`,
                background: subtleBg,
                color: 'inherit',
                fontSize: 10.5,
                outline: 'none'
              }}
            />
          )}
          {bookingError && (
            <div style={{ fontSize: 9.8, color: '#ef4444', fontWeight: 600 }}>{bookingError}</div>
          )}
        </div>
      )}

      <button
        type="button"
        onClick={handleConfirmBooking}
        style={{
          border: 'none',
          background: confirmed ? '#059669' : accentBg,
          color: confirmed ? '#ffffff' : accentInk,
          borderRadius: Math.max(7, radiusPx - 3),
          padding: '8px 10px',
          fontSize: 11,
          fontWeight: 700,
          display: 'inline-flex',
          alignItems: 'center',
          justifyContent: 'center',
          gap: 5,
          cursor: playMode ? 'pointer' : 'default',
          transition: 'background-color 0.18s ease'
        }}
      >
        {confirmed ? (
          <>
            <Check size={12.5} strokeWidth={3} />
            <span>Request Sent · {safeDate} {safeSlot}</span>
          </>
        ) : (
          <span>{buttonLabel} · {safeSlot}</span>
        )}
      </button>

      {confirmed && playMode && (
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 6,
            padding: '6px 8px',
            borderRadius: 8,
            background: 'rgba(5, 150, 105, 0.12)',
            border: '1px solid rgba(5, 150, 105, 0.3)',
            fontSize: 9.8,
            color: '#059669',
            fontWeight: 600
          }}
        >
          <span>Confirmed for {guestName.trim() || 'Guest'} · {safeDate}, {safeSlot}</span>
          <button
            type="button"
            onClick={(e) => {
              e.stopPropagation();
              setConfirmed(false);
            }}
            style={{
              border: 'none',
              background: 'transparent',
              color: '#059669',
              fontSize: 9.5,
              fontWeight: 700,
              textDecoration: 'underline',
              cursor: 'pointer',
              padding: 0,
              flexShrink: 0
            }}
          >
            Change
          </button>
        </div>
      )}
    </div>
  );
};

export function renderBusinessBlock(block: Block, ctx: PhoneBlockRenderContext): React.ReactNode | undefined {
  const {
    project,
    playMode,
    phoneDark,
    radiusPx,
    cardBg,
    subtleBg,
    borderCol,
    mutedText,
    headingFont,
    triggerAction,
    notify
  } = ctx;

  const fill = buildAccentFill(project.theme, phoneDark, block.accent);
  const accent = fill.solidHex;
  const blockAccentBg = fill.background;
  const blockAccentInk = fill.ink;
  const props = (block.props || {}) as Record<string, unknown>;

  switch (block.type) {
    case 'pricing_tiers': {
      const subtitle = typeof props.subtitle === 'string' ? props.subtitle : '';
      const tiers = Array.isArray(props.tiers)
        ? (props.tiers as Array<{
            name?: string;
            price?: string;
            compare_price?: string;
            cycle?: string;
            badge?: string;
            featured?: boolean;
            features?: string[];
            cta_label?: string;
            cta_target?: string;
          }>)
        : [
            {
              name: 'Essential',
              price: '$29',
              compare_price: '$39',
              cycle: '/mo',
              badge: 'STARTER',
              featured: false,
              features: ['Core app access', 'Instant booking'],
              cta_label: 'Choose Plan'
            },
            {
              name: 'Pro All-Access',
              price: '$59',
              compare_price: '$79',
              cycle: '/mo',
              badge: 'MOST POPULAR',
              featured: true,
              features: ['Unlimited sessions', 'Priority perks'],
              cta_label: 'Join Pro'
            }
          ];
      return (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
          <div>
            <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
            {subtitle && <div style={{ fontSize: 10, color: mutedText, marginTop: 2 }}>{subtitle}</div>}
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
            {tiers.map((tier, idx) => {
              const isFeat = Boolean(tier.featured);
              const feats = Array.isArray(tier.features) ? tier.features : [];
              return (
                <div
                  key={idx}
                  style={{
                    background: cardBg,
                    border: `${isFeat ? 1.5 : 1}px solid ${isFeat ? accent : borderCol}`,
                    borderRadius: radiusPx,
                    padding: 10,
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 6
                  }}
                >
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
                    <span style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{tier.name || 'Plan'}</span>
                    {tier.badge && (
                      <span
                        style={{
                          fontSize: 8.5,
                          fontWeight: 800,
                          letterSpacing: '0.04em',
                          padding: '2px 7px',
                          borderRadius: 999,
                          background: isFeat ? blockAccentBg : subtleBg,
                          color: isFeat ? blockAccentInk : accent
                        }}
                      >
                        {tier.badge}
                      </span>
                    )}
                  </div>
                  <div style={{ display: 'flex', alignItems: 'baseline', gap: 5 }}>
                    <span style={{ fontSize: 19, fontWeight: 800, fontVariantNumeric: 'tabular-nums' }}>{tier.price || '$0'}</span>
                    {tier.compare_price && tier.compare_price.trim() !== '' && (
                      <span style={{ fontSize: 11.5, color: mutedText, textDecoration: 'line-through', fontVariantNumeric: 'tabular-nums' }}>
                        {tier.compare_price}
                      </span>
                    )}
                    {tier.cycle && <span style={{ fontSize: 10.5, color: mutedText }}>{tier.cycle}</span>}
                  </div>
                  {feats.length > 0 && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
                      {feats.map((f, fIdx) => (
                        <div key={fIdx} style={{ display: 'flex', alignItems: 'center', gap: 5, fontSize: 10.5 }}>
                          <Check size={11} color={accent} style={{ flexShrink: 0 }} />
                          <span>{f}</span>
                        </div>
                      ))}
                    </div>
                  )}
                  <button
                    type="button"
                    onClick={(e) => {
                      if (!playMode) return;
                      e.stopPropagation();
                      const tgt = (tier.cta_target || '').trim();
                      if (tgt && project.screens.some((s) => s.id === tgt)) {
                        ctx.onSelectScreen(tgt);
                      } else if (block.action?.type && block.action.type !== 'none') {
                        triggerAction(block);
                      } else {
                        notify(`Selected "${tier.name || 'Plan'}" (${tier.price || ''}).`);
                      }
                    }}
                    style={{
                      marginTop: 2,
                      textAlign: 'center',
                      padding: '6px 10px',
                      borderRadius: Math.max(7, radiusPx - 3),
                      background: isFeat ? blockAccentBg : 'transparent',
                      color: isFeat ? blockAccentInk : accent,
                      border: isFeat ? 'none' : `1px solid ${accent}`,
                      fontSize: 11,
                      fontWeight: 700,
                      cursor: playMode ? 'pointer' : 'default'
                    }}
                  >
                    {tier.cta_label || 'Select Plan'}
                  </button>
                </div>
              );
            })}
          </div>
        </div>
      );
    }

    case 'booking_slots':
      return (
        <StudioBookingSlotsCard
          block={block}
          accent={accent}
          accentBg={blockAccentBg}
          accentInk={blockAccentInk}
          radiusPx={radiusPx}
          cardBg={cardBg}
          subtleBg={subtleBg}
          borderCol={borderCol}
          mutedText={mutedText}
          headingFont={headingFont}
          playMode={playMode}
          isCompact360={ctx.isCompact360}
          notify={notify}
        />
      );

    case 'team_grid': {
      const layout = props.layout === 'scroll' ? 'scroll' : 'grid';
      const subtitle = typeof props.subtitle === 'string' ? props.subtitle.trim() : '';
      const members = Array.isArray(props.members)
        ? (props.members as Array<{
            name?: string;
            role?: string;
            meta?: string;
            photo?: string;
            image_url?: string;
            initials?: string;
          }>)
        : [
            { name: 'Dr. Elena Vance', role: 'Lead Specialist', meta: '4.9★ · 12 yrs', initials: 'EV' },
            { name: 'Marcus Thorne', role: 'Senior Director', meta: '4.9★ · 9 yrs', initials: 'MT' }
          ];
      return (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
          <div>
            <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
            {subtitle && <div style={{ fontSize: 10, color: mutedText, marginTop: 2 }}>{subtitle}</div>}
          </div>
          <div
            style={
              layout === 'scroll'
                ? { display: 'flex', gap: 7, overflowX: 'auto', paddingBottom: 2 }
                : { display: 'grid', gridTemplateColumns: ctx.isWideViewport ? 'repeat(3, 1fr)' : '1fr 1fr', gap: 7 }
            }
          >
            {members.map((m, idx) => {
              const name = m.name || 'Specialist';
              const init =
                m.initials ||
                name
                  .split(/\s+/)
                  .map((w) => w[0] || '')
                  .join('')
                  .slice(0, 2)
                  .toUpperCase();
              const imgSrc =
                m.image_url || m.photo ? resolveCanvasImageUrl(m.image_url, m.photo, ctx.projectMediaMap) : '';
              return (
                <div
                  key={idx}
                  style={{
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    borderRadius: radiusPx,
                    padding: 9,
                    display: 'flex',
                    flexDirection: 'column',
                    alignItems: 'center',
                    textAlign: 'center',
                    gap: 5,
                    minWidth: layout === 'scroll' ? 124 : undefined,
                    flexShrink: layout === 'scroll' ? 0 : undefined
                  }}
                >
                  {imgSrc ? (
                    <img
                      src={imgSrc}
                      alt={name}
                      loading="lazy"
                      decoding="async"
                      style={{ width: 42, height: 42, borderRadius: 999, objectFit: 'cover', display: 'block' }}
                    />
                  ) : (
                    <div
                      style={{
                        width: 40,
                        height: 40,
                        borderRadius: 999,
                        background: blockAccentBg,
                        color: blockAccentInk,
                        display: 'grid',
                        placeItems: 'center',
                        fontSize: 12.5,
                        fontWeight: 800
                      }}
                    >
                      {init}
                    </div>
                  )}
                  <div style={{ fontWeight: 700, fontSize: 11.5, lineHeight: 1.2 }}>{name}</div>
                  {m.role && <div style={{ fontSize: 9.8, color: mutedText, lineHeight: 1.2 }}>{m.role}</div>}
                  {m.meta && <div style={{ fontSize: 9.5, fontWeight: 700, color: accent }}>{m.meta}</div>}
                </div>
              );
            })}
          </div>
        </div>
      );
    }

    case 'location_hours': {
      const address = typeof props.address === 'string' ? props.address : '420 Market St, Suite 300';
      const phone = typeof props.phone === 'string' ? props.phone : '';
      const hours = Array.isArray(props.hours)
        ? (props.hours as Array<{ day?: string; time?: string }>)
        : [
            { day: 'Mon – Fri', time: '8:30 AM – 7:00 PM' },
            { day: 'Saturday', time: '9:00 AM – 5:00 PM' }
          ];
      const liveStatus = computeLocalOpenStatus(hours, props.is_open !== false);
      const isOpen = liveStatus.isOpen;
      const statusLabel = typeof props.status_label === 'string' && props.status_label.trim() ? props.status_label : liveStatus.label;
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
          {/* Stylized Map Preview Header */}
          <div
            style={{
              height: 76,
              position: 'relative',
              background: phoneDark
                ? `radial-gradient(circle at 50% 48%, ${accent}30 0%, #131b2c 72%)`
                : `radial-gradient(circle at 50% 48%, ${accent}22 0%, #eef2f7 72%)`,
              backgroundImage: phoneDark
                ? `linear-gradient(to right, rgba(255,255,255,0.05) 1px, transparent 1px), linear-gradient(to bottom, rgba(255,255,255,0.05) 1px, transparent 1px)`
                : `linear-gradient(to right, rgba(15,23,42,0.06) 1px, transparent 1px), linear-gradient(to bottom, rgba(15,23,42,0.06) 1px, transparent 1px)`,
              backgroundSize: '18px 18px',
              borderBottom: `1px solid ${borderCol}`,
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center'
            }}
          >
            <div
              style={{
                width: 30,
                height: 30,
                borderRadius: 999,
                background: blockAccentBg,
                color: blockAccentInk,
                display: 'grid',
                placeItems: 'center',
                boxShadow: `0 0 0 6px ${accent}28`
              }}
            >
              <MapPin size={15} />
            </div>
            <span
              style={{
                position: 'absolute',
                top: 7,
                right: 8,
                fontSize: 8.8,
                fontWeight: 800,
                padding: '2.5px 7px',
                borderRadius: 999,
                background: isOpen ? 'rgba(5,150,105,0.18)' : 'rgba(220,38,38,0.16)',
                color: isOpen ? (phoneDark ? '#34d399' : '#047857') : (phoneDark ? '#f87171' : '#dc2626'),
                border: `1px solid ${isOpen ? 'rgba(5,150,105,0.3)' : 'rgba(220,38,38,0.28)'}`
              }}
            >
              {statusLabel}
            </span>
            <span
              style={{
                position: 'absolute',
                bottom: 6,
                left: 8,
                fontSize: 8.8,
                fontWeight: 700,
                padding: '2px 7px',
                borderRadius: 999,
                background: phoneDark ? 'rgba(15,23,42,0.82)' : 'rgba(255,255,255,0.92)',
                border: `1px solid ${borderCol}`,
                color: 'inherit'
              }}
            >
              Tap Directions · Maps
            </span>
          </div>
          <div style={{ padding: 11, display: 'flex', flexDirection: 'column', gap: 7 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 5, fontWeight: 700, fontSize: 12, fontFamily: headingFont }}>
              <Clock size={12.5} color={accent} />
              <span>{block.title}</span>
            </div>
            {address && <div style={{ fontSize: 10.5, color: mutedText, lineHeight: 1.35 }}>{address}</div>}
            {hours.length > 0 && (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 3, borderTop: `1px solid ${borderCol}`, paddingTop: 6 }}>
                {hours.map((row, idx) => (
                  <div key={idx} style={{ display: 'flex', justifyContent: 'space-between', fontSize: 10 }}>
                    <span style={{ fontWeight: 600 }}>{row.day}</span>
                    <span style={{ color: mutedText, fontVariantNumeric: 'tabular-nums' }}>{row.time}</span>
                  </div>
                ))}
              </div>
            )}
            <div style={{ display: 'grid', gridTemplateColumns: phone ? '1fr 1fr' : '1fr', gap: 6, marginTop: 2 }}>
              {phone && (
                <button
                  type="button"
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    notify(`Opens native dialer for ${phone}`);
                  }}
                  style={{
                    border: `1px solid ${borderCol}`,
                    background: subtleBg,
                    color: 'inherit',
                    borderRadius: 8,
                    padding: '6px 8px',
                    fontSize: 10.5,
                    fontWeight: 700,
                    display: 'inline-flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    gap: 5,
                    cursor: playMode ? 'pointer' : 'default'
                  }}
                >
                  <Phone size={11} color={accent} />
                  <span>Call</span>
                </button>
              )}
              <button
                type="button"
                onClick={(e) => {
                  if (!playMode) return;
                  e.stopPropagation();
                  notify(`Opens Maps directions to ${address}`);
                }}
                style={{
                  border: 'none',
                  background: blockAccentBg,
                  color: blockAccentInk,
                  borderRadius: 8,
                  padding: '6px 8px',
                  fontSize: 10.5,
                  fontWeight: 700,
                  display: 'inline-flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  gap: 5,
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                <Navigation size={11} />
                <span>Directions</span>
              </button>
            </div>
          </div>
        </div>
      );
    }

    case 'stats_counter': {
      const items = Array.isArray(props.items)
        ? (props.items as Array<{ value?: string; label?: string; sub?: string; icon?: string }>)
        : [
            { value: '12K+', label: 'Members', sub: 'Active', icon: 'users' },
            { value: '4.9★', label: 'Rating', sub: 'Reviews', icon: 'star' },
            { value: '24h', label: 'Support', sub: 'Response', icon: 'clock' }
          ];
      const defaultStatIcons = ['users', 'star', 'clock'];
      return (
        <div
          style={{
            background: cardBg,
            border: `1px solid ${borderCol}`,
            borderRadius: radiusPx,
            padding: '10px 8px',
            display: 'flex',
            flexDirection: 'column',
            gap: 7
          }}
        >
          {block.title && <div style={{ fontSize: 10.5, fontWeight: 700, color: mutedText, paddingLeft: 3 }}>{block.title}</div>}
          <div style={{ display: 'grid', gridTemplateColumns: `repeat(${Math.min(3, Math.max(1, items.length))}, 1fr)`, gap: 0 }}>
            {items.slice(0, 3).map((it, idx) => (
              <div
                key={idx}
                style={{
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  textAlign: 'center',
                  padding: '3px 6px',
                  gap: 2,
                  borderLeft: idx > 0 ? `1px solid ${borderCol}` : undefined
                }}
              >
                <span
                  style={{
                    width: 22,
                    height: 22,
                    borderRadius: 7,
                    background: `${accent}16`,
                    color: accent,
                    display: 'grid',
                    placeItems: 'center',
                    marginBottom: 1
                  }}
                >
                  <NavGlyph name={it.icon || defaultStatIcons[idx % defaultStatIcons.length]} size={11} />
                </span>
                <div style={{ fontSize: 15.5, fontWeight: 800, color: accent, fontVariantNumeric: 'tabular-nums', fontFamily: headingFont, lineHeight: 1.15 }}>
                  {it.value || '0'}
                </div>
                <div style={{ fontSize: 10, fontWeight: 700 }}>{it.label}</div>
                {it.sub && <div style={{ fontSize: 8.8, color: mutedText }}>{it.sub}</div>}
              </div>
            ))}
          </div>
        </div>
      );
    }

    case 'loyalty_card': {
      const syncOrders = props.sync_orders === true || block.data_binding === 'woo:orders';
      const programName = typeof props.program_name === 'string' ? props.program_name : block.title || 'Member Rewards';
      const tier = typeof props.tier === 'string' ? props.tier : 'GOLD MEMBER';
      const total = Math.max(1, Math.min(10, Number(props.stamps_total ?? 8)));
      const filled = syncOrders ? Math.min(total, 5) : Math.max(0, Number(props.stamps_filled ?? 6));
      const pointsLabel = syncOrders
        ? 'Live Orders · 5'
        : typeof props.points_label === 'string'
          ? props.points_label
          : '480 pts';
      const remOrders = Math.max(0, total - filled);
      const rewardLabel = syncOrders
        ? remOrders === 0
          ? 'Reward unlocked! Tap code at checkout'
          : `${remOrders} more ${remOrders === 1 ? 'order' : 'orders'} for your reward`
        : typeof props.reward_label === 'string' && props.reward_label.trim()
          ? props.reward_label
          : `${remOrders} more ${remOrders === 1 ? 'visit' : 'visits'} for a free reward`;
      const code = typeof props.code === 'string' ? props.code.trim() : '';
      return (
        <div
          style={{
            background: blockAccentBg,
            color: blockAccentInk,
            borderRadius: radiusPx + 2,
            padding: 12,
            display: 'flex',
            flexDirection: 'column',
            gap: 9
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 6 }}>
            <div>
              <div style={{ fontSize: 8.5, fontWeight: 800, letterSpacing: '0.07em', opacity: 0.82 }}>{tier}</div>
              <div style={{ fontSize: 14, fontWeight: 800, fontFamily: headingFont, marginTop: 1 }}>{programName}</div>
            </div>
            {pointsLabel && (
              <span
                style={{
                  fontSize: 10,
                  fontWeight: 800,
                  padding: '3px 8px',
                  borderRadius: 999,
                  background: 'rgba(0,0,0,0.22)',
                  color: '#FFFFFF',
                  fontVariantNumeric: 'tabular-nums'
                }}
              >
                {pointsLabel}
              </span>
            )}
          </div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
            {Array.from({ length: total }).map((_, idx) => {
              const done = idx < filled;
              const checkInk = safeInkOnWhite(accent);
              return (
                <div
                  key={idx}
                  style={{
                    width: 22,
                    height: 22,
                    borderRadius: 999,
                    background: done ? '#FFFFFF' : 'rgba(255,255,255,0.22)',
                    color: done ? checkInk : blockAccentInk,
                    display: 'grid',
                    placeItems: 'center',
                    fontSize: 9,
                    fontWeight: 800
                  }}
                >
                  {done ? <Check size={12} strokeWidth={3} color={checkInk} /> : idx + 1}
                </div>
              );
            })}
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
            <span style={{ fontSize: 10, opacity: 0.92 }}>{rewardLabel}</span>
            {code && (
              <button
                type="button"
                className="mono"
                onClick={(e) => {
                  if (!playMode) return;
                  e.stopPropagation();
                  void navigator.clipboard?.writeText(code).catch(() => {});
                  notify(`Copied member code ${code}`);
                }}
                style={{
                  border: 'none',
                  background: 'rgba(0,0,0,0.25)',
                  color: '#FFFFFF',
                  borderRadius: 999,
                  padding: '4px 9px',
                  fontSize: 9.5,
                  fontWeight: 800,
                  cursor: playMode ? 'pointer' : 'default',
                  flexShrink: 0
                }}
              >
                {code}
              </button>
            )}
          </div>
        </div>
      );
    }

    case 'schedule_timeline': {
      const subtitle = typeof props.subtitle === 'string' ? props.subtitle : '';
      const rawItems = Array.isArray(props.items)
        ? (props.items as Array<{ time?: string; title?: string; meta?: string; tag?: string }>)
        : [
            { time: '09:00 AM', title: 'Opening Check-In', meta: 'Main Hall', tag: 'LIVE' },
            { time: '10:30 AM', title: 'Guided Core Session', meta: 'Studio A · 60 min', tag: 'FEATURED' }
          ];
      const activeCat = (ctx.activeCategory || 'All').trim().toLowerCase();
      const filteredItems =
        activeCat && activeCat !== 'all'
          ? rawItems.filter((it) => {
              const hay = `${it.tag || ''} ${it.title || ''} ${it.meta || ''}`.toLowerCase();
              const tokens = activeCat.split(/[\s&/]+/).filter((t) => t.length >= 3);
              return tokens.some((tok) => hay.includes(tok));
            })
          : rawItems;
      const items = filteredItems.length > 0 ? filteredItems : rawItems;
      return (
        <div
          style={{
            background: cardBg,
            border: `1px solid ${borderCol}`,
            borderRadius: radiusPx,
            padding: 11,
            display: 'flex',
            flexDirection: 'column',
            gap: 8
          }}
        >
          <div>
            <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
            {subtitle && <div style={{ fontSize: 10, color: mutedText, marginTop: 2 }}>{subtitle}</div>}
          </div>
          <div style={{ display: 'flex', flexDirection: 'column' }}>
            {items.map((it, idx) => (
              <div
                key={idx}
                style={{
                  display: 'flex',
                  gap: 8,
                  paddingBottom: idx < items.length - 1 ? 9 : 0
                }}
              >
                <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', width: 14 }}>
                  <span
                    style={{
                      width: 9,
                      height: 9,
                      borderRadius: 999,
                      background: accent,
                      boxShadow: `0 0 0 3px ${accent}24`,
                      marginTop: 4,
                      flexShrink: 0
                    }}
                  />
                  {idx < items.length - 1 && (
                    <span style={{ width: 2, flex: 1, background: `${accent}44`, borderRadius: 999, marginTop: 4 }} />
                  )}
                </div>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
                    <span
                      style={{
                        fontSize: 9.2,
                        fontWeight: 700,
                        color: accent,
                        background: `${accent}16`,
                        padding: '1.5px 7px',
                        borderRadius: 999,
                        fontVariantNumeric: 'tabular-nums'
                      }}
                    >
                      {it.time || 'TBD'}
                    </span>
                    {it.tag && (
                      <span
                        style={{
                          fontSize: 8.5,
                          fontWeight: 700,
                          padding: '1px 6px',
                          borderRadius: 999,
                          background: subtleBg,
                          border: `1px solid ${borderCol}`,
                          color: mutedText
                        }}
                      >
                        {it.tag}
                      </span>
                    )}
                  </div>
                  <div style={{ fontSize: 11.5, fontWeight: 700, marginTop: 1 }}>{it.title || 'Session'}</div>
                  {it.meta && <div style={{ fontSize: 10, color: mutedText, marginTop: 1 }}>{it.meta}</div>}
                </div>
              </div>
            ))}
          </div>
        </div>
      );
    }

    case 'legal_links': {
      const subtitle = typeof props.subtitle === 'string' ? props.subtitle : '';
      const rows: Array<{ label: string; icon: React.ReactNode; danger?: boolean }> = [];
      if (props.show_privacy !== false) rows.push({ label: 'Privacy Policy', icon: <Lock size={12} color={accent} /> });
      if (props.show_terms !== false) rows.push({ label: 'Terms of Service', icon: <FileText size={12} color={accent} /> });
      if (props.show_refunds !== false) rows.push({ label: 'Refund Policy', icon: <RotateCcw size={12} color={accent} /> });
      if (props.show_accessibility !== false) rows.push({ label: 'Accessibility', icon: <ShieldCheck size={12} color={accent} /> });
      if (props.show_cookie_settings !== false) rows.push({ label: 'Privacy Settings', icon: <SlidersHorizontal size={12} color={accent} /> });
      if (props.show_delete_account !== false) rows.push({ label: 'Delete Account', icon: <Trash2 size={12} color={phoneDark ? '#f87171' : '#dc2626'} />, danger: true });
      return (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          <div style={{ paddingLeft: 2 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 5, fontWeight: 700, fontSize: 11.5, fontFamily: headingFont }}>
              <ShieldCheck size={13} color={accent} />
              <span>{block.title || 'Legal & Privacy'}</span>
            </div>
            {subtitle && <div style={{ fontSize: 9.8, color: mutedText, marginTop: 1 }}>{subtitle}</div>}
          </div>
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
            {rows.map((row, idx) => (
              <button
                key={row.label}
                type="button"
                onClick={(e) => {
                  if (!playMode) return;
                  e.stopPropagation();
                  notify(`Opens native ${row.label} screen.`);
                }}
                style={{
                  width: '100%',
                  border: 'none',
                  borderTop: idx > 0 ? `1px solid ${borderCol}` : 'none',
                  background: 'transparent',
                  color: row.danger ? (phoneDark ? '#f87171' : '#dc2626') : 'inherit',
                  padding: '8.5px 10px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 8,
                  fontSize: 10.8,
                  fontWeight: row.danger ? 700 : 600,
                  textAlign: 'left',
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7, minWidth: 0 }}>
                  <span
                    style={{
                      width: 22,
                      height: 22,
                      borderRadius: 6,
                      background: row.danger ? 'rgba(220,38,38,0.12)' : `${accent}16`,
                      display: 'grid',
                      placeItems: 'center',
                      flexShrink: 0
                    }}
                  >
                    {row.icon}
                  </span>
                  <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{row.label}</span>
                </span>
                <ChevronRight size={13} color={row.danger ? (phoneDark ? '#f87171' : '#dc2626') : mutedText} style={{ flexShrink: 0 }} />
              </button>
            ))}
          </div>
        </div>
      );
    }

    case 'quick_action_grid': {
      const cols = props.columns === 3 ? 3 : 4;
      const items = Array.isArray(props.items)
        ? (props.items as Array<{ label?: string; icon?: string; target?: string; color?: string }>)
        : [
            { label: 'Deals', icon: 'tag', target: 'shop' },
            { label: 'Track', icon: 'truck', target: 'profile' },
            { label: 'Rewards', icon: 'gift', target: 'profile' },
            { label: 'Support', icon: 'message-circle', target: 'contact' }
          ];
      return (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
          {block.title && block.title.trim() !== '' && block.title !== 'Quick Action Grid' && (
            <div style={{ fontWeight: 700, fontSize: 12, fontFamily: headingFont }}>{block.title}</div>
          )}
          <div style={{ display: 'grid', gridTemplateColumns: `repeat(${cols}, minmax(0, 1fr))`, gap: 7 }}>
            {items.map((it, idx) => {
              const rawAccent = typeof it.color === 'string' && /^#[0-9a-fA-F]{6}$/.test(it.color) ? it.color : accent;
              const tileAccent = phoneDark ? safeDarkModeAccent(rawAccent, accent) : rawAccent;
              return (
                <button
                  key={idx}
                  type="button"
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    if (it.target && ctx.project.screens.some((s) => s.id === it.target)) {
                      ctx.onSelectScreen(it.target);
                    } else {
                      notify(`Tapped "${it.label || 'Shortcut'}" quick action.`);
                    }
                  }}
                  style={{
                    display: 'flex',
                    flexDirection: 'column',
                    alignItems: 'center',
                    gap: 5,
                    padding: '8px 4px',
                    borderRadius: Math.max(8, radiusPx - 2),
                    background: cardBg,
                    border: `1px solid ${borderCol}`,
                    color: 'inherit',
                    cursor: playMode ? 'pointer' : 'default'
                  }}
                >
                  <span
                    style={{
                      width: 30,
                      height: 30,
                      borderRadius: 10,
                      background: phoneDark ? 'rgba(255,255,255,0.07)' : `${tileAccent}1A`,
                      color: tileAccent,
                      display: 'grid',
                      placeItems: 'center'
                    }}
                  >
                    <NavGlyph name={it.icon || 'grid'} size={15} />
                  </span>
                  <span
                    style={{
                      fontSize: 9.5,
                      fontWeight: 600,
                      width: '100%',
                      textAlign: 'center',
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap'
                    }}
                  >
                    {it.label || 'Shortcut'}
                  </span>
                </button>
              );
            })}
          </div>
        </div>
      );
    }

    case 'listing_cards': {
      return (
        <StudioListingCardsBlock
          block={block}
          ctx={ctx}
          accent={accent}
          accentInk={pickContrastInk(accent)}
          radiusPx={radiusPx}
          cardBg={cardBg}
          subtleBg={subtleBg}
          borderCol={borderCol}
          mutedText={mutedText}
          headingFont={headingFont}
          playMode={playMode}
          notify={notify}
        />
      );
    }

    default:
      return undefined;
  }
}

const StudioListingCardsBlock: React.FC<{
  block: Block;
  ctx: PhoneBlockRenderContext;
  accent: string;
  accentInk: string;
  radiusPx: number;
  cardBg: string;
  subtleBg: string;
  borderCol: string;
  mutedText: string;
  headingFont: string;
  playMode: boolean;
  notify: (msg: string) => void;
}> = ({ block, ctx, accent, accentInk, radiusPx, cardBg, subtleBg, borderCol, mutedText, headingFont, playMode, notify }) => {
  const [savedMap, setSavedMap] = useState<Record<number, boolean>>({});
  const props = (block.props || {}) as Record<string, unknown>;
  const subtitle = typeof props.subtitle === 'string' ? props.subtitle : '';
  const isCompact = props.layout === 'compact';
  const rawBind = (block.data_binding || 'custom').trim().toLowerCase();
  const isCptBind = rawBind === 'wp:cpt' || rawBind.startsWith('wp:cpt_');
  const cptSlug = (typeof props.cpt_slug === 'string' ? props.cpt_slug.trim() : '') ||
    (rawBind.startsWith('wp:cpt_') ? rawBind.slice('wp:cpt_'.length) : '');
  const limitVal = Math.max(1, Math.min(20, Number(props.limit ?? 6) || 6));
  type ListingPreviewItem = {
    title?: string;
    price?: string;
    badge?: string;
    location?: string;
    specs?: string[];
    photo?: string;
    image_url?: string;
  };
  const customItems: ListingPreviewItem[] = Array.isArray(props.items)
    ? (props.items as ListingPreviewItem[])
    : [];
  const items: ListingPreviewItem[] = rawBind.startsWith('woo:') && ctx.previewData.products.length > 0
    ? ctx.previewData.products.slice(0, Math.min(limitVal, 4)).map((p) => ({
        title: p.name,
        price: p.price,
        badge: p.badge || p.category,
        location: p.category,
        specs: [`${(p.rating || 4.8).toFixed(1)}★`, 'In Stock'],
        image_url: p.image
      }))
    : rawBind === 'wp:latest_posts' && ctx.previewData.posts.length > 0
      ? ctx.previewData.posts.slice(0, Math.min(limitVal, 4)).map((p) => ({
          title: p.title,
          badge: p.category,
          location: p.excerpt,
          specs: [p.read_time, p.category].filter(Boolean),
          image_url: p.image
        }))
      : customItems;
  const liveBadgeLabel = rawBind.startsWith('woo:')
    ? 'Live WooCommerce'
    : rawBind === 'wp:latest_posts'
      ? 'Live WP Posts'
      : isCptBind
        ? `Live CPT: ${cptSlug || 'properties'}`
        : '';

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline', gap: 6 }}>
        <div>
          <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title || 'Featured Listings'}</div>
          {subtitle && <div style={{ fontSize: 10, color: mutedText, marginTop: 1 }}>{subtitle}</div>}
        </div>
        {liveBadgeLabel && (
          <span style={{ fontSize: 9, fontWeight: 700, color: accent, background: subtleBg, border: `1px solid ${borderCol}`, padding: '2px 6px', borderRadius: 999, flexShrink: 0 }}>
            {liveBadgeLabel}
          </span>
        )}
      </div>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
        {items.map((item, idx) => {
          const imgUrl = resolveCanvasImageUrl(
            item.image_url,
            item.photo,
            ctx.projectMediaMap,
            idx === 0 ? STUDIO_PHOTOS.realestate : STUDIO_PHOTOS.travel
          );
          const specs = Array.isArray(item.specs) ? item.specs.slice(0, 3) : [];
          const isSaved = Boolean(savedMap[idx]);
          return (
            <div
              key={idx}
              onClick={(e) => {
                if (!playMode) return;
                e.stopPropagation();
                ctx.triggerAction(block);
              }}
              style={{
                background: cardBg,
                border: `1px solid ${borderCol}`,
                borderRadius: radiusPx,
                overflow: 'hidden',
                display: 'flex',
                flexDirection: isCompact ? 'row' : 'column',
                cursor: playMode ? 'pointer' : 'default'
              }}
            >
              <div
                style={
                  isCompact
                    ? { width: 102, minHeight: 98, position: 'relative', flexShrink: 0, background: subtleBg }
                    : { width: '100%', height: 126, position: 'relative', background: subtleBg }
                }
              >
                <img
                  src={imgUrl}
                  alt={item.title || 'Listing'}
                  loading="lazy"
                  decoding="async"
                  style={{ width: '100%', height: '100%', objectFit: 'cover', display: 'block' }}
                />
                {item.badge && !isCompact && (
                  <span
                    style={{
                      position: 'absolute',
                      top: 8,
                      left: 8,
                      padding: '2px 7px',
                      borderRadius: 999,
                      background: accent,
                      color: accentInk,
                      fontSize: 8.5,
                      fontWeight: 800,
                      letterSpacing: '0.05em'
                    }}
                  >
                    {item.badge}
                  </span>
                )}
                {item.price && (
                  <span
                    style={{
                      position: 'absolute',
                      bottom: 8,
                      left: 8,
                      padding: '3px 8px',
                      borderRadius: 999,
                      background: 'rgba(15, 23, 42, 0.84)',
                      color: '#ffffff',
                      fontSize: 10.5,
                      fontWeight: 800
                    }}
                  >
                    {item.price}
                  </span>
                )}
                <button
                  type="button"
                  aria-label={isSaved ? 'Remove from saved' : 'Save listing'}
                  onClick={(e) => {
                    if (!playMode) return;
                    e.stopPropagation();
                    setSavedMap((prev) => ({ ...prev, [idx]: !prev[idx] }));
                    notify(isSaved ? `Removed "${item.title}" from saved.` : `Saved "${item.title}".`);
                  }}
                  style={{
                    position: 'absolute',
                    top: 7,
                    right: 7,
                    width: 26,
                    height: 26,
                    borderRadius: 999,
                    border: 'none',
                    background: 'rgba(15, 23, 42, 0.56)',
                    color: isSaved ? '#f43f5e' : '#ffffff',
                    display: 'grid',
                    placeItems: 'center',
                    cursor: 'pointer'
                  }}
                >
                  <Heart size={13} fill={isSaved ? '#f43f5e' : 'none'} />
                </button>
              </div>
              <div style={{ flex: 1, padding: '9px 10px', display: 'flex', flexDirection: 'column', gap: 5, minWidth: 0 }}>
                <div style={{ fontWeight: 700, fontSize: 12, lineHeight: 1.25, fontFamily: headingFont }}>
                  {item.title || 'Featured Listing'}
                </div>
                {item.location && (
                  <div style={{ display: 'flex', alignItems: 'center', gap: 4, fontSize: 9.8, color: mutedText }}>
                    <MapPin size={10} style={{ flexShrink: 0 }} />
                    <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{item.location}</span>
                  </div>
                )}
                {specs.length > 0 && (
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4, marginTop: 1 }}>
                    {specs.map((sp, sIdx) => (
                      <span
                        key={sIdx}
                        style={{
                          padding: '2px 6px',
                          borderRadius: 6,
                          background: subtleBg,
                          border: `1px solid ${borderCol}`,
                          fontSize: 9,
                          fontWeight: 600
                        }}
                      >
                        {sp}
                      </span>
                    ))}
                  </div>
                )}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
};

export const PhoneBusinessBlockView: React.FC<{ block: Block; ctx: PhoneBlockRenderContext }> = ({ block, ctx }) => {
  return <>{renderBusinessBlock(block, ctx) ?? null}</>;
};
