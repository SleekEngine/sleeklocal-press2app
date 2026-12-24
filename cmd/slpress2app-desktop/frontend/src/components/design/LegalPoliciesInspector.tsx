import React, { useEffect, useRef, useState } from 'react';
import { ChevronDown, ChevronRight, Globe, RefreshCw, ShieldCheck } from 'lucide-react';
import type { AppProject, LegalPolicyKey } from '../../types';
import { desktopAPI } from '../../api/bridge';
import {
  applyDiscoveredLegalPages,
  normalizeSystemScreens,
  type NormalizedLegalPolicy
} from '../../utils/systemScreens';
import { ToggleSwitch } from '../StudioControls';

export interface LegalPoliciesInspectorProps {
  project: AppProject;
  activePolicyKey?: LegalPolicyKey;
  onSelectPolicyKey?: (key: LegalPolicyKey) => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
}

const POLICY_TABS: Array<{ key: LegalPolicyKey; short: string; mandatory?: boolean; hint: string }> = [
  { key: 'privacy', short: 'Privacy', mandatory: true, hint: 'Mandatory for all iPhone & Android apps' },
  { key: 'terms', short: 'Terms', hint: 'Required for accounts, stores & user posts' },
  { key: 'refunds', short: 'Refunds', hint: 'Returns, cancellations & purchase rules' },
  { key: 'shipping', short: 'Shipping', hint: 'Optional for stores shipping physical goods' },
  { key: 'accessibility', short: 'Accessibility', hint: 'Accessibility Rules (EU/US)' },
  { key: 'imprint', short: 'Business Info', hint: 'Business Details (EU Imprint)' }
];

export const LegalPoliciesInspector: React.FC<LegalPoliciesInspectorProps> = ({
  project,
  activePolicyKey,
  onSelectPolicyKey,
  onUpdateProject
}) => {
  const sys = normalizeSystemScreens(project);
  const [localActiveKey, setLocalActiveKey] = useState<LegalPolicyKey>('privacy');
  const activeKey = activePolicyKey ?? localActiveKey;
  const setActiveKey = (next: LegalPolicyKey) => {
    setLocalActiveKey(next);
    onSelectPolicyKey?.(next);
  };
  const [orgOpen, setOrgOpen] = useState(false);
  const [discovering, setDiscovering] = useState(false);
  const [fetchingPreview, setFetchingPreview] = useState(false);
  const [syncStatus, setSyncStatus] = useState('');
  const scrollTimerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (scrollTimerRef.current !== null) window.clearTimeout(scrollTimerRef.current);
    };
  }, []);

  const policy = sys.legal[activeKey];
  const tabMeta = POLICY_TABS.find((t) => t.key === activeKey) || POLICY_TABS[0];
  const wpUrl = (project.source.wp_url || '').trim();

  const patchLegal = (
    updater: (cur: typeof sys.legal) => typeof sys.legal,
    label: string
  ) => {
    const nextLegal = updater({
      ...sys.legal,
      privacy: { ...sys.legal.privacy },
      terms: { ...sys.legal.terms },
      refunds: { ...sys.legal.refunds },
      shipping: { ...sys.legal.shipping },
      accessibility: { ...sys.legal.accessibility },
      imprint: { ...sys.legal.imprint }
    });
    onUpdateProject(
      {
        ...project,
        system_screens: {
          ...sys,
          legal: nextLegal
        }
      },
      label
    );
  };

  const patchPolicy = (patch: Partial<NormalizedLegalPolicy>, label: string) => {
    patchLegal(
      (cur) => ({
        ...cur,
        [activeKey]: {
          ...cur[activeKey],
          ...patch,
          enabled: activeKey === 'privacy' ? true : (patch.enabled ?? cur[activeKey].enabled)
        }
      }),
      label
    );
  };

  const handleAutoDetectWP = async () => {
    if (!wpUrl) {
      setSyncStatus('Connect a WordPress URL in 1. Connect to auto-detect live legal pages.');
      return;
    }
    setDiscovering(true);
    setSyncStatus('');
    try {
      const res = await desktopAPI.discoverWordPressLegalPages(wpUrl);
      const { updated, matchedCount } = applyDiscoveredLegalPages(project, res);
      if (matchedCount > 0) {
        onUpdateProject(updated, `Synced ${matchedCount} WordPress legal page${matchedCount === 1 ? '' : 's'}`);
        setSyncStatus(`Detected ${matchedCount} live WordPress legal page${matchedCount === 1 ? '' : 's'} out of ${res.total_pages} pages.`);
      } else {
        setSyncStatus(`Checked ${res.total_pages} WordPress pages — no Privacy Policy or Terms pages were found automatically. Enter a WordPress page slug below or edit the built-in draft.`);
      }
    } catch (err) {
      setSyncStatus(err instanceof Error ? err.message : 'Could not scan WordPress pages.');
    } finally {
      setDiscovering(false);
    }
  };

  const handleFetchLivePreview = async () => {
    if (!wpUrl) {
      setSyncStatus('Connect a WordPress URL in 1. Connect to preview live page text.');
      return;
    }
    const slug = (policy.wp_slug || activeKey).trim();
    setFetchingPreview(true);
    setSyncStatus('');
    try {
      const res = await desktopAPI.fetchWordPressLegalPagePreview(wpUrl, slug, policy.wp_page_id || 0);
      patchPolicy(
        {
          wp_page_id: res.page_id || policy.wp_page_id,
          wp_slug: res.slug || policy.wp_slug,
          title: res.title || policy.title,
          public_url: res.url && /^https:\/\//i.test(res.url) ? res.url : policy.public_url,
          body: res.body_text || policy.body
        },
        `Loaded live WordPress preview for ${policy.title}`
      );
      setSyncStatus(`Loaded live text from "${res.title || slug}" into the Studio preview & offline fallback.`);
    } catch (err) {
      setSyncStatus(err instanceof Error ? err.message : 'Could not fetch live WordPress page text.');
    } finally {
      setFetchingPreview(false);
    }
  };

  return (
    <>
      <div className="inspector-section">
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
          <span className="micro-heading">Legal &amp; Policy Pages</span>
          <button
            type="button"
            className="btn btn-soft btn-sm"
            style={{ height: 22, padding: '0 7px', fontSize: 10.5 }}
            disabled={discovering || !wpUrl}
            title={wpUrl ? 'Automatically find legal pages on your WordPress site' : 'Connect a WordPress site first'}
            onClick={() => void handleAutoDetectWP()}
          >
            <RefreshCw size={10} />
            <span>{discovering ? 'Scanning...' : 'Find WordPress Pages'}</span>
          </button>
        </div>

        {syncStatus && (
          <div
            style={{
              fontSize: 10.5,
              lineHeight: 1.4,
              padding: '6px 8px',
              borderRadius: 8,
              background: 'var(--recessed-bg)',
              border: '1px solid var(--recessed-border)',
              color: 'var(--text-muted)'
            }}
          >
            {syncStatus}
          </div>
        )}

        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 4 }}>
          {POLICY_TABS.map((tab) => {
            const item = sys.legal[tab.key];
            const isActive = activeKey === tab.key;
            return (
              <button
                key={tab.key}
                type="button"
                className={`filter-pill ${isActive ? 'active' : ''}`}
                style={{
                  height: 26,
                  padding: '0 6px',
                  fontSize: 10.5,
                  justifyContent: 'center',
                  gap: 4
                }}
                onClick={() => setActiveKey(tab.key)}
              >
                <span
                  style={{
                    width: 5,
                    height: 5,
                    borderRadius: 999,
                    background: item.enabled ? 'var(--ok)' : 'var(--text-soft)',
                    opacity: item.enabled ? 1 : 0.45
                  }}
                />
                <span>{tab.short}</span>
              </button>
            );
          })}
        </div>
      </div>

      <div className="inspector-section">
        <div className="switch-row">
          <div>
            <div style={{ fontSize: 12, fontWeight: 600 }}>{policy.title}</div>
            <div style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>{tabMeta.hint}</div>
          </div>
          {tabMeta.mandatory ? (
            <span className="badge badge-ok" style={{ fontSize: 9.5 }}>
              Mandatory
            </span>
          ) : (
            <ToggleSwitch
              checked={policy.enabled}
              tone="accent"
              label={`Enable ${policy.title}`}
              onChange={(next) => patchPolicy({ enabled: next }, `${next ? 'Enabled' : 'Disabled'} ${policy.title}`)}
            />
          )}
        </div>

        <div>
          <span className="field-label">Content Source</span>
          <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr', gap: 2 }}>
            <button
              type="button"
              className={policy.mode === 'wp_sync' ? 'active' : ''}
              style={{ fontSize: 10.5, minHeight: 26, padding: '3px 6px', whiteSpace: 'nowrap' }}
              onClick={() => patchPolicy({ mode: 'wp_sync' }, `Set ${policy.title} to WordPress Sync`)}
            >
              WordPress Sync
            </button>
            <button
              type="button"
              className={policy.mode === 'native_draft' ? 'active' : ''}
              style={{ fontSize: 10.5, minHeight: 26, padding: '3px 6px', whiteSpace: 'nowrap' }}
              onClick={() => patchPolicy({ mode: 'native_draft' }, `Set ${policy.title} to Built-in Draft`)}
            >
              Built-in Draft
            </button>
          </div>
        </div>

        {policy.mode === 'wp_sync' && (
          <div>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6, marginBottom: 4 }}>
              <label className="field-label" htmlFor="legal-wp-slug-input" style={{ marginBottom: 0 }}>
                WordPress Page URL Slug (e.g. privacy-policy)
              </label>
              <button
                type="button"
                className="btn btn-soft btn-sm"
                style={{ height: 20, padding: '0 6px', fontSize: 10 }}
                disabled={fetchingPreview || !wpUrl}
                title={wpUrl ? 'Fetch real live text from WordPress into the phone preview' : 'Connect a WordPress site first'}
                onClick={() => void handleFetchLivePreview()}
              >
                <RefreshCw size={9} />
                <span>{fetchingPreview ? 'Loading...' : 'Fetch Live Text'}</span>
              </button>
            </div>
            <input
              id="legal-wp-slug-input"
              className="input mono"
              placeholder="privacy-policy"
              value={policy.wp_slug}
              onChange={(e) => {
                const slug = e.target.value.trim().replace(/^\/+/, '');
                const base = wpUrl.replace(/\/+$/, '');
                patchPolicy(
                  {
                    wp_slug: slug,
                    public_url: /^https:\/\//i.test(base) && slug ? `${base}/${slug}` : policy.public_url
                  },
                  `Updated ${policy.title} WordPress Page URL Slug`
                );
              }}
            />
          </div>
        )}

        <div>
          <label className="field-label" htmlFor="legal-public-url-input">
            Public Website URL (for Store Listings)
          </label>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
            <Globe size={12} color="var(--text-soft)" style={{ flexShrink: 0 }} />
            <input
              id="legal-public-url-input"
              className="input mono"
              placeholder="https://yoursite.com/privacy-policy"
              value={policy.public_url}
              onChange={(e) => patchPolicy({ public_url: e.target.value.trim() }, `Updated ${policy.title} URL`)}
            />
          </div>
        </div>

        <div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 4 }}>
            <label className="field-label" htmlFor="legal-body-textarea" style={{ marginBottom: 0 }}>
              {policy.mode === 'wp_sync' ? 'Offline Fallback Draft' : 'Built-in Policy Draft'}
            </label>
            <span style={{ fontSize: 9.5, color: 'var(--text-soft)' }}>Not legal advice</span>
          </div>
          <textarea
            id="legal-body-textarea"
            className="textarea"
            rows={7}
            style={{ fontSize: 11, lineHeight: 1.45 }}
            value={policy.body}
            onChange={(e) => patchPolicy({ body: e.target.value }, `Edited ${policy.title} draft`)}
          />
          <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 4, lineHeight: 1.35 }}>
            Editable starter draft — review and customize with legal counsel for your jurisdiction.
          </div>
        </div>
      </div>

      {/* Collapsible Business Identity & India DPDP Grievance Officer */}
      <div className="inspector-section" style={{ paddingTop: 8 }}>
        <div className="inspector-accordion">
          <button
            type="button"
            className="inspector-accordion-trigger"
            style={{ padding: '7px 9px', fontSize: 11 }}
            aria-expanded={orgOpen}
            onClick={(e) => {
              const btn = e.currentTarget;
              setOrgOpen((v) => {
                const next = !v;
                if (next) {
                  if (scrollTimerRef.current !== null) window.clearTimeout(scrollTimerRef.current);
                  scrollTimerRef.current = window.setTimeout(() => {
                    scrollTimerRef.current = null;
                    btn.closest('.inspector-accordion')?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
                  }, 60);
                }
                return next;
              });
            }}
          >
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
              <ShieldCheck size={11} color="var(--accent-text)" />
              <span>Business &amp; Privacy Contacts</span>
            </span>
            {orgOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
          </button>
          {orgOpen && (
            <div className="inspector-accordion-body" style={{ padding: '8px 9px', gap: 7 }}>
              <div>
                <label className="field-label" htmlFor="legal-company-input">Business / Publisher Name</label>
                <input
                  id="legal-company-input"
                  className="input"
                  maxLength={80}
                  value={sys.legal.company_name}
                  onChange={(e) =>
                    patchLegal((cur) => ({ ...cur, company_name: e.target.value.slice(0, 80) }), 'Updated legal company name')
                  }
                />
              </div>
              <div>
                <label className="field-label" htmlFor="legal-contact-email-input">Privacy Contact Email</label>
                <input
                  id="legal-contact-email-input"
                  className="input"
                  maxLength={100}
                  placeholder="privacy@yourdomain.com"
                  value={sys.legal.contact_email}
                  onChange={(e) =>
                    patchLegal((cur) => ({ ...cur, contact_email: e.target.value.trim().slice(0, 100) }), 'Updated legal contact email')
                  }
                />
              </div>
              <div>
                <label className="field-label" htmlFor="legal-dpdp-name-input">Grievance Officer Name — India Privacy Notice (DPDP)</label>
                <input
                  id="legal-dpdp-name-input"
                  className="input"
                  maxLength={80}
                  placeholder="Optional — Privacy / Grievance Officer"
                  value={sys.legal.grievance_officer_name}
                  onChange={(e) =>
                    patchLegal(
                      (cur) => ({ ...cur, grievance_officer_name: e.target.value.slice(0, 80) }),
                      'Updated Grievance Officer name'
                    )
                  }
                />
              </div>
              <div>
                <label className="field-label" htmlFor="legal-dpdp-email-input">Grievance Officer Email — India Privacy Notice (DPDP)</label>
                <input
                  id="legal-dpdp-email-input"
                  className="input"
                  maxLength={100}
                  placeholder="grievance@yourdomain.com"
                  value={sys.legal.grievance_officer_email}
                  onChange={(e) =>
                    patchLegal(
                      (cur) => ({ ...cur, grievance_officer_email: e.target.value.trim().slice(0, 100) }),
                      'Updated Grievance Officer email'
                    )
                  }
                />
              </div>
            </div>
          )}
        </div>
      </div>
    </>
  );
};
