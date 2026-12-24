import React, { useCallback, useEffect, useRef, useState } from 'react';
import {
  AlertTriangle,
  ArrowRight,
  Check,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Code2,
  Cpu,
  ExternalLink,
  FolderOpen,
  Hammer,
  Package,
  QrCode,
  RefreshCw,
  ShieldCheck,
  Square,
  Users
} from 'lucide-react';
import type {
  AndroidBuildState,
  AndroidToolchainStatus,
  AppProject
} from '../../types';
import { desktopAPI } from '../../api/bridge';
import { isLocalOrSampleSource } from '../../utils/siteMigration';
import { ToggleSwitch } from '../StudioControls';
import { ExpoCloudBuildCard } from './ExpoCloudBuildCard';

function toPrivacyPath(raw?: string): string {
  if (!raw) return '—';
  return raw
    .replace(/^[A-Za-z]:\\Users\\[^\\]+\\/i, '~\\')
    .replace(/^\/(Users|home)\/[^/]+\//i, '~/');
}

function friendlyLocalBuildPhase(phase?: string): string {
  switch (phase) {
    case 'exporting':
      return 'Preparing app files...';
    case 'installing':
      return 'Installing build packages...';
    case 'prebuilding':
      return 'Preparing Android project...';
    case 'compiling':
      return 'Building Android app...';
    case 'succeeded':
      return 'Completed';
    case 'failed':
      return 'Build failed';
    case 'canceled':
      return 'Canceled';
    default:
      return 'Ready';
  }
}

export interface PublishAndroidTabProps {
  project: AppProject;
  exportedDir: string;
  includeCI: boolean;
  includeEAS: boolean;
  exporting: boolean;
  onSetIncludeCI: (v: boolean) => void;
  onSetIncludeEAS: (v: boolean) => void;
  onRunExport: () => Promise<void>;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onGoConnect?: () => void;
  onSetLogs: React.Dispatch<React.SetStateAction<string[]>>;
  onSetCloudLogs?: React.Dispatch<React.SetStateAction<string[]>>;
  onOpenLogs: () => void;
  notify: (msg: string) => void;
}

export const PublishAndroidTab: React.FC<PublishAndroidTabProps> = ({
  project,
  exportedDir,
  includeCI,
  includeEAS,
  exporting,
  onSetIncludeCI,
  onSetIncludeEAS,
  onRunExport,
  onUpdateProject,
  onGoConnect,
  onSetLogs,
  onSetCloudLogs,
  onOpenLogs,
  notify
}) => {
  const [androidToolchain, setAndroidToolchain] = useState<AndroidToolchainStatus | null>(null);
  const [checkingToolchain, setCheckingToolchain] = useState(false);
  const [androidBuild, setAndroidBuild] = useState<AndroidBuildState | null>(null);
  const [androidPreset, setAndroidPreset] = useState<'debug_apk' | 'release_apk' | 'play_aab'>('debug_apk');
  const [androidActionBusy, setAndroidActionBusy] = useState(false);
  const [keystoreStorePass, setKeystoreStorePass] = useState('');
  const [keystoreKeyPass, setKeystoreKeyPass] = useState('');
  const [savingKeystoreSecrets, setSavingKeystoreSecrets] = useState(false);
  const [keystorePasswordsSaved, setKeystorePasswordsSaved] = useState(false);
  const [keystoreJustSaved, setKeystoreJustSaved] = useState(false);
  const [pickingKeystore, setPickingKeystore] = useState(false);
  const keystoreSavedTimerRef = useRef<number | null>(null);

  // Power-user tools tucked cleanly behind closed accordions so beginners see Free Cloud Build first!
  const [localBuilderOpen, setLocalBuilderOpen] = useState(false);
  const [exportOptionsOpen, setExportOptionsOpen] = useState(false);

  const sourceStatus = isLocalOrSampleSource(project);
  const releaseKeystoreConfigured = Boolean(
    (project.publish.android_keystore_path || '').trim() && (project.publish.android_key_alias || '').trim()
  );
  const needsReleaseKeystore = androidPreset !== 'debug_apk' && !releaseKeystoreConfigured;

  const refreshKeystoreSecretStatus = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    try {
      const st = await desktopAPI.getSecretStatus();
      const providers = st?.providers || [];
      const hasStore = providers.some(
        (p) => p.provider === `android_keystore_store_pass:${project.slug}` && p.configured
      );
      const hasKey = providers.some(
        (p) => p.provider === `android_keystore_key_pass:${project.slug}` && p.configured
      );
      setKeystorePasswordsSaved(hasStore || hasKey);
    } catch {
      // ignore
    }
  }, [project.slug]);

  useEffect(() => {
    void refreshKeystoreSecretStatus();
    return () => {
      if (keystoreSavedTimerRef.current) window.clearTimeout(keystoreSavedTimerRef.current);
    };
  }, [refreshKeystoreSecretStatus]);

  const handleBrowseKeystore = async () => {
    if (!desktopAPI.isDesktop() || pickingKeystore) return;
    setPickingKeystore(true);
    try {
      const res = await desktopAPI.pickKeystoreFile();
      if (res && !res.cancelled && res.path) {
        onUpdateProject(
          { ...project, publish: { ...project.publish, android_keystore_path: res.path } },
          'Selected Android keystore file'
        );
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not open file picker.');
    } finally {
      setPickingKeystore(false);
    }
  };

  const checkAndroidToolchain = useCallback(
    async (announce = false) => {
      if (!desktopAPI.isDesktop()) return;
      setCheckingToolchain(true);
      try {
        const tc = await desktopAPI.checkAndroidToolchain();
        setAndroidToolchain(tc);
        if (announce) {
          notify(tc.ready ? 'Local Android toolchain is ready.' : tc.summary);
        }
      } catch (err) {
        if (announce) {
          notify(err instanceof Error ? err.message : 'Toolchain check failed');
        }
      } finally {
        setCheckingToolchain(false);
      }
    },
    [notify]
  );

  const refreshAndroidBuildStatus = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    try {
      const st = await desktopAPI.getAndroidBuildStatus();
      setAndroidBuild(st);
      if (st.running) {
        setLocalBuilderOpen(true);
      }
      if ((!st.slug || st.slug === project.slug) && st.phase !== 'idle' && st.logs && st.logs.length > 0) {
        onSetLogs(st.logs);
      }
    } catch {
      // ignore transient poll errors
    }
  }, [onSetLogs, project.slug]);

  useEffect(() => {
    if (!desktopAPI.isDesktop()) return;
    void refreshAndroidBuildStatus();
  }, [refreshAndroidBuildStatus]);

  useEffect(() => {
    if (localBuilderOpen && !androidToolchain && desktopAPI.isDesktop()) {
      void checkAndroidToolchain(false);
    }
  }, [localBuilderOpen, androidToolchain, checkAndroidToolchain]);

  useEffect(() => {
    if (!androidBuild?.running || !desktopAPI.isDesktop()) return;
    onOpenLogs();
    const timer = window.setInterval(() => {
      void refreshAndroidBuildStatus();
    }, 900);
    return () => window.clearInterval(timer);
  }, [androidBuild?.running, onOpenLogs, refreshAndroidBuildStatus]);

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
      setKeystorePasswordsSaved(true);
      setKeystoreJustSaved(true);
      if (keystoreSavedTimerRef.current) window.clearTimeout(keystoreSavedTimerRef.current);
      keystoreSavedTimerRef.current = window.setTimeout(() => setKeystoreJustSaved(false), 1600);
      void refreshKeystoreSecretStatus();
      notify('Saved Android keystore passwords encrypted locally on Windows.');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to save keystore passwords');
    } finally {
      setSavingKeystoreSecrets(false);
    }
  };

  const handleStartAndroidBuild = async () => {
    onOpenLogs();
    setAndroidActionBusy(true);
    const format: 'apk' | 'aab' = androidPreset === 'play_aab' ? 'aab' : 'apk';
    const debug = androidPreset === 'debug_apk';
    try {
      const st = await desktopAPI.startAndroidBuild(project.slug, format, debug);
      setAndroidBuild(st);
      if ((!st.slug || st.slug === project.slug) && st.phase !== 'idle' && st.logs && st.logs.length > 0) {
        onSetLogs(st.logs);
      }
      notify(`Started local Android build (${st.gradle_task || format.toUpperCase()}).`);
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Could not start local Android build.';
      onSetLogs((prev) => [...prev, `ERROR: ${msg}`]);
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
      if ((!st.slug || st.slug === project.slug) && st.phase !== 'idle' && st.logs && st.logs.length > 0) {
        onSetLogs(st.logs);
      }
      notify('Canceled local Android build cleanly.');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not cancel Android build');
    } finally {
      setAndroidActionBusy(false);
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
      {/* Hero Card: Unified Free Cloud Build (Android .apk/.aab + iPhone .ipa — Zero Local Setup!) */}
      <ExpoCloudBuildCard
        project={project}
        platform="both"
        onGoConnect={onGoConnect}
        onSetLogs={onSetCloudLogs || onSetLogs}
        onOpenLogs={onOpenLogs}
        notify={notify}
        footerSlot={
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, paddingTop: 10, borderTop: '1px solid var(--glass-border)' }}>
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
              <QrCode size={14} color="var(--accent)" style={{ flexShrink: 0, marginTop: 2 }} />
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
                <strong style={{ color: 'var(--text)' }}>Just want to test right now?</strong> Click{' '}
                <strong>QR</strong> in the top bar and scan with the free Expo Go preview app on your Android or iPhone over Wi-Fi — takes 10 seconds with no build needed.
              </div>
            </div>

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
                <strong style={{ color: 'var(--text)' }}>Google Play Reminder:</strong> Personal Google Play accounts need{' '}
                <strong>12 testers for 14 days</strong> before going live in the store. You can share your Android App File (<code>.apk</code>) anytime without waiting.
              </div>
            </div>
          </div>
        }
      />

      {/* Accordion 1 (Collapsed by default): Offline Local Android Builder for Developers */}
      <div className="glass-panel" style={{ padding: 0, overflow: 'hidden' }}>
        <button
          type="button"
          className="inspector-accordion-trigger"
          style={{ width: '100%', padding: '13px 18px', fontSize: 13, fontWeight: 600 }}
          aria-expanded={localBuilderOpen}
          onClick={() => setLocalBuilderOpen((v) => !v)}
        >
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 9 }}>
            <Cpu size={15} color="var(--text-muted)" />
            <span>Advanced: Build Offline on This PC (Local Android Builder)</span>
            <span className="badge" style={{ fontSize: 10, fontWeight: 500 }}>
              {androidBuild?.running ? friendlyLocalBuildPhase(androidBuild.phase) : 'Optional · For developers (offline PC build)'}
            </span>
          </span>
          {localBuilderOpen ? <ChevronDown size={15} /> : <ChevronRight size={15} />}
        </button>

        {localBuilderOpen && (
          <div style={{ padding: '0 18px 18px', display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Only needed if you want to compile Android apps <strong>100% offline on your own PC</strong> instead of using Free Cloud Build above. Runs in PC-Safe mode (low CPU priority, 1.5 GB RAM cap).
            </div>

            {/* Toolchain Status Badges */}
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
              <span className={`badge ${androidToolchain?.java_ready ? 'badge-ok' : 'badge-warn'}`} style={{ fontSize: 10.5 }}>
                {androidToolchain?.java_ready ? <CheckCircle2 size={11} /> : <AlertTriangle size={11} />}
                JDK 17+ {androidToolchain?.java_version ? `(${androidToolchain.java_version})` : '(Not installed)'}
              </span>
              <span className={`badge ${androidToolchain?.android_sdk_ready ? 'badge-ok' : 'badge-warn'}`} style={{ fontSize: 10.5 }}>
                {androidToolchain?.android_sdk_ready ? <CheckCircle2 size={11} /> : <AlertTriangle size={11} />}
                Android SDK {androidToolchain?.android_sdk_ready ? 'Ready' : '(Not installed)'}
              </span>
              <span className={`badge ${androidToolchain?.node_ready ? 'badge-ok' : 'badge-warn'}`} style={{ fontSize: 10.5 }}>
                {androidToolchain?.node_ready ? <CheckCircle2 size={11} /> : <AlertTriangle size={11} />}
                Node.js {androidToolchain?.node_version || '(Not installed)'}
              </span>
              <span className="badge badge-accent" style={{ fontSize: 10.5 }}>
                <ShieldCheck size={11} /> PC-Safe Mode: Low CPU · 1.5 GB RAM Cap
              </span>
            </div>

            {/* Output Format Selector */}
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6, maxWidth: 460 }}>
              <span className="field-label" id="android-format-label" style={{ marginBottom: 0 }}>Build Target Format</span>
              <div className="seg-control" role="group" aria-labelledby="android-format-label" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                <button
                  type="button"
                  className={androidPreset === 'debug_apk' ? 'active' : ''}
                  disabled={Boolean(androidBuild?.running)}
                  onClick={() => setAndroidPreset('debug_apk')}
                >
                  Android App File (.apk)
                </button>
                <button
                  type="button"
                  className={androidPreset === 'release_apk' ? 'active' : ''}
                  disabled={Boolean(androidBuild?.running)}
                  onClick={() => setAndroidPreset('release_apk')}
                >
                  Release File (.apk)
                </button>
                <button
                  type="button"
                  className={androidPreset === 'play_aab' ? 'active' : ''}
                  disabled={Boolean(androidBuild?.running)}
                  onClick={() => setAndroidPreset('play_aab')}
                >
                  Google Play File (.aab)
                </button>
              </div>
            </div>

            {androidPreset !== 'debug_apk' && (
              <div className="bento-subtile" style={{ padding: '10px 12px', gap: 8 }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                  <span style={{ fontSize: 11.5, fontWeight: 600 }}>Release Signing Keystore</span>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                    {keystorePasswordsSaved && (
                      <span className="badge badge-ok" style={{ fontSize: 9.5 }}>
                        <Check size={9.5} /> Passwords Saved ✓
                      </span>
                    )}
                    <span className={`badge ${releaseKeystoreConfigured ? 'badge-ok' : 'badge-warn'}`} style={{ fontSize: 9.5 }}>
                      {releaseKeystoreConfigured ? 'Configured' : 'Required for Release'}
                    </span>
                  </div>
                </div>
                <div style={{ display: 'grid', gridTemplateColumns: '1.45fr 1fr', gap: 7 }}>
                  <div>
                    <label className="field-label" htmlFor="android-keystore-path-input" style={{ fontSize: 10 }}>Keystore Path (.jks / .keystore)</label>
                    <div style={{ display: 'flex', gap: 5 }}>
                      <input
                        id="android-keystore-path-input"
                        className="input mono"
                        style={{ height: 27, fontSize: 11, flex: 1, minWidth: 0 }}
                        placeholder="D:\keys\upload-keystore.jks"
                        value={project.publish.android_keystore_path || ''}
                        onChange={(e) =>
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, android_keystore_path: e.target.value } },
                            'Updated Android keystore path'
                          )
                        }
                      />
                      <button
                        type="button"
                        className="btn btn-sm"
                        style={{ height: 27, flexShrink: 0 }}
                        disabled={pickingKeystore}
                        onClick={() => void handleBrowseKeystore()}
                      >
                        <FolderOpen size={11} />
                        <span>{pickingKeystore ? 'Opening…' : 'Browse...'}</span>
                      </button>
                    </div>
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
                          { ...project, publish: { ...project.publish, android_key_alias: e.target.value } },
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
                      placeholder={keystorePasswordsSaved ? 'Saved securely (enter to replace)' : 'Encrypted locally...'}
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
                      placeholder={keystorePasswordsSaved ? 'Saved securely (enter to replace)' : 'Encrypted locally...'}
                      value={keystoreKeyPass}
                      onChange={(e) => setKeystoreKeyPass(e.target.value)}
                    />
                  </div>
                  <button
                    type="button"
                    className="btn btn-sm"
                    style={{
                      height: 27,
                      ...(keystoreJustSaved
                        ? { background: '#059669', borderColor: '#059669', color: '#FFFFFF' }
                        : null)
                    }}
                    disabled={savingKeystoreSecrets || (!keystoreStorePass.trim() && !keystoreKeyPass.trim())}
                    onClick={() => void handleSaveKeystoreSecrets()}
                  >
                    {keystoreJustSaved ? (
                      <>
                        <Check size={11} />
                        <span>Saved</span>
                      </>
                    ) : (
                      <span>{savingKeystoreSecrets ? 'Saving...' : 'Save Passwords'}</span>
                    )}
                  </button>
                </div>
              </div>
            )}

            {androidBuild && androidBuild.phase !== 'idle' ? (
              <div className="bento-subtile" style={{ padding: '10px 12px', gap: 6 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8 }}>
                  <span style={{ fontSize: 12, fontWeight: 600 }}>Status: {friendlyLocalBuildPhase(androidBuild.phase)}</span>
                  {androidBuild.gradle_task && <span className="badge mono" style={{ fontSize: 10 }}>{androidBuild.gradle_task}</span>}
                </div>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{androidBuild.note}</div>
                {androidBuild.artifact_path && (
                  <div className="mono" style={{ fontSize: 10.5, color: 'var(--ok)', wordBreak: 'break-all' }}>
                    {androidBuild.artifact_name} ({((androidBuild.artifact_size_bytes || 0) / (1024 * 1024)).toFixed(2)} MB) → {androidBuild.artifact_path}
                  </div>
                )}
                {androidBuild.last_error && <div style={{ fontSize: 11, color: 'var(--danger)' }}>{androidBuild.last_error}</div>}
              </div>
            ) : androidToolchain && !androidToolchain.ready ? (
              <div style={{ padding: '10px 12px', borderRadius: 10, background: 'var(--recessed-bg)', border: '1px solid var(--recessed-border)', display: 'flex', flexDirection: 'column', gap: 7 }}>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
                  1. Install Temurin JDK 17+ · 2. Extract Android CLI Tools into <code className="mono">{toPrivacyPath(androidToolchain.portable_sdk_dir) || '<HOME>\\runtimes\\android-sdk'}</code> · 3. Click Check Toolchain.
                </div>
                <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                  <button type="button" className="btn btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={() => void desktopAPI.openURL('https://adoptium.net/temurin/releases/?version=17').catch(() => {})}>
                    <ExternalLink size={10} />
                    <span>Open Adoptium JDK</span>
                  </button>
                  <button type="button" className="btn btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={() => void desktopAPI.openURL('https://developer.android.com/studio#command-line-tools-only').catch(() => {})}>
                    <ExternalLink size={10} />
                    <span>Open Android CLI Tools</span>
                  </button>
                </div>
              </div>
            ) : null}

            {sourceStatus.isTestSource && (
              <div
                style={{
                  padding: '9px 12px',
                  borderRadius: 10,
                  background: 'var(--warn-soft)',
                  border: '1px solid rgba(217, 119, 6, 0.3)',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 8,
                  flexWrap: 'wrap'
                }}
              >
                <span style={{ fontSize: 11.2, color: 'var(--text-muted)', flex: 1, minWidth: 200 }}>
                  <strong style={{ color: 'var(--text)' }}>Testing Mode ({sourceStatus.label}):</strong> Fine for local device testing; connect your live <code className="mono">https://</code> WordPress URL in <strong>1. Connect</strong> before store submission.
                </span>
                {onGoConnect && (
                  <button type="button" className="btn btn-sm" style={{ height: 25 }} onClick={onGoConnect}>
                    <span>Go to 1. Connect</span>
                    <ArrowRight size={10} />
                  </button>
                )}
              </div>
            )}

            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              <button className="btn btn-sm" disabled={checkingToolchain || Boolean(androidBuild?.running)} onClick={() => void checkAndroidToolchain(true)}>
                <RefreshCw size={12} />
                <span>{checkingToolchain ? 'Checking...' : 'Check Toolchain'}</span>
              </button>
              {androidBuild?.running ? (
                <button className="btn btn-sm" style={{ borderColor: 'var(--danger)', color: 'var(--danger)' }} disabled={androidActionBusy} onClick={() => void handleCancelAndroidBuild()}>
                  <Square size={11} />
                  <span>Cancel Build</span>
                </button>
              ) : (
                <button
                  className="btn btn-soft btn-sm"
                  disabled={androidActionBusy || needsReleaseKeystore || (androidToolchain !== null && !androidToolchain.ready)}
                  title={
                    needsReleaseKeystore
                      ? 'Select a Release Signing Keystore file and Key Alias above first'
                      : androidToolchain !== null && !androidToolchain.ready
                        ? 'Install JDK 17+ and Android SDK (or use Free Cloud Build above with zero local setup)'
                        : 'Compile Android build offline on this PC'
                  }
                  onClick={() => void handleStartAndroidBuild()}
                >
                  <Hammer size={12} />
                  <span>Build Locally</span>
                </button>
              )}
              {androidBuild?.phase === 'succeeded' && androidBuild.output_dir && (
                <button className="btn btn-sm" onClick={() => void desktopAPI.openFolder(androidBuild.output_dir!).catch(() => {})}>
                  <FolderOpen size={12} />
                  <span>Open Output Folder</span>
                </button>
              )}
            </div>
          </div>
        )}
      </div>

      {/* Accordion 2 (Collapsed by default): Export Source Code & GitHub Actions */}
      <div className="glass-panel" style={{ padding: 0, overflow: 'hidden' }}>
        <button
          type="button"
          className="inspector-accordion-trigger"
          style={{ width: '100%', padding: '13px 18px', fontSize: 13, fontWeight: 600 }}
          aria-expanded={exportOptionsOpen}
          onClick={() => setExportOptionsOpen((v) => !v)}
        >
          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 9 }}>
            <Package size={15} color="var(--text-muted)" />
            <span>Advanced: Export App Source Code (For Developers)</span>
            <span className="badge badge-ok" style={{ fontSize: 10 }}>100% Owned by You</span>
          </span>
          {exportOptionsOpen ? <ChevronDown size={15} /> : <ChevronRight size={15} />}
        </button>

        {exportOptionsOpen && (
          <div style={{ padding: '0 18px 18px', display: 'flex', flexDirection: 'column', gap: 12 }}>
            <div style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Export a clean React Native + Expo TypeScript project folder to customize in VS Code, commit to GitHub, or build on a Mac with Xcode.
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10 }}>
              <div className="bento-subtile" style={{ padding: '10px 12px', flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
                <div style={{ minWidth: 0 }}>
                  <div style={{ fontSize: 12, fontWeight: 600 }}>Include GitHub Actions Workflow</div>
                  <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 1 }}>
                    Auto-build on GitHub when you push code
                  </div>
                </div>
                <ToggleSwitch checked={includeCI} tone="accent" label="Include GitHub Actions workflow" onChange={onSetIncludeCI} />
              </div>
              <div className="bento-subtile" style={{ padding: '10px 12px', flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
                <div style={{ minWidth: 0 }}>
                  <div style={{ fontSize: 12, fontWeight: 600 }}>Include Expo Cloud Config</div>
                  <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 1 }}>
                    Ready for preview APK &amp; store builds
                  </div>
                </div>
                <ToggleSwitch checked={includeEAS} tone="accent" label="Include Expo EAS config" onChange={onSetIncludeEAS} />
              </div>
            </div>
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              <button className="btn btn-soft btn-sm" disabled={exporting} onClick={() => void onRunExport()}>
                <Package size={12} />
                <span>{exporting ? 'Exporting...' : 'Export App Project'}</span>
              </button>
              {exportedDir && (
                <>
                  <button className="btn btn-sm" onClick={() => void desktopAPI.openFolder(exportedDir).catch(() => {})}>
                    <FolderOpen size={12} />
                    <span>Open Folder</span>
                  </button>
                  <button
                    className="btn btn-sm"
                    onClick={() =>
                      void desktopAPI
                        .openInVSCode(exportedDir)
                        .then(() => notify('Opened exported project in VS Code.'))
                        .catch((err) => notify(err instanceof Error ? err.message : 'VS Code not found'))
                    }
                  >
                    <Code2 size={12} />
                    <span>Open in VS Code</span>
                  </button>
                </>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
};
