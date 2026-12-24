import React, { useEffect, useRef, useState } from 'react';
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
  OllamaModelsResponse,
  Screen,
  SecretStatusResult
} from '../../types';
import { desktopAPI } from '../../api/bridge';
import { CopyButton, StudioSelect, ToggleSwitch } from '../StudioControls';

const QUICK_AI_PROMPTS = [
  { label: 'Add flash sale', prompt: 'Add a weekend flash sale countdown banner to this page' },
  { label: 'Switch to Dark Mode', prompt: 'Switch the app theme to sleek Dark Mode with crisp contrast' },
  { label: 'Add FAQ section', prompt: 'Add a helpful FAQ accordion section at the bottom of this page' },
  { label: 'Polish hero copy', prompt: 'Rewrite the hero headline and subtitle to sound warmer and clearer' }
];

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

function friendlyAIProviderName(provider: string): string {
  switch (provider) {
    case 'gemini':
      return 'Google Gemini';
    case 'openai':
      return 'OpenAI (ChatGPT)';
    case 'anthropic':
      return 'Anthropic (Claude)';
    case 'ollama':
    case 'ollama_url':
      return 'Free Offline AI (Ollama)';
    default:
      return provider;
  }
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
  // Built-in BYOK AI Engine state
  const [aiMode, setAiMode] = useState<'byok' | 'mcp'>('byok');
  const [aiProvider, setAiProvider] = useState<'gemini' | 'openai' | 'anthropic' | 'ollama'>('gemini');
  const [aiExecMode, setAiExecMode] = useState<'plan' | 'build'>('plan');
  const [aiPrompt, setAiPrompt] = useState('');
  const [aiBusy, setAiBusy] = useState(false);
  const activeAIReqId = useRef<string>('');
  const [ollamaInfo, setOllamaInfo] = useState<OllamaModelsResponse | null>(null);
  const [ollamaModel, setOllamaModel] = useState('');
  const [keyDrawerOpen, setKeyDrawerOpen] = useState(false);
  const [inlineKeyInput, setInlineKeyInput] = useState('');
  const [keyTestRes, setKeyTestRes] = useState<AITestConnectionResponse | null>(null);
  const [keyTesting, setKeyTesting] = useState(false);
  const [aiLastResponse, setAiLastResponse] = useState<AIChatResponse | null>(null);
  const [activityExpanded, setActivityExpanded] = useState(true);
  const [devSetupOpen, setDevSetupOpen] = useState(false);

  useEffect(() => {
    if (aiProvider === 'ollama' && desktopAPI.isDesktop()) {
      void desktopAPI
        .discoverOllamaModels()
        .then((res) => {
          setOllamaInfo(res);
          if (res.models.length > 0 && !ollamaModel) {
            setOllamaModel(res.models[0]);
          }
        })
        .catch(() => {});
    }
  }, [aiProvider, ollamaModel]);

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
        mode: 'plan',
        prompt: initialAIPlanPrompt
      })
      .then((res) => setAiLastResponse(res))
      .catch(() => {});
  }, [initialAIPlanPrompt, project.slug, activeScreenId]);

  const runBYOKHelper = async () => {
    if (!aiPrompt.trim() || aiBusy) return;
    if (aiProvider !== 'ollama' && !activeSecretEntry?.configured) {
      const pName = friendlyAIProviderName(aiProvider);
      setKeyDrawerOpen(true);
      setAiLastResponse({
        provider: aiProvider,
        model: '',
        mode: aiExecMode,
        summary: `Add your ${pName} API Key using the "API Key" button above (or switch to Free Offline AI) before generating edits.`,
        needs_configuration: true,
        setup_hint: `Click API Key above to save your ${pName} API Key securely on this PC, or choose Free Offline AI (Ollama).`
      });
      notify(`Add your ${pName} API Key above (or switch to Free Offline AI) first.`);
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
        model: aiProvider === 'ollama' ? ollamaModel : '',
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
        notify('Add an AI key or start local Ollama to run open-ended prompts.');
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

  const handleSaveInlineKey = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!inlineKeyInput.trim()) return;
    const vaultKey = aiProvider === 'ollama' ? 'ollama_url' : aiProvider;
    try {
      await desktopAPI.setSecret(vaultKey, inlineKeyInput.trim());
      setInlineKeyInput('');
      await onRefreshSecrets();
      setKeyTestRes(null);
      notify(
        aiProvider === 'ollama'
          ? 'Saved Free Offline AI address securely on this PC.'
          : `Saved ${friendlyAIProviderName(aiProvider)} API Key securely on this PC.`
      );
      if (aiProvider === 'ollama') {
        const disc = await desktopAPI.discoverOllamaModels().catch(() => null);
        if (disc) setOllamaInfo(disc);
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Failed to save encrypted key');
    }
  };

  const handleTestInlineKey = async () => {
    setKeyTesting(true);
    try {
      const res = await desktopAPI.testAIConnection(aiProvider, aiProvider === 'ollama' ? ollamaModel : '');
      setKeyTestRes(res);
      notify(res.message);
      if (aiProvider === 'ollama' && res.models && res.models.length > 0) {
        setOllamaInfo({ url: '', reachable: res.ok, models: res.models, message: res.message });
        if (!ollamaModel) setOllamaModel(res.models[0]);
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Test connection failed');
    } finally {
      setKeyTesting(false);
    }
  };

  const providerSecretKey = aiProvider === 'ollama' ? 'ollama_url' : aiProvider;
  const activeSecretEntry = (secrets?.providers || []).find((p) => p.provider === providerSecretKey);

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
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  {/* Provider Dropdown + Inline Configure Key (DPAPI) toggle */}
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                      <span className="micro-heading">Provider</span>
                      <button
                        className="btn btn-ghost btn-sm"
                        style={{ height: 21, padding: '0 6px', fontSize: 10.5, color: 'var(--accent-text)' }}
                        onClick={() => setKeyDrawerOpen((v) => !v)}
                      >
                        <KeyRound size={11} />
                        <span>API Key</span>
                      </button>
                    </div>
                    <StudioSelect
                      value={aiProvider}
                      onChange={(v) => {
                        setAiProvider(v as 'gemini' | 'openai' | 'anthropic' | 'ollama');
                        setKeyTestRes(null);
                      }}
                      options={[
                        { value: 'gemini', label: 'Google Gemini (Fast)' },
                        { value: 'openai', label: 'OpenAI (ChatGPT)' },
                        { value: 'anthropic', label: 'Anthropic (Claude)' },
                        { value: 'ollama', label: 'Free Offline AI (Ollama)' }
                      ]}
                    />

                    {/* Live Discovered Ollama Model Picker */}
                    {aiProvider === 'ollama' && (
                      <div style={{ display: 'flex', gap: 5, alignItems: 'center' }}>
                        <div style={{ flex: 1 }}>
                          <StudioSelect
                            value={ollamaModel || ollamaInfo?.models?.[0] || 'llama3.2'}
                            onChange={setOllamaModel}
                            options={
                              ollamaInfo && ollamaInfo.models.length > 0
                                ? ollamaInfo.models.map((m) => ({ value: m, label: m }))
                                : [{ value: 'llama3.2', label: ollamaInfo?.reachable ? 'No models pulled' : 'Ollama offline (llama3.2)' }]
                            }
                          />
                        </div>
                        <button
                          className="btn btn-icon-sm"
                          title="Check Offline AI Models"
                          aria-label="Check Offline AI Models"
                          onClick={() =>
                            void desktopAPI
                              .discoverOllamaModels()
                              .then((r) => {
                                setOllamaInfo(r);
                                if (r.models[0]) setOllamaModel(r.models[0]);
                                notify(r.message || 'Checked local Ollama models.');
                              })
                              .catch(() => {})
                          }
                        >
                          <RefreshCw size={11} />
                        </button>
                      </div>
                    )}

                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 10.5, color: 'var(--text-soft)' }}>
                      <span>
                        Status:{' '}
                        <strong style={{ color: activeSecretEntry?.configured || aiProvider === 'ollama' ? 'var(--ok)' : 'var(--warn)' }}>
                          {aiProvider === 'ollama'
                            ? ollamaInfo?.reachable
                              ? `Online (${ollamaInfo.models.length} models)`
                              : 'Offline AI (This PC)'
                            : activeSecretEntry?.configured
                              ? `API Key Saved (${activeSecretEntry.masked})`
                              : 'Not set up'}
                        </strong>
                      </span>
                      {(project.locked || screen.locked) && (
                        <span className="badge badge-warn" style={{ fontSize: 9.5, padding: '1px 5px' }}>
                          <Lock size={9} /> Locked
                        </span>
                      )}
                    </div>
                  </div>

                  {/* Inline DPAPI Key Configuration Drawer */}
                  {keyDrawerOpen && (
                    <form
                      onSubmit={(e) => void handleSaveInlineKey(e)}
                      className="glass-card"
                      style={{ padding: 9, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 6 }}
                    >
                      <input
                        className="input"
                        type={aiProvider === 'ollama' ? 'text' : 'password'}
                        style={{ height: 27, fontSize: 11.5 }}
                        placeholder={
                          aiProvider === 'ollama'
                            ? 'Leave default for this PC (localhost:11434)'
                            : `Paste ${friendlyAIProviderName(aiProvider)} API Key...`
                        }
                        value={inlineKeyInput}
                        onChange={(e) => setInlineKeyInput(e.target.value)}
                      />
                      <div style={{ display: 'flex', gap: 5 }}>
                        <button className="btn btn-soft btn-sm" style={{ flex: 1, height: 25 }} type="submit" disabled={!inlineKeyInput.trim()}>
                          Save Key
                        </button>
                        <button
                          className="btn btn-sm"
                          style={{ height: 25 }}
                          type="button"
                          disabled={
                            keyTesting ||
                            (aiProvider !== 'ollama' && !activeSecretEntry?.configured && !inlineKeyInput.trim())
                          }
                          title={
                            aiProvider !== 'ollama' && !activeSecretEntry?.configured && !inlineKeyInput.trim()
                              ? 'Paste and save an API key first'
                              : 'Test AI connection'
                          }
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
                      {aiProvider !== 'ollama' && (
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

                  {/* Clear Preview Plan | Apply Directly Segmented Mode Toggle */}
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

                  {/* TASKS / PLAN Card (vibra-code pattern) */}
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

                  {/* Grouped Collapsible Activity Feed + Keep / Undo wired to Snapshot Restore */}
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

                  {/* Setup Hint when using offline fallback or unconfigured provider (hidden while key drawer is already open) */}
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
                    {aiProvider !== 'ollama' && !activeSecretEntry?.configured && !keyDrawerOpen && (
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
                        <span>Use Free Offline AI (Ollama)</span>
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
