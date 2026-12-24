import React, { useState } from 'react';
import {
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Code2,
  Download,
  FolderOpen,
  Info,
  Plug,
  RefreshCw
} from 'lucide-react';
import type { AppProject, BridgeGenerateResult } from '../../types';
import { desktopAPI } from '../../api/bridge';
import { CopyButton } from '../StudioControls';

export interface PublishIOSCodeTabProps {
  project: AppProject;
  exportedDir: string;
  bridgeBusy: boolean;
  bridgeResult: BridgeGenerateResult | null;
  bridgeActive: boolean;
  bridgeFilesPresent: boolean;
  pairedPressSlug: string;
  pairedPressSiteName?: string;
  onGoConnect: () => void;
  onGenerateBridge: () => Promise<void>;
  onInstallBridgeLocal: () => Promise<void>;
  notify: (msg: string) => void;
}

export const PublishIOSCodeTab: React.FC<PublishIOSCodeTabProps> = ({
  project,
  exportedDir,
  bridgeBusy,
  bridgeResult,
  bridgeActive,
  bridgeFilesPresent,
  pairedPressSlug,
  pairedPressSiteName,
  onGoConnect,
  onGenerateBridge,
  onInstallBridgeLocal,
  notify
}) => {
  const [devDetailsOpen, setDevDetailsOpen] = useState(false);
  const isConnectedSite = project.source.mode !== 'sample' && Boolean((project.source.wp_url || '').trim());
  const localSiteDisplayName = pairedPressSiteName || pairedPressSlug;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
      {/* Card 1: Free WordPress Companion Plugin */}
      <div className="glass-panel" style={{ padding: 18, display: 'flex', flexDirection: 'column', gap: 12 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 10, flexWrap: 'wrap' }}>
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <Plug size={15} color="var(--accent)" />
              <span style={{ fontWeight: 700, fontSize: 14.5 }}>Free WordPress Companion Plugin</span>
            </div>
            <p style={{ fontSize: 12.5, color: 'var(--text-muted)', marginTop: 4, lineHeight: 1.5, maxWidth: 740 }}>
              Browsing your store and blog works right away with zero plugins. Install our free, open-source WordPress plugin whenever you want{' '}
              <strong>customer sign-in, WooCommerce checkout, order history, contact form inbox, and instant live layout updates</strong>.
            </p>
          </div>
          <span
            className={`badge ${bridgeActive ? 'badge-ok' : bridgeFilesPresent ? 'badge-warn' : 'badge-accent'}`}
            style={{ fontSize: 10.5, whiteSpace: 'nowrap' }}
          >
            {bridgeActive
              ? `Active v${project.source.bridge_version || '1.0.0'}`
              : bridgeFilesPresent
                ? 'Installed — Activate in WordPress Admin'
                : 'Free · Open Source (MIT)'}
          </span>
        </div>

        {/* 3-Step Plain WordPress Install Guide */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 10 }}>
          <div className="bento-subtile" style={{ padding: 12, gap: 5 }}>
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>1. Download Plugin (.zip)</div>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
              Click <strong>Download Plugin (.zip)</strong> below — or use <strong>1-Click Local Install</strong> if your site runs in SleekLocal Press.
            </div>
          </div>
          <div className="bento-subtile" style={{ padding: 12, gap: 5 }}>
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>2. Upload in WordPress Admin</div>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
              Open <strong>WordPress Admin → Plugins → Add New → Upload Plugin</strong>, choose your downloaded <strong>WordPress Companion Plugin (.zip)</strong>, and click <strong>Install Now</strong>.
            </div>
          </div>
          <div className="bento-subtile" style={{ padding: 12, gap: 5 }}>
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>3. Click Activate</div>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
              Activate the plugin — no configuration or WooCommerce API keys needed. Return to <strong>1. Connect</strong> and click <strong>Test Connection</strong>.
            </div>
          </div>
        </div>

        {/* Action Row */}
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', alignItems: 'center' }}>
          {pairedPressSlug && (
            <button
              type="button"
              className="btn btn-primary btn-sm"
              disabled={bridgeBusy}
              onClick={() => void onInstallBridgeLocal()}
            >
              <CheckCircle2 size={12} />
              <span>
                {bridgeBusy
                  ? 'Installing...'
                  : bridgeActive || bridgeFilesPresent
                    ? `Update Plugin on ${localSiteDisplayName}`
                    : `1-Click Install to ${localSiteDisplayName}`}
              </span>
            </button>
          )}
          <button
            type="button"
            className={`btn btn-sm ${pairedPressSlug ? '' : 'btn-primary'}`}
            disabled={bridgeBusy}
            onClick={() => void onGenerateBridge()}
          >
            <Download size={12} />
            <span>{bridgeBusy ? 'Generating...' : 'Download WordPress Companion Plugin (.zip)'}</span>
          </button>
          {!isConnectedSite && (
            <button type="button" className="btn btn-soft btn-sm" onClick={onGoConnect}>
              <Plug size={12} />
              <span>Connect WordPress Site</span>
            </button>
          )}
        </div>

        {/* Concise Local-to-Live Companion Plugin Tip */}
        <div
          style={{
            padding: '9px 12px',
            borderRadius: 10,
            background: 'var(--recessed-bg)',
            border: '1px solid var(--recessed-border)',
            display: 'flex',
            alignItems: 'flex-start',
            gap: 8,
            fontSize: 11.5,
            color: 'var(--text-muted)',
            lineHeight: 1.45
          }}
        >
          <Info size={14} color="var(--accent)" style={{ flexShrink: 0, marginTop: 1 }} />
          <div>
            <strong style={{ color: 'var(--text)' }}>Moved Your Local SL Press Site Live?</strong> Migrating a WordPress backup to your live host brings the Companion Plugin along automatically — just enter your live <code className="mono">https://</code> URL in <strong>1. Connect</strong> to switch over in 1 click without losing your design.
          </div>
        </div>

        {bridgeResult && (
          <div
            style={{
              padding: '9px 12px',
              borderRadius: 10,
              background: 'var(--recessed-bg)',
              border: '1px solid var(--recessed-border)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 10,
              fontSize: 11.5
            }}
          >
            <span className="mono" style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
              Saved: {bridgeResult.path} ({(bridgeResult.size_bytes / 1024).toFixed(1)} KB)
            </span>
            <button
              type="button"
              className="btn btn-sm"
              style={{ height: 25 }}
              onClick={() =>
                void desktopAPI
                  .openFolder(bridgeResult.path.replace(/[\\/][^\\/]+$/, ''))
                  .catch((err) => notify(err instanceof Error ? err.message : 'Could not open folder'))
              }
            >
              <FolderOpen size={11} />
              <span>Open Folder</span>
            </button>
          </div>
        )}
      </div>

      {/* Card 2: How Your App Updates Automatically */}
      <div className="glass-panel" style={{ padding: 18, display: 'flex', flexDirection: 'column', gap: 11 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
            <RefreshCw size={14} color="var(--ok)" />
            <span style={{ fontWeight: 700, fontSize: 14 }}>How Your App Updates Later (No Store Resubmission Needed)</span>
          </div>
          <span className="badge badge-ok">Zero Monthly Fees</span>
        </div>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 10 }}>
          <div className="bento-subtile" style={{ padding: 12, gap: 6 }}>
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>Products, Posts &amp; Policies</div>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
              Update automatically from your WordPress site whenever you add products, change prices, publish articles, or edit legal pages.
            </div>
          </div>
          <div className="bento-subtile" style={{ padding: 12, gap: 6, justifyContent: 'space-between' }}>
            <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
              <div style={{ fontWeight: 600, fontSize: 12.5 }}>Banners &amp; Page Sections</div>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                Change your layout anytime in Press2App, copy the layout JSON below, and paste it into <strong>WordPress Admin → Settings → SleekLocal Press2App</strong> — phones update automatically.
              </div>
            </div>
            <div>
              <CopyButton
                text={() =>
                  JSON.stringify(
                    {
                      schema: project.schema,
                      name: project.name,
                      theme: project.theme,
                      bottom_tabs: project.bottom_tabs,
                      screens: project.screens,
                      system_screens: project.system_screens
                    },
                    null,
                    2
                  )
                }
                label="Copy Layout JSON"
                className="btn btn-soft btn-sm"
                style={{ height: 26, fontSize: 11 }}
                iconSize={11}
                onCopied={() => notify('Copied Layout JSON for WordPress Admin → Settings → SleekLocal Press2App.')}
                onError={() => notify('Could not copy Layout JSON.')}
              />
            </div>
          </div>
          <div className="bento-subtile" style={{ padding: 12, gap: 6 }}>
            <div style={{ fontWeight: 600, fontSize: 12.5 }}>App Name &amp; Icon</div>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', lineHeight: 1.45 }}>
              Only changes to your app icon, app name, or device permissions (like Push Alerts) need a fresh build from the <strong>Build &amp; Download</strong> tab.
            </div>
          </div>
        </div>
      </div>

      {/* Card 3: Collapsed Developer & Mac Xcode Reference */}
      <div className="glass-panel" style={{ padding: 0, overflow: 'hidden' }}>
        <button
          type="button"
          className="inspector-accordion-trigger"
          style={{ width: '100%', padding: '13px 18px', fontSize: 12.5, fontWeight: 600 }}
          aria-expanded={devDetailsOpen}
          onClick={() => setDevDetailsOpen((v) => !v)}
        >
          <span>Developer &amp; Mac Xcode Guide (Full Source Code Ownership)</span>
          {devDetailsOpen ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
        </button>
        {devDetailsOpen && (
          <div style={{ padding: '0 18px 18px', display: 'flex', flexDirection: 'column', gap: 10, fontSize: 12, color: 'var(--text-muted)', lineHeight: 1.5 }}>
            <div>
              You own 100% of your generated React Native + Expo TypeScript project — zero vendor lock-in.
            </div>
            <div>
              <strong>Cloud iOS (from Windows):</strong> Use the <strong>Build &amp; Download</strong> tab (1-click) or run{' '}
              <code>npx eas-cli build --platform ios</code> and <code>npx eas-cli submit --platform ios</code>.
            </div>
            <div>
              <strong>Local Mac Build (Xcode):</strong> Copy your exported folder to a Mac and run{' '}
              <code>npx expo prebuild --platform ios</code> followed by <code>npx expo run:ios</code>.
            </div>
            {exportedDir && (
              <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', paddingTop: 4 }}>
                <button className="btn btn-sm" onClick={() => void desktopAPI.openFolder(exportedDir).catch(() => {})}>
                  <FolderOpen size={12} />
                  <span>Open Export Folder</span>
                </button>
                <button
                  className="btn btn-sm"
                  onClick={() =>
                    void desktopAPI
                      .openInVSCode(exportedDir)
                      .then(() => notify('Opened exported project in VS Code.'))
                      .catch((err) => notify(err instanceof Error ? err.message : 'VS Code not found'))
                  }
                >
                  <Code2 size={12} />
                  <span>Open in VS Code</span>
                </button>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
};
