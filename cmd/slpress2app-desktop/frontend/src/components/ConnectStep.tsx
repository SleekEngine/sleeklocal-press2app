import React, { useEffect, useMemo, useState } from 'react';
import {
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
  Download,
  Globe,
  Info,
  Loader2,
  PackageCheck,
  Plug,
  RefreshCw,
  Rocket,
  ShieldCheck,
  Sparkles,
  Stethoscope,
  XCircle
} from 'lucide-react';
import type { AppProject, DiagnosisResult, LocalPressDiscoveryResult, LocalPressSite, PreviewData } from '../types';
import { desktopAPI } from '../api/bridge';
import { applyAppRename, isRawHostAppName } from '../utils/projectNaming';
import {
  analyzeLocalToLiveMigration,
  applyLocalToLiveMigration,
  isLiveHttpsUrl,
  isLocalOriginUrl
} from '../utils/siteMigration';
import { CopyButton } from './StudioControls';
import type { PublishTab } from './PublishStep';

interface ConnectStepProps {
  project: AppProject;
  localPress: LocalPressDiscoveryResult;
  previewData?: PreviewData;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onRefreshPreviewData: (url: string, starterKit: string) => Promise<void>;
  onRefreshLocalPress?: () => Promise<void>;
  onGoDesign: () => void;
  onGoPublish: (tab?: PublishTab) => void;
  notify: (msg: string) => void;
}

const IPV4_RE = /^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}$/;
const DOMAIN_LABEL_RE = /^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$/i;

function validateConnectUrl(rawInput: string): { normalized?: string; error?: string } {
  const s = rawInput.trim();
  if (!s) {
    return { error: 'Enter a WordPress website address (e.g. https://mystore.com).' };
  }
  if (/\s/.test(s)) {
    return { error: 'Website addresses cannot contain spaces.' };
  }
  if (/(?:ck|cs)_[a-f0-9]{16,}/i.test(s)) {
    return { error: 'Do not paste WooCommerce admin API keys. Enter only your website URL.' };
  }
  let candidate = s;
  if (s.includes('://')) {
    if (!/^https?:\/\//i.test(s)) {
      return { error: 'Only http:// and https:// website addresses are supported.' };
    }
  } else {
    const firstSlash = s.indexOf('/');
    const authority = firstSlash >= 0 ? s.slice(0, firstSlash) : s;
    const colonIdx = authority.indexOf(':');
    if (colonIdx >= 0 && !/^\d{1,5}$/.test(authority.slice(colonIdx + 1))) {
      return { error: 'Only http:// and https:// website addresses are supported.' };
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
    const isLocal = host === 'localhost' || IPV4_RE.test(host);
    if (!isLocal) {
      const labels = host.split('.');
      if (labels.length < 2 || labels.some((l) => !DOMAIN_LABEL_RE.test(l)) || labels[labels.length - 1].length < 2) {
        return { error: `"${s}" is not a valid website address. Enter a domain like https://mystore.com.` };
      }
    }
    parsed.search = '';
    parsed.hash = '';
    return { normalized: parsed.toString().replace(/\/+$/, '') };
  } catch {
    return { error: `"${s}" is not a valid website address. Enter an http:// or https:// URL.` };
  }
}

function cleanDoctorCopy(text?: string): string {
  if (!text) return '';
  return text
    .replace(/`([^`]+)`/g, '$1')
    .replace(/3\.\s*Publish\s*->\s*Bridge Plugin/gi, '3. Publish → 4. WordPress Plugin & Updates')
    .trim();
}

export const ConnectStep: React.FC<ConnectStepProps> = ({
  project,
  localPress,
  previewData,
  onUpdateProject,
  onRefreshPreviewData,
  onRefreshLocalPress,
  onGoDesign,
  onGoPublish,
  notify
}) => {
  const [selectedMode, setSelectedMode] = useState<'press_local' | 'wp_live' | 'sample'>(
    project.source.mode === 'press_local'
      ? 'press_local'
      : project.source.mode === 'wp_live'
        ? 'wp_live'
        : 'sample'
  );
  const [urlInput, setUrlInput] = useState(project.source.wp_url || '');
  const [diagnosing, setDiagnosing] = useState(false);
  const [connectingLive, setConnectingLive] = useState(false);
  const [connectingPressSlug, setConnectingPressSlug] = useState<string | null>(null);
  const [diag, setDiag] = useState<DiagnosisResult | null>(null);
  const [diagErr, setDiagErr] = useState('');
  const [urlFormatErr, setUrlFormatErr] = useState('');
  const [installingBridge, setInstallingBridge] = useState(false);
  const [showProHint, setShowProHint] = useState(false);
  const [offlineSlugs, setOfflineSlugs] = useState<Record<string, boolean>>({});
  const [bridgeFilesInstalledSlugs, setBridgeFilesInstalledSlugs] = useState<Record<string, boolean>>({});
  const [applyingSiteContent, setApplyingSiteContent] = useState(false);
  const [goLiveResultNote, setGoLiveResultNote] = useState('');

  const currentLocalUrl = useMemo(() => {
    if (project.source.mode === 'press_local' || isLocalOriginUrl(project.source.wp_url)) {
      return (project.source.wp_url || '').trim();
    }
    return '';
  }, [project.source.mode, project.source.wp_url]);

  const validatedCandidateLive = useMemo(() => {
    const raw = (diag?.normalized_url || urlInput).trim();
    if (!raw) return '';
    const chk = validateConnectUrl(raw);
    if (chk.error || !chk.normalized) return '';
    return isLiveHttpsUrl(chk.normalized) ? chk.normalized : '';
  }, [diag?.normalized_url, urlInput]);

  const goLivePreview = useMemo(() => {
    if (!currentLocalUrl || !validatedCandidateLive) return null;
    return analyzeLocalToLiveMigration(project, currentLocalUrl, validatedCandidateLive);
  }, [currentLocalUrl, project, validatedCandidateLive]);

  useEffect(() => {
    if (onRefreshLocalPress && (!localPress.installed || localPress.sites.length === 0)) {
      void onRefreshLocalPress();
    }
  }, [localPress.installed, localPress.sites.length, onRefreshLocalPress]);

  const isConnectedMode = project.source.mode !== 'sample' && Boolean(project.source.wp_url);
  const connectionFailed = Boolean(diagErr) || Boolean(diag && !diag.healthy);
  const isCommerceStarter = [
    'modern-shop',
    'boutique-fashion',
    'grocery-quick-add',
    'restaurant-cafe',
    'electronics-megastore'
  ].includes(project.starter_kit);
  const wooReady = !connectionFailed && Boolean(
    diag
      ? diag.woo_store_api_ready
      : project.source.woo_store_api_ready || (previewData?.live && previewData.products.length > 0)
  );
  const isCommerceContext = wooReady || (!isConnectedMode && isCommerceStarter);
  const discoveredCounts = {
    products: connectionFailed ? 0 : diag?.healthy ? (diag.products_count ?? 0) : (previewData?.live ? previewData.products.length : 0),
    categories: connectionFailed ? 0 : diag?.healthy ? (diag.categories_count ?? 0) : (previewData?.live ? previewData.categories.length : 0),
    posts: connectionFailed ? 0 : diag?.healthy ? (diag.posts_count ?? 0) : (previewData?.live ? previewData.posts.length : 0),
    media: connectionFailed ? 0 : diag?.healthy ? (diag.media_count ?? 0) : (previewData?.live ? (previewData.media_count ?? 0) : 0)
  };
  const totalDiscoveredItems =
    discoveredCounts.products + discoveredCounts.categories + discoveredCounts.posts + discoveredCounts.media;
  const hasLiveCounts =
    !connectionFailed &&
    (Boolean(diag?.healthy) || Boolean(isConnectedMode && previewData?.live && totalDiscoveredItems > 0));
  const canApplyWebsiteContent =
    !applyingSiteContent &&
    !connectionFailed &&
    (Boolean(diag?.healthy) || Boolean(isConnectedMode && previewData?.live && totalDiscoveredItems > 0));

  const useMyWebsiteContent = async () => {
    const target = (diag?.normalized_url || urlInput || project.source.wp_url || '').trim();
    if (!target) return;
    setApplyingSiteContent(true);
    try {
      const pressMatch = localPress.sites.find(
        (s) => s.url.replace(/\/+$/, '').toLowerCase() === target.replace(/\/+$/, '').toLowerCase()
      );
      let updated: AppProject = {
        ...project,
        source: {
          ...project.source,
          mode: pressMatch ? 'press_local' : 'wp_live',
          wp_url: target,
          press_slug: pressMatch?.slug || (project.source.mode === 'press_local' ? project.source.press_slug : ''),
          site_name: diag?.site_name || pressMatch?.name || project.source.site_name || project.name,
          woo_store_api_ready: Boolean(
            diag
              ? diag.woo_store_api_ready
              : pressMatch?.has_woocommerce ||
                (previewData?.live && previewData.products.length > 0) ||
                project.source.woo_store_api_ready
          ),
          bridge_plugin_ready: Boolean(diag ? diag.bridge_plugin_ready : project.source.bridge_plugin_ready),
          bridge_version: diag?.bridge_version || project.source.bridge_version || '',
          discovered_plugins: diag?.discovered_plugins
            ? diag.discovered_plugins.map((p) => p.name)
            : project.source.discovered_plugins || []
        }
      };
      if (updated.source.site_name && isRawHostAppName(updated.name) && !isRawHostAppName(updated.source.site_name)) {
        updated = applyAppRename(updated, updated.source.site_name);
      }
      onUpdateProject(updated, `Synced live content from ${updated.source.site_name || target}`);
      await onRefreshPreviewData(target, updated.starter_kit);
      notify(`Loaded your live WordPress content while keeping your layout & theme.`);
      onGoDesign();
    } finally {
      setApplyingSiteContent(false);
    }
  };

  const activeTargetNorm = (urlInput || project.source.wp_url || '').trim().replace(/\/+$/, '').toLowerCase();
  const matchedPressSite = localPress.sites.find(
    (s) =>
      (activeTargetNorm && s.url.replace(/\/+$/, '').toLowerCase() === activeTargetNorm) ||
      (!activeTargetNorm && project.source.press_slug && s.slug === project.source.press_slug)
  );
  const bridgeReady = !connectionFailed && Boolean(diag ? diag.bridge_plugin_ready : project.source.bridge_plugin_ready);
  const bridgeVersion = diag?.bridge_version || project.source.bridge_version || '1.0.0';
  const bridgeFilesPresent =
    !connectionFailed &&
    !bridgeReady &&
    Boolean(
      diag?.bridge_files_present ||
        matchedPressSite?.has_bridge_plugin ||
        (matchedPressSite && bridgeFilesInstalledSlugs[matchedPressSite.slug])
    );

  const handleInstallBridgeLocal = async (slug: string) => {
    setInstallingBridge(true);
    try {
      const res = await desktopAPI.installBridgeToLocalPress(slug);
      setBridgeFilesInstalledSlugs((prev) => ({ ...prev, [slug]: true }));
      if (onRefreshLocalPress) {
        await onRefreshLocalPress();
      }
      const siteLabel = localPress.sites.find((s) => s.slug === slug)?.name || slug;
      notify(`Companion Plugin installed (v${res.version}) on ${siteLabel}. Activate it in WordPress Admin → Plugins, then click Test Connection.`);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not install the Companion Plugin.');
    } finally {
      setInstallingBridge(false);
    }
  };

  const runDoctor = async (target?: string, baseProject?: AppProject) => {
    const rawU = (target ?? urlInput).trim();
    if (!rawU) return;
    const checked = validateConnectUrl(rawU);
    if (checked.error || !checked.normalized) {
      setDiag(null);
      setDiagErr('');
      setUrlFormatErr(checked.error || 'Enter a valid http:// or https:// website address.');
      return;
    }
    const u = checked.normalized;
    setDiagnosing(true);
    setDiagErr('');
    setUrlFormatErr('');
    const currentProj = baseProject || project;
    const normTarget = u.replace(/\/+$/, '').toLowerCase();
    const pressMatch = localPress.sites.find(
      (s) =>
        s.url.replace(/\/+$/, '').toLowerCase() === normTarget ||
        (currentProj.source.press_slug && s.slug === currentProj.source.press_slug && target === s.url)
    );
    try {
      const res = await desktopAPI.diagnoseWordPress(u);
      setDiag(res);
      if (res.healthy) {
        if (pressMatch) {
          setOfflineSlugs((prev) => ({ ...prev, [pressMatch.slug]: false }));
        }
        let nextProj: AppProject = {
          ...currentProj,
          source: {
            ...currentProj.source,
            wp_url: res.normalized_url || u,
            site_name: res.site_name || currentProj.source.site_name,
            woo_store_api_ready: Boolean(res.woo_store_api_ready),
            bridge_plugin_ready: Boolean(res.bridge_plugin_ready),
            bridge_version: res.bridge_version || (res.bridge_plugin_ready ? '1.0.0' : ''),
            discovered_plugins: (res.discovered_plugins || []).map((p) => p.name)
          }
        };
        if (res.site_name && isRawHostAppName(nextProj.name) && !isRawHostAppName(res.site_name)) {
          nextProj = applyAppRename(nextProj, res.site_name);
        }
        onUpdateProject(nextProj, `Verified ${res.site_name || u}`);
        notify(`Connection Check passed for ${res.site_name} (${res.latency_ms} ms).`);
      } else if (pressMatch) {
        setOfflineSlugs((prev) => ({ ...prev, [pressMatch.slug]: true }));
      }
    } catch (err) {
      setDiag(null);
      setDiagErr(err instanceof Error ? err.message : 'Connection check failed.');
      if (pressMatch) {
        setOfflineSlugs((prev) => ({ ...prev, [pressMatch.slug]: true }));
      }
    } finally {
      setDiagnosing(false);
    }
  };

  const connectPressSite = async (site: LocalPressSite) => {
    setConnectingPressSlug(site.slug);
    setSelectedMode('press_local');
    setUrlInput(site.url);
    setGoLiveResultNote('');
    try {
      let updated: AppProject = {
        ...project,
        source: {
          ...project.source,
          mode: 'press_local',
          wp_url: site.url,
          press_slug: site.slug,
          site_name: site.name,
          woo_store_api_ready: site.has_woocommerce
        }
      };
      if (site.name && isRawHostAppName(updated.name) && !isRawHostAppName(site.name)) {
        updated = applyAppRename(updated, site.name);
      }
      onUpdateProject(updated, `Connected local Press site ${site.slug}`);
      await onRefreshPreviewData(site.url, updated.starter_kit);
      await runDoctor(site.url, updated);
    } finally {
      setConnectingPressSlug(null);
    }
  };

  const applyLiveURL = async (runGoLiveMigration = false) => {
    const rawTarget = diag?.normalized_url || urlInput.trim();
    if (!rawTarget) return;
    const checked = validateConnectUrl(rawTarget);
    if (checked.error || !checked.normalized) {
      setDiag(null);
      setDiagErr('');
      setUrlFormatErr(checked.error || 'Enter a valid http:// or https:// website address.');
      return;
    }
    const target = checked.normalized;
    setConnectingLive(true);
    setDiagErr('');
    setUrlFormatErr('');
    setSelectedMode('wp_live');
    try {
      const sameExistingUrl =
        (project.source.wp_url || '').replace(/\/+$/, '').toLowerCase() === target.replace(/\/+$/, '').toLowerCase();
      let baseProject = project;
      let migrationSummary = '';
      if (runGoLiveMigration && currentLocalUrl && isLiveHttpsUrl(target)) {
        const migrated = applyLocalToLiveMigration(project, currentLocalUrl, target);
        baseProject = migrated.updated;
        const parts: string[] = [];
        if (migrated.replacedUrlCount > 0) {
          parts.push(`updated ${migrated.replacedUrlCount} local URL${migrated.replacedUrlCount === 1 ? '' : 's'}`);
        }
        if (migrated.updatedBundleId) {
          parts.push(`set App ID to ${migrated.updatedBundleId}`);
        }
        migrationSummary =
          parts.length > 0
            ? `Switched live (${parts.join(' & ')}) while keeping 100% of your design.`
            : `Switched to ${target} while keeping 100% of your design.`;
      }
      let updated: AppProject = {
        ...baseProject,
        source: {
          mode: 'wp_live',
          wp_url: target,
          press_slug: '',
          site_name: diag?.site_name || (sameExistingUrl ? baseProject.source.site_name : '') || baseProject.name,
          woo_store_api_ready: diag ? Boolean(diag.woo_store_api_ready) : sameExistingUrl ? Boolean(baseProject.source.woo_store_api_ready) : false,
          bridge_plugin_ready: diag ? Boolean(diag.bridge_plugin_ready) : sameExistingUrl ? Boolean(baseProject.source.bridge_plugin_ready) : false,
          bridge_version: diag
            ? diag.bridge_version || (diag.bridge_plugin_ready ? '1.0.0' : '')
            : sameExistingUrl
              ? baseProject.source.bridge_version || ''
              : '',
          discovered_plugins: diag
            ? (diag.discovered_plugins || []).map((p) => p.name)
            : sameExistingUrl
              ? baseProject.source.discovered_plugins || []
              : []
        }
      };
      if (diag?.site_name && isRawHostAppName(updated.name) && !isRawHostAppName(diag.site_name)) {
        updated = applyAppRename(updated, diag.site_name);
      }
      onUpdateProject(updated, runGoLiveMigration ? `Migrated live to ${target}` : `Connected ${target}`);
      await onRefreshPreviewData(target, updated.starter_kit);
      if (!diag) {
        await runDoctor(target, updated);
      }
      if (migrationSummary) {
        setGoLiveResultNote(migrationSummary);
        notify(migrationSummary);
      } else {
        notify(`Synced live data source: ${target}`);
      }
    } finally {
      setConnectingLive(false);
    }
  };

  const useOfflineSample = async () => {
    setSelectedMode('sample');
    const isCommerce = [
      'modern-shop',
      'boutique-fashion',
      'grocery-quick-add',
      'restaurant-cafe',
      'electronics-megastore'
    ].includes(project.starter_kit);
    const updated: AppProject = {
      ...project,
      source: {
        mode: 'sample',
        wp_url: '',
        site_name: project.name,
        woo_store_api_ready: isCommerce,
        bridge_plugin_ready: false,
        bridge_version: '',
        discovered_plugins: []
      }
    };
    onUpdateProject(updated, 'Switched to Offline Sample Data');
    await onRefreshPreviewData('', updated.starter_kit);
    notify('Switched to offline sample data.');
  };

  const discoveredList = (() => {
    if (diagErr || (diag && !diag.healthy)) {
      return [];
    }
    if (diag && diag.healthy) {
      if (diag.discovered_plugins && diag.discovered_plugins.length > 0) {
        return diag.discovered_plugins.map((p) => ({ name: p.name, detail: p.native_fit || p.namespace }));
      }
      return diag.wordpress_rest_ready
        ? [{ name: 'WordPress Posts & Pages', detail: 'Connected' }]
        : [];
    }
    if ((project.source.discovered_plugins || []).length > 0) {
      return (project.source.discovered_plugins || []).map((name) => ({ name, detail: 'Connected' }));
    }
    if (project.source.mode === 'sample') {
      return [
        { name: 'Sample Store Catalog', detail: 'Built-in offline preview' },
        { name: 'Sample Blog & Posts', detail: 'Built-in offline preview' },
        { name: 'Media & Categories', detail: 'Cached offline automatically' }
      ];
    }
    if (previewData?.live) {
      const liveCaps: Array<{ name: string; detail: string }> = [
        { name: 'WordPress Posts & Pages', detail: 'Connected' }
      ];
      if (wooReady) {
        liveCaps.push({ name: 'WooCommerce Products & Cart', detail: 'Connected' });
      }
      if (bridgeReady) {
        liveCaps.push({ name: 'WordPress Companion Plugin', detail: `v${bridgeVersion} active` });
      }
      return liveCaps;
    }
    return [];
  })();

  return (
    <div style={{ flex: 1, overflowY: 'auto', padding: '18px 28px 40px', position: 'relative', zIndex: 2 }}>
      <div className="bento-page">
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12 }}>
          <div>
            <h1 style={{ fontSize: 20, fontWeight: 700, letterSpacing: '-0.025em' }}>Connect Your WordPress Site</h1>
            <p style={{ fontSize: 12.5, color: 'var(--text-muted)', marginTop: 2 }}>
              Choose how your mobile app loads your WordPress products, posts, and customer accounts — safely without ever storing admin passwords.
            </p>
          </div>
          <button className="btn btn-primary" onClick={onGoDesign}>
            <span>Continue to Design</span>
            <ArrowRight size={13} />
          </button>
        </div>

        {/* 12-Column Flagship Bento Hub: 7-col Connection Modes + 5-col Live Site Health & Bridge Bento */}
        <div className="bento-grid-12" style={{ alignItems: 'start' }}>
          {/* Left (col-span-7): 3-Option Selectable Bento Stack */}
          <div className="bento-col-7" style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            {/* Radio Card 1: Local SleekLocal Press Sites */}
            <section
              className={`radio-card ${selectedMode === 'press_local' ? 'selected' : ''}`}
              role="radio"
              aria-checked={selectedMode === 'press_local'}
              tabIndex={0}
              onClick={() => setSelectedMode('press_local')}
              onKeyDown={(e) => {
                if (e.target !== e.currentTarget) return;
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  setSelectedMode('press_local');
                }
              }}
              style={{ cursor: 'pointer' }}
            >
              <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
                <div className="radio-dot" style={{ marginTop: 2 }}>
                  {selectedMode === 'press_local' && <div className="radio-dot-inner" />}
                </div>
                <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 9 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                      <PackageCheck size={15} color="var(--text-muted)" />
                      <span style={{ fontWeight: 600, fontSize: 13.5 }}>My Local WordPress Sites (SleekLocal Press)</span>
                    </div>
                    <span className="badge">{localPress.sites.length} detected</span>
                  </div>
                  {localPress.sites.length > 0 ? (
                    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 7 }} onClick={(e) => e.stopPropagation()}>
                      {localPress.sites.map((site) => {
                        const active = project.source.press_slug === site.slug && project.source.mode === 'press_local';
                        const isOffline = Boolean(offlineSlugs[site.slug]);
                        const isRunning = Boolean(site.running) && !isOffline;
                        const hasBridgeFiles = Boolean(site.has_bridge_plugin || bridgeFilesInstalledSlugs[site.slug]);
                        const isConnectingThis = connectingPressSlug === site.slug;
                        return (
                          <button
                            key={site.slug}
                            type="button"
                            className={`btn btn-sm ${active ? 'btn-soft' : ''}`}
                            disabled={Boolean(connectingPressSlug) || diagnosing}
                            onClick={() => void connectPressSite(site)}
                            title={
                              isOffline
                                ? `${site.url} · Offline — Start in SleekLocal Press first`
                                : !isRunning
                                  ? `${site.url} · Stopped — Start in SleekLocal Press first`
                                  : hasBridgeFiles
                                    ? `${site.url} · Running · Companion Plugin files present`
                                    : `${site.url} · Running`
                            }
                          >
                            {isConnectingThis ? (
                              <Loader2 size={11} className="spin" />
                            ) : (
                              <span
                                className="status-dot"
                                style={
                                  isOffline
                                    ? { background: 'var(--danger)', boxShadow: 'none' }
                                    : !isRunning
                                      ? { background: '#94a3b8', boxShadow: 'none' }
                                      : undefined
                                }
                              />
                            )}
                            <span>{site.name || site.domain || site.slug}</span>
                            {isOffline ? (
                              <span style={{ fontSize: 10, color: 'var(--danger)' }}>· Offline</span>
                            ) : !isRunning ? (
                              <span style={{ fontSize: 10, color: 'var(--text-soft)' }}>· Stopped</span>
                            ) : null}
                            {site.has_woocommerce && (
                              <span style={{ fontSize: 10, color: 'var(--accent-text)', fontWeight: 600 }}>WooCommerce</span>
                            )}
                          </button>
                        );
                      })}
                    </div>
                  ) : (
                    <p style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                      {localPress.installed
                        ? 'SleekLocal Press is installed — create a local WordPress site there to pair offline in 1 click.'
                        : 'Install SleekLocal Press to pair local WordPress & WooCommerce sites offline.'}
                    </p>
                  )}
                  {localPress.sites.length > 0 && project.source.press_slug && (
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }} onClick={(e) => e.stopPropagation()}>
                      <button
                        className="btn btn-sm"
                        disabled={installingBridge}
                        onClick={() => void handleInstallBridgeLocal(project.source.press_slug || '')}
                      >
                        <Download size={12} />
                        <span>
                          {installingBridge
                            ? 'Installing Plugin...'
                            : bridgeReady || bridgeFilesPresent
                              ? `Update Companion Plugin (${matchedPressSite?.name || project.source.site_name || project.source.press_slug})`
                              : `1-Click Install Plugin to ${matchedPressSite?.name || project.source.site_name || project.source.press_slug}`}
                        </span>
                      </button>
                      {bridgeReady && (
                        <span className="badge badge-ok" style={{ fontSize: 10 }}>
                          Active v{bridgeVersion}
                        </span>
                      )}
                      {bridgeFilesPresent && (
                        <span className="badge badge-warn" style={{ fontSize: 10 }}>
                          Plugin Installed — Activate in WordPress Admin
                        </span>
                      )}
                    </div>
                  )}
                </div>
              </div>
            </section>

            {/* Radio Card 2: Live WordPress / WooCommerce URL + Inline Connection Doctor */}
            <section
              className={`radio-card ${selectedMode === 'wp_live' ? 'selected' : ''}`}
              role="radio"
              aria-checked={selectedMode === 'wp_live'}
              tabIndex={0}
              onClick={() => setSelectedMode('wp_live')}
              onKeyDown={(e) => {
                if (e.target !== e.currentTarget) return;
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  setSelectedMode('wp_live');
                }
              }}
            >
              <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
                <div className="radio-dot" style={{ marginTop: 2 }}>
                  {selectedMode === 'wp_live' && <div className="radio-dot-inner" />}
                </div>
                <div style={{ flex: 1, display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                      <Globe size={15} color="var(--text-muted)" />
                      <span style={{ fontWeight: 600, fontSize: 13.5 }}>Live WordPress or WooCommerce Website</span>
                    </div>
                    <span className="badge badge-accent" style={{ fontSize: 10 }}>Automatic Check</span>
                  </div>

                  <form
                    style={{ display: 'flex', gap: 8 }}
                    onClick={(e) => e.stopPropagation()}
                    onSubmit={(e) => {
                      e.preventDefault();
                      if (!urlInput.trim() || diagnosing || connectingLive) return;
                      void runDoctor();
                    }}
                  >
                    <input
                      className="input"
                      aria-label="Live WordPress or WooCommerce Website URL"
                      placeholder="https://yourstore.com"
                      value={urlInput}
                      onChange={(e) => {
                        setSelectedMode('wp_live');
                        setUrlInput(e.target.value);
                        setDiag(null);
                        setDiagErr('');
                        setUrlFormatErr('');
                        setGoLiveResultNote('');
                      }}
                    />
                    <button
                      type="submit"
                      className="btn"
                      disabled={diagnosing || connectingLive || !urlInput.trim()}
                    >
                      {diagnosing ? <Loader2 size={13} className="spin" /> : <Stethoscope size={13} />}
                      <span>{diagnosing ? 'Testing...' : 'Test Connection'}</span>
                    </button>
                    <button
                      type="button"
                      className="btn btn-soft"
                      onClick={() => void applyLiveURL(Boolean(goLivePreview))}
                      disabled={diagnosing || connectingLive || !urlInput.trim()}
                    >
                      {connectingLive ? <Loader2 size={12} className="spin" /> : null}
                      <span>{connectingLive ? 'Connecting...' : 'Connect'}</span>
                    </button>
                  </form>

                  {/* 1-Click Local SL Press -> Live Website "Go Live" Migration Helper */}
                  {goLivePreview && (
                    <div
                      onClick={(e) => e.stopPropagation()}
                      style={{
                        padding: '11px 12px',
                        borderRadius: 11,
                        background: 'var(--accent-soft)',
                        border: '1px solid var(--accent-ring)',
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 8
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 12, fontWeight: 700, color: 'var(--text)' }}>
                          <Rocket size={13} color="var(--accent)" />
                          <span>Going Live from Local Site</span>
                        </span>
                        <span className="badge badge-ok" style={{ fontSize: 9.8 }}>100% Design Preserved</span>
                      </div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                        Switching from <code className="mono">{goLivePreview.oldOrigin}</code> to{' '}
                        <code className="mono">{goLivePreview.newOrigin}</code> keeps every page, theme color, and section intact.
                        {goLivePreview.matchingUrlCount > 0 && (
                          <>
                            {' '}Will automatically update <strong>{goLivePreview.matchingUrlCount}</strong> local image/link/legal URL
                            {goLivePreview.matchingUrlCount === 1 ? '' : 's'}.
                          </>
                        )}
                        {goLivePreview.shouldUpgradeBundleId && (
                          <>
                            {' '}Will upgrade Unique App ID to <code className="mono">{goLivePreview.suggestedBundleId}</code>.
                          </>
                        )}
                      </div>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                        <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                          Tip: After going live, you can also auto-detect your live Legal pages in <strong>Legal &amp; Policies</strong>.
                        </span>
                        <button
                          type="button"
                          className="btn btn-primary btn-sm"
                          disabled={connectingLive || diagnosing}
                          onClick={() => void applyLiveURL(true)}
                        >
                          {connectingLive ? <Loader2 size={11} className="spin" /> : <Rocket size={11} />}
                          <span>Switch to Live &amp; Update URLs</span>
                        </button>
                      </div>
                    </div>
                  )}

                  {goLiveResultNote && (
                    <div
                      style={{
                        padding: '8px 11px',
                        borderRadius: 9,
                        background: 'rgba(5, 150, 105, 0.1)',
                        border: '1px solid rgba(5, 150, 105, 0.28)',
                        color: 'var(--ok-text)',
                        fontSize: 11.5,
                        display: 'flex',
                        alignItems: 'center',
                        gap: 7
                      }}
                    >
                      <CheckCircle2 size={13} color="#059669" style={{ flexShrink: 0 }} />
                      <span>{goLiveResultNote}</span>
                    </div>
                  )}

                  {urlFormatErr && (
                    <div
                      role="alert"
                      style={{
                        padding: '9px 12px',
                        borderRadius: 10,
                        background: 'var(--danger-soft)',
                        border: '1px solid rgba(220, 38, 38, 0.24)',
                        color: 'var(--danger)',
                        fontSize: 12
                      }}
                    >
                      {urlFormatErr}
                    </div>
                  )}

                  {diagErr && (
                    <div
                      style={{
                        padding: '10px 12px',
                        borderRadius: 10,
                        background: 'var(--danger-soft)',
                        border: '1px solid rgba(220, 38, 38, 0.24)',
                        color: 'var(--danger)',
                        fontSize: 12,
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 8
                      }}
                    >
                      <div>{diagErr}</div>
                      <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                        <button
                          type="button"
                          className="btn btn-sm"
                          onClick={() => void runDoctor()}
                          disabled={diagnosing}
                        >
                          <RefreshCw size={11} />
                          <span>Retry Test</span>
                        </button>
                        <CopyButton
                          text={() =>
                            [
                              `Website: ${urlInput}`,
                              '1. Open your website in a browser to make sure it is online and not in Maintenance Mode.',
                              '2. In WordPress Admin → Settings → Permalinks, select "Post name" and click Save Changes.',
                              '3. If you use Cloudflare or a WordPress security plugin (Wordfence, Sucuri, Solid Security), allow your mobile app to read your site content.',
                              '4. Make sure your website uses a valid HTTPS security lock (SSL) (or connect a Local SleekLocal Press site for offline testing).',
                              '5. Install the free SleekLocal Press2App Companion Plugin from 3. Publish → 4. WordPress Plugin & Updates for customer login and live updates.'
                            ].join('\n')
                          }
                          label="Copy Fix Checklist"
                          className="btn btn-sm"
                          iconSize={11}
                          onCopied={() => notify('Copied WordPress connection fix checklist.')}
                          onError={() => notify('Could not copy checklist.')}
                        />
                        <button type="button" className="btn btn-sm" onClick={() => onGoPublish('ios')}>
                          <Download size={11} />
                          <span>Get Companion Plugin</span>
                        </button>
                      </div>
                    </div>
                  )}

                  {diag && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 10, paddingTop: 6, borderTop: '1px solid var(--glass-border)' }}>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: 6 }}>
                        <span style={{ fontWeight: 600, fontSize: 12.5 }}>
                          {diag.site_name || diag.normalized_url}{' '}
                          <span style={{ fontWeight: 400, color: 'var(--text-soft)' }}>({diag.latency_ms} ms)</span>
                        </span>
                        <span className={`badge ${diag.healthy ? 'badge-ok' : 'badge-danger'}`}>
                          {diag.healthy ? 'Healthy · Ready' : 'Action Required'}
                        </span>
                      </div>

                      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8 }}>
                        {diag.checks.map((chk) => (
                          <div
                            key={chk.id}
                            style={{
                              padding: '9px 11px',
                              borderRadius: 10,
                              border: '1px solid var(--recessed-border)',
                              background: 'var(--recessed-bg)',
                              display: 'flex',
                              gap: 8,
                              alignItems: 'flex-start'
                            }}
                          >
                            {chk.status === 'ok' && <CheckCircle2 size={14} color="var(--ok)" style={{ flexShrink: 0, marginTop: 1 }} />}
                            {chk.status === 'warn' && <AlertTriangle size={14} color="var(--warn)" style={{ flexShrink: 0, marginTop: 1 }} />}
                            {chk.status === 'error' && <XCircle size={14} color="var(--danger)" style={{ flexShrink: 0, marginTop: 1 }} />}
                            {chk.status === 'info' && <Info size={14} color="var(--text-soft)" style={{ flexShrink: 0, marginTop: 1 }} />}
                            <div style={{ flex: 1, minWidth: 0 }}>
                              <div style={{ fontWeight: 600, fontSize: 11.5 }}>{chk.label}</div>
                              <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>{cleanDoctorCopy(chk.summary)}</div>
                              {chk.fix_hint && (
                                <div style={{ fontSize: 10.5, color: 'var(--accent-text)', marginTop: 3 }}>Fix: {cleanDoctorCopy(chk.fix_hint)}</div>
                              )}
                              {(chk.status === 'warn' || chk.status === 'error') && (
                                <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap', marginTop: 6 }} onClick={(e) => e.stopPropagation()}>
                                  {/bridge/i.test(chk.id + chk.label) ? (
                                    project.source.press_slug ? (
                                      <button
                                        type="button"
                                        className="btn btn-sm"
                                        style={{ height: 22, fontSize: 10.5, padding: '0 8px' }}
                                        disabled={installingBridge}
                                        onClick={() => void handleInstallBridgeLocal(project.source.press_slug || '')}
                                      >
                                        <Download size={10} />
                                        <span>Install Companion Plugin</span>
                                      </button>
                                    ) : (
                                      <button
                                        type="button"
                                        className="btn btn-sm"
                                        style={{ height: 22, fontSize: 10.5, padding: '0 8px' }}
                                        onClick={() => onGoPublish('ios')}
                                      >
                                        <Download size={10} />
                                        <span>Install Companion Plugin</span>
                                      </button>
                                    )
                                  ) : (
                                    <CopyButton
                                      text={() =>
                                        `${chk.label}: ${cleanDoctorCopy(chk.summary)}\nFix: ${cleanDoctorCopy(chk.fix_hint) || 'Make sure your website is online and not blocked by a security plugin or firewall.'}`
                                      }
                                      label="Copy Fix"
                                      className="btn btn-sm"
                                      style={{ height: 22, fontSize: 10.5, padding: '0 8px' }}
                                      iconSize={10}
                                      onCopied={() => notify(`Copied fix steps for ${chk.label}.`)}
                                      onError={() => notify('Could not copy fix steps.')}
                                    />
                                  )}
                                </div>
                              )}
                            </div>
                          </div>
                        ))}
                      </div>
                    </div>
                  )}
                </div>
              </div>
            </section>

            {/* Radio Card 3: Offline Sample Data */}
            <section
              className={`radio-card ${selectedMode === 'sample' ? 'selected' : ''}`}
              role="radio"
              aria-checked={selectedMode === 'sample'}
              tabIndex={0}
              onClick={() => void useOfflineSample()}
              onKeyDown={(e) => {
                if (e.target !== e.currentTarget) return;
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault();
                  void useOfflineSample();
                }
              }}
              style={{ cursor: 'pointer' }}
            >
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12 }}>
                <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
                  <div className="radio-dot" style={{ marginTop: 2 }}>
                    {selectedMode === 'sample' && <div className="radio-dot-inner" />}
                  </div>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13.5 }}>Design Offline First (Sample Data &amp; Templates)</div>
                    <p style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>
                      Build your full app layout or create reusable starter templates offline — your entire design stays intact when you connect a real WordPress site later.
                    </p>
                  </div>
                </div>
                <span className={`badge ${project.source.mode === 'sample' ? 'badge-ok' : ''}`}>
                  {project.source.mode === 'sample' ? 'Active' : 'Select'}
                </span>
              </div>
            </section>

            {/* Subtle Collapsed Multi-Platform Note */}
            <div>
              <button
                className="btn btn-ghost btn-sm"
                onClick={() => setShowProHint((v) => !v)}
                style={{ color: 'var(--text-soft)', padding: '0 6px' }}
              >
                <Sparkles size={12} />
                <span>Using another store platform? See roadmap</span>
              </button>
              {showProHint && (
                <div className="glass-card" style={{ padding: 12, marginTop: 6, fontSize: 12, color: 'var(--text-muted)' }}>
                  <strong>SleekLocal Press2App</strong> is free and MIT open source for WordPress &amp; WooCommerce.
                  Multi-platform backends are planned for <strong>SleekEngine App Studio</strong>.
                </div>
              )}
            </div>
          </div>

          {/* Right (col-span-5): Live Connection Health, Bridge Status & Discovered APIs Bento Card */}
          <aside className="bento-tile bento-col-5" style={{ gap: 14 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <span className="micro-heading">WordPress Connection Status</span>
              <span
                className={`badge ${
                  connectionFailed
                    ? 'badge-danger'
                    : project.source.mode === 'sample'
                      ? ''
                      : diag
                        ? diag.healthy
                          ? 'badge-ok'
                          : 'badge-danger'
                        : previewData?.live
                          ? 'badge-ok'
                          : 'badge-warn'
                }`}
                style={{ fontSize: 10 }}
              >
                {connectionFailed
                  ? diagErr
                    ? 'Disconnected · Error'
                    : 'Site Unreachable'
                  : project.source.mode === 'sample'
                    ? 'Sample Preview'
                    : diag?.healthy
                      ? `Connected · ${diag.latency_ms} ms`
                      : previewData?.live
                        ? 'Connected WordPress Content'
                        : 'Not Verified Yet'}
              </span>
            </div>

            {/* Discovered Website Content Counts + 1-Click Use My Website Content */}
            {(hasLiveCounts || (isConnectedMode && !connectionFailed)) && (
              <div className="bento-subtile" style={{ gap: 10 }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <span className="micro-heading" style={{ fontSize: 9.5 }}>Discovered Website Content</span>
                  <span className={`badge ${hasLiveCounts ? 'badge-ok' : ''}`} style={{ fontSize: 9.5 }}>
                    {!hasLiveCounts ? 'Awaiting Live Sync' : wooReady ? 'WooCommerce + WordPress' : 'WordPress Pages & Posts'}
                  </span>
                </div>
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, minmax(0, 1fr))', gap: 6 }}>
                  {[
                    { label: 'Products', value: discoveredCounts.products },
                    { label: 'Categories', value: discoveredCounts.categories },
                    { label: 'Posts', value: discoveredCounts.posts },
                    { label: 'Media', value: discoveredCounts.media }
                  ].map((stat) => (
                    <div
                      key={stat.label}
                      style={{
                        padding: '7px 6px',
                        borderRadius: 8,
                        border: '1px solid var(--recessed-border)',
                        background: 'var(--glass-bg)',
                        textAlign: 'center'
                      }}
                    >
                      <div className="mono" style={{ fontSize: 14, fontWeight: 700, color: 'var(--text)' }}>
                        {stat.value}
                      </div>
                      <div style={{ fontSize: 10, color: 'var(--text-muted)', marginTop: 1 }}>{stat.label}</div>
                    </div>
                  ))}
                </div>
                {hasLiveCounts && !wooReady && (
                  <div style={{ fontSize: 11, color: 'var(--text-muted)', lineHeight: 1.4 }}>
                    WordPress content site detected — your Posts, Pages, Media Library, and Contact Form Inbox sync cleanly.
                  </div>
                )}
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  style={{ width: '100%' }}
                  disabled={!canApplyWebsiteContent}
                  title={!canApplyWebsiteContent ? 'Click Test Connection first' : 'Apply your live WordPress content while preserving your layout'}
                  onClick={() => void useMyWebsiteContent()}
                >
                  {applyingSiteContent ? <Loader2 size={12} className="spin" /> : <Sparkles size={12} />}
                  <span>{applyingSiteContent ? 'Loading Website Content…' : 'Use My Website Content'}</span>
                  <ArrowRight size={12} />
                </button>
              </div>
            )}

            {/* Bridge Status Sub-Tile */}
            <div className="bento-subtile" style={{ gap: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontWeight: 600, fontSize: 12.5 }}>
                  <Plug size={14} color="var(--accent)" />
                  <span>Free WordPress Companion Plugin</span>
                </div>
                <span className={`badge ${bridgeReady ? 'badge-ok' : bridgeFilesPresent ? 'badge-warn' : ''}`} style={{ fontSize: 10 }}>
                  {bridgeReady
                    ? `Active v${bridgeVersion}`
                    : bridgeFilesPresent
                      ? 'Installed — Activate in WordPress Admin'
                      : 'Browse-Only Mode'}
                </span>
              </div>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                {bridgeReady
                  ? isCommerceContext
                    ? 'Companion Plugin active! Customer login, WooCommerce checkout, order tracking, and live layout updates are ready.'
                    : 'Companion Plugin active! Member login, Contact Form inbox, and live layout updates are ready.'
                  : bridgeFilesPresent
                    ? 'Plugin files are installed on your site — open WordPress Admin → Plugins, click Activate, then click Test Connection.'
                    : isCommerceContext
                      ? 'Browsing your store works with no plugin. Install the free Companion Plugin anytime to unlock checkout, customer accounts, orders, and live updates.'
                      : 'Browsing your content works with no plugin. Install the free Companion Plugin anytime to unlock member accounts, contact inbox, and live updates.'}
              </div>
              {!bridgeReady && (
                <button className="btn btn-sm" style={{ width: '100%' }} onClick={() => onGoPublish('ios')}>
                  <Download size={12} />
                  <span>{bridgeFilesPresent ? 'Open WordPress Plugin Guide' : 'Get Companion Plugin (.zip)'}</span>
                </button>
              )}
            </div>

            {/* Discovered API Capabilities Preview (honest Sample vs Live WordPress header) */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 7, paddingTop: 4, borderTop: '1px solid var(--glass-border)' }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                <span className="micro-heading">
                  {project.source.mode === 'sample' ? 'Sample Preview Content (Offline)' : 'Content Synced from WordPress'}
                </span>
                {project.source.mode === 'sample' ? (
                  <span className="badge" style={{ fontSize: 9.5, padding: '1px 6px' }}>
                    Demo Mode
                  </span>
                ) : (
                  <span style={{ fontSize: 10, color: 'var(--text-soft)' }}>{discoveredList.length} active</span>
                )}
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                {discoveredList.length > 0 ? (
                  discoveredList.slice(0, 5).map((cap) => (
                    <div
                      key={cap.name}
                      style={{
                        padding: '6px 9px',
                        borderRadius: 8,
                        background: 'var(--recessed-bg)',
                        border: '1px solid var(--recessed-border)',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'space-between',
                        gap: 8,
                        fontSize: 11
                      }}
                    >
                      <span style={{ fontWeight: 600 }}>{cap.name}</span>
                      <span className="mono" style={{ fontSize: 10, color: 'var(--text-soft)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {cap.detail}
                      </span>
                    </div>
                  ))
                ) : (
                  <div
                    style={{
                      padding: '8px 10px',
                      borderRadius: 8,
                      background: 'var(--recessed-bg)',
                      border: '1px solid var(--recessed-border)',
                      fontSize: 11,
                      color: diagErr || (diag && !diag.healthy) ? 'var(--danger)' : 'var(--text-soft)'
                    }}
                  >
                    {diagErr || (diag && !diag.healthy)
                      ? 'Could not reach your site — verify your website is online, then click Test Connection.'
                      : 'Enter your website URL and click Test Connection to check products, posts, and media.'}
                  </div>
                )}
              </div>
            </div>

            {/* Calm 1-Line Zero Embedded Secrets Trust Footer */}
            <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontSize: 11, color: 'var(--text-muted)', paddingTop: 6, borderTop: '1px solid var(--glass-border)' }}>
              <ShieldCheck size={13} color="var(--ok)" style={{ flexShrink: 0 }} />
              <span>Safe connection — never asks for or stores your WordPress admin password.</span>
            </div>
          </aside>
        </div>
      </div>
    </div>
  );
};
