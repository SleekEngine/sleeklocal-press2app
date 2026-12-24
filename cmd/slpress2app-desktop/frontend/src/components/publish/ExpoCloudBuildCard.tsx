import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Cloud,
  Download,
  ExternalLink,
  KeyRound,
  LogOut,
  RefreshCw,
  Rocket,
  ShieldCheck,
  Smartphone,
  Square
} from 'lucide-react';
import type { AppProject, CloudAccountStatus, CloudBuildState } from '../../types';
import { desktopAPI } from '../../api/bridge';
import { generateQRMatrix } from '../../utils/qr';
import { isLocalOrSampleSource } from '../../utils/siteMigration';
import { CopyButton } from '../StudioControls';

export interface ExpoCloudBuildCardProps {
  project: AppProject;
  platform: 'both' | 'android' | 'ios';
  onGoConnect?: () => void;
  onSetLogs?: React.Dispatch<React.SetStateAction<string[]>>;
  onOpenLogs?: () => void;
  notify: (msg: string) => void;
  /** Optional compact footer rendered at the bottom of the card. */
  footerSlot?: React.ReactNode;
  className?: string;
}

function cloudPhaseMeta(phase: string): { label: string; cls: string } {
  switch (phase) {
    case 'exporting':
      return { label: 'Preparing Project...', cls: 'badge-accent' };
    case 'linking':
      return { label: 'Linking Expo App...', cls: 'badge-accent' };
    case 'uploading':
      return { label: 'Uploading to Cloud...', cls: 'badge-accent' };
    case 'in_queue':
      return { label: 'In Free Cloud Queue', cls: 'badge-accent' };
    case 'in_progress':
      return { label: 'Building in Cloud...', cls: 'badge-accent' };
    case 'finished':
      return { label: 'Ready to Download', cls: 'badge-ok' };
    case 'needs_signing_setup':
      return { label: '1-Time Signing Needed', cls: 'badge-warn' };
    case 'errored':
      return { label: 'Build Error', cls: 'badge-danger' };
    case 'canceled':
      return { label: 'Canceled', cls: '' };
    default:
      return { label: '15 Android + 15 iOS Free / mo', cls: 'badge-ok' };
  }
}

export const ExpoCloudBuildCard: React.FC<ExpoCloudBuildCardProps> = ({
  project,
  platform,
  onGoConnect,
  onSetLogs,
  onOpenLogs,
  notify,
  footerSlot,
  className
}) => {
  const [account, setAccount] = useState<CloudAccountStatus | null>(null);
  const [build, setBuild] = useState<CloudBuildState | null>(null);
  const [loadingAccount, setLoadingAccount] = useState(false);
  const [waitingBrowserLogin, setWaitingBrowserLogin] = useState(false);
  const [actionBusy, setActionBusy] = useState(false);
  const [refreshingBuild, setRefreshingBuild] = useState(false);

  // Optional tucked-away Access Token form for power users (collapsed by default).
  const [tokenOpen, setTokenOpen] = useState(false);
  const [tokenInput, setTokenInput] = useState('');
  const [savingToken, setSavingToken] = useState(false);

  const fetchAccount = useCallback(async (force = false) => {
    if (!desktopAPI.isDesktop()) return;
    setLoadingAccount(true);
    try {
      const st = await desktopAPI.getCloudAccountStatus(force);
      setAccount(st);
      if (st.connected) {
        setWaitingBrowserLogin(false);
      } else if (!st.login_in_progress && st.login_error) {
        setWaitingBrowserLogin(false);
      }
    } catch {
      // keep UI calm if daemon is starting up
    } finally {
      setLoadingAccount(false);
    }
  }, []);

  const syncBuildState = useCallback(
    (st: CloudBuildState) => {
      setBuild(st);
      const sameApp = !st.slug || st.slug === project.slug;
      if (sameApp && onSetLogs && st.logs && st.logs.length > 0 && st.phase !== 'idle') {
        onSetLogs(st.logs);
      }
    },
    [onSetLogs, project.slug]
  );

  const fetchBuildStatus = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    try {
      const st = await desktopAPI.getCloudBuildStatus();
      syncBuildState(st);
    } catch {
      // ignore transient poll errors
    }
  }, [syncBuildState]);

  const refreshCloudBuild = useCallback(
    async (announce = false) => {
      if (!desktopAPI.isDesktop()) return;
      setRefreshingBuild(true);
      try {
        const st = await desktopAPI.refreshCloudBuildStatus();
        syncBuildState(st);
        if (announce) {
          if (st.phase === 'finished') {
            notify('Your cloud build is ready to download!');
          } else {
            notify(st.note || cloudPhaseMeta(st.phase).label);
          }
        }
      } catch (err) {
        if (announce) {
          notify(err instanceof Error ? err.message : 'Could not refresh cloud build status.');
        }
      } finally {
        setRefreshingBuild(false);
      }
    },
    [notify, syncBuildState]
  );

  useEffect(() => {
    if (!desktopAPI.isDesktop()) return;
    void fetchAccount(false);
    void fetchBuildStatus();
  }, [fetchAccount, fetchBuildStatus]);

  // Poll account status every 2.5s while Browser OAuth sign-in is open in Chrome/Edge.
  useEffect(() => {
    if (!desktopAPI.isDesktop()) return;
    const isLoggingIn = waitingBrowserLogin || Boolean(account?.login_in_progress);
    if (!isLoggingIn || account?.connected) return;
    const timer = window.setInterval(() => {
      void desktopAPI
        .getCloudAccountStatus(false)
        .then((st) => {
          setAccount(st);
          if (st.connected) {
            setWaitingBrowserLogin(false);
            notify(`Connected to Expo Cloud as @${st.username || 'expo'}!`);
          } else if (!st.login_in_progress) {
            // Browser process exited — run one verified check to catch newly saved session.
            void desktopAPI
              .getCloudAccountStatus(true)
              .then((verified) => {
                setAccount(verified);
                setWaitingBrowserLogin(false);
                if (verified.connected) {
                  notify(`Connected to Expo Cloud as @${verified.username || 'expo'}!`);
                }
              })
              .catch(() => setWaitingBrowserLogin(false));
          }
        })
        .catch(() => {});
    }, 2500);
    return () => window.clearInterval(timer);
  }, [waitingBrowserLogin, account?.login_in_progress, account?.connected, notify]);

  // Poll fast during local export/upload; poll gently every 15s while queued/building on Expo servers.
  useEffect(() => {
    if (!desktopAPI.isDesktop() || !build) return;
    const isUploading = build.phase === 'exporting' || build.phase === 'linking' || build.phase === 'uploading';
    const isRemoteActive = build.phase === 'in_queue' || build.phase === 'in_progress';
    if (!isUploading && !isRemoteActive) return;

    const timer = window.setInterval(
      () => {
        if (isUploading) {
          void fetchBuildStatus();
        } else {
          void refreshCloudBuild(false);
        }
      },
      isUploading ? 1200 : 15000
    );
    return () => window.clearInterval(timer);
  }, [build?.phase, fetchBuildStatus, refreshCloudBuild]);

  const handleBrowserLogin = async () => {
    setActionBusy(true);
    setWaitingBrowserLogin(true);
    try {
      const res = await desktopAPI.startCloudBrowserLogin();
      notify(res.message || 'Opening Expo sign-in in your browser...');
      void fetchAccount(false);
    } catch (err) {
      setWaitingBrowserLogin(false);
      notify(err instanceof Error ? err.message : 'Could not start Expo browser sign-in.');
    } finally {
      setActionBusy(false);
    }
  };

  const handleSaveToken = async () => {
    const clean = tokenInput.trim();
    if (!clean) return;
    setSavingToken(true);
    try {
      await desktopAPI.setSecret('expo_token', clean);
      setTokenInput('');
      setTokenOpen(false);
      const st = await desktopAPI.getCloudAccountStatus(true);
      setAccount(st);
      if (st.connected) {
        notify(`Connected to Expo Cloud as @${st.username || 'expo'}!`);
      } else {
        notify(st.message || 'Saved token, but Expo did not accept it. Double-check the token.');
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not save Expo Access Token.');
    } finally {
      setSavingToken(false);
    }
  };

  const handleLogout = async () => {
    setActionBusy(true);
    try {
      const st = await desktopAPI.logoutCloudAccount();
      setAccount(st);
      setWaitingBrowserLogin(false);
      notify('Signed out of Expo Cloud.');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not sign out.');
    } finally {
      setActionBusy(false);
    }
  };

  const handleStartBuild = async (targetPlatform: 'android' | 'ios', profile: 'preview' | 'production') => {
    setActionBusy(true);
    onOpenLogs?.();
    try {
      const st = await desktopAPI.startCloudBuild(project.slug, targetPlatform, profile);
      syncBuildState(st);
      notify(
        targetPlatform === 'ios'
          ? 'Started Free Cloud iPhone Build (.ipa) on Expo!'
          : profile === 'production'
            ? 'Started Free Cloud Google Play Release (.aab) build!'
            : 'Started Free Cloud Android Test App (.apk) build!'
      );
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Could not start Cloud Build.';
      if (onSetLogs) {
        onSetLogs((prev) => [...prev, `ERROR: ${msg}`]);
      }
      notify(msg);
    } finally {
      setActionBusy(false);
    }
  };

  const handleOpenSigningSetup = async () => {
    setActionBusy(true);
    const targetPlatform: 'android' | 'ios' =
      build?.platform === 'ios' ? 'ios' : platform === 'ios' ? 'ios' : 'android';
    const targetProfile: 'preview' | 'production' =
      build?.profile === 'production' || build?.profile === 'preview'
        ? build.profile
        : targetPlatform === 'android'
          ? 'preview'
          : 'production';
    try {
      const res = await desktopAPI.openCloudSigningSetup(project.slug, targetPlatform, targetProfile);
      notify(res.message || 'Opened 1-time cloud signing window.');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not open cloud signing window.');
    } finally {
      setActionBusy(false);
    }
  };

  const handleCancelBuild = async () => {
    setActionBusy(true);
    try {
      const st = await desktopAPI.cancelCloudBuild();
      syncBuildState(st);
      notify('Canceled active cloud build.');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not cancel cloud build.');
    } finally {
      setActionBusy(false);
    }
  };

  const isSameBuildApp = !build?.slug || build.slug === project.slug;
  const otherAppBuild =
    build &&
    build.slug &&
    build.slug !== project.slug &&
    (build.active ||
      build.phase === 'exporting' ||
      build.phase === 'linking' ||
      build.phase === 'uploading' ||
      build.phase === 'in_queue' ||
      build.phase === 'in_progress')
      ? build
      : null;

  const matchingBuild =
    build &&
    isSameBuildApp &&
    build.phase !== 'idle' &&
    (platform === 'both' || !build.platform || build.platform === platform)
      ? build
      : null;

  const isBuildBusy = Boolean(
    matchingBuild &&
      (matchingBuild.phase === 'exporting' ||
        matchingBuild.phase === 'linking' ||
        matchingBuild.phase === 'uploading')
  );
  const isBuildRemoteRunning = Boolean(
    matchingBuild && (matchingBuild.phase === 'in_queue' || matchingBuild.phase === 'in_progress')
  );

  const badgeMeta = matchingBuild
    ? cloudPhaseMeta(matchingBuild.phase)
    : { label: '15 Android + 15 iOS Free / mo', cls: 'badge-ok' };

  const artifactQR = useMemo(() => {
    if (matchingBuild?.phase === 'finished' && matchingBuild.artifact_url) {
      return generateQRMatrix(matchingBuild.artifact_url);
    }
    return [];
  }, [matchingBuild?.phase, matchingBuild?.artifact_url]);

  const isLoggingIn = waitingBrowserLogin || Boolean(account?.login_in_progress);
  const nodeMissing = account !== null && !account.node_ready;
  const sourceStatus = isLocalOrSampleSource(project);

  return (
    <div
      className={className || 'glass-panel'}
      style={{
        display: 'flex',
        flexDirection: 'column',
        justifyContent: 'space-between',
        gap: 12,
        padding: className ? undefined : 18
      }}
    >
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
        {/* Header */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 8 }}>
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
              <Cloud size={15} color="var(--accent)" />
              <span style={{ fontWeight: 700, fontSize: 15 }}>
                {platform === 'both'
                  ? 'Free Cloud Build — Android & iPhone (Recommended)'
                  : platform === 'ios'
                    ? 'Free iPhone Cloud Build (No Mac Needed)'
                    : 'Free Cloud Build (Recommended)'}
              </span>
            </div>
            <div style={{ fontSize: 12, color: 'var(--text-soft)', marginTop: 2 }}>
              {platform === 'both'
                ? 'Build installable Android App Files (.apk), Google Play Upload Files (.aab), and iPhone App Files (.ipa) in the cloud — no developer setup or Mac needed, 0% CPU on your PC.'
                : platform === 'ios'
                  ? 'Build installable iPhone App Files (.ipa) on Expo free cloud servers directly from Windows'
                  : 'Build installable Android App Files (.apk) & Google Play Upload Files (.aab) in the cloud — 0% CPU on your PC'}
            </div>
          </div>
          <span className={`badge ${badgeMeta.cls}`} style={{ fontSize: 10, whiteSpace: 'nowrap', flexShrink: 0 }}>
            {badgeMeta.label}
          </span>
        </div>

        {/* Non-blocking Local / Sample Pre-Build Guard Banner */}
        {sourceStatus.isTestSource && (
          <div
            style={{
              padding: '10px 13px',
              borderRadius: 11,
              background: 'var(--warn-soft)',
              border: '1px solid rgba(217, 119, 6, 0.34)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 10,
              flexWrap: 'wrap'
            }}
          >
            <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8, flex: 1, minWidth: 220 }}>
              <AlertTriangle size={14} color="var(--warn)" style={{ flexShrink: 0, marginTop: 2 }} />
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                <strong style={{ color: 'var(--text)' }}>Testing Mode ({sourceStatus.label}):</strong> Great for testing on your own device — before building for Google Play or the App Store, migrate your WordPress site live and connect your <code className="mono">https://</code> address in <strong>1. Connect</strong> (your entire design stays intact!).
              </div>
            </div>
            {onGoConnect && (
              <button
                type="button"
                className="btn btn-sm"
                style={{ height: 27, flexShrink: 0 }}
                onClick={onGoConnect}
              >
                <span>Go to 1. Connect</span>
                <ArrowRight size={11} />
              </button>
            )}
          </div>
        )}

        {/* Account Connection Section */}
        {nodeMissing ? (
          <div
            className="bento-subtile"
            style={{
              padding: '12px 14px',
              gap: 8,
              borderColor: 'rgba(217, 119, 6, 0.35)'
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontSize: 12, fontWeight: 600 }}>
              <AlertTriangle size={14} color="var(--warn)" />
              <span>One-Time Free Helper Needed (Node.js)</span>
            </div>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Install the free Node.js helper once so Press2App can connect to Expo&apos;s free cloud builder (no Mac or developer tools needed).
            </div>
            <div>
              <button
                type="button"
                className="btn btn-sm btn-soft"
                onClick={() =>
                  void desktopAPI
                    .openURL('https://nodejs.org/')
                    .catch((err) => notify(err instanceof Error ? err.message : 'Could not open nodejs.org'))
                }
              >
                <ExternalLink size={12} />
                <span>Download Free Node.js Helper</span>
              </button>
            </div>
          </div>
        ) : !account?.connected ? (
          <div
            className="bento-subtile"
            style={{
              padding: '13px 14px',
              gap: 10
            }}
          >
            <div style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.55 }}>
              Connect your free Expo account in <strong>2 clicks</strong> (Google, GitHub, or Email) — Expo includes{' '}
              <strong>15 Android + 15 iPhone builds every month for $0</strong>, with zero manual setup.
            </div>

            {isLoggingIn ? (
              <div
                style={{
                  padding: '10px 12px',
                  borderRadius: 9,
                  background: 'var(--recessed-bg)',
                  border: '1px solid var(--accent-ring)',
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 8
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12, fontWeight: 600 }}>
                  <RefreshCw size={13} color="var(--accent)" className="spin" />
                  <span>Waiting for browser sign-in...</span>
                </div>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                  {account?.login_message ||
                    'Complete sign-in in your browser window and click Approve. Press2App will connect automatically.'}
                </div>
                <div style={{ display: 'flex', gap: 7, flexWrap: 'wrap' }}>
                  {account?.login_url && (
                    <button
                      type="button"
                      className="btn btn-sm btn-soft"
                      onClick={() => void desktopAPI.openURL(account.login_url!).catch(() => {})}
                    >
                      <ExternalLink size={11} />
                      <span>Open Sign-In Page</span>
                    </button>
                  )}
                  <button
                    type="button"
                    className="btn btn-sm"
                    disabled={loadingAccount}
                    onClick={() => void fetchAccount(true)}
                  >
                    <RefreshCw size={11} />
                    <span>I Signed In — Check Now</span>
                  </button>
                </div>
              </div>
            ) : (
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  disabled={actionBusy}
                  onClick={() => void handleBrowserLogin()}
                >
                  <Rocket size={13} />
                  <span>Connect Free Expo Account (Opens Browser)</span>
                </button>
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  disabled={loadingAccount}
                  onClick={() => void fetchAccount(true)}
                  title="Check if you are already signed in to Expo on this PC"
                >
                  <RefreshCw size={11} />
                  <span>{loadingAccount ? 'Checking...' : 'Already Signed In?'}</span>
                </button>
              </div>
            )}

            {account?.login_error && (
              <div style={{ fontSize: 11.5, color: 'var(--danger)', lineHeight: 1.45 }}>
                {account.login_error}
              </div>
            )}

            {/* Subtle collapsible Access Token option for CI / power users */}
            <div style={{ paddingTop: 4, borderTop: '1px solid var(--glass-border)' }}>
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                style={{ padding: '2px 4px', height: 'auto', fontSize: 11, color: 'var(--text-soft)' }}
                aria-expanded={tokenOpen}
                onClick={() => setTokenOpen((v) => !v)}
              >
                {tokenOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
                <KeyRound size={11} />
                <span>Advanced: Use an Expo Access Token instead</span>
              </button>
              {tokenOpen && (
                <div style={{ display: 'flex', gap: 7, marginTop: 8, alignItems: 'center', flexWrap: 'wrap' }}>
                  <input
                    type="password"
                    className="input mono"
                    style={{ flex: 1, minWidth: 180, height: 29, fontSize: 11.5 }}
                    placeholder="Paste Expo Access Token (encrypted locally)..."
                    value={tokenInput}
                    onChange={(e) => setTokenInput(e.target.value)}
                  />
                  <button
                    type="button"
                    className="btn btn-soft btn-sm"
                    disabled={savingToken || !tokenInput.trim()}
                    onClick={() => void handleSaveToken()}
                  >
                    {savingToken ? 'Connecting...' : 'Save Token'}
                  </button>
                </div>
              )}
            </div>
          </div>
        ) : (
          /* Signed-in Experience: 1-Click Cloud Build Buttons */
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            <div
              className="bento-subtile"
              style={{
                padding: '9px 12px',
                flexDirection: 'row',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 8,
                flexWrap: 'wrap'
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontSize: 12 }}>
                <CheckCircle2 size={14} color="var(--ok)" />
                <span>
                  Connected as <strong>@{account.username || 'expo'}</strong>
                </span>
                <span className="badge" style={{ fontSize: 9.5 }}>
                  {account.auth_method === 'token' ? 'Encrypted Token' : 'Browser Sign-In'}
                </span>
              </div>
              <div style={{ display: 'flex', gap: 6 }}>
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ height: 24, fontSize: 11 }}
                  disabled={loadingAccount}
                  onClick={() => void fetchAccount(true)}
                >
                  <RefreshCw size={11} />
                  <span>Verify</span>
                </button>
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ height: 24, fontSize: 11 }}
                  disabled={actionBusy}
                  onClick={() => void handleLogout()}
                >
                  <LogOut size={11} />
                  <span>Sign Out</span>
                </button>
              </div>
            </div>

            {platform === 'both' ? (
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 10 }}>
                <button
                  type="button"
                  className="btn btn-primary"
                  style={{ height: 'auto', padding: '12px 14px', flexDirection: 'column', alignItems: 'flex-start', gap: 4 }}
                  disabled={actionBusy || isBuildBusy}
                  onClick={() => void handleStartBuild('android', 'preview')}
                >
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 700, fontSize: 13 }}>
                    <Smartphone size={14} />
                    <span>Android App File (.apk)</span>
                  </span>
                  <span style={{ fontSize: 11, opacity: 0.92, fontWeight: 400, textAlign: 'left', lineHeight: 1.4 }}>
                    Download &amp; install directly on any Android phone to test
                  </span>
                </button>

                <button
                  type="button"
                  className="btn btn-soft"
                  style={{ height: 'auto', padding: '12px 14px', flexDirection: 'column', alignItems: 'flex-start', gap: 4 }}
                  disabled={actionBusy || isBuildBusy}
                  onClick={() => void handleStartBuild('android', 'production')}
                >
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 700, fontSize: 13 }}>
                    <Rocket size={14} />
                    <span>Google Play Upload File (.aab)</span>
                  </span>
                  <span style={{ fontSize: 11, color: 'var(--text-muted)', fontWeight: 400, textAlign: 'left', lineHeight: 1.4 }}>
                    Signed release file ready to upload to Google Play Console
                  </span>
                </button>

                <button
                  type="button"
                  className="btn btn-soft"
                  style={{ height: 'auto', padding: '12px 14px', flexDirection: 'column', alignItems: 'flex-start', gap: 4 }}
                  disabled={actionBusy || isBuildBusy}
                  onClick={() => void handleStartBuild('ios', 'production')}
                >
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 700, fontSize: 13 }}>
                    <Cloud size={14} />
                    <span>iPhone App File (.ipa)</span>
                  </span>
                  <span style={{ fontSize: 11, color: 'var(--text-muted)', fontWeight: 400, textAlign: 'left', lineHeight: 1.4 }}>
                    Build from Windows (no Mac needed; needs Apple Developer ID)
                  </span>
                </button>
              </div>
            ) : platform === 'android' ? (
              <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8 }}>
                <button
                  type="button"
                  className="btn btn-primary"
                  style={{ height: 'auto', padding: '10px 12px', flexDirection: 'column', alignItems: 'flex-start', gap: 3 }}
                  disabled={actionBusy || isBuildBusy}
                  onClick={() => void handleStartBuild('android', 'preview')}
                >
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 700, fontSize: 12.5 }}>
                    <Smartphone size={13} />
                    <span>Android App File (.apk)</span>
                  </span>
                  <span style={{ fontSize: 10.5, opacity: 0.9, fontWeight: 400, textAlign: 'left' }}>
                    Direct install on any Android phone
                  </span>
                </button>

                <button
                  type="button"
                  className="btn btn-soft"
                  style={{ height: 'auto', padding: '10px 12px', flexDirection: 'column', alignItems: 'flex-start', gap: 3 }}
                  disabled={actionBusy || isBuildBusy}
                  onClick={() => void handleStartBuild('android', 'production')}
                >
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 700, fontSize: 12.5 }}>
                    <Rocket size={13} />
                    <span>Google Play Upload File (.aab)</span>
                  </span>
                  <span style={{ fontSize: 10.5, color: 'var(--text-soft)', fontWeight: 400, textAlign: 'left' }}>
                    Signed bundle for Google Play Store
                  </span>
                </button>
              </div>
            ) : (
              <div style={{ display: 'flex', gap: 10, alignItems: 'center', flexWrap: 'wrap' }}>
                <button
                  type="button"
                  className="btn btn-primary"
                  disabled={actionBusy || isBuildBusy}
                  onClick={() => void handleStartBuild('ios', 'production')}
                >
                  <Rocket size={13} />
                  <span>Build iPhone App File (.ipa)</span>
                </button>
                <span style={{ fontSize: 11.5, color: 'var(--text-soft)' }}>
                  Requires an Apple Developer account ($99/yr) for Apple signing.
                </span>
              </div>
            )}
          </div>
        )}

        {/* Cross-app active cloud build isolation banner */}
        {otherAppBuild && (
          <div
            className="bento-subtile"
            role="status"
            style={{
              padding: '10px 12px',
              gap: 8,
              borderColor: 'rgba(217, 119, 6, 0.4)'
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontSize: 12, fontWeight: 600 }}>
                <AlertTriangle size={14} color="var(--warn)" />
                <span>Currently building another app</span>
              </div>
              <button
                type="button"
                className="btn btn-sm"
                style={{ height: 24, fontSize: 11 }}
                disabled={actionBusy}
                onClick={() => void handleCancelBuild()}
              >
                <Square size={10} />
                <span>Cancel Build</span>
              </button>
            </div>
            <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>
              Wait for that cloud build to finish or cancel it before starting a new build for {project.name}.
            </div>
          </div>
        )}

        {/* Live Cloud Build Progress / 1-Time Signing / Finished Download + QR Card */}
        {matchingBuild && (
          <div
            className="bento-subtile"
            style={{
              padding: '12px 14px',
              gap: 9,
              borderColor:
                matchingBuild.phase === 'finished'
                  ? 'rgba(16, 185, 129, 0.35)'
                  : matchingBuild.needs_signing_setup
                    ? 'rgba(217, 119, 6, 0.4)'
                    : undefined
            }}
          >
            <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontSize: 12.5, fontWeight: 600 }}>
                {matchingBuild.phase === 'finished' ? (
                  <CheckCircle2 size={14} color="var(--ok)" />
                ) : matchingBuild.needs_signing_setup ? (
                  <ShieldCheck size={14} color="var(--warn)" />
                ) : matchingBuild.phase === 'errored' ? (
                  <AlertTriangle size={14} color="var(--danger)" />
                ) : (
                  <RefreshCw size={13} color="var(--accent)" className="spin" />
                )}
                <span>{badgeMeta.label}</span>
                {matchingBuild.build_id && (
                  <span className="mono" style={{ fontSize: 10.5, color: 'var(--text-soft)', fontWeight: 400 }}>
                    #{matchingBuild.build_id.slice(0, 8)}
                  </span>
                )}
              </div>

              <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                {(isBuildBusy || isBuildRemoteRunning) && (
                  <button
                    type="button"
                    className="btn btn-sm"
                    style={{ height: 24, fontSize: 11 }}
                    disabled={actionBusy}
                    onClick={() => void handleCancelBuild()}
                  >
                    <Square size={10} />
                    <span>Cancel Build</span>
                  </button>
                )}
                {(isBuildRemoteRunning || matchingBuild.build_id) && (
                  <button
                    type="button"
                    className="btn btn-sm"
                    style={{ height: 24, fontSize: 11 }}
                    disabled={refreshingBuild}
                    onClick={() => void refreshCloudBuild(true)}
                  >
                    <RefreshCw size={11} />
                    <span>{refreshingBuild ? 'Checking...' : 'Refresh Status'}</span>
                  </button>
                )}
                {matchingBuild.build_url && (
                  <button
                    type="button"
                    className="btn btn-sm"
                    style={{ height: 24, fontSize: 11 }}
                    onClick={() => void desktopAPI.openURL(matchingBuild.build_url!).catch(() => {})}
                  >
                    <ExternalLink size={11} />
                    <span>Expo Dashboard</span>
                  </button>
                )}
              </div>
            </div>

            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>{matchingBuild.note}</div>

            {matchingBuild.needs_signing_setup && (
              <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap' }}>
                <button
                  type="button"
                  className="btn btn-primary btn-sm"
                  disabled={actionBusy}
                  onClick={() => void handleOpenSigningSetup()}
                >
                  <ShieldCheck size={12} />
                  <span>1-Time Store Certificate Setup</span>
                </button>
                <span style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                  Press Enter once in the guided window — every future build is 1-click!
                </span>
              </div>
            )}

            {matchingBuild.phase === 'finished' && matchingBuild.artifact_url && (
              <div
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 14,
                  flexWrap: 'wrap',
                  paddingTop: 8,
                  borderTop: '1px solid var(--glass-border)'
                }}
              >
                <div style={{ display: 'flex', flexDirection: 'column', gap: 8, flex: 1, minWidth: 190 }}>
                  <div style={{ fontSize: 12, fontWeight: 600, color: 'var(--ok)' }}>
                    App file is ready!
                  </div>
                  <div style={{ fontSize: 11, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                    Click below to download your app file, or scan the QR code with your phone camera to install right away.
                  </div>
                  <div style={{ display: 'flex', gap: 7, flexWrap: 'wrap' }}>
                    <button
                      type="button"
                      className="btn btn-primary btn-sm"
                      onClick={() =>
                        void desktopAPI
                          .openURL(matchingBuild.artifact_url!)
                          .catch((err) => notify(err instanceof Error ? err.message : 'Could not open download link'))
                      }
                    >
                      <Download size={12} />
                      <span>Download App File</span>
                    </button>
                    <CopyButton
                      text={matchingBuild.artifact_url}
                      label="Copy Link"
                      className="btn btn-sm"
                      iconSize={11}
                      onCopied={() => notify('Copied app download link.')}
                      onError={() => notify('Could not copy download link.')}
                    />
                  </div>
                </div>

                {artifactQR.length > 0 ? (
                  <div
                    style={{
                      display: 'flex',
                      flexDirection: 'column',
                      alignItems: 'center',
                      gap: 4,
                      padding: 8,
                      borderRadius: 10,
                      background: '#ffffff',
                      border: '1px solid var(--glass-border)',
                      flexShrink: 0
                    }}
                  >
                    <svg
                      width={108}
                      height={108}
                      viewBox={`-4 -4 ${artifactQR.length + 8} ${artifactQR.length + 8}`}
                      shapeRendering="crispEdges"
                      aria-label="Scan QR code to download app"
                    >
                      <rect x={-4} y={-4} width={artifactQR.length + 8} height={artifactQR.length + 8} fill="#ffffff" />
                      {artifactQR.map((row, r) =>
                        row.map((cell, c) =>
                          cell ? <rect key={`${r}-${c}`} x={c} y={r} width={1} height={1} fill="#0f172a" /> : null
                        )
                      )}
                    </svg>
                    <span style={{ fontSize: 9.5, fontWeight: 600, color: '#0f172a' }}>Scan to Install</span>
                  </div>
                ) : (
                  <div
                    style={{
                      fontSize: 11,
                      color: 'var(--text-muted)',
                      padding: '8px 10px',
                      borderRadius: 8,
                      background: 'var(--recessed-bg)',
                      maxWidth: 220
                    }}
                  >
                    Link is too long for a QR code — copy or open the download link below.
                  </div>
                )}
              </div>
            )}

            {matchingBuild.error_message && !matchingBuild.needs_signing_setup && (
              <div style={{ fontSize: 11, color: 'var(--danger)', lineHeight: 1.45 }}>
                {matchingBuild.error_message}
              </div>
            )}
          </div>
        )}
      </div>

      {footerSlot}
    </div>
  );
};
