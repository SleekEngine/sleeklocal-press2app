import React, { useEffect, useRef, useState } from 'react';
import {
  AlertTriangle,
  ArrowRight,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Download,
  FolderOpen,
  Link2,
  Package,
  Plug,
  RefreshCw,
  ShieldCheck,
  Smartphone,
  XCircle
} from 'lucide-react';
import type {
  AppProject,
  BridgeGenerateResult,
  ComplianceCheckItem,
  ComplianceReport,
  ExportResult
} from '../../types';
import { desktopAPI } from '../../api/bridge';
import { ToggleSwitch } from '../StudioControls';
import type { PublishTab } from '../PublishStep';

type ComplianceFilter = 'all' | 'apple' | 'play' | 'security';

const APPLE_TEAM_ID_RE = /^[A-Z0-9]{10}$/;
const SHA256_FINGERPRINT_RE = /^([0-9A-Fa-f]{2}:){31}[0-9A-Fa-f]{2}$|^[0-9A-Fa-f]{64}$/;

function isDummyAppleTeamId(val: string): boolean {
  const upper = val.trim().toUpperCase();
  if (!upper) return false;
  if (
    ['ABCD123456', 'TEAMID0000', '1234567890', '0000000000', 'AAAAAAAAAA', 'XXXXXXXXXX', 'TEST123456', 'DEMO123456', 'SAMPLE1234'].includes(
      upper
    )
  ) {
    return true;
  }
  return upper.startsWith('TEAMID') || upper.startsWith('ABCD123') || upper.startsWith('TEST123');
}

function isDummySha256(val: string): boolean {
  const upper = val.trim().toUpperCase();
  if (!upper) return false;
  if (
    upper.startsWith('AA:BB:CC') ||
    upper.startsWith('11:22:33') ||
    upper.startsWith('00:00:00') ||
    upper.startsWith('FF:FF:FF') ||
    upper.startsWith('01:23:45') ||
    upper.startsWith('AB:CD:EF') ||
    upper.startsWith('DE:AD:BE:EF')
  ) {
    return true;
  }
  const stripped = upper.replace(/:/g, '');
  if (stripped.length >= 16 && /^([0-9A-F])\1+$/.test(stripped)) return true;
  if (stripped.length >= 12 && stripped.length % 2 === 0 && stripped.slice(0, 2).repeat(stripped.length / 2) === stripped) {
    return true;
  }
  if (stripped.length >= 16 && stripped.length % 4 === 0 && stripped.slice(0, 4).repeat(stripped.length / 4) === stripped) {
    return true;
  }
  return false;
}

function toPrivacyPath(raw?: string): string {
  if (!raw) return '—';
  return raw
    .replace(/^[A-Za-z]:\\Users\\[^\\]+\\/i, '~\\')
    .replace(/^\/(Users|home)\/[^/]+\//i, '~/');
}

function isPendingExportCheck(chk: ComplianceCheckItem): boolean {
  return chk.status === 'warn' && /export app first/i.test(chk.detail);
}

function summarizeCheckPlainEnglish(chk: ComplianceCheckItem): string {
  const cleaned = chk.detail
    .replace(/\bApp route (?:in )?src\/[A-Za-z0-9_./-]+\b/g, 'App route in the exported app')
    .replace(/\bsrc\/[A-Za-z0-9_./-]+\b/g, 'the exported app')
    .replace(/\bserver_files\/[A-Za-z0-9_./-]+\b/g, 'your deep-link files')
    .replace(/\bapp\.json\b/g, 'app config')
    .replace(/\bpackage\.json\b/g, 'package config')
    .replace(/\s+/g, ' ')
    .trim();
  return cleaned.length > 300 ? cleaned.slice(0, 297) + '...' : cleaned;
}

export interface PublishComplianceTabProps {
  project: AppProject;
  exportResult: ExportResult | null;
  exporting: boolean;
  compliance: ComplianceReport | null;
  checkingCompliance: boolean;
  bridgeBusy: boolean;
  bridgeResult: BridgeGenerateResult | null;
  bridgeActive: boolean;
  bridgeFilesPresent: boolean;
  pairedPressSlug: string;
  onSetTab: (tab: PublishTab) => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onGoConnect: () => void;
  onRunExport: () => Promise<void>;
  onRunComplianceCheck: (exportDir?: string) => Promise<void>;
  onGenerateBridge: () => Promise<void>;
  onInstallBridgeLocal: () => Promise<void>;
  notify: (msg: string) => void;
}

export const PublishComplianceTab: React.FC<PublishComplianceTabProps> = ({
  project,
  exportResult,
  exporting,
  compliance,
  checkingCompliance,
  bridgeBusy,
  bridgeResult,
  bridgeActive,
  bridgeFilesPresent,
  pairedPressSlug,
  onSetTab,
  onUpdateProject,
  onGoConnect,
  onRunExport,
  onRunComplianceCheck,
  onGenerateBridge,
  onInstallBridgeLocal,
  notify
}) => {
  const [complianceFilter, setComplianceFilter] = useState<ComplianceFilter>('all');
  const [manifestOpen, setManifestOpen] = useState(false);
  const [pendingListOpen, setPendingListOpen] = useState(false);
  const [passedGroupOpen, setPassedGroupOpen] = useState(true);
  const [expandedChecks, setExpandedChecks] = useState<Record<string, boolean>>({});
  const [teamIdDraft, setTeamIdDraft] = useState(project.publish.ios_team_id || '');
  const deepLinksRef = useRef<HTMLDivElement | null>(null);
  const teamIdInputRef = useRef<HTMLInputElement | null>(null);

  useEffect(() => {
    setTeamIdDraft(project.publish.ios_team_id || '');
  }, [project.slug, project.publish.ios_team_id]);

  const teamIdInvalid = teamIdDraft.trim() !== '' && !APPLE_TEAM_ID_RE.test(teamIdDraft.trim());
  const teamIdDummy = !teamIdInvalid && isDummyAppleTeamId(teamIdDraft);
  const shaDebugVal = (project.publish.android_sha256_debug || '').trim();
  const shaReleaseVal = (project.publish.android_sha256_release || '').trim();
  const shaDebugDummy = isDummySha256(shaDebugVal);
  const shaReleaseDummy = isDummySha256(shaReleaseVal);
  const shaDebugMalformed = shaDebugVal !== '' && !shaDebugDummy && !SHA256_FINGERPRINT_RE.test(shaDebugVal);
  const shaReleaseMalformed = shaReleaseVal !== '' && !shaReleaseDummy && !SHA256_FINGERPRINT_RE.test(shaReleaseVal);

  const setTab = onSetTab;
  const runExport = onRunExport;
  const runComplianceCheck = onRunComplianceCheck;
  const handleGenerateBridge = onGenerateBridge;
  const handleInstallBridgeLocal = onInstallBridgeLocal;

  const manifest = exportResult?.manifest || compliance?.manifest;
  const allChecks = compliance?.checks || [];
  const appleChecks = allChecks.filter((c) => c.category === 'apple');
  const playChecks = allChecks.filter((c) => c.category === 'play');
  const securityChecks = allChecks.filter((c) => c.category === 'security');
  const visibleChecks =
    complianceFilter === 'all'
      ? allChecks
: allChecks.filter((c) => c.category === complianceFilter);

  const actionNeededChecks = visibleChecks.filter(
    (c) => c.status === 'fail' || (c.status === 'warn' && !isPendingExportCheck(c))
);
  const pendingExportChecks = visibleChecks.filter((c) => isPendingExportCheck(c));
  const passedChecks = visibleChecks.filter((c) => c.status === 'pass');

  const totalChecksCount = allChecks.length || 16;
  const passCount = compliance?.pass_count ?? 0;
  const readinessPct = Math.min(100, Math.round((passCount / Math.max(1, totalChecksCount)) * 100));

  const focusDeepLinksCard = () => {
    deepLinksRef.current?.scrollIntoView({ behavior: 'smooth', block: 'center' });
    window.setTimeout(() => teamIdInputRef.current?.focus(), 160);
  };

  const renderCheckFixButton = (chk: ComplianceCheckItem) => {
    const sig = `${chk.id} ${chk.label} ${chk.detail} ${chk.fix_hint || ''}`;
    if (chk.id === 'play_web_delete_account_url' || /connect a live|https wordpress/i.test(sig)) {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={onGoConnect}>
          <span>Go to 1. Connect</span>
          <ArrowRight size={10} />
        </button>
);
    }
    if (/deep_link|team id|sha-256|aasa|assetlinks/i.test(sig)) {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={focusDeepLinksCard}>
          <Link2 size={10} />
          <span>Configure Deep Links</span>
        </button>
);
    }
    if (/bundle|icon|splash|identity/i.test(chk.id + ' ' + chk.label)) {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={() => setTab('identity')}>
          <Smartphone size={10} />
          <span>Edit Identity</span>
        </button>
);
    }
    return (
      <button
        type="button"
        className="btn btn-soft btn-sm"
        style={{ height: 24, fontSize: 10.5 }}
        disabled={exporting}
        onClick={() => void runExport()}
      >
        <Package size={10} />
        <span>{exporting ? 'Exporting...': 'Export & Verify Now'}</span>
      </button>
);
  };

  const toggleExpandedCheck = (id: string) => {
    setExpandedChecks((prev) => ({...prev, [id]: !prev[id] }));
  };

  const togglePublishFlag = (
    key:
      | 'enable_haptics'
      | 'enable_sharing'
      | 'enable_push'
      | 'enable_audio'
      | 'enable_flash_list',
    next: boolean,
    label: string
) => {
    onUpdateProject(
      {...project, publish: {...project.publish, [key]: next } },
      `${next ? 'Enabled': 'Disabled'} ${label}`
);
  };

  return (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 13 }}>
              {/* 1. Compact Launch Readiness Progress Bar + Bridge Quick Action */}
              <div className="glass-panel" style={{ padding: '14px 16px', display: 'flex', flexDirection: 'column', gap: 10 }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 10, flexWrap: 'wrap' }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
                    <span style={{ fontWeight: 700, fontSize: 13.5 }}>Launch Readiness</span>
                    <span className="mono" style={{ fontSize: 12, fontWeight: 700, color: readinessPct === 100 ? 'var(--ok-text)': 'var(--accent-text)' }}>
                      {passCount} / {totalChecksCount} Ready
                    </span>
                    <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                      <span className={`badge ${bridgeActive ? 'badge-ok' : bridgeFilesPresent ? 'badge-warn' : ''}`} style={{ fontSize: 10.5 }}>
                        <Plug size={10} />
                        {bridgeActive
                          ? `WordPress Bridge Active v${project.source.bridge_version || '1.0.0'}`
                          : bridgeFilesPresent
                            ? 'Bridge Files Present — Activate in WP-Admin'
                            : 'WordPress Bridge (MIT)'}
                      </span>
                      <span
                        className={`badge ${
                          compliance?.overall_status === 'pass'
                            ? 'badge-ok'
: compliance?.overall_status === 'fail'
                              ? 'badge-danger'
: 'badge-warn'
                        }`}
                        style={{ fontSize: 10.5 }}
                      >
                        Store Checks {passCount}/{totalChecksCount}
                      </span>
                      <span className="badge badge-ok" style={{ fontSize: 10.5 }}>
                        <ShieldCheck size={10} /> Expo SDK {manifest?.expo_sdk || '58.1.4'}
                      </span>
                    </div>
                  </div>
                  <div style={{ display: 'flex', gap: 7, flexWrap: 'wrap' }}>
                    {pairedPressSlug ? (
                      <>
                        <button className="btn btn-soft btn-sm" disabled={bridgeBusy} onClick={() => void handleInstallBridgeLocal()}>
                          <Plug size={12} />
                          <span>
                            {bridgeBusy
                              ? 'Installing...'
                              : bridgeActive || bridgeFilesPresent
                                ? 'Reinstall / Update Bridge'
                                : 'Install to Local Press'}
                          </span>
                        </button>
                        <button className="btn btn-sm" disabled={bridgeBusy} onClick={() => void handleGenerateBridge()}>
                          <Download size={12} />
                          <span>Bridge.zip</span>
                        </button>
                      </>
): (
                      <button className="btn btn-sm" disabled={bridgeBusy} onClick={() => void handleGenerateBridge()}>
                        <Download size={12} />
                        <span>{bridgeBusy ? 'Generating...': 'Download Bridge.zip'}</span>
                      </button>
)}
                  </div>
                </div>

                <div className="readiness-bar-track" role="progressbar" aria-valuenow={readinessPct} aria-valuemin={0} aria-valuemax={100} aria-label="Launch readiness progress">
                  <div
                    className={`readiness-bar-fill ${readinessPct === 100 ? 'is-ready': ''}`}
                    style={{ width: `${Math.max(4, readinessPct)}%` }}
                  />
                </div>

                {bridgeResult && (
                  <div
                    style={{
                      padding: '8px 10px',
                      borderRadius: 9,
                      background: 'var(--recessed-bg)',
                      border: '1px solid var(--recessed-border)',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'space-between',
                      gap: 8,
                      fontSize: 11
                    }}
                  >
                    <span className="mono" style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {bridgeResult.path} ({(bridgeResult.size_bytes / 1024).toFixed(1)} KB)
                    </span>
                    <button
                      className="btn btn-sm"
                      style={{ height: 24 }}
                      onClick={() =>
                        void desktopAPI
.openFolder(bridgeResult.path.replace(/[\\/][^\\/]+$/, ''))
.catch((err) => notify(err instanceof Error ? err.message: 'Could not open folder'))
                      }
                    >
                      <FolderOpen size={11} />
                      <span>Open</span>
                    </button>
                  </div>
)}
              </div>

              {/* 2. Smart Grouped Pre-Flight Accordion + Deep Links & Calm Optional Capabilities */}
              <div style={{ display: 'grid', gridTemplateColumns: '1.15fr 1fr', gap: 13, alignItems: 'start' }}>
                {/* Left Column: Smart Grouped Pre-Flight Accordion */}
                <div className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 10 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <span className="micro-heading">2026 App Store &amp; Play Store Pre-Flight</span>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                      {compliance && (
                        <span
                          className={`badge ${
                            compliance.overall_status === 'pass'
                              ? 'badge-ok'
: compliance.overall_status === 'warn'
                                ? 'badge-warn'
: 'badge-danger'
                          }`}
                        >
                          {compliance.pass_count}/{compliance.checks.length} Passed
                        </span>
)}
                      <button
                        className="btn btn-ghost btn-icon-sm"
                        style={{ width: 22, height: 22 }}
                        onClick={() => void runComplianceCheck()}
                        disabled={checkingCompliance}
                        title="Re-run 16-point compliance audit"
                        aria-label="Re-run compliance audit"
                      >
                        <RefreshCw size={11} />
                      </button>
                    </div>
                  </div>

                  {/* Store Filter Pills */}
                  <div className="filter-pills-row">
                    <button
                      className={`filter-pill ${complianceFilter === 'all' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('all')}
                    >
                      All ({allChecks.length})
                    </button>
                    <button
                      className={`filter-pill ${complianceFilter === 'apple' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('apple')}
                    >
                      Apple App Store ({appleChecks.length})
                    </button>
                    <button
                      className={`filter-pill ${complianceFilter === 'play' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('play')}
                    >
                      Google Play ({playChecks.length})
                    </button>
                    <button
                      className={`filter-pill ${complianceFilter === 'security' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('security')}
                    >
                      Security &amp; Craft ({securityChecks.length})
                    </button>
                  </div>

                  {/* Group 1: Action Needed (expanded by default with 1-click Fix buttons) */}
                  {actionNeededChecks.length > 0 && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', padding: '0 2px' }}>
                        <span className="micro-heading" style={{ color: 'var(--warn-text)' }}>
                          Action Needed ({actionNeededChecks.length})
                        </span>
                      </div>
                      {actionNeededChecks.map((chk) => {
                        const expanded = Boolean(expandedChecks[chk.id]);
                        return (
                          <div
                            key={chk.id}
                            style={{
                              padding: '9px 10px',
                              borderRadius: 10,
                              background: 'var(--recessed-bg)',
                              border: `1px solid ${chk.status === 'fail' ? 'rgba(220,38,38,0.3)': 'var(--recessed-border)'}`,
                              display: 'flex',
                              flexDirection: 'column',
                              gap: 6
                            }}
                          >
                            <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8 }}>
                              {chk.status === 'fail' ? (
                                <XCircle size={13} color="var(--danger)" style={{ flexShrink: 0, marginTop: 2 }} />
): (
                                <AlertTriangle size={13} color="var(--warn)" style={{ flexShrink: 0, marginTop: 2 }} />
)}
                              <div style={{ minWidth: 0, flex: 1 }}>
                                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                                  <span style={{ fontSize: 12, fontWeight: 600 }}>{chk.label}</span>
                                  <span
                                    className={`badge ${chk.status === 'fail' ? 'badge-danger': 'badge-warn'}`}
                                    style={{ fontSize: 9.5, padding: '1px 6px' }}
                                  >
                                    {chk.status === 'fail' ? 'BLOCK': 'ACTION'}
                                  </span>
                                </div>
                                <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>
                                  {summarizeCheckPlainEnglish(chk)}
                                </div>
                              </div>
                            </div>
                            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, paddingLeft: 21 }}>
                              {renderCheckFixButton(chk)}
                              <button
                                type="button"
                                className="btn btn-ghost btn-sm"
                                style={{ height: 22, fontSize: 10.5, padding: '0 6px' }}
                                onClick={() => toggleExpandedCheck(chk.id)}
                              >
                                {expanded ? <ChevronDown size={11} />: <ChevronRight size={11} />}
                                <span>Details</span>
                              </button>
                            </div>
                            {expanded && (
                              <div
                                style={{
                                  marginLeft: 21,
                                  padding: '7px 9px',
                                  borderRadius: 8,
                                  background: 'var(--glass-bg)',
                                  border: '1px solid var(--glass-border)',
                                  fontSize: 10.5,
                                  color: 'var(--text-muted)',
                                  display: 'flex',
                                  flexDirection: 'column',
                                  gap: 3
                                }}
                              >
                                <div>{chk.detail}</div>
                                {chk.fix_hint && <div style={{ color: 'var(--accent-text)' }}>Tip: {chk.fix_hint}</div>}
                              </div>
)}
                          </div>
);
                      })}
                    </div>
)}

                  {/* Group 2: Pending First Export — collapsed into 1 calm summary card */}
                  {pendingExportChecks.length > 0 && (
                    <div
                      style={{
                        padding: '11px 12px',
                        borderRadius: 11,
                        background: 'var(--recessed-bg)',
                        border: '1px solid var(--recessed-border)',
                        display: 'flex',
                        flexDirection: 'column',
                        gap: 8
                      }}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                        <div style={{ minWidth: 0, flex: 1 }}>
                          <div style={{ fontSize: 12, fontWeight: 600 }}>
                            Pending First Export ({pendingExportChecks.length})
                          </div>
                          <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>
                            {pendingExportChecks.length} store checks verify automatically after your first Expo export.
                          </div>
                        </div>
                        <button
                          type="button"
                          className="btn btn-soft btn-sm"
                          disabled={exporting}
                          onClick={() => void runExport()}
                        >
                          <Package size={11} />
                          <span>{exporting ? 'Exporting...': 'Export & Verify Now'}</span>
                        </button>
                      </div>
                      <button
                        type="button"
                        className="btn btn-ghost btn-sm"
                        style={{ width: 'fit-content', height: 22, padding: '0 4px', fontSize: 10.5 }}
                        aria-expanded={pendingListOpen}
                        onClick={() => setPendingListOpen((v) => !v)}
                      >
                        {pendingListOpen ? <ChevronDown size={11} />: <ChevronRight size={11} />}
                        <span>{pendingListOpen ? 'Hide pending checks': `View ${pendingExportChecks.length} checks`}</span>
                      </button>
                      {pendingListOpen && (
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                          {pendingExportChecks.map((chk) => (
                            <div
                              key={chk.id}
                              style={{
                                padding: '5px 8px',
                                borderRadius: 7,
                                background: 'var(--glass-bg)',
                                border: '1px solid var(--glass-border)',
                                fontSize: 11,
                                color: 'var(--text-muted)',
                                display: 'flex',
                                alignItems: 'center',
                                justifyContent: 'space-between',
                                gap: 6
                              }}
                            >
                              <span style={{ fontWeight: 500, color: 'var(--text)' }}>{chk.label}</span>
                              <span style={{ fontSize: 10 }}>Verifies on export</span>
                            </div>
))}
                        </div>
)}
                    </div>
)}

                  {/* Group 3: Passed — compact single-line green rows (click to expand technical proof) */}
                  {passedChecks.length > 0 && (
                    <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                      <button
                        type="button"
                        className="preflight-group-header"
                        aria-expanded={passedGroupOpen}
                        onClick={() => setPassedGroupOpen((v) => !v)}
                      >
                        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, color: 'var(--ok-text)' }}>
                          <CheckCircle2 size={12} />
                          <span>Passed ({passedChecks.length})</span>
                        </span>
                        {passedGroupOpen ? <ChevronDown size={12} />: <ChevronRight size={12} />}
                      </button>
                      {passedGroupOpen && (
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                          {passedChecks.map((chk) => {
                            const expanded = Boolean(expandedChecks[chk.id]);
                            return (
                              <div
                                key={chk.id}
                                style={{
                                  borderRadius: 8,
                                  background: 'var(--recessed-bg)',
                                  border: '1px solid var(--recessed-border)',
                                  overflow: 'hidden'
                                }}
                              >
                                <button
                                  type="button"
                                  aria-expanded={expanded}
                                  onClick={() => toggleExpandedCheck(chk.id)}
                                  style={{
                                    width: '100%',
                                    padding: '6px 9px',
                                    border: 'none',
                                    background: 'transparent',
                                    color: 'var(--text)',
                                    display: 'flex',
                                    alignItems: 'center',
                                    justifyContent: 'space-between',
                                    gap: 8,
                                    cursor: 'pointer',
                                    textAlign: 'left'
                                  }}
                                >
                                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7, fontSize: 11.5, fontWeight: 500, minWidth: 0 }}>
                                    <CheckCircle2 size={12} color="var(--ok)" style={{ flexShrink: 0 }} />
                                    <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{chk.label}</span>
                                  </span>
                                  {expanded ? <ChevronDown size={11} color="var(--text-soft)" />: <ChevronRight size={11} color="var(--text-soft)" />}
                                </button>
                                {expanded && (
                                  <div style={{ padding: '0 9px 7px 28px', fontSize: 10.5, color: 'var(--text-muted)' }}>
                                    {chk.detail}
                                  </div>
)}
                              </div>
);
                          })}
                        </div>
)}
                    </div>
)}
                </div>

                {/* Right Column: Self-Hosted Deep Links + Calm Optional Capabilities Card */}
                <div style={{ display: 'flex', flexDirection: 'column', gap: 13 }}>
                  {/* Open Site Links in Your App (.well-known) Card */}
                  <div ref={deepLinksRef} className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 9 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                      <span className="micro-heading" style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                        <Link2 size={11} /> Open Site Links in Your App
                      </span>
                      <span style={{ fontSize: 10, color: 'var(--text-soft)' }}>iOS &amp; Android Link Files</span>
                    </div>
                    <div>
                      <label className="field-label" htmlFor="ios-team-id-input">Apple Developer Team ID</label>
                      <input
                        ref={teamIdInputRef}
                        id="ios-team-id-input"
                        className="input mono"
                        maxLength={10}
                        placeholder="10-character Apple Team ID"
                        value={teamIdDraft}
                        aria-invalid={teamIdInvalid}
                        onChange={(e) => {
                          const upper = e.target.value.toUpperCase().slice(0, 10);
                          setTeamIdDraft(upper);
                          if (upper === '' || APPLE_TEAM_ID_RE.test(upper)) {
                            onUpdateProject(
                              { ...project, publish: { ...project.publish, ios_team_id: upper } },
                              'Updated iOS Team ID'
                            );
                          }
                        }}
                      />
                      {teamIdInvalid && (
                        <div className="field-error-hint">
                          Must be your real 10-character uppercase Apple Developer Team ID.
                        </div>
                      )}
                      {teamIdDummy && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Placeholder Team ID detected — replace with your real Apple Developer Team ID before submitting.</span>
                        </div>
                      )}
                    </div>
                    <div>
                      <label className="field-label" htmlFor="android-sha256-debug-input">Android Debug SHA-256</label>
                      <input
                        id="android-sha256-debug-input"
                        className="input mono"
                        maxLength={96}
                        aria-invalid={shaDebugDummy || shaDebugMalformed}
                        placeholder="Paste 64-hex SHA-256 fingerprint from keytool..."
                        value={project.publish.android_sha256_debug || ''}
                        onChange={(e) =>
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, android_sha256_debug: e.target.value } },
                            'Updated Android Debug SHA-256'
                          )
                        }
                      />
                      {shaDebugDummy && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Placeholder SHA-256 pattern detected — paste your real keytool fingerprint.</span>
                        </div>
                      )}
                      {shaDebugMalformed && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Expected 64 hex characters (32 colon-separated hex pairs).</span>
                        </div>
                      )}
                    </div>
                    <div>
                      <label className="field-label" htmlFor="android-sha256-release-input">Android Release SHA-256</label>
                      <input
                        id="android-sha256-release-input"
                        className="input mono"
                        maxLength={96}
                        aria-invalid={shaReleaseDummy || shaReleaseMalformed}
                        placeholder="Paste Google Play App Signing SHA-256..."
                        value={project.publish.android_sha256_release || ''}
                        onChange={(e) =>
                          onUpdateProject(
                            { ...project, publish: { ...project.publish, android_sha256_release: e.target.value } },
                            'Updated Android Release SHA-256'
                          )
                        }
                      />
                      {shaReleaseDummy && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Placeholder SHA-256 pattern detected — paste your real Google Play App Signing fingerprint.</span>
                        </div>
                      )}
                      {shaReleaseMalformed && (
                        <div style={{ fontSize: 11, color: 'var(--warn)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Expected 64 hex characters (32 colon-separated hex pairs).</span>
                        </div>
                      )}
                    </div>
                    <div style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                      Generates <code>.well-known/apple-app-site-association</code> &amp; <code>assetlinks.json</code> so web links open straight in your app.
                    </div>
                  </div>

                  {/* Calm Optional Capabilities Card + Collapsed Package Manifest Disclosure */}
                  <div className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 9 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                      <span className="micro-heading">Optional Capabilities</span>
                      <span className="badge badge-ok" style={{ fontSize: 10 }}>
                        0 Unused Modules
                      </span>
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                      Turn on only what your app uses — disabled modules add 0 bytes.
                    </div>
                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                      {(
                        [
                          { key: 'enable_haptics', label: 'Touch Feedback', sub: 'Subtle button vibrations', pkg: 'expo-haptics' },
                          { key: 'enable_sharing', label: 'Native Share', sub: 'Native OS share sheet', pkg: 'expo-sharing' },
                          { key: 'enable_push', label: 'Push Alerts', sub: 'Order & news alerts', pkg: 'expo-notifications' },
                          { key: 'enable_audio', label: 'Audio Player', sub: 'Podcast & lesson playback', pkg: 'expo-audio' },
                          { key: 'enable_flash_list', label: 'Fast Large Catalogs', sub: 'Smooth 1,000+ item lists', pkg: '@shopify/flash-list' }
                        ] as const
                      ).map((opt) => (
                        <div
                          key={opt.key}
                          style={{
                            padding: '7px 9px',
                            borderRadius: 9,
                            background: 'var(--recessed-bg)',
                            border: '1px solid var(--recessed-border)',
                            display: 'flex',
                            alignItems: 'center',
                            justifyContent: 'space-between',
                            gap: 8
                          }}
                          title={opt.pkg}
                        >
                          <div style={{ minWidth: 0 }}>
                            <div style={{ fontSize: 11.5, fontWeight: 600 }}>{opt.label}</div>
                            <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 1 }}>{opt.sub}</div>
                          </div>
                          <ToggleSwitch
                            checked={Boolean(project.publish[opt.key])}
                            tone="accent"
                            label={opt.label}
                            onChange={(next) => togglePublishFlag(opt.key, next, opt.pkg)}
                          />
                        </div>
                      ))}
                    </div>

                    {project.publish.enable_push && (
                      <div
                        style={{
                          padding: '9px 10px',
                          borderRadius: 9,
                          background: 'var(--recessed-bg)',
                          border: '1px solid var(--recessed-border)',
                          display: 'flex',
                          flexDirection: 'column',
                          gap: 7
                        }}
                      >
                        <div style={{ fontSize: 11, fontWeight: 600 }}>Push Notification Setup (Expo EAS + Android FCM)</div>
                        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                          <div>
                            <label className="field-label" htmlFor="eas-project-id-input" style={{ fontSize: 10 }}>Expo EAS Project ID</label>
                            <input
                              id="eas-project-id-input"
                              className="input mono"
                              style={{ height: 27, fontSize: 11 }}
                              placeholder="UUID from eas init"
                              value={project.publish.eas_project_id || ''}
                              onChange={(e) =>
                                onUpdateProject(
                                  { ...project, publish: { ...project.publish, eas_project_id: e.target.value.trim() } },
                                  'Updated Expo EAS Project ID'
                                )
                              }
                            />
                          </div>
                          <div>
                            <label className="field-label" htmlFor="google-services-json-input" style={{ fontSize: 10 }}>google-services.json Path (optional)</label>
                            <input
                              id="google-services-json-input"
                              className="input mono"
                              style={{ height: 27, fontSize: 11 }}
                              placeholder="./google-services.json"
                              value={project.publish.google_services_json_path || ''}
                              onChange={(e) =>
                                onUpdateProject(
                                  { ...project, publish: { ...project.publish, google_services_json_path: e.target.value.trim() } },
                                  'Updated google-services.json path'
                                )
                              }
                            />
                          </div>
                        </div>
                      </div>
                    )}

                    {/* Collapsed Package Manifest Disclosure */}
                    <div style={{ borderTop: '1px solid var(--glass-border)', paddingTop: 7 }}>
                      <button
                        type="button"
                        className="btn btn-ghost btn-sm"
                        style={{ width: '100%', justifyContent: 'space-between', padding: '0 4px', height: 24, fontSize: 11 }}
                        aria-expanded={manifestOpen}
                        onClick={() => setManifestOpen((v) => !v)}
                      >
                        <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5, fontWeight: 600 }}>
                          {manifestOpen ? <ChevronDown size={12} />: <ChevronRight size={12} />}
                          <span>
                            Package Manifest ({manifest?.total_dependencies ?? manifest?.dependencies?.length ?? 17} included · 0 unused)
                          </span>
                        </span>
                        <span className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                          SDK {manifest?.expo_sdk || '58.1.4'}
                        </span>
                      </button>

                      {manifestOpen && (
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginTop: 8 }}>
                          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                            {(manifest?.dependencies || []).map((m) => (
                              <span key={m.name} className="badge mono" style={{ fontSize: 10 }} title={m.reason}>
                                {m.name}
                              </span>
))}
                          </div>
                          {manifest && manifest.omitted_modules.length > 0 && (
                            <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingTop: 5, borderTop: '1px solid var(--glass-border)' }}>
                              <strong>Omitted (0 bytes):</strong>{' '}
                              {manifest.omitted_modules.map((m) => m.name).join(', ')}
                            </div>
)}
                        </div>
)}
                    </div>
                  </div>
                </div>
              </div>
            </div>
  );
};
