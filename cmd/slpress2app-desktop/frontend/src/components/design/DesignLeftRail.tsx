import React, { Suspense, useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import {
  ArrowDown,
  ArrowLeft,
  ArrowUp,
  Calendar,
  ChevronDown,
  ChevronRight,
  Compass,
  Copy,
  Eye,
  EyeOff,
  FileText,
  Heart,
  Home,
  Layers,
  Lock,
  LogIn,
  Mail,
  MoreHorizontal,
  Newspaper,
  Package,
  Pencil,
  Plus,
  RotateCcw,
  Search,
  ShieldCheck,
  ShoppingBag,
  ShoppingCart,
  Sliders,
  Sparkles,
  Star,
  Tag,
  Trash2,
  Unlock,
  User,
  WifiOff,
  X
} from 'lucide-react';
import type {
  AppProject,
  Block,
  BlockCatalogItem,
  PreviewData,
  ProjectMediaItem,
  Screen,
  SectionPresetMeta,
  SnapshotMeta,
  SystemScreenId
} from '../../types';
import { countEnabledLegalPolicies } from '../../utils/systemScreens';
import { BLOCK_TYPE_NAMES } from '../phone/phoneTypes';
import { NavGlyph } from './NavIconPicker';
import { INNER_PAGE_TEMPLATES, instantiateInnerPageTemplate, type InnerPageTemplate } from '../../data/pageTemplates';
import type { DesignLeftSection } from './DesignRightInspector';

const DesignLeftSecondaryTabs = React.lazy(() =>
  import('./DesignLeftSecondaryTabs').then((m) => ({ default: m.DesignLeftSecondaryTabs }))
);

const PageIcon: React.FC<{ name: string; size?: number }> = ({ name, size = 13 }) => (
  <NavGlyph name={name} size={size} />
);

function blockDotColor(type: string, primaryHex: string): string {
  if (
    type === 'hero_slider' ||
    type === 'cta_banner' ||
    type === 'bento_grid' ||
    type === 'promo_banner_grid' ||
    type === 'stories_bar' ||
    type === 'video_spotlight' ||
    type === 'stats_counter'
  ) {
    return primaryHex || '#38BDF8';
  }
  if (type === 'flash_sale_countdown' || type === 'announcement_bar' || type === 'loyalty_card') return '#EF4444';
  if (
    type === 'product_grid' ||
    type === 'product_carousel' ||
    type === 'tabbed_feed' ||
    type === 'cart_summary' ||
    type === 'checkout_handoff' ||
    type === 'brand_strip' ||
    type === 'pricing_tiers'
  ) {
    return '#10B981';
  }
  if (
    type === 'posts_feed' ||
    type === 'post_detail' ||
    type === 'reviews_carousel' ||
    type === 'booking_slots' ||
    type === 'team_grid' ||
    type === 'schedule_timeline'
  ) {
    return '#F59E0B';
  }
  return '#8B909A';
}

export interface DesignLeftRailProps {
  project: AppProject;
  screen: Screen;
  tabScreens: Screen[];
  detailScreens: Screen[];
  primaryHex: string;
  leftSection: DesignLeftSection;
  initialAddTab?: 'blocks' | 'presets';
  selectedBlockId: string | null;
  activeSystemScreen?: SystemScreenId | null;
  initialSystemScreensOpen?: boolean;
  onSelectSystemScreen?: (id: SystemScreenId | null) => void;
  onPreviewDrawer?: () => void;
  blockCatalog: BlockCatalogItem[];
  sectionPresets: SectionPresetMeta[];
  snapshots: SnapshotMeta[];
  previewData?: PreviewData;
  previewLoading?: boolean;
  demoMode?: boolean;
  onToggleDemoMode?: (demo: boolean) => void;
  onRefreshLiveData?: () => Promise<void>;
  onSyncPhoneDark?: (wantDark: boolean) => void;
  onSelectScreen: (id: string) => void;
  onSelectBlock: (id: string | null) => void;
  phoneDark: boolean;
  studioDark: boolean;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onMutateScreen: (fn: (blocks: Block[]) => Block[], label: string) => void;
  onAddBlockFromCatalog: (item: BlockCatalogItem) => void;
  onAddSectionPreset: (preset: SectionPresetMeta) => void;
  onMoveBlock: (blockId: string, delta: -1 | 1) => void;
  onDeleteBlock?: (blockId: string) => void;
  onDuplicatePage?: (screenId: string) => void;
  onResetPage?: (screenId: string) => void;
  onRenamePage?: (screenId: string, nextTitle: string) => void;
  onMovePage?: (screenId: string, delta: -1 | 1) => void;
  onDeletePage?: (screenId: string) => void;
  onToggleScreenLock: () => void;
  onSetLeftSection: (sec: DesignLeftSection) => void;
  onSetRightTab: (tab: 'design' | 'ai') => void;
  onCreateSnapshot: (label: string) => Promise<void>;
  onRestoreSnapshot: (id: string) => Promise<void>;
  onDeleteSnapshot: (id: string) => Promise<void>;
  onOpenSaveKitModal?: () => void;
  projectMedia?: ProjectMediaItem[];
  onRefreshProjectMedia?: () => Promise<void>;
  onGoConnect?: () => void;
  customIconDataUrl?: string;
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
  activeSystemScreen = null,
  initialSystemScreensOpen = false,
  onSelectSystemScreen,
  onPreviewDrawer,
  blockCatalog,
  sectionPresets,
  snapshots,
  previewData,
  previewLoading = false,
  demoMode = true,
  onToggleDemoMode,
  onRefreshLiveData,
  onSyncPhoneDark,
  onSelectScreen,
  onSelectBlock,
  phoneDark,
  studioDark,
  onUpdateProject,
  onMutateScreen,
  onAddBlockFromCatalog,
  onAddSectionPreset,
  onMoveBlock,
  onDeleteBlock,
  onDuplicatePage,
  onResetPage,
  onRenamePage,
  onMovePage,
  onDeletePage,
  onToggleScreenLock,
  onSetLeftSection,
  onSetRightTab,
  onCreateSnapshot,
  onRestoreSnapshot,
  onDeleteSnapshot,
  onOpenSaveKitModal,
  projectMedia = [],
  onRefreshProjectMedia,
  onGoConnect,
  customIconDataUrl,
  notify
}) => {
  const [addingScreen, setAddingScreen] = useState(false);
  const [newPageMode, setNewPageMode] = useState<'blank' | 'template'>('blank');
  const [newScreenTitle, setNewScreenTitle] = useState('');
  const [newScreenError, setNewScreenError] = useState('');
  const [pageMenu, setPageMenu] = useState<{ screenId: string; top: number; left: number; openUpward: boolean } | null>(null);
  const [renamingScreenId, setRenamingScreenId] = useState<string | null>(null);
  const [renameDraft, setRenameDraft] = useState('');
  const [sysScreensOpen, setSysScreensOpen] = useState<boolean>(initialSystemScreensOpen || Boolean(activeSystemScreen));
  const pagesListRef = useRef<HTMLDivElement | null>(null);
  const blocksListRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (activeSystemScreen) {
      setSysScreensOpen(true);
    }
  }, [activeSystemScreen]);

  // Auto-scroll newly added/selected page row & section row cleanly into view.
  useEffect(() => {
    if (!pagesListRef.current || activeSystemScreen) return;
    const activeRow = pagesListRef.current.querySelector('.page-row.active') as HTMLElement | null;
    activeRow?.scrollIntoView({ block: 'nearest' });
  }, [screen.id, project.screens.length, activeSystemScreen]);

  useEffect(() => {
    if (!blocksListRef.current || !selectedBlockId) return;
    const activeRow = blocksListRef.current.querySelector('.outline-item.active') as HTMLElement | null;
    activeRow?.scrollIntoView({ block: 'nearest' });
  }, [selectedBlockId, screen.blocks.length]);

  useEffect(() => {
    if (!addingScreen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        setAddingScreen(false);
        setNewScreenError('');
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [addingScreen]);
  void tabScreens;
  void detailScreens;
  void phoneDark;
  void studioDark;

  useEffect(() => {
    if (!pageMenu) return;
    const onDocClick = () => setPageMenu(null);
    const onScroll = () => setPageMenu(null);
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        setPageMenu(null);
      }
    };
    window.addEventListener('click', onDocClick);
    window.addEventListener('keydown', onKeyDown);
    window.addEventListener('scroll', onScroll, true);
    return () => {
      window.removeEventListener('click', onDocClick);
      window.removeEventListener('keydown', onKeyDown);
      window.removeEventListener('scroll', onScroll, true);
    };
  }, [pageMenu]);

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
      'not-found',
      'welcome',
      'legal'
    ]);
    // Check leading '_' or '+' and exact reserved names BEFORE slug normalization strips prefixes.
    if (rawLower.startsWith('_') || rawLower.startsWith('+') || reservedScreenIds.has(rawLower)) {
      const msg = "Page names starting with '_' or '+' and built-in names like 'Home' or 'Account' cannot be used.";
      setNewScreenError(msg);
      notify(msg);
      return;
    }
    const id = rawLower
      .replace(/[^a-z0-9]+/g, '_')
      .replace(/^_|_$/g, '');
    if (!id || reservedScreenIds.has(id)) {
      const msg = "Page names starting with '_' or '+' and built-in names like 'Home' or 'Account' cannot be used.";
      setNewScreenError(msg);
      notify(msg);
      return;
    }
    if (project.screens.some((s) => s.id === id)) {
      const msg = `A page named "${title}" already exists. Choose a different page name.`;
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
    onUpdateProject(updated, `Added page ${title}`);
    onSelectSystemScreen?.(null);
    onSelectScreen(id);
    onSelectBlock(null);
    setNewScreenTitle('');
    setAddingScreen(false);
  };

  const handleAddFromTemplate = (tpl: InnerPageTemplate) => {
    const newScreen = instantiateInnerPageTemplate(tpl, project.screens, project.name);
    const updated: AppProject = {
      ...project,
      screens: [...project.screens, newScreen],
      bottom_tabs:
        project.bottom_tabs.length < 5
          ? [...project.bottom_tabs, { screen_id: newScreen.id, label: newScreen.title.split(' ')[0], icon: newScreen.icon }]
          : project.bottom_tabs
    };
    onUpdateProject(updated, `Added ${newScreen.title} from template`);
    onSelectSystemScreen?.(null);
    onSelectScreen(newScreen.id);
    onSelectBlock(null);
    setAddingScreen(false);
    setNewPageMode('blank');
    notify(`Created "${newScreen.title}" with ${newScreen.blocks.length} sections.`);
  };

  return (
      <aside className="floating-left-sheet glass-panel">
        {leftSection === 'screens' && (
          <>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
              <div className="rail-header">
                <span>Pages ({project.screens.length})</span>
                <button
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 22, height: 22 }}
                  onClick={() => setAddingScreen((v) => !v)}
                  title="New page"
                  aria-label="Add new page"
                >
                  <Plus size={12} />
                </button>
              </div>

              {addingScreen && (
                <div
                  style={{
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 6,
                    padding: 7,
                    borderRadius: 10,
                    background: 'var(--recessed-bg)',
                    border: '1px solid var(--glass-border)'
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr', flex: 1 }}>
                      <button
                        type="button"
                        className={newPageMode === 'blank' ? 'active' : ''}
                        style={{ fontSize: 10.5 }}
                        onClick={() => setNewPageMode('blank')}
                      >
                        Blank Page
                      </button>
                      <button
                        type="button"
                        className={newPageMode === 'template' ? 'active' : ''}
                        style={{ fontSize: 10.5 }}
                        onClick={() => setNewPageMode('template')}
                      >
                        Templates
                      </button>
                    </div>
                    <button
                      type="button"
                      className="btn btn-ghost btn-icon-sm"
                      style={{ width: 22, height: 22, flexShrink: 0 }}
                      aria-label="Cancel adding page"
                      title="Cancel (Esc)"
                      onClick={() => {
                        setAddingScreen(false);
                        setNewScreenError('');
                      }}
                    >
                      <X size={12} />
                    </button>
                  </div>
                  {newPageMode === 'blank' ? (
                    <>
                      <form onSubmit={handleAddScreen} style={{ display: 'flex', gap: 4 }}>
                        <input
                          className="input"
                          aria-label="New page name"
                          aria-invalid={Boolean(newScreenError)}
                          maxLength={40}
                          style={{ height: 27, fontSize: 11.5, padding: '2px 8px' }}
                          placeholder="Page name..."
                          value={newScreenTitle}
                          onChange={(e) => {
                            setNewScreenTitle(e.target.value);
                            if (newScreenError) setNewScreenError('');
                          }}
                          autoFocus
                        />
                        <button className="btn btn-soft btn-sm" style={{ height: 27 }} type="submit">
                          Add
                        </button>
                      </form>
                      {newScreenError && (
                        <div className="field-error-hint" role="alert" style={{ fontSize: 10.5, marginTop: 0 }}>
                          {newScreenError}
                        </div>
                      )}
                    </>
                  ) : (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 4, maxHeight: 340, overflowY: 'auto' }}>
                      {INNER_PAGE_TEMPLATES.map((tpl) => (
                        <button
                          key={tpl.id}
                          type="button"
                          className="section-wire-card"
                          style={{ padding: '6px 8px', gap: 2, textAlign: 'left' }}
                          onClick={() => handleAddFromTemplate(tpl)}
                        >
                          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 4 }}>
                            <span style={{ fontWeight: 600, fontSize: 11, color: 'var(--text)' }}>{tpl.name}</span>
                            <span className="page-row-badge">+ Add</span>
                          </div>
                          <span style={{ fontSize: 9.8, color: 'var(--text-soft)', lineHeight: 1.3 }}>{tpl.description}</span>
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              )}

              {/* Uniform Pages List (all tab + detail pages equal citizens) */}
              <div className="pages-list" role="list" aria-label="App pages" ref={pagesListRef}>
                {project.screens.map((s) => {
                  const isActive = !activeSystemScreen && s.id === screen.id;
                  const isTab = project.bottom_tabs.some((bt) => bt.screen_id === s.id);
                  const isRenaming = renamingScreenId === s.id;
                  return (
                    <div key={s.id} style={{ position: 'relative' }}>
                      <div
                        className={`page-row ${isActive ? 'active' : ''}`}
                        role="button"
                        tabIndex={0}
                        aria-current={isActive ? 'page' : undefined}
                        onClick={() => {
                          if (isRenaming) return;
                          onSelectSystemScreen?.(null);
                          onSelectScreen(s.id);
                          onSelectBlock(null);
                          setPageMenu(null);
                        }}
                        onKeyDown={(e) => {
                          if (e.target !== e.currentTarget || isRenaming) return;
                          if (e.key === 'Enter' || e.key === ' ') {
                            e.preventDefault();
                            onSelectSystemScreen?.(null);
                            onSelectScreen(s.id);
                            onSelectBlock(null);
                            setPageMenu(null);
                          }
                        }}
                      >
                        <PageIcon name={s.icon || 'home'} size={13} />
                        {isRenaming ? (
                          <form
                            style={{ flex: 1, display: 'flex', gap: 3, minWidth: 0 }}
                            onClick={(e) => e.stopPropagation()}
                            onSubmit={(e) => {
                              e.preventDefault();
                              if (renameDraft.trim() && onRenamePage) {
                                onRenamePage(s.id, renameDraft.trim());
                              }
                              setRenamingScreenId(null);
                            }}
                          >
                            <input
                              className="input"
                              aria-label={`Rename ${s.title}`}
                              maxLength={40}
                              autoFocus
                              style={{ height: 22, fontSize: 11.5, padding: '1px 6px', flex: 1, minWidth: 0 }}
                              value={renameDraft}
                              onChange={(e) => setRenameDraft(e.target.value)}
                              onKeyDown={(e) => {
                                if (e.key === 'Escape') {
                                  e.preventDefault();
                                  setRenamingScreenId(null);
                                }
                              }}
                              onBlur={() => {
                                if (renameDraft.trim() && renameDraft.trim() !== s.title && onRenamePage) {
                                  onRenamePage(s.id, renameDraft.trim());
                                }
                                setRenamingScreenId(null);
                              }}
                            />
                          </form>
                        ) : (
                          <span
                            style={{
                              flex: 1,
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                              whiteSpace: 'nowrap'
                            }}
                          >
                            {s.title}
                          </span>
                        )}
                        {s.locked && <Lock size={10} color="var(--warn)" />}
                        {!isRenaming && <span className="page-row-badge">{isTab ? 'Tab' : 'Page'}</span>}
                        {(onDuplicatePage || onResetPage || onRenamePage || onMovePage || onDeletePage) && !isRenaming && (
                          <button
                            type="button"
                            className="btn btn-ghost btn-icon-sm"
                            style={{ width: 20, height: 20 }}
                            aria-label={`Page actions for ${s.title}`}
                            title="Page actions"
                            onClick={(e) => {
                              e.stopPropagation();
                              if (pageMenu?.screenId === s.id) {
                                setPageMenu(null);
                                return;
                              }
                              const rect = e.currentTarget.getBoundingClientRect();
                              const menuWidth = 172;
                              const openUpward = window.innerHeight - rect.bottom < 220;
                              const left = Math.max(8, Math.min(rect.right - menuWidth, window.innerWidth - menuWidth - 8));
                              const top = openUpward ? Math.max(8, rect.top - 4) : rect.bottom + 4;
                              setPageMenu({ screenId: s.id, top, left, openUpward });
                            }}
                          >
                            <MoreHorizontal size={12} />
                          </button>
                        )}
                      </div>
                    </div>
                  );
                })}
              </div>
              {pageMenu &&
                (() => {
                  const sIdx = project.screens.findIndex((x) => x.id === pageMenu.screenId);
                  const targetScreen = sIdx >= 0 ? project.screens[sIdx] : null;
                  if (!targetScreen) return null;
                  const canDelete = targetScreen.id !== 'home' && project.screens.length > 1 && Boolean(onDeletePage);
                  return createPortal(
                    <div
                      className="studio-select-menu"
                      role="menu"
                      aria-label={`Actions for ${targetScreen.title}`}
                      style={{
                        position: 'fixed',
                        top: pageMenu.top,
                        left: pageMenu.left,
                        transform: pageMenu.openUpward ? 'translateY(-100%)' : 'none',
                        width: 172,
                        zIndex: 520
                      }}
                      onClick={(e) => e.stopPropagation()}
                    >
                      {onRenamePage && (
                        <button
                          type="button"
                          role="menuitem"
                          className="studio-select-option"
                          onClick={() => {
                            setPageMenu(null);
                            setRenameDraft(targetScreen.title);
                            setRenamingScreenId(targetScreen.id);
                          }}
                        >
                          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                            <Pencil size={11} />
                            Rename Page
                          </span>
                        </button>
                      )}
                      {onMovePage && (
                        <>
                          <button
                            type="button"
                            role="menuitem"
                            className="studio-select-option"
                            disabled={sIdx <= 0}
                            style={sIdx <= 0 ? { opacity: 0.45, cursor: 'default' } : undefined}
                            onClick={() => {
                              setPageMenu(null);
                              onMovePage(targetScreen.id, -1);
                            }}
                          >
                            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                              <ArrowUp size={11} />
                              Move Up
                            </span>
                          </button>
                          <button
                            type="button"
                            role="menuitem"
                            className="studio-select-option"
                            disabled={sIdx >= project.screens.length - 1}
                            style={sIdx >= project.screens.length - 1 ? { opacity: 0.45, cursor: 'default' } : undefined}
                            onClick={() => {
                              setPageMenu(null);
                              onMovePage(targetScreen.id, 1);
                            }}
                          >
                            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                              <ArrowDown size={11} />
                              Move Down
                            </span>
                          </button>
                        </>
                      )}
                      {onDuplicatePage && (
                        <button
                          type="button"
                          role="menuitem"
                          className="studio-select-option"
                          onClick={() => {
                            setPageMenu(null);
                            onDuplicatePage(targetScreen.id);
                          }}
                        >
                          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                            <Copy size={11} />
                            Duplicate Page
                          </span>
                        </button>
                      )}
                      {onResetPage && (
                        <button
                          type="button"
                          role="menuitem"
                          className="studio-select-option"
                          onClick={() => {
                            setPageMenu(null);
                            onResetPage(targetScreen.id);
                          }}
                        >
                          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                            <RotateCcw size={11} />
                            Reset Page
                          </span>
                        </button>
                      )}
                      {canDelete && (
                        <button
                          type="button"
                          role="menuitem"
                          className="studio-select-option"
                          style={{ color: 'var(--danger)' }}
                          onClick={() => {
                            setPageMenu(null);
                            onDeletePage?.(targetScreen.id);
                          }}
                        >
                          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                            <Trash2 size={11} />
                            Delete Page
                          </span>
                        </button>
                      )}
                    </div>,
                    document.body
                  );
                })()}
              {/* Collapsed-by-default SYSTEM SCREENS Group (keeps workspace calm on first load) */}
              {onSelectSystemScreen && (() => {
                const welcomeOn = Boolean(project.system_screens?.welcome?.enabled);
                const enabledLegal = countEnabledLegalPolicies(project);
                const sysEntries: Array<{
                  id: SystemScreenId;
                  label: string;
                  icon: React.ReactNode;
                  badge?: string;
                }> = [
                  { id: 'splash', label: 'App Loading Screen', icon: <Sparkles size={12} /> },
                  {
                    id: 'welcome',
                    label: 'Welcome Slides',
                    icon: <Sliders size={12} />,
                    badge: welcomeOn ? 'On' : 'Off'
                  },
                  { id: 'auth', label: 'Login & Sign-Up', icon: <LogIn size={12} /> },
                  { id: 'empty', label: 'Empty Page Messages', icon: <Package size={12} /> },
                  { id: 'offline', label: 'Offline & Missing Page', icon: <WifiOff size={12} /> },
                  {
                    id: 'legal',
                    label: 'Legal & Policies',
                    icon: <ShieldCheck size={12} />,
                    badge: String(enabledLegal)
                  }
                ];
                return (
                  <div className="inspector-accordion" style={{ marginTop: 2 }}>
                    <button
                      type="button"
                      className="inspector-accordion-trigger"
                      style={{ padding: '6px 8px', fontSize: 10.5, letterSpacing: '0.04em', textTransform: 'uppercase', color: 'var(--text-muted)' }}
                      aria-expanded={sysScreensOpen}
                      onClick={() => setSysScreensOpen((v) => !v)}
                    >
                      <span>Built-in App Screens ({sysEntries.length})</span>
                      {sysScreensOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
                    </button>
                    {sysScreensOpen && (
                      <div className="inspector-accordion-body" style={{ padding: '4px 5px 6px', gap: 2 }}>
                        {sysEntries.map((item) => {
                          const isActive = activeSystemScreen === item.id;
                          return (
                            <button
                              key={item.id}
                              type="button"
                              className={`page-row ${isActive ? 'active' : ''}`}
                              style={{ padding: '5px 7px', fontSize: 11.5 }}
                              onClick={() => {
                                onSelectBlock(null);
                                onSelectSystemScreen(item.id);
                                setRightTab('design');
                              }}
                            >
                              {item.icon}
                              <span style={{ flex: 1, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                {item.label}
                              </span>
                              {item.badge && <span className="page-row-badge">{item.badge}</span>}
                            </button>
                          );
                        })}
                      </div>
                    )}
                  </div>
                );
              })()}
            </div>

            <div style={{ height: 1, background: 'var(--glass-border)' }} />

            {/* Clean Sections / Layers List on Current Page (hidden while editing a Built-in Screen to prevent context leaks) */}
            {activeSystemScreen ? (
              <div
                className="glass-card"
                style={{
                  padding: 11,
                  borderRadius: 11,
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 7
                }}
              >
                <div style={{ fontSize: 11, fontWeight: 700, color: 'var(--text)' }}>
                  Editing Built-in Screen
                </div>
                <div style={{ fontSize: 10.5, color: 'var(--text-soft)', lineHeight: 1.4 }}>
                  Use the Right Inspector to customize this built-in screen, or return to your page sections.
                </div>
                <button
                  type="button"
                  className="btn btn-soft btn-sm"
                  style={{ width: '100%', height: 27, fontSize: 11 }}
                  onClick={() => onSelectSystemScreen?.(null)}
                >
                  <ArrowLeft size={11} />
                  <span>Back to {screen.title}</span>
                </button>
              </div>
            ) : (
            <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 7 }}>
              <div className="rail-header">
                <span>Sections · {screen.title}</span>
                <button
                  className="btn btn-ghost btn-icon-sm"
                  style={{ width: 20, height: 20 }}
                  onClick={toggleScreenLock}
                  title={screen.locked ? 'Unlock page for AI' : 'Lock page against AI edits'}
                  aria-label={screen.locked ? `Unlock ${screen.title} page` : `Lock ${screen.title} page`}
                >
                  {screen.locked ? <Lock size={11} color="var(--warn)" /> : <Unlock size={11} />}
                </button>
              </div>

              <div className="blocks-scroll-list" ref={blocksListRef}>
                {screen.blocks.map((blk, idx) => (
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
                        minWidth: 0,
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap',
                        opacity: blk.visible ? 1 : 0.45
                      }}
                    >
                      {blk.title?.trim() || BLOCK_TYPE_NAMES[blk.type] || blk.type}
                    </span>
                    {blk.locked && <Lock size={10} color="var(--warn)" />}
                    <div className="outline-item-actions">
                      <button
                        type="button"
                        className="btn btn-ghost btn-icon-sm"
                        style={{ width: 18, height: 18 }}
                        disabled={idx === 0}
                        onClick={(e) => {
                          e.stopPropagation();
                          moveBlock(blk.id, -1);
                        }}
                        title="Move section up"
                        aria-label={`Move ${blk.title} up`}
                      >
                        <ArrowUp size={10} />
                      </button>
                      <button
                        type="button"
                        className="btn btn-ghost btn-icon-sm"
                        style={{ width: 18, height: 18 }}
                        disabled={idx === screen.blocks.length - 1}
                        onClick={(e) => {
                          e.stopPropagation();
                          moveBlock(blk.id, 1);
                        }}
                        title="Move section down"
                        aria-label={`Move ${blk.title} down`}
                      >
                        <ArrowDown size={10} />
                      </button>
                      <button
                        type="button"
                        className="btn btn-ghost btn-icon-sm"
                        style={{ width: 18, height: 18 }}
                        onClick={(e) => {
                          e.stopPropagation();
                          mutateScreen(
                            (blocks) => blocks.map((b) => (b.id === blk.id ? { ...b, visible: !b.visible } : b)),
                            'Toggled section visibility'
                          );
                        }}
                        title={blk.visible ? 'Hide section' : 'Show section'}
                        aria-label={blk.visible ? `Hide ${blk.title}` : `Show ${blk.title}`}
                      >
                        {blk.visible ? <Eye size={10} /> : <EyeOff size={10} />}
                      </button>
                      {onDeleteBlock && (
                        <button
                          type="button"
                          className="btn btn-ghost btn-icon-sm"
                          style={{ width: 18, height: 18, color: 'var(--text-soft)' }}
                          onClick={(e) => {
                            e.stopPropagation();
                            onDeleteBlock(blk.id);
                          }}
                          title="Remove section"
                          aria-label={`Remove ${blk.title}`}
                        >
                          <Trash2 size={10} />
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>

              <button
                className="btn btn-soft btn-sm"
                style={{ width: '100%', marginTop: 4 }}
                onClick={() => {
                  onSelectSystemScreen?.(null);
                  setLeftSection('blocks');
                }}
              >
                <Plus size={12} />
                <span>Add Section</span>
              </button>
            </div>
            )}
          </>
        )}

        {leftSection !== 'screens' && (
          <Suspense fallback={<div style={{ padding: 12, fontSize: 11.5, color: 'var(--text-soft)' }}>Loading panel…</div>}>
            <DesignLeftSecondaryTabs
              leftSection={leftSection}
              setLeftSection={setLeftSection}
              project={project}
              screen={screen}
              primaryHex={primaryHex}
              blockCatalog={blockCatalog}
              sectionPresets={sectionPresets}
              snapshots={snapshots}
              initialCombosOpen={initialAddTab === 'presets'}
              previewData={previewData}
              previewLoading={previewLoading}
              demoMode={demoMode}
              onToggleDemoMode={onToggleDemoMode}
              onRefreshLiveData={onRefreshLiveData}
              onSyncPhoneDark={onSyncPhoneDark}
              onUpdateProject={onUpdateProject}
              onAddBlockFromCatalog={addBlockFromCatalog}
              onAddSectionPreset={addSectionPreset}
              onCreateSnapshot={onCreateSnapshot}
              onRestoreSnapshot={onRestoreSnapshot}
              onDeleteSnapshot={onDeleteSnapshot}
              onOpenSaveKitModal={onOpenSaveKitModal}
              onPreviewDrawer={onPreviewDrawer}
              projectMedia={projectMedia}
              onRefreshProjectMedia={onRefreshProjectMedia}
              onGoConnect={onGoConnect}
              customIconDataUrl={customIconDataUrl}
              notify={notify}
            />
          </Suspense>
        )}
      </aside>
  );
};
