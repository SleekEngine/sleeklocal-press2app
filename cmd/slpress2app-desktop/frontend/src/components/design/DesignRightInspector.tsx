import React, { Suspense, useEffect, useState } from 'react';
import {
  ChevronDown,
  ChevronRight,
  Headphones,
  Lock,
  Pipette,
  ShieldCheck,
  SlidersHorizontal
} from 'lucide-react';
import type { AppProject, Block, PreviewData, ProjectMediaItem, Screen, SystemScreenId } from '../../types';
import type { SystemScreenSubState } from '../phone/phoneTypes';
const SelectedBlockInspector = React.lazy(() =>
  import('./SelectedBlockInspector').then((m) => ({ default: m.SelectedBlockInspector }))
);
const SystemScreensInspector = React.lazy(() =>
  import('./SystemScreensInspector').then((m) => ({ default: m.SystemScreensInspector }))
);
import { applyAppRename } from '../../utils/projectNaming';
import {
  deriveDarkHex,
  GRADIENT_PRESETS,
  SOLID_SWATCHES,
  THEME_MOODS,
  type ThemeMoodPreset
} from '../../utils/themeColor';
import { StudioSelect, ToggleSwitch } from '../StudioControls';

const SUPPORT_PHONE_RE = /^[+\d\s().-]{7,20}$/;
const SUPPORT_EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const COMMERCE_KITS = new Set([
  'modern-shop',
  'boutique-fashion',
  'grocery-quick-add',
  'restaurant-cafe',
  'electronics-megastore'
]);

function syncPublishIconAccent(proj: AppProject, nextHex: string): AppProject['publish'] {
  const prevPrimary = (proj.theme.primary_hex || '').toLowerCase();
  const prevIconAccent = (proj.publish.icon_accent_hex || '').toLowerCase();
  if (!prevIconAccent || prevIconAccent === prevPrimary) {
    return { ...proj.publish, icon_accent_hex: nextHex };
  }
  return proj.publish;
}

function isValidSupportPhone(val: string): boolean {
  const s = val.trim();
  if (!s) return true;
  if (!SUPPORT_PHONE_RE.test(s)) return false;
  const digits = s.replace(/\D/g, '').length;
  return digits >= 7;
}

function isValidSupportEmail(val: string): boolean {
  const s = val.trim();
  if (!s) return true;
  return SUPPORT_EMAIL_RE.test(s) && !/[<>'"`]/.test(s);
}

export interface DesignRightInspectorProps {
  project: AppProject;
  screen: Screen;
  activeSystemScreen?: SystemScreenId | null;
  systemSubState?: SystemScreenSubState;
  onChangeSystemSubState?: (patch: Partial<SystemScreenSubState>) => void;
  onCloseSystemScreen?: () => void;
  onOpenNavigationPanel?: () => void;
  previewData?: PreviewData;
  projectMedia?: ProjectMediaItem[];
  customIconDataUrl?: string;
  onRefreshProjectMedia?: () => Promise<void>;
  onGoConnect?: () => void;
  selectedBlock: Block | null;
  selectedIdx: number;
  primaryHex: string;
  onSelectBlock: (id: string | null) => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onUpdateSelectedBlock: (patch: Partial<Block>) => void;
  onMoveBlock: (blockId: string, delta: -1 | 1) => void;
  onDuplicateBlock: (blockId: string) => void;
  onDeleteBlock: (blockId: string) => void;
  onSyncPhoneDark?: (wantDark: boolean) => void;
}

export const DesignRightInspector: React.FC<DesignRightInspectorProps> = ({
  project,
  screen,
  activeSystemScreen = null,
  systemSubState,
  onChangeSystemSubState,
  onCloseSystemScreen,
  onOpenNavigationPanel,
  previewData,
  projectMedia = [],
  customIconDataUrl,
  onRefreshProjectMedia,
  onGoConnect,
  selectedBlock,
  selectedIdx,
  primaryHex,
  onSelectBlock,
  onUpdateProject,
  onUpdateSelectedBlock,
  onMoveBlock,
  onDuplicateBlock,
  onDeleteBlock,
  onSyncPhoneDark
}) => {
  const [customGradOpen, setCustomGradOpen] = useState(false);
  const [supportOpen, setSupportOpen] = useState(false);
  const [safetyOpen, setSafetyOpen] = useState(false);

  // Capability-driven commerce visibility: true if connected site has WooCommerce Store API OR live products OR commerce starter kit
  const hasCommerceCapability = Boolean(
    project.source.woo_store_api_ready ||
      (previewData?.live && previewData.products.length > 0) ||
      COMMERCE_KITS.has(project.starter_kit)
  );
  const colorStyle = project.theme.color_style === 'gradient' ? 'gradient' : 'solid';
  const gradEnd = project.theme.gradient_end_hex || '#7C3AED';
  const gradAngle: 90 | 135 | 180 =
    project.theme.gradient_angle === 90 || project.theme.gradient_angle === 180 ? project.theme.gradient_angle : 135;
  const activeTabBarStyle = project.theme.tab_bar_style || 'standard';
  const activeDensity = project.theme.density || 'balanced';

  const applyThemeMood = (mood: ThemeMoodPreset) => {
    // Theme changes MUST NEVER damage existing content, images, section ordering, or per-block custom overrides!
    onUpdateProject(
      {
        ...project,
        theme: {
          ...project.theme,
          primary_hex: mood.primary_hex,
          dark_hex: mood.dark_hex,
          color_style: mood.color_style,
          gradient_end_hex: mood.gradient_end_hex,
          gradient_angle: mood.gradient_angle,
          surface_mood: mood.surface_mood,
          mode: mood.mode,
          font_preset: mood.font_preset,
          radius: mood.radius,
          density: mood.density
        },
        publish: syncPublishIconAccent(project, mood.primary_hex)
      },
      `Applied ${mood.label} mood`
    );
    onSyncPhoneDark?.(mood.mode === 'dark');
  };

  // Validated drafts for Floating Support inputs so invalid/XSS strings never activate preview FAB or export broken links.
  const [waDraft, setWaDraft] = useState(project.publish.support_whatsapp || '');
  const [phoneDraft, setPhoneDraft] = useState(project.publish.support_phone || '');
  const [emailDraft, setEmailDraft] = useState(project.publish.support_email || '');

  useEffect(() => {
    setWaDraft(project.publish.support_whatsapp || '');
    setPhoneDraft(project.publish.support_phone || '');
    setEmailDraft(project.publish.support_email || '');
  }, [project.slug, project.publish.support_whatsapp, project.publish.support_phone, project.publish.support_email]);

  const waInvalid = !isValidSupportPhone(waDraft);
  const phoneInvalid = !isValidSupportPhone(phoneDraft);
  const emailInvalid = !isValidSupportEmail(emailDraft);

  if (activeSystemScreen) {
    return (
      <Suspense fallback={<div style={{ padding: 14, fontSize: 12, color: 'var(--text-soft)' }}>Loading system screen editor…</div>}>
        <SystemScreensInspector
          project={project}
          systemScreen={activeSystemScreen}
          subState={systemSubState}
          onChangeSubState={onChangeSystemSubState}
          onUpdateProject={onUpdateProject}
          onCloseSystemScreen={() => onCloseSystemScreen?.()}
        />
      </Suspense>
    );
  }

  if (selectedBlock) {
    return (
      <Suspense fallback={<div style={{ padding: 14, fontSize: 12, color: 'var(--text-soft)' }}>Loading block inspector…</div>}>
        <SelectedBlockInspector
          project={project}
          screen={screen}
          selectedBlock={selectedBlock}
          selectedIdx={selectedIdx}
          hasCommerceCapability={hasCommerceCapability}
          projectMedia={projectMedia}
          customIconDataUrl={customIconDataUrl}
          onRefreshProjectMedia={onRefreshProjectMedia}
          onGoConnect={onGoConnect}
          onSelectBlock={onSelectBlock}
          onUpdateProject={onUpdateProject}
          onUpdateSelectedBlock={onUpdateSelectedBlock}
          onMoveBlock={onMoveBlock}
          onDuplicateBlock={onDuplicateBlock}
          onDeleteBlock={onDeleteBlock}
        />
      </Suspense>
    );
  }

  return (
              /* App Theme & Brand Inspector */
              <>
                <div className="inspector-section">
                  <div className="micro-heading">Identity</div>
                  <div>
                    <label className="field-label" htmlFor="design-app-name-input">App Name</label>
                    <input
                      id="design-app-name-input"
                      className="input"
                      maxLength={80}
                      value={project.name}
                      onChange={(e) => onUpdateProject(applyAppRename(project, e.target.value), 'Updated app name')}
                    />
                  </div>
                </div>

                {/* 6 CURATED 1-CLICK THEME MOODS (Preserves content, images, section order & block overrides) */}
                <div className="inspector-section">
                  <div className="micro-heading">Theme Mood</div>
                  <div className="mood-grid" role="group" aria-label="Theme moods">
                    {THEME_MOODS.map((mood) => {
                      const isActive =
                        project.theme.primary_hex.toLowerCase() === mood.primary_hex.toLowerCase() &&
                        (project.theme.color_style || 'solid') === mood.color_style &&
                        (project.theme.surface_mood || 'clean') === mood.surface_mood;
                      const pillBg =
                        mood.color_style === 'gradient'
                          ? `linear-gradient(${mood.gradient_angle}deg, ${mood.primary_hex}, ${mood.gradient_end_hex})`
                          : mood.primary_hex;
                      return (
                        <button
                          key={mood.id}
                          type="button"
                          className={`mood-card ${isActive ? 'active' : ''}`}
                          aria-pressed={isActive}
                          onClick={() => applyThemeMood(mood)}
                        >
                          <div className="mood-preview-bar" style={{ background: mood.previewBg }}>
                            <span className="mood-preview-pill" style={{ background: pillBg }} />
                            <span
                              style={{
                                width: 14,
                                height: 14,
                                borderRadius: 4,
                                background: mood.previewCard,
                                border: '1px solid rgba(128,128,128,0.2)'
                              }}
                            />
                          </div>
                          <div>
                            <div style={{ fontSize: 11, fontWeight: 600, color: 'var(--text)', lineHeight: 1.2 }}>
                              {mood.label}
                            </div>
                            <div style={{ fontSize: 9.5, color: 'var(--text-soft)', marginTop: 1 }}>{mood.tagline}</div>
                          </div>
                        </button>
                      );
                    })}
                  </div>
                </div>

                {/* COLOR STYLE: SOLID | GRADIENT + CURATED PRESETS + COLLAPSIBLE CUSTOMIZE */}
                <div className="inspector-section">
                  <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                    <span className="micro-heading">Brand Color</span>
                    <span className="hex-readout mono">{project.theme.primary_hex.toUpperCase()}</span>
                  </div>
                  <div className="seg-control" role="group" aria-label="Color style" style={{ gridTemplateColumns: '1fr 1fr' }}>
                    <button
                      type="button"
                      className={colorStyle === 'solid' ? 'active' : ''}
                      onClick={() =>
                        onUpdateProject(
                          { ...project, theme: { ...project.theme, color_style: 'solid' } },
                          'Switched to Solid color'
                        )
                      }
                    >
                      Solid
                    </button>
                    <button
                      type="button"
                      className={colorStyle === 'gradient' ? 'active' : ''}
                      onClick={() =>
                        onUpdateProject(
                          {
                            ...project,
                            theme: {
                              ...project.theme,
                              color_style: 'gradient',
                              gradient_end_hex: project.theme.gradient_end_hex || '#7C3AED',
                              gradient_angle: project.theme.gradient_angle || 135
                            }
                          },
                          'Switched to Gradient color'
                        )
                      }
                    >
                      Gradient
                    </button>
                  </div>

                  {colorStyle === 'solid' ? (
                    <div className="swatch-row">
                      {SOLID_SWATCHES.map((sw) => (
                        <button
                          key={sw.hex}
                          type="button"
                          className={`swatch ${project.theme.primary_hex.toLowerCase() === sw.hex.toLowerCase() ? 'active' : ''}`}
                          style={{ background: sw.hex }}
                          title={`${sw.name} (${sw.hex})`}
                          aria-label={`Select primary brand color ${sw.name}`}
                          onClick={() =>
                            onUpdateProject(
                              {
                                ...project,
                                theme: {
                                  ...project.theme,
                                  primary_hex: sw.hex,
                                  dark_hex: sw.dark,
                                  color_style: 'solid'
                                },
                                publish: syncPublishIconAccent(project, sw.hex)
                              },
                              `Changed brand color to ${sw.name}`
                            )
                          }
                        />
                      ))}
                      <label className="color-picker-chip" title="Pick custom brand color">
                        <Pipette size={11} />
                        <input
                          type="color"
                          aria-label="Pick custom primary brand color"
                          value={/^#[0-9a-fA-F]{6}$/.test(project.theme.primary_hex) ? project.theme.primary_hex : '#2563EB'}
                          onChange={(e) => {
                            const hex = e.target.value.toUpperCase();
                            onUpdateProject(
                              {
                                ...project,
                                theme: {
                                  ...project.theme,
                                  primary_hex: hex,
                                  dark_hex: deriveDarkHex(hex),
                                  color_style: 'solid'
                                },
                                publish: syncPublishIconAccent(project, hex)
                              },
                              'Picked custom brand color'
                            );
                          }}
                        />
                      </label>
                    </div>
                  ) : (
                    <>
                      <div className="gradient-grid" role="group" aria-label="Gradient presets">
                        {GRADIENT_PRESETS.map((gp) => {
                          const isActive =
                            project.theme.primary_hex.toLowerCase() === gp.start.toLowerCase() &&
                            gradEnd.toLowerCase() === gp.end.toLowerCase();
                          return (
                            <button
                              key={gp.id}
                              type="button"
                              className={`gradient-chip ${isActive ? 'active' : ''}`}
                              style={{ background: `linear-gradient(${gp.angle}deg, ${gp.start}, ${gp.end})` }}
                              title={`${gp.name} (${gp.start} → ${gp.end})`}
                              aria-label={`Select ${gp.name} gradient`}
                              onClick={() =>
                                onUpdateProject(
                                  {
                                    ...project,
                                    theme: {
                                      ...project.theme,
                                      primary_hex: gp.start,
                                      dark_hex: gp.dark,
                                      color_style: 'gradient',
                                      gradient_end_hex: gp.end,
                                      gradient_angle: gp.angle
                                    },
                                    publish: syncPublishIconAccent(project, gp.start)
                                  },
                                  `Applied ${gp.name} gradient`
                                )
                              }
                            />
                          );
                        })}
                      </div>

                      {/* Advanced 2-stop gradient & angle tucked cleanly under Customize */}
                      <div className="inspector-accordion">
                        <button
                          type="button"
                          className="inspector-accordion-trigger"
                          style={{ padding: '7px 9px', fontSize: 11 }}
                          aria-expanded={customGradOpen}
                          onClick={() => setCustomGradOpen((v) => !v)}
                        >
                          <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                            <SlidersHorizontal size={11} />
                            <span>Customize Gradient</span>
                          </span>
                          {customGradOpen ? <ChevronDown size={12} /> : <ChevronRight size={12} />}
                        </button>
                        {customGradOpen && (
                          <div className="inspector-accordion-body">
                            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8, marginTop: 6 }}>
                              <label style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 11, color: 'var(--text-muted)' }}>
                                <input
                                  type="color"
                                  aria-label="Gradient start color"
                                  value={/^#[0-9a-fA-F]{6}$/.test(project.theme.primary_hex) ? project.theme.primary_hex : '#2563EB'}
                                  onChange={(e) => {
                                    const hex = e.target.value.toUpperCase();
                                    onUpdateProject(
                                      {
                                        ...project,
                                        theme: {
                                          ...project.theme,
                                          primary_hex: hex,
                                          dark_hex: deriveDarkHex(hex),
                                          color_style: 'gradient'
                                        },
                                        publish: syncPublishIconAccent(project, hex)
                                      },
                                      'Updated gradient start'
                                    );
                                  }}
                                />
                                <span>Start</span>
                              </label>
                              <label style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 11, color: 'var(--text-muted)' }}>
                                <input
                                  type="color"
                                  aria-label="Gradient end color"
                                  value={/^#[0-9a-fA-F]{6}$/.test(gradEnd) ? gradEnd : '#7C3AED'}
                                  onChange={(e) =>
                                    onUpdateProject(
                                      {
                                        ...project,
                                        theme: {
                                          ...project.theme,
                                          gradient_end_hex: e.target.value.toUpperCase(),
                                          color_style: 'gradient'
                                        }
                                      },
                                      'Updated gradient end'
                                    )
                                  }
                                />
                                <span>End</span>
                              </label>
                            </div>
                            <div className="seg-control" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                              {(
                                [
                                  { deg: 135 as const, label: 'Diagonal' },
                                  { deg: 90 as const, label: 'Left to Right' },
                                  { deg: 180 as const, label: 'Top to Bottom' }
                                ]
                              ).map((ang) => (
                                <button
                                  key={ang.deg}
                                  type="button"
                                  className={gradAngle === ang.deg ? 'active' : ''}
                                  style={{ fontSize: 10.5, height: 24 }}
                                  onClick={() =>
                                    onUpdateProject(
                                      { ...project, theme: { ...project.theme, gradient_angle: ang.deg } },
                                      `Set gradient angle ${ang.deg}°`
                                    )
                                  }
                                >
                                  {ang.label}
                                </button>
                              ))}
                            </div>
                          </div>
                        )}
                      </div>
                    </>
                  )}
                </div>

                {/* VISUAL TAB BAR STYLE + SPACING DENSITY + TYPOGRAPHY + RADIUS */}
                <div className="inspector-section">
                  <div className="micro-heading">Layout & Typography</div>

                  {onOpenNavigationPanel && (() => {
                    const navMode =
                      project.theme.navigation_mode === 'drawer_only'
                        ? 'Drawer Only'
                        : project.theme.navigation_mode === 'tabs_drawer' || project.theme.drawer_enabled
                          ? 'Tabs + Drawer'
                          : 'Bottom Tabs';
                    const styleMap: Record<string, string> = {
                      standard: 'Classic',
                      floating_pill: 'Floating Pill',
                      active_pill: 'Active Pill',
                      top_line: 'Top Line',
                      dot: 'Dot',
                      center_action: 'Center Action'
                    };
                    const summary =
                      navMode === 'Drawer Only'
                        ? 'Drawer Only'
                        : `${navMode} · ${styleMap[activeTabBarStyle] || 'Classic'}`;
                    return (
                      <div className="switch-row">
                        <div style={{ minWidth: 0 }}>
                          <div style={{ fontSize: 12, color: 'var(--text-muted)', fontWeight: 500 }}>Navigation &amp; Menu</div>
                          <div style={{ fontSize: 10.2, color: 'var(--text-soft)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                            {summary}
                          </div>
                        </div>
                        <button
                          type="button"
                          className="btn btn-soft btn-sm"
                          style={{ height: 24, padding: '0 9px', fontSize: 10.5, flexShrink: 0 }}
                          onClick={onOpenNavigationPanel}
                        >
                          Edit
                        </button>
                      </div>
                    );
                  })()}

                  <div>
                    <span className="field-label" id="design-density-label">Spacing Density</span>
                    <div className="seg-control" role="group" aria-labelledby="design-density-label" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                      {(
                        [
                          { id: 'compact', label: 'Compact' },
                          { id: 'balanced', label: 'Balanced' },
                          { id: 'airy', label: 'Airy' }
                        ] as const
                      ).map((d) => (
                        <button
                          key={d.id}
                          type="button"
                          className={activeDensity === d.id ? 'active' : ''}
                          onClick={() =>
                            onUpdateProject(
                              { ...project, theme: { ...project.theme, density: d.id } },
                              `Set spacing density to ${d.label}`
                            )
                          }
                        >
                          {d.label}
                        </button>
                      ))}
                    </div>
                  </div>

                  <div>
                    <label className="field-label" htmlFor="design-typography-select">Typography</label>
                    <StudioSelect
                      id="design-typography-select"
                      ariaLabel="Typography"
                      value={project.theme.font_preset}
                      onChange={(v) =>
                        onUpdateProject({ ...project, theme: { ...project.theme, font_preset: v } }, 'Changed typography')
                      }
                      options={[
                        { value: 'Inter Clean', label: 'Inter Clean (Swiss Modern)' },
                        { value: 'Editorial Serif', label: 'Editorial Serif (Boutique)' },
                        { value: 'Geometric Sans', label: 'Geometric Sans (Retail)' }
                      ]}
                    />
                  </div>

                  <div>
                    <span className="field-label" id="design-radius-label">Card Corners</span>
                    <div className="seg-control" role="group" aria-labelledby="design-radius-label" style={{ gridTemplateColumns: '1fr 1fr 1fr' }}>
                      {[
                        { id: 'sharp', label: 'Sharp' },
                        { id: 'soft', label: 'Soft' },
                        { id: 'pill', label: 'Pill' }
                      ].map((r) => (
                        <button
                          key={r.id}
                          type="button"
                          className={project.theme.radius === r.id ? 'active' : ''}
                          onClick={() =>
                            onUpdateProject({ ...project, theme: { ...project.theme, radius: r.id } }, 'Updated corners')
                          }
                        >
                          {r.label}
                        </button>
                      ))}
                    </div>
                  </div>
                </div>

                {/* COLLAPSIBLE ACCORDION: FLOATING SUPPORT BUTTON (Progressive disclosure — zero clutter!) */}
                <div className="inspector-accordion">
                  <button
                    type="button"
                    className="inspector-accordion-trigger"
                    aria-expanded={supportOpen}
                    onClick={() => setSupportOpen((v) => !v)}
                  >
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                      <Headphones size={12} color="var(--text-muted)" />
                      <span>Floating Support Button</span>
                    </span>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                      {(project.publish.support_whatsapp || project.publish.support_phone || project.publish.support_email) && (
                        <span className="badge badge-ok" style={{ fontSize: 9.5, padding: '1px 6px' }}>On</span>
                      )}
                      {supportOpen ? <ChevronDown size={13} /> : <ChevronRight size={13} />}
                    </span>
                  </button>
                  {supportOpen && (
                    <div className="inspector-accordion-body" style={{ paddingTop: 8 }}>
                      <div>
                        <label className="field-label" htmlFor="design-support-wa-input">WhatsApp Number</label>
                        <input
                          id="design-support-wa-input"
                          className="input mono"
                          maxLength={24}
                          aria-invalid={waInvalid}
                          placeholder="e.g. +1 555 123 4567"
                          value={waDraft}
                          onChange={(e) => {
                            const next = e.target.value.slice(0, 24);
                            setWaDraft(next);
                            if (isValidSupportPhone(next)) {
                              onUpdateProject(
                                { ...project, publish: { ...project.publish, support_whatsapp: next.trim() } },
                                'Updated Support WhatsApp'
                              );
                            } else if (project.publish.support_whatsapp) {
                              onUpdateProject(
                                { ...project, publish: { ...project.publish, support_whatsapp: '' } },
                                'Cleared invalid Support WhatsApp'
                              );
                            }
                          }}
                        />
                        {waInvalid && (
                          <div className="field-error-hint">
                            Enter a valid phone number (7–20 digits, +, spaces, hyphens, or parentheses only).
                          </div>
                        )}
                      </div>
                      <div>
                        <label className="field-label" htmlFor="design-support-phone-input">Support Phone Number</label>
                        <input
                          id="design-support-phone-input"
                          className="input mono"
                          maxLength={24}
                          aria-invalid={phoneInvalid}
                          placeholder="e.g. +1 555 987 6543"
                          value={phoneDraft}
                          onChange={(e) => {
                            const next = e.target.value.slice(0, 24);
                            setPhoneDraft(next);
                            if (isValidSupportPhone(next)) {
                              onUpdateProject(
                                { ...project, publish: { ...project.publish, support_phone: next.trim() } },
                                'Updated Support Phone'
                              );
                            } else if (project.publish.support_phone) {
                              onUpdateProject(
                                { ...project, publish: { ...project.publish, support_phone: '' } },
                                'Cleared invalid Support Phone'
                              );
                            }
                          }}
                        />
                        {phoneInvalid && (
                          <div className="field-error-hint">
                            Enter a valid phone number (7–20 digits, +, spaces, hyphens, or parentheses only).
                          </div>
                        )}
                      </div>
                      <div>
                        <label className="field-label" htmlFor="design-support-email-input">Support Email Address</label>
                        <input
                          id="design-support-email-input"
                          className="input"
                          type="email"
                          maxLength={120}
                          aria-invalid={emailInvalid}
                          placeholder="support@yourstore.com"
                          value={emailDraft}
                          onChange={(e) => {
                            const next = e.target.value.slice(0, 120);
                            setEmailDraft(next);
                            if (isValidSupportEmail(next)) {
                              onUpdateProject(
                                { ...project, publish: { ...project.publish, support_email: next.trim() } },
                                'Updated Support Email'
                              );
                            } else if (project.publish.support_email) {
                              onUpdateProject(
                                { ...project, publish: { ...project.publish, support_email: '' } },
                                'Cleared invalid Support Email'
                              );
                            }
                          }}
                        />
                        {emailInvalid && (
                          <div className="field-error-hint">
                            Enter a valid email address (e.g. support@yourstore.com).
                          </div>
                        )}
                      </div>
                    </div>
                  )}
                </div>

                {/* COLLAPSIBLE ACCORDION: SAFETY & AI LOCK */}
                <div className="inspector-accordion">
                  <button
                    type="button"
                    className="inspector-accordion-trigger"
                    aria-expanded={safetyOpen}
                    onClick={() => setSafetyOpen((v) => !v)}
                  >
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
                      <ShieldCheck size={12} color={project.locked ? 'var(--accent)' : 'var(--text-muted)'} />
                      <span>Safety & AI Lock</span>
                    </span>
                    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
                      <span className={`badge ${project.locked ? 'badge-accent' : ''}`} style={{ fontSize: 9.5, padding: '1px 6px' }}>
                        {project.locked ? 'Locked' : 'Open'}
                      </span>
                      {safetyOpen ? <ChevronDown size={13} /> : <ChevronRight size={13} />}
                    </span>
                  </button>
                  {safetyOpen && (
                    <div className="inspector-accordion-body" style={{ paddingTop: 8 }}>
                      <div className="switch-row">
                        <div>
                          <div style={{ fontSize: 12, fontWeight: 500, display: 'flex', alignItems: 'center', gap: 6 }}>
                            <Lock size={12} color={project.locked ? 'var(--accent)' : 'var(--text-soft)'} />
                            <span>{project.locked ? 'AI Lock: On' : 'AI Lock: Off'}</span>
                          </div>
                          <div style={{ fontSize: 10.5, color: 'var(--text-soft)', marginTop: 2 }}>
                            {project.locked ? 'Protected from external AI edits' : 'Connected AI tools can edit'}
                          </div>
                        </div>
                        <ToggleSwitch
                          checked={project.locked}
                          tone="accent"
                          label="App AI Lock"
                          onChange={(next) =>
                            onUpdateProject({ ...project, locked: next }, next ? 'Protected app from AI edits' : 'Unlocked app')
                          }
                        />
                      </div>
                    </div>
                  )}
                </div>
              </>
            );
};
