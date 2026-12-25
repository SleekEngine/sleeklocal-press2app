import React, { useMemo, useState } from 'react';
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
import {
  AI_PROVIDERS,
  CUSTOM_PROVIDER_PRESETS,
  QWEN_REGIONS,
  getAIProviderMeta,
  type AIProviderID,
  type QwenRegion
} from '../../data/aiProviders';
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
  const [selectedProvider, setSelectedProvider] = useState<AIProviderID>('gemini');
  const [secretValue, setSecretValue] = useState('');
  const [qwenRegion, setQwenRegion] = useState<QwenRegion>('intl');
  const [customUrl, setCustomUrl] = useState('');
  const [customModel, setCustomModel] = useState('');
  const [customKey, setCustomKey] = useState('');

  const [serviceFilter, setServiceFilter] = useState<'all' | 'cloud' | 'local' | 'custom'>('all');
  const [confirmDeleteProvider, setConfirmDeleteProvider] = useState<AIProviderID | null>(null);
  const [testingProvider, setTestingProvider] = useState<AIProviderID | null>(null);
  const [testResults, setTestResults] = useState<Record<string, AITestConnectionResponse>>({});
  const [diagnosticsOpen, setDiagnosticsOpen] = useState(false);

  const selectedMeta = useMemo(() => getAIProviderMeta(selectedProvider), [selectedProvider]);

  const secretMap = useMemo(() => {
    const out: Record<string, { configured: boolean; masked: string }> = {};
    for (const p of secrets?.providers || []) {
      out[p.provider] = { configured: p.configured, masked: p.masked };
    }
    return out;
  }, [secrets]);

  const isConfigured = (id: AIProviderID): boolean => {
    const meta = getAIProviderMeta(id);
    if (meta.isCustom) return Boolean(secretMap.custom_url?.configured);
    return Boolean(secretMap[meta.secretKey]?.configured);
  };

  const handleSaveSecret = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      if (selectedMeta.isCustom) {
        if (!customUrl.trim() && !secretMap.custom_url?.configured) {
          notify('Enter your Custom AI Server URL (e.g. https://api.groq.com/openai/v1).');
          return;
        }
        if (customUrl.trim()) await desktopAPI.setSecret('custom_url', customUrl.trim());
        if (customModel.trim()) await desktopAPI.setSecret('custom_model', customModel.trim());
        if (customKey.trim()) await desktopAPI.setSecret('custom_key', customKey.trim());
        setCustomKey('');
        await onRefreshSecrets();
        notify('Saved Custom AI Provider settings securely on this PC.');
        return;
      }

      if (selectedMeta.isLocal) {
        const effectiveValue = secretValue.trim() || selectedMeta.defaultLocalUrl || '';
        if (!effectiveValue) return;
        await desktopAPI.setSecret(selectedMeta.secretKey, effectiveValue);
        setSecretValue('');
        await onRefreshSecrets();
        notify(`Saved ${selectedMeta.shortLabel} address securely on this PC.`);
        return;
      }

      if (selectedProvider === 'qwen') {
        await desktopAPI.setSecret('qwen_region', qwenRegion);
      }
      if (secretValue.trim()) {
        await desktopAPI.setSecret(selectedMeta.secretKey, secretValue.trim());
        setSecretValue('');
      } else if (selectedProvider !== 'qwen') {
        return;
      }
      await onRefreshSecrets();
      notify(`Saved ${selectedMeta.shortLabel} settings securely on this PC.`);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to save AI settings');
    }
  };

  const handleDeleteProvider = async (id: AIProviderID) => {
    const meta = getAIProviderMeta(id);
    try {
      if (meta.isCustom) {
        await Promise.all([
          desktopAPI.deleteSecret('custom_url').catch(() => {}),
          desktopAPI.deleteSecret('custom_key').catch(() => {}),
          desktopAPI.deleteSecret('custom_model').catch(() => {})
        ]);
      } else {
        await desktopAPI.deleteSecret(meta.secretKey);
        if (id === 'qwen') {
          await desktopAPI.deleteSecret('qwen_region').catch(() => {});
        }
      }
      await onRefreshSecrets();
      setTestResults((prev) => {
        const next = { ...prev };
        delete next[id];
        return next;
      });
      notify(`Removed ${meta.shortLabel} settings from this PC.`);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to remove AI key');
    }
  };

  const handleTestProvider = async (id: AIProviderID) => {
    setTestingProvider(id);
    try {
      const res = await desktopAPI.testAIConnection(id);
      setTestResults((prev) => ({ ...prev, [id]: res }));
      notify(res.message);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Connection test failed');
    } finally {
      setTestingProvider(null);
    }
  };

  const configuredCount = useMemo(
    () => AI_PROVIDERS.filter((p) => isConfigured(p.id)).length,
    // eslint-disable-next-line react-hooks/exhaustive-deps
    [secretMap]
  );

  const visibleProviders = useMemo(() => {
    const filtered = AI_PROVIDERS.filter((p) => {
      if (serviceFilter === 'cloud') return !p.isLocal && !p.isCustom;
      if (serviceFilter === 'local') return Boolean(p.isLocal);
      if (serviceFilter === 'custom') return Boolean(p.isCustom);
      return true;
    });
    // Sort configured services first so active keys are immediately visible
    return [...filtered].sort((a, b) => Number(isConfigured(b.id)) - Number(isConfigured(a.id)));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [serviceFilter, secretMap]);

  const providerOptions = useMemo(
    () =>
      AI_PROVIDERS.map((p) => ({
        value: p.id,
        label: p.label,
        group: p.group
      })),
    []
  );

  return (
    <section className="bento-page">
      <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
        <div>
          <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>Settings, AI Helper &amp; Updates</h1>
          <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Manage where Press2App saves your projects, check for app updates, and optionally connect your own AI service.
          </p>
        </div>
        <span className="badge badge-ok" style={{ fontSize: 11 }}>
          <ShieldCheck size={12} /> 100% Local &amp; Encrypted
        </span>
      </div>

      {/* Top Row: 3 Clean Beginner-Friendly Cards */}
      <div className="bento-grid-12">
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

      {/* Bottom Row: Optional Built-In AI Helper Keys (10 First-Class + Custom Provider) */}
      <div className="bento-grid-12">
        <div className="bento-tile bento-col-5" style={{ justifyContent: 'space-between' }}>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                <KeyRound size={15} color="var(--accent)" />
                <span style={{ fontWeight: 600, fontSize: 14 }}>Built-In AI Helper (Optional)</span>
              </div>
              <span className="badge badge-ok" style={{ fontSize: 10 }}>
                <ShieldCheck size={11} /> Encrypted
              </span>
            </div>

            <p style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.48 }}>
              Optional: connect any of 10 built-in AI providers (cloud or free offline) or your own custom OpenAI-compatible server. Keys stay encrypted on Windows and are never exported into apps.
            </p>

            <form onSubmit={(e) => void handleSaveSecret(e)} style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              <div>
                <label className="field-label" htmlFor="dpapi-provider-select">AI Service</label>
                <StudioSelect
                  id="dpapi-provider-select"
                  ariaLabel="AI Service"
                  value={selectedProvider}
                  onChange={(val) => {
                    setSelectedProvider(val as AIProviderID);
                    setSecretValue('');
                  }}
                  options={providerOptions}
                />
              </div>

              {selectedMeta.isCustom ? (
                <>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 5, flexWrap: 'wrap' }}>
                    <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>Quick fill:</span>
                    {CUSTOM_PROVIDER_PRESETS.map((pr) => (
                      <button
                        key={pr.label}
                        type="button"
                        className="filter-pill"
                        style={{ height: 22, padding: '0 8px', fontSize: 10.2 }}
                        onClick={() => {
                          setCustomUrl(pr.url);
                          setCustomModel(pr.model);
                        }}
                      >
                        {pr.label}
                      </button>
                    ))}
                  </div>
                  <div>
                    <label className="field-label" htmlFor="dpapi-custom-url">API Server Address (HTTPS or localhost)</label>
                    <input
                      id="dpapi-custom-url"
                      className="input mono"
                      placeholder="https://api.groq.com/openai/v1"
                      value={customUrl}
                      onChange={(e) => setCustomUrl(e.target.value)}
                    />
                  </div>
                  <div>
                    <label className="field-label" htmlFor="dpapi-custom-model">Model Name</label>
                    <input
                      id="dpapi-custom-model"
                      className="input mono"
                      placeholder="llama-3.3-70b-versatile"
                      value={customModel}
                      onChange={(e) => setCustomModel(e.target.value)}
                    />
                  </div>
                  <div>
                    <label className="field-label" htmlFor="dpapi-secret-input">API Key (Optional for localhost)</label>
                    <input
                      id="dpapi-secret-input"
                      className="input"
                      type="password"
                      placeholder="Paste API key (encrypted on this PC)..."
                      value={customKey}
                      onChange={(e) => setCustomKey(e.target.value)}
                    />
                  </div>
                </>
              ) : (
                <>
                  {selectedProvider === 'qwen' && (
                    <div>
                      <span className="field-label">Alibaba Cloud Region</span>
                      <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                        {QWEN_REGIONS.map((r) => (
                          <button
                            key={r.id}
                            type="button"
                            className={qwenRegion === r.id ? 'active' : ''}
                            style={{ height: 24, fontSize: 10.5 }}
                            title={r.hint}
                            onClick={() => setQwenRegion(r.id)}
                          >
                            {r.label}
                          </button>
                        ))}
                      </div>
                    </div>
                  )}
                  <div>
                    <label className="field-label" htmlFor="dpapi-secret-input">
                      {selectedMeta.isLocal ? `${selectedMeta.shortLabel} Server Address` : 'API Key'}
                    </label>
                    <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginBottom: 4 }}>
                      {selectedMeta.isLocal
                        ? `Leave blank to use default on this PC (${selectedMeta.defaultLocalUrl})`
                        : `Default model: ${selectedMeta.defaultModel} · live models auto-fetched`}
                    </div>
                    <input
                      id="dpapi-secret-input"
                      className="input"
                      type={selectedMeta.isLocal ? 'text' : 'password'}
                      placeholder={selectedMeta.keyPlaceholder}
                      value={secretValue}
                      onChange={(e) => setSecretValue(e.target.value)}
                    />
                  </div>
                </>
              )}

              <button
                className="btn btn-primary"
                type="submit"
                disabled={
                  selectedMeta.isCustom
                    ? !customUrl.trim() && !customModel.trim() && !customKey.trim()
                    : !selectedMeta.isLocal && selectedProvider !== 'qwen' && !secretValue.trim()
                }
                style={{ width: '100%' }}
              >
                <Lock size={12} />
                <span>
                  {selectedMeta.isCustom
                    ? 'Save Custom AI Setup'
                    : selectedMeta.isLocal
                      ? `Save ${selectedMeta.shortLabel} Address`
                      : 'Save API Key Securely'}
                </span>
              </button>
            </form>
          </div>

          <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingTop: 10, borderTop: '1px solid var(--glass-border)' }}>
            Encrypted for your Windows user account only
          </div>
        </div>

        <div className="bento-tile bento-col-7" style={{ gap: 10 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
            <div>
              <div style={{ fontWeight: 600, fontSize: 14 }}>Supported AI Services</div>
              <div style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                8 cloud providers, 2 free offline PC runners, plus Custom OpenAI-compatible servers.
              </div>
            </div>
            <span className="badge" style={{ fontSize: 10.5 }}>
              {configuredCount} / {AI_PROVIDERS.length} Saved
            </span>
          </div>

          {/* Calm Filter Row */}
          <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap' }}>
            {(
              [
                { id: 'all', label: `All (${AI_PROVIDERS.length})` },
                { id: 'cloud', label: 'Cloud (8)' },
                { id: 'local', label: 'Free Offline (2)' },
                { id: 'custom', label: 'Custom (1)' }
              ] as const
            ).map((f) => (
              <button
                key={f.id}
                type="button"
                className={`filter-pill ${serviceFilter === f.id ? 'active' : ''}`}
                style={{ height: 24, padding: '0 10px', fontSize: 10.8 }}
                onClick={() => setServiceFilter(f.id)}
              >
                {f.label}
              </button>
            ))}
          </div>

          <div
            className="blocks-scroll-list"
            style={{
              display: 'grid',
              gridTemplateColumns: '1fr 1fr',
              gap: 9,
              maxHeight: 330,
              paddingRight: 2
            }}
          >
            {visibleProviders.map((meta) => {
              const configured = isConfigured(meta.id);
              const entry = secretMap[meta.secretKey];
              const tRes = testResults[meta.id];
              return (
                <div key={meta.id} className="bento-subtile" style={{ justifyContent: 'space-between', padding: '10px 12px', gap: 7 }}>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                      <span style={{ fontWeight: 600, fontSize: 12 }}>{meta.shortLabel}</span>
                      <span className={`badge ${configured ? 'badge-ok' : ''}`} style={{ fontSize: 9.5 }}>
                        {configured ? (entry?.masked || 'Saved') : meta.isLocal ? 'Local Default' : 'Not Set'}
                      </span>
                    </div>
                    <div style={{ fontSize: 10.8, color: 'var(--text-soft)', lineHeight: 1.35 }}>{meta.subtitle}</div>
                    {meta.defaultModel && !meta.isLocal && (
                      <div className="mono" style={{ fontSize: 9.8, color: 'var(--text-muted)' }}>
                        Default: {meta.defaultModel}
                      </div>
                    )}
                    {tRes && (
                      <div style={{ fontSize: 10.2, color: tRes.ok ? 'var(--ok)' : 'var(--warn)', marginTop: 1 }}>
                        {tRes.message}
                      </div>
                    )}
                  </div>
                  <div style={{ display: 'flex', gap: 6, marginTop: 2 }}>
                    {confirmDeleteProvider === meta.id ? (
                      <>
                        <button
                          type="button"
                          className="btn btn-sm"
                          style={{
                            height: 25,
                            fontSize: 10.5,
                            flex: 1,
                            background: 'var(--danger)',
                            borderColor: 'var(--danger)',
                            color: '#FFFFFF'
                          }}
                          onClick={() => {
                            setConfirmDeleteProvider(null);
                            void handleDeleteProvider(meta.id);
                          }}
                        >
                          Confirm Delete
                        </button>
                        <button
                          type="button"
                          className="btn btn-sm"
                          style={{ height: 25, fontSize: 10.5 }}
                          onClick={() => setConfirmDeleteProvider(null)}
                        >
                          Cancel
                        </button>
                      </>
                    ) : (
                      <>
                        {!configured && !meta.isLocal ? (
                          <button
                            type="button"
                            className="btn btn-soft btn-sm"
                            style={{ height: 25, fontSize: 10.5, flex: 1 }}
                            onClick={() => {
                              setSelectedProvider(meta.id);
                              document.getElementById(meta.isCustom ? 'dpapi-custom-url' : 'dpapi-secret-input')?.focus();
                            }}
                          >
                            <KeyRound size={11} />
                            <span>{meta.isCustom ? 'Configure' : 'Add Key'}</span>
                          </button>
                        ) : (
                          <button
                            type="button"
                            className="btn btn-sm"
                            style={{ height: 25, fontSize: 10.5, flex: 1 }}
                            disabled={testingProvider === meta.id}
                            onClick={() => void handleTestProvider(meta.id)}
                          >
                            <Zap size={11} />
                            <span>{testingProvider === meta.id ? 'Testing...' : 'Test Connection'}</span>
                          </button>
                        )}
                        {configured && (
                          <button
                            type="button"
                            className="btn btn-ghost btn-sm"
                            style={{ height: 25, fontSize: 10.5, color: 'var(--danger)' }}
                            onClick={() => setConfirmDeleteProvider(meta.id)}
                            title={`Remove ${meta.shortLabel}`}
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

      {/* Collapsed System Diagnostics */}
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
