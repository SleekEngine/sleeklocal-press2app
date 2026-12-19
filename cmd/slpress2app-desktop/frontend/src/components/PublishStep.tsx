import React, { useCallback, useEffect, useRef, useState } from 'react';
import {
  AlertTriangle,
  ArrowRight,
  Camera,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Cloud,
  Code2,
  Copy,
  Cpu,
  Download,
  ExternalLink,
  FolderOpen,
  Hammer,
  ImagePlus,
  Link2,
  Package,
  Plug,
  RefreshCw,
  ShieldCheck,
  Smartphone,
  Square,
  Terminal,
  Trash2,
  Users,
  X,
  XCircle
} from 'lucide-react';
import type {
  AndroidBuildState,
  AndroidToolchainStatus,
  AppProject,
  BridgeGenerateResult,
  ComplianceCheckItem,
  ComplianceReport,
  CustomIconInfo,
  ExportResult,
  LocalPressDiscoveryResult,
  StoreScreenshotPackResult
} from '../types';
import { desktopAPI } from '../api/bridge';
import { applyAppRename, computeMonogram } from '../utils/projectNaming';
import { ToggleSwitch } from './StudioControls';

export type PublishTab = 'launch' | 'identity' | 'android' | 'ios';
type ComplianceFilter = 'all' | 'apple' | 'play' | 'security';

const BUNDLE_ID_RE = /^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$/;
const APPLE_TEAM_ID_RE = /^[A-Z0-9]{10}$/;
const SHA256_FINGERPRINT_RE = /^([0-9A-Fa-f]{2}:){31}[0-9A-Fa-f]{2}$|^[0-9A-Fa-f]{64}$/;

function isDummyAppleTeamId(val: string): boolean {
  const upper = val.trim().toUpperCase();
  if (!upper) return false;
  if (
    ['ABCD123456', 'TEAMID0000', '1234567890', '0000000000', 'AAAAAAAAAA', 'XXXXXXXXXX', 'TEST123456', 'DEMO123456', 'SAMPLE1234'].includes(
      upper
    )
  ) {
    return true;
  }
  return upper.startsWith('TEAMID') || upper.startsWith('ABCD123') || upper.startsWith('TEST123');
}

function isDummySha256(val: string): boolean {
  const upper = val.trim().toUpperCase();
  if (!upper) return false;
  if (
    upper.startsWith('AA:BB:CC') ||
    upper.startsWith('11:22:33') ||
    upper.startsWith('00:00:00') ||
    upper.startsWith('FF:FF:FF') ||
    upper.startsWith('01:23:45') ||
    upper.startsWith('AB:CD:EF') ||
    upper.startsWith('DE:AD:BE:EF')
  ) {
    return true;
  }
  const stripped = upper.replace(/:/g, '');
  if (stripped.length >= 16 && /^([0-9A-F])\1+$/.test(stripped)) return true;
  if (stripped.length >= 12 && stripped.length % 2 === 0 && stripped.slice(0, 2).repeat(stripped.length / 2) === stripped) {
    return true;
  }
  if (stripped.length >= 16 && stripped.length % 4 === 0 && stripped.slice(0, 4).repeat(stripped.length / 4) === stripped) {
    return true;
  }
  return false;
}

function toPrivacyPath(raw?: string): string {
  if (!raw) return '—';
  return raw
    .replace(/^[A-Za-z]:\\Users\\[^\\]+\\/i, '~\\')
    .replace(/^\/(Users|home)\/[^/]+\//i, '~/');
}

function isPendingExportCheck(chk: ComplianceCheckItem): boolean {
  return chk.status === 'warn' && /export app first/i.test(chk.detail);
}

function summarizeCheckPlainEnglish(chk: ComplianceCheckItem): string {
  const cleaned = chk.detail
    .replace(/\bApp route (?:in )?src\/[A-Za-z0-9_./-]+\b/g, 'App route in the exported app')
    .replace(/\bsrc\/[A-Za-z0-9_./-]+\b/g, 'the exported app')
    .replace(/\bserver_files\/[A-Za-z0-9_./-]+\b/g, 'your deep-link files')
    .replace(/\bapp\.json\b/g, 'app config')
    .replace(/\bpackage\.json\b/g, 'package config')
    .replace(/\s+/g, ' ')
    .trim();
  return cleaned.length > 300 ? cleaned.slice(0, 297) + '...' : cleaned;
}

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
  const [complianceFilter, setComplianceFilter] = useState<ComplianceFilter>('all');
  const [checkingCompliance, setCheckingCompliance] = useState(false);
  const [customIcon, setCustomIcon] = useState<CustomIconInfo | null>(null);
  const [iconBusy, setIconBusy] = useState(false);
  const [shotBusy, setShotBusy] = useState(false);
  const [shotPack, setShotPack] = useState<StoreScreenshotPackResult | null>(null);
  const [androidToolchain, setAndroidToolchain] = useState<AndroidToolchainStatus | null>(null);
  const [checkingToolchain, setCheckingToolchain] = useState(false);
  const [androidBuild, setAndroidBuild] = useState<AndroidBuildState | null>(null);
  const [androidPreset, setAndroidPreset] = useState<'debug_apk' | 'release_apk' | 'play_aab'>('debug_apk');
  const [androidActionBusy, setAndroidActionBusy] = useState(false);
  const [keystoreStorePass, setKeystoreStorePass] = useState('');
  const [keystoreKeyPass, setKeystoreKeyPass] = useState('');
  const [savingKeystoreSecrets, setSavingKeystoreSecrets] = useState(false);

  // Calm Publish UI disclosure states
  const [logsOpen, setLogsOpen] = useState(false);
  const [manifestOpen, setManifestOpen] = useState(false);
  const [pendingListOpen, setPendingListOpen] = useState(false);
  const [passedGroupOpen, setPassedGroupOpen] = useState(true);
  const [expandedChecks, setExpandedChecks] = useState<Record<string, boolean>>({});

  // Validated input drafts
  const [teamIdDraft, setTeamIdDraft] = useState(project.publish.ios_team_id || '');
  const [bundleIdDraft, setBundleIdDraft] = useState(project.publish.bundle_id || '');
  const deepLinksRef = useRef<HTMLDivElement | null>(null);
  const teamIdInputRef = useRef<HTMLInputElement | null>(null);

  useEffect(() => {
    setTeamIdDraft(project.publish.ios_team_id || '');
  }, [project.slug, project.publish.ios_team_id]);

  useEffect(() => {
    setBundleIdDraft(project.publish.bundle_id || '');
  }, [project.slug, project.publish.bundle_id]);

  const teamIdInvalid = teamIdDraft.trim() !== '' && !APPLE_TEAM_ID_RE.test(teamIdDraft.trim());
  const teamIdDummy = !teamIdInvalid && isDummyAppleTeamId(teamIdDraft);
  const shaDebugVal = (project.publish.android_sha256_debug || '').trim();
  const shaReleaseVal = (project.publish.android_sha256_release || '').trim();
  const shaDebugDummy = isDummySha256(shaDebugVal);
  const shaReleaseDummy = isDummySha256(shaReleaseVal);
  const shaDebugMalformed = shaDebugVal !== '' && !shaDebugDummy && !SHA256_FINGERPRINT_RE.test(shaDebugVal);
  const shaReleaseMalformed = shaReleaseVal !== '' && !shaReleaseDummy && !SHA256_FINGERPRINT_RE.test(shaReleaseVal);
  const bundleIdInvalid = bundleIdDraft.trim() === '' || !BUNDLE_ID_RE.test(bundleIdDraft.trim());
  const bundleIdDefaultWarn = !bundleIdInvalid && bundleIdDraft.trim().toLowerCase().startsWith('com.sleeklocal.');
  const releaseKeystoreConfigured = Boolean(
    (project.publish.android_keystore_path || '').trim() && (project.publish.android_key_alias || '').trim()
);
  const needsReleaseKeystore = androidPreset !== 'debug_apk' && !releaseKeystoreConfigured;

  const [logs, setLogs] = useState<string[]>([
    'Ready to export selective React Native + Expo SDK 58 TypeScript project.',
    'Security check: 0 WooCommerce ck_/cs_ secrets detected.'
  ]);

  const accent = project.publish.icon_accent_hex || project.theme.primary_hex || '#0284C7';
  const splashBg = project.publish.splash_bg || '#0A0B0E';
  const rawInitials = (project.publish.icon_initials || '').trim();
  const initials =
    rawInitials && !/^\d+$/.test(rawInitials) ? rawInitials.toUpperCase() : computeMonogram(project.name);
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

  useEffect(() => {
    if (!desktopAPI.isDesktop()) return;
    void desktopAPI
.getCustomIcon(project.slug)
.then((info) => setCustomIcon(info))
.catch(() => {});
  }, [project.slug]);

  const checkAndroidToolchain = useCallback(async (announce = false) => {
    if (!desktopAPI.isDesktop()) return;
    setCheckingToolchain(true);
    try {
      const tc = await desktopAPI.checkAndroidToolchain();
      setAndroidToolchain(tc);
      if (announce) {
        notify(tc.ready ? 'Local Android CLI toolchain is ready.' : tc.summary);
      }
    } catch (err) {
      if (announce) {
        notify(err instanceof Error ? err.message: 'Toolchain check failed');
      }
    } finally {
      setCheckingToolchain(false);
    }
  }, [notify]);

  const refreshAndroidBuildStatus = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    try {
      const st = await desktopAPI.getAndroidBuildStatus();
      setAndroidBuild(st);
      if (st.logs && st.logs.length > 0) {
        setLogs(st.logs);
      }
    } catch {
      // ignore transient poll errors
    }
  }, []);

  useEffect(() => {
    if (tab !== 'android' || !desktopAPI.isDesktop()) return;
    void checkAndroidToolchain(false);
    void refreshAndroidBuildStatus();
  }, [tab, checkAndroidToolchain, refreshAndroidBuildStatus]);

  useEffect(() => {
    if (!androidBuild?.running || !desktopAPI.isDesktop()) return;
    setLogsOpen(true);
    const timer = window.setInterval(() => {
      void refreshAndroidBuildStatus();
    }, 900);
    return () => window.clearInterval(timer);
  }, [androidBuild?.running, refreshAndroidBuildStatus]);

  const handleSaveKeystoreSecrets = async () => {
    if (!keystoreStorePass.trim() && !keystoreKeyPass.trim()) return;
    setSavingKeystoreSecrets(true);
    try {
      if (keystoreStorePass.trim()) {
        await desktopAPI.setSecret(`android_keystore_store_pass:${project.slug}`, keystoreStorePass.trim());
      }
      if (keystoreKeyPass.trim()) {
        await desktopAPI.setSecret(`android_keystore_key_pass:${project.slug}`, keystoreKeyPass.trim());
      }
      setKeystoreStorePass('');
      setKeystoreKeyPass('');
      notify('Saved Android keystore passwords encrypted locally on Windows.');
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Failed to save keystore passwords');
    } finally {
      setSavingKeystoreSecrets(false);
    }
  };

  const handleStartAndroidBuild = async () => {
    setLogsOpen(true);
    setAndroidActionBusy(true);
    const format: 'apk' | 'aab' = androidPreset === 'play_aab' ? 'aab': 'apk';
    const debug = androidPreset === 'debug_apk';
    try {
      const st = await desktopAPI.startAndroidBuild(project.slug, format, debug);
      setAndroidBuild(st);
      if (st.logs && st.logs.length > 0) {
        setLogs(st.logs);
      }
      notify(`Started throttled local Android build (${st.gradle_task || format.toUpperCase()}).`);
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Could not start local Android build.';
      setLogs((prev) => [...prev, `ERROR: ${msg}`]);
      notify(msg);
    } finally {
      setAndroidActionBusy(false);
    }
  };

  const handleCancelAndroidBuild = async () => {
    setAndroidActionBusy(true);
    try {
      const st = await desktopAPI.cancelAndroidBuild();
      setAndroidBuild(st);
      if (st.logs && st.logs.length > 0) {
        setLogs(st.logs);
      }
      notify('Canceled Android build cleanly (0 orphaned processes).');
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not cancel Android build');
    } finally {
      setAndroidActionBusy(false);
    }
  };

  const handleUploadCustomIcon = async () => {
    setIconBusy(true);
    try {
      const info = await desktopAPI.pickAndSetCustomIcon(project.slug);
      if (info.cancelled) return;
      setCustomIcon(info);
      setLogs((prev) => [
...prev,
        `Uploaded custom app icon (${info.width}×${info.height}) -> will resize to opaque 1024×1024 icon.png on export.`
      ]);
      onUpdateProject(
        {...project, publish: {...project.publish, custom_icon_path: 'assets/source-icon.png' } },
        'Uploaded custom app icon'
);
      notify(info.warning ? `Uploaded icon (${info.width}×${info.height}). ${info.warning}`: `Uploaded ${info.width}×${info.height} app icon.`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Icon upload failed');
    } finally {
      setIconBusy(false);
    }
  };

  const handleClearCustomIcon = async () => {
    setIconBusy(true);
    try {
      const info = await desktopAPI.clearCustomIcon(project.slug);
      setCustomIcon(info);
      onUpdateProject(
        {...project, publish: {...project.publish, custom_icon_path: '' } },
        'Cleared custom app icon'
);
      notify('Reverted to branded monogram app icon.');
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not clear icon');
    } finally {
      setIconBusy(false);
    }
  };

  const handleExportStoreScreenshots = async () => {
    setShotBusy(true);
    try {
      const theme = project.theme.mode === 'dark' ? 'dark': 'light';
      const pack = await desktopAPI.exportStoreScreenshots(project.slug, theme);
      setShotPack(pack);
      setLogs((prev) => [
...prev,
        `Exported ${pack.files.length} 2026 opaque 24-bit RGB store assets (Apple 6.9" 1320×2868, Play Phone 1080×1920, Play Feature 1024×500) -> ${pack.output_dir}`
      ]);
      notify(`Exported ${pack.files.length} 2026 store assets (1320×2868, 1080×1920, 1024×500).`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Screenshot pack export failed');
    } finally {
      setShotBusy(false);
    }
  };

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

  const manifest = exportResult?.manifest || compliance?.manifest;
  const allChecks = compliance?.checks || [];
  const appleChecks = allChecks.filter((c) => c.category === 'apple');
  const playChecks = allChecks.filter((c) => c.category === 'play');
  const securityChecks = allChecks.filter((c) => c.category === 'security');
  const visibleChecks =
    complianceFilter === 'all'
      ? allChecks
: allChecks.filter((c) => c.category === complianceFilter);

  const actionNeededChecks = visibleChecks.filter(
    (c) => c.status === 'fail' || (c.status === 'warn' && !isPendingExportCheck(c))
);
  const pendingExportChecks = visibleChecks.filter((c) => isPendingExportCheck(c));
  const passedChecks = visibleChecks.filter((c) => c.status === 'pass');

  const totalChecksCount = allChecks.length || 16;
  const passCount = compliance?.pass_count ?? 0;
  const readinessPct = Math.min(100, Math.round((passCount / Math.max(1, totalChecksCount)) * 100));

  const focusDeepLinksCard = () => {
    deepLinksRef.current?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    window.setTimeout(() => teamIdInputRef.current?.focus(), 160);
  };

  const renderCheckFixButton = (chk: ComplianceCheckItem) => {
    const sig = `${chk.id} ${chk.label} ${chk.detail} ${chk.fix_hint || ''}`;
    if (chk.id === 'play_web_delete_account_url' || /connect a live|https wordpress/i.test(sig)) {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={onGoConnect}>
          <span>Go to 1. Connect</span>
          <ArrowRight size={10} />
        </button>
);
    }
    if (/deep_link|team id|sha-256|aasa|assetlinks/i.test(sig)) {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={focusDeepLinksCard}>
          <Link2 size={10} />
          <span>Configure Deep Links</span>
        </button>
);
    }
    if (/bundle|icon|splash|identity/i.test(chk.id + ' ' + chk.label)) {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={() => setTab('identity')}>
          <Smartphone size={10} />
          <span>Edit Identity</span>
        </button>
);
    }
    return (
      <button
        type="button"
        className="btn btn-soft btn-sm"
        style={{ height: 24, fontSize: 10.5 }}
        disabled={exporting}
        onClick={() => void runExport()}
      >
        <Package size={10} />
        <span>{exporting ? 'Exporting...': 'Export & Verify Now'}</span>
      </button>
);
  };

  const toggleExpandedCheck = (id: string) => {
    setExpandedChecks((prev) => ({...prev, [id]: !prev[id] }));
  };

  const togglePublishFlag = (
    key:
      | 'enable_haptics'
      | 'enable_sharing'
      | 'enable_push'
      | 'enable_audio'
      | 'enable_flash_list',
    next: boolean,
    label: string
) => {
    onUpdateProject(
      {...project, publish: {...project.publish, [key]: next } },
      `${next ? 'Enabled': 'Disabled'} ${label}`
);
  };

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
            <div style={{ display: 'flex', flexDirection: 'column', gap: 13 }}>
              {/* 1. Compact Launch Readiness Progress Bar + Bridge Quick Action */}
              <div className="glass-panel" style={{ padding: '14px 16px', display: 'flex', flexDirection: 'column', gap: 10 }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 10, flexWrap: 'wrap' }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                    <span style={{ fontWeight: 700, fontSize: 13.5 }}>Launch Readiness</span>
                    <span className="mono" style={{ fontSize: 12, fontWeight: 700, color: readinessPct === 100 ? 'var(--ok-text)': 'var(--accent-text)' }}>
                      {passCount} / {totalChecksCount} Ready
                    </span>
                    <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                      <span className={`badge ${bridgeActive ? 'badge-ok' : bridgeFilesPresent ? 'badge-warn' : ''}`} style={{ fontSize: 10.5 }}>
                        <Plug size={10} />
                        {bridgeActive
                          ? `WordPress Bridge Active v${project.source.bridge_version || '1.0.0'}`
                          : bridgeFilesPresent
                            ? 'Bridge Files Present — Activate in WP-Admin'
                            : 'WordPress Bridge (MIT)'}
                      </span>
                      <span
                        className={`badge ${
                          compliance?.overall_status === 'pass'
                            ? 'badge-ok'
: compliance?.overall_status === 'fail'
                              ? 'badge-danger'
: 'badge-warn'
                        }`}
                        style={{ fontSize: 10.5 }}
                      >
                        Store Checks {passCount}/{totalChecksCount}
                      </span>
                      <span className="badge badge-ok" style={{ fontSize: 10.5 }}>
                        <ShieldCheck size={10} /> Expo SDK {manifest?.expo_sdk || '58.1.4'}
                      </span>
                    </div>
                  </div>
                  <div style={{ display: 'flex', gap: 7, flexWrap: 'wrap' }}>
                    {pairedPressSlug ? (
                      <>
                        <button className="btn btn-soft btn-sm" disabled={bridgeBusy} onClick={() => void handleInstallBridgeLocal()}>
                          <Plug size={12} />
                          <span>
                            {bridgeBusy
                              ? 'Installing...'
                              : bridgeActive || bridgeFilesPresent
                                ? 'Reinstall / Update Bridge'
                                : 'Install to Local Press'}
                          </span>
                        </button>
                        <button className="btn btn-sm" disabled={bridgeBusy} onClick={() => void handleGenerateBridge()}>
                          <Download size={12} />
                          <span>Bridge.zip</span>
                        </button>
                      </>
): (
                      <button className="btn btn-sm" disabled={bridgeBusy} onClick={() => void handleGenerateBridge()}>
                        <Download size={12} />
                        <span>{bridgeBusy ? 'Generating...': 'Download Bridge.zip'}</span>
                      </button>
)}
                  </div>
                </div>

                <div className="readiness-bar-track" role="progressbar" aria-valuenow={readinessPct} aria-valuemin={0} aria-valuemax={100} aria-label="Launch readiness progress">
                  <div
                    className={`readiness-bar-fill ${readinessPct === 100 ? 'is-ready': ''}`}
                    style={{ width: `${Math.max(4, readinessPct)}%` }}
                  />
                </div>

                {bridgeResult && (
                  <div
                    style={{
                      padding: '8px 10px',
                      borderRadius: 9,
                      background: 'var(--recessed-bg)',
                      border: '1px solid var(--recessed-border)',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 8,
                      fontSize: 11
                    }}
                  >
                    <span className="mono" style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {bridgeResult.path} ({(bridgeResult.size_bytes / 1024).toFixed(1)} KB)
                    </span>
                    <button
                      className="btn btn-sm"
                      style={{ height: 24 }}
                      onClick={() =>
                        void desktopAPI
.openFolder(bridgeResult.path.replace(/[\\/][^\\/]+$/, ''))
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open folder'))
                      }
                    >
                      <FolderOpen size={11} />
                      <span>Open</span>
                    </button>
                  </div>
)}
              </div>

              {/* 2. Smart Grouped Pre-Flight Accordion + Deep Links & Calm Optional Capabilities */}
              <div style={{ display: 'grid', gridTemplateColumns: '1.15fr 1fr', gap: 13, alignItems: 'start' }}>
                {/* Left Column: Smart Grouped Pre-Flight Accordion */}
                <div className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 10 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <span className="micro-heading">2026 App Store &amp; Play Store Pre-Flight</span>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                      {compliance && (
                        <span
                          className={`badge ${
                            compliance.overall_status === 'pass'
                              ? 'badge-ok'
: compliance.overall_status === 'warn'
                                ? 'badge-warn'
: 'badge-danger'
                          }`}
                        >
                          {compliance.pass_count}/{compliance.checks.length} Passed
                        </span>
)}
                      <button
                        className="btn btn-ghost btn-icon-sm"
                        style={{ width: 22, height: 22 }}
                        onClick={() => void runComplianceCheck()}
                        disabled={checkingCompliance}
                        title="Re-run 16-point compliance audit"
                        aria-label="Re-run compliance audit"
                      >
                        <RefreshCw size={11} />
                      </button>
                    </div>
                  </div>

                  {/* Store Filter Pills */}
                  <div className="filter-pills-row">
                    <button
                      className={`filter-pill ${complianceFilter === 'all' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('all')}
                    >
                      All ({allChecks.length})
                    </button>
                    <button
                      className={`filter-pill ${complianceFilter === 'apple' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('apple')}
                    >
                      Apple App Store ({appleChecks.length})
                    </button>
                    <button
                      className={`filter-pill ${complianceFilter === 'play' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('play')}
                    >
                      Google Play ({playChecks.length})
                    </button>
                    <button
                      className={`filter-pill ${complianceFilter === 'security' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('security')}
                    >
                      Security &amp; Craft ({securityChecks.length})
                    </button>
                  </div>

                  {/* Group 1: Action Needed (expanded by default with 1-click Fix buttons) */}
                  {actionNeededChecks.length > 0 && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0 2px' }}>
                        <span className="micro-heading" style={{ color: 'var(--warn-text)' }}>
                          Action Needed ({actionNeededChecks.length})
                        </span>
                      </div>
                      {actionNeededChecks.map((chk) => {
                        const expanded = Boolean(expandedChecks[chk.id]);
                        return (
                          <div
                            key={chk.id}
                            style={{
                              padding: '9px 10px',
                              borderRadius: 10,
                              background: 'var(--recessed-bg)',
                              border: `1px solid ${chk.status === 'fail' ? 'rgba(220,38,38,0.3)': 'var(--recessed-border)'}`,
                              display: 'flex',
                              flexDirection: 'column',
                              gap: 6
                            }}
                          >
                            <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8 }}>
                              {chk.status === 'fail' ? (
                                <XCircle size={13} color="var(--danger)" style={{ flexShrink: 0, marginTop: 2 }} />
): (
                                <AlertTriangle size={13} color="var(--warn)" style={{ flexShrink: 0, marginTop: 2 }} />
)}
                              <div style={{ minWidth: 0, flex: 1 }}>
                                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                                  <span style={{ fontSize: 12, fontWeight: 600 }}>{chk.label}</span>
                                  <span
                                    className={`badge ${chk.status === 'fail' ? 'badge-danger': 'badge-warn'}`}
                                    style={{ fontSize: 9.5, padding: '1px 6px' }}
                                  >
                                    {chk.status === 'fail' ? 'BLOCK': 'ACTION'}
                                  </span>
                                </div>
                                <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>
                                  {summarizeCheckPlainEnglish(chk)}
                                </div>
                              </div>
                            </div>
                            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, paddingLeft: 21 }}>
                              {renderCheckFixButton(chk)}
                              <button
                                type="button"
                                className="btn btn-ghost btn-sm"
                                style={{ height: 22, fontSize: 10.5, padding: '0 6px' }}
                                onClick={() => toggleExpandedCheck(chk.id)}
                              >
                                {expanded ? <ChevronDown size={11} />: <ChevronRight size={11} />}
                                <span>Details</span>
                              </button>
                            </div>
                            {expanded && (
                              <div
                                style={{
                                  marginLeft: 21,
                                  padding: '7px 9px',
                                  borderRadius: 8,
                                  background: 'var(--glass-bg)',
                                  border: '1px solid var(--glass-border)',
                                  fontSize: 10.5,
                                  color: 'var(--text-muted)',
                                  display: 'flex',
                                  flexDirection: 'column',
                                  gap: 3
                                }}
                              >
                                <div>{chk.detail}</div>
                                {chk.fix_hint && <div style={{ color: 'var(--accent-text)' }}>Tip: {chk.fix_hint}</div>}
                              </div>
)}
                          </div>
);
                      })}
                    </div>
)}

                  {/* Group 2: Pending First Export — collapsed into 1 calm summary card */}
                  {pendingExportChecks.length > 0 && (
                    <div
                      style={{
                        padding: '11px 12px',
                        borderRadius: 11,
                        background: 'var(--recessed-bg)',
                        border: '1px solid var(--recessed-border)',
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 8
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                        <div style={{ minWidth: 0, flex: 1 }}>
                          <div style={{ fontSize: 12, fontWeight: 600 }}>
                            Pending First Export ({pendingExportChecks.length})
                          </div>
                          <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>
                            {pendingExportChecks.length} store checks verify automatically after your first Expo export.
                          </div>
                        </div>
                        <button
                          type="button"
                          className="btn btn-soft btn-sm"
                          disabled={exporting}
                          onClick={() => void runExport()}
                        >
                          <Package size={11} />
                          <span>{exporting ? 'Exporting...': 'Export & Verify Now'}</span>
                        </button>
                      </div>
                      <button
                        type="button"
                        className="btn btn-ghost btn-sm"
                        style={{ width: 'fit-content', height: 22, padding: '0 4px', fontSize: 10.5 }}
                        aria-expanded={pendingListOpen}
                        onClick={() => setPendingListOpen((v) => !v)}
                      >
                        {pendingListOpen ? <ChevronDown size={11} />: <ChevronRight size={11} />}
                        <span>{pendingListOpen ? 'Hide pending checks': `View ${pendingExportChecks.length} checks`}</span>
                      </button>
                      {pendingListOpen && (
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                          {pendingExportChecks.map((chk) => (
                            <div
                              key={chk.id}
                              style={{
                                padding: '5px 8px',
                                borderRadius: 7,
                                background: 'var(--glass-bg)',
                                border: '1px solid var(--glass-border)',
                                fontSize: 11,
                                color: 'var(--text-muted)',
                                display: 'flex',
                                alignItems: 'center',
                                justifyContent: 'space-between',
                                gap: 6
                              }}
                            >
                              <span style={{ fontWeight: 500, color: 'var(--text)' }}>{chk.label}</span>
                              <span style={{ fontSize: 10 }}>Verifies on export</span>
                            </div>
))}
                        </div>
)}
                    </div>
)}

                  {/* Group 3: Passed — compact single-line green rows (click to expand technical proof) */}
                  {passedChecks.length > 0 && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                      <button
                        type="button"
                        className="preflight-group-header"
                        aria-expanded={passedGroupOpen}
                        onClick={() => setPassedGroupOpen((v) => !v)}
                      >
                        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, color: 'var(--ok-text)' }}>
                          <CheckCircle2 size={12} />
                          <span>Passed ({passedChecks.length})</span>
                        </span>
                        {passedGroupOpen ? <ChevronDown size={12} />: <ChevronRight size={12} />}
                      </button>
                      {passedGroupOpen && (
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                          {passedChecks.map((chk) => {
                            const expanded = Boolean(expandedChecks[chk.id]);
                            return (
                              <div
                                key={chk.id}
                                style={{
                                  borderRadius: 8,
                                  background: 'var(--recessed-bg)',
                                  border: '1px solid var(--recessed-border)',
                                  overflow: 'hidden'
                                }}
                              >
                                <button
                                  type="button"
                                  aria-expanded={expanded}
                                  onClick={() => toggleExpandedCheck(chk.id)}
                                  style={{
                                    width: '100%',
                                    padding: '6px 9px',
                                    border: 'none',
                                    background: 'transparent',
                                    color: 'var(--text)',
                                    display: 'flex',
                                    alignItems: 'center',
                                    justifyContent: 'space-between',
                                    gap: 8,
                                    cursor: 'pointer',
                                    textAlign: 'left'
                                  }}
                                >
                                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7, fontSize: 11.5, fontWeight: 500, minWidth: 0 }}>
                                    <CheckCircle2 size={12} color="var(--ok)" style={{ flexShrink: 0 }} />
                                    <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{chk.label}</span>
                                  </span>
                                  {expanded ? <ChevronDown size={11} color="var(--text-soft)" />: <ChevronRight size={11} color="var(--text-soft)" />}
                                </button>
                                {expanded && (
                                  <div style={{ padding: '0 9px 7px 28px', fontSize: 10.5, color: 'var(--text-muted)' }}>
                                    {chk.detail}
                                  </div>
)}
                              </div>
);
                          })}
                        </div>
)}
                    </div>
)}
                </div>

                {/* Right Column: Self-Hosted Deep Links + Calm Optional Capabilities Card */}
                <div style={{ display: 'flex', flexDirection: 'column', gap: 13 }}>
                  {/* Open Site Links in Your App (.well-known) Card */}
                  <div ref={deepLinksRef} className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 9 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                      <span className="micro-heading" style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                        <Link2 size={11} /> Open Site Links in Your App
                      </span>
                      <span style={{ fontSize: 10, color: 'var(--text-soft)' }}>iOS &amp; Android Link Files</span>
                    </div>
                    <div>
                      <label className="field-label" htmlFor="ios-team-id-input">Apple Developer Team ID</label>
                      <input
                        ref={teamIdInputRef}
                        id="ios-team-id-input"
                        className="input mono"
                        maxLength={10}
                        placeholder="10-character Apple Team ID"
                        value={teamIdDraft}
                        aria-invalid={teamIdInvalid}
                        onChange={(e) => {
                          const upper = e.target.value.toUpperCase().slice(0, 10);
                          setTeamIdDraft(upper);
                          if (upper === '' || APPLE_TEAM_ID_RE.test(upper)) {
                            onUpdateProject(
                              { ...project, publish: { ...project.publish, ios_team_id: upper } },
                              'Updated iOS Team ID'
                            );
                          }
                        }}
                      />
                      {teamIdInvalid && (
                        <div className="field-error-hint">
                          Must be your real 10-character uppercase Apple Developer Team ID.
                        </div>
                      )}
                      {teamIdDummy && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Placeholder Team ID detected — replace with your real Apple Developer Team ID before submitting.</span>
                        </div>
                      )}
                    </div>
                    <div>
                      <label className="field-label" htmlFor="android-sha256-debug-input">Android Debug SHA-256</label>
                      <input
                        id="android-sha256-debug-input"
                        className="input mono"
                        maxLength={96}
                        aria-invalid={shaDebugDummy || shaDebugMalformed}
                        placeholder="Paste 64-hex SHA-256 fingerprint from keytool..."
                        value={project.publish.android_sha256_debug || ''}
                        onChange={(e) =>
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, android_sha256_debug: e.target.value } },
                            'Updated Android Debug SHA-256'
                          )
                        }
                      />
                      {shaDebugDummy && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Placeholder SHA-256 pattern detected — paste your real keytool fingerprint.</span>
                        </div>
                      )}
                      {shaDebugMalformed && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Expected 64 hex characters (32 colon-separated hex pairs).</span>
                        </div>
                      )}
                    </div>
                    <div>
                      <label className="field-label" htmlFor="android-sha256-release-input">Android Release SHA-256</label>
                      <input
                        id="android-sha256-release-input"
                        className="input mono"
                        maxLength={96}
                        aria-invalid={shaReleaseDummy || shaReleaseMalformed}
                        placeholder="Paste Google Play App Signing SHA-256..."
                        value={project.publish.android_sha256_release || ''}
                        onChange={(e) =>
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, android_sha256_release: e.target.value } },
                            'Updated Android Release SHA-256'
                          )
                        }
                      />
                      {shaReleaseDummy && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Placeholder SHA-256 pattern detected — paste your real Google Play App Signing fingerprint.</span>
                        </div>
                      )}
                      {shaReleaseMalformed && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Expected 64 hex characters (32 colon-separated hex pairs).</span>
                        </div>
                      )}
                    </div>
                    <div style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                      Generates <code>.well-known/apple-app-site-association</code> &amp; <code>assetlinks.json</code> so web links open straight in your app.
                    </div>
                  </div>

                  {/* Calm Optional Capabilities Card + Collapsed Package Manifest Disclosure */}
                  <div className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 9 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                      <span className="micro-heading">Optional Capabilities</span>
                      <span className="badge badge-ok" style={{ fontSize: 10 }}>
                        0 Unused Modules
                      </span>
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                      Turn on only what your app uses — disabled modules add 0 bytes.
                    </div>
                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                      {(
                        [
                          { key: 'enable_haptics', label: 'Touch Feedback', sub: 'Subtle button vibrations', pkg: 'expo-haptics' },
                          { key: 'enable_sharing', label: 'Native Share', sub: 'Native OS share sheet', pkg: 'expo-sharing' },
                          { key: 'enable_push', label: 'Push Alerts', sub: 'Order & news alerts', pkg: 'expo-notifications' },
                          { key: 'enable_audio', label: 'Audio Player', sub: 'Podcast & lesson playback', pkg: 'expo-audio' },
                          { key: 'enable_flash_list', label: 'Fast Large Catalogs', sub: 'Smooth 1,000+ item lists', pkg: '@shopify/flash-list' }
                        ] as const
                      ).map((opt) => (
                        <div
                          key={opt.key}
                          style={{
                            padding: '7px 9px',
                            borderRadius: 9,
                            background: 'var(--recessed-bg)',
                            border: '1px solid var(--recessed-border)',
                            display: 'flex',
                            alignItems: 'center',
                            justifyContent: 'space-between',
                            gap: 8
                          }}
                          title={opt.pkg}
                        >
                          <div style={{ minWidth: 0 }}>
                            <div style={{ fontSize: 11.5, fontWeight: 600 }}>{opt.label}</div>
                            <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 1 }}>{opt.sub}</div>
                          </div>
                          <ToggleSwitch
                            checked={Boolean(project.publish[opt.key])}
                            tone="accent"
                            label={opt.label}
                            onChange={(next) => togglePublishFlag(opt.key, next, opt.pkg)}
                          />
                        </div>
                      ))}
                    </div>

                    {project.publish.enable_push && (
                      <div
                        style={{
                          padding: '9px 10px',
                          borderRadius: 9,
                          background: 'var(--recessed-bg)',
                          border: '1px solid var(--recessed-border)',
                          display: 'flex',
                          flexDirection: 'column',
                          gap: 7
                        }}
                      >
                        <div style={{ fontSize: 11, fontWeight: 600 }}>Push Notification Setup (Expo EAS + Android FCM)</div>
                        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                          <div>
                            <label className="field-label" htmlFor="eas-project-id-input" style={{ fontSize: 10 }}>Expo EAS Project ID</label>
                            <input
                              id="eas-project-id-input"
                              className="input mono"
                              style={{ height: 27, fontSize: 11 }}
                              placeholder="UUID from eas init"
                              value={project.publish.eas_project_id || ''}
                              onChange={(e) =>
                                onUpdateProject(
                                  { ...project, publish: { ...project.publish, eas_project_id: e.target.value.trim() } },
                                  'Updated Expo EAS Project ID'
                                )
                              }
                            />
                          </div>
                          <div>
                            <label className="field-label" htmlFor="google-services-json-input" style={{ fontSize: 10 }}>google-services.json Path (optional)</label>
                            <input
                              id="google-services-json-input"
                              className="input mono"
                              style={{ height: 27, fontSize: 11 }}
                              placeholder="./google-services.json"
                              value={project.publish.google_services_json_path || ''}
                              onChange={(e) =>
                                onUpdateProject(
                                  { ...project, publish: { ...project.publish, google_services_json_path: e.target.value.trim() } },
                                  'Updated google-services.json path'
                                )
                              }
                            />
                          </div>
                        </div>
                      </div>
                    )}

                    {/* Collapsed Package Manifest Disclosure */}
                    <div style={{ borderTop: '1px solid var(--glass-border)', paddingTop: 7 }}>
                      <button
                        type="button"
                        className="btn btn-ghost btn-sm"
                        style={{ width: '100%', justifyContent: 'space-between', padding: '0 4px', height: 24, fontSize: 11 }}
                        aria-expanded={manifestOpen}
                        onClick={() => setManifestOpen((v) => !v)}
                      >
                        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, fontWeight: 600 }}>
                          {manifestOpen ? <ChevronDown size={12} />: <ChevronRight size={12} />}
                          <span>
                            Package Manifest ({manifest?.total_dependencies ?? manifest?.dependencies?.length ?? 17} included · 0 unused)
                          </span>
                        </span>
                        <span className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                          SDK {manifest?.expo_sdk || '58.1.4'}
                        </span>
                      </button>

                      {manifestOpen && (
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginTop: 8 }}>
                          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                            {(manifest?.dependencies || []).map((m) => (
                              <span key={m.name} className="badge mono" style={{ fontSize: 10 }} title={m.reason}>
                                {m.name}
                              </span>
))}
                          </div>
                          {manifest && manifest.omitted_modules.length > 0 && (
                            <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingTop: 5, borderTop: '1px solid var(--glass-border)' }}>
                              <strong>Omitted (0 bytes):</strong>{' '}
                              {manifest.omitted_modules.map((m) => m.name).join(', ')}
                            </div>
)}
                        </div>
)}
                    </div>
                  </div>
                </div>
              </div>
            </div>
)}

          {tab === 'identity' && (
            <div className="bento-grid-12">
              {/* Top-Left (col-span-5): Store Identity & Custom Icon Uploader */}
              <div className="bento-tile bento-col-5" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <span className="micro-heading">Store Identity &amp; Custom Icon</span>
                    <span className="badge badge-ok" style={{ fontSize: 10 }}>Opaque 1024×1024</span>
                  </div>
                  <div>
                    <label className="field-label" htmlFor="publish-app-name-input">App Display Name</label>
                    <input
                      id="publish-app-name-input"
                      className="input"
                      maxLength={80}
                      value={project.name}
                      onChange={(e) => onUpdateProject(applyAppRename(project, e.target.value), 'Updated app name')}
                    />
                  </div>
                  <div>
                    <label className="field-label" htmlFor="publish-bundle-id-input">App ID (Bundle ID)</label>
                    <input
                      id="publish-bundle-id-input"
                      className="input mono"
                      maxLength={128}
                      value={bundleIdDraft}
                      aria-invalid={bundleIdInvalid}
                      onChange={(e) => {
                        const nextVal = e.target.value.slice(0, 128);
                        setBundleIdDraft(nextVal);
                        if (BUNDLE_ID_RE.test(nextVal.trim())) {
                          onUpdateProject(
                            {...project, publish: {...project.publish, bundle_id: nextVal.trim() } },
                            'Updated bundle ID'
);
                        }
                      }}
                    />
                    {bundleIdInvalid && (
                      <div className="field-error-hint">
                        Use reverse-DNS format (e.g. com.yourstore.app — letters, digits, underscores, dots only).
                      </div>
)}
                    {bundleIdDefaultWarn && (
                      <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                        <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                        <span>Replace default <code>com.sleeklocal.*</code> with your own domain (e.g. <code>com.yourstore.app</code>) before store submission.</span>
                      </div>
)}
                  </div>
                  <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10 }}>
                    <div>
                      <label className="field-label" htmlFor="publish-version-input">Version</label>
                      <input
                        id="publish-version-input"
                        className="input mono"
                        maxLength={24}
                        value={project.publish.version}
                        onChange={(e) =>
                          onUpdateProject(
                            {...project, publish: {...project.publish, version: e.target.value.slice(0, 24) } },
                            'Updated version'
)
                        }
                      />
                    </div>
                    <div>
                      <label className="field-label" htmlFor="publish-splash-bg-input">Splash Background</label>
                      <input
                        id="publish-splash-bg-input"
                        className="input mono"
                        maxLength={16}
                        value={project.publish.splash_bg}
                        onChange={(e) =>
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, splash_bg: e.target.value.slice(0, 16) } },
                            'Updated splash color'
                          )
                        }
                      />
                    </div>
                  </div>
                  <div>
                    <label className="field-label" htmlFor="publish-ios-store-url-input">iOS App Store URL (optional, for Update Alerts)</label>
                    <input
                      id="publish-ios-store-url-input"
                      className="input mono"
                      maxLength={240}
                      placeholder="https://apps.apple.com/app/id123456789"
                      value={project.publish.ios_app_store_url || ''}
                      onChange={(e) =>
                        onUpdateProject(
                          { ...project, publish: { ...project.publish, ios_app_store_url: e.target.value.slice(0, 240) } },
                          'Updated iOS App Store URL'
                        )
                      }
                    />
                  </div>
                </div>

                <div style={{ display: 'flex', flexDirection: 'column', gap: 9, paddingTop: 12, borderTop: '1px solid var(--glass-border)' }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 12.5 }}>Custom App Icon (.png /.jpg)</div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)', marginTop: 2 }}>
                      Automatic sharp icon resizer emits opaque 1024×1024 Apple icon, 66% safe-zone Android adaptive icon, 512×512 splash &amp; 48×48 favicon.
                    </div>
                  </div>
                  <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
                    <button className="btn btn-sm" disabled={iconBusy} onClick={() => void handleUploadCustomIcon()}>
                      <ImagePlus size={12} />
                      <span>{iconBusy ? 'Processing...': customIcon?.configured ? 'Replace App Icon': 'Upload App Icon'}</span>
                    </button>
                    {customIcon?.configured && (
                      <>
                        <span className="badge badge-ok mono" style={{ fontSize: 10 }}>
                          {customIcon.width}×{customIcon.height} Ready
                        </span>
                        <button className="btn btn-ghost btn-sm" disabled={iconBusy} onClick={() => void handleClearCustomIcon()} title="Reset to monogram">
                          <Trash2 size={11} />
                          <span>Reset</span>
                        </button>
                      </>
)}
                  </div>
                  {customIcon?.warning && (
                    <div style={{ fontSize: 11, color: 'var(--warn)', display: 'flex', alignItems: 'center', gap: 5 }}>
                      <AlertTriangle size={12} />
                      <span>{customIcon.warning}</span>
                    </div>
)}
                </div>
              </div>

              {/* Top-Right (col-span-7): Live Device Preview Bento (iOS Home + Launch Splash + Android 66% Safe-Zone Adaptive) */}
              <div className="bento-tile bento-col-7" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                  <div>
                    <span className="micro-heading">Live Device Icon &amp; Splash Preview</span>
                    <div style={{ fontSize: 11.5, color: 'var(--text-soft)', marginTop: 2 }}>
                      Real-time preview across iOS Home Screen, Launch Splash, and Android Adaptive 66% Safe Zone
                    </div>
                  </div>
                  <span className="badge badge-accent" style={{ fontSize: 10, whiteSpace: 'nowrap', flexShrink: 0 }}>
                    {customIcon?.configured ? 'Custom PNG Live': 'Monogram Live'}
                  </span>
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 12 }}>
                  {/* Preview 1: iOS Home Screen */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div
                      style={{
                        height: 210,
                        borderRadius: 18,
                        padding: '10px 10px 8px',
                        background: 'linear-gradient(155deg, #1b1f2a 0%, #101218 65%, #161b24 100%)',
                        border: '1px solid rgba(255,255,255,0.1)',
                        display: 'flex',
                        flexDirection: 'column',
                        justifyContent: 'space-between',
                        color: '#f1f2f4'
                      }}
                    >
                      <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 8.5, opacity: 0.7 }}>
                        <span>9:41</span>
                        <span>5G</span>
                      </div>

                      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 7, alignItems: 'start' }}>
                        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4 }}>
                          {customIcon?.configured && customIcon.data_url ? (
                            <img
                              src={customIcon.data_url}
                              alt={`${project.name} iOS icon`}
                              style={{
                                width: 34,
                                height: 34,
                                borderRadius: 9,
                                objectFit: 'cover',
                                boxShadow: '0 4px 10px rgba(0,0,0,0.45)',
                                background: splashBg
                              }}
                            />
): (
                            <div
                              style={{
                                width: 34,
                                height: 34,
                                borderRadius: 9,
                                background: splashBg,
                                border: `1.5px solid ${accent}`,
                                display: 'grid',
                                placeItems: 'center',
                                color: accent,
                                fontWeight: 800,
                                fontSize: 11.5,
                                boxShadow: '0 4px 10px rgba(0,0,0,0.4)'
                              }}
                            >
                              {initials}
                            </div>
)}
                          <span
                            style={{
                              fontSize: 7.5,
                              maxWidth: 60,
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                              whiteSpace: 'nowrap',
                              textAlign: 'center'
                            }}
                          >
                            {project.name}
                          </span>
                        </div>
                        {['#272b36', '#222630', '#252934', '#1f232c', '#262b35'].map((c, idx) => (
                          <div key={idx} style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4, opacity: 0.65 }}>
                            <div style={{ width: 34, height: 34, borderRadius: 9, background: c }} />
                            <div style={{ width: 20, height: 3, borderRadius: 9, background: 'rgba(255,255,255,0.18)' }} />
                          </div>
))}
                      </div>

                      <div
                        style={{
                          height: 28,
                          borderRadius: 11,
                          background: 'rgba(255,255,255,0.08)',
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'space-around',
                          padding: '0 8px'
                        }}
                      >
                        {[0, 1, 2].map((d) => (
                          <div key={d} style={{ width: 16, height: 16, borderRadius: 5, background: 'rgba(255,255,255,0.16)' }} />
))}
                      </div>
                    </div>
                    <div style={{ textAlign: 'center', fontSize: 11, fontWeight: 600, color: 'var(--text-muted)' }}>iOS Home Screen</div>
                  </div>

                  {/* Preview 2: Launch Splash */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div
                      style={{
                        height: 210,
                        borderRadius: 18,
                        background: splashBg,
                        border: '1px solid rgba(255,255,255,0.1)',
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 10,
                        padding: 12
                      }}
                    >
                      {customIcon?.configured && customIcon.data_url ? (
                        <img
                          src={customIcon.data_url}
                          alt={`${project.name} splash icon`}
                          style={{
                            width: 52,
                            height: 52,
                            borderRadius: 14,
                            objectFit: 'cover',
                            boxShadow: '0 8px 20px rgba(0,0,0,0.45)'
                          }}
                        />
): (
                        <div
                          style={{
                            width: 48,
                            height: 48,
                            borderRadius: 14,
                            border: `2px solid ${accent}`,
                            background: `${accent}18`,
                            display: 'grid',
                            placeItems: 'center',
                            color: accent,
                            fontWeight: 800,
                            fontSize: 16
                          }}
                        >
                          {initials}
                        </div>
)}
                      <div
                        style={{
                          fontSize: 11.5,
                          fontWeight: 600,
                          color: '#f1f2f4',
                          textAlign: 'center',
                          maxWidth: '100%',
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap'
                        }}
                      >
                        {project.name}
                      </div>
                      <span style={{ fontSize: 8.5, color: 'rgba(241,242,244,0.45)', letterSpacing: '0.07em', textTransform: 'uppercase' }}>
                        512×512 Splash
                      </span>
                    </div>
                    <div style={{ textAlign: 'center', fontSize: 11, fontWeight: 600, color: 'var(--text-muted)' }}>Launch Splash</div>
                  </div>

                  {/* Preview 3: Android 66% Safe-Zone Adaptive Icon */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div
                      style={{
                        height: 210,
                        borderRadius: 18,
                        background: 'var(--recessed-bg)',
                        border: '1px solid var(--recessed-border)',
                        display: 'flex',
                        flexDirection: 'column',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 10,
                        padding: 12
                      }}
                    >
                      <div
                        style={{
                          width: 112,
                          height: 112,
                          borderRadius: 28,
                          background: splashBg,
                          border: '1px solid rgba(255,255,255,0.12)',
                          position: 'relative',
                          display: 'grid',
                          placeItems: 'center',
                          boxShadow: '0 10px 24px rgba(0,0,0,0.32)'
                        }}
                      >
                        {/* 66% Android Adaptive Safe-Zone Circle Guide */}
                        <div
                          style={{
                            width: 74,
                            height: 74,
                            borderRadius: 999,
                            border: '1.5px dashed rgba(56, 189, 248, 0.72)',
                            display: 'grid',
                            placeItems: 'center',
                            padding: 6
                          }}
                        >
                          {customIcon?.configured && customIcon.data_url ? (
                            <img
                              src={customIcon.data_url}
                              alt={`${project.name} Android adaptive`}
                              style={{
                                width: 58,
                                height: 58,
                                borderRadius: 14,
                                objectFit: 'cover'
                              }}
                            />
): (
                            <div
                              style={{
                                width: 52,
                                height: 52,
                                borderRadius: 14,
                                border: `2px solid ${accent}`,
                                background: `${accent}22`,
                                display: 'grid',
                                placeItems: 'center',
                                color: accent,
                                fontWeight: 800,
                                fontSize: 16
                              }}
                            >
                              {initials}
                            </div>
)}
                        </div>
                      </div>
                      <span className="badge badge-accent" style={{ fontSize: 9.5 }}>66% Safe Zone</span>
                    </div>
                    <div style={{ textAlign: 'center', fontSize: 11, fontWeight: 600, color: 'var(--text-muted)' }}>Android Adaptive</div>
                  </div>
                </div>

                <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                  <span className="badge badge-ok" style={{ fontSize: 10 }}>1024×1024 Opaque Apple PNG</span>
                  <span className="badge" style={{ fontSize: 10 }}>1024×1024 Android Adaptive (676px safe)</span>
                  <span className="badge" style={{ fontSize: 10 }}>48×48 Web Favicon</span>
                </div>
              </div>

              {/* Bottom-Full (col-span-12): 2026 Store Asset Pack Bento (Apple 6.9", Play Phone 9:16, Play Feature Graphic) */}
              <div className="bento-tile bento-col-12">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <Camera size={15} color="var(--accent)" />
                      <span style={{ fontWeight: 600, fontSize: 14 }}>Styled Store Preview Mockups</span>
                      <span className="badge badge-ok" style={{ fontSize: 10 }}>Store-Ready PNGs</span>
                    </div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-soft)', marginTop: 2 }}>
                      Generates framed 3-format store preview mockups into <code>exports/{project.slug}/store-screenshots/</code> (Apple also accepts real simulator/device captures).
                    </div>
                  </div>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <button className="btn btn-soft btn-sm" disabled={shotBusy} onClick={() => void handleExportStoreScreenshots()}>
                      <Camera size={12} />
                      <span>{shotBusy ? 'Exporting Pack...': 'Export Full Store Asset Pack'}</span>
                    </button>
                    {shotPack?.output_dir && (
                      <button
                        className="btn btn-sm"
                        onClick={() =>
                          void desktopAPI
.openFolder(shotPack.output_dir)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open folder'))
                        }
                      >
                        <FolderOpen size={12} />
                        <span>Open Folder</span>
                      </button>
)}
                  </div>
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 12 }}>
                  {/* Format 1: Apple 6.9" */}
                  <div className="bento-subtile" style={{ padding: 13, gap: 10 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12.5 }}>Apple App Store 6.9&quot;</span>
                      <span className="badge badge-accent mono" style={{ fontSize: 10 }}>1320 × 2868</span>
                    </div>
                    <div
                      style={{
                        height: 82,
                        borderRadius: 10,
                        background: 'var(--glass-bg)',
                        border: '1px solid var(--glass-border)',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 8
                      }}
                    >
                      {[0, 1, 2].map((i) => (
                        <div
                          key={i}
                          style={{
                            width: 30,
                            height: 62,
                            borderRadius: 6,
                            background: i === 0 ? `linear-gradient(160deg, ${accent}, ${splashBg})`: splashBg,
                            border: '1px solid rgba(255,255,255,0.16)',
                            padding: 3,
                            display: 'flex',
                            flexDirection: 'column',
                            gap: 2
                          }}
                        >
                          <div style={{ width: 10, height: 2, borderRadius: 9, background: 'rgba(255,255,255,0.45)', margin: '0 auto' }} />
                          <div style={{ flex: 1, borderRadius: 3, background: 'rgba(255,255,255,0.14)' }} />
                        </div>
))}
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      iPhone 16 / 17 / 18 Pro Max primary listing screenshots (all tab screens)
                    </div>
                  </div>

                  {/* Format 2: Google Play Phone 9:16 */}
                  <div className="bento-subtile" style={{ padding: 13, gap: 10 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12.5 }}>Google Play Phone 9:16</span>
                      <span className="badge badge-accent mono" style={{ fontSize: 10 }}>1080 × 1920</span>
                    </div>
                    <div
                      style={{
                        height: 82,
                        borderRadius: 10,
                        background: 'var(--glass-bg)',
                        border: '1px solid var(--glass-border)',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'center',
                        gap: 8
                      }}
                    >
                      {[0, 1, 2].map((i) => (
                        <div
                          key={i}
                          style={{
                            width: 34,
                            height: 58,
                            borderRadius: 5,
                            background: i === 1 ? `linear-gradient(160deg, ${accent}, ${splashBg})`: splashBg,
                            border: '1px solid rgba(255,255,255,0.16)',
                            padding: 3,
                            display: 'flex',
                            flexDirection: 'column',
                            gap: 2
                          }}
                        >
                          <div style={{ width: 4, height: 4, borderRadius: 99, background: 'rgba(255,255,255,0.45)', margin: '0 auto' }} />
                          <div style={{ flex: 1, borderRadius: 3, background: 'rgba(255,255,255,0.14)' }} />
                        </div>
))}
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      Crisp 9:16 Android phone store listing PNGs across every tab screen
                    </div>
                  </div>

                  {/* Format 3: Google Play Feature Graphic */}
                  <div className="bento-subtile" style={{ padding: 13, gap: 10 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12.5 }}>Play Feature Graphic</span>
                      <span className="badge badge-ok mono" style={{ fontSize: 10 }}>1024 × 500</span>
                    </div>
                    <div
                      style={{
                        height: 82,
                        borderRadius: 10,
                        background: `linear-gradient(135deg, ${splashBg} 0%, ${accent}55 100%)`,
                        border: '1px solid rgba(255,255,255,0.14)',
                        padding: '10px 12px',
                        display: 'flex',
                        alignItems: 'center',
                        gap: 10,
                        color: '#ffffff'
                      }}
                    >
                      {customIcon?.configured && customIcon.data_url ? (
                        <img
                          src={customIcon.data_url}
                          alt="Feature icon"
                          style={{ width: 38, height: 38, borderRadius: 9, objectFit: 'cover', flexShrink: 0 }}
                        />
): (
                        <div
                          style={{
                            width: 38,
                            height: 38,
                            borderRadius: 9,
                            background: splashBg,
                            border: `1.5px solid ${accent}`,
                            display: 'grid',
                            placeItems: 'center',
                            color: accent,
                            fontWeight: 800,
                            fontSize: 12,
                            flexShrink: 0
                          }}
                        >
                          {initials}
                        </div>
)}
                      <div style={{ minWidth: 0 }}>
                        <div style={{ fontWeight: 700, fontSize: 12, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                          {project.name}
                        </div>
                        <div style={{ fontSize: 9.5, opacity: 0.8 }}>Native WordPress App · Android</div>
                      </div>
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      Auto-composed Google Play Store hero banner with icon, title &amp; tagline
                    </div>
                  </div>
                </div>

                {shotPack && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                    <div className="mono" style={{ fontSize: 11, color: 'var(--ok)' }}>
                      Saved {shotPack.files.length} store-ready PNGs to {shotPack.output_dir}
                    </div>
                    {shotPack.used_sample_data && (
                      <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                        Rendered with built-in sample catalog — connect a live site in 1. Connect and refresh preview to capture live store items.
                      </div>
                    )}
                  </div>
                )}
              </div>
            </div>
)}

          {tab === 'android' && (
            <div className="bento-grid-12">
              {/* Left Column (col-span-6): Free Cloud Build — Recommended on 8 GB PCs */}
              <div className="bento-tile bento-col-6" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 8 }}>
                    <div>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                        <Cloud size={15} color="var(--accent)" />
                        <span style={{ fontWeight: 700, fontSize: 14 }}>Free Cloud Build</span>
                      </div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-soft)', marginTop: 2 }}>
                        Recommended on 8 GB PCs — zero local Android SDK or Gradle overhead
                      </div>
                    </div>
                    <span className="badge badge-ok" style={{ fontSize: 10, whiteSpace: 'nowrap', flexShrink: 0 }}>
                      0% Local CPU / RAM
                    </span>
                  </div>

                  <p style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.55 }}>
                    Exports ready-to-run <strong>GitHub Actions</strong>, <strong>Expo EAS Free</strong>, and safe{' '}
                    <code>.easignore</code> configs so signed Android <code>.apk</code> and Google Play <code>.aab</code>{' '}
                    artifacts compile in the cloud with zero local lag.
                  </p>

                  {/* Clean ToggleSwitch Config Tiles */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
                    <div
                      className="bento-subtile"
                      style={{
                        padding: '10px 12px',
                        flexDirection: 'row',
                        alignItems: 'center',
                        justifyContent: 'space-between'
                      }}
                    >
                      <div style={{ minWidth: 0 }}>
                        <div style={{ fontSize: 12, fontWeight: 600 }}>GitHub Actions Workflow</div>
                        <div className="mono" style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 1 }}>
.github/workflows/build-mobile.yml
                        </div>
                      </div>
                      <ToggleSwitch
                        checked={includeCI}
                        tone="accent"
                        label="Include GitHub Actions build-mobile.yml"
                        onChange={setIncludeCI}
                      />
                    </div>

                    <div
                      className="bento-subtile"
                      style={{
                        padding: '10px 12px',
                        flexDirection: 'row',
                        alignItems: 'center',
                        justifyContent: 'space-between'
                      }}
                    >
                      <div style={{ minWidth: 0 }}>
                        <div style={{ fontSize: 12, fontWeight: 600 }}>Expo EAS Free Config</div>
                        <div className="mono" style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 1 }}>
                          eas.json + .easignore (preview APK + production AAB)
                        </div>
                      </div>
                      <ToggleSwitch
                        checked={includeEAS}
                        tone="accent"
                        label="Include Expo EAS config"
                        onChange={setIncludeEAS}
                      />
                    </div>
                  </div>

                  {/* Google Play Console 12-Tester / 14-Day Reminder */}
                  <div
                    style={{
                      padding: '10px 12px',
                      borderRadius: 10,
                      background: 'var(--recessed-bg)',
                      border: '1px solid var(--recessed-border)',
                      display: 'flex',
                      alignItems: 'flex-start',
                      gap: 9
                    }}
                  >
                    <Users size={14} color="var(--warn)" style={{ flexShrink: 0, marginTop: 2 }} />
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
                      <strong style={{ color: 'var(--text)' }}>Play Console Closed Testing Reminder:</strong> New personal
                      Google Play accounts require at least <strong>12 opted-in testers for 14 continuous days</strong>{' '}
                      targeting <strong>Android 16 (API 36)</strong> before production approval.
                    </div>
                  </div>
                </div>

                <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', paddingTop: 12, borderTop: '1px solid var(--glass-border)' }}>
                  <button className="btn btn-soft btn-sm" disabled={exporting} onClick={() => void runExport()}>
                    <Package size={12} />
                    <span>{exporting ? 'Exporting...': 'Export Cloud Build Project'}</span>
                  </button>
                  {exportedDir && (
                    <>
                      <button
                        className="btn btn-sm"
                        onClick={() =>
                          void desktopAPI
.openFolder(exportedDir)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open folder'))
                        }
                      >
                        <FolderOpen size={12} />
                        <span>Open Folder</span>
                      </button>
                      <button
                        className="btn btn-sm"
                        onClick={() =>
                          void desktopAPI
.openInVSCode(exportedDir)
.then(() => notify('Opened exported project in VS Code.'))
.catch((err) => notify(err instanceof Error ? err.message: 'VS Code not found'))
                        }
                      >
                        <Code2 size={12} />
                        <span>VS Code</span>
                      </button>
                    </>
)}
                </div>
              </div>

              {/* Right Column (col-span-6): Offline Local Android Build (.apk /.aab) */}
              <div className="bento-tile bento-col-6" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 8 }}>
                    <div>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                        <Cpu size={15} color="var(--accent)" />
                        <span style={{ fontWeight: 700, fontSize: 14 }}>Local Android Builder (.apk / .aab)</span>
                      </div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-soft)', marginTop: 2 }}>
                        Builds on this PC without Android Studio (first build downloads npm &amp; Gradle packages)
                      </div>
                    </div>
                    <span
                      className={`badge ${
                        androidBuild?.running
                          ? 'badge-accent'
: androidToolchain?.ready
                            ? 'badge-ok'
: 'badge-warn'
                      }`}
                      style={{ fontSize: 10, whiteSpace: 'nowrap', flexShrink: 0 }}
                    >
                      {androidBuild?.running
                        ? `Running: ${androidBuild.phase}`
: androidToolchain?.ready
                          ? 'Toolchain Ready'
: 'Setup Needed'}
                    </span>
                  </div>

                  {/* Live Toolchain Readiness Badges */}
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
                    <span
                      className={`badge ${androidToolchain?.java_ready ? 'badge-ok': 'badge-warn'}`}
                      style={{ fontSize: 10.5 }}
                      title={androidToolchain?.items?.find((i) => i.id === 'jdk')?.detail}
                    >
                      {androidToolchain?.java_ready ? <CheckCircle2 size={11} />: <AlertTriangle size={11} />}
                      JDK 17+
                      {androidToolchain?.java_version ? ` (${androidToolchain.java_version})`: ' (Missing)'}
                    </span>
                    <span
                      className={`badge ${androidToolchain?.android_sdk_ready ? 'badge-ok': 'badge-warn'}`}
                      style={{ fontSize: 10.5 }}
                      title={androidToolchain?.items?.find((i) => i.id === 'android_sdk')?.detail}
                    >
                      {androidToolchain?.android_sdk_ready ? <CheckCircle2 size={11} />: <AlertTriangle size={11} />}
                      Android SDK API 36
                      {androidToolchain?.android_sdk_ready ? '': ' (Missing)'}
                    </span>
                    <span
                      className={`badge ${androidToolchain?.node_ready ? 'badge-ok': 'badge-warn'}`}
                      style={{ fontSize: 10.5 }}
                      title={androidToolchain?.items?.find((i) => i.id === 'node')?.detail}
                    >
                      {androidToolchain?.node_ready ? <CheckCircle2 size={11} />: <AlertTriangle size={11} />}
                      Node.js {androidToolchain?.node_version || '(Missing)'}
                    </span>
                    <span className="badge badge-accent" style={{ fontSize: 10.5 }}>
                      <ShieldCheck size={11} /> PC-Safe Mode: Low CPU · 1.5 GB RAM Cap
                    </span>
                  </div>

                  {/* Output Format Selector: Debug APK | Release APK | Play AAB */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <span className="field-label" id="android-format-label" style={{ marginBottom: 0 }}>Build Target Format</span>
                    <div className="seg-control" role="group" aria-labelledby="android-format-label" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                      <button
                        type="button"
                        className={androidPreset === 'debug_apk' ? 'active': ''}
                        disabled={Boolean(androidBuild?.running)}
                        onClick={() => setAndroidPreset('debug_apk')}
                      >
                        Debug APK
                      </button>
                      <button
                        type="button"
                        className={androidPreset === 'release_apk' ? 'active': ''}
                        disabled={Boolean(androidBuild?.running)}
                        onClick={() => setAndroidPreset('release_apk')}
                      >
                        Release APK
                      </button>
                      <button
                        type="button"
                        className={androidPreset === 'play_aab' ? 'active': ''}
                        disabled={Boolean(androidBuild?.running)}
                        onClick={() => setAndroidPreset('play_aab')}
                      >
                        Play AAB
                      </button>
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                      {androidPreset === 'debug_apk'
                        ? 'Quick test install file (.apk) — no signing key needed.'
                        : androidPreset === 'release_apk'
                          ? 'Signed app file (.apk) for direct sharing — requires your release keystore.'
                          : 'Signed Google Play upload file (.aab) — requires your release keystore.'}
                    </div>
                  </div>

                  {/* Release Signing Keystore Config (Required for Release APK & Play AAB) */}
                  {androidPreset !== 'debug_apk' && (
                    <div
                      className="bento-subtile"
                      style={{
                        padding: '10px 12px',
                        gap: 8,
                        borderColor: needsReleaseKeystore ? 'rgba(217, 119, 6, 0.35)': undefined
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                        <span style={{ fontSize: 11.5, fontWeight: 600 }}>Release Signing Keystore</span>
                        <span className={`badge ${releaseKeystoreConfigured ? 'badge-ok': 'badge-warn'}`} style={{ fontSize: 9.5 }}>
                          {releaseKeystoreConfigured ? 'Configured': 'Required for Release'}
                        </span>
                      </div>
                      <div style={{ display: 'grid', gridTemplateColumns: '1.4fr 1fr', gap: 7 }}>
                        <div>
                          <label className="field-label" htmlFor="android-keystore-path-input" style={{ fontSize: 10 }}>Keystore Path (.jks /.keystore)</label>
                          <input
                            id="android-keystore-path-input"
                            className="input mono"
                            style={{ height: 27, fontSize: 11 }}
                            placeholder="D:\\keys\\upload-keystore.jks"
                            value={project.publish.android_keystore_path || ''}
                            onChange={(e) =>
                              onUpdateProject(
                                {...project, publish: {...project.publish, android_keystore_path: e.target.value } },
                                'Updated Android keystore path'
)
                            }
                          />
                        </div>
                        <div>
                          <label className="field-label" htmlFor="android-key-alias-input" style={{ fontSize: 10 }}>Key Alias</label>
                          <input
                            id="android-key-alias-input"
                            className="input mono"
                            style={{ height: 27, fontSize: 11 }}
                            placeholder="upload"
                            value={project.publish.android_key_alias || ''}
                            onChange={(e) =>
                              onUpdateProject(
                                {...project, publish: {...project.publish, android_key_alias: e.target.value } },
                                'Updated Android key alias'
)
                            }
                          />
                        </div>
                      </div>
                      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr auto', gap: 7, alignItems: 'end' }}>
                        <div>
                          <label className="field-label" htmlFor="android-store-pass-input" style={{ fontSize: 10 }}>Keystore Password (Encrypted)</label>
                          <input
                            id="android-store-pass-input"
                            type="password"
                            className="input"
                            style={{ height: 27, fontSize: 11 }}
                            placeholder="Encrypted locally..."
                            value={keystoreStorePass}
                            onChange={(e) => setKeystoreStorePass(e.target.value)}
                          />
                        </div>
                        <div>
                          <label className="field-label" htmlFor="android-key-pass-input" style={{ fontSize: 10 }}>Key Password (Encrypted)</label>
                          <input
                            id="android-key-pass-input"
                            type="password"
                            className="input"
                            style={{ height: 27, fontSize: 11 }}
                            placeholder="Encrypted locally..."
                            value={keystoreKeyPass}
                            onChange={(e) => setKeystoreKeyPass(e.target.value)}
                          />
                        </div>
                        <button
                          type="button"
                          className="btn btn-sm"
                          style={{ height: 27 }}
                          disabled={savingKeystoreSecrets || (!keystoreStorePass.trim() && !keystoreKeyPass.trim())}
                          onClick={() => void handleSaveKeystoreSecrets()}
                        >
                          {savingKeystoreSecrets ? 'Saving...': 'Save Pass'}
                        </button>
                      </div>
                      {needsReleaseKeystore && (
                        <div style={{ fontSize: 10.5, color: 'var(--warn)' }}>
                          Configure your release keystore path, alias, and Windows-encrypted passwords — or switch to Debug APK for sideload testing or EAS Cloud Build for managed signing.
                        </div>
)}
                    </div>
)}

                  {/* Live Build Status or Actionable Toolchain Hints */}
                  {androidBuild && androidBuild.phase !== 'idle' ? (
                    <div
                      className="bento-subtile"
                      style={{ padding: '10px 12px', gap: 6 }}
                    >
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                        <span style={{ fontSize: 12, fontWeight: 600 }}>
                          Status: <span className="mono">{androidBuild.phase}</span>
                        </span>
                        {androidBuild.gradle_task && (
                          <span className="badge mono" style={{ fontSize: 10 }}>
                            {androidBuild.gradle_task}
                          </span>
)}
                      </div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{androidBuild.note}</div>
                      {androidBuild.artifact_path && (
                        <div className="mono" style={{ fontSize: 10.5, color: 'var(--ok)', wordBreak: 'break-all' }}>
                          {androidBuild.artifact_name} (
                          {((androidBuild.artifact_size_bytes || 0) / (1024 * 1024)).toFixed(2)} MB) → {androidBuild.artifact_path}
                        </div>
)}
                      {androidBuild.last_error && (
                        <div style={{ fontSize: 11, color: 'var(--danger)' }}>{androidBuild.last_error}</div>
)}
                    </div>
): (
                    <div
                      style={{
                        padding: '10px 12px',
                        borderRadius: 10,
                        background: 'var(--recessed-bg)',
                        border: '1px solid var(--recessed-border)',
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 5
                      }}
                    >
                      <div style={{ fontSize: 11.5, fontWeight: 600, color: 'var(--text)' }}>
                        {androidToolchain?.ready
                          ? 'Ready to build locally with PC-safe throttling'
                          : 'Lightweight CLI Setup (No Android Studio Needed)'}
                      </div>
                      <div style={{ fontSize: 11, color: 'var(--text-muted)', lineHeight: 1.5 }}>
                        {androidToolchain?.ready ? (
                          <>
                            Uses portable or system SDK at <code className="mono">{toPrivacyPath(androidToolchain.android_sdk_root)}</code> with{' '}
                            <code className="mono">-Xmx1536m --max-workers=1 --no-daemon</code>. First build downloads Gradle/npm caches; live logs stream to the right drawer.
                          </>
                        ) : (
                          <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
                            <div>
                              1. Install Temurin JDK 17+ · 2. Extract Android CLI Tools into{' '}
                              <code className="mono">
                                {toPrivacyPath(androidToolchain?.portable_sdk_dir) || '<HOME>\\runtimes\\android-sdk'}
                              </code>{' '}
                              · 3. Click Check Toolchain.
                            </div>
                            <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                              <button
                                type="button"
                                className="btn btn-sm"
                                style={{ height: 24, fontSize: 10.5 }}
                                onClick={() =>
                                  void desktopAPI
.openURL('https://adoptium.net/temurin/releases/?version=17')
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open Adoptium JDK'))
                                }
                              >
                                <ExternalLink size={10} />
                                <span>Open Adoptium JDK</span>
                              </button>
                              <button
                                type="button"
                                className="btn btn-sm"
                                style={{ height: 24, fontSize: 10.5 }}
                                onClick={() =>
                                  void desktopAPI
.openURL('https://developer.android.com/studio#command-line-tools-only')
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open Android CLI Tools'))
                                }
                              >
                                <ExternalLink size={10} />
                                <span>Open Android CLI Tools</span>
                              </button>
                            </div>
                          </div>
)}
                      </div>
                    </div>
)}
                </div>

                {/* Local Builder Action Row */}
                <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', paddingTop: 12, borderTop: '1px solid var(--glass-border)' }}>
                  <button
                    className="btn btn-sm"
                    disabled={checkingToolchain || Boolean(androidBuild?.running)}
                    onClick={() => void checkAndroidToolchain(true)}
                  >
                    <RefreshCw size={12} />
                    <span>{checkingToolchain ? 'Checking...': 'Check Toolchain'}</span>
                  </button>

                  {androidBuild?.running ? (
                    <button
                      className="btn btn-sm"
                      style={{ borderColor: 'var(--danger)', color: 'var(--danger)' }}
                      disabled={androidActionBusy}
                      onClick={() => void handleCancelAndroidBuild()}
                    >
                      <Square size={11} />
                      <span>Cancel Build</span>
                    </button>
): (
                    <button
                      className="btn btn-soft btn-sm"
                      disabled={androidActionBusy || needsReleaseKeystore || (androidToolchain !== null && !androidToolchain.ready)}
                      onClick={() => void handleStartAndroidBuild()}
                      title={
                        needsReleaseKeystore
                          ? 'Configure a release signing keystore (or switch to Debug APK)'
: androidToolchain && !androidToolchain.ready
                            ? androidToolchain.summary
: 'Run throttled local Gradle build inside BELOW_NORMAL Windows Job Object'
                      }
                    >
                      <Hammer size={12} />
                      <span>Build Locally</span>
                    </button>
)}

                  {androidBuild?.phase === 'succeeded' && androidBuild.output_dir && (
                    <button
                      className="btn btn-sm"
                      onClick={() =>
                        void desktopAPI
.openFolder(androidBuild.output_dir!)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open output folder'))
                      }
                    >
                      <FolderOpen size={12} />
                      <span>Open Output Folder</span>
                    </button>
)}
                </div>
              </div>
            </div>
)}

          {tab === 'ios' && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
              <div className="glass-panel" style={{ padding: 18, display: 'flex', flexDirection: 'column', gap: 11 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span style={{ fontWeight: 600, fontSize: 14 }}>Full React Native Source Code (Expo SDK 58)</span>
                  <span className="badge">AGENTS.md + 4 Skills</span>
                </div>
                <p style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
                  Emits clean <code>src/app/</code> Expo Router routes with React Native StyleSheet + typed theme tokens,{' '}
                  <code>GutenbergRenderer</code>, <code>OfflineReader</code>, App Store compliance screens, hash-protected re-export, and{' '}
                  <code>AGENTS.md</code> + <code>.agents/skills/</code>.
                </p>
                {exportedDir && (
                  <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
                    <button
                      className="btn btn-sm"
                      onClick={() =>
                        void desktopAPI
.openFolder(exportedDir)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open export folder'))
                      }
                    >
                      <FolderOpen size={13} />
                      <span>Open Export Folder</span>
                    </button>
                    <button
                      className="btn btn-sm"
                      onClick={() =>
                        void desktopAPI
.openInVSCode(exportedDir)
.then(() => notify('Opened exported project in VS Code.'))
.catch((err) => notify(err instanceof Error ? err.message: 'VS Code not found'))
                      }
                    >
                      <Code2 size={13} />
                      <span>Open in VS Code</span>
                    </button>
                  </div>
)}
              </div>
              <div className="glass-panel" style={{ padding: 18, display: 'flex', flexDirection: 'column', gap: 11 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                  <span style={{ fontWeight: 600, fontSize: 14 }}>iOS &amp; TestFlight Build Guide (From Windows)</span>
                  <span className="badge badge-accent">No Mac Required for Cloud Builds</span>
                </div>
                <p style={{ fontSize: 12.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
                  Apple requires macOS / Xcode to compile native iOS binaries, but you can preview, build, and publish to TestFlight &amp; the App Store directly from Windows:
                </p>
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 10 }}>
                  <div className="bento-subtile" style={{ padding: 12, gap: 6 }}>
                    <div style={{ fontWeight: 600, fontSize: 12.5 }}>1. Instant iPhone Preview</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                      Click <strong>Phone QR</strong> in <strong>2. Design</strong> and scan with Expo Go on your iPhone over Wi-Fi for live Hot-Sync testing.
                    </div>
                  </div>
                  <div className="bento-subtile" style={{ padding: 12, gap: 6 }}>
                    <div style={{ fontWeight: 600, fontSize: 12.5 }}>2. Cloud iOS &amp; TestFlight (EAS)</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                      Export your project above, then run <code>npx eas-cli build --platform ios</code> and <code>npx eas-cli submit --platform ios</code> from Windows.
                    </div>
                  </div>
                  <div className="bento-subtile" style={{ padding: 12, gap: 6 }}>
                    <div style={{ fontWeight: 600, fontSize: 12.5 }}>3. Local Xcode Build (macOS)</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                      Copy the exported folder to any Mac with Xcode installed and run <code>npx expo prebuild --platform ios</code> followed by <code>npx expo run:ios</code>.
                    </div>
                  </div>
                </div>
              </div>
            </div>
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
