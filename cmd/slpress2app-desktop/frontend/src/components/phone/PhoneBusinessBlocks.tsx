import React, { useState } from 'react';
import { Calendar, Check, Heart, MapPin, Navigation, Phone, ShieldCheck } from 'lucide-react';
import type { Block } from '../../types';
import { resolveCanvasImageUrl, STUDIO_PHOTOS } from '../../utils/studioPhotos';
import { buildAccentFill, pickContrastInk } from '../../utils/themeColor';
import { NavGlyph } from '../design/NavIconPicker';
import type { PhoneBlockRenderContext } from './phoneTypes';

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
  const [confirmed, setConfirmed] = useState(false);

  const safeDate = dates[Math.min(selectedDate, dates.length - 1)] || dates[0];
  const safeSlot = slots[Math.min(selectedSlot, slots.length - 1)] || slots[0];
  const serviceLabel = typeof props.service_label === 'string' ? props.service_label : '';
  const subtitle = typeof props.subtitle === 'string' ? props.subtitle : '';
  const buttonLabel = typeof props.button_label === 'string' ? props.button_label : 'Confirm Reservation';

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
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
        <div style={{ minWidth: 0 }}>
          <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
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

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 5 }}>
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

      <button
        type="button"
        onClick={(e) => {
          if (!playMode) return;
          e.stopPropagation();
          setConfirmed(true);
          notify(`Reserved ${safeDate} at ${safeSlot} (preview).`);
        }}
        style={{
          border: 'none',
          background: accentBg,
          color: accentInk,
          borderRadius: Math.max(7, radiusPx - 3),
          padding: '8px 10px',
          fontSize: 11,
          fontWeight: 700,
          cursor: playMode ? 'pointer' : 'default'
        }}
      >
        {confirmed ? `Booked · ${safeDate} ${safeSlot}` : `${buttonLabel} · ${safeSlot}`}
      </button>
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
            cycle?: string;
            badge?: string;
            featured?: boolean;
            features?: string[];
            cta_label?: string;
          }>)
        : [
            {
              name: 'Essential',
              price: '$29',
              cycle: '/mo',
              badge: 'STARTER',
              featured: false,
              features: ['Core app access', 'Instant booking'],
              cta_label: 'Choose Plan'
            },
            {
              name: 'Pro All-Access',
              price: '$59',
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
                  <div style={{ display: 'flex', alignItems: 'baseline', gap: 3 }}>
                    <span style={{ fontSize: 19, fontWeight: 800, fontVariantNumeric: 'tabular-nums' }}>{tier.price || '$0'}</span>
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
                  <div
                    onClick={(e) => {
                      if (playMode) {
                        e.stopPropagation();
                        triggerAction(block);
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
                  </div>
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
          notify={notify}
        />
      );

    case 'team_grid': {
      const layout = props.layout === 'scroll' ? 'scroll' : 'grid';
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
          <div style={{ fontWeight: 700, fontSize: 12.5, fontFamily: headingFont }}>{block.title}</div>
          <div
            style={
              layout === 'scroll'
                ? { display: 'flex', gap: 7, overflowX: 'auto', paddingBottom: 2 }
                : { display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }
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
      const isOpen = props.is_open !== false;
      const statusLabel = typeof props.status_label === 'string' ? props.status_label : isOpen ? 'Open Now' : 'Closed';
      const hours = Array.isArray(props.hours)
        ? (props.hours as Array<{ day?: string; time?: string }>)
        : [
            { day: 'Mon – Fri', time: '8:30 AM – 7:00 PM' },
            { day: 'Saturday', time: '9:00 AM – 5:00 PM' }
          ];
      return (
        <div
          style={{
            background: cardBg,
            border: `1px solid ${borderCol}`,
            borderRadius: radiusPx,
            padding: 11,
            display: 'flex',
            flexDirection: 'column',
            gap: 7
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 5, fontWeight: 700, fontSize: 12, fontFamily: headingFont }}>
              <MapPin size={13} color={accent} />
              <span>{block.title}</span>
            </div>
            <span
              style={{
                fontSize: 9,
                fontWeight: 800,
                padding: '2px 7px',
                borderRadius: 999,
                background: isOpen ? 'rgba(16,185,129,0.16)' : 'rgba(239,68,68,0.14)',
                color: isOpen ? '#059669' : '#DC2626'
              }}
            >
              {statusLabel}
            </span>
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
      );
    }

    case 'stats_counter': {
      const items = Array.isArray(props.items)
        ? (props.items as Array<{ value?: string; label?: string; sub?: string }>)
        : [
            { value: '12K+', label: 'Members', sub: 'Active' },
            { value: '4.9★', label: 'Rating', sub: 'Reviews' },
            { value: '24h', label: 'Support', sub: 'Response' }
          ];
      return (
        <div
          style={{
            background: cardBg,
            border: `1px solid ${borderCol}`,
            borderRadius: radiusPx,
            padding: '10px 8px',
            display: 'flex',
            flexDirection: 'column',
            gap: 6
          }}
        >
          {block.title && <div style={{ fontSize: 10.5, fontWeight: 700, color: mutedText, paddingLeft: 2 }}>{block.title}</div>}
          <div style={{ display: 'grid', gridTemplateColumns: `repeat(${Math.min(3, Math.max(1, items.length))}, 1fr)`, gap: 4 }}>
            {items.slice(0, 3).map((it, idx) => (
              <div
                key={idx}
                style={{
                  textAlign: 'center',
                  padding: '2px 4px',
                  borderLeft: idx > 0 ? `1px solid ${borderCol}` : undefined
                }}
              >
                <div style={{ fontSize: 16, fontWeight: 800, color: accent, fontVariantNumeric: 'tabular-nums', fontFamily: headingFont }}>
                  {it.value || '0'}
                </div>
                <div style={{ fontSize: 10, fontWeight: 700, marginTop: 1 }}>{it.label}</div>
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
              return (
                <div
                  key={idx}
                  style={{
                    width: 22,
                    height: 22,
                    borderRadius: 999,
                    background: done ? '#FFFFFF' : 'rgba(255,255,255,0.22)',
                    color: done ? accent : blockAccentInk,
                    display: 'grid',
                    placeItems: 'center',
                    fontSize: 9,
                    fontWeight: 800
                  }}
                >
                  {done ? <Check size={11} /> : idx + 1}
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
      const items = Array.isArray(props.items)
        ? (props.items as Array<{ time?: string; title?: string; meta?: string; tag?: string }>)
        : [
            { time: '09:00 AM', title: 'Opening Check-In', meta: 'Main Hall', tag: 'LIVE' },
            { time: '10:30 AM', title: 'Guided Core Session', meta: 'Studio A · 60 min', tag: 'FEATURED' }
          ];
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
                <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', width: 12 }}>
                  <span style={{ width: 8, height: 8, borderRadius: 999, background: accent, marginTop: 3, flexShrink: 0 }} />
                  {idx < items.length - 1 && (
                    <span style={{ width: 1.5, flex: 1, background: borderCol, marginTop: 3 }} />
                  )}
                </div>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
                    <span style={{ fontSize: 9.5, fontWeight: 700, color: accent, fontVariantNumeric: 'tabular-nums' }}>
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
      const links: string[] = [];
      if (props.show_privacy !== false) links.push('Privacy Policy');
      if (props.show_terms !== false) links.push('Terms of Service');
      if (props.show_refunds !== false) links.push('Refund Policy');
      if (props.show_accessibility !== false) links.push('Accessibility');
      if (props.show_cookie_settings !== false) links.push('Privacy Settings');
      if (props.show_delete_account !== false) links.push('Delete Account');
      return (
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
          <div style={{ display: 'flex', alignItems: 'center', gap: 5, fontWeight: 700, fontSize: 11.5 }}>
            <ShieldCheck size={13} color={accent} />
            <span>{block.title || 'Legal & Privacy'}</span>
          </div>
          {subtitle && <div style={{ fontSize: 9.8, color: mutedText }}>{subtitle}</div>}
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
            {links.map((label) => (
              <button
                key={label}
                type="button"
                onClick={(e) => {
                  if (!playMode) return;
                  e.stopPropagation();
                  notify(`Opens native ${label} screen.`);
                }}
                style={{
                  border: `1px solid ${borderCol}`,
                  background: subtleBg,
                  color: 'inherit',
                  borderRadius: 999,
                  padding: '4px 9px',
                  fontSize: 9.8,
                  fontWeight: 600,
                  cursor: playMode ? 'pointer' : 'default'
                }}
              >
                {label}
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
              const tileAccent = typeof it.color === 'string' && /^#[0-9a-fA-F]{6}$/.test(it.color) ? it.color : accent;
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
                      background: `${tileAccent}1A`,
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
  const cptSlug = typeof props.cpt_slug === 'string' ? props.cpt_slug.trim() : '';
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
      : rawBind === 'wp:cpt'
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
