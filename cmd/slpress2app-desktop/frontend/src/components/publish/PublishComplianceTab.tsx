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
  Scale,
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
import { applyDiscoveredLegalPages, countEnabledLegalPolicies } from '../../utils/systemScreens';
import type { PublishTab } from '../PublishStep';

type ComplianceFilter = 'all' | 'apple' | 'play' | 'legal' | 'security';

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

const EXPORT_VERIFIED_CHECK_IDS = new Set([
  'apple_5_1_1_delete_account',
  'apple_privacy_manifest',
  'apple_ios_sdk_floor',
  'play_target_sdk_36',
  'play_16kb_page_size',
  'play_edge_to_edge_large_screens',
  'play_data_safety_csv',
  'offline_resilience',
  'gdpr_consent_gate',
  'zero_embedded_secrets',
  'eaa_wcag_accessibility'
]);

function isPendingExportCheck(chk: ComplianceCheckItem, hasExported: boolean): boolean {
  if (chk.status !== 'warn') return false;
  if (
    /export app first|export & verify now|not verified yet|will be created when you export|will be verified automatically when you export/i.test(
      chk.detail
    )
  ) {
    return true;
  }
  return !hasExported && EXPORT_VERIFIED_CHECK_IDS.has(chk.id);
}

function splitCheckLabel(raw: string): { title: string; policyRef: string } {
  const idx = raw.indexOf('—');
  if (idx > 0) {
    const left = raw.slice(0, idx).trim();
    const right = raw.slice(idx + 1).trim();
    if (right) {
      return { title: right, policyRef: left };
    }
  }
  return { title: raw, policyRef: '' };
}

function summarizeCheckPlainEnglish(chk: ComplianceCheckItem): { title: string; summary: string; policyRef: string } {
  const { title: rawTitle, policyRef } = splitCheckLabel(chk.label);
  const friendlyMap: Record<string, { title: string; summary?: string }> = {
    apple_5_1_1_delete_account: {
      title: 'In-App Account Deletion (Apple Rule)',
      summary: 'A built-in Delete Account screen is included automatically when you export or build your app.'
    },
    play_web_delete_account_url: {
      title: 'Web Account Deletion Link (Google Play Rule)',
      summary: 'Connect your live HTTPS WordPress site with the free Companion Plugin so Google Play sees your web account deletion link.'
    },
    apple_2_1_zero_placeholders: {
      title: 'No Placeholder Content or Broken Links',
      summary: 'Replace any unfinished placeholder text or empty video links before submitting to the stores.'
    },
    apple_4_2_native: {
      title: 'Real Mobile App Experience',
      summary: 'Your app already uses native screens and tabs. Connect your live WordPress site before submitting to Apple.'
    },
    apple_1_2_ugc_moderation: {
      title: 'Comment & Review Reporting',
      summary: 'Connect your WordPress site with the free Companion Plugin so customers can report inappropriate comments or reviews.'
    },
    apple_4_8_sign_in_with_apple: {
      title: 'Customer Sign-In Compliance',
      summary: 'Standard email & password WordPress login is ready — no extra social login setup required.'
    },
    apple_privacy_manifest: {
      title: 'Apple Privacy Disclosure Included',
      summary: 'Apple\'s required privacy disclosure is created automatically when you export or build.'
    },
    apple_ios_sdk_floor: {
      title: 'Latest iPhone Build Settings',
      summary: 'Your iPhone app is configured automatically with Apple\'s latest required build settings.'
    },
    play_target_sdk_36: {
      title: 'Latest Android Store Compatibility',
      summary: 'Your Android app is configured automatically for Google Play\'s latest version requirements.'
    },
    play_16kb_page_size: {
      title: 'Modern Android Memory Compatibility',
      summary: 'Your Android build automatically uses modern native memory settings required by Google Play.'
    },
    play_edge_to_edge_large_screens: {
      title: 'Modern Full-Screen & Tablet Support',
      summary: 'Your app automatically adapts cleanly to modern edge-to-edge phones, foldables, and tablets.'
    },
    play_data_safety_csv: {
      title: 'Google Play Data Safety Summary',
      summary: 'A ready-to-upload Google Play Data Safety summary is created automatically when you export.'
    },
    zero_embedded_secrets: {
      title: 'Private Keys Protected',
      summary: 'Your WordPress passwords and API keys are never bundled inside your mobile app.'
    },
    deep_links_verified: {
      title: 'Website-to-App Links',
      summary: 'Optional: add your Apple Team ID and Android signing fingerprints later so website links open inside your app.'
    },
    offline_resilience: {
      title: 'Offline Mode & Saved Reading',
      summary: 'Built-in offline banner and saved content caching are included automatically when you export or build.'
    },
    native_craft_ai_export: {
      title: 'Store App ID & Clean App Structure',
      summary: 'Replace the default com.sleeklocal.* Store App ID with your own domain (e.g. com.yourstore.app) in 1. App Name & Icon before store upload.'
    },
    legal_privacy_policy: {
      title: 'Privacy Policy Page',
      summary: 'Required by both Apple and Google Play. Sync your WordPress Privacy Policy or edit the built-in policy in Legal Pages.'
    },
    legal_terms_refunds: {
      title: 'Terms & Refund Policy',
      summary: 'Review or sync your Terms of Service and Refund Policy pages so customers can view them inside your app.'
    },
    gdpr_consent_gate: {
      title: 'EU Cookie Consent (GDPR) & California Privacy Opt-Out (CCPA)',
      summary: 'Privacy consent settings are included automatically when you export or build your app.'
    },
    ios_att_consistency: {
      title: 'iPhone Ad Tracking Popup (ATT) & Kids Safety',
      summary: 'Keep iPhone Ad Tracking Popup (ATT) turned OFF unless your app uses cross-app ad tracking (required OFF for Kids apps).'
    },
    eaa_wcag_accessibility: {
      title: 'Accessibility Rules (EU/US)',
      summary: 'Your Accessibility statement and screen-reader support are ready for review.'
    },
    digital_goods_iap_notice: {
      title: 'Store Payment & Digital Goods Guidance',
      summary: 'Physical goods use standard WooCommerce checkout; digital courses or subscriptions should follow Apple and Google Play rules.'
    }
  };

  const mapped = friendlyMap[chk.id];
  const cleanedDetail = chk.detail
    .replace(/\bApp route (?:in )?src\/[A-Za-z0-9_./-]+\b/g, 'Built-in app screen')
    .replace(/\bsrc\/[A-Za-z0-9_./-]+\b/g, 'the generated app')
    .replace(/\bserver_files\/[A-Za-z0-9_./-]+\b/g, 'your website link files')
    .replace(/\bapp\.json\b/g, 'app settings')
    .replace(/\bpackage\.json\b/g, 'app packages')
    .replace(/\bWordPress JWT auth\b/gi, 'WordPress customer login')
    .replace(/\bOfflineBanner\b/g, 'offline notice')
    .replace(/\bOfflineReader\b/g, 'offline reader')
    .replace(/\bSDK 58 files\b/gi, 'app build files')
    .replace(/\s+/g, ' ')
    .trim();

  const summary =
    chk.status !== 'pass' && mapped?.summary && /ITMS-|NSPrivacy|NDK r28|RN 0\.8|AGENTS\.md|TouchableOpacity|Dimensions\.get|\.easignore|AsyncStorage|ConsentGate/i.test(cleanedDetail)
      ? mapped.summary
      : cleanedDetail.length > 260
        ? cleanedDetail.slice(0, 257) + '...'
        : cleanedDetail;

  return {
    title: mapped?.title || rawTitle,
    summary,
    policyRef
  };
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
  onOpenLegalDesigner?: () => void;
  onOpenDesignBlock?: (screenId?: string, blockId?: string) => void;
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
  onOpenLegalDesigner,
  onOpenDesignBlock,
  onRunExport,
  onRunComplianceCheck,
  onGenerateBridge,
  onInstallBridgeLocal,
  notify
}) => {
  const [complianceFilter, setComplianceFilter] = useState<ComplianceFilter>('all');
  const [manifestOpen, setManifestOpen] = useState(false);
  const [pushAdvancedOpen, setPushAdvancedOpen] = useState(false);
  const [pendingListOpen, setPendingListOpen] = useState(false);
  const [passedGroupOpen, setPassedGroupOpen] = useState(false);
  const [deepLinksOpen, setDeepLinksOpen] = useState(false);
  const [expandedChecks, setExpandedChecks] = useState<Record<string, boolean>>({});
  const [teamIdDraft, setTeamIdDraft] = useState(project.publish.ios_team_id || '');
  const [discoveringLegal, setDiscoveringLegal] = useState(false);
  const deepLinksRef = useRef<HTMLDivElement | null>(null);
  const legalControlsRef = useRef<HTMLDivElement | null>(null);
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

  const hasExported = Boolean(exportResult?.output_dir || project.publish.last_exported_at);
  const manifest = exportResult?.manifest || compliance?.manifest;
  const allChecks = compliance?.checks || [];
  const appleChecks = allChecks.filter((c) => c.category === 'apple');
  const playChecks = allChecks.filter((c) => c.category === 'play');
  const legalChecks = allChecks.filter((c) => c.category === 'legal');
  const securityChecks = allChecks.filter((c) => c.category === 'security');
  const visibleChecks =
    complianceFilter === 'all'
      ? allChecks
: allChecks.filter((c) => c.category === complianceFilter);

  const actionNeededChecks = visibleChecks.filter(
    (c) => c.status === 'fail' || (c.status === 'warn' && !isPendingExportCheck(c, hasExported))
);
  const pendingExportChecks = visibleChecks.filter((c) => isPendingExportCheck(c, hasExported));
  const passedChecks = visibleChecks.filter((c) => c.status === 'pass');

  const totalChecksCount = allChecks.length || 22;
  const passCount = compliance?.pass_count ?? 0;
  const allActionCount = allChecks.filter((c) => c.status === 'fail' || (c.status === 'warn' && !isPendingExportCheck(c, hasExported))).length;
  const allOptionalCount = allChecks.filter((c) => isPendingExportCheck(c, hasExported)).length;
  const builtInReadyCount = Math.min(totalChecksCount, passCount);
  const readinessPct = compliance ? Math.min(100, Math.round((builtInReadyCount / Math.max(1, totalChecksCount)) * 100)) : 0;
  const isDeepLinksExpanded =
    deepLinksOpen || teamIdInvalid || teamIdDummy || shaDebugDummy || shaDebugMalformed || shaReleaseDummy || shaReleaseMalformed;

  const deepLinksTimerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (deepLinksTimerRef.current !== null) window.clearTimeout(deepLinksTimerRef.current);
    };
  }, []);

  const focusDeepLinksCard = () => {
    setDeepLinksOpen(true);
    if (deepLinksTimerRef.current !== null) window.clearTimeout(deepLinksTimerRef.current);
    deepLinksTimerRef.current = window.setTimeout(() => {
      deepLinksTimerRef.current = null;
      deepLinksRef.current?.scrollIntoView({ behavior: 'smooth', block: 'center' });
      teamIdInputRef.current?.focus();
    }, 120);
  };

  const focusLegalControlsCard = () => {
    legalControlsRef.current?.scrollIntoView({ behavior: 'smooth', block: 'center' });
  };

  const handleAutoDetectLegal = async () => {
    const wpUrl = (project.source.wp_url || '').trim();
    if (!wpUrl) {
      notify('Connect a WordPress URL in 1. Connect to auto-detect live legal pages.');
      return;
    }
    setDiscoveringLegal(true);
    try {
      const res = await desktopAPI.discoverWordPressLegalPages(wpUrl);
      const { updated, matchedCount } = applyDiscoveredLegalPages(project, res);
      if (matchedCount > 0) {
        onUpdateProject(updated, `Synced ${matchedCount} WordPress legal page${matchedCount === 1 ? '' : 's'}`);
        notify(`Auto-detected ${matchedCount} live WordPress legal page${matchedCount === 1 ? '' : 's'}.`);
      } else {
        notify(`Checked ${res.total_pages} WordPress pages — no Privacy Policy or Terms pages were found automatically.`);
      }
    } catch (err) {
      notify(err instanceof Error ? err.message : 'Could not scan WordPress legal pages.');
    } finally {
      setDiscoveringLegal(false);
    }
  };

  const renderCheckFixButton = (chk: ComplianceCheckItem) => {
    const sig = `${chk.id} ${chk.label} ${chk.detail} ${chk.fix_hint || ''}`;
    if (chk.id === 'apple_2_1_zero_placeholders' && (chk.status === 'fail' || chk.screen_id || chk.block_id)) {
      if (onOpenDesignBlock) {
        return (
          <button
            type="button"
            className="btn btn-soft btn-sm"
            style={{ height: 24, fontSize: 10.5 }}
            onClick={() => onOpenDesignBlock(chk.screen_id, chk.block_id)}
          >
            <span>Fix in Design</span>
            <ArrowRight size={10} />
          </button>
        );
      }
    }
    if (chk.id === 'apple_1_2_ugc_moderation' && !bridgeActive && !isPendingExportCheck(chk, hasExported)) {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={onGoConnect}>
          <Plug size={10} />
          <span>Go to 1. Connect</span>
          <ArrowRight size={10} />
        </button>
      );
    }
    if (chk.id === 'legal_privacy_policy' || chk.id === 'legal_terms_refunds' || chk.id === 'eaa_wcag_accessibility') {
      if (onOpenLegalDesigner) {
        return (
          <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={onOpenLegalDesigner}>
            <Scale size={10} />
            <span>Edit Legal Pages</span>
          </button>
        );
      }
    }
    if (chk.id === 'gdpr_consent_gate' || chk.id === 'ios_att_consistency') {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={focusLegalControlsCard}>
          <ShieldCheck size={10} />
          <span>Privacy Controls</span>
        </button>
      );
    }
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
          <span>Set Up Website Links</span>
        </button>
);
    }
    if (/bundle|icon|splash|identity/i.test(chk.id + ' ' + chk.label)) {
      return (
        <button type="button" className="btn btn-soft btn-sm" style={{ height: 24, fontSize: 10.5 }} onClick={() => setTab('identity')}>
          <Smartphone size={10} />
          <span>Edit App Address</span>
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
        <span>{exporting ? 'Checking...': 'Export & Verify'}</span>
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
      | 'enable_flash_list'
      | 'enable_gdpr_consent'
      | 'enable_ccpa_opt_out'
      | 'enable_dpdp_notice'
      | 'enable_cross_app_tracking',
    next: boolean,
    label: string
  ) => {
    onUpdateProject(
      {...project, publish: {...project.publish, [key]: next } },
      `${next ? 'Enabled': 'Disabled'} ${label}`
);
  };

  const enabledLegalCount = countEnabledLegalPolicies(project);
  const audienceRating = (project.publish.audience_age_rating || 'general_13') as 'general_13' | 'restricted_18' | 'family_kids';
  const coppaTrackingConflict = audienceRating === 'family_kids' && Boolean(project.publish.enable_cross_app_tracking);

  return (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 13 }}>
              {/* 1. Encouraging Launch Readiness Summary */}
              <div className="glass-panel" style={{ padding: '14px 16px', display: 'flex', flexDirection: 'column', gap: 10 }}>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 10, flexWrap: 'wrap' }}>
                  <div>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                      <span style={{ fontWeight: 700, fontSize: 14 }}>App Store &amp; Google Play Readiness</span>
                      <span className="badge badge-ok" style={{ fontSize: 10.5 }}>
                        <ShieldCheck size={10} /> {builtInReadyCount} / {totalChecksCount} Built-In &amp; Ready
                      </span>
                      {allActionCount > 0 && (
                        <span className="badge badge-warn" style={{ fontSize: 10.5 }}>
                          {allActionCount} to review before store upload
                        </span>
                      )}
                    </div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 3 }}>
                      You can test an Android App File (<code>.apk</code>) anytime in <strong>2. Build &amp; Download</strong>. Complete the remaining items before submitting publicly to Google Play or Apple App Store.
                    </div>
                  </div>
                  <div style={{ display: 'flex', gap: 7, flexWrap: 'wrap' }}>
                    {(project.source.mode === 'sample' || !(project.source.wp_url || '').trim()) && (
                      <button className="btn btn-soft btn-sm" onClick={onGoConnect}>
                        <Plug size={12} />
                        <span>Connect WordPress Site</span>
                      </button>
                    )}
                    <button className="btn btn-sm" onClick={() => setTab('ios')}>
                      <Download size={12} />
                      <span>WordPress Plugin Guide</span>
                    </button>
                  </div>
                </div>

                <div className="readiness-bar-track" role="progressbar" aria-valuenow={readinessPct} aria-valuemin={0} aria-valuemax={100} aria-label="Launch readiness progress">
                  <div
                    className={`readiness-bar-fill ${allActionCount === 0 ? 'is-ready' : ''}`}
                    style={{ width: `${Math.max(8, readinessPct)}%` }}
                  />
                </div>

                {/* Friendly 3-Count Summary */}
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, minmax(0, 1fr))', gap: 8 }}>
                  <div className="bento-subtile" style={{ padding: '8px 11px', gap: 2 }}>
                    <span style={{ fontSize: 10.5, fontWeight: 600, color: 'var(--ok-text)' }}>Built-In &amp; Ready</span>
                    <div style={{ display: 'flex', alignItems: 'baseline', gap: 6 }}>
                      <span style={{ fontSize: 18, fontWeight: 700, color: 'var(--text)' }}>
                        {compliance ? builtInReadyCount : '…'}
                      </span>
                      <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                        {!compliance
                          ? 'checking readiness…'
                          : allOptionalCount > 0
                            ? `verified · ${allOptionalCount} pending export`
                            : 'verified & ready'}
                      </span>
                    </div>
                  </div>
                  <div className="bento-subtile" style={{ padding: '8px 11px', gap: 2 }}>
                    <span style={{ fontSize: 10.5, fontWeight: 600, color: allActionCount > 0 ? 'var(--warn-text)' : 'var(--ok-text)' }}>
                      Before Store Upload
                    </span>
                    <div style={{ display: 'flex', alignItems: 'baseline', gap: 6 }}>
                      <span style={{ fontSize: 18, fontWeight: 700, color: 'var(--text)' }}>
                        {compliance ? allActionCount : '…'}
                      </span>
                      <span style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                        {!compliance
                          ? 'running checklist…'
                          : allActionCount === 0
                            ? allOptionalCount > 0
                              ? 'export to verify all'
                              : 'ready to publish!'
                            : 'quick items to review'}
                      </span>
                    </div>
                  </div>
                  <div className="bento-subtile" style={{ padding: '8px 11px', gap: 2 }}>
                    <span style={{ fontSize: 10.5, fontWeight: 600, color: 'var(--text-muted)' }}>WordPress Companion Plugin</span>
                    <div style={{ display: 'flex', alignItems: 'baseline', gap: 6 }}>
                      <span style={{ fontSize: 13.5, fontWeight: 700, color: bridgeActive ? 'var(--ok-text)' : 'var(--text)' }}>
                        {bridgeActive ? `Active v${project.source.bridge_version || '1.0.0'}` : bridgeFilesPresent ? 'Activate in WordPress Admin' : 'Optional for Test'}
                      </span>
                    </div>
                  </div>
                </div>
              </div>

              {/* 2. Smart Grouped Pre-Flight Accordion + Deep Links & Calm Optional Capabilities */}
              <div style={{ display: 'grid', gridTemplateColumns: '1.15fr 1fr', gap: 13, alignItems: 'start' }}>
                {/* Left Column: Smart Grouped Pre-Flight Accordion */}
                <div className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 10 }}>
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <span className="micro-heading">App Store &amp; Google Play Checklist</span>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                      {compliance && (
                        <span className={`badge ${allActionCount === 0 && allOptionalCount === 0 ? 'badge-ok' : 'badge-accent'}`}>
                          {builtInReadyCount}/{compliance.checks.length} Verified
                        </span>
)}
                      <button
                        className="btn btn-ghost btn-icon-sm"
                        style={{ width: 22, height: 22 }}
                        onClick={() => void runComplianceCheck()}
                        disabled={checkingCompliance}
                        title="Re-run Store Readiness Check"
                        aria-label="Re-run Store Readiness Check"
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
                      className={`filter-pill ${complianceFilter === 'legal' ? 'active': ''}`}
                      onClick={() => setComplianceFilter('legal')}
                    >
                      Global &amp; Legal ({legalChecks.length})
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
                          Review Before Submitting to Stores ({actionNeededChecks.length})
                        </span>
                      </div>
                      {actionNeededChecks.map((chk) => {
                        const expanded = Boolean(expandedChecks[chk.id]);
                        const { title, summary, policyRef } = summarizeCheckPlainEnglish(chk);
                        return (
                          <div
                            key={chk.id}
                            style={{
                              padding: '9px 10px',
                              borderRadius: 10,
                              background: 'var(--recessed-bg)',
                              border: `1px solid ${chk.status === 'fail' ? 'rgba(220,38,38,0.28)' : 'var(--recessed-border)'}`,
                              display: 'flex',
                              flexDirection: 'column',
                              gap: 6
                            }}
                          >
                            <div style={{ display: 'flex', alignItems: 'flex-start', gap: 8 }}>
                              {chk.status === 'fail' ? (
                                <XCircle size={13} color="var(--danger)" style={{ flexShrink: 0, marginTop: 2 }} />
                              ) : !hasExported ? (
                                <ShieldCheck size={13} color="var(--text-muted)" style={{ flexShrink: 0, marginTop: 2 }} />
                              ) : (
                                <AlertTriangle size={13} color="var(--warn)" style={{ flexShrink: 0, marginTop: 2 }} />
                              )}
                              <div style={{ minWidth: 0, flex: 1 }}>
                                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                                  <span style={{ fontSize: 12, fontWeight: 600 }}>{title}</span>
                                  <span
                                    className={`badge ${
                                      chk.status === 'fail'
                                        ? 'badge-danger'
                                        : !hasExported
                                          ? ''
                                          : 'badge-warn'
                                    }`}
                                    style={{ fontSize: 9.5, padding: '1px 6px' }}
                                  >
                                    {chk.status === 'fail'
                                      ? 'Store Required'
                                      : !hasExported
                                        ? 'Ready on Export'
                                        : 'Before Publish'}
                                  </span>
                                </div>
                                <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2, lineHeight: 1.45 }}>
                                  {summary}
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
                                {expanded ? <ChevronDown size={11} /> : <ChevronRight size={11} />}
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
                                {policyRef && (
                                  <div className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                                    Store Rule: {policyRef}
                                  </div>
                                )}
                                <div>{chk.detail}</div>
                                {chk.fix_hint && <div style={{ color: 'var(--accent-text)' }}>Tip: {chk.fix_hint}</div>}
                                {chk.technical_detail && (
                                  <div className="mono" style={{ fontSize: 9.8, color: 'var(--text-soft)', marginTop: 2, paddingTop: 4, borderTop: '1px solid var(--glass-border)' }}>
                                    Technical Reference: {chk.technical_detail}
                                  </div>
                                )}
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
                            Built-In Store Protections ({pendingExportChecks.length})
                          </div>
                          <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>
                            {pendingExportChecks.length} Apple &amp; Google Play rules are handled automatically by Press2App when you build or export.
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
                          {pendingExportChecks.map((chk) => {
                            const { title } = summarizeCheckPlainEnglish(chk);
                            return (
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
                                <span style={{ fontWeight: 500, color: 'var(--text)' }}>{title}</span>
                                <span className="badge" style={{ fontSize: 9.5, padding: '1px 6px' }}>Ready on Export</span>
                              </div>
                            );
                          })}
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
                            const { title, summary, policyRef } = summarizeCheckPlainEnglish(chk);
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
                                    <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{title}</span>
                                  </span>
                                  {expanded ? <ChevronDown size={11} color="var(--text-soft)" /> : <ChevronRight size={11} color="var(--text-soft)" />}
                                </button>
                                {expanded && (
                                  <div style={{ padding: '0 9px 7px 28px', fontSize: 10.5, color: 'var(--text-muted)', display: 'flex', flexDirection: 'column', gap: 3 }}>
                                    {policyRef && (
                                      <div className="mono" style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                                        Store Rule: {policyRef}
                                      </div>
                                    )}
                                    <div>{summary}</div>
                                    {chk.technical_detail && (
                                      <div className="mono" style={{ fontSize: 9.8, color: 'var(--text-soft)', paddingTop: 3, borderTop: '1px solid var(--glass-border)' }}>
                                        Technical Reference: {chk.technical_detail}
                                      </div>
                                    )}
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

                {/* Right Column: Legal & Global Privacy + Deep Links + Optional Capabilities */}
                <div style={{ display: 'flex', flexDirection: 'column', gap: 13 }}>
                  {/* Global Privacy, Legal Pages & Regulatory Runtime Controls */}
                  <div ref={legalControlsRef} className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 10 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' }}>
                      <span className="micro-heading" style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                        <Scale size={11} /> Privacy &amp; Legal Pages
                      </span>
                      <span className="badge badge-ok" style={{ fontSize: 10 }}>
                        {enabledLegalCount} Legal Pages Active
                      </span>
                    </div>

                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 7, flexWrap: 'wrap' }}>
                      <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                        Sync Privacy Policy &amp; Terms from WordPress or edit built-in templates.
                      </span>
                      <div style={{ display: 'flex', gap: 6 }}>
                        {project.source.wp_url && (
                          <button
                            type="button"
                            className="btn btn-sm"
                            style={{ height: 25, fontSize: 10.5 }}
                            disabled={discoveringLegal}
                            onClick={() => void handleAutoDetectLegal()}
                          >
                            <RefreshCw size={10} />
                            <span>{discoveringLegal ? 'Scanning...' : 'Sync from WordPress'}</span>
                          </button>
                        )}
                        {onOpenLegalDesigner && (
                          <button
                            type="button"
                            className="btn btn-soft btn-sm"
                            style={{ height: 25, fontSize: 10.5 }}
                            onClick={onOpenLegalDesigner}
                          >
                            <span>Edit Legal Pages</span>
                            <ArrowRight size={10} />
                          </button>
                        )}
                      </div>
                    </div>

                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                      {(
                        [
                          { key: 'enable_gdpr_consent', label: 'EU Cookie Consent (GDPR)', sub: 'Asks EU & UK visitors first' },
                          { key: 'enable_ccpa_opt_out', label: 'California Privacy Opt-Out (CCPA)', sub: 'Adds Do Not Sell switch' },
                          { key: 'enable_dpdp_notice', label: 'India Privacy Notice (DPDP)', sub: 'Signup notice & contact' },
                          { key: 'enable_cross_app_tracking', label: 'iPhone Ad Tracking Popup (ATT)', sub: 'Keep OFF unless using ads' }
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
                        >
                          <div style={{ minWidth: 0 }}>
                            <div style={{ fontSize: 11.5, fontWeight: 600 }}>{opt.label}</div>
                            <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 1 }}>{opt.sub}</div>
                          </div>
                          <ToggleSwitch
                            checked={Boolean(project.publish[opt.key])}
                            tone="accent"
                            label={opt.label}
                            onChange={(next) => togglePublishFlag(opt.key, next, opt.label)}
                          />
                        </div>
                      ))}
                    </div>

                    <div>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 5 }}>
                        <span className="field-label" style={{ marginBottom: 0 }}>App Audience &amp; Age Rating</span>
                        <span style={{ fontSize: 10, color: 'var(--text-soft)' }}>
                          {audienceRating === 'restricted_18'
                            ? 'Adds 18+ age check'
                            : audienceRating === 'family_kids'
                              ? 'Disables all ad tracking'
                              : 'Standard'}
                        </span>
                      </div>
                      <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                        {(
                          [
                            { id: 'general_13', label: 'General 13+' },
                            { id: 'restricted_18', label: '18+ Restricted' },
                            { id: 'family_kids', label: 'Family & Kids' }
                          ] as const
                        ).map((aud) => (
                          <button
                            key={aud.id}
                            type="button"
                            className={audienceRating === aud.id ? 'active' : ''}
                            style={{ fontSize: 10.5 }}
                            onClick={() =>
                              onUpdateProject(
                                { ...project, publish: { ...project.publish, audience_age_rating: aud.id } },
                                `Set target audience to ${aud.label}`
                              )
                            }
                          >
                            {aud.label}
                          </button>
                        ))}
                      </div>
                      {coppaTrackingConflict && (
                        <div style={{ fontSize: 10.5, color: 'var(--danger)', marginTop: 6, display: 'flex', alignItems: 'center', gap: 5 }}>
                          <AlertTriangle size={12} style={{ flexShrink: 0 }} />
                          <span>Kids app rule: Turn OFF iPhone Ad Tracking Popup (ATT) for Family &amp; Kids apps.</span>
                        </div>
                      )}
                    </div>
                  </div>

                  {/* Extra App Features (Keep App Lightweight) */}
                  <div className="glass-panel" style={{ padding: 15, display: 'flex', flexDirection: 'column', gap: 9 }}>
                    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                      <span className="micro-heading">Extra App Features</span>
                      <span className="badge badge-ok" style={{ fontSize: 10 }}>
                        Zero Bloat
                      </span>
                    </div>
                    <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>
                      Turn on only what your app uses — disabled features add zero size to your app.
                    </div>
                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                      {(
                        [
                          { key: 'enable_haptics', label: 'Touch Feedback', sub: 'Subtle button vibrations' },
                          { key: 'enable_sharing', label: 'Share Sheet', sub: 'Share products & posts with friends' },
                          { key: 'enable_push', label: 'Push Alerts', sub: 'Order & news alerts' },
                          { key: 'enable_audio', label: 'Audio Player', sub: 'Podcast & lesson playback' },
                          { key: 'enable_flash_list', label: 'Fast Large Catalogs', sub: 'Smooth 1,000+ item lists' }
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
                          title={opt.sub}
                        >
                          <div style={{ minWidth: 0 }}>
                            <div style={{ fontSize: 11.5, fontWeight: 600 }}>{opt.label}</div>
                            <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 1 }}>{opt.sub}</div>
                          </div>
                          <ToggleSwitch
                            checked={Boolean(project.publish[opt.key])}
                            tone="accent"
                            label={opt.label}
                            onChange={(next) => togglePublishFlag(opt.key, next, opt.label)}
                          />
                        </div>
                      ))}
                    </div>

                    {project.publish.enable_push && (
                      <div className="inspector-accordion">
                        <button
                          type="button"
                          className="inspector-accordion-trigger"
                          style={{ padding: '7px 10px', fontSize: 11, fontWeight: 600 }}
                          aria-expanded={pushAdvancedOpen}
                          onClick={() => setPushAdvancedOpen((v) => !v)}
                        >
                          <span>Advanced Push Notification Settings (Optional)</span>
                          {pushAdvancedOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
                        </button>
                        {pushAdvancedOpen && (
                          <div className="inspector-accordion-body" style={{ padding: '8px 10px', gap: 7 }}>
                            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 7 }}>
                              <div>
                                <label className="field-label" htmlFor="eas-project-id-input" style={{ fontSize: 10 }}>Expo EAS Project ID</label>
                                <input
                                  id="eas-project-id-input"
                                  className="input mono"
                                  style={{ height: 27, fontSize: 11 }}
                                  placeholder="Optional — filled automatically by Cloud Build"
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
                      </div>
                    )}

                    {/* Collapsed Included App Modules Disclosure */}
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
                            Advanced: Included App Modules ({manifest?.total_dependencies ?? manifest?.dependencies?.length ?? 22} lightweight modules)
                          </span>
                        </span>
                      </button>

                      {manifestOpen && (
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginTop: 8 }}>
                          <div style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>
                            Expo SDK {manifest?.expo_sdk || '58.1.4'} · Only modules used by your enabled features are included.
                          </div>
                          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 4 }}>
                            {(manifest?.dependencies || []).map((m) => (
                              <span key={m.name} className="badge mono" style={{ fontSize: 10 }} title={m.reason}>
                                {m.name}
                              </span>
))}
                          </div>
                          {manifest && manifest.omitted_modules.length > 0 && (
                            <div style={{ fontSize: 10.5, color: 'var(--text-soft)', paddingTop: 5, borderTop: '1px solid var(--glass-border)' }}>
                              <strong>Skipped (not needed):</strong>{' '}
                              {manifest.omitted_modules.map((m) => m.name).join(', ')}
                            </div>
)}
                        </div>
)}
                    </div>
                  </div>

                  {/* Collapsed Advanced Card: Open Website Links in Your App (Deep Links) */}
                  <div ref={deepLinksRef} className="glass-panel" style={{ padding: 0, overflow: 'hidden' }}>
                    <button
                      type="button"
                      className="inspector-accordion-trigger"
                      style={{ width: '100%', padding: '12px 15px', fontSize: 12, fontWeight: 600 }}
                      aria-expanded={isDeepLinksExpanded}
                      onClick={() => setDeepLinksOpen((v) => !v)}
                    >
                      <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7 }}>
                        <Link2 size={13} color="var(--text-muted)" />
                        <span>Advanced: Open Website Links in App (Optional)</span>
                      </span>
                      {isDeepLinksExpanded ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                    </button>

                    {isDeepLinksExpanded && (
                      <div style={{ padding: '0 15px 15px', display: 'flex', flexDirection: 'column', gap: 9 }}>
                        <div style={{ fontSize: 11, color: 'var(--text-muted)', lineHeight: 1.45 }}>
                          Optional: add these store IDs later if you want tapping a link to your website to automatically open inside your mobile app.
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
                          <label className="field-label" htmlFor="android-sha256-debug-input">Android Test Signing Code (SHA-256)</label>
                          <input
                            id="android-sha256-debug-input"
                            className="input mono"
                            maxLength={96}
                            aria-invalid={shaDebugDummy || shaDebugMalformed}
                            placeholder="Optional Android signing code (SHA-256)..."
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
                              <span>Placeholder SHA-256 pattern detected — paste your real signing fingerprint.</span>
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
                          <label className="field-label" htmlFor="android-sha256-release-input">Android Store Signing Code (Google Play SHA-256)</label>
                          <input
                            id="android-sha256-release-input"
                            className="input mono"
                            maxLength={96}
                            aria-invalid={shaReleaseDummy || shaReleaseMalformed}
                            placeholder="Optional signing code from Google Play Console..."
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
                      </div>
                    )}
                  </div>
                </div>
              </div>
            </div>
  );
};
