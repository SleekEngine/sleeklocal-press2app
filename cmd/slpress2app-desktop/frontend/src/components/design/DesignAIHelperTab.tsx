import React, { useEffect, useMemo, useRef, useState } from 'react';
import {
  ArrowRight,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Cpu,
  KeyRound,
  ListChecks,
  Lock,
  RefreshCw,
  RotateCcw,
  Settings,
  ShieldCheck,
  Sparkles,
  Square,
  Zap
} from 'lucide-react';
import type {
  AIChatResponse,
  AITestConnectionResponse,
  AppProject,
  DiscoverAIModelsResponse,
  Screen,
  SecretStatusResult
} from '../../types';
import { desktopAPI } from '../../api/bridge';
import {
  AI_PROVIDERS,
  CUSTOM_PROVIDER_PRESETS,
  QWEN_REGIONS,
  getAIProviderMeta,
  type AIProviderID,
  type AIReasoningEffort,
  type QwenRegion
} from '../../data/aiProviders';
import { CopyButton, StudioSelect, ToggleSwitch } from '../StudioControls';

const QUICK_AI_PROMPTS = [
  { label: 'Add flash sale', prompt: 'Add a weekend flash sale countdown banner to this page' },
  { label: 'Switch to Dark Mode', prompt: 'Switch the app theme to sleek Dark Mode with crisp contrast' },
  { label: 'Add FAQ section', prompt: 'Add a helpful FAQ accordion section at the bottom of this page' },
  { label: 'Polish hero copy', prompt: 'Rewrite the hero headline and subtitle to sound warmer and clearer' }
];

const CUSTOM_MODEL_SENTINEL = '__custom_model__';

export interface DesignAIHelperTabProps {
  project: AppProject;
  screen: Screen;
  activeScreenId: string;
  secrets: SecretStatusResult | null;
  canUndo: boolean;
  initialAIPlanPrompt?: string;
  onApplyDaemonProject: (proj: AppProject) => Promise<void>;
  onRefreshSecrets: () => Promise<void>;
  onRestoreSnapshot: (id: string) => Promise<void>;
  onUndo: () => void;
  onOpenAIAssistants?: () => void;
  onOpenSettings?: () => void;
  onToggleAppLock?: () => void;
  onToggleScreenLock?: () => void;
  notify: (msg: string) => void;
}

function friendlyAITargetLabel(target: string): string {
  if (!target) return '';
  if (target === 'theme') return 'App Theme';
  if (target === 'bottom_tabs') return 'Bottom Tabs';
  if (target === 'system_screens') return 'System Screens';
  if (target === 'publish') return 'Publish Settings';
  if (target === 'app') return 'App Settings';
  return target.replace(/[_-]+/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase());
}

export const DesignAIHelperTab: React.FC<DesignAIHelperTabProps> = ({
  project,
  screen,
  activeScreenId,
  secrets,
  canUndo,
  initialAIPlanPrompt = '',
  onApplyDaemonProject,
  onRefreshSecrets,
  onRestoreSnapshot,
  onUndo,
  onOpenAIAssistants,
  onOpenSettings,
  onToggleAppLock,
  onToggleScreenLock,
  notify
}) => {
  const [aiMode, setAiMode] = useState<'byok' | 'mcp'>('byok');
  const [aiProvider, setAiProvider] = useState<AIProviderID>('gemini');
  const [selectedModels, setSelectedModels] = useState<Partial<Record<AIProviderID, string>>>({});
  const [customModelMode, setCustomModelMode] = useState(false);
  const [customModelDraft, setCustomModelDraft] = useState('');
  const [reasoningEffort, setReasoningEffort] = useState<AIReasoningEffort>('medium');
  const [aiExecMode, setAiExecMode] = useState<'plan' | 'build'>('plan');
  const [aiPrompt, setAiPrompt] = useState('');
  const [aiBusy, setAiBusy] = useState(false);
  const activeAIReqId = useRef<string>('');

  const [discoveredByProvider, setDiscoveredByProvider] = useState<Partial<Record<AIProviderID, DiscoverAIModelsResponse>>>({});
  const [discoveringModels, setDiscoveringModels] = useState(false);

  // Inline key / provider setup drawer
  const [keyDrawerOpen, setKeyDrawerOpen] = useState(false);
  const [inlineKeyInput, setInlineKeyInput] = useState('');
  const [qwenRegion, setQwenRegion] = useState<QwenRegion>('intl');
  const [customUrlInput, setCustomUrlInput] = useState('');
  const [customProviderModelInput, setCustomProviderModelInput] = useState('');
  const [customKeyInput, setCustomKeyInput] = useState('');
  const [keyTestRes, setKeyTestRes] = useState<AITestConnectionResponse | null>(null);
  const [keyTesting, setKeyTesting] = useState(false);

  const [aiLastResponse, setAiLastResponse] = useState<AIChatResponse | null>(null);
  const [activityExpanded, setActivityExpanded] = useState(true);
  const [devSetupOpen, setDevSetupOpen] = useState(false);

  const providerMeta = useMemo(() => getAIProviderMeta(aiProvider), [aiProvider]);
  const secretMap = useMemo(() => {
    const out: Record<string, { configured: boolean; masked: string }> = {};
    for (const entry of secrets?.providers || []) {
      out[entry.provider] = { configured: entry.configured, masked: entry.masked };
    }
    return out;
  }, [secrets]);

  const isProviderConfigured = useMemo(() => {
    if (providerMeta.isLocal) return true;
    if (providerMeta.isCustom) return Boolean(secretMap.custom_url?.configured);
    return Boolean(secretMap[providerMeta.secretKey]?.configured);
  }, [providerMeta, secretMap]);

  const activeSecretEntry = secretMap[providerMeta.secretKey];
  const discoveredInfo = discoveredByProvider[aiProvider];

  const availableModels = useMemo(() => {
    const seen = new Set<string>();
    const list: string[] = [];
    const push = (m?: string) => {
      const clean = (m || '').trim();
      if (clean && !seen.has(clean)) {
        seen.add(clean);
        list.push(clean);
      }
    };
    if (providerMeta.isLocal || providerMeta.isCustom) {
      (discoveredInfo?.models || []).forEach(push);
      push(selectedModels[aiProvider]);
      if (providerMeta.defaultModel && list.length === 0) push(providerMeta.defaultModel);
    } else {
      providerMeta.curatedModels.forEach(push);
      (discoveredInfo?.models || []).forEach(push);
      push(selectedModels[aiProvider]);
    }
    return list;
  }, [providerMeta, discoveredInfo, selectedModels, aiProvider]);

  const activeModel = useMemo(() => {
    if (customModelMode && customModelDraft.trim()) return customModelDraft.trim();
    const picked = selectedModels[aiProvider];
    if (picked) return picked;
    if (discoveredInfo?.default_model) return discoveredInfo.default_model;
    if (availableModels.length > 0) return availableModels[0];
    return providerMeta.defaultModel;
  }, [customModelMode, customModelDraft, selectedModels, aiProvider, discoveredInfo, availableModels, providerMeta]);

  const fetchLiveModels = async (prov: AIProviderID, announce = false) => {
    if (!desktopAPI.isDesktop()) return;
    setDiscoveringModels(true);
    try {
      const res = await desktopAPI.discoverAIModels(prov);
      setDiscoveredByProvider((prev) => ({ ...prev, [prov]: res }));
      if (res.models && res.models.length > 0) {
        setSelectedModels((prev) => {
          if (prev[prov]) return prev;
          return { ...prev, [prov]: res.default_model || res.models[0] };
        });
      }
      if (announce && res.message) {
        notify(res.message);
      }
    } catch (err) {
      if (announce) {
        notify(err instanceof Error ? err.message : 'Could not fetch live model list.');
      }
    } finally {
      setDiscoveringModels(false);
    }
  };

  // Auto-discover local models when user selects Ollama or LM Studio
  useEffect(() => {
    if ((aiProvider === 'ollama' || aiProvider === 'lmstudio') && desktopAPI.isDesktop() && !discoveredByProvider[aiProvider]) {
      void fetchLiveModels(aiProvider, false);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [aiProvider]);

  const initialPlanRan = useRef(false);
  useEffect(() => {
    if (!initialAIPlanPrompt || initialPlanRan.current || !desktopAPI.isDesktop()) return;
    initialPlanRan.current = true;
    setAiPrompt(initialAIPlanPrompt);
    void desktopAPI
      .runAIChat({
        slug: project.slug,
        screen_id: activeScreenId || 'home',
        provider: 'gemini',
        model: 'gemini-helium',
        reasoning_effort: 'medium',
        mode: 'plan',
        prompt: initialAIPlanPrompt
      })
      .then((res) => setAiLastResponse(res))
      .catch(() => {});
  }, [initialAIPlanPrompt, project.slug, activeScreenId]);

  const runBYOKHelper = async () => {
    if (!aiPrompt.trim() || aiBusy) return;
    if (!isProviderConfigured) {
      setKeyDrawerOpen(true);
      const hint = providerMeta.isCustom
        ? 'Enter your Custom AI server URL and Model Name above first.'
        : `Add your ${providerMeta.shortLabel} API Key using the "API Key" button above (or switch to Free Offline AI).`;
      setAiLastResponse({
        provider: aiProvider,
        model: activeModel,
        mode: aiExecMode,
        summary: hint,
        needs_configuration: true,
        setup_hint: hint
      });
      notify(hint);
      return;
    }
    const reqId = `ai-${Date.now().toString(36)}`;
    activeAIReqId.current = reqId;
    setAiBusy(true);
    try {
      const res = await desktopAPI.runAIChat({
        request_id: reqId,
        slug: project.slug,
        screen_id: screen.id,
        provider: aiProvider,
        model: activeModel,
        reasoning_effort: reasoningEffort,
        mode: aiExecMode,
        prompt: aiPrompt.trim()
      });
      setAiLastResponse(res);
      setActivityExpanded(true);
      if (res.cancelled) {
        notify('Stopped AI request cleanly.');
      } else if (res.project) {
        await onApplyDaemonProject(res.project);
        notify(res.summary);
        setAiPrompt('');
      } else if (res.plan) {
        notify(`Prepared ${res.plan.steps.length}-step plan. Review and click Apply Plan.`);
      } else if (res.needs_configuration) {
        setKeyDrawerOpen(true);
        notify(res.setup_hint || 'Add an AI key or start local Ollama / LM Studio to run prompts.');
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'AI Helper request failed');
    } finally {
      setAiBusy(false);
      activeAIReqId.current = '';
    }
  };

  const handleStopAI = async () => {
    const id = activeAIReqId.current;
    if (!id) return;
    try {
      await desktopAPI.cancelAIRequest(id);
    } catch {
      // ignore
    }
  };

  const handleApplyReviewedPlan = async () => {
    const ops = aiLastResponse?.plan?.ops;
    if (!ops || ops.length === 0 || aiBusy) return;
    setAiBusy(true);
    try {
      const res = await desktopAPI.applyAIPlan({
        slug: project.slug,
        label: aiLastResponse.plan?.summary || 'AI Plan',
        ops
      });
      setAiLastResponse(res);
      setActivityExpanded(true);
      if (res.project) {
        await onApplyDaemonProject(res.project);
      }
      notify(res.summary || 'Applied AI plan with automatic backup.');
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not apply plan');
    } finally {
      setAiBusy(false);
    }
  };

  const handleSaveInlineConfig = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      if (providerMeta.isCustom) {
        const cleanUrl = customUrlInput.trim();
        if (!cleanUrl && !secretMap.custom_url?.configured) {
          notify('Enter your Custom AI Server URL (e.g. https://api.groq.com/openai/v1).');
          return;
        }
        if (cleanUrl) {
          await desktopAPI.setSecret('custom_url', cleanUrl);
        }
        if (customKeyInput.trim()) {
          await desktopAPI.setSecret('custom_key', customKeyInput.trim());
        }
        if (customProviderModelInput.trim()) {
          await desktopAPI.setSecret('custom_model', customProviderModelInput.trim());
          setSelectedModels((prev) => ({ ...prev, custom: customProviderModelInput.trim() }));
        }
        setCustomKeyInput('');
        await onRefreshSecrets();
        setKeyTestRes(null);
        notify('Saved Custom AI Provider settings securely on this PC.');
        void fetchLiveModels('custom', false);
        return;
      }

      if (providerMeta.isLocal) {
        const effectiveUrl = inlineKeyInput.trim() || providerMeta.defaultLocalUrl || '';
        if (!effectiveUrl) return;
        await desktopAPI.setSecret(providerMeta.secretKey, effectiveUrl);
        setInlineKeyInput('');
        await onRefreshSecrets();
        setKeyTestRes(null);
        notify(`Saved ${providerMeta.shortLabel} address securely on this PC.`);
        void fetchLiveModels(aiProvider, false);
        return;
      }

      if (aiProvider === 'qwen') {
        await desktopAPI.setSecret('qwen_region', qwenRegion);
      }
      if (inlineKeyInput.trim()) {
        await desktopAPI.setSecret(providerMeta.secretKey, inlineKeyInput.trim());
        setInlineKeyInput('');
      } else if (aiProvider !== 'qwen') {
        return;
      }
      await onRefreshSecrets();
      setKeyTestRes(null);
      notify(`Saved ${providerMeta.shortLabel} settings securely on this PC.`);
      void fetchLiveModels(aiProvider, false);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to save encrypted settings');
    }
  };

  const handleTestInlineKey = async () => {
    setKeyTesting(true);
    try {
      const res = await desktopAPI.testAIConnection(aiProvider, activeModel);
      setKeyTestRes(res);
      notify(res.message);
      if (res.models && res.models.length > 0) {
        setDiscoveredByProvider((prev) => ({
          ...prev,
          [aiProvider]: {
            provider: aiProvider,
            default_model: res.model || res.models![0],
            reachable: res.ok,
            configured: res.configured,
            models: res.models!,
            message: res.message
          }
        }));
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Test connection failed');
    } finally {
      setKeyTesting(false);
    }
  };

  const providerOptions = useMemo(
    () =>
      AI_PROVIDERS.map((p) => ({
        value: p.id,
        label: p.label,
        group: p.group
      })),
    []
  );

  const modelOptions = useMemo(() => {
    const opts = availableModels.map((m) => ({
      value: m,
      label: m === providerMeta.defaultModel ? `${m} (Default)` : m
    }));
    if (opts.length === 0) {
      opts.push({
        value: providerMeta.defaultModel || 'local-model',
        label: providerMeta.isLocal
          ? discoveredInfo?.reachable
            ? 'No chat models loaded yet'
            : `${providerMeta.shortLabel} offline`
          : 'Enter model ID...'
      });
    }
    opts.push({ value: CUSTOM_MODEL_SENTINEL, label: 'Other / Type model ID...' });
    return opts;
  }, [availableModels, providerMeta, discoveredInfo]);

  return (
    <>
      <div className="pill-toggle">
        <button className={aiMode === 'byok' ? 'active' : ''} onClick={() => setAiMode('byok')}>
          Built-in AI
        </button>
        <button className={aiMode === 'mcp' ? 'active' : ''} onClick={() => setAiMode('mcp')}>
          External AI Tools
        </button>
      </div>

      {aiMode === 'mcp' ? (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          <div className="micro-heading">Connect Other AI Apps</div>
          <p style={{ fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.45 }}>
            Connect Antigravity, Claude Code, Cursor, VS Code, Windsurf, or Codex to <strong>{project.name}</strong> in 1 click.
          </p>
          {onOpenAIAssistants && (
            <button
              type="button"
              className="btn btn-soft btn-sm"
              style={{ width: '100%', height: 30 }}
              onClick={onOpenAIAssistants}
            >
              <span>Open AI Assistants (1-Click)</span>
              <ArrowRight size={12} />
            </button>
          )}
          <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 8, fontSize: 11.5 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontWeight: 600 }}>
              <ShieldCheck size={13} color="var(--ok)" />
              <span>Active Safety Guardrails</span>
            </div>
            <div className="switch-row">
              <span style={{ color: 'var(--text-muted)', fontSize: 11.5 }}>App AI Lock</span>
              {onToggleAppLock ? (
                <ToggleSwitch
                  checked={Boolean(project.locked)}
                  tone="accent"
                  label="Toggle App AI Lock"
                  onChange={() => onToggleAppLock()}
                />
              ) : (
                <strong style={{ color: 'var(--text)' }}>{project.locked ? 'ON' : 'Off'}</strong>
              )}
            </div>
            <div className="switch-row">
              <span style={{ color: 'var(--text-muted)', fontSize: 11.5, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                Page Lock ({screen.title})
              </span>
              {onToggleScreenLock ? (
                <ToggleSwitch
                  checked={Boolean(screen.locked)}
                  tone="warn"
                  label={`Toggle Page Lock for ${screen.title}`}
                  onChange={() => onToggleScreenLock()}
                />
              ) : (
                <strong style={{ color: 'var(--text)' }}>{screen.locked ? 'Protected' : 'Unlocked'}</strong>
              )}
            </div>
            <div style={{ color: 'var(--text-muted)', fontSize: 11, paddingTop: 4, borderTop: '1px solid var(--glass-border)' }}>
              Private Keys: <strong style={{ color: 'var(--ok)' }}>Hidden for safety</strong>
            </div>
          </div>
          <div className="inspector-accordion">
            <button
              type="button"
              className="inspector-accordion-trigger"
              style={{ padding: '7px 9px', fontSize: 11 }}
              aria-expanded={devSetupOpen}
              onClick={() => setDevSetupOpen((v) => !v)}
            >
              <span>Advanced Developer Setup</span>
              {devSetupOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
            </button>
            {devSetupOpen && (
              <div className="inspector-accordion-body" style={{ padding: '8px 9px', gap: 7 }}>
                <pre className="terminal-card mono" style={{ margin: 0 }}>{`{
  "command": "slpress2app",
  "args": ["mcp"]
}`}</pre>
                <CopyButton
                  text={() =>
                    JSON.stringify(
                      { mcpServers: { 'sleeklocal-press2app': { command: 'slpress2app', args: ['mcp'] } } },
                      null,
                      2
                    )
                  }
                  label="Copy Setup Config"
                  className="btn btn-sm"
                  iconSize={12}
                  onCopied={() => notify('Copied developer setup snippet.')}
                  onError={() => notify('Could not copy setup snippet.')}
                />
              </div>
            )}
          </div>
        </div>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
          {/* Provider Dropdown + Inline Key / Setup Drawer Trigger */}
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <span className="micro-heading">AI Service</span>
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                style={{ height: 21, padding: '0 6px', fontSize: 10.5, color: 'var(--accent-text)' }}
                onClick={() => setKeyDrawerOpen((v) => !v)}
              >
                <KeyRound size={11} />
                <span>{providerMeta.isLocal || providerMeta.isCustom ? 'Setup' : 'API Key'}</span>
              </button>
            </div>
            <StudioSelect
              ariaLabel="AI Service"
              value={aiProvider}
              onChange={(v) => {
                setAiProvider(v as AIProviderID);
                setCustomModelMode(false);
                setKeyTestRes(null);
              }}
              options={providerOptions}
            />

            {/* Smart Model Selector + Live Fetch Refresh */}
            <div style={{ display: 'flex', gap: 5, alignItems: 'center' }}>
              <div style={{ flex: 1, minWidth: 0 }}>
                {customModelMode ? (
                  <div style={{ display: 'flex', gap: 4 }}>
                    <input
                      className="input mono"
                      aria-label="Custom Model ID"
                      style={{ height: 28, fontSize: 11, flex: 1, minWidth: 0 }}
                      placeholder="Type exact model ID..."
                      value={customModelDraft}
                      onChange={(e) => setCustomModelDraft(e.target.value)}
                    />
                    <button
                      type="button"
                      className="btn btn-ghost btn-sm"
                      style={{ height: 28, padding: '0 6px', fontSize: 10 }}
                      onClick={() => {
                        setCustomModelMode(false);
                        setCustomModelDraft('');
                      }}
                    >
                      List
                    </button>
                  </div>
                ) : (
                  <StudioSelect
                    ariaLabel="AI Model"
                    value={activeModel || modelOptions[0]?.value || ''}
                    onChange={(val) => {
                      if (val === CUSTOM_MODEL_SENTINEL) {
                        setCustomModelMode(true);
                        setCustomModelDraft(activeModel);
                        return;
                      }
                      setSelectedModels((prev) => ({ ...prev, [aiProvider]: val }));
                    }}
                    options={modelOptions}
                  />
                )}
              </div>
              <button
                type="button"
                className="btn btn-icon-sm"
                disabled={discoveringModels}
                title={`Fetch live models from ${providerMeta.shortLabel}`}
                aria-label={`Fetch live models from ${providerMeta.shortLabel}`}
                onClick={() => void fetchLiveModels(aiProvider, true)}
              >
                <RefreshCw size={11} className={discoveringModels ? 'spin' : undefined} />
              </button>
            </div>

            {/* Calm 3-Step Reasoning Depth Toggle for Cloud Reasoning Models */}
            {!providerMeta.isLocal && (
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                <span style={{ fontSize: 10.2, color: 'var(--text-soft)', whiteSpace: 'nowrap' }}>Thinking</span>
                <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr', flex: 1, maxWidth: 184 }}>
                  {(
                    [
                      { id: 'low', label: 'Fast' },
                      { id: 'medium', label: 'Balanced' },
                      { id: 'high', label: 'Deep' }
                    ] as const
                  ).map((opt) => (
                    <button
                      key={opt.id}
                      type="button"
                      className={reasoningEffort === opt.id ? 'active' : ''}
                      style={{ fontSize: 10, minHeight: 22, padding: '2px 4px' }}
                      onClick={() => setReasoningEffort(opt.id)}
                    >
                      {opt.label}
                    </button>
                  ))}
                </div>
              </div>
            )}

            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 10.5, color: 'var(--text-soft)' }}>
              <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                Status:{' '}
                <strong style={{ color: isProviderConfigured ? 'var(--ok)' : 'var(--warn)' }}>
                  {providerMeta.isLocal
                    ? discoveredInfo?.reachable
                      ? `Online (${discoveredInfo.models.length} models)`
                      : 'Offline AI (This PC)'
                    : providerMeta.isCustom
                      ? secretMap.custom_url?.configured
                        ? 'Custom URL Saved'
                        : 'Not set up'
                      : activeSecretEntry?.configured
                        ? `API Key Saved (${activeSecretEntry.masked})`
                        : 'Not set up'}
                </strong>
              </span>
              {(project.locked || screen.locked) && (
                <span className="badge badge-warn" style={{ fontSize: 9.5, padding: '1px 5px', flexShrink: 0 }}>
                  <Lock size={9} /> Locked
                </span>
              )}
            </div>
          </div>

          {/* Inline DPAPI Setup / Key Drawer */}
          {keyDrawerOpen && (
            <form
              onSubmit={(e) => void handleSaveInlineConfig(e)}
              className="glass-card"
              style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 6 }}
            >
              {providerMeta.isCustom ? (
                <>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                    {CUSTOM_PROVIDER_PRESETS.map((pr) => (
                      <button
                        key={pr.label}
                        type="button"
                        className="filter-pill"
                        style={{ height: 21, padding: '0 7px', fontSize: 10 }}
                        onClick={() => {
                          setCustomUrlInput(pr.url);
                          setCustomProviderModelInput(pr.model);
                        }}
                      >
                        {pr.label}
                      </button>
                    ))}
                  </div>
                  <input
                    className="input mono"
                    style={{ height: 27, fontSize: 11 }}
                    placeholder="Server URL (https://api.groq.com/openai/v1)"
                    value={customUrlInput}
                    onChange={(e) => setCustomUrlInput(e.target.value)}
                  />
                  <input
                    className="input mono"
                    style={{ height: 27, fontSize: 11 }}
                    placeholder="Model ID (e.g. llama-3.3-70b-versatile)"
                    value={customProviderModelInput}
                    onChange={(e) => setCustomProviderModelInput(e.target.value)}
                  />
                  <input
                    className="input"
                    type="password"
                    style={{ height: 27, fontSize: 11 }}
                    placeholder="API Key (optional for localhost)..."
                    value={customKeyInput}
                    onChange={(e) => setCustomKeyInput(e.target.value)}
                  />
                </>
              ) : (
                <>
                  {aiProvider === 'qwen' && (
                    <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                      {QWEN_REGIONS.map((r) => (
                        <button
                          key={r.id}
                          type="button"
                          className={qwenRegion === r.id ? 'active' : ''}
                          style={{ fontSize: 10, minHeight: 22, padding: '2px 4px' }}
                          title={r.hint}
                          onClick={() => setQwenRegion(r.id)}
                        >
                          {r.label}
                        </button>
                      ))}
                    </div>
                  )}
                  <input
                    className="input"
                    type={providerMeta.isLocal ? 'text' : 'password'}
                    style={{ height: 27, fontSize: 11.5 }}
                    placeholder={providerMeta.keyPlaceholder}
                    value={inlineKeyInput}
                    onChange={(e) => setInlineKeyInput(e.target.value)}
                  />
                </>
              )}
              <div style={{ display: 'flex', gap: 5 }}>
                <button
                  className="btn btn-soft btn-sm"
                  style={{ flex: 1, height: 25 }}
                  type="submit"
                  disabled={
                    providerMeta.isCustom
                      ? !customUrlInput.trim() && !customKeyInput.trim() && !customProviderModelInput.trim()
                      : !providerMeta.isLocal && aiProvider !== 'qwen' && !inlineKeyInput.trim()
                  }
                >
                  {providerMeta.isLocal || providerMeta.isCustom ? 'Save Setup' : 'Save Key'}
                </button>
                <button
                  className="btn btn-sm"
                  style={{ height: 25 }}
                  type="button"
                  disabled={keyTesting || (!providerMeta.isLocal && !isProviderConfigured && !inlineKeyInput.trim())}
                  onClick={() => void handleTestInlineKey()}
                >
                  <Zap size={10} />
                  <span>{keyTesting ? '...' : 'Test'}</span>
                </button>
              </div>
              {keyTestRes && (
                <div style={{ fontSize: 10.5, color: keyTestRes.ok ? 'var(--ok)' : 'var(--warn)' }}>
                  {keyTestRes.message}
                </div>
              )}
              {!providerMeta.isLocal && (
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ height: 23, fontSize: 10.5, justifyContent: 'flex-start', padding: '0 4px', color: 'var(--accent-text)' }}
                  onClick={() => {
                    setAiProvider('ollama');
                    setKeyDrawerOpen(false);
                    setAiLastResponse(null);
                  }}
                >
                  <Cpu size={11} />
                  <span>Use Free Offline AI (Ollama)</span>
                </button>
              )}
            </form>
          )}

          {/* Quick-Action Starter Chips */}
          <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
            <span className="micro-heading" style={{ fontSize: 9.5 }}>Quick Actions</span>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
              {QUICK_AI_PROMPTS.map((chip) => (
                <button
                  key={chip.label}
                  type="button"
                  className="filter-pill"
                  style={{ height: 23, padding: '0 8px', fontSize: 10.2 }}
                  onClick={() => setAiPrompt(chip.prompt)}
                >
                  {chip.label}
                </button>
              ))}
            </div>
          </div>

          {/* Preview Plan | Apply Directly */}
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
            <button
              type="button"
              className={aiExecMode === 'plan' ? 'active' : ''}
              style={{ fontSize: 10.5, minHeight: 26, padding: '3px 4px', whiteSpace: 'nowrap' }}
              onClick={() => setAiExecMode('plan')}
            >
              Preview Plan
            </button>
            <button
              type="button"
              className={aiExecMode === 'build' ? 'active' : ''}
              style={{ fontSize: 10.5, minHeight: 26, padding: '3px 4px', whiteSpace: 'nowrap' }}
              onClick={() => setAiExecMode('build')}
            >
              Apply Directly
            </button>
          </div>

          <textarea
            className="textarea"
            rows={3}
            placeholder={
              aiExecMode === 'plan'
                ? 'Preview edits before applying: e.g. "Add a weekend flash sale section & FAQ"...'
                : 'Edit with automatic backup: e.g. "Add a weekend promo banner" or "Switch to dark mode"...'
            }
            value={aiPrompt}
            onChange={(e) => setAiPrompt(e.target.value)}
          />

          <div style={{ display: 'flex', gap: 6 }}>
            <button
              className="btn btn-soft btn-sm"
              style={{ flex: 1 }}
              onClick={() => void runBYOKHelper()}
              disabled={!aiPrompt.trim() || aiBusy}
            >
              <Sparkles size={12} />
              <span>
                {aiBusy
                  ? aiExecMode === 'plan'
                    ? 'Planning...'
                    : 'Building...'
                  : aiExecMode === 'plan'
                    ? 'Generate Plan'
                    : 'Apply Changes (Auto-Backup)'}
              </span>
            </button>
            {aiBusy && (
              <button
                className="btn btn-sm"
                style={{ color: 'var(--danger)' }}
                onClick={() => void handleStopAI()}
                title="Stop AI request cleanly"
              >
                <Square size={11} />
                <span>Stop</span>
              </button>
            )}
          </div>

          {/* Reviewed Plan Card */}
          {aiLastResponse?.plan && (
            <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, fontSize: 11, fontWeight: 700, textTransform: 'uppercase', letterSpacing: '0.04em', color: 'var(--accent-text)' }}>
                  <ListChecks size={12} /> Tasks ({aiLastResponse.plan.steps.length})
                </span>
                <span className="badge" style={{ fontSize: 9.5 }}>Preview Only (No Changes Yet)</span>
              </div>
              <div style={{ fontSize: 11.5, fontWeight: 600 }}>{aiLastResponse.plan.summary}</div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                {aiLastResponse.plan.steps.map((st, idx) => (
                  <div
                    key={idx}
                    style={{
                      padding: '6px 8px',
                      borderRadius: 8,
                      background: 'var(--recessed-bg)',
                      border: '1px solid var(--recessed-border)',
                      fontSize: 11
                    }}
                  >
                    <div style={{ fontWeight: 600 }}>
                      {idx + 1}. {st.action.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())}
                      {st.target ? ` · ${friendlyAITargetLabel(st.target)}` : ''}
                    </div>
                    <div style={{ color: 'var(--text-muted)', marginTop: 2 }}>{st.rationale}</div>
                  </div>
                ))}
              </div>
              {aiLastResponse.plan.ops && aiLastResponse.plan.ops.length > 0 && (
                <button
                  className="btn btn-soft btn-sm"
                  disabled={aiBusy}
                  onClick={() => void handleApplyReviewedPlan()}
                >
                  <CheckCircle2 size={12} />
                  <span>Apply Plan (Auto-Backup)</span>
                </button>
              )}
            </div>
          )}

          {/* Collapsible Activity Feed + Keep / Undo */}
          {aiLastResponse && aiLastResponse.changes && aiLastResponse.changes.length > 0 && (
            <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 8 }}>
              <button
                className="btn btn-ghost btn-sm"
                style={{ width: '100%', justifyContent: 'space-between', padding: '0 2px', height: 22 }}
                onClick={() => setActivityExpanded((v) => !v)}
              >
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 11.5, fontWeight: 600, color: 'var(--ok)' }}>
                  <CheckCircle2 size={13} />
                  <span>
                    Applied {aiLastResponse.changes.length} {aiLastResponse.changes.length === 1 ? 'change' : 'changes'}
                  </span>
                </span>
                {activityExpanded ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
              </button>

              {activityExpanded && (
                <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                  {aiLastResponse.changes.map((ch, idx) => (
                    <div
                      key={idx}
                      style={{
                        fontSize: 11,
                        padding: '5px 7px',
                        borderRadius: 7,
                        background: 'var(--recessed-bg)',
                        color: 'var(--text-muted)'
                      }}
                    >
                      <strong style={{ color: 'var(--text)' }}>{ch.detail}</strong>
                      {ch.target && (
                        <span style={{ fontSize: 10, color: 'var(--text-soft)', marginLeft: 4 }}>
                          ({friendlyAITargetLabel(ch.target)})
                        </span>
                      )}
                    </div>
                  ))}
                </div>
              )}

              <div style={{ display: 'flex', gap: 6 }}>
                <button
                  className="btn btn-sm"
                  style={{ flex: 1 }}
                  onClick={() => {
                    setAiLastResponse(null);
                    notify('Kept AI changes.');
                  }}
                >
                  Keep
                </button>
                <button
                  className="btn btn-sm"
                  style={{ flex: 1 }}
                  disabled={!aiLastResponse.snapshot_id && !canUndo}
                  onClick={() => {
                    if (aiLastResponse.snapshot_id) {
                      void onRestoreSnapshot(aiLastResponse.snapshot_id)
                        .then(() => setAiLastResponse(null))
                        .catch(() => {});
                    } else {
                      onUndo();
                      setAiLastResponse(null);
                    }
                  }}
                >
                  <RotateCcw size={11} />
                  <span>Undo</span>
                </button>
              </div>
            </div>
          )}

          {aiLastResponse?.setup_hint && !keyDrawerOpen && (
            <div
              style={{
                padding: '8px 10px',
                borderRadius: 9,
                background: 'var(--recessed-bg)',
                border: '1px solid var(--recessed-border)',
                fontSize: 11,
                color: 'var(--text-muted)'
              }}
            >
              {aiLastResponse.setup_hint}
            </div>
          )}

          {/* Free Offline AI Shortcut + Compact Safety & Settings Footer */}
          <div
            style={{
              marginTop: 4,
              paddingTop: 9,
              borderTop: '1px solid var(--glass-border)',
              display: 'flex',
              flexDirection: 'column',
              gap: 7
            }}
          >
            {!providerMeta.isLocal && !isProviderConfigured && !keyDrawerOpen && (
              <button
                type="button"
                className="btn btn-sm"
                style={{ width: '100%', height: 27, fontSize: 11 }}
                onClick={() => {
                  setAiProvider('ollama');
                  setKeyDrawerOpen(false);
                  setAiLastResponse(null);
                }}
              >
                <Cpu size={12} />
                <span>Use Free Offline AI (Ollama / LM Studio)</span>
              </button>
            )}

            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 6,
                fontSize: 10.2,
                color: 'var(--text-soft)'
              }}
            >
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                <ShieldCheck size={11} color="var(--ok)" />
                <span>
                  Auto-backup on · {project.locked ? 'App Locked' : screen.locked ? 'Page Locked' : 'Unlocked'}
                </span>
              </span>
              {onOpenSettings && (
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  style={{ height: 20, padding: '0 4px', fontSize: 10.2, color: 'var(--accent-text)' }}
                  onClick={onOpenSettings}
                >
                  <Settings size={10} />
                  <span>Settings →</span>
                </button>
              )}
            </div>
          </div>
        </div>
      )}
    </>
  );
};
