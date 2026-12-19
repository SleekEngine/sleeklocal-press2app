import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  AlertTriangle,
  ArrowRight,
  ArrowUpCircle,
  CheckCircle2,
  Copy,
  FolderOpen,
  KeyRound,
  Link2,
  Lock,
  Pin,
  Plug,
  RefreshCw,
  ShieldCheck,
  Sparkles,
  Trash2,
  X,
  Zap
} from 'lucide-react';
import type {
  AITestConnectionResponse,
  AppInfo,
  AppSummary,
  DaemonStatusInfo,
  LocalPressDiscoveryResult,
  LocalPressSite,
  MCPEditorStatus,
  PressDualStatusResult,
  SecretStatusResult,
  StarterKitMeta,
  UpdateCheckResult
} from '../types';
import type { HomeTab } from './Titlebar';
import { desktopAPI } from '../api/bridge';
import { computeMonogram } from '../utils/projectNaming';
import { StarterMiniPreview } from './StudioArt';
import { StudioSelect } from './StudioControls';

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
  onDeleteApp: (slug: string) => Promise<void>;
  onCloneApp: (slug: string, name: string) => Promise<void>;
  onTogglePin: (app: AppSummary) => Promise<void>;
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

/**
 * Replaces raw OS user profile prefixes (e.g. C:\Users\<name>\...) with clean privacy-safe ~\... notation.
 */
function toPrivacyPath(raw?: string): string {
  if (!raw) return '—';
  return raw
.replace(/^[A-Za-z]:\\Users\\[^\\]+\\/i, '~\\')
.replace(/^\/(Users|home)\/[^/]+\//i, '~/');
}

const MCP_TOOL_GROUPS: Array<{ group: string; tools: string[] }> = [
  {
    group: 'Projects (5)',
    tools: ['project_status', 'app_list', 'app_get', 'app_create', 'app_lock']
  },
  {
    group: 'WordPress (5)',
    tools: ['wp_diagnose', 'wp_discover_apis', 'wp_fetch_preview', 'local_press_sites', 'press_dual_status']
  },
  {
    group: 'Visual Blocks (7)',
    tools: ['screen_list', 'screen_add', 'block_add', 'block_update', 'block_reorder', 'block_delete', 'theme_update']
  },
  {
    group: 'Preview & Screenshots (5)',
    tools: ['app_screenshot', 'app_logs', 'preview_start', 'preview_stop', 'preview_status']
  },
  {
    group: 'Bridge, Store & Android (9)',
    tools: [
      'snapshot_list',
      'snapshot_create',
      'snapshot_restore',
      'export_expo',
      'bridge_generate',
      'app_compliance_check',
      'secret_status',
      'android_toolchain_status',
      'android_build_status'
    ]
  }
];

const IPV4_RE = /^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}$/;
const DOMAIN_LABEL_RE = /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i;

function validateWordPressSiteUrl(rawInput: string): { normalized?: string; error?: string } {
  const s = rawInput.trim();
  if (!s) {
    return { error: 'Enter a WordPress or WooCommerce website URL (e.g. https://mystore.com or http://127.0.0.1:8080).' };
  }
  if (/\s/.test(s)) {
    return { error: 'Website URLs cannot contain spaces. Use a valid http:// or https:// address.' };
  }
  if (/(?:ck|cs)_[a-f0-9]{16,}/i.test(s)) {
    return { error: 'Do not paste WooCommerce admin keys (ck_/cs_). Enter only your base website URL.' };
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
        return { error: `"${s}" is not a valid website address. Enter a domain like https://mystore.com or http://127.0.0.1:8080.` };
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
  onDeleteApp,
  onCloneApp,
  onTogglePin,
  onRefreshSecrets,
  notify
}) => {
  const [urlInput, setUrlInput] = useState('');
  const [urlError, setUrlError] = useState('');
  const [busy, setBusy] = useState(false);
  const [onlyPinned, setOnlyPinned] = useState(false);
  const [searchText, setSearchText] = useState('');
  const [secretProvider, setSecretProvider] = useState('gemini');
  const [secretValue, setSecretValue] = useState('');
  const [testingProvider, setTestingProvider] = useState<string | null>(null);
  const [testResults, setTestResults] = useState<Record<string, AITestConnectionResponse>>({});
  const [starterCategory, setStarterCategory] = useState<'all' | 'Commerce' | 'Publishing & Media' | 'Services & Directory'>('all');

  // MCP Editors + Dual-Side Local AI Loop live state
  const [editors, setEditors] = useState<MCPEditorStatus[]>([]);
  const [connectingEditor, setConnectingEditor] = useState<string | null>(null);
  const [dualStatus, setDualStatus] = useState<PressDualStatusResult | null>(null);

  // Destructive delete confirmation modal state
  const [deleteTarget, setDeleteTarget] = useState<AppSummary | null>(null);
  const [deleteSnapshotCount, setDeleteSnapshotCount] = useState<number | null>(null);
  const [deleteConfirmSlug, setDeleteConfirmSlug] = useState('');
  const [deletingApp, setDeletingApp] = useState(false);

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

  const loadMCPAndDual = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    try {
      const [eds, dual] = await Promise.all([
        desktopAPI.listMCPEditors().catch(() => []),
        desktopAPI.getPressDualStatus().catch(() => null)
      ]);
      setEditors(eds || []);
      if (dual) setDualStatus(dual);
    } catch {
      // ignore transient startup
    }
  }, []);

  useEffect(() => {
    if (activeTab === 'mcp') {
      void loadMCPAndDual();
    }
  }, [activeTab, loadMCPAndDual]);

  const featuredStarters = useMemo(() => {
    const featured = starters.filter((k) => k.featured !== false);
    return (featured.length > 0 ? featured: starters).slice(0, 6);
  }, [starters]);

  const filteredStarters = useMemo(() => {
    if (starterCategory === 'all') return starters;
    return starters.filter((k) => k.group === starterCategory);
  }, [starters, starterCategory]);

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

  const handleSaveSecret = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!secretValue.trim()) return;
    try {
      await desktopAPI.setSecret(secretProvider, secretValue.trim());
      setSecretValue('');
      await onRefreshSecrets();
      notify(`Saved ${secretProvider} encrypted locally on Windows.`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Failed to store secret');
    }
  };

  const handleDeleteSecret = async (provider: string) => {
    try {
      await desktopAPI.deleteSecret(provider);
      await onRefreshSecrets();
      setTestResults((prev) => {
        const next = {...prev };
        delete next[provider];
        return next;
      });
      notify(`Cleared ${provider} from encrypted key vault.`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Failed to clear secret');
    }
  };

  const handleTestProvider = async (provider: string) => {
    const norm = provider === 'ollama_url' ? 'ollama': provider;
    setTestingProvider(provider);
    try {
      const res = await desktopAPI.testAIConnection(norm);
      setTestResults((prev) => ({...prev, [provider]: res }));
      notify(res.message);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Connection test failed');
    } finally {
      setTestingProvider(null);
    }
  };

  const handleConnectEditor = async (editorId: string) => {
    setConnectingEditor(editorId);
    try {
      const res = await desktopAPI.connectMCPEditor(editorId);
      await loadMCPAndDual();
      notify(
        res.backup_path
          ? `${res.message} (backup saved to.bak)`
: res.message
);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not connect editor');
    } finally {
      setConnectingEditor(null);
    }
  };

  const mcpConfigSnippet = JSON.stringify(
    {
      mcpServers: {
        'sleeklocal-press2app': {
          command: 'slpress2app',
          args: ['mcp']
        }
      }
    },
    null,
    2
);

  const liveRam = Math.round((appInfo?.memory_mb || 0) + (daemon?.memory_mb || 0));

  const providerList = secrets?.providers || [
    { provider: 'gemini', configured: false, masked: '' },
    { provider: 'openai', configured: false, masked: '' },
    { provider: 'anthropic', configured: false, masked: '' },
    { provider: 'ollama_url', configured: false, masked: '' }
  ];

  const orderedProviders = ['gemini', 'openai', 'anthropic', 'ollama_url'].map(
    (key) => providerList.find((p) => p.provider === key) || { provider: key, configured: false, masked: '' }
);

  return (
    <main className="home-scroll">
      <div className={`home-inner ${activeTab === 'mcp' || activeTab === 'storage' ? 'home-inner-bento': ''}`}>
        {activeTab === 'workspace' && (
          <>
            {/* Centered Spatial Hero + Luminous Command Launch Bar */}
            <section className="spatial-hero">
              <h1 className="spatial-hero-title">What are we building today?</h1>
              <p className="spatial-hero-sub">
                Paste any WordPress or WooCommerce URL, pair a local SleekLocal Press site offline, or launch a curated
                native starter kit.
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

              {/* Quick-Action Tactile Pills + Auto-Detected Local SleekLocal Press Sites */}
              <div className="quick-actions-row">
                <button
                  className="btn btn-sm"
                  disabled={busy}
                  onClick={() => void runStarterCreate('modern-shop', 'Sample Store')}
                >
                  Try Offline Sample Store
                </button>
                <button
                  className="btn btn-sm"
                  disabled={busy}
                  onClick={() => void runStarterCreate('blank-canvas', 'Blank Canvas')}
                >
                  Start Blank Canvas
                </button>
                {localPress.installed &&
                  localPress.sites.map((site) => (
                    <button
                      key={site.slug}
                      className="btn btn-sm"
                      disabled={busy}
                      onClick={() => void onCreateFromURL(site.url, site)}
                      title={`Pair offline with ${site.url}`}
                    >
                      <span className="status-dot" />
                      <span>{site.domain || site.slug}</span>
                      {site.has_woocommerce && (
                        <span style={{ fontSize: 10, color: 'var(--accent-text)', fontWeight: 600 }}>Woo</span>
)}
                    </button>
))}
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
                <div style={{ display: 'flex', alignItems: 'center', gap: 9, minWidth: 0 }}>
                  <AlertTriangle size={15} color="var(--warn)" style={{ flexShrink: 0 }} />
                  <div style={{ fontSize: 12.5, color: 'var(--text)' }}>
                    <strong>Workspace startup issue:</strong> {bootError}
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
                  All {starters.length || 10} kits →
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
                        <span style={{ fontSize: 11, color: 'var(--text-soft)' }}>{kit.screens} screens</span>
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
                      <span>Could not load apps from the local background service ({bootError}).</span>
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
                              <div style={{ fontSize: 11, color: 'var(--text-soft)', display: 'flex', alignItems: 'center', gap: 6 }}>
                                <span className={`status-dot ${isLive ? '': 'muted'}`} />
                                <span>
                                  {app.source_mode === 'press_local'
                                    ? 'Local Press'
: app.source_mode === 'wp_live'
                                      ? 'Live WordPress'
: 'Offline Sample'}
                                </span>
                                <span>·</span>
                                <span>{app.screens} screens</span>
                              </div>
                            </div>
                          </div>

                          <div
                            style={{ display: 'flex', alignItems: 'center', gap: 2 }}
                            onClick={(e) => e.stopPropagation()}
                          >
                            {app.locked && (
                              <span title="AI-Locked" style={{ padding: 4, color: 'var(--warn)' }}>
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
                              onClick={() => void runCloneApp(app.slug, `${app.name} Copy`)}
                              title="Clone app"
                              aria-label={`Clone ${app.name}`}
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
          <section style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
            <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
              <div>
                <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>
                  Curated Offline Starter Kits ({starters.length || 10})
                </h1>
                <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
                  Lightweight instant starter templates — 100% customizable visually and ready for iOS &amp; Android export.
                </p>
              </div>
              <div className="filter-pills-row">
                {(['all', 'Commerce', 'Publishing & Media', 'Services & Directory'] as const).map((cat) => {
                  const count = cat === 'all' ? starters.length: starters.filter((k) => k.group === cat).length;
                  return (
                    <button
                      key={cat}
                      className={`filter-pill ${starterCategory === cat ? 'active': ''}`}
                      onClick={() => setStarterCategory(cat)}
                    >
                      {cat === 'all' ? `All (${count})`: `${cat} (${count})`}
                    </button>
);
                })}
              </div>
            </div>
            <div className="starter-grid">
              {filteredStarters.map((kit) => (
                <button key={kit.id} className="starter-card" disabled={busy} onClick={() => void runStarterCreate(kit.id)}>
                  <StarterMiniPreview kitId={kit.id} />
                  <div className="starter-meta" style={{ gap: 5 }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 13.5, color: 'var(--text)' }}>{kit.name}</span>
                      <span className="badge" style={{ fontSize: 10, padding: '1px 6px' }}>{kit.category}</span>
                    </div>
                    <p style={{ fontSize: 12, color: 'var(--text-muted)' }}>{kit.tagline}</p>
                    <p style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      {kit.screens} screens · {kit.recommended_for}
                    </p>
                  </div>
                </button>
))}
            </div>
          </section>
)}

        {activeTab === 'mcp' && (
          <section className="bento-page">
            <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
              <div>
                <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>AI Assistants &amp; Editor Tools</h1>
                <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
                  1-click Connect for 6 AI coding editors (automatic <code>.bak</code> safety backup), local WordPress pairing, and 31 safe app tools.
                </p>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <span className="badge badge-ok" style={{ fontSize: 11 }}>
                  <ShieldCheck size={12} /> 31 Safe App Tools · Local Only
                </span>
                <button className="btn btn-sm" onClick={() => void loadMCPAndDual()}>
                  <RefreshCw size={12} />
                  <span>Rescan Editors</span>
                </button>
              </div>
            </div>

            {/* 12-Column Flagship Bento Grid */}
            <div className="bento-grid-12">
              {/* Tile 1 (col-span-8): 1-Click AI Editor Auto-Connect (2x3 Bento Sub-Grid with privacy-safe ~\... paths) */}
              <div className="bento-tile bento-col-8">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 10 }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 14 }}>1-Click AI Editor Auto-Connect</div>
                    <div style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                      Safely registers <code>slpress2app mcp</code> with automatic <code>.bak</code> backup without touching your other MCP servers.
                    </div>
                  </div>
                  <span className="badge badge-accent" style={{ fontSize: 10.5 }}>6 Editors Supported</span>
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 10, flex: 1 }}>
                  {editors.map((ed) => {
                    const cleanPath = toPrivacyPath(ed.config_path);
                    return (
                      <div key={ed.id} className="bento-subtile" style={{ justifyContent: 'space-between' }}>
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                            <span style={{ fontWeight: 600, fontSize: 12.5 }}>{ed.name}</span>
                            {ed.connected ? (
                              <span className="badge badge-ok" style={{ fontSize: 9.5, padding: '1px 6px' }}>
                                <CheckCircle2 size={10} /> Connected
                              </span>
): ed.detected ? (
                              <span className="badge badge-accent" style={{ fontSize: 9.5, padding: '1px 6px' }}>Detected</span>
): (
                              <span className="badge" style={{ fontSize: 9.5, padding: '1px 6px' }}>Ready</span>
)}
                          </div>
                          <div
                            className="mono"
                            style={{
                              fontSize: 10,
                              color: 'var(--text-soft)',
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                              whiteSpace: 'nowrap'
                            }}
                            title={cleanPath}
                          >
                            {cleanPath}
                          </div>
                        </div>
                        <button
                          className={`btn btn-sm btn-editor-connect ${ed.connected ? 'is-connected': ''}`}
                          style={{ width: '100%', height: 26, fontSize: 11 }}
                          disabled={connectingEditor === ed.id}
                          onClick={() => void handleConnectEditor(ed.id)}
                        >
                          <Plug size={11} />
                          <span>
                            {connectingEditor === ed.id
                              ? 'Connecting...'
: ed.connected
                                ? 'Update Config (.bak)'
: '1-Click Connect'}
                          </span>
                        </button>
                      </div>
);
                  })}
                </div>
              </div>

              {/* Tile 2 (col-span-4): Dual-Side Local AI Loop + Active Guardrails */}
              <div className="bento-tile bento-col-4" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                      <Link2 size={15} color="var(--accent)" />
                      <span style={{ fontWeight: 600, fontSize: 13.5 }}>Dual-Side Local AI Loop</span>
                    </div>
                    <span className={`badge ${dualStatus?.press_installed ? 'badge-ok': 'badge-accent'}`} style={{ fontSize: 10 }}>
                      {dualStatus?.press_installed
                        ? `${dualStatus.sites_count} Local Site(s)`
: 'Standalone'}
                    </span>
                  </div>
                  <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                    Pair <strong>SleekLocal Press</strong> (<code>slpress mcp</code>) ↔ <strong>Press2App</strong> (<code>slpress2app mcp</code>) so one AI edits WordPress PHP/REST and native mobile screens together.
                  </div>

                  {dualStatus?.press_installed && dualStatus.sites.length > 0 ? (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                      {dualStatus.sites.slice(0, 4).map((s) => (
                        <div key={s.press_slug} className="bento-subtile" style={{ padding: '7px 10px', flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
                          <div style={{ minWidth: 0 }}>
                            <div style={{ fontWeight: 600, fontSize: 11.5 }}>{s.domain || s.press_slug}</div>
                            <div className="mono" style={{ fontSize: 9.5, color: 'var(--text-soft)' }}>{s.url}</div>
                          </div>
                          <span className="badge" style={{ fontSize: 9.5 }}>
                            {s.has_bridge_plugin ? 'Bridge Files Present' : 'REST'}
                          </span>
                        </div>
                      ))}
                      {dualStatus.sites.length > 4 && (
                        <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingLeft: 2 }}>
                          +{dualStatus.sites.length - 4} more local Press site(s) detected
                        </div>
                      )}
                    </div>
): (
                    <div className="bento-subtile" style={{ padding: '8px 10px', fontSize: 11, color: 'var(--text-soft)' }}>
                      {dualStatus?.press_installed
                        ? 'SleekLocal Press detected — create a local.test site to pair both MCP servers.'
: 'Run press_dual_status anytime to detect local SleekLocal Press sites.'}
                    </div>
)}
                </div>

                {/* Compact Active Guardrails Checklist */}
                <div style={{ paddingTop: 10, borderTop: '1px solid var(--glass-border)', display: 'flex', flexDirection: 'column', gap: 6 }}>
                  <div className="micro-heading">Active AI Guardrails</div>
                  {[
                    { icon: <ShieldCheck size={12} color="var(--ok)" />, label: 'Secret Redaction', detail: 'Masks keys («hidden»)' },
                    { icon: <Lock size={12} color="var(--warn)" />, label: 'Screen Lock', detail: 'Blocks AI tools from changing locked screens' },
                    { icon: <Sparkles size={12} color="var(--accent)" />, label: 'Auto-Snapshots', detail: 'Checkpoint before every edit' }
                  ].map((g) => (
                    <div key={g.label} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 11.5 }}>
                      <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 500 }}>
                        {g.icon}
                        <span>{g.label}</span>
                      </span>
                      <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>{g.detail}</span>
                    </div>
))}
                </div>
              </div>

              {/* Tile 3 (col-span-5): Manual Stdio MCP Config */}
              <div className="bento-tile bento-col-5" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13.5 }}>Manual AI Editor Config</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-soft)' }}>For any custom MCP-compatible AI editor</div>
                  </div>
                  <button
                    className="btn btn-sm"
                    onClick={() => {
                      void navigator.clipboard
.writeText(mcpConfigSnippet)
.then(() => notify('Copied MCP stdio config to clipboard.'))
.catch(() => notify('Could not copy MCP config to clipboard.'));
                    }}
                  >
                    <Copy size={12} />
                    <span>Copy JSON</span>
                  </button>
                </div>
                <pre className="terminal-card mono" style={{ flex: 1, margin: 0 }}>{mcpConfigSnippet}</pre>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <span className="badge badge-ok" style={{ fontSize: 10 }}>
                    <ShieldCheck size={11} /> Local Only
                  </span>
                  <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>Local only · No open network ports</span>
                </div>
              </div>

              {/* Tile 4 (col-span-7): 31 Safe App Tools Bento Directory */}
              <div className="bento-tile bento-col-7">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13.5 }}>31 Safe App Tools</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-soft)' }}>
                      Structured screen editing, visual <code>app_screenshot</code> checks, Android builds &amp; store compliance checks
                    </div>
                  </div>
                  <span className="badge badge-accent mono" style={{ fontSize: 10.5 }}>31 Tools</span>
                </div>

                <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
                  {MCP_TOOL_GROUPS.map((grp) => (
                    <div key={grp.group} className="bento-tool-group">
                      <div className="micro-heading" style={{ fontSize: 9.5 }}>{grp.group}</div>
                      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
                        {grp.tools.map((t) => (
                          <span key={t} className="bento-tool-pill mono">{t}</span>
))}
                      </div>
                    </div>
))}
                </div>
              </div>
            </div>
          </section>
)}

        {activeTab === 'storage' && (
          <section className="bento-page">
            <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
              <div>
                <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>Storage, API Keys &amp; Updates</h1>
                <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
                  Portable app folder, Windows-encrypted AI keys, and verified updates.
                </p>
              </div>
              <span className="badge badge-ok" style={{ fontSize: 11 }}>
                <ShieldCheck size={12} /> Portable &amp; Encrypted
              </span>
            </div>

            {/* Top Row: 4 Equal Bento KPI Tiles */}
            <div className="bento-grid-12">
              {/* KPI 1: Portable Home Directory */}
              <div className="bento-kpi-tile bento-col-3">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  <span className="micro-heading">Portable Home Directory</span>
                  <div
                    className="mono"
                    style={{
                      fontSize: 11.5,
                      fontWeight: 600,
                      color: 'var(--text)',
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap'
                    }}
                    title={toPrivacyPath(appInfo?.home)}
                  >
                    {toPrivacyPath(appInfo?.home)}
                  </div>
                </div>
                <div>
                  {appInfo?.home ? (
                    <button
                      className="btn btn-sm"
                      style={{ width: '100%' }}
                      onClick={() => {
                        void desktopAPI
.openFolder(appInfo.home)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open data folder'));
                      }}
                    >
                      <FolderOpen size={12} />
                      <span>Open Data Folder</span>
                    </button>
): (
                    <span className="badge">Portable Mode</span>
)}
                </div>
              </div>

              {/* KPI 2: Zero-Node RAM Footprint */}
              <div className="bento-kpi-tile bento-col-3">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  <span className="micro-heading">Zero-Node RAM Footprint</span>
                  <div style={{ fontSize: 18, fontWeight: 700, letterSpacing: '-0.025em', color: 'var(--ok)', fontVariantNumeric: 'tabular-nums' }}>
                    {liveRam > 0 ? `${liveRam} MB`: '47 MB'}
                    <span style={{ fontSize: 11.5, fontWeight: 500, color: 'var(--text-muted)', marginLeft: 6 }}>Go + WebView2</span>
                  </div>
                </div>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 11, color: 'var(--text-soft)' }}>
                  <span className="badge badge-ok" style={{ fontSize: 10 }}>0 MB Node / Metro</span>
                  <span>Idle budget ≤95 MB</span>
                </div>
              </div>

              {/* KPI 3: Security & Daemon */}
              <div className="bento-kpi-tile bento-col-3">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  <span className="micro-heading">Background Service</span>
                  <div style={{ fontSize: 12.5, fontWeight: 600, display: 'flex', alignItems: 'center', gap: 6 }}>
                    <span className="status-dot" />
                    <span>Local Private Channel</span>
                  </div>
                  <div className="mono" style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                    slpress2appd · PID {daemon?.pid || '—'}
                  </div>
                </div>
                <div className="mono" style={{ fontSize: 10, color: 'var(--text-soft)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  WebView2 {appInfo?.webview2_version || 'Detected'}
                </div>
              </div>

              {/* KPI 4: App Updates Channel */}
              <div className="bento-kpi-tile bento-col-3">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                    <span className="micro-heading">App Updates</span>
                    <span className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>v{appInfo?.version || '0.1.0-alpha'}</span>
                  </div>
                  <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                    <button
                      className={updateChannel === 'stable' ? 'active': ''}
                      style={{ height: 22, fontSize: 10.5 }}
                      onClick={() => void onChangeUpdateChannel('stable')}
                    >
                      Stable
                    </button>
                    <button
                      className={updateChannel === 'beta' ? 'active': ''}
                      style={{ height: 22, fontSize: 10.5 }}
                      onClick={() => void onChangeUpdateChannel('beta')}
                    >
                      Beta
                    </button>
                  </div>
                </div>
                <div style={{ display: 'flex', gap: 6 }}>
                  <button className="btn btn-sm" style={{ flex: 1, height: 26, fontSize: 11 }} disabled={checkingUpdate} onClick={() => void onCheckUpdatesNow()}>
                    <RefreshCw size={11} />
                    <span>{checkingUpdate ? 'Checking...': 'Check Now'}</span>
                  </button>
                  <button
                    className={`btn btn-sm ${updateInfo?.update_available ? 'btn-soft': ''}`}
                    style={{ height: 26, fontSize: 11 }}
                    onClick={onOpenUpdates}
                    title="Inspect release notes & Minisign verification details"
                  >
                    <ArrowUpCircle size={11} />
                    <span>{updateInfo?.update_available ? `v${updateInfo.latest_version}`: 'Update Details'}</span>
                  </button>
                </div>
              </div>
            </div>

            {/* Bottom Row: 5-col DPAPI Vault Form + 7-col 2x2 Live Provider Connection Bento */}
            <div className="bento-grid-12">
              {/* Left (col-span-5): Add / Update DPAPI Key Card */}
              <div className="bento-tile bento-col-5" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 11 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                      <KeyRound size={15} color="var(--accent)" />
                      <span style={{ fontWeight: 600, fontSize: 14 }}>Encrypted API Key Vault</span>
                    </div>
                    <span className="badge badge-ok" style={{ fontSize: 10 }}>
                      <ShieldCheck size={11} /> Zero Key Exposure
                    </span>
                  </div>

                  <p style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.48 }}>
                    Store optional AI API keys encrypted per Windows user. Keys never enter build logs or exported mobile apps.
                  </p>

                  <form onSubmit={(e) => void handleSaveSecret(e)} style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
                    <div>
                      <label className="field-label" htmlFor="dpapi-provider-select">AI Provider</label>
                      <StudioSelect
                        id="dpapi-provider-select"
                        ariaLabel="AI Provider"
                        value={secretProvider}
                        onChange={setSecretProvider}
                        options={[
                          { value: 'gemini', label: 'Google Gemini API Key' },
                          { value: 'openai', label: 'OpenAI API Key' },
                          { value: 'anthropic', label: 'Anthropic Claude API Key' },
                          { value: 'ollama_url', label: 'Local Ollama Base URL' }
                        ]}
                      />
                    </div>
                    <div>
                      <label className="field-label" htmlFor="dpapi-secret-input">
                        {secretProvider === 'ollama_url' ? 'Local Endpoint URL' : 'API Key'}
                      </label>
                      <input
                        id="dpapi-secret-input"
                        className="input"
                        type={secretProvider === 'ollama_url' ? 'text' : 'password'}
                        placeholder={
                          secretProvider === 'ollama_url'
                            ? 'http://127.0.0.1:11434'
                            : 'Paste API key (encrypted locally on Windows)...'
                        }
                        value={secretValue}
                        onChange={(e) => setSecretValue(e.target.value)}
                      />
                    </div>
                    <button className="btn btn-primary" type="submit" disabled={!secretValue.trim()} style={{ width: '100%' }}>
                      <Lock size={12} />
                      <span>Save Key</span>
                    </button>
                  </form>
                </div>

                <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingTop: 10, borderTop: '1px solid var(--glass-border)' }}>
                  Stored locally · Windows-encrypted per user (<code>secrets.dpapi</code>)
                </div>
              </div>

              {/* Right (col-span-7): 2x2 Live Provider Connection Bento */}
              <div className="bento-tile bento-col-7">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 14 }}>Live Provider Connections</div>
                    <div style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                      Verify your cloud AI keys or local zero-cost Ollama models directly from the background service.
                    </div>
                  </div>
                  <span className="badge" style={{ fontSize: 10.5 }}>
                    {orderedProviders.filter((p) => p.configured).length} / 4 Saved
                  </span>
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, flex: 1 }}>
                  {orderedProviders.map((p) => {
                    const tRes = testResults[p.provider];
                    const meta =
                      p.provider === 'gemini'
                        ? { label: 'Google Gemini', sub: 'gemini-2.5-flash · Fast visual planning' }
: p.provider === 'openai'
                          ? { label: 'OpenAI', sub: 'gpt-4o-mini · Structured schema edits' }
: p.provider === 'anthropic'
                            ? { label: 'Anthropic Claude', sub: 'claude-3.7-sonnet · Layout & copy' }
: { label: 'Local Ollama', sub: '100% offline local LLM (127.0.0.1)' };
                    return (
                      <div key={p.provider} className="bento-subtile" style={{ justifyContent: 'space-between', padding: '12px 13px' }}>
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                            <span style={{ fontWeight: 600, fontSize: 12.5 }}>{meta.label}</span>
                            <span className={`badge ${p.configured ? 'badge-ok': ''}`} style={{ fontSize: 10 }}>
                              {p.configured ? p.masked: p.provider === 'ollama_url' ? 'default local': 'not set'}
                            </span>
                          </div>
                          <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>{meta.sub}</div>
                          {tRes && (
                            <div style={{ fontSize: 10.5, color: tRes.ok ? 'var(--ok)': 'var(--warn)', marginTop: 2 }}>
                              {tRes.message}
                            </div>
)}
                        </div>
                        <div style={{ display: 'flex', gap: 6, marginTop: 4 }}>
                          <button
                            className="btn btn-sm"
                            style={{ height: 26, fontSize: 11, flex: 1 }}
                            disabled={testingProvider === p.provider}
                            onClick={() => void handleTestProvider(p.provider)}
                          >
                            <Zap size={11} />
                            <span>{testingProvider === p.provider ? 'Testing...': 'Test Connection'}</span>
                          </button>
                          {p.configured && (
                            <button
                              className="btn btn-ghost btn-sm"
                              style={{ height: 26, fontSize: 11, color: 'var(--danger)' }}
                              onClick={() => void handleDeleteSecret(p.provider)}
                              title={`Clear ${meta.label}`}
                            >
                              Clear
                            </button>
)}
                        </div>
                      </div>
);
                  })}
                </div>
              </div>
            </div>
          </section>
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
              This will permanently remove <strong style={{ color: 'var(--text)' }}>{deleteTarget.name}</strong>{' '}
              (<code className="mono">{deleteTarget.slug}</code>), all {deleteTarget.screens} screen files, and{' '}
              {deleteSnapshotCount === null
                ? 'its saved snapshots'
: `${deleteSnapshotCount} saved ${deleteSnapshotCount === 1 ? 'snapshot': 'snapshots'}`}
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
                  <span>This app is AI-Locked</span>
                </div>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>
                  Type <code className="mono" style={{ color: 'var(--text)' }}>{deleteTarget.slug}</code> below to confirm deletion.
                </div>
                <input
                  className="input"
                  aria-label="Confirm app slug to delete"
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
    </main>
);
};
