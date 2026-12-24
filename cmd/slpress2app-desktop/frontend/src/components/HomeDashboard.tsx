import React, { Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  AlertTriangle,
  ArrowRight,
  BookmarkPlus,
  CheckCircle2,
  ChevronDown,
  Copy,
  Link2,
  Lock,
  Pin,
  RefreshCw,
  Sparkles,
  Trash2,
  X,
  Zap
} from 'lucide-react';
import type {
  AppInfo,
  AppSummary,
  CustomTemplateMeta,
  DaemonStatusInfo,
  LocalPressDiscoveryResult,
  LocalPressSite,
  SecretStatusResult,
  StarterKitMeta,
  UpdateCheckResult
} from '../types';
import type { HomeTab } from './Titlebar';
import { desktopAPI } from '../api/bridge';
import { computeMonogram } from '../utils/projectNaming';
import { StarterMiniPreview } from './StudioArt';
import type { StarterCategoryFilter } from './home/HomeKitsTab';
import type { OnboardingWizardResult } from './home/OnboardingWizardModal';
const OnboardingWizardModal = React.lazy(() =>
  import('./home/OnboardingWizardModal').then((m) => ({ default: m.OnboardingWizardModal }))
);
const HomeKitsTab = React.lazy(() =>
  import('./home/HomeKitsTab').then((m) => ({ default: m.HomeKitsTab }))
);
const HomeAIAssistantsTab = React.lazy(() =>
  import('./home/HomeAIAssistantsTab').then((m) => ({ default: m.HomeAIAssistantsTab }))
);
const HomeStorageTab = React.lazy(() =>
  import('./home/HomeStorageTab').then((m) => ({ default: m.HomeStorageTab }))
);
const SaveKitModal = React.lazy(() =>
  import('./SaveKitModal').then((m) => ({ default: m.SaveKitModal }))
);

interface HomeDashboardProps {
  activeTab: HomeTab;
  onChangeTab: (tab: HomeTab) => void;
  bootError?: string | null;
  onRetryBoot?: () => void;
  initialDeleteSlug?: string;
  appInfo: AppInfo | null;
  daemon: DaemonStatusInfo | null;
  apps: AppSummary[];
  starters: StarterKitMeta[];
  customTemplates: CustomTemplateMeta[];
  initialStarterCategory?: StarterCategoryFilter;
  localPress: LocalPressDiscoveryResult;
  secrets: SecretStatusResult | null;
  updateInfo: UpdateCheckResult | null;
  updateChannel: 'stable' | 'beta';
  checkingUpdate: boolean;
  onOpenUpdates: () => void;
  onChangeUpdateChannel: (ch: 'stable' | 'beta') => Promise<void>;
  onCheckUpdatesNow: () => Promise<void>;
  onOpenApp: (slug: string, step?: 'connect' | 'design' | 'publish') => void;
  onCreateFromURL: (url: string, pressSite?: LocalPressSite) => Promise<void>;
  onCreateFromStarter: (starterId: string, name?: string) => Promise<void>;
  onboardingOpen?: boolean;
  onOpenOnboarding?: () => void;
  onCompleteOnboarding?: (res: OnboardingWizardResult) => Promise<void>;
  onSkipOnboarding?: () => void;
  onDeleteApp: (slug: string) => Promise<void>;
  onCloneApp: (slug: string, name: string) => Promise<void>;
  onTogglePin: (app: AppSummary) => Promise<void>;
  onSaveAsTemplate: (params: {
    app_slug: string;
    name: string;
    description: string;
    category: string;
    overwrite_slug?: string;
  }) => Promise<void>;
  onDeleteTemplate: (slug: string) => Promise<void>;
  onExportTemplate: (slug: string) => Promise<string | null>;
  onImportTemplate: () => Promise<void>;
  onRefreshSecrets: () => Promise<void>;
  notify: (msg: string) => void;
}

function formatRelativeTime(iso?: string): string {
  if (!iso) return 'Edited just now';
  const ts = Date.parse(iso);
  if (Number.isNaN(ts)) return 'Recently';
  const diffMin = Math.max(0, Math.floor((Date.now() - ts) / 60000));
  if (diffMin < 1) return 'Edited just now';
  if (diffMin < 60) return `Edited ${diffMin}m ago`;
  const diffHr = Math.floor(diffMin / 60);
  if (diffHr < 24) return `Edited ${diffHr}h ago`;
  return `Edited ${Math.floor(diffHr / 24)}d ago`;
}

const IPV4_RE = /^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}$/;
const DOMAIN_LABEL_RE = /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i;

function validateWordPressSiteUrl(rawInput: string): { normalized?: string; error?: string } {
  const s = rawInput.trim();
  if (!s) {
    return { error: 'Enter a WordPress or WooCommerce website URL (e.g. https://mystore.com).' };
  }
  if (/\s/.test(s)) {
    return { error: 'Website URLs cannot contain spaces. Use a valid http:// or https:// address.' };
  }
  if (/(?:ck|cs)_[a-f0-9]{16,}/i.test(s)) {
    return { error: 'Do not paste WooCommerce admin secret keys. Enter only your website address.' };
  }

  let candidate = s;
  if (s.includes('://')) {
    if (!/^https?:\/\//i.test(s)) {
      return { error: 'Only http:// and https:// website addresses are supported (e.g. https://mystore.com).' };
    }
  } else {
    const firstSlash = s.indexOf('/');
    const authority = firstSlash >= 0 ? s.slice(0, firstSlash) : s;
    const colonIdx = authority.indexOf(':');
    if (colonIdx >= 0) {
      const portPart = authority.slice(colonIdx + 1);
      if (!/^\d{1,5}$/.test(portPart)) {
        return { error: 'Only http:// and https:// website addresses are supported (e.g. https://mystore.com).' };
      }
    }
    const hostOnly = (colonIdx >= 0 ? authority.slice(0, colonIdx) : authority).toLowerCase();
    const isLocal = hostOnly === 'localhost' || hostOnly === '127.0.0.1' || hostOnly.endsWith('.test');
    candidate = (isLocal ? 'http://' : 'https://') + s;
  }

  try {
    const parsed = new URL(candidate);
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
      return { error: 'Only http:// and https:// website addresses are supported.' };
    }
    const host = parsed.hostname.toLowerCase();
    if (!host) {
      return { error: 'Enter a valid website address (e.g. https://mystore.com).' };
    }
    const isLocal = host === 'localhost' || IPV4_RE.test(host);
    if (!isLocal) {
      const labels = host.split('.');
      if (labels.length < 2 || labels.some((l) => !DOMAIN_LABEL_RE.test(l)) || labels[labels.length - 1].length < 2) {
        return { error: `"${s}" is not a valid website address. Enter a domain like https://mystore.com.` };
      }
    }
    if (parsed.port) {
      const portNum = Number(parsed.port);
      if (!Number.isInteger(portNum) || portNum < 1 || portNum > 65535) {
        return { error: 'Port number must be between 1 and 65535.' };
      }
    }
    parsed.search = '';
    parsed.hash = '';
    return { normalized: parsed.toString().replace(/\/+$/, '') };
  } catch {
    return { error: `"${s}" is not a valid website address. Enter an http:// or https:// URL.` };
  }
}

export const HomeDashboard: React.FC<HomeDashboardProps> = ({
  activeTab,
  onChangeTab,
  bootError,
  onRetryBoot,
  initialDeleteSlug,
  appInfo,
  daemon,
  apps,
  starters,
  customTemplates,
  initialStarterCategory = 'all',
  localPress,
  secrets,
  updateInfo,
  updateChannel,
  checkingUpdate,
  onOpenUpdates,
  onChangeUpdateChannel,
  onCheckUpdatesNow,
  onOpenApp,
  onCreateFromURL,
  onCreateFromStarter,
  onboardingOpen = false,
  onOpenOnboarding,
  onCompleteOnboarding,
  onSkipOnboarding,
  onDeleteApp,
  onCloneApp,
  onTogglePin,
  onSaveAsTemplate,
  onDeleteTemplate,
  onExportTemplate,
  onImportTemplate,
  onRefreshSecrets,
  notify
}) => {
  const [urlInput, setUrlInput] = useState('');
  const [urlError, setUrlError] = useState('');
  const [pressMenuOpen, setPressMenuOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [onlyPinned, setOnlyPinned] = useState(false);
  const [searchText, setSearchText] = useState('');
  // Destructive delete confirmation modal state
  const [deleteTarget, setDeleteTarget] = useState<AppSummary | null>(null);
  const [deleteSnapshotCount, setDeleteSnapshotCount] = useState<number | null>(null);
  const [deleteConfirmSlug, setDeleteConfirmSlug] = useState('');
  const [deletingApp, setDeletingApp] = useState(false);
  const [saveKitTarget, setSaveKitTarget] = useState<AppSummary | null>(null);
  const homeScrollRef = useRef<HTMLElement | null>(null);
  const pressMenuRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (!pressMenuOpen) return;
    const onPointerDown = (e: MouseEvent) => {
      if (pressMenuRef.current && !pressMenuRef.current.contains(e.target as Node)) {
        setPressMenuOpen(false);
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        setPressMenuOpen(false);
      }
    };
    window.addEventListener('mousedown', onPointerDown);
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('mousedown', onPointerDown);
      window.removeEventListener('keydown', onKeyDown);
    };
  }, [pressMenuOpen]);

  useEffect(() => {
    if (homeScrollRef.current) {
      homeScrollRef.current.scrollTop = 0;
    }
  }, [activeTab]);

  const closeDeleteModal = useCallback(() => {
    if (deletingApp) return;
    setDeleteTarget(null);
    setDeleteConfirmSlug('');
  }, [deletingApp]);

  useEffect(() => {
    if (!deleteTarget) return;
    const prevFocused = document.activeElement as HTMLElement | null;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !deletingApp) {
        e.preventDefault();
        e.stopPropagation();
        closeDeleteModal();
      }
    };
    window.addEventListener('keydown', onKeyDown, true);
    return () => {
      window.removeEventListener('keydown', onKeyDown, true);
      prevFocused?.focus?.();
    };
  }, [deleteTarget, deletingApp, closeDeleteModal]);

  const openDeleteModal = useCallback((app: AppSummary) => {
    setDeleteTarget(app);
    setDeleteSnapshotCount(null);
    setDeleteConfirmSlug('');
    if (desktopAPI.isDesktop()) {
      void desktopAPI
.listSnapshots(app.slug)
.then((snaps) => setDeleteSnapshotCount(snaps?.length ?? 0))
.catch(() => setDeleteSnapshotCount(0));
    }
  }, []);

  const initialDeleteOpenedRef = React.useRef(false);
  useEffect(() => {
    if (!initialDeleteSlug || initialDeleteOpenedRef.current) return;
    const match = apps.find((a) => a.slug === initialDeleteSlug);
    if (match) {
      initialDeleteOpenedRef.current = true;
      openDeleteModal(match);
    }
  }, [apps, initialDeleteSlug, openDeleteModal]);

  const confirmDeleteApp = async () => {
    if (!deleteTarget || deletingApp) return;
    if (deleteTarget.locked && deleteConfirmSlug.trim() !== deleteTarget.slug) return;
    setDeletingApp(true);
    try {
      await onDeleteApp(deleteTarget.slug);
      setDeleteTarget(null);
      setDeleteConfirmSlug('');
    } catch {
      // onDeleteApp already notified the user
    } finally {
      setDeletingApp(false);
    }
  };

  const runStarterCreate = async (starterId: string, name?: string) => {
    if (busy) return;
    setBusy(true);
    try {
      await onCreateFromStarter(starterId, name);
    } finally {
      setBusy(false);
    }
  };

  const runCloneApp = async (slug: string, name: string) => {
    if (busy) return;
    setBusy(true);
    try {
      await onCloneApp(slug, name);
    } finally {
      setBusy(false);
    }
  };

  const featuredStarters = useMemo(() => {
    const featured = starters.filter((k) => k.featured !== false);
    return (featured.length > 0 ? featured: starters).slice(0, 6);
  }, [starters]);

  const filteredApps = useMemo(() => {
    return apps.filter((a) => {
      if (onlyPinned && !a.pinned) return false;
      if (searchText.trim()) {
        const q = searchText.toLowerCase();
        return (
          a.name.toLowerCase().includes(q) ||
          a.slug.toLowerCase().includes(q) ||
          a.wp_url.toLowerCase().includes(q)
);
      }
      return true;
    });
  }, [apps, onlyPinned, searchText]);

  const handleURLSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (busy) return;
    const checked = validateWordPressSiteUrl(urlInput);
    if (checked.error || !checked.normalized) {
      setUrlError(checked.error || 'Enter a valid http:// or https:// WordPress URL.');
      return;
    }
    setUrlError('');
    const norm = checked.normalized;
    const matchedLocal = localPress.sites.find((s) => {
      const siteNorm = (s.url || '').trim().replace(/\/+$/, '').toLowerCase();
      if (siteNorm && siteNorm === norm.toLowerCase()) return true;
      try {
        const u = new URL(norm);
        if (s.domain && u.hostname.toLowerCase() === s.domain.toLowerCase()) return true;
        if (s.port && (u.hostname === '127.0.0.1' || u.hostname === 'localhost') && Number(u.port || (u.protocol === 'https:' ? 443 : 80)) === s.port) {
          return true;
        }
      } catch {
        // ignore
      }
      return false;
    });
    setBusy(true);
    try {
      await onCreateFromURL(matchedLocal ? matchedLocal.url : norm, matchedLocal);
    } finally {
      setBusy(false);
    }
  };

  const liveRam = Math.round((appInfo?.memory_mb || 0) + (daemon?.memory_mb || 0));
  const anyLocalPressRunning = localPress.sites.some((s) => Boolean(s.running));

  return (
    <main className="home-scroll" ref={homeScrollRef}>
      <div
        className={`home-inner ${activeTab === 'mcp' || activeTab === 'storage' ? 'home-inner-bento': ''}`}
        aria-hidden={onboardingOpen || Boolean(deleteTarget) || Boolean(saveKitTarget) || undefined}
        {...((onboardingOpen || Boolean(deleteTarget) || Boolean(saveKitTarget)) ? ({ inert: '' } as Record<string, string>) : {})}
      >
        {activeTab === 'workspace' && (
          <>
            {/* Centered Spatial Hero + Luminous Command Launch Bar */}
            <section className="spatial-hero">
              <h1 className="spatial-hero-title">What are we building today?</h1>
              <p className="spatial-hero-sub">
                Paste your WordPress website address, pick a local SleekLocal Press site, or start from a ready-made app template.
              </p>

              <form className="command-launch-bar" onSubmit={(e) => void handleURLSubmit(e)}>
                <input
                  className="command-launch-input"
                  aria-label="WordPress or WooCommerce site URL"
                  aria-invalid={Boolean(urlError)}
                  style={{ paddingRight: 10 }}
                  placeholder="https://yourstore.com or paste a WordPress URL"
                  value={urlInput}
                  onChange={(e) => {
                    setUrlInput(e.target.value);
                    if (urlError) setUrlError('');
                  }}
                />
                <button className="btn btn-primary" style={{ height: 36, padding: '0 16px', borderRadius: 11, flexShrink: 0 }} disabled={busy}>
                  <span>{busy ? 'Connecting...': 'Connect & Preview'}</span>
                  <ArrowRight size={14} />
                </button>
              </form>

              {urlError && (
                <div
                  role="alert"
                  style={{
                    maxWidth: 640,
                    margin: '-6px auto 0',
                    padding: '8px 12px',
                    borderRadius: 10,
                    background: 'var(--danger-soft)',
                    border: '1px solid rgba(220, 38, 38, 0.28)',
                    color: 'var(--danger)',
                    fontSize: 12,
                    display: 'flex',
                    alignItems: 'center',
                    gap: 8,
                    textAlign: 'left'
                  }}
                >
                  <AlertTriangle size={14} style={{ flexShrink: 0 }} />
                  <span>{urlError}</span>
                </div>
              )}

              {/* Clean 3-Action Bar + Compact Local SleekLocal Press Sites Dropdown */}
              <div className="quick-actions-row">
                {onOpenOnboarding && (
                  <button
                    className="btn btn-soft btn-sm"
                    disabled={busy}
                    onClick={onOpenOnboarding}
                  >
                    <Sparkles size={12} />
                    <span>Quick Start Wizard</span>
                  </button>
                )}
                <button
                  className="btn btn-sm"
                  disabled={busy}
                  onClick={() => void runStarterCreate('blank-canvas', 'Blank Canvas')}
                >
                  Blank Canvas
                </button>
                <button
                  className="btn btn-sm"
                  disabled={busy}
                  onClick={() => void runStarterCreate('modern-shop', 'Sample Store')}
                >
                  Sample Store
                </button>
                {localPress.installed && localPress.sites.length > 0 && (
                  <div ref={pressMenuRef} style={{ position: 'relative' }}>
                    <button
                      type="button"
                      className={`btn btn-sm ${pressMenuOpen ? 'btn-soft' : ''}`}
                      disabled={busy}
                      aria-expanded={pressMenuOpen}
                      onClick={() => setPressMenuOpen((v) => !v)}
                    >
                      <span
                        className="status-dot"
                        style={anyLocalPressRunning ? undefined : { background: '#94a3b8', boxShadow: 'none' }}
                        title={anyLocalPressRunning ? 'Running local sites available' : 'Local Press sites detected (currently stopped)'}
                      />
                      <span>Local WordPress Sites ({localPress.sites.length})</span>
                      <ChevronDown size={12} />
                    </button>
                    {pressMenuOpen && (
                      <div
                        className="studio-select-menu"
                        style={{ width: 256, left: '50%', right: 'auto', transform: 'translateX(-50%)', marginTop: 6 }}
                      >
                        {localPress.sites.map((site) => (
                          <button
                            key={site.slug}
                            type="button"
                            disabled={busy}
                            className="studio-select-option"
                            title={site.running ? `${site.url} (Running)` : `${site.url} (Stopped — start in SleekLocal Press)`}
                            onClick={() => {
                              if (busy) return;
                              setPressMenuOpen(false);
                              setBusy(true);
                              void onCreateFromURL(site.url, site).finally(() => setBusy(false));
                            }}
                          >
                            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7, minWidth: 0 }}>
                              <span
                                className="status-dot"
                                style={site.running ? undefined : { background: '#94a3b8', boxShadow: 'none' }}
                              />
                              <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                                {site.name || site.domain || site.slug}
                              </span>
                            </span>
                            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, flexShrink: 0 }}>
                              {!site.running && (
                                <span style={{ fontSize: 9.5, color: 'var(--text-soft)' }}>Stopped</span>
                              )}
                              {site.has_woocommerce && (
                                <span style={{ fontSize: 10, color: 'var(--accent-text)', fontWeight: 600 }}>WooCommerce</span>
                              )}
                            </span>
                          </button>
                        ))}
                      </div>
                    )}
                  </div>
                )}
              </div>
            </section>

            {bootError && (
              <div
                className="glass-card"
                style={{
                  padding: '12px 15px',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 12,
                  borderColor: 'var(--warn)'
                }}
              >
                <div style={{ display: 'flex', alignItems: 'flex-start', gap: 9, minWidth: 0 }}>
                  <AlertTriangle size={15} color="var(--warn)" style={{ flexShrink: 0, marginTop: 2 }} />
                  <div style={{ fontSize: 12.5, color: 'var(--text)' }}>
                    <strong>Could not finish starting Press2App.</strong> Click Retry to reconnect.
                    <details style={{ marginTop: 4, fontSize: 11, color: 'var(--text-muted)' }}>
                      <summary style={{ cursor: 'pointer', userSelect: 'none' }}>Details</summary>
                      <div style={{ marginTop: 3 }}>{bootError}</div>
                    </details>
                  </div>
                </div>
                {onRetryBoot && (
                  <button className="btn btn-sm" onClick={onRetryBoot}>
                    <RefreshCw size={12} />
                    <span>Retry</span>
                  </button>
)}
              </div>
)}

            {/* 6 Rich Studio-Lit Starter Kit Cards */}
            <section>
              <div style={{ display: 'flex', alignItems: 'baseline', justifyContent: 'space-between', marginBottom: 13 }}>
                <div>
                  <h2 style={{ fontSize: 15, fontWeight: 600, letterSpacing: '-0.015em' }}>Starter Kits</h2>
                  <div style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                    Lightweight instant starter templates — 100% customizable visually
                  </div>
                </div>
                <button className="btn btn-ghost btn-sm" onClick={() => onChangeTab('starters')}>
                  All {starters.length || 20} kits →
                </button>
              </div>
              <div className="starter-grid">
                {featuredStarters.map((kit) => (
                  <button
                    key={kit.id}
                    className="starter-card"
                    disabled={busy}
                    onClick={() => void runStarterCreate(kit.id)}
                  >
                    <StarterMiniPreview kitId={kit.id} />
                    <div className="starter-meta">
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                        <span style={{ fontWeight: 600, fontSize: 13.5, color: 'var(--text)' }}>{kit.name}</span>
                        <span style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                          {kit.screens} {kit.screens === 1 ? 'page' : 'pages'}
                        </span>
                      </div>
                      <div
                        style={{
                          fontSize: 12,
                          color: 'var(--text-muted)',
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap'
                        }}
                      >
                        {kit.tagline}
                      </div>
                    </div>
                  </button>
))}
              </div>
            </section>

            {/* Recent Apps Floating Glass Grid */}
            <section>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 13, gap: 10 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                  <h2 style={{ fontSize: 15, fontWeight: 600, letterSpacing: '-0.015em' }}>
                    Recent Apps <span style={{ color: 'var(--text-soft)', fontWeight: 500 }}>({filteredApps.length})</span>
                  </h2>
                  <button
                    className={`btn btn-sm ${onlyPinned ? 'btn-soft': 'btn-ghost'}`}
                    onClick={() => setOnlyPinned((v) => !v)}
                  >
                    <Pin size={12} />
                    <span>Pinned</span>
                  </button>
                </div>
                <input
                  className="input"
                  aria-label="Filter recent apps"
                  style={{ width: 220, height: 30 }}
                  placeholder="Filter apps..."
                  value={searchText}
                  onChange={(e) => setSearchText(e.target.value)}
                />
              </div>

              {filteredApps.length === 0 ? (
                <div className="glass-card" style={{ padding: 28, textAlign: 'center', color: 'var(--text-soft)', display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 10 }}>
                  {bootError ? (
                    <>
                      <span>Could not load your apps right now. Click Retry Connection to reconnect.</span>
                      {onRetryBoot && (
                        <button className="btn btn-sm" onClick={onRetryBoot}>
                          <RefreshCw size={12} />
                          <span>Retry Connection</span>
                        </button>
)}
                    </>
): apps.length > 0 ? (
                    <>
                      <span>No matching apps for the active filter.</span>
                      <button
                        className="btn btn-sm"
                        onClick={() => {
                          setOnlyPinned(false);
                          setSearchText('');
                        }}
                      >
                        Clear Filter
                      </button>
                    </>
): (
                    <span>No apps yet — click any Starter Kit above or paste a WordPress URL to start designing.</span>
)}
                </div>
): (
                <div className="apps-grid">
                  {filteredApps.map((app) => {
                    const isLive = app.source_mode !== 'sample' && Boolean(app.wp_url);
                    const accent = app.primary_hex || '#0284C7';
                    return (
                      <div
                        key={app.slug}
                        className="app-card"
                        role="button"
                        tabIndex={0}
                        aria-label={`Open ${app.name} in Design Studio`}
                        onClick={() => onOpenApp(app.slug, 'design')}
                        onKeyDown={(e) => {
                          if (e.target !== e.currentTarget) return;
                          if (e.key === 'Enter' || e.key === ' ') {
                            e.preventDefault();
                            onOpenApp(app.slug, 'design');
                          }
                        }}
                      >
                        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                          <div style={{ display: 'flex', alignItems: 'center', gap: 10, minWidth: 0 }}>
                            <div
                              style={{
                                width: 36,
                                height: 36,
                                borderRadius: 10,
                                background: `linear-gradient(145deg, ${accent}, #0f172a)`,
                                boxShadow: 'inset 0 1px 0 rgba(255,255,255,0.28), 0 4px 12px rgba(0,0,0,0.25)',
                                color: '#fff',
                                display: 'grid',
                                placeItems: 'center',
                                fontWeight: 700,
                                fontSize: 12.5,
                                flexShrink: 0
                              }}
                            >
                              {computeMonogram(app.name)}
                            </div>
                            <div style={{ minWidth: 0 }}>
                              <div
                                style={{
                                  fontWeight: 600,
                                  fontSize: 13.5,
                                  overflow: 'hidden',
                                  textOverflow: 'ellipsis',
                                  whiteSpace: 'nowrap'
                                }}
                              >
                                {app.name}
                              </div>
                              <div style={{ fontSize: 11, color: 'var(--text-soft)', display: 'flex', alignItems: 'center', gap: 5, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                                <span className={`status-dot ${isLive ? '': 'muted'}`} style={{ flexShrink: 0 }} />
                                <span>
                                  {app.source_mode === 'press_local'
                                    ? 'Local WordPress'
                                    : app.source_mode === 'wp_live'
                                      ? 'Live WordPress'
                                      : 'Sample'}
                                </span>
                                <span>·</span>
                                <span>
                                  {app.screens} {app.screens === 1 ? 'page' : 'pages'}
                                </span>
                              </div>
                            </div>
                          </div>

                          <div
                            className="app-card-actions has-pinned"
                            style={{ flexShrink: 0 }}
                            onClick={(e) => e.stopPropagation()}
                          >
                            {app.locked && (
                              <span title="Protected from AI edits" style={{ padding: 4, color: 'var(--warn)' }}>
                                <Lock size={12} />
                              </span>
)}
                            <button
                              className="btn btn-ghost btn-icon-sm"
                              onClick={() => void onTogglePin(app)}
                              title={app.pinned ? 'Unpin': 'Pin'}
                              aria-label={app.pinned ? `Unpin ${app.name}`: `Pin ${app.name}`}
                            >
                              <Pin size={12} color={app.pinned ? 'var(--accent)': 'currentColor'} />
                            </button>
                            <button
                              className="btn btn-ghost btn-icon-sm"
                              disabled={busy}
                              onClick={() => setSaveKitTarget(app)}
                              title="Save as Starter Kit"
                              aria-label={`Save ${app.name} as Starter Kit`}
                            >
                              <BookmarkPlus size={12} />
                            </button>
                            <button
                              className="btn btn-ghost btn-icon-sm"
                              disabled={busy}
                              onClick={() => void runCloneApp(app.slug, `${app.name} Copy`)}
                              title="Duplicate app"
                              aria-label={`Duplicate ${app.name}`}
                            >
                              <Copy size={12} />
                            </button>
                            <button
                              className="btn btn-ghost btn-icon-sm"
                              onClick={() => openDeleteModal(app)}
                              title="Delete app"
                              aria-label={`Delete ${app.name}`}
                            >
                              <Trash2 size={12} />
                            </button>
                          </div>
                        </div>

                        <div
                          style={{
                            display: 'flex',
                            alignItems: 'center',
                            justifyContent: 'space-between',
                            paddingTop: 9,
                            borderTop: '1px solid var(--glass-border)',
                            fontSize: 11.5,
                            color: 'var(--text-soft)'
                          }}
                        >
                          <span>{formatRelativeTime(app.updated_at)}</span>
                          <span className="app-card-open-cue">
                            Open Studio <ArrowRight size={12} />
                          </span>
                        </div>
                      </div>
);
                  })}
                </div>
)}
            </section>
          </>
)}

        {activeTab === 'starters' && (
          <Suspense fallback={null}>
            <HomeKitsTab
              starters={starters}
              customTemplates={customTemplates}
              initialCategory={initialStarterCategory}
              busy={busy}
              onCreateStarter={runStarterCreate}
              onDeleteTemplate={onDeleteTemplate}
              onExportTemplate={onExportTemplate}
              onImportTemplate={onImportTemplate}
            />
          </Suspense>
        )}

        {activeTab === 'mcp' && (
          <Suspense fallback={null}>
            <HomeAIAssistantsTab notify={notify} />
          </Suspense>
        )}

        {activeTab === 'storage' && (
          <Suspense fallback={null}>
            <HomeStorageTab
              appInfo={appInfo}
              daemon={daemon}
              liveRam={liveRam}
              secrets={secrets}
              updateInfo={updateInfo}
            updateChannel={updateChannel}
            checkingUpdate={checkingUpdate}
            onOpenUpdates={onOpenUpdates}
            onChangeUpdateChannel={onChangeUpdateChannel}
            onCheckUpdatesNow={onCheckUpdatesNow}
            onRefreshSecrets={onRefreshSecrets}
            notify={notify}
          />
          </Suspense>
        )}
      </div>

      {/* Destructive App Delete Confirmation Modal */}
      {deleteTarget && (
        <div
          className="modal-backdrop"
          onClick={closeDeleteModal}
        >
          <div
            className="modal-card"
            role="dialog"
            aria-modal="true"
            aria-labelledby="delete-app-modal-title"
            style={{ width: 440, padding: 18, display: 'flex', flexDirection: 'column', gap: 12 }}
            onClick={(e) => e.stopPropagation()}
          >
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 10 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <AlertTriangle size={16} color="var(--danger)" />
                <span id="delete-app-modal-title" style={{ fontWeight: 600, fontSize: 14.5 }}>Delete App Permanently?</span>
              </div>
              <button
                className="btn btn-ghost btn-icon-sm"
                disabled={deletingApp}
                onClick={closeDeleteModal}
                title="Close"
                aria-label="Close delete confirmation"
              >
                <X size={13} />
              </button>
            </div>

            <div style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              This will permanently remove <strong style={{ color: 'var(--text)' }}>{deleteTarget.name}</strong>, all{' '}
              {deleteTarget.screens} app pages, and{' '}
              {deleteSnapshotCount === null
                ? 'its saved backups'
: `${deleteSnapshotCount} saved ${deleteSnapshotCount === 1 ? 'backup': 'backups'}`}
. This action cannot be undone.
            </div>

            {deleteTarget.locked && (
              <div
                style={{
                  padding: '10px 11px',
                  borderRadius: 10,
                  background: 'var(--recessed-bg)',
                  border: '1px solid var(--warn)',
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 7
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 11.5, fontWeight: 600, color: 'var(--warn)' }}>
                  <Lock size={12} />
                  <span>This app is protected from AI edits</span>
                </div>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>
                  Type the project ID <code className="mono" style={{ color: 'var(--text)' }}>{deleteTarget.slug}</code> below to confirm deletion.
                </div>
                <input
                  className="input"
                  aria-label="Confirm project ID to delete"
                  placeholder={deleteTarget.slug}
                  value={deleteConfirmSlug}
                  onChange={(e) => setDeleteConfirmSlug(e.target.value)}
                  autoFocus
                />
              </div>
)}

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, marginTop: 2 }}>
              <button
                className="btn btn-sm"
                disabled={deletingApp}
                onClick={() => {
                  setDeleteTarget(null);
                  setDeleteConfirmSlug('');
                }}
              >
                Cancel
              </button>
              <button
                className="btn btn-sm"
                style={{
                  background: 'var(--danger)',
                  color: '#fff',
                  borderColor: 'var(--danger)',
                  opacity: deletingApp || (deleteTarget.locked && deleteConfirmSlug.trim() !== deleteTarget.slug) ? 0.5: 1
                }}
                disabled={deletingApp || (deleteTarget.locked && deleteConfirmSlug.trim() !== deleteTarget.slug)}
                onClick={() => void confirmDeleteApp()}
              >
                <Trash2 size={12} />
                <span>{deletingApp ? 'Deleting...': 'Delete Permanently'}</span>
              </button>
            </div>
          </div>
        </div>
)}
      {saveKitTarget && (
        <Suspense fallback={null}>
          <SaveKitModal
            open={Boolean(saveKitTarget)}
            appSlug={saveKitTarget.slug}
            appName={saveKitTarget.name}
            existingTemplates={customTemplates}
            onSave={onSaveAsTemplate}
            onClose={() => setSaveKitTarget(null)}
          />
        </Suspense>
      )}
      {onboardingOpen && onCompleteOnboarding && onSkipOnboarding && (
        <Suspense fallback={null}>
          <OnboardingWizardModal
            open={onboardingOpen}
            starters={starters}
            customTemplates={customTemplates}
            localPress={localPress}
            onComplete={onCompleteOnboarding}
            onSkip={onSkipOnboarding}
          />
        </Suspense>
      )}
    </main>
);
};
