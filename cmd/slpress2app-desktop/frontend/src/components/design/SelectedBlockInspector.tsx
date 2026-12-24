import React, { Suspense, useEffect, useState } from 'react';
import {
  AlignCenter,
  AlignLeft,
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  ChevronDown,
  ChevronRight,
  Copy,
  Eye,
  EyeOff,
  FileText,
  Globe,
  LayoutGrid,
  Lock,
  Palette,
  Phone,
  Send,
  ShoppingBag,
  ShoppingCart,
  Slash,
  SlidersHorizontal,
  Trash2,
  Unlock
} from 'lucide-react';
import type { AppProject, Block, BlockSpacing, BlockVisualStyle, ProjectMediaItem, Screen, SystemScreenId } from '../../types';
import { BLOCK_TYPE_NAMES } from '../phone/phoneTypes';
import { contrastRatio, SOLID_SWATCHES } from '../../utils/themeColor';
import { StudioSelect, ToggleSwitch } from '../StudioControls';

const STATIC_ONLY_BLOCKS = new Set([
  'spacer_divider',
  'announcement_bar',
  'header',
  'rich_text',
  'faq_accordion',
  'trust_strip',
  'legal_links',
  'location_hours',
  'stats_counter',
  'loyalty_card',
  'schedule_timeline',
  'pricing_tiers',
  'team_grid',
  'booking_slots',
  'contact_form',
  'image_gallery',
  'newsletter_card',
  'before_after'
]);

const BG_SWATCHES = ['#FFFFFF', '#F8FAFC', '#FEF3C7', '#ECFDF5', '#EFF6FF', '#0F172A'];
const TEXT_SWATCHES = ['#0F172A', '#334155', '#FFFFFF', '#1D4ED8', '#047857', '#B91C1C'];

const BlockContentEditors = React.lazy(() =>
  import('../BlockContentEditors').then((m) => ({ default: m.BlockContentEditors }))
);

export interface SelectedBlockInspectorProps {
  project: AppProject;
  screen: Screen;
  selectedBlock: Block;
  selectedIdx: number;
  hasCommerceCapability: boolean;
  projectMedia: ProjectMediaItem[];
  customIconDataUrl?: string;
  onRefreshProjectMedia?: () => Promise<void>;
  onGoConnect?: () => void;
  onSelectSystemScreen?: (id: SystemScreenId | null) => void;
  onSelectBlock: (id: string | null) => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onUpdateSelectedBlock: (patch: Partial<Block>) => void;
  onMoveBlock: (blockId: string, delta: -1 | 1) => void;
  onDuplicateBlock: (blockId: string) => void;
  onDeleteBlock: (blockId: string) => void;
}

export const SelectedBlockInspector: React.FC<SelectedBlockInspectorProps> = ({
  project,
  screen,
  selectedBlock,
  selectedIdx,
  hasCommerceCapability,
  projectMedia,
  customIconDataUrl,
  onRefreshProjectMedia,
  onGoConnect,
  onSelectSystemScreen,
  onSelectBlock,
  onUpdateProject,
  onUpdateSelectedBlock,
  onMoveBlock,
  onDuplicateBlock,
  onDeleteBlock
}) => {
  const [blockTab, setBlockTab] = useState<'content' | 'design'>('content');
  const [advancedOpen, setAdvancedOpen] = useState(false);
  const [customSpacingOpen, setCustomSpacingOpen] = useState(false);

  useEffect(() => {
    setBlockTab('content');
    setAdvancedOpen(false);
    setCustomSpacingOpen(false);
  }, [selectedBlock.id, project.slug]);

  const updateSelectedBlock = onUpdateSelectedBlock;
  const moveBlock = onMoveBlock;
  const duplicateBlock = onDuplicateBlock;
  const deleteBlock = onDeleteBlock;
  const isSpacer = selectedBlock.type === 'spacer_divider';
  const NO_HEADING_BLOCKS = new Set([
    'spacer_divider',
    'announcement_bar',
    'product_detail',
    'checkout_handoff',
    'post_detail',
    'profile_card',
    'stories_bar',
    'trust_strip'
  ]);
  const hideHeading = NO_HEADING_BLOCKS.has(selectedBlock.type);
  const canMoveUp = selectedBlock.visible
    ? screen.blocks.slice(0, selectedIdx).some((b) => b.visible)
    : selectedIdx > 0;
  const canMoveDown = selectedBlock.visible
    ? screen.blocks.slice(selectedIdx + 1).some((b) => b.visible)
    : selectedIdx < screen.blocks.length - 1;
  const showDataSource =
    !STATIC_ONLY_BLOCKS.has(selectedBlock.type) &&
    selectedBlock.type !== 'listing_cards' &&
    selectedBlock.type !== 'menu_list';

  const blockStyle: BlockVisualStyle =
    selectedBlock.props?.style && typeof selectedBlock.props.style === 'object'
      ? (selectedBlock.props.style as BlockVisualStyle)
      : {};
  const patchVisualStyle = (patch: Partial<BlockVisualStyle>) => {
    const merged: BlockVisualStyle = { ...blockStyle, ...patch };
    const cleaned: Record<string, string> = {};
    (Object.keys(merged) as Array<keyof BlockVisualStyle>).forEach((k) => {
      const val = (merged[k] || '').trim();
      if (val) cleaned[k] = val;
    });
    const nextProps: Record<string, unknown> = { ...(selectedBlock.props || {}) };
    if (Object.keys(cleaned).length === 0) {
      delete nextProps.style;
    } else {
      nextProps.style = cleaned;
    }
    updateSelectedBlock({ props: nextProps });
  };
  const hasVisualOverride = Boolean(
    blockStyle.bg_color ||
      blockStyle.text_color ||
      blockStyle.font_preset ||
      blockStyle.text_size ||
      blockStyle.text_align ||
      blockStyle.radius ||
      selectedBlock.accent
  );
  const effectiveContrastBg =
    blockStyle.bg_color && /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(blockStyle.bg_color)
      ? blockStyle.bg_color
      : project.theme.mode === 'dark'
        ? '#141925'
        : '#FFFFFF';
  const lowTextContrast = Boolean(
    blockStyle.text_color &&
      /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(blockStyle.text_color) &&
      contrastRatio(blockStyle.text_color, effectiveContrastBg) < 4.5
  );

  const dataSourceOptions = (() => {
    const base = hasCommerceCapability
      ? [
          { value: 'custom', label: 'Custom Content' },
          { value: 'woo:featured', label: 'WooCommerce: Featured' },
          { value: 'woo:newest', label: 'WooCommerce: Newest' },
          { value: 'woo:on_sale', label: 'WooCommerce: On Sale' },
          { value: 'woo:recent_viewed', label: 'WooCommerce: Recently Viewed' },
          { value: 'woo:all', label: 'WooCommerce: All Products' },
          { value: 'woo:product_current', label: 'WooCommerce: Current Product' },
          { value: 'woo:categories', label: 'WooCommerce: Categories' },
          { value: 'woo:cart', label: 'WooCommerce: Live Cart' },
          { value: 'woo:checkout', label: 'WooCommerce: Secure Checkout' },
          { value: 'woo:orders', label: 'WooCommerce: Active Orders' },
          { value: 'woo:reviews', label: 'WooCommerce: Customer Reviews' },
          { value: 'wp:latest_posts', label: 'WordPress: Latest Posts' },
          { value: 'wp:categories', label: 'WordPress: Categories' },
          { value: 'wp:post_current', label: 'WordPress: Current Article' },
          { value: 'wp:page_url', label: 'WordPress: Website Page' },
          { value: 'wp:search', label: 'WordPress: Site Search' },
          { value: 'wp:account', label: 'WordPress: Member Account' }
        ]
      : [
          { value: 'custom', label: 'Custom Content' },
          { value: 'wp:latest_posts', label: 'WordPress: Latest Posts' },
          { value: 'wp:categories', label: 'WordPress: Categories' },
          { value: 'wp:post_current', label: 'WordPress: Current Article' },
          { value: 'wp:page_url', label: 'WordPress: Website Page' },
          { value: 'wp:search', label: 'WordPress: Site Search' },
          { value: 'wp:account', label: 'WordPress: Member Account' },
          { value: 'woo:featured', label: 'WooCommerce: Featured (if enabled)' },
          { value: 'woo:all', label: 'WooCommerce: All Products (if enabled)' },
          { value: 'woo:product_current', label: 'WooCommerce: Current Product' },
          { value: 'woo:checkout', label: 'WooCommerce: Secure Checkout' },
          { value: 'woo:reviews', label: 'WooCommerce: Customer Reviews' }
        ];
    if (selectedBlock.data_binding && !base.some((o) => o.value === selectedBlock.data_binding)) {
      base.push({ value: selectedBlock.data_binding, label: 'Connected Feed' });
    }
    return base;
  })();

  return (
    <>
      {/* Clear Beginner Context Header + Quick Block Action Bar */}
      <div className="inspector-section">
        <button
          className="btn btn-ghost btn-sm"
          style={{ width: 'fit-content', padding: '0 4px', height: 22, fontSize: 11, color: 'var(--accent-text)' }}
          onClick={() => onSelectBlock(null)}
        >
          <ArrowLeft size={11} />
          <span>Page Overview</span>
        </button>

        <div>
          <div style={{ fontWeight: 600, fontSize: 13 }}>Editing: {selectedBlock.title}</div>
          <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
            {BLOCK_TYPE_NAMES[selectedBlock.type] || selectedBlock.type}
          </div>
        </div>

        <div className="block-action-strip">
          <button
            className="btn btn-ghost btn-icon-sm"
            onClick={() => moveBlock(selectedBlock.id, -1)}
            disabled={!canMoveUp}
            title="Move section up"
            aria-label="Move section up"
          >
            <ArrowUp size={12} />
          </button>
          <button
            className="btn btn-ghost btn-icon-sm"
            onClick={() => moveBlock(selectedBlock.id, 1)}
            disabled={!canMoveDown}
            title="Move section down"
            aria-label="Move section down"
          >
            <ArrowDown size={12} />
          </button>
          <button
            className="btn btn-ghost btn-icon-sm"
            onClick={() => duplicateBlock(selectedBlock.id)}
            title="Duplicate section"
            aria-label="Duplicate section"
          >
            <Copy size={12} />
          </button>
          <button
            className="btn btn-ghost btn-icon-sm"
            style={
              selectedBlock.visible === false
                ? { color: 'var(--warn)', background: 'var(--warn-soft)' }
                : undefined
            }
            onClick={() =>
              updateSelectedBlock({
                visible: selectedBlock.visible === false ? true : false
              })
            }
            title={selectedBlock.visible === false ? 'Show section' : 'Hide section'}
            aria-label={selectedBlock.visible === false ? 'Show section' : 'Hide section'}
          >
            {selectedBlock.visible === false ? <EyeOff size={12} /> : <Eye size={12} />}
          </button>
          <button
            className="btn btn-ghost btn-icon-sm"
            onClick={() => updateSelectedBlock({ locked: !selectedBlock.locked })}
            title={selectedBlock.locked ? 'Unlock for AI' : 'Protect section from AI edits'}
            aria-label={selectedBlock.locked ? 'Unlock section for AI' : 'Lock section'}
          >
            {selectedBlock.locked ? <Lock size={12} color="var(--warn)" /> : <Unlock size={12} />}
          </button>
          <button
            className="btn btn-ghost btn-icon-sm"
            style={{ marginLeft: 'auto', color: 'var(--danger)' }}
            onClick={() => deleteBlock(selectedBlock.id)}
            title="Delete section"
            aria-label="Delete section"
          >
            <Trash2 size={12} />
          </button>
        </div>

        {/* Calm 2-Tab Switcher: Content vs. Design (zero cockpit clutter) */}
        <div className="seg-control" role="tablist" aria-label="Section editor tabs" style={{ gridTemplateColumns: '1fr 1fr', marginTop: 2 }}>
          <button
            type="button"
            role="tab"
            aria-selected={blockTab === 'content'}
            className={blockTab === 'content' ? 'active' : ''}
            style={{ fontSize: 11, height: 26, display: 'inline-flex', alignItems: 'center', justifyContent: 'center', gap: 5 }}
            onClick={() => setBlockTab('content')}
          >
            <SlidersHorizontal size={11} />
            <span>Content</span>
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={blockTab === 'design'}
            className={blockTab === 'design' ? 'active' : ''}
            style={{ fontSize: 11, height: 26, display: 'inline-flex', alignItems: 'center', justifyContent: 'center', gap: 5 }}
            onClick={() => setBlockTab('design')}
          >
            <Palette size={11} />
            <span>Design</span>
          </button>
        </div>
      </div>

      {/* CONTENT TAB */}
      {blockTab === 'content' && (
      <>
      <div className="inspector-section">
        <div className="micro-heading">{isSpacer ? 'Divider Settings' : 'Content'}</div>
        {!hideHeading && (
          <div>
            <label className="field-label" htmlFor="block-heading-input">Heading</label>
            <input
              id="block-heading-input"
              className="input"
              maxLength={120}
              value={selectedBlock.title}
              onChange={(e) => updateSelectedBlock({ title: e.target.value.slice(0, 120) })}
            />
          </div>
        )}
        {showDataSource && (
          <div>
            <label className="field-label" htmlFor="block-source-select">Content Source</label>
            <StudioSelect
              id="block-source-select"
              ariaLabel="Section content source"
              value={selectedBlock.data_binding}
              onChange={(v) => updateSelectedBlock({ data_binding: v })}
              options={dataSourceOptions}
            />
          </div>
        )}
        {(selectedBlock.type === 'product_grid' || selectedBlock.type === 'posts_feed') && (() => {
          const pagStyle =
            selectedBlock.props?.pagination_style === 'load_more' || selectedBlock.props?.pagination_style === 'numbered'
              ? selectedBlock.props.pagination_style
              : 'infinite';
          const defaultPerPage = selectedBlock.type === 'product_grid' ? 20 : 10;
          const perPageVal = Number(selectedBlock.props?.per_page ?? defaultPerPage) || defaultPerPage;
          const perPageChoices = selectedBlock.type === 'product_grid' ? [8, 12, 20] : [6, 10, 16];
          return (
            <>
              <div>
                <span className="field-label">Load More Items</span>
                <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                  {(
                    [
                      { id: 'infinite', label: 'Auto-scroll' },
                      { id: 'load_more', label: 'Button' },
                      { id: 'numbered', label: '1 2 3' }
                    ] as const
                  ).map((pg) => (
                    <button
                      key={pg.id}
                      type="button"
                      className={pagStyle === pg.id ? 'active' : ''}
                      style={{ fontSize: 10.5, height: 25, padding: '0 2px' }}
                      onClick={() =>
                        updateSelectedBlock({
                          props: { ...(selectedBlock.props || {}), pagination_style: pg.id }
                        })
                      }
                    >
                      {pg.label}
                    </button>
                  ))}
                </div>
              </div>
              <div>
                <span className="field-label">Items Per Page</span>
                <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                  {perPageChoices.map((n) => (
                    <button
                      key={n}
                      type="button"
                      className={perPageVal === n ? 'active' : ''}
                      style={{ fontSize: 10.5, height: 24 }}
                      onClick={() =>
                        updateSelectedBlock({
                          props: { ...(selectedBlock.props || {}), per_page: n }
                        })
                      }
                    >
                      {n}
                    </button>
                  ))}
                </div>
              </div>
              {selectedBlock.type === 'product_grid' && (
                <>
                  <div className="switch-row">
                    <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Sort &amp; Filter Toolbar</span>
                    <ToggleSwitch
                      checked={selectedBlock.props?.show_sort !== false}
                      tone="accent"
                      label="Show sort and filter toolbar"
                      onChange={(next) =>
                        updateSelectedBlock({
                          props: { ...(selectedBlock.props || {}), show_sort: next }
                        })
                      }
                    />
                  </div>
                  <div className="switch-row">
                    <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Show Filter Button</span>
                    <ToggleSwitch
                      checked={
                        typeof selectedBlock.props?.show_filter_sheet === 'boolean'
                          ? selectedBlock.props.show_filter_sheet
                          : selectedBlock.data_binding === 'woo:all' || selectedBlock.data_binding === 'woo:featured'
                      }
                      tone="accent"
                      label="Show multi-attribute filter sheet button"
                      onChange={(next) =>
                        updateSelectedBlock({
                          props: { ...(selectedBlock.props || {}), show_filter_sheet: next }
                        })
                      }
                    />
                  </div>
                </>
              )}
              {selectedBlock.type === 'posts_feed' && (
                <div className="switch-row">
                  <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Show Article Excerpt</span>
                  <ToggleSwitch
                    checked={selectedBlock.props?.show_excerpt !== false}
                    tone="accent"
                    label="Show article excerpt"
                    onChange={(next) =>
                      updateSelectedBlock({
                        props: { ...(selectedBlock.props || {}), show_excerpt: next }
                      })
                    }
                  />
                </div>
              )}
            </>
          );
        })()}
        {selectedBlock.type === 'category_strip' && (() => {
          const catLayout =
            selectedBlock.props?.layout_style === 'photo_circles' || selectedBlock.props?.layout_style === 'photo_cards'
              ? selectedBlock.props.layout_style
              : 'pills';
          return (
            <div>
              <span className="field-label">Display Style</span>
              <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                {(
                  [
                    { id: 'pills', label: 'Text Pills' },
                    { id: 'photo_circles', label: 'Photo Circles' },
                    { id: 'photo_cards', label: 'Photo Cards' }
                  ] as const
                ).map((opt) => (
                  <button
                    key={opt.id}
                    type="button"
                    className={catLayout === opt.id ? 'active' : ''}
                    style={{ fontSize: 10, height: 25, padding: '0 2px' }}
                    onClick={() =>
                      updateSelectedBlock({
                        props: { ...(selectedBlock.props || {}), layout_style: opt.id }
                      })
                    }
                  >
                    {opt.label}
                  </button>
                ))}
              </div>
            </div>
          );
        })()}
        {selectedBlock.type === 'cart_summary' && (
          <div>
            <label className="field-label" htmlFor="free-shipping-threshold-input">Free Shipping Goal ($)</label>
            <input
              id="free-shipping-threshold-input"
              className="input mono"
              type="number"
              min={0}
              max={10000}
              value={Number(selectedBlock.props?.free_shipping_threshold ?? project.publish.free_shipping_threshold ?? 75)}
              onChange={(e) => {
                const val = Math.max(0, Number(e.target.value) || 0);
                updateSelectedBlock({
                  props: { ...(selectedBlock.props || {}), free_shipping_threshold: val }
                });
              }}
            />
          </div>
        )}
        {selectedBlock.type === 'spacer_divider' && (() => {
          const divStyle =
            selectedBlock.props?.divider_style === 'space' ||
            selectedBlock.props?.divider_style === 'hairline' ||
            selectedBlock.props?.divider_style === 'dashed'
              ? selectedBlock.props.divider_style
              : selectedBlock.props?.show_divider === false
                ? 'space'
                : 'hairline';
          return (
            <>
              <div>
                <span className="field-label">Spacing Size</span>
                <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                  {(['sm', 'md', 'lg'] as const).map((sz) => (
                    <button
                      key={sz}
                      type="button"
                      className={(selectedBlock.props?.size || 'md') === sz ? 'active' : ''}
                      onClick={() => updateSelectedBlock({ props: { ...(selectedBlock.props || {}), size: sz } })}
                    >
                      {sz === 'sm' ? 'Small' : sz === 'md' ? 'Medium' : 'Large'}
                    </button>
                  ))}
                </div>
              </div>
              <div>
                <span className="field-label">Divider Style</span>
                <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                  {(
                    [
                      { id: 'space', label: 'Space Only' },
                      { id: 'hairline', label: 'Hairline' },
                      { id: 'dashed', label: 'Dashed' }
                    ] as const
                  ).map((st) => (
                    <button
                      key={st.id}
                      type="button"
                      className={divStyle === st.id ? 'active' : ''}
                      style={{ fontSize: 10.2, height: 24, padding: '0 2px' }}
                      onClick={() =>
                        updateSelectedBlock({
                          props: {
                            ...(selectedBlock.props || {}),
                            divider_style: st.id,
                            show_divider: st.id !== 'space'
                          }
                        })
                      }
                    >
                      {st.label}
                    </button>
                  ))}
                </div>
              </div>
              <div>
                <label className="field-label" htmlFor="ed-spacer-label">Centered Label (optional)</label>
                <input
                  id="ed-spacer-label"
                  className="input"
                  maxLength={32}
                  placeholder="e.g. OR, FEATURED"
                  value={typeof selectedBlock.props?.label === 'string' ? selectedBlock.props.label : ''}
                  onChange={(e) =>
                    updateSelectedBlock({
                      props: { ...(selectedBlock.props || {}), label: e.target.value }
                    })
                  }
                />
              </div>
            </>
          );
        })()}
        {selectedBlock.type === 'promo_banner_grid' && (
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            {(['1-up', '2-up'] as const).map((lay) => (
              <button
                key={lay}
                type="button"
                className={(selectedBlock.props?.layout || '2-up') === lay ? 'active' : ''}
                onClick={() => updateSelectedBlock({ props: { ...(selectedBlock.props || {}), layout: lay } })}
              >
                {lay === '1-up' ? '1 Wide Banner' : '2 Side-by-Side'}
              </button>
            ))}
          </div>
        )}
        {selectedBlock.type === 'post_detail' && (
          <>
          <div className="switch-row">
            <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Read Aloud (Audio)</span>
            <ToggleSwitch
              checked={Boolean(selectedBlock.props?.enable_tts ?? project.publish.enable_tts)}
              tone="accent"
              label="Read Aloud Audio"
              onChange={(next) => {
                const updated: AppProject = {
                  ...project,
                  publish: { ...project.publish, enable_tts: next },
                  screens: project.screens.map((s) =>
                    s.id === screen.id
                      ? {
                          ...s,
                          blocks: s.blocks.map((b) =>
                            b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_tts: next } } : b
                          )
                        }
                      : s
                  )
                };
                onUpdateProject(updated, next ? 'Read Aloud Audio Enabled' : 'Read Aloud Audio Disabled');
              }}
            />
          </div>
          <div className="switch-row">
            <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Font Size Controls (A− / A+)</span>
            <ToggleSwitch
              checked={selectedBlock.props?.show_font_controls !== false}
              tone="accent"
              label="Show font size controls"
              onChange={(next) =>
                updateSelectedBlock({
                  props: { ...(selectedBlock.props || {}), show_font_controls: next }
                })
              }
            />
          </div>
          <div className="switch-row">
            <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Report Content Button</span>
            <ToggleSwitch
              checked={selectedBlock.props?.show_ugc_report !== false}
              tone="accent"
              label="Show report content button"
              onChange={(next) =>
                updateSelectedBlock({
                  props: { ...(selectedBlock.props || {}), show_ugc_report: next }
                })
              }
            />
          </div>
          </>
        )}
        {selectedBlock.type === 'search_bar' && (
          <div className="switch-row">
            <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Barcode Scanner</span>
            <ToggleSwitch
              checked={Boolean(selectedBlock.props?.enable_barcode ?? project.publish.enable_barcode)}
              tone="accent"
              label="Barcode Scanner"
              onChange={(next) => {
                const updated: AppProject = {
                  ...project,
                  publish: { ...project.publish, enable_barcode: next },
                  screens: project.screens.map((s) =>
                    s.id === screen.id
                      ? {
                          ...s,
                          blocks: s.blocks.map((b) =>
                            b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_barcode: next } } : b
                          )
                        }
                      : s
                  )
                };
                onUpdateProject(updated, next ? 'Enabled Barcode Scan' : 'Disabled Barcode Scan');
              }}
            />
          </div>
        )}
        {selectedBlock.type === 'profile_card' && (
          <div className="switch-row">
            <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Face ID / Fingerprint Lock</span>
            <ToggleSwitch
              checked={Boolean(selectedBlock.props?.enable_biometric ?? project.publish.enable_biometric)}
              tone="accent"
              label="Face ID or Fingerprint Lock"
              onChange={(next) => {
                const updated: AppProject = {
                  ...project,
                  publish: { ...project.publish, enable_biometric: next },
                  screens: project.screens.map((s) =>
                    s.id === screen.id
                      ? {
                          ...s,
                          blocks: s.blocks.map((b) =>
                            b.id === selectedBlock.id ? { ...b, props: { ...(b.props || {}), enable_biometric: next } } : b
                          )
                        }
                      : s
                  )
                };
                onUpdateProject(updated, next ? 'Enabled Biometric Lock' : 'Disabled Biometric Lock');
              }}
            />
          </div>
        )}
        <Suspense fallback={<div className="hint-text" style={{ padding: '6px 0' }}>Loading editor…</div>}>
          <BlockContentEditors
            block={selectedBlock}
            screens={project.screens}
            projectSlug={project.slug}
            wpUrl={project.source.wp_url}
            projectMedia={projectMedia}
            customIconDataUrl={customIconDataUrl}
            onRefreshProjectMedia={onRefreshProjectMedia}
            onGoConnect={onGoConnect}
            onSelectSystemScreen={onSelectSystemScreen}
            onPatchProps={(patch) =>
              updateSelectedBlock({
                props: { ...(selectedBlock.props || {}), ...patch }
              })
            }
            onPatchBlock={(patch) => updateSelectedBlock(patch)}
          />
        </Suspense>
      </div>

      {/* CAPABILITY-DRIVEN PLAIN-ENGLISH VISUAL ACTION PICKER (hidden on Spacer/Divider and Product Detail) */}
      {!isSpacer && selectedBlock.type !== 'product_detail' && (
      <div className="inspector-section">
        <div className="micro-heading">When Tapped</div>
        {(() => {
          const actType = selectedBlock.action?.type || 'none';
          const actTarget = selectedBlock.action?.target || '';
          const isContactUrl =
            actType === 'open_url' &&
            (actTarget.startsWith('tel:') ||
              actTarget.startsWith('mailto:') ||
              actTarget.startsWith('https://wa.me/'));
          const showCommerceActions =
            hasCommerceCapability || actType === 'open_product' || actType === 'add_to_cart';
          const showSubmitForm = selectedBlock.type === 'contact_form' || actType === 'submit_form';

          const actionChoices: Array<{
            id: string;
            label: string;
            icon: React.ReactNode;
            active: boolean;
            onPick: () => void;
          }> = [
            {
              id: 'none',
              label: 'None',
              icon: <Slash size={11} />,
              active: actType === 'none',
              onPick: () => updateSelectedBlock({ action: { type: 'none', target: '' } })
            },
            {
              id: 'open_screen',
              label: 'Open Page',
              icon: <LayoutGrid size={11} />,
              active: actType === 'open_screen',
              onPick: () =>
                updateSelectedBlock({
                  action: { type: 'open_screen', target: project.screens[0]?.id || 'home' }
                })
            },
            ...(showCommerceActions
              ? [
                  {
                    id: 'open_product',
                    label: 'View Product',
                    icon: <ShoppingBag size={11} />,
                    active: actType === 'open_product',
                    onPick: () => updateSelectedBlock({ action: { type: 'open_product', target: '' } })
                  },
                  {
                    id: 'add_to_cart',
                    label: 'Add to Cart',
                    icon: <ShoppingCart size={11} />,
                    active: actType === 'add_to_cart',
                    onPick: () => updateSelectedBlock({ action: { type: 'add_to_cart', target: '' } })
                  }
                ]
              : []),
            {
              id: 'open_post',
              label: 'Read Post',
              icon: <FileText size={11} />,
              active: actType === 'open_post',
              onPick: () => updateSelectedBlock({ action: { type: 'open_post', target: '' } })
            },
            {
              id: 'contact',
              label: 'Call / Chat',
              icon: <Phone size={11} />,
              active: isContactUrl,
              onPick: () =>
                updateSelectedBlock({
                  action: { type: 'open_url', target: isContactUrl ? actTarget : 'tel:+15551234567' }
                })
            },
            {
              id: 'open_url',
              label: 'Web Link',
              icon: <Globe size={11} />,
              active: actType === 'open_url' && !isContactUrl,
              onPick: () =>
                updateSelectedBlock({
                  action: {
                    type: 'open_url',
                    target: actType === 'open_url' && !isContactUrl ? actTarget : 'https://'
                  }
                })
            },
            ...(showSubmitForm
              ? [
                  {
                    id: 'submit_form',
                    label: 'Submit Form',
                    icon: <Send size={11} />,
                    active: actType === 'submit_form',
                    onPick: () => updateSelectedBlock({ action: { type: 'submit_form', target: 'contact' } })
                  }
                ]
              : [])
          ];

          return (
            <>
              <div className="action-picker-grid" role="group" aria-label="Tap action">
                {actionChoices.map((ch) => (
                  <button
                    key={ch.id}
                    type="button"
                    className={`action-chip ${ch.active ? 'active' : ''}`}
                    aria-pressed={ch.active}
                    onClick={ch.onPick}
                  >
                    {ch.icon}
                    <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {ch.label}
                    </span>
                  </button>
                ))}
              </div>

              {actType === 'open_screen' && (
                <StudioSelect
                  ariaLabel="Target page"
                  value={actTarget}
                  onChange={(tgt) =>
                    updateSelectedBlock({ action: { ...selectedBlock.action, target: tgt } })
                  }
                  options={project.screens.map((s) => ({ value: s.id, label: `→ ${s.title}` }))}
                />
              )}
              {(actType === 'open_product' || actType === 'open_post' || actType === 'add_to_cart') && (
                <div>
                  <label className="field-label" htmlFor="block-action-target-id" style={{ fontSize: 10.5 }}>
                    {actType === 'open_post' ? 'Article ID (optional)' : 'Product ID (optional)'}
                  </label>
                  <input
                    id="block-action-target-id"
                    className="input mono"
                    placeholder={
                      actType === 'open_post'
                        ? 'Leave blank to open latest articles'
                        : 'Leave blank to open your catalog'
                    }
                    value={/^\d+$/.test(actTarget) ? actTarget : ''}
                    onChange={(e) =>
                      updateSelectedBlock({
                        action: { ...selectedBlock.action, target: e.target.value.replace(/[^0-9]/g, '').slice(0, 12) }
                      })
                    }
                  />
                </div>
              )}
              {actType === 'open_url' && isContactUrl && (() => {
                const proto = actTarget.startsWith('mailto:')
                  ? 'mailto:'
                  : actTarget.startsWith('https://wa.me/')
                    ? 'https://wa.me/'
                    : 'tel:';
                const rawVal = actTarget.slice(proto.length);
                return (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                      {(
                        [
                          { id: 'tel:', label: 'Call' },
                          { id: 'mailto:', label: 'Email' },
                          { id: 'https://wa.me/', label: 'WhatsApp' }
                        ] as const
                      ).map((m) => (
                        <button
                          key={m.id}
                          type="button"
                          className={proto === m.id ? 'active' : ''}
                          style={{ fontSize: 10.5, height: 24 }}
                          onClick={() => updateSelectedBlock({ action: { type: 'open_url', target: m.id + rawVal } })}
                        >
                          {m.label}
                        </button>
                      ))}
                    </div>
                    <input
                      className="input mono"
                      aria-label="Contact link value"
                      placeholder={
                        proto === 'mailto:'
                          ? 'hello@yourbusiness.com'
                          : proto === 'https://wa.me/'
                            ? '15551234567'
                            : '+15551234567'
                      }
                      value={rawVal}
                      onChange={(e) =>
                        updateSelectedBlock({
                          action: { type: 'open_url', target: proto + e.target.value }
                        })
                      }
                    />
                  </div>
                );
              })()}
              {actType === 'open_url' && !isContactUrl && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <label className="field-label" htmlFor="block-action-url-input" style={{ fontSize: 10.5 }}>
                    Website Link or Path
                  </label>
                  <div style={{ position: 'relative' }}>
                    <input
                      id="block-action-url-input"
                      className="input"
                      aria-label="Target URL"
                      placeholder="https://yoursite.com/booking or /checkout"
                      value={actTarget}
                      onChange={(e) =>
                        updateSelectedBlock({
                          action: { ...selectedBlock.action, target: e.target.value }
                        })
                      }
                    />
                  </div>
                </div>
              )}
            </>
          );
        })()}
      </div>
      )}

      {/* Collapsed Advanced Drawer (product_detail renders its own unified More Options accordion) */}
      {selectedBlock.type !== 'product_detail' && (
      <div>
        <button
          className="btn btn-ghost btn-sm"
          style={{ width: '100%', justifyContent: 'space-between', padding: '0 4px' }}
          onClick={() => setAdvancedOpen((v) => !v)}
        >
          <span className="micro-heading">More Options</span>
          {advancedOpen ? <ChevronDown size={13} /> : <ChevronRight size={13} />}
        </button>
        {advancedOpen && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginTop: 10 }}>
            <div className="switch-row">
              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Lock Section</span>
              <ToggleSwitch
                checked={selectedBlock.locked}
                tone="accent"
                label="Lock Section"
                onChange={(next) => updateSelectedBlock({ locked: next })}
              />
            </div>
            {/* Only show generic Subtitle in More Options on blocks that render props.subtitle without a dedicated editor */}
            {selectedBlock.type === 'team_grid' && (
                <div>
                  <label className="field-label" htmlFor="block-subtitle-textarea">Subtitle</label>
                  <textarea
                    id="block-subtitle-textarea"
                    className="textarea"
                    rows={2}
                    value={(selectedBlock.props?.subtitle as string) || ''}
                    onChange={(e) =>
                      updateSelectedBlock({
                        props: {
                          ...(selectedBlock.props || {}),
                          subtitle: e.target.value
                        }
                      })
                    }
                  />
                </div>
              )}
          </div>
        )}
      </div>
      )}
      </>
      )}

      {/* DESIGN TAB: Calm WordPress-style Visual Appearance & Spacing */}
      {blockTab === 'design' && (
      <>
        {!isSpacer && (
          <>
            <div className="inspector-section">
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <div className="micro-heading">Colors</div>
                {hasVisualOverride && (
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    style={{ height: 18, padding: '0 5px', fontSize: 10, color: 'var(--accent-text)' }}
                    onClick={() => {
                      const nextProps = { ...(selectedBlock.props || {}) };
                      delete nextProps.style;
                      updateSelectedBlock({ accent: '', props: nextProps });
                    }}
                  >
                    Reset Style
                  </button>
                )}
              </div>

              {/* Background Color */}
              <div>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 5 }}>
                  <span className="field-label" style={{ marginBottom: 0 }}>Background</span>
                  <span className="hex-readout mono">{blockStyle.bg_color || 'Auto'}</span>
                </div>
                <div className="swatch-row" style={{ alignItems: 'center' }}>
                  <button
                    type="button"
                    className={`btn btn-sm ${!blockStyle.bg_color ? 'btn-soft' : ''}`}
                    style={{ height: 22, padding: '0 6px', fontSize: 10 }}
                    onClick={() => patchVisualStyle({ bg_color: '' })}
                  >
                    Auto
                  </button>
                  <button
                    type="button"
                    className={`btn btn-sm ${blockStyle.bg_color === 'transparent' ? 'btn-soft' : ''}`}
                    style={{ height: 22, padding: '0 6px', fontSize: 10 }}
                    onClick={() => patchVisualStyle({ bg_color: 'transparent' })}
                  >
                    None
                  </button>
                  {BG_SWATCHES.map((hex) => (
                    <button
                      key={hex}
                      type="button"
                      className={`swatch ${blockStyle.bg_color === hex ? 'active' : ''}`}
                      style={{ background: hex, border: '1px solid var(--glass-border-strong)' }}
                      title={`Background ${hex}`}
                      aria-label={`Set section background ${hex}`}
                      onClick={() => patchVisualStyle({ bg_color: hex })}
                    />
                  ))}
                  <input
                    type="color"
                    aria-label="Custom section background color"
                    title="Pick custom background color"
                    style={{ width: 22, height: 22, padding: 0, border: 'none', background: 'transparent', cursor: 'pointer' }}
                    value={blockStyle.bg_color && /^#[0-9a-fA-F]{6}$/.test(blockStyle.bg_color) ? blockStyle.bg_color : '#FFFFFF'}
                    onChange={(e) => patchVisualStyle({ bg_color: e.target.value.toUpperCase() })}
                  />
                </div>
              </div>

              {/* Text Color */}
              <div>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 5 }}>
                  <span className="field-label" style={{ marginBottom: 0 }}>Text Color</span>
                  <span className="hex-readout mono">{blockStyle.text_color || 'Auto'}</span>
                </div>
                <div className="swatch-row" style={{ alignItems: 'center' }}>
                  <button
                    type="button"
                    className={`btn btn-sm ${!blockStyle.text_color ? 'btn-soft' : ''}`}
                    style={{ height: 22, padding: '0 6px', fontSize: 10 }}
                    onClick={() => patchVisualStyle({ text_color: '' })}
                  >
                    Auto
                  </button>
                  {TEXT_SWATCHES.map((hex) => (
                    <button
                      key={hex}
                      type="button"
                      className={`swatch ${blockStyle.text_color === hex ? 'active' : ''}`}
                      style={{ background: hex, border: '1px solid var(--glass-border-strong)' }}
                      title={`Text ${hex}`}
                      aria-label={`Set section text color ${hex}`}
                      onClick={() => patchVisualStyle({ text_color: hex })}
                    />
                  ))}
                  <input
                    type="color"
                    aria-label="Custom section text color"
                    title="Pick custom text color"
                    style={{ width: 22, height: 22, padding: 0, border: 'none', background: 'transparent', cursor: 'pointer' }}
                    value={blockStyle.text_color && /^#[0-9a-fA-F]{6}$/.test(blockStyle.text_color) ? blockStyle.text_color : '#0F172A'}
                    onChange={(e) => patchVisualStyle({ text_color: e.target.value.toUpperCase() })}
                  />
                </div>
                {lowTextContrast && (
                  <div className="field-error-hint" role="status" style={{ color: 'var(--warn-text)' }}>
                    Low contrast against background — pick a darker or lighter text color for readability.
                  </div>
                )}
              </div>

              {/* Accent / Button Color */}
              <div>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 5 }}>
                  <span className="field-label" style={{ marginBottom: 0 }}>Accent / Button</span>
                  <span className="hex-readout mono">{selectedBlock.accent || 'App Theme'}</span>
                </div>
                <div className="swatch-row" style={{ alignItems: 'center' }}>
                  <button
                    type="button"
                    className={`btn btn-sm ${!selectedBlock.accent ? 'btn-soft' : ''}`}
                    style={{ height: 22, padding: '0 6px', fontSize: 10 }}
                    onClick={() => updateSelectedBlock({ accent: '' })}
                  >
                    Auto
                  </button>
                  {SOLID_SWATCHES.slice(0, 6).map((sw) => (
                    <button
                      key={sw.hex}
                      type="button"
                      className={`swatch ${selectedBlock.accent === sw.hex ? 'active' : ''}`}
                      style={{ background: sw.hex }}
                      onClick={() => updateSelectedBlock({ accent: sw.hex })}
                      title={`${sw.name} (${sw.hex})`}
                      aria-label={`Select block accent ${sw.name}`}
                    />
                  ))}
                  <input
                    type="color"
                    aria-label="Custom section accent color"
                    title="Pick custom accent color"
                    style={{ width: 22, height: 22, padding: 0, border: 'none', background: 'transparent', cursor: 'pointer' }}
                    value={selectedBlock.accent && /^#[0-9a-fA-F]{6}$/.test(selectedBlock.accent) ? selectedBlock.accent : project.theme.primary_hex || '#2563EB'}
                    onChange={(e) => updateSelectedBlock({ accent: e.target.value.toUpperCase() })}
                  />
                </div>
              </div>
            </div>

            {/* Fonts */}
            <div className="inspector-section">
              <div className="micro-heading">Fonts</div>
              <div>
                <span className="field-label">Font Style</span>
                <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                  {(
                    [
                      { id: '', label: 'App Default' },
                      { id: 'clean', label: 'Clean Sans' },
                      { id: 'editorial', label: 'Serif' },
                      { id: 'geometric', label: 'Geometric' }
                    ] as const
                  ).map((fp) => (
                    <button
                      key={fp.id || 'default'}
                      type="button"
                      className={(blockStyle.font_preset || '') === fp.id ? 'active' : ''}
                      style={{ fontSize: 10.5, height: 24 }}
                      onClick={() => patchVisualStyle({ font_preset: fp.id })}
                    >
                      {fp.label}
                    </button>
                  ))}
                </div>
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: '1.35fr 1fr', gap: 6 }}>
                <div>
                  <span className="field-label">Text Size</span>
                  <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                    {(
                      [
                        { id: 'sm', label: 'S' },
                        { id: '', label: 'M' },
                        { id: 'lg', label: 'L' }
                      ] as const
                    ).map((sz) => (
                      <button
                        key={sz.label}
                        type="button"
                        className={(blockStyle.text_size || '') === sz.id ? 'active' : ''}
                        style={{ fontSize: 10.5, height: 24 }}
                        onClick={() => patchVisualStyle({ text_size: sz.id })}
                      >
                        {sz.label}
                      </button>
                    ))}
                  </div>
                </div>
                <div>
                  <span className="field-label">Align</span>
                  <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                    <button
                      type="button"
                      className={(blockStyle.text_align || 'left') === 'left' ? 'active' : ''}
                      style={{ height: 24, display: 'grid', placeItems: 'center' }}
                      aria-label="Align left"
                      onClick={() => patchVisualStyle({ text_align: '' })}
                    >
                      <AlignLeft size={12} />
                    </button>
                    <button
                      type="button"
                      className={blockStyle.text_align === 'center' ? 'active' : ''}
                      style={{ height: 24, display: 'grid', placeItems: 'center' }}
                      aria-label="Align center"
                      onClick={() => patchVisualStyle({ text_align: 'center' })}
                    >
                      <AlignCenter size={12} />
                    </button>
                  </div>
                </div>
              </div>
            </div>

            {/* Shape & Card Look */}
            <div className="inspector-section">
              <div className="micro-heading">Shape &amp; Card Look</div>
              <div>
                <span className="field-label">Corner Roundness</span>
                <div className="seg-control" style={{ gridTemplateColumns: 'repeat(4, 1fr)' }}>
                  {(
                    [
                      { id: '', label: 'Auto' },
                      { id: 'sharp', label: 'Sharp' },
                      { id: 'soft', label: 'Soft' },
                      { id: 'pill', label: 'Round' }
                    ] as const
                  ).map((rd) => (
                    <button
                      key={rd.label}
                      type="button"
                      className={(blockStyle.radius || '') === rd.id ? 'active' : ''}
                      style={{ fontSize: 10, height: 24, padding: '0 2px' }}
                      onClick={() => patchVisualStyle({ radius: rd.id })}
                    >
                      {rd.label}
                    </button>
                  ))}
                </div>
              </div>
              <div>
                <span className="field-label">Card Look</span>
                <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                  {['minimal', 'editorial', 'compact', 'elevated'].map((preset) => (
                    <button
                      key={preset}
                      type="button"
                      className={selectedBlock.style_preset === preset ? 'active' : ''}
                      style={{ textTransform: 'capitalize', fontSize: 10.5, height: 24 }}
                      onClick={() => updateSelectedBlock({ style_preset: preset })}
                    >
                      {preset}
                    </button>
                  ))}
                </div>
              </div>
            </div>
          </>
        )}

        {/* CALM PER-BLOCK SPACING (1-Row Presets + Full-Bleed + Collapsed Custom Sliders) */}
        <div className="inspector-section">
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
            <div className="micro-heading">Spacing</div>
            {(() => {
              const sp = (selectedBlock.props?.spacing as BlockSpacing | undefined) || {};
              const hasOverride = Boolean(
                (sp.preset && sp.preset !== 'normal') ||
                  sp.full_bleed ||
                  typeof sp.mt === 'number' ||
                  typeof sp.mb === 'number' ||
                  typeof sp.py === 'number' ||
                  typeof sp.px === 'number'
              );
              if (!hasOverride) return null;
              return (
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ height: 18, padding: '0 5px', fontSize: 10, color: 'var(--accent-text)' }}
                  onClick={() => {
                    const nextProps = { ...(selectedBlock.props || {}) };
                    delete nextProps.spacing;
                    updateSelectedBlock({ props: nextProps });
                  }}
                >
                  Reset
                </button>
              );
            })()}
          </div>
          {(() => {
            const sp: BlockSpacing =
              selectedBlock.props?.spacing && typeof selectedBlock.props.spacing === 'object'
                ? (selectedBlock.props.spacing as BlockSpacing)
                : {};
            const activePreset: 'tight' | 'normal' | 'roomy' =
              sp.preset === 'tight' || sp.preset === 'roomy' ? sp.preset : 'normal';
            const isFullBleed = Boolean(sp.full_bleed);
            const patchSpacing = (next: BlockSpacing) => {
              updateSelectedBlock({
                props: {
                  ...(selectedBlock.props || {}),
                  spacing: next
                }
              });
            };
            const setPreset = (preset: 'tight' | 'normal' | 'roomy') => {
              const next: BlockSpacing = { preset };
              if (isFullBleed) next.full_bleed = true;
              patchSpacing(next);
            };
            const setCustomNum = (field: 'mt' | 'mb' | 'py' | 'px', raw: number) => {
              const val = Math.max(0, Math.min(32, Math.round(raw)));
              patchSpacing({
                ...sp,
                preset: activePreset,
                [field]: val
              });
            };
            const mtVal = typeof sp.mt === 'number' ? sp.mt : activePreset === 'roomy' ? 10 : 0;
            const mbVal = typeof sp.mb === 'number' ? sp.mb : activePreset === 'roomy' ? 10 : 0;
            const pyVal = typeof sp.py === 'number' ? sp.py : activePreset === 'roomy' ? 6 : 0;
            const pxVal = typeof sp.px === 'number' ? sp.px : 0;
            return (
              <>
                <div className="seg-control" role="group" aria-label="Block spacing preset" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                  {(
                    [
                      { id: 'tight', label: 'Tight' },
                      { id: 'normal', label: 'Normal' },
                      { id: 'roomy', label: 'Roomy' }
                    ] as const
                  ).map((opt) => (
                    <button
                      key={opt.id}
                      type="button"
                      className={activePreset === opt.id ? 'active' : ''}
                      onClick={() => setPreset(opt.id)}
                    >
                      {opt.label}
                    </button>
                  ))}
                </div>
                <div className="switch-row">
                  <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Full-Width</span>
                  <ToggleSwitch
                    checked={isFullBleed}
                    tone="accent"
                    label="Full-width edge-to-edge section"
                    onChange={(next) =>
                      patchSpacing({
                        ...sp,
                        preset: activePreset,
                        full_bleed: next
                      })
                    }
                  />
                </div>
                <div className="inspector-accordion">
                  <button
                    type="button"
                    className="inspector-accordion-trigger"
                    style={{ padding: '7px 9px', fontSize: 11 }}
                    aria-expanded={customSpacingOpen}
                    onClick={() => setCustomSpacingOpen((v) => !v)}
                  >
                    <span>Custom Spacing</span>
                    {customSpacingOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
                  </button>
                  {customSpacingOpen && (
                    <div className="inspector-accordion-body" style={{ padding: '8px 9px 9px', gap: 8 }}>
                      <label className="spacing-slider-row">
                        <span className="spacing-slider-head">
                          <span>Space Above</span>
                          <span className="mono">{mtVal}px</span>
                        </span>
                        <input
                          type="range"
                          className="studio-range"
                          aria-label="Space Above"
                          min={0}
                          max={32}
                          step={2}
                          value={mtVal}
                          onChange={(e) => setCustomNum('mt', Number(e.target.value))}
                        />
                      </label>
                      <label className="spacing-slider-row">
                        <span className="spacing-slider-head">
                          <span>Space Below</span>
                          <span className="mono">{mbVal}px</span>
                        </span>
                        <input
                          type="range"
                          className="studio-range"
                          aria-label="Space Below"
                          min={0}
                          max={32}
                          step={2}
                          value={mbVal}
                          onChange={(e) => setCustomNum('mb', Number(e.target.value))}
                        />
                      </label>
                      <label className="spacing-slider-row">
                        <span className="spacing-slider-head">
                          <span>Space Inside (Top &amp; Bottom)</span>
                          <span className="mono">{pyVal}px</span>
                        </span>
                        <input
                          type="range"
                          className="studio-range"
                          aria-label="Space Inside (Top & Bottom)"
                          min={0}
                          max={32}
                          step={2}
                          value={pyVal}
                          onChange={(e) => setCustomNum('py', Number(e.target.value))}
                        />
                      </label>
                      <label className="spacing-slider-row">
                        <span className="spacing-slider-head">
                          <span>Space Inside (Left &amp; Right)</span>
                          <span className="mono">{pxVal}px</span>
                        </span>
                        <input
                          type="range"
                          className="studio-range"
                          aria-label="Space Inside (Left & Right)"
                          min={0}
                          max={32}
                          step={2}
                          value={pxVal}
                          onChange={(e) => setCustomNum('px', Number(e.target.value))}
                        />
                      </label>
                    </div>
                  )}
                </div>
              </>
            );
          })()}
        </div>
      </>
      )}
    </>
  );
};
