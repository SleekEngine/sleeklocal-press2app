export type DeviceGroup = 'android' | 'apple' | 'tablet' | 'custom';
export type DeviceFrameStyle = 'android-punch' | 'ios-island' | 'classic' | 'tablet-fold';

export interface DeviceModel {
  id: string;
  label: string;
  shortLabel: string;
  group: DeviceGroup;
  width: number;
  height: number;
  dpr: string;
  unit: 'dp' | 'pt';
  frameStyle: DeviceFrameStyle;
  cornerRadius: number;
  tagline?: string;
  custom?: boolean;
}

export const DEFAULT_DEVICE_ID = 'iphone-pro';

/**
 * Built-in 2026 Global Mobile Viewport Registry (14 real Android, Apple, Foldable & Tablet models).
 * Pure JSON data (~2 KB, 0 image skins, 0 MB extra RAM).
 */
export const BUILTIN_DEVICES: DeviceModel[] = [
  // Android Majority (First-Class!)
  {
    id: 'galaxy-a55',
    label: 'Samsung Galaxy A55 / A56',
    shortLabel: 'Galaxy A55',
    group: 'android',
    width: 360,
    height: 800,
    dpr: '3x',
    unit: 'dp',
    frameStyle: 'android-punch',
    cornerRadius: 24,
    tagline: 'Global #1 Midrange'
  },
  {
    id: 'budget-android',
    label: 'Budget Android (Galaxy A16 · Moto G)',
    shortLabel: 'Budget 360dp',
    group: 'android',
    width: 360,
    height: 780,
    dpr: '2x',
    unit: 'dp',
    frameStyle: 'android-punch',
    cornerRadius: 22,
    tagline: 'Compact 360dp stress test'
  },
  {
    id: 'redmi-note',
    label: 'Redmi Note 14/15 · POCO · Realme',
    shortLabel: 'Redmi Note',
    group: 'android',
    width: 393,
    height: 873,
    dpr: '2.75x',
    unit: 'dp',
    frameStyle: 'android-punch',
    cornerRadius: 24
  },
  {
    id: 'xiaomi-15',
    label: 'Xiaomi 15 / 16 Flagship',
    shortLabel: 'Xiaomi 15/16',
    group: 'android',
    width: 400,
    height: 890,
    dpr: '3x',
    unit: 'dp',
    frameStyle: 'android-punch',
    cornerRadius: 26
  },
  {
    id: 'pixel-galaxy',
    label: 'Pixel 10/11 · Galaxy S25/S26',
    shortLabel: 'Pixel / S26',
    group: 'android',
    width: 412,
    height: 915,
    dpr: '2.625–3x',
    unit: 'dp',
    frameStyle: 'android-punch',
    cornerRadius: 24
  },
  {
    id: 'oneplus-oppo',
    label: 'OnePlus 13/14 · OPPO Find · Vivo X',
    shortLabel: 'OnePlus / OPPO',
    group: 'android',
    width: 412,
    height: 915,
    dpr: '3x',
    unit: 'dp',
    frameStyle: 'android-punch',
    cornerRadius: 26
  },
  {
    id: 'nothing-3',
    label: 'Nothing Phone (3)',
    shortLabel: 'Nothing (3)',
    group: 'android',
    width: 420,
    height: 933,
    dpr: '3x',
    unit: 'dp',
    frameStyle: 'android-punch',
    cornerRadius: 22
  },
  {
    id: 'galaxy-ultra',
    label: 'Galaxy S25 / S26 Ultra (6.9")',
    shortLabel: 'S26 Ultra',
    group: 'android',
    width: 440,
    height: 956,
    dpr: '3x',
    unit: 'dp',
    frameStyle: 'android-punch',
    cornerRadius: 16
  },
  // Apple iPhone
  {
    id: 'iphone-se',
    label: 'iPhone SE (Compact)',
    shortLabel: 'iPhone SE',
    group: 'apple',
    width: 375,
    height: 667,
    dpr: '2x',
    unit: 'pt',
    frameStyle: 'classic',
    cornerRadius: 22
  },
  {
    id: 'iphone-16e',
    label: 'iPhone 16e / 15 / 16 (6.1")',
    shortLabel: 'iPhone 16e',
    group: 'apple',
    width: 390,
    height: 844,
    dpr: '3x',
    unit: 'pt',
    frameStyle: 'ios-island',
    cornerRadius: 36
  },
  {
    id: 'iphone-pro',
    label: 'iPhone 17 / 17 Pro / 18 Pro (6.3")',
    shortLabel: 'iPhone 17/18 Pro',
    group: 'apple',
    width: 402,
    height: 874,
    dpr: '3x',
    unit: 'pt',
    frameStyle: 'ios-island',
    cornerRadius: 38,
    tagline: 'Default'
  },
  {
    id: 'iphone-promax',
    label: 'iPhone 16 / 17 / 18 Pro Max (6.9")',
    shortLabel: 'iPhone Pro Max',
    group: 'apple',
    width: 440,
    height: 956,
    dpr: '3x',
    unit: 'pt',
    frameStyle: 'ios-island',
    cornerRadius: 40,
    tagline: '6.9" Store Ratio'
  },
  // Tablet / Foldable
  {
    id: 'galaxy-fold',
    label: 'Galaxy Z Fold (Unfolded)',
    shortLabel: 'Galaxy Z Fold',
    group: 'tablet',
    width: 717,
    height: 841,
    dpr: '3x',
    unit: 'dp',
    frameStyle: 'tablet-fold',
    cornerRadius: 20,
    tagline: '2–3 Col Responsive'
  },
  {
    id: 'tablet-mini',
    label: 'iPad Mini / Android Tablet',
    shortLabel: 'Tablet 744',
    group: 'tablet',
    width: 744,
    height: 1133,
    dpr: '2x',
    unit: 'pt',
    frameStyle: 'tablet-fold',
    cornerRadius: 22,
    tagline: '3-Column Grid'
  }
];

const CUSTOM_DEVICES_STORAGE_KEY = 'press2app.custom_devices.v1';

export const FRAME_STYLE_LABELS: Record<DeviceFrameStyle, string> = {
  'android-punch': 'Android Punch-Hole',
  'ios-island': 'iOS Dynamic Island',
  classic: 'Classic Compact',
  'tablet-fold': 'Tablet / Fold'
};

export function loadCustomDevices(): DeviceModel[] {
  try {
    const raw = window.localStorage.getItem(CUSTOM_DEVICES_STORAGE_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    if (!Array.isArray(parsed)) return [];
    return parsed
      .filter(
        (d): d is DeviceModel =>
          Boolean(d && typeof d.id === 'string' && typeof d.label === 'string' && typeof d.width === 'number' && typeof d.height === 'number')
      )
      .map((d) => ({
        ...d,
        group: 'custom' as const,
        custom: true,
        width: Math.min(1200, Math.max(280, Math.round(d.width))),
        height: Math.min(1600, Math.max(480, Math.round(d.height))),
        shortLabel: d.shortLabel || d.label,
        unit: d.frameStyle === 'ios-island' || d.frameStyle === 'classic' ? 'pt' : 'dp',
        dpr: d.dpr || '3x',
        cornerRadius: d.cornerRadius || (d.frameStyle === 'ios-island' ? 38 : d.frameStyle === 'tablet-fold' ? 20 : 24)
      }));
  } catch {
    return [];
  }
}

export function saveCustomDevices(devices: DeviceModel[]): void {
  try {
    window.localStorage.setItem(CUSTOM_DEVICES_STORAGE_KEY, JSON.stringify(devices));
  } catch {
    // ignore storage quota failures
  }
}

export function createCustomDevice(
  name: string,
  width: number,
  height: number,
  frameStyle: DeviceFrameStyle
): { device?: DeviceModel; error?: string } {
  const cleanName = name.trim();
  if (!cleanName) return { error: 'Enter a device model name (e.g. Motorola Edge 60).' };
  const w = Math.round(width);
  const h = Math.round(height);
  if (!Number.isFinite(w) || w < 280 || w > 1200) {
    return { error: 'Width must be between 280 and 1200 dp/pt.' };
  }
  if (!Number.isFinite(h) || h < 480 || h > 1600) {
    return { error: 'Height must be between 480 and 1600 dp/pt.' };
  }
  const slug = cleanName
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '')
    .slice(0, 28);
  const id = `custom-${slug || 'device'}-${Date.now().toString(36).slice(-4)}`;
  const isIOS = frameStyle === 'ios-island' || frameStyle === 'classic';
  const cornerRadius = frameStyle === 'ios-island' ? 38 : frameStyle === 'classic' ? 22 : frameStyle === 'tablet-fold' ? 20 : 24;
  return {
    device: {
      id,
      label: cleanName,
      shortLabel: cleanName.length > 20 ? cleanName.slice(0, 19) + '…' : cleanName,
      group: 'custom',
      width: w,
      height: h,
      dpr: w >= 700 ? '2x' : '3x',
      unit: isIOS ? 'pt' : 'dp',
      frameStyle,
      cornerRadius,
      tagline: 'Custom Device',
      custom: true
    }
  };
}
