import React, { useCallback, useEffect, useState } from 'react';
import {
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Link2,
  Lock,
  Plug,
  RefreshCw,
  ShieldCheck,
  Sparkles
} from 'lucide-react';
import type { MCPEditorStatus, PressDualStatusResult } from '../../types';
import { desktopAPI } from '../../api/bridge';
import { CopyButton } from '../StudioControls';

function toPrivacyPath(raw?: string): string {
  if (!raw) return '—';
  return raw
    .replace(/^[A-Za-z]:\\Users\\[^\\]+\\/i, '~\\')
    .replace(/^\/(Users|home)\/[^/]+\//i, '~/');
}

const MCP_TOOL_GROUPS: Array<{ group: string; tools: string[] }> = [
  {
    group: 'Projects & Kits (10)',
    tools: ['project_status', 'catalog_list', 'app_list', 'app_get', 'app_create', 'app_lock', 'template_list', 'template_save', 'template_export', 'media_list']
  },
  {
    group: 'WordPress & Legal (6)',
    tools: ['wp_diagnose', 'wp_discover_apis', 'wp_fetch_preview', 'wp_legal_discover', 'local_press_sites', 'press_dual_status']
  },
  {
    group: 'Visual Sections, Menu & Built-in Screens (10)',
    tools: [
      'screen_list',
      'screen_add',
      'block_add',
      'block_update',
      'block_reorder',
      'block_delete',
      'preset_apply',
      'theme_update',
      'tabs_update',
      'system_screens_update'
    ]
  },
  {
    group: 'Preview & Screenshots (5)',
    tools: ['app_screenshot', 'app_logs', 'preview_start', 'preview_stop', 'preview_status']
  },
  {
    group: 'Store, Cloud & Local Builds (11)',
    tools: [
      'snapshot_list',
      'snapshot_create',
      'snapshot_restore',
      'export_expo',
      'bridge_generate',
      'app_compliance_check',
      'secret_status',
      'android_toolchain_status',
      'android_build_status',
      'cloud_account_status',
      'cloud_build_status'
    ]
  }
];
const MCP_TOTAL_TOOLS = MCP_TOOL_GROUPS.reduce((sum, g) => sum + g.tools.length, 0);

export interface HomeAIAssistantsTabProps {
  notify: (msg: string) => void;
}

export const HomeAIAssistantsTab: React.FC<HomeAIAssistantsTabProps> = ({ notify }) => {
  const [editors, setEditors] = useState<MCPEditorStatus[]>([]);
  const [loading, setLoading] = useState<boolean>(desktopAPI.isDesktop());
  const [connectingEditor, setConnectingEditor] = useState<string | null>(null);
  const [dualStatus, setDualStatus] = useState<PressDualStatusResult | null>(null);
  const [customFormat, setCustomFormat] = useState<'json' | 'vscode' | 'toml'>('json');
  const [devConfigOpen, setDevConfigOpen] = useState(false);
  const [toolsListOpen, setToolsListOpen] = useState(false);

  const loadMCPAndDual = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    setLoading(true);
    try {
      const [eds, dual] = await Promise.all([
        desktopAPI.listMCPEditors().catch(() => []),
        desktopAPI.getPressDualStatus().catch(() => null)
      ]);
      setEditors(eds || []);
      if (dual) setDualStatus(dual);
    } catch {
      // ignore transient startup
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadMCPAndDual();
  }, [loadMCPAndDual]);

  const handleConnectEditor = async (editorId: string) => {
    setConnectingEditor(editorId);
    try {
      const res = await desktopAPI.connectMCPEditor(editorId);
      await loadMCPAndDual();
      notify(res.backup_path ? `${res.message} (saved safety backup)` : res.message);
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not connect AI app');
    } finally {
      setConnectingEditor(null);
    }
  };

  const resolvedCliCmd = editors.find((e) => e.command_path)?.command_path || 'slpress2app';

  const mcpConfigSnippet =
    customFormat === 'toml'
      ? `[mcp_servers.sleeklocal-press2app]\ncommand = ${JSON.stringify(resolvedCliCmd)}\nargs = ["mcp"]`
      : customFormat === 'vscode'
        ? JSON.stringify(
            {
              servers: {
                'sleeklocal-press2app': {
                  type: 'stdio',
                  command: resolvedCliCmd,
                  args: ['mcp']
                }
              }
            },
            null,
            2
          )
        : JSON.stringify(
            {
              mcpServers: {
                'sleeklocal-press2app': {
                  command: resolvedCliCmd,
                  args: ['mcp']
                }
              }
            },
            null,
            2
          );

  return (
    <section className="bento-page">
      <div style={{ display: 'flex', alignItems: 'flex-end', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
        <div>
          <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>AI Assistants (Optional)</h1>
          <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
            Connect AI tools like Antigravity, Claude, Cursor, or VS Code in 1 click so they can help design pages and update your app safely.
          </p>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <span className="badge badge-ok" style={{ fontSize: 11 }}>
            <ShieldCheck size={12} /> Runs Locally · Private
          </span>
          <button className="btn btn-sm" onClick={() => void loadMCPAndDual()}>
            <RefreshCw size={12} />
            <span>Rescan Apps</span>
          </button>
        </div>
      </div>

      {/* Main 12-Column Grid */}
      <div className="bento-grid-12">
        {/* Left (col-span-8): 1-Click AI App Connect */}
        <div className="bento-tile bento-col-8">
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 10 }}>
            <div>
              <div style={{ fontWeight: 600, fontSize: 14 }}>Connect Your AI App (1-Click)</div>
              <div style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                Automatically saves a backup of your existing settings before connecting Press2App.
              </div>
            </div>
            <span className="badge badge-accent" style={{ fontSize: 10.5 }}>{editors.length || 9} Supported Apps</span>
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 10, flex: 1 }}>
            {loading && editors.length === 0
              ? Array.from({ length: 9 }).map((_, idx) => (
                  <div
                    key={idx}
                    className="bento-subtile"
                    style={{ minHeight: 82, justifyContent: 'space-between', opacity: 0.6 }}
                  >
                    <div style={{ height: 12, width: '62%', borderRadius: 6, background: 'var(--glass-border-strong)' }} />
                    <div style={{ height: 9, width: '84%', borderRadius: 6, background: 'var(--glass-border)' }} />
                    <div style={{ height: 24, width: '100%', borderRadius: 7, background: 'var(--glass-border)' }} />
                  </div>
                ))
              : editors.map((ed) => {
                  const cleanPath = toPrivacyPath(ed.config_path);
                  const isInstalled = Boolean(ed.detected && !ed.connected);
                  const cardStyle: React.CSSProperties = ed.connected
                    ? {
                        justifyContent: 'space-between',
                        borderColor: 'rgba(16, 185, 129, 0.42)',
                        background: 'color-mix(in srgb, var(--ok) 6%, var(--recessed-bg))'
                      }
                    : isInstalled
                      ? {
                          justifyContent: 'space-between',
                          borderColor: 'var(--accent-ring)',
                          background: 'color-mix(in srgb, var(--accent) 7%, var(--recessed-bg))',
                          boxShadow: '0 2px 10px rgba(37, 99, 235, 0.08)'
                        }
                      : {
                          justifyContent: 'space-between',
                          opacity: 0.78
                        };
                  return (
                    <div key={ed.id} className="bento-subtile" style={cardStyle}>
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                          <span style={{ fontWeight: 600, fontSize: 12.5 }}>{ed.name}</span>
                          {ed.connected ? (
                            <span className="badge badge-ok" style={{ fontSize: 9.5, padding: '1px 6px' }}>
                              <CheckCircle2 size={10} /> Connected
                            </span>
                          ) : ed.detected ? (
                            <span className="badge badge-accent" style={{ fontSize: 9.5, padding: '1px 6px', fontWeight: 700 }}>
                              ● Installed
                            </span>
                          ) : (
                            <span className="badge" style={{ fontSize: 9.5, padding: '1px 6px', opacity: 0.85 }}>Not Detected</span>
                          )}
                        </div>
                        <div
                          style={{
                            fontSize: 10.5,
                            color: ed.detected || ed.connected ? 'var(--text-muted)' : 'var(--text-soft)',
                            overflow: 'hidden',
                            textOverflow: 'ellipsis',
                            whiteSpace: 'nowrap'
                          }}
                          title={`Config file: ${cleanPath}`}
                        >
                          {ed.connected
                            ? 'Connected to Press2App'
                            : ed.detected
                              ? 'Installed on this PC — ready to connect'
                              : 'Install app or connect manually'}
                        </div>
                      </div>
                      <button
                        className={`btn btn-sm btn-editor-connect ${ed.connected ? 'is-connected' : isInstalled ? 'btn-primary' : ''}`}
                        style={{ width: '100%', height: 26, fontSize: 11 }}
                        disabled={connectingEditor === ed.id}
                        onClick={() => void handleConnectEditor(ed.id)}
                      >
                        <Plug size={11} />
                        <span>
                          {connectingEditor === ed.id
                            ? 'Connecting...'
                            : ed.connected
                              ? 'Reconnect'
                              : '1-Click Connect'}
                        </span>
                      </button>
                    </div>
                  );
                })}
          </div>
        </div>

        {/* Right (col-span-4): Local WordPress Sites + Built-In Safety */}
        <div className="bento-tile bento-col-4" style={{ justifyContent: 'space-between' }}>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                <Link2 size={15} color="var(--accent)" />
                <span style={{ fontWeight: 600, fontSize: 13.5 }}>Local WordPress Sites</span>
              </div>
              <span className={`badge ${loading && !dualStatus ? '' : dualStatus?.press_installed ? 'badge-ok' : ''}`} style={{ fontSize: 10 }}>
                {loading && !dualStatus
                  ? 'Checking...'
                  : dualStatus?.press_installed
                    ? `${dualStatus.sites_count} Detected`
                    : 'Optional'}
              </span>
            </div>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
              When you use <strong>SleekLocal Press</strong> on this PC, your AI assistant can edit both your local WordPress site and mobile app together.
            </div>

            {dualStatus?.press_installed && dualStatus.sites.length > 0 ? (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                {dualStatus.sites.slice(0, 4).map((s) => (
                  <div key={s.press_slug} className="bento-subtile" style={{ padding: '7px 10px', flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
                    <div style={{ minWidth: 0 }}>
                      <div style={{ fontWeight: 600, fontSize: 11.5 }}>{s.domain || s.press_slug}</div>
                      <div className="mono" style={{ fontSize: 9.5, color: 'var(--text-soft)' }}>{s.url}</div>
                    </div>
                    <span className="badge" style={{ fontSize: 9.5 }}>
                      {s.has_bridge_plugin ? 'Companion Plugin Ready' : 'Standard WordPress'}
                    </span>
                  </div>
                ))}
                {dualStatus.sites.length > 4 && (
                  <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingLeft: 2 }}>
                    +{dualStatus.sites.length - 4} more local site(s) detected
                  </div>
                )}
              </div>
            ) : (
              <div className="bento-subtile" style={{ padding: '9px 11px', fontSize: 11.5, color: 'var(--text-soft)', lineHeight: 1.45 }}>
                {dualStatus?.press_installed
                  ? 'SleekLocal Press is installed — create a local WordPress site there to see it here.'
                  : 'Install SleekLocal Press (optional) to build WordPress websites locally on this PC.'}
              </div>
            )}
          </div>

          <div style={{ paddingTop: 10, borderTop: '1px solid var(--glass-border)', display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div className="micro-heading">Built-In Safety Guardrails</div>
            {[
              { icon: <ShieldCheck size={12} color="var(--ok)" />, label: 'Hides Passwords & Keys', detail: 'Secrets are never shared' },
              { icon: <Lock size={12} color="var(--warn)" />, label: 'Page Lock', detail: 'AI cannot edit locked pages' },
              { icon: <Sparkles size={12} color="var(--accent)" />, label: 'Auto-Backups', detail: 'Saves undo point before edits' }
            ].map((g) => (
              <div key={g.label} style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', fontSize: 11.5 }}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 500 }}>
                  {g.icon}
                  <span>{g.label}</span>
                </span>
                <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>{g.detail}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Collapsed Developer Accordions — Calm for Beginners, 1-Click for Power Users */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
        <div className="glass-panel" style={{ padding: 0, overflow: 'hidden' }}>
          <button
            type="button"
            className="inspector-accordion-trigger"
            style={{ width: '100%', padding: '12px 16px', fontSize: 12.5, fontWeight: 600 }}
            aria-expanded={devConfigOpen}
            onClick={() => setDevConfigOpen((v) => !v)}
          >
            <span>Manual Setup for Other AI Apps (Cline, Zed, Roo Code, Trae)</span>
            {devConfigOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
          </button>
          {devConfigOpen && (
            <div style={{ padding: '0 16px 16px', display: 'flex', flexDirection: 'column', gap: 10 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                <div style={{ display: 'flex', gap: 6 }}>
                  {(
                    [
                      { id: 'json', label: 'Standard JSON' },
                      { id: 'vscode', label: 'VS Code JSON' },
                      { id: 'toml', label: 'TOML' }
                    ] as const
                  ).map((fmt) => (
                    <button
                      key={fmt.id}
                      className={`btn btn-sm ${customFormat === fmt.id ? 'btn-soft' : 'btn-ghost'}`}
                      style={{ height: 24, fontSize: 11 }}
                      onClick={() => setCustomFormat(fmt.id)}
                    >
                      {fmt.label}
                    </button>
                  ))}
                </div>
                <CopyButton
                  text={mcpConfigSnippet}
                  label={`Copy ${customFormat === 'toml' ? 'TOML' : 'JSON'}`}
                  className="btn btn-sm"
                  iconSize={12}
                  onCopied={() => notify(`Copied ${customFormat.toUpperCase()} setup config.`)}
                  onError={() => notify('Could not copy setup config.')}
                />
              </div>
              <pre className="terminal-card mono" style={{ margin: 0 }}>{mcpConfigSnippet}</pre>
            </div>
          )}
        </div>

        <div className="glass-panel" style={{ padding: 0, overflow: 'hidden' }}>
          <button
            type="button"
            className="inspector-accordion-trigger"
            style={{ width: '100%', padding: '12px 16px', fontSize: 12.5, fontWeight: 600 }}
            aria-expanded={toolsListOpen}
            onClick={() => setToolsListOpen((v) => !v)}
          >
            <span>View All {MCP_TOTAL_TOOLS} Available AI Actions (Developer Reference)</span>
            {toolsListOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
          </button>
          {toolsListOpen && (
            <div style={{ padding: '0 16px 16px', display: 'flex', flexDirection: 'column', gap: 9 }}>
              {MCP_TOOL_GROUPS.map((grp) => (
                <div key={grp.group} className="bento-tool-group">
                  <div className="micro-heading" style={{ fontSize: 9.5 }}>{grp.group}</div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 5 }}>
                    {grp.tools.map((t) => (
                      <span key={t} className="bento-tool-pill mono">{t}</span>
                    ))}
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </section>
  );
};
