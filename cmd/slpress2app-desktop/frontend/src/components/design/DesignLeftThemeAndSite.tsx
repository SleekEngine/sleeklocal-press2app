import React, { useEffect, useState } from 'react';
import {
  ArrowRight,
  ChevronDown,
  ChevronRight,
  Database,
  Globe,
  Headphones,
  Loader2,
  Lock,
  PackageCheck,
  Pipette,
  RefreshCw,
  ShieldCheck,
  SlidersHorizontal
} from 'lucide-react';
import type { AppProject, PreviewData, ProjectMediaItem } from '../../types';
import { applyAppRename } from '../../utils/projectNaming';
import {
  deriveDarkHex,
  GRADIENT_PRESETS,
  SOLID_SWATCHES,
  THEME_MOODS,
  type ThemeMoodPreset
} from '../../utils/themeColor';
import { StudioSelect, ToggleSwitch } from '../StudioControls';
import { PhotoPickerField } from './PhotoPickerPopover';

const SUPPORT_PHONE_RE = /^[+\d\s().-]{7,20}$/;
const SUPPORT_EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
const HEX6_RE = /^#[0-9a-fA-F]{6}$/;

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
  return s.replace(/\D/g, '').length >= 7;
}

function isValidSupportEmail(val: string): boolean {
  const s = val.trim();
  if (!s) return true;
  return SUPPORT_EMAIL_RE.test(s) && !/[<>'"`]/.test(s);
}

function isValidSupportChatUrl(val: string): boolean {
  const s = val.trim();
  if (!s) return true;
  if (/[<>'"`\s]/.test(s)) return false;
  return /^https?:\/\/[^\s/$.?#].[^\s]*$/i.test(s);
}

function normalizeHexInput(raw: string): string | null {
  const clean = raw.trim().toUpperCase();
  const withHash = clean.startsWith('#') ? clean : `#${clean}`;
  return HEX6_RE.test(withHash) ? withHash : null;
}

export interface DesignLeftThemeDrawerProps {
  project: AppProject;
  projectMedia?: ProjectMediaItem[];
  customIconDataUrl?: string;
  onRefreshProjectMedia?: () => Promise<void>;
  onGoConnect?: () => void;
  onUpdateProject: (updated: AppProject, label?: string) => void;
  onSyncPhoneDark?: (wantDark: boolean) => void;
}

export const DesignLeftThemeDrawer: React.FC<DesignLeftThemeDrawerProps> = ({
  project,
  projectMedia = [],
  customIconDataUrl,
  onRefreshProjectMedia,
  onGoConnect,
  onUpdateProject,
  onSyncPhoneDark
}) => {
  const [customGradOpen, setCustomGradOpen] = useState(false);
  const [supportOpen, setSupportOpen] = useState(false);
  const [safetyOpen, setSafetyOpen] = useState(false);

  const colorStyle = project.theme.color_style === 'gradient' ? 'gradient' : 'solid';
  const gradEnd = project.theme.gradient_end_hex || '#7C3AED';
  const gradAngle: 90 | 135 | 180 =
    project.theme.gradient_angle === 90 || project.theme.gradient_angle === 180 ? project.theme.gradient_angle : 135;
  const activeDensity = project.theme.density || 'balanced';

  const [primaryHexDraft, setPrimaryHexDraft] = useState((project.theme.primary_hex || '#2563EB').toUpperCase());
  const [gradEndDraft, setGradEndDraft] = useState(gradEnd.toUpperCase());

  useEffect(() => {
    setPrimaryHexDraft((project.theme.primary_hex || '#2563EB').toUpperCase());
  }, [project.theme.primary_hex]);

  useEffect(() => {
    setGradEndDraft((project.theme.gradient_end_hex || '#7C3AED').toUpperCase());
  }, [project.theme.gradient_end_hex]);

  const [waDraft, setWaDraft] = useState(project.publish.support_whatsapp || '');
  const [phoneDraft, setPhoneDraft] = useState(project.publish.support_phone || '');
  const [emailDraft, setEmailDraft] = useState(project.publish.support_email || '');
  const [chatUrlDraft, setChatUrlDraft] = useState(project.publish.support_chat_url || '');

  useEffect(() => {
    setWaDraft(project.publish.support_whatsapp || '');
    setPhoneDraft(project.publish.support_phone || '');
    setEmailDraft(project.publish.support_email || '');
    setChatUrlDraft(project.publish.support_chat_url || '');
  }, [
    project.slug,
    project.publish.support_whatsapp,
    project.publish.support_phone,
    project.publish.support_email,
    project.publish.support_chat_url
  ]);

  const waInvalid = !isValidSupportPhone(waDraft);
  const phoneInvalid = !isValidSupportPhone(phoneDraft);
  const emailInvalid = !isValidSupportEmail(emailDraft);
  const chatUrlInvalid = !isValidSupportChatUrl(chatUrlDraft);

  const applyThemeMood = (mood: ThemeMoodPreset) => {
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

  const commitPrimaryHex = (raw: string, nextStyle?: 'solid' | 'gradient') => {
    const valid = normalizeHexInput(raw);
    if (!valid) return;
    onUpdateProject(
      {
        ...project,
        theme: {
          ...project.theme,
          primary_hex: valid,
          dark_hex: deriveDarkHex(valid),
          ...(nextStyle ? { color_style: nextStyle } : {})
        },
        publish: syncPublishIconAccent(project, valid)
      },
      'Updated brand color'
    );
  };

  const commitGradEndHex = (raw: string) => {
    const valid = normalizeHexInput(raw);
    if (!valid) return;
    onUpdateProject(
      {
        ...project,
        theme: {
          ...project.theme,
          gradient_end_hex: valid,
          color_style: 'gradient'
        }
      },
      'Updated gradient end color'
    );
  };

  const homeScr = project.screens.find((s) => s.id === 'home') || project.screens[0];
  const homeHeaderBlock =
    homeScr?.blocks.find((b) => b.type === 'header') ||
    project.screens.flatMap((s) => s.blocks).find((b) => b.type === 'header');
  const headerLogoUrl = typeof homeHeaderBlock?.props?.logo_url === 'string' ? homeHeaderBlock.props.logo_url.trim() : '';
  const globalBrandLogoUrl = headerLogoUrl || (project.theme.drawer_logo_url || '').trim();

  const applyGlobalBrandLogo = (rawUrl: string) => {
    const nextUrl = rawUrl.trim();
    const nextDisplay = nextUrl ? 'logo_text' : 'text_only';
    onUpdateProject(
      {
        ...project,
        theme: {
          ...project.theme,
          drawer_logo_url: nextUrl,
          drawer_logo_display: nextDisplay
        },
        screens: project.screens.map((scr) => ({
          ...scr,
          blocks: scr.blocks.map((blk) =>
            blk.type === 'header'
              ? {
                  ...blk,
                  props: {
                    ...(blk.props || {}),
                    logo_url: nextUrl,
                    logo_display: nextDisplay
                  }
                }
              : blk
          )
        }))
      },
      nextUrl ? 'Updated global brand logo across Header and Slide-Out Menu' : 'Cleared global brand logo'
    );
  };

  return (
    <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 8 }}>
      <div className="rail-header">
        <span>App Theme</span>
      </div>

      <div className="blocks-scroll-list" style={{ gap: 10 }}>
        {/* Identity */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
          <div className="micro-heading">Identity</div>
          <div>
            <label className="field-label" htmlFor="design-app-name-input">App Name</label>
            <input
              id="design-app-name-input"
              className="input"
              maxLength={80}
              style={{ height: 28, fontSize: 11.5 }}
              value={project.name}
              onChange={(e) => onUpdateProject(applyAppRename(project, e.target.value), 'Updated app name')}
            />
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
            <PhotoPickerField
              label="Brand Logo"
              logoMode
              projectSlug={project.slug}
              wpUrl={project.source.wp_url}
              imageUrl={globalBrandLogoUrl}
              fallbackPhoto={customIconDataUrl}
              emptyLabel="App Icon"
              helperText="Applies to your App Header and Slide-Out Menu"
              projectMedia={projectMedia}
              onRefreshProjectMedia={onRefreshProjectMedia || (async () => {})}
              onSelectPhoto={(patch) => applyGlobalBrandLogo(patch.image_url ?? '')}
              onGoConnect={onGoConnect}
            />
            {globalBrandLogoUrl !== '' && (
              <button
                type="button"
                className="btn btn-soft btn-sm"
                style={{ alignSelf: 'flex-start', height: 22, fontSize: 10.2 }}
                onClick={() => applyGlobalBrandLogo('')}
              >
                Clear Logo
              </button>
            )}
          </div>
        </div>

        {/* 6 Curated Theme Moods (compact 6px padding) */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
          <div className="micro-heading">Theme Mood</div>
          <div className="mood-grid" role="group" aria-label="Theme moods" style={{ gap: 5 }}>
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
                  style={{ padding: 6 }}
                  aria-pressed={isActive}
                  onClick={() => applyThemeMood(mood)}
                >
                  <div className="mood-preview-bar" style={{ background: mood.previewBg, height: 16 }}>
                    <span className="mood-preview-pill" style={{ background: pillBg, height: 8, width: 26 }} />
                    <span
                      style={{
                        width: 12,
                        height: 12,
                        borderRadius: 4,
                        background: mood.previewCard,
                        border: '1px solid rgba(128,128,128,0.2)'
                      }}
                    />
                  </div>
                  <div>
                    <div style={{ fontSize: 10.8, fontWeight: 600, color: 'var(--text)', lineHeight: 1.18 }}>
                      {mood.label}
                    </div>
                    <div style={{ fontSize: 9.2, color: 'var(--text-soft)', marginTop: 1 }}>{mood.tagline}</div>
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        {/* Brand Color: Solid | Gradient + Editable Hex Inputs */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 7 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
            <span className="micro-heading">Brand Color</span>
            {colorStyle === 'solid' ? (
              <input
                className="input mono"
                aria-label="Brand hex color"
                maxLength={7}
                style={{
                  width: 72,
                  height: 22,
                  padding: '0 6px',
                  fontSize: 10,
                  textAlign: 'center',
                  borderRadius: 6
                }}
                value={primaryHexDraft}
                onChange={(e) => {
                  const val = e.target.value.toUpperCase();
                  setPrimaryHexDraft(val);
                  commitPrimaryHex(val, 'solid');
                }}
                onBlur={() => setPrimaryHexDraft((project.theme.primary_hex || '#2563EB').toUpperCase())}
              />
            ) : (
              <span className="mono" style={{ fontSize: 9.5, color: 'var(--text-soft)' }}>
                {(project.theme.primary_hex || '#2563EB').toUpperCase()} → {gradEnd.toUpperCase()}
              </span>
            )}
          </div>

          <div className="seg-control" role="group" aria-label="Color style" style={{ gridTemplateColumns: '1fr 1fr' }}>
            <button
              type="button"
              className={colorStyle === 'solid' ? 'active' : ''}
              style={{ height: 24, fontSize: 11 }}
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
              style={{ height: 24, fontSize: 11 }}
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
                  value={HEX6_RE.test(project.theme.primary_hex) ? project.theme.primary_hex : '#2563EB'}
                  onChange={(e) => commitPrimaryHex(e.target.value, 'solid')}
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
                  <div className="inspector-accordion-body" style={{ paddingTop: 7, gap: 7 }}>
                    <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
                      <div style={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
                        <span style={{ fontSize: 10, color: 'var(--text-soft)', fontWeight: 500 }}>Start</span>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
                          <label
                            className="color-picker-chip"
                            title="Pick gradient start color"
                            style={{
                              borderStyle: 'solid',
                              borderColor: 'var(--glass-border-strong)',
                              background: HEX6_RE.test(project.theme.primary_hex) ? project.theme.primary_hex : '#2563EB',
                              width: 24,
                              height: 24,
                              borderRadius: 7,
                              flexShrink: 0
                            }}
                          >
                            <input
                              type="color"
                              aria-label="Gradient start color"
                              value={HEX6_RE.test(project.theme.primary_hex) ? project.theme.primary_hex : '#2563EB'}
                              onChange={(e) => commitPrimaryHex(e.target.value, 'gradient')}
                            />
                          </label>
                          <input
                            className="input mono"
                            aria-label="Gradient start hex"
                            maxLength={7}
                            style={{ height: 24, padding: '0 5px', fontSize: 10, minWidth: 0 }}
                            value={primaryHexDraft}
                            onChange={(e) => {
                              const val = e.target.value.toUpperCase();
                              setPrimaryHexDraft(val);
                              commitPrimaryHex(val, 'gradient');
                            }}
                            onBlur={() => setPrimaryHexDraft((project.theme.primary_hex || '#2563EB').toUpperCase())}
                          />
                        </div>
                      </div>

                      <div style={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
                        <span style={{ fontSize: 10, color: 'var(--text-soft)', fontWeight: 500 }}>End</span>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
                          <label
                            className="color-picker-chip"
                            title="Pick gradient end color"
                            style={{
                              borderStyle: 'solid',
                              borderColor: 'var(--glass-border-strong)',
                              background: HEX6_RE.test(gradEnd) ? gradEnd : '#7C3AED',
                              width: 24,
                              height: 24,
                              borderRadius: 7,
                              flexShrink: 0
                            }}
                          >
                            <input
                              type="color"
                              aria-label="Gradient end color"
                              value={HEX6_RE.test(gradEnd) ? gradEnd : '#7C3AED'}
                              onChange={(e) => commitGradEndHex(e.target.value)}
                            />
                          </label>
                          <input
                            className="input mono"
                            aria-label="Gradient end hex"
                            maxLength={7}
                            style={{ height: 24, padding: '0 5px', fontSize: 10, minWidth: 0 }}
                            value={gradEndDraft}
                            onChange={(e) => {
                              const val = e.target.value.toUpperCase();
                              setGradEndDraft(val);
                              commitGradEndHex(val);
                            }}
                            onBlur={() => setGradEndDraft(gradEnd.toUpperCase())}
                          />
                        </div>
                      </div>
                    </div>

                    <div
                      className="seg-control"
                      role="group"
                      aria-label="Gradient direction"
                      style={{ gridTemplateColumns: '0.98fr 1.14fr 0.92fr', gap: 4, padding: 2 }}
                    >
                      {(
                        [
                          { deg: 135 as const, label: '↘ Diagonal' },
                          { deg: 90 as const, label: '→ Horizontal' },
                          { deg: 180 as const, label: '↓ Vertical' }
                        ]
                      ).map((ang) => (
                        <button
                          key={ang.deg}
                          type="button"
                          className={gradAngle === ang.deg ? 'active' : ''}
                          style={{
                            fontSize: 9.2,
                            letterSpacing: '-0.02em',
                            minHeight: 26,
                            padding: '3px 2px',
                            whiteSpace: 'nowrap'
                          }}
                          onClick={() =>
                            onUpdateProject(
                              { ...project, theme: { ...project.theme, gradient_angle: ang.deg } },
                              `Set gradient direction to ${ang.label}`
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

        {/* Layout & Fonts (no ping-pong Navigation button — Menu is right above Theme in Left Rail) */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8, paddingTop: 4, borderTop: '1px solid var(--glass-border)' }}>
          <div className="micro-heading">Layout &amp; Fonts</div>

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
                  style={{ height: 24, fontSize: 10.5 }}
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
            <label className="field-label" htmlFor="design-typography-select">Fonts</label>
            <StudioSelect
              id="design-typography-select"
              ariaLabel="Fonts"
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
                  style={{ height: 24, fontSize: 10.5 }}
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

        {/* Floating Support Button Accordion */}
        <div className="inspector-accordion">
          <button
            type="button"
            className="inspector-accordion-trigger"
            style={{ padding: '8px 9px' }}
            aria-expanded={supportOpen}
            onClick={() => setSupportOpen((v) => !v)}
          >
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
              <Headphones size={12} color="var(--text-muted)" />
              <span>Floating Support Button</span>
            </span>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 5 }}>
              {(project.publish.support_whatsapp ||
                project.publish.support_phone ||
                project.publish.support_email ||
                project.publish.support_chat_url) && (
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
              <div>
                <label className="field-label" htmlFor="design-support-chat-url-input">Live Chat URL (Crisp / Tawk.to)</label>
                <input
                  id="design-support-chat-url-input"
                  className="input mono"
                  type="url"
                  maxLength={240}
                  aria-invalid={chatUrlInvalid}
                  placeholder="https://tawk.to/chat/your-widget"
                  value={chatUrlDraft}
                  onChange={(e) => {
                    const next = e.target.value.slice(0, 240);
                    setChatUrlDraft(next);
                    if (isValidSupportChatUrl(next)) {
                      onUpdateProject(
                        { ...project, publish: { ...project.publish, support_chat_url: next.trim() } },
                        'Updated Live Chat URL'
                      );
                    } else if (project.publish.support_chat_url) {
                      onUpdateProject(
                        { ...project, publish: { ...project.publish, support_chat_url: '' } },
                        'Cleared invalid Live Chat URL'
                      );
                    }
                  }}
                />
                {chatUrlInvalid ? (
                  <div className="field-error-hint">
                    Enter a valid https:// URL for your hosted live chat widget.
                  </div>
                ) : (
                  <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 3, lineHeight: 1.35 }}>
                    Opens your Crisp, Tawk.to, or LiveChat link cleanly in-app with zero heavy SDKs.
                  </div>
                )}
              </div>
            </div>
          )}
        </div>

        {/* Safety & AI Lock Accordion */}
        <div className="inspector-accordion">
          <button
            type="button"
            className="inspector-accordion-trigger"
            style={{ padding: '8px 9px' }}
            aria-expanded={safetyOpen}
            onClick={() => setSafetyOpen((v) => !v)}
          >
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
              <ShieldCheck size={12} color={project.locked ? 'var(--accent)' : 'var(--text-muted)'} />
              <span>Safety &amp; AI Lock</span>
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
                  <div style={{ fontSize: 11.5, fontWeight: 500, display: 'flex', alignItems: 'center', gap: 6 }}>
                    <Lock size={11} color={project.locked ? 'var(--accent)' : 'var(--text-soft)'} />
                    <span>{project.locked ? 'AI Lock: On' : 'AI Lock: Off'}</span>
                  </div>
                  <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 2 }}>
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
      </div>
    </div>
  );
};

export interface DesignLeftSiteDrawerProps {
  project: AppProject;
  previewData?: PreviewData;
  previewLoading?: boolean;
  demoMode: boolean;
  onToggleDemoMode: (demo: boolean) => void;
  onRefreshLiveData?: () => Promise<void>;
  onGoConnect?: () => void;
  notify?: (msg: string) => void;
}

export const DesignLeftSiteDrawer: React.FC<DesignLeftSiteDrawerProps> = ({
  project,
  previewData,
  previewLoading = false,
  demoMode,
  onToggleDemoMode,
  onRefreshLiveData,
  onGoConnect,
  notify
}) => {
  const [refreshing, setRefreshing] = useState(false);

  const sourceMode = project.source.mode || 'sample';
  const wpUrl = (project.source.wp_url || '').trim();
  const isConnected = sourceMode !== 'sample' && Boolean(wpUrl);

  const modeBadge =
    sourceMode === 'press_local'
      ? { label: 'Local SleekLocal Press', cls: 'badge-accent', icon: <PackageCheck size={12} color="var(--accent)" /> }
      : sourceMode === 'wp_live' && wpUrl
        ? { label: 'Live WordPress', cls: 'badge-ok', icon: <Globe size={12} color="var(--ok)" /> }
        : { label: 'Sample Preview (Offline)', cls: '', icon: <Database size={12} color="var(--text-muted)" /> };

  const counts = {
    products: previewData?.products?.length ?? 0,
    posts: previewData?.posts?.length ?? 0,
    categories: previewData?.categories?.length ?? 0,
    media: previewData?.media_count ?? 0
  };

  const handleRefresh = async () => {
    if (refreshing || previewLoading) return;
    setRefreshing(true);
    try {
      if (onRefreshLiveData) {
        await onRefreshLiveData();
      } else {
        onToggleDemoMode(false);
      }
      notify?.(isConnected ? 'Refreshed live WordPress preview data.' : 'Refreshed offline sample content.');
    } finally {
      setRefreshing(false);
    }
  };

  const isBusy = refreshing || previewLoading;

  return (
    <div style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column', gap: 9 }}>
      <div className="rail-header">
        <span>Site &amp; Data</span>
      </div>

      <div className="blocks-scroll-list" style={{ gap: 9 }}>
        {/* Active Connection Mode Card */}
        <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 7 }}>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 11.5, fontWeight: 600 }}>
              {modeBadge.icon}
              <span>Data Source</span>
            </span>
            <span className={`badge ${modeBadge.cls}`} style={{ fontSize: 9.5, padding: '2px 7px', width: 'fit-content' }}>
              {modeBadge.label}
            </span>
          </div>

          {isConnected ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
              {project.source.site_name && (
                <div style={{ fontSize: 11.5, fontWeight: 600, color: 'var(--text)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {project.source.site_name}
                </div>
              )}
              <div
                className="mono"
                title={wpUrl}
                style={{
                  fontSize: 10,
                  color: 'var(--text-soft)',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap'
                }}
              >
                {wpUrl}
              </div>
            </div>
          ) : (
            <div style={{ fontSize: 11, color: 'var(--text-muted)', lineHeight: 1.45 }}>
              Designing offline with built-in sample products and posts. Connect a local or live WordPress site anytime without losing your layout.
            </div>
          )}

          {isConnected && (
            <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap', paddingTop: 2 }}>
              {project.source.woo_store_api_ready && (
                <span className="badge badge-ok" style={{ fontSize: 9.2, padding: '1px 5px' }}>WooCommerce</span>
              )}
              <span className={`badge ${project.source.bridge_plugin_ready ? 'badge-ok' : ''}`} style={{ fontSize: 9.2, padding: '1px 5px' }}>
                {project.source.bridge_plugin_ready ? 'Companion Plugin On' : 'Browse-Only'}
              </span>
            </div>
          )}
        </div>

        {/* Synced / Loaded Counts */}
        <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 7 }}>
          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 6 }}>
            <span className="micro-heading">{!demoMode && previewData?.live ? 'Synced Live Content' : 'Preview Content'}</span>
            <span className="badge" style={{ fontSize: 9, padding: '1px 5px' }}>
              {!demoMode && previewData?.live ? 'Live' : 'Demo'}
            </span>
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 6 }}>
            {[
              { label: 'Products', value: counts.products },
              { label: 'Posts', value: counts.posts },
              { label: 'Categories', value: counts.categories },
              { label: 'Media', value: counts.media }
            ].map((item) => (
              <div
                key={item.label}
                style={{
                  padding: '7px 8px',
                  borderRadius: 8,
                  background: 'var(--recessed-bg)',
                  border: '1px solid var(--recessed-border)',
                  display: 'flex',
                  flexDirection: 'column',
                  gap: 1
                }}
              >
                <span className="mono" style={{ fontSize: 13, fontWeight: 700, color: 'var(--text)' }}>
                  {item.value}
                </span>
                <span style={{ fontSize: 9.8, color: 'var(--text-soft)' }}>{item.label}</span>
              </div>
            ))}
          </div>
        </div>

        {/* Preview Data Mode Toggle (Demo vs Live) */}
        <div className="glass-card" style={{ padding: 10, borderRadius: 11, display: 'flex', flexDirection: 'column', gap: 7 }}>
          <div className="switch-row">
            <div>
              <div style={{ fontSize: 11.5, fontWeight: 600 }}>Use Live Site Data</div>
              <div style={{ fontSize: 10, color: 'var(--text-soft)', marginTop: 1 }}>
                {isConnected
                  ? demoMode
                    ? 'Currently showing offline sample items'
                    : 'Showing real items from WordPress'
                  : 'Connect a site to preview live items'}
              </div>
            </div>
            <ToggleSwitch
              checked={!demoMode && isConnected}
              tone="accent"
              label="Preview live WordPress data"
              onChange={(wantLive) => {
                if (!isConnected) {
                  onGoConnect?.();
                  return;
                }
                onToggleDemoMode(!wantLive);
              }}
            />
          </div>

          <button
            type="button"
            className="btn btn-soft btn-sm"
            style={{ width: '100%', height: 28 }}
            disabled={isBusy}
            onClick={() => void handleRefresh()}
          >
            {isBusy ? <Loader2 size={12} className="spin" /> : <RefreshCw size={12} />}
            <span>{isBusy ? 'Refreshing...' : 'Refresh Live Data'}</span>
          </button>
        </div>

        {/* Explicit Step 1 Connect CTA */}
        {onGoConnect && (
          <button
            type="button"
            className="btn btn-primary btn-sm"
            style={{ width: '100%', height: 30, fontSize: 11.2 }}
            onClick={onGoConnect}
          >
            <span>Manage WordPress Site</span>
            <ArrowRight size={12} />
          </button>
        )}
      </div>
    </div>
  );
};
