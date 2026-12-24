import React, { Suspense, useCallback, useEffect, useState } from 'react';
import {
  Cloud,
  FolderOpen,
  Package,
  Plug,
  ShieldCheck,
  Smartphone,
  Terminal,
  Trash2,
  X
} from 'lucide-react';
import type {
  AppProject,
  BridgeGenerateResult,
  ComplianceReport,
  ExportResult,
  LocalPressDiscoveryResult
} from '../types';
import { desktopAPI } from '../api/bridge';
import { CopyButton } from './StudioControls';
import { PublishComplianceTab } from './publish/PublishComplianceTab';
const PublishIdentityTab = React.lazy(() =>
  import('./publish/PublishIdentityTab').then((m) => ({ default: m.PublishIdentityTab }))
);
const PublishAndroidTab = React.lazy(() =>
  import('./publish/PublishAndroidTab').then((m) => ({ default: m.PublishAndroidTab }))
);
const PublishIOSCodeTab = React.lazy(() =>
  import('./publish/PublishIOSCodeTab').then((m) => ({ default: m.PublishIOSCodeTab }))
);

export type PublishTab = 'launch' | 'identity' | 'android' | 'ios';

interface PublishStepProps {
  project: AppProject;
  localPress: LocalPressDiscoveryResult;
  initialTab?: PublishTab;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onFlushSave?: () => Promise<void>;
  onRefreshLocalPress?: () => Promise<void>;
  onGoConnect: () => void;
  onOpenSplashDesigner?: () => void;
  onOpenLegalDesigner?: () => void;
  onOpenDesignBlock?: (screenId?: string, blockId?: string) => void;
  notify: (msg: string) => void;
}

export const PublishStep: React.FC<PublishStepProps> = ({
  project,
  localPress,
  initialTab = 'identity',
  onUpdateProject,
  onFlushSave,
  onRefreshLocalPress,
  onGoConnect,
  onOpenSplashDesigner,
  onOpenLegalDesigner,
  onOpenDesignBlock,
  notify
}) => {
  const [tab, setTab] = useState<PublishTab>(initialTab);
  const [includeCI, setIncludeCI] = useState(true);
  const [includeEAS, setIncludeEAS] = useState(true);
  const [exporting, setExporting] = useState(false);
  const [exportResult, setExportResult] = useState<ExportResult | null>(null);
  const [bridgeBusy, setBridgeBusy] = useState(false);
  const [bridgeResult, setBridgeResult] = useState<BridgeGenerateResult | null>(null);
  const [compliance, setCompliance] = useState<ComplianceReport | null>(null);
  const [checkingCompliance, setCheckingCompliance] = useState(false);
  const [logsOpen, setLogsOpen] = useState(false);

  const [exportLogs, setExportLogs] = useState<string[]>([
    'Ready to export your iOS & Android mobile app project.',
    'Security check: zero private store keys included.'
  ]);
  const [cloudLogs, setCloudLogs] = useState<string[]>([]);
  const [androidLogs, setAndroidLogs] = useState<string[]>([]);

  useEffect(() => {
    setTab(initialTab);
  }, [initialTab]);

  const logs = React.useMemo(() => {
    const combined = [...exportLogs];
    if (cloudLogs.length > 0) {
      combined.push('--- Cloud Build ---', ...cloudLogs);
    }
    if (androidLogs.length > 0) {
      combined.push('--- Local Android Build ---', ...androidLogs);
    }
    return combined;
  }, [exportLogs, cloudLogs, androidLogs]);

  const isConnectedSite = project.source.mode !== 'sample' && Boolean((project.source.wp_url || '').trim());
  const pairedPressSite = isConnectedSite
    ? localPress.sites.find(
        (s) =>
          (project.source.press_slug && s.slug === project.source.press_slug) ||
          (project.source.wp_url &&
            s.url.replace(/\/+$/, '').toLowerCase() === project.source.wp_url.replace(/\/+$/, '').toLowerCase())
      )
    : undefined;
  const pairedPressSlug = pairedPressSite?.slug || '';
  const pairedPressSiteName = pairedPressSite?.name || project.source.site_name || pairedPressSlug;
  const bridgeActive = isConnectedSite && Boolean(project.source.bridge_plugin_ready);
  const bridgeFilesPresent = isConnectedSite && !bridgeActive && Boolean(pairedPressSite?.has_bridge_plugin);

  const runComplianceCheck = useCallback(
    async (exportDir = '') => {
      if (!desktopAPI.isDesktop()) return;
      setCheckingCompliance(true);
      try {
        if (onFlushSave) {
          await onFlushSave();
        }
        const rep = await desktopAPI.checkAppCompliance(project.slug, exportDir);
        setCompliance(rep);
      } catch {
        // ignore transient startup
      } finally {
        setCheckingCompliance(false);
      }
    },
    [onFlushSave, project.slug]
);

  const complianceInitSlugRef = React.useRef<string>('');
  useEffect(() => {
    const isInitialForSlug = complianceInitSlugRef.current !== project.slug;
    complianceInitSlugRef.current = project.slug;
    if (isInitialForSlug) {
      void runComplianceCheck();
      return;
    }
    const timer = window.setTimeout(() => {
      void runComplianceCheck();
    }, 500);
    return () => window.clearTimeout(timer);
  }, [runComplianceCheck, project.slug, project.updated_at, project.publish, project.source.bridge_plugin_ready]);

  const exportedDir = exportResult?.output_dir || project.publish.last_exported_dir || '';

  const runExport = async () => {
    setLogsOpen(true);
    setExporting(true);
    setExportLogs((prev) => [...prev, `Preparing mobile app files for "${project.name}"...`].slice(-200));
    try {
      if (onFlushSave) {
        await onFlushSave();
      }
      const res = await desktopAPI.exportExpoProject({
        slug: project.slug,
        include_ci: includeCI,
        include_eas: includeEAS
      });
      setExportResult(res);
      setExportLogs((res.logs || []).slice(-200));
      onUpdateProject(
        {
...project,
          publish: {
...project.publish,
            last_exported_dir: res.output_dir,
            last_exported_at: res.exported_at
          }
        },
        'Exported mobile app project'
);
      await runComplianceCheck(res.output_dir);
      const preservedNote =
        res.preserved_files && res.preserved_files.length > 0
          ? ` (${res.preserved_files.length} customized file${res.preserved_files.length === 1 ? '': 's'} preserved)`
: '';
      notify(`Exported ${res.files_written.length} app files${preservedNote}.`);
    } catch (err) {
      const msg = err instanceof Error ? err.message: 'Could not export app files.';
      setExportLogs((prev) => [...prev, `ERROR: ${msg}`].slice(-200));
      notify(msg);
    } finally {
      setExporting(false);
    }
  };

  const handleGenerateBridge = async () => {
    setBridgeBusy(true);
    setExportLogs((prev) => [...prev, 'Preparing WordPress Companion Plugin (.zip)...'].slice(-200));
    try {
      const res = await desktopAPI.generateBridgeZip('');
      setBridgeResult(res);
      setExportLogs((prev) => [
...prev,
        `Saved Companion Plugin (.zip) (${(res.size_bytes / 1024).toFixed(1)} KB).`
      ].slice(-200));
      notify(`Saved WordPress Companion Plugin (.zip) (${(res.size_bytes / 1024).toFixed(1)} KB).`);
    } catch (err) {
      const msg = err instanceof Error ? err.message: 'Could not create the WordPress Companion Plugin file.';
      setExportLogs((prev) => [...prev, `ERROR: ${msg}`].slice(-200));
      notify(msg);
    } finally {
      setBridgeBusy(false);
    }
  };

  const handleInstallBridgeLocal = async () => {
    if (!pairedPressSlug) return;
    setBridgeBusy(true);
    setExportLogs((prev) => [...prev, `Installing WordPress Companion Plugin on "${pairedPressSiteName}"...`].slice(-200));
    try {
      const res = await desktopAPI.installBridgeToLocalPress(pairedPressSlug);
      setExportLogs((prev) => [...prev, `Installed Companion Plugin v${res.version} on ${pairedPressSiteName}.`, res.activate_hint].slice(-200));
      if (onRefreshLocalPress) {
        await onRefreshLocalPress();
      }
      notify(`Companion Plugin installed on ${pairedPressSiteName}! Activate it in WordPress Admin → Plugins.`);
    } catch (err) {
      const msg = err instanceof Error ? err.message: 'Could not install the Companion Plugin.';
      setExportLogs((prev) => [...prev, `ERROR: ${msg}`].slice(-200));
      notify(msg);
    } finally {
      setBridgeBusy(false);
    }
  };

  const appendLog = useCallback((line: string) => {
    setExportLogs((prev) => [...prev, line].slice(-200));
  }, []);

  return (
    <div className="velvet-workspace">
      {/* Main Guided Publish Workspace */}
      <div style={{ flex: 1, overflowY: 'auto', padding: '12px 18px 34px', position: 'relative', zIndex: 2 }}>
        <div style={{ maxWidth: 1160, margin: '0 auto', display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
            <div>
              <h1 style={{ fontSize: 19, fontWeight: 700, letterSpacing: '-0.025em' }}>Publish Your App</h1>
              <p style={{ fontSize: 12.5, color: 'var(--text-muted)', marginTop: 2 }}>
                Set your app name &amp; icon, build for Android &amp; iPhone in the cloud, check store readiness, and connect WordPress live updates.
              </p>
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <button
                type="button"
                className={`btn btn-sm ${logsOpen ? 'btn-soft': ''}`}
                aria-expanded={logsOpen}
                onClick={() => setLogsOpen((v) => !v)}
                title="Toggle Activity Log"
              >
                <Terminal size={12} />
                <span>Activity Log ({logs.length})</span>
              </button>
              <button className="btn btn-soft btn-sm" onClick={() => void runExport()} disabled={exporting}>
                <Package size={12} />
                <span>{exporting ? 'Preparing...': 'Download App Files'}</span>
              </button>
            </div>
          </div>

          {/* 4 Natural Beginner Publish Tabs */}
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1.05fr 1.25fr 1.35fr', maxWidth: 820 }}>
            <button className={tab === 'identity' ? 'active': ''} onClick={() => setTab('identity')}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <Smartphone size={12} /> 1. App Name &amp; Icon
              </span>
            </button>
            <button className={tab === 'android' ? 'active': ''} onClick={() => setTab('android')}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <Cloud size={12} /> 2. Build &amp; Download
              </span>
            </button>
            <button className={tab === 'launch' ? 'active': ''} onClick={() => setTab('launch')}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <ShieldCheck size={12} /> 3. Store Checklist &amp; Privacy
              </span>
            </button>
            <button className={tab === 'ios' ? 'active': ''} onClick={() => setTab('ios')}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <Plug size={12} /> 4. WordPress Plugin &amp; Updates
              </span>
            </button>
          </div>

          {tab === 'launch' && (
            <PublishComplianceTab
              project={project}
              exportResult={exportResult}
              exporting={exporting}
              compliance={compliance}
              checkingCompliance={checkingCompliance}
              bridgeBusy={bridgeBusy}
              bridgeResult={bridgeResult}
              bridgeActive={bridgeActive}
              bridgeFilesPresent={bridgeFilesPresent}
              pairedPressSlug={pairedPressSlug}
              onSetTab={setTab}
              onUpdateProject={onUpdateProject}
              onGoConnect={onGoConnect}
              onOpenLegalDesigner={onOpenLegalDesigner}
              onOpenDesignBlock={onOpenDesignBlock}
              onRunExport={runExport}
              onRunComplianceCheck={runComplianceCheck}
              onGenerateBridge={handleGenerateBridge}
              onInstallBridgeLocal={handleInstallBridgeLocal}
              notify={notify}
            />
          )}

          <Suspense fallback={null}>
            {tab === 'identity' && (
              <PublishIdentityTab
                project={project}
                onUpdateProject={onUpdateProject}
                onOpenSplashDesigner={onOpenSplashDesigner}
                onAppendLog={appendLog}
                notify={notify}
              />
            )}

            {tab === 'android' && (
              <PublishAndroidTab
                project={project}
                exportedDir={exportedDir}
                includeCI={includeCI}
                includeEAS={includeEAS}
                exporting={exporting}
                onSetIncludeCI={setIncludeCI}
                onSetIncludeEAS={setIncludeEAS}
                onRunExport={runExport}
                onUpdateProject={onUpdateProject}
                onGoConnect={onGoConnect}
                onSetLogs={setAndroidLogs}
                onSetCloudLogs={setCloudLogs}
                onOpenLogs={() => setLogsOpen(true)}
                notify={notify}
              />
            )}

            {tab === 'ios' && (
              <PublishIOSCodeTab
                project={project}
                exportedDir={exportedDir}
                bridgeBusy={bridgeBusy}
                bridgeResult={bridgeResult}
                bridgeActive={bridgeActive}
                bridgeFilesPresent={bridgeFilesPresent}
                pairedPressSlug={pairedPressSlug}
                pairedPressSiteName={pairedPressSiteName}
                onGoConnect={onGoConnect}
                onGenerateBridge={handleGenerateBridge}
                onInstallBridgeLocal={handleInstallBridgeLocal}
                notify={notify}
              />
            )}
          </Suspense>
        </div>
      </div>

      {/* Auto-Collapsible Right Floating Glass Island: Activity Log Drawer */}
      {logsOpen && (
      <aside className="floating-right-sheet logs-sheet glass-panel">
        <div className="panel-header-tabs" style={{ gap: 6 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontWeight: 600, fontSize: 12.5, whiteSpace: 'nowrap', flexShrink: 0 }}>
            <Terminal size={13} color="var(--text-muted)" />
            <span style={{ whiteSpace: 'nowrap' }}>Activity Log</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 4, flexShrink: 0 }}>
            <CopyButton
              text={() => logs.join('\n')}
              label="Copy"
              className="btn btn-ghost btn-sm"
              style={{ height: 24, padding: '0 7px', fontSize: 11 }}
              iconSize={11}
              disabled={logs.length === 0}
              onCopied={() => notify('Copied activity log.')}
              onError={() => notify('Could not copy activity log to clipboard.')}
            />
            <button
              type="button"
              className="btn btn-ghost btn-sm"
              style={{ height: 24, padding: '0 7px', fontSize: 11 }}
              disabled={logs.length === 0}
              onClick={() => {
                setExportLogs([]);
                setCloudLogs([]);
                setAndroidLogs([]);
              }}
              title="Clear activity log"
            >
              <Trash2 size={11} />
              <span>Clear</span>
            </button>
            <button
              type="button"
              className="btn btn-ghost btn-icon-sm"
              onClick={() => setLogsOpen(false)}
              title="Close activity log"
              aria-label="Close activity log"
            >
              <X size={13} />
            </button>
          </div>
        </div>

        <div className="panel-body">
          <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
            <span className="badge badge-ok">
              <ShieldCheck size={11} /> Keys Protected
            </span>
            {exportedDir || exportResult ? (
              <span className="badge badge-ok">Mobile App Ready</span>
            ) : (
              <span className="badge">Not Exported Yet</span>
            )}
            {exportResult && <span className="badge">{exportResult.files_written.length} files</span>}
          </div>

          <div className="terminal-card mono" style={{ overflowWrap: 'anywhere', wordBreak: 'break-word' }}>
            {logs.length === 0 ? (
              <div style={{ color: 'var(--text-soft)', fontSize: 11 }}>
                Activity log cleared. Run Export Project or start a build to see live progress here.
              </div>
            ) : (
              logs.map((line, i) => {
                const isCommandLine = /^(npx|npm|eas|gradle|gradlew|\$)\s/i.test(line.trim());
                const isSectionHeader = line.startsWith('--- ');
                return (
                  <div key={i} style={{ display: 'flex', gap: 6 }}>
                    {!isSectionHeader && (
                      <span style={{ color: isCommandLine ? '#38bdf8' : 'rgba(148, 163, 184, 0.72)', flexShrink: 0 }}>
                        {isCommandLine ? '$' : '•'}
                      </span>
                    )}
                    <span
                      style={{
                        minWidth: 0,
                        overflowWrap: 'anywhere',
                        wordBreak: 'break-word',
                        fontWeight: isSectionHeader ? 700 : undefined,
                        color: isSectionHeader ? '#38bdf8' : undefined
                      }}
                    >
                      {line}
                    </span>
                  </div>
                );
              })
            )}
          </div>

          {exportResult && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <div className="micro-heading">Generated Files ({exportResult.files_written.length})</div>
              <div
                className="mono"
                style={{
                  maxHeight: 200,
                  overflowY: 'auto',
                  padding: 9,
                  borderRadius: 9,
                  background: 'var(--recessed-bg)',
                  border: '1px solid var(--recessed-border)',
                  fontSize: 10.5,
                  color: 'var(--text-muted)'
                }}
              >
                {exportResult.files_written.map((f) => (
                  <div key={f}>{f}</div>
))}
              </div>
              <button
                className="btn btn-sm"
                onClick={() =>
                  void desktopAPI
.openFolder(exportResult.output_dir)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open output folder'))
                }
              >
                <FolderOpen size={12} />
                <span>Open Output Folder</span>
              </button>
            </div>
)}
        </div>
      </aside>
)}
    </div>
);
};
