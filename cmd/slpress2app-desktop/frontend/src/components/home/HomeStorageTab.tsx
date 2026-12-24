import React, { useState } from 'react';
import {
  ArrowUpCircle,
  ChevronDown,
  ChevronRight,
  FolderOpen,
  KeyRound,
  Lock,
  RefreshCw,
  ShieldCheck,
  Zap
} from 'lucide-react';
import type {
  AITestConnectionResponse,
  AppInfo,
  DaemonStatusInfo,
  SecretStatusResult,
  UpdateCheckResult
} from '../../types';
import { desktopAPI } from '../../api/bridge';
import { StudioSelect } from '../StudioControls';

function toPrivacyPath(raw?: string): string {
  if (!raw) return '—';
  return raw
    .replace(/^[A-Za-z]:\\Users\\[^\\]+\\/i, '~\\')
    .replace(/^\/(Users|home)\/[^/]+\//i, '~/');
}

function friendlyProviderLabel(provider: string): string {
  switch (provider) {
    case 'gemini':
      return 'Google Gemini API Key';
    case 'openai':
      return 'OpenAI (ChatGPT) API Key';
    case 'anthropic':
      return 'Anthropic Claude API Key';
    case 'ollama_url':
      return 'Free Offline AI address';
    default:
      return 'AI setting';
  }
}

export interface HomeStorageTabProps {
  appInfo: AppInfo | null;
  daemon: DaemonStatusInfo | null;
  liveRam: number;
  secrets: SecretStatusResult | null;
  updateInfo: UpdateCheckResult | null;
  updateChannel: 'stable' | 'beta';
  checkingUpdate: boolean;
  onOpenUpdates: () => void;
  onChangeUpdateChannel: (ch: 'stable' | 'beta') => Promise<void>;
  onCheckUpdatesNow: () => Promise<void>;
  onRefreshSecrets: () => Promise<void>;
  notify: (msg: string) => void;
}

export const HomeStorageTab: React.FC<HomeStorageTabProps> = ({
  appInfo,
  daemon,
  liveRam,
  secrets,
  updateInfo,
  updateChannel,
  checkingUpdate,
  onOpenUpdates,
  onChangeUpdateChannel,
  onCheckUpdatesNow,
  onRefreshSecrets,
  notify
}) => {
  const [secretProvider, setSecretProvider] = useState('gemini');
  const [secretValue, setSecretValue] = useState('');
  const [confirmDeleteProvider, setConfirmDeleteProvider] = useState<string | null>(null);
  const [testingProvider, setTestingProvider] = useState<string | null>(null);
  const [testResults, setTestResults] = useState<Record<string, AITestConnectionResponse>>({});
  const [diagnosticsOpen, setDiagnosticsOpen] = useState(false);

  const handleSaveSecret = async (e: React.FormEvent) => {
    e.preventDefault();
    const effectiveValue =
      secretProvider === 'ollama_url' && !secretValue.trim()
        ? 'http://127.0.0.1:11434'
        : secretValue.trim();
    if (!effectiveValue) return;
    try {
      await desktopAPI.setSecret(secretProvider, effectiveValue);
      setSecretValue('');
      await onRefreshSecrets();
      notify(`Saved ${friendlyProviderLabel(secretProvider)} securely on this PC.`);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to save API key');
    }
  };

  const handleDeleteSecret = async (provider: string) => {
    try {
      await desktopAPI.deleteSecret(provider);
      await onRefreshSecrets();
      setTestResults((prev) => {
        const next = { ...prev };
        delete next[provider];
        return next;
      });
      notify(`Removed ${friendlyProviderLabel(provider)} from this PC.`);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to remove API key');
    }
  };

  const handleTestProvider = async (provider: string) => {
    const norm = provider === 'ollama_url' ? 'ollama' : provider;
    setTestingProvider(provider);
    try {
      const res = await desktopAPI.testAIConnection(norm);
      setTestResults((prev) => ({ ...prev, [provider]: res }));
      notify(res.message);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Connection test failed');
    } finally {
      setTestingProvider(null);
    }
  };

  const providerList = secrets?.providers || [
    { provider: 'gemini', configured: false, masked: '' },
    { provider: 'openai', configured: false, masked: '' },
    { provider: 'anthropic', configured: false, masked: '' },
    { provider: 'ollama_url', configured: false, masked: '' }
  ];

  const orderedProviders = ['gemini', 'openai', 'anthropic', 'ollama_url'].map(
    (key) => providerList.find((p) => p.provider === key) || { provider: key, configured: false, masked: '' }
  );

  return (
    <section className="bento-page">
      <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
        <div>
          <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>Settings, AI Helper &amp; Updates</h1>
          <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Manage where Press2App saves your projects, check for app updates, and optionally add your own AI key.
          </p>
        </div>
        <span className="badge badge-ok" style={{ fontSize: 11 }}>
          <ShieldCheck size={12} /> 100% Local &amp; Encrypted
        </span>
      </div>

      {/* Top Row: 3 Clean Beginner-Friendly Cards */}
      <div className="bento-grid-12">
        {/* Card 1: App Data Folder */}
        <div className="bento-kpi-tile bento-col-4">
          <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
            <span className="micro-heading">App Data Folder</span>
            <div
              className="mono"
              style={{
                fontSize: 11.5,
                fontWeight: 600,
                color: 'var(--text)',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap'
              }}
              title={toPrivacyPath(appInfo?.home)}
            >
              {toPrivacyPath(appInfo?.home)}
            </div>
            <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
              Stores your apps, backups, icons, and exported folders
            </div>
          </div>
          <div>
            {appInfo?.home ? (
              <button
                className="btn btn-sm"
                style={{ width: '100%' }}
                onClick={() => {
                  void desktopAPI
                    .openFolder(appInfo.home)
                    .catch((err) => notify(err instanceof Error ? err.message : 'Could not open data folder'));
                }}
              >
                <FolderOpen size={12} />
                <span>Open Data Folder</span>
              </button>
            ) : (
              <span className="badge">Portable Mode</span>
            )}
          </div>
        </div>

        {/* Card 2: App Performance */}
        <div className="bento-kpi-tile bento-col-4">
          <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
            <span className="micro-heading">App Performance</span>
            <div
              style={{
                fontSize: 18,
                fontWeight: 700,
                letterSpacing: '-0.025em',
                color: liveRam > 110 ? 'var(--warn)' : 'var(--ok)',
                fontVariantNumeric: 'tabular-nums'
              }}
            >
              {liveRam > 0 ? `${liveRam} MB` : 'Ready'}
              <span style={{ fontSize: 11.5, fontWeight: 500, color: 'var(--text-muted)', marginLeft: 6 }}>Memory Used</span>
            </div>
            <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>
              Lightweight desktop studio — zero background build servers running
            </div>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
            <span className="badge badge-ok" style={{ fontSize: 10 }}>Fast Offline Studio</span>
          </div>
        </div>

        {/* Card 3: App Updates */}
        <div className="bento-kpi-tile bento-col-4">
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
              <span className="micro-heading">App Updates</span>
              <span className="mono" style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>v{appInfo?.version || '0.1.0'}</span>
            </div>
            <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
              <button
                className={updateChannel === 'stable' ? 'active' : ''}
                style={{ height: 22, fontSize: 10.5 }}
                onClick={() => void onChangeUpdateChannel('stable')}
              >
                Stable
              </button>
              <button
                className={updateChannel === 'beta' ? 'active' : ''}
                style={{ height: 22, fontSize: 10.5 }}
                onClick={() => void onChangeUpdateChannel('beta')}
              >
                Beta
              </button>
            </div>
          </div>
          <div style={{ display: 'flex', gap: 6 }}>
            <button className="btn btn-sm" style={{ flex: 1, height: 26, fontSize: 11 }} disabled={checkingUpdate} onClick={() => void onCheckUpdatesNow()}>
              <RefreshCw size={11} />
              <span>{checkingUpdate ? 'Checking...' : 'Check for Updates'}</span>
            </button>
            <button
              className={`btn btn-sm ${updateInfo?.update_available ? 'btn-soft' : ''}`}
              style={{ height: 26, fontSize: 11 }}
              onClick={onOpenUpdates}
            >
              <ArrowUpCircle size={11} />
              <span>{updateInfo?.update_available ? `v${updateInfo.latest_version}` : 'Details'}</span>
            </button>
          </div>
        </div>
      </div>

      {/* Bottom Row: Optional Built-In AI Helper Keys */}
      <div className="bento-grid-12">
        <div className="bento-tile bento-col-5" style={{ justifyContent: 'space-between' }}>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 11 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                <KeyRound size={15} color="var(--accent)" />
                <span style={{ fontWeight: 600, fontSize: 14 }}>Built-In AI Helper (Optional)</span>
              </div>
              <span className="badge badge-ok" style={{ fontSize: 10 }}>
                <ShieldCheck size={11} /> Encrypted
              </span>
            </div>

            <p style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.5 }}>
              Optional: add your own AI key if you want Press2App&apos;s built-in Design AI Helper to write copy or adjust pages for you. Keys stay encrypted on Windows and are never included in exported apps.
            </p>

            <form onSubmit={(e) => void handleSaveSecret(e)} style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
              <div>
                <label className="field-label" htmlFor="dpapi-provider-select">AI Service</label>
                <StudioSelect
                  id="dpapi-provider-select"
                  ariaLabel="AI Service"
                  value={secretProvider}
                  onChange={(val) => {
                    setSecretProvider(val);
                    setSecretValue('');
                  }}
                  options={[
                    { value: 'gemini', label: 'Google Gemini API Key' },
                    { value: 'openai', label: 'OpenAI (ChatGPT) API Key' },
                    { value: 'anthropic', label: 'Anthropic Claude API Key' },
                    { value: 'ollama_url', label: 'Free Offline AI (Ollama)' }
                  ]}
                />
              </div>
              <div>
                <label className="field-label" htmlFor="dpapi-secret-input">
                  {secretProvider === 'ollama_url' ? 'Free Offline AI (Ollama)' : 'API Key'}
                </label>
                <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginBottom: 4 }}>
                  {secretProvider === 'ollama_url'
                    ? 'Free Offline AI (Ollama) — ready on this PC, no link needed'
                    : 'Secret pass from Gemini, OpenAI, or Claude (optional)'}
                </div>
                <input
                  id="dpapi-secret-input"
                  className="input"
                  type={secretProvider === 'ollama_url' ? 'text' : 'password'}
                  placeholder={
                    secretProvider === 'ollama_url'
                      ? 'Leave blank to use default on this PC'
                      : 'Paste your API key (saved encrypted on this PC)...'
                  }
                  value={secretValue}
                  onChange={(e) => setSecretValue(e.target.value)}
                />
              </div>
              <button
                className="btn btn-primary"
                type="submit"
                disabled={secretProvider !== 'ollama_url' && !secretValue.trim()}
                style={{ width: '100%' }}
              >
                <Lock size={12} />
                <span>{secretProvider === 'ollama_url' ? 'Save Offline AI Address' : 'Save API Key Securely'}</span>
              </button>
            </form>
          </div>

          <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingTop: 10, borderTop: '1px solid var(--glass-border)' }}>
            Encrypted for your Windows user account only
          </div>
        </div>

        <div className="bento-tile bento-col-7">
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
            <div>
              <div style={{ fontWeight: 600, fontSize: 14 }}>Connected AI Services</div>
              <div style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                Pick any cloud AI provider or use Ollama for 100% free offline AI on your computer.
              </div>
            </div>
            <span className="badge" style={{ fontSize: 10.5 }}>
              {orderedProviders.filter((p) => p.configured).length} / 4 Saved
            </span>
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, flex: 1 }}>
            {orderedProviders.map((p) => {
              const tRes = testResults[p.provider];
              const meta =
                p.provider === 'gemini'
                  ? { label: 'Google Gemini', sub: 'Fast visual planning & layout ideas' }
                  : p.provider === 'openai'
                    ? { label: 'OpenAI (ChatGPT)', sub: 'Smart layout & text edits' }
                    : p.provider === 'anthropic'
                      ? { label: 'Anthropic Claude', sub: 'Detailed page design & copywriting' }
                      : { label: 'Local Ollama', sub: '100% free offline AI on your PC' };
              return (
                <div key={p.provider} className="bento-subtile" style={{ justifyContent: 'space-between', padding: '12px 13px' }}>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12.5 }}>{meta.label}</span>
                      <span className={`badge ${p.configured ? 'badge-ok' : ''}`} style={{ fontSize: 10 }}>
                        {p.configured ? p.masked : p.provider === 'ollama_url' ? 'Local Default' : 'Not Set'}
                      </span>
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>{meta.sub}</div>
                    {tRes && (
                      <div style={{ fontSize: 10.5, color: tRes.ok ? 'var(--ok)' : 'var(--warn)', marginTop: 2 }}>
                        {tRes.message}
                      </div>
                    )}
                  </div>
                  <div style={{ display: 'flex', gap: 6, marginTop: 4 }}>
                    {confirmDeleteProvider === p.provider ? (
                      <>
                        <button
                          type="button"
                          className="btn btn-sm"
                          style={{
                            height: 26,
                            fontSize: 11,
                            flex: 1,
                            background: 'var(--danger)',
                            borderColor: 'var(--danger)',
                            color: '#FFFFFF'
                          }}
                          onClick={() => {
                            setConfirmDeleteProvider(null);
                            void handleDeleteSecret(p.provider);
                          }}
                        >
                          Confirm Delete
                        </button>
                        <button
                          type="button"
                          className="btn btn-sm"
                          style={{ height: 26, fontSize: 11 }}
                          onClick={() => setConfirmDeleteProvider(null)}
                        >
                          Cancel
                        </button>
                      </>
                    ) : (
                      <>
                        {!p.configured && p.provider !== 'ollama_url' ? (
                          <button
                            type="button"
                            className="btn btn-soft btn-sm"
                            style={{ height: 26, fontSize: 11, flex: 1 }}
                            onClick={() => {
                              setSecretProvider(p.provider);
                              document.getElementById('dpapi-secret-input')?.focus();
                            }}
                          >
                            <KeyRound size={11} />
                            <span>Add Key</span>
                          </button>
                        ) : (
                          <button
                            type="button"
                            className="btn btn-sm"
                            style={{ height: 26, fontSize: 11, flex: 1 }}
                            disabled={testingProvider === p.provider}
                            onClick={() => void handleTestProvider(p.provider)}
                          >
                            <Zap size={11} />
                            <span>{testingProvider === p.provider ? 'Testing...' : 'Test Connection'}</span>
                          </button>
                        )}
                        {p.configured && (
                          <button
                            type="button"
                            className="btn btn-ghost btn-sm"
                            style={{ height: 26, fontSize: 11, color: 'var(--danger)' }}
                            onClick={() => setConfirmDeleteProvider(p.provider)}
                            title={`Remove ${meta.label} key`}
                          >
                            Remove
                          </button>
                        )}
                      </>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      </div>

      {/* Collapsed System Diagnostics — Hidden by default so beginners aren't shown PIDs & engine versions */}
      <div className="glass-panel" style={{ padding: 0, overflow: 'hidden' }}>
        <button
          type="button"
          className="inspector-accordion-trigger"
          style={{ width: '100%', padding: '11px 16px', fontSize: 12, fontWeight: 600 }}
          aria-expanded={diagnosticsOpen}
          onClick={() => setDiagnosticsOpen((v) => !v)}
        >
          <span>System Diagnostics (Background Service &amp; Runtime Versions)</span>
          {diagnosticsOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
        </button>
        {diagnosticsOpen && (
          <div style={{ padding: '0 16px 14px', display: 'flex', gap: 18, flexWrap: 'wrap', fontSize: 11.5, color: 'var(--text-muted)' }}>
            <span>
              <strong>Service:</strong> <code className="mono">slpress2appd</code> (PID {daemon?.pid || '—'})
            </span>
            <span>
              <strong>Channel:</strong> Local Windows Named Pipe (Private)
            </span>
            <span>
              <strong>UI Runtime:</strong> WebView2 {appInfo?.webview2_version || 'Detected'}
            </span>
            <span>
              <strong>Version:</strong> v{appInfo?.version || '0.1.0'}
            </span>
          </div>
        )}
      </div>
    </section>
  );
};
