import React, { useCallback, useEffect, useState } from 'react';
import { CheckCircle2, Copy, Link2, Lock, Plug, RefreshCw, ShieldCheck, Sparkles } from 'lucide-react';
import type { MCPEditorStatus, PressDualStatusResult } from '../../types';
import { desktopAPI } from '../../api/bridge';

function toPrivacyPath(raw?: string): string {
  if (!raw) return '—';
  return raw
    .replace(/^[A-Za-z]:\\Users\\[^\\]+\\/i, '~\\')
    .replace(/^\/(Users|home)\/[^/]+\//i, '~/');
}

const MCP_TOOL_GROUPS: Array<{ group: string; tools: string[] }> = [
  {
    group: 'Projects (5)',
    tools: ['project_status', 'app_list', 'app_get', 'app_create', 'app_lock']
  },
  {
    group: 'WordPress (5)',
    tools: ['wp_diagnose', 'wp_discover_apis', 'wp_fetch_preview', 'local_press_sites', 'press_dual_status']
  },
  {
    group: 'Visual Blocks (7)',
    tools: ['screen_list', 'screen_add', 'block_add', 'block_update', 'block_reorder', 'block_delete', 'theme_update']
  },
  {
    group: 'Preview & Screenshots (5)',
    tools: ['app_screenshot', 'app_logs', 'preview_start', 'preview_stop', 'preview_status']
  },
  {
    group: 'Bridge, Store & Android (9)',
    tools: [
      'snapshot_list',
      'snapshot_create',
      'snapshot_restore',
      'export_expo',
      'bridge_generate',
      'app_compliance_check',
      'secret_status',
      'android_toolchain_status',
      'android_build_status'
    ]
  }
];

export interface HomeAIAssistantsTabProps {
  notify: (msg: string) => void;
}

export const HomeAIAssistantsTab: React.FC<HomeAIAssistantsTabProps> = ({ notify }) => {
  const [editors, setEditors] = useState<MCPEditorStatus[]>([]);
  const [connectingEditor, setConnectingEditor] = useState<string | null>(null);
  const [dualStatus, setDualStatus] = useState<PressDualStatusResult | null>(null);

  const loadMCPAndDual = useCallback(async () => {
    if (!desktopAPI.isDesktop()) return;
    try {
      const [eds, dual] = await Promise.all([
        desktopAPI.listMCPEditors().catch(() => []),
        desktopAPI.getPressDualStatus().catch(() => null)
      ]);
      setEditors(eds || []);
      if (dual) setDualStatus(dual);
    } catch {
      // ignore transient startup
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
      notify(
        res.backup_path
          ? `${res.message} (backup saved to.bak)`
: res.message
);
    } catch (err) {
      notify(err instanceof Error ? err.message: 'Could not connect editor');
    } finally {
      setConnectingEditor(null);
    }
  };

  const mcpConfigSnippet = JSON.stringify(
    {
      mcpServers: {
        'sleeklocal-press2app': {
          command: 'slpress2app',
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
                <h1 style={{ fontSize: 22, fontWeight: 600, letterSpacing: '-0.025em' }}>AI Assistants &amp; Editor Tools</h1>
                <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>
                  1-click Connect for 6 AI coding editors (automatic <code>.bak</code> safety backup), local WordPress pairing, and 31 safe app tools.
                </p>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <span className="badge badge-ok" style={{ fontSize: 11 }}>
                  <ShieldCheck size={12} /> 31 Safe App Tools · Local Only
                </span>
                <button className="btn btn-sm" onClick={() => void loadMCPAndDual()}>
                  <RefreshCw size={12} />
                  <span>Rescan Editors</span>
                </button>
              </div>
            </div>

            {/* 12-Column Flagship Bento Grid */}
            <div className="bento-grid-12">
              {/* Tile 1 (col-span-8): 1-Click AI Editor Auto-Connect (2x3 Bento Sub-Grid with privacy-safe ~\... paths) */}
              <div className="bento-tile bento-col-8">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 10 }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 14 }}>1-Click AI Editor Auto-Connect</div>
                    <div style={{ fontSize: 12, color: 'var(--text-soft)' }}>
                      Safely registers <code>slpress2app mcp</code> with automatic <code>.bak</code> backup without touching your other MCP servers.
                    </div>
                  </div>
                  <span className="badge badge-accent" style={{ fontSize: 10.5 }}>6 Editors Supported</span>
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 10, flex: 1 }}>
                  {editors.map((ed) => {
                    const cleanPath = toPrivacyPath(ed.config_path);
                    return (
                      <div key={ed.id} className="bento-subtile" style={{ justifyContent: 'space-between' }}>
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
                          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                            <span style={{ fontWeight: 600, fontSize: 12.5 }}>{ed.name}</span>
                            {ed.connected ? (
                              <span className="badge badge-ok" style={{ fontSize: 9.5, padding: '1px 6px' }}>
                                <CheckCircle2 size={10} /> Connected
                              </span>
): ed.detected ? (
                              <span className="badge badge-accent" style={{ fontSize: 9.5, padding: '1px 6px' }}>Detected</span>
): (
                              <span className="badge" style={{ fontSize: 9.5, padding: '1px 6px' }}>Ready</span>
)}
                          </div>
                          <div
                            className="mono"
                            style={{
                              fontSize: 10,
                              color: 'var(--text-soft)',
                              overflow: 'hidden',
                              textOverflow: 'ellipsis',
                              whiteSpace: 'nowrap'
                            }}
                            title={cleanPath}
                          >
                            {cleanPath}
                          </div>
                        </div>
                        <button
                          className={`btn btn-sm btn-editor-connect ${ed.connected ? 'is-connected': ''}`}
                          style={{ width: '100%', height: 26, fontSize: 11 }}
                          disabled={connectingEditor === ed.id}
                          onClick={() => void handleConnectEditor(ed.id)}
                        >
                          <Plug size={11} />
                          <span>
                            {connectingEditor === ed.id
                              ? 'Connecting...'
: ed.connected
                                ? 'Update Config (.bak)'
: '1-Click Connect'}
                          </span>
                        </button>
                      </div>
);
                  })}
                </div>
              </div>

              {/* Tile 2 (col-span-4): Dual-Side Local AI Loop + Active Guardrails */}
              <div className="bento-tile bento-col-4" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
                      <Link2 size={15} color="var(--accent)" />
                      <span style={{ fontWeight: 600, fontSize: 13.5 }}>Dual-Side Local AI Loop</span>
                    </div>
                    <span className={`badge ${dualStatus?.press_installed ? 'badge-ok': 'badge-accent'}`} style={{ fontSize: 10 }}>
                      {dualStatus?.press_installed
                        ? `${dualStatus.sites_count} Local Site(s)`
: 'Standalone'}
                    </span>
                  </div>
                  <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                    Pair <strong>SleekLocal Press</strong> (<code>slpress mcp</code>) ↔ <strong>Press2App</strong> (<code>slpress2app mcp</code>) so one AI edits WordPress PHP/REST and native mobile screens together.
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
                            {s.has_bridge_plugin ? 'Bridge Files Present' : 'REST'}
                          </span>
                        </div>
                      ))}
                      {dualStatus.sites.length > 4 && (
                        <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingLeft: 2 }}>
                          +{dualStatus.sites.length - 4} more local Press site(s) detected
                        </div>
                      )}
                    </div>
): (
                    <div className="bento-subtile" style={{ padding: '8px 10px', fontSize: 11, color: 'var(--text-soft)' }}>
                      {dualStatus?.press_installed
                        ? 'SleekLocal Press detected — create a local.test site to pair both MCP servers.'
: 'Run press_dual_status anytime to detect local SleekLocal Press sites.'}
                    </div>
)}
                </div>

                {/* Compact Active Guardrails Checklist */}
                <div style={{ paddingTop: 10, borderTop: '1px solid var(--glass-border)', display: 'flex', flexDirection: 'column', gap: 6 }}>
                  <div className="micro-heading">Active AI Guardrails</div>
                  {[
                    { icon: <ShieldCheck size={12} color="var(--ok)" />, label: 'Secret Redaction', detail: 'Masks keys («hidden»)' },
                    { icon: <Lock size={12} color="var(--warn)" />, label: 'Screen Lock', detail: 'Blocks AI tools from changing locked screens' },
                    { icon: <Sparkles size={12} color="var(--accent)" />, label: 'Auto-Snapshots', detail: 'Checkpoint before every edit' }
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

              {/* Tile 3 (col-span-5): Manual Stdio MCP Config */}
              <div className="bento-tile bento-col-5" style={{ justifyContent: 'space-between' }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13.5 }}>Manual AI Editor Config</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-soft)' }}>For any custom MCP-compatible AI editor</div>
                  </div>
                  <button
                    className="btn btn-sm"
                    onClick={() => {
                      void navigator.clipboard
.writeText(mcpConfigSnippet)
.then(() => notify('Copied MCP stdio config to clipboard.'))
.catch(() => notify('Could not copy MCP config to clipboard.'));
                    }}
                  >
                    <Copy size={12} />
                    <span>Copy JSON</span>
                  </button>
                </div>
                <pre className="terminal-card mono" style={{ flex: 1, margin: 0 }}>{mcpConfigSnippet}</pre>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <span className="badge badge-ok" style={{ fontSize: 10 }}>
                    <ShieldCheck size={11} /> Local Only
                  </span>
                  <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>Local only · No open network ports</span>
                </div>
              </div>

              {/* Tile 4 (col-span-7): 31 Safe App Tools Bento Directory */}
              <div className="bento-tile bento-col-7">
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <div>
                    <div style={{ fontWeight: 600, fontSize: 13.5 }}>31 Safe App Tools</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-soft)' }}>
                      Structured screen editing, visual <code>app_screenshot</code> checks, Android builds &amp; store compliance checks
                    </div>
                  </div>
                  <span className="badge badge-accent mono" style={{ fontSize: 10.5 }}>31 Tools</span>
                </div>

                <div style={{ display: 'flex', flexDirection: 'column', gap: 9 }}>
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
              </div>
            </div>
          </section>
  );
};
