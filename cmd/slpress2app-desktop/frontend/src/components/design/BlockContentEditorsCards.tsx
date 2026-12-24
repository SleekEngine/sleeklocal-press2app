import React from 'react';
import { Plus, Trash2 } from 'lucide-react';
import type { Block, ProjectMediaItem, Screen, SystemScreenId } from '../../types';
import { StudioSelect } from '../StudioControls';
import { BlockContentEditorsBusiness } from './BlockContentEditorsBusiness';
import { NavIconPicker } from './NavIconPicker';
import { PhotoPickerField } from './PhotoPickerPopover';

export interface BlockContentEditorsCardProps {
  block: Block;
  screens: Screen[];
  projectSlug: string;
  wpUrl?: string;
  projectMedia: ProjectMediaItem[];
  onRefreshProjectMedia: () => Promise<void>;
  onGoConnect?: () => void;
  onSelectSystemScreen?: (id: SystemScreenId | null) => void;
  onPatchProps: (patch: Record<string, unknown>) => void;
  onPatchBlock: (patch: Partial<Block>) => void;
}

const TRUST_ICON_OPTIONS = [
  { value: 'truck', label: 'Shipping' },
  { value: 'shield', label: 'Guarantee' },
  { value: 'clock', label: 'Support Hours' },
  { value: 'star', label: 'Top Rated' },
  { value: 'lock', label: 'Secure Checkout' }
];

const compactCardStyle: React.CSSProperties = {
  background: 'var(--recessed-bg)',
  border: '1px solid var(--glass-border)',
  borderRadius: 10,
  padding: 8,
  display: 'flex',
  flexDirection: 'column',
  gap: 6
};

export const BlockContentEditorsCards: React.FC<BlockContentEditorsCardProps> = ({
  block,
  screens,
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

  if (block.type === 'feature_cards') {
    const items = Array.isArray(props.items)
      ? (props.items as Array<{
          title?: string;
          meta?: string;
          desc?: string;
          icon?: string;
          category?: string;
          photo?: string;
          image_url?: string;
          target?: string;
        }>)
      : [{ title: 'Brand & Mobile Sprint', meta: '$490 · 5 days', desc: 'Tailored native mobile layouts.', icon: 'sparkles' }];
    const updateItem = (idx: number, patch: Record<string, string>) => {
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    };
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Service / Feature Cards ({items.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() =>
              onPatchProps({
                items: [...items, { title: 'New Service', meta: '$199 · 60 min', desc: 'Short benefit description.', icon: 'sparkles' }]
              })
            }
          >
            <Plus size={11} /> Add Card
          </button>
        </div>
        {items.map((it, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <NavIconPicker
                compact
                value={it.icon || 'sparkles'}
                ariaLabel={`Icon for ${it.title || 'card'}`}
                onChange={(nextIcon) => updateItem(idx, { icon: nextIcon })}
              />
              <input
                className="input"
                placeholder="Title"
                value={it.title || ''}
                onChange={(e) => updateItem(idx, { title: e.target.value })}
              />
              {items.length > 1 && (
                <button
                  type="button"
                  className="btn-icon"
                  style={{ color: 'var(--danger)' }}
                  aria-label="Remove card"
                  onClick={() => onPatchProps({ items: items.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={12} />
                </button>
              )}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 5 }}>
              <input
                className="input"
                placeholder="Price / Duration"
                value={it.meta || ''}
                onChange={(e) => updateItem(idx, { meta: e.target.value })}
              />
              <input
                className="input"
                placeholder="Category (optional)"
                value={it.category || ''}
                onChange={(e) => updateItem(idx, { category: e.target.value })}
              />
            </div>
            <textarea
              className="textarea"
              rows={2}
              placeholder="Description"
              value={it.desc || ''}
              onChange={(e) => updateItem(idx, { desc: e.target.value })}
            />
            <PhotoPickerField
              label="Thumbnail (optional)"
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              photoKey={it.photo || ''}
              imageUrl={it.image_url || ''}
              emptyLabel="Use icon"
              projectMedia={projectMedia}
              onRefreshProjectMedia={onRefreshProjectMedia}
              onSelectPhoto={(p) => updateItem(idx, p as Record<string, string>)}
              onGoConnect={onGoConnect}
            />
            {screens.length > 0 && (
              <StudioSelect
                ariaLabel={`Card ${idx + 1} tap link`}
                value={it.target || ''}
                onChange={(v) => updateItem(idx, { target: v })}
                options={[
                  { value: '', label: 'Use section tap action' },
                  ...screens.map((s) => ({ value: s.id, label: `Open → ${s.title}` }))
                ]}
              />
            )}
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'bento_grid') {
    const primaryTile = (props.primary_tile as { badge?: string; title?: string; meta?: string; photo?: string; image_url?: string } | undefined) || {
      badge: 'FEATURED',
      title: 'Workspace Studio',
      meta: '12 items · New',
      photo: 'keyboard'
    };
    const secondaryTiles = Array.isArray(props.secondary_tiles)
      ? (props.secondary_tiles as Array<{ badge?: string; title?: string; meta?: string; photo?: string; image_url?: string }>)
      : [
          { badge: 'AUDIO', title: 'Studio Sound', meta: '$189', photo: 'headphones' },
          { badge: 'CRAFT', title: 'Morning Ritual', meta: '$64', photo: 'pourover' }
        ];
    const patchPrimary = (p: Record<string, string>) => onPatchProps({ primary_tile: { ...primaryTile, ...p } });
    const patchSecondary = (idx: number, p: Record<string, string>) =>
      onPatchProps({ secondary_tiles: secondaryTiles.map((t, i) => (i === idx ? { ...t, ...p } : t)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div style={compactCardStyle}>
          <div style={{ fontSize: 11, fontWeight: 700, color: 'var(--text-soft)' }}>Main Featured Card</div>
          <input
            className="input"
            placeholder="Tile title"
            value={primaryTile.title || ''}
            onChange={(e) => patchPrimary({ title: e.target.value })}
          />
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
            <input
              className="input"
              placeholder="Badge"
              value={primaryTile.badge || ''}
              onChange={(e) => patchPrimary({ badge: e.target.value })}
            />
            <input
              className="input"
              placeholder="Subtitle / Price"
              value={primaryTile.meta || ''}
              onChange={(e) => patchPrimary({ meta: e.target.value })}
            />
          </div>
          <PhotoPickerField
            label="Primary Tile Photo"
            projectSlug={projectSlug}
            wpUrl={wpUrl}
            photoKey={primaryTile.photo || 'keyboard'}
            imageUrl={primaryTile.image_url || ''}
            projectMedia={projectMedia}
            onRefreshProjectMedia={onRefreshProjectMedia}
            onSelectPhoto={(p) => patchPrimary(p as Record<string, string>)}
            onGoConnect={onGoConnect}
          />
        </div>
        {secondaryTiles.slice(0, 2).map((tile, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ fontSize: 11, fontWeight: 700, color: 'var(--text-soft)' }}>Tile {idx + 2}</div>
            <input
              className="input"
              placeholder="Tile title"
              value={tile.title || ''}
              onChange={(e) => patchSecondary(idx, { title: e.target.value })}
            />
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
              <input
                className="input"
                placeholder="Badge"
                value={tile.badge || ''}
                onChange={(e) => patchSecondary(idx, { badge: e.target.value })}
              />
              <input
                className="input"
                placeholder="Subtitle / Price"
                value={tile.meta || ''}
                onChange={(e) => patchSecondary(idx, { meta: e.target.value })}
              />
            </div>
            <PhotoPickerField
              label={`Tile ${idx + 2} Photo`}
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              photoKey={tile.photo || (idx === 0 ? 'headphones' : 'pourover')}
              imageUrl={tile.image_url || ''}
              projectMedia={projectMedia}
              onRefreshProjectMedia={onRefreshProjectMedia}
              onSelectPhoto={(p) => patchSecondary(idx, p as Record<string, string>)}
              onGoConnect={onGoConnect}
            />
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'stories_bar') {
    const stories = Array.isArray(props.stories)
      ? (props.stories as Array<{
          id?: string;
          label?: string;
          badge?: string;
          headline?: string;
          subtitle?: string;
          cta_label?: string;
          cta_target?: string;
          photo?: string;
          image_url?: string;
          target?: string;
          color?: string;
        }>)
      : [];
    const updateStory = (idx: number, patch: Record<string, string>) =>
      onPatchProps({ stories: stories.map((st, i) => (i === idx ? { ...st, ...patch } : st)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Story Highlights ({stories.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() =>
              onPatchProps({
                stories: [
                  ...stories,
                  {
                    id: `s-${Date.now().toString(36)}`,
                    label: 'New Drop',
                    badge: 'NEW',
                    headline: 'Fresh Arrivals',
                    subtitle: 'Explore this week’s picks.',
                    cta_label: 'Explore',
                    cta_target: screens[0]?.id || 'shop',
                    photo: 'heroDesk',
                    target: screens[0]?.id || 'shop',
                    color: '#0284C7'
                  }
                ]
              })
            }
          >
            <Plus size={11} /> Add Story
          </button>
        </div>
        {stories.map((st, idx) => (
          <div key={st.id || idx} style={compactCardStyle}>
            <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input
                className="input"
                placeholder="Circle Label"
                value={st.label || ''}
                onChange={(e) => updateStory(idx, { label: e.target.value })}
              />
              {stories.length > 1 && (
                <button
                  type="button"
                  className="btn-icon"
                  style={{ color: 'var(--danger)' }}
                  aria-label="Remove story"
                  onClick={() => onPatchProps({ stories: stories.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={12} />
                </button>
              )}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 5 }}>
              <input
                className="input"
                placeholder="Badge (NEW)"
                value={st.badge || ''}
                onChange={(e) => updateStory(idx, { badge: e.target.value })}
              />
              <input
                className="input"
                placeholder="Button Label"
                value={st.cta_label || ''}
                onChange={(e) => updateStory(idx, { cta_label: e.target.value })}
              />
            </div>
            <input
              className="input"
              placeholder="Story Headline"
              value={st.headline || ''}
              onChange={(e) => updateStory(idx, { headline: e.target.value })}
            />
            <PhotoPickerField
              label="Story Photo"
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              photoKey={st.photo || 'commerceHero'}
              imageUrl={st.image_url || ''}
              projectMedia={projectMedia}
              onRefreshProjectMedia={onRefreshProjectMedia}
              onSelectPhoto={(p) => updateStory(idx, p as Record<string, string>)}
              onGoConnect={onGoConnect}
            />
            <StudioSelect
              ariaLabel="Story CTA target page"
              value={st.cta_target || st.target || 'shop'}
              onChange={(v) => updateStory(idx, { target: v, cta_target: v })}
              options={screens.map((s) => ({ value: s.id, label: `Open → ${s.title}` }))}
            />
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'promo_banner_grid') {
    const banners = Array.isArray(props.banners)
      ? (props.banners as Array<{ badge?: string; title?: string; subtitle?: string; cta?: string; photo?: string; image_url?: string; target?: string }>)
      : [];
    const updateBanner = (idx: number, patch: Record<string, string>) =>
      onPatchProps({ banners: banners.map((bn, i) => (i === idx ? { ...bn, ...patch } : bn)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <span className="field-label" style={{ marginBottom: 0 }}>Promo Banners ({banners.length})</span>
          <button
            type="button"
            className="btn btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 11 }}
            onClick={() =>
              onPatchProps({
                banners: [
                  ...banners,
                  { badge: 'OFFER', title: 'Weekend Pick', subtitle: 'Save 15% today', cta: 'Shop', photo: 'sling' }
                ]
              })
            }
          >
            <Plus size={11} /> Add Banner
          </button>
        </div>
        {banners.map((bn, idx) => (
          <div key={idx} style={compactCardStyle}>
            <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input
                className="input"
                placeholder="Title"
                value={bn.title || ''}
                onChange={(e) => updateBanner(idx, { title: e.target.value })}
              />
              {banners.length > 1 && (
                <button
                  type="button"
                  className="btn-icon"
                  style={{ color: 'var(--danger)' }}
                  aria-label="Remove banner"
                  onClick={() => onPatchProps({ banners: banners.filter((_, i) => i !== idx) })}
                >
                  <Trash2 size={12} />
                </button>
              )}
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
              <input
                className="input"
                placeholder="Badge"
                value={bn.badge || ''}
                onChange={(e) => updateBanner(idx, { badge: e.target.value })}
              />
              <input
                className="input"
                placeholder="Button Label"
                value={bn.cta || ''}
                onChange={(e) => updateBanner(idx, { cta: e.target.value })}
              />
            </div>
            <input
              className="input"
              placeholder="Subtitle"
              value={bn.subtitle || ''}
              onChange={(e) => updateBanner(idx, { subtitle: e.target.value })}
            />
            <PhotoPickerField
              label="Banner Photo"
              projectSlug={projectSlug}
              wpUrl={wpUrl}
              photoKey={bn.photo || 'keyboard'}
              imageUrl={bn.image_url || ''}
              projectMedia={projectMedia}
              onRefreshProjectMedia={onRefreshProjectMedia}
              onSelectPhoto={(p) => updateBanner(idx, p as Record<string, string>)}
              onGoConnect={onGoConnect}
            />
            {screens.length > 0 && (
              <StudioSelect
                ariaLabel={`Banner ${idx + 1} tap destination`}
                value={bn.target || ''}
                onChange={(v) => updateBanner(idx, { target: v })}
                options={[
                  { value: '', label: 'Use section tap action' },
                  ...screens.map((s) => ({ value: s.id, label: `Open → ${s.title}` }))
                ]}
              />
            )}
          </div>
        ))}
      </div>
    );
  }

  if (block.type === 'reviews_carousel') {
    const customMode = block.data_binding === 'custom';
    const reviews = Array.isArray(props.reviews)
      ? (props.reviews as Array<{ author?: string; rating?: number; text?: string; quote?: string }>)
      : [];
    const updateRev = (idx: number, patch: Record<string, unknown>) =>
      onPatchProps({ reviews: reviews.map((r, i) => (i === idx ? { ...r, ...patch } : r)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
          <button
            type="button"
            className={!customMode ? 'active' : ''}
            onClick={() => onPatchBlock({ data_binding: 'woo:reviews', props: { ...props, limit: 6 } })}
          >
            Live WooCommerce Reviews
          </button>
          <button
            type="button"
            className={customMode ? 'active' : ''}
            onClick={() =>
              onPatchBlock({
                data_binding: 'custom',
                props: {
                  ...props,
                  reviews:
                    reviews.length > 0
                      ? reviews
                      : [{ author: 'Maya R.', rating: 5, text: 'Fast checkout and crisp native layout.' }]
                }
              })
            }
          >
            Custom Quotes
          </button>
        </div>
        {customMode ? (
          <>
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <span className="field-label" style={{ marginBottom: 0 }}>Testimonials ({reviews.length})</span>
              <button
                type="button"
                className="btn btn-sm"
                style={{ height: 22, padding: '0 7px', fontSize: 11 }}
                onClick={() =>
                  onPatchProps({
                    reviews: [...reviews, { author: 'Customer', rating: 5, text: 'Great product and speedy delivery.' }]
                  })
                }
              >
                <Plus size={11} /> Add Review
              </button>
            </div>
            {reviews.map((rev, idx) => (
              <div key={idx} style={compactCardStyle}>
                <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
                  <input
                    className="input"
                    placeholder="Author name"
                    value={rev.author || ''}
                    onChange={(e) => updateRev(idx, { author: e.target.value })}
                  />
                  <input
                    className="input mono"
                    type="number"
                    min={1}
                    max={5}
                    style={{ width: 52 }}
                    value={rev.rating ?? 5}
                    onChange={(e) => updateRev(idx, { rating: Math.max(1, Math.min(5, Number(e.target.value) || 5)) })}
                  />
                  {reviews.length > 1 && (
                    <button
                      type="button"
                      className="btn-icon"
                      style={{ color: 'var(--danger)' }}
                      aria-label="Remove review"
                      onClick={() => onPatchProps({ reviews: reviews.filter((_, i) => i !== idx) })}
                    >
                      <Trash2 size={12} />
                    </button>
                  )}
                </div>
                <textarea
                  className="textarea"
                  rows={2}
                  placeholder="Quote text"
                  value={rev.text || rev.quote || ''}
                  onChange={(e) => updateRev(idx, { text: e.target.value, quote: e.target.value })}
                />
              </div>
            ))}
          </>
        ) : (
          <div style={{ fontSize: 11, color: 'var(--text-soft)', lineHeight: 1.45 }}>
            Automatically pulls verified customer reviews from your connected WooCommerce store.
          </div>
        )}
      </div>
    );
  }

  if (block.type === 'trust_strip') {
    const items = Array.isArray(props.items)
      ? (props.items as Array<{ icon?: string; label?: string; sub?: string }>)
      : [
          { icon: 'truck', label: 'Free Shipping', sub: 'Over $75' },
          { icon: 'shield', label: '30-Day Returns', sub: 'Hassle-free' },
          { icon: 'clock', label: 'Support 9–6', sub: 'Live chat' }
        ];
    const updateItem = (idx: number, patch: Record<string, string>) =>
      onPatchProps({ items: items.map((it, i) => (i === idx ? { ...it, ...patch } : it)) });
    return (
      <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
        <span className="field-label" style={{ marginBottom: 0 }}>Trust Badges ({items.length})</span>
        {items.slice(0, 3).map((it, idx) => (
          <div key={idx} style={compactCardStyle}>
            <StudioSelect
              ariaLabel={`Trust badge ${idx + 1} icon`}
              value={it.icon || 'shield'}
              onChange={(v) => updateItem(idx, { icon: v })}
              options={TRUST_ICON_OPTIONS}
            />
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
              <input
                className="input"
                placeholder="Label"
                value={it.label || ''}
                onChange={(e) => updateItem(idx, { label: e.target.value })}
              />
              <input
                className="input"
                placeholder="Sub-label"
                value={it.sub || ''}
                onChange={(e) => updateItem(idx, { sub: e.target.value })}
              />
            </div>
          </div>
        ))}
      </div>
    );
  }

  return (
    <BlockContentEditorsBusiness
      block={block}
      screens={screens}
      projectSlug={projectSlug}
      wpUrl={wpUrl}
      projectMedia={projectMedia}
      onRefreshProjectMedia={onRefreshProjectMedia}
      onGoConnect={onGoConnect}
      onSelectSystemScreen={onSelectSystemScreen}
      onPatchProps={onPatchProps}
      onPatchBlock={onPatchBlock}
    />
  );
};
