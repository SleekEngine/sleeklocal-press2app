import React, { useEffect, useState } from 'react';
import { ChevronDown, ChevronRight, Info, Plus, Trash2 } from 'lucide-react';
import type { Block, ProjectMediaItem, Screen, SystemScreenId } from '../types';
import { StudioSelect, ToggleSwitch } from './StudioControls';
import { BlockContentEditorsCards } from './design/BlockContentEditorsCards';
import { DelimitedInput } from './design/DelimitedFields';
import { PhotoPickerField } from './design/PhotoPickerPopover';

interface BlockContentEditorsProps {
  block: Block;
  screens: Screen[];
  projectSlug: string;
  wpUrl?: string;
  projectMedia: ProjectMediaItem[];
  customIconDataUrl?: string;
  onRefreshProjectMedia?: () => Promise<void>;
  onGoConnect?: () => void;
  onSelectSystemScreen?: (id: SystemScreenId | null) => void;
  onPatchProps: (patch: Record<string, unknown>) => void;
  onPatchBlock: (patch: Partial<Block>) => void;
}

const CONTACT_FIELD_CHOICES = ['Name', 'Email', 'Phone', 'Message'];

function canonicalContactFieldKey(label: string): string {
  const low = label.trim().toLowerCase();
  if (low.includes('email')) return 'email';
  if (low.includes('phone') || low.includes('tel') || low.includes('mobile')) return 'phone';
  if (low.includes('name')) return 'name';
  if (low.includes('message') || low.includes('note') || low.includes('question') || low.includes('detail')) return 'message';
  return low;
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

export const BlockContentEditors: React.FC<BlockContentEditorsProps> = ({
  block,
  screens,
  projectSlug,
  wpUrl = '',
  projectMedia,
  customIconDataUrl,
  onRefreshProjectMedia,
  onGoConnect,
  onSelectSystemScreen,
  onPatchProps,
  onPatchBlock
}) => {
  const props = (block.props || {}) as Record<string, unknown>;
  const str = (k: string, fb = '') => (typeof props[k] === 'string' ? (props[k] as string) : fb);
  const boolProp = (k: string, fb: boolean) => (typeof props[k] === 'boolean' ? (props[k] as boolean) : fb);
  const [pdpMoreOpen, setPdpMoreOpen] = useState(false);
  const refreshMedia = onRefreshProjectMedia || (async () => {});

  useEffect(() => {
    setPdpMoreOpen(false);
  }, [block.id, projectSlug]);

  if (block.type === 'product_detail') {
    const preset = str('pdp_preset', 'classic');
    const detailsStyle = str('details_style', 'tabs');
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        <div>
          <span className="field-label">Style Preset</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
            {(
              [
                { id: 'classic', label: 'Classic' },
                { id: 'editorial', label: 'Editorial' },
                { id: 'compact', label: 'Compact' }
              ] as const
            ).map((opt) => (
              <button
                key={opt.id}
                type="button"
                className={preset === opt.id ? 'active' : ''}
                onClick={() => onPatchProps({ pdp_preset: opt.id })}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>

        <div>
          <span className="field-label">Details Layout</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            {(
              [
                { id: 'tabs', label: 'Tabs' },
                { id: 'accordion', label: 'Accordion' }
              ] as const
            ).map((opt) => (
              <button
                key={opt.id}
                type="button"
                className={detailsStyle === opt.id ? 'active' : ''}
                onClick={() => onPatchProps({ details_style: opt.id })}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>

        <div style={{ ...compactCardStyle, gap: 8 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span style={{ fontSize: 12, fontWeight: 500 }}>Buy Now Button</span>
            <ToggleSwitch
              checked={boolProp('show_buy_now', true)}
              onChange={(next) => onPatchProps({ show_buy_now: next })}
              label="Show Buy Now button"
            />
          </div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span style={{ fontSize: 12, fontWeight: 500 }}>Quantity Stepper</span>
            <ToggleSwitch
              checked={boolProp('show_qty_stepper', true)}
              onChange={(next) => onPatchProps({ show_qty_stepper: next })}
              label="Show quantity stepper"
            />
          </div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span style={{ fontSize: 12, fontWeight: 500 }}>Delivery &amp; Trust Bar</span>
            <ToggleSwitch
              checked={boolProp('show_trust_bar', true)}
              onChange={(next) => onPatchProps({ show_trust_bar: next })}
              label="Show delivery and trust bar"
            />
          </div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span style={{ fontSize: 12, fontWeight: 500 }}>Product Specs Table</span>
            <ToggleSwitch
              checked={boolProp('show_specs', true)}
              onChange={(next) => onPatchProps({ show_specs: next })}
              label="Show product specifications table"
            />
          </div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span style={{ fontSize: 12, fontWeight: 500 }}>Customer Reviews</span>
            <ToggleSwitch
              checked={boolProp('show_reviews', true)}
              onChange={(next) => onPatchProps({ show_reviews: next })}
              label="Show customer reviews"
            />
          </div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span style={{ fontSize: 12, fontWeight: 500 }}>Related Products</span>
            <ToggleSwitch
              checked={boolProp('show_related', true)}
              onChange={(next) => onPatchProps({ show_related: next })}
              label="Show related products"
            />
          </div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <span style={{ fontSize: 12, fontWeight: 500 }}>Recently Viewed</span>
            <ToggleSwitch
              checked={boolProp('show_recent', true)}
              onChange={(next) => onPatchProps({ show_recent: next })}
              label="Show recently viewed strip"
            />
          </div>
        </div>

        <div style={{ ...compactCardStyle, padding: 0, overflow: 'hidden' }}>
          <button
            type="button"
            onClick={() => setPdpMoreOpen((v) => !v)}
            aria-expanded={pdpMoreOpen}
            style={{
              width: '100%',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              padding: '8px 10px',
              background: 'transparent',
              border: 'none',
              color: 'var(--text-primary)',
              fontSize: 11.5,
              fontWeight: 600,
              cursor: 'pointer'
            }}
          >
            <span>More Options</span>
            {pdpMoreOpen ? <ChevronDown size={13} /> : <ChevronRight size={13} />}
          </button>
          {pdpMoreOpen && (
            <div style={{ padding: '0 10px 10px', display: 'flex', flexDirection: 'column', gap: 8, borderTop: '1px solid var(--glass-border)', paddingTop: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                <span style={{ fontSize: 11.5, fontWeight: 500 }}>Show SKU &amp; Stock Badge</span>
                <ToggleSwitch
                  checked={boolProp('show_sku_stock', true)}
                  onChange={(next) => onPatchProps({ show_sku_stock: next })}
                  label="Show SKU and stock badge"
                />
              </div>
              <div>
                <label className="field-label" htmlFor="ed-pdp-trust-1">Trust Line 1</label>
                <input
                  id="ed-pdp-trust-1"
                  className="input"
                  value={str('trust_item_1', 'Free shipping on qualifying orders')}
                  placeholder="Free shipping on qualifying orders"
                  onChange={(e) => onPatchProps({ trust_item_1: e.target.value })}
                />
              </div>
              <div>
                <label className="field-label" htmlFor="ed-pdp-trust-2">Trust Line 2</label>
                <input
                  id="ed-pdp-trust-2"
                  className="input"
                  value={str('trust_item_2', '30-day easy returns · Secure checkout')}
                  placeholder="30-day easy returns · Secure checkout"
                  onChange={(e) => onPatchProps({ trust_item_2: e.target.value })}
                />
              </div>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, paddingTop: 4, borderTop: '1px solid var(--glass-border)' }}>
                <span style={{ fontSize: 11.5, fontWeight: 500 }}>Show Size Guide</span>
                <ToggleSwitch
                  checked={boolProp('show_size_guide', false)}
                  onChange={(next) => onPatchProps({ show_size_guide: next })}
                  label="Show size guide sheet link"
                />
              </div>
              {boolProp('show_size_guide', false) && (
                <div>
                  <label className="field-label" htmlFor="ed-pdp-size-slug">WordPress Page Slug</label>
                  <input
                    id="ed-pdp-size-slug"
                    className="input mono"
                    maxLength={80}
                    value={str('size_guide_slug', 'size-guide')}
                    placeholder="size-guide"
                    onChange={(e) =>
                      onPatchProps({
                        size_guide_slug: e.target.value.toLowerCase().replace(/[^a-z0-9-_]/g, '')
                      })
                    }
                  />
                  <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 3 }}>
                    Loads your live WordPress page inside a native modal sheet (with built-in size chart fallback).
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    );
  }

  if (block.type === 'category_grid') {
    const cols = Number(props.columns) === 3 ? 3 : 2;
    const cardStyle = str('card_style', 'photo_overlay') === 'clean_tile' ? 'clean_tile' : 'photo_overlay';
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
        <div>
          <span className="field-label">Columns</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            {([2, 3] as const).map((c) => (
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
        <div>
          <span className="field-label">Card Style</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            {(
              [
                { id: 'photo_overlay', label: 'Photo Overlay' },
                { id: 'clean_tile', label: 'Clean Tile' }
              ] as const
            ).map((opt) => (
              <button
                key={opt.id}
                type="button"
                className={cardStyle === opt.id ? 'active' : ''}
                onClick={() => onPatchProps({ card_style: opt.id })}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>
        <div className="switch-row">
          <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Show Item Count</span>
          <ToggleSwitch
            checked={boolProp('show_count', true)}
            tone="accent"
            label="Show category item count badge"
            onChange={(next) => onPatchProps({ show_count: next })}
          />
        </div>
        <div className="switch-row">
          <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Show Subcategories</span>
          <ToggleSwitch
            checked={boolProp('show_subcategories', true)}
            tone="accent"
            label="Enable parent to child subcategory drill-down"
            onChange={(next) => onPatchProps({ show_subcategories: next })}
          />
        </div>
      </div>
    );
  }

  if (block.type === 'image_gallery') {
    const layout = str('layout', 'grid_2');
    const aspect = str('aspect', 'square');
    const items = Array.isArray(props.items)
      ? (props.items as Array<{ photo?: string; image_url?: string; caption?: string }>)
      : [
          { photo: 'hero-desk', caption: 'Studio Desk Collection' },
          { photo: 'keyboard', caption: 'Precision Tactile Craft' },
          { photo: 'headphones', caption: 'Acoustic Focus Series' },
          { photo: 'pourover', caption: 'Morning Ritual Pieces' }
        ];
    const updateItem = (idx: number, patch: Record<string, unknown>) =>
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
        <div>
          <span className="field-label">Layout</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
            {(
              [
                { id: 'grid_2', label: '2-Col Grid' },
                { id: 'grid_3', label: '3-Col Grid' },
                { id: 'strip', label: 'Horizontal' }
              ] as const
            ).map((opt) => (
              <button
                key={opt.id}
                type="button"
                className={layout === opt.id ? 'active' : ''}
                style={{ fontSize: 10, height: 24, padding: '0 2px' }}
                onClick={() => onPatchProps({ layout: opt.id })}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>
        <div>
          <span className="field-label">Aspect Ratio</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
            {(
              [
                { id: 'square', label: 'Square' },
                { id: 'portrait', label: 'Portrait' },
                { id: 'wide', label: 'Wide' }
              ] as const
            ).map((opt) => (
              <button
                key={opt.id}
                type="button"
                className={aspect === opt.id ? 'active' : ''}
                style={{ fontSize: 10.5, height: 24 }}
                onClick={() => onPatchProps({ aspect: opt.id })}
              >
                {opt.label}
              </button>
            ))}
          </div>
        </div>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Gallery Photos ({items.length})</span>
          {items.length < 12 && (
            <button
              type="button"
              className="btn btn-sm"
              style={{ height: 22, padding: '0 7px', fontSize: 11 }}
              onClick={() =>
                onPatchProps({
                  items: [...items, { photo: 'editorial', caption: `Photo ${items.length + 1}` }]
                })
              }
            >
              <Plus size={11} /> Add Photo
            </button>
          )}
        </div>
        {items.map((it, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span style={{ fontSize: 10.5, fontWeight: 600, color: 'var(--text-soft)' }}>Photo {idx + 1}</span>
              {items.length > 1 && (
                <button
                  type="button"
                  className="btn-icon"
                  style={{ color: 'var(--danger)' }}
                  aria-label="Remove gallery photo"
                  onClick={() => onPatchProps({ items: items.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={11} />
                </button>
              )}
            </div>
            <PhotoPickerField
              label="Image"
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              photoKey={it.photo || ''}
              imageUrl={it.image_url || ''}
              projectMedia={projectMedia}
              onRefreshProjectMedia={refreshMedia}
              onSelectPhoto={(patch) => updateItem(idx, patch)}
              onGoConnect={onGoConnect}
            />
            <input
              className="input"
              placeholder="Optional caption"
              value={it.caption || ''}
              onChange={(e) => updateItem(idx, { caption: e.target.value })}
            />
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'menu_list') {
    const isWoo = (block.data_binding || '').toLowerCase().startsWith('woo:');
    const buttonAction = str('button_action', 'quick_add') === 'book' ? 'book' : 'quick_add';
    const items = Array.isArray(props.items)
      ? (props.items as Array<{
          title?: string;
          price?: string;
          tag?: string;
          desc?: string;
          photo?: string;
          image_url?: string;
        }>)
      : [
          { title: 'Signature Pour-Over Flight', price: '$14', tag: '15 min', desc: 'Three single-origin seasonal roasts.', photo: 'pourover' },
          { title: 'Artisan Sourdough Tartine', price: '$16', tag: 'Vegan', desc: 'Whipped cashew ricotta and figs.', photo: 'restaurant' }
        ];
    const updateItem = (idx: number, patch: Record<string, unknown>) =>
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
        <div>
          <span className="field-label">Content Source</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            <button
              type="button"
              className={!isWoo ? 'active' : ''}
              onClick={() => onPatchBlock({ data_binding: 'custom' })}
            >
              Custom List
            </button>
            <button
              type="button"
              className={isWoo ? 'active' : ''}
              onClick={() => onPatchBlock({ data_binding: 'woo:all' })}
            >
              WooCommerce
            </button>
          </div>
        </div>
        <div className="switch-row">
          <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Show Photos</span>
          <ToggleSwitch
            checked={boolProp('show_photos', true)}
            tone="accent"
            label="Show 64x64 item thumbnails"
            onChange={(next) => onPatchProps({ show_photos: next })}
          />
        </div>
        <div>
          <span className="field-label">Button Action</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            <button
              type="button"
              className={buttonAction === 'quick_add' ? 'active' : ''}
              onClick={() => onPatchProps({ button_action: 'quick_add' })}
            >
              Quick Add +
            </button>
            <button
              type="button"
              className={buttonAction === 'book' ? 'active' : ''}
              onClick={() => onPatchProps({ button_action: 'book' })}
            >
              Book Now
            </button>
          </div>
        </div>
        {!isWoo ? (
          <>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span className="field-label" style={{ marginBottom: 0 }}>Menu / Service Items ({items.length})</span>
              {items.length < 12 && (
                <button
                  type="button"
                  className="btn btn-sm"
                  style={{ height: 22, padding: '0 7px', fontSize: 11 }}
                  onClick={() =>
                    onPatchProps({
                      items: [
                        ...items,
                        { title: 'New Item', price: '$24', tag: '30 min', desc: 'Short appetizing or service description.', photo: 'restaurant' }
                      ]
                    })
                  }
                >
                  <Plus size={11} /> Add Item
                </button>
              )}
            </div>
            {items.map((it, idx) => (
              <div key={idx} style={compactCardStyle}>
                <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                  <input
                    className="input"
                    style={{ flex: 1 }}
                    placeholder="Item title"
                    value={it.title || ''}
                    onChange={(e) => updateItem(idx, { title: e.target.value })}
                  />
                  {items.length > 1 && (
                    <button
                      type="button"
                      className="btn-icon"
                      style={{ color: 'var(--danger)' }}
                      aria-label="Remove menu item"
                      onClick={() => onPatchProps({ items: items.filter((_, i) => i !== idx) })}
                    >
                      <Trash2 size={11} />
                    </button>
                  )}
                </div>
                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
                  <input
                    className="input mono"
                    placeholder="$18"
                    value={it.price || ''}
                    onChange={(e) => updateItem(idx, { price: e.target.value })}
                  />
                  <input
                    className="input"
                    placeholder="45 min / Vegan"
                    value={it.tag || ''}
                    onChange={(e) => updateItem(idx, { tag: e.target.value })}
                  />
                </div>
                <input
                  className="input"
                  placeholder="Short description"
                  value={it.desc || ''}
                  onChange={(e) => updateItem(idx, { desc: e.target.value })}
                />
                {boolProp('show_photos', true) && (
                  <PhotoPickerField
                    label="Item Photo"
                    projectSlug={projectSlug}
                    wpUrl={wpUrl}
                    photoKey={it.photo || ''}
                    imageUrl={it.image_url || ''}
                    projectMedia={projectMedia}
                    onRefreshProjectMedia={refreshMedia}
                    onSelectPhoto={(patch) => updateItem(idx, patch)}
                    onGoConnect={onGoConnect}
                  />
                )}
              </div>
            ))}
          </>
        ) : (
          <div style={{ fontSize: 10.5, color: 'var(--text-soft)', lineHeight: 1.4 }}>
            Automatically syncs live products, photos, prices, and 1-tap cart additions from your connected WooCommerce store.
          </div>
        )}
      </div>
    );
  }

  if (block.type === 'newsletter_card') {
    const cardStyle = str('card_style', 'soft_tint') === 'brand_gradient' ? 'brand_gradient' : 'soft_tint';
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
        <div>
          <label className="field-label" htmlFor="ed-nl-inc">Short Incentive</label>
          <input
            id="ed-nl-inc"
            className="input"
            value={str('incentive', 'Get 10% off your first order & early access to new drops.')}
            placeholder="Get 10% off your first order"
            onChange={(e) => onPatchProps({ incentive: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-nl-btn">Button Label</label>
          <input
            id="ed-nl-btn"
            className="input"
            maxLength={28}
            value={str('button_label', 'Subscribe')}
            placeholder="Subscribe"
            onChange={(e) => onPatchProps({ button_label: e.target.value })}
          />
        </div>
        <div>
          <span className="field-label">Card Style</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            <button
              type="button"
              className={cardStyle === 'soft_tint' ? 'active' : ''}
              onClick={() => onPatchProps({ card_style: 'soft_tint' })}
            >
              Soft Tint
            </button>
            <button
              type="button"
              className={cardStyle === 'brand_gradient' ? 'active' : ''}
              onClick={() => onPatchProps({ card_style: 'brand_gradient' })}
            >
              Brand Gradient
            </button>
          </div>
        </div>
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
      </div>
    );
  }

  if (block.type === 'order_status_card') {
    const previewState = str('preview_state', 'processing');
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
        <div className="switch-row">
          <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Show on Home when active</span>
          <ToggleSwitch
            checked={boolProp('show_on_home', true)}
            tone="accent"
            label="Show active order banner on Home"
            onChange={(next) => onPatchProps({ show_on_home: next })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-osc-label">Banner Label</label>
          <input
            id="ed-osc-label"
            className="input"
            maxLength={48}
            value={str('label', 'Active Order')}
            placeholder="Active Order"
            onChange={(e) => onPatchProps({ label: e.target.value })}
          />
        </div>
        <div>
          <span className="field-label">Studio Preview State</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
            {(
              [
                { id: 'processing', label: 'Processing' },
                { id: 'shipped', label: 'Shipped' },
                { id: 'hidden', label: 'Hidden' }
              ] as const
            ).map((st) => (
              <button
                key={st.id}
                type="button"
                className={previewState === st.id ? 'active' : ''}
                style={{ fontSize: 10.2, height: 24, padding: '0 2px' }}
                onClick={() => onPatchProps({ preview_state: st.id })}
              >
                {st.label}
              </button>
            ))}
          </div>
          <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 4, lineHeight: 1.35 }}>
            In the real mobile app, this card automatically appears only when a signed-in customer has an active order.
          </div>
        </div>
      </div>
    );
  }

  if (block.type === 'before_after') {
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
        <PhotoPickerField
          label="Before Photo"
          projectSlug={projectSlug}
          wpUrl={wpUrl}
          photoKey={str('before_photo', 'salon')}
          imageUrl={str('before_image_url')}
          projectMedia={projectMedia}
          onRefreshProjectMedia={refreshMedia}
          onSelectPhoto={(patch) =>
            onPatchProps({
              ...(patch.photo !== undefined ? { before_photo: patch.photo } : {}),
              ...(patch.image_url !== undefined ? { before_image_url: patch.image_url } : {})
            })
          }
          onGoConnect={onGoConnect}
        />
        <PhotoPickerField
          label="After Photo"
          projectSlug={projectSlug}
          wpUrl={wpUrl}
          photoKey={str('after_photo', 'editorial')}
          imageUrl={str('after_image_url')}
          projectMedia={projectMedia}
          onRefreshProjectMedia={refreshMedia}
          onSelectPhoto={(patch) =>
            onPatchProps({
              ...(patch.photo !== undefined ? { after_photo: patch.photo } : {}),
              ...(patch.image_url !== undefined ? { after_image_url: patch.image_url } : {})
            })
          }
          onGoConnect={onGoConnect}
        />
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
          <div>
            <label className="field-label" htmlFor="ed-ba-before">Before Label</label>
            <input
              id="ed-ba-before"
              className="input"
              maxLength={24}
              value={str('before_label', 'Before')}
              onChange={(e) => onPatchProps({ before_label: e.target.value })}
            />
          </div>
          <div>
            <label className="field-label" htmlFor="ed-ba-after">After Label</label>
            <input
              id="ed-ba-after"
              className="input"
              maxLength={24}
              value={str('after_label', 'After')}
              onChange={(e) => onPatchProps({ after_label: e.target.value })}
            />
          </div>
        </div>
        <div>
          <label className="field-label" htmlFor="ed-ba-cap">Caption (optional)</label>
          <input
            id="ed-ba-cap"
            className="input"
            maxLength={120}
            value={str('caption')}
            placeholder="Drag left or right to compare"
            onChange={(e) => onPatchProps({ caption: e.target.value })}
          />
        </div>
      </div>
    );
  }
  const renderFitAndFocal = () => (
    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
      <div>
        <span className="field-label">Crop Style</span>
        <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
          {(['cover', 'contain'] as const).map((fit) => (
            <button
              key={fit}
              type="button"
              className={(str('image_fit', 'cover') === fit ? 'active' : '')}
              onClick={() => onPatchProps({ image_fit: fit })}
            >
              {fit === 'cover' ? 'Fill' : 'Fit'}
            </button>
          ))}
        </div>
      </div>
      <div>
        <span className="field-label">Photo Focus</span>
        <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
          {(['top', 'center', 'bottom'] as const).map((fp) => (
            <button
              key={fp}
              type="button"
              className={(str('image_focal', 'center') === fp ? 'active' : '')}
              style={{ padding: '0 2px', fontSize: 10.5 }}
              onClick={() => onPatchProps({ image_focal: fp })}
            >
              {fp === 'top' ? 'Top' : fp === 'bottom' ? 'Bot' : 'Mid'}
            </button>
          ))}
        </div>
      </div>
    </div>
  );

  if (block.type === 'video_spotlight') {
    const videoUrl = str('video_url');
    return (
      <>
        <div>
          <label className="field-label" htmlFor="ed-vid-url">Video Link (YouTube, Vimeo, or video)</label>
          <input
            id="ed-vid-url"
            className="input mono"
            placeholder="Paste your YouTube or Vimeo link"
            value={videoUrl}
            onChange={(e) => {
              const nextUrl = e.target.value.trim();
              const curSub = str('subtitle').trim();
              const patch: Record<string, unknown> = { video_url: nextUrl };
              if (nextUrl && (!curSub || /^paste your youtube or vimeo link$/i.test(curSub))) {
                patch.subtitle = 'Watch product walkthrough';
              }
              onPatchProps(patch);
            }}
          />
          {videoUrl === '' && (
            <div style={{ fontSize: 10.5, color: 'var(--warn-text)', marginTop: 4 }}>
              Paste a real video URL before publishing to App Store / Play Store.
            </div>
          )}
        </div>
        <div>
          <label className="field-label" htmlFor="ed-vid-sub">Subtitle</label>
          <input
            id="ed-vid-sub"
            className="input"
            value={str('subtitle')}
            placeholder="Watch the 90-second product walkthrough"
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
          <div>
            <label className="field-label" htmlFor="ed-vid-badge">Badge</label>
            <input
              id="ed-vid-badge"
              className="input"
              maxLength={24}
              value={str('badge', 'VIDEO')}
              onChange={(e) => onPatchProps({ badge: e.target.value })}
            />
          </div>
          <div>
            <label className="field-label" htmlFor="ed-vid-dur">Duration</label>
            <input
              id="ed-vid-dur"
              className="input mono"
              maxLength={12}
              value={str('duration', '1:45')}
              onChange={(e) => onPatchProps({ duration: e.target.value })}
            />
          </div>
        </div>
        <PhotoPickerField
          label="Poster Photo"
          projectSlug={projectSlug}
          wpUrl={wpUrl}
          photoKey={str('photo')}
          imageUrl={str('image_url')}
          projectMedia={projectMedia}
          onRefreshProjectMedia={refreshMedia}
          onSelectPhoto={(patch) => onPatchProps(patch)}
          onGoConnect={onGoConnect}
        />
        {renderFitAndFocal()}
      </>
    );
  }

  if (block.type === 'hero_slider' || block.type === 'cta_banner' || block.type === 'checkout_handoff') {
    const ctaKey = block.type === 'checkout_handoff' ? 'button_label' : 'cta_label';
    const heroStyle = str('hero_style', 'card');
    const ctaPreset = str('cta_preset', 'soft_split');
    type HeroSlideEdit = {
      title?: string;
      subtitle?: string;
      badge?: string;
      cta_label?: string;
      image_url?: string;
      photo?: string;
      action_target?: string;
    };
    const rawSlides = Array.isArray(props.slides)
      ? (props.slides as HeroSlideEdit[]).filter((s) => s && typeof s === 'object').slice(0, 5)
      : [];
    const hasMultiSlides = block.type === 'hero_slider' && rawSlides.length > 1;
    const addHeroSlide = () => {
      const baseSlides: HeroSlideEdit[] =
        rawSlides.length > 0
          ? rawSlides
          : [
              {
                title: block.title,
                subtitle: str('subtitle'),
                badge: str('badge'),
                cta_label: str('cta_label', 'Explore'),
                image_url: str('image_url'),
                photo: str('photo'),
                action_target: block.action?.target || ''
              }
            ];
      if (baseSlides.length >= 5) return;
      onPatchProps({
        slides: [
          ...baseSlides,
          {
            title: `Featured Slide ${baseSlides.length + 1}`,
            subtitle: 'Limited seasonal spotlight.',
            badge: 'NEW',
            cta_label: 'Explore',
            photo: baseSlides.length % 2 === 1 ? 'headphones' : 'keyboard',
            action_target: screens[0]?.id || 'home'
          }
        ]
      });
    };
    const updateHeroSlide = (idx: number, patch: Partial<HeroSlideEdit>) => {
      const nextSlides = rawSlides.map((s, i) => (i === idx ? { ...s, ...patch } : s));
      if (idx === 0) {
        onPatchProps({
          slides: nextSlides,
          ...(patch.subtitle !== undefined ? { subtitle: patch.subtitle } : {}),
          ...(patch.badge !== undefined ? { badge: patch.badge } : {}),
          ...(patch.cta_label !== undefined ? { cta_label: patch.cta_label } : {}),
          ...(patch.image_url !== undefined ? { image_url: patch.image_url } : {}),
          ...(patch.photo !== undefined ? { photo: patch.photo } : {})
        });
      } else {
        onPatchProps({ slides: nextSlides });
      }
    };
    return (
      <>
        {block.type === 'cta_banner' && (
          <div>
            <span className="field-label">Card Style</span>
            <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
              {(
                [
                  { id: 'gradient_card', label: 'Gradient Card' },
                  { id: 'soft_split', label: 'Soft Split' },
                  { id: 'minimal_bar', label: 'Minimal Bar' }
                ] as const
              ).map((presetOpt) => (
                <button
                  key={presetOpt.id}
                  type="button"
                  className={ctaPreset === presetOpt.id ? 'active' : ''}
                  style={{ fontSize: 10, height: 24, padding: '0 2px' }}
                  onClick={() => onPatchProps({ cta_preset: presetOpt.id })}
                >
                  {presetOpt.label}
                </button>
              ))}
            </div>
          </div>
        )}
        {block.type === 'hero_slider' && (
          <>
            <div>
              <span className="field-label">Top Banner Style</span>
              <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                {(
                  [
                    { id: 'card', label: 'Card' },
                    { id: 'full_bleed', label: 'Full-Width' },
                    { id: 'split_promo', label: 'Split Promo' }
                  ] as const
                ).map((hs) => (
                  <button
                    key={hs.id}
                    type="button"
                    className={heroStyle === hs.id ? 'active' : ''}
                    style={{ fontSize: 10.2, height: 24, padding: '0 2px' }}
                    onClick={() => onPatchProps({ hero_style: hs.id })}
                  >
                    {hs.label}
                  </button>
                ))}
              </div>
            </div>
            {!hasMultiSlides && (
              <div>
                <label className="field-label" htmlFor="ed-hero-badge">Badge</label>
                <input
                  id="ed-hero-badge"
                  className="input"
                  maxLength={32}
                  value={str('badge')}
                  placeholder="NEW COLLECTION"
                  onChange={(e) => onPatchProps({ badge: e.target.value })}
                />
              </div>
            )}
          </>
        )}
        {!hasMultiSlides && (
          <>
            <div>
              <label className="field-label" htmlFor="ed-hero-sub">
                {block.type === 'checkout_handoff' ? 'Helper Note' : 'Subtitle'}
              </label>
              <textarea
                id="ed-hero-sub"
                className="textarea"
                rows={2}
                value={block.type === 'checkout_handoff' ? str('note') : str('subtitle')}
                onChange={(e) =>
                  onPatchProps(block.type === 'checkout_handoff' ? { note: e.target.value } : { subtitle: e.target.value })
                }
              />
            </div>
            <div>
              <label className="field-label" htmlFor="ed-hero-cta">Button Label</label>
              <input
                id="ed-hero-cta"
                className="input"
                maxLength={48}
                value={str(ctaKey, block.type === 'checkout_handoff' ? 'Proceed to Secure Checkout' : 'Explore')}
                onChange={(e) => onPatchProps({ [ctaKey]: e.target.value })}
              />
            </div>
          </>
        )}
        {block.type === 'hero_slider' && (
          <>
            {!hasMultiSlides ? (
              <>
                <PhotoPickerField
                  label="Hero Photo"
                  projectSlug={projectSlug}
                  wpUrl={wpUrl}
                  photoKey={str('photo')}
                  imageUrl={str('image_url')}
                  projectMedia={projectMedia}
                  onRefreshProjectMedia={refreshMedia}
                  onSelectPhoto={(patch) => onPatchProps(patch)}
                  onGoConnect={onGoConnect}
                />
                {renderFitAndFocal()}
                <button
                  type="button"
                  className="btn btn-soft btn-sm"
                  style={{ alignSelf: 'flex-start', height: 26, fontSize: 11 }}
                  onClick={addHeroSlide}
                >
                  <Plus size={11} /> Add Slide (Carousel)
                </button>
              </>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span className="field-label" style={{ marginBottom: 0 }}>Carousel Slides ({rawSlides.length}/5)</span>
                  {rawSlides.length < 5 && (
                    <button
                      type="button"
                      className="btn btn-sm"
                      style={{ height: 22, padding: '0 7px', fontSize: 11 }}
                      onClick={addHeroSlide}
                    >
                      <Plus size={11} /> Add Slide
                    </button>
                  )}
                </div>
                {rawSlides.map((sl, idx) => (
                  <div key={idx} style={compactCardStyle}>
                    <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                      <input
                        className="input"
                        placeholder={`Slide ${idx + 1} Headline`}
                        value={sl.title || ''}
                        onChange={(e) => updateHeroSlide(idx, { title: e.target.value })}
                      />
                      {rawSlides.length > 1 && (
                        <button
                          type="button"
                          className="btn-icon"
                          style={{ color: 'var(--danger)' }}
                          aria-label={`Remove slide ${idx + 1}`}
                          onClick={() => {
                            const kept = rawSlides.filter((_, i) => i !== idx);
                            onPatchProps({ slides: kept.length <= 1 ? undefined : kept });
                          }}
                        >
                          <Trash2 size={12} />
                        </button>
                      )}
                    </div>
                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 5 }}>
                      <input
                        className="input"
                        placeholder="Badge"
                        value={sl.badge || ''}
                        onChange={(e) => updateHeroSlide(idx, { badge: e.target.value })}
                      />
                      <input
                        className="input"
                        placeholder="Button Label"
                        value={sl.cta_label || ''}
                        onChange={(e) => updateHeroSlide(idx, { cta_label: e.target.value })}
                      />
                    </div>
                    <input
                      className="input"
                      placeholder="Subtitle"
                      value={sl.subtitle || ''}
                      onChange={(e) => updateHeroSlide(idx, { subtitle: e.target.value })}
                    />
                    <PhotoPickerField
                      label={`Slide ${idx + 1} Photo`}
                      projectSlug={projectSlug}
                      wpUrl={wpUrl}
                      photoKey={sl.photo || ''}
                      imageUrl={sl.image_url || ''}
                      projectMedia={projectMedia}
                      onRefreshProjectMedia={refreshMedia}
                      onSelectPhoto={(patch) => updateHeroSlide(idx, patch)}
                      onGoConnect={onGoConnect}
                    />
                    {screens.length > 0 && (
                      <StudioSelect
                        ariaLabel={`Slide ${idx + 1} tap destination`}
                        value={sl.action_target || ''}
                        onChange={(v) => updateHeroSlide(idx, { action_target: v })}
                        options={[
                          { value: '', label: 'Use section tap action' },
                          ...screens.map((s) => ({ value: s.id, label: `Open → ${s.title}` }))
                        ]}
                      />
                    )}
                  </div>
                ))}
                {renderFitAndFocal()}
              </div>
            )}
          </>
        )}
      </>
    );
  }

  if (block.type === 'header') {
    const hdrStyle = str('header_style', 'standard');
    const logoDisplay = str('logo_display', 'text');
    const logoUrl = str('logo_url');
    return (
      <>
        <div>
          <span className="field-label">Header Style</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
            {(
              [
                { id: 'standard', label: 'Standard' },
                { id: 'search', label: 'Search Bar' },
                { id: 'editorial', label: 'Editorial' }
              ] as const
            ).map((hs) => (
              <button
                key={hs.id}
                type="button"
                className={hdrStyle === hs.id ? 'active' : ''}
                style={{ fontSize: 10.2, height: 24, padding: '0 2px' }}
                onClick={() => onPatchProps({ header_style: hs.id })}
              >
                {hs.label}
              </button>
            ))}
          </div>
        </div>
        <div>
          <span className="field-label">Brand Display</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
            {(
              [
                { id: 'text', label: 'Text' },
                { id: 'logo_text', label: 'Logo + Text' },
                { id: 'logo_only', label: 'Logo Only' }
              ] as const
            ).map((ld) => (
              <button
                key={ld.id}
                type="button"
                className={logoDisplay === ld.id ? 'active' : ''}
                style={{ fontSize: 10.2, height: 24, padding: '0 2px' }}
                onClick={() => onPatchProps({ logo_display: ld.id })}
              >
                {ld.label}
              </button>
            ))}
          </div>
        </div>
        {(logoDisplay === 'logo_text' || logoDisplay === 'logo_only') && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <PhotoPickerField
              label="Brand Logo"
              logoMode
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              imageUrl={logoUrl}
              fallbackPhoto={customIconDataUrl}
              emptyLabel={customIconDataUrl ? 'Using App Icon' : 'App Icon / Letters'}
              projectMedia={projectMedia}
              onRefreshProjectMedia={refreshMedia}
              onSelectPhoto={(patch) => onPatchProps({ logo_url: patch.image_url ?? '' })}
              onGoConnect={onGoConnect}
            />
            {customIconDataUrl && logoUrl !== '' && (
              <button
                type="button"
                className="btn btn-soft btn-sm"
                style={{ alignSelf: 'flex-start', height: 24, fontSize: 10.5 }}
                onClick={() => onPatchProps({ logo_url: '' })}
              >
                Use App Icon
              </button>
            )}
          </div>
        )}
        {hdrStyle === 'search' && (
          <div>
            <label className="field-label" htmlFor="ed-hdr-search">Search Placeholder</label>
            <input
              id="ed-hdr-search"
              className="input"
              value={str('search_placeholder')}
              placeholder="Search products, brands, or topics..."
              onChange={(e) => onPatchProps({ search_placeholder: e.target.value })}
            />
          </div>
        )}
        <div>
          <label className="field-label" htmlFor="ed-hdr-sub">
            {hdrStyle === 'editorial' ? 'Small Top Label' : 'Subtitle'}
          </label>
          <input
            id="ed-hdr-sub"
            className="input"
            value={str('subtitle')}
            placeholder={hdrStyle === 'editorial' ? 'Daily Edition · Est. 2026' : 'Optional tagline'}
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-hdr-badge">Right Pill Label</label>
          <input
            id="ed-hdr-badge"
            className="input"
            maxLength={24}
            value={str('right_badge')}
            placeholder="e.g. Cart"
            onChange={(e) => onPatchProps({ right_badge: e.target.value })}
          />
        </div>
      </>
    );
  }

  if (block.type === 'rich_text') {
    return (
      <>
        <div>
          <label className="field-label" htmlFor="ed-rt-sub">Subtitle</label>
          <input
            id="ed-rt-sub"
            className="input"
            value={str('subtitle')}
            placeholder="Small label above title (optional)"
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-rt-body">Text Content (Markdown Supported)</label>
          <textarea
            id="ed-rt-body"
            className="textarea"
            rows={4}
            placeholder="## Heading&#10;Use **bold**, *italic*, - bullets, or [links](https://...)"
            value={str('body')}
            onChange={(e) => onPatchProps({ body: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-rt-slug">Sync WordPress Page Slug (optional)</label>
          <input
            id="ed-rt-slug"
            className="input mono"
            placeholder="e.g. about-us (leave blank for custom text)"
            value={str('wp_page_slug')}
            onChange={(e) =>
              onPatchProps({
                wp_page_slug: e.target.value.toLowerCase().replace(/[^a-z0-9_-]/g, '')
              })
            }
          />
        </div>
      </>
    );
  }

  if (block.type === 'announcement_bar') {
    return (
      <>
        <div>
          <label className="field-label" htmlFor="ed-ann-msg">Announcement Message</label>
          <input
            id="ed-ann-msg"
            className="input"
            value={str('message', 'Free shipping over $75')}
            onChange={(e) => onPatchProps({ message: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-ann-code">Promo Code (optional)</label>
          <input
            id="ed-ann-code"
            className="input mono"
            maxLength={24}
            value={str('code')}
            placeholder="SAVE10"
            onChange={(e) => onPatchProps({ code: e.target.value.toUpperCase() })}
          />
        </div>
        <div className="switch-row">
          <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Allow Dismiss</span>
          <ToggleSwitch
            checked={props.dismissible !== false}
            tone="accent"
            label="Allow dismissing announcement bar"
            onChange={(next) => onPatchProps({ dismissible: next })}
          />
        </div>
      </>
    );
  }

  if (block.type === 'flash_sale_countdown') {
    return (
      <>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 90px', gap: 6 }}>
          <div>
            <label className="field-label" htmlFor="ed-fs-badge">Badge</label>
            <input
              id="ed-fs-badge"
              className="input"
              value={str('badge', 'FLASH SALE')}
              onChange={(e) => onPatchProps({ badge: e.target.value })}
            />
          </div>
          <div>
            <label className="field-label" htmlFor="ed-fs-hrs">Hours Left</label>
            <input
              id="ed-fs-hrs"
              className="input mono"
              type="number"
              min={1}
              max={168}
              value={Number(props.hours_remaining ?? 11)}
              onChange={(e) => onPatchProps({ hours_remaining: Math.max(1, Number(e.target.value) || 1) })}
            />
          </div>
        </div>
        <div>
          <label className="field-label" htmlFor="ed-fs-sub">Subtitle</label>
          <input
            id="ed-fs-sub"
            className="input"
            value={str('subtitle')}
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-fs-cta">Button Label</label>
          <input
            id="ed-fs-cta"
            className="input"
            value={str('cta_label', 'Shop Now')}
            onChange={(e) => onPatchProps({ cta_label: e.target.value })}
          />
        </div>
      </>
    );
  }

  if (block.type === 'web_embed') {
    return (
      <>
        <div>
          <label className="field-label" htmlFor="ed-web-path">WordPress Page Link (e.g. /about)</label>
          <input
            id="ed-web-path"
            className="input mono"
            placeholder="/about or https://yourstore.com/sizing"
            value={str('path', str('url', '/about'))}
            onChange={(e) => onPatchProps({ path: e.target.value.trim(), url: e.target.value.trim() })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-web-height">Section Height</label>
          <input
            id="ed-web-height"
            className="input mono"
            type="number"
            min={220}
            max={800}
            value={Number(props.height ?? 380)}
            onChange={(e) => onPatchProps({ height: Math.max(220, Math.min(800, Number(e.target.value) || 380)) })}
          />
        </div>
        <div className="switch-row">
          <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Hide Website Header &amp; Footer</span>
          <ToggleSwitch
            checked={props.hide_chrome !== false}
            tone="accent"
            label="Hide website header and footer inside embedded page"
            onChange={(next) => onPatchProps({ hide_chrome: next })}
          />
        </div>
      </>
    );
  }

  if (block.type === 'tabbed_feed') {
    const tabs = Array.isArray(props.tabs) ? (props.tabs as string[]) : ['All', 'Desk', 'Audio', 'Home'];
    return (
      <>
        <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
          {(['products', 'posts'] as const).map((kind) => (
            <button
              key={kind}
              type="button"
              className={(str('feed_kind', 'products') === kind ? 'active' : '')}
              onClick={() => onPatchProps({ feed_kind: kind })}
            >
              {kind === 'products' ? 'Products' : 'Articles'}
            </button>
          ))}
        </div>
        <div>
          <label className="field-label" htmlFor="ed-tf-tabs">Tab Labels (separated by commas)</label>
          <DelimitedInput
            id="ed-tf-tabs"
            resetKey={`${block.id}-tabs`}
            value={tabs}
            placeholder="All, Desk, Audio, Home"
            onCommit={(next) => onPatchProps({ tabs: next })}
          />
        </div>
      </>
    );
  }

  if (block.type === 'brand_strip') {
    const rawBrands = Array.isArray(props.brands) ? (props.brands as Array<string | { name?: string; logo_url?: string }>) : ['Nordic', 'Kova', 'Aether', 'Loom'];
    const brandNames = rawBrands.map((b) => (typeof b === 'string' ? b : b?.name || '')).filter(Boolean);
    const brandLogos = (props.brand_logos && typeof props.brand_logos === 'object' ? (props.brand_logos as Record<string, string>) : {});
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div>
          <label className="field-label" htmlFor="ed-brands-input">Brands (separated by commas)</label>
          <DelimitedInput
            id="ed-brands-input"
            resetKey={`${block.id}-brands`}
            value={brandNames}
            placeholder="Nordic, Kova, Aether, Loom"
            onCommit={(next) => onPatchProps({ brands: next })}
          />
        </div>
        {brandNames.slice(0, 6).map((brName) => (
          <div key={brName} style={compactCardStyle}>
            <PhotoPickerField
              label={`${brName} Logo (optional)`}
              logoMode
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              imageUrl={brandLogos[brName] || ''}
              emptyLabel="Text tile only"
              projectMedia={projectMedia}
              onRefreshProjectMedia={refreshMedia}
              onSelectPhoto={(patch) =>
                onPatchProps({
                  brand_logos: { ...brandLogos, [brName]: patch.image_url || '' }
                })
              }
              onGoConnect={onGoConnect}
            />
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'contact_form') {
    const activeFields = Array.isArray(props.fields) ? (props.fields as string[]) : ['Name', 'Email', 'Message'];
    const hasCanonical = (choice: string) => {
      const targetKey = canonicalContactFieldKey(choice);
      return activeFields.some((f) => canonicalContactFieldKey(String(f)) === targetKey);
    };
    const toggleField = (field: string) => {
      const targetKey = canonicalContactFieldKey(field);
      const has = hasCanonical(field);
      const next = has
        ? activeFields.filter((f) => canonicalContactFieldKey(String(f)) !== targetKey)
        : [...activeFields, field];
      if (next.length > 0) onPatchProps({ fields: next });
    };
    return (
      <>
        <div>
          <label className="field-label" htmlFor="ed-cf-sub">Subtitle</label>
          <input
            id="ed-cf-sub"
            className="input"
            value={str('subtitle')}
            placeholder="Questions? Send our store team a note."
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-cf-btn">Submit Button Label</label>
          <input
            id="ed-cf-btn"
            className="input"
            value={str('button_label', 'Send Inquiry')}
            onChange={(e) => onPatchProps({ button_label: e.target.value })}
          />
        </div>
        <div>
          <div className="field-label">Form Fields</div>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
            {CONTACT_FIELD_CHOICES.map((field) => {
              const on = hasCanonical(field);
              return (
                <button
                  key={field}
                  type="button"
                  className={`btn btn-sm ${on ? 'btn-primary' : ''}`}
                  style={{ height: 24, padding: '0 9px', fontSize: 11 }}
                  onClick={() => toggleField(field)}
                >
                  {field}
                </button>
              );
            })}
          </div>
        </div>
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
      </>
    );
  }

  if (block.type === 'faq_accordion') {
    const items = Array.isArray(props.items)
      ? (props.items as Array<{ q?: string; a?: string }>)
      : [{ q: 'How fast do orders ship?', a: 'Orders ship the same business day.' }];
    const updateItem = (idx: number, patch: { q?: string; a?: string }) => {
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    };
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Q&amp;A Items ({items.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() => onPatchProps({ items: [...items, { q: 'New question?', a: 'Add your answer here.' }] })}
          >
            <Plus size={11} /> Add Q&amp;A
          </button>
        </div>
        {items.map((it, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input
                className="input"
                placeholder="Question"
                value={it.q || ''}
                onChange={(e) => updateItem(idx, { q: e.target.value })}
              />
              {items.length > 1 && (
                <button
                  type="button"
                  className="btn-icon"
                  style={{ color: 'var(--danger)' }}
                  aria-label="Remove FAQ item"
                  onClick={() => onPatchProps({ items: items.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={12} />
                </button>
              )}
            </div>
            <textarea
              className="textarea"
              rows={2}
              placeholder="Answer"
              value={it.a || ''}
              onChange={(e) => updateItem(idx, { a: e.target.value })}
            />
          </div>
        ))}
      </div>
    );
  }


  return (
    <BlockContentEditorsCards
      block={block}
      screens={screens}
      projectSlug={projectSlug}
      wpUrl={wpUrl}
      projectMedia={projectMedia}
      onRefreshProjectMedia={refreshMedia}
      onGoConnect={onGoConnect}
      onSelectSystemScreen={onSelectSystemScreen}
      onPatchProps={onPatchProps}
      onPatchBlock={onPatchBlock}
    />
  );
};
