import type { AppProject, LegalPolicyKey } from '../types';

export interface LocalToLiveMigrationPreview {
  oldOrigin: string;
  newOrigin: string;
  matchingUrlCount: number;
  shouldUpgradeBundleId: boolean;
  currentBundleId: string;
  suggestedBundleId: string;
}

export interface LocalToLiveMigrationResult {
  updated: AppProject;
  replacedUrlCount: number;
  updatedBundleId: string | null;
}

export function extractOrigin(rawUrl?: string): string {
  const clean = (rawUrl || '').trim();
  if (!clean) return '';
  try {
    const parsed = new URL(clean);
    if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') return '';
    return parsed.origin.replace(/\/+$/, '');
  } catch {
    return '';
  }
}

export function isLocalOriginUrl(rawUrl?: string): boolean {
  const clean = (rawUrl || '').trim();
  if (!clean) return false;
  try {
    const host = new URL(clean).hostname.toLowerCase().replace(/\.+$/, '');
    return (
      host === 'localhost' ||
      host === '127.0.0.1' ||
      host === '::1' ||
      host === '[::1]' ||
      host.endsWith('.test') ||
      host.endsWith('.local')
    );
  } catch {
    const low = clean.toLowerCase();
    return (
      low.includes('localhost') ||
      low.includes('127.0.0.1') ||
      low.includes('[::1]') ||
      /\.(?:test|local)\.*(?:[:/]|$)/.test(low)
    );
  }
}

export function isLiveHttpsUrl(rawUrl?: string): boolean {
  const clean = (rawUrl || '').trim();
  if (!/^https:\/\//i.test(clean)) return false;
  return !isLocalOriginUrl(clean);
}

export function isLocalOrSampleSource(project: AppProject): {
  isTestSource: boolean;
  kind: 'sample' | 'local' | 'live';
  label: string;
} {
  const mode = project.source?.mode || 'sample';
  const wpUrl = (project.source?.wp_url || '').trim();
  if (mode === 'sample' || !wpUrl) {
    return { isTestSource: true, kind: 'sample', label: 'Sample Preview' };
  }
  if (mode === 'press_local' || isLocalOriginUrl(wpUrl)) {
    return { isTestSource: true, kind: 'local', label: 'Local Site' };
  }
  return { isTestSource: false, kind: 'live', label: 'Live Website' };
}

const JAVA_KOTLIN_RESERVED_SEGMENTS = new Set([
  'abstract', 'as', 'assert', 'boolean', 'break',
  'byte', 'case', 'catch', 'char', 'class',
  'const', 'continue', 'default', 'do', 'double',
  'else', 'enum', 'extends', 'false', 'final',
  'finally', 'float', 'for', 'fun', 'goto',
  'if', 'implements', 'import', 'in', 'instanceof',
  'int', 'interface', 'is', 'long', 'native',
  'new', 'null', 'object', 'package', 'private',
  'protected', 'public', 'return', 'short', 'static',
  'strictfp', 'super', 'switch', 'synchronized', 'this',
  'throw', 'throws', 'transient', 'true', 'try',
  'typealias', 'typeof', 'val', 'var', 'void',
  'volatile', 'when', 'while'
]);

const IPV4_HOST_RE = /^(25[0-5]|2[0-4]\d|1?\d?\d)(\.(25[0-5]|2[0-4]\d|1?\d?\d)){3}$/;

function isIpLiteralHost(host: string): boolean {
  const bare = host.replace(/^\[|\]$/g, '');
  if (!bare) return false;
  if (IPV4_HOST_RE.test(bare)) return true;
  if (bare.includes(':')) return true; // IPv6 literal
  return false;
}

function sanitizeBundleSegment(seg: string): string {
  let clean = seg
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9_]/g, '')
    .replace(/^_+/, '');
  if (!clean) return '';
  if (/^[0-9]/.test(clean)) {
    clean = `a${clean}`;
  }
  if (JAVA_KOTLIN_RESERVED_SEGMENTS.has(clean)) {
    clean = `app${clean}`;
  }
  return clean;
}

export function sanitizeBundleId(raw: string, fallbackSlug: string): string {
  const fallbackClean = sanitizeBundleSegment((fallbackSlug || 'app').replace(/-/g, '')) || 'app';
  const source = (raw || '').trim() || `com.sleeklocal.${fallbackClean}`;
  const parts = source
    .split('.')
    .map(sanitizeBundleSegment)
    .filter(Boolean);
  if (parts.length < 2) {
    return `com.sleeklocal.${fallbackClean}`;
  }
  return parts.join('.');
}

/**
 * Mirrors Go's DeriveBundleIDFromDomain():
 * https://shop.acme.com -> com.acme.shop.app
 * https://www.mystore.org -> org.mystore.app
 * https://mystore.in -> appin.mystore.app
 */
export function deriveBundleIdFromDomain(rawUrl: string, fallbackSlug: string): string {
  const clean = (rawUrl || '').trim();
  if (!clean) return sanitizeBundleId('', fallbackSlug);
  try {
    const parsed = new URL(clean);
    let host = parsed.hostname.toLowerCase().trim().replace(/\.+$/, '');
    if (!host || isIpLiteralHost(host)) return sanitizeBundleId('', fallbackSlug);
    host = host.replace(/^www\./, '');
    if (
      !host ||
      isIpLiteralHost(host) ||
      host === 'localhost' ||
      host.endsWith('.test') ||
      host.endsWith('.local')
    ) {
      return sanitizeBundleId('', fallbackSlug);
    }
    const labels = host.split('.').map((l) => l.trim()).filter(Boolean);
    if (labels.length < 2) {
      return sanitizeBundleId('', fallbackSlug);
    }
    const reversed = [...labels].reverse();
    reversed.push('app');
    return sanitizeBundleId(reversed.join('.'), fallbackSlug);
  } catch {
    return sanitizeBundleId('', fallbackSlug);
  }
}

function rewriteStandaloneUrlOrigin(
  rawUrl: string,
  oldOriginLower: string,
  oldOriginLen: number,
  newOrigin: string
): { next: string; count: number } {
  const trimmed = rawUrl.trim();
  if (!trimmed) return { next: rawUrl, count: 0 };
  if (/^https?:\/\//i.test(trimmed) && !/\s/.test(trimmed)) {
    try {
      const parsed = new URL(trimmed);
      if (parsed.origin.toLowerCase() === oldOriginLower) {
        const hadTrailingSlash = /^https?:\/\/[^/?#]+\//.test(trimmed);
        const pathPart =
          parsed.pathname === '/' && !hadTrailingSlash && !parsed.search && !parsed.hash
            ? ''
            : parsed.pathname;
        return { next: `${newOrigin}${pathPart}${parsed.search}${parsed.hash}`, count: 1 };
      }
      return { next: rawUrl, count: 0 };
    } catch {
      // fall through to boundary prefix check
    }
  }
  const lower = trimmed.toLowerCase();
  if (lower === oldOriginLower) {
    return { next: newOrigin, count: 1 };
  }
  if (
    lower.startsWith(oldOriginLower) &&
    (trimmed[oldOriginLen] === '/' || trimmed[oldOriginLen] === '?' || trimmed[oldOriginLen] === '#')
  ) {
    return { next: newOrigin + trimmed.slice(oldOriginLen), count: 1 };
  }
  return { next: rawUrl, count: 0 };
}

function rewriteStringOrigin(val: string, oldOriginLower: string, oldOriginLen: number, newOrigin: string): { next: string; count: number } {
  const trimmed = val.trim();
  if (!trimmed) return { next: val, count: 0 };
  const direct = rewriteStandaloneUrlOrigin(val, oldOriginLower, oldOriginLen, newOrigin);
  if (direct.count > 0) return direct;
  // Also rewrite inline markdown links like [Label](http://old-origin/path) safely
  if (val.includes('](') && /https?:\/\//i.test(val)) {
    let mdCount = 0;
    const rewritten = val.replace(/(\[[^\]]*\]\()((?:https?:\/\/)[^)\s]+)(\))/gi, (full, pre, urlPart, post) => {
      const res = rewriteStandaloneUrlOrigin(urlPart, oldOriginLower, oldOriginLen, newOrigin);
      if (res.count > 0) {
        mdCount += res.count;
        return `${pre}${res.next}${post}`;
      }
      return full;
    });
    if (mdCount > 0) {
      return { next: rewritten, count: mdCount };
    }
  }
  return { next: val, count: 0 };
}

function rewriteUnknownDeep(
  value: unknown,
  oldOriginLower: string,
  oldOriginLen: number,
  newOrigin: string
): { next: unknown; count: number } {
  if (typeof value === 'string') {
    return rewriteStringOrigin(value, oldOriginLower, oldOriginLen, newOrigin);
  }
  if (Array.isArray(value)) {
    let total = 0;
    const mapped = value.map((item) => {
      const res = rewriteUnknownDeep(item, oldOriginLower, oldOriginLen, newOrigin);
      total += res.count;
      return res.next;
    });
    return { next: total > 0 ? mapped : value, count: total };
  }
  if (value && typeof value === 'object') {
    let total = 0;
    const out: Record<string, unknown> = {};
    for (const [k, v] of Object.entries(value as Record<string, unknown>)) {
      const res = rewriteUnknownDeep(v, oldOriginLower, oldOriginLen, newOrigin);
      total += res.count;
      out[k] = res.next;
    }
    return { next: total > 0 ? out : value, count: total };
  }
  return { next: value, count: 0 };
}

export function applyLocalToLiveMigration(
  project: AppProject,
  oldLocalUrl: string,
  newLiveUrl: string
): LocalToLiveMigrationResult {
  const oldOrigin = extractOrigin(oldLocalUrl);
  const newOrigin = extractOrigin(newLiveUrl);
  let replacedUrlCount = 0;

  let nextScreens = project.screens;
  let nextBottomTabs = project.bottom_tabs;
  let nextTheme = project.theme;
  let nextSystemScreens = project.system_screens;
  let nextPublish = project.publish;

  if (oldOrigin && newOrigin && oldOrigin.toLowerCase() !== newOrigin.toLowerCase()) {
    const oldLower = oldOrigin.toLowerCase();
    const oldLen = oldOrigin.length;

    if (Array.isArray(project.bottom_tabs)) {
      let tabsChanged = false;
      const mappedTabs = project.bottom_tabs.map((bt) => {
        if (!bt.action_target) return bt;
        const r = rewriteStringOrigin(bt.action_target, oldLower, oldLen, newOrigin);
        if (r.count > 0) {
          replacedUrlCount += r.count;
          tabsChanged = true;
          return { ...bt, action_target: r.next };
        }
        return bt;
      });
      if (tabsChanged) {
        nextBottomTabs = mappedTabs;
      }
    }

    if (project.publish.support_chat_url) {
      const rChat = rewriteStringOrigin(project.publish.support_chat_url, oldLower, oldLen, newOrigin);
      if (rChat.count > 0) {
        replacedUrlCount += rChat.count;
        nextPublish = { ...nextPublish, support_chat_url: rChat.next };
      }
    }

    nextScreens = project.screens.map((scr) => ({
      ...scr,
      blocks: scr.blocks.map((blk) => {
        let blkChanged = false;
        let nextAction = blk.action;
        if (blk.action?.target) {
          const r = rewriteStringOrigin(blk.action.target, oldLower, oldLen, newOrigin);
          if (r.count > 0) {
            replacedUrlCount += r.count;
            blkChanged = true;
            nextAction = { ...blk.action, target: r.next };
          }
        }
        let nextProps = blk.props;
        if (blk.props) {
          const rp = rewriteUnknownDeep(blk.props, oldLower, oldLen, newOrigin);
          if (rp.count > 0) {
            replacedUrlCount += rp.count;
            blkChanged = true;
            nextProps = rp.next as Record<string, unknown>;
          }
        }
        return blkChanged ? { ...blk, action: nextAction, props: nextProps } : blk;
      })
    }));

    let themeChanged = false;
    let nextDrawerLogoUrl = project.theme.drawer_logo_url;
    if (nextDrawerLogoUrl) {
      const rl = rewriteStringOrigin(nextDrawerLogoUrl, oldLower, oldLen, newOrigin);
      if (rl.count > 0) {
        replacedUrlCount += rl.count;
        themeChanged = true;
        nextDrawerLogoUrl = rl.next;
      }
    }
    let nextDrawerItems = project.theme.drawer_items;
    if (Array.isArray(project.theme.drawer_items)) {
      let itemsChanged = false;
      const mappedItems = project.theme.drawer_items.map((item) => {
        if (!item.target) return item;
        const rt = rewriteStringOrigin(item.target, oldLower, oldLen, newOrigin);
        if (rt.count > 0) {
          replacedUrlCount += rt.count;
          itemsChanged = true;
          return { ...item, target: rt.next };
        }
        return item;
      });
      if (itemsChanged) {
        themeChanged = true;
        nextDrawerItems = mappedItems;
      }
    }
    if (themeChanged) {
      nextTheme = {
        ...project.theme,
        drawer_logo_url: nextDrawerLogoUrl,
        drawer_items: nextDrawerItems
      };
    }

    if (project.system_screens) {
      let sysChanged = false;
      let nextWelcome = project.system_screens.welcome;
      if (Array.isArray(project.system_screens.welcome?.slides)) {
        let slidesChanged = false;
        const mappedSlides = project.system_screens.welcome!.slides!.map((sl) => {
          if (!sl.image_url) return sl;
          const rs = rewriteStringOrigin(sl.image_url, oldLower, oldLen, newOrigin);
          if (rs.count > 0) {
            replacedUrlCount += rs.count;
            slidesChanged = true;
            return { ...sl, image_url: rs.next };
          }
          return sl;
        });
        if (slidesChanged) {
          sysChanged = true;
          nextWelcome = { ...project.system_screens.welcome!, slides: mappedSlides };
        }
      }

      let nextLegal = project.system_screens.legal;
      if (project.system_screens.legal) {
        let legalChanged = false;
        const updatedLegal = { ...project.system_screens.legal };
        const policyKeys: LegalPolicyKey[] = ['privacy', 'terms', 'refunds', 'shipping', 'accessibility', 'imprint'];
        for (const key of policyKeys) {
          const item = updatedLegal[key];
          if (item?.public_url) {
            const rl = rewriteStringOrigin(item.public_url, oldLower, oldLen, newOrigin);
            if (rl.count > 0) {
              replacedUrlCount += rl.count;
              legalChanged = true;
              updatedLegal[key] = { ...item, public_url: rl.next };
            }
          }
        }
        if (legalChanged) {
          sysChanged = true;
          nextLegal = updatedLegal;
        }
      }

      if (sysChanged) {
        nextSystemScreens = {
          ...project.system_screens,
          welcome: nextWelcome,
          legal: nextLegal
        };
      }
    }
  }

  let updatedBundleId: string | null = null;
  const curBundle = (nextPublish.bundle_id || '').trim();
  if (!curBundle || curBundle.toLowerCase().startsWith('com.sleeklocal.')) {
    const derived = deriveBundleIdFromDomain(newLiveUrl, project.slug);
    if (derived && derived.toLowerCase() !== curBundle.toLowerCase() && !derived.toLowerCase().startsWith('com.sleeklocal.')) {
      updatedBundleId = derived;
      nextPublish = { ...nextPublish, bundle_id: derived };
    }
  }

  return {
    updated: {
      ...project,
      screens: nextScreens,
      bottom_tabs: nextBottomTabs,
      theme: nextTheme,
      system_screens: nextSystemScreens,
      publish: nextPublish
    },
    replacedUrlCount,
    updatedBundleId
  };
}

export function analyzeLocalToLiveMigration(
  project: AppProject,
  oldLocalUrl: string,
  newLiveUrl: string
): LocalToLiveMigrationPreview {
  const oldOrigin = extractOrigin(oldLocalUrl);
  const newOrigin = extractOrigin(newLiveUrl);
  const result = applyLocalToLiveMigration(project, oldLocalUrl, newLiveUrl);
  return {
    oldOrigin,
    newOrigin,
    matchingUrlCount: result.replacedUrlCount,
    shouldUpgradeBundleId: Boolean(result.updatedBundleId),
    currentBundleId: project.publish.bundle_id || '',
    suggestedBundleId: result.updatedBundleId || project.publish.bundle_id || ''
  };
}
