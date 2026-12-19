import React, { useState } from 'react';
import { ArrowUpCircle, FolderOpen, KeyRound, Lock, RefreshCw, ShieldCheck, Trash2, Zap } from 'lucide-react';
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
  const [testingProvider, setTestingProvider] = useState<string | null>(null);
  const [testResults, setTestResults] = useState<Record<string, AITestConnectionResponse>>({});

  const handleSaveSecret = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!secretValue.trim()) return;
    try {
      await desktopAPI.setSecret(secretProvider, secretValue.trim());
      setSecretValue('');
      await onRefreshSecrets();
      notify(`Saved ${secretProvider} encrypted locally on Windows.`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Failed to store secret');
    }
  };

  const handleDeleteSecret = async (provider: string) => {
    try {
      await desktopAPI.deleteSecret(provider);
      await onRefreshSecrets();
      setTestResults((prev) => {
        const next = {...prev };
        delete next[provider];
        return next;
      });
      notify(`Cleared ${provider} from encrypted key vault.`);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Failed to clear secret');
    }
  };

  const handleTestProvider = async (provider: string) => {
    const norm = provider === 'ollama_url' ? 'ollama': provider;
    setTestingProvider(provider);
    try {
      const res = await desktopAPI.testAIConnection(norm);
      setTestResults((prev) => ({...prev, [provider]: res }));
      notify(res.message);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Connection test failed');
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
                <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>Storage, API Keys &amp; Updates</h1>
                <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
                  Portable app folder, Windows-encrypted AI keys, and verified updates.
                </p>
              </div>
              <span className="badge badge-ok" style={{ fontSize: 11 }}>
                <ShieldCheck size={12} /> Portable &amp; Encrypted
              </span>
            </div>

            {/* Top Row: 4 Equal Bento KPI Tiles */}
            <div className="bento-grid-12">
              {/* KPI 1: Portable Home Directory */}
              <div className="bento-kpi-tile bento-col-3">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  <span className="micro-heading">Portable Home Directory</span>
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
                </div>
                <div>
                  {appInfo?.home ? (
                    <button
                      className="btn btn-sm"
                      style={{ width: '100%' }}
                      onClick={() => {
                        void desktopAPI
.openFolder(appInfo.home)
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open data folder'));
                      }}
                    >
                      <FolderOpen size={12} />
                      <span>Open Data Folder</span>
                    </button>
): (
                    <span className="badge">Portable Mode</span>
)}
                </div>
              </div>

              {/* KPI 2: Zero-Node RAM Footprint */}
              <div className="bento-kpi-tile bento-col-3">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  <span className="micro-heading">Zero-Node RAM Footprint</span>
                  <div style={{ fontSize: 18, fontWeight: 700, letterSpacing: '-0.025em', color: 'var(--ok)', fontVariantNumeric: 'tabular-nums' }}>
                    {liveRam > 0 ? `${liveRam} MB`: '47 MB'}
                    <span style={{ fontSize: 11.5, fontWeight: 500, color: 'var(--text-muted)', marginLeft: 6 }}>Go + WebView2</span>
                  </div>
                </div>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 11, color: 'var(--text-soft)' }}>
                  <span className="badge badge-ok" style={{ fontSize: 10 }}>0 MB Node / Metro</span>
                  <span>Idle budget ≤95 MB</span>
                </div>
              </div>

              {/* KPI 3: Security & Daemon */}
              <div className="bento-kpi-tile bento-col-3">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                  <span className="micro-heading">Background Service</span>
                  <div style={{ fontSize: 12.5, fontWeight: 600, display: 'flex', alignItems: 'center', gap: 6 }}>
                    <span className="status-dot" />
                    <span>Local Private Channel</span>
                  </div>
                  <div className="mono" style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                    slpress2appd · PID {daemon?.pid || '—'}
                  </div>
                </div>
                <div className="mono" style={{ fontSize: 10, color: 'var(--text-soft)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  WebView2 {appInfo?.webview2_version || 'Detected'}
                </div>
              </div>

              {/* KPI 4: App Updates Channel */}
              <div className="bento-kpi-tile bento-col-3">
                <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                    <span className="micro-heading">App Updates</span>
                    <span className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>v{appInfo?.version || '0.1.0-alpha'}</span>
                  </div>
                  <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                    <button
                      className={updateChannel === 'stable' ? 'active': ''}
                      style={{ height: 22, fontSize: 10.5 }}
                      onClick={() => void onChangeUpdateChannel('stable')}
                    >
                      Stable
                    </button>
                    <button
                      className={updateChannel === 'beta' ? 'active': ''}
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
                    <span>{checkingUpdate ? 'Checking...': 'Check Now'}</span>
                  </button>
                  <button
                    className={`btn btn-sm ${updateInfo?.update_available ? 'btn-soft': ''}`}
                    style={{ height: 26, fontSize: 11 }}
                    onClick={onOpenUpdates}
                    title="Inspect release notes & Minisign verification details"
                  >
                    <ArrowUpCircle size={11} />
                    <span>{updateInfo?.update_available ? `v${updateInfo.latest_version}`: 'Update Details'}</span>
                  </button>
                </div>
              </div>
            </div>

            {/* Bottom Row: 5-col DPAPI Vault Form + 7-col 2x2 Live Provider Connection Bento */}
            <div className="bento-grid-12">
              {/* Left (col-span-5): Add / Update DPAPI Key Card */}
              <div className="bento-tile bento-col-5" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 11 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                      <KeyRound size={15} color="var(--accent)" />
                      <span style={{ fontWeight: 600, fontSize: 14 }}>Encrypted API Key Vault</span>
                    </div>
                    <span className="badge badge-ok" style={{ fontSize: 10 }}>
                      <ShieldCheck size={11} /> Zero Key Exposure
                    </span>
                  </div>

                  <p style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.48 }}>
                    Store optional AI API keys encrypted per Windows user. Keys never enter build logs or exported mobile apps.
                  </p>

                  <form onSubmit={(e) => void handleSaveSecret(e)} style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
                    <div>
                      <label className="field-label" htmlFor="dpapi-provider-select">AI Provider</label>
                      <StudioSelect
                        id="dpapi-provider-select"
                        ariaLabel="AI Provider"
                        value={secretProvider}
                        onChange={setSecretProvider}
                        options={[
                          { value: 'gemini', label: 'Google Gemini API Key' },
                          { value: 'openai', label: 'OpenAI API Key' },
                          { value: 'anthropic', label: 'Anthropic Claude API Key' },
                          { value: 'ollama_url', label: 'Local Ollama Base URL' }
                        ]}
                      />
                    </div>
                    <div>
                      <label className="field-label" htmlFor="dpapi-secret-input">
                        {secretProvider === 'ollama_url' ? 'Local Endpoint URL' : 'API Key'}
                      </label>
                      <input
                        id="dpapi-secret-input"
                        className="input"
                        type={secretProvider === 'ollama_url' ? 'text' : 'password'}
                        placeholder={
                          secretProvider === 'ollama_url'
                            ? 'http://127.0.0.1:11434'
                            : 'Paste API key (encrypted locally on Windows)...'
                        }
                        value={secretValue}
                        onChange={(e) => setSecretValue(e.target.value)}
                      />
                    </div>
                    <button className="btn btn-primary" type="submit" disabled={!secretValue.trim()} style={{ width: '100%' }}>
                      <Lock size={12} />
                      <span>Save Key</span>
                    </button>
                  </form>
                </div>

                <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingTop: 10, borderTop: '1px solid var(--glass-border)' }}>
                  Stored locally · Windows-encrypted per user (<code>secrets.dpapi</code>)
                </div>
              </div>

              {/* Right (col-span-7): 2x2 Live Provider Connection Bento */}
              <div className="bento-tile bento-col-7">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 14 }}>Live Provider Connections</div>
                    <div style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                      Verify your cloud AI keys or local zero-cost Ollama models directly from the background service.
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
                        ? { label: 'Google Gemini', sub: 'gemini-2.5-flash · Fast visual planning' }
: p.provider === 'openai'
                          ? { label: 'OpenAI', sub: 'gpt-4o-mini · Structured schema edits' }
: p.provider === 'anthropic'
                            ? { label: 'Anthropic Claude', sub: 'claude-3.7-sonnet · Layout & copy' }
: { label: 'Local Ollama', sub: '100% offline local LLM (127.0.0.1)' };
                    return (
                      <div key={p.provider} className="bento-subtile" style={{ justifyContent: 'space-between', padding: '12px 13px' }}>
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                            <span style={{ fontWeight: 600, fontSize: 12.5 }}>{meta.label}</span>
                            <span className={`badge ${p.configured ? 'badge-ok': ''}`} style={{ fontSize: 10 }}>
                              {p.configured ? p.masked: p.provider === 'ollama_url' ? 'default local': 'not set'}
                            </span>
                          </div>
                          <div style={{ fontSize: 11, color: 'var(--text-soft)' }}>{meta.sub}</div>
                          {tRes && (
                            <div style={{ fontSize: 10.5, color: tRes.ok ? 'var(--ok)': 'var(--warn)', marginTop: 2 }}>
                              {tRes.message}
                            </div>
)}
                        </div>
                        <div style={{ display: 'flex', gap: 6, marginTop: 4 }}>
                          <button
                            className="btn btn-sm"
                            style={{ height: 26, fontSize: 11, flex: 1 }}
                            disabled={testingProvider === p.provider}
                            onClick={() => void handleTestProvider(p.provider)}
                          >
                            <Zap size={11} />
                            <span>{testingProvider === p.provider ? 'Testing...': 'Test Connection'}</span>
                          </button>
                          {p.configured && (
                            <button
                              className="btn btn-ghost btn-sm"
                              style={{ height: 26, fontSize: 11, color: 'var(--danger)' }}
                              onClick={() => void handleDeleteSecret(p.provider)}
                              title={`Clear ${meta.label}`}
                            >
                              Clear
                            </button>
)}
                        </div>
                      </div>
);
                  })}
                </div>
              </div>
            </div>
          </section>
  );
};
