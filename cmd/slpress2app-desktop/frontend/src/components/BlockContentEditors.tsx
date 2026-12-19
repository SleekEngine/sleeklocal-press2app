import React from 'react';
import { Plus, Trash2 } from 'lucide-react';
import type { Block, Screen } from '../types';
import { StudioSelect, ToggleSwitch } from './StudioControls';
import { BlockContentEditorsCards } from './design/BlockContentEditorsCards';

interface BlockContentEditorsProps {
  block: Block;
  screens: Screen[];
  onPatchProps: (patch: Record<string, unknown>) => void;
  onPatchBlock: (patch: Partial<Block>) => void;
}

const PHOTO_OPTIONS = [
  { value: 'heroDesk', label: 'Studio Desk' },
  { value: 'keyboard', label: 'Keyboard' },
  { value: 'headphones', label: 'Headphones' },
  { value: 'pourover', label: 'Pour-Over Coffee' },
  { value: 'sling', label: 'Everyday Carry' },
  { value: 'fashion', label: 'Fashion Lookbook' },
  { value: 'grocery', label: 'Fresh Market' },
  { value: 'editorial', label: 'Editorial Feature' }
];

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
  onPatchProps,
  onPatchBlock
}) => {
  const props = (block.props || {}) as Record<string, unknown>;
  const str = (k: string, fb = '') => (typeof props[k] === 'string' ? (props[k] as string) : fb);

  if (block.type === 'video_spotlight') {
    const videoUrl = str('video_url');
    return (
      <>
        <div>
          <label className="field-label" htmlFor="ed-vid-url">Video URL (YouTube / Vimeo / MP4)</label>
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
            <div style={{ fontSize: 10.5, color: 'var(--warning)', marginTop: 4 }}>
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
        <div>
          <label className="field-label" htmlFor="ed-vid-img">Custom Poster Image URL (optional)</label>
          <input
            id="ed-vid-img"
            className="input mono"
            placeholder="https://yourstore.com/poster.jpg"
            value={str('image_url')}
            onChange={(e) => onPatchProps({ image_url: e.target.value.trim() })}
          />
        </div>
      </>
    );
  }

  if (block.type === 'hero_slider' || block.type === 'cta_banner' || block.type === 'checkout_handoff') {
    const ctaKey = block.type === 'checkout_handoff' ? 'button_label' : 'cta_label';
    return (
      <>
        {block.type !== 'cta_banner' && (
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
        {block.type === 'hero_slider' && (
          <>
            <div>
              <label className="field-label" htmlFor="ed-hero-photo">Starter Photo</label>
              <StudioSelect
                id="ed-hero-photo"
                ariaLabel="Hero starter photo"
                value={str('photo', 'heroDesk')}
                onChange={(v) => onPatchProps({ photo: v })}
                options={PHOTO_OPTIONS}
              />
            </div>
            <div>
              <label className="field-label" htmlFor="ed-hero-img">Custom Image URL (optional)</label>
              <input
                id="ed-hero-img"
                className="input mono"
                placeholder="https://yourstore.com/hero.jpg"
                value={str('image_url')}
                onChange={(e) => onPatchProps({ image_url: e.target.value.trim() })}
              />
            </div>
          </>
        )}
      </>
    );
  }

  if (block.type === 'header') {
    return (
      <>
        <div>
          <label className="field-label" htmlFor="ed-hdr-sub">Subtitle</label>
          <input
            id="ed-hdr-sub"
            className="input"
            value={str('subtitle')}
            placeholder="Optional tagline"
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
            placeholder="Optional eyebrow or subheading"
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-rt-body">Body Copy</label>
          <textarea
            id="ed-rt-body"
            className="textarea"
            rows={4}
            value={str('body')}
            onChange={(e) => onPatchProps({ body: e.target.value })}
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
          <label className="field-label" htmlFor="ed-web-path">Page Path or Full URL</label>
          <input
            id="ed-web-path"
            className="input mono"
            placeholder="/about or https://yourstore.com/sizing"
            value={str('path', str('url', '/about'))}
            onChange={(e) => onPatchProps({ path: e.target.value.trim(), url: e.target.value.trim() })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-web-height">Embed Height (px)</label>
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
          <label className="field-label" htmlFor="ed-tf-tabs">Tab Labels (comma-separated)</label>
          <input
            id="ed-tf-tabs"
            className="input"
            value={tabs.join(', ')}
            onChange={(e) =>
              onPatchProps({
                tabs: e.target.value
                  .split(',')
                  .map((t) => t.trim())
                  .filter(Boolean)
              })
            }
          />
        </div>
      </>
    );
  }

  if (block.type === 'brand_strip') {
    const brands = Array.isArray(props.brands) ? (props.brands as string[]) : ['Nordic', 'Kova', 'Aether', 'Loom'];
    return (
      <div>
        <label className="field-label" htmlFor="ed-brands-input">Brands (comma-separated)</label>
        <input
          id="ed-brands-input"
          className="input"
          value={brands.join(', ')}
          placeholder="Nordic, Kova, Aether, Loom"
          onChange={(e) =>
            onPatchProps({
              brands: e.target.value
                .split(',')
                .map((b) => b.trim())
                .filter(Boolean)
            })
          }
        />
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
      onPatchProps={onPatchProps}
      onPatchBlock={onPatchBlock}
    />
  );
};
