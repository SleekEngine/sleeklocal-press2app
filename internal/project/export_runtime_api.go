package project

import "fmt"

func buildStoreApiTS(wpURL string) string {
	return fmt.Sprintf(storeApiTmplCore+storeApiTmplEndpoints, wpURL)
}

const storeApiTmplCore = `// SleekLocal Press2App — Production WooCommerce Store API & MIT Bridge Client (Zero ck_/cs_ secrets)
// Features: safeJson() WAF/PHP-500 guard, silent 401 JWT refresh-and-retry, automatic 403 Nonce re-prime,
// X-WP-Total / X-WP-TotalPages pagination, WPML/Polylang lang helper, and HTML entity decoding at parse boundary.

import AsyncStorage from "@react-native-async-storage/async-storage";
import * as SecureStore from "expo-secure-store";
import { decodeHtmlEntities, stripHtml } from "../utils/html";

export const WORDPRESS_URL: string = %q;

const CART_TOKEN_KEY = "sleek_wc_cart_token";
const JWT_ACCESS_KEY = "sleek_jwt_access";
const JWT_REFRESH_KEY = "sleek_jwt_refresh";
const JWT_USER_ID_KEY = "sleek_jwt_user_id";
const CACHED_PRODUCTS_P1_KEY = "sleek_cached_products_p1_v1";

export interface CheckoutHandoffItem {
  product_id: number;
  variation_id?: number;
  quantity: number;
  variation?: Array<{ attribute: string; value: string }>;
}

let cachedNonce = "";
let inFlightRefresh: Promise<string | null> | null = null;

export interface PaginatedResult<T> {
  items: T[];
  total: number;
  totalPages: number;
  page: number;
  hasMore: boolean;
}

export interface ProductAttributeTerm {
  id?: number;
  name: string;
  slug: string;
}

export interface ProductAttribute {
  id: number;
  name: string;
  taxonomy?: string;
  has_variations?: boolean;
  terms?: ProductAttributeTerm[];
}

export interface StoreProduct {
  id: number;
  name: string;
  slug: string;
  type?: string;
  sku?: string;
  permalink?: string;
  short_description: string;
  description?: string;
  average_rating: string;
  review_count?: number;
  on_sale: boolean;
  is_in_stock: boolean;
  is_purchasable?: boolean;
  is_on_backorder?: boolean;
  low_stock_remaining?: number | null;
  sold_individually?: boolean;
  is_virtual?: boolean;
  is_downloadable?: boolean;
  external_url?: string;
  button_text?: string;
  grouped_products?: number[];
  add_to_cart?: {
    text?: string;
    description?: string;
    url?: string;
    minimum?: number;
    maximum?: number;
    multiple_of?: number;
    single_text?: string;
  };
  prices: {
    price: string;
    regular_price: string;
    sale_price?: string;
    currency_code?: string;
    currency_symbol: string;
    currency_minor_unit: number;
    currency_prefix?: string;
    currency_suffix?: string;
  };
  images: Array<{ id?: number; src: string; thumbnail?: string; alt?: string }>;
  categories?: Array<{ id: number; name: string; slug: string }>;
  attributes?: ProductAttribute[];
  variations?: Array<{ id: number; attributes: Array<{ name: string; value: string | null }> }>;
}

export interface NormalizedVariationAttribute {
  id: number;
  name: string;
  slug: string;
  is_taxonomy: boolean;
  options: Array<{ value: string; label: string }>;
}

export interface NormalizedVariation {
  id: number;
  attributes: Record<string, string>;
  price: string;
  regular_price: string;
  sale_price: string;
  on_sale: boolean;
  currency_symbol: string;
  sku: string;
  image: string;
  stock_status: string;
  stock_quantity: number | null;
  manage_stock: boolean;
  backorders_allowed: boolean;
  purchasable: boolean;
  description: string;
}

export interface ProductVariationsMatrix {
  product_id: number;
  type: string;
  sold_individually: boolean;
  attributes: NormalizedVariationAttribute[];
  variations: NormalizedVariation[];
}

export interface StoreCategory {
  id: number;
  name: string;
  slug: string;
  count: number;
  parent?: number;
  image?: { src?: string } | null;
}

export interface ProductReview {
  id: number;
  product_id: number;
  reviewer: string;
  review: string;
  rating: number;
  verified: boolean;
  date_created: string;
}

export interface StoreCartItem {
  key: string;
  id: number;
  quantity: number;
  quantity_limits?: {
    minimum: number;
    maximum: number;
    multiple_of: number;
    editable: boolean;
  };
  name: string;
  sku?: string;
  images: Array<{ src: string; thumbnail?: string }>;
  variation?: Array<{ attribute: string; value: string }>;
  prices: {
    price: string;
    regular_price: string;
    currency_symbol: string;
    currency_minor_unit: number;
  };
  totals: {
    line_subtotal: string;
    line_total: string;
    currency_symbol: string;
    currency_minor_unit: number;
  };
}

export interface StoreCartCoupon {
  code: string;
  discount_type?: string;
  totals?: {
    total_discount: string;
    currency_symbol: string;
    currency_minor_unit: number;
  };
}

export interface StoreShippingRate {
  rate_id: string;
  name: string;
  price: string;
  currency_symbol: string;
  currency_minor_unit: number;
  selected: boolean;
}

export interface StoreShippingPackage {
  package_id: number;
  name: string;
  shipping_rates: StoreShippingRate[];
}

export interface StoreCart {
  items: StoreCartItem[];
  coupons: StoreCartCoupon[];
  fees?: Array<{ id?: string; name: string; totals?: { total: string; currency_symbol: string; currency_minor_unit: number } }>;
  shipping_rates?: StoreShippingPackage[];
  items_count: number;
  needs_shipping?: boolean;
  errors?: Array<{ code: string; message: string }>;
  totals: {
    total_items: string;
    total_items_tax?: string;
    total_fees?: string;
    total_discount: string;
    total_shipping: string;
    total_tax: string;
    total_price: string;
    currency_symbol: string;
    currency_minor_unit: number;
    display_cart_prices_including_tax?: boolean;
  };
}

export interface AuthUser {
  id: number;
  display_name: string;
  email_hash?: string;
  roles: string[];
}

export interface CustomerAddress {
  first_name: string;
  last_name: string;
  company: string;
  address_1: string;
  address_2: string;
  city: string;
  state: string;
  postcode: string;
  country: string;
  phone: string;
  email?: string;
}

export interface AccountProfile {
  id: number;
  username: string;
  email: string;
  first_name: string;
  last_name: string;
  display_name: string;
  roles: string[];
  billing: CustomerAddress;
  shipping: CustomerAddress;
}

export interface OrderSummary {
  id: number;
  order_number: string;
  status: string;
  status_label: string;
  date_created: string;
  total: string;
  currency: string;
  currency_symbol: string;
  item_count: number;
  first_item_name: string;
  first_item_image: string;
  can_cancel: boolean;
}

export interface OrderLineItem {
  id: number;
  product_id: number;
  variation_id: number;
  name: string;
  quantity: number;
  subtotal: string;
  total: string;
  image: string;
  sku: string;
  meta_data: Array<{ key: string; label: string; value: string }>;
}

export interface OrderDetail extends OrderSummary {
  subtotal: string;
  discount_total: string;
  shipping_total: string;
  total_tax: string;
  fee_total: string;
  payment_method_title: string;
  payment_url: string;
  billing: Partial<CustomerAddress>;
  shipping: Partial<CustomerAddress>;
  items: OrderLineItem[];
  customer_notes: Array<{ id: number; content: string; date_created: string }>;
}

export interface CustomerDownload {
  download_id: string;
  product_id: number;
  product_name: string;
  download_name: string;
  download_url: string;
  downloads_remaining: string;
  access_expires: string;
  order_id: number;
}

export interface WordPressPost {
  id: number;
  date: string;
  slug?: string;
  link?: string;
  categories?: number[];
  title: { rendered: string };
  excerpt: { rendered: string };
  content?: { rendered: string };
  _embedded?: {
    "wp:featuredmedia"?: Array<{ source_url?: string }>;
    author?: Array<{ name?: string }>;
    "wp:term"?: Array<Array<{ id?: number; name?: string; slug?: string }>>;
  };
}

export interface WordPressComment {
  id: number;
  post: number;
  parent: number;
  author_name: string;
  date: string;
  status?: string;
  content: { rendered: string };
}

export interface ProductQueryOptions {
  page?: number;
  perPage?: number;
  category?: number | string;
  search?: string;
  orderby?: "menu_order" | "date" | "popularity" | "rating" | "price" | "title";
  order?: "asc" | "desc";
  featured?: boolean;
  onSale?: boolean;
  inStock?: boolean;
  minPrice?: number;
  maxPrice?: number;
  include?: number[];
  lang?: string;
  signal?: AbortSignal;
}

export interface PostQueryOptions {
  page?: number;
  perPage?: number;
  category?: number | string;
  search?: string;
  exclude?: number[];
  lang?: string;
  signal?: AbortSignal;
}

export function isOfflineSource(): boolean {
  return !WORDPRESS_URL || WORDPRESS_URL.trim() === "" || WORDPRESS_URL.startsWith("offline://");
}

function baseUrl(): string {
  return WORDPRESS_URL.replace(/\/+$/, "");
}

function appendLangParam(params: URLSearchParams, lang?: string): void {
  if (lang && lang.trim() !== "") {
    params.set("lang", lang.trim());
  }
}

async function safeGetSecure(key: string): Promise<string> {
  try {
    return (await SecureStore.getItemAsync(key)) || "";
  } catch {
    return "";
  }
}

async function safeSetSecure(key: string, value: string): Promise<void> {
  try {
    await SecureStore.setItemAsync(key, value);
  } catch {
    // Web or restricted environment fallback
  }
}

async function safeDeleteSecure(key: string): Promise<void> {
  try {
    await SecureStore.deleteItemAsync(key);
  } catch {
    // Ignore storage deletion errors
  }
}

/**
 * Safely parses JSON responses, converting Cloudflare HTML 403 / PHP 500 pages into clear errors.
 */
export async function safeJson<T>(res: Response): Promise<T> {
  const raw = await res.text();
  const trimmed = raw.trim();
  if (!trimmed) {
    if (!res.ok) {
      throw new Error("Server returned HTTP " + res.status + " with an empty response.");
    }
    return {} as T;
  }
  const contentType = (res.headers.get("content-type") || "").toLowerCase();
  const looksHtml = trimmed.startsWith("<!") || trimmed.startsWith("<html") || contentType.includes("text/html");
  if (looksHtml) {
    if (res.status === 403) {
      throw new Error("Request blocked by site security / WAF (HTTP 403). Please try again shortly.");
    }
    if (res.status >= 500) {
      throw new Error("WordPress server error (HTTP " + res.status + "). Please try again.");
    }
    throw new Error("Unexpected HTML response from server (HTTP " + res.status + ").");
  }
  let parsed: unknown;
  try {
    parsed = JSON.parse(trimmed);
  } catch {
    throw new Error("Invalid JSON from server (HTTP " + res.status + ").");
  }
  if (!res.ok) {
    const errObj = parsed as { message?: string; code?: string } | null;
    const msg = errObj && typeof errObj.message === "string"
      ? decodeHtmlEntities(stripHtml(errObj.message))
      : "Request failed (HTTP " + res.status + ")";
    const err = new Error(msg) as Error & { status?: number; code?: string };
    err.status = res.status;
    if (errObj && typeof errObj.code === "string") {
      err.code = errObj.code;
    }
    throw err;
  }
  return parsed as T;
}

export async function getCartToken(): Promise<string> {
  return safeGetSecure(CART_TOKEN_KEY);
}

export async function clearStoreCartSession(): Promise<void> {
  try {
    if (!isOfflineSource()) {
      const headers = await storeHeaders();
      await fetch(baseUrl() + "/wp-json/wc/store/v1/cart/items", {
        method: "DELETE",
        headers,
      }).catch(() => {});
    }
  } finally {
    cachedNonce = "";
    await safeDeleteSecure(CART_TOKEN_KEY);
  }
}

export async function hasStoredSession(): Promise<boolean> {
  const jwt = await safeGetSecure(JWT_ACCESS_KEY);
  const refresh = await safeGetSecure(JWT_REFRESH_KEY);
  return Boolean(jwt || refresh);
}

// Default includeAuth=false so Bridge JWT is never attached to public /wc/store/v1/* calls
// (prevents 403 jwt_auth_invalid_token collisions with third-party WordPress JWT plugins).
async function storeHeaders(extra?: Record<string, string>, includeAuth = false): Promise<Record<string, string>> {
  const headers: Record<string, string> = {
    Accept: "application/json",
    "Content-Type": "application/json",
    "X-Sleek-UTM-Source": "Mobile App",
    ...(extra || {}),
  };
  const cartToken = await getCartToken();
  if (cartToken) {
    headers["Cart-Token"] = cartToken;
  }
  if (cachedNonce) {
    headers["Nonce"] = cachedNonce;
  }
  if (includeAuth) {
    const jwt = await safeGetSecure(JWT_ACCESS_KEY);
    if (jwt) {
      headers["Authorization"] = "Bearer " + jwt;
    }
  }
  return headers;
}

async function captureStoreHeaders(res: Response): Promise<void> {
  const nextNonce = res.headers.get("Nonce") || res.headers.get("X-WC-Store-API-Nonce");
  if (nextNonce) cachedNonce = nextNonce;
  const nextCart = res.headers.get("Cart-Token");
  if (nextCart) {
    await safeSetSecure(CART_TOKEN_KEY, nextCart);
  }
}

/**
 * Single-flight silent 401 JWT refresh using rotating refresh token in expo-secure-store.
 */
async function refreshAccessTokenSilently(): Promise<string | null> {
  if (inFlightRefresh) {
    return inFlightRefresh;
  }
  inFlightRefresh = (async () => {
    try {
      const refreshToken = await safeGetSecure(JWT_REFRESH_KEY);
      const userIdRaw = await safeGetSecure(JWT_USER_ID_KEY);
      const userId = parseInt(userIdRaw, 10) || 0;
      if (!refreshToken || userId <= 0 || isOfflineSource()) {
        return null;
      }
      const res = await fetch(baseUrl() + "/wp-json/sleek/v1/auth/refresh", {
        method: "POST",
        headers: { Accept: "application/json", "Content-Type": "application/json" },
        body: JSON.stringify({ user_id: userId, refresh_token: refreshToken }),
      });
      if (!res.ok) {
        return null;
      }
      const data = await safeJson<{ access_token?: string; refresh_token?: string }>(res);
      if (data.access_token && data.refresh_token) {
        await safeSetSecure(JWT_ACCESS_KEY, data.access_token);
        await safeSetSecure(JWT_REFRESH_KEY, data.refresh_token);
        return data.access_token;
      }
      return null;
    } catch {
      return null;
    } finally {
      inFlightRefresh = null;
    }
  })();
  return inFlightRefresh;
}

/**
 * Authenticated Bridge request wrapper with automatic silent 401 refresh-and-retry.
 */
async function authBridgeFetch<T>(path: string, init: RequestInit = {}): Promise<{ data: T; headers: Headers }> {
  const reqHeaders = await storeHeaders(init.headers as Record<string, string> | undefined, true);
  let res = await fetch(baseUrl() + path, { ...init, headers: reqHeaders });
  if (res.status === 401) {
    const nextJwt = await refreshAccessTokenSilently();
    if (nextJwt) {
      const retryHeaders = { ...reqHeaders, Authorization: "Bearer " + nextJwt };
      res = await fetch(baseUrl() + path, { ...init, headers: retryHeaders });
    }
  }
  const data = await safeJson<T>(res);
  return { data, headers: res.headers };
}

/**
 * Store API cart mutation wrapper with automatic 403 Nonce re-prime retry.
 */
async function storeCartWrite(path: string, bodyObj: Record<string, unknown>): Promise<StoreCart> {
  if (isOfflineSource()) {
    throw new Error("Connect a live WooCommerce store to modify your cart.");
  }
  if (!cachedNonce) {
    const prime = await fetch(baseUrl() + "/wp-json/wc/store/v1/cart", {
      headers: await storeHeaders(),
    });
    await captureStoreHeaders(prime);
  }
  let res = await fetch(baseUrl() + path, {
    method: "POST",
    headers: await storeHeaders(),
    body: JSON.stringify(bodyObj),
  });
  await captureStoreHeaders(res);

  if (res.status === 403) {
    // Re-prime Store API Nonce once and retry (fixes woocommerce_rest_invalid_nonce)
    cachedNonce = "";
    const prime = await fetch(baseUrl() + "/wp-json/wc/store/v1/cart", {
      headers: await storeHeaders(),
    });
    await captureStoreHeaders(prime);
    res = await fetch(baseUrl() + path, {
      method: "POST",
      headers: await storeHeaders(),
      body: JSON.stringify(bodyObj),
    });
    await captureStoreHeaders(res);
  }
  const cart = await safeJson<StoreCart>(res);
  return normalizeCart(cart);
}

function normalizeProduct(p: StoreProduct): StoreProduct {
  return {
    ...p,
    name: decodeHtmlEntities(p.name || ""),
    short_description: decodeHtmlEntities(p.short_description || ""),
    description: p.description ? decodeHtmlEntities(p.description) : p.description,
    button_text: p.button_text ? decodeHtmlEntities(p.button_text) : p.button_text,
    prices: p.prices
      ? {
          ...p.prices,
          currency_symbol: decodeHtmlEntities(p.prices.currency_symbol || "$"),
          currency_prefix: p.prices.currency_prefix ? decodeHtmlEntities(p.prices.currency_prefix) : undefined,
          currency_suffix: p.prices.currency_suffix ? decodeHtmlEntities(p.prices.currency_suffix) : undefined,
        }
      : { price: "0", regular_price: "0", currency_symbol: "$", currency_minor_unit: 2 },
    categories: (p.categories || []).map((c) => ({ ...c, name: decodeHtmlEntities(c.name || "") })),
  };
}

function normalizeCart(cart: StoreCart): StoreCart {
  return {
    ...cart,
    items: (cart.items || []).map((item) => ({
      ...item,
      name: decodeHtmlEntities(item.name || ""),
      variation: (item.variation || []).map((v) => ({
        attribute: decodeHtmlEntities(v.attribute || ""),
        value: decodeHtmlEntities(v.value || ""),
      })),
      prices: {
        ...item.prices,
        currency_symbol: decodeHtmlEntities(item.prices?.currency_symbol || "$"),
      },
      totals: {
        ...item.totals,
        currency_symbol: decodeHtmlEntities(item.totals?.currency_symbol || "$"),
      },
    })),
    coupons: (cart.coupons || []).map((c) => ({
      ...c,
      code: decodeHtmlEntities(c.code || ""),
      totals: c.totals
        ? { ...c.totals, currency_symbol: decodeHtmlEntities(c.totals.currency_symbol || "$") }
        : undefined,
    })),
    errors: (cart.errors || []).map((e) => ({
      ...e,
      message: decodeHtmlEntities(stripHtml(e.message || "")),
    })),
    totals: {
      ...cart.totals,
      currency_symbol: decodeHtmlEntities(cart.totals?.currency_symbol || "$"),
    },
  };
}

function parsePagination<T>(items: T[], headers: Headers, page: number, perPage: number): PaginatedResult<T> {
  const totalHdr = parseInt(headers.get("X-WP-Total") || "", 10);
  const pagesHdr = parseInt(headers.get("X-WP-TotalPages") || "", 10);
  const total = Number.isFinite(totalHdr) && totalHdr >= 0 ? totalHdr : items.length;
  const hasExplicitPages = Number.isFinite(pagesHdr) && pagesHdr > 0;
  const totalPages = hasExplicitPages ? pagesHdr : items.length >= perPage ? page + 1 : page;
  const hasMore = hasExplicitPages ? page < totalPages : items.length >= perPage;
  return { items, total, totalPages, page, hasMore };
}

`

func buildBootstrapTS(wpURL, siteName string) string {
	return fmt.Sprintf(`// SleekLocal Press2App — Single-Call ETag Bootstrap & OTA Reconciliation
import { WORDPRESS_URL } from "./storeApi";

export interface BootstrapConfig {
  bridge_version: string;
  api_config_version: string;
  site_name: string;
  woo_active: boolean;
  store_api_available: boolean;
  order_received_endpoint?: string;
  min_app_version: string;
  ios_app_store_url?: string;
  ota_layout?: Record<string, unknown> | null;
  deep_links?: {
    aasa_configured: boolean;
    assetlinks_configured: boolean;
  };
}

let cachedETag = "";
let cachedPayload: BootstrapConfig | null = null;

export function getCachedOrderReceivedEndpoint(): string {
  const ep = cachedPayload?.order_received_endpoint;
  return ep && ep.trim() ? ep.trim() : "order-received";
}

export const FALLBACK_BOOTSTRAP: BootstrapConfig = {
  bridge_version: "0.0.0",
  api_config_version: "1",
  site_name: %q,
  woo_active: true,
  store_api_available: true,
  order_received_endpoint: "order-received",
  min_app_version: "1.0.0",
  ota_layout: null,
};

export async function fetchBootstrap(): Promise<{ data: BootstrapConfig; fromCache: boolean; offline: boolean }> {
  if (!WORDPRESS_URL || WORDPRESS_URL.startsWith("offline://")) {
    return { data: cachedPayload || FALLBACK_BOOTSTRAP, fromCache: true, offline: false };
  }
  const url = WORDPRESS_URL.replace(/\/+$/, "") + "/wp-json/sleek/v1/bootstrap";
  try {
    const headers: Record<string, string> = { Accept: "application/json" };
    if (cachedETag) {
      headers["If-None-Match"] = cachedETag;
    }
    const res = await fetch(url, { headers });
    if (res.status === 304 && cachedPayload) {
      return { data: cachedPayload, fromCache: true, offline: false };
    }
    if (!res.ok) {
      return { data: cachedPayload || FALLBACK_BOOTSTRAP, fromCache: true, offline: false };
    }
    const nextETag = res.headers.get("ETag") || "";
    const json = (await res.json()) as BootstrapConfig;
    cachedETag = nextETag;
    cachedPayload = json;
    return { data: json, fromCache: false, offline: false };
  } catch {
    return { data: cachedPayload || FALLBACK_BOOTSTRAP, fromCache: true, offline: true };
  }
}

export function isUpdateRequired(currentVersion: string, minVersion: string): boolean {
  const cur = currentVersion.split(".").map((n) => parseInt(n, 10) || 0);
  const min = minVersion.split(".").map((n) => parseInt(n, 10) || 0);
  for (let i = 0; i < 3; i++) {
    if ((cur[i] || 0) < (min[i] || 0)) return true;
    if ((cur[i] || 0) > (min[i] || 0)) return false;
  }
  return false;
}
`, nonEmpty(siteName, "Offline Sample"))
}
