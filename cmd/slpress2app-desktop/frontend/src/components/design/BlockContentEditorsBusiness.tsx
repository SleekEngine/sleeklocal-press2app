import React from 'react';
import { ArrowRight, Info, Plus, ShieldCheck, Trash2 } from 'lucide-react';
import type { Block, ProjectMediaItem, Screen, SystemScreenId } from '../../types';
import { StudioSelect, ToggleSwitch } from '../StudioControls';
import { DelimitedInput, DelimitedTextarea } from './DelimitedFields';
import { NavIconPicker } from './NavIconPicker';
import { PhotoPickerField } from './PhotoPickerPopover';

export interface BlockContentEditorsBusinessProps {
  block: Block;
  screens?: Screen[];
  projectSlug: string;
  wpUrl?: string;
  projectMedia: ProjectMediaItem[];
  onRefreshProjectMedia: () => Promise<void>;
  onGoConnect?: () => void;
  onSelectSystemScreen?: (id: SystemScreenId | null) => void;
  onPatchProps: (patch: Record<string, unknown>) => void;
  onPatchBlock?: (patch: Partial<Block>) => void;
}

const compactCardStyle: React.CSSProperties = {
  background: 'var(--recessed-bg)',
  border: '1px solid var(--glass-border)',
  borderRadius: 10,
  padding: 8,
  display: 'flex',
  flexDirection: 'column',
  gap: 6
};

export const BlockContentEditorsBusiness: React.FC<BlockContentEditorsBusinessProps> = ({
  block,
  screens = [],
  projectSlug,
  wpUrl = '',
  projectMedia,
  onRefreshProjectMedia,
  onGoConnect,
  onSelectSystemScreen,
  onPatchProps,
  onPatchBlock
}) => {
  const props = (block.props || {}) as Record<string, unknown>;
  const str = (k: string, fb = '') => (typeof props[k] === 'string' ? (props[k] as string) : fb);

  if (block.type === 'pricing_tiers') {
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
      : [];
    const updateTier = (idx: number, patch: Record<string, unknown>) =>
      onPatchProps({ tiers: tiers.map((t, i) => (i === idx ? { ...t, ...patch } : t)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div>
          <label className="field-label" htmlFor="ed-pt-sub">Subtitle</label>
          <input
            id="ed-pt-sub"
            className="input"
            value={str('subtitle')}
            placeholder="Transparent plans — cancel anytime"
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Plan Tiers ({tiers.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() =>
              onPatchProps({
                tiers: [
                  ...tiers,
                  {
                    name: 'New Tier',
                    price: '$49',
                    cycle: '/mo',
                    badge: 'POPULAR',
                    featured: false,
                    features: ['Included benefit 1', 'Included benefit 2'],
                    cta_label: 'Choose Plan'
                  }
                ]
              })
            }
          >
            <Plus size={11} /> Add Tier
          </button>
        </div>
        {tiers.map((tier, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input
                className="input"
                placeholder="Plan name"
                value={tier.name || ''}
                onChange={(e) => updateTier(idx, { name: e.target.value })}
              />
              {tiers.length > 1 && (
                <button
                  type="button"
                  className="btn-icon"
                  style={{ color: 'var(--danger)' }}
                  aria-label="Remove pricing tier"
                  onClick={() => onPatchProps({ tiers: tiers.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={12} />
                </button>
              )}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 5 }}>
              <input
                className="input mono"
                aria-label={`Tier ${idx + 1} price`}
                placeholder="$49"
                value={tier.price || ''}
                onChange={(e) => updateTier(idx, { price: e.target.value })}
              />
              <input
                className="input mono"
                aria-label={`Tier ${idx + 1} compare price`}
                placeholder="Compare ($69)"
                value={tier.compare_price || ''}
                onChange={(e) => updateTier(idx, { compare_price: e.target.value })}
              />
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 5 }}>
              <input
                className="input"
                aria-label={`Tier ${idx + 1} billing period`}
                placeholder="/mo"
                value={tier.cycle || ''}
                onChange={(e) => updateTier(idx, { cycle: e.target.value })}
              />
              <input
                className="input"
                aria-label={`Tier ${idx + 1} badge`}
                placeholder="Badge"
                value={tier.badge || ''}
                onChange={(e) => updateTier(idx, { badge: e.target.value })}
              />
            </div>
            <input
              className="input"
              placeholder="Button Label"
              value={tier.cta_label || ''}
              onChange={(e) => updateTier(idx, { cta_label: e.target.value })}
            />
            {screens.length > 0 && (
              <StudioSelect
                ariaLabel={`Tier ${idx + 1} button destination`}
                value={tier.cta_target || ''}
                onChange={(v) => updateTier(idx, { cta_target: v })}
                options={[
                  { value: '', label: 'Use section tap action' },
                  ...screens.map((s) => ({ value: s.id, label: `Open → ${s.title}` }))
                ]}
              />
            )}
            <DelimitedTextarea
              rows={2}
              resetKey={`${block.id}-tier-${idx}-features`}
              placeholder="Features (one per line)"
              value={Array.isArray(tier.features) ? tier.features : []}
              onCommit={(next) => updateTier(idx, { features: next })}
            />
            <div className="switch-row">
              <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>Highlight as Most Popular</span>
              <ToggleSwitch
                checked={Boolean(tier.featured)}
                tone="accent"
                label="Highlight tier"
                onChange={(next) => updateTier(idx, { featured: next })}
              />
            </div>
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'booking_slots') {
    const dates = Array.isArray(props.dates) ? (props.dates as string[]) : ['Today', 'Tomorrow', 'Thu 14'];
    const slots = Array.isArray(props.slots) ? (props.slots as string[]) : ['9:30 AM', '11:00 AM', '1:30 PM'];
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div>
          <label className="field-label" htmlFor="ed-bk-sub">Subtitle</label>
          <input
            id="ed-bk-sub"
            className="input"
            value={str('subtitle')}
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
          <div>
            <label className="field-label" htmlFor="ed-bk-svc">Service Tag</label>
            <input
              id="ed-bk-svc"
              className="input"
              value={str('service_label')}
              placeholder="45-Min Session"
              onChange={(e) => onPatchProps({ service_label: e.target.value })}
            />
          </div>
          <div>
            <label className="field-label" htmlFor="ed-bk-btn">Button Label</label>
            <input
              id="ed-bk-btn"
              className="input"
              value={str('button_label', 'Confirm Reservation')}
              onChange={(e) => onPatchProps({ button_label: e.target.value })}
            />
          </div>
        </div>
        <div>
          <label className="field-label" htmlFor="ed-bk-dates">Dates (separated by commas)</label>
          <DelimitedInput
            id="ed-bk-dates"
            resetKey={`${block.id}-dates`}
            value={dates}
            placeholder="Today, Tomorrow, Thu 14"
            onCommit={(next) => onPatchProps({ dates: next })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-bk-slots">Time Slots (separated by commas)</label>
          <DelimitedInput
            id="ed-bk-slots"
            resetKey={`${block.id}-slots`}
            value={slots}
            placeholder="9:30 AM, 11:00 AM, 1:30 PM"
            onCommit={(next) => onPatchProps({ slots: next })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-bk-url">Online Booking URL (optional)</label>
          <input
            id="ed-bk-url"
            className="input mono"
            placeholder="https://cal.com/your-studio (leave blank to use built-in form)"
            value={str('booking_url')}
            onChange={(e) => onPatchProps({ booking_url: e.target.value.trim() })}
          />
        </div>
        {!str('booking_url').trim() && (
          <div
            style={{
              padding: '8px 10px',
              borderRadius: 9,
              background: 'var(--recessed-bg)',
              border: '1px solid var(--recessed-border)',
              display: 'flex',
              alignItems: 'flex-start',
              gap: 7,
              fontSize: 10.8,
              color: 'var(--text-muted)',
              lineHeight: 1.45
            }}
          >
            <Info size={13} color="var(--accent)" style={{ flexShrink: 0, marginTop: 1 }} />
            <span>
              <strong style={{ color: 'var(--text)' }}>Where do submissions go?</strong> Sent directly to your WordPress Admin email and saved under{' '}
              <strong style={{ color: 'var(--text)' }}>WordPress Admin → Settings → Press2App Inquiries</strong>.
            </span>
          </div>
        )}
      </div>
    );
  }

  if (block.type === 'team_grid') {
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
      : [];
    const updateMember = (idx: number, patch: Record<string, string>) =>
      onPatchProps({ members: members.map((m, i) => (i === idx ? { ...m, ...patch } : m)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
          {(['grid', 'scroll'] as const).map((mode) => (
            <button
              key={mode}
              type="button"
              className={layout === mode ? 'active' : ''}
              onClick={() => onPatchProps({ layout: mode })}
            >
              {mode === 'grid' ? '2-Col Grid' : 'Horizontal Scroll'}
            </button>
          ))}
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Team Members ({members.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() =>
              onPatchProps({
                members: [...members, { name: 'Alex Morgan', role: 'Senior Specialist', meta: '4.9★ · 8 yrs', initials: 'AM' }]
              })
            }
          >
            <Plus size={11} /> Add Member
          </button>
        </div>
        {members.map((m, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input
                className="input"
                placeholder="Full name"
                value={m.name || ''}
                onChange={(e) => updateMember(idx, { name: e.target.value })}
              />
              {members.length > 1 && (
                <button
                  type="button"
                  className="btn-icon"
                  style={{ color: 'var(--danger)' }}
                  aria-label="Remove team member"
                  onClick={() => onPatchProps({ members: members.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={12} />
                </button>
              )}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
              <input
                className="input"
                placeholder="Role / Title"
                value={m.role || ''}
                onChange={(e) => updateMember(idx, { role: e.target.value })}
              />
              <input
                className="input"
                placeholder="Rating / Exp"
                value={m.meta || ''}
                onChange={(e) => updateMember(idx, { meta: e.target.value })}
              />
            </div>
            <PhotoPickerField
              label="Avatar Photo (optional)"
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              photoKey={m.photo || ''}
              imageUrl={m.image_url || ''}
              projectMedia={projectMedia}
              onRefreshProjectMedia={onRefreshProjectMedia}
              onSelectPhoto={(p) => updateMember(idx, p as Record<string, string>)}
              onGoConnect={onGoConnect}
            />
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'location_hours') {
    const hours = Array.isArray(props.hours)
      ? (props.hours as Array<{ day?: string; time?: string }>)
      : [{ day: 'Mon – Fri', time: '9:00 AM – 6:00 PM' }];
    const updateRow = (idx: number, patch: { day?: string; time?: string }) =>
      onPatchProps({ hours: hours.map((h, i) => (i === idx ? { ...h, ...patch } : h)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div className="switch-row">
          <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Show Open Now Badge</span>
          <ToggleSwitch
            checked={props.is_open !== false}
            tone="accent"
            label="Toggle open status"
            onChange={(next) => onPatchProps({ is_open: next, status_label: next ? 'Open Now' : 'Closed' })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-loc-addr">Street Address</label>
          <input
            id="ed-loc-addr"
            className="input"
            value={str('address')}
            onChange={(e) => onPatchProps({ address: e.target.value, map_query: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-loc-phone">Phone (Tap-to-Call)</label>
          <input
            id="ed-loc-phone"
            className="input mono"
            value={str('phone')}
            placeholder="+1 (415) 555-0192"
            onChange={(e) => onPatchProps({ phone: e.target.value })}
          />
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Hours ({hours.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() => onPatchProps({ hours: [...hours, { day: 'Sunday', time: '10:00 AM – 4:00 PM' }] })}
          >
            <Plus size={11} /> Add Row
          </button>
        </div>
        {hours.map((row, idx) => (
          <div key={idx} style={{ display: 'flex', gap: 5, alignItems: 'center' }}>
            <input
              className="input"
              placeholder="Days"
              value={row.day || ''}
              onChange={(e) => updateRow(idx, { day: e.target.value })}
            />
            <input
              className="input"
              placeholder="Hours"
              value={row.time || ''}
              onChange={(e) => updateRow(idx, { time: e.target.value })}
            />
            {hours.length > 1 && (
              <button
                type="button"
                className="btn-icon"
                style={{ color: 'var(--danger)' }}
                aria-label="Remove hours row"
                onClick={() => onPatchProps({ hours: hours.filter((_, i) => i !== idx) })}
              >
                <Trash2 size={12} />
              </button>
            )}
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'stats_counter') {
    const items = Array.isArray(props.items)
      ? (props.items as Array<{ value?: string; label?: string; sub?: string }>)
      : [
          { value: '12K+', label: 'Members', sub: 'Active' },
          { value: '4.9★', label: 'Rating', sub: 'Reviews' },
          { value: '24h', label: 'Support', sub: 'Reply' }
        ];
    const updateItem = (idx: number, patch: { value?: string; label?: string; sub?: string }) =>
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <span className="field-label" style={{ marginBottom: 0 }}>3-Column Metrics</span>
        {items.slice(0, 3).map((it, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'grid', gridTemplateColumns: '86px 1fr', gap: 6 }}>
              <input
                className="input mono"
                aria-label={`Metric ${idx + 1} value`}
                placeholder="12K+"
                value={it.value || ''}
                onChange={(e) => updateItem(idx, { value: e.target.value })}
              />
              <input
                className="input"
                aria-label={`Metric ${idx + 1} label`}
                placeholder="Label"
                value={it.label || ''}
                onChange={(e) => updateItem(idx, { label: e.target.value })}
              />
            </div>
            <input
              className="input"
              aria-label={`Metric ${idx + 1} caption`}
              placeholder="Short caption (optional)"
              value={it.sub || ''}
              onChange={(e) => updateItem(idx, { sub: e.target.value })}
            />
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'loyalty_card') {
    const rawPointsSource = str('points_source');
    const pointsSource: 'custom' | 'orders' | 'woo_points' =
      rawPointsSource === 'woo_points'
        ? 'woo_points'
        : rawPointsSource === 'orders' || props.sync_orders === true || block.data_binding === 'woo:orders'
          ? 'orders'
          : 'custom';
    const syncOrders = pointsSource !== 'custom';
    const setLoyaltySource = (nextSrc: 'custom' | 'orders' | 'woo_points') => {
      const nextProps = {
        ...props,
        points_source: nextSrc,
        sync_orders: nextSrc !== 'custom'
      };
      if (onPatchBlock) {
        onPatchBlock({
          data_binding: nextSrc === 'custom' ? 'custom' : 'woo:orders',
          props: nextProps
        });
      } else {
        onPatchProps(nextProps);
      }
    };
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div>
          <span className="field-label">Stamps Source</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
            {(
              [
                { id: 'custom', label: 'Custom Pass' },
                { id: 'orders', label: 'Live WooCommerce Orders' },
                { id: 'woo_points', label: 'Woo Points' }
              ] as const
            ).map((opt) => (
              <button
                key={opt.id}
                type="button"
                className={pointsSource === opt.id ? 'active' : ''}
                style={{ fontSize: 9.8, height: 26, padding: '0 2px' }}
                onClick={() => setLoyaltySource(opt.id)}
              >
                {opt.label}
              </button>
            ))}
          </div>
          {syncOrders && (
            <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 4, lineHeight: 1.4 }}>
              {pointsSource === 'woo_points'
                ? 'Reads WooCommerce Points & Rewards or TeraWallet balance automatically when installed, falling back to completed orders otherwise.'
                : 'Automatically counts completed WooCommerce orders for signed-in shoppers via the free Companion Plugin — zero extra plugins needed.'}
            </div>
          )}
        </div>
        <div>
          <label className="field-label" htmlFor="ed-loy-name">Program Name</label>
          <input
            id="ed-loy-name"
            className="input"
            value={str('program_name', 'Studio Rewards Pass')}
            onChange={(e) => onPatchProps({ program_name: e.target.value })}
          />
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: syncOrders ? '1fr' : '1fr 1fr', gap: 6 }}>
          <div>
            <label className="field-label" htmlFor="ed-loy-tier">Tier Badge</label>
            <input
              id="ed-loy-tier"
              className="input"
              value={str('tier', 'GOLD MEMBER')}
              onChange={(e) => onPatchProps({ tier: e.target.value })}
            />
          </div>
          {!syncOrders && (
            <div>
              <label className="field-label" htmlFor="ed-loy-pts">Points Pill</label>
              <input
                id="ed-loy-pts"
                className="input mono"
                value={str('points_label', '480 pts')}
                onChange={(e) => onPatchProps({ points_label: e.target.value })}
              />
            </div>
          )}
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: syncOrders ? '1fr' : '1fr 1fr', gap: 6 }}>
          {!syncOrders && (
            <div>
              <label className="field-label" htmlFor="ed-loy-filled">Stamps Filled</label>
              <input
                id="ed-loy-filled"
                className="input mono"
                type="number"
                min={0}
                max={10}
                value={Number(props.stamps_filled ?? 6)}
                onChange={(e) => onPatchProps({ stamps_filled: Math.max(0, Math.min(10, Number(e.target.value) || 0)) })}
              />
            </div>
          )}
          <div>
            <label className="field-label" htmlFor="ed-loy-total">{syncOrders ? 'Orders Needed for Reward' : 'Total Stamps'}</label>
            <input
              id="ed-loy-total"
              className="input mono"
              type="number"
              min={1}
              max={10}
              value={Number(props.stamps_total ?? 8)}
              onChange={(e) => onPatchProps({ stamps_total: Math.max(1, Math.min(10, Number(e.target.value) || 8)) })}
            />
          </div>
        </div>
        <div>
          <label className="field-label" htmlFor="ed-loy-rew">Reward Message</label>
          <input
            id="ed-loy-rew"
            className="input"
            value={str('reward_label')}
            onChange={(e) => onPatchProps({ reward_label: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-loy-code">Coupon / Member Code</label>
          <input
            id="ed-loy-code"
            className="input mono"
            value={str('code', 'VIP20')}
            onChange={(e) => onPatchProps({ code: e.target.value.toUpperCase() })}
          />
        </div>
      </div>
    );
  }

  if (block.type === 'schedule_timeline') {
    const items = Array.isArray(props.items)
      ? (props.items as Array<{ time?: string; title?: string; meta?: string; tag?: string }>)
      : [];
    const updateItem = (idx: number, patch: Record<string, string>) =>
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div>
          <label className="field-label" htmlFor="ed-sch-sub">Subtitle</label>
          <input
            id="ed-sch-sub"
            className="input"
            value={str('subtitle')}
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Agenda Items ({items.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() =>
              onPatchProps({
                items: [...items, { time: '04:00 PM', title: 'New Session', meta: 'Main Stage · 45 min', tag: 'SESSION' }]
              })
            }
          >
            <Plus size={11} /> Add Slot
          </button>
        </div>
        {items.map((it, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input
                className="input"
                placeholder="Session title"
                value={it.title || ''}
                onChange={(e) => updateItem(idx, { title: e.target.value })}
              />
              {items.length > 1 && (
                <button
                  type="button"
                  className="btn-icon"
                  style={{ color: 'var(--danger)' }}
                  aria-label="Remove schedule item"
                  onClick={() => onPatchProps({ items: items.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={12} />
                </button>
              )}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 90px', gap: 6 }}>
              <input
                className="input mono"
                placeholder="09:00 AM"
                value={it.time || ''}
                onChange={(e) => updateItem(idx, { time: e.target.value })}
              />
              <input
                className="input"
                placeholder="Tag"
                value={it.tag || ''}
                onChange={(e) => updateItem(idx, { tag: e.target.value })}
              />
            </div>
            <input
              className="input"
              placeholder="Location / speaker / notes"
              value={it.meta || ''}
              onChange={(e) => updateItem(idx, { meta: e.target.value })}
            />
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'legal_links') {
    const toggles: Array<{ key: string; label: string }> = [
      { key: 'show_privacy', label: 'Privacy Policy' },
      { key: 'show_terms', label: 'Terms of Service' },
      { key: 'show_refunds', label: 'Refund Policy' },
      { key: 'show_accessibility', label: 'Accessibility Statement' },
      { key: 'show_cookie_settings', label: 'Privacy & Cookie Settings' },
      { key: 'show_delete_account', label: 'Delete Account' }
    ];
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        {onSelectSystemScreen && (
          <button
            type="button"
            className="btn btn-soft btn-sm"
            style={{ width: '100%', height: 30, justifyContent: 'space-between', padding: '0 10px', fontSize: 11.5 }}
            onClick={() => onSelectSystemScreen('legal')}
          >
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
              <ShieldCheck size={13} color="var(--accent)" />
              <span>Edit Policy Text &amp; URLs</span>
            </span>
            <ArrowRight size={12} />
          </button>
        )}
        <div>
          <label className="field-label" htmlFor="ed-leg-sub">Subtitle</label>
          <input
            id="ed-leg-sub"
            className="input"
            value={str('subtitle')}
            placeholder="Transparent privacy, terms, and account controls"
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        {toggles.map((tg) => (
          <div key={tg.key} className="switch-row">
            <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>{tg.label}</span>
            <ToggleSwitch
              checked={props[tg.key] !== false}
              tone="accent"
              label={`Show ${tg.label}`}
              onChange={(next) => onPatchProps({ [tg.key]: next })}
            />
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'quick_action_grid') {
    const cols = props.columns === 3 ? 3 : 4;
    const items = Array.isArray(props.items)
      ? (props.items as Array<{ label?: string; icon?: string; target?: string; color?: string }>)
      : [];
    const updateItem = (idx: number, patch: Record<string, unknown>) =>
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div>
          <span className="field-label">Columns</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            {([4, 3] as const).map((c) => (
              <button
                key={c}
                type="button"
                className={cols === c ? 'active' : ''}
                onClick={() => onPatchProps({ columns: c })}
              >
                {c} Columns
              </button>
            ))}
          </div>
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Shortcut Tiles ({items.length})</span>
          {items.length < 8 && (
            <button
              type="button"
              className="btn btn-sm"
              style={{ height: 22, padding: '0 7px', fontSize: 11 }}
              onClick={() =>
                onPatchProps({
                  items: [...items, { label: 'New Action', icon: 'sparkles', target: screens[0]?.id || 'home', color: '#2563EB' }]
                })
              }
            >
              <Plus size={11} /> Add
            </button>
          )}
        </div>
        {items.map((it, idx) => (
          <div key={idx} style={{ ...compactCardStyle, gap: 5, padding: 6 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
              <NavIconPicker
                compact
                value={it.icon || 'grid'}
                ariaLabel={`Icon for ${it.label || 'shortcut'}`}
                onChange={(nextIcon) => updateItem(idx, { icon: nextIcon })}
              />
              <input
                className="input"
                style={{ height: 24, fontSize: 11, flex: 1, minWidth: 0 }}
                maxLength={18}
                value={it.label || ''}
                placeholder="Label"
                onChange={(e) => updateItem(idx, { label: e.target.value })}
              />
              <input
                type="color"
                aria-label={`Accent color for ${it.label || 'shortcut'}`}
                title="Tile accent color"
                value={/^#[0-9a-fA-F]{6}$/.test(it.color || '') ? it.color : '#2563EB'}
                onChange={(e) => updateItem(idx, { color: e.target.value.toUpperCase() })}
                style={{
                  width: 24,
                  height: 24,
                  padding: 1,
                  border: '1px solid var(--glass-border)',
                  borderRadius: 6,
                  background: 'transparent',
                  cursor: 'pointer',
                  flexShrink: 0
                }}
              />
              {items.length > 2 && (
                <button
                  type="button"
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 22, height: 22 }}
                  aria-label="Remove shortcut"
                  onClick={() => onPatchProps({ items: items.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={11} />
                </button>
              )}
            </div>
            {screens.length > 0 && (
              <StudioSelect
                ariaLabel={`Destination page for ${it.label || 'shortcut'}`}
                value={it.target || screens[0].id}
                onChange={(v) => updateItem(idx, { target: v })}
                options={[
                  ...screens.map((s) => ({ value: s.id, label: `Opens: ${s.title}` })),
                  ...(it.target && !screens.some((s) => s.id === it.target)
                    ? [{ value: it.target, label: `Opens: ${it.target}` }]
                    : [])
                ]}
              />
            )}
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'listing_cards') {
    const layout = str('layout', 'stack');
    const rawBind = (block.data_binding || 'custom').trim().toLowerCase();
    const isCptBind = rawBind === 'wp:cpt' || rawBind.startsWith('wp:cpt_');
    const sourceKind: 'custom' | 'woo:all' | 'wp:latest_posts' | 'wp:cpt' =
      rawBind.startsWith('woo:') ? 'woo:all' : rawBind === 'wp:latest_posts' ? 'wp:latest_posts' : isCptBind ? 'wp:cpt' : 'custom';
    const cptSlug = str('cpt_slug') || (rawBind.startsWith('wp:cpt_') ? rawBind.slice('wp:cpt_'.length) : '');
    const limitVal = Math.max(1, Math.min(20, Number(props.limit ?? 6) || 6));
    const items = Array.isArray(props.items)
      ? (props.items as Array<{
          title?: string;
          price?: string;
          badge?: string;
          location?: string;
          specs?: string[];
          photo?: string;
          image_url?: string;
        }>)
      : [];
    const updateItem = (idx: number, patch: Record<string, unknown>) =>
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div>
          <span className="field-label">Listings Source</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr', gap: 2 }}>
            {(
              [
                { id: 'custom', label: 'Custom Cards' },
                { id: 'woo:all', label: 'WooCommerce Products' },
                { id: 'wp:latest_posts', label: 'WordPress Posts' },
                { id: 'wp:cpt', label: 'Custom WordPress Listings' }
              ] as const
            ).map((src) => (
              <button
                key={src.id}
                type="button"
                className={sourceKind === src.id ? 'active' : ''}
                style={{ fontSize: 10.2, height: 24, padding: '0 4px' }}
                onClick={() => {
                  if (onPatchBlock) {
                    onPatchBlock({
                      data_binding: src.id,
                      props: src.id === 'wp:cpt' && !cptSlug ? { ...props, cpt_slug: 'properties', limit: limitVal } : { ...props, limit: limitVal }
                    });
                  }
                }}
              >
                {src.label}
              </button>
            ))}
          </div>
        </div>
        {sourceKind !== 'custom' && (
          <div style={compactCardStyle}>
            {sourceKind === 'wp:cpt' && (
              <div>
                <label className="field-label" htmlFor="ed-lc-cpt">Listing Type Name (from your plugin)</label>
                <input
                  id="ed-lc-cpt"
                  className="input mono"
                  maxLength={48}
                  value={cptSlug}
                  placeholder="e.g. properties, listings, cars"
                  onChange={(e) => onPatchProps({ cpt_slug: e.target.value.toLowerCase().replace(/[^a-z0-9_-]/g, '') })}
                />
                <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 3, lineHeight: 1.35 }}>
                  Streams live entries from your WordPress custom post type (works with ACF, Houzez, and directory plugins).
                </div>
              </div>
            )}
            <div>
              <label className="field-label" htmlFor="ed-lc-limit">Items to Show</label>
              <input
                id="ed-lc-limit"
                className="input mono"
                type="number"
                min={1}
                max={20}
                value={limitVal}
                onChange={(e) => onPatchProps({ limit: Math.max(1, Math.min(20, Number(e.target.value) || 6)) })}
              />
            </div>
            {sourceKind !== 'wp:cpt' && (
              <div style={{ fontSize: 10.5, color: 'var(--text-soft)', lineHeight: 1.4 }}>
                {sourceKind === 'woo:all'
                  ? 'Automatically pulls live products, prices, images, and attributes from your connected WooCommerce store.'
                  : 'Automatically pulls live WordPress posts, featured photos, and categories from your connected site.'}
              </div>
            )}
          </div>
        )}
        <div>
          <span className="field-label">Card Layout</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            {(
              [
                { id: 'stack', label: 'Large Cards' },
                { id: 'compact', label: 'Compact Rows' }
              ] as const
            ).map((ly) => (
              <button
                key={ly.id}
                type="button"
                className={layout === ly.id ? 'active' : ''}
                onClick={() => onPatchProps({ layout: ly.id })}
              >
                {ly.label}
              </button>
            ))}
          </div>
        </div>
        <div>
          <label className="field-label" htmlFor="ed-lc-sub">Subtitle</label>
          <input
            id="ed-lc-sub"
            className="input"
            value={str('subtitle')}
            placeholder="Verified featured listings"
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        {sourceKind === 'custom' && (
          <>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Listings ({items.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() =>
              onPatchProps({
                items: [
                  ...items,
                  {
                    title: 'New Featured Listing',
                    price: '$2,100/mo',
                    badge: 'NEW',
                    location: 'Downtown · Available Now',
                    specs: ['2 Beds', '2 Baths', '1,180 sqft'],
                    photo: 'realestate'
                  }
                ]
              })
            }
          >
            <Plus size={11} /> Add Listing
          </button>
        </div>
        {items.map((it, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input
                className="input"
                style={{ flex: 1 }}
                placeholder="Listing title"
                value={it.title || ''}
                onChange={(e) => updateItem(idx, { title: e.target.value })}
              />
              {items.length > 1 && (
                <button
                  type="button"
                  className="btn btn-ghost btn-icon-sm"
                  aria-label="Remove listing"
                  onClick={() => onPatchProps({ items: items.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={11} />
                </button>
              )}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
              <input
                className="input"
                placeholder="Price ($1,280,000)"
                value={it.price || ''}
                onChange={(e) => updateItem(idx, { price: e.target.value })}
              />
              <input
                className="input"
                placeholder="Badge (FEATURED)"
                value={it.badge || ''}
                onChange={(e) => updateItem(idx, { badge: e.target.value })}
              />
            </div>
            <input
              className="input"
              placeholder="Location / subtitle"
              value={it.location || ''}
              onChange={(e) => updateItem(idx, { location: e.target.value })}
            />
            <DelimitedInput
              resetKey={`${block.id}-listing-${idx}-specs`}
              placeholder="3 Specs (separated by commas: 3 Beds, 2 Baths, 2,140 sqft)"
              maxItems={3}
              value={Array.isArray(it.specs) ? it.specs : []}
              onCommit={(next) => updateItem(idx, { specs: next })}
            />
            <PhotoPickerField
              label="Listing Photo"
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              photoKey={it.photo || ''}
              imageUrl={it.image_url || ''}
              projectMedia={projectMedia}
              onRefreshProjectMedia={onRefreshProjectMedia}
              onSelectPhoto={(patch) => updateItem(idx, patch)}
              onGoConnect={onGoConnect}
            />
          </div>
        ))}
          </>
        )}
      </div>
    );
  }

  return null;
};
