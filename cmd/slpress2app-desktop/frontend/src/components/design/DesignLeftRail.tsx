import React, { useState } from 'react';
import {
  ArrowDown,
  ArrowUp,
  Eye,
  EyeOff,
  Lock,
  Plus,
  RotateCcw,
  Trash2,
  Unlock
} from 'lucide-react';
import type {
  AppProject,
  Block,
  BlockCatalogItem,
  Screen,
  SectionPresetMeta,
  SnapshotMeta
} from '../../types';
import { MiniScreenThumbnail } from '../StudioArt';

function blockDotColor(type: string, primaryHex: string): string {
  if (
    type === 'hero_slider' ||
    type === 'cta_banner' ||
    type === 'bento_grid' ||
    type === 'promo_banner_grid' ||
    type === 'stories_bar' ||
    type === 'video_spotlight'
  ) {
    return primaryHex || '#38BDF8';
  }
  if (type === 'flash_sale_countdown' || type === 'announcement_bar') return '#EF4444';
  if (
    type === 'product_grid' ||
    type === 'product_carousel' ||
    type === 'tabbed_feed' ||
    type === 'cart_summary' ||
    type === 'checkout_handoff' ||
    type === 'brand_strip'
  ) {
    return '#10B981';
  }
  if (type === 'posts_feed' || type === 'post_detail' || type === 'reviews_carousel') return '#F59E0B';
  return '#8B909A';
}

export interface DesignLeftRailProps {
  project: AppProject;
  screen: Screen;
  tabScreens: Screen[];
  detailScreens: Screen[];
  primaryHex: string;
  leftSection: 'screens' | 'blocks' | 'tabs' | 'backups';
  initialAddTab?: 'blocks' | 'presets';
  selectedBlockId: string | null;
  blockCatalog: BlockCatalogItem[];
  sectionPresets: SectionPresetMeta[];
  snapshots: SnapshotMeta[];
  onSelectScreen: (id: string) => void;
  onSelectBlock: (id: string | null) => void;
  phoneDark: boolean;
  studioDark: boolean;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onMutateScreen: (fn: (blocks: Block[]) => Block[], label: string) => void;
  onAddBlockFromCatalog: (item: BlockCatalogItem) => void;
  onAddSectionPreset: (preset: SectionPresetMeta) => void;
  onMoveBlock: (blockId: string, delta: -1 | 1) => void;
  onToggleScreenLock: () => void;
  onSetLeftSection: (sec: 'screens' | 'blocks' | 'tabs' | 'backups') => void;
  onSetRightTab: (tab: 'design' | 'ai') => void;
  onCreateSnapshot: (label: string) => Promise<void>;
  onRestoreSnapshot: (id: string) => Promise<void>;
  onDeleteSnapshot: (id: string) => Promise<void>;
  notify: (msg: string) => void;
}

export const DesignLeftRail: React.FC<DesignLeftRailProps> = ({
  project,
  screen,
  tabScreens,
  detailScreens,
  primaryHex,
  leftSection,
  initialAddTab = 'blocks',
  selectedBlockId,
  blockCatalog,
  sectionPresets,
  snapshots,
  onSelectScreen,
  onSelectBlock,
  phoneDark,
  studioDark,
  onUpdateProject,
  onMutateScreen,
  onAddBlockFromCatalog,
  onAddSectionPreset,
  onMoveBlock,
  onToggleScreenLock,
  onSetLeftSection,
  onSetRightTab,
  onCreateSnapshot,
  onRestoreSnapshot,
  onDeleteSnapshot,
  notify
}) => {
  const [addTab, setAddTab] = useState<'blocks' | 'presets'>(initialAddTab);
  const [blockCategoryFilter, setBlockCategoryFilter] = useState<string>('all');
  const [blockSearch, setBlockSearch] = useState('');
  const [snapshotLabel, setSnapshotLabel] = useState('');
  const [addingScreen, setAddingScreen] = useState(false);
  const [newScreenTitle, setNewScreenTitle] = useState('');
  const [newScreenError, setNewScreenError] = useState('');

  const addBlockFromCatalog = onAddBlockFromCatalog;
  const addSectionPreset = onAddSectionPreset;
  const moveBlock = onMoveBlock;
  const toggleScreenLock = onToggleScreenLock;
  const setLeftSection = onSetLeftSection;
  const setRightTab = onSetRightTab;
  const mutateScreen = onMutateScreen;

  const handleAddScreen = (e: React.FormEvent) => {
    e.preventDefault();
    const title = newScreenTitle.trim();
    if (!title) return;
    const rawLower = title.toLowerCase();
    const reservedScreenIds = new Set([
      'index',
      'layout',
      '_layout',
      '_sitemap',
      '+not-found',
      '+html',
      'product',
      'post',
      'checkout',
      'login',
      'register',
      'account',
      'custom',
      'delete_account',
      'delete-account',
      'report_content',
      'report-content',
      'not_found',
      'not-found'
    ]);
    // Check leading '_' or '+' and exact reserved names BEFORE slug normalization strips prefixes.
    if (rawLower.startsWith('_') || rawLower.startsWith('+') || reservedScreenIds.has(rawLower)) {
      const msg = "Screen names starting with '_' or '+' and reserved routes like '_layout' or 'index' cannot be used.";
      setNewScreenError(msg);
      notify(msg);
      return;
    }
    const id = rawLower
      .replace(/[^a-z0-9]+/g, '_')
      .replace(/^_|_$/g, '');
    if (!id || reservedScreenIds.has(id)) {
      const msg = "Screen names starting with '_' or '+' and reserved routes like '_layout' or 'index' cannot be used.";
      setNewScreenError(msg);
      notify(msg);
      return;
    }
    if (project.screens.some((s) => s.id === id)) {
      const msg = `A screen named "${title}" already exists. Choose a unique screen name.`;
      setNewScreenError(msg);
      notify(msg);
      return;
    }
    setNewScreenError('');
    const updated: AppProject = {
      ...project,
      screens: [
        ...project.screens,
        {
          id,
          title,
          icon: 'layers',
          kind: 'tab',
          locked: false,
          blocks: [
            {
              id: `blk-${Math.random().toString(36).slice(2, 8)}`,
              type: 'header',
              title,
              data_binding: 'custom',
              style_preset: 'minimal',
              accent: '',
              visible: true,
              locked: false,
              action: { type: 'none', target: '' }
            }
          ]
        }
      ],
      bottom_tabs:
        project.bottom_tabs.length < 5
          ? [...project.bottom_tabs, { screen_id: id, label: title, icon: 'layers' }]
          : project.bottom_tabs
    };
    onUpdateProject(updated, `Added screen ${title}`);
    onSelectScreen(id);
    setNewScreenTitle('');
    setAddingScreen(false);
  };

  return (
      <aside className="floating-left-sheet glass-panel">
        {leftSection === 'screens' && (
          <>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <div className="rail-header">
                <span>Screens ({project.screens.length})</span>
                <button
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 20, height: 20 }}
                  onClick={() => setAddingScreen((v) => !v)}
                  title="Add screen"
                  aria-label="Add new screen"
                >
                  <Plus size={12} />
                </button>
              </div>

              {addingScreen && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <form onSubmit={handleAddScreen} style={{ display: 'flex', gap: 4 }}>
                    <input
                      className="input"
                      aria-label="New screen name"
                      aria-invalid={Boolean(newScreenError)}
                      maxLength={40}
                      style={{ height: 26, fontSize: 11.5, padding: '2px 7px' }}
                      placeholder="Screen name..."
                      value={newScreenTitle}
                      onChange={(e) => {
                        setNewScreenTitle(e.target.value);
                        if (newScreenError) setNewScreenError('');
                      }}
                      autoFocus
                    />
                    <button className="btn btn-soft btn-sm" style={{ height: 26 }} type="submit">
                      Add
                    </button>
                  </form>
                  {newScreenError && (
                    <div className="field-error-hint" role="alert" style={{ fontSize: 10.5, marginTop: 0 }}>
                      {newScreenError}
                    </div>
                  )}
                </div>
              )}

              {/* Live 2x2 Visual Mini-Screen Thumbnail Grid (reflects Primary Brand Color live!) */}
              <div className="mini-screens-grid">
                {tabScreens.slice(0, 4).map((s) => (
                  <button
                    key={s.id}
                    className={`mini-screen-card ${s.id === screen.id ? 'active' : ''}`}
                    onClick={() => {
                      onSelectScreen(s.id);
                      onSelectBlock(null);
                    }}
                  >
                    <MiniScreenThumbnail screen={s} primaryHex={primaryHex} dark={phoneDark} studioDark={studioDark} />
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0 2px' }}>
                      <span style={{ fontSize: 10.5, fontWeight: s.id === screen.id ? 600 : 500, color: 'var(--text)' }}>
                        {s.title}
                      </span>
                      {s.locked && <Lock size={9} color="var(--warn)" />}
                    </div>
                  </button>
                ))}
              </div>

              {/* Any extra tab screens + detail pages in clean compact chips */}
              {(tabScreens.length > 4 || detailScreens.length > 0) && (
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                  {[...tabScreens.slice(4), ...detailScreens].map((s) => {
                    const isActive = s.id === screen.id;
                    return (
                      <button
                        key={s.id}
                        className="btn btn-sm"
                        style={{
                          height: 24,
                          padding: '0 9px',
                          fontSize: 10.5,
                          ...(isActive
                            ? {
                                background: 'var(--accent-soft)',
                                borderColor: 'var(--accent)',
                                color: 'var(--accent-text)',
                                boxShadow: '0 0 0 1px var(--accent-soft)',
                                fontWeight: 600
                              }
                            : {})
                        }}
                        onClick={() => {
                          onSelectScreen(s.id);
                          onSelectBlock(null);
                        }}
                      >
                        {s.title}
                      </button>
                    );
                  })}
                </div>
              )}
            </div>

            <div style={{ height: 1, background: 'var(--glass-border)' }} />

            {/* Flat Blocks List on Current Screen */}
            <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 7 }}>
              <div className="rail-header">
                <span>Blocks · {screen.title}</span>
                <button
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 20, height: 20 }}
                  onClick={toggleScreenLock}
                  title={screen.locked ? 'Unlock screen for AI' : 'AI-Lock this screen'}
                  aria-label={screen.locked ? `Unlock ${screen.title} screen` : `AI-Lock ${screen.title} screen`}
                >
                  {screen.locked ? <Lock size={11} color="var(--warn)" /> : <Unlock size={11} />}
                </button>
              </div>

              <div className="blocks-scroll-list">
                {screen.blocks.map((blk) => (
                  <div
                    key={blk.id}
                    className={`outline-item ${selectedBlockId === blk.id ? 'active' : ''}`}
                    role="button"
                    tabIndex={0}
                    aria-pressed={selectedBlockId === blk.id}
                    onClick={() => {
                      onSelectBlock(blk.id);
                      setRightTab('design');
                    }}
                    onKeyDown={(e) => {
                      if (e.target !== e.currentTarget) return;
                      if (e.key === 'Enter' || e.key === ' ') {
                        e.preventDefault();
                        onSelectBlock(blk.id);
                        setRightTab('design');
                      }
                    }}
                  >
                    <span className="cat-dot" style={{ background: blockDotColor(blk.type, primaryHex) }} />
                    <span
                      style={{
                        flex: 1,
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap',
                        opacity: blk.visible ? 1 : 0.45
                      }}
                    >
                      {blk.title}
                    </span>
                    {blk.locked && <Lock size={10} color="var(--warn)" />}
                    <button
                      className="btn btn-ghost btn-icon-sm"
                      style={{ width: 20, height: 20 }}
                      onClick={(e) => {
                        e.stopPropagation();
                        mutateScreen(
                          (blocks) => blocks.map((b) => (b.id === blk.id ? { ...b, visible: !b.visible } : b)),
                          'Toggled block visibility'
                        );
                      }}
                      title={blk.visible ? 'Hide block' : 'Show block'}
                      aria-label={blk.visible ? `Hide ${blk.title}` : `Show ${blk.title}`}
                    >
                      {blk.visible ? <Eye size={11} /> : <EyeOff size={11} />}
                    </button>
                  </div>
                ))}
              </div>

              <button
                className="btn btn-sm"
                style={{ width: '100%', marginTop: 4 }}
                onClick={() => setLeftSection('blocks')}
              >
                <Plus size={12} />
                <span>Add Block</span>
              </button>
            </div>
          </>
        )}

        {leftSection === 'blocks' && (
          <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div className="rail-header">
              <span>+ Add to {screen.title}</span>
              <button className="btn btn-ghost btn-sm" style={{ height: 22 }} onClick={() => setLeftSection('screens')}>
                Done
              </button>
            </div>
            <div className="seg-control" style={{ gridTemplateColumns: '1fr 1.15fr' }}>
              <button className={addTab === 'blocks' ? 'active' : ''} onClick={() => setAddTab('blocks')}>
                Blocks
              </button>
              <button className={addTab === 'presets' ? 'active' : ''} onClick={() => setAddTab('presets')}>
                Section Presets
              </button>
            </div>

            {addTab === 'blocks' ? (
              <>
                <input
                  className="input"
                  aria-label="Search native blocks"
                  style={{ height: 26, fontSize: 11, padding: '2px 8px' }}
                  placeholder={`Search ${blockCatalog.length} native blocks...`}
                  value={blockSearch}
                  onChange={(e) => setBlockSearch(e.target.value)}
                />
                <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                  {(['all', 'Commerce', 'Conversion & Media', 'Content & Forms', 'Layout'] as const).map((cat) => {
                    const label =
                      cat === 'all'
                        ? `All (${blockCatalog.length})`
                        : cat === 'Conversion & Media'
                          ? 'Conversion'
                          : cat === 'Content & Forms'
                            ? 'Content'
                            : cat;
                    return (
                      <button
                        key={cat}
                        type="button"
                        className={`filter-pill ${blockCategoryFilter === cat ? 'active' : ''}`}
                        style={{ height: 21, padding: '0 7px', fontSize: 10 }}
                        onClick={() => setBlockCategoryFilter(cat)}
                      >
                        {label}
                      </button>
                    );
                  })}
                </div>
                <div className="blocks-scroll-list" style={{ gap: 6 }}>
                  {blockCatalog
                    .filter((item) => {
                      if (blockCategoryFilter !== 'all' && item.category !== blockCategoryFilter) return false;
                      if (blockSearch.trim()) {
                        const q = blockSearch.toLowerCase();
                        return (
                          item.label.toLowerCase().includes(q) ||
                          item.description.toLowerCase().includes(q) ||
                          item.type.toLowerCase().includes(q)
                        );
                      }
                      return true;
                    })
                    .map((item) => (
                      <button
                        key={item.type}
                        className="glass-card"
                        style={{
                          padding: '8px 9px',
                          borderRadius: 11,
                          textAlign: 'left',
                          cursor: 'pointer',
                          display: 'flex',
                          flexDirection: 'column',
                          gap: 2
                        }}
                        onClick={() => addBlockFromCatalog(item)}
                      >
                        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                          <span style={{ fontWeight: 600, fontSize: 11.5, color: 'var(--text)' }}>+ {item.label}</span>
                          <span className="cat-dot" style={{ background: blockDotColor(item.type, primaryHex) }} />
                        </div>
                        <div style={{ fontSize: 10, color: 'var(--text-soft)', lineHeight: 1.35 }}>{item.description}</div>
                      </button>
                    ))}
                </div>
              </>
            ) : (
              <div className="blocks-scroll-list" style={{ gap: 7 }}>
                {sectionPresets.map((preset) => (
                  <button
                    key={preset.id}
                    className="glass-card"
                    style={{
                      padding: '10px 10px',
                      borderRadius: 11,
                      textAlign: 'left',
                      cursor: 'pointer',
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 4
                    }}
                    onClick={() => addSectionPreset(preset)}
                  >
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12, color: 'var(--text)' }}>{preset.name}</span>
                      <span className="badge badge-accent" style={{ fontSize: 9.5, padding: '1px 6px' }}>
                        {preset.blocks.length} {preset.blocks.length === 1 ? 'block' : 'blocks'}
                      </span>
                    </div>
                    <div style={{ fontSize: 10.5, color: 'var(--text-soft)', lineHeight: 1.35 }}>{preset.description}</div>
                    <div style={{ fontSize: 9.5, color: 'var(--accent-text)', fontWeight: 600 }}>{preset.category} · 1-click insert</div>
                  </button>
                ))}
              </div>
            )}
          </div>
        )}

        {leftSection === 'tabs' && (
          <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div className="rail-header">
              <span>Bottom Tab Bar</span>
            </div>
            <div>
              <span className="field-label" id="tab-bar-style-label" style={{ fontSize: 10.5 }}>Tab Bar Style</span>
              <div className="seg-control" role="group" aria-labelledby="tab-bar-style-label" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                {(
                  [
                    { id: 'standard', label: 'Standard' },
                    { id: 'floating_pill', label: 'Pill' },
                    { id: 'top_line', label: 'Top Line' }
                  ] as const
                ).map((st) => {
                  const activeStyle = project.theme.tab_bar_style || 'standard';
                  return (
                    <button
                      key={st.id}
                      type="button"
                      className={activeStyle === st.id ? 'active' : ''}
                      style={{ fontSize: 10.5, height: 24 }}
                      onClick={() =>
                        onUpdateProject(
                          { ...project, theme: { ...project.theme, tab_bar_style: st.id } },
                          `Set tab bar style to ${st.label}`
                        )
                      }
                    >
                      {st.label}
                    </button>
                  );
                })}
              </div>
            </div>
            <div className="blocks-scroll-list" style={{ gap: 7 }}>
              {project.bottom_tabs.map((t, idx) => (
                <div key={t.screen_id} className="glass-card" style={{ padding: 8, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 4 }}>
                  <input
                    className="input"
                    aria-label={`Tab label for ${t.screen_id}`}
                    maxLength={24}
                    style={{ height: 27, fontSize: 12 }}
                    value={t.label}
                    onChange={(e) => {
                      const label = e.target.value.slice(0, 24);
                      onUpdateProject(
                        {
                          ...project,
                          bottom_tabs: project.bottom_tabs.map((bt, i) => (i === idx ? { ...bt, label } : bt))
                        },
                        'Renamed bottom tab'
                      );
                    }}
                  />
                  <span className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                    → {t.screen_id}
                  </span>
                </div>
              ))}
            </div>
          </div>
        )}

        {leftSection === 'backups' && (
          <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div className="rail-header">
              <span>Backups ({snapshots.length})</span>
            </div>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                const lbl = snapshotLabel.trim() || `Checkpoint (${screen.title})`;
                setSnapshotLabel('');
                void onCreateSnapshot(lbl).catch(() => {});
              }}
              style={{ display: 'flex', flexDirection: 'column', gap: 5 }}
            >
              <input
                className="input"
                aria-label="Snapshot label"
                maxLength={80}
                style={{ height: 27, fontSize: 11.5 }}
                placeholder="Snapshot label (optional)..."
                value={snapshotLabel}
                onChange={(e) => setSnapshotLabel(e.target.value)}
              />
              <button className="btn btn-soft btn-sm" type="submit">
                <Plus size={12} />
                <span>Create Manual Snapshot</span>
              </button>
            </form>
            <div className="blocks-scroll-list" style={{ gap: 7 }}>
              {snapshots.length === 0 ? (
                <div style={{ fontSize: 11.5, color: 'var(--text-soft)', textAlign: 'center', padding: 12 }}>
                  No snapshots yet. Every AI edit and manual checkpoint saves a restorable backup here.
                </div>
              ) : (
                snapshots.map((snap) => (
                  <div key={snap.id} className="glass-card" style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                      <span style={{ fontWeight: 600, fontSize: 11.5, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {snap.label}
                      </span>
                      <span className={`badge ${snap.auto ? '' : 'badge-accent'}`} style={{ fontSize: 9, padding: '1px 5px', flexShrink: 0 }}>
                        {snap.auto ? 'Auto' : 'Manual'}
                      </span>
                    </div>
                    <div style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                      {snap.created_at.slice(0, 19).replace('T', ' ')}
                    </div>
                    <div style={{ display: 'flex', gap: 5 }}>
                      <button
                        className="btn btn-sm"
                        style={{ flex: 1, height: 24, fontSize: 11 }}
                        onClick={() => void onRestoreSnapshot(snap.id).catch(() => {})}
                      >
                        <RotateCcw size={10} />
                        <span>Restore</span>
                      </button>
                      <button
                        className="btn btn-ghost btn-icon-sm"
                        style={{ color: 'var(--danger)' }}
                        onClick={() => void onDeleteSnapshot(snap.id).catch(() => {})}
                        title="Delete snapshot"
                        aria-label={`Delete snapshot ${snap.label}`}
                      >
                        <Trash2 size={11} />
                      </button>
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>
        )}
      </aside>
  );
};
