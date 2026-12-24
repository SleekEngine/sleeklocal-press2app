import type { BlockSpacing, BlockVisualStyle, ThemeConfig } from '../types';

export interface ThemeMoodPreset {
  id: string;
  label: string;
  tagline: string;
  primary_hex: string;
  dark_hex: string;
  color_style: 'solid' | 'gradient';
  gradient_end_hex: string;
  gradient_angle: 90 | 135 | 180;
  surface_mood: 'clean' | 'warm_paper' | 'midnight' | 'tinted';
  mode: 'light' | 'dark' | 'system';
  font_preset: string;
  radius: 'sharp' | 'soft' | 'pill';
  density: 'compact' | 'balanced' | 'airy';
  previewBg: string;
  previewCard: string;
}

export interface SolidSwatch {
  name: string;
  hex: string;
  dark: string;
}

export interface GradientPreset {
  id: string;
  name: string;
  start: string;
  end: string;
  dark: string;
  angle: 90 | 135 | 180;
}

export interface DensityTokens {
  sectionGap: number;
  cardPad: number;
  cardGap: number;
  heroPad: number;
}

export interface SurfaceMoodPalette {
  screenBg: string;
  cardBg: string;
  cardBorder: string;
  subtleBg: string;
  text: string;
  muted: string;
  tabBg: string;
  tabBorder: string;
}

export const SOLID_SWATCHES: SolidSwatch[] = [
  { name: 'Royal Blue', hex: '#2563EB', dark: '#60A5FA' },
  { name: 'Indigo', hex: '#4F46E5', dark: '#818CF8' },
  { name: 'Emerald', hex: '#059669', dark: '#34D399' },
  { name: 'Teal', hex: '#0D9488', dark: '#2DD4BF' },
  { name: 'Rose', hex: '#E11D48', dark: '#FB7185' },
  { name: 'Amber', hex: '#B45309', dark: '#FBBF24' },
  { name: 'Violet', hex: '#7C3AED', dark: '#A78BFA' },
];

export const GRADIENT_PRESETS: GradientPreset[] = [
  { id: 'royal-pulse', name: 'Royal Pulse', start: '#2563EB', end: '#7C3AED', dark: '#60A5FA', angle: 135 },
  { id: 'ocean-sky', name: 'Ocean Sky', start: '#0284C7', end: '#2563EB', dark: '#38BDF8', angle: 135 },
  { id: 'coral-sunset', name: 'Coral Sunset', start: '#E11D48', end: '#C2410C', dark: '#FB7185', angle: 135 },
  { id: 'emerald-mint', name: 'Emerald Mint', start: '#059669', end: '#0D9488', dark: '#34D399', angle: 135 },
  { id: 'indigo-bloom', name: 'Indigo Bloom', start: '#4F46E5', end: '#9333EA', dark: '#818CF8', angle: 135 },
  { id: 'graphite-slate', name: 'Graphite Slate', start: '#1E293B', end: '#475569', dark: '#94A3B8', angle: 135 },
];

export const THEME_MOODS: ThemeMoodPreset[] = [
  {
    id: 'clean-swiss',
    label: 'Clean Swiss',
    tagline: 'Crisp white & cobalt',
    primary_hex: '#2563EB',
    dark_hex: '#60A5FA',
    color_style: 'solid',
    gradient_end_hex: '#7C3AED',
    gradient_angle: 135,
    surface_mood: 'clean',
    mode: 'light',
    font_preset: 'Inter Clean',
    radius: 'soft',
    density: 'balanced',
    previewBg: '#F6F7F9',
    previewCard: '#FFFFFF',
  },
  {
    id: 'royal-commerce',
    label: 'Royal Commerce',
    tagline: 'Blue-violet gradient',
    primary_hex: '#2563EB',
    dark_hex: '#60A5FA',
    color_style: 'gradient',
    gradient_end_hex: '#7C3AED',
    gradient_angle: 135,
    surface_mood: 'clean',
    mode: 'light',
    font_preset: 'Inter Clean',
    radius: 'soft',
    density: 'balanced',
    previewBg: '#F4F6FB',
    previewCard: '#FFFFFF',
  },
  {
    id: 'warm-editorial',
    label: 'Warm Editorial',
    tagline: 'Paper & serif warmth',
    primary_hex: '#C2410C',
    dark_hex: '#FB923C',
    color_style: 'solid',
    gradient_end_hex: '#EA580C',
    gradient_angle: 135,
    surface_mood: 'warm_paper',
    mode: 'light',
    font_preset: 'Editorial Serif',
    radius: 'soft',
    density: 'airy',
    previewBg: '#FAF8F5',
    previewCard: '#FFFDF9',
  },
  {
    id: 'emerald-fresh',
    label: 'Emerald Fresh',
    tagline: 'Mint-tinted modern',
    primary_hex: '#059669',
    dark_hex: '#34D399',
    color_style: 'gradient',
    gradient_end_hex: '#0D9488',
    gradient_angle: 135,
    surface_mood: 'tinted',
    mode: 'light',
    font_preset: 'Geometric Sans',
    radius: 'soft',
    density: 'balanced',
    previewBg: '#F2F8F6',
    previewCard: '#FFFFFF',
  },
  {
    id: 'sunset-vibrant',
    label: 'Sunset Vibrant',
    tagline: 'Energetic coral pop',
    primary_hex: '#E11D48',
    dark_hex: '#FB7185',
    color_style: 'gradient',
    gradient_end_hex: '#C2410C',
    gradient_angle: 135,
    surface_mood: 'clean',
    mode: 'light',
    font_preset: 'Geometric Sans',
    radius: 'pill',
    density: 'balanced',
    previewBg: '#FDF6F7',
    previewCard: '#FFFFFF',
  },
  {
    id: 'obsidian-pro',
    label: 'Obsidian Pro',
    tagline: 'Deep dark flagship',
    primary_hex: '#2563EB',
    dark_hex: '#60A5FA',
    color_style: 'solid',
    gradient_end_hex: '#4F46E5',
    gradient_angle: 135,
    surface_mood: 'midnight',
    mode: 'dark',
    font_preset: 'Inter Clean',
    radius: 'soft',
    density: 'compact',
    previewBg: '#090C12',
    previewCard: '#141925',
  },
];

function parseHexRGB(hex: string): [number, number, number] {
  const clean = (hex || '').replace('#', '').trim();
  const full = clean.length === 3 ? clean.split('').map((c) => c + c).join('') : clean;
  if (!/^[0-9a-fA-F]{6}$/.test(full)) {
    return [37, 99, 235]; // #2563EB fallback
  }
  return [
    parseInt(full.slice(0, 2), 16),
    parseInt(full.slice(2, 4), 16),
    parseInt(full.slice(4, 6), 16),
  ];
}

function rgbToHex(r: number, g: number, b: number): string {
  const clamp = (v: number) => Math.max(0, Math.min(255, Math.round(v)));
  return (
    '#' +
    [clamp(r), clamp(g), clamp(b)]
      .map((n) => n.toString(16).padStart(2, '0'))
      .join('')
      .toUpperCase()
  );
}

export function relativeLuminance(hex: string): number {
  const rgb = parseHexRGB(hex).map((v) => {
    const s = v / 255;
    return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4);
  });
  return 0.2126 * rgb[0] + 0.7152 * rgb[1] + 0.0722 * rgb[2];
}

export function contrastRatio(hexA: string, hexB: string): number {
  const l1 = relativeLuminance(hexA);
  const l2 = relativeLuminance(hexB);
  const lighter = Math.max(l1, l2);
  const darker = Math.min(l1, l2);
  return (lighter + 0.05) / (darker + 0.05);
}

/**
 * Computes WCAG 2.2 AA readable foreground ink (#FFFFFF or #0F172A) for any solid background hex.
 */
export function pickContrastInk(bgHex: string): '#FFFFFF' | '#0F172A' {
  const onWhite = contrastRatio(bgHex, '#FFFFFF');
  const onDark = contrastRatio(bgHex, '#0F172A');
  return onWhite >= onDark ? '#FFFFFF' : '#0F172A';
}

/**
 * Checks 5 sample stops along a linear gradient (0%, 25%, 50%, 75%, 100%) so text stays crisp
 * across every stop without ever placing a sticker box behind button/badge text.
 * If neither pure white nor dark slate clears 4.5:1 on a custom gradient, signals `needsDarkVeil`
 * so `buildAccentFill` smoothly deepens the whole gradient fill instead of boxing the text.
 */
export function pickGradientInk(startHex: string, endHex: string): {
  ink: '#FFFFFF' | '#0F172A';
  minContrast: number;
  needsScrim: boolean;
  scrimBg: string;
  needsDarkVeil: boolean;
} {
  const a = parseHexRGB(startHex);
  const b = parseHexRGB(endHex);
  const stops = [0, 0.25, 0.5, 0.75, 1].map((t) =>
    rgbToHex(a[0] + (b[0] - a[0]) * t, a[1] + (b[1] - a[1]) * t, a[2] + (b[2] - a[2]) * t)
  );
  const minWhite = Math.min(...stops.map((hex) => contrastRatio(hex, '#FFFFFF')));
  const minDark = Math.min(...stops.map((hex) => contrastRatio(hex, '#0F172A')));
  if (minDark >= 4.5 && minDark > minWhite + 1.2) {
    return {
      ink: '#0F172A',
      minContrast: minDark,
      needsScrim: false,
      scrimBg: 'transparent',
      needsDarkVeil: false,
    };
  }
  return {
    ink: '#FFFFFF',
    minContrast: minWhite,
    needsScrim: false,
    scrimBg: 'transparent',
    needsDarkVeil: minWhite < 4.5,
  };
}

export function deriveDarkHex(primaryHex: string): string {
  const [r, g, b] = parseHexRGB(primaryHex);
  // Lighten progressively so accent text/icons always clear >= 4.5:1 on dark #141821/#0A0C10 surfaces
  for (let mix = 0.34; mix <= 0.72; mix += 0.04) {
    const candidate = rgbToHex(r + (255 - r) * mix, g + (255 - g) * mix, b + (255 - b) * mix);
    if (contrastRatio(candidate, '#141821') >= 4.5) {
      return candidate;
    }
  }
  return rgbToHex(r + (255 - r) * 0.72, g + (255 - g) * 0.72, b + (255 - b) * 0.72);
}

function computeDarkVeilAlpha(startHex: string, endHex: string): number {
  const a = parseHexRGB(startHex);
  const b = parseHexRGB(endHex);
  const stops = [0, 0.25, 0.5, 0.75, 1].map((t) => [
    a[0] + (b[0] - a[0]) * t,
    a[1] + (b[1] - a[1]) * t,
    a[2] + (b[2] - a[2]) * t
  ]);
  const veil: [number, number, number] = [15, 23, 42];
  for (let alpha = 0.24; alpha <= 0.62; alpha += 0.04) {
    const minC = Math.min(
      ...stops.map(([sr, sg, sb]) => {
        const blended = rgbToHex(
          sr * (1 - alpha) + veil[0] * alpha,
          sg * (1 - alpha) + veil[1] * alpha,
          sb * (1 - alpha) + veil[2] * alpha
        );
        return contrastRatio(blended, '#FFFFFF');
      })
    );
    if (minC >= 4.5) {
      return Number(alpha.toFixed(2));
    }
  }
  return 0.62;
}

export interface AccentFillResult {
  isGradient: boolean;
  solidHex: string;
  background: string;
  ink: '#FFFFFF' | '#0F172A';
  needsScrim: boolean;
  scrimBg: string;
}

/**
 * Deepens a brand color cleanly until pure white (#FFFFFF) achieves >= 4.8:1 WCAG AA contrast,
 * preventing blinding neon pastel "brand" tab bars in Dark Mode.
 */
export function deepenBrandSurfaceForWhite(hex: string): string {
  const [r, g, b] = parseHexRGB(hex);
  if (contrastRatio(rgbToHex(r, g, b), '#FFFFFF') >= 4.8) {
    return rgbToHex(r, g, b);
  }
  const target: [number, number, number] = [11, 18, 32];
  for (let t = 0.14; t <= 0.85; t += 0.06) {
    const cand = rgbToHex(
      r * (1 - t) + target[0] * t,
      g * (1 - t) + target[1] * t,
      b * (1 - t) + target[2] * t
    );
    if (contrastRatio(cand, '#FFFFFF') >= 4.8) {
      return cand;
    }
  }
  return '#0F172A';
}

export function buildAccentFill(
  theme: ThemeConfig | undefined,
  phoneDark: boolean,
  blockAccentOverride?: string
): AccentFillResult {
  const override = (blockAccentOverride || '').trim();
  if (override) {
    const ink = pickContrastInk(override);
    return {
      isGradient: false,
      solidHex: override,
      background: override,
      ink,
      needsScrim: false,
      scrimBg: 'transparent',
    };
  }
  const basePrimary = theme?.primary_hex || '#2563EB';
  let solidHex = phoneDark ? (theme?.dark_hex || deriveDarkHex(basePrimary)) : basePrimary;
  if (phoneDark && contrastRatio(solidHex, '#151A25') < 4.5) {
    solidHex = deriveDarkHex(basePrimary);
  }
  const isGrad = (theme?.color_style || 'solid') === 'gradient';
  if (isGrad) {
    const startHex = basePrimary;
    const endHex = theme?.gradient_end_hex || '#7C3AED';
    const angle = theme?.gradient_angle === 90 || theme?.gradient_angle === 180 ? theme.gradient_angle : 135;
    const gradInk = pickGradientInk(startHex, endHex);
    const baseGrad = `linear-gradient(${angle}deg, ${startHex} 0%, ${endHex} 100%)`;
    const veilAlpha = gradInk.needsDarkVeil ? computeDarkVeilAlpha(startHex, endHex) : 0;
    return {
      isGradient: true,
      solidHex,
      background: gradInk.needsDarkVeil
        ? `linear-gradient(rgba(15, 23, 42, ${veilAlpha}), rgba(15, 23, 42, ${veilAlpha})), ${baseGrad}`
        : baseGrad,
      ink: gradInk.ink,
      needsScrim: false,
      scrimBg: 'transparent',
    };
  }
  const ink = pickContrastInk(solidHex);
  return {
    isGradient: false,
    solidHex,
    background: solidHex,
    ink,
    needsScrim: false,
    scrimBg: 'transparent',
  };
}

export function getDensityTokens(density?: string): DensityTokens {
  switch (density) {
    case 'compact':
      return { sectionGap: 8, cardPad: 9, cardGap: 7, heroPad: 11 };
    case 'airy':
      return { sectionGap: 16, cardPad: 14, cardGap: 11, heroPad: 17 };
    default:
      return { sectionGap: 11, cardPad: 11, cardGap: 9, heroPad: 14 };
  }
}

export function getSurfaceMoodPalette(mood: string | undefined, phoneDark: boolean): SurfaceMoodPalette {
  const effectiveDark = phoneDark || mood === 'midnight';
  if (effectiveDark) {
    const isMidnight = mood === 'midnight';
    return {
      screenBg: isMidnight ? '#0E1118' : '#11151E',
      cardBg: isMidnight ? '#161B26' : '#181D29',
      cardBorder: 'rgba(255, 255, 255, 0.09)',
      subtleBg: 'rgba(255, 255, 255, 0.06)',
      text: '#F8FAFC',
      muted: '#94A3B8',
      tabBg: isMidnight ? '#121621' : '#151A25',
      tabBorder: 'rgba(255, 255, 255, 0.09)',
    };
  }
  if (mood === 'warm_paper') {
    return {
      screenBg: '#FAF8F5',
      cardBg: '#FFFDF9',
      cardBorder: 'rgba(120, 90, 60, 0.12)',
      subtleBg: '#F3EFE8',
      text: '#1C1917',
      muted: '#57534E',
      tabBg: '#FFFDF9',
      tabBorder: 'rgba(120, 90, 60, 0.12)',
    };
  }
  if (mood === 'tinted') {
    return {
      screenBg: '#F3F7F8',
      cardBg: '#FFFFFF',
      cardBorder: 'rgba(15, 23, 42, 0.09)',
      subtleBg: '#E7F0F2',
      text: '#0F172A',
      muted: '#475569',
      tabBg: '#FFFFFF',
      tabBorder: 'rgba(15, 23, 42, 0.09)',
    };
  }
  return {
    screenBg: '#F6F7F9',
    cardBg: '#FFFFFF',
    cardBorder: 'rgba(15, 23, 42, 0.09)',
    subtleBg: '#ECEFF4',
    text: '#0F172A',
    muted: '#475569',
    tabBg: '#FFFFFF',
    tabBorder: 'rgba(15, 23, 42, 0.09)',
  };
}

export interface ResolvedBlockSpacing {
  preset: 'tight' | 'normal' | 'roomy';
  fullBleed: boolean;
  marginTop: number;
  marginBottom: number;
  marginHorizontal: number;
  paddingVertical: number;
  paddingHorizontal: number;
  hasCustom: boolean;
}

function clampBlockSpacingPx(n: number): number {
  return Math.max(0, Math.min(32, Math.round(n)));
}

export function resolveBlockSpacing(raw: unknown, horizPad: number): ResolvedBlockSpacing {
  const sp = raw && typeof raw === 'object' ? (raw as BlockSpacing) : undefined;
  if (!sp) {
    return {
      preset: 'normal',
      fullBleed: false,
      marginTop: 0,
      marginBottom: 0,
      marginHorizontal: 0,
      paddingVertical: 0,
      paddingHorizontal: 0,
      hasCustom: false,
    };
  }
  const preset: 'tight' | 'normal' | 'roomy' =
    sp.preset === 'tight' || sp.preset === 'roomy' ? sp.preset : 'normal';
  const fullBleed = Boolean(sp.full_bleed);
  const baseMt = preset === 'tight' ? -4 : preset === 'roomy' ? 10 : 0;
  const baseMb = preset === 'tight' ? -4 : preset === 'roomy' ? 10 : 0;
  const basePy = preset === 'roomy' ? 6 : 0;
  const marginTop = typeof sp.mt === 'number' && Number.isFinite(sp.mt) ? clampBlockSpacingPx(sp.mt) : baseMt;
  const marginBottom = typeof sp.mb === 'number' && Number.isFinite(sp.mb) ? clampBlockSpacingPx(sp.mb) : baseMb;
  const paddingVertical = typeof sp.py === 'number' && Number.isFinite(sp.py) ? clampBlockSpacingPx(sp.py) : basePy;
  const paddingHorizontal = typeof sp.px === 'number' && Number.isFinite(sp.px) ? clampBlockSpacingPx(sp.px) : 0;
  const marginHorizontal = fullBleed ? -horizPad : 0;
  const hasCustom =
    fullBleed || marginTop !== 0 || marginBottom !== 0 || paddingVertical !== 0 || paddingHorizontal !== 0;
  return {
    preset,
    fullBleed,
    marginTop,
    marginBottom,
    marginHorizontal,
    paddingVertical,
    paddingHorizontal,
    hasCustom,
  };
}

export interface ResolvedBlockVisualStyle {
  bgColor?: string;
  textColor?: string;
  fontFamily?: string;
  fontSizeZoom?: number;
  textAlign?: 'left' | 'center';
  radiusPx?: number;
  hasCustom: boolean;
}

const SAFE_HEX_RE = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/;

export function resolveBlockVisualStyle(raw: unknown): ResolvedBlockVisualStyle {
  const st = raw && typeof raw === 'object' ? (raw as BlockVisualStyle) : undefined;
  if (!st) return { hasCustom: false };
  const rawBg = (st.bg_color || '').trim();
  const bgColor =
    rawBg === 'transparent'
      ? 'transparent'
      : SAFE_HEX_RE.test(rawBg)
        ? rawBg.toUpperCase()
        : undefined;
  const rawText = (st.text_color || '').trim();
  const textColor = SAFE_HEX_RE.test(rawText) ? rawText.toUpperCase() : undefined;
  const fontFamily =
    st.font_preset === 'editorial'
      ? 'Georgia, Cambria, serif'
      : st.font_preset === 'geometric'
        ? "'Avenir Next', 'Century Gothic', 'Trebuchet MS', sans-serif"
        : st.font_preset === 'clean'
          ? "'Inter', -apple-system, BlinkMacSystemFont, sans-serif"
          : undefined;
  const fontSizeZoom = st.text_size === 'sm' ? 0.92 : st.text_size === 'lg' ? 1.1 : undefined;
  const textAlign = st.text_align === 'center' ? 'center' : st.text_align === 'left' ? 'left' : undefined;
  const radiusPx =
    st.radius === 'sharp' ? 4 : st.radius === 'soft' ? 12 : st.radius === 'pill' ? 20 : undefined;
  const hasCustom = Boolean(bgColor || textColor || fontFamily || fontSizeZoom || textAlign || radiusPx !== undefined);
  return { bgColor, textColor, fontFamily, fontSizeZoom, textAlign, radiusPx, hasCustom };
}
