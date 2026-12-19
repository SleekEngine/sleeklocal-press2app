import React, { useState } from 'react';
import {
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
  Copy,
  Download,
  Globe,
  Info,
  PackageCheck,
  Plug,
  RefreshCw,
  ShieldCheck,
  Sparkles,
  Stethoscope,
  XCircle
} from 'lucide-react';
import type { AppProject, DiagnosisResult, LocalPressDiscoveryResult, LocalPressSite } from '../types';
import { desktopAPI } from '../api/bridge';
import { applyAppRename, isRawHostAppName } from '../utils/projectNaming';

interface ConnectStepProps {
  project: AppProject;
  localPress: LocalPressDiscoveryResult;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onRefreshPreviewData: (url: string, starterKit: string) => Promise<void>;
  onRefreshLocalPress?: () => Promise<void>;
  onGoDesign: () => void;
  onGoPublish: () => void;
  notify: (msg: string) => void;
}

export const ConnectStep: React.FC<ConnectStepProps> = ({
  project,
  localPress,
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
  const [diag, setDiag] = useState<DiagnosisResult | null>(null);
  const [diagErr, setDiagErr] = useState('');
  const [installingBridge, setInstallingBridge] = useState(false);
  const [showProHint, setShowProHint] = useState(false);
  const [offlineSlugs, setOfflineSlugs] = useState<Record<string, boolean>>({});
  const [bridgeFilesInstalledSlugs, setBridgeFilesInstalledSlugs] = useState<Record<string, boolean>>({});

  const matchedPressSite = localPress.sites.find(
    (s) =>
      (project.source.press_slug && s.slug === project.source.press_slug) ||
      (project.source.wp_url && s.url.replace(/\/+$/, '').toLowerCase() === project.source.wp_url.replace(/\/+$/, '').toLowerCase())
  );
  const bridgeReady = Boolean(diag ? diag.bridge_plugin_ready : project.source.bridge_plugin_ready);
  const bridgeVersion = diag?.bridge_version || project.source.bridge_version || '1.0.0';
  const bridgeFilesPresent =
    !bridgeReady &&
    Boolean(
      diag?.bridge_files_present ||
        matchedPressSite?.has_bridge_plugin ||
        (project.source.press_slug && bridgeFilesInstalledSlugs[project.source.press_slug])
    );

  const handleInstallBridgeLocal = async (slug: string) => {
    setInstallingBridge(true);
    try {
      const res = await desktopAPI.installBridgeToLocalPress(slug);
      setBridgeFilesInstalledSlugs((prev) => ({ ...prev, [slug]: true }));
      if (onRefreshLocalPress) {
        await onRefreshLocalPress();
      }
      notify(`Bridge files copied (v${res.version}) to ${slug}. Activate in WP-Admin -> Plugins, then re-run Doctor.`);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Local bridge install failed.');
    } finally {
      setInstallingBridge(false);
    }
  };

  const runDoctor = async (target?: string, baseProject?: AppProject) => {
    const u = (target ?? urlInput).trim();
    if (!u) return;
    setDiagnosing(true);
    setDiagErr('');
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
        notify(`Connection Doctor passed for ${res.site_name} (${res.latency_ms} ms).`);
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
    setSelectedMode('press_local');
    setUrlInput(site.url);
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
  };

  const applyLiveURL = async () => {
    const target = diag?.normalized_url || urlInput.trim();
    if (!target) return;
    setSelectedMode('wp_live');
    let updated: AppProject = {
      ...project,
      source: {
        mode: 'wp_live',
        wp_url: target,
        site_name: diag?.site_name || project.name,
        woo_store_api_ready: Boolean(diag?.woo_store_api_ready),
        bridge_plugin_ready: Boolean(diag?.bridge_plugin_ready),
        bridge_version: diag?.bridge_version || (diag?.bridge_plugin_ready ? '1.0.0' : ''),
        discovered_plugins: (diag?.discovered_plugins || []).map((p) => p.name)
      }
    };
    if (diag?.site_name && isRawHostAppName(updated.name) && !isRawHostAppName(diag.site_name)) {
      updated = applyAppRename(updated, diag.site_name);
    }
    onUpdateProject(updated, `Connected ${target}`);
    await onRefreshPreviewData(target, updated.starter_kit);
    notify(`Synced live data source: ${target}`);
  };

  const useOfflineSample = async () => {
    setSelectedMode('sample');
    const updated: AppProject = {
      ...project,
      source: {
        mode: 'sample',
        wp_url: '',
        site_name: project.name,
        woo_store_api_ready: true,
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
        ? [{ name: 'WordPress Core REST', detail: '/wp-json/wp/v2/ (_embed)' }]
        : [];
    }
    if ((project.source.discovered_plugins || []).length > 0) {
      return (project.source.discovered_plugins || []).map((name) => ({ name, detail: 'Synced namespace' }));
    }
    if (project.source.mode === 'sample') {
      return [
        { name: 'Sample Store Catalog', detail: 'Built-in offline preview' },
        { name: 'Sample Blog & Posts', detail: 'Built-in offline preview' },
        { name: 'Media & Categories', detail: 'Cached offline automatically' }
      ];
    }
    return [];
  })();

  return (
    <div style={{ flex: 1, overflowY: 'auto', padding: '18px 28px 40px', position: 'relative', zIndex: 2 }}>
      <div className="bento-page">
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12 }}>
          <div>
            <h1 style={{ fontSize: 20, fontWeight: 700, letterSpacing: '-0.025em' }}>Connect Data Source</h1>
            <p style={{ fontSize: 12.5, color: 'var(--text-muted)', marginTop: 2 }}>
              Choose how your mobile app syncs products, posts, and customer accounts — with zero embedded secrets.
            </p>
          </div>
          <button className="btn btn-primary" onClick={onGoDesign}>
            <span>Open Design Canvas</span>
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
                      <span style={{ fontWeight: 600, fontSize: 13.5 }}>Local SleekLocal Press Site</span>
                    </div>
                    <span className="badge">{localPress.sites.length} detected</span>
                  </div>
                  {localPress.sites.length > 0 ? (
                    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 7 }} onClick={(e) => e.stopPropagation()}>
                      {localPress.sites.map((site) => {
                        const active = project.source.press_slug === site.slug && project.source.mode === 'press_local';
                        const isOffline = Boolean(offlineSlugs[site.slug]);
                        const hasBridgeFiles = Boolean(site.has_bridge_plugin || bridgeFilesInstalledSlugs[site.slug]);
                        return (
                          <button
                            key={site.slug}
                            className={`btn btn-sm ${active ? 'btn-soft' : ''}`}
                            onClick={() => void connectPressSite(site)}
                          >
                            <span
                              className="status-dot"
                              style={isOffline ? { background: 'var(--danger)', boxShadow: 'none' } : undefined}
                              title={isOffline ? 'Site unreachable — start it in SleekLocal Press' : 'Local Press site'}
                            />
                            <span>{site.domain || site.slug}</span>
                            {isOffline && <span style={{ fontSize: 10, color: 'var(--danger)' }}>· Offline</span>}
                            {site.has_woocommerce && <span style={{ fontSize: 10, opacity: 0.85 }}>· Woo</span>}
                            {hasBridgeFiles && (
                              <span style={{ fontSize: 10, opacity: 0.85 }}>
                                · {active && bridgeReady ? 'Bridge Active' : 'Bridge Files Present'}
                              </span>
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
                            ? 'Installing Bridge...'
                            : bridgeReady || bridgeFilesPresent
                              ? `Reinstall / Update Bridge (${project.source.press_slug})`
                              : `1-Click Install Bridge to ${project.source.press_slug}`}
                        </span>
                      </button>
                      {bridgeReady && (
                        <span className="badge badge-ok" style={{ fontSize: 10 }}>
                          Active v{bridgeVersion}
                        </span>
                      )}
                      {bridgeFilesPresent && (
                        <span className="badge badge-warn" style={{ fontSize: 10 }}>
                          Bridge Files Present — Activate in WP-Admin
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
                      <span style={{ fontWeight: 600, fontSize: 13.5 }}>Live WordPress or WooCommerce URL</span>
                    </div>
                    <span className="badge badge-accent" style={{ fontSize: 10 }}>1-Click Connection Doctor</span>
                  </div>

                  <div style={{ display: 'flex', gap: 8 }} onClick={(e) => e.stopPropagation()}>
                    <input
                      className="input"
                      aria-label="Live WordPress or WooCommerce URL"
                      placeholder="https://yourstore.com or http://127.0.0.1:8080"
                      value={urlInput}
                      onChange={(e) => {
                        setSelectedMode('wp_live');
                        setUrlInput(e.target.value);
                        setDiag(null);
                        setDiagErr('');
                      }}
                    />
                    <button
                      className="btn"
                      onClick={() => void runDoctor()}
                      disabled={diagnosing || !urlInput.trim()}
                    >
                      <Stethoscope size={13} />
                      <span>{diagnosing ? 'Checking...' : 'Run Doctor'}</span>
                    </button>
                    <button
                      className="btn btn-soft"
                      onClick={() => void applyLiveURL()}
                      disabled={!urlInput.trim()}
                    >
                      Connect
                    </button>
                  </div>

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
                          <span>Retry Doctor</span>
                        </button>
                        <button
                          type="button"
                          className="btn btn-sm"
                          onClick={() => {
                            const checklist = [
                              `Site: ${urlInput}`,
                              '1. Confirm WordPress is online and /wp-json/ returns HTTP 200.',
                              '2. If Cloudflare / WAF blocks automated requests (403), allow /wp-json/wc/store/v1/ and /wp-json/wp/v2/.',
                              '3. Verify valid HTTPS SSL certificate (or use Local SleekLocal Press for offline dev).',
                              '4. Install optional SleekLocal Press2App Bridge plugin for JWT & CORS headers.'
                            ].join('\n');
                            void navigator.clipboard
                              .writeText(checklist)
                              .then(() => notify('Copied WordPress connection fix checklist.'))
                              .catch(() => notify('Could not copy checklist.'));
                          }}
                        >
                          <Copy size={11} />
                          <span>Copy Fix Checklist</span>
                        </button>
                        <button type="button" className="btn btn-sm" onClick={onGoPublish}>
                          <Download size={11} />
                          <span>Get Bridge Plugin</span>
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
                              <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>{chk.summary}</div>
                              {chk.fix_hint && (
                                <div style={{ fontSize: 10.5, color: 'var(--accent-text)', marginTop: 3 }}>Fix: {chk.fix_hint}</div>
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
                                        <span>Install Bridge Plugin</span>
                                      </button>
                                    ) : (
                                      <button
                                        type="button"
                                        className="btn btn-sm"
                                        style={{ height: 22, fontSize: 10.5, padding: '0 8px' }}
                                        onClick={onGoPublish}
                                      >
                                        <Download size={10} />
                                        <span>Install Bridge Plugin</span>
                                      </button>
                                    )
                                  ) : (
                                    <button
                                      type="button"
                                      className="btn btn-sm"
                                      style={{ height: 22, fontSize: 10.5, padding: '0 8px' }}
                                      onClick={() => {
                                        const text = `${chk.label}: ${chk.summary}\nFix: ${chk.fix_hint || 'Verify WordPress REST / SSL / Cloudflare rules allow /wp-json/.'}`;
                                        void navigator.clipboard
                                          .writeText(text)
                                          .then(() => notify(`Copied fix steps for ${chk.label}.`))
                                          .catch(() => notify('Could not copy fix steps.'));
                                      }}
                                    >
                                      <Copy size={10} />
                                      <span>Copy Fix</span>
                                    </button>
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
                    <div style={{ fontWeight: 600, fontSize: 13.5 }}>Offline Sample Store &amp; Blog Data</div>
                    <p style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>
                      Design every screen offline with built-in catalog items and articles — connect WordPress anytime later.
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
                <span>Need Shopify, Supabase, Firebase, or Multi-Vendor?</span>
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
              <span className="micro-heading">Live Site Health &amp; Security</span>
              <span className={`badge ${diag ? (diag.healthy ? 'badge-ok' : 'badge-warn') : 'badge-ok'}`} style={{ fontSize: 10 }}>
                {project.source.mode === 'sample'
                  ? 'Offline Sample Ready'
                  : diag
                    ? diag.healthy
                      ? `Healthy · ${diag.latency_ms} ms`
                      : 'Check Warnings'
                    : 'Connected'}
              </span>
            </div>

            {/* Zero Embedded Secrets Guarantee Sub-Tile */}
            <div className="bento-subtile" style={{ gap: 6 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontWeight: 600, fontSize: 12.5 }}>
                <ShieldCheck size={15} color="var(--ok)" />
                <span>Zero Embedded Secrets Guarantee</span>
              </div>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                Reads your public WooCommerce &amp; WordPress feeds securely — never asks for or stores admin API keys.
              </div>
            </div>

            {/* Bridge Status Sub-Tile */}
            <div className="bento-subtile" style={{ gap: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontWeight: 600, fontSize: 12.5 }}>
                  <Plug size={14} color="var(--accent)" />
                  <span>Companion Plugin Status</span>
                </div>
                <span className={`badge ${bridgeReady ? 'badge-ok' : bridgeFilesPresent ? 'badge-warn' : ''}`} style={{ fontSize: 10 }}>
                  {bridgeReady
                    ? `Active v${bridgeVersion}`
                    : bridgeFilesPresent
                      ? 'Files Present — Activate in WP-Admin'
                      : 'Browse-Only Mode'}
                </span>
              </div>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                {bridgeReady
                  ? 'Companion Plugin active! Customer sign-in, WooCommerce checkout, barcode scan, and content reporting are ready.'
                  : bridgeFilesPresent
                    ? 'Bridge files are installed in wp-content/plugins — open WP-Admin -> Plugins, click Activate, then click Run Doctor.'
                    : 'Browse works with zero plugins; install the free Companion Plugin for Checkout, Accounts, Orders & Store Approval.'}
              </div>
              {!bridgeReady && (
                <button className="btn btn-sm" style={{ width: '100%' }} onClick={onGoPublish}>
                  <Download size={12} />
                  <span>{bridgeFilesPresent ? 'Open Bridge & Compliance' : 'Get Bridge .zip (MIT)'}</span>
                </button>
              )}
            </div>

            {/* Active Source Summary + Store API Nonce/Cart-Token */}
            <div className="bento-subtile" style={{ gap: 6 }}>
              <div className="micro-heading" style={{ fontSize: 9.5 }}>Active Connection</div>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11.5 }}>
                <span style={{ color: 'var(--text-muted)' }}>Mode</span>
                <span style={{ fontWeight: 600 }}>
                  {project.source.mode === 'press_local'
                    ? 'Local SleekLocal Press'
                    : project.source.mode === 'wp_live'
                      ? 'Live WordPress URL'
                      : 'Offline Sample Data'}
                </span>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11.5, gap: 8 }}>
                <span style={{ color: 'var(--text-muted)' }}>Endpoint</span>
                <span className="mono" style={{ fontSize: 10.5, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {project.source.wp_url || 'offline://sample'}
                </span>
              </div>
              {(diag?.store_api_nonce_detected || diag?.store_api_cart_token_detected) && (
                <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 11.5 }}>
                  <span style={{ color: 'var(--text-muted)' }}>Live Cart Sync</span>
                  <span className="badge badge-ok" style={{ fontSize: 9.5 }}>
                    Ready
                  </span>
                </div>
              )}
            </div>

            {/* Discovered API Capabilities Preview */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 7, paddingTop: 4, borderTop: '1px solid var(--glass-border)' }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span className="micro-heading">Discovered API Capabilities</span>
                <span style={{ fontSize: 10, color: 'var(--text-soft)' }}>{discoveredList.length} ready</span>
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
                      ? 'Site Unreachable — start your site or check the URL, then run Doctor.'
                      : 'Click Run Doctor to scan live WordPress & WooCommerce APIs.'}
                  </div>
                )}
              </div>
            </div>
          </aside>
        </div>
      </div>
    </div>
  );
};
