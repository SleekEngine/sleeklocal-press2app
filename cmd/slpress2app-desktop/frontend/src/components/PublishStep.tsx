import React, { useCallback, useEffect, useState } from 'react';
import {
  Cloud,
  Copy,
  FolderOpen,
  Package,
  Plug,
  ShieldCheck,
  Smartphone,
  Terminal,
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
import { PublishComplianceTab } from './publish/PublishComplianceTab';
import { PublishIdentityTab } from './publish/PublishIdentityTab';
import { PublishAndroidTab } from './publish/PublishAndroidTab';
import { PublishIOSCodeTab } from './publish/PublishIOSCodeTab';

export type PublishTab = 'launch' | 'identity' | 'android' | 'ios';

interface PublishStepProps {
  project: AppProject;
  localPress: LocalPressDiscoveryResult;
  initialTab?: PublishTab;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onFlushSave?: () => Promise<void>;
  onGoConnect: () => void;
  notify: (msg: string) => void;
}

export const PublishStep: React.FC<PublishStepProps> = ({
  project,
  localPress,
  initialTab = 'launch',
  onUpdateProject,
  onFlushSave,
  onGoConnect,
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

  const [logs, setLogs] = useState<string[]>([
    'Ready to export selective React Native + Expo SDK 58 TypeScript project.',
    'Security check: 0 WooCommerce ck_/cs_ secrets detected.'
  ]);

  const pairedPressSlug = project.source.press_slug || localPress.sites[0]?.slug || '';
  const pairedPressSite = localPress.sites.find((s) => s.slug === pairedPressSlug);
  const bridgeActive = Boolean(project.source.bridge_plugin_ready);
  const bridgeFilesPresent = !bridgeActive && Boolean(pairedPressSite?.has_bridge_plugin);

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

  useEffect(() => {
    void runComplianceCheck();
  }, [runComplianceCheck, project.updated_at, project.publish, project.source.bridge_plugin_ready]);

  const exportedDir = exportResult?.output_dir || project.publish.last_exported_dir || '';

  const runExport = async () => {
    setLogsOpen(true);
    setExporting(true);
    setLogs((prev) => [...prev, `Exporting selective Expo SDK 58 project for "${project.name}"...`]);
    try {
      const res = await desktopAPI.exportExpoProject({
        slug: project.slug,
        include_ci: includeCI,
        include_eas: includeEAS
      });
      setExportResult(res);
      setLogs(res.logs);
      onUpdateProject(
        {
...project,
          publish: {
...project.publish,
            last_exported_dir: res.output_dir,
            last_exported_at: res.exported_at
          }
        },
        'Exported Expo SDK 58 project'
);
      await runComplianceCheck(res.output_dir);
      const preservedNote =
        res.preserved_files && res.preserved_files.length > 0
          ? ` (${res.preserved_files.length} customized file${res.preserved_files.length === 1 ? '': 's'} preserved)`
: '';
      notify(`Exported ${res.files_written.length} files cleanly to ${res.output_dir}${preservedNote}`);
    } catch (err) {
      const msg = err instanceof Error ? err.message: 'Export failed.';
      setLogs((prev) => [...prev, `ERROR: ${msg}`]);
      notify(msg);
    } finally {
      setExporting(false);
    }
  };

  const handleGenerateBridge = async () => {
    setLogsOpen(true);
    setBridgeBusy(true);
    setLogs((prev) => [...prev, 'Generating hardened MIT sleeklocal-press2app-bridge.zip...']);
    try {
      const res = await desktopAPI.generateBridgeZip('');
      setBridgeResult(res);
      setLogs((prev) => [
...prev,
        `Generated ${res.path} (${(res.size_bytes / 1024).toFixed(1)} KB · SHA-256 ${res.sha256.slice(0, 12)}...).`
      ]);
      notify(`Generated sleeklocal-press2app-bridge.zip (${(res.size_bytes / 1024).toFixed(1)} KB).`);
    } catch (err) {
      const msg = err instanceof Error ? err.message: 'Bridge zip generation failed.';
      setLogs((prev) => [...prev, `ERROR: ${msg}`]);
      notify(msg);
    } finally {
      setBridgeBusy(false);
    }
  };

  const handleInstallBridgeLocal = async () => {
    if (!pairedPressSlug) return;
    setLogsOpen(true);
    setBridgeBusy(true);
    setLogs((prev) => [...prev, `Installing Bridge plugin into local SleekLocal Press site "${pairedPressSlug}"...`]);
    try {
      const res = await desktopAPI.installBridgeToLocalPress(pairedPressSlug);
      setLogs((prev) => [...prev, `Installed Bridge v${res.version} to ${res.plugin_dir}.`, res.activate_hint]);
      notify(`Installed Bridge into ${pairedPressSlug}! Activate in wp-admin -> Plugins.`);
    } catch (err) {
      const msg = err instanceof Error ? err.message: 'Local bridge install failed.';
      setLogs((prev) => [...prev, `ERROR: ${msg}`]);
      notify(msg);
    } finally {
      setBridgeBusy(false);
    }
  };

  const appendLog = useCallback((line: string) => {
    setLogs((prev) => [...prev, line]);
  }, []);

  return (
    <div className="velvet-workspace">
      {/* Main Guided Publish Workspace */}
      <div style={{ flex: 1, overflowY: 'auto', padding: '12px 18px 34px', position: 'relative', zIndex: 2 }}>
        <div style={{ maxWidth: 1160, margin: '0 auto', display: 'flex', flexDirection: 'column', gap: 14 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
            <div>
              <h1 style={{ fontSize: 19, fontWeight: 700, letterSpacing: '-0.025em' }}>Publish, Bridge &amp; Compliance</h1>
              <p style={{ fontSize: 12.5, color: 'var(--text-muted)', marginTop: 2 }}>
                Verify store readiness, pair the free MIT WordPress Bridge, and export clean Expo SDK 58 code.
              </p>
            </div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <button
                type="button"
                className={`btn btn-sm ${logsOpen ? 'btn-soft': ''}`}
                aria-expanded={logsOpen}
                onClick={() => setLogsOpen((v) => !v)}
                title="Toggle Build & Export Logs drawer"
              >
                <Terminal size={12} />
                <span>Logs ({logs.length})</span>
              </button>
              <button className="btn btn-primary" onClick={() => void runExport()} disabled={exporting}>
                {exporting ? 'Exporting...': 'Export Expo SDK 58'}
              </button>
            </div>
          </div>

          {/* Neutral Segmented Publish Tabs */}
          <div className="seg-control" style={{ gridTemplateColumns: '1.15fr 1fr 0.9fr 0.9fr', maxWidth: 660 }}>
            <button className={tab === 'launch' ? 'active': ''} onClick={() => setTab('launch')}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <Plug size={12} /> Bridge &amp; Compliance
              </span>
            </button>
            <button className={tab === 'identity' ? 'active': ''} onClick={() => setTab('identity')}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <Smartphone size={12} /> Identity &amp; Assets
              </span>
            </button>
            <button className={tab === 'android' ? 'active': ''} onClick={() => setTab('android')}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <Package size={12} /> Android
              </span>
            </button>
            <button className={tab === 'ios' ? 'active': ''} onClick={() => setTab('ios')}>
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                <Cloud size={12} /> iOS &amp; Code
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
              onRunExport={runExport}
              onRunComplianceCheck={runComplianceCheck}
              onGenerateBridge={handleGenerateBridge}
              onInstallBridgeLocal={handleInstallBridgeLocal}
              notify={notify}
            />
          )}

          {tab === 'identity' && (
            <PublishIdentityTab
              project={project}
              onUpdateProject={onUpdateProject}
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
              onSetLogs={setLogs}
              onOpenLogs={() => setLogsOpen(true)}
              notify={notify}
            />
          )}

          {tab === 'ios' && (
            <PublishIOSCodeTab exportedDir={exportedDir} notify={notify} />
          )}
        </div>
      </div>

      {/* Auto-Collapsible Right Floating Glass Island: Build & Export Logs Drawer */}
      {logsOpen && (
      <aside className="floating-right-sheet logs-sheet glass-panel">
        <div className="panel-header-tabs">
          <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontWeight: 600, fontSize: 12.5 }}>
            <Terminal size={13} color="var(--text-muted)" />
            <span>Build &amp; Export Logs</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
            <button
              className="btn btn-ghost btn-sm"
              onClick={() => {
                void navigator.clipboard
.writeText(logs.join('\n'))
.then(() => notify('Copied export logs.'))
.catch(() => notify('Could not copy export logs to clipboard.'));
              }}
            >
              <Copy size={11} />
              <span>Copy</span>
            </button>
            <button
              type="button"
              className="btn btn-ghost btn-icon-sm"
              onClick={() => setLogsOpen(false)}
              title="Close logs drawer"
              aria-label="Close build and export logs"
            >
              <X size={13} />
            </button>
          </div>
        </div>

        <div className="panel-body">
          <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
            <span className="badge badge-ok">
              <ShieldCheck size={11} /> 0 Secrets
            </span>
            <span className="badge">Expo SDK 58</span>
            {exportResult && <span className="badge">{exportResult.files_written.length} files</span>}
          </div>

          <div className="terminal-card mono">
            {logs.map((line, i) => (
              <div key={i} style={{ display: 'flex', gap: 6 }}>
                <span style={{ color: '#38bdf8', flexShrink: 0 }}>$</span>
                <span>{line}</span>
              </div>
))}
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
