import React, { useEffect, useState } from 'react';
import {
  AlertTriangle,
  ArrowUpCircle,
  CheckCircle2,
  Download,
  ExternalLink,
  Play,
  RefreshCw,
  ShieldCheck,
  Sparkles,
  WifiOff,
  X
} from 'lucide-react';
import type { StagedUpdateResult, UpdateCheckResult } from '../types';
import { desktopAPI } from '../api/bridge';

interface UpdateModalProps {
  open: boolean;
  currentVersion: string;
  channel: 'stable' | 'beta';
  updateInfo: UpdateCheckResult | null;
  checking: boolean;
  onChangeChannel: (ch: 'stable' | 'beta') => Promise<void>;
  onCheckNow: () => Promise<void>;
  onClose: () => void;
}

const OFFICIAL_RELEASES_PREFIX = 'https://github.com/SleekEngine/sleeklocal-press2app/releases';

export const UpdateModal: React.FC<UpdateModalProps> = ({
  open,
  currentVersion,
  channel,
  updateInfo,
  checking,
  onChangeChannel,
  onCheckNow,
  onClose
}) => {
  const [staging, setStaging] = useState(false);
  const [launching, setLaunching] = useState(false);
  const [staged, setStaged] = useState<StagedUpdateResult | null>(null);
  const [stageError, setStageError] = useState<string | null>(null);
  const [verifyDetailsOpen, setVerifyDetailsOpen] = useState(false);

  useEffect(() => {
    setStaged(null);
    setStageError(null);
  }, [updateInfo?.tag_name, updateInfo?.release_base_url, channel]);

  // Dismiss on Escape (unless actively staging/launching an update) and restore focus to trigger
  useEffect(() => {
    if (!open) return;
    const prevFocused = document.activeElement as HTMLElement | null;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        if (!staging && !launching) {
          onClose();
        }
      }
    };
    window.addEventListener('keydown', onKeyDown, true);
    return () => {
      window.removeEventListener('keydown', onKeyDown, true);
      prevFocused?.focus?.();
    };
  }, [open, onClose, staging, launching]);

  if (!open) return null;

  const current = updateInfo?.current_version || currentVersion || '0.1.0';
  const latest = updateInfo?.latest_version || current;
  const available = Boolean(updateInfo?.update_available);
  const rawReleaseURL = updateInfo?.release_url || OFFICIAL_RELEASES_PREFIX;
  const safeReleaseURL = rawReleaseURL.startsWith(OFFICIAL_RELEASES_PREFIX)
    ? rawReleaseURL
: OFFICIAL_RELEASES_PREFIX;
  const releaseBaseURL =
    updateInfo?.release_base_url ||
    (updateInfo?.tag_name ? `${OFFICIAL_RELEASES_PREFIX}/download/${updateInfo.tag_name}`: '');

  const handleStageUpdate = async () => {
    if (!releaseBaseURL || staging) return;
    setStaging(true);
    setStageError(null);
    try {
      const res = await desktopAPI.stageUpdate(releaseBaseURL, updateInfo?.asset_name || '');
      setStaged(res);
    } catch (err) {
      setStaged(null);
      setStageError((err as Error).message || 'Could not verify this update safely.');
    } finally {
      setStaging(false);
    }
  };

  const handleLaunchVerified = async () => {
    if (!staged?.staged_path || launching) return;
    setLaunching(true);
    setStageError(null);
    try {
      await desktopAPI.launchStagedInstaller(staged.staged_path);
    } catch (err) {
      setStageError((err as Error).message || 'Could not launch verified installer.');
    } finally {
      setLaunching(false);
    }
  };

  const handleOpenGitHubRelease = async () => {
    setStageError(null);
    try {
      await desktopAPI.openURL(safeReleaseURL);
    } catch (err) {
      setStageError((err as Error).message || 'Could not open GitHub release page.');
    }
  };

  return (
    <div className="modal-backdrop" onClick={() => { if (!staging && !launching) onClose(); }}>
      <div
        className="modal-card"
        role="dialog"
        aria-modal="true"
        aria-labelledby="update-modal-title"
        style={{ width: 510 }}
        onClick={(e) => e.stopPropagation()}
      >
        <div
          style={{
            padding: '14px 16px',
            borderBottom: '1px solid var(--glass-border)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between'
          }}
        >
          <div id="update-modal-title" style={{ display: 'flex', alignItems: 'center', gap: 8, fontWeight: 700, fontSize: 14 }}>
            <ArrowUpCircle size={16} color="var(--accent)" />
            <span>SleekLocal Press2App Updates</span>
          </div>
          <button
            type="button"
            className="btn btn-ghost btn-icon"
            disabled={staging || launching}
            onClick={() => { if (!staging && !launching) onClose(); }}
            title={staging || launching ? 'Please wait until verification finishes' : 'Close'}
            aria-label="Close updates modal"
          >
            <X size={15} />
          </button>
        </div>

        <div style={{ padding: 18, display: 'flex', flexDirection: 'column', gap: 14 }}>
          {/* Version Summary Card */}
          <div
            style={{
              padding: 14,
              borderRadius: 12,
              background: 'var(--recessed-bg)',
              border: '1px solid var(--recessed-border)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 12
            }}
          >
            <div>
              <div className="micro-heading" style={{ marginBottom: 4 }}>Current vs. Latest</div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 14, fontWeight: 700 }}>
                <span className="mono">v{current}</span>
                <span style={{ color: 'var(--text-soft)' }}>→</span>
                <span className="mono" style={{ color: available ? 'var(--accent-text)': 'var(--ok)' }}>
                  v{latest}
                </span>
              </div>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 3 }}>
                {updateInfo?.offline
                  ? 'Offline — update check paused gracefully.'
: available
                    ? updateInfo?.release_name || `Version ${latest} is ready to download and verify.`
: updateInfo?.status_message || 'You are running the latest version on this channel.'}
              </div>
            </div>

            {updateInfo?.offline ? (
              <span className="badge" style={{ flexShrink: 0 }}>
                <WifiOff size={11} /> Offline
              </span>
): available ? (
              <span className="badge badge-accent" style={{ flexShrink: 0 }}>
                <Sparkles size={11} /> Update Ready
              </span>
): (
              <span className="badge badge-ok" style={{ flexShrink: 0 }}>
                <CheckCircle2 size={11} /> Up to Date
              </span>
)}
          </div>

          {/* Stable | Beta Channel Toggle */}
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12 }}>
            <div>
              <div style={{ fontWeight: 600, fontSize: 12.5 }}>Release Channel</div>
              <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                {channel === 'beta'
                  ? 'Includes early preview versions.'
: 'Verified stable releases only (recommended).'}
              </div>
            </div>
            <div className="seg-control" style={{ width: 176, gridTemplateColumns: '1fr 1fr' }}>
              <button className={channel === 'stable' ? 'active': ''} onClick={() => void onChangeChannel('stable')}>
                Stable
              </button>
              <button className={channel === 'beta' ? 'active': ''} onClick={() => void onChangeChannel('beta')}>
                Beta
              </button>
            </div>
          </div>

          {/* Signed Release Verification Badge */}
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <span className={`badge ${staged ? 'badge-ok': ''}`}>
              <ShieldCheck size={11} />
              {staged
                ? 'Signed & Verified Installer'
: staging
                  ? 'Verifying Digital Signature...'
: 'Signed & Verified Release Updates'}
            </span>
            {updateInfo?.from_cache && (
              <span className="badge" style={{ fontSize: 10.5 }}>
                Checked recently
              </span>
)}
          </div>

          {/* Verified Artifact Details */}
          {staged && (
            <div
              style={{
                padding: '10px 12px',
                borderRadius: 10,
                background: 'rgba(16, 185, 129, 0.08)',
                border: '1px solid rgba(16, 185, 129, 0.28)',
                fontSize: 11.5,
                display: 'flex',
                flexDirection: 'column',
                gap: 4
              }}
            >
              <div style={{ fontWeight: 600, color: 'var(--ok)' }}>
                Official SleekLocal digital signature verified ({(staged.size_bytes / (1024 * 1024)).toFixed(1)} MB)
              </div>
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                style={{ width: 'fit-content', height: 20, padding: '0 2px', fontSize: 10.5, color: 'var(--text-muted)' }}
                aria-expanded={verifyDetailsOpen}
                onClick={() => setVerifyDetailsOpen((v) => !v)}
              >
                <span>{verifyDetailsOpen ? 'Hide Verification Details' : 'Verification Details'}</span>
              </button>
              {verifyDetailsOpen && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 3, paddingTop: 2 }}>
                  <div className="mono" style={{ fontSize: 10.5, color: 'var(--text-muted)', wordBreak: 'break-all' }}>
                    File: {staged.asset_name}
                  </div>
                  <div className="mono" style={{ fontSize: 10.5, color: 'var(--text-muted)', wordBreak: 'break-all' }}>
                    SHA-256: {staged.sha256}
                  </div>
                  <div style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                    Signing key: #{staged.verified_key_index} ({staged.verified_key_label})
                  </div>
                </div>
              )}
            </div>
)}

          {/* Verification Error */}
          {stageError && (
            <div
              style={{
                padding: '10px 12px',
                borderRadius: 10,
                background: 'rgba(239, 68, 68, 0.08)',
                border: '1px solid rgba(239, 68, 68, 0.28)',
                color: 'var(--danger)',
                fontSize: 11.5,
                display: 'flex',
                alignItems: 'flex-start',
                gap: 8
              }}
            >
              <AlertTriangle size={14} style={{ flexShrink: 0, marginTop: 1 }} />
              <span>{stageError}</span>
            </div>
)}

          {/* Release Highlights */}
          {updateInfo?.highlights && updateInfo.highlights.length > 0 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
              <div className="micro-heading">What&apos;s New in v{latest}</div>
              <ul
                style={{
                  margin: 0,
                  paddingLeft: 18,
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 4,
                  fontSize: 12,
                  color: 'var(--text-muted)'
                }}
              >
                {updateInfo.highlights.map((h, idx) => (
                  <li key={idx}>{h}</li>
))}
              </ul>
            </div>
)}

          {/* Primary Action Row */}
          <div style={{ display: 'flex', gap: 8, paddingTop: 4 }}>
            <button
              className="btn"
              style={{ flex: 1 }}
              disabled={checking || staging}
              onClick={() => void onCheckNow()}
            >
              <RefreshCw size={13} />
              <span>{checking ? 'Checking...': 'Check Now'}</span>
            </button>

            {available ? (
              staged ? (
                <button
                  className="btn btn-primary"
                  style={{ flex: 1.5 }}
                  disabled={launching}
                  onClick={() => void handleLaunchVerified()}
                >
                  <Play size={13} />
                  <span>{launching ? 'Launching...': 'Launch Verified Installer'}</span>
                </button>
): (
                <button
                  className="btn btn-primary"
                  style={{ flex: 1.5 }}
                  disabled={staging || !releaseBaseURL}
                  onClick={() => void handleStageUpdate()}
                >
                  <Download size={13} />
                  <span>{staging ? 'Downloading & Verifying...': 'Download & Verify Update'}</span>
                </button>
)
): (
              <button
                className="btn btn-soft"
                style={{ flex: 1.5 }}
                onClick={() => void handleOpenGitHubRelease()}
              >
                <ExternalLink size={13} />
                <span>View Release Notes</span>
              </button>
)}
          </div>

          {/* Secondary Release Notes Link when Update Available */}
          {available && (
            <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
              <button
                className="btn btn-ghost"
                style={{ fontSize: 11.5, padding: '4px 8px' }}
                onClick={() => void handleOpenGitHubRelease()}
              >
                <ExternalLink size={12} />
                <span>View Release Notes</span>
              </button>
            </div>
)}
        </div>
      </div>
    </div>
);
};
