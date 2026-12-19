package project

import "fmt"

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

// buildStoreContextTSX emits src/core/state/StoreContext.tsx:
// Reactive Cart (preserving Cart-Token across login), Auth, Profile, Wishlist, Recently Viewed (20), Recent Searches (10).
func buildStoreContextTSX() string {
	return `// SleekLocal Press2App — Reactive Store, Cart, Auth, Wishlist & History Context
import React, { createContext, useCallback, useContext, useEffect, useState } from "react";
import AsyncStorage from "@react-native-async-storage/async-storage";
import {
  AccountProfile,
  AuthUser,
  CheckoutHandoffItem,
  CustomerAddress,
  StoreCart,
  addToStoreCart,
  applyCartCoupon,
  clearStoreCartSession,
  fetchAccountProfile,
  fetchCart,
  hasStoredSession,
  isOfflineSource,
  loginAccount,
  logoutAccount,
  mergeGuestCart,
  registerAccount,
  removeCartCoupon,
  removeCartItem,
  selectShippingRate,
  updateAccountProfile,
  updateCartItem,
} from "../api/storeApi";
import { hydrateOfflineArticles } from "../storage/offlineReader";
import { triggerImpact, triggerSuccess } from "../utils/haptics";

const WISHLIST_KEY = "sleek_wishlist_ids_v1";
const RECENT_PRODUCTS_KEY = "sleek_recent_products_v1";
const RECENT_SEARCHES_KEY = "sleek_recent_searches_v1";

const EMPTY_CART: StoreCart = {
  items: [],
  coupons: [],
  items_count: 0,
  errors: [],
  totals: {
    total_items: "0",
    total_discount: "0",
    total_shipping: "0",
    total_tax: "0",
    total_price: "0",
    currency_symbol: "$",
    currency_minor_unit: 2,
  },
};

export interface StoreContextValue {
  cart: StoreCart;
  cartLoading: boolean;
  cartBusy: boolean;
  cartError: string;
  itemCount: number;
  refreshCart: () => Promise<void>;
  clearCart: () => Promise<void>;
  addToCart: (productId: number, quantity?: number, variation?: Array<{ attribute: string; value: string }>) => Promise<StoreCart>;
  updateQty: (itemKey: string, quantity: number) => Promise<void>;
  removeItem: (itemKey: string) => Promise<void>;
  applyCoupon: (code: string) => Promise<void>;
  removeCoupon: (code: string) => Promise<void>;
  chooseShippingRate: (packageId: number | string, rateId: string) => Promise<void>;

  user: AuthUser | null;
  profile: AccountProfile | null;
  isLoggedIn: boolean;
  authLoading: boolean;
  login: (username: string, password: string) => Promise<void>;
  register: (email: string, password: string, name: string) => Promise<void>;
  logout: () => Promise<void>;
  refreshProfile: () => Promise<void>;
  saveProfile: (payload: {
    first_name?: string;
    last_name?: string;
    display_name?: string;
    billing?: Partial<CustomerAddress>;
    shipping?: Partial<CustomerAddress>;
  }) => Promise<AccountProfile>;

  wishlist: number[];
  isWishlisted: (id: number) => boolean;
  toggleWishlist: (id: number) => void;
  recentProducts: number[];
  recordRecentProduct: (id: number) => void;
  recentSearches: string[];
  addRecentSearch: (term: string) => void;
  clearRecentSearches: () => void;

  lang: string;
  setLang: (code: string) => void;
}

const StoreContext = createContext<StoreContextValue | null>(null);

export function StoreProvider({ children }: { children: React.ReactNode }) {
  const [cart, setCart] = useState<StoreCart>(EMPTY_CART);
  const [cartLoading, setCartLoading] = useState(false);
  const [cartBusy, setCartBusy] = useState(false);
  const [cartError, setCartError] = useState("");

  const [user, setUser] = useState<AuthUser | null>(null);
  const [profile, setProfile] = useState<AccountProfile | null>(null);
  const [authLoading, setAuthLoading] = useState(false);

  const [wishlist, setWishlist] = useState<number[]>([]);
  const [recentProducts, setRecentProducts] = useState<number[]>([]);
  const [recentSearches, setRecentSearches] = useState<string[]>([]);
  const [lang, setLang] = useState("");

  const refreshCart = useCallback(async () => {
    if (isOfflineSource()) return;
    setCartLoading(true);
    setCartError("");
    try {
      const next = await fetchCart();
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not load cart");
    } finally {
      setCartLoading(false);
    }
  }, []);

  const clearCart = useCallback(async () => {
    setCart(EMPTY_CART);
    setCartError("");
    await clearStoreCartSession();
  }, []);

  const refreshProfile = useCallback(async () => {
    if (isOfflineSource()) return;
    const hasSess = await hasStoredSession();
    if (!hasSess) {
      setUser(null);
      setProfile(null);
      return;
    }
    setAuthLoading(true);
    try {
      const prof = await fetchAccountProfile();
      setProfile(prof);
      setUser({ id: prof.id, display_name: prof.display_name || prof.username, roles: prof.roles || [] });
    } catch {
      setUser(null);
      setProfile(null);
    } finally {
      setAuthLoading(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    const hydrate = async () => {
      try {
        const [wRaw, rpRaw, rsRaw] = await Promise.all([
          AsyncStorage.getItem(WISHLIST_KEY),
          AsyncStorage.getItem(RECENT_PRODUCTS_KEY),
          AsyncStorage.getItem(RECENT_SEARCHES_KEY),
          hydrateOfflineArticles(),
        ]);
        if (!active) return;
        if (wRaw) {
          const parsed = JSON.parse(wRaw);
          if (Array.isArray(parsed)) setWishlist(parsed.filter((n): n is number => typeof n === "number"));
        }
        if (rpRaw) {
          const parsed = JSON.parse(rpRaw);
          if (Array.isArray(parsed)) setRecentProducts(parsed.filter((n): n is number => typeof n === "number").slice(0, 20));
        }
        if (rsRaw) {
          const parsed = JSON.parse(rsRaw);
          if (Array.isArray(parsed)) setRecentSearches(parsed.filter((s): s is string => typeof s === "string").slice(0, 10));
        }
      } catch {
        // Ignore storage hydration errors
      }
      if (active) {
        void refreshCart();
        void refreshProfile();
      }
    };
    void hydrate();
    return () => {
      active = false;
    };
  }, [refreshCart, refreshProfile]);

  const addToCart = useCallback(
    async (productId: number, quantity = 1, variation?: Array<{ attribute: string; value: string }>) => {
      setCartBusy(true);
      setCartError("");
      try {
        const next = await addToStoreCart(productId, quantity, variation);
        setCart(next);
        triggerSuccess();
        return next;
      } catch (err) {
        const msg = err instanceof Error ? err.message: "Could not add item to cart";
        setCartError(msg);
        throw err;
      } finally {
        setCartBusy(false);
      }
    },
    []
);

  const updateQty = useCallback(async (itemKey: string, quantity: number) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = quantity <= 0 ? await removeCartItem(itemKey): await updateCartItem(itemKey, quantity);
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not update item quantity");
    } finally {
      setCartBusy(false);
    }
  }, []);

  const removeItem = useCallback(async (itemKey: string) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = await removeCartItem(itemKey);
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not remove item");
    } finally {
      setCartBusy(false);
    }
  }, []);

  const applyCoupon = useCallback(async (code: string) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = await applyCartCoupon(code);
      setCart(next);
    } catch (err) {
      const msg = err instanceof Error ? err.message: "Invalid coupon code";
      setCartError(msg);
      throw err;
    } finally {
      setCartBusy(false);
    }
  }, []);

  const removeCoupon = useCallback(async (code: string) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = await removeCartCoupon(code);
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not remove coupon");
    } finally {
      setCartBusy(false);
    }
  }, []);

  const chooseShippingRate = useCallback(async (packageId: number | string, rateId: string) => {
    setCartBusy(true);
    setCartError("");
    try {
      const next = await selectShippingRate(packageId, rateId);
      setCart(next);
    } catch (err) {
      setCartError(err instanceof Error ? err.message: "Could not select shipping method");
    } finally {
      setCartBusy(false);
    }
  }, []);

  const login = useCallback(
    async (username: string, password: string) => {
      setAuthLoading(true);
      try {
        const guestItems: CheckoutHandoffItem[] = (cart.items || []).map((it) => ({
          product_id: it.id,
          quantity: it.quantity,
          variation: it.variation,
        }));
        const guestCoupons = (cart.coupons || []).map((c) => c.code).filter(Boolean);
        const res = await loginAccount(username, password, guestItems, guestCoupons);
        setUser(res.user);
        if (guestItems.length > 0) {
          await mergeGuestCart(guestItems, guestCoupons).catch(() => {});
        }
        await refreshProfile();
        // Refresh cart while preserving Cart-Token across login
        await refreshCart();
      } finally {
        setAuthLoading(false);
      }
    },
    [cart.coupons, cart.items, refreshCart, refreshProfile]
);

  const register = useCallback(
    async (email: string, password: string, name: string) => {
      setAuthLoading(true);
      try {
        const res = await registerAccount(email, password, name);
        setUser(res.user);
        await refreshProfile();
        await refreshCart();
      } finally {
        setAuthLoading(false);
      }
    },
    [refreshCart, refreshProfile]
);

  const logout = useCallback(async () => {
    setAuthLoading(true);
    try {
      await logoutAccount();
      setUser(null);
      setProfile(null);
    } finally {
      setAuthLoading(false);
    }
  }, []);

  const saveProfile = useCallback(
    async (payload: {
      first_name?: string;
      last_name?: string;
      display_name?: string;
      billing?: Partial<CustomerAddress>;
      shipping?: Partial<CustomerAddress>;
    }) => {
      const updated = await updateAccountProfile(payload);
      setProfile(updated);
      setUser({ id: updated.id, display_name: updated.display_name || updated.username, roles: updated.roles || [] });
      return updated;
    },
    []
);

  const isWishlisted = useCallback((id: number) => wishlist.includes(id), [wishlist]);

  const toggleWishlist = useCallback((id: number) => {
    triggerImpact();
    setWishlist((prev) => {
      const next = prev.includes(id) ? prev.filter((x) => x !== id): [id,...prev];
      void AsyncStorage.setItem(WISHLIST_KEY, JSON.stringify(next));
      return next;
    });
  }, []);

  const recordRecentProduct = useCallback((id: number) => {
    if (!id || id <= 0) return;
    setRecentProducts((prev) => {
      const next = [id,...prev.filter((x) => x !== id)].slice(0, 20);
      void AsyncStorage.setItem(RECENT_PRODUCTS_KEY, JSON.stringify(next));
      return next;
    });
  }, []);

  const addRecentSearch = useCallback((term: string) => {
    const clean = term.trim();
    if (!clean) return;
    setRecentSearches((prev) => {
      const next = [clean,...prev.filter((x) => x.toLowerCase() !== clean.toLowerCase())].slice(0, 10);
      void AsyncStorage.setItem(RECENT_SEARCHES_KEY, JSON.stringify(next));
      return next;
    });
  }, []);

  const clearRecentSearches = useCallback(() => {
    setRecentSearches([]);
    void AsyncStorage.removeItem(RECENT_SEARCHES_KEY);
  }, []);

  return (
    <StoreContext.Provider
      value={{
        cart,
        cartLoading,
        cartBusy,
        cartError,
        itemCount: cart.items_count || 0,
        refreshCart,
        clearCart,
        addToCart,
        updateQty,
        removeItem,
        applyCoupon,
        removeCoupon,
        chooseShippingRate,
        user,
        profile,
        isLoggedIn: Boolean(user),
        authLoading,
        login,
        register,
        logout,
        refreshProfile,
        saveProfile,
        wishlist,
        isWishlisted,
        toggleWishlist,
        recentProducts,
        recordRecentProduct,
        recentSearches,
        addRecentSearch,
        clearRecentSearches,
        lang,
        setLang,
      }}
    >
      {children}
    </StoreContext.Provider>
);
}

export function useStore(): StoreContextValue {
  const ctx = useContext(StoreContext);
  if (!ctx) {
    throw new Error("useStore must be used inside StoreProvider");
  }
  return ctx;
}
`
}

// buildCheckoutWebViewTSX emits src/core/components/CheckoutWebView.tsx.
// When hasCommerce is true, uses react-native-webview with authenticated POST handoff,
// non-HTTP bank scheme / Android intent:// fallback interception, and multi-pattern Thank-You detection.
// When hasCommerce is false, emits a WebBrowser fallback so non-commerce kits keep 0 WebView dependencies.
func buildCheckoutWebViewTSX(hasCommerce bool) string {
	if !hasCommerce {
		return `import React from "react";
import { Pressable, Text, View } from "react-native";
import * as WebBrowser from "expo-web-browser";

export interface CheckoutWebViewProps {
  checkoutUrl: string;
  handoffToken: string;
  accentHex: string;
  orderReceivedEndpoint?: string;
  onOrderComplete: (orderId?: number) => void;
  onOpenExternal: () => void;
}

export function CheckoutWebView({ checkoutUrl, accentHex, onOpenExternal }: CheckoutWebViewProps) {
  return (
    <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 12 }}>
      <Text style={{ fontSize: 16, fontWeight: "700", textAlign: "center" }}>Secure Checkout</Text>
      <Text style={{ fontSize: 13.5, color: "#525B6C", textAlign: "center" }}>
        Continue in your system browser to complete checkout securely.
      </Text>
      <Pressable
        onPress={() => {
          onOpenExternal();
          void WebBrowser.openBrowserAsync(checkoutUrl);
        }}
        style={{ backgroundColor: accentHex, paddingHorizontal: 20, paddingVertical: 12, borderRadius: 12, borderCurve: "continuous" }}
      >
        <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>Open in System Browser</Text>
      </Pressable>
    </View>
);
}
`
	}

	return `import React from "react";
import { ActivityIndicator, View } from "react-native";
import { WebView, WebViewMessageEvent } from "react-native-webview";
import { handleExternalCheckoutUrl, isExternalAppScheme } from "../utils/deepLinks";

export interface CheckoutWebViewProps {
  checkoutUrl: string;
  handoffToken: string;
  accentHex: string;
  orderReceivedEndpoint?: string;
  onOrderComplete: (orderId?: number) => void;
  onOpenExternal: () => void;
}

function isThankYouUrl(url: string, endpoint = "order-received"): boolean {
  const lower = (url || "").toLowerCase();
  const ep = (endpoint || "order-received").trim().toLowerCase().replace(/^\/+|\/+$/g, "");
  return (
    (ep !== "" && lower.includes("/" + ep + "/")) ||
    lower.includes("/order-received/") ||
    lower.includes("order-confirmation")
);
}

function extractOrderIdFromUrl(url: string, endpoint = "order-received"): number | undefined {
  const ep = (endpoint || "order-received").trim().replace(/^\/+|\/+$/g, "").replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  if (ep) {
    const dynRe = new RegExp(ep + "\\/(\\d+)", "i");
    const dm = (url || "").match(dynRe);
    if (dm && dm[1]) {
      const id = parseInt(dm[1], 10);
      if (Number.isFinite(id)) return id;
    }
  }
  const m = (url || "").match(/order-received\/(\d+)/i);
  if (m && m[1]) {
    const id = parseInt(m[1], 10);
    return Number.isFinite(id) ? id: undefined;
  }
  return undefined;
}

export function CheckoutWebView({
  checkoutUrl,
  handoffToken,
  accentHex,
  orderReceivedEndpoint,
  onOrderComplete,
}: CheckoutWebViewProps) {
  const postBody = "sleek_handoff_token=" + encodeURIComponent(handoffToken);

  const handleMessage = (event: WebViewMessageEvent) => {
    try {
      const data = JSON.parse(event.nativeEvent.data) as { event?: string; order_id?: number };
      if (data && data.event === "order_complete") {
        onOrderComplete(typeof data.order_id === "number" ? data.order_id: undefined);
      }
    } catch {
      // Ignore non-JSON messages
    }
  };

  return (
    <WebView
      source={{
        uri: checkoutUrl,
        method: "POST",
        headers: { "Content-Type": "application/x-www-form-urlencoded" },
        body: postBody,
      }}
      startInLoadingState
      renderLoading={() => (
        <View style={{ flex: 1, justifyContent: "center", alignItems: "center" }}>
          <ActivityIndicator size="large" color={accentHex} />
        </View>
)}
      onMessage={handleMessage}
      onShouldStartLoadWithRequest={(req) => {
        const target = req.url || "";
        if (isExternalAppScheme(target)) {
          void handleExternalCheckoutUrl(target);
          return false;
        }
        return true;
      }}
      onNavigationStateChange={(nav) => {
        if (nav.url && isThankYouUrl(nav.url, orderReceivedEndpoint)) {
          onOrderComplete(extractOrderIdFromUrl(nav.url, orderReceivedEndpoint));
        }
      }}
      setSupportMultipleWindows={false}
      javaScriptEnabled
      domStorageEnabled
      sharedCookiesEnabled
      thirdPartyCookiesEnabled
      style={{ flex: 1 }}
    />
);
}
`
}

// buildCheckoutWebViewWebTSX emits src/core/components/CheckoutWebView.web.tsx for clean Expo Web exports.
// Submits the single-use handoffToken via an auto-submitting POST form instead of dropping it with a bare GET.
func buildCheckoutWebViewWebTSX() string {
	return `import React from "react";
import { Pressable, Text, View } from "react-native";
import * as WebBrowser from "expo-web-browser";

export interface CheckoutWebViewProps {
  checkoutUrl: string;
  handoffToken: string;
  accentHex: string;
  orderReceivedEndpoint?: string;
  onOrderComplete: (orderId?: number) => void;
  onOpenExternal: () => void;
}

function submitCheckoutPostForm(checkoutUrl: string, handoffToken: string): boolean {
  if (typeof document === "undefined" || !checkoutUrl || !handoffToken) {
    return false;
  }
  const form = document.createElement("form");
  form.method = "POST";
  form.action = checkoutUrl;
  form.target = "_blank";
  form.rel = "noopener";
  form.style.display = "none";

  const input = document.createElement("input");
  input.type = "hidden";
  input.name = "sleek_handoff_token";
  input.value = handoffToken;
  form.appendChild(input);

  document.body.appendChild(form);
  form.submit();
  document.body.removeChild(form);
  return true;
}

export function CheckoutWebView({ checkoutUrl, handoffToken, accentHex, onOrderComplete, onOpenExternal }: CheckoutWebViewProps) {
  return (
    <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 14 }}>
      <Text style={{ fontSize: 17, fontWeight: "700", textAlign: "center" }}>Secure WooCommerce Checkout</Text>
      <Text style={{ fontSize: 13.5, color: "#525B6C", textAlign: "center", maxWidth: 420 }}>
        Your single-use checkout handoff is ready. Open checkout in your browser to complete payment via your store gateways.
      </Text>
      <Pressable
        onPress={() => {
          onOpenExternal();
          if (!submitCheckoutPostForm(checkoutUrl, handoffToken)) {
            void WebBrowser.openBrowserAsync(checkoutUrl);
          }
        }}
        style={{ backgroundColor: accentHex, paddingHorizontal: 20, paddingVertical: 12, borderRadius: 12, borderCurve: "continuous" }}
      >
        <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>Open Checkout in Browser</Text>
      </Pressable>
      <Pressable
        onPress={() => onOrderComplete(undefined)}
        style={{ paddingHorizontal: 16, paddingVertical: 8, borderRadius: 10, borderWidth: 1, borderColor: "#CBD5E1" }}
      >
        <Text style={{ fontSize: 13, fontWeight: "600", color: "#334155" }}>I Completed My Order</Text>
      </Pressable>
    </View>
);
}
`
}

// buildBlockRendererTSX emits src/components/BlockRenderer.tsx:
// Virtualized paginated product_grid (FlatList or FlashList), live category_strip, debounced AbortController search_bar,
// live Store API cart_summary + coupons + shipping, complete profile_card My Account hub, virtualized posts_feed,
// live flash_sale_countdown, responsive bento_grid, and offline sample fallback ONLY when offline.
func buildBlockRendererTSX(flags FeatureFlags) string {
	listImport := ""
	listTag := "FlatList"
	if flags.EnableFlashList {
		listImport = "\nimport { FlashList } from \"@shopify/flash-list\";"
		listTag = "FlashList"
	}
	pushImport := ""
	pushJSX := ""
	if flags.EnablePush {
		pushImport = "\nimport { PushRegistrationCard } from \"../core/utils/push\";"
		pushJSX = "\n <PushRegistrationCard />"
	}
	webViewImport := ""
	webEmbedBody := ` const safeTarget = resolvedUrl;
  return (
    <View style={{ backgroundColor: tokens.card, borderRadius: tokens.radius, borderCurve: "continuous", borderWidth: 1, borderColor: borderCol, padding: 14, gap: 8 }}>
      <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      {safeTarget !== "" ? (
        <>
          <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={1}>{safeTarget}</Text>
          <Pressable
            onPress={() => void WebBrowser.openBrowserAsync(safeTarget)}
            style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 10 }}
          >
            <Text style={{ color: "#FFFFFF", fontSize: 12.5, fontWeight: "700" }}>Open Page</Text>
          </Pressable>
        </>
): (
        <Text style={{ fontSize: 12.5, color: tokens.muted }}>Connect a live WordPress site to view this embedded page.</Text>
)}
    </View>
);`
	if flags.HasCommerce || flags.HasWebEmbed {
		webViewImport = "\nimport { WebView } from \"react-native-webview\";"
		webEmbedBody = ` const safeTarget = resolvedUrl;
  const embedHeight = typeof block.props?.height === "number" ? Math.max(220, Math.min(800, block.props.height)): 380;
  if (!safeTarget) {
    return (
      <View style={{ backgroundColor: tokens.card, borderRadius: tokens.radius, borderCurve: "continuous", borderWidth: 1, borderColor: borderCol, padding: 14, gap: 6 }}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        <Text style={{ fontSize: 12.5, color: tokens.muted }}>Connect a live WordPress site to render this embedded page.</Text>
      </View>
);
  }
  if (Platform.OS === "web") {
    return (
      <View style={{ backgroundColor: tokens.card, borderRadius: tokens.radius, borderCurve: "continuous", borderWidth: 1, borderColor: borderCol, padding: 14, gap: 8 }}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={1}>{safeTarget}</Text>
        <Pressable
          onPress={() => void WebBrowser.openBrowserAsync(safeTarget)}
          style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 10 }}
        >
          <Text style={{ color: "#FFFFFF", fontSize: 12.5, fontWeight: "700" }}>Open Page</Text>
        </Pressable>
      </View>
);
  }
  return (
    <View style={{ backgroundColor: tokens.card, borderRadius: tokens.radius, borderCurve: "continuous", borderWidth: 1, borderColor: borderCol, overflow: "hidden" }}>
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingHorizontal: 12, paddingVertical: 9, borderBottomWidth: 1, borderBottomColor: borderCol }}>
        <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }} numberOfLines={1}>{block.title}</Text>
        <Pressable onPress={() => void WebBrowser.openBrowserAsync(safeTarget)}>
          <Text style={{ fontSize: 11.5, fontWeight: "700", color: accent }}>Open</Text>
        </Pressable>
      </View>
      <View style={{ height: embedHeight }}>
        <WebView source={{ uri: safeTarget }} style={{ flex: 1 }} startInLoadingState />
      </View>
    </View>
);`
	}
	barcodeImport := ""
	barcodeState := ""
	barcodeBtn := ""
	barcodeModal := ""
	if flags.EnableBarcode {
		barcodeImport = "\nimport { BarcodeScannerModal } from \"../core/components/BarcodeScannerModal\";"
		barcodeState = "\n const [scannerOpen, setScannerOpen] = useState(false);"
		barcodeBtn = `
          <Pressable
            onPress={() => setScannerOpen(true)}
            style={{
              backgroundColor: accent,
              borderRadius: tokens.radius,
              paddingHorizontal: 12,
              paddingVertical: 11,
            }}
          >
            <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12 }}>Scan</Text>
          </Pressable>`
		barcodeModal = `
      <BarcodeScannerModal
        visible={scannerOpen}
        accentHex={accent}
        onClose={() => setScannerOpen(false)}
        onScanned={(code) => {
          setScannerOpen(false);
          setSkuInput(code);
          void lookupBarcodeSKU(code)
.then((hit) => router.push(("/product/" + hit.id) as never))
.catch((err) => setError(err instanceof Error ? err.message: "No product found for SKU " + code));
        }}
      />`
	}

	return fmt.Sprintf(`// SleekLocal Press2App — Production Native BlockRenderer (29 Pure-JSON Blocks, Virtualized Catalogs, Live Cart, Account Hub, Live Posts)
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ActivityIndicator,
  FlatList,
  Modal,
  NativeScrollEvent,
  NativeSyntheticEvent,
  Platform,
  Pressable,
  RefreshControl,
  ScrollView,
  Text,
  TextInput,
  View,
  useWindowDimensions,
} from "react-native";%s%s%s%s
import { Image } from "expo-image";
import { useRouter } from "expo-router";
import * as WebBrowser from "expo-web-browser";
import schema from "../config/app-schema.json";
import { useThemeTokens } from "../hooks/useThemeTokens";
import { useStore } from "../core/state/StoreContext";
import {
  ProductReview,
  StoreCategory,
  StoreProduct,
  WORDPRESS_URL,
  WordPressPost,
  cacheProductsPageOffline,
  fetchRecentStoreReviews,
  fetchStoreCategories,
  fetchStoreProductsPage,
  fetchWordPressCategories,
  fetchWordPressPostsPage,
  getCachedProductsPageOffline,
  isOfflineSource,
  lookupBarcodeSKU,
  submitContactInquiry,
} from "../core/api/storeApi";
import { computeSalePercent, estimateReadingMinutes, formatMinorPrice } from "../core/utils/html";
import { triggerImpact } from "../core/utils/haptics";
import { resolveBlockImageSource } from "../core/utils/studioPhotos";

export interface ScreenBlock {
  id: string;
  type: string;
  title: string;
  visible: boolean;
  style_preset: string;
  data_binding?: string;
  accent?: string;
  action?: { type: string; target?: string };
  props?: Record<string, unknown>;
}

type SortOption = {
  id: string;
  label: string;
  orderby: "menu_order" | "date" | "popularity" | "rating" | "price";
  order: "asc" | "desc";
};

const SORT_OPTIONS: SortOption[] = [
  { id: "featured", label: "Featured", orderby: "menu_order", order: "asc" },
  { id: "newest", label: "Newest", orderby: "date", order: "desc" },
  { id: "popular", label: "Popularity", orderby: "popularity", order: "desc" },
  { id: "rating", label: "Rating", orderby: "rating", order: "desc" },
  { id: "price_asc", label: "Price: Low-High", orderby: "price", order: "asc" },
  { id: "price_desc", label: "Price: High-Low", orderby: "price", order: "desc" },
];

const SAMPLE_PRODUCTS: StoreProduct[] = [
  {
    id: 1,
    name: "Studio Mechanical Keyboard",
    slug: "studio-keyboard",
    type: "simple",
    short_description: "Tactile aluminum wireless keyboard.",
    average_rating: "4.9",
    on_sale: true,
    is_in_stock: true,
    prices: { price: "14900", regular_price: "18900", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
  {
    id: 2,
    name: "Ceramic Pour-Over Set",
    slug: "ceramic-pour-over",
    type: "simple",
    short_description: "Hand-glazed matte carafe & dripper.",
    average_rating: "4.8",
    on_sale: false,
    is_in_stock: true,
    prices: { price: "6400", regular_price: "6400", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
];

const SAMPLE_POSTS: WordPressPost[] = [
  {
    id: 1,
    date: "2026-01-15T10:00:00",
    title: { rendered: "Welcome to Your Offline Sample Reader" },
    excerpt: { rendered: "Connect a live WordPress URL in Step 1 to stream real posts, Gutenberg blocks, and comments." },
    content: { rendered: "<p>Connect a live WordPress URL to stream your real editorial archive.</p>" },
  },
];

function FlashSaleCountdownBlock({
  block,
  accent,
  onPress,
}: {
  block: ScreenBlock;
  accent: string;
  onPress: () => void;
}) {
  const initialHrs = typeof block.props?.hours_remaining === "number" ? block.props.hours_remaining: 8;
  const [secondsLeft, setSecondsLeft] = useState(Math.max(60, Math.round(initialHrs * 3600)));

  useEffect(() => {
    const t = setInterval(() => setSecondsLeft((s) => (s > 0 ? s - 1: 0)), 1000);
    return () => clearInterval(t);
  }, []);

  const h = Math.floor(secondsLeft / 3600);
  const m = Math.floor((secondsLeft %% 3600) / 60);
  const s = secondsLeft %% 60;
  const pad = (n: number) => (n < 10 ? "0" + n: String(n));

  return (
    <Pressable
      onPress={onPress}
      style={({ pressed }) => ({
        opacity: pressed ? 0.92: 1,
        borderRadius: 16,
        borderCurve: "continuous",
        backgroundColor: accent,
        padding: 16,
        gap: 8,
      })}
    >
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between" }}>
        <Text style={{ fontSize: 10.5, fontWeight: "800", color: "rgba(255,255,255,0.9)", letterSpacing: 0.6 }}>
          {typeof block.props?.badge === "string" ? block.props.badge: "FLASH SALE"}
        </Text>
        <View style={{ backgroundColor: "rgba(0,0,0,0.22)", paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 }}>
          <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700", fontVariant: ["tabular-nums"] }}>
            {pad(h)}:{pad(m)}:{pad(s)}
          </Text>
        </View>
      </View>
      <Text style={{ fontSize: 17, fontWeight: "700", color: "#FFFFFF" }}>{block.title}</Text>
      {typeof block.props?.subtitle === "string" && (
        <Text style={{ fontSize: 13, color: "rgba(255,255,255,0.88)" }}>{block.props.subtitle}</Text>
)}
    </Pressable>
);
}

function CategoriesBarBlock({
  block,
  accent,
  selectedCategory,
  onSelectCategory,
  onNavigate,
}: {
  block: ScreenBlock;
  accent: string;
  selectedCategory: number | null;
  onSelectCategory?: (id: number | null) => void;
  onNavigate: () => void;
}) {
  const tokens = useThemeTokens();
  const { lang } = useStore();
  const [cats, setCats] = useState<StoreCategory[]>([]);
  const isWP = (block.data_binding || "").startsWith("wp:");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) return;
    const loader = isWP ? fetchWordPressCategories(lang): fetchStoreCategories(lang);
    void loader
.then((list) => {
        if (active) setCats(list);
      })
.catch(() => {});
    return () => {
      active = false;
    };
  }, [isWP, lang]);

  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>{block.title}</Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
        <Pressable
          onPress={() => (onSelectCategory ? onSelectCategory(null): onNavigate())}
          style={{
            paddingHorizontal: 14,
            paddingVertical: 8,
            borderRadius: 999,
            backgroundColor: selectedCategory === null ? accent: tokens.card,
            borderWidth: 1,
            borderColor: selectedCategory === null ? accent: borderCol,
          }}
        >
          <Text style={{ fontSize: 12.5, fontWeight: "600", color: selectedCategory === null ? "#FFFFFF": tokens.text }}>
            All
          </Text>
        </Pressable>
        {cats.map((c) => {
          const active = selectedCategory === c.id;
          return (
            <Pressable
              key={c.id}
              onPress={() => (onSelectCategory ? onSelectCategory(c.id): onNavigate())}
              style={{
                paddingHorizontal: 14,
                paddingVertical: 8,
                borderRadius: 999,
                backgroundColor: active ? accent: tokens.card,
                borderWidth: 1,
                borderColor: active ? accent: borderCol,
              }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "600", color: active ? "#FFFFFF": tokens.text }}>
                {c.name} ({c.count})
              </Text>
            </Pressable>
);
        })}
      </ScrollView>
    </View>
);
}

function SearchBarBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { recentSearches, addRecentSearch, clearRecentSearches, lang } = useStore();
  const [query, setQuery] = useState("");
  const [skuInput, setSkuInput] = useState("");
  const [showSkuLookup, setShowSkuLookup] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [products, setProducts] = useState<StoreProduct[]>([]);
  const [posts, setPosts] = useState<WordPressPost[]>([]);%s
  const abortRef = useRef<AbortController | null>(null);
  const isWpOnly = (block.data_binding || "").startsWith("wp:");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    const trimmed = query.trim();
    if (!trimmed) {
      setProducts([]);
      setPosts([]);
      setError("");
      setLoading(false);
      return;
    }
    const timer = setTimeout(() => {
      if (abortRef.current) abortRef.current.abort();
      const ctrl = new AbortController();
      abortRef.current = ctrl;
      if (isOfflineSource()) {
        setProducts(SAMPLE_PRODUCTS.filter((p) => p.name.toLowerCase().includes(trimmed.toLowerCase())));
        setPosts(SAMPLE_POSTS.filter((p) => p.title.rendered.toLowerCase().includes(trimmed.toLowerCase())));
        return;
      }
      setLoading(true);
      setError("");
      addRecentSearch(trimmed);
      const jobs: Array<Promise<void>> = [];
      if (!isWpOnly) {
        jobs.push(
          fetchStoreProductsPage({ search: trimmed, perPage: 12, lang, signal: ctrl.signal })
.then((res) => setProducts(res.items))
.catch(() => {})
);
      }
      jobs.push(
        fetchWordPressPostsPage({ search: trimmed, perPage: 6, lang, signal: ctrl.signal })
.then((res) => setPosts(res.items))
.catch(() => {})
);
      void Promise.all(jobs).finally(() => {
        if (!ctrl.signal.aborted) setLoading(false);
      });
    }, 350);

    return () => clearTimeout(timer);
  }, [query, isWpOnly, lang, addRecentSearch]);

  const handleSkuSearch = async () => {
    const clean = skuInput.trim();
    if (!clean) return;
    setError("");
    try {
      const hit = await lookupBarcodeSKU(clean);
      router.push(("/product/" + hit.id) as never);
    } catch (err) {
      setError(err instanceof Error ? err.message: "No product found for SKU " + clean);
    }
  };

  return (
    <View style={{ gap: 12 }}>
      <View style={{ flexDirection: "row", gap: 8, alignItems: "center" }}>
        <TextInput
          value={query}
          onChangeText={setQuery}
          placeholder={block.title || "Search products & stories..."}
          placeholderTextColor={tokens.muted}
          returnKeyType="search"
          style={{
            flex: 1,
            backgroundColor: tokens.card,
            color: tokens.text,
            borderWidth: 1,
            borderColor: borderCol,
            borderRadius: tokens.radius,
            paddingHorizontal: 14,
            paddingVertical: 11,
            fontSize: 14,
          }}
        />
        {!isWpOnly && (
          <Pressable
            onPress={() => setShowSkuLookup((v) => !v)}
            style={{
              backgroundColor: tokens.card,
              borderWidth: 1,
              borderColor: borderCol,
              borderRadius: tokens.radius,
              paddingHorizontal: 12,
              paddingVertical: 11,
            }}
          >
            <Text style={{ color: accent, fontWeight: "700", fontSize: 12 }}>SKU</Text>
          </Pressable>
)}%s
      </View>%s

      {showSkuLookup && (
        <View style={{ flexDirection: "row", gap: 8 }}>
          <TextInput
            value={skuInput}
            onChangeText={setSkuInput}
            placeholder="Enter or scan product SKU..."
            placeholderTextColor={tokens.muted}
            style={{
              flex: 1,
              backgroundColor: tokens.card,
              color: tokens.text,
              borderWidth: 1,
              borderColor: borderCol,
              borderRadius: 10,
              paddingHorizontal: 12,
              paddingVertical: 9,
              fontSize: 13,
            }}
          />
          <Pressable
            onPress={() => void handleSkuSearch()}
            style={{ backgroundColor: accent, borderRadius: 10, paddingHorizontal: 14, justifyContent: "center" }}
          >
            <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12.5 }}>Find</Text>
          </Pressable>
        </View>
)}

      {!query.trim() && recentSearches.length > 0 && (
        <View style={{ gap: 8 }}>
          <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
            <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.muted }}>RECENT SEARCHES</Text>
            <Pressable onPress={clearRecentSearches}>
              <Text style={{ fontSize: 12, color: accent, fontWeight: "600" }}>Clear</Text>
            </Pressable>
          </View>
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
            {recentSearches.map((term) => (
              <Pressable
                key={term}
                onPress={() => setQuery(term)}
                style={{
                  backgroundColor: tokens.card,
                  borderWidth: 1,
                  borderColor: borderCol,
                  borderRadius: 999,
                  paddingHorizontal: 12,
                  paddingVertical: 6,
                }}
              >
                <Text style={{ fontSize: 12.5, color: tokens.text }}>{term}</Text>
              </Pressable>
))}
          </View>
        </View>
)}

      {loading && <ActivityIndicator color={accent} />}
      {error !== "" && <Text style={{ color: "#DC2626", fontSize: 12.5 }}>{error}</Text>}

      {products.length > 0 && (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.muted }}>PRODUCTS ({products.length})</Text>
          {products.map((p) => (
            <Pressable
              key={p.id}
              onPress={() => router.push(("/product/" + p.id) as never)}
              style={{
                flexDirection: "row",
                alignItems: "center",
                gap: 12,
                backgroundColor: tokens.card,
                borderRadius: 12,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                padding: 10,
              }}
            >
              {p.images?.[0]?.src ? (
                <Image
                  source={{ uri: p.images[0].src }}
                  recyclingKey={"srch-p-" + p.id}
                  contentFit="cover"
                  style={{ width: 52, height: 52, borderRadius: 8 }}
                />
): (
                <View style={{ width: 52, height: 52, borderRadius: 8, backgroundColor: borderCol }} />
)}
              <View style={{ flex: 1 }}>
                <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }} numberOfLines={1}>
                  {p.name}
                </Text>
                <Text style={{ fontSize: 13, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                  {formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol)}
                </Text>
              </View>
            </Pressable>
))}
        </View>
)}

      {posts.length > 0 && (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.muted }}>ARTICLES ({posts.length})</Text>
          {posts.map((post) => (
            <Pressable
              key={post.id}
              onPress={() => router.push(("/post/" + post.id) as never)}
              style={{
                backgroundColor: tokens.card,
                borderRadius: 12,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                padding: 12,
                gap: 4,
              }}
            >
              <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }} numberOfLines={2}>
                {post.title.rendered}
              </Text>
              <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={2}>
                {post.excerpt.rendered}
              </Text>
            </Pressable>
))}
        </View>
)}
    </View>
);
}

function CartSummaryBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const {
    cart,
    cartLoading,
    cartBusy,
    cartError,
    refreshCart,
    updateQty,
    removeItem,
    applyCoupon,
    removeCoupon,
    chooseShippingRate,
  } = useStore();
  const [couponCode, setCouponCode] = useState("");
  const [couponFeedback, setCouponFeedback] = useState("");
  const [localQty, setLocalQty] = useState<Record<string, number>>({});
  const timersRef = useRef<Record<string, ReturnType<typeof setTimeout>>>({});
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    const next: Record<string, number> = {};
    for (const item of cart.items) next[item.key] = item.quantity;
    setLocalQty(next);
  }, [cart.items]);

  const scheduleQty = (key: string, nextQty: number) => {
    setLocalQty((prev) => ({...prev, [key]: nextQty }));
    if (timersRef.current[key]) clearTimeout(timersRef.current[key]);
    timersRef.current[key] = setTimeout(() => {
      void updateQty(key, nextQty);
    }, 250);
  };

  const handleApplyCoupon = async () => {
    if (!couponCode.trim()) return;
    setCouponFeedback("");
    try {
      await applyCoupon(couponCode.trim());
      setCouponCode("");
      setCouponFeedback("Coupon applied.");
    } catch (err) {
      setCouponFeedback(err instanceof Error ? err.message: "Could not apply coupon.");
    }
  };

  if (cartLoading && cart.items.length === 0) {
    return (
      <View style={{ padding: 24, alignItems: "center" }}>
        <ActivityIndicator color={accent} />
      </View>
);
  }

  if (cart.items.length === 0) {
    return (
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          padding: 24,
          alignItems: "center",
          gap: 10,
        }}
      >
        <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>Your cart is empty</Text>
        <Text style={{ fontSize: 13, color: tokens.muted, textAlign: "center" }}>
          Add products from the catalog to start checkout.
        </Text>
        <Pressable
          onPress={() => router.push("/(tabs)/shop" as never)}
          style={{ backgroundColor: accent, paddingHorizontal: 18, paddingVertical: 10, borderRadius: 12, borderCurve: "continuous" }}
        >
          <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 13 }}>Browse Catalog</Text>
        </Pressable>
      </View>
);
  }

  const unit = cart.totals.currency_minor_unit ?? 2;
  const sym = cart.totals.currency_symbol || "$";
  const rawThreshold =
    typeof block.props?.free_shipping_threshold === "number"
      ? block.props.free_shipping_threshold
: schema.widgets.free_shipping_threshold;
  const freeShipThreshold = Number.isFinite(rawThreshold) ? rawThreshold: 75;
  const subtotalMajor = (parseInt(cart.totals.total_items || "0", 10) || 0) / Math.pow(10, unit);
  const remainingForFreeShip = Math.max(0, freeShipThreshold - subtotalMajor);
  const freeShipPct =
    freeShipThreshold > 0 ? Math.min(100, Math.round((subtotalMajor / freeShipThreshold) * 100)): 100;

  return (
    <View style={{ gap: 12 }}>
      {freeShipThreshold > 0 && (
        <View
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 12,
            gap: 8,
          }}
        >
          <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
            <Text style={{ fontSize: 13, fontWeight: "700", color: remainingForFreeShip <= 0 ? "#059669": tokens.text }}>
              {remainingForFreeShip <= 0
                ? "You unlocked Free Shipping!"
: "Add " + sym + remainingForFreeShip.toFixed(2) + " more for Free Shipping"}
            </Text>
            <Text style={{ fontSize: 11.5, color: tokens.muted, fontVariant: ["tabular-nums"] }}>
              {freeShipPct}%%
            </Text>
          </View>
          <View style={{ height: 6, borderRadius: 999, backgroundColor: borderCol, flexDirection: "row", overflow: "hidden" }}>
            <View style={{ flex: Math.max(2, freeShipPct), backgroundColor: remainingForFreeShip <= 0 ? "#10B981": accent, borderRadius: 999 }} />
            <View style={{ flex: Math.max(0, 100 - freeShipPct) }} />
          </View>
        </View>
)}
      {(cartError !== "" || (cart.errors && cart.errors.length > 0)) && (
        <View style={{ backgroundColor: "rgba(220,38,38,0.1)", borderWidth: 1, borderColor: "#DC2626", borderRadius: 12, padding: 12, gap: 4 }}>
          {cartError !== "" && <Text style={{ color: "#DC2626", fontSize: 12.5, fontWeight: "600" }}>{cartError}</Text>}
          {(cart.errors || []).map((e, idx) => (
            <Text key={idx} style={{ color: "#DC2626", fontSize: 12.5 }}>
              {e.message}
            </Text>
))}
        </View>
)}

      {cart.items.map((item) => {
        const qty = localQty[item.key] ?? item.quantity;
        const minQ = item.quantity_limits?.minimum ?? 1;
        const maxQ = item.quantity_limits?.maximum ?? 99;
        const step = item.quantity_limits?.multiple_of ?? 1;
        const editable = item.quantity_limits?.editable !== false;
        return (
          <View
            key={item.key}
            style={{
              flexDirection: "row",
              gap: 12,
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 12,
            }}
          >
            {item.images?.[0]?.src ? (
              <Image
                source={{ uri: item.images[0].src }}
                recyclingKey={"cart-" + item.key}
                contentFit="cover"
                style={{ width: 68, height: 68, borderRadius: 10 }}
              />
): (
              <View style={{ width: 68, height: 68, borderRadius: 10, backgroundColor: borderCol }} />
)}
            <View style={{ flex: 1, gap: 4 }}>
              <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }} numberOfLines={2}>
                {item.name}
              </Text>
              {item.variation && item.variation.length > 0 && (
                <Text style={{ fontSize: 11.5, color: tokens.muted }}>
                  {item.variation.map((v) => v.attribute + ": " + v.value).join(" · ")}
                </Text>
)}
              <Text style={{ fontSize: 13.5, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(item.totals.line_total, item.totals.currency_minor_unit, item.totals.currency_symbol)}
              </Text>
              <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", marginTop: 4 }}>
                {editable ? (
                  <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                    <Pressable
                      onPress={() => scheduleQty(item.key, Math.max(minQ - step <= 0 ? 0: minQ, qty - step))}
                      style={{ width: 28, height: 28, borderRadius: 8, borderWidth: 1, borderColor: borderCol, alignItems: "center", justifyContent: "center" }}
                    >
                      <Text style={{ color: tokens.text, fontWeight: "700" }}>-</Text>
                    </Pressable>
                    <Text style={{ color: tokens.text, fontWeight: "700", minWidth: 22, textAlign: "center", fontVariant: ["tabular-nums"] }}>
                      {qty}
                    </Text>
                    <Pressable
                      onPress={() => scheduleQty(item.key, Math.min(maxQ, qty + step))}
                      style={{ width: 28, height: 28, borderRadius: 8, borderWidth: 1, borderColor: borderCol, alignItems: "center", justifyContent: "center" }}
                    >
                      <Text style={{ color: tokens.text, fontWeight: "700" }}>+</Text>
                    </Pressable>
                  </View>
): (
                  <Text style={{ fontSize: 11.5, color: tokens.muted }}>Sold individually (Qty 1)</Text>
)}
                <Pressable onPress={() => void removeItem(item.key)}>
                  <Text style={{ fontSize: 12, fontWeight: "600", color: "#DC2626" }}>Remove</Text>
                </Pressable>
              </View>
            </View>
          </View>
);
      })}

      {/* Multiple Coupons */}
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          padding: 12,
          gap: 10,
        }}
      >
        <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>Coupons</Text>
        <View style={{ flexDirection: "row", gap: 8 }}>
          <TextInput
            value={couponCode}
            onChangeText={setCouponCode}
            placeholder="Enter coupon code"
            placeholderTextColor={tokens.muted}
            autoCapitalize="characters"
            style={{
              flex: 1,
              color: tokens.text,
              borderWidth: 1,
              borderColor: borderCol,
              borderRadius: 10,
              paddingHorizontal: 12,
              paddingVertical: 8,
              fontSize: 13,
            }}
          />
          <Pressable
            disabled={cartBusy || !couponCode.trim()}
            onPress={() => void handleApplyCoupon()}
            style={{ backgroundColor: accent, borderRadius: 10, paddingHorizontal: 16, justifyContent: "center" }}
          >
            <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12.5 }}>Apply</Text>
          </Pressable>
        </View>
        {couponFeedback !== "" && <Text style={{ fontSize: 12, color: tokens.muted }}>{couponFeedback}</Text>}
        {cart.coupons.length > 0 && (
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
            {cart.coupons.map((c) => (
              <Pressable
                key={c.code}
                onPress={() => void removeCoupon(c.code)}
                style={{
                  flexDirection: "row",
                  alignItems: "center",
                  gap: 6,
                  paddingHorizontal: 10,
                  paddingVertical: 5,
                  borderRadius: 999,
                  backgroundColor: "rgba(2,132,199,0.12)",
                }}
              >
                <Text style={{ fontSize: 12, fontWeight: "700", color: accent }}>{c.code.toUpperCase()}</Text>
                <Text style={{ fontSize: 12, color: "#DC2626", fontWeight: "700" }}>x</Text>
              </Pressable>
))}
          </View>
)}
      </View>

      {/* Shipping Rate Selector */}
      {cart.shipping_rates && cart.shipping_rates.length > 0 && (
        <View
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 12,
            gap: 8,
          }}
        >
          <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>Shipping Method</Text>
          {cart.shipping_rates.map((pkg) =>
            (pkg.shipping_rates || []).map((rate) => (
              <Pressable
                key={pkg.package_id + "-" + rate.rate_id}
                onPress={() => void chooseShippingRate(pkg.package_id, rate.rate_id)}
                style={{
                  flexDirection: "row",
                  justifyContent: "space-between",
                  alignItems: "center",
                  padding: 10,
                  borderRadius: 10,
                  borderWidth: 1,
                  borderColor: rate.selected ? accent: borderCol,
                }}
              >
                <Text style={{ fontSize: 13, fontWeight: rate.selected ? "700": "500", color: tokens.text }}>
                  {rate.name}
                </Text>
                <Text style={{ fontSize: 13, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                  {formatMinorPrice(rate.price, rate.currency_minor_unit, rate.currency_symbol)}
                </Text>
              </Pressable>
))
)}
        </View>
)}

      {/* Server-Authoritative Totals Breakdown */}
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          padding: 14,
          gap: 6,
        }}
      >
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted, fontSize: 13 }}>
            Subtotal{cart.totals.display_cart_prices_including_tax ? " (incl. tax)": ""}
          </Text>
          <Text style={{ color: tokens.text, fontWeight: "600", fontVariant: ["tabular-nums"] }}>
            {formatMinorPrice(cart.totals.total_items, unit, sym)}
          </Text>
        </View>
        {parseInt(cart.totals.total_discount || "0", 10) > 0 && (
          <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
            <Text style={{ color: "#059669", fontSize: 13 }}>Discount</Text>
            <Text style={{ color: "#059669", fontWeight: "700", fontVariant: ["tabular-nums"] }}>
              -{formatMinorPrice(cart.totals.total_discount, unit, sym)}
            </Text>
          </View>
)}
        {parseInt(cart.totals.total_shipping || "0", 10) > 0 && (
          <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
            <Text style={{ color: tokens.muted, fontSize: 13 }}>Shipping</Text>
            <Text style={{ color: tokens.text, fontWeight: "600", fontVariant: ["tabular-nums"] }}>
              {formatMinorPrice(cart.totals.total_shipping, unit, sym)}
            </Text>
          </View>
)}
        {!cart.totals.display_cart_prices_including_tax && parseInt(cart.totals.total_tax || "0", 10) > 0 && (
          <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
            <Text style={{ color: tokens.muted, fontSize: 13 }}>Tax</Text>
            <Text style={{ color: tokens.text, fontWeight: "600", fontVariant: ["tabular-nums"] }}>
              {formatMinorPrice(cart.totals.total_tax, unit, sym)}
            </Text>
          </View>
)}
        <View style={{ height: 1, backgroundColor: borderCol, marginVertical: 4 }} />
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.text, fontSize: 15, fontWeight: "700" }}>Total</Text>
          <Text style={{ color: tokens.text, fontSize: 16, fontWeight: "800", fontVariant: ["tabular-nums"] }}>
            {formatMinorPrice(cart.totals.total_price, unit, sym)}
          </Text>
        </View>

        <Pressable
          disabled={cartBusy}
          onPress={() => router.push("/checkout" as never)}
          style={{
            marginTop: 10,
            backgroundColor: accent,
            paddingVertical: 13,
            borderRadius: 12,
            borderCurve: "continuous",
            alignItems: "center",
          }}
        >
          <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14 }}>
            {cartBusy ? "Updating Cart...": "Proceed to Checkout"}
          </Text>
        </Pressable>
        <Pressable onPress={() => void refreshCart()} style={{ alignItems: "center", paddingTop: 4 }}>
          <Text style={{ fontSize: 12, color: tokens.muted }}>Refresh Cart</Text>
        </Pressable>
      </View>
    </View>
);
}

function ProfileHubBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { user, profile, isLoggedIn, logout, wishlist } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  const navRows: Array<{ label: string; sub: string; route: string; authOnly?: boolean }> = [
    { label: "My Orders", sub: "Track shipments, cancel pending & 1-tap re-order", route: "/account/orders", authOnly: true },
    { label: "Saved Addresses", sub: "Billing & shipping addresses synced with your store", route: "/account/addresses", authOnly: true },
    { label: "Downloads", sub: "Authorized digital files & receipts", route: "/account/downloads", authOnly: true },
    { label: "Wishlist & Offline Saved", sub: wishlist.length + " wishlisted items + saved offline articles", route: "/account/wishlist" },
  ];

  return (
    <View style={{ gap: 12 }}>
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          padding: 16,
          gap: 10,
        }}
      >
        {isLoggedIn && user ? (
          <>
            <Text style={{ fontSize: 11, fontWeight: "700", color: accent, textTransform: "uppercase" }}>Signed In</Text>
            <Text style={{ fontSize: 18, fontWeight: "700", color: tokens.text }}>
              {profile?.display_name || user.display_name}
            </Text>
            {profile?.email ? <Text style={{ fontSize: 13, color: tokens.muted }}>{profile.email}</Text>: null}
            <Pressable
              onPress={() => void logout()}
              style={{
                alignSelf: "flex-start",
                paddingHorizontal: 14,
                paddingVertical: 8,
                borderRadius: 10,
                borderWidth: 1,
                borderColor: borderCol,
              }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }}>Sign Out</Text>
            </Pressable>
          </>
): (
          <>
            <Text style={{ fontSize: 17, fontWeight: "700", color: tokens.text }}>{block.title || "Customer Account"}</Text>
            <Text style={{ fontSize: 13, color: tokens.muted }}>
              Sign in to view orders, sync addresses, download digital purchases, and preserve your cart.
            </Text>
            <View style={{ flexDirection: "row", gap: 10, marginTop: 4 }}>
              <Pressable
                onPress={() => router.push("/account/login" as never)}
                style={{ flex: 1, backgroundColor: accent, paddingVertical: 11, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
              >
                <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 13.5 }}>Sign In</Text>
              </Pressable>
              <Pressable
                onPress={() => router.push("/account/register" as never)}
                style={{ flex: 1, borderWidth: 1, borderColor: borderCol, paddingVertical: 11, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
              >
                <Text style={{ color: tokens.text, fontWeight: "700", fontSize: 13.5 }}>Create Account</Text>
              </Pressable>
            </View>
          </>
)}
      </View>

      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          overflow: "hidden",
        }}
      >
        {navRows
.filter((r) => !r.authOnly || isLoggedIn)
.map((row, idx, arr) => (
            <Pressable
              key={row.route}
              onPress={() => router.push(row.route as never)}
              style={{
                padding: 14,
                borderBottomWidth: idx < arr.length - 1 ? 1: 0,
                borderBottomColor: borderCol,
                gap: 2,
              }}
            >
              <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text }}>{row.label}</Text>
              <Text style={{ fontSize: 12, color: tokens.muted }}>{row.sub}</Text>
            </Pressable>
))}
      </View>

      {isLoggedIn && user && block.props?.show_delete_account !== false && (
        <View style={{ gap: 6, marginTop: 4 }}>
          <Text style={{ fontSize: 11.5, fontWeight: "700", color: tokens.muted, textTransform: "uppercase" }}>
            Account Management
          </Text>
          <Pressable
            onPress={() => router.push("/delete-account" as never)}
            style={{
              alignSelf: "flex-start",
              paddingHorizontal: 14,
              paddingVertical: 9,
              borderRadius: 10,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: "rgba(220, 38, 38, 0.35)",
              backgroundColor: "rgba(220, 38, 38, 0.08)",
            }}
          >
            <Text style={{ fontSize: 12.5, fontWeight: "700", color: "#DC2626" }}>Delete Account</Text>
          </Pressable>
        </View>
)}%s
    </View>
);
}

function AnnouncementBarBlock({
  block,
  accent,
  onPress,
}: {
  block: ScreenBlock;
  accent: string;
  onPress: () => void;
}) {
  const [dismissed, setDismissed] = useState(false);
  if (dismissed) return null;
  const msg = typeof block.props?.message === "string" ? block.props.message: block.title || "Free shipping over $75";
  const code = typeof block.props?.code === "string" ? block.props.code: "";
  const dismissible = block.props?.dismissible !== false;
  return (
    <Pressable
      onPress={onPress}
      style={{
        backgroundColor: accent,
        borderRadius: 10,
        borderCurve: "continuous",
        paddingHorizontal: 12,
        paddingVertical: 9,
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "space-between",
        gap: 8,
      }}
    >
      <Text style={{ color: "#FFFFFF", fontSize: 12.5, fontWeight: "700", flex: 1 }} numberOfLines={1}>
        {msg}
      </Text>
      {code !== "" && (
        <View style={{ backgroundColor: "rgba(255,255,255,0.22)", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 999 }}>
          <Text style={{ color: "#FFFFFF", fontSize: 11, fontWeight: "800" }}>{code}</Text>
        </View>
)}
      {dismissible && (
        <Pressable onPress={() => setDismissed(true)} hitSlop={8}>
          <Text style={{ color: "#FFFFFF", fontSize: 13, fontWeight: "700" }}>x</Text>
        </Pressable>
)}
    </Pressable>
);
}

function ProductCarouselBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { recentProducts, lang } = useStore();
  const [items, setItems] = useState<StoreProduct[]>([]);
  const mode =
    block.data_binding === "woo:recent_viewed" || block.props?.mode === "recent_viewed"
      ? "recent_viewed"
: block.data_binding === "woo:on_sale" || block.props?.mode === "on_sale"
        ? "on_sale"
: block.data_binding === "woo:newest" || block.props?.mode === "newest"
          ? "newest"
: "featured";
  const limit = typeof block.props?.limit === "number" ? block.props.limit: 6;
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    if (mode === "recent_viewed") {
      if (recentProducts.length === 0) {
        setItems([]);
        return;
      }
      if (isOfflineSource()) {
        const mapped = SAMPLE_PRODUCTS.filter((p) => recentProducts.includes(p.id));
        setItems(mapped.slice(0, limit));
        return;
      }
      void fetchStoreProductsPage({ include: recentProducts.slice(0, limit), perPage: limit, lang })
.then((res) => {
          if (active) setItems(res.items);
        })
.catch(() => {});
      return () => {
        active = false;
      };
    }
    if (isOfflineSource()) {
      setItems(SAMPLE_PRODUCTS.slice(0, limit));
      return;
    }
    void fetchStoreProductsPage({
      perPage: limit,
      orderby: mode === "newest" ? "date": "popularity",
      order: "desc",
      onSale: mode === "on_sale" ? true: undefined,
      lang,
    })
.then((res) => {
        if (active) setItems(res.items);
      })
.catch(() => {});
    return () => {
      active = false;
    };
  }, [mode, limit, recentProducts, lang]);

  // Auto-hide Recently Viewed carousel when visitor has 0 viewed history
  if (mode === "recent_viewed" && items.length === 0) {
    return null;
  }

  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text }}>{block.title}</Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
        {items.map((p) => (
          <Pressable
            key={p.id}
            onPress={() => router.push(("/product/" + p.id) as never)}
            style={{
              width: 152,
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              overflow: "hidden",
            }}
          >
            {p.images?.[0]?.src ? (
              <Image source={{ uri: p.images[0].src }} recyclingKey={"car-" + p.id} contentFit="cover" style={{ width: 152, height: 112 }} />
): (
              <View style={{ width: 152, height: 112, backgroundColor: borderCol }} />
)}
            <View style={{ padding: 10, gap: 3 }}>
              <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }} numberOfLines={1}>
                {p.name}
              </Text>
              <Text style={{ fontSize: 13.5, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol)}
              </Text>
            </View>
          </Pressable>
))}
      </ScrollView>
    </View>
);
}

interface StoryItem {
  id?: string;
  label: string;
  badge?: string;
  headline?: string;
  subtitle?: string;
  cta_label?: string;
  target?: string;
  color?: string;
  photo?: string;
  image_url?: string;
}

function StoriesBarBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const stories: StoryItem[] = Array.isArray(block.props?.stories)
    ? (block.props.stories as StoryItem[])
: [
        { id: "s1", label: "New Drops", badge: "NEW", headline: "Winter Collection", subtitle: "Fresh tactile essentials.", cta_label: "Shop Now", target: "shop", color: accent, photo: "hero-desk" },
        { id: "s2", label: "Flash Sale", badge: "20%% OFF", headline: "48-Hour Deals", subtitle: "Save on featured picks.", cta_label: "Shop Sale", target: "shop", color: "#E11D48", photo: "headphones" },
      ];
  const [openIdx, setOpenIdx] = useState<number | null>(null);
  const current = openIdx !== null ? stories[openIdx]: null;
  const currentImg = current ? resolveBlockImageSource(current.image_url, current.photo, "hero-desk"): null;

  return (
    <View style={{ gap: 8 }}>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 12 }}>
        {stories.map((st, idx) => {
          const thumbSrc = resolveBlockImageSource(st.image_url, st.photo, idx === 0 ? "hero-desk": idx === 1 ? "headphones": "keyboard");
          return (
          <Pressable key={st.id || String(idx)} onPress={() => setOpenIdx(idx)} style={{ alignItems: "center", gap: 5, width: 68 }}>
            <View
              style={{
                width: 60,
                height: 60,
                borderRadius: 999,
                borderWidth: 2,
                borderColor: st.color || accent,
                padding: 3,
                justifyContent: "center",
                alignItems: "center",
              }}
            >
              <View
                style={{
                  width: 50,
                  height: 50,
                  borderRadius: 999,
                  backgroundColor: st.color || accent,
                  justifyContent: "center",
                  alignItems: "center",
                  overflow: "hidden",
                }}
              >
                {thumbSrc ? (
                  <Image source={thumbSrc} contentFit="cover" style={{ width: 50, height: 50 }} />
): (
                  <Text style={{ color: "#FFFFFF", fontSize: 10, fontWeight: "800" }} numberOfLines={1}>
                    {(st.badge || st.label).slice(0, 5)}
                  </Text>
)}
              </View>
            </View>
            <Text style={{ fontSize: 11, fontWeight: "600", color: tokens.text }} numberOfLines={1}>
              {st.label}
            </Text>
          </Pressable>
);
        })}
      </ScrollView>

      <Modal visible={current !== null} animationType="fade" transparent onRequestClose={() => setOpenIdx(null)}>
        {current && (
          <View style={{ flex: 1, backgroundColor: current.color || accent, padding: 24, justifyContent: "space-between", position: "relative" }}>
            {currentImg ? (
              <Image source={currentImg} contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0, opacity: 0.34 }} />
): null}
            <View style={{ gap: 12, paddingTop: 28 }}>
              <View style={{ flexDirection: "row", gap: 6 }}>
                {stories.map((_, i) => (
                  <View
                    key={i}
                    style={{
                      flex: 1,
                      height: 3,
                      borderRadius: 999,
                      backgroundColor: openIdx !== null && i <= openIdx ? "#FFFFFF": "rgba(255,255,255,0.3)",
                    }}
                  />
))}
              </View>
              <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
                <Text style={{ color: "#FFFFFF", fontSize: 13, fontWeight: "800" }}>{current.badge || current.label}</Text>
                <Pressable onPress={() => setOpenIdx(null)} style={{ paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999, backgroundColor: "rgba(0,0,0,0.28)" }}>
                  <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12 }}>Close</Text>
                </Pressable>
              </View>
            </View>

            <View style={{ gap: 10 }}>
              <Text style={{ color: "#FFFFFF", fontSize: 28, fontWeight: "800" }}>{current.headline || current.label}</Text>
              {current.subtitle ? <Text style={{ color: "rgba(255,255,255,0.9)", fontSize: 15, lineHeight: 22 }}>{current.subtitle}</Text>: null}
            </View>

            <View style={{ gap: 12, paddingBottom: 18 }}>
              <Pressable
                onPress={() => {
                  const tgt = current.target || "shop";
                  setOpenIdx(null);
                  router.push(("/(tabs)/" + (tgt === "home" ? "": tgt)) as never);
                }}
                style={{ backgroundColor: "#FFFFFF", paddingVertical: 14, borderRadius: 14, borderCurve: "continuous", alignItems: "center" }}
              >
                <Text style={{ color: "#111318", fontWeight: "800", fontSize: 15 }}>{current.cta_label || "Shop Now"}</Text>
              </Pressable>
              <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
                <Pressable onPress={() => setOpenIdx((i) => (i !== null && i > 0 ? i - 1: 0))}>
                  <Text style={{ color: "rgba(255,255,255,0.85)", fontWeight: "600" }}>Previous</Text>
                </Pressable>
                <Pressable
                  onPress={() =>
                    setOpenIdx((i) => (i !== null && i + 1 < stories.length ? i + 1: null))
                  }
                >
                  <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>
                    {openIdx !== null && openIdx + 1 < stories.length ? "Next": "Done"}
                  </Text>
                </Pressable>
              </View>
            </View>
          </View>
)}
      </Modal>
    </View>
);
}

function TabbedFeedBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang } = useStore();
  const isPosts = (block.data_binding || "").startsWith("wp:") || block.props?.feed_kind === "posts";
  const defaultTabs = Array.isArray(block.props?.tabs) && (block.props?.tabs as string[]).length > 0
    ? (block.props.tabs as string[])
: ["All", "Desk", "Audio", "Home"];
  const [activeTab, setActiveTab] = useState(defaultTabs[0]);
  const [products, setProducts] = useState<StoreProduct[]>([]);
  const [posts, setPosts] = useState<WordPressPost[]>([]);
  const limit = typeof block.props?.limit === "number" ? block.props.limit: 4;
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    const searchArg = activeTab === "All" ? undefined: activeTab;
    if (isOfflineSource()) {
      if (isPosts) {
        setPosts(SAMPLE_POSTS.slice(0, limit));
      } else {
        setProducts(SAMPLE_PRODUCTS.slice(0, limit));
      }
      return;
    }
    if (isPosts) {
      void fetchWordPressPostsPage({ perPage: limit, search: searchArg, lang })
.then((res) => {
          if (active) setPosts(res.items);
        })
.catch(() => {});
    } else {
      void fetchStoreProductsPage({ perPage: limit, search: searchArg, lang })
.then((res) => {
          if (active) setProducts(res.items);
        })
.catch(() => {});
    }
    return () => {
      active = false;
    };
  }, [activeTab, isPosts, limit, lang]);

  return (
    <View style={{ gap: 10 }}>
      <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text }}>{block.title}</Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
        {defaultTabs.map((t) => {
          const on = t === activeTab;
          return (
            <Pressable
              key={t}
              onPress={() => setActiveTab(t)}
              style={{
                paddingHorizontal: 13,
                paddingVertical: 7,
                borderRadius: 999,
                backgroundColor: on ? accent: tokens.card,
                borderWidth: 1,
                borderColor: on ? accent: borderCol,
              }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: on ? "#FFFFFF": tokens.text }}>{t}</Text>
            </Pressable>
);
        })}
      </ScrollView>
      {isPosts ? (
        <View style={{ gap: 8 }}>
          {posts.map((p) => (
            <Pressable
              key={p.id}
              onPress={() => router.push(("/post/" + p.id) as never)}
              style={{ backgroundColor: tokens.card, borderRadius: tokens.radius, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 4 }}
            >
              <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>{p.title.rendered}</Text>
              <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={2}>{p.excerpt.rendered}</Text>
            </Pressable>
))}
        </View>
): (
        <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 10 }}>
          {products.map((p) => (
            <Pressable
              key={p.id}
              onPress={() => router.push(("/product/" + p.id) as never)}
              style={{
                width: "47%%",
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderWidth: 1,
                borderColor: borderCol,
                padding: 10,
                gap: 4,
              }}
            >
              <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }} numberOfLines={2}>{p.name}</Text>
              <Text style={{ fontSize: 13.5, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol)}
              </Text>
            </Pressable>
))}
        </View>
)}
    </View>
);
}

function getPresetCardStyle(
  preset: string,
  tokens: { card: string; radius: number; accent: string; isDark: boolean },
  borderCol: string
) {
  switch (preset) {
    case "elevated":
      return {
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous" as const,
        borderWidth: 1,
        borderColor: borderCol,
        padding: 16,
        shadowColor: "#000000",
        shadowOpacity: tokens.isDark ? 0.25: 0.08,
        shadowRadius: 10,
        shadowOffset: { width: 0, height: 4 },
        elevation: 3,
      };
    case "compact":
      return {
        backgroundColor: tokens.card,
        borderRadius: Math.max(6, tokens.radius - 2),
        borderCurve: "continuous" as const,
        borderWidth: 1,
        borderColor: borderCol,
        padding: 10,
      };
    case "editorial":
      return {
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous" as const,
        borderWidth: 1,
        borderColor: borderCol,
        borderLeftWidth: 3,
        borderLeftColor: tokens.accent,
        padding: 16,
      };
    default:
      return {
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous" as const,
        borderWidth: 1,
        borderColor: borderCol,
        padding: 14,
      };
  }
}

function BentoGridBlock({
  block,
  accent,
  isTablet,
  onFallbackAction,
}: {
  block: ScreenBlock;
  accent: string;
  isTablet: boolean;
  onFallbackAction: () => void;
}) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const [liveProducts, setLiveProducts] = useState<StoreProduct[]>([]);
  const [loading, setLoading] = useState(!isOfflineSource());

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) {
      setLoading(false);
      return;
    }
    void fetchStoreProductsPage({ page: 1, perPage: 3, lang })
.then((res) => {
        if (active) setLiveProducts(res.items.slice(0, 3));
      })
.catch(() => {})
.finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [lang]);

  // On live connected stores, render real WooCommerce products (never hardcoded fake items/prices).
  if (!isOfflineSource()) {
    if (loading) {
      return (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <ActivityIndicator color={accent} />
        </View>
);
    }
    if (liveProducts.length === 0) {
      return null;
    }
    const primary = liveProducts[0];
    const secondary = liveProducts.slice(1, 3);
    const primaryPrice = formatMinorPrice(primary.prices.price, primary.prices.currency_minor_unit, primary.prices.currency_symbol);
    return (
      <View style={{ gap: 8 }}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        <View style={{ flexDirection: "row", gap: 10 }}>
          <Pressable
            onPress={() => router.push(("/product/" + primary.id) as never)}
            style={({ pressed }) => ({
              flex: isTablet ? 1.15: 1.08,
              minHeight: 176,
              opacity: pressed ? 0.92: 1,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              backgroundColor: accent,
              overflow: "hidden",
              justifyContent: "space-between",
            })}
          >
            {primary.images?.[0]?.src ? (
              <Image source={{ uri: primary.images[0].src }} contentFit="cover" style={{ width: "100%%", height: 96 }} />
): null}
            <View style={{ padding: 12, gap: 3 }}>
              <Text style={{ fontSize: 10, fontWeight: "700", color: "rgba(255,255,255,0.85)" }}>FEATURED</Text>
              <Text style={{ fontSize: 15, fontWeight: "700", color: "#FFFFFF" }} numberOfLines={2}>{primary.name}</Text>
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: "rgba(255,255,255,0.92)", fontVariant: ["tabular-nums"] }}>{primaryPrice}</Text>
            </View>
          </Pressable>
          {secondary.length > 0 && (
            <View style={{ flex: isTablet ? 2: 0.92, flexDirection: isTablet ? "row": "column", gap: 10 }}>
              {secondary.map((item) => {
                const priceTxt = formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol);
                return (
                  <Pressable
                    key={item.id}
                    onPress={() => router.push(("/product/" + item.id) as never)}
                    style={({ pressed }) => ({
                      flex: 1,
                      minHeight: isTablet ? 176: 83,
                      opacity: pressed ? 0.92: 1,
                      borderRadius: tokens.radius,
                      borderCurve: "continuous",
                      backgroundColor: tokens.card,
                      borderWidth: 1,
                      borderColor: borderCol,
                      overflow: "hidden",
                      justifyContent: "space-between",
                    })}
                  >
                    {item.images?.[0]?.src ? (
                      <Image source={{ uri: item.images[0].src }} contentFit="cover" style={{ width: "100%%", height: 48 }} />
): null}
                    <View style={{ padding: 10, gap: 2 }}>
                      <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }} numberOfLines={1}>{item.name}</Text>
                      <Text style={{ fontSize: 12, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>{priceTxt}</Text>
                    </View>
                  </Pressable>
);
              })}
            </View>
)}
        </View>
      </View>
);
  }

  // Offline sample preview or custom-configured Bento tiles with real photography support.
  const primaryTile = block.props?.primary_tile as { badge?: string; title?: string; meta?: string; photo?: string; image_url?: string } | undefined;
  const secondaryTiles = Array.isArray(block.props?.secondary_tiles)
    ? (block.props.secondary_tiles as Array<{ badge?: string; title?: string; meta?: string; photo?: string; image_url?: string }>)
: [];
  const primarySrc = resolveBlockImageSource(primaryTile?.image_url, primaryTile?.photo, "hero-desk");
  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      <View style={{ flexDirection: "row", gap: 10 }}>
        <Pressable
          onPress={onFallbackAction}
          style={({ pressed }) => ({
            flex: isTablet ? 1.15: 1.08,
            minHeight: 168,
            opacity: pressed ? 0.92: 1,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            backgroundColor: accent,
            overflow: "hidden",
            justifyContent: "flex-end",
            position: "relative",
          })}
        >
          {primarySrc ? (
            <Image source={primarySrc} contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
          <View style={{ backgroundColor: "rgba(9,14,23,0.58)", padding: 14, gap: 4 }}>
            <Text style={{ fontSize: 10, fontWeight: "700", color: "rgba(255,255,255,0.88)" }}>{primaryTile?.badge || "COLLECTION"}</Text>
            <Text style={{ fontSize: 16, fontWeight: "700", color: "#FFFFFF", fontFamily: tokens.headingFont }}>{primaryTile?.title || block.title}</Text>
            {primaryTile?.meta ? <Text style={{ fontSize: 12, color: "rgba(255,255,255,0.85)" }}>{primaryTile.meta}</Text>: null}
          </View>
        </Pressable>
        {secondaryTiles.length > 0 && (
          <View style={{ flex: isTablet ? 2: 0.92, flexDirection: isTablet ? "row": "column", gap: 10 }}>
            {secondaryTiles.slice(0, 2).map((tile, tIdx) => {
              const tileSrc = resolveBlockImageSource(tile.image_url, tile.photo, tIdx === 0 ? "keyboard": "headphones");
              return (
              <Pressable
                key={tIdx}
                onPress={onFallbackAction}
                style={({ pressed }) => [
                  getPresetCardStyle(block.style_preset, tokens, borderCol),
                  {
                    flex: 1,
                    minHeight: isTablet ? 168: 79,
                    opacity: pressed ? 0.92: 1,
                    padding: 0,
                    overflow: "hidden",
                    justifyContent: "space-between",
                  },
                ]}
              >
                {tileSrc ? (
                  <Image source={tileSrc} contentFit="cover" style={{ width: "100%%", height: 46 }} />
): null}
                <View style={{ padding: 10, gap: 2 }}>
                  <Text style={{ fontSize: 10, fontWeight: "700", color: accent }}>{tile.badge || "COLLECTION"}</Text>
                  <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={1}>{tile.title || "Collection"}</Text>
                  {tile.meta ? <Text style={{ fontSize: 11.5, color: tokens.muted }} numberOfLines={1}>{tile.meta}</Text>: null}
                </View>
              </Pressable>
);
            })}
          </View>
)}
      </View>
    </View>
);
}

function FaqAccordionBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const [openIdx, setOpenIdx] = useState<number | null>(0);
  const faqItems = Array.isArray(block.props?.items)
    ? (block.props.items as Array<{ q?: string; a?: string }>)
: [];

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 8 }]}>
      <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      {faqItems.map((item, idx) => {
        const isOpen = openIdx === idx;
        return (
          <View key={idx} style={{ borderTopWidth: idx > 0 ? 1: 0, borderTopColor: borderCol, paddingTop: idx > 0 ? 8: 0 }}>
            <Pressable
              onPress={() => setOpenIdx(isOpen ? null: idx)}
              style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8, paddingVertical: 4 }}
            >
              <Text style={{ flex: 1, fontSize: 13.5, fontWeight: "600", color: tokens.text }}>{item.q || "Question"}</Text>
              <Text style={{ fontSize: 16, fontWeight: "700", color: accent }}>{isOpen ? "−": "+"}</Text>
            </Pressable>
            {isOpen && item.a ? (
              <Text style={{ fontSize: 12.5, color: tokens.muted, lineHeight: 19, paddingTop: 4 }}>{item.a}</Text>
): null}
          </View>
);
      })}
    </View>
);
}

function ReviewsCarouselBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const [liveReviews, setLiveReviews] = useState<ProductReview[]>([]);
  const [loaded, setLoaded] = useState(isOfflineSource());

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) return;
    void fetchRecentStoreReviews(6)
.then((items) => {
        if (active) setLiveReviews(items);
      })
.catch(() => {})
.finally(() => {
        if (active) setLoaded(true);
      });
    return () => {
      active = false;
    };
  }, []);

  // Live stores display real WooCommerce reviews; "Verified" badge is rendered ONLY when WooCommerce returns verified === true.
  if (!isOfflineSource()) {
    if (!loaded) {
      return (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <ActivityIndicator color={accent} />
        </View>
);
    }
    if (liveReviews.length === 0) {
      return null;
    }
    return (
      <View style={{ gap: 8 }}>
        <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
          {liveReviews.map((rev) => (
            <View
              key={rev.id}
              style={{
                width: 230,
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                padding: 12,
                gap: 6,
              }}
            >
              <Text style={{ color: "#F59E0B", fontSize: 12, fontWeight: "800" }}>
                {"★".repeat(Math.min(5, Math.max(1, rev.rating || 5)))}
              </Text>
              <Text style={{ fontSize: 12.5, color: tokens.muted, lineHeight: 18 }} numberOfLines={4}>
                {rev.review}
              </Text>
              <Text style={{ fontSize: 11.5, fontWeight: "700", color: tokens.text }}>
                {rev.reviewer}{rev.verified === true ? " · Verified": ""}
              </Text>
            </View>
))}
        </ScrollView>
      </View>
);
  }

  // Offline / custom typed quotes ONLY — NEVER fabricate a "Verified" badge on manually typed quotes!
  const customReviews = Array.isArray(block.props?.reviews)
    ? (block.props.reviews as Array<{ author?: string; rating?: number; text?: string }>)
: [];
  if (customReviews.length === 0) return null;
  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
        {customReviews.map((rev, idx) => (
          <View
            key={idx}
            style={{
              width: 220,
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 12,
              gap: 6,
            }}
          >
            <Text style={{ color: "#F59E0B", fontSize: 12, fontWeight: "800" }}>
              {"★".repeat(Math.min(5, Math.max(1, rev.rating || 5)))}
            </Text>
            <Text style={{ fontSize: 12.5, color: tokens.muted, lineHeight: 18 }}>
              {rev.text || ""}
            </Text>
            <Text style={{ fontSize: 11.5, fontWeight: "700", color: tokens.text }}>
              {rev.author || "Customer"}
            </Text>
          </View>
))}
      </ScrollView>
    </View>
);
}

function ContactFormBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";
  const fields = Array.isArray(block.props?.fields) && (block.props.fields as string[]).length > 0
    ? (block.props.fields as string[]).map((f) => String(f))
: ["Name", "Email", "Message"];
  const buttonLabel = typeof block.props?.button_label === "string" ? block.props.button_label: "Send Inquiry";

  const [values, setValues] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [feedback, setFeedback] = useState("");
  const [isError, setIsError] = useState(false);

  const handleSubmit = async () => {
    if (busy) return;
    let email = "";
    let name = "";
    let message = "";
    for (const f of fields) {
      const val = (values[f] || "").trim();
      const low = f.toLowerCase();
      if (!email && low.includes("email")) email = val;
      else if (!name && low.includes("name")) name = val;
      else if (!message && (low.includes("message") || low.includes("question") || low.includes("note"))) message = val;
    }
    if (!email || !email.includes("@")) {
      setIsError(true);
      setFeedback("Please enter a valid email address.");
      return;
    }
    const nonEmptyCount = Object.values(values).filter((v) => v.trim().length > 0).length;
    if (nonEmptyCount === 0) {
      setIsError(true);
      setFeedback("Please fill in the form fields before submitting.");
      return;
    }
    if (isOfflineSource()) {
      setIsError(false);
      setFeedback("Connect a live WordPress site with the Press2App Bridge to deliver inquiries.");
      return;
    }
    setBusy(true);
    setFeedback("");
    setIsError(false);
    try {
      const res = await submitContactInquiry({
        name,
        email,
        subject: block.title || "Mobile App Inquiry",
        message,
        fields: values,
      });
      setIsError(false);
      setFeedback(res.message || "Thank you — your inquiry has been sent.");
      setValues({});
      triggerImpact();
    } catch (err) {
      setIsError(true);
      setFeedback(err instanceof Error ? err.message: "Could not send inquiry. Please try again.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 10 }]}>
      <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      {typeof block.props?.subtitle === "string" && (
        <Text style={{ fontSize: 12.5, color: tokens.muted }}>{block.props.subtitle}</Text>
)}
      {fields.map((fieldLabel) => {
        const low = fieldLabel.toLowerCase();
        const isMultiline = low.includes("message") || low.includes("question") || low.includes("detail") || low.includes("note");
        const isEmail = low.includes("email");
        return (
          <View key={fieldLabel} style={{ gap: 4 }}>
            <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.text }}>{fieldLabel}</Text>
            <TextInput
              value={values[fieldLabel] || ""}
              onChangeText={(txt) => setValues((prev) => ({...prev, [fieldLabel]: txt }))}
              placeholder={fieldLabel}
              placeholderTextColor={tokens.muted}
              keyboardType={isEmail ? "email-address": "default"}
              autoCapitalize={isEmail ? "none": "sentences"}
              multiline={isMultiline}
              style={{
                borderWidth: 1,
                borderColor: borderCol,
                borderRadius: Math.max(8, tokens.radius - 2),
                paddingHorizontal: 12,
                paddingVertical: 10,
                minHeight: isMultiline ? 76: 42,
                color: tokens.text,
                backgroundColor: tokens.bg,
                fontSize: 13.5,
              }}
            />
          </View>
);
      })}
      {feedback !== "" && (
        <View
          accessibilityRole="alert"
          style={{
            paddingHorizontal: 12,
            paddingVertical: 10,
            borderRadius: 10,
            borderWidth: 1,
            borderColor: isError ? "rgba(220, 38, 38, 0.35)" : "rgba(5, 150, 105, 0.35)",
            backgroundColor: isError ? "rgba(220, 38, 38, 0.08)" : "rgba(5, 150, 105, 0.1)",
          }}
        >
          <Text style={{ fontSize: 12.5, color: isError ? "#DC2626" : "#059669", fontWeight: "600" }}>
            {feedback}
          </Text>
        </View>
)}
      <Pressable
        disabled={busy}
        onPress={() => void handleSubmit()}
        style={{
          backgroundColor: busy ? "#94A3B8": accent,
          paddingVertical: 12,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          alignItems: "center",
        }}
      >
        <Text style={{ color: "#FFFFFF", fontSize: 14, fontWeight: "700" }}>
          {busy ? "Sending...": buttonLabel}
        </Text>
      </Pressable>
    </View>
);
}

function WebEmbedBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const rawUrl =
    (typeof block.props?.url === "string" && block.props.url.trim()) ||
    (typeof block.props?.path === "string" && block.props.path.trim()) ||
    (block.action?.target || "").trim();
  const wpBase = (WORDPRESS_URL || "").replace(/\/+$/, "");
  const resolvedUrl = rawUrl.startsWith("http://") || rawUrl.startsWith("https://")
    ? rawUrl
: rawUrl && wpBase && !wpBase.startsWith("offline://")
      ? wpBase + (rawUrl.startsWith("/") ? rawUrl: "/" + rawUrl)
: "";
%s
}

function InlineProductGridBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang, recentProducts } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const limit = typeof block.props?.limit === "number" ? block.props.limit: 4;
  const [items, setItems] = useState<StoreProduct[]>([]);

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) {
      setItems(SAMPLE_PRODUCTS.slice(0, limit));
      return;
    }
    const binding = (block.data_binding || "").toLowerCase();
    const isFeatured = binding === "woo:featured";
    const isOnSale = binding === "woo:on_sale";
    const isNewest = binding === "woo:newest";
    const isRecent = binding === "woo:recent_viewed";
    if (isRecent && recentProducts.length === 0) {
      setItems([]);
      return;
    }
    void fetchStoreProductsPage({
      page: 1,
      perPage: limit,
      featured: isFeatured || undefined,
      onSale: isOnSale || undefined,
      orderby: isNewest ? "date": undefined,
      order: isNewest ? "desc": undefined,
      include: isRecent ? recentProducts.slice(0, limit): undefined,
      lang,
    })
.then((res) => {
        if (active) setItems(res.items);
      })
.catch(() => {});
    return () => {
      active = false;
    };
  }, [block.data_binding, limit, lang, recentProducts]);

  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 10 }}>
        {items.map((item) => (
          <Pressable
            key={item.id}
            onPress={() => router.push(("/product/" + item.id) as never)}
            style={{
              width: "47%%",
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              overflow: "hidden",
            }}
          >
            {item.images?.[0]?.src ? (
              <Image source={{ uri: item.images[0].src }} contentFit="cover" style={{ width: "100%%", height: 112 }} />
): null}
            <View style={{ padding: 10, gap: 4 }}>
              <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }} numberOfLines={2}>{item.name}</Text>
              <Text style={{ fontSize: 13.5, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol)}
              </Text>
            </View>
          </Pressable>
))}
      </View>
    </View>
);
}

function InlinePostsFeedBlock({ block }: { block: ScreenBlock }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const limit = typeof block.props?.limit === "number" ? block.props.limit: 4;
  const [items, setItems] = useState<WordPressPost[]>([]);

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) {
      setItems(SAMPLE_POSTS.slice(0, limit));
      return;
    }
    void fetchWordPressPostsPage({ page: 1, perPage: limit, lang })
.then((res) => {
        if (active) setItems(res.items);
      })
.catch(() => {});
    return () => {
      active = false;
    };
  }, [limit, lang]);

  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      {items.map((p) => (
        <Pressable
          key={p.id}
          onPress={() => router.push(("/post/" + p.id) as never)}
          style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 4 }]}
        >
          <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{p.title.rendered}</Text>
          {p.excerpt?.rendered ? (
            <Text style={{ fontSize: 12.5, color: tokens.muted }} numberOfLines={2}>{p.excerpt.rendered}</Text>
): null}
        </Pressable>
))}
    </View>
);
}

export function BlockRenderer({
  blocks,
  onScrollHideFab,
}: {
  blocks: ScreenBlock[];
  onScrollHideFab?: (hidden: boolean) => void;
}) {
  const router = useRouter();
  const { width } = useWindowDimensions();
  const tokens = useThemeTokens();
  const { addToCart, isWishlisted, toggleWishlist, itemCount, lang, recentProducts } = useStore();
  const lastScrollYRef = useRef(0);
  const handleScroll = useCallback(
    (e: NativeSyntheticEvent<NativeScrollEvent>) => {
      if (!onScrollHideFab) return;
      const y = e.nativeEvent.contentOffset.y;
      const dy = y - lastScrollYRef.current;
      if (y <= 12) {
        onScrollHideFab(false);
      } else if (dy > 14) {
        onScrollHideFab(true);
      } else if (dy < -10) {
        onScrollHideFab(false);
      }
      lastScrollYRef.current = y;
    },
    [onScrollHideFab]
);
  const isTablet = width >= 600;
  const visibleBlocks = useMemo(() => blocks.filter((b) => b.visible), [blocks]);

  // Identify primary virtualized list block (product_grid or posts_feed) to avoid nested ScrollView warnings
  const listBlockIdx = visibleBlocks.findIndex((b) => b.type === "product_grid" || b.type === "posts_feed");
  const primaryListBlock = listBlockIdx >= 0 ? visibleBlocks[listBlockIdx]: null;
  const headerBlocks = listBlockIdx >= 0 ? visibleBlocks.slice(0, listBlockIdx): visibleBlocks;
  const footerBlocks = listBlockIdx >= 0 ? visibleBlocks.slice(listBlockIdx + 1): [];

  // Shared catalog/feed filter state
  const [selectedCategory, setSelectedCategory] = useState<number | null>(null);
  const [sortIdx, setSortIdx] = useState(0);
  const [onSaleOnly, setOnSaleOnly] = useState(false);
  const [inStockOnly, setInStockOnly] = useState(false);

  // Paginated product state
  const [products, setProducts] = useState<StoreProduct[]>([]);
  const [prodPage, setProdPage] = useState(1);
  const [prodHasMore, setProdHasMore] = useState(false);
  const [prodTotal, setProdTotal] = useState(0);
  const [prodLoading, setProdLoading] = useState(false);
  const [prodRefreshing, setProdRefreshing] = useState(false);
  const [prodError, setProdError] = useState("");
  const loadingMoreRef = useRef(false);

  // Paginated posts state
  const [posts, setPosts] = useState<WordPressPost[]>([]);
  const [postPage, setPostPage] = useState(1);
  const [postHasMore, setPostHasMore] = useState(false);
  const [postLoading, setPostLoading] = useState(false);
  const [postRefreshing, setPostRefreshing] = useState(false);
  const [postError, setPostError] = useState("");

  const activeSort = SORT_OPTIONS[sortIdx] || SORT_OPTIONS[0];
  const isProductList = primaryListBlock?.type === "product_grid";
  const isPostsList = primaryListBlock?.type === "posts_feed";

  const loadProducts = useCallback(
    async (pageNum: number, reset: boolean) => {
      if (!isProductList) return;
      if (loadingMoreRef.current && !reset) return;
      if (isOfflineSource()) {
        setProducts(SAMPLE_PRODUCTS);
        setProdHasMore(false);
        setProdTotal(SAMPLE_PRODUCTS.length);
        return;
      }
      loadingMoreRef.current = true;
      if (reset) setProdLoading(true);
      setProdError("");
      try {
        const binding = (primaryListBlock?.data_binding || "").toLowerCase();
        const bindFeatured = binding === "woo:featured";
        const bindOnSale = binding === "woo:on_sale";
        const bindNewest = binding === "woo:newest";
        const bindRecent = binding === "woo:recent_viewed";
        const effOrderby = bindNewest && sortIdx === 0 ? "date": activeSort.orderby;
        const effOrder = bindNewest && sortIdx === 0 ? "desc": activeSort.order;
        const res = await fetchStoreProductsPage({
          page: pageNum,
          perPage: 20,
          category: selectedCategory ?? undefined,
          orderby: effOrderby,
          order: effOrder,
          featured: bindFeatured || undefined,
          onSale: onSaleOnly || bindOnSale || undefined,
          inStock: inStockOnly || undefined,
          include: bindRecent && recentProducts.length > 0 ? recentProducts: undefined,
          lang,
        });
        setProducts((prev) => (reset ? res.items: [...prev,...res.items]));
        setProdPage(res.page);
        setProdHasMore(res.hasMore);
        setProdTotal(res.total);
        if (pageNum === 1 && res.items.length > 0 && !selectedCategory && !onSaleOnly && !inStockOnly) {
          void cacheProductsPageOffline(res.items);
        }
      } catch (err) {
        if (pageNum === 1) {
          const cached = await getCachedProductsPageOffline();
          if (cached.length > 0) {
            setProducts(cached);
            setProdHasMore(false);
            setProdTotal(cached.length);
            setProdError("");
            return;
          }
        }
        setProdError(err instanceof Error ? err.message: "Could not load catalog.");
      } finally {
        loadingMoreRef.current = false;
        setProdLoading(false);
        setProdRefreshing(false);
      }
    },
    [isProductList, primaryListBlock?.data_binding, sortIdx, selectedCategory, activeSort.orderby, activeSort.order, onSaleOnly, inStockOnly, recentProducts, lang]
);

  const loadPosts = useCallback(
    async (pageNum: number, reset: boolean) => {
      if (!isPostsList) return;
      if (loadingMoreRef.current && !reset) return;
      if (isOfflineSource()) {
        setPosts(SAMPLE_POSTS);
        setPostHasMore(false);
        return;
      }
      loadingMoreRef.current = true;
      if (reset) setPostLoading(true);
      setPostError("");
      try {
        const res = await fetchWordPressPostsPage({
          page: pageNum,
          perPage: 10,
          category: selectedCategory ?? undefined,
          lang,
        });
        setPosts((prev) => (reset ? res.items: [...prev,...res.items]));
        setPostPage(res.page);
        setPostHasMore(res.hasMore);
      } catch (err) {
        setPostError(err instanceof Error ? err.message: "Could not load posts.");
      } finally {
        loadingMoreRef.current = false;
        setPostLoading(false);
        setPostRefreshing(false);
      }
    },
    [isPostsList, selectedCategory, lang]
);

  useEffect(() => {
    if (isProductList) {
      void loadProducts(1, true);
    } else if (isPostsList) {
      void loadPosts(1, true);
    }
  }, [isProductList, isPostsList, loadProducts, loadPosts]);

  const firstTabForKind = (kind: "product" | "post"): string => {
    const tabIds = (schema.bottom_tabs || []).map((t) => t.screen_id);
    const matching = (schema.screens || []).find(
      (s) =>
        s.kind !== "detail" &&
        tabIds.includes(s.id) &&
        (s.blocks || []).some((b) => (kind === "product" ? b.type === "product_grid": b.type === "posts_feed"))
);
    if (matching) {
      return "/(tabs)/" + (matching.id === "home" ? "": matching.id);
    }
    return "/(tabs)/";
  };

  // Route actions strictly to positive integer IDs or the real matching catalog/feed tab.
  const handleAction = async (action?: { type: string; target?: string }) => {
    if (!action || action.type === "none") return;
    const rawTarget = (action.target || "").trim();
    if (action.type === "open_screen" && rawTarget) {
      router.push(("/(tabs)/" + (rawTarget === "home" ? "": rawTarget)) as never);
    } else if (action.type === "open_product") {
      if (/^\d+$/.test(rawTarget) && parseInt(rawTarget, 10) > 0) {
        router.push(("/product/" + rawTarget) as never);
      } else {
        router.push(firstTabForKind("product") as never);
      }
    } else if (action.type === "open_post") {
      if (/^\d+$/.test(rawTarget) && parseInt(rawTarget, 10) > 0) {
        router.push(("/post/" + rawTarget) as never);
      } else {
        router.push(firstTabForKind("post") as never);
      }
    } else if (action.type === "add_to_cart") {
      if (/^\d+$/.test(rawTarget) && parseInt(rawTarget, 10) > 0) {
        try {
          await addToCart(parseInt(rawTarget, 10), 1);
          triggerImpact();
        } catch {
          // Handled in StoreContext cartError
        }
      } else {
        router.push(firstTabForKind("product") as never);
      }
    } else if (action.type === "open_url" && rawTarget) {
      if (rawTarget === "/checkout") {
        triggerImpact();
        router.push("/checkout" as never);
        return;
      }
      const base = (schema.source?.wp_url || "").replace(/\/+$/, "");
      const target = rawTarget.startsWith("http") ? rawTarget: base + rawTarget;
      if (target.startsWith("http")) {
        await WebBrowser.openBrowserAsync(target);
      }
    }
  };

  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";

  const renderStaticBlock = (block: ScreenBlock) => {
    const accent = block.accent || tokens.accent;

    if (block.type === "hero_slider") {
      const badge = typeof block.props?.badge === "string" ? block.props.badge: "";
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle: "";
      const ctaLabel = typeof block.props?.cta_label === "string" ? block.props.cta_label: "Explore";
      const imageUrl = typeof block.props?.image_url === "string" ? block.props.image_url.trim(): "";
      const photoKey = typeof block.props?.photo === "string" ? block.props.photo.trim(): "";
      const heroSrc = resolveBlockImageSource(imageUrl, photoKey, schema.starter_kit || "hero-desk");
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction(block.action)}
          style={({ pressed }) => [
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              opacity: pressed ? 0.94: 1,
              borderRadius: tokens.radius + 4,
              backgroundColor: accent,
              borderWidth: 0,
              padding: 0,
              overflow: "hidden",
              minHeight: 196,
              justifyContent: "flex-end",
              position: "relative",
            },
          ]}
        >
          {heroSrc ? (
            <Image source={heroSrc} contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
          <View style={{ backgroundColor: "rgba(9,14,23,0.52)", padding: 18, gap: 8 }}>
            {badge !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: "rgba(255,255,255,0.22)", paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 }}>
                <Text style={{ fontSize: 10.5, fontWeight: "800", color: "#FFFFFF", letterSpacing: 0.5 }}>{badge}</Text>
              </View>
)}
            <Text style={{ fontSize: 21, fontWeight: "800", color: "#FFFFFF", lineHeight: 27, fontFamily: tokens.headingFont }}>
              {block.title}
            </Text>
            {subtitle !== "" && (
              <Text style={{ fontSize: 13.5, color: "rgba(255,255,255,0.9)", lineHeight: 19 }}>{subtitle}</Text>
)}
            {ctaLabel !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: "#FFFFFF", paddingHorizontal: 15, paddingVertical: 9, borderRadius: 999, marginTop: 4 }}>
                <Text style={{ fontSize: 12.5, fontWeight: "800", color: accent }}>{ctaLabel}</Text>
              </View>
)}
          </View>
        </Pressable>
);
    }

    if (block.type === "cta_banner") {
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle: "";
      const ctaLabel = typeof block.props?.cta_label === "string" ? block.props.cta_label: "";
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction(block.action)}
          style={({ pressed }) => [
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              opacity: pressed ? 0.92: 1,
              gap: 8,
            },
          ]}
        >
          <Text style={{ fontSize: 16.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          {subtitle !== "" && <Text style={{ fontSize: 13, color: tokens.muted, lineHeight: 19 }}>{subtitle}</Text>}
          {ctaLabel !== "" && (
            <View style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999, marginTop: 2 }}>
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: "#FFFFFF" }}>{ctaLabel}</Text>
            </View>
)}
        </Pressable>
);
    }

    if (block.type === "feature_cards") {
      const items = Array.isArray(block.props?.items)
        ? (block.props.items as Array<{ title?: string; meta?: string; desc?: string }>)
: [];
      return (
        <View key={block.id} style={{ gap: 8 }}>
          <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <View style={{ gap: 8 }}>
            {items.map((item, idx) => (
              <Pressable
                key={idx}
                onPress={() => void handleAction(block.action)}
                style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 4 }]}
              >
                <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                  <Text style={{ flex: 1, fontSize: 14.5, fontWeight: "700", color: tokens.text }}>{item.title || block.title}</Text>
                  {item.meta ? (
                    <Text style={{ fontSize: 12, fontWeight: "700", color: accent }}>{item.meta}</Text>
): null}
                </View>
                {item.desc ? <Text style={{ fontSize: 12.5, color: tokens.muted, lineHeight: 18 }}>{item.desc}</Text>: null}
              </Pressable>
))}
          </View>
        </View>
);
    }

    if (block.type === "contact_form") {
      return <ContactFormBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "rich_text") {
      const body = typeof block.props?.body === "string" ? block.props.body: "";
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle: "";
      return (
        <View key={block.id} style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 6 }]}>
          <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          {subtitle !== "" && <Text style={{ fontSize: 13, fontWeight: "600", color: accent }}>{subtitle}</Text>}
          {body !== "" && <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 21 }}>{body}</Text>}
        </View>
);
    }

    if (block.type === "web_embed") {
      return <WebEmbedBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "product_grid") {
      return <InlineProductGridBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "posts_feed") {
      return <InlinePostsFeedBlock key={block.id} block={block} />;
    }

    if (block.type === "product_detail") {
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction({ type: "open_product", target: block.action?.target })}
          style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 4 }]}
        >
          <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <Text style={{ fontSize: 12.5, color: tokens.muted }}>Select any product to view gallery, variants, and reviews.</Text>
        </Pressable>
);
    }

    if (block.type === "post_detail") {
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction({ type: "open_post", target: block.action?.target })}
          style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 4 }]}
        >
          <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <Text style={{ fontSize: 12.5, color: tokens.muted }}>Select any article to open the full native reader.</Text>
        </Pressable>
);
    }

    if (block.type === "bento_grid") {
      return (
        <BentoGridBlock
          key={block.id}
          block={block}
          accent={accent}
          isTablet={isTablet}
          onFallbackAction={() => void handleAction(block.action)}
        />
);
    }

    if (block.type === "category_strip" || block.type === "categories_bar") {
      return (
        <CategoriesBarBlock
          key={block.id}
          block={block}
          accent={accent}
          selectedCategory={selectedCategory}
          onSelectCategory={primaryListBlock ? (id) => setSelectedCategory(id): undefined}
          onNavigate={() => void handleAction(block.action)}
        />
);
    }

    if (block.type === "flash_sale_countdown") {
      return (
        <FlashSaleCountdownBlock
          key={block.id}
          block={block}
          accent={accent}
          onPress={() => void handleAction(block.action)}
        />
);
    }

    if (block.type === "search_bar") {
      return <SearchBarBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "cart_summary") {
      return <CartSummaryBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "announcement_bar") {
      return <AnnouncementBarBlock key={block.id} block={block} accent={accent} onPress={() => void handleAction(block.action)} />;
    }

    if (block.type === "product_carousel") {
      return <ProductCarouselBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "stories_bar") {
      return <StoriesBarBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "tabbed_feed") {
      return <TabbedFeedBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "promo_banner_grid") {
      const layout = block.props?.layout === "1-up" ? "1-up": "2-up";
      const banners = Array.isArray(block.props?.banners)
        ? (block.props.banners as Array<{ badge?: string; title?: string; subtitle?: string; cta?: string; photo?: string; image_url?: string }>)
: [
            { badge: "LIMITED", title: "Desk Essentials", subtitle: "Up to 25%% off", photo: "keyboard" },
            { badge: "SPONSOR", title: "Studio Audio", subtitle: "Free 2-day shipping", photo: "headphones" },
          ];
      const shown = layout === "1-up" ? banners.slice(0, 1): banners.slice(0, 2);
      return (
        <View key={block.id} style={{ flexDirection: layout === "1-up" ? "column": "row", gap: 10 }}>
          {shown.map((bn, idx) => {
            const imgSrc = resolveBlockImageSource(bn.image_url, bn.photo, idx === 0 ? "keyboard": "headphones");
            return (
            <Pressable
              key={idx}
              onPress={() => void handleAction(block.action)}
              style={[
                getPresetCardStyle(block.style_preset, tokens, borderCol),
                {
                  flex: 1,
                  minHeight: layout === "1-up" ? 132: 124,
                  backgroundColor: idx === 0 ? accent: "#161B26",
                  borderColor: idx === 0 ? accent: borderCol,
                  padding: 0,
                  overflow: "hidden",
                  justifyContent: "flex-end",
                  position: "relative",
                },
              ]}
            >
              {imgSrc ? (
                <Image source={imgSrc} contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
              <View style={{ backgroundColor: "rgba(9,14,23,0.58)", padding: 12, gap: 3 }}>
                <Text style={{ fontSize: 10, fontWeight: "800", color: "rgba(255,255,255,0.88)" }}>
                  {bn.badge || "PROMO"}
                </Text>
                <Text style={{ fontSize: 14.5, fontWeight: "700", color: "#FFFFFF", fontFamily: tokens.headingFont }}>
                  {bn.title || block.title}
                </Text>
                {bn.subtitle ? (
                  <Text style={{ fontSize: 12, color: "rgba(255,255,255,0.86)" }}>
                    {bn.subtitle}
                  </Text>
): null}
              </View>
            </Pressable>
);
          })}
        </View>
);
    }

    if (block.type === "brand_strip") {
      const brands = Array.isArray(block.props?.brands)
        ? (block.props.brands as string[])
: ["Nordic", "Kova", "Aether", "Loom", "Solis"];
      return (
        <View key={block.id} style={{ gap: 8 }}>
          <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text }}>{block.title}</Text>
          <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
            {brands.map((br) => (
              <Pressable
                key={br}
                onPress={() => void handleAction(block.action)}
                style={{
                  paddingHorizontal: 14,
                  paddingVertical: 8,
                  borderRadius: 999,
                  backgroundColor: tokens.card,
                  borderWidth: 1,
                  borderColor: borderCol,
                }}
              >
                <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.text }}>{br}</Text>
              </Pressable>
))}
          </ScrollView>
        </View>
);
    }

    if (block.type === "reviews_carousel") {
      return <ReviewsCarouselBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "video_spotlight") {
      const videoUrl = typeof block.props?.video_url === "string" ? block.props.video_url.trim(): "";
      const safeUrl = videoUrl.startsWith("https://") || videoUrl.startsWith("http://") ? videoUrl: "";
      const posterUrl = typeof block.props?.image_url === "string" ? block.props.image_url.trim(): "";
      const photoKey = typeof block.props?.photo === "string" ? block.props.photo.trim(): "";
      const posterSrc = resolveBlockImageSource(posterUrl, photoKey, "editorial");
      return (
        <Pressable
          key={block.id}
          disabled={!safeUrl}
          onPress={() => {
            if (safeUrl) {
              void WebBrowser.openBrowserAsync(safeUrl);
            }
          }}
          style={[
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              backgroundColor: "#0F172A",
              borderWidth: 0,
              padding: 0,
              minHeight: 156,
              overflow: "hidden",
              justifyContent: "flex-end",
              position: "relative",
            },
          ]}
        >
          {posterSrc ? (
            <Image source={posterSrc} contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
          <View style={{ backgroundColor: "rgba(9,14,23,0.66)", padding: 18, gap: 6 }}>
            <Text style={{ fontSize: 10.5, fontWeight: "800", color: "#38BDF8" }}>
              {typeof block.props?.badge === "string" ? block.props.badge: "VIDEO"} · {typeof block.props?.duration === "string" ? block.props.duration: "1:45"}
            </Text>
            <Text style={{ fontSize: 16, fontWeight: "800", color: "#FFFFFF", fontFamily: tokens.headingFont }}>{block.title}</Text>
            {typeof block.props?.subtitle === "string" && (
              <Text style={{ fontSize: 12.5, color: "rgba(255,255,255,0.84)" }}>{block.props.subtitle}</Text>
)}
            <View style={{ alignSelf: "flex-start", backgroundColor: safeUrl ? accent: "rgba(148,163,184,0.45)", paddingHorizontal: 14, paddingVertical: 7, borderRadius: 999, marginTop: 4 }}>
              <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>
                {safeUrl ? "Watch Video": "Add Video URL in Studio"}
              </Text>
            </View>
          </View>
        </Pressable>
);
    }

    if (block.type === "trust_strip") {
      const items = Array.isArray(block.props?.items)
        ? (block.props.items as Array<{ label?: string; sub?: string }>)
: [
            { label: "Free Shipping", sub: "Over $75" },
            { label: "30-Day Returns", sub: "Hassle-free" },
            { label: "Support 9-6", sub: "Live chat" },
          ];
      return (
        <View
          key={block.id}
          style={[
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              flexDirection: "row",
              gap: 8,
            },
          ]}
        >
          {items.slice(0, 3).map((it, idx) => (
            <View key={idx} style={{ flex: 1, alignItems: "center", gap: 2 }}>
              <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.text, textAlign: "center" }}>{it.label}</Text>
              {it.sub ? <Text style={{ fontSize: 10.5, color: tokens.muted, textAlign: "center" }}>{it.sub}</Text>: null}
            </View>
))}
        </View>
);
    }

    if (block.type === "spacer_divider") {
      const sz = block.props?.size === "sm" ? 10: block.props?.size === "lg" ? 28: 18;
      const showLine = block.props?.show_divider !== false;
      return (
        <View key={block.id} style={{ paddingVertical: sz / 2 }}>
          {showLine && <View style={{ height: 1, backgroundColor: borderCol }} />}
        </View>
);
    }

    if (block.type === "checkout_handoff") {
      if (itemCount === 0) {
        return null;
      }
      const rawNote = typeof block.props?.note === "string" ? block.props.note : "";
      const shopperNote =
        rawNote && !/woocommerce store api|authenticated woocommerce/i.test(rawNote)
          ? rawNote
          : "Secure checkout with full card, wallet & coupon support.";
      return (
        <Pressable
          key={block.id}
          onPress={() => {
            triggerImpact();
            router.push("/checkout" as never);
          }}
          style={({ pressed }) => ({
            opacity: pressed ? 0.9: 1,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            backgroundColor: accent,
            padding: 16,
            gap: 4,
            alignItems: "center",
          })}
        >
          <Text style={{ color: "#FFFFFF", fontSize: 15, fontWeight: "700" }}>
            {typeof block.props?.button_label === "string" ? block.props.button_label: block.title || "Proceed to Checkout"}
          </Text>
          <Text style={{ color: "rgba(255,255,255,0.88)", fontSize: 11.5, textAlign: "center" }}>{shopperNote}</Text>
        </Pressable>
);
    }

    if (block.type === "profile_card") {
      return <ProfileHubBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "header") {
      return (
        <View key={block.id} style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingVertical: 4 }}>
          <View>
            <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text }}>{block.title}</Text>
            {typeof block.props?.subtitle === "string" && (
              <Text style={{ fontSize: 12.5, color: tokens.muted }}>{block.props.subtitle}</Text>
)}
          </View>
          {typeof block.props?.right_badge === "string" && (
            <Pressable
              onPress={() => void handleAction(block.action)}
              style={{
                backgroundColor: tokens.card,
                borderWidth: 1,
                borderColor: borderCol,
                paddingHorizontal: 12,
                paddingVertical: 7,
                borderRadius: 999,
              }}
            >
              <Text style={{ fontSize: 12, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                {block.props.right_badge}{block.action?.target === "cart" && itemCount > 0 ? " (" + itemCount + ")": ""}
              </Text>
            </Pressable>
)}
        </View>
);
    }

    if (block.type === "faq_accordion" && Array.isArray(block.props?.items)) {
      return <FaqAccordionBlock key={block.id} block={block} accent={accent} />;
    }

    return (
      <Pressable
        key={block.id}
        onPress={() => void handleAction(block.action)}
        style={({ pressed }) => [
          getPresetCardStyle(block.style_preset, tokens, borderCol),
          { opacity: pressed ? 0.9: 1, gap: 4 },
        ]}
      >
        <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        {typeof block.props?.subtitle === "string" && (
          <Text style={{ fontSize: 13.5, color: tokens.muted }}>{block.props.subtitle}</Text>
)}
        {typeof block.props?.body === "string" && (
          <Text style={{ fontSize: 13.5, color: tokens.muted }}>{block.props.body}</Text>
)}
      </Pressable>
);
  };

  if (isProductList && primaryListBlock) {
    const numCols = isTablet ? 3: 2;
    const accent = primaryListBlock.accent || tokens.accent;
    return (
      <%s
        key={"grid-cols-" + numCols}
        style={{ flex: 1, backgroundColor: tokens.bg }}
        contentContainerStyle={{ padding: isTablet ? 24: 16, gap: 12 }}
        onScroll={handleScroll}
        scrollEventThrottle={32}
        data={products}
        numColumns={numCols}
        keyExtractor={(item: StoreProduct) => String(item.id)}
        onEndReachedThreshold={0.4}
        onEndReached={() => {
          if (prodHasMore && !loadingMoreRef.current) {
            void loadProducts(prodPage + 1, false);
          }
        }}
        refreshControl={
          <RefreshControl
            refreshing={prodRefreshing}
            onRefresh={() => {
              setProdRefreshing(true);
              void loadProducts(1, true);
            }}
          />
        }
        ListHeaderComponent={
          <View style={{ gap: 12, marginBottom: 12 }}>
            {headerBlocks.map(renderStaticBlock)}
            <View style={{ gap: 8 }}>
              <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
                <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>{primaryListBlock.title}</Text>
                {prodTotal > 0 && (
                  <Text style={{ fontSize: 12, color: tokens.muted, fontVariant: ["tabular-nums"] }}>
                    {prodTotal} items
                  </Text>
)}
              </View>
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
                {SORT_OPTIONS.map((opt, idx) => (
                  <Pressable
                    key={opt.id}
                    onPress={() => setSortIdx(idx)}
                    style={{
                      paddingHorizontal: 11,
                      paddingVertical: 6,
                      borderRadius: 999,
                      backgroundColor: sortIdx === idx ? accent: tokens.card,
                      borderWidth: 1,
                      borderColor: sortIdx === idx ? accent: borderCol,
                    }}
                  >
                    <Text style={{ fontSize: 11.5, fontWeight: "600", color: sortIdx === idx ? "#FFFFFF": tokens.text }}>
                      {opt.label}
                    </Text>
                  </Pressable>
))}
                <Pressable
                  onPress={() => setOnSaleOnly((v) => !v)}
                  style={{
                    paddingHorizontal: 11,
                    paddingVertical: 6,
                    borderRadius: 999,
                    backgroundColor: onSaleOnly ? "#DC2626": tokens.card,
                    borderWidth: 1,
                    borderColor: onSaleOnly ? "#DC2626": borderCol,
                  }}
                >
                  <Text style={{ fontSize: 11.5, fontWeight: "600", color: onSaleOnly ? "#FFFFFF": tokens.text }}>On Sale</Text>
                </Pressable>
                <Pressable
                  onPress={() => setInStockOnly((v) => !v)}
                  style={{
                    paddingHorizontal: 11,
                    paddingVertical: 6,
                    borderRadius: 999,
                    backgroundColor: inStockOnly ? "#059669": tokens.card,
                    borderWidth: 1,
                    borderColor: inStockOnly ? "#059669": borderCol,
                  }}
                >
                  <Text style={{ fontSize: 11.5, fontWeight: "600", color: inStockOnly ? "#FFFFFF": tokens.text }}>In Stock</Text>
                </Pressable>
              </ScrollView>
              {prodError !== "" && (
                <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: "rgba(220,38,38,0.3)", borderRadius: 12, padding: 12, gap: 8 }}>
                  <Text style={{ fontSize: 12.5, color: "#DC2626", fontWeight: "600" }}>{prodError}</Text>
                  <Pressable
                    onPress={() => void loadProducts(1, true)}
                    style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 12, paddingVertical: 6, borderRadius: 8 }}
                  >
                    <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>Retry</Text>
                  </Pressable>
                </View>
              )}
            </View>
          </View>
        }
        renderItem={({ item }: { item: StoreProduct }) => {
          const regular = parseInt(item.prices.regular_price || "0", 10);
          const current = parseInt(item.prices.price || "0", 10);
          const pct = item.on_sale ? computeSalePercent(regular, current): 0;
          const wished = isWishlisted(item.id);
          const canQuickAdd = (item.type === "simple" || !item.type) && (item.is_in_stock || item.is_on_backorder);
          return (
            <Pressable
              onPress={() => router.push(("/product/" + item.id) as never)}
              style={({ pressed }) => ({
                flex: 1,
                margin: 5,
                opacity: pressed ? 0.92: 1,
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                overflow: "hidden",
              })}
            >
              <View style={{ position: "relative" }}>
                {item.images?.[0]?.src ? (
                  <Image
                    source={{ uri: item.images[0].src }}
                    recyclingKey={"prod-" + item.id}
                    contentFit="cover"
                    style={{ width: "100%%", height: 152 }}
                  />
): (
                  <View style={{ width: "100%%", height: 152, backgroundColor: borderCol, justifyContent: "center", alignItems: "center" }}>
                    <Text style={{ fontSize: 11, color: tokens.muted }}>No Image</Text>
                  </View>
)}
                {pct > 0 && (
                  <View style={{ position: "absolute", top: 8, left: 8, backgroundColor: "#DC2626", paddingHorizontal: 7, paddingVertical: 3, borderRadius: 6 }}>
                    <Text style={{ color: "#FFFFFF", fontSize: 10.5, fontWeight: "800", fontVariant: ["tabular-nums"] }}>-{pct}%%</Text>
                  </View>
)}
                <Pressable
                  onPress={() => toggleWishlist(item.id)}
                  style={{ position: "absolute", top: 8, right: 8, backgroundColor: "rgba(15,23,42,0.65)", paddingHorizontal: 8, paddingVertical: 4, borderRadius: 999 }}
                >
                  <Text style={{ color: wished ? "#F43F5E": "#FFFFFF", fontSize: 11, fontWeight: "700" }}>
                    {wished ? "Saved": "Save"}
                  </Text>
                </Pressable>
              </View>
              <View style={{ padding: 10, gap: 5 }}>
                <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={2}>
                  {item.name}
                </Text>
                <View style={{ flexDirection: "row", alignItems: "center", gap: 6 }}>
                  <Text style={{ fontSize: 14, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
                    {formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol)}
                  </Text>
                  {item.on_sale && regular > current && (
                    <Text style={{ fontSize: 11.5, color: tokens.muted, textDecorationLine: "line-through", fontVariant: ["tabular-nums"] }}>
                      {formatMinorPrice(item.prices.regular_price, item.prices.currency_minor_unit, item.prices.currency_symbol)}
                    </Text>
)}
                </View>
                {!item.is_in_stock && !item.is_on_backorder ? (
                  <Text style={{ fontSize: 11, fontWeight: "700", color: "#DC2626" }}>Out of Stock</Text>
): item.is_on_backorder ? (
                  <Text style={{ fontSize: 11, fontWeight: "700", color: "#D97706" }}>Backorder</Text>
): null}
                {canQuickAdd && primaryListBlock.props?.show_quick_add !== false && (
                  <Pressable
                    onPress={() => void addToCart(item.id, 1).catch(() => {})}
                    style={{
                      marginTop: 4,
                      backgroundColor: accent,
                      paddingVertical: 7,
                      borderRadius: 9,
                      borderCurve: "continuous",
                      alignItems: "center",
                    }}
                  >
                    <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>Add to Cart</Text>
                  </Pressable>
)}
              </View>
            </Pressable>
);
        }}
        ListEmptyComponent={
          prodLoading ? (
            <View style={{ flexDirection: "row", gap: 10 }}>
              {[1, 2].map((k) => (
                <View key={k} style={{ flex: 1, height: 220, borderRadius: tokens.radius, backgroundColor: borderCol }} />
))}
            </View>
): (
            <View style={{ padding: 24, alignItems: "center" }}>
              <Text style={{ color: tokens.muted, fontSize: 13.5 }}>No products match your filters.</Text>
            </View>
)
        }
        ListFooterComponent={
          <View style={{ gap: 12, marginTop: 12, paddingBottom: (schema.widgets.support_whatsapp || schema.widgets.support_phone || schema.widgets.support_email) ? 96 : 28 }}>
            {prodHasMore && <ActivityIndicator color={accent} />}
            {footerBlocks.map(renderStaticBlock)}
          </View>
        }
      />
);
  }

  if (isPostsList && primaryListBlock) {
    const accent = primaryListBlock.accent || tokens.accent;
    return (
      <FlatList
        style={{ flex: 1, backgroundColor: tokens.bg }}
        contentContainerStyle={{ padding: isTablet ? 24: 16, gap: 12 }}
        onScroll={handleScroll}
        scrollEventThrottle={32}
        data={posts}
        keyExtractor={(item) => String(item.id)}
        onEndReachedThreshold={0.4}
        onEndReached={() => {
          if (postHasMore && !loadingMoreRef.current) {
            void loadPosts(postPage + 1, false);
          }
        }}
        refreshControl={
          <RefreshControl
            refreshing={postRefreshing}
            onRefresh={() => {
              setPostRefreshing(true);
              void loadPosts(1, true);
            }}
          />
        }
        ListHeaderComponent={
          <View style={{ gap: 12, marginBottom: 4 }}>
            {headerBlocks.map(renderStaticBlock)}
            <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>{primaryListBlock.title}</Text>
            {postError !== "" && (
              <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: "rgba(220,38,38,0.3)", borderRadius: 12, padding: 12, gap: 8 }}>
                <Text style={{ fontSize: 12.5, color: "#DC2626", fontWeight: "600" }}>{postError}</Text>
                <Pressable
                  onPress={() => void loadPosts(1, true)}
                  style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 12, paddingVertical: 6, borderRadius: 8 }}
                >
                  <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>Retry</Text>
                </Pressable>
              </View>
            )}
          </View>
        }
        renderItem={({ item }) => {
          const hero = item._embedded?.["wp:featuredmedia"]?.[0]?.source_url || "";
          const author = item._embedded?.author?.[0]?.name || "Editorial";
          const readMin = estimateReadingMinutes(item.content?.rendered || item.excerpt.rendered);
          const dateLabel = item.date ? item.date.slice(0, 10): "";
          return (
            <Pressable
              onPress={() => router.push(("/post/" + item.id) as never)}
              style={({ pressed }) => ({
                opacity: pressed ? 0.92: 1,
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                overflow: "hidden",
                marginBottom: 10,
              })}
            >
              {hero !== "" && (
                <Image
                  source={{ uri: hero }}
                  recyclingKey={"post-" + item.id}
                  contentFit="cover"
                  style={{ width: "100%%", height: 170 }}
                />
)}
              <View style={{ padding: 14, gap: 6 }}>
                <Text style={{ fontSize: 11.5, fontWeight: "600", color: accent }}>
                  {author} · {dateLabel} · {readMin} min read
                </Text>
                <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }} numberOfLines={2}>
                  {item.title.rendered}
                </Text>
                {item.excerpt.rendered !== "" && (
                  <Text style={{ fontSize: 13, color: tokens.muted, lineHeight: 19 }} numberOfLines={3}>
                    {item.excerpt.rendered}
                  </Text>
)}
                <Pressable
                  onPress={() => router.push({ pathname: "/report-content", params: { targetId: String(item.id), targetType: "post" } } as never)}
                  style={{
                    marginTop: 4,
                    alignSelf: "flex-start",
                    paddingHorizontal: 10,
                    paddingVertical: 5,
                    borderRadius: 8,
                    borderCurve: "continuous",
                    borderWidth: 1,
                    borderColor: borderCol,
                  }}
                >
                  <Text style={{ fontSize: 11.5, fontWeight: "600", color: tokens.muted }}>Report</Text>
                </Pressable>
              </View>
            </Pressable>
);
        }}
        ListEmptyComponent={
          postLoading ? (
            <ActivityIndicator color={accent} style={{ padding: 24 }} />
): (
            <Text style={{ color: tokens.muted, textAlign: "center", padding: 24 }}>No articles found.</Text>
)
        }
        ListFooterComponent={
          <View style={{ gap: 12, paddingBottom: (schema.widgets.support_whatsapp || schema.widgets.support_phone || schema.widgets.support_email) ? 96 : 28 }}>
            {postHasMore && <ActivityIndicator color={accent} />}
            {footerBlocks.map(renderStaticBlock)}
          </View>
        }
      />
);
  }

  const hasSupportFab = Boolean(
    schema.widgets.support_whatsapp || schema.widgets.support_phone || schema.widgets.support_email
  );
  return (
    <ScrollView
      onScroll={handleScroll}
      scrollEventThrottle={32}
      contentContainerStyle={{ padding: isTablet ? 24: 16, paddingBottom: hasSupportFab ? 96 : 28, gap: 12 }}
      style={{ flex: 1, backgroundColor: tokens.bg }}
    >
      {visibleBlocks.map(renderStaticBlock)}
    </ScrollView>
);
}
`, listImport, barcodeImport, pushImport, webViewImport, barcodeState, barcodeBtn, barcodeModal, pushJSX, webEmbedBody, listTag)
}

// buildProductDetailRouteTSX emits src/app/product/[id].tsx:
// Supports Simple, Variable (attribute/wildcard/parent-stock matcher), Backorder, Sold-Individually,
// External/Affiliate, Grouped, Virtual/Downloadable, swipe gallery + zoom, 5-star reviews histogram, Related Products.
func buildProductDetailRouteTSX() string {
	return `// SleekLocal Press2App — Production WooCommerce Product Detail Screen
import React, { useEffect, useMemo, useState } from "react";
import {
  ActivityIndicator,
  Modal,
  Pressable,
  ScrollView,
  Share,
  Text,
  View,
  useWindowDimensions,
} from "react-native";
import { Image } from "expo-image";
import { useLocalSearchParams, useRouter } from "expo-router";
import * as WebBrowser from "expo-web-browser";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";
import {
  NormalizedVariation,
  ProductReview,
  ProductVariationsMatrix,
  StoreProduct,
  fetchProductReviews,
  fetchProductVariations,
  fetchStoreProduct,
  fetchStoreProductsPage,
  isOfflineSource,
  normalizeAttrKey,
} from "../../core/api/storeApi";
import { computeSalePercent, formatDecimalPrice, formatMinorPrice, stripHtml } from "../../core/utils/html";
import { shareContent } from "../../core/utils/share";
import { triggerImpact } from "../../core/utils/haptics";

function lookupNormalizedAttr(attrs: Record<string, string>, slug: string): string {
  if (Object.prototype.hasOwnProperty.call(attrs, slug)) {
    return attrs[slug] ?? "";
  }
  const target = normalizeAttrKey(slug);
  for (const [k, v] of Object.entries(attrs)) {
    if (normalizeAttrKey(k) === target) {
      return v ?? "";
    }
  }
  return "";
}

function matchVariation(
  variations: NormalizedVariation[],
  selected: Record<string, string>
): NormalizedVariation | null {
  let best: NormalizedVariation | null = null;
  let bestSpecificity = -1;
  for (const v of variations) {
    let ok = true;
    let specificity = 0;
    for (const [slug, chosenVal] of Object.entries(selected)) {
      const vVal = lookupNormalizedAttr(v.attributes || {}, slug);
      if (vVal === "") {
        // "Any" wildcard attribute matches any chosen value
        continue;
      }
      if (vVal.toLowerCase() !== chosenVal.toLowerCase()) {
        ok = false;
        break;
      }
      specificity += 1;
    }
    if (ok && specificity > bestSpecificity) {
      best = v;
      bestSpecificity = specificity;
    }
  }
  return best;
}

export default function ProductDetailRoute() {
  const router = useRouter();
  const { id } = useLocalSearchParams<{ id: string }>();
  const productId = parseInt(id || "0", 10) || 0;
  const { width } = useWindowDimensions();
  const tokens = useThemeTokens();
  const { addToCart, isWishlisted, toggleWishlist, recordRecentProduct, lang } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  const [product, setProduct] = useState<StoreProduct | null>(null);
  const [matrix, setMatrix] = useState<ProductVariationsMatrix | null>(null);
  const [selectedAttrs, setSelectedAttrs] = useState<Record<string, string>>({});
  const [groupedChildren, setGroupedChildren] = useState<StoreProduct[]>([]);
  const [groupedQty, setGroupedQty] = useState<Record<number, number>>({});
  const [reviews, setReviews] = useState<ProductReview[]>([]);
  const [reviewsPage, setReviewsPage] = useState(1);
  const [reviewsHasMore, setReviewsHasMore] = useState(false);
  const [related, setRelated] = useState<StoreProduct[]>([]);
  const [qty, setQty] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [retryTick, setRetryTick] = useState(0);
  const [adding, setAdding] = useState(false);
  const [feedback, setFeedback] = useState("");
  const [zoomUri, setZoomUri] = useState<string | null>(null);
  const [skuCopied, setSkuCopied] = useState(false);

  useEffect(() => {
    let active = true;
    if (productId <= 0 || isOfflineSource()) {
      setLoading(false);
      return;
    }
    recordRecentProduct(productId);
    setLoading(true);
    setError("");
    void fetchStoreProduct(productId, lang)
.then(async (prod) => {
        if (!active) return;
        setProduct(prod);
        const minQty = prod.add_to_cart?.minimum || 1;
        setQty(prod.sold_individually ? 1: minQty);

        if (prod.type === "variable") {
          const mat = await fetchProductVariations(prod.id);
          if (!active) return;
          setMatrix(mat);
          // Auto-select first in-stock purchasable variation (or first variation)
          const firstValid =
            mat.variations.find((v) => v.purchasable && (v.stock_status === "instock" || v.stock_status === "onbackorder")) ||
            mat.variations[0];
          const initAttrs: Record<string, string> = {};
          for (const attr of mat.attributes) {
            const fromVar = firstValid?.attributes?.[attr.slug];
            if (fromVar) {
              initAttrs[attr.slug] = fromVar;
            } else if (attr.options.length > 0) {
              initAttrs[attr.slug] = attr.options[0].value;
            }
          }
          setSelectedAttrs(initAttrs);
        }

        if (prod.type === "grouped" && prod.grouped_products && prod.grouped_products.length > 0) {
          const kids = await fetchStoreProductsPage({ include: prod.grouped_products, perPage: 50, lang });
          if (active) setGroupedChildren(kids.items);
        }

        const rev = await fetchProductReviews(prod.id, 1, 10);
        if (active) {
          setReviews(rev.items);
          setReviewsPage(1);
          setReviewsHasMore(rev.hasMore);
        }

        const catId = prod.categories?.[0]?.id;
        if (catId) {
          const rel = await fetchStoreProductsPage({ category: catId, perPage: 6, lang });
          if (active) setRelated(rel.items.filter((p) => p.id !== prod.id).slice(0, 4));
        }
      })
.catch((err) => {
        if (active) setError(err instanceof Error ? err.message: "Could not load product.");
      })
.finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [productId, lang, recordRecentProduct, retryTick]);

  const activeVariation = useMemo(() => {
    if (!matrix || matrix.variations.length === 0) return null;
    return matchVariation(matrix.variations, selectedAttrs);
  }, [matrix, selectedAttrs]);

  const galleryImages = useMemo(() => {
    const urls: string[] = [];
    if (activeVariation?.image) urls.push(activeVariation.image);
    for (const img of product?.images || []) {
      if (img.src && !urls.includes(img.src)) urls.push(img.src);
    }
    return urls;
  }, [activeVariation, product]);

  const ratingHistogram = useMemo(() => {
    const counts: Record<number, number> = { 5: 0, 4: 0, 3: 0, 2: 0, 1: 0 };
    for (const r of reviews) {
      const star = Math.min(5, Math.max(1, Math.round(r.rating || 5)));
      counts[star] += 1;
    }
    return counts;
  }, [reviews]);

  const displayedReviewCount = Math.max(product?.review_count || 0, reviews.length);
  const displayedReviewAverage = useMemo(() => {
    if (reviews.length > 0) {
      const sum = reviews.reduce((acc, r) => acc + (Number(r.rating) || 0), 0);
      return (sum / reviews.length).toFixed(2);
    }
    const metaAvg = parseFloat(product?.average_rating || "0");
    return Number.isFinite(metaAvg) && metaAvg > 0 ? metaAvg.toFixed(2) : "0.0";
  }, [product?.average_rating, reviews]);

  if (loading) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", alignItems: "center" }}>
        <ActivityIndicator size="large" color={tokens.accent} />
      </View>
);
  }

  if (error || !product) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, padding: 24, justifyContent: "center" }}>
        <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: borderCol, borderRadius: tokens.radius, padding: 18, gap: 10 }}>
          <Text style={{ fontSize: 17, fontWeight: "700", color: tokens.text }}>Could not load product #{id}</Text>
          <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
            {error || "Check your connection or confirm your WooCommerce store is reachable."}
          </Text>
          <View style={{ flexDirection: "row", gap: 10, marginTop: 4 }}>
            <Pressable
              onPress={() => setRetryTick((t) => t + 1)}
              style={{ backgroundColor: tokens.accent, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 13 }}>Retry</Text>
            </Pressable>
            <Pressable
              onPress={() => router.back()}
              style={{ borderWidth: 1, borderColor: borderCol, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
            >
              <Text style={{ color: tokens.text, fontWeight: "600", fontSize: 13 }}>Go Back</Text>
            </Pressable>
          </View>
        </View>
      </View>
);
  }

  const isVariable = product.type === "variable";
  const isExternal = product.type === "external";
  const isGrouped = product.type === "grouped";
  const soldIndividually = Boolean(product.sold_individually || matrix?.sold_individually);

  const displaySku = activeVariation?.sku || product.sku || "";
  const isBackorder = isVariable
    ? activeVariation?.stock_status === "onbackorder" || Boolean(activeVariation?.backorders_allowed && activeVariation?.stock_status !== "instock")
: Boolean(product.is_on_backorder);
  const inStock = isVariable
    ? Boolean(activeVariation && activeVariation.purchasable && (activeVariation.stock_status === "instock" || activeVariation.stock_status === "onbackorder"))
: Boolean(product.is_in_stock || product.is_on_backorder);
  const stockQty = isVariable ? activeVariation?.stock_quantity: product.low_stock_remaining;

  const displayPrice = isVariable && activeVariation
    ? formatDecimalPrice(activeVariation.price, activeVariation.currency_symbol)
: formatMinorPrice(product.prices.price, product.prices.currency_minor_unit, product.prices.currency_symbol);

  const regularNum = isVariable && activeVariation
    ? parseFloat(activeVariation.regular_price || "0")
: parseInt(product.prices.regular_price || "0", 10);
  const currentNum = isVariable && activeVariation
    ? parseFloat(activeVariation.price || "0")
: parseInt(product.prices.price || "0", 10);
  const salePct = (isVariable ? activeVariation?.on_sale: product.on_sale)
    ? computeSalePercent(regularNum, currentNum)
: 0;

  const minQty = product.add_to_cart?.minimum || 1;
  const maxQty = soldIndividually ? 1: (stockQty && stockQty > 0 && !isBackorder ? stockQty: product.add_to_cart?.maximum || 99);
  const stepQty = product.add_to_cart?.multiple_of || 1;
  const wished = isWishlisted(product.id);

  const handleCopySku = async () => {
    if (!displaySku) return;
    try {
      const nav = (globalThis as { navigator?: { clipboard?: { writeText?: (s: string) => Promise<void> } } }).navigator;
      if (nav?.clipboard?.writeText) {
        await nav.clipboard.writeText(displaySku);
      } else {
        await Share.share({ message: displaySku });
      }
      setSkuCopied(true);
      setTimeout(() => setSkuCopied(false), 1800);
    } catch {
      // Ignore share/copy cancel
    }
  };

  const handleShare = async () => {
    triggerImpact();
    await shareContent({
      title: product.name,
      message: product.name + " - " + displayPrice,
      url: product.permalink || undefined,
    });
  };

  const handleAddToCart = async () => {
    setAdding(true);
    setFeedback("");
    try {
      if (isGrouped) {
        const chosen = groupedChildren.filter((c) => (groupedQty[c.id] || 0) > 0);
        if (chosen.length === 0) {
          setFeedback("Select quantity for at least one item below.");
          return;
        }
        for (const child of chosen) {
          await addToCart(child.id, groupedQty[child.id] || 1);
        }
        setFeedback("Added selected items to cart.");
        return;
      }
      if (isVariable) {
        if (!activeVariation) {
          setFeedback("Please select an available combination.");
          return;
        }
        const varPayload = (matrix?.attributes || []).map((a) => ({
          attribute: a.slug,
          value: selectedAttrs[a.slug] || "",
        }));
        await addToCart(activeVariation.id, soldIndividually ? 1: qty, varPayload);
        setFeedback("Added variation to cart.");
        return;
      }
      await addToCart(product.id, soldIndividually ? 1: qty);
      setFeedback("Added to cart.");
    } catch (err) {
      setFeedback(err instanceof Error ? err.message: "Could not add to cart.");
    } finally {
      setAdding(false);
    }
  };

  const loadMoreReviews = async () => {
    const next = reviewsPage + 1;
    try {
      const res = await fetchProductReviews(product.id, next, 10);
      setReviews((prev) => [...prev,...res.items]);
      setReviewsPage(next);
      setReviewsHasMore(res.hasMore);
    } catch {
      // Ignore pagination failure
    }
  };

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ paddingBottom: 40 }}>
      {/* Swipeable Image Gallery */}
      {galleryImages.length > 0 ? (
        <ScrollView horizontal pagingEnabled showsHorizontalScrollIndicator={false}>
          {galleryImages.map((uri, idx) => (
            <Pressable key={uri + "-" + idx} onPress={() => setZoomUri(uri)}>
              <Image
                source={{ uri }}
                recyclingKey={"pdp-" + product.id + "-" + idx}
                contentFit="cover"
                style={{ width, height: Math.min(360, width * 0.9) }}
              />
            </Pressable>
))}
        </ScrollView>
): (
        <View style={{ width, height: 220, backgroundColor: borderCol, justifyContent: "center", alignItems: "center" }}>
          <Text style={{ color: tokens.muted }}>No Product Image</Text>
        </View>
)}

      <View style={{ padding: 18, gap: 14 }}>
        {/* Badges Row */}
        <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8, alignItems: "center" }}>
          {salePct > 0 && (
            <View style={{ backgroundColor: "#DC2626", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 6 }}>
              <Text style={{ color: "#FFFFFF", fontSize: 11, fontWeight: "800", fontVariant: ["tabular-nums"] }}>
                -{salePct}% OFF
              </Text>
            </View>
)}
          {(product.is_virtual || product.is_downloadable) && (
            <View style={{ backgroundColor: "rgba(2,132,199,0.14)", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 6 }}>
              <Text style={{ color: tokens.accent, fontSize: 11, fontWeight: "700" }}>Digital / Instant Download</Text>
            </View>
)}
          {isBackorder ? (
            <View style={{ backgroundColor: "rgba(217,119,6,0.16)", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 6 }}>
              <Text style={{ color: "#D97706", fontSize: 11, fontWeight: "700" }}>Available on Backorder</Text>
            </View>
): !inStock ? (
            <View style={{ backgroundColor: "rgba(220,38,38,0.14)", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 6 }}>
              <Text style={{ color: "#DC2626", fontSize: 11, fontWeight: "700" }}>Out of Stock</Text>
            </View>
): typeof stockQty === "number" ? (
            <View style={{ backgroundColor: "rgba(5,150,105,0.14)", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 6 }}>
              <Text style={{ color: "#059669", fontSize: 11, fontWeight: "700", fontVariant: ["tabular-nums"] }}>
                In Stock ({stockQty} left)
              </Text>
            </View>
): null}
        </View>

        {/* Title & Actions */}
        <View style={{ flexDirection: "row", justifyContent: "space-between", gap: 10 }}>
          <Text style={{ flex: 1, fontSize: 21, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>{product.name}</Text>
          <View style={{ flexDirection: "row", gap: 8 }}>
            <Pressable
              onPress={() => toggleWishlist(product.id)}
              style={{ borderWidth: 1, borderColor: borderCol, borderRadius: 10, paddingHorizontal: 10, paddingVertical: 6, alignSelf: "flex-start" }}
            >
              <Text style={{ color: wished ? "#F43F5E": tokens.text, fontWeight: "700", fontSize: 12 }}>
                {wished ? "Saved": "Save"}
              </Text>
            </Pressable>
            <Pressable
              onPress={() => void handleShare()}
              style={{ borderWidth: 1, borderColor: borderCol, borderRadius: 10, paddingHorizontal: 10, paddingVertical: 6, alignSelf: "flex-start" }}
            >
              <Text style={{ color: tokens.text, fontWeight: "700", fontSize: 12 }}>Share</Text>
            </Pressable>
          </View>
        </View>

        {/* Price & SKU */}
        <View style={{ flexDirection: "row", alignItems: "baseline", justifyContent: "space-between" }}>
          <Text style={{ fontSize: 23, fontWeight: "800", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
            {displayPrice}
          </Text>
          {displaySku !== "" && (
            <Pressable onPress={() => void handleCopySku()}>
              <Text style={{ fontSize: 12, color: tokens.muted }}>
                SKU: {displaySku} {skuCopied ? "(Copied)": "(Tap)"}
              </Text>
            </Pressable>
)}
        </View>

        {/* Variable Product Attribute Picker */}
        {isVariable && matrix && matrix.attributes.length > 0 && (
          <View style={{ gap: 12 }}>
            {matrix.attributes.map((attr) => (
              <View key={attr.slug} style={{ gap: 6 }}>
                <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>{attr.name}</Text>
                <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
                  {attr.options.map((opt) => {
                    const isSelected = selectedAttrs[attr.slug] === opt.value;
                    const candidate = matchVariation(matrix.variations, {...selectedAttrs, [attr.slug]: opt.value });
                    const disabled = Boolean(candidate && (!candidate.purchasable || candidate.stock_status === "outofstock"));
                    return (
                      <Pressable
                        key={opt.value}
                        onPress={() => setSelectedAttrs((prev) => ({...prev, [attr.slug]: opt.value }))}
                        style={{
                          paddingHorizontal: 13,
                          paddingVertical: 8,
                          borderRadius: 10,
                          borderCurve: "continuous",
                          borderWidth: 1.5,
                          borderColor: isSelected ? tokens.accent: borderCol,
                          backgroundColor: isSelected ? tokens.accent: tokens.card,
                          opacity: disabled ? 0.45: 1,
                        }}
                      >
                        <Text style={{ color: isSelected ? "#FFFFFF": tokens.text, fontSize: 12.5, fontWeight: "600" }}>
                          {opt.label}{disabled ? " (OOS)": ""}
                        </Text>
                      </Pressable>
);
                  })}
                </View>
              </View>
))}
          </View>
)}

        {/* Grouped Product Children */}
        {isGrouped && groupedChildren.length > 0 && (
          <View style={{ gap: 8 }}>
            <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>Included Items</Text>
            {groupedChildren.map((child) => {
              const cQty = groupedQty[child.id] || 0;
              return (
                <View
                  key={child.id}
                  style={{
                    flexDirection: "row",
                    justifyContent: "space-between",
                    alignItems: "center",
                    backgroundColor: tokens.card,
                    borderWidth: 1,
                    borderColor: borderCol,
                    borderRadius: 12,
                    padding: 12,
                  }}
                >
                  <View style={{ flex: 1, paddingRight: 10 }}>
                    <Text style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>{child.name}</Text>
                    <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                      {formatMinorPrice(child.prices.price, child.prices.currency_minor_unit, child.prices.currency_symbol)}
                    </Text>
                  </View>
                  <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                    <Pressable
                      onPress={() => setGroupedQty((prev) => ({...prev, [child.id]: Math.max(0, cQty - 1) }))}
                      style={{ width: 30, height: 30, borderRadius: 8, borderWidth: 1, borderColor: borderCol, alignItems: "center", justifyContent: "center" }}
                    >
                      <Text style={{ color: tokens.text, fontWeight: "700" }}>-</Text>
                    </Pressable>
                    <Text style={{ color: tokens.text, fontWeight: "700", minWidth: 20, textAlign: "center", fontVariant: ["tabular-nums"] }}>
                      {cQty}
                    </Text>
                    <Pressable
                      onPress={() => setGroupedQty((prev) => ({...prev, [child.id]: cQty + 1 }))}
                      style={{ width: 30, height: 30, borderRadius: 8, borderWidth: 1, borderColor: borderCol, alignItems: "center", justifyContent: "center" }}
                    >
                      <Text style={{ color: tokens.text, fontWeight: "700" }}>+</Text>
                    </Pressable>
                  </View>
                </View>
);
            })}
          </View>
)}

        {/* Quantity Stepper & Primary CTA */}
        {isExternal ? (
          <Pressable
            onPress={() => {
              const target = product.external_url || product.add_to_cart?.url || product.permalink || "";
              if (target.startsWith("http")) void WebBrowser.openBrowserAsync(target);
            }}
            style={{ backgroundColor: tokens.accent, paddingVertical: 14, borderRadius: 14, borderCurve: "continuous", alignItems: "center" }}
          >
            <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 15 }}>
              {product.button_text || product.add_to_cart?.text || "Buy from Partner"}
            </Text>
          </Pressable>
): (
          <View style={{ flexDirection: "row", gap: 10, alignItems: "center" }}>
            {!isGrouped && !soldIndividually && inStock && (
              <View style={{ flexDirection: "row", alignItems: "center", borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 4, gap: 10 }}>
                <Pressable
                  onPress={() => setQty((q) => Math.max(minQty, q - stepQty))}
                  style={{ width: 34, height: 34, alignItems: "center", justifyContent: "center" }}
                >
                  <Text style={{ fontSize: 18, fontWeight: "700", color: tokens.text }}>-</Text>
                </Pressable>
                <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, minWidth: 22, textAlign: "center", fontVariant: ["tabular-nums"] }}>
                  {qty}
                </Text>
                <Pressable
                  onPress={() => setQty((q) => Math.min(maxQty, q + stepQty))}
                  style={{ width: 34, height: 34, alignItems: "center", justifyContent: "center" }}
                >
                  <Text style={{ fontSize: 18, fontWeight: "700", color: tokens.text }}>+</Text>
                </Pressable>
              </View>
)}
            <Pressable
              disabled={adding || (!isGrouped && !inStock)}
              onPress={() => void handleAddToCart()}
              style={{
                flex: 1,
                backgroundColor: !isGrouped && !inStock ? "#94A3B8": tokens.accent,
                paddingVertical: 14,
                borderRadius: 14,
                borderCurve: "continuous",
                alignItems: "center",
              }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 15 }}>
                {adding
                  ? "Adding..."
: !isGrouped && !inStock
                  ? "Out of Stock"
: isBackorder
                  ? "Pre-Order / Backorder"
: isGrouped
                  ? "Add Selected to Cart"
: "Add to Cart"}
              </Text>
            </Pressable>
          </View>
)}

        {soldIndividually && !isExternal && (
          <Text style={{ fontSize: 12, color: tokens.muted }}>Limited to 1 per order (sold individually).</Text>
)}

        {feedback !== "" && (
          <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", backgroundColor: tokens.card, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10 }}>
            <Text style={{ fontSize: 12.5, color: tokens.text, flex: 1 }}>{feedback}</Text>
            <Pressable onPress={() => router.push("/(tabs)/cart" as never)}>
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.accent }}>View Cart</Text>
            </Pressable>
          </View>
)}

        {/* Description */}
        {(product.short_description || product.description) && (
          <View style={{ gap: 6 }}>
            <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>Description</Text>
            <Text style={{ fontSize: 14, color: tokens.muted, lineHeight: 22 }}>
              {stripHtml(product.description || product.short_description)}
            </Text>
          </View>
)}

        {/* Reviews + 5-Star Histogram */}
        <View style={{ gap: 10, marginTop: 8 }}>
          <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>
            Customer Reviews ({displayedReviewCount}) · {displayedReviewAverage} / 5
          </Text>
          {reviews.length > 0 && (
            <View style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 6 }}>
              {[5, 4, 3, 2, 1].map((star) => {
                const cnt = ratingHistogram[star] || 0;
                const pct = reviews.length > 0 ? Math.round((cnt / reviews.length) * 100): 0;
                return (
                  <View key={star} style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                    <Text style={{ width: 28, fontSize: 12, color: tokens.text, fontVariant: ["tabular-nums"] }}>{star}★</Text>
                    <View style={{ flex: 1, height: 7, backgroundColor: borderCol, borderRadius: 999, overflow: "hidden" }}>
                      <View style={{ width: (pct + "%") as never, height: "100%", backgroundColor: tokens.accent }} />
                    </View>
                    <Text style={{ width: 28, fontSize: 11.5, color: tokens.muted, textAlign: "right", fontVariant: ["tabular-nums"] }}>
                      {cnt}
                    </Text>
                  </View>
);
              })}
            </View>
)}
          {reviews.map((rev) => (
            <View key={rev.id} style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 4 }}>
              <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
                <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>{rev.reviewer}</Text>
                <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                  {rev.rating}/5 {rev.verified ? "· Verified Buyer": ""}
                </Text>
              </View>
              <Text style={{ fontSize: 13, color: tokens.muted, lineHeight: 19 }}>{rev.review}</Text>
            </View>
))}
          {reviewsHasMore && (
            <Pressable
              onPress={() => void loadMoreReviews()}
              style={{ alignSelf: "center", paddingHorizontal: 16, paddingVertical: 8, borderRadius: 10, borderWidth: 1, borderColor: borderCol }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }}>Load More Reviews</Text>
            </Pressable>
)}
        </View>

        {/* Related Products */}
        {related.length > 0 && (
          <View style={{ gap: 8, marginTop: 8 }}>
            <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>Related Products</Text>
            <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
              {related.map((rp) => (
                <Pressable
                  key={rp.id}
                  onPress={() => router.push(("/product/" + rp.id) as never)}
                  style={{ width: 150, backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, overflow: "hidden" }}
                >
                  {rp.images?.[0]?.src ? (
                    <Image source={{ uri: rp.images[0].src }} recyclingKey={"rel-" + rp.id} contentFit="cover" style={{ width: 150, height: 110 }} />
): (
                    <View style={{ width: 150, height: 110, backgroundColor: borderCol }} />
)}
                  <View style={{ padding: 8, gap: 2 }}>
                    <Text style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }} numberOfLines={2}>{rp.name}</Text>
                    <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                      {formatMinorPrice(rp.prices.price, rp.prices.currency_minor_unit, rp.prices.currency_symbol)}
                    </Text>
                  </View>
                </Pressable>
))}
            </ScrollView>
          </View>
)}
      </View>

      {/* Tap-to-Zoom Fullscreen Modal */}
      <Modal visible={Boolean(zoomUri)} transparent animationType="fade" onRequestClose={() => setZoomUri(null)}>
        <View style={{ flex: 1, backgroundColor: "rgba(0,0,0,0.92)", justifyContent: "center", alignItems: "center" }}>
          <Pressable
            onPress={() => setZoomUri(null)}
            style={{ position: "absolute", top: 48, right: 20, zIndex: 10, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999, backgroundColor: "rgba(255,255,255,0.18)" }}
          >
            <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>Close</Text>
          </Pressable>
          {zoomUri ? (
            <Image source={{ uri: zoomUri }} contentFit="contain" style={{ width, height: width * 1.15 }} />
): null}
        </View>
      </Modal>
    </ScrollView>
);
}
`
}

// buildCheckoutRouteTSX emits src/app/checkout.tsx:
// Authenticated POST handoff carrying active cart items & coupons, dynamic order-received detection,
// Reload Checkout recovery button (no broken bare-URL system-browser escape hatch), and native Order Confirmed screen.
func buildCheckoutRouteTSX() string {
	return `// SleekLocal Press2App — Hybrid Authenticated Checkout & Native Order Confirmation
import React, { useCallback, useEffect, useRef, useState } from "react";
import { ActivityIndicator, Pressable, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useRouter } from "expo-router";
import { useThemeTokens } from "../hooks/useThemeTokens";
import { useStore } from "../core/state/StoreContext";
import { CheckoutHandoffItem, createCheckoutHandoff, isOfflineSource } from "../core/api/storeApi";
import { getCachedOrderReceivedEndpoint } from "../core/api/bootstrap";
import { CheckoutWebView } from "../core/components/CheckoutWebView";

export default function CheckoutRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { cart, clearCart } = useStore();

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloginNeeded, setReloginNeeded] = useState(false);
  const [checkoutUrl, setCheckoutUrl] = useState("");
  const [handoffToken, setHandoffToken] = useState("");
  const [orderReceivedEp, setOrderReceivedEp] = useState(getCachedOrderReceivedEndpoint());
  const [sessionKey, setSessionKey] = useState(0);
  const [completedOrderId, setCompletedOrderId] = useState<number | null>(null);
  const [completed, setCompleted] = useState(false);
  const cartRef = useRef(cart);
  cartRef.current = cart;

  const startSession = useCallback(async () => {
    if (isOfflineSource()) {
      setError("Connect a live WooCommerce store with the Press2App Bridge to use checkout.");
      setLoading(false);
      return;
    }
    setLoading(true);
    setError("");
    setReloginNeeded(false);
    try {
      const activeCart = cartRef.current;
      const items: CheckoutHandoffItem[] = (activeCart.items || []).map((item) => ({
        product_id: item.id,
        quantity: item.quantity,
        variation: item.variation,
      }));
      const coupons = (activeCart.coupons || []).map((c) => c.code).filter(Boolean);
      const res = await createCheckoutHandoff({ items, coupons });
      setCheckoutUrl(res.checkout_url);
      setHandoffToken(res.handoff_token);
      if (res.order_received_endpoint) {
        setOrderReceivedEp(res.order_received_endpoint);
      }
      setSessionKey((k) => k + 1);
    } catch (err) {
      const errObj = err as Error & { status?: number; code?: string };
      if (errObj?.status === 401 || errObj?.code === "sleek_token_expired") {
        setReloginNeeded(true);
      }
      setError(err instanceof Error ? err.message: "Could not start checkout session.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void startSession();
  }, [startSession]);

  const handleOrderComplete = (orderId?: number) => {
    if (completed) return;
    setCompleted(true);
    if (orderId) setCompletedOrderId(orderId);
    void clearCart();
  };

  if (completed) {
    return (
      <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", padding: 24, gap: 14 }}>
        <Text style={{ fontSize: 12, fontWeight: "700", color: "#059669", textTransform: "uppercase" }}>
          Order Confirmed
        </Text>
        <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
          Thank you for your order{completedOrderId ? " #" + completedOrderId: ""}!
        </Text>
        <Text style={{ fontSize: 14, color: tokens.muted, lineHeight: 21 }}>
          Your order has been received and your cart has been updated.
        </Text>
        {completedOrderId ? (
          <Pressable
            onPress={() => router.replace(("/account/order/" + completedOrderId) as never)}
            style={{ backgroundColor: tokens.accent, paddingVertical: 13, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
          >
            <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>View Order Details</Text>
          </Pressable>
): null}
        <Pressable
          onPress={() => router.replace("/(tabs)/" as never)}
          style={{ borderWidth: 1, borderColor: tokens.isDark ? "rgba(255,255,255,0.14)": "rgba(15,23,42,0.14)", paddingVertical: 13, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
        >
          <Text style={{ color: tokens.text, fontWeight: "700" }}>Continue Shopping</Text>
        </Pressable>
      </SafeAreaView>
);
  }

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <View
        style={{
          flexDirection: "row",
          alignItems: "center",
          justifyContent: "space-between",
          paddingHorizontal: 14,
          paddingVertical: 10,
          borderBottomWidth: 1,
          borderBottomColor: tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)",
        }}
      >
        <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>Secure Checkout</Text>
        <Pressable
          disabled={loading}
          onPress={() => void startSession()}
          style={{ paddingHorizontal: 10, paddingVertical: 6, borderRadius: 8, backgroundColor: tokens.card }}
        >
          <Text style={{ fontSize: 11.5, fontWeight: "700", color: tokens.accent }}>
            {loading ? "Loading...": "Reload Checkout"}
          </Text>
        </Pressable>
      </View>

      {loading ? (
        <View style={{ flex: 1, justifyContent: "center", alignItems: "center", gap: 10 }}>
          <ActivityIndicator size="large" color={tokens.accent} />
          <Text style={{ color: tokens.muted, fontSize: 13 }}>Preparing secure checkout session...</Text>
        </View>
): error ? (
        <View style={{ flex: 1, justifyContent: "center", padding: 24, gap: 12 }}>
          <Text style={{ fontSize: 16, fontWeight: "700", color: "#DC2626" }}>
            {reloginNeeded ? "Sign In Required": "Checkout Unavailable"}
          </Text>
          <Text style={{ fontSize: 13.5, color: tokens.muted }}>{error}</Text>
          <View style={{ flexDirection: "row", gap: 10 }}>
            {reloginNeeded && (
              <Pressable
                onPress={() => router.replace("/account/login" as never)}
                style={{ alignSelf: "flex-start", backgroundColor: tokens.accent, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
              >
                <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>Sign In Again</Text>
              </Pressable>
)}
            <Pressable
              onPress={() => router.back()}
              style={{ alignSelf: "flex-start", backgroundColor: reloginNeeded ? tokens.card: tokens.accent, borderWidth: reloginNeeded ? 1: 0, borderColor: tokens.isDark ? "rgba(255,255,255,0.14)": "rgba(15,23,42,0.14)", paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
            >
              <Text style={{ color: reloginNeeded ? tokens.text: "#FFFFFF", fontWeight: "700" }}>Return to Cart</Text>
            </Pressable>
          </View>
        </View>
): (
        <CheckoutWebView
          key={"chk-" + sessionKey}
          checkoutUrl={checkoutUrl}
          handoffToken={handoffToken}
          accentHex={tokens.accent}
          orderReceivedEndpoint={orderReceivedEp}
          onOrderComplete={handleOrderComplete}
          onOpenExternal={() => {}}
        />
)}
    </SafeAreaView>
);
}
`
}

// buildPostDetailRouteTSX emits src/app/post/[id].tsx:
// Live WordPress post + HTML-to-Gutenberg parser (data-src priority) + optional real TTS + optional real expo-audio +
// Save Offline + Native Share + Related Posts (exclude={id}) + Threaded Comments (parent=0 + replies + JSON POST) + Report Content.
func buildPostDetailRouteTSX(enableTTS, enableAudio bool) string {
	ttsImport := ""
	ttsJSX := ""
	if enableTTS {
		ttsImport = "\nimport { ArticleTTSPlayer } from \"../../core/components/ArticleTTSPlayer\";"
		ttsJSX = "\n <ArticleTTSPlayer title={post.title.rendered} bodyText={plainBody} accentHex={tokens.accent} />"
	}
	audioImport := ""
	audioHook := ""
	audioJSX := ""
	if enableAudio {
		audioImport = "\nimport { AudioEpisodeBar, extractAudioUrlFromHtml } from \"../../core/components/AudioEpisodeBar\";"
		audioHook = "\n const audioUrl = useMemo(() => extractAudioUrlFromHtml(rawHtml), [rawHtml]);"
		audioJSX = "\n {audioUrl !== \"\" && <AudioEpisodeBar title={post.title.rendered} audioUrl={audioUrl} />}"
	}

	return fmt.Sprintf(`// SleekLocal Press2App — Live WordPress Article Reader (Gutenberg Parser, Comments, Related Posts, Offline Save)
import React, { useEffect, useMemo, useState } from "react";
import { ActivityIndicator, Pressable, ScrollView, Text, TextInput, View } from "react-native";
import { Image } from "expo-image";
import { useLocalSearchParams, useRouter } from "expo-router";
import { GutenbergRenderer } from "../../core/components/GutenbergRenderer";%s%s
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";
import {
  WordPressComment,
  WordPressPost,
  fetchPostComments,
  fetchWordPressPost,
  fetchWordPressPostsPage,
  isOfflineSource,
  blockAuthorName,
  getBlockedAuthors,
  submitPostComment,
} from "../../core/api/storeApi";
import { parseHtmlToGutenbergNodes } from "../../core/utils/gutenbergParser";
import { estimateReadingMinutes, stripHtml } from "../../core/utils/html";
import { shareContent } from "../../core/utils/share";
import { cacheArticleOffline, getCachedArticle } from "../../core/storage/offlineReader";

export default function PostDetailRoute() {
  const router = useRouter();
  const { id } = useLocalSearchParams<{ id: string }>();
  const postId = parseInt(id || "0", 10) || 0;
  const tokens = useThemeTokens();
  const { isLoggedIn, profile, lang } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  const [post, setPost] = useState<WordPressPost | null>(null);
  const [related, setRelated] = useState<WordPressPost[]>([]);
  const [comments, setComments] = useState<WordPressComment[]>([]);
  const [blockedAuthors, setBlockedAuthors] = useState<string[]>([]);
  const [repliesMap, setRepliesMap] = useState<Record<number, WordPressComment[]>>({});
  const [replyToId, setReplyToId] = useState(0);
  const [commentBody, setCommentBody] = useState("");
  const [guestName, setGuestName] = useState("");
  const [guestEmail, setGuestEmail] = useState("");
  const [commentFeedback, setCommentFeedback] = useState("");
  const [submittingComment, setSubmittingComment] = useState(false);
  const [savedOffline, setSavedOffline] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [retryTick, setRetryTick] = useState(0);

  useEffect(() => {
    let active = true;
    if (postId <= 0) {
      setLoading(false);
      return;
    }
    const cached = getCachedArticle(String(postId));
    if (isOfflineSource()) {
      if (cached) {
        setPost({
          id: postId,
          date: cached.savedAt,
          title: { rendered: cached.title },
          excerpt: { rendered: cached.excerpt },
          content: { rendered: cached.body },
        });
        setSavedOffline(true);
      }
      setLoading(false);
      return;
    }
    setLoading(true);
    setError("");
    void getBlockedAuthors().then((list) => {
      if (active) setBlockedAuthors(list);
    });
    void fetchWordPressPost(postId, lang)
.then(async (p) => {
        if (!active) return;
        setPost(p);
        setSavedOffline(Boolean(getCachedArticle(String(p.id))));

        const [relRes, cmtRes] = await Promise.all([
          fetchWordPressPostsPage({
            perPage: 4,
            category: p.categories?.[0],
            exclude: [p.id],
            lang,
          }).catch(() => ({ items: [] as WordPressPost[] })),
          fetchPostComments(p.id, 0, 1, 20).catch(() => ({ items: [] as WordPressComment[] })),
        ]);
        if (!active) return;
        setRelated(relRes.items.filter((r) => r.id !== p.id));
        setComments(cmtRes.items);

        // Fetch nested replies for top-level comments
        for (const c of cmtRes.items.slice(0, 10)) {
          const rep = await fetchPostComments(p.id, c.id, 1, 10).catch(() => ({ items: [] as WordPressComment[] }));
          if (active && rep.items.length > 0) {
            setRepliesMap((prev) => ({...prev, [c.id]: rep.items }));
          }
        }
      })
.catch((err) => {
        if (!active) return;
        if (cached) {
          setPost({
            id: postId,
            date: cached.savedAt,
            title: { rendered: cached.title },
            excerpt: { rendered: cached.excerpt },
            content: { rendered: cached.body },
          });
          setSavedOffline(true);
        } else {
          setError(err instanceof Error ? err.message: "Could not load article.");
        }
      })
.finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, [postId, lang, retryTick]);

  const rawHtml = post?.content?.rendered || post?.excerpt?.rendered || "";
  const nodes = useMemo(() => parseHtmlToGutenbergNodes(rawHtml), [rawHtml]);
  const plainBody = useMemo(() => stripHtml(rawHtml), [rawHtml]);
  const readMins = useMemo(() => estimateReadingMinutes(rawHtml), [rawHtml]);%s

  const handleSaveOffline = async () => {
    if (!post) return;
    await cacheArticleOffline({
      id: String(post.id),
      title: post.title.rendered,
      excerpt: post.excerpt.rendered,
      body: rawHtml,
      featuredImage: post._embedded?.["wp:featuredmedia"]?.[0]?.source_url,
      savedAt: new Date().toISOString(),
    });
    setSavedOffline(true);
  };

  const handleSubmitComment = async () => {
    if (!post || !commentBody.trim() || submittingComment) return;
    setSubmittingComment(true);
    setCommentFeedback("");
    try {
      const res = await submitPostComment(
        post.id,
        commentBody,
        replyToId,
        isLoggedIn ? profile?.display_name: guestName,
        isLoggedIn ? profile?.email: guestEmail
);
      setCommentBody("");
      if (res.status === "hold") {
        setCommentFeedback("Comment submitted and awaiting moderation.");
      } else {
        setCommentFeedback("Comment posted.");
        if (replyToId > 0) {
          setRepliesMap((prev) => ({...prev, [replyToId]: [...(prev[replyToId] || []), res.comment] }));
        } else {
          setComments((prev) => [...prev, res.comment]);
        }
      }
      setReplyToId(0);
    } catch (err) {
      setCommentFeedback(err instanceof Error ? err.message: "Could not submit comment.");
    } finally {
      setSubmittingComment(false);
    }
  };

  if (loading) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", alignItems: "center" }}>
        <ActivityIndicator size="large" color={tokens.accent} />
      </View>
);
  }

  if (error || !post) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, padding: 24, justifyContent: "center" }}>
        <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: borderCol, borderRadius: tokens.radius, padding: 18, gap: 10 }}>
          <Text style={{ fontSize: 17, fontWeight: "700", color: tokens.text }}>Could not load article #{id}</Text>
          <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
            {error || "Check your connection or confirm your WordPress site is reachable."}
          </Text>
          <View style={{ flexDirection: "row", gap: 10, marginTop: 4 }}>
            <Pressable
              onPress={() => setRetryTick((t) => t + 1)}
              style={{ backgroundColor: tokens.accent, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 13 }}>Retry</Text>
            </Pressable>
            <Pressable
              onPress={() => router.back()}
              style={{ borderWidth: 1, borderColor: borderCol, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
            >
              <Text style={{ color: tokens.text, fontWeight: "600", fontSize: 13 }}>Go Back</Text>
            </Pressable>
          </View>
        </View>
      </View>
);
  }

  const hero = post._embedded?.["wp:featuredmedia"]?.[0]?.source_url || "";
  const author = post._embedded?.author?.[0]?.name || "Editorial";
  const dateLabel = post.date ? post.date.slice(0, 10): "";

  return (
    <ScrollView contentContainerStyle={{ paddingBottom: 40 }} style={{ flex: 1, backgroundColor: tokens.bg }}>
      {hero !== "" && (
        <Image source={{ uri: hero }} recyclingKey={"art-hero-" + post.id} contentFit="cover" style={{ width: "100%%", height: 220 }} />
)}
      <View style={{ padding: 20, gap: 14 }}>
        <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.accent }}>
          {author} · {dateLabel} · {readMins} min read
        </Text>
        <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text, lineHeight: 30, fontFamily: tokens.headingFont }}>{post.title.rendered}</Text>

        <View style={{ flexDirection: "row", gap: 8, flexWrap: "wrap" }}>
          <Pressable
            onPress={() => void handleSaveOffline()}
            style={{ paddingHorizontal: 12, paddingVertical: 7, borderRadius: 10, borderWidth: 1, borderColor: borderCol, backgroundColor: tokens.card }}
          >
            <Text style={{ fontSize: 12, fontWeight: "700", color: savedOffline ? "#059669": tokens.text }}>
              {savedOffline ? "Saved Offline": "Save Offline"}
            </Text>
          </Pressable>
          <Pressable
            onPress={() => void shareContent({ title: post.title.rendered, message: post.title.rendered, url: post.link || undefined })}
            style={{ paddingHorizontal: 12, paddingVertical: 7, borderRadius: 10, borderWidth: 1, borderColor: borderCol, backgroundColor: tokens.card }}
          >
            <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.text }}>Share</Text>
          </Pressable>
          <Pressable
            onPress={() => router.push({ pathname: "/report-content", params: { targetId: String(post.id), targetType: "post" } } as never)}
            style={{ paddingHorizontal: 12, paddingVertical: 7, borderRadius: 10, borderWidth: 1, borderColor: borderCol, backgroundColor: tokens.card }}
          >
            <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.muted }}>Report Content</Text>
          </Pressable>
        </View>%s%s

        <GutenbergRenderer accentHex={tokens.accent} dark={tokens.isDark} nodes={nodes} />

        {/* Related Posts (exclude current post ID) */}
        {related.length > 0 && (
          <View style={{ gap: 8, marginTop: 12 }}>
            <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>Related Articles</Text>
            {related.map((rp) => (
              <Pressable
                key={rp.id}
                onPress={() => router.push(("/post/" + rp.id) as never)}
                style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 4 }}
              >
                <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>{rp.title.rendered}</Text>
                <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={2}>{rp.excerpt.rendered}</Text>
              </Pressable>
))}
          </View>
)}

        {/* Threaded Comments */}
        <View style={{ gap: 10, marginTop: 12 }}>
          <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>
            Comments ({comments.filter((c) => !blockedAuthors.includes(c.author_name)).length})
          </Text>
          {comments
.filter((c) => !blockedAuthors.includes(c.author_name))
.map((c) => (
            <View key={c.id} style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 6 }}>
              <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
                <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>{c.author_name}</Text>
                <Text style={{ fontSize: 11.5, color: tokens.muted }}>{c.date ? c.date.slice(0, 10): ""}</Text>
              </View>
              <Text style={{ fontSize: 13.5, color: tokens.text, lineHeight: 20 }}>{c.content.rendered}</Text>
              <View style={{ flexDirection: "row", gap: 14 }}>
                <Pressable onPress={() => setReplyToId(c.id)}>
                  <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.accent }}>Reply</Text>
                </Pressable>
                <Pressable onPress={() => router.push({ pathname: "/report-content", params: { targetId: String(c.id), targetType: "comment", authorName: c.author_name } } as never)}>
                  <Text style={{ fontSize: 12, color: tokens.muted }}>Report</Text>
                </Pressable>
                <Pressable
                  onPress={() => {
                    void blockAuthorName(c.author_name).then((next) => setBlockedAuthors(next));
                  }}
                >
                  <Text style={{ fontSize: 12, color: tokens.muted }}>Hide Author</Text>
                </Pressable>
              </View>
              {(repliesMap[c.id] || [])
.filter((rep) => !blockedAuthors.includes(rep.author_name))
.map((rep) => (
                <View key={rep.id} style={{ marginLeft: 14, borderLeftWidth: 2, borderLeftColor: borderCol, paddingLeft: 10, paddingTop: 4, gap: 2 }}>
                  <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.text }}>{rep.author_name}</Text>
                  <Text style={{ fontSize: 13, color: tokens.muted }}>{rep.content.rendered}</Text>
                </View>
))}
            </View>
))}

          {/* Comment Composer */}
          <View style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 8 }}>
            <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
              <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>
                {replyToId > 0 ? "Replying to comment #" + replyToId: "Leave a Comment"}
              </Text>
              {replyToId > 0 && (
                <Pressable onPress={() => setReplyToId(0)}>
                  <Text style={{ fontSize: 12, color: "#DC2626" }}>Cancel Reply</Text>
                </Pressable>
)}
            </View>
            {!isLoggedIn && (
              <View style={{ flexDirection: "row", gap: 8 }}>
                <TextInput
                  value={guestName}
                  onChangeText={setGuestName}
                  placeholder="Name"
                  placeholderTextColor={tokens.muted}
                  style={{ flex: 1, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10, fontSize: 13 }}
                />
                <TextInput
                  value={guestEmail}
                  onChangeText={setGuestEmail}
                  placeholder="Email"
                  placeholderTextColor={tokens.muted}
                  keyboardType="email-address"
                  autoCapitalize="none"
                  style={{ flex: 1, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10, fontSize: 13 }}
                />
              </View>
)}
            <TextInput
              value={commentBody}
              onChangeText={setCommentBody}
              placeholder="Write your comment..."
              placeholderTextColor={tokens.muted}
              multiline
              style={{ color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10, minHeight: 72, fontSize: 13.5 }}
            />
            {commentFeedback !== "" && <Text style={{ fontSize: 12.5, color: tokens.muted }}>{commentFeedback}</Text>}
            <Pressable
              disabled={submittingComment || !commentBody.trim()}
              onPress={() => void handleSubmitComment()}
              style={{ backgroundColor: tokens.accent, paddingVertical: 11, borderRadius: 10, borderCurve: "continuous", alignItems: "center" }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 13.5 }}>
                {submittingComment ? "Posting...": "Post Comment"}
              </Text>
            </Pressable>
          </View>
        </View>
      </View>
    </ScrollView>
);
}
`, ttsImport, audioImport, audioHook, ttsJSX, audioJSX)
}

// buildAccountLoginRouteTSX emits src/app/account/login.tsx.
func buildAccountLoginRouteTSX() string {
	return `import React, { useState } from "react";
import { Pressable, ScrollView, Text, TextInput, View } from "react-native";
import { useRouter } from "expo-router";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";

export default function AccountLoginRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { login } = useStore();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  const handleSubmit = async () => {
    if (!username.trim() || !password) return;
    setBusy(true);
    setError("");
    try {
      await login(username, password);
      router.replace("/(tabs)/profile" as never);
    } catch (err) {
      setError(err instanceof Error ? err.message: "Invalid credentials.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ padding: 20, gap: 14 }}>
      <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text }}>Sign In</Text>
      <Text style={{ fontSize: 13.5, color: tokens.muted }}>
        Your guest cart is preserved automatically when you sign in.
      </Text>
      <TextInput
        value={username}
        onChangeText={setUsername}
        placeholder="Email or username"
        placeholderTextColor={tokens.muted}
        autoCapitalize="none"
        style={{ backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 13 }}
      />
      <TextInput
        value={password}
        onChangeText={setPassword}
        placeholder="Password"
        placeholderTextColor={tokens.muted}
        secureTextEntry
        style={{ backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 13 }}
      />
      {error !== "" && <Text style={{ color: "#DC2626", fontSize: 13 }}>{error}</Text>}
      <Pressable
        disabled={busy || !username.trim() || !password}
        onPress={() => void handleSubmit()}
        style={{ backgroundColor: tokens.accent, paddingVertical: 13, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
      >
        <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14.5 }}>{busy ? "Signing In...": "Sign In"}</Text>
      </Pressable>
      <View style={{ flexDirection: "row", justifyContent: "space-between", paddingTop: 6 }}>
        <Pressable onPress={() => router.push("/account/forgot-password" as never)}>
          <Text style={{ color: tokens.accent, fontWeight: "600", fontSize: 13 }}>Forgot Password?</Text>
        </Pressable>
        <Pressable onPress={() => router.push("/account/register" as never)}>
          <Text style={{ color: tokens.accent, fontWeight: "600", fontSize: 13 }}>Create Account</Text>
        </Pressable>
      </View>
    </ScrollView>
);
}
`
}

// buildAccountRegisterRouteTSX emits src/app/account/register.tsx.
func buildAccountRegisterRouteTSX() string {
	return `import React, { useState } from "react";
import { Pressable, ScrollView, Text, TextInput } from "react-native";
import { useRouter } from "expo-router";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";

export default function AccountRegisterRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { register } = useStore();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  const handleSubmit = async () => {
    if (!email.trim() || password.length < 8) {
      setError("Enter a valid email and a password of at least 8 characters.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      await register(email, password, name);
      router.replace("/(tabs)/profile" as never);
    } catch (err) {
      setError(err instanceof Error ? err.message: "Registration failed.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ padding: 20, gap: 14 }}>
      <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text }}>Create Account</Text>
      <TextInput
        value={name}
        onChangeText={setName}
        placeholder="Full name"
        placeholderTextColor={tokens.muted}
        style={{ backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 13 }}
      />
      <TextInput
        value={email}
        onChangeText={setEmail}
        placeholder="Email address"
        placeholderTextColor={tokens.muted}
        keyboardType="email-address"
        autoCapitalize="none"
        style={{ backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 13 }}
      />
      <TextInput
        value={password}
        onChangeText={setPassword}
        placeholder="Password (min 8 characters)"
        placeholderTextColor={tokens.muted}
        secureTextEntry
        style={{ backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 13 }}
      />
      {error !== "" && <Text style={{ color: "#DC2626", fontSize: 13 }}>{error}</Text>}
      <Pressable
        disabled={busy}
        onPress={() => void handleSubmit()}
        style={{ backgroundColor: tokens.accent, paddingVertical: 13, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
      >
        <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14.5 }}>{busy ? "Creating...": "Create Account"}</Text>
      </Pressable>
    </ScrollView>
);
}
`
}

// buildAccountForgotPasswordRouteTSX emits src/app/account/forgot-password.tsx.
func buildAccountForgotPasswordRouteTSX() string {
	return `import React, { useState } from "react";
import { Pressable, ScrollView, Text, TextInput } from "react-native";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { forgotPassword } from "../../core/api/storeApi";

export default function AccountForgotPasswordRoute() {
  const tokens = useThemeTokens();
  const [login, setLogin] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  const handleSubmit = async () => {
    if (!login.trim() || busy) return;
    setBusy(true);
    setMessage("");
    try {
      const res = await forgotPassword(login);
      setMessage(res.message || "If an account matches that email, reset instructions have been sent.");
    } catch (err) {
      setMessage(err instanceof Error ? err.message: "Could not process reset request.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ padding: 20, gap: 14 }}>
      <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text }}>Reset Password</Text>
      <Text style={{ fontSize: 13.5, color: tokens.muted }}>
        Enter your account email or username to receive password reset instructions.
      </Text>
      <TextInput
        value={login}
        onChangeText={setLogin}
        placeholder="Email or username"
        placeholderTextColor={tokens.muted}
        autoCapitalize="none"
        style={{ backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 13 }}
      />
      <Pressable
        disabled={busy || !login.trim()}
        onPress={() => void handleSubmit()}
        style={{ backgroundColor: tokens.accent, paddingVertical: 13, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
      >
        <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>{busy ? "Sending...": "Send Reset Link"}</Text>
      </Pressable>
      {message !== "" && <Text style={{ fontSize: 13, color: tokens.text, lineHeight: 20 }}>{message}</Text>}
    </ScrollView>
);
}
`
}

// buildAccountOrdersRouteTSX emits src/app/account/orders.tsx (status filter tabs + pagination).
func buildAccountOrdersRouteTSX() string {
	return `import React, { useCallback, useEffect, useState } from "react";
import { ActivityIndicator, FlatList, Pressable, RefreshControl, ScrollView, Text, View } from "react-native";
import { useRouter } from "expo-router";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { OrderSummary, fetchAccountOrders } from "../../core/api/storeApi";
import { formatDecimalPrice } from "../../core/utils/html";

const STATUS_TABS = [
  { id: "any", label: "All" },
  { id: "pending", label: "Pending" },
  { id: "processing", label: "Processing" },
  { id: "completed", label: "Completed" },
  { id: "cancelled", label: "Cancelled" },
];

export default function AccountOrdersRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const [status, setStatus] = useState("any");
  const [orders, setOrders] = useState<OrderSummary[]>([]);
  const [page, setPage] = useState(1);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState("");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  const load = useCallback(async (pageNum: number, reset: boolean) => {
    if (reset) setLoading(true);
    setError("");
    try {
      const res = await fetchAccountOrders(pageNum, status, 10);
      setOrders((prev) => (reset ? res.items: [...prev,...res.items]));
      setPage(res.page);
      setHasMore(res.hasMore);
    } catch (err) {
      setError(err instanceof Error ? err.message: "Could not load orders.");
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  }, [status]);

  useEffect(() => {
    void load(1, true);
  }, [load]);

  return (
    <FlatList
      style={{ flex: 1, backgroundColor: tokens.bg }}
      contentContainerStyle={{ padding: 16, gap: 10 }}
      data={orders}
      keyExtractor={(o) => String(o.id)}
      onEndReachedThreshold={0.4}
      onEndReached={() => {
        if (hasMore && !loading) void load(page + 1, false);
      }}
      refreshControl={
        <RefreshControl
          refreshing={refreshing}
          onRefresh={() => {
            setRefreshing(true);
            void load(1, true);
          }}
        />
      }
      ListHeaderComponent={
        <View style={{ gap: 10, marginBottom: 6 }}>
          <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
            {STATUS_TABS.map((tab) => (
              <Pressable
                key={tab.id}
                onPress={() => setStatus(tab.id)}
                style={{
                  paddingHorizontal: 13,
                  paddingVertical: 7,
                  borderRadius: 999,
                  backgroundColor: status === tab.id ? tokens.accent: tokens.card,
                  borderWidth: 1,
                  borderColor: status === tab.id ? tokens.accent: borderCol,
                }}
              >
                <Text style={{ fontSize: 12.5, fontWeight: "600", color: status === tab.id ? "#FFFFFF": tokens.text }}>
                  {tab.label}
                </Text>
              </Pressable>
))}
          </ScrollView>
          {error !== "" && <Text style={{ color: "#DC2626", fontSize: 13 }}>{error}</Text>}
        </View>
      }
      renderItem={({ item }) => (
        <Pressable
          onPress={() => router.push(("/account/order/" + item.id) as never)}
          style={{ backgroundColor: tokens.card, borderRadius: 14, borderCurve: "continuous", borderWidth: 1, borderColor: borderCol, padding: 14, gap: 6 }}
        >
          <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
            <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>Order #{item.order_number}</Text>
            <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.accent }}>{item.status_label}</Text>
          </View>
          <Text style={{ fontSize: 13, color: tokens.muted }} numberOfLines={1}>
            {item.first_item_name || item.item_count + " item(s)"}
          </Text>
          <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
            <Text style={{ fontSize: 12, color: tokens.muted }}>{item.date_created ? item.date_created.slice(0, 10): ""}</Text>
            <Text style={{ fontSize: 14, fontWeight: "800", color: tokens.text, fontVariant: ["tabular-nums"] }}>
              {formatDecimalPrice(item.total, item.currency_symbol)}
            </Text>
          </View>
        </Pressable>
)}
      ListEmptyComponent={
        loading ? (
          <ActivityIndicator color={tokens.accent} style={{ padding: 24 }} />
): (
          <Text style={{ color: tokens.muted, textAlign: "center", padding: 24 }}>No orders found.</Text>
)
      }
    />
);
}
`
}

// buildAccountOrderDetailRouteTSX emits src/app/account/order/[id].tsx:
// Items, addresses, totals, customer notes, Cancel Order (pending/on-hold), and bug-free 1-Tap Re-Order!
func buildAccountOrderDetailRouteTSX() string {
	return `import React, { useEffect, useState } from "react";
import { ActivityIndicator, Pressable, ScrollView, Text, View } from "react-native";
import { useLocalSearchParams, useRouter } from "expo-router";
import * as WebBrowser from "expo-web-browser";
import { useThemeTokens } from "../../../hooks/useThemeTokens";
import { useStore } from "../../../core/state/StoreContext";
import { OrderDetail, cancelAccountOrder, fetchAccountOrderDetail } from "../../../core/api/storeApi";
import { formatDecimalPrice } from "../../../core/utils/html";

export default function AccountOrderDetailRoute() {
  const router = useRouter();
  const { id } = useLocalSearchParams<{ id: string }>();
  const orderId = parseInt(id || "0", 10) || 0;
  const tokens = useThemeTokens();
  const { addToCart } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  const [order, setOrder] = useState<OrderDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [feedback, setFeedback] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    if (orderId <= 0) {
      setLoading(false);
      return;
    }
    void fetchAccountOrderDetail(orderId)
.then((d) => {
        if (active) setOrder(d);
      })
.catch((err) => {
        if (active) setError(err instanceof Error ? err.message: "Could not load order.");
      })
.finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [orderId]);

  const handleCancel = async () => {
    if (!order || busy) return;
    setBusy(true);
    setFeedback("");
    try {
      const res = await cancelAccountOrder(order.id);
      setOrder({...order, status: res.status, status_label: "Cancelled", can_cancel: false });
      setFeedback("Order cancelled.");
    } catch (err) {
      setFeedback(err instanceof Error ? err.message: "Could not cancel order.");
    } finally {
      setBusy(false);
    }
  };

  // Bug-free 1-Tap Re-Order: creates a fresh per-item variation array on each iteration so attributes never leak.
  const handleReorder = async () => {
    if (!order || busy) return;
    setBusy(true);
    setFeedback("");
    try {
      for (const item of order.items) {
        const targetId = item.variation_id > 0 ? item.variation_id: item.product_id;
        const freshVariation = (item.meta_data || [])
.filter((m) => m.key && !m.key.startsWith("_"))
.map((m) => ({ attribute: m.key, value: m.value }));
        await addToCart(targetId, item.quantity, freshVariation.length > 0 ? freshVariation: undefined);
      }
      router.push("/(tabs)/cart" as never);
    } catch (err) {
      setFeedback(err instanceof Error ? err.message: "Some items could not be re-added.");
    } finally {
      setBusy(false);
    }
  };

  if (loading) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", alignItems: "center" }}>
        <ActivityIndicator size="large" color={tokens.accent} />
      </View>
);
  }

  if (error || !order) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, padding: 24 }}>
        <Text style={{ color: "#DC2626", fontSize: 14 }}>{error || "Order not found."}</Text>
      </View>
);
  }

  const sym = order.currency_symbol || "$";
  const statusNorm = (order.status || "").toLowerCase();
  const isTerminalCancel = statusNorm === "cancelled" || statusNorm === "refunded" || statusNorm === "failed";
  const trackingStep =
    statusNorm === "completed" || statusNorm === "delivered"
      ? 3
: statusNorm.includes("ship") || statusNorm.includes("transit") || statusNorm.includes("delivery")
        ? 2
: statusNorm === "processing"
          ? 1
: 0;
  const trackingSteps = ["Placed", "Processing", "Shipped", "Delivered"];

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ padding: 18, gap: 14 }}>
      <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 4 }}>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ fontSize: 17, fontWeight: "800", color: tokens.text }}>Order #{order.order_number}</Text>
          <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.accent }}>{order.status_label}</Text>
        </View>
        <Text style={{ fontSize: 12.5, color: tokens.muted }}>Placed: {order.date_created ? order.date_created.slice(0, 10): ""}</Text>
        {order.payment_method_title !== "" && (
          <Text style={{ fontSize: 12.5, color: tokens.muted }}>Payment: {order.payment_method_title}</Text>
)}
      </View>

      {/* 4-Step Visual Order Tracking Timeline (Placed -> Processing -> Shipped -> Delivered) */}
      <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 10 }}>
        <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>Order Tracking</Text>
        {isTerminalCancel ? (
          <Text style={{ fontSize: 13, fontWeight: "600", color: "#DC2626" }}>
            Order status: {order.status_label}
          </Text>
): (
          <View style={{ flexDirection: "row", alignItems: "flex-start", justifyContent: "space-between" }}>
            {trackingSteps.map((stepLabel, idx) => {
              const reached = idx <= trackingStep;
              return (
                <View key={stepLabel} style={{ flex: 1, alignItems: "center", gap: 6 }}>
                  <View style={{ flexDirection: "row", alignItems: "center", width: "100%" }}>
                    <View
                      style={{
                        flex: 1,
                        height: 2,
                        backgroundColor: idx === 0 ? "transparent": reached ? tokens.accent: borderCol,
                      }}
                    />
                    <View
                      style={{
                        width: 24,
                        height: 24,
                        borderRadius: 999,
                        backgroundColor: reached ? tokens.accent: tokens.bg,
                        borderWidth: 2,
                        borderColor: reached ? tokens.accent: borderCol,
                        alignItems: "center",
                        justifyContent: "center",
                      }}
                    >
                      <Text style={{ fontSize: 10.5, fontWeight: "800", color: reached ? "#FFFFFF": tokens.muted }}>
                        {reached ? "✓": String(idx + 1)}
                      </Text>
                    </View>
                    <View
                      style={{
                        flex: 1,
                        height: 2,
                        backgroundColor: idx === trackingSteps.length - 1 ? "transparent": idx < trackingStep ? tokens.accent: borderCol,
                      }}
                    />
                  </View>
                  <Text
                    style={{
                      fontSize: 11,
                      fontWeight: reached ? "700": "500",
                      color: reached ? tokens.text: tokens.muted,
                      textAlign: "center",
                    }}
                  >
                    {stepLabel}
                  </Text>
                </View>
);
            })}
          </View>
)}
      </View>

      <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 10 }}>
        <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>Items ({order.items.length})</Text>
        {order.items.map((item) => (
          <View key={item.id} style={{ flexDirection: "row", justifyContent: "space-between", gap: 10 }}>
            <View style={{ flex: 1 }}>
              <Text style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>
                {item.name} x {item.quantity}
              </Text>
              {item.meta_data.length > 0 && (
                <Text style={{ fontSize: 11.5, color: tokens.muted }}>
                  {item.meta_data.map((m) => m.label + ": " + m.value).join(" · ")}
                </Text>
)}
            </View>
            <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text, fontVariant: ["tabular-nums"] }}>
              {formatDecimalPrice(item.total, sym)}
            </Text>
          </View>
))}
      </View>

      <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 5 }}>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted }}>Subtotal</Text>
          <Text style={{ color: tokens.text, fontVariant: ["tabular-nums"] }}>{formatDecimalPrice(order.subtotal, sym)}</Text>
        </View>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted }}>Discount</Text>
          <Text style={{ color: "#059669", fontVariant: ["tabular-nums"] }}>-{formatDecimalPrice(order.discount_total, sym)}</Text>
        </View>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted }}>Shipping</Text>
          <Text style={{ color: tokens.text, fontVariant: ["tabular-nums"] }}>{formatDecimalPrice(order.shipping_total, sym)}</Text>
        </View>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted }}>Tax</Text>
          <Text style={{ color: tokens.text, fontVariant: ["tabular-nums"] }}>{formatDecimalPrice(order.total_tax, sym)}</Text>
        </View>
        <View style={{ flexDirection: "row", justifyContent: "space-between", paddingTop: 6, borderTopWidth: 1, borderTopColor: borderCol }}>
          <Text style={{ fontWeight: "800", color: tokens.text }}>Total</Text>
          <Text style={{ fontWeight: "800", color: tokens.text, fontVariant: ["tabular-nums"] }}>{formatDecimalPrice(order.total, sym)}</Text>
        </View>
      </View>

      <View style={{ flexDirection: "row", gap: 10 }}>
        <View style={{ flex: 1, backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 2 }}>
          <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.muted }}>BILLING</Text>
          <Text style={{ fontSize: 12.5, color: tokens.text }}>{(order.billing.first_name || "") + " " + (order.billing.last_name || "")}</Text>
          <Text style={{ fontSize: 12, color: tokens.muted }}>{order.billing.address_1 || ""}</Text>
          <Text style={{ fontSize: 12, color: tokens.muted }}>{(order.billing.city || "") + " " + (order.billing.postcode || "")}</Text>
        </View>
        <View style={{ flex: 1, backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 2 }}>
          <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.muted }}>SHIPPING</Text>
          <Text style={{ fontSize: 12.5, color: tokens.text }}>{(order.shipping.first_name || "") + " " + (order.shipping.last_name || "")}</Text>
          <Text style={{ fontSize: 12, color: tokens.muted }}>{order.shipping.address_1 || ""}</Text>
          <Text style={{ fontSize: 12, color: tokens.muted }}>{(order.shipping.city || "") + " " + (order.shipping.postcode || "")}</Text>
        </View>
      </View>

      {order.customer_notes.length > 0 && (
        <View style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 6 }}>
          <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>Order Updates</Text>
          {order.customer_notes.map((n) => (
            <Text key={n.id} style={{ fontSize: 12.5, color: tokens.muted }}>• {n.content}</Text>
))}
        </View>
)}

      {feedback !== "" && <Text style={{ fontSize: 13, color: tokens.text }}>{feedback}</Text>}

      <View style={{ gap: 10 }}>
        <Pressable
          disabled={busy}
          onPress={() => void handleReorder()}
          style={{ backgroundColor: tokens.accent, paddingVertical: 13, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
        >
          <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>{busy ? "Working...": "1-Tap Re-Order"}</Text>
        </Pressable>
        {order.payment_url !== "" && (
          <Pressable
            onPress={() => void WebBrowser.openBrowserAsync(order.payment_url)}
            style={{ backgroundColor: "#059669", paddingVertical: 12, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
          >
            <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>Pay Order Now</Text>
          </Pressable>
)}
        {order.can_cancel && (
          <Pressable
            disabled={busy}
            onPress={() => void handleCancel()}
            style={{ borderWidth: 1, borderColor: "#DC2626", paddingVertical: 12, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
          >
            <Text style={{ color: "#DC2626", fontWeight: "700" }}>Cancel Order</Text>
          </Pressable>
)}
      </View>
    </ScrollView>
);
}
`
}

// buildAccountAddressesRouteTSX emits src/app/account/addresses.tsx (Billing & Shipping synced via PUT /account/profile).
func buildAccountAddressesRouteTSX() string {
	return `import React, { useEffect, useState } from "react";
import { Pressable, ScrollView, Text, TextInput, View } from "react-native";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";
import type { CustomerAddress } from "../../core/api/storeApi";

const EMPTY_ADDR: CustomerAddress = {
  first_name: "",
  last_name: "",
  company: "",
  address_1: "",
  address_2: "",
  city: "",
  state: "",
  postcode: "",
  country: "",
  phone: "",
  email: "",
};

export default function AccountAddressesRoute() {
  const tokens = useThemeTokens();
  const { profile, refreshProfile, saveProfile } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  const [displayName, setDisplayName] = useState("");
  const [billing, setBilling] = useState<CustomerAddress>(EMPTY_ADDR);
  const [shipping, setShipping] = useState<CustomerAddress>(EMPTY_ADDR);
  const [saving, setSaving] = useState(false);
  const [status, setStatus] = useState("");

  useEffect(() => {
    void refreshProfile();
  }, [refreshProfile]);

  useEffect(() => {
    if (!profile) return;
    setDisplayName(profile.display_name || "");
    setBilling({...EMPTY_ADDR,...profile.billing });
    setShipping({...EMPTY_ADDR,...profile.shipping });
  }, [profile]);

  const handleSave = async () => {
    setSaving(true);
    setStatus("");
    try {
      await saveProfile({ display_name: displayName, billing, shipping });
      setStatus("Profile and addresses saved.");
    } catch (err) {
      setStatus(err instanceof Error ? err.message: "Could not save addresses.");
    } finally {
      setSaving(false);
    }
  };

  const renderFields = (
    title: string,
    addr: CustomerAddress,
    setAddr: React.Dispatch<React.SetStateAction<CustomerAddress>>,
    includeEmail: boolean
) => (
    <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 10 }}>
      <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>{title}</Text>
      {(
        [
          ["first_name", "First Name"],
          ["last_name", "Last Name"],
          ["address_1", "Street Address"],
          ["city", "City"],
          ["state", "State / Region"],
          ["postcode", "Postal Code"],
          ["country", "Country Code (e.g. US)"],
          ["phone", "Phone"],
...(includeEmail ? ([["email", "Billing Email"]] as Array<[keyof CustomerAddress, string]>): []),
        ] as Array<[keyof CustomerAddress, string]>
).map(([key, label]) => (
        <TextInput
          key={key}
          value={addr[key] || ""}
          onChangeText={(v) => setAddr((prev) => ({...prev, [key]: v }))}
          placeholder={label}
          placeholderTextColor={tokens.muted}
          style={{ color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 11, fontSize: 13.5 }}
        />
))}
    </View>
);

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ padding: 18, gap: 14, paddingBottom: 36 }}>
      <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 8 }}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>Display Name</Text>
        <TextInput
          value={displayName}
          onChangeText={setDisplayName}
          placeholder="Display name"
          placeholderTextColor={tokens.muted}
          style={{ color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 11, fontSize: 13.5 }}
        />
      </View>

      {renderFields("Billing Address", billing, setBilling, true)}
      {renderFields("Shipping Address", shipping, setShipping, false)}

      {status !== "" && <Text style={{ fontSize: 13, color: tokens.text }}>{status}</Text>}
      <Pressable
        disabled={saving}
        onPress={() => void handleSave()}
        style={{ backgroundColor: tokens.accent, paddingVertical: 14, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
      >
        <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14.5 }}>{saving ? "Saving...": "Save Profile & Addresses"}</Text>
      </Pressable>
    </ScrollView>
);
}
`
}

// buildAccountDownloadsRouteTSX emits src/app/account/downloads.tsx.
func buildAccountDownloadsRouteTSX() string {
	return `import React, { useEffect, useState } from "react";
import { ActivityIndicator, Pressable, ScrollView, Text, View } from "react-native";
import * as WebBrowser from "expo-web-browser";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { CustomerDownload, fetchAccountDownloads } from "../../core/api/storeApi";

export default function AccountDownloadsRoute() {
  const tokens = useThemeTokens();
  const [downloads, setDownloads] = useState<CustomerDownload[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    void fetchAccountDownloads()
.then((list) => {
        if (active) setDownloads(list);
      })
.catch((err) => {
        if (active) setError(err instanceof Error ? err.message: "Could not load downloads.");
      })
.finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, []);

  if (loading) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", alignItems: "center" }}>
        <ActivityIndicator size="large" color={tokens.accent} />
      </View>
);
  }

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ padding: 18, gap: 10 }}>
      {error !== "" && <Text style={{ color: "#DC2626", fontSize: 13 }}>{error}</Text>}
      {downloads.length === 0 ? (
        <Text style={{ color: tokens.muted, textAlign: "center", padding: 24 }}>No digital downloads available yet.</Text>
): (
        downloads.map((dl, idx) => (
          <View key={dl.download_id + "-" + idx} style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 6 }}>
            <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>{dl.download_name || dl.product_name}</Text>
            <Text style={{ fontSize: 12.5, color: tokens.muted }}>{dl.product_name}</Text>
            <Text style={{ fontSize: 12, color: tokens.muted }}>
              Remaining: {dl.downloads_remaining || "Unlimited"} {dl.access_expires ? "· Expires " + dl.access_expires.slice(0, 10): ""}
            </Text>
            <Pressable
              onPress={() => {
                if (dl.download_url.startsWith("http")) void WebBrowser.openBrowserAsync(dl.download_url);
              }}
              style={{ alignSelf: "flex-start", backgroundColor: tokens.accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 10, marginTop: 4 }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12.5 }}>Download File</Text>
            </Pressable>
          </View>
))
)}
    </ScrollView>
);
}
`
}

// buildAccountWishlistRouteTSX emits src/app/account/wishlist.tsx (Wishlist products + Offline Saved Articles).
func buildAccountWishlistRouteTSX() string {
	return `import React, { useEffect, useState } from "react";
import { Pressable, ScrollView, Text, View } from "react-native";
import { Image } from "expo-image";
import { useRouter } from "expo-router";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";
import { StoreProduct, fetchStoreProductsPage, isOfflineSource } from "../../core/api/storeApi";
import { CachedArticle, hydrateOfflineArticles, removeCachedArticle } from "../../core/storage/offlineReader";
import { formatMinorPrice } from "../../core/utils/html";

export default function AccountWishlistRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { wishlist, toggleWishlist, lang } = useStore();
  const [products, setProducts] = useState<StoreProduct[]>([]);
  const [articles, setArticles] = useState<CachedArticle[]>([]);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    void hydrateOfflineArticles().then((list) => {
      if (active) setArticles(list);
    });
    if (wishlist.length > 0 && !isOfflineSource()) {
      void fetchStoreProductsPage({ include: wishlist, perPage: 50, lang })
.then((res) => {
          if (active) setProducts(res.items);
        })
.catch(() => {});
    } else {
      setProducts([]);
    }
    return () => {
      active = false;
    };
  }, [wishlist, lang]);

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ padding: 18, gap: 16 }}>
      <View style={{ gap: 8 }}>
        <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>Wishlist ({wishlist.length})</Text>
        {products.length === 0 ? (
          <Text style={{ fontSize: 13, color: tokens.muted }}>No saved products yet.</Text>
): (
          products.map((p) => (
            <Pressable
              key={p.id}
              onPress={() => router.push(("/product/" + p.id) as never)}
              style={{ flexDirection: "row", alignItems: "center", gap: 12, backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 10 }}
            >
              {p.images?.[0]?.src ? (
                <Image source={{ uri: p.images[0].src }} recyclingKey={"wish-" + p.id} contentFit="cover" style={{ width: 54, height: 54, borderRadius: 8 }} />
): (
                <View style={{ width: 54, height: 54, borderRadius: 8, backgroundColor: borderCol }} />
)}
              <View style={{ flex: 1 }}>
                <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }} numberOfLines={1}>{p.name}</Text>
                <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                  {formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol)}
                </Text>
              </View>
              <Pressable onPress={() => toggleWishlist(p.id)}>
                <Text style={{ fontSize: 12, color: "#DC2626", fontWeight: "600" }}>Remove</Text>
              </Pressable>
            </Pressable>
))
)}
      </View>

      <View style={{ gap: 8 }}>
        <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>Offline Saved Articles ({articles.length})</Text>
        {articles.length === 0 ? (
          <Text style={{ fontSize: 13, color: tokens.muted }}>Save articles while reading to access them offline.</Text>
): (
          articles.map((a) => (
            <Pressable
              key={a.id}
              onPress={() => router.push(("/post/" + a.id) as never)}
              style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12, gap: 4 }}
            >
              <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>{a.title}</Text>
              <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={2}>{a.excerpt}</Text>
              <Pressable
                onPress={() => {
                  void removeCachedArticle(a.id).then(() => setArticles((prev) => prev.filter((x) => x.id !== a.id)));
                }}
              >
                <Text style={{ fontSize: 12, color: "#DC2626", fontWeight: "600", marginTop: 4 }}>Remove Offline Copy</Text>
              </Pressable>
            </Pressable>
))
)}
      </View>
    </ScrollView>
);
}
`
}

// buildSupportFabTSX emits src/core/components/SupportFab.tsx:
// Optional floating WhatsApp / Call / Email FAB that auto-hides on scroll down and stays invisible when unconfigured.
func buildSupportFabTSX() string {
	return `// SleekLocal Press2App — Optional Floating Support / WhatsApp FAB (0 extra deps)
import React, { useState } from "react";
import { Linking, Modal, Pressable, Text, View } from "react-native";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export interface SupportFabProps {
  hidden?: boolean;
  whatsapp?: string;
  phone?: string;
  email?: string;
}

export function SupportFab({ hidden = false, whatsapp = "", phone = "", email = "" }: SupportFabProps) {
  const tokens = useThemeTokens();
  const [sheetOpen, setSheetOpen] = useState(false);

  const cleanWa = whatsapp.replace(/[^0-9]/g, "");
  const cleanPhone = phone.trim();
  const cleanEmail = email.trim();
  if (!cleanWa && !cleanPhone && !cleanEmail) {
    return null;
  }

  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  return (
    <>
      {!hidden && (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Open support options"
          onPress={() => setSheetOpen(true)}
          style={{
            position: "absolute",
            right: 16,
            bottom: 24,
            height: 48,
            paddingHorizontal: 16,
            borderRadius: 999,
            backgroundColor: "#16A34A",
            justifyContent: "center",
            alignItems: "center",
            shadowColor: "#000000",
            shadowOpacity: 0.24,
            shadowRadius: 10,
            shadowOffset: { width: 0, height: 4 },
            elevation: 6,
          }}
        >
          <Text style={{ color: "#FFFFFF", fontSize: 13.5, fontWeight: "800" }}>Help</Text>
        </Pressable>
)}

      <Modal visible={sheetOpen} transparent animationType="slide" onRequestClose={() => setSheetOpen(false)}>
        <Pressable
          onPress={() => setSheetOpen(false)}
          style={{ flex: 1, backgroundColor: "rgba(0,0,0,0.48)", justifyContent: "flex-end", padding: 16 }}
        >
          <Pressable
            onPress={(e) => e.stopPropagation()}
            style={{
              backgroundColor: tokens.card,
              borderRadius: 18,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 18,
              gap: 10,
            }}
          >
            <Text style={{ fontSize: 16, fontWeight: "800", color: tokens.text }}>Contact Support</Text>
            {cleanWa !== "" && (
              <Pressable
                onPress={() => {
                  setSheetOpen(false);
                  void Linking.openURL("https://wa.me/" + cleanWa);
                }}
                style={{ backgroundColor: "#16A34A", paddingVertical: 12, borderRadius: 12, alignItems: "center" }}
              >
                <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14 }}>Chat on WhatsApp</Text>
              </Pressable>
)}
            {cleanPhone !== "" && (
              <Pressable
                onPress={() => {
                  setSheetOpen(false);
                  void Linking.openURL("tel:" + cleanPhone);
                }}
                style={{ backgroundColor: tokens.accent, paddingVertical: 12, borderRadius: 12, alignItems: "center" }}
              >
                <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14 }}>Call {cleanPhone}</Text>
              </Pressable>
)}
            {cleanEmail !== "" && (
              <Pressable
                onPress={() => {
                  setSheetOpen(false);
                  void Linking.openURL("mailto:" + cleanEmail);
                }}
                style={{ borderWidth: 1, borderColor: borderCol, paddingVertical: 12, borderRadius: 12, alignItems: "center" }}
              >
                <Text style={{ color: tokens.text, fontWeight: "700", fontSize: 14 }}>Email {cleanEmail}</Text>
              </Pressable>
)}
            <Pressable onPress={() => setSheetOpen(false)} style={{ paddingVertical: 8, alignItems: "center" }}>
              <Text style={{ color: tokens.muted, fontWeight: "600", fontSize: 13 }}>Close</Text>
            </Pressable>
          </Pressable>
        </Pressable>
      </Modal>
    </>
);
}
`
}

// buildBiometricLockGateTSX emits src/core/components/BiometricLockGate.tsx (ONLY when EnableBiometric=true).
func buildBiometricLockGateTSX() string {
	return `// SleekLocal Press2App — Biometric Lock Gate (expo-local-authentication)
import React, { useCallback, useEffect, useState } from "react";
import { ActivityIndicator, Platform, Pressable, Text, View } from "react-native";
import * as LocalAuthentication from "expo-local-authentication";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function BiometricLockGate({ children }: { children: React.ReactNode }) {
  const tokens = useThemeTokens();
  const [checking, setChecking] = useState(Platform.OS !== "web");
  const [unlocked, setUnlocked] = useState(Platform.OS === "web");
  const [statusMsg, setStatusMsg] = useState("");

  const promptUnlock = useCallback(async () => {
    if (Platform.OS === "web") {
      setUnlocked(true);
      setChecking(false);
      return;
    }
    setChecking(true);
    setStatusMsg("");
    try {
      const hasHardware = await LocalAuthentication.hasHardwareAsync();
      const isEnrolled = await LocalAuthentication.isEnrolledAsync();
      if (!hasHardware || !isEnrolled) {
        setUnlocked(true);
        return;
      }
      const res = await LocalAuthentication.authenticateAsync({
        promptMessage: "Unlock your account",
        fallbackLabel: "Use Device Passcode",
        cancelLabel: "Cancel",
      });
      if (res.success) {
        setUnlocked(true);
      } else {
        setStatusMsg("Authentication was cancelled. Tap below to try again.");
      }
    } catch {
      setUnlocked(true);
    } finally {
      setChecking(false);
    }
  }, []);

  useEffect(() => {
    void promptUnlock();
  }, [promptUnlock]);

  if (unlocked) {
    return <>{children}</>;
  }

  return (
    <View style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", alignItems: "center", padding: 24, gap: 14 }}>
      <Text style={{ fontSize: 20, fontWeight: "800", color: tokens.text }}>App Locked</Text>
      <Text style={{ fontSize: 13.5, color: tokens.muted, textAlign: "center", maxWidth: 320 }}>
        Verify with Face ID, Fingerprint, or your device passcode to continue.
      </Text>
      {checking ? (
        <ActivityIndicator size="large" color={tokens.accent} />
): (
        <Pressable
          onPress={() => void promptUnlock()}
          style={{ backgroundColor: tokens.accent, paddingHorizontal: 22, paddingVertical: 13, borderRadius: 12, borderCurve: "continuous" }}
        >
          <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14.5 }}>Unlock Now</Text>
        </Pressable>
)}
      {statusMsg !== "" && <Text style={{ fontSize: 12.5, color: tokens.muted, textAlign: "center" }}>{statusMsg}</Text>}
    </View>
);
}
`
}

// buildBarcodeScannerModalTSX emits src/core/components/BarcodeScannerModal.tsx (ONLY when EnableBarcode=true).
// Gates OS camera permission behind PermissionDisclosureModal (Google Play Prominent Disclosure).
func buildBarcodeScannerModalTSX() string {
	return `// SleekLocal Press2App — Live Camera SKU / Barcode Scanner Modal (expo-camera SDK 58)
import React, { useEffect, useRef, useState } from "react";
import { Modal, Pressable, Text, View } from "react-native";
import { BarcodeScanningResult, CameraView, useCameraPermissions } from "expo-camera";
import { PermissionDisclosureModal } from "../compliance/PermissionDisclosureModal";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export interface BarcodeScannerModalProps {
  visible: boolean;
  accentHex: string;
  onClose: () => void;
  onScanned: (code: string) => void;
}

export function BarcodeScannerModal({ visible, accentHex, onClose, onScanned }: BarcodeScannerModalProps) {
  const tokens = useThemeTokens();
  const [permission, requestPermission] = useCameraPermissions();
  const [showDisclosure, setShowDisclosure] = useState(false);
  const handledRef = useRef(false);

  useEffect(() => {
    if (visible) {
      handledRef.current = false;
    } else {
      setShowDisclosure(false);
    }
  }, [visible]);

  const handleBarcode = (result: BarcodeScanningResult) => {
    if (handledRef.current) return;
    const data = (result.data || "").trim();
    if (!data) return;
    handledRef.current = true;
    onScanned(data);
  };

  return (
    <Modal visible={visible} animationType="slide" onRequestClose={onClose}>
      <View style={{ flex: 1, backgroundColor: "#08090C" }}>
        <View style={{ paddingTop: 52, paddingHorizontal: 18, paddingBottom: 14, flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
          <Text style={{ color: "#FFFFFF", fontSize: 17, fontWeight: "800" }}>Scan Product Barcode</Text>
          <Pressable onPress={onClose} style={{ paddingHorizontal: 12, paddingVertical: 6, borderRadius: 999, backgroundColor: "rgba(255,255,255,0.14)" }}>
            <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12.5 }}>Close</Text>
          </Pressable>
        </View>

        {!permission || !permission.granted ? (
          <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 14 }}>
            <Text style={{ color: "#FFFFFF", fontSize: 17, fontWeight: "700", textAlign: "center" }}>
              Camera Access Needed
            </Text>
            <Text style={{ color: "#9CA3AF", fontSize: 13.5, textAlign: "center", maxWidth: 320 }}>
              Allow camera access to scan product barcodes and look up matching WooCommerce SKUs instantly.
            </Text>
            <Pressable
              onPress={() => setShowDisclosure(true)}
              style={{ backgroundColor: accentHex || tokens.accent, paddingHorizontal: 20, paddingVertical: 12, borderRadius: 12 }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14 }}>Allow Camera</Text>
            </Pressable>
          </View>
): (
          <View style={{ flex: 1, overflow: "hidden" }}>
            <CameraView
              style={{ flex: 1 }}
              facing="back"
              barcodeScannerSettings={{
                barcodeTypes: ["ean13", "ean8", "upc_a", "upc_e", "code128", "code39", "qr"],
              }}
              onBarcodeScanned={handleBarcode}
            />
            <View style={{ position: "absolute", bottom: 36, left: 24, right: 24, alignItems: "center" }}>
              <View style={{ backgroundColor: "rgba(8,9,12,0.78)", paddingHorizontal: 16, paddingVertical: 10, borderRadius: 999 }}>
                <Text style={{ color: "#FFFFFF", fontSize: 13, fontWeight: "600" }}>
                  Point camera at any product barcode or SKU
                </Text>
              </View>
            </View>
          </View>
)}

        <PermissionDisclosureModal
          visible={showDisclosure}
          kind="camera"
          accentHex={accentHex || tokens.accent}
          onDecline={() => setShowDisclosure(false)}
          onAccept={() => {
            setShowDisclosure(false);
            void requestPermission();
          }}
        />
      </View>
    </Modal>
);
}
`
}
