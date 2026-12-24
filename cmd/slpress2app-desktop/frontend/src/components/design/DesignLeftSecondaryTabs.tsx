import React, { useEffect, useRef, useState } from 'react';
import {
  ArrowDown,
  ArrowUp,
  BookmarkPlus,
  Check,
  ChevronDown,
  ChevronRight,
  Loader2,
  Menu,
  Plus,
  RotateCcw,
  Sparkles,
  Trash2
} from 'lucide-react';
import type {
  AppProject,
  BlockCatalogItem,
  DrawerNavItem,
  PreviewData,
  ProjectMediaItem,
  Screen,
  SectionPresetMeta,
  SnapshotMeta
} from '../../types';
import { ToggleSwitch } from '../StudioControls';
import { buildDefaultDrawerItems, resolveDrawerItems } from '../../utils/systemScreens';
import { resolveLogoImageUrl } from '../../utils/studioPhotos';
import { NavIconPicker } from './NavIconPicker';
import { PhotoPickerField } from './PhotoPickerPopover';
import { SectionWireframe } from './SectionWireframe';
import { DesignLeftSiteDrawer, DesignLeftThemeDrawer } from './DesignLeftThemeAndSite';
import type { DesignLeftSection } from './DesignRightInspector';

type SectionIntentGroup = 'all' | 'banners' | 'products' | 'content' | 'trust';

function classifyBlockIntent(type: string): Exclude<SectionIntentGroup, 'all'> {
  if (
    type === 'header' ||
    type === 'hero_slider' ||
    type === 'cta_banner' ||
    type === 'announcement_bar' ||
    type === 'stories_bar' ||
    type === 'promo_banner_grid' ||
    type === 'flash_sale_countdown' ||
    type === 'newsletter_card'
  ) {
    return 'banners';
  }
  if (
    type === 'bento_grid' ||
    type === 'category_strip' ||
    type === 'category_grid' ||
    type === 'product_grid' ||
    type === 'product_carousel' ||
    type === 'tabbed_feed' ||
    type === 'menu_list' ||
    type === 'order_status_card' ||
    type === 'product_detail' ||
    type === 'cart_summary' ||
    type === 'checkout_handoff' ||
    type === 'brand_strip' ||
    type === 'search_bar' ||
    type === 'pricing_tiers' ||
    type === 'loyalty_card' ||
    type === 'quick_action_grid'
  ) {
    return 'products';
  }
  if (
    type === 'posts_feed' ||
    type === 'post_detail' ||
    type === 'rich_text' ||
    type === 'video_spotlight' ||
    type === 'image_gallery' ||
    type === 'before_after' ||
    type === 'web_embed' ||
    type === 'profile_card' ||
    type === 'team_grid' ||
    type === 'schedule_timeline' ||
    type === 'listing_cards'
  ) {
    return 'content';
  }
  return 'trust';
}

type PackCategoryFilter = 'all' | 'commerce' | 'content' | 'business';

function classifyPackCategory(preset: SectionPresetMeta): Exclude<PackCategoryFilter, 'all'> {
  const sig = `${preset.id} ${preset.name} ${preset.description} ${preset.blocks.map((b) => b.type).join(' ')}`.toLowerCase();
  if (/shop|store|product|cart|sale|flash|deal|checkout|promo|merch|brand|categor/.test(sig)) {
    return 'commerce';
  }
  if (/blog|news|article|post|editorial|podcast|video|story|stories|course|lesson|media|gallery|lookbook/.test(sig)) {
    return 'content';
  }
  return 'business';
}

function formatBackupTime(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) {
    return iso.slice(0, 19).replace('T', ' ');
  }
  const diffSec = Math.round((Date.now() - d.getTime()) / 1000);
  const localStr = d.toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit'
  });
  if (diffSec >= -15 && diffSec < 60) {
    return `Just now · ${localStr}`;
  }
  if (diffSec >= 60 && diffSec < 3600) {
    return `${Math.floor(diffSec / 60)}m ago · ${localStr}`;
  }
  return localStr;
}

export interface DesignLeftSecondaryTabsProps {
  leftSection: Exclude<DesignLeftSection, 'screens'>;
  setLeftSection: (sec: DesignLeftSection) => void;
  project: AppProject;
  screen: Screen;
  primaryHex: string;
  blockCatalog: BlockCatalogItem[];
  sectionPresets: SectionPresetMeta[];
  snapshots: SnapshotMeta[];
  initialCombosOpen?: boolean;
  previewData?: PreviewData;
  previewLoading?: boolean;
  demoMode?: boolean;
  onToggleDemoMode?: (demo: boolean) => void;
  onRefreshLiveData?: () => Promise<void>;
  onSyncPhoneDark?: (wantDark: boolean) => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onAddBlockFromCatalog: (item: BlockCatalogItem) => void;
  onAddSectionPreset: (preset: SectionPresetMeta) => void;
  onCreateSnapshot: (label: string) => Promise<void>;
  onRestoreSnapshot: (id: string) => Promise<void>;
  onDeleteSnapshot: (id: string) => Promise<void>;
  onOpenSaveKitModal?: () => void;
  onPreviewDrawer?: () => void;
  projectMedia?: ProjectMediaItem[];
  onRefreshProjectMedia?: () => Promise<void>;
  onGoConnect?: () => void;
  customIconDataUrl?: string;
  notify?: (msg: string) => void;
}

export const DesignLeftSecondaryTabs: React.FC<DesignLeftSecondaryTabsProps> = ({
  leftSection,
  setLeftSection,
  project,
  screen,
  primaryHex,
  blockCatalog,
  sectionPresets,
  snapshots,
  initialCombosOpen = false,
  previewData,
  previewLoading = false,
  demoMode = true,
  onToggleDemoMode,
  onRefreshLiveData,
  onSyncPhoneDark,
  onUpdateProject,
  onAddBlockFromCatalog,
  onAddSectionPreset,
  onCreateSnapshot,
  onRestoreSnapshot,
  onDeleteSnapshot,
  onOpenSaveKitModal,
  onPreviewDrawer,
  projectMedia = [],
  onRefreshProjectMedia,
  onGoConnect,
  customIconDataUrl,
  notify
}) => {
  const [blockSearch, setBlockSearch] = useState('');
  const [intentFilter, setIntentFilter] = useState<SectionIntentGroup>('all');
  const [packCategory, setPackCategory] = useState<PackCategoryFilter>('all');
  const [addTab, setAddTab] = useState<'blocks' | 'combos'>(initialCombosOpen ? 'combos' : 'blocks');
  const [recentlyAddedKey, setRecentlyAddedKey] = useState<string | null>(null);
  const addedBadgeTimerRef = useRef<number | null>(null);
  const [snapshotLabel, setSnapshotLabel] = useState('');
  const [savingBackup, setSavingBackup] = useState(false);
  const [backupJustSaved, setBackupJustSaved] = useState(false);
  const backupSavedTimerRef = useRef<number | null>(null);
  const [confirmRestoreId, setConfirmRestoreId] = useState<string | null>(null);
  const [confirmDeleteId, setConfirmDeleteId] = useState<string | null>(null);
  const [newDrawerLabel, setNewDrawerLabel] = useState('');
  const [newDrawerTarget, setNewDrawerTarget] = useState('home');
  const [navSubTab, setNavSubTab] = useState<'items' | 'style'>('items');
  const [expandedTabIdx, setExpandedTabIdx] = useState<number | null>(null);
  const [showLegalDrawerLinks, setShowLegalDrawerLinks] = useState(false);

  useEffect(() => {
    return () => {
      if (addedBadgeTimerRef.current) window.clearTimeout(addedBadgeTimerRef.current);
      if (backupSavedTimerRef.current) window.clearTimeout(backupSavedTimerRef.current);
    };
  }, []);

  const flashAddedBadge = (key: string) => {
    setRecentlyAddedKey(key);
    if (addedBadgeTimerRef.current) window.clearTimeout(addedBadgeTimerRef.current);
    addedBadgeTimerRef.current = window.setTimeout(() => {
      setRecentlyAddedKey((cur) => (cur === key ? null : cur));
    }, 1400);
  };

  if (leftSection === 'theme') {
    return (
      <DesignLeftThemeDrawer
        project={project}
        projectMedia={projectMedia}
        customIconDataUrl={customIconDataUrl}
        onRefreshProjectMedia={onRefreshProjectMedia}
        onGoConnect={onGoConnect}
        onUpdateProject={onUpdateProject}
        onSyncPhoneDark={onSyncPhoneDark}
      />
    );
  }

  if (leftSection === 'site') {
    return (
      <DesignLeftSiteDrawer
        project={project}
        previewData={previewData}
        previewLoading={previewLoading}
        demoMode={demoMode}
        onToggleDemoMode={onToggleDemoMode || (() => {})}
        onRefreshLiveData={onRefreshLiveData}
        onGoConnect={onGoConnect}
        notify={notify}
      />
    );
  }

  if (leftSection === 'blocks') {
    const q = blockSearch.trim().toLowerCase();
    const filteredCombos = sectionPresets.filter((p) => {
      if (packCategory !== 'all' && classifyPackCategory(p) !== packCategory) return false;
      if (!q) return true;
      return p.name.toLowerCase().includes(q) || p.description.toLowerCase().includes(q);
    });
    return (
      <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
        <div className="rail-header">
          <span>+ Add Section</span>
          <button className="btn btn-ghost btn-sm" style={{ height: 22 }} onClick={() => setLeftSection('screens')}>
            Done
          </button>
        </div>

        <input
          className="input"
          aria-label="Search sections"
          style={{ height: 28, fontSize: 11.5, padding: '2px 9px' }}
          placeholder="Search sections..."
          value={blockSearch}
          onChange={(e) => setBlockSearch(e.target.value)}
        />

        {sectionPresets.length > 0 && (
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            <button
              type="button"
              className={addTab === 'blocks' ? 'active' : ''}
              style={{ fontSize: 10.2, minHeight: 26, minWidth: 0, padding: '3px 4px', whiteSpace: 'nowrap' }}
              onClick={() => setAddTab('blocks')}
            >
              Sections ({blockCatalog.length})
            </button>
            <button
              type="button"
              className={addTab === 'combos' ? 'active' : ''}
              title={`Ready-Made Packs (${sectionPresets.length})`}
              style={{
                fontSize: 10.2,
                minHeight: 26,
                minWidth: 0,
                padding: '3px 4px',
                display: 'inline-flex',
                alignItems: 'center',
                justifyContent: 'center',
                gap: 3,
                whiteSpace: 'nowrap'
              }}
              onClick={() => setAddTab('combos')}
            >
              <Sparkles size={10} style={{ flexShrink: 0 }} />
              <span style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>Packs ({sectionPresets.length})</span>
            </button>
          </div>
        )}

        {addTab === 'combos' ? (
          <>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
              {(
                [
                  { id: 'all', label: 'All' },
                  { id: 'commerce', label: 'Commerce' },
                  { id: 'content', label: 'Content' },
                  { id: 'business', label: 'Business' }
                ] as const
              ).map((cat) => (
                <button
                  key={cat.id}
                  type="button"
                  className={`filter-pill ${packCategory === cat.id ? 'active' : ''}`}
                  style={{ height: 22, padding: '0 8px', fontSize: 10.5 }}
                  onClick={() => setPackCategory(cat.id)}
                >
                  {cat.label}
                </button>
              ))}
            </div>
            <div className="blocks-scroll-list" style={{ gap: 6 }}>
              {filteredCombos.length === 0 ? (
                <div className="hint-text" style={{ padding: '16px 8px', textAlign: 'center' }}>
                  No ready-made packs match &ldquo;{blockSearch.trim() || packCategory}&rdquo;.
                </div>
              ) : (
                filteredCombos.map((preset) => {
                  const key = `pack:${preset.id}`;
                  const isAdded = recentlyAddedKey === key;
                  return (
                    <button
                      key={preset.id}
                      type="button"
                      className="section-wire-card"
                      style={{
                        padding: '7px 9px',
                        gap: 3,
                        textAlign: 'left',
                        position: 'relative',
                        borderColor: isAdded ? '#059669' : undefined
                      }}
                      onClick={() => {
                        onAddSectionPreset(preset);
                        flashAddedBadge(key);
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                        <span style={{ fontWeight: 600, fontSize: 11.5, color: 'var(--text)' }}>{preset.name}</span>
                        {isAdded ? (
                          <span
                            style={{
                              display: 'inline-flex',
                              alignItems: 'center',
                              gap: 3,
                              fontSize: 9.5,
                              fontWeight: 700,
                              padding: '1px 6px',
                              borderRadius: 999,
                              background: '#059669',
                              color: '#FFFFFF',
                              flexShrink: 0
                            }}
                          >
                            <Check size={9} /> Added
                          </span>
                        ) : (
                          <span className="page-row-badge">{preset.blocks.length}</span>
                        )}
                      </div>
                      <span style={{ fontSize: 10.2, color: 'var(--text-soft)', lineHeight: 1.35 }}>
                        {preset.description.replace(/\bBlock\b/g, 'Section')}
                      </span>
                    </button>
                  );
                })
              )}
            </div>
          </>
        ) : (
          <>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
              {(
                [
                  { id: 'all', label: 'All' },
                  { id: 'banners', label: 'Banners' },
                  { id: 'products', label: 'Products' },
                  { id: 'content', label: 'Content' },
                  { id: 'trust', label: 'Trust & Forms' }
                ] as const
              ).map((cat) => (
                <button
                  key={cat.id}
                  type="button"
                  className={`filter-pill ${intentFilter === cat.id ? 'active' : ''}`}
                  style={{ height: 22, padding: '0 8px', fontSize: 10.5 }}
                  onClick={() => setIntentFilter(cat.id)}
                >
                  {cat.label}
                </button>
              ))}
            </div>

            <div className="blocks-scroll-list">
              {(() => {
                const filteredBlocks = blockCatalog.filter((item) => {
                  if (intentFilter !== 'all' && classifyBlockIntent(item.type) !== intentFilter) return false;
                  if (q) {
                    return (
                      item.label.toLowerCase().includes(q) ||
                      item.description.toLowerCase().includes(q) ||
                      item.type.toLowerCase().includes(q)
                    );
                  }
                  return true;
                });
                if (filteredBlocks.length === 0) {
                  return (
                    <div className="hint-text" style={{ padding: '16px 8px', textAlign: 'center' }}>
                      No sections match &ldquo;{blockSearch.trim()}&rdquo;.
                    </div>
                  );
                }
                return (
                  <div className="section-drawer-grid">
                    {filteredBlocks.map((item) => {
                      const key = `blk:${item.type}`;
                      const isAdded = recentlyAddedKey === key;
                      return (
                        <button
                          key={item.type}
                          type="button"
                          className="section-wire-card"
                          style={{ position: 'relative', borderColor: isAdded ? '#059669' : undefined }}
                          title={item.description}
                          onClick={() => {
                            onAddBlockFromCatalog(item);
                            flashAddedBadge(key);
                          }}
                        >
                          <div className="section-wire-thumb" style={{ position: 'relative' }}>
                            <SectionWireframe type={item.type} accent={primaryHex} />
                            {isAdded && (
                              <span
                                style={{
                                  position: 'absolute',
                                  top: 3,
                                  right: 3,
                                  display: 'inline-flex',
                                  alignItems: 'center',
                                  gap: 2,
                                  fontSize: 9,
                                  fontWeight: 700,
                                  padding: '1px 5px',
                                  borderRadius: 999,
                                  background: '#059669',
                                  color: '#FFFFFF',
                                  boxShadow: '0 2px 6px rgba(5,150,105,0.35)'
                                }}
                              >
                                <Check size={8.5} /> Added
                              </span>
                            )}
                          </div>
                          <span
                            style={{
                              fontWeight: 600,
                              fontSize: 10.5,
                              color: 'var(--text)',
                              lineHeight: 1.25,
                              display: '-webkit-box',
                              WebkitLineClamp: 2,
                              WebkitBoxOrient: 'vertical',
                              overflow: 'hidden',
                              textAlign: 'left'
                            }}
                          >
                            {item.label}
                          </span>
                        </button>
                      );
                    })}
                  </div>
                );
              })()}
            </div>
          </>
        )}
      </div>
    );
  }

  if (leftSection === 'tabs') {
    const navMode: 'tabs' | 'tabs_drawer' | 'drawer_only' =
      project.theme.navigation_mode === 'drawer_only'
        ? 'drawer_only'
        : project.theme.navigation_mode === 'tabs_drawer' || project.theme.drawer_enabled
          ? 'tabs_drawer'
          : 'tabs';
    const drawerEnabled = navMode !== 'tabs';
    const showBottomBar = navMode !== 'drawer_only';
    const drawerItems = resolveDrawerItems(project);
    const updateDrawerItems = (nextItems: DrawerNavItem[], label: string) => {
      onUpdateProject(
        {
          ...project,
          theme: {
            ...project.theme,
            drawer_items: nextItems
          }
        },
        label
      );
    };
    const setNavigationMode = (nextMode: 'tabs' | 'tabs_drawer' | 'drawer_only') => {
      const nextDrawer = nextMode !== 'tabs';
      const initItems =
        project.theme.drawer_items && project.theme.drawer_items.length > 0
          ? project.theme.drawer_items
          : buildDefaultDrawerItems(project);
      onUpdateProject(
        {
          ...project,
          theme: {
            ...project.theme,
            navigation_mode: nextMode,
            drawer_enabled: nextDrawer,
            drawer_show_theme_toggle: project.theme.drawer_show_theme_toggle ?? true,
            drawer_items: nextDrawer ? initItems : project.theme.drawer_items
          }
        },
        `Set navigation mode to ${
          nextMode === 'drawer_only' ? 'Menu Only' : nextMode === 'tabs_drawer' ? 'Tabs + Slide-Out Menu' : 'Bottom Tabs'
        }`
      );
    };
    const moveTab = (idx: number, delta: -1 | 1) => {
      const target = idx + delta;
      if (target < 0 || target >= project.bottom_tabs.length) return;
      const copy = [...project.bottom_tabs];
      const [item] = copy.splice(idx, 1);
      copy.splice(target, 0, item);
      onUpdateProject({ ...project, bottom_tabs: copy }, 'Reordered bottom tabs');
    };
    const removeTab = (idx: number) => {
      if (project.bottom_tabs.length <= 2) return;
      onUpdateProject(
        { ...project, bottom_tabs: project.bottom_tabs.filter((_, i) => i !== idx) },
        'Removed bottom tab'
      );
    };
    const addTab = () => {
      if (project.bottom_tabs.length >= 5) return;
      const used = new Set(project.bottom_tabs.map((bt) => bt.screen_id));
      const candidate =
        project.screens.find((s) => s.kind !== 'detail' && !used.has(s.id)) ||
        project.screens.find((s) => !used.has(s.id)) ||
        project.screens[0];
      if (!candidate) return;
      onUpdateProject(
        {
          ...project,
          bottom_tabs: [
            ...project.bottom_tabs,
            {
              screen_id: candidate.id,
              label: candidate.title.slice(0, 14),
              icon: candidate.icon || 'layers'
            }
          ]
        },
        `Added ${candidate.title} tab`
      );
    };
    const assignableScreens = project.screens.filter((s) => s.kind !== 'detail');
    const activeTabStyle = project.theme.tab_bar_style || 'standard';
    const activeSurface = project.theme.tab_bar_surface || 'auto';
    const activeLabels = project.theme.tab_bar_labels || 'always';
    const activeDrawerHeader = project.theme.drawer_header_style === 'profile' ? 'profile' : 'brand';
    const activeDrawerSide = project.theme.drawer_side === 'right' ? 'right' : 'left';
    const mainDrawerItems = drawerItems.filter((it) => it.section !== 'legal');
    const legalDrawerItems = drawerItems.filter((it) => it.section === 'legal');
    return (
      <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 9 }}>
        <div className="rail-header">
          <span>Navigation &amp; Menu</span>
          {showBottomBar && navSubTab === 'items' && project.bottom_tabs.length < 5 && (
            <button
              type="button"
              className="btn btn-ghost btn-sm"
              style={{ height: 22, fontSize: 10.5 }}
              onClick={addTab}
              title="Add a bottom bar tab (up to 5)"
            >
              <Plus size={11} />
              <span>Add Tab</span>
            </button>
          )}
        </div>

        <div>
          <span className="field-label" id="nav-mode-label" style={{ fontSize: 10.5 }}>Navigation Mode</span>
          <div className="seg-control" role="group" aria-labelledby="nav-mode-label" style={{ gridTemplateColumns: '0.82fr 1.25fr 1.08fr', gap: 2 }}>
            {(
              [
                { id: 'tabs', label: 'Tabs' },
                { id: 'tabs_drawer', label: 'Tabs + Menu' },
                { id: 'drawer_only', label: 'Menu Only' }
              ] as const
            ).map((m) => (
              <button
                key={m.id}
                type="button"
                className={navMode === m.id ? 'active' : ''}
                style={{ fontSize: 10, minHeight: 28, padding: '4px 6px', whiteSpace: 'nowrap' }}
                onClick={() => setNavigationMode(m.id)}
              >
                {m.label}
              </button>
            ))}
          </div>
        </div>

        <div className="seg-control" role="tablist" aria-label="Menu editor view" style={{ gridTemplateColumns: '1fr 1fr', gap: 2 }}>
          <button
            type="button"
            role="tab"
            aria-selected={navSubTab === 'items'}
            className={navSubTab === 'items' ? 'active' : ''}
            style={{ fontSize: 10.8, height: 25 }}
            onClick={() => setNavSubTab('items')}
          >
            Items
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={navSubTab === 'style'}
            className={navSubTab === 'style' ? 'active' : ''}
            style={{ fontSize: 10.8, height: 25 }}
            onClick={() => setNavSubTab('style')}
          >
            Style
          </button>
        </div>

        <div className="blocks-scroll-list" style={{ gap: 8 }}>
          {navSubTab === 'items' ? (
            <>
              {showBottomBar && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  <span className="field-label" style={{ fontSize: 10, marginBottom: 0 }}>
                    Bottom Tabs ({project.bottom_tabs.length}/5)
                  </span>
                  {project.bottom_tabs.map((t, idx) => {
                    const isOpen = expandedTabIdx === idx;
                    const actionVal =
                      t.action_type === 'open_drawer'
                        ? '__open_drawer__'
                        : t.action_type === 'open_url'
                          ? '__open_url__'
                          : t.screen_id;
                    const targetScreenTitle =
                      project.screens.find((s) => s.id === t.screen_id)?.title || t.screen_id;
                    const subtitle =
                      t.action_type === 'open_drawer'
                        ? 'Opens Menu'
                        : t.action_type === 'open_url'
                          ? 'Link / Call'
                          : targetScreenTitle;
                    return (
                      <div
                        key={`${t.screen_id}-${idx}`}
                        className="glass-card"
                        style={{
                          padding: isOpen ? 8 : '5px 7px',
                          borderRadius: 10,
                          display: 'flex',
                          flexDirection: 'column',
                          gap: isOpen ? 6 : 0
                        }}
                      >
                        <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                          <span onClick={(e) => e.stopPropagation()} style={{ display: 'inline-flex' }}>
                            <NavIconPicker
                              compact
                              value={t.icon || 'home'}
                              ariaLabel={`Choose icon for ${t.label}`}
                              onChange={(nextIcon) =>
                                onUpdateProject(
                                  {
                                    ...project,
                                    bottom_tabs: project.bottom_tabs.map((bt, i) =>
                                      i === idx ? { ...bt, icon: nextIcon } : bt
                                    )
                                  },
                                  'Changed tab icon'
                                )
                              }
                            />
                          </span>
                          <button
                            type="button"
                            aria-expanded={isOpen}
                            onClick={() => setExpandedTabIdx(isOpen ? null : idx)}
                            style={{
                              flex: 1,
                              minWidth: 0,
                              border: 'none',
                              background: 'transparent',
                              padding: 0,
                              display: 'flex',
                              alignItems: 'center',
                              justifyContent: 'space-between',
                              gap: 6,
                              cursor: 'pointer',
                              textAlign: 'left',
                              color: 'var(--text)'
                            }}
                          >
                            <div style={{ minWidth: 0 }}>
                              <div
                                style={{
                                  fontSize: 11.8,
                                  fontWeight: 600,
                                  overflow: 'hidden',
                                  textOverflow: 'ellipsis',
                                  whiteSpace: 'nowrap'
                                }}
                              >
                                {t.label || 'Untitled'}
                              </div>
                              {!isOpen && (
                                <div
                                  style={{
                                    fontSize: 9.8,
                                    color: 'var(--text-soft)',
                                    overflow: 'hidden',
                                    textOverflow: 'ellipsis',
                                    whiteSpace: 'nowrap'
                                  }}
                                >
                                  {subtitle}
                                </div>
                              )}
                            </div>
                            <span style={{ color: 'var(--text-soft)', display: 'inline-flex', flexShrink: 0 }}>
                              {isOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
                            </span>
                          </button>
                        </div>

                        {isOpen && (
                          <div
                            style={{
                              display: 'flex',
                              flexDirection: 'column',
                              gap: 5,
                              paddingTop: 6,
                              borderTop: '1px solid var(--glass-border)'
                            }}
                          >
                            <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                              <input
                                className="input"
                                aria-label={`Tab ${idx + 1} label`}
                                maxLength={24}
                                style={{ height: 25, fontSize: 11.5, flex: 1, minWidth: 0 }}
                                value={t.label}
                                onChange={(e) => {
                                  const label = e.target.value.slice(0, 24);
                                  onUpdateProject(
                                    {
                                      ...project,
                                      bottom_tabs: project.bottom_tabs.map((bt, i) =>
                                        i === idx ? { ...bt, label } : bt
                                      )
                                    },
                                    'Renamed bottom tab'
                                  );
                                }}
                              />
                              <button
                                type="button"
                                className="btn btn-ghost btn-icon-sm"
                                style={{ width: 22, height: 22 }}
                                disabled={idx === 0}
                                title="Move tab left"
                                aria-label={`Move ${t.label} tab up`}
                                onClick={() => {
                                  moveTab(idx, -1);
                                  setExpandedTabIdx(Math.max(0, idx - 1));
                                }}
                              >
                                <ArrowUp size={10} />
                              </button>
                              <button
                                type="button"
                                className="btn btn-ghost btn-icon-sm"
                                style={{ width: 22, height: 22 }}
                                disabled={idx === project.bottom_tabs.length - 1}
                                title="Move tab right"
                                aria-label={`Move ${t.label} tab down`}
                                onClick={() => {
                                  moveTab(idx, 1);
                                  setExpandedTabIdx(Math.min(project.bottom_tabs.length - 1, idx + 1));
                                }}
                              >
                                <ArrowDown size={10} />
                              </button>
                              {project.bottom_tabs.length > 2 && (
                                <button
                                  type="button"
                                  className="btn btn-ghost btn-icon-sm"
                                  style={{ width: 22, height: 22, color: 'var(--text-soft)' }}
                                  title="Remove tab"
                                  aria-label={`Remove ${t.label} tab`}
                                  onClick={() => {
                                    removeTab(idx);
                                    setExpandedTabIdx(null);
                                  }}
                                >
                                  <Trash2 size={10} />
                                </button>
                              )}
                            </div>

                            <select
                              aria-label={`Action for ${t.label}`}
                              className="input"
                              style={{ height: 25, fontSize: 10.5, padding: '0 6px' }}
                              value={actionVal}
                              onChange={(e) => {
                                const val = e.target.value;
                                if (val === '__open_drawer__') {
                                  const initItems =
                                    project.theme.drawer_items && project.theme.drawer_items.length > 0
                                      ? project.theme.drawer_items
                                      : buildDefaultDrawerItems(project);
                                  onUpdateProject(
                                    {
                                      ...project,
                                      theme: {
                                        ...project.theme,
                                        navigation_mode: navMode === 'tabs' ? 'tabs_drawer' : navMode,
                                        drawer_enabled: true,
                                        drawer_items: initItems
                                      },
                                      bottom_tabs: project.bottom_tabs.map((bt, i) =>
                                        i === idx
                                          ? { ...bt, action_type: 'open_drawer', action_target: '', icon: bt.icon || 'menu' }
                                          : bt
                                      )
                                    },
                                    'Set tab to open Slide-Out Menu'
                                  );
                                  return;
                                }
                                if (val === '__open_url__') {
                                  onUpdateProject(
                                    {
                                      ...project,
                                      bottom_tabs: project.bottom_tabs.map((bt, i) =>
                                        i === idx
                                          ? { ...bt, action_type: 'open_url', action_target: bt.action_target || 'https://' }
                                          : bt
                                      )
                                    },
                                    'Set tab to open external link'
                                  );
                                  return;
                                }
                                const chosen = project.screens.find((s) => s.id === val);
                                onUpdateProject(
                                  {
                                    ...project,
                                    bottom_tabs: project.bottom_tabs.map((bt, i) =>
                                      i === idx
                                        ? {
                                            ...bt,
                                            screen_id: val,
                                            action_type: '',
                                            action_target: '',
                                            label: bt.label || chosen?.title || val
                                          }
                                        : bt
                                    )
                                  },
                                  'Changed tab destination page'
                                );
                              }}
                            >
                              <optgroup label="App Pages">
                                {assignableScreens.map((s) => (
                                  <option key={s.id} value={s.id}>
                                    Page: {s.title}
                                  </option>
                                ))}
                              </optgroup>
                              <optgroup label="Quick Actions">
                                <option value="__open_drawer__">Action: Open Slide-Out Menu</option>
                                <option value="__open_url__">Action: Open Link / Call / WhatsApp</option>
                              </optgroup>
                            </select>

                            {t.action_type === 'open_url' && (
                              <input
                                className="input"
                                aria-label={`Link URL for ${t.label}`}
                                placeholder="Website URL, phone number, or email"
                                style={{ height: 24, fontSize: 10.5, padding: '0 7px' }}
                                value={t.action_target || ''}
                                onChange={(e) =>
                                  onUpdateProject(
                                    {
                                      ...project,
                                      bottom_tabs: project.bottom_tabs.map((bt, i) =>
                                        i === idx ? { ...bt, action_target: e.target.value } : bt
                                      )
                                    },
                                    'Updated tab link URL'
                                  )
                                }
                              />
                            )}
                          </div>
                        )}
                      </div>
                    );
                  })}

                  {project.bottom_tabs.length < 5 && (
                    <button
                      type="button"
                      className="btn btn-soft btn-sm"
                      style={{ width: '100%', height: 25, fontSize: 10.8 }}
                      onClick={addTab}
                    >
                      <Plus size={11} />
                      <span>Add Bottom Tab ({project.bottom_tabs.length}/5)</span>
                    </button>
                  )}
                </div>
              )}

              {drawerEnabled && (
                <div className="glass-card" style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 7 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                      <Menu size={12} color="var(--accent-text)" />
                      <span style={{ fontSize: 11.5, fontWeight: 600 }}>Slide-Out Menu</span>
                    </div>
                    {onPreviewDrawer && (
                      <button
                        type="button"
                        className="btn btn-soft btn-sm"
                        style={{ height: 22, fontSize: 10.5, padding: '0 8px' }}
                        onClick={onPreviewDrawer}
                      >
                        Preview
                      </button>
                    )}
                  </div>

                  <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                    {mainDrawerItems.map((it) => (
                      <div
                        key={it.id}
                        style={{
                          display: 'flex',
                          alignItems: 'center',
                          gap: 4,
                          padding: '3px 5px',
                          borderRadius: 8,
                          background: 'var(--recessed-bg)',
                          border: '1px solid var(--recessed-border)'
                        }}
                      >
                        <NavIconPicker
                          compact
                          value={it.icon || 'layers'}
                          ariaLabel={`Choose icon for ${it.label}`}
                          onChange={(nextIcon) =>
                            updateDrawerItems(
                              drawerItems.map((x) => (x.id === it.id ? { ...x, icon: nextIcon } : x)),
                              'Changed drawer link icon'
                            )
                          }
                        />
                        <input
                          className="input"
                          aria-label={`Drawer item label ${it.label}`}
                          style={{ height: 22, fontSize: 11, padding: '1px 6px', flex: 1, minWidth: 0 }}
                          maxLength={28}
                          value={it.label}
                          onChange={(e) =>
                            updateDrawerItems(
                              drawerItems.map((x) => (x.id === it.id ? { ...x, label: e.target.value.slice(0, 28) } : x)),
                              'Renamed drawer item'
                            )
                          }
                        />
                        <button
                          type="button"
                          className="btn btn-ghost btn-icon-sm"
                          style={{ width: 20, height: 20, color: 'var(--text-soft)' }}
                          aria-label={`Remove ${it.label} from drawer`}
                          onClick={() =>
                            updateDrawerItems(
                              drawerItems.filter((x) => x.id !== it.id),
                              'Removed drawer item'
                            )
                          }
                        >
                          <Trash2 size={10} />
                        </button>
                      </div>
                    ))}

                    {legalDrawerItems.length > 0 && (
                      <div style={{ marginTop: 2 }}>
                        <button
                          type="button"
                          onClick={() => setShowLegalDrawerLinks((v) => !v)}
                          style={{
                            width: '100%',
                            border: 'none',
                            background: 'transparent',
                            padding: '4px 2px',
                            display: 'flex',
                            alignItems: 'center',
                            justifyContent: 'space-between',
                            fontSize: 10.2,
                            color: 'var(--text-soft)',
                            cursor: 'pointer'
                          }}
                        >
                          <span>+ {legalDrawerItems.length} legal pages auto-included</span>
                          {showLegalDrawerLinks ? <ChevronDown size={11} /> : <ChevronRight size={11} />}
                        </button>
                        {showLegalDrawerLinks && (
                          <div style={{ display: 'flex', flexDirection: 'column', gap: 4, marginTop: 3 }}>
                            {legalDrawerItems.map((it) => (
                              <div
                                key={it.id}
                                style={{
                                  display: 'flex',
                                  alignItems: 'center',
                                  gap: 4,
                                  padding: '3px 5px',
                                  borderRadius: 8,
                                  background: 'var(--recessed-bg)',
                                  border: '1px solid var(--recessed-border)'
                                }}
                              >
                                <NavIconPicker
                                  compact
                                  value={it.icon || 'file-text'}
                                  ariaLabel={`Choose icon for ${it.label}`}
                                  onChange={(nextIcon) =>
                                    updateDrawerItems(
                                      drawerItems.map((x) => (x.id === it.id ? { ...x, icon: nextIcon } : x)),
                                      'Changed drawer link icon'
                                    )
                                  }
                                />
                                <input
                                  className="input"
                                  aria-label={`Drawer item label ${it.label}`}
                                  style={{ height: 22, fontSize: 11, padding: '1px 6px', flex: 1, minWidth: 0 }}
                                  maxLength={28}
                                  value={it.label}
                                  onChange={(e) =>
                                    updateDrawerItems(
                                      drawerItems.map((x) =>
                                        x.id === it.id ? { ...x, label: e.target.value.slice(0, 28) } : x
                                      ),
                                      'Renamed drawer item'
                                    )
                                  }
                                />
                                <button
                                  type="button"
                                  className="btn btn-ghost btn-icon-sm"
                                  style={{ width: 20, height: 20, color: 'var(--text-soft)' }}
                                  aria-label={`Remove ${it.label} from drawer`}
                                  onClick={() =>
                                    updateDrawerItems(
                                      drawerItems.filter((x) => x.id !== it.id),
                                      'Removed drawer item'
                                    )
                                  }
                                >
                                  <Trash2 size={10} />
                                </button>
                              </div>
                            ))}
                          </div>
                        )}
                      </div>
                    )}

                    <form
                      onSubmit={(e) => {
                        e.preventDefault();
                        const lbl = newDrawerLabel.trim();
                        if (!lbl) return;
                        const nextItem: DrawerNavItem = {
                          id: `drw-${Date.now().toString(36)}`,
                          label: lbl.slice(0, 28),
                          icon: 'layers',
                          target: newDrawerTarget || 'home',
                          section: newDrawerTarget.startsWith('legal:') ? 'legal' : 'main'
                        };
                        updateDrawerItems([...drawerItems, nextItem], `Added "${lbl}" to Slide-Out Menu`);
                        setNewDrawerLabel('');
                      }}
                      style={{ display: 'flex', flexDirection: 'column', gap: 4, marginTop: 4 }}
                    >
                      <input
                        className="input"
                        aria-label="New slide-out menu link label"
                        placeholder="Add menu link..."
                        maxLength={28}
                        style={{ height: 25, fontSize: 11, padding: '2px 7px' }}
                        value={newDrawerLabel}
                        onChange={(e) => setNewDrawerLabel(e.target.value)}
                      />
                      <div style={{ display: 'flex', gap: 4 }}>
                        <select
                          aria-label="New slide-out menu link target"
                          className="input"
                          style={{ height: 25, fontSize: 10.5, padding: '0 6px', flex: 1 }}
                          value={newDrawerTarget}
                          onChange={(e) => setNewDrawerTarget(e.target.value)}
                        >
                          {project.screens.map((s) => (
                            <option key={s.id} value={s.id}>
                              → {s.title}
                            </option>
                          ))}
                          <option value="/account/orders">→ My Orders</option>
                          <option value="/account/wishlist">→ Wishlist</option>
                          <option value="legal:privacy">→ Privacy Policy</option>
                          <option value="legal:terms">→ Terms of Service</option>
                        </select>
                        <button type="submit" className="btn btn-soft btn-sm" style={{ height: 25, padding: '0 8px', fontSize: 10.5 }}>
                          Add
                        </button>
                      </div>
                    </form>
                  </div>
                </div>
              )}
            </>
          ) : (
            <>
              {showBottomBar && (
                <div className="glass-card" style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 9 }}>
                  <div>
                    <span className="field-label" id="tab-bar-style-label" style={{ fontSize: 10.2 }}>Bottom Bar Style</span>
                    <div className="tabbar-style-grid" role="group" aria-labelledby="tab-bar-style-label">
                      {(
                        [
                          { id: 'standard', label: 'Classic' },
                          { id: 'floating_pill', label: 'Floating Pill' },
                          { id: 'active_pill', label: 'Active Pill' },
                          { id: 'top_line', label: 'Top Line' },
                          { id: 'dot', label: 'Dot' },
                          { id: 'center_action', label: 'Center Action' }
                        ] as const
                      ).map((tb) => (
                        <button
                          key={tb.id}
                          type="button"
                          className={`tabbar-style-card ${activeTabStyle === tb.id ? 'active' : ''}`}
                          aria-pressed={activeTabStyle === tb.id}
                          onClick={() =>
                            onUpdateProject(
                              { ...project, theme: { ...project.theme, tab_bar_style: tb.id } },
                              `Set tab bar style to ${tb.label}`
                            )
                          }
                        >
                          <div
                            style={{
                              width: '100%',
                              height: 16,
                              borderRadius: tb.id === 'floating_pill' ? 999 : 4,
                              background: 'var(--glass-bg)',
                              border: '1px solid var(--glass-border-strong)',
                              display: 'flex',
                              alignItems: 'center',
                              justifyContent: 'space-around',
                              padding: '0 4px',
                              position: 'relative'
                            }}
                          >
                            {tb.id === 'top_line' && (
                              <span
                                style={{
                                  position: 'absolute',
                                  top: 0,
                                  left: 7,
                                  width: 10,
                                  height: 2,
                                  borderRadius: 2,
                                  background: primaryHex
                                }}
                              />
                            )}
                            {tb.id === 'center_action' ? (
                              <>
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: 'var(--text-soft)', opacity: 0.45 }} />
                                <span
                                  style={{
                                    width: 11,
                                    height: 11,
                                    marginTop: -6,
                                    borderRadius: 999,
                                    background: primaryHex,
                                    border: '1.5px solid var(--glass-bg)'
                                  }}
                                />
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: 'var(--text-soft)', opacity: 0.45 }} />
                              </>
                            ) : tb.id === 'active_pill' ? (
                              <>
                                <span
                                  style={{
                                    padding: '2px 6px',
                                    borderRadius: 999,
                                    background: `${primaryHex}28`,
                                    display: 'inline-flex',
                                    alignItems: 'center'
                                  }}
                                >
                                  <span style={{ width: 5, height: 5, borderRadius: 999, background: primaryHex }} />
                                </span>
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: 'var(--text-soft)', opacity: 0.45 }} />
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: 'var(--text-soft)', opacity: 0.45 }} />
                              </>
                            ) : tb.id === 'dot' ? (
                              <>
                                <span style={{ display: 'inline-flex', flexDirection: 'column', alignItems: 'center', gap: 1.5 }}>
                                  <span style={{ width: 5, height: 5, borderRadius: 999, background: primaryHex }} />
                                  <span style={{ width: 2.5, height: 2.5, borderRadius: 999, background: primaryHex }} />
                                </span>
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: 'var(--text-soft)', opacity: 0.45 }} />
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: 'var(--text-soft)', opacity: 0.45 }} />
                              </>
                            ) : (
                              <>
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: primaryHex }} />
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: 'var(--text-soft)', opacity: 0.45 }} />
                                <span style={{ width: 5, height: 5, borderRadius: 999, background: 'var(--text-soft)', opacity: 0.45 }} />
                              </>
                            )}
                          </div>
                          <span>{tb.label}</span>
                        </button>
                      ))}
                    </div>
                  </div>

                  <div>
                    <span className="field-label" style={{ fontSize: 10.2 }}>Bar Surface</span>
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                      {(
                        [
                          { id: 'auto', label: 'Auto' },
                          { id: 'dark', label: 'Dark' },
                          { id: 'brand', label: 'Brand' }
                        ] as const
                      ).map((sf) => (
                        <button
                          key={sf.id}
                          type="button"
                          className={activeSurface === sf.id ? 'active' : ''}
                          style={{ fontSize: 10.2, height: 24 }}
                          onClick={() =>
                            onUpdateProject(
                              { ...project, theme: { ...project.theme, tab_bar_surface: sf.id } },
                              `Set bar surface to ${sf.label}`
                            )
                          }
                        >
                          {sf.label}
                        </button>
                      ))}
                    </div>
                  </div>

                  <div>
                    <span className="field-label" style={{ fontSize: 10.2 }}>Tab Labels</span>
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                      {(
                        [
                          { id: 'always', label: 'Always' },
                          { id: 'active_only', label: 'Active' },
                          { id: 'icons_only', label: 'Icons Only' }
                        ] as const
                      ).map((lb) => (
                        <button
                          key={lb.id}
                          type="button"
                          className={activeLabels === lb.id ? 'active' : ''}
                          style={{ fontSize: 10, height: 24, padding: '0 2px' }}
                          onClick={() =>
                            onUpdateProject(
                              { ...project, theme: { ...project.theme, tab_bar_labels: lb.id } },
                              `Set tab labels to ${lb.label}`
                            )
                          }
                        >
                          {lb.label}
                        </button>
                      ))}
                    </div>
                  </div>
                </div>
              )}

              {drawerEnabled && (
                <div className="glass-card" style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 9 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                      <Menu size={12} color="var(--accent-text)" />
                      <span style={{ fontSize: 11.5, fontWeight: 600 }}>Slide-Out Menu</span>
                    </div>
                    {onPreviewDrawer && (
                      <button
                        type="button"
                        className="btn btn-soft btn-sm"
                        style={{ height: 22, fontSize: 10.5, padding: '0 8px' }}
                        onClick={onPreviewDrawer}
                      >
                        Preview
                      </button>
                    )}
                  </div>

                  <div>
                    <span className="field-label" style={{ fontSize: 10.2 }}>Menu Header</span>
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr', gap: 2 }}>
                      {(
                        [
                          { id: 'brand', label: 'Brand Logo' },
                          { id: 'profile', label: 'User Profile' }
                        ] as const
                      ).map((hd) => (
                        <button
                          key={hd.id}
                          type="button"
                          className={activeDrawerHeader === hd.id ? 'active' : ''}
                          style={{ fontSize: 10.2, height: 24 }}
                          onClick={() =>
                            onUpdateProject(
                              { ...project, theme: { ...project.theme, drawer_header_style: hd.id } },
                              `Set drawer header to ${hd.label}`
                            )
                          }
                        >
                          {hd.label}
                        </button>
                      ))}
                    </div>
                  </div>

                  {activeDrawerHeader === 'brand' && (() => {
                    const drawerLogoDisplay =
                      project.theme.drawer_logo_display === 'logo_only' || project.theme.drawer_logo_display === 'text_only'
                        ? project.theme.drawer_logo_display
                        : 'logo_text';
                    const drawerLogoUrl = (project.theme.drawer_logo_url || '').trim();
                    const homeScr = project.screens.find((s) => s.id === 'home') || project.screens[0];
                    const homeHdr = homeScr?.blocks.find((b) => b.type === 'header');
                    const homeHdrUrl = typeof homeHdr?.props?.logo_url === 'string' ? homeHdr.props.logo_url.trim() : '';
                    const mediaMap: Record<string, string> = {};
                    for (const it of projectMedia) {
                      mediaMap[it.asset_ref] = it.data_url;
                    }
                    const inheritedLogoPreview = resolveLogoImageUrl(homeHdrUrl, mediaMap) || customIconDataUrl;
                    return (
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
                        <div>
                          <span className="field-label" style={{ fontSize: 10.2 }}>Menu Brand Display</span>
                          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                            {(
                              [
                                { id: 'logo_text', label: 'Logo + Name' },
                                { id: 'logo_only', label: 'Logo Only' },
                                { id: 'text_only', label: 'Text Only' }
                              ] as const
                            ).map((opt) => (
                              <button
                                key={opt.id}
                                type="button"
                                className={drawerLogoDisplay === opt.id ? 'active' : ''}
                                style={{ fontSize: 9.8, height: 24, padding: '0 2px' }}
                                onClick={() =>
                                  onUpdateProject(
                                    { ...project, theme: { ...project.theme, drawer_logo_display: opt.id } },
                                    `Set drawer brand display to ${opt.label}`
                                  )
                                }
                              >
                                {opt.label}
                              </button>
                            ))}
                          </div>
                        </div>
                        {drawerLogoDisplay !== 'text_only' && (
                          <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                            <PhotoPickerField
                              label="Menu Logo (optional)"
                              logoMode
                              projectSlug={project.slug}
                              wpUrl={project.source.wp_url}
                              imageUrl={drawerLogoUrl}
                              fallbackPhoto={inheritedLogoPreview}
                              emptyLabel="Header Logo / App Icon"
                              helperText="Uses Header Logo or App Icon if empty"
                              projectMedia={projectMedia}
                              onRefreshProjectMedia={onRefreshProjectMedia || (async () => {})}
                              onSelectPhoto={(patch) =>
                                onUpdateProject(
                                  { ...project, theme: { ...project.theme, drawer_logo_url: patch.image_url ?? '' } },
                                  patch.image_url ? 'Updated slide-out menu logo' : 'Cleared slide-out menu logo override'
                                )
                              }
                              onGoConnect={onGoConnect}
                            />
                            {drawerLogoUrl !== '' && (
                              <button
                                type="button"
                                className="btn btn-soft btn-sm"
                                style={{ alignSelf: 'flex-start', height: 22, fontSize: 10.2 }}
                                onClick={() =>
                                  onUpdateProject(
                                    { ...project, theme: { ...project.theme, drawer_logo_url: '' } },
                                    'Reset drawer logo to default'
                                  )
                                }
                              >
                                Reset to Default
                              </button>
                            )}
                          </div>
                        )}
                      </div>
                    );
                  })()}

                  <div>
                    <span className="field-label" style={{ fontSize: 10.2 }}>Open From Side</span>
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr', gap: 2 }}>
                      {(
                        [
                          { id: 'left', label: 'Left Edge' },
                          { id: 'right', label: 'Right Edge' }
                        ] as const
                      ).map((sd) => (
                        <button
                          key={sd.id}
                          type="button"
                          className={activeDrawerSide === sd.id ? 'active' : ''}
                          style={{ fontSize: 10.2, height: 24 }}
                          onClick={() =>
                            onUpdateProject(
                              { ...project, theme: { ...project.theme, drawer_side: sd.id } },
                              `Set drawer side to ${sd.label}`
                            )
                          }
                        >
                          {sd.label}
                        </button>
                      ))}
                    </div>
                  </div>

                  <div>
                    <span className="field-label" style={{ fontSize: 10.2 }}>Menu Style &amp; Animation</span>
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', gap: 2 }}>
                      {(
                        [
                          { id: 'slide_over', label: 'Slide Over' },
                          { id: 'floating_card', label: 'Floating' },
                          { id: 'scale_reveal', label: 'Scale Push' }
                        ] as const
                      ).map((ds) => {
                        const curStyle =
                          project.theme.drawer_style === 'floating_card' || project.theme.drawer_style === 'scale_reveal'
                            ? project.theme.drawer_style
                            : 'slide_over';
                        return (
                          <button
                            key={ds.id}
                            type="button"
                            className={curStyle === ds.id ? 'active' : ''}
                            style={{ fontSize: 9.8, height: 24, padding: '0 2px' }}
                            onClick={() =>
                              onUpdateProject(
                                { ...project, theme: { ...project.theme, drawer_style: ds.id } },
                                `Set drawer style to ${ds.label}`
                              )
                            }
                          >
                            {ds.label}
                          </button>
                        );
                      })}
                    </div>
                  </div>

                  <div className="switch-row">
                    <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>WordPress Categories</span>
                    <ToggleSwitch
                      checked={Boolean(project.theme.drawer_show_categories)}
                      tone="accent"
                      label="Auto-include WordPress categories in drawer"
                      onChange={(next) =>
                        onUpdateProject(
                          { ...project, theme: { ...project.theme, drawer_show_categories: next } },
                          next ? 'Enabled WordPress categories in drawer' : 'Hidden WordPress categories in drawer'
                        )
                      }
                    />
                  </div>

                  <div className="switch-row">
                    <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>Dark/Light Switch</span>
                    <ToggleSwitch
                      checked={project.theme.drawer_show_theme_toggle !== false}
                      tone="accent"
                      label="Show dark mode toggle in drawer"
                      onChange={(next) =>
                        onUpdateProject(
                          { ...project, theme: { ...project.theme, drawer_show_theme_toggle: next } },
                          'Toggled drawer theme switch'
                        )
                      }
                    />
                  </div>
                </div>
              )}
            </>
          )}
        </div>
      </div>
    );
  }

  return (
    <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
      <div className="rail-header">
        <span>Backups ({snapshots.length})</span>
      </div>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (savingBackup) return;
          const lbl = snapshotLabel.trim() || `Backup (${screen.title})`;
          setSnapshotLabel('');
          setSavingBackup(true);
          void onCreateSnapshot(lbl)
            .then(() => {
              setBackupJustSaved(true);
              if (backupSavedTimerRef.current) window.clearTimeout(backupSavedTimerRef.current);
              backupSavedTimerRef.current = window.setTimeout(() => setBackupJustSaved(false), 1500);
            })
            .catch(() => {})
            .finally(() => setSavingBackup(false));
        }}
        style={{ display: 'flex', flexDirection: 'column', gap: 5 }}
      >
        <input
          className="input"
          aria-label="Backup name"
          maxLength={80}
          style={{ height: 27, fontSize: 11.5 }}
          placeholder="Backup name (optional)..."
          value={snapshotLabel}
          onChange={(e) => setSnapshotLabel(e.target.value)}
        />
        <button
          className="btn btn-soft btn-sm"
          type="submit"
          disabled={savingBackup}
          style={
            backupJustSaved
              ? { background: '#059669', borderColor: '#059669', color: '#FFFFFF' }
              : undefined
          }
        >
          {savingBackup ? (
            <>
              <Loader2 size={12} className="spin" />
              <span>Saving Backup…</span>
            </>
          ) : backupJustSaved ? (
            <>
              <Check size={12} />
              <span>Saved</span>
            </>
          ) : (
            <>
              <Plus size={12} />
              <span>Save Backup Now</span>
            </>
          )}
        </button>
      </form>
      {onOpenSaveKitModal && (
        <button
          type="button"
          className="btn btn-sm"
          style={{ width: '100%' }}
          onClick={onOpenSaveKitModal}
        >
          <BookmarkPlus size={12} />
          <span>Save as Starter Kit</span>
        </button>
      )}
      <div className="blocks-scroll-list" style={{ gap: 7 }}>
        {snapshots.length === 0 ? (
          <div style={{ fontSize: 11.5, color: 'var(--text-soft)', textAlign: 'center', padding: 12 }}>
            No backups yet. Every AI edit and manual save creates a restorable backup here.
          </div>
        ) : (
          snapshots.map((snap) => (
            <div key={snap.id} className="glass-card" style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 5 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                <span style={{ fontWeight: 600, fontSize: 11.5, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {snap.label}
                </span>
                <span className={`badge ${snap.auto ? '' : 'badge-accent'}`} style={{ fontSize: 9, padding: '1px 5px', flexShrink: 0 }}>
                  {snap.auto ? 'Auto' : 'Manual'}
                </span>
              </div>
              <div style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                {formatBackupTime(snap.created_at)}
              </div>
              {((snap.screen_count ?? 0) > 0 || (snap.block_count ?? 0) > 0) && (
                <div style={{ fontSize: 10, color: 'var(--text-muted)' }}>
                  {snap.screen_count ?? 0} {(snap.screen_count ?? 0) === 1 ? 'page' : 'pages'} · {snap.block_count ?? 0}{' '}
                  {(snap.block_count ?? 0) === 1 ? 'section' : 'sections'}
                </div>
              )}
              <div style={{ display: 'flex', gap: 5, marginTop: 1 }}>
                {confirmRestoreId === snap.id ? (
                  <>
                    <button
                      type="button"
                      className="btn btn-primary btn-sm"
                      style={{ flex: 1, height: 24, fontSize: 10.5 }}
                      onClick={() => {
                        setConfirmRestoreId(null);
                        void onRestoreSnapshot(snap.id).catch(() => {});
                      }}
                    >
                      Confirm Restore
                    </button>
                    <button
                      type="button"
                      className="btn btn-sm"
                      style={{ height: 24, fontSize: 10.5 }}
                      onClick={() => setConfirmRestoreId(null)}
                    >
                      Cancel
                    </button>
                  </>
                ) : confirmDeleteId === snap.id ? (
                  <>
                    <button
                      type="button"
                      className="btn btn-sm"
                      style={{
                        flex: 1,
                        height: 24,
                        fontSize: 10.5,
                        background: 'var(--danger)',
                        borderColor: 'var(--danger)',
                        color: '#FFFFFF'
                      }}
                      onClick={() => {
                        setConfirmDeleteId(null);
                        void onDeleteSnapshot(snap.id).catch(() => {});
                      }}
                    >
                      Confirm Delete
                    </button>
                    <button
                      type="button"
                      className="btn btn-sm"
                      style={{ height: 24, fontSize: 10.5 }}
                      onClick={() => setConfirmDeleteId(null)}
                    >
                      Cancel
                    </button>
                  </>
                ) : (
                  <>
                    <button
                      type="button"
                      className="btn btn-sm"
                      style={{ flex: 1, height: 24, fontSize: 11 }}
                      onClick={() => {
                        setConfirmDeleteId(null);
                        setConfirmRestoreId(snap.id);
                      }}
                    >
                      <RotateCcw size={10} />
                      <span>Restore</span>
                    </button>
                    <button
                      type="button"
                      className="btn btn-ghost btn-icon-sm"
                      style={{ color: 'var(--danger)' }}
                      onClick={() => {
                        setConfirmRestoreId(null);
                        setConfirmDeleteId(snap.id);
                      }}
                      title="Delete backup"
                      aria-label={`Delete backup ${snap.label}`}
                    >
                      <Trash2 size={11} />
                    </button>
                  </>
                )}
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
};
