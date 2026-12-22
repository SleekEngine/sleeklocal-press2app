import React from 'react';
import { Plus, Trash2 } from 'lucide-react';
import type { Block, ProjectMediaItem, Screen } from '../types';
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
  onPatchProps,
  onPatchBlock
}) => {
  const props = (block.props || {}) as Record<string, unknown>;
  const str = (k: string, fb = '') => (typeof props[k] === 'string' ? (props[k] as string) : fb);
  const refreshMedia = onRefreshProjectMedia || (async () => {});
  const renderFitAndFocal = () => (
    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
      <div>
        <span className="field-label">Image Fit</span>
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
        <span className="field-label">Focal Point</span>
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
    return (
      <>
        {block.type === 'hero_slider' && (
          <>
            <div>
              <span className="field-label">Hero Layout</span>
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
          </>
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
              emptyLabel={customIconDataUrl ? 'Using App Icon' : 'App Icon / Monogram'}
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
            placeholder="Optional eyebrow or subheading"
            onChange={(e) => onPatchProps({ subtitle: e.target.value })}
          />
        </div>
        <div>
          <label className="field-label" htmlFor="ed-rt-body">Text Content</label>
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
    const brands = Array.isArray(props.brands) ? (props.brands as string[]) : ['Nordic', 'Kova', 'Aether', 'Loom'];
    return (
      <div>
        <label className="field-label" htmlFor="ed-brands-input">Brands (separated by commas)</label>
        <DelimitedInput
          id="ed-brands-input"
          resetKey={`${block.id}-brands`}
          value={brands}
          placeholder="Nordic, Kova, Aether, Loom"
          onCommit={(next) => onPatchProps({ brands: next })}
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
      projectSlug={projectSlug}
      wpUrl={wpUrl}
      projectMedia={projectMedia}
      onRefreshProjectMedia={refreshMedia}
      onGoConnect={onGoConnect}
      onPatchProps={onPatchProps}
      onPatchBlock={onPatchBlock}
    />
  );
};
