package project

// buildHtmlUtilsTS emits src/core/utils/html.ts:
// HTML entity decoder (named + numeric + hex), screen-reader-text stripper, reading-time estimator,
// minor-unit & decimal price formatters, and divide-by-zero-safe sale percent calculator.
func buildHtmlUtilsTS() string {
	return `// SleekLocal Press2App — HTML Entity Decoder, Stripper, Reading Time & Price Utilities

const NAMED_ENTITIES: Record<string, string> = {
  amp: "&",
  lt: "<",
  gt: ">",
  quot: '"',
  apos: "'",
  nbsp: " ",
  ndash: "\u2013",
  mdash: "\u2014",
  lsquo: "\u2018",
  rsquo: "\u2019",
  ldquo: "\u201C",
  rdquo: "\u201D",
  hellip: "\u2026",
  copy: "\u00A9",
  reg: "\u00AE",
  trade: "\u2122",
  euro: "\u20AC",
  pound: "\u00A3",
  yen: "\u00A5",
  deg: "\u00B0",
  times: "\u00D7",
  divide: "\u00F7",
  middot: "\u00B7",
  bull: "\u2022",
  laquo: "\u00AB",
  raquo: "\u00BB",
  Agrave: "\u00C0",
  Aacute: "\u00C1",
  Acirc: "\u00C2",
  Atilde: "\u00C3",
  Auml: "\u00C4",
  Aring: "\u00C5",
  AElig: "\u00C6",
  Ccedil: "\u00C7",
  Egrave: "\u00C8",
  Eacute: "\u00C9",
  Ecirc: "\u00CA",
  Euml: "\u00CB",
  Igrave: "\u00CC",
  Iacute: "\u00CD",
  Icirc: "\u00CE",
  Iuml: "\u00CF",
  Ntilde: "\u00D1",
  Ograve: "\u00D2",
  Oacute: "\u00D3",
  Ocirc: "\u00D4",
  Otilde: "\u00D5",
  Ouml: "\u00D6",
  Oslash: "\u00D8",
  Ugrave: "\u00D9",
  Uacute: "\u00DA",
  Ucirc: "\u00DB",
  Uuml: "\u00DC",
  Yacute: "\u00DD",
  OElig: "\u0152",
  Yuml: "\u0178",
  szlig: "\u00DF",
  agrave: "\u00E0",
  aacute: "\u00E1",
  acirc: "\u00E2",
  atilde: "\u00E3",
  auml: "\u00E4",
  aring: "\u00E5",
  aelig: "\u00E6",
  ccedil: "\u00E7",
  egrave: "\u00E8",
  eacute: "\u00E9",
  ecirc: "\u00EA",
  euml: "\u00EB",
  igrave: "\u00EC",
  iacute: "\u00ED",
  icirc: "\u00EE",
  iuml: "\u00EF",
  ntilde: "\u00F1",
  ograve: "\u00F2",
  oacute: "\u00F3",
  ocirc: "\u00F4",
  otilde: "\u00F5",
  ouml: "\u00F6",
  oslash: "\u00F8",
  ugrave: "\u00F9",
  uacute: "\u00FA",
  ucirc: "\u00FB",
  uuml: "\u00FC",
  yacute: "\u00FD",
  yuml: "\u00FF",
  oelig: "\u0153",
};

export function decodeHtmlEntities(input: string): string {
  if (!input) return "";
  return input
.replace(/&#x([0-9a-fA-F]+);/g, (_, hex: string) => {
      const code = parseInt(hex, 16);
      return Number.isFinite(code) && code > 0 && code <= 0x10ffff ? String.fromCodePoint(code): "";
    })
.replace(/&#(\d+);/g, (_, dec: string) => {
      const code = parseInt(dec, 10);
      return Number.isFinite(code) && code > 0 && code <= 0x10ffff ? String.fromCodePoint(code): "";
    })
.replace(/&([a-zA-Z]+);/g, (full: string, name: string) => {
      const exact = NAMED_ENTITIES[name];
      if (exact !== undefined) return exact;
      const mapped = NAMED_ENTITIES[name.toLowerCase()];
      return mapped !== undefined ? mapped: full;
    });
}

export function stripScreenReaderText(html: string): string {
  if (!html) return "";
  return html.replace(/<span[^>]*class=["'][^"']*screen-reader-text[^"']*["'][^>]*>[\s\S]*?<\/span>/gi, "");
}

export function stripHtml(html: string): string {
  if (!html) return "";
  const cleaned = stripScreenReaderText(html)
.replace(/<script[\s\S]*?<\/script>/gi, " ")
.replace(/<style[\s\S]*?<\/style>/gi, " ")
.replace(/<[^>]+>/g, " ")
.replace(/\s+/g, " ")
.trim();
  return decodeHtmlEntities(cleaned);
}

export function estimateReadingMinutes(html: string): number {
  const plain = stripHtml(html);
  if (!plain) return 1;
  const words = plain.split(/\s+/).filter(Boolean).length;
  return Math.max(1, Math.ceil(words / 225));
}

export function formatMinorPrice(
  minorStr: string | number | undefined,
  minorUnit = 2,
  symbol = "$",
  prefix?: string,
  suffix?: string
): string {
  const num = typeof minorStr === "number" ? minorStr: parseInt(String(minorStr || "0"), 10);
  const safeNum = Number.isFinite(num) ? num: 0;
  const divisor = Math.pow(10, minorUnit);
  const amount = (safeNum / divisor).toFixed(minorUnit);
  const decodedSym = decodeHtmlEntities(symbol || "$");
  if (prefix !== undefined || suffix !== undefined) {
    return decodeHtmlEntities(prefix || "") + amount + decodeHtmlEntities(suffix || "");
  }
  return decodedSym + amount;
}

export function formatDecimalPrice(val: string | number | undefined, symbol = "$"): string {
  const num = typeof val === "number" ? val: parseFloat(String(val || "0"));
  const safe = Number.isFinite(num) ? num: 0;
  return decodeHtmlEntities(symbol || "$") + safe.toFixed(2);
}

export function computeSalePercent(regular: number, current: number): number {
  if (!Number.isFinite(regular) || !Number.isFinite(current) || regular <= 0 || current >= regular) {
    return 0;
  }
  return Math.max(1, Math.round(((regular - current) / regular) * 100));
}
`
}

// buildGutenbergParserTS emits src/core/utils/gutenbergParser.ts:
// Converts WordPress HTML/Gutenberg markup into GutenbergNode[], prioritizing data-src / data-lazy-src BEFORE src.
func buildGutenbergParserTS() string {
	return `// SleekLocal Press2App — WordPress HTML & Gutenberg Block Parser
// Prioritizes data-src / data-lazy-src / data-original BEFORE src (WP Rocket / Smush / LiteSpeed lazy-load).
// Strips raw [shortcodes] and decodes HTML entities cleanly.

import type { GutenbergNode } from "../components/GutenbergRenderer";
import { decodeHtmlEntities, stripHtml } from "./html";

function extractAttr(tag: string, name: string): string {
  const doubleRe = new RegExp(name + '\\s*=\\s*"([^"]*)"', "i");
  const singleRe = new RegExp(name + "\\s*=\\s*'([^']*)'", "i");
  const m = tag.match(doubleRe) || tag.match(singleRe);
  return m && m[1] ? decodeHtmlEntities(m[1].trim()): "";
}

export function extractBestImageUrl(imgTag: string): string {
  const candidates = [
    extractAttr(imgTag, "data-src"),
    extractAttr(imgTag, "data-lazy-src"),
    extractAttr(imgTag, "data-original"),
    extractAttr(imgTag, "data-orig-file"),
    extractAttr(imgTag, "src"),
  ];
  for (const url of candidates) {
    if (!url) continue;
    if (url.startsWith("data:image/svg") || url.startsWith("data:image/gif")) continue;
    if (url.startsWith("http://") || url.startsWith("https://") || url.startsWith("//")) {
      return url.startsWith("//") ? "https:" + url: url;
    }
  }
  return "";
}

function stripShortcodes(html: string): string {
  return html.replace(/\[\/?[a-zA-Z0-9_-]+(?:\s+[^\]]*)?\]/g, "");
}

function extractYoutubeUrl(blockHtml: string): string {
  const m = blockHtml.match(/https?:\/\/(?:www\.)?(?:youtube\.com\/(?:watch\?v=|embed\/)|youtu\.be\/)[A-Za-z0-9_-]+[^\s"'<>]*/i);
  return m ? decodeHtmlEntities(m[0]): "";
}

export function parseHtmlToGutenbergNodes(rawHtml: string): GutenbergNode[] {
  if (!rawHtml || !rawHtml.trim()) return [];
  const cleaned = stripShortcodes(rawHtml)
.replace(/<!--[\s\S]*?-->/g, "\n")
.replace(/<script[\s\S]*?<\/script>/gi, "")
.replace(/<style[\s\S]*?<\/style>/gi, "");

  const nodes: GutenbergNode[] = [];
  let seq = 0;
  const nextId = (prefix: string) => prefix + "-" + (++seq);

  const blockRegex =
    /<(h[1-6]|p|blockquote|ul|ol|pre|table|figure|details|hr|iframe)\b[^>]*>[\s\S]*?<\/\1>|<hr\b[^>]*\/?>|<img\b[^>]*\/?>/gi;

  let match: RegExpExecArray | null;
  while ((match = blockRegex.exec(cleaned)) !== null) {
    const snippet = match[0];
    const tag = (match[1] || "").toLowerCase();

    if (/^<hr\b/i.test(snippet)) {
      nodes.push({ id: nextId("sep"), kind: "separator" });
      continue;
    }

    if (/^<img\b/i.test(snippet)) {
      const uri = extractBestImageUrl(snippet);
      if (uri) nodes.push({ id: nextId("img"), kind: "image", imageUrl: uri });
      continue;
    }

    if (tag === "iframe") {
      const yt = extractYoutubeUrl(snippet) || extractAttr(snippet, "src");
      if (yt) {
        nodes.push({
          id: nextId("embed"),
          kind: "embed",
          label: yt.includes("youtu") ? "YouTube Video": "Embedded Media",
          summary: "Tap to watch in browser",
          text: yt,
        });
      }
      continue;
    }

    if (tag === "figure") {
      const imgs = snippet.match(/<img\b[^>]*>/gi) || [];
      const urls = imgs.map(extractBestImageUrl).filter(Boolean);
      const yt = extractYoutubeUrl(snippet);
      if (yt) {
        nodes.push({
          id: nextId("embed"),
          kind: "embed",
          label: "YouTube Video",
          summary: stripHtml(snippet) || "Watch embedded video",
          text: yt,
        });
      } else if (urls.length > 1 || snippet.includes("wp-block-gallery")) {
        if (urls.length > 0) {
          nodes.push({ id: nextId("gal"), kind: "gallery", images: urls });
        }
      } else if (urls.length === 1) {
        nodes.push({ id: nextId("img"), kind: "image", imageUrl: urls[0] });
      } else if (/<table\b/i.test(snippet)) {
        const rows = parseTableRows(snippet);
        if (rows.length > 0) nodes.push({ id: nextId("tbl"), kind: "table", rows });
      }
      continue;
    }

    if (/^h[1-6]$/.test(tag)) {
      const text = stripHtml(snippet);
      if (text) {
        nodes.push({ id: nextId("h"), kind: "heading", level: parseInt(tag.slice(1), 10) || 2, text });
      }
      continue;
    }

    if (tag === "blockquote") {
      const text = stripHtml(snippet);
      if (text) nodes.push({ id: nextId("q"), kind: "quote", text });
      continue;
    }

    if (tag === "ul" || tag === "ol") {
      const liMatches = snippet.match(/<li\b[^>]*>[\s\S]*?<\/li>/gi) || [];
      const items = liMatches.map((li) => stripHtml(li)).filter(Boolean);
      if (items.length > 0) nodes.push({ id: nextId("list"), kind: "list", items });
      continue;
    }

    if (tag === "pre") {
      const code = decodeHtmlEntities(snippet.replace(/<[^>]+>/g, "").trim());
      if (code) nodes.push({ id: nextId("code"), kind: "code", text: code });
      continue;
    }

    if (tag === "table") {
      const rows = parseTableRows(snippet);
      if (rows.length > 0) nodes.push({ id: nextId("tbl"), kind: "table", rows });
      continue;
    }

    if (tag === "details") {
      const sumMatch = snippet.match(/<summary\b[^>]*>([\s\S]*?)<\/summary>/i);
      const summary = sumMatch ? stripHtml(sumMatch[1]): "Details";
      const rest = stripHtml(snippet.replace(/<summary\b[^>]*>[\s\S]*?<\/summary>/i, ""));
      nodes.push({ id: nextId("det"), kind: "details", summary, text: rest });
      continue;
    }

    if (tag === "p") {
      const imgs = snippet.match(/<img\b[^>]*>/gi) || [];
      for (const imgTag of imgs) {
        const uri = extractBestImageUrl(imgTag);
        if (uri) nodes.push({ id: nextId("img"), kind: "image", imageUrl: uri });
      }
      const yt = extractYoutubeUrl(snippet);
      if (yt && stripHtml(snippet).replace(yt, "").trim() === "") {
        nodes.push({ id: nextId("embed"), kind: "embed", label: "YouTube Video", summary: "Tap to watch video", text: yt });
        continue;
      }
      const text = stripHtml(snippet);
      if (text) nodes.push({ id: nextId("p"), kind: "paragraph", text });
    }
  }

  if (nodes.length === 0) {
    const fallback = stripHtml(cleaned);
    if (fallback) {
      nodes.push({ id: nextId("p"), kind: "paragraph", text: fallback });
    }
  }
  return nodes;
}

function parseTableRows(html: string): string[][] {
  const trMatches = html.match(/<tr\b[^>]*>[\s\S]*?<\/tr>/gi) || [];
  const rows: string[][] = [];
  for (const tr of trMatches) {
    const cellMatches = tr.match(/<(?:th|td)\b[^>]*>[\s\S]*?<\/(?:th|td)>/gi) || [];
    const cells = cellMatches.map((c) => stripHtml(c));
    if (cells.length > 0) rows.push(cells);
  }
  return rows;
}
`
}

// buildDeepLinksTS emits src/core/utils/deepLinks.ts:
// Bank/UPI/app scheme handler, Android intent:// S.browser_fallback_url parser, and bounds-safe deep-link path parser.
func buildDeepLinksTS() string {
	return `// SleekLocal Press2App — Payment Schemes, Android intent:// Fallback & Bounds-Safe Deep Links
import { Linking } from "react-native";

export const NON_HTTP_BANK_SCHEMES = [
  "upi:",
  "gpay:",
  "phonepe:",
  "paytmmp:",
  "tez:",
  "bhim:",
  "tel:",
  "mailto:",
  "whatsapp:",
];

export function isExternalAppScheme(url: string): boolean {
  const lower = (url || "").trim().toLowerCase();
  if (!lower) return false;
  if (lower.startsWith("intent://")) return true;
  return NON_HTTP_BANK_SCHEMES.some((prefix) => lower.startsWith(prefix));
}

export function parseAndroidIntentFallback(intentUrl: string): {
  schemeUrl: string | null;
  fallbackUrl: string | null;
} {
  const raw = (intentUrl || "").trim();
  if (!raw.toLowerCase().startsWith("intent://")) {
    return { schemeUrl: null, fallbackUrl: null };
  }
  const hashIdx = raw.indexOf("#Intent;");
  const hostPath = hashIdx > 9 ? raw.slice(9, hashIdx): raw.slice(9);
  const paramsPart = hashIdx >= 0 ? raw.slice(hashIdx + 8): "";
  const parts = paramsPart.split(";").filter(Boolean);

  let scheme = "";
  let fallbackUrl: string | null = null;
  for (const part of parts) {
    if (part.startsWith("scheme=")) {
      scheme = part.slice(7).trim();
    } else if (part.startsWith("S.browser_fallback_url=")) {
      try {
        fallbackUrl = decodeURIComponent(part.slice("S.browser_fallback_url=".length).trim());
      } catch {
        fallbackUrl = part.slice("S.browser_fallback_url=".length).trim();
      }
    }
  }
  const schemeUrl = scheme ? scheme + "://" + hostPath: null;
  return { schemeUrl, fallbackUrl };
}

export async function handleExternalCheckoutUrl(url: string): Promise<boolean> {
  const trimmed = (url || "").trim();
  if (!trimmed) return false;

  if (trimmed.toLowerCase().startsWith("intent://")) {
    const { schemeUrl, fallbackUrl } = parseAndroidIntentFallback(trimmed);
    if (schemeUrl) {
      try {
        const can = await Linking.canOpenURL(schemeUrl);
        if (can) {
          await Linking.openURL(schemeUrl);
          return true;
        }
      } catch {
        // Fall through to browser_fallback_url
      }
    }
    if (fallbackUrl && (fallbackUrl.startsWith("https://") || fallbackUrl.startsWith("http://"))) {
      try {
        await Linking.openURL(fallbackUrl);
        return true;
      } catch {
        return false;
      }
    }
    return false;
  }

  try {
    await Linking.openURL(trimmed);
    return true;
  } catch {
    return false;
  }
}

export function parseDeepLinkTarget(
  pathOrUrl: string
): { kind: "product" | "post" | "unknown"; idOrSlug: string } | null {
  const raw = (pathOrUrl || "").trim();
  if (!raw) return null;
  let pathname = raw;
  try {
    if (raw.includes("://")) {
      pathname = new URL(raw).pathname;
    }
  } catch {
    pathname = raw;
  }
  const segments = pathname
.split("?")[0]
.split("#")[0]
.split("/")
.map((s) => s.trim())
.filter(Boolean);

  if (segments.length === 0) return null;
  if (segments.length >= 2 && (segments[0] === "product" || segments[0] === "products")) {
    return { kind: "product", idOrSlug: segments[1] };
  }
  if (segments.length >= 2 && (segments[0] === "post" || segments[0] === "posts" || segments[0] === "article")) {
    return { kind: "post", idOrSlug: segments[1] };
  }
  return { kind: "unknown", idOrSlug: segments[segments.length - 1] };
}

/**
 * Resolves custom WordPress permalinks (/%postname%/, /YYYY/MM/slug/, localized product bases)
 * by falling back to GET /wp-json/sleek/v1/resolve-url?url=... on the Bridge plugin.
 */
export async function resolveDeepLinkTargetAsync(
  pathOrUrl: string
): Promise<{ kind: "product" | "post"; id: number } | null> {
  const direct = parseDeepLinkTarget(pathOrUrl);
  if (direct && (direct.kind === "product" || direct.kind === "post") && /^\d+$/.test(direct.idOrSlug)) {
    const id = parseInt(direct.idOrSlug, 10);
    if (id > 0) return { kind: direct.kind, id };
  }
  const { resolveWordPressUrl } = await import("../api/storeApi");
  const resolved = await resolveWordPressUrl(pathOrUrl);
  if (resolved && resolved.id > 0 && (resolved.type === "product" || resolved.type === "post")) {
    return { kind: resolved.type, id: resolved.id };
  }
  return null;
}
`
}
