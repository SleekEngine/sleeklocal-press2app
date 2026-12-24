import React, { Suspense, useState } from 'react';
import { ArrowLeft, Plus, ShieldCheck, Trash2 } from 'lucide-react';
import type { AppProject, ProjectMediaItem, SystemScreenId, SystemScreensConfig, WelcomeSlide } from '../../types';
import { normalizeSystemScreens } from '../../utils/systemScreens';
import { pickContrastInk } from '../../utils/themeColor';
import type { SystemScreenSubState } from '../phone/phoneTypes';
import { StudioSelect, ToggleSwitch } from '../StudioControls';
import { PhotoPickerField } from './PhotoPickerPopover';
const LegalPoliciesInspector = React.lazy(() =>
  import('./LegalPoliciesInspector').then((m) => ({ default: m.LegalPoliciesInspector }))
);

export interface SystemScreensInspectorProps {
  project: AppProject;
  systemScreen: SystemScreenId;
  subState?: SystemScreenSubState;
  onChangeSubState?: (patch: Partial<SystemScreenSubState>) => void;
  projectMedia?: ProjectMediaItem[];
  onRefreshProjectMedia?: () => Promise<void>;
  onGoConnect?: () => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onCloseSystemScreen: () => void;
}

const SYSTEM_SCREEN_TITLES: Record<SystemScreenId, { title: string; subtitle: string }> = {
  splash: {
    title: 'App Loading Screen',
    subtitle: 'First screen shown while your app opens'
  },
  welcome: {
    title: 'Welcome Intro Slides',
    subtitle: 'Optional intro slides shown once on first launch'
  },
  auth: {
    title: 'Login & Sign-Up Styling',
    subtitle: 'Customer sign-in, registration & password reset'
  },
  empty: {
    title: 'Empty Page Messages',
    subtitle: 'Friendly messages for empty Cart, Search, Orders & Saved'
  },
  offline: {
    title: 'Offline & Missing Page',
    subtitle: 'Offline banner and friendly missing-page screen'
  },
  legal: {
    title: 'Legal & Policies Hub',
    subtitle: 'Sync live WordPress policy pages or edit built-in drafts'
  }
};

const SPLASH_SWATCHES = ['#090E17', '#111827', '#0F172A', '#FFFFFF', '#FAF8F5', '#2563EB', '#0F766E', '#BE185D'];

export const SystemScreensInspector: React.FC<SystemScreensInspectorProps> = ({
  project,
  systemScreen,
  subState,
  onChangeSubState,
  projectMedia = [],
  onRefreshProjectMedia,
  onGoConnect,
  onUpdateProject,
  onCloseSystemScreen
}) => {
  const sys = normalizeSystemScreens(project);
  const [localEmptyKey, setLocalEmptyKey] = useState<'cart' | 'search' | 'orders' | 'wishlist'>('cart');
  const activeEmptyKey = subState?.emptyTab ?? localEmptyKey;
  const setActiveEmptyKey = (next: 'cart' | 'search' | 'orders' | 'wishlist') => {
    setLocalEmptyKey(next);
    onChangeSubState?.({ emptyTab: next });
  };
  const meta = SYSTEM_SCREEN_TITLES[systemScreen];

  const patchSystemScreens = (
    updater: (cur: SystemScreensConfig) => SystemScreensConfig,
    label: string,
    extraPublish?: Partial<AppProject['publish']>
  ) => {
    const nextSys = updater({
      splash: { ...sys.splash },
      welcome: { ...sys.welcome, slides: sys.welcome.slides.map((s) => ({ ...s })) },
      auth: { ...sys.auth },
      empty_states: {
        illustration_style: sys.empty_states.illustration_style,
        cart: { ...sys.empty_states.cart },
        search: { ...sys.empty_states.search },
        orders: { ...sys.empty_states.orders },
        wishlist: { ...sys.empty_states.wishlist }
      },
      offline_not_found: { ...sys.offline_not_found },
      legal: {
        ...sys.legal,
        privacy: { ...sys.legal.privacy },
        terms: { ...sys.legal.terms },
        refunds: { ...sys.legal.refunds },
        shipping: { ...sys.legal.shipping },
        accessibility: { ...sys.legal.accessibility },
        imprint: { ...sys.legal.imprint }
      }
    });
    onUpdateProject(
      {
        ...project,
        publish: extraPublish ? { ...project.publish, ...extraPublish } : project.publish,
        system_screens: nextSys
      },
      label
    );
  };

  return (
    <>
      <div className="inspector-section">
        <button
          type="button"
          className="btn btn-ghost btn-sm"
          style={{ width: 'fit-content', padding: '0 4px', height: 22, fontSize: 11, color: 'var(--accent-text)' }}
          onClick={onCloseSystemScreen}
        >
          <ArrowLeft size={11} />
          <span>Back to Page</span>
        </button>
        <div>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
            <div style={{ fontWeight: 600, fontSize: 13 }}>{meta.title}</div>
            {systemScreen === 'welcome' && (
              <span className={`badge ${sys.welcome.enabled ? 'badge-ok' : ''}`} style={{ fontSize: 9.5, flexShrink: 0 }}>
                {sys.welcome.enabled ? 'Active' : 'Off'}
              </span>
            )}
            {systemScreen === 'legal' && subState?.legalTab === 'gdpr' && (
              <span className={`badge ${project.publish.enable_gdpr_consent ? 'badge-ok' : ''}`} style={{ fontSize: 9.5, flexShrink: 0 }}>
                {project.publish.enable_gdpr_consent ? 'GDPR On' : 'GDPR Off'}
              </span>
            )}
            {systemScreen === 'legal' && subState?.legalTab === 'age' && (
              <span className={`badge ${project.publish.audience_age_rating === 'restricted_18' ? 'badge-warn' : ''}`} style={{ fontSize: 9.5, flexShrink: 0 }}>
                {project.publish.audience_age_rating === 'restricted_18' ? '18+ Active' : 'Off'}
              </span>
            )}
          </div>
          <div style={{ fontSize: 11, color: 'var(--text-soft)', marginTop: 2 }}>{meta.subtitle}</div>
        </div>
      </div>

      {systemScreen === 'splash' && (
        <>
          <div className="inspector-section">
            <div className="micro-heading">Background</div>
            <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
              {(
                [
                  { id: 'solid', label: 'Solid' },
                  { id: 'gradient', label: 'Brand Gradient' }
                ] as const
              ).map((opt) => (
                <button
                  key={opt.id}
                  type="button"
                  className={sys.splash.bg_style === opt.id ? 'active' : ''}
                  onClick={() =>
                    patchSystemScreens(
                      (cur) => ({ ...cur, splash: { ...cur.splash, bg_style: opt.id } }),
                      `Set splash style to ${opt.label}`
                    )
                  }
                >
                  {opt.label}
                </button>
              ))}
            </div>

            <div>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
                <span className="field-label" style={{ marginBottom: 0 }}>Splash Color</span>
                <span className="hex-readout mono">{sys.splash.bg_hex.toUpperCase()}</span>
              </div>
              <div className="swatch-row">
                {SPLASH_SWATCHES.map((hex) => (
                  <button
                    key={hex}
                    type="button"
                    className={`swatch ${sys.splash.bg_hex.toUpperCase() === hex ? 'active' : ''}`}
                    style={{ background: hex, border: hex === '#FFFFFF' ? '1px solid var(--glass-border-strong)' : undefined }}
                    aria-label={`Select splash background ${hex}`}
                    onClick={() =>
                      patchSystemScreens(
                        (cur) => ({
                          ...cur,
                          splash: {
                            ...cur.splash,
                            bg_hex: hex,
                            variant: hex === '#FFFFFF' || hex === '#FAF8F5' ? 'light' : 'dark'
                          }
                        }),
                        'Updated splash background',
                        { splash_bg: hex }
                      )
                    }
                  />
                ))}
                <input
                  type="color"
                  aria-label="Pick custom splash background color"
                  value={/^#[0-9a-fA-F]{6}$/.test(sys.splash.bg_hex) ? sys.splash.bg_hex : '#090E17'}
                  onChange={(e) => {
                    const hex = e.target.value.toUpperCase();
                    const autoVariant = pickContrastInk(hex) === '#0F172A' ? 'light' : 'dark';
                    patchSystemScreens(
                      (cur) => ({ ...cur, splash: { ...cur.splash, bg_hex: hex, variant: autoVariant } }),
                      'Picked custom splash color',
                      { splash_bg: hex }
                    );
                  }}
                  style={{ width: 22, height: 22, padding: 0, border: 'none', borderRadius: 6, cursor: 'pointer', background: 'transparent' }}
                />
              </div>
            </div>

            {sys.splash.bg_style === 'gradient' && (
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                <span className="field-label" style={{ marginBottom: 0 }}>Gradient End Color</span>
                <div style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                  <span className="hex-readout mono">{sys.splash.gradient_end_hex.toUpperCase()}</span>
                  <input
                    type="color"
                    aria-label="Pick splash gradient end color"
                    value={/^#[0-9a-fA-F]{6}$/.test(sys.splash.gradient_end_hex) ? sys.splash.gradient_end_hex : '#2563EB'}
                    onChange={(e) =>
                      patchSystemScreens(
                        (cur) => ({ ...cur, splash: { ...cur.splash, gradient_end_hex: e.target.value.toUpperCase() } }),
                        'Updated splash gradient end'
                      )
                    }
                    style={{ width: 22, height: 22, padding: 0, border: 'none', borderRadius: 6, cursor: 'pointer' }}
                  />
                </div>
              </div>
            )}

            <div>
              <span className="field-label">Text &amp; Background Style</span>
              <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr' }}>
                {(
                  [
                    { id: 'dark', label: 'Dark Text/BG' },
                    { id: 'light', label: 'Light' }
                  ] as const
                ).map((v) => (
                  <button
                    key={v.id}
                    type="button"
                    className={sys.splash.variant === v.id ? 'active' : ''}
                    onClick={() => {
                      const suggestedBg = v.id === 'light' ? '#FFFFFF' : '#090E17';
                      patchSystemScreens(
                        (cur) => ({
                          ...cur,
                          splash: {
                            ...cur.splash,
                            variant: v.id,
                            bg_hex: suggestedBg
                          }
                        }),
                        `Set splash variant to ${v.id}`,
                        { splash_bg: suggestedBg }
                      );
                    }}
                  >
                    {v.id === 'dark' ? 'Dark' : 'Light'}
                  </button>
                ))}
              </div>
            </div>
          </div>

          <div className="inspector-section">
            <div className="micro-heading">Brand &amp; Loader</div>
            <div>
              <span className="field-label">Logo Display</span>
              <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                {(
                  [
                    { id: 'auto', label: 'Auto' },
                    { id: 'monogram', label: 'Letter Icon' },
                    { id: 'icon', label: 'App Icon' }
                  ] as const
                ).map((m) => (
                  <button
                    key={m.id}
                    type="button"
                    className={sys.splash.logo_mode === m.id ? 'active' : ''}
                    onClick={() =>
                      patchSystemScreens(
                        (cur) => ({ ...cur, splash: { ...cur.splash, logo_mode: m.id } }),
                        'Updated splash logo mode'
                      )
                    }
                  >
                    {m.label}
                  </button>
                ))}
              </div>
            </div>
            <div>
              <label className="field-label" htmlFor="splash-tagline-input">Tagline (optional)</label>
              <input
                id="splash-tagline-input"
                className="input"
                maxLength={80}
                placeholder="e.g. Freshly roasted, delivered fast"
                value={sys.splash.tagline}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, splash: { ...cur.splash, tagline: e.target.value.slice(0, 80) } }),
                    'Updated splash tagline'
                  )
                }
              />
            </div>
            <div>
              <span className="field-label">Loading Indicator</span>
              <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                {(
                  [
                    { id: 'none', label: 'None' },
                    { id: 'spinner', label: 'Spinner' },
                    { id: 'dots', label: 'Dots' }
                  ] as const
                ).map((ld) => (
                  <button
                    key={ld.id}
                    type="button"
                    className={sys.splash.loader === ld.id ? 'active' : ''}
                    onClick={() =>
                      patchSystemScreens(
                        (cur) => ({ ...cur, splash: { ...cur.splash, loader: ld.id } }),
                        `Set splash loader to ${ld.label}`
                      )
                    }
                  >
                    {ld.label}
                  </button>
                ))}
              </div>
            </div>
          </div>
        </>
      )}

      {systemScreen === 'welcome' && (
        <>
          <div className="inspector-section">
            <div className="switch-row">
              <div>
                <div style={{ fontSize: 12, fontWeight: 600 }}>Show Welcome Slides</div>
                <div style={{ fontSize: 10.5, color: 'var(--text-soft)' }}>Shown once on first app launch</div>
              </div>
              <ToggleSwitch
                checked={sys.welcome.enabled}
                tone="accent"
                label="Enable first-launch welcome slides"
                onChange={(next) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, welcome: { ...cur.welcome!, enabled: next } }),
                    next ? 'Enabled welcome onboarding slides' : 'Disabled welcome onboarding slides'
                  )
                }
              />
            </div>

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8 }}>
              <div>
                <label className="field-label" htmlFor="welcome-skip-input">Skip Label</label>
                <input
                  id="welcome-skip-input"
                  className="input"
                  maxLength={24}
                  value={sys.welcome.skip_label}
                  onChange={(e) =>
                    patchSystemScreens(
                      (cur) => ({ ...cur, welcome: { ...cur.welcome!, skip_label: e.target.value.slice(0, 24) } }),
                      'Updated skip label'
                    )
                  }
                />
              </div>
              <div>
                <label className="field-label" htmlFor="welcome-cta-input">Finish Button Label</label>
                <input
                  id="welcome-cta-input"
                  className="input"
                  maxLength={28}
                  value={sys.welcome.cta_label}
                  onChange={(e) =>
                    patchSystemScreens(
                      (cur) => ({ ...cur, welcome: { ...cur.welcome!, cta_label: e.target.value.slice(0, 28) } }),
                      'Updated welcome CTA label'
                    )
                  }
                />
              </div>
            </div>
          </div>

          <div className="inspector-section">
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <span className="micro-heading">Slides ({sys.welcome.slides.length}/4)</span>
              {sys.welcome.slides.length < 4 && (
                <button
                  type="button"
                  className="btn btn-soft btn-sm"
                  style={{ height: 22, padding: '0 8px', fontSize: 10.5 }}
                  onClick={() =>
                    patchSystemScreens(
                      (cur) => ({
                        ...cur,
                        welcome: {
                          ...cur.welcome!,
                          slides: [
                            ...(cur.welcome?.slides || []),
                            {
                              id: `slide-${Date.now().toString(36)}`,
                              icon: 'sparkles',
                              title: 'Ready When You Are',
                              subtitle: 'Enjoy fast native browsing and instant updates.'
                            }
                          ]
                        }
                      }),
                      'Added welcome slide'
                    )
                  }
                >
                  <Plus size={11} />
                  <span>Add Slide</span>
                </button>
              )}
            </div>

            {sys.welcome.slides.map((sl: WelcomeSlide, idx: number) => (
              <div
                key={sl.id || idx}
                className="glass-card"
                onClick={() => onChangeSubState?.({ welcomeSlideIdx: idx })}
                onFocusCapture={() => onChangeSubState?.({ welcomeSlideIdx: idx })}
                style={{
                  padding: 9,
                  borderRadius: 10,
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 6,
                  borderColor: subState?.welcomeSlideIdx === idx ? 'var(--accent)' : undefined
                }}
              >
                <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                  <span style={{ fontSize: 10.5, fontWeight: 700, color: 'var(--text-muted)' }}>Slide {idx + 1}</span>
                  {sys.welcome.slides.length > 2 && (
                    <button
                      type="button"
                      className="btn btn-ghost btn-icon-sm"
                      style={{ width: 20, height: 20, color: 'var(--danger)' }}
                      aria-label={`Remove slide ${idx + 1}`}
                      onClick={() =>
                        patchSystemScreens(
                          (cur) => ({
                            ...cur,
                            welcome: {
                              ...cur.welcome!,
                              slides: (cur.welcome?.slides || []).filter((_, i) => i !== idx)
                            }
                          }),
                          'Removed welcome slide'
                        )
                      }
                    >
                      <Trash2 size={11} />
                    </button>
                  )}
                </div>
                <input
                  className="input"
                  aria-label={`Slide ${idx + 1} title`}
                  maxLength={60}
                  value={sl.title}
                  onChange={(e) =>
                    patchSystemScreens(
                      (cur) => ({
                        ...cur,
                        welcome: {
                          ...cur.welcome!,
                          slides: (cur.welcome?.slides || []).map((item, i) =>
                            i === idx ? { ...item, title: e.target.value.slice(0, 60) } : item
                          )
                        }
                      }),
                      'Updated welcome slide title'
                    )
                  }
                />
                <textarea
                  className="textarea"
                  aria-label={`Slide ${idx + 1} subtitle`}
                  rows={3}
                  maxLength={140}
                  value={sl.subtitle}
                  onChange={(e) =>
                    patchSystemScreens(
                      (cur) => ({
                        ...cur,
                        welcome: {
                          ...cur.welcome!,
                          slides: (cur.welcome?.slides || []).map((item, i) =>
                            i === idx ? { ...item, subtitle: e.target.value.slice(0, 140) } : item
                          )
                        }
                      }),
                      'Updated welcome slide subtitle'
                    )
                  }
                />
                <PhotoPickerField
                  label="Slide Photo"
                  projectSlug={project.slug}
                  wpUrl={project.source.wp_url}
                  photoKey={sl.photo || ''}
                  imageUrl={sl.image_url || ''}
                  projectMedia={projectMedia}
                  onRefreshProjectMedia={onRefreshProjectMedia || (async () => {})}
                  onSelectPhoto={(patch) =>
                    patchSystemScreens(
                      (cur) => ({
                        ...cur,
                        welcome: {
                          ...cur.welcome!,
                          slides: (cur.welcome?.slides || []).map((item, i) =>
                            i === idx
                              ? {
                                  ...item,
                                  ...(patch.photo !== undefined ? { photo: patch.photo } : {}),
                                  ...(patch.image_url !== undefined ? { image_url: patch.image_url } : {})
                                }
                              : item
                          )
                        }
                      }),
                      `Updated Slide ${idx + 1} photo`
                    )
                  }
                  onGoConnect={onGoConnect}
                />
                <StudioSelect
                  ariaLabel={`Slide ${idx + 1} visual preset`}
                  value={sl.image_url ? '__custom_photo__' : sl.photo || `icon:${sl.icon || 'sparkles'}`}
                  onChange={(val) => {
                    if (val === '__custom_photo__') return;
                    patchSystemScreens(
                      (cur) => ({
                        ...cur,
                        welcome: {
                          ...cur.welcome!,
                          slides: (cur.welcome?.slides || []).map((item, i) =>
                            i === idx
                              ? val.startsWith('icon:')
                                ? { ...item, photo: '', image_url: '', icon: val.slice(5) }
                                : { ...item, photo: val, image_url: '' }
                              : item
                          )
                        }
                      }),
                      'Updated slide visual'
                    );
                  }}
                  options={[
                    ...(sl.image_url ? [{ value: '__custom_photo__', label: 'Custom Uploaded / Web Photo' }] : []),
                    { value: 'heroDesk', label: 'Photo: Studio Desk' },
                    { value: 'keyboard', label: 'Photo: Product Showcase' },
                    { value: 'headphones', label: 'Photo: Lifestyle Audio' },
                    { value: 'editorial', label: 'Photo: Editorial Story' },
                    { value: 'icon:sparkles', label: 'Icon: Sparkles' },
                    { value: 'icon:shopping-bag', label: 'Icon: Shopping Bag' },
                    { value: 'icon:bell', label: 'Icon: Notifications' },
                    { value: 'icon:shield', label: 'Icon: Trust Shield' }
                  ]}
                />
              </div>
            ))}
          </div>
        </>
      )}

      {systemScreen === 'auth' && (
        <>
          <div className="inspector-section">
            <div className="micro-heading">Header &amp; Access</div>
            <div>
              <span className="field-label">Header Layout</span>
              <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                {(
                  [
                    { id: 'branded', label: 'Branded' },
                    { id: 'centered', label: 'Centered' },
                    { id: 'minimal', label: 'Minimal' }
                  ] as const
                ).map((st) => (
                  <button
                    key={st.id}
                    type="button"
                    className={sys.auth.header_style === st.id ? 'active' : ''}
                    onClick={() =>
                      patchSystemScreens(
                        (cur) => ({ ...cur, auth: { ...cur.auth, header_style: st.id } }),
                        `Set auth header to ${st.label}`
                      )
                    }
                  >
                    {st.label}
                  </button>
                ))}
              </div>
            </div>
            <div className="switch-row">
              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Show Brand Logo</span>
              <ToggleSwitch
                checked={sys.auth.show_logo}
                tone="accent"
                label="Show brand logo on login screen"
                onChange={(next) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, show_logo: next } }),
                    'Toggled auth screen logo'
                  )
                }
              />
            </div>
            <div className="switch-row">
              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>Allow Guest Browse</span>
              <ToggleSwitch
                checked={sys.auth.allow_guest_browse}
                tone="accent"
                label="Allow continue as guest button"
                onChange={(next) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, allow_guest_browse: next } }),
                    'Toggled guest browse button'
                  )
                }
              />
            </div>
          </div>

          <div className="inspector-section">
            <div className="micro-heading">Sign-In &amp; Sign-Up Copy</div>
            <div onFocusCapture={() => onChangeSubState?.({ authTab: 'login' })} onClick={() => onChangeSubState?.({ authTab: 'login' })}>
              <label className="field-label" htmlFor="auth-headline-input">Sign-In Headline</label>
              <input
                id="auth-headline-input"
                className="input"
                maxLength={60}
                value={sys.auth.headline}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, headline: e.target.value.slice(0, 60) } }),
                    'Updated sign-in headline'
                  )
                }
              />
            </div>
            <div onFocusCapture={() => onChangeSubState?.({ authTab: 'login' })} onClick={() => onChangeSubState?.({ authTab: 'login' })}>
              <label className="field-label" htmlFor="auth-subtitle-input">Sign-In Subtitle</label>
              <textarea
                id="auth-subtitle-input"
                className="textarea"
                rows={2}
                maxLength={140}
                value={sys.auth.subtitle}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, subtitle: e.target.value.slice(0, 140) } }),
                    'Updated sign-in subtitle'
                  )
                }
              />
            </div>
            <div onFocusCapture={() => onChangeSubState?.({ authTab: 'register' })} onClick={() => onChangeSubState?.({ authTab: 'register' })}>
              <label className="field-label" htmlFor="auth-reg-headline-input">Sign-Up Headline</label>
              <input
                id="auth-reg-headline-input"
                className="input"
                maxLength={60}
                value={sys.auth.register_headline}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, register_headline: e.target.value.slice(0, 60) } }),
                    'Updated sign-up headline'
                  )
                }
              />
            </div>
            <div onFocusCapture={() => onChangeSubState?.({ authTab: 'register' })} onClick={() => onChangeSubState?.({ authTab: 'register' })}>
              <label className="field-label" htmlFor="auth-reg-subtitle-input">Sign-Up Subtitle</label>
              <textarea
                id="auth-reg-subtitle-input"
                className="textarea"
                rows={2}
                maxLength={140}
                value={sys.auth.register_subtitle}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, register_subtitle: e.target.value.slice(0, 140) } }),
                    'Updated sign-up subtitle'
                  )
                }
              />
            </div>
          </div>

          <div className="inspector-section">
            <div className="micro-heading">Password Reset Copy</div>
            <div onFocusCapture={() => onChangeSubState?.({ authTab: 'forgot' })} onClick={() => onChangeSubState?.({ authTab: 'forgot' })}>
              <label className="field-label" htmlFor="auth-reset-headline-input">Reset Headline</label>
              <input
                id="auth-reset-headline-input"
                className="input"
                maxLength={60}
                value={sys.auth.reset_headline}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, reset_headline: e.target.value.slice(0, 60) } }),
                    'Updated reset headline'
                  )
                }
              />
            </div>
            <div onFocusCapture={() => onChangeSubState?.({ authTab: 'forgot' })} onClick={() => onChangeSubState?.({ authTab: 'forgot' })}>
              <label className="field-label" htmlFor="auth-reset-subtitle-input">Reset Subtitle</label>
              <textarea
                id="auth-reset-subtitle-input"
                className="textarea"
                rows={2}
                maxLength={140}
                value={sys.auth.reset_subtitle}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, reset_subtitle: e.target.value.slice(0, 140) } }),
                    'Updated reset subtitle'
                  )
                }
              />
            </div>
            <div onFocusCapture={() => onChangeSubState?.({ authTab: 'forgot' })} onClick={() => onChangeSubState?.({ authTab: 'forgot' })}>
              <label className="field-label" htmlFor="auth-reset-btn-input">Reset Button</label>
              <input
                id="auth-reset-btn-input"
                className="input"
                maxLength={32}
                value={sys.auth.reset_button}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({ ...cur, auth: { ...cur.auth, reset_button: e.target.value.slice(0, 32) } }),
                    'Updated reset button'
                  )
                }
              />
            </div>
          </div>
        </>
      )}

      {systemScreen === 'empty' && (
        <>
          <div className="inspector-section">
            <div className="micro-heading">Illustration Style</div>
            <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
              {(
                [
                  { id: 'icon_badge', label: 'Icon Badge' },
                  { id: 'outlined', label: 'Outlined' },
                  { id: 'minimal', label: 'Minimal' }
                ] as const
              ).map((st) => (
                <button
                  key={st.id}
                  type="button"
                  className={sys.empty_states.illustration_style === st.id ? 'active' : ''}
                  onClick={() =>
                    patchSystemScreens(
                      (cur) => ({
                        ...cur,
                        empty_states: { ...cur.empty_states, illustration_style: st.id }
                      }),
                      `Set empty state style to ${st.label}`
                    )
                  }
                >
                  {st.label}
                </button>
              ))}
            </div>
          </div>

          <div className="inspector-section">
            <div className="micro-heading">Edit Empty State Copy</div>
            <div className="seg-control" style={{ gridTemplateColumns: 'repeat(4, 1fr)', padding: 2, gap: 2 }}>
              {(
                [
                  { id: 'cart', label: 'Cart' },
                  { id: 'search', label: 'Search' },
                  { id: 'orders', label: 'Orders' },
                  { id: 'wishlist', label: 'Saved' }
                ] as const
              ).map((k) => (
                <button
                  key={k.id}
                  type="button"
                  className={activeEmptyKey === k.id ? 'active' : ''}
                  style={{ fontSize: 10.5, padding: '4px 4px', minHeight: 25 }}
                  onClick={() => setActiveEmptyKey(k.id)}
                >
                  {k.label}
                </button>
              ))}
            </div>

            <div>
              <label className="field-label" htmlFor="empty-headline-input">Headline</label>
              <input
                id="empty-headline-input"
                className="input"
                maxLength={60}
                value={sys.empty_states[activeEmptyKey].headline}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      empty_states: {
                        ...cur.empty_states,
                        [activeEmptyKey]: {
                          ...cur.empty_states?.[activeEmptyKey],
                          headline: e.target.value.slice(0, 60)
                        }
                      }
                    }),
                    `Updated empty ${activeEmptyKey} headline`
                  )
                }
              />
            </div>
            <div>
              <label className="field-label" htmlFor="empty-message-input">Message</label>
              <textarea
                id="empty-message-input"
                className="textarea"
                rows={2}
                maxLength={140}
                value={sys.empty_states[activeEmptyKey].message}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      empty_states: {
                        ...cur.empty_states,
                        [activeEmptyKey]: {
                          ...cur.empty_states?.[activeEmptyKey],
                          message: e.target.value.slice(0, 140)
                        }
                      }
                    }),
                    `Updated empty ${activeEmptyKey} message`
                  )
                }
              />
            </div>
            <div>
              <label className="field-label" htmlFor="empty-cta-input">Button Label</label>
              <input
                id="empty-cta-input"
                className="input"
                maxLength={32}
                value={sys.empty_states[activeEmptyKey].cta_label}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      empty_states: {
                        ...cur.empty_states,
                        [activeEmptyKey]: {
                          ...cur.empty_states?.[activeEmptyKey],
                          cta_label: e.target.value.slice(0, 32)
                        }
                      }
                    }),
                    `Updated empty ${activeEmptyKey} CTA`
                  )
                }
              />
            </div>
          </div>
        </>
      )}

      {systemScreen === 'offline' && (
        <>
          <div
            className="inspector-section"
            onClick={() => onChangeSubState?.({ offlineTab: 'offline' })}
            onFocusCapture={() => onChangeSubState?.({ offlineTab: 'offline' })}
          >
            <div className="micro-heading">Offline Banner &amp; State</div>
            <div>
              <label className="field-label" htmlFor="offline-headline-input">Offline Headline</label>
              <input
                id="offline-headline-input"
                className="input"
                maxLength={60}
                value={sys.offline_not_found.offline_headline}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      offline_not_found: { ...cur.offline_not_found, offline_headline: e.target.value.slice(0, 60) }
                    }),
                    'Updated offline headline'
                  )
                }
              />
            </div>
            <div>
              <label className="field-label" htmlFor="offline-message-input">Offline Message</label>
              <textarea
                id="offline-message-input"
                className="textarea"
                rows={2}
                maxLength={140}
                value={sys.offline_not_found.offline_message}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      offline_not_found: { ...cur.offline_not_found, offline_message: e.target.value.slice(0, 140) }
                    }),
                    'Updated offline message'
                  )
                }
              />
            </div>
            <div>
              <label className="field-label" htmlFor="offline-retry-input">Retry Button</label>
              <input
                id="offline-retry-input"
                className="input"
                maxLength={24}
                value={sys.offline_not_found.offline_retry_label}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      offline_not_found: { ...cur.offline_not_found, offline_retry_label: e.target.value.slice(0, 24) }
                    }),
                    'Updated offline retry button'
                  )
                }
              />
            </div>
          </div>

          <div
            className="inspector-section"
            onClick={() => onChangeSubState?.({ offlineTab: 'not_found' })}
            onFocusCapture={() => onChangeSubState?.({ offlineTab: 'not_found' })}
          >
            <div className="micro-heading">Missing Page (404)</div>
            <div>
              <label className="field-label" htmlFor="notfound-headline-input">Page Not Found Headline</label>
              <input
                id="notfound-headline-input"
                className="input"
                maxLength={60}
                value={sys.offline_not_found.not_found_headline}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      offline_not_found: { ...cur.offline_not_found, not_found_headline: e.target.value.slice(0, 60) }
                    }),
                    'Updated 404 headline'
                  )
                }
              />
            </div>
            <div>
              <label className="field-label" htmlFor="notfound-message-input">Page Not Found Message</label>
              <textarea
                id="notfound-message-input"
                className="textarea"
                rows={2}
                maxLength={140}
                value={sys.offline_not_found.not_found_message}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      offline_not_found: { ...cur.offline_not_found, not_found_message: e.target.value.slice(0, 140) }
                    }),
                    'Updated 404 message'
                  )
                }
              />
            </div>
            <div>
              <label className="field-label" htmlFor="notfound-cta-input">Home Button Label</label>
              <input
                id="notfound-cta-input"
                className="input"
                maxLength={28}
                value={sys.offline_not_found.not_found_cta_label}
                onChange={(e) =>
                  patchSystemScreens(
                    (cur) => ({
                      ...cur,
                      offline_not_found: { ...cur.offline_not_found, not_found_cta_label: e.target.value.slice(0, 28) }
                    }),
                    'Updated 404 CTA label'
                  )
                }
              />
            </div>
          </div>
        </>
      )}
      {systemScreen === 'legal' && subState?.legalTab === 'gdpr' && (
        <div className="inspector-section">
          <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
            <ShieldCheck size={13} color="var(--accent)" />
            <span className="micro-heading">Cookies &amp; Consent Settings</span>
          </div>
          <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 9 }}>
            <div className="switch-row">
              <div>
                <div style={{ fontSize: 12, fontWeight: 600 }}>EU Cookie Consent (GDPR)</div>
                <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 2 }}>
                  Show this consent sheet on first launch before analytics or marketing cookies load
                </div>
              </div>
              <ToggleSwitch
                checked={Boolean(project.publish.enable_gdpr_consent)}
                tone="accent"
                label="Enable EU Cookie Consent (GDPR)"
                onChange={(next) =>
                  onUpdateProject(
                    { ...project, publish: { ...project.publish, enable_gdpr_consent: next } },
                    next ? 'Enabled GDPR cookie consent' : 'Disabled GDPR cookie consent'
                  )
                }
              />
            </div>

            <div className="switch-row" style={{ paddingTop: 7, borderTop: '1px solid var(--glass-border)' }}>
              <div>
                <div style={{ fontSize: 12, fontWeight: 600 }}>California Privacy Opt-Out (CCPA)</div>
                <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 2 }}>
                  Show &ldquo;Do Not Sell or Share&rdquo; control in the Legal Center
                </div>
              </div>
              <ToggleSwitch
                checked={Boolean(project.publish.enable_ccpa_opt_out)}
                tone="accent"
                label="Enable CCPA Do Not Sell or Share"
                onChange={(next) =>
                  onUpdateProject(
                    { ...project, publish: { ...project.publish, enable_ccpa_opt_out: next } },
                    next ? 'Enabled CCPA opt-out' : 'Disabled CCPA opt-out'
                  )
                }
              />
            </div>
          </div>
        </div>
      )}

      {systemScreen === 'legal' && subState?.legalTab === 'age' && (
        <div className="inspector-section">
          <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
            <ShieldCheck size={13} color="var(--warn)" />
            <span className="micro-heading">18+ Age Gate Settings</span>
          </div>
          <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 9 }}>
            <div className="switch-row">
              <div>
                <div style={{ fontSize: 12, fontWeight: 600 }}>Require 18+ Age Verification</div>
                <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 2 }}>
                  Gate app entry for age-restricted products or adult content (syncs with Publish Store Checklist)
                </div>
              </div>
              <ToggleSwitch
                checked={(project.publish.audience_age_rating || 'general_13') === 'restricted_18'}
                tone="warn"
                label="Require 18+ age verification"
                onChange={(next) =>
                  onUpdateProject(
                    {
                      ...project,
                      publish: {
                        ...project.publish,
                        audience_age_rating: next ? 'restricted_18' : 'general_13'
                      }
                    },
                    next ? 'Enabled 18+ age gate' : 'Disabled 18+ age gate'
                  )
                }
              />
            </div>
            <div style={{ fontSize: 10.5, color: 'var(--text-soft)', lineHeight: 1.45 }}>
              Current Audience Rating:{' '}
              <strong style={{ color: 'var(--text)' }}>
                {project.publish.audience_age_rating === 'restricted_18'
                  ? '18+ Age-Restricted'
                  : project.publish.audience_age_rating === 'kids_under_13'
                    ? 'Kids / Families (Under 13)'
                    : 'General Audience (13+)'}
              </strong>
            </div>
          </div>
        </div>
      )}

      {systemScreen === 'legal' && subState?.legalTab !== 'gdpr' && subState?.legalTab !== 'age' && (
        <Suspense fallback={null}>
          <LegalPoliciesInspector
            project={project}
            activePolicyKey={
              subState?.legalTab && subState.legalTab !== 'hub'
                ? subState.legalTab
                : undefined
            }
            onSelectPolicyKey={(key) => onChangeSubState?.({ legalTab: key })}
            onUpdateProject={onUpdateProject}
          />
        </Suspense>
      )}
    </>
  );
};
