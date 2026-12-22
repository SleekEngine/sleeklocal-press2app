import React, { useEffect, useMemo, useState } from 'react';
import {
  AlertTriangle,
  Check,
  ChevronDown,
  ChevronRight,
  Copy,
  Download,
  QrCode,
  RefreshCw,
  RotateCcw,
  Smartphone,
  Sparkles,
  Square,
  Terminal,
  X
} from 'lucide-react';
import type { AIFixErrorResponse, PreviewQRState } from '../types';
import { desktopAPI } from '../api/bridge';
import { generateQRMatrix } from '../utils/qr';

interface QRModalProps {
  open: boolean;
  slug: string;
  wpUrl?: string;
  qrState: PreviewQRState | null;
  onUpdateState: (st: PreviewQRState) => void;
  onStart: () => Promise<void>;
  onStop: () => Promise<void>;
  onRestartClean: () => Promise<void>;
  notify: (msg: string) => void;
  onClose: () => void;
}

function isLocalWordPressURL(rawUrl?: string): boolean {
  const trimmed = (rawUrl || '').trim();
  if (!trimmed) return false;
  try {
    const host = new URL(trimmed).hostname.toLowerCase();
    return host === 'localhost' || host === '127.0.0.1' || host === '::1' || host === '[::1]' || host.endsWith('.test');
  } catch {
    const low = trimmed.toLowerCase();
    return low.includes('127.0.0.1') || low.includes('localhost') || /\.test(?:[:/]|$)/.test(low);
  }
}

function phaseLabel(st: PreviewQRState | null): { label: string; cls: string } {
  const phase = st?.phase || st?.mode || 'idle';
  switch (phase) {
    case 'exporting':
      return { label: 'Preparing preview...', cls: 'badge-accent' };
    case 'installing':
      return { label: 'Setting up packages...', cls: 'badge-warn' };
    case 'starting_metro':
      return { label: 'Starting Wi-Fi preview...', cls: 'badge-accent' };
    case 'running':
      return { label: '● Live on Wi-Fi', cls: 'badge-ok' };
    case 'error':
      return { label: 'Preview Error', cls: 'badge-danger' };
    default:
      return { label: 'Ready to Preview', cls: '' };
  }
}

export const QRModal: React.FC<QRModalProps> = ({
  open,
  slug,
  wpUrl,
  qrState,
  onUpdateState,
  onStart,
  onStop,
  onRestartClean,
  notify,
  onClose
}) => {
  const [busy, setBusy] = useState(false);
  const [logsOpen, setLogsOpen] = useState(false);
  const [copied, setCopied] = useState(false);
  const [fixing, setFixing] = useState(false);
  const [fixAttempt, setFixAttempt] = useState(0);
  const [fixDiagnosis, setFixDiagnosis] = useState<AIFixErrorResponse | null>(null);

  const isSameApp = !qrState?.slug || qrState.slug === slug;
  const otherAppSlug = qrState?.slug && qrState.slug !== slug ? qrState.slug : '';
  const rawPhase = qrState?.phase || 'idle';
  const rawActive = Boolean(qrState?.running) || rawPhase === 'exporting' || rawPhase === 'installing' || rawPhase === 'starting_metro';
  const isOtherAppActive = Boolean(otherAppSlug && rawActive);
  const phase = isSameApp ? rawPhase : 'idle';
  const hasLiveQR = Boolean(isSameApp && qrState?.running && phase === 'running' && qrState?.expo_url);
  const url = hasLiveQR ? (qrState?.expo_url || '') : '';
  const matrix = useMemo(() => (url ? generateQRMatrix(url) : []), [url]);

  // Poll live status + logs ONLY while modal is open and a preview session is starting or running.
  useEffect(() => {
    if (!open || !desktopAPI.isDesktop()) return;
    const phase = qrState?.phase || 'idle';
    const shouldPoll = Boolean(qrState?.running) || phase === 'exporting' || phase === 'installing' || phase === 'starting_metro';
    if (!shouldPoll) return;
    const timer = window.setInterval(() => {
      void desktopAPI
.getPreviewQRStatus()
.then((st) => onUpdateState(st))
.catch(() => {});
    }, 1200);
    return () => window.clearInterval(timer);
  }, [open, qrState?.running, qrState?.phase, onUpdateState]);

  // Dismiss on Escape and restore focus to trigger
  useEffect(() => {
    if (!open) return;
    const prevFocused = document.activeElement as HTMLElement | null;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        onClose();
      }
    };
    window.addEventListener('keydown', onKeyDown, true);
    return () => {
      window.removeEventListener('keydown', onKeyDown, true);
      prevFocused?.focus?.();
    };
  }, [open, onClose]);

  if (!open) return null;

  const n = matrix.length;
  const badge = isSameApp ? phaseLabel(qrState) : { label: isOtherAppActive ? 'Busy (Other App)' : 'Ready to Preview', cls: isOtherAppActive ? 'badge-warn' : '' };
  const isActive = isSameApp && rawActive;
  const logLines = isSameApp ? (qrState?.logs || []).slice(-20) : [];
  const hasError = isSameApp && (phase === 'error' || Boolean(qrState?.last_error) || logLines.some((l) => /error|failed|unable to resolve/i.test(l)));

  const handleCopyURL = async () => {
    if (!url) return;
    try {
      await navigator.clipboard.writeText(url);
      setCopied(true);
      notify(`Copied ${url}`);
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      notify('Could not copy URL to clipboard.');
    }
  };

  const handleStart = async () => {
    setBusy(true);
    setFixDiagnosis(null);
    setFixAttempt(0);
    try {
      await onStart();
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not start preview');
    } finally {
      setBusy(false);
    }
  };

  const handleStop = async () => {
    setBusy(true);
    try {
      await onStop();
      notify('Stopped live phone preview.');
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not stop preview');
    } finally {
      setBusy(false);
    }
  };

  const handleRestartClean = async () => {
    setBusy(true);
    setFixDiagnosis(null);
    try {
      await onRestartClean();
      notify('Restarting live phone preview cleanly.');
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Restart Clean failed');
    } finally {
      setBusy(false);
    }
  };

  const handleFixWithAI = async () => {
    const nextAttempt = fixAttempt + 1;
    setFixing(true);
    setFixAttempt(nextAttempt);
    try {
      const res = await desktopAPI.fixErrorWithAI({
        slug,
        source: 'metro',
        logs: [qrState?.last_error || '',...logLines].filter(Boolean).join('\n'),
        attempt: nextAttempt
      });
      setFixDiagnosis(res);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'AI diagnosis failed');
    } finally {
      setFixing(false);
    }
  };

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div
        className="modal-card"
        role="dialog"
        aria-modal="true"
        aria-labelledby="qr-modal-title"
        style={{ maxWidth: 540, width: '92vw' }}
        onClick={(e) => e.stopPropagation()}
      >
        <div
          style={{
            padding: '13px 16px',
            borderBottom: '1px solid var(--glass-border)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 10
          }}
        >
          <div id="qr-modal-title" style={{ display: 'flex', alignItems: 'center', gap: 8, fontWeight: 700, fontSize: 13.5 }}>
            <QrCode size={16} color="var(--accent)" />
            <span>Preview on Your Phone (Wi-Fi)</span>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <span className={`badge ${badge.cls}`} style={{ fontSize: 10.5 }}>
              {badge.label}
            </span>
            <button className="btn btn-ghost btn-icon" onClick={onClose} title="Close modal" aria-label="Close live phone preview modal">
              <X size={15} />
            </button>
          </div>
        </div>

        <div style={{ padding: 18, display: 'flex', flexDirection: 'column', gap: 13, maxHeight: '82vh', overflowY: 'auto' }}>
          {/* Missing Node.js LTS friendly banner (never crashes!) */}
          {qrState && !qrState.node_available && (
            <div
              className="glass-card"
              style={{
                padding: '11px 13px',
                borderRadius: 12,
                borderColor: 'var(--warn)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 10
              }}
            >
              <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8 }}>
                <AlertTriangle size={15} color="var(--warn)" style={{ flexShrink: 0, marginTop: 1 }} />
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>
                  <strong style={{ color: 'var(--text)' }}>One-time free helper needed (Node.js).</strong> Designing your app needs no extra software; install Node.js once only when previewing live on your phone over Wi-Fi.
                </div>
              </div>
              <button
                className="btn btn-primary btn-sm"
                onClick={() =>
                  void desktopAPI
.openURL(qrState.node_download_url || 'https://nodejs.org/en/download')
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open download link'))
                }
              >
                <Download size={12} />
                <span>Download Free Node.js Helper</span>
              </button>
            </div>
)}

          {/* Local SleekLocal Press (.test / 127.0.0.1 / localhost) Phone Guidance Callout */}
          {isLocalWordPressURL(wpUrl) && (
            <div
              className="glass-card"
              role="note"
              style={{
                padding: '11px 13px',
                borderRadius: 12,
                borderColor: 'var(--accent)',
                background: 'var(--accent-soft, rgba(2, 132, 199, 0.08))',
                display: 'flex',
                alignItems: 'flex-start',
                gap: 9
              }}
            >
              <Smartphone size={15} color="var(--accent)" style={{ flexShrink: 0, marginTop: 2 }} />
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.5 }}>
                <strong style={{ color: 'var(--text)' }}>Testing on a real phone?</strong> Local sites on this computer aren&apos;t reachable over Wi-Fi directly — turn on{' '}
                <strong style={{ color: 'var(--text)' }}>Live Preview</strong> in SleekLocal Press (or connect a live HTTPS website) to browse
                real WordPress data on your phone.
              </div>
            </div>
)}

          {/* Cross-app active preview notice */}
          {isOtherAppActive && (
            <div
              className="glass-card"
              role="status"
              style={{
                padding: '11px 13px',
                borderRadius: 12,
                borderColor: 'var(--warn)',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 10
              }}
            >
              <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8 }}>
                <AlertTriangle size={15} color="var(--warn)" style={{ flexShrink: 0, marginTop: 1 }} />
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>
                  <strong style={{ color: 'var(--text)' }}>Currently running for another app.</strong> Stop that preview or start preview here to switch.
                </div>
              </div>
              <button className="btn btn-sm" disabled={busy} onClick={() => void handleStop()}>
                <Square size={11} />
                <span>Stop Other</span>
              </button>
            </div>
          )}

          {/* QR Code + Live Session Info Row (never renders a fake scannable placeholder QR before live session runs) */}
          <div style={{ display: 'grid', gridTemplateColumns: '176px 1fr', gap: 16, alignItems: 'center' }}>
            <div
              style={{
                width: 176,
                height: 176,
                padding: 10,
                borderRadius: 15,
                background: hasLiveQR && n > 0 ? '#ffffff' : 'var(--recessed-bg)',
                border: hasLiveQR && n > 0 ? '1px solid #e2e8f0' : '1px dashed var(--glass-border-strong)',
                boxShadow: hasLiveQR && n > 0 ? '0 8px 24px rgba(15, 23, 42, 0.08)' : 'none',
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                justifyContent: 'center',
                textAlign: 'center',
                gap: 8
              }}
            >
              {hasLiveQR && n > 0 ? (
                <svg
                  width="154"
                  height="154"
                  viewBox={`-4 -4 ${n + 8} ${n + 8}`}
                  shapeRendering="crispEdges"
                  role="img"
                  aria-label={`Scannable QR code for ${url}`}
                >
                  <rect x={-4} y={-4} width={n + 8} height={n + 8} fill="#ffffff" />
                  {matrix.map((row, r) =>
                    row.map((on, c) =>
                      on ? <rect key={`${r}-${c}`} x={c} y={r} width={1} height={1} fill="#090E17" /> : null
                    )
                  )}
                </svg>
              ) : hasLiveQR && n === 0 ? (
                <span style={{ fontSize: 11, color: 'var(--text-muted)', lineHeight: 1.4, padding: '0 6px' }}>
                  Link is too long for a QR code — copy or open the preview link on the right.
                </span>
              ) : (
                <>
                  <QrCode size={34} color="var(--text-soft)" style={{ opacity: 0.7 }} />
                  <span style={{ fontSize: 11.5, fontWeight: 600, color: 'var(--text-muted)', lineHeight: 1.35 }}>
                    {isActive ? 'Starting phone preview...' : 'Start Live Preview to generate QR'}
                  </span>
                </>
              )}
            </div>

            <div style={{ display: 'flex', flexDirection: 'column', gap: 9, minWidth: 0 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
                {hasLiveQR ? (
                  <>
                    <span className="mono badge badge-accent" style={{ fontSize: 11, padding: '3px 9px' }}>
                      {url}
                    </span>
                    <button className="btn btn-sm" style={{ height: 24, padding: '0 8px' }} onClick={() => void handleCopyURL()}>
                      {copied ? <Check size={11} color="var(--ok)" />: <Copy size={11} />}
                      <span>{copied ? 'Copied': 'Copy URL'}</span>
                    </button>
                  </>
): (
                  <span className="badge" style={{ fontSize: 11, padding: '3px 9px' }}>
                    {isActive ? 'Creating Wi-Fi preview link...': 'Ready to preview on your phone'}
                  </span>
)}
              </div>

              <p style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                {qrState?.note ||
                  'Start a live Wi-Fi preview whenever you want to test your app on a real iPhone or Android phone using the free Expo Go app.'}
              </p>

              {qrState?.hot_synced_at && (
                <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', fontSize: 10.5, color: 'var(--text-soft)' }}>
                  <span className="badge badge-ok" style={{ fontSize: 10 }}>Live Updates Active</span>
                </div>
              )}
            </div>
          </div>

          {/* Primary Action Bar */}
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
            {isActive ? (
              <>
                <button className="btn" style={{ flex: 1 }} disabled={busy} onClick={() => void handleStop()}>
                  <Square size={12} />
                  <span>Stop Phone Preview</span>
                </button>
                <button className="btn btn-sm" style={{ height: 31 }} disabled={busy} onClick={() => void handleRestartClean()} title="Refresh and restart preview cleanly">
                  <RotateCcw size={12} />
                  <span>Restart Clean</span>
                </button>
              </>
): (
              <>
                <button className="btn btn-primary" style={{ flex: 1 }} disabled={busy} onClick={() => void handleStart()}>
                  <Smartphone size={14} />
                  <span>{busy ? 'Starting...': 'Start Live Phone Preview'}</span>
                </button>
                <button className="btn btn-sm" style={{ height: 31 }} disabled={busy} onClick={() => void handleRestartClean()} title="Refresh and restart preview cleanly">
                  <RefreshCw size={12} />
                  <span>Restart Clean</span>
                </button>
              </>
)}

            {hasError && (
              <button
                className="btn btn-sm"
                style={{ height: 31, borderColor: 'var(--accent)', color: 'var(--accent-text)' }}
                disabled={fixing || (fixDiagnosis?.cap_reached ?? false)}
                onClick={() => void handleFixWithAI()}
              >
                <Sparkles size={12} />
                <span>{fixing ? 'Diagnosing...': '1-Click Fix Error with AI'}</span>
              </button>
)}
          </div>

          {/* AI Error Diagnosis Card */}
          {fixDiagnosis && (
            <div className="glass-card" style={{ padding: 12, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 6 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                <span style={{ fontWeight: 600, fontSize: 12, display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                  <Sparkles size={13} color="var(--accent)" />
                  {fixDiagnosis.diagnosis}
                </span>
                <span className="badge" style={{ fontSize: 9.5 }}>
                  Attempt {fixDiagnosis.retry_count}/{fixDiagnosis.max_retries}
                </span>
              </div>
              <p style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{fixDiagnosis.plain_cause}</p>
              <p style={{ fontSize: 11.5, color: 'var(--text)' }}>
                <strong>Fix:</strong> {fixDiagnosis.suggested_fix}
              </p>
              {fixDiagnosis.safe_action === 'restart_clean' && !fixDiagnosis.cap_reached && (
                <div>
                  <button className="btn btn-primary btn-sm" disabled={busy} onClick={() => void handleRestartClean()}>
                    <RotateCcw size={11} />
                    <span>{busy ? 'Restarting...': 'Run Restart Clean Now'}</span>
                  </button>
                </div>
)}
              {fixDiagnosis.safe_action === 'install_node' && (
                <div>
                  <button
                    className="btn btn-primary btn-sm"
                    onClick={() =>
                      void desktopAPI
.openURL('https://nodejs.org/en/download')
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open download link'))
                    }
                  >
                    <Download size={11} />
                    <span>Download Node.js LTS</span>
                  </button>
                </div>
)}
            </div>
)}

          {/* Collapsible Live Preview Log Tail (Last 20 ANSI-Stripped Redacted Lines) */}
          <div style={{ borderTop: '1px solid var(--glass-border)', paddingTop: 10 }}>
            <button
              className="btn btn-ghost btn-sm"
              style={{ width: '100%', justifyContent: 'space-between', padding: '0 4px', height: 24 }}
              onClick={() => setLogsOpen((v) => !v)}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 11.5, fontWeight: 600 }}>
                <Terminal size={12} />
                <span>Technical Preview Logs ({logLines.length} lines)</span>
              </span>
              {logsOpen ? <ChevronDown size={13} />: <ChevronRight size={13} />}
            </button>
            {logsOpen && (
              <pre
                className="terminal-card mono"
                style={{
                  marginTop: 7,
                  maxHeight: 150,
                  overflowY: 'auto',
                  fontSize: 10.5,
                  lineHeight: 1.5,
                  whiteSpace: 'pre-wrap',
                  wordBreak: 'break-word'
                }}
              >
                {logLines.length > 0
                  ? logLines.join('\n')
: 'Click "Start Live Phone Preview" to launch a live preview on your local Wi-Fi.'}
              </pre>
)}
          </div>
        </div>
      </div>
    </div>
);
};
