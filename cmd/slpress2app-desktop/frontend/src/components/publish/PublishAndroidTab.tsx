import React, { useCallback, useEffect, useState } from 'react';
import {
  AlertTriangle,
  CheckCircle2,
  Cloud,
  Code2,
  Cpu,
  ExternalLink,
  FolderOpen,
  Hammer,
  Package,
  RefreshCw,
  ShieldCheck,
  Square,
  Users,
  XCircle
} from 'lucide-react';
import type {
  AndroidBuildState,
  AndroidToolchainStatus,
  AppProject
} from '../../types';
import { desktopAPI } from '../../api/bridge';
import { ToggleSwitch } from '../StudioControls';

function toPrivacyPath(raw?: string): string {
  if (!raw) return '—';
  return raw
    .replace(/^[A-Za-z]:\\Users\\[^\\]+\\/i, '~\\')
    .replace(/^\/(Users|home)\/[^/]+\//i, '~/');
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
  onSetLogs: React.Dispatch<React.SetStateAction<string[]>>;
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
  onSetLogs,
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

  const releaseKeystoreConfigured = Boolean(
    (project.publish.android_keystore_path || '').trim() && (project.publish.android_key_alias || '').trim()
  );
  const needsReleaseKeystore = androidPreset !== 'debug_apk' && !releaseKeystoreConfigured;

  const setLogs = onSetLogs;
  const setLogsOpen = (open: boolean) => { if (open) onOpenLogs(); };
  const setIncludeCI = onSetIncludeCI;
  const setIncludeEAS = onSetIncludeEAS;
  const runExport = onRunExport;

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
    if (!desktopAPI.isDesktop()) return;
    void checkAndroidToolchain(false);
    void refreshAndroidBuildStatus();
  }, [checkAndroidToolchain, refreshAndroidBuildStatus]);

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

  return (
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
  );
};
