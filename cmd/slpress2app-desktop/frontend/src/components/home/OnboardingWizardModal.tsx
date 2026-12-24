import React, { useEffect, useState } from 'react';
import {
  ArrowLeft,
  ArrowRight,
  Check,
  Globe,
  Layers,
  Loader2,
  PackageCheck,
  Palette,
  Sparkles,
  X
} from 'lucide-react';
import type { CustomTemplateMeta, LocalPressDiscoveryResult, LocalPressSite, StarterKitMeta } from '../../types';
import { THEME_MOODS, type ThemeMoodPreset } from '../../utils/themeColor';

export interface OnboardingWizardResult {
  name: string;
  starterKit: string;
  mood: ThemeMoodPreset;
  sourceMode: 'sample' | 'press_local' | 'wp_live';
  wpUrl?: string;
  pressSite?: LocalPressSite;
}

export interface OnboardingWizardModalProps {
  open: boolean;
  starters: StarterKitMeta[];
  customTemplates?: CustomTemplateMeta[];
  localPress: LocalPressDiscoveryResult;
  onComplete: (result: OnboardingWizardResult) => Promise<void>;
  onSkip: () => void;
}

const DEFAULT_MOOD_BY_KIT: Record<string, string> = {
  'modern-shop': 'royal-commerce',
  'boutique-fashion': 'warm-editorial',
  'grocery-quick-add': 'emerald-fresh',
  'news-magazine': 'warm-editorial',
  'business-services': 'emerald-fresh',
  'restaurant-cafe': 'sunset-vibrant',
  'courses-lms': 'royal-commerce',
  'directory-listings': 'clean-swiss',
  'podcast-audio': 'obsidian-pro',
  'salon-spa-booking': 'warm-editorial',
  'fitness-gym-club': 'obsidian-pro',
  'events-tickets': 'royal-commerce',
  'travel-hotel-guide': 'warm-editorial',
  'community-club': 'clean-swiss',
  'nonprofit-charity': 'warm-editorial',
  'auto-motors': 'sunset-vibrant',
  'agency-portfolio': 'clean-swiss',
  'electronics-megastore': 'royal-commerce',
  'local-services-marketplace': 'clean-swiss',
  'blank-canvas': 'clean-swiss'
};

type OnboardingKitTab =
  | 'all'
  | 'Commerce'
  | 'Services & Booking'
  | 'Publishing & Media'
  | 'Community & Lifestyle'
  | 'My Kits';

export const OnboardingWizardModal: React.FC<OnboardingWizardModalProps> = ({
  open,
  starters,
  customTemplates = [],
  localPress,
  onComplete,
  onSkip
}) => {
  const [stepIdx, setStepIdx] = useState<1 | 2 | 3>(1);
  const [kitTab, setKitTab] = useState<OnboardingKitTab>('all');
  const [selectedKit, setSelectedKit] = useState<string>('modern-shop');
  const [appName, setAppName] = useState<string>('');
  const [selectedMoodId, setSelectedMoodId] = useState<string>('royal-commerce');
  const [sourceChoice, setSourceChoice] = useState<'sample' | 'press_local' | 'wp_live'>('sample');
  const [selectedPressSlug, setSelectedPressSlug] = useState<string>('');
  const [wpUrl, setWpUrl] = useState<string>('');
  const [submitting, setSubmitting] = useState<boolean>(false);
  const [errorMsg, setErrorMsg] = useState<string>('');

  useEffect(() => {
    if (!open) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !submitting) {
        e.preventDefault();
        onSkip();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [open, submitting, onSkip]);

  if (!open) return null;

  const selectedKitMeta = starters.find((k) => k.id === selectedKit);
  const selectedCustomMeta = selectedKit.startsWith('custom:')
    ? customTemplates.find((t) => `custom:${t.slug}` === selectedKit)
    : undefined;
  const selectedMood = THEME_MOODS.find((m) => m.id === selectedMoodId) || THEME_MOODS[0];
  const activePressSite = localPress.sites.find((s) => s.slug === selectedPressSlug);

  const handleChooseKit = (kitId: string) => {
    setSelectedKit(kitId);
    const recommendedMood = DEFAULT_MOOD_BY_KIT[kitId];
    if (recommendedMood) {
      setSelectedMoodId(recommendedMood);
    }
  };

  const handleFinish = async () => {
    setErrorMsg('');
    let normalizedWpUrl = wpUrl.trim();
    if (sourceChoice === 'wp_live') {
      if (!normalizedWpUrl || /\s/.test(normalizedWpUrl)) {
        setErrorMsg('Enter a valid WordPress website address (e.g. https://mystore.com), or switch to Sample Preview.');
        return;
      }
      if (!normalizedWpUrl.includes('://')) {
        const hostPart = normalizedWpUrl.split('/')[0].split(':')[0].toLowerCase();
        const isLocal = hostPart === 'localhost' || hostPart === '127.0.0.1' || hostPart.endsWith('.test');
        normalizedWpUrl = (isLocal ? 'http://' : 'https://') + normalizedWpUrl;
      }
      try {
        const parsed = new URL(normalizedWpUrl);
        if ((parsed.protocol !== 'http:' && parsed.protocol !== 'https:') || (!parsed.hostname.includes('.') && parsed.hostname !== 'localhost')) {
          throw new Error('invalid');
        }
        normalizedWpUrl = parsed.toString().replace(/\/+$/, '');
      } catch {
        setErrorMsg('Enter a valid WordPress website address (e.g. https://mystore.com), or switch to Sample Preview.');
        return;
      }
    }
    if (sourceChoice === 'press_local' && !activePressSite) {
      setErrorMsg('Select one of your local SleekLocal Press sites, or switch to Sample Preview.');
      return;
    }
    const finalName =
      appName.trim() ||
      (sourceChoice === 'press_local' && activePressSite?.name) ||
      selectedCustomMeta?.name ||
      (selectedKitMeta ? selectedKitMeta.name : 'My Mobile App');

    setSubmitting(true);
    try {
      await onComplete({
        name: finalName,
        starterKit: selectedKit,
        mood: selectedMood,
        sourceMode: sourceChoice,
        wpUrl: sourceChoice === 'wp_live' ? normalizedWpUrl : activePressSite?.url,
        pressSite: sourceChoice === 'press_local' ? activePressSite : undefined
      });
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : 'Could not create app.');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="modal-backdrop" role="presentation" style={{ zIndex: 130 }} onClick={() => !submitting && onSkip()}>
      <div
        className="modal-card onboarding-modal"
        role="dialog"
        aria-modal="true"
        aria-label="Quick Start Onboarding"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Top Bar: Step Indicator + Skip to Dashboard */}
        <div className="onboarding-header">
          <div>
            <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 4 }}>
              <span className="badge badge-accent" style={{ fontSize: 10 }}>
                <Sparkles size={10} /> Step {stepIdx} of 3
              </span>
              <span style={{ fontSize: 11, color: 'var(--text-soft)' }}>
                {stepIdx === 1 ? 'Choose your app type' : stepIdx === 2 ? 'Pick your look' : 'Connect content'}
              </span>
            </div>
            <h2 style={{ fontSize: 18, fontWeight: 700, letterSpacing: '-0.02em', margin: 0 }}>
              Start designing in under a minute
            </h2>
          </div>
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            disabled={submitting}
            onClick={onSkip}
            style={{ color: 'var(--text-muted)' }}
          >
            <span>Skip to Dashboard</span>
            <X size={13} />
          </button>
        </div>

        {/* Step Progress Pills */}
        <div className="onboarding-progress">
          {[1, 2, 3].map((n) => (
            <div key={n} className={`onboarding-progress-bar ${stepIdx >= n ? 'active' : ''}`} />
          ))}
        </div>

        {/* Body */}
        <div className="onboarding-body">
          {stepIdx === 1 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
              <div>
                <label className="field-label" htmlFor="onb-app-name">
                  App Name (optional)
                </label>
                <input
                  id="onb-app-name"
                  className="input"
                  placeholder="e.g. ShopNova Store, Harbor Realty, Pulse Daily..."
                  value={appName}
                  onChange={(e) => setAppName(e.target.value)}
                />
              </div>

              <div>
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, marginBottom: 6, flexWrap: 'wrap' }}>
                  <div className="field-label" style={{ marginBottom: 0 }}>
                    What kind of app are you building?
                  </div>
                  <div className="filter-pills-row">
                    {(
                      ['all', 'Commerce', 'Services & Booking', 'Publishing & Media', 'Community & Lifestyle', 'My Kits'] as const
                    ).map((cat) => {
                      const cnt =
                        cat === 'all'
                          ? starters.length
                          : cat === 'My Kits'
                            ? customTemplates.length
                            : starters.filter((k) => k.id !== 'blank-canvas' && k.group === cat).length;
                      if (cat === 'My Kits' && cnt === 0) return null;
                      return (
                        <button
                          key={cat}
                          type="button"
                          className={`filter-pill ${kitTab === cat ? 'active' : ''}`}
                          style={{ height: 22, padding: '0 8px', fontSize: 10.5 }}
                          onClick={() => setKitTab(cat)}
                        >
                          {cat === 'all' ? `All (${cnt})` : `${cat} (${cnt})`}
                        </button>
                      );
                    })}
                  </div>
                </div>
                <div className="onboarding-kit-grid">
                  {kitTab === 'My Kits'
                    ? customTemplates.map((tpl) => {
                        const kitId = `custom:${tpl.slug}`;
                        const active = selectedKit === kitId;
                        return (
                          <button
                            key={tpl.slug}
                            type="button"
                            className={`onboarding-kit-btn ${active ? 'active' : ''}`}
                            onClick={() => handleChooseKit(kitId)}
                          >
                            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 600, fontSize: 12.5 }}>
                                <span
                                  style={{
                                    width: 9,
                                    height: 9,
                                    borderRadius: 999,
                                    background: tpl.accent_hex || '#2563eb',
                                    flexShrink: 0
                                  }}
                                />
                                <span>{tpl.name}</span>
                              </span>
                              {active && <Check size={13} color="var(--accent)" />}
                            </div>
                            <div style={{ fontSize: 11, color: 'var(--text-muted)', lineHeight: 1.35 }}>{tpl.description}</div>
                            <div style={{ fontSize: 9.5, color: 'var(--text-soft)', fontWeight: 600 }}>
                              {tpl.screens} pages · Custom Starter Kit
                            </div>
                          </button>
                        );
                      })
                    : starters
                        .filter((k) => kitTab === 'all' || (k.id !== 'blank-canvas' && k.group === kitTab))
                        .map((kit) => {
                          const active = selectedKit === kit.id;
                          const isWoo = kit.group === 'Commerce';
                          return (
                            <button
                              key={kit.id}
                              type="button"
                              className={`onboarding-kit-btn ${active ? 'active' : ''}`}
                              onClick={() => handleChooseKit(kit.id)}
                            >
                              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
                                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontWeight: 600, fontSize: 12, minWidth: 0 }}>
                                  <span
                                    style={{
                                      width: 8,
                                      height: 8,
                                      borderRadius: 999,
                                      background: kit.accent_hex || '#2563eb',
                                      flexShrink: 0
                                    }}
                                  />
                                  <span style={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{kit.name}</span>
                                </span>
                                {active && <Check size={12} color="var(--accent)" style={{ flexShrink: 0 }} />}
                              </div>
                              <div
                                style={{
                                  fontSize: 10.5,
                                  color: 'var(--text-muted)',
                                  lineHeight: 1.3,
                                  overflow: 'hidden',
                                  textOverflow: 'ellipsis',
                                  whiteSpace: 'nowrap'
                                }}
                              >
                                {kit.tagline}
                              </div>
                              <div style={{ fontSize: 9.2, color: 'var(--text-soft)', fontWeight: 600 }}>
                                {kit.id === 'blank-canvas'
                                  ? 'Visual Template · Blank'
                                  : isWoo
                                    ? `${kit.screens} pages · WooCommerce + WordPress`
                                    : `${kit.screens} pages · WordPress + Forms`}
                              </div>
                            </button>
                          );
                        })}
                </div>
              </div>
            </div>
          )}

          {stepIdx === 2 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
              <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
                Pick a starting visual mood for <strong>{appName.trim() || selectedCustomMeta?.name || selectedKitMeta?.name || 'your app'}</strong>. You can customize solid colors, gradients, fonts, and tab bars anytime in Design.
              </div>
              <div className="onboarding-mood-grid">
                {THEME_MOODS.map((mood) => {
                  const active = selectedMoodId === mood.id;
                  const chipBg =
                    mood.color_style === 'gradient'
                      ? `linear-gradient(${mood.gradient_angle}deg, ${mood.primary_hex}, ${mood.gradient_end_hex})`
                      : mood.primary_hex;
                  return (
                    <button
                      key={mood.id}
                      type="button"
                      className={`onboarding-mood-btn ${active ? 'active' : ''}`}
                      onClick={() => setSelectedMoodId(mood.id)}
                    >
                      <div
                        className="onboarding-mood-preview"
                        style={{
                          background: mood.mode === 'dark' ? '#0b0e14' : mood.surface_mood === 'warm_paper' ? '#faf8f5' : '#f8fafc',
                          borderColor: mood.mode === 'dark' ? 'rgba(255,255,255,0.12)' : 'rgba(15,23,42,0.08)'
                        }}
                      >
                        <div style={{ height: 22, borderRadius: 6, background: chipBg }} />
                        <div style={{ display: 'flex', gap: 4 }}>
                          <div style={{ flex: 1, height: 14, borderRadius: 4, background: mood.mode === 'dark' ? '#161b26' : '#ffffff' }} />
                          <div style={{ flex: 1, height: 14, borderRadius: 4, background: mood.mode === 'dark' ? '#161b26' : '#ffffff' }} />
                        </div>
                      </div>
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 6 }}>
                        <span style={{ fontWeight: 600, fontSize: 12.5 }}>{mood.label}</span>
                        {active && <Check size={13} color="var(--accent)" />}
                      </div>
                      <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>{mood.tagline}</div>
                    </button>
                  );
                })}
              </div>
            </div>
          )}

          {stepIdx === 3 && (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
              <div style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
                Connect an existing WordPress site now, or start offline with sample content and connect later in 1 click.
              </div>

              {/* Option A: Sample Preview (Default zero-friction) */}
              <button
                type="button"
                className={`onboarding-source-card ${sourceChoice === 'sample' ? 'active' : ''}`}
                onClick={() => setSourceChoice('sample')}
              >
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                  <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7, fontWeight: 600, fontSize: 13 }}>
                    <Layers size={14} color="var(--accent)" />
                    <span>Design Offline First (Sample Data &amp; Templates)</span>
                  </span>
                  <span className="badge badge-ok" style={{ fontSize: 10 }}>Instant · Offline</span>
                </div>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 3 }}>
                  Build your full app layout or create reusable starter templates offline — your entire design stays intact when you connect a real WordPress site later.
                </div>
              </button>

              {/* Option B: Auto-Detected Local SleekLocal Press Site */}
              {localPress.sites.length > 0 && (
                <div
                  className={`onboarding-source-card ${sourceChoice === 'press_local' ? 'active' : ''}`}
                  onClick={() => {
                    setSourceChoice('press_local');
                    if (!selectedPressSlug && localPress.sites[0]) {
                      setSelectedPressSlug(localPress.sites[0].slug);
                    }
                  }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 7, fontWeight: 600, fontSize: 13 }}>
                      <PackageCheck size={14} color="var(--ok)" />
                      <span>My Local WordPress Sites (SleekLocal Press)</span>
                    </span>
                    <span className="badge" style={{ fontSize: 10 }}>{localPress.sites.length} detected</span>
                  </div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6, marginTop: 8 }}>
                    {localPress.sites.map((site) => (
                      <button
                        key={site.slug}
                        type="button"
                        className={`btn btn-sm ${sourceChoice === 'press_local' && selectedPressSlug === site.slug ? 'btn-primary' : ''}`}
                        onClick={(e) => {
                          e.stopPropagation();
                          setSourceChoice('press_local');
                          setSelectedPressSlug(site.slug);
                        }}
                      >
                        <span>{site.name || site.slug}</span>
                        {site.has_woocommerce && <span style={{ fontSize: 10, opacity: 0.85 }}>· WooCommerce</span>}
                      </button>
                    ))}
                  </div>
                </div>
              )}

              {/* Option C: Paste Live WordPress URL */}
              <div
                className={`onboarding-source-card ${sourceChoice === 'wp_live' ? 'active' : ''}`}
                onClick={() => setSourceChoice('wp_live')}
              >
                <div style={{ display: 'flex', alignItems: 'center', gap: 7, fontWeight: 600, fontSize: 13 }}>
                  <Globe size={14} color="var(--text-muted)" />
                  <span>Connect Your Live WordPress Website</span>
                </div>
                <input
                  className="input mono"
                  style={{ marginTop: 8 }}
                  placeholder="https://yourstore.com"
                  value={wpUrl}
                  onFocus={() => setSourceChoice('wp_live')}
                  onChange={(e) => {
                    setSourceChoice('wp_live');
                    setWpUrl(e.target.value);
                    if (errorMsg) setErrorMsg('');
                  }}
                />
              </div>

              {errorMsg && <div style={{ fontSize: 12, color: 'var(--danger)' }}>{errorMsg}</div>}
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="onboarding-footer">
          <div>
            {stepIdx > 1 ? (
              <button
                type="button"
                className="btn"
                disabled={submitting}
                onClick={() => setStepIdx((s) => (s === 3 ? 2 : 1))}
              >
                <ArrowLeft size={13} />
                <span>Back</span>
              </button>
            ) : (
              <span style={{ fontSize: 11.5, color: 'var(--text-soft)', display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                <Palette size={12} /> Works offline · Your site details stay private on your PC
              </span>
            )}
          </div>
          <div style={{ display: 'flex', gap: 8 }}>
            {stepIdx < 3 ? (
              <button
                type="button"
                className="btn btn-primary"
                onClick={() => setStepIdx((s) => (s === 1 ? 2 : 3))}
              >
                <span>Continue</span>
                <ArrowRight size={13} />
              </button>
            ) : (
              <button
                type="button"
                className="btn btn-primary"
                disabled={submitting}
                onClick={() => void handleFinish()}
              >
                {submitting ? <Loader2 size={13} className="spin" /> : <Sparkles size={13} />}
                <span>{submitting ? 'Creating App…' : 'Start Designing'}</span>
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};
