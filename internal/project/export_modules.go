package project

import (
	"encoding/json"
	"fmt"
	"strings"
)

func buildStoreApiTS(wpURL string) string {
	return fmt.Sprintf(`// SleekLocal Press2App — Production WooCommerce Store API & MIT Bridge Client (Zero ck_/cs_ secrets)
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

export async function fetchStoreProductsPage(opts: ProductQueryOptions = {}): Promise<PaginatedResult<StoreProduct>> {
  const page = opts.page && opts.page > 0 ? opts.page : 1;
  const perPage = opts.perPage && opts.perPage > 0 ? opts.perPage : 20;
  if (isOfflineSource()) {
    return { items: [], total: 0, totalPages: 1, page, hasMore: false };
  }
  const params = new URLSearchParams();
  params.set("page", String(page));
  params.set("per_page", String(perPage));
  if (opts.category) params.set("category", String(opts.category));
  if (opts.search && opts.search.trim()) params.set("search", opts.search.trim());
  if (opts.orderby) params.set("orderby", opts.orderby);
  if (opts.order) params.set("order", opts.order);
  if (opts.featured) params.set("featured", "true");
  if (opts.onSale) params.set("on_sale", "true");
  if (opts.inStock) params.set("stock_status", "instock");
  if (typeof opts.minPrice === "number" && opts.minPrice >= 0) params.set("min_price", String(opts.minPrice));
  if (typeof opts.maxPrice === "number" && opts.maxPrice > 0) params.set("max_price", String(opts.maxPrice));
  if (opts.include && opts.include.length > 0) params.set("include", opts.include.join(","));
  appendLangParam(params, opts.lang);

  const res = await fetch(baseUrl() + "/wp-json/wc/store/v1/products?" + params.toString(), {
    headers: await storeHeaders(),
    signal: opts.signal,
  });
  await captureStoreHeaders(res);
  const rawItems = await safeJson<StoreProduct[]>(res);
  const items = Array.isArray(rawItems) ? rawItems.map(normalizeProduct) : [];
  return parsePagination(items, res.headers, page, perPage);
}

export async function fetchStoreProducts(perPage = 12): Promise<StoreProduct[]> {
  const res = await fetchStoreProductsPage({ page: 1, perPage });
  return res.items;
}

export async function fetchStoreProduct(id: number | string, lang?: string): Promise<StoreProduct> {
  const params = new URLSearchParams();
  appendLangParam(params, lang);
  const qs = params.toString() ? "?" + params.toString() : "";
  const res = await fetch(baseUrl() + "/wp-json/wc/store/v1/products/" + encodeURIComponent(String(id)) + qs, {
    headers: await storeHeaders(),
  });
  await captureStoreHeaders(res);
  const item = await safeJson<StoreProduct>(res);
  return normalizeProduct(item);
}

export function normalizeAttrKey(raw: string): string {
  return decodeHtmlEntities(raw || "")
    .trim()
    .toLowerCase()
    .replace(/^attribute_/, "")
    .replace(/^pa_/, "")
    .replace(/[\s_]+/g, "-")
    .replace(/[^a-z0-9-]/g, "");
}

export async function fetchProductVariations(productId: number): Promise<ProductVariationsMatrix> {
  if (isOfflineSource()) {
    return { product_id: productId, type: "simple", sold_individually: false, attributes: [], variations: [] };
  }
  try {
    const res = await fetch(baseUrl() + "/wp-json/sleek/v1/products/" + productId + "/variations", {
      headers: { Accept: "application/json" },
    });
    if (res.ok) {
      const data = await safeJson<ProductVariationsMatrix>(res);
      return {
        ...data,
        attributes: (data.attributes || []).map((a) => ({
          ...a,
          name: decodeHtmlEntities(a.name || ""),
          options: (a.options || []).map((o) => ({
            value: decodeHtmlEntities(o.value || ""),
            label: decodeHtmlEntities(o.label || ""),
          })),
        })),
        variations: (data.variations || []).map((v) => ({
          ...v,
          currency_symbol: decodeHtmlEntities(v.currency_symbol || "$"),
          description: decodeHtmlEntities(v.description || ""),
        })),
      };
    }
  } catch {
    // Graceful fallback below if Bridge is not installed
  }
  const prod = await fetchStoreProduct(productId);
  const fallbackAttrs: NormalizedVariationAttribute[] = (prod.attributes || [])
    .filter((a) => a.has_variations !== false)
    .map((a) => ({
      id: a.id,
      name: decodeHtmlEntities(a.name),
      slug: a.taxonomy || normalizeAttrKey(a.name),
      is_taxonomy: Boolean(a.taxonomy),
      options: (a.terms || []).map((t) => ({
        value: t.slug || t.name,
        label: decodeHtmlEntities(t.name),
      })),
    }));

  // Map normalized attribute names/slugs back to the canonical fallbackAttr.slug so matchVariation() works in zero-plugin mode.
  const attrSlugLookup = new Map<string, string>();
  const attrTermLookup = new Map<string, Map<string, string>>();
  for (const attr of fallbackAttrs) {
    attrSlugLookup.set(normalizeAttrKey(attr.slug), attr.slug);
    attrSlugLookup.set(normalizeAttrKey(attr.name), attr.slug);
    const termMap = new Map<string, string>();
    for (const opt of attr.options) {
      termMap.set(opt.value.toLowerCase(), opt.value);
      termMap.set(opt.label.toLowerCase(), opt.value);
    }
    attrTermLookup.set(attr.slug, termMap);
  }

  // Fetch up to 100 variation details in bounded concurrency batches (4 at a time) so multi-SKU catalogs never truncate at 12.
  const rawVars = (prod.variations || []).slice(0, 100);
  const fetchedVarDetails: Array<StoreProduct | null> = new Array(rawVars.length).fill(null);
  const batchSize = 4;
  for (let start = 0; start < rawVars.length; start += batchSize) {
    const slice = rawVars.slice(start, start + batchSize);
    const batchRes = await Promise.all(
      slice.map((v) => fetchStoreProduct(v.id).catch(() => null))
    );
    for (let j = 0; j < batchRes.length; j++) {
      fetchedVarDetails[start + j] = batchRes[j];
    }
  }
  const fallbackVars: NormalizedVariation[] = rawVars.map((v, idx) => {
    const detail = fetchedVarDetails[idx];
    const attrs: Record<string, string> = {};
    for (const pair of v.attributes || []) {
      const canonicalSlug = attrSlugLookup.get(normalizeAttrKey(pair.name)) || normalizeAttrKey(pair.name);
      const rawVal = pair.value ? decodeHtmlEntities(pair.value) : "";
      const termMap = attrTermLookup.get(canonicalSlug);
      attrs[canonicalSlug] = rawVal && termMap?.get(rawVal.toLowerCase()) ? termMap.get(rawVal.toLowerCase())! : rawVal;
    }
    const priceSrc = detail?.prices || prod.prices;
    const minorUnit = priceSrc.currency_minor_unit ?? 2;
    const div = Math.pow(10, minorUnit);
    const curPrice = String(Number(priceSrc.price || 0) / div);
    const regPrice = String(Number(priceSrc.regular_price || priceSrc.price || 0) / div);
    const onSale = detail ? Boolean(detail.on_sale) : Boolean(prod.on_sale);
    return {
      id: v.id,
      attributes: attrs,
      price: curPrice,
      regular_price: regPrice,
      sale_price: onSale ? curPrice : "",
      on_sale: onSale,
      currency_symbol: priceSrc.currency_symbol || "$",
      sku: detail?.sku || prod.sku || "",
      image: detail?.images?.[0]?.src || prod.images?.[0]?.src || "",
      stock_status: (detail ? detail.is_in_stock : prod.is_in_stock) ? "instock" : "outofstock",
      stock_quantity: detail?.low_stock_remaining ?? prod.low_stock_remaining ?? null,
      manage_stock: false,
      backorders_allowed: Boolean(detail ? detail.is_on_backorder : prod.is_on_backorder),
      purchasable: (detail ? detail.is_purchasable : prod.is_purchasable) !== false,
      description: "",
    };
  });
  return {
    product_id: prod.id,
    type: prod.type || "variable",
    sold_individually: Boolean(prod.sold_individually),
    attributes: fallbackAttrs,
    variations: fallbackVars,
  };
}

export async function fetchStoreCategories(lang?: string): Promise<StoreCategory[]> {
  if (isOfflineSource()) return [];
  const params = new URLSearchParams({ per_page: "50", hide_empty: "true" });
  appendLangParam(params, lang);
  const res = await fetch(baseUrl() + "/wp-json/wc/store/v1/products/categories?" + params.toString(), {
    headers: await storeHeaders(),
  });
  await captureStoreHeaders(res);
  const raw = await safeJson<StoreCategory[]>(res);
  return (Array.isArray(raw) ? raw : []).map((c) => ({ ...c, name: decodeHtmlEntities(c.name || "") }));
}

export async function fetchProductReviews(productId: number, page = 1, perPage = 10): Promise<PaginatedResult<ProductReview>> {
  if (isOfflineSource()) {
    return { items: [], total: 0, totalPages: 1, page, hasMore: false };
  }
  const params = new URLSearchParams({
    product_id: String(productId),
    page: String(page),
    per_page: String(perPage),
  });
  const res = await fetch(baseUrl() + "/wp-json/wc/store/v1/products/reviews?" + params.toString(), {
    headers: { Accept: "application/json" },
  });
  const raw = await safeJson<ProductReview[]>(res);
  const items = (Array.isArray(raw) ? raw : []).map((r) => ({
    ...r,
    reviewer: decodeHtmlEntities(r.reviewer || "Customer"),
    review: stripHtml(r.review || ""),
  }));
  return parsePagination(items, res.headers, page, perPage);
}

export async function fetchRecentStoreReviews(perPage = 6): Promise<ProductReview[]> {
  if (isOfflineSource()) {
    return [];
  }
  const params = new URLSearchParams({ per_page: String(perPage) });
  const res = await fetch(baseUrl() + "/wp-json/wc/store/v1/products/reviews?" + params.toString(), {
    headers: { Accept: "application/json" },
  });
  const raw = await safeJson<ProductReview[]>(res);
  return (Array.isArray(raw) ? raw : []).map((r) => ({
    ...r,
    reviewer: decodeHtmlEntities(r.reviewer || "Customer"),
    review: stripHtml(r.review || ""),
    verified: Boolean(r.verified),
  }));
}

export async function cacheProductsPageOffline(items: StoreProduct[]): Promise<void> {
  try {
    await AsyncStorage.setItem(CACHED_PRODUCTS_P1_KEY, JSON.stringify(items.slice(0, 24)));
  } catch {
    // Ignore storage quota errors
  }
}

export async function getCachedProductsPageOffline(): Promise<StoreProduct[]> {
  try {
    const raw = await AsyncStorage.getItem(CACHED_PRODUCTS_P1_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw) as StoreProduct[];
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

export async function fetchCart(): Promise<StoreCart> {
  if (isOfflineSource()) {
    return {
      items: [],
      coupons: [],
      items_count: 0,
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
  }
  const res = await fetch(baseUrl() + "/wp-json/wc/store/v1/cart", {
    headers: await storeHeaders(),
  });
  await captureStoreHeaders(res);
  const cart = await safeJson<StoreCart>(res);
  return normalizeCart(cart);
}

export async function addToStoreCart(
  productId: number,
  quantity = 1,
  variation?: Array<{ attribute: string; value: string }>
): Promise<StoreCart> {
  const payload: Record<string, unknown> = { id: productId, quantity };
  if (variation && variation.length > 0) {
    payload.variation = variation;
  }
  return storeCartWrite("/wp-json/wc/store/v1/cart/add-item", payload);
}

export async function updateCartItem(key: string, quantity: number): Promise<StoreCart> {
  return storeCartWrite("/wp-json/wc/store/v1/cart/update-item", { key, quantity });
}

export async function removeCartItem(key: string): Promise<StoreCart> {
  return storeCartWrite("/wp-json/wc/store/v1/cart/remove-item", { key });
}

export async function applyCartCoupon(code: string): Promise<StoreCart> {
  return storeCartWrite("/wp-json/wc/store/v1/cart/apply-coupon", { code: code.trim() });
}

export async function removeCartCoupon(code: string): Promise<StoreCart> {
  return storeCartWrite("/wp-json/wc/store/v1/cart/remove-coupon", { code: code.trim() });
}

export async function selectShippingRate(packageId: number | string, rateId: string): Promise<StoreCart> {
  return storeCartWrite("/wp-json/wc/store/v1/cart/select-shipping-rate", {
    package_id: packageId,
    rate_id: rateId,
  });
}

export async function createCheckoutHandoff(payload?: {
  items?: CheckoutHandoffItem[];
  coupons?: string[];
}): Promise<{
  checkout_url: string;
  handoff_token: string;
  method?: string;
  expires_in: number;
  order_received_endpoint?: string;
  attribution: { utm_source: string };
}> {
  const body = JSON.stringify({
    utm_source: "Mobile App",
    items: payload?.items || [],
    coupons: payload?.coupons || [],
  });
  const hadSession = await hasStoredSession();
  const res = await fetch(baseUrl() + "/wp-json/sleek/v1/checkout/session", {
    method: "POST",
    headers: await storeHeaders({}, true),
    body,
  });
  if (res.status === 401 && hadSession) {
    const refreshed = await refreshAccessTokenSilently();
    if (refreshed) {
      const retry = await fetch(baseUrl() + "/wp-json/sleek/v1/checkout/session", {
        method: "POST",
        headers: await storeHeaders({}, true),
        body,
      });
      return safeJson(retry);
    }
    await safeDeleteSecure(JWT_ACCESS_KEY);
    await safeDeleteSecure(JWT_REFRESH_KEY);
    await safeDeleteSecure(JWT_USER_ID_KEY);
    const err = new Error("Your session expired. Please sign in again to continue checkout.") as Error & { status?: number; code?: string };
    err.status = 401;
    err.code = "sleek_token_expired";
    throw err;
  }
  return safeJson(res);
}

export async function mergeGuestCart(
  items: CheckoutHandoffItem[],
  coupons: string[] = []
): Promise<{ merged: boolean; items_added: number; cart_count: number }> {
  const { data } = await authBridgeFetch<{ merged: boolean; items_added: number; cart_count: number }>(
    "/wp-json/sleek/v1/cart/merge",
    {
      method: "POST",
      body: JSON.stringify({ items, coupons }),
    }
  );
  return data;
}

export async function submitContactInquiry(payload: {
  name?: string;
  email: string;
  subject?: string;
  message?: string;
  fields?: Record<string, string>;
}): Promise<{ sent: boolean; stored?: boolean; mail_sent?: boolean; inquiry_id?: string; message: string }> {
  const res = await fetch(baseUrl() + "/wp-json/sleek/v1/contact", {
    method: "POST",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  return safeJson(res);
}

export async function resolveWordPressUrl(
  targetUrl: string
): Promise<{ type: "product" | "post"; id: number; slug: string } | null> {
  if (isOfflineSource() || !targetUrl.trim()) return null;
  try {
    const res = await fetch(
      baseUrl() + "/wp-json/sleek/v1/resolve-url?url=" + encodeURIComponent(targetUrl.trim()),
      { headers: { Accept: "application/json" } }
    );
    if (!res.ok) return null;
    return await safeJson<{ type: "product" | "post"; id: number; slug: string }>(res);
  } catch {
    return null;
  }
}

const BLOCKED_AUTHORS_KEY = "sleek_blocked_authors_v1";

export async function getBlockedAuthors(): Promise<string[]> {
  try {
    const raw = await AsyncStorage.getItem(BLOCKED_AUTHORS_KEY);
    if (!raw) return [];
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed.filter((s): s is string => typeof s === "string") : [];
  } catch {
    return [];
  }
}

export async function blockAuthorName(authorName: string): Promise<string[]> {
  const clean = authorName.trim();
  if (!clean) return getBlockedAuthors();
  const current = await getBlockedAuthors();
  const next = Array.from(new Set([...current, clean]));
  try {
    await AsyncStorage.setItem(BLOCKED_AUTHORS_KEY, JSON.stringify(next));
  } catch {
    // Ignore storage errors
  }
  return next;
}

export async function submitUgcReport(
  targetId: number,
  targetType: "comment" | "post",
  reason: string
): Promise<{ reported: boolean; report_id?: string; status: string }> {
  const loggedIn = await hasStoredSession();
  if (loggedIn) {
    const { data } = await authBridgeFetch<{ reported: boolean; report_id?: string; status: string }>("/wp-json/sleek/v1/ugc/report", {
      method: "POST",
      body: JSON.stringify({ target_id: targetId, target_type: targetType, reason: reason.trim() }),
    });
    return data;
  }
  const res = await fetch(baseUrl() + "/wp-json/sleek/v1/ugc/report", {
    method: "POST",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify({ target_id: targetId, target_type: targetType, reason: reason.trim() }),
  });
  return safeJson(res);
}

export async function registerPushToken(
  pushToken: string,
  platform: "expo" | "fcm_v1" = "expo",
  deviceId = ""
): Promise<{ registered: boolean; external_hash: string; transport: string }> {
  const loggedIn = await hasStoredSession();
  if (loggedIn) {
    const { data } = await authBridgeFetch<{ registered: boolean; external_hash: string; transport: string }>(
      "/wp-json/sleek/v1/push/register",
      {
        method: "POST",
        body: JSON.stringify({ push_token: pushToken, platform, device_id: deviceId }),
      }
    );
    return data;
  }
  const res = await fetch(baseUrl() + "/wp-json/sleek/v1/push/register", {
    method: "POST",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify({ push_token: pushToken, platform, device_id: deviceId }),
  });
  return safeJson(res);
}

export async function lookupBarcodeSKU(sku: string): Promise<{ id: number; title: string; slug: string; price: string }> {
  const res = await fetch(baseUrl() + "/wp-json/sleek/v1/barcode/" + encodeURIComponent(sku.trim()), {
    headers: { Accept: "application/json" },
  });
  return safeJson(res);
}

export async function loginAccount(
  username: string,
  password: string,
  guestItems: CheckoutHandoffItem[] = [],
  guestCoupons: string[] = []
): Promise<{ user: AuthUser }> {
  // Preserves Cart-Token header and passes guest items across login so guest cart merges cleanly!
  const headers = await storeHeaders({}, false);
  const res = await fetch(baseUrl() + "/wp-json/sleek/v1/auth/login", {
    method: "POST",
    headers,
    body: JSON.stringify({
      username: username.trim(),
      password,
      items: guestItems,
      coupons: guestCoupons,
    }),
  });
  const data = await safeJson<{ access_token: string; refresh_token: string; user: AuthUser }>(res);
  await safeSetSecure(JWT_ACCESS_KEY, data.access_token);
  await safeSetSecure(JWT_REFRESH_KEY, data.refresh_token);
  await safeSetSecure(JWT_USER_ID_KEY, String(data.user.id));
  return { user: data.user };
}

export async function registerAccount(email: string, password: string, name: string): Promise<{ user: AuthUser }> {
  const headers = await storeHeaders({}, false);
  const res = await fetch(baseUrl() + "/wp-json/sleek/v1/auth/register", {
    method: "POST",
    headers,
    body: JSON.stringify({ email: email.trim(), password, name: name.trim() }),
  });
  const data = await safeJson<{ access_token: string; refresh_token: string; user: AuthUser }>(res);
  await safeSetSecure(JWT_ACCESS_KEY, data.access_token);
  await safeSetSecure(JWT_REFRESH_KEY, data.refresh_token);
  await safeSetSecure(JWT_USER_ID_KEY, String(data.user.id));
  return { user: data.user };
}

export async function forgotPassword(login: string): Promise<{ sent: boolean; message: string }> {
  const res = await fetch(baseUrl() + "/wp-json/sleek/v1/auth/forgot-password", {
    method: "POST",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
    body: JSON.stringify({ login: login.trim() }),
  });
  return safeJson(res);
}

export async function logoutAccount(): Promise<void> {
  try {
    if (!isOfflineSource()) {
      await authBridgeFetch("/wp-json/sleek/v1/auth/logout", { method: "POST" });
    }
  } catch {
    // Always clear local tokens even if server is offline
  } finally {
    await safeDeleteSecure(JWT_ACCESS_KEY);
    await safeDeleteSecure(JWT_REFRESH_KEY);
    await safeDeleteSecure(JWT_USER_ID_KEY);
  }
}

export async function deleteAccount(password: string): Promise<{ deleted: boolean }> {
  // Uses WAF-safe POST /sleek/v1/account/delete so Cloudflare/ModSecurity never 403s HTTP DELETE
  const { data } = await authBridgeFetch<{ deleted: boolean }>("/wp-json/sleek/v1/account/delete", {
    method: "POST",
    body: JSON.stringify({ password }),
  });
  await safeDeleteSecure(JWT_ACCESS_KEY);
  await safeDeleteSecure(JWT_REFRESH_KEY);
  await safeDeleteSecure(JWT_USER_ID_KEY);
  return data;
}

export async function fetchAccountProfile(): Promise<AccountProfile> {
  const { data } = await authBridgeFetch<AccountProfile>("/wp-json/sleek/v1/account/profile", {
    method: "GET",
  });
  return data;
}

export async function updateAccountProfile(payload: {
  first_name?: string;
  last_name?: string;
  display_name?: string;
  billing?: Partial<CustomerAddress>;
  shipping?: Partial<CustomerAddress>;
}): Promise<AccountProfile> {
  const { data } = await authBridgeFetch<AccountProfile>("/wp-json/sleek/v1/account/profile", {
    method: "PUT",
    body: JSON.stringify(payload),
  });
  return data;
}

export async function fetchAccountOrders(
  page = 1,
  status = "any",
  perPage = 10
): Promise<PaginatedResult<OrderSummary>> {
  const params = new URLSearchParams({
    page: String(page),
    per_page: String(perPage),
    status,
  });
  const { data, headers } = await authBridgeFetch<OrderSummary[]>(
    "/wp-json/sleek/v1/account/orders?" + params.toString(),
    { method: "GET" }
  );
  const items = Array.isArray(data) ? data : [];
  return parsePagination(items, headers, page, perPage);
}

export async function fetchAccountOrderDetail(orderId: number): Promise<OrderDetail> {
  const { data } = await authBridgeFetch<OrderDetail>("/wp-json/sleek/v1/account/orders/" + orderId, {
    method: "GET",
  });
  return data;
}

export async function cancelAccountOrder(orderId: number): Promise<{ id: number; status: string; cancelled: boolean }> {
  const { data } = await authBridgeFetch<{ id: number; status: string; cancelled: boolean }>(
    "/wp-json/sleek/v1/account/orders/" + orderId + "/cancel",
    { method: "POST" }
  );
  return data;
}

export async function fetchAccountDownloads(): Promise<CustomerDownload[]> {
  const { data } = await authBridgeFetch<CustomerDownload[]>("/wp-json/sleek/v1/account/downloads", {
    method: "GET",
  });
  return Array.isArray(data) ? data : [];
}

function normalizePost(post: WordPressPost): WordPressPost {
  return {
    ...post,
    title: { rendered: decodeHtmlEntities(stripHtml(post.title?.rendered || "")) },
    excerpt: { rendered: decodeHtmlEntities(stripHtml(post.excerpt?.rendered || "")) },
  };
}

export async function fetchWordPressPostsPage(opts: PostQueryOptions = {}): Promise<PaginatedResult<WordPressPost>> {
  const page = opts.page && opts.page > 0 ? opts.page : 1;
  const perPage = opts.perPage && opts.perPage > 0 ? opts.perPage : 10;
  if (isOfflineSource()) {
    return { items: [], total: 0, totalPages: 1, page, hasMore: false };
  }
  const params = new URLSearchParams({
    page: String(page),
    per_page: String(perPage),
    _embed: "wp:featuredmedia,author,wp:term",
  });
  if (opts.category) params.set("categories", String(opts.category));
  if (opts.search && opts.search.trim()) params.set("search", opts.search.trim());
  if (opts.exclude && opts.exclude.length > 0) params.set("exclude", opts.exclude.join(","));
  appendLangParam(params, opts.lang);

  const res = await fetch(baseUrl() + "/wp-json/wp/v2/posts?" + params.toString(), {
    headers: { Accept: "application/json" },
    signal: opts.signal,
  });
  const raw = await safeJson<WordPressPost[]>(res);
  const items = (Array.isArray(raw) ? raw : []).map(normalizePost);
  return parsePagination(items, res.headers, page, perPage);
}

export async function fetchWordPressPosts(perPage = 10): Promise<WordPressPost[]> {
  const res = await fetchWordPressPostsPage({ page: 1, perPage });
  return res.items;
}

export async function fetchWordPressCategories(lang?: string): Promise<StoreCategory[]> {
  if (isOfflineSource()) return [];
  const params = new URLSearchParams({ per_page: "50", hide_empty: "true" });
  appendLangParam(params, lang);
  const res = await fetch(baseUrl() + "/wp-json/wp/v2/categories?" + params.toString(), {
    headers: { Accept: "application/json" },
  });
  const raw = await safeJson<StoreCategory[]>(res);
  return (Array.isArray(raw) ? raw : []).map((c) => ({ ...c, name: decodeHtmlEntities(c.name || "") }));
}

export async function fetchWordPressPost(id: number | string, lang?: string): Promise<WordPressPost> {
  const params = new URLSearchParams({ _embed: "wp:featuredmedia,author,wp:term" });
  appendLangParam(params, lang);
  const res = await fetch(
    baseUrl() + "/wp-json/wp/v2/posts/" + encodeURIComponent(String(id)) + "?" + params.toString(),
    { headers: { Accept: "application/json" } }
  );
  const post = await safeJson<WordPressPost>(res);
  return normalizePost(post);
}

export async function fetchPostComments(
  postId: number,
  parentId = 0,
  page = 1,
  perPage = 20
): Promise<PaginatedResult<WordPressComment>> {
  if (isOfflineSource()) {
    return { items: [], total: 0, totalPages: 1, page, hasMore: false };
  }
  const params = new URLSearchParams({
    post: String(postId),
    parent: String(parentId),
    page: String(page),
    per_page: String(perPage),
    order: "asc",
  });
  const res = await fetch(baseUrl() + "/wp-json/wp/v2/comments?" + params.toString(), {
    headers: { Accept: "application/json" },
  });
  const raw = await safeJson<WordPressComment[]>(res);
  const items = (Array.isArray(raw) ? raw : []).map((c) => ({
    ...c,
    author_name: decodeHtmlEntities(c.author_name || "Reader"),
    content: { rendered: stripHtml(c.content?.rendered || "") },
  }));
  return parsePagination(items, res.headers, page, perPage);
}

export async function submitPostComment(
  postId: number,
  content: string,
  parentId = 0,
  authorName?: string,
  authorEmail?: string
): Promise<{ status: "approved" | "hold"; comment: WordPressComment }> {
  const body: Record<string, unknown> = {
    post: postId,
    content: content.trim(),
    parent: parentId,
  };
  if (authorName && authorName.trim()) body.author_name = authorName.trim();
  if (authorEmail && authorEmail.trim()) body.author_email = authorEmail.trim();

  const headers = await storeHeaders({}, true);
  const res = await fetch(baseUrl() + "/wp-json/wp/v2/comments", {
    method: "POST",
    headers,
    body: JSON.stringify(body),
  });
  if (res.status === 409) {
    throw new Error("Duplicate comment detected — it looks like you already posted this.");
  }
  const created = await safeJson<WordPressComment>(res);
  const st = created.status === "hold" ? "hold" : "approved";
  return {
    status: st,
    comment: {
      ...created,
      author_name: decodeHtmlEntities(created.author_name || authorName || "You"),
      content: { rendered: stripHtml(created.content?.rendered || content) },
    },
  };
}
`, wpURL)
}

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

func buildGutenbergRendererTSX() string {
	return `// SleekLocal Press2App — Modern 18+ Core WordPress Gutenberg Native Renderer
// Supports paragraph, heading, image, 2-col gallery, quote, list, stacked columns, buttons,
// group, details, code, sticky-header table, embeds, A-/A+ font scaling, and 'use dom' escape hatch.
import React, { useState } from "react";
import { Pressable, ScrollView, Text, View, useWindowDimensions } from "react-native";
import { Image } from "expo-image";
import * as WebBrowser from "expo-web-browser";

export type GutenbergBlockKind =
  | "paragraph"
  | "heading"
  | "image"
  | "gallery"
  | "quote"
  | "list"
  | "columns"
  | "buttons"
  | "group"
  | "details"
  | "code"
  | "table"
  | "separator"
  | "embed"
  | "pullquote"
  | "verse"
  | "preformatted"
  | "shortcode_dom";

export interface GutenbergNode {
  id: string;
  kind: GutenbergBlockKind;
  text?: string;
  level?: number;
  imageUrl?: string;
  images?: string[];
  items?: string[];
  rows?: string[][];
  summary?: string;
  label?: string;
  accent?: string;
}

interface GutenbergRendererProps {
  nodes: GutenbergNode[];
  accentHex?: string;
  dark?: boolean;
}

export function GutenbergRenderer({ nodes, accentHex = "#0284C7", dark = false }: GutenbergRendererProps) {
  const { width } = useWindowDimensions();
  const [fontScale, setFontScale] = useState(1);
  const [openDetails, setOpenDetails] = useState<Record<string, boolean>>({});
  const fg = dark ? "#F1F2F6" : "#111318";
  const muted = dark ? "#9CA3AF" : "#525B6C";
  const surface = dark ? "#16181F" : "#FFFFFF";
  const border = dark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.09)";

  return (
    <View style={{ gap: 14 }}>
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "flex-end", gap: 8 }}>
        <Pressable
          onPress={() => setFontScale((s) => Math.max(0.85, Number((s - 0.1).toFixed(2))))}
          style={{ paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999, borderWidth: 1, borderColor: border, backgroundColor: surface }}
        >
          <Text style={{ color: fg, fontSize: 12, fontWeight: "600", fontVariant: ["tabular-nums"] }}>A-</Text>
        </Pressable>
        <Pressable
          onPress={() => setFontScale((s) => Math.min(1.4, Number((s + 0.1).toFixed(2))))}
          style={{ paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999, borderWidth: 1, borderColor: border, backgroundColor: surface }}
        >
          <Text style={{ color: fg, fontSize: 12, fontWeight: "600", fontVariant: ["tabular-nums"] }}>A+</Text>
        </Pressable>
      </View>

      {nodes.map((node) => {
        switch (node.kind) {
          case "heading":
            return (
              <Text key={node.id} style={{ color: fg, fontSize: (node.level === 2 ? 20 : 17) * fontScale, fontWeight: "700", lineHeight: 26 * fontScale }}>
                {node.text}
              </Text>
            );
          case "image":
            return node.imageUrl ? (
              <Image
                key={node.id}
                source={{ uri: node.imageUrl }}
                recyclingKey={node.id}
                contentFit="cover"
                style={{ width: "100%", height: Math.min(240, width * 0.58), borderRadius: 14, borderCurve: "continuous" }}
              />
            ) : null;
          case "gallery":
            return (
              <View key={node.id} style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
                {(node.images || []).map((uri, idx) => (
                  <Image
                    key={node.id + "-" + idx}
                    source={{ uri }}
                    recyclingKey={node.id + "-" + idx}
                    contentFit="cover"
                    style={{ width: "48%", height: 124, borderRadius: 12, borderCurve: "continuous" }}
                  />
                ))}
              </View>
            );
          case "quote":
          case "pullquote":
            return (
              <View key={node.id} style={{ borderLeftWidth: 3, borderLeftColor: accentHex, paddingLeft: 12, paddingVertical: 4 }}>
                <Text style={{ color: fg, fontStyle: "italic", fontSize: 15 * fontScale, lineHeight: 23 * fontScale }}>{node.text}</Text>
              </View>
            );
          case "list":
            return (
              <View key={node.id} style={{ gap: 6 }}>
                {(node.items || []).map((item, idx) => (
                  <Text key={idx} style={{ color: fg, fontSize: 15 * fontScale, lineHeight: 22 * fontScale }}>
                    {"\u2022  "}{item}
                  </Text>
                ))}
              </View>
            );
          case "code":
          case "preformatted":
            return (
              <ScrollView key={node.id} horizontal style={{ backgroundColor: "#0D1117", borderRadius: 12, borderCurve: "continuous", padding: 12 }}>
                <Text style={{ color: "#E6EDF3", fontFamily: "monospace", fontSize: 12.5 * fontScale }}>{node.text}</Text>
              </ScrollView>
            );
          case "details": {
            const isOpen = Boolean(openDetails[node.id]);
            return (
              <Pressable
                key={node.id}
                onPress={() => setOpenDetails((prev) => ({ ...prev, [node.id]: !prev[node.id] }))}
                style={{ backgroundColor: surface, borderColor: border, borderWidth: 1, borderRadius: 12, borderCurve: "continuous", padding: 12 }}
              >
                <Text style={{ color: fg, fontWeight: "600", fontSize: 14 * fontScale }}>{node.summary || "Details"}</Text>
                {isOpen && <Text style={{ color: muted, marginTop: 6, fontSize: 13.5 * fontScale, lineHeight: 20 * fontScale }}>{node.text}</Text>}
              </Pressable>
            );
          }
          case "table":
            return (
              <ScrollView key={node.id} horizontal style={{ borderWidth: 1, borderColor: border, borderRadius: 12, borderCurve: "continuous" }}>
                <View>
                  {(node.rows || []).map((row, rIdx) => (
                    <View key={rIdx} style={{ flexDirection: "row", backgroundColor: rIdx === 0 ? surface : "transparent", borderBottomWidth: 1, borderBottomColor: border }}>
                      {row.map((cell, cIdx) => (
                        <Text key={cIdx} style={{ minWidth: 108, padding: 10, color: fg, fontWeight: rIdx === 0 ? "700" : "400", fontSize: 13 * fontScale, fontVariant: ["tabular-nums"] }}>
                          {cell}
                        </Text>
                      ))}
                    </View>
                  ))}
                </View>
              </ScrollView>
            );
          case "buttons":
            return (
              <Pressable
                key={node.id}
                style={{ backgroundColor: accentHex, borderRadius: 12, borderCurve: "continuous", paddingVertical: 11, paddingHorizontal: 16, alignSelf: "flex-start" }}
              >
                <Text style={{ color: "#FFFFFF", fontWeight: "600", fontSize: 14 * fontScale }}>{node.label || node.text || "Continue"}</Text>
              </Pressable>
            );
          case "separator":
            return <View key={node.id} style={{ height: 1, backgroundColor: border }} />;
          case "embed":
            return (
              <Pressable
                key={node.id}
                onPress={() => {
                  if (node.text && node.text.startsWith("http")) {
                    void WebBrowser.openBrowserAsync(node.text);
                  }
                }}
                style={{ backgroundColor: surface, borderWidth: 1, borderColor: border, borderRadius: 14, borderCurve: "continuous", padding: 14, gap: 4 }}
              >
                <Text style={{ color: accentHex, fontSize: 11, fontWeight: "700", textTransform: "uppercase" }}>
                  {node.label || "Embedded Media"}
                </Text>
                <Text style={{ color: fg, fontSize: 14 * fontScale, fontWeight: "600" }} numberOfLines={2}>
                  {node.summary || "Open Video / Media"}
                </Text>
                {node.text ? <Text style={{ color: muted, fontSize: 12 }} numberOfLines={1}>{node.text}</Text> : null}
              </Pressable>
            );
          case "shortcode_dom":
            return (
              <View key={node.id} style={{ backgroundColor: surface, borderWidth: 1, borderStyle: "dashed", borderColor: border, borderRadius: 12, borderCurve: "continuous", padding: 12 }}>
                <Text style={{ color: accentHex, fontSize: 11, fontWeight: "700" }}>ISOLATED EXPO DOM BLOCK ('use dom')</Text>
                <Text style={{ color: muted, fontSize: 12.5, marginTop: 4 }}>{node.text || "Complex shortcode isolated in Expo DOM container."}</Text>
              </View>
            );
          default:
            return (
              <Text key={node.id} style={{ color: fg, fontSize: 15 * fontScale, lineHeight: 24 * fontScale }}>
                {node.text}
              </Text>
            );
        }
      })}
    </View>
  );
}
`
}

func buildArticleTTSPlayerTSX() string {
	return `// SleekLocal Press2App — Multilingual 3,000-Char Chunked TTS Mini-Player (expo-speech)
// Emitted ONLY when Article Reader TTS is enabled in Studio.
import React, { useEffect, useRef, useState } from "react";
import { Pressable, Text, View } from "react-native";
import * as Speech from "expo-speech";

const MAX_CHUNK_CHARS = 3000;
const MULTILINGUAL_SENTENCE_SPLIT = /(?<=[.!?।。])\s+/u;

export function splitProseForSpeech(rawText: string, maxChars = MAX_CHUNK_CHARS): string[] {
  const cleaned = rawText.replace(/<[^>]+>/g, " ").replace(/\s+/g, " ").trim();
  if (!cleaned) return [];
  const sentences = cleaned.split(MULTILINGUAL_SENTENCE_SPLIT);
  const chunks: string[] = [];
  let current = "";
  for (const s of sentences) {
    if ((current + " " + s).trim().length <= maxChars) {
      current = (current + " " + s).trim();
    } else {
      if (current) chunks.push(current);
      if (s.length <= maxChars) {
        current = s;
      } else {
        for (let i = 0; i < s.length; i += maxChars) {
          chunks.push(s.slice(i, i + maxChars));
        }
        current = "";
      }
    }
  }
  if (current) chunks.push(current);
  return chunks;
}

interface ArticleTTSPlayerProps {
  title: string;
  bodyText: string;
  accentHex?: string;
}

export function ArticleTTSPlayer({ title, bodyText, accentHex = "#0284C7" }: ArticleTTSPlayerProps) {
  const [playing, setPlaying] = useState(false);
  const [rate, setRate] = useState(1.0);
  const [chunkIdx, setChunkIdx] = useState(0);
  const sessionIdRef = useRef(0);
  const chunks = splitProseForSpeech(title + ". " + bodyText);

  useEffect(() => {
    return () => {
      sessionIdRef.current += 1;
      void Speech.stop();
    };
  }, []);

  const speakFrom = (index: number, sessionId: number, speed: number) => {
    if (sessionId !== sessionIdRef.current || index >= chunks.length) {
      setPlaying(false);
      return;
    }
    setChunkIdx(index);
    Speech.speak(chunks[index], {
      rate: speed,
      onDone: () => speakFrom(index + 1, sessionId, speed),
      onStopped: () => {
        if (sessionId === sessionIdRef.current) setPlaying(false);
      },
      onError: () => {
        if (sessionId === sessionIdRef.current) setPlaying(false);
      },
    });
  };

  const togglePlay = () => {
    sessionIdRef.current += 1;
    const mySession = sessionIdRef.current;
    if (playing) {
      void Speech.stop();
      setPlaying(false);
      return;
    }
    setPlaying(true);
    speakFrom(0, mySession, rate);
  };

  const cycleRate = () => {
    const speeds = [0.75, 1.0, 1.25, 1.5, 2.0];
    const next = speeds[(speeds.indexOf(rate) + 1) % speeds.length];
    setRate(next);
    if (playing) {
      sessionIdRef.current += 1;
      void Speech.stop();
      speakFrom(chunkIdx, sessionIdRef.current, next);
    }
  };

  return (
    <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", padding: 12, borderRadius: 16, borderCurve: "continuous", backgroundColor: "#111318" }}>
      <Pressable onPress={togglePlay} style={{ backgroundColor: accentHex, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999 }}>
        <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12 }}>{playing ? "Stop Audio" : "Listen to Article"}</Text>
      </Pressable>
      <Text style={{ color: "#9CA3AF", fontSize: 11, fontVariant: ["tabular-nums"] }}>
        {chunks.length > 0 ? ` + "`Part ${chunkIdx + 1}/${chunks.length}`" + ` : "Ready"}
      </Text>
      <Pressable onPress={cycleRate} style={{ paddingHorizontal: 10, paddingVertical: 6, borderRadius: 999, backgroundColor: "rgba(255,255,255,0.1)" }}>
        <Text style={{ color: "#F1F2F6", fontWeight: "600", fontSize: 11, fontVariant: ["tabular-nums"] }}>{rate}x</Text>
      </Pressable>
    </View>
  );
}
`
}

func buildOfflineReaderTS() string {
	return `// SleekLocal Press2App — True Offline Reading Library (Persisted AsyncStorage + Featured Image Prefetch)
// Auth tokens remain strictly in expo-secure-store; non-sensitive article cache lives in AsyncStorage + memory.
import AsyncStorage from "@react-native-async-storage/async-storage";
import { Image } from "expo-image";

const STORAGE_KEY = "sleek_offline_articles_v1";

export interface CachedArticle {
  id: string;
  title: string;
  excerpt: string;
  body: string;
  featuredImage?: string;
  savedAt: string;
}

const memoryCache = new Map<string, CachedArticle>();
let hydrated = false;

export async function hydrateOfflineArticles(): Promise<CachedArticle[]> {
  if (!hydrated) {
    hydrated = true;
    try {
      const raw = await AsyncStorage.getItem(STORAGE_KEY);
      if (raw) {
        const list = JSON.parse(raw) as CachedArticle[];
        if (Array.isArray(list)) {
          for (const item of list) {
            if (item && item.id) memoryCache.set(String(item.id), item);
          }
        }
      }
    } catch {
      // Ignore corrupt storage
    }
  }
  return listCachedArticles();
}

async function persistCache(): Promise<void> {
  try {
    await AsyncStorage.setItem(STORAGE_KEY, JSON.stringify(listCachedArticles().slice(0, 50)));
  } catch {
    // Ignore quota errors
  }
}

export async function cacheArticleOffline(article: CachedArticle): Promise<CachedArticle> {
  memoryCache.set(String(article.id), article);
  await persistCache();
  if (article.featuredImage && article.featuredImage.startsWith("http")) {
    try {
      await Image.prefetch([article.featuredImage]);
    } catch {
      // Ignore image prefetch failure while offline
    }
  }
  return article;
}

export async function removeCachedArticle(id: string): Promise<void> {
  memoryCache.delete(String(id));
  await persistCache();
}

export function getCachedArticle(id: string): CachedArticle | undefined {
  return memoryCache.get(String(id));
}

export function listCachedArticles(): CachedArticle[] {
  return Array.from(memoryCache.values());
}

export function searchCachedArticles(query: string): CachedArticle[] {
  const q = query.trim().toLowerCase();
  if (!q) return listCachedArticles();
  return listCachedArticles().filter(
    (a) => a.title.toLowerCase().includes(q) || a.excerpt.toLowerCase().includes(q)
  );
}

export async function clearOfflineArticles(): Promise<void> {
  memoryCache.clear();
  await persistCache();
}
`
}

func buildDeleteAccountScreenTSX() string {
	return `// App Store Guideline 5.1.1(v) & Google Play Data Safety — 10-Second Countdown Delete Account
// Calls WAF-safe POST /wp-json/sleek/v1/account/delete (so Cloudflare/ModSecurity never 403s HTTP DELETE).
import React, { useEffect, useState } from "react";
import { Pressable, Text, TextInput, View } from "react-native";
import { deleteAccount, isOfflineSource } from "../api/storeApi";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function DeleteAccountScreen({ onDeleted }: { onDeleted?: () => void }) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.16)" : "#CBD5E1";
  const [password, setPassword] = useState("");
  const [countdown, setCountdown] = useState(10);
  const [status, setStatus] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (countdown <= 0) return;
    const t = setTimeout(() => setCountdown((c) => c - 1), 1000);
    return () => clearTimeout(t);
  }, [countdown]);

  const handleDelete = async () => {
    if (countdown > 0 || !password.trim() || busy) return;
    if (isOfflineSource()) {
      setStatus("Connect a live WordPress site with the Press2App Bridge to delete your account.");
      return;
    }
    setBusy(true);
    setStatus("");
    try {
      await deleteAccount(password);
      setStatus("Account permanently deleted.");
      onDeleted?.();
    } catch (err) {
      setStatus("Could not delete account: " + (err instanceof Error ? err.message : "Request failed."));
    } finally {
      setBusy(false);
    }
  };

  return (
    <View style={{ padding: 20, gap: 12 }}>
      <Text style={{ fontSize: 18, fontWeight: "700", color: "#DC2626" }}>Delete Account</Text>
      <Text style={{ fontSize: 13, color: tokens.muted, lineHeight: 20 }}>
        Enter your current password to permanently delete your mobile customer account. Order history is anonymized per privacy rules. Accounts with publishing or store admin roles are protected and cannot be deleted from mobile.
      </Text>
      <TextInput
        secureTextEntry
        placeholder="Confirm password"
        placeholderTextColor={tokens.muted}
        value={password}
        onChangeText={setPassword}
        style={{ borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 12, color: tokens.text, backgroundColor: tokens.card }}
      />
      <Pressable
        onPress={() => void handleDelete()}
        disabled={countdown > 0 || !password.trim() || busy}
        style={{
          backgroundColor: countdown > 0 ? "#94A3B8" : "#DC2626",
          paddingVertical: 12,
          borderRadius: 12,
          borderCurve: "continuous",
          alignItems: "center",
        }}
      >
        <Text style={{ color: "#FFFFFF", fontWeight: "700", fontVariant: ["tabular-nums"] }}>
          {countdown > 0 ? "Wait " + countdown + "s before confirming" : busy ? "Deleting..." : "Permanently Delete Account"}
        </Text>
      </Pressable>
      {status !== "" && <Text style={{ fontSize: 12.5, color: tokens.muted }}>{status}</Text>}
    </View>
  );
}
`
}

func buildOfflineBannerTSX() string {
	return `import React from "react";
import { Text, View } from "react-native";

export function OfflineBanner({ offline }: { offline: boolean }) {
  if (!offline) return null;
  return (
    <View style={{ backgroundColor: "#111318", paddingVertical: 8, paddingHorizontal: 14, alignItems: "center" }}>
      <Text style={{ color: "#F1F2F6", fontSize: 12, fontWeight: "600" }}>
        Offline Mode — Viewing cached products &amp; articles
      </Text>
    </View>
  );
}
`
}

func buildForceUpdateModalTSX() string {
	return `import React from "react";
import { Linking, Modal, Platform, Pressable, Text, View } from "react-native";

export function ForceUpdateModal({
  visible,
  minVersion,
  bundleId,
  storeUrl,
}: {
  visible: boolean;
  minVersion: string;
  bundleId?: string;
  storeUrl?: string;
}) {
  const cleanStoreUrl = storeUrl && storeUrl.trim().startsWith("https://") ? storeUrl.trim() : "";
  const playUrl = bundleId
    ? "https://play.google.com/store/apps/details?id=" + encodeURIComponent(bundleId)
    : "";
  const targetUrl = cleanStoreUrl || (Platform.OS === "android" ? playUrl : "");

  const handleUpdate = () => {
    if (!targetUrl) return;
    void Linking.openURL(targetUrl);
  };

  return (
    <Modal visible={visible} transparent animationType="fade">
      <View style={{ flex: 1, backgroundColor: "rgba(0,0,0,0.65)", justifyContent: "center", padding: 24 }}>
        <View style={{ backgroundColor: "#FFFFFF", borderRadius: 18, borderCurve: "continuous", padding: 20, gap: 12 }}>
          <Text style={{ fontSize: 17, fontWeight: "700", color: "#111318" }}>Update Required</Text>
          <Text style={{ fontSize: 13.5, color: "#525B6C", lineHeight: 20 }}>
            Please update to version {minVersion} or newer for the latest security and checkout improvements.
          </Text>
          {targetUrl !== "" ? (
            <Pressable
              onPress={handleUpdate}
              style={{ backgroundColor: "#0284C7", borderRadius: 12, borderCurve: "continuous", paddingVertical: 11, alignItems: "center" }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>Update Now</Text>
            </Pressable>
          ) : (
            <Text style={{ fontSize: 12.5, color: "#64748B", textAlign: "center" }}>
              Open the App Store to install version {minVersion}.
            </Text>
          )}
        </View>
      </View>
    </Modal>
  );
}
`
}

func buildReportCommentSheetTSX() string {
	return `// Apple App Store Guideline 1.2 UGC Moderation — Report Content & Block Author Sheet
import React, { useState } from "react";
import { Pressable, Text, TextInput, View } from "react-native";
import { blockAuthorName, isOfflineSource, submitUgcReport } from "../api/storeApi";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function ReportCommentSheet({
  targetId,
  targetType = "comment",
  authorName = "",
  onSubmitted,
  onBlocked,
}: {
  targetId: number;
  targetType?: "comment" | "post";
  authorName?: string;
  onSubmitted?: () => void;
  onBlocked?: (author: string) => void;
}) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.16)" : "#CBD5E1";
  const [reason, setReason] = useState("");
  const [sent, setSent] = useState(false);
  const [blocked, setBlocked] = useState(false);
  const [busy, setBusy] = useState(false);
  const [errorMsg, setErrorMsg] = useState("");

  const validTarget = Number.isInteger(targetId) && targetId > 0;

  const submitReport = async () => {
    if (!validTarget || !reason.trim() || busy) return;
    if (isOfflineSource()) {
      setErrorMsg("Connect a live WordPress site with the Press2App Bridge to submit moderation reports.");
      return;
    }
    setBusy(true);
    setErrorMsg("");
    try {
      await submitUgcReport(targetId, targetType, reason);
      setSent(true);
      onSubmitted?.();
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Could not submit report right now.");
    } finally {
      setBusy(false);
    }
  };

  const handleBlockAuthor = async () => {
    const cleanAuthor = authorName.trim();
    if (!cleanAuthor || blocked) return;
    await blockAuthorName(cleanAuthor);
    setBlocked(true);
    onBlocked?.(cleanAuthor);
  };

  return (
    <View style={{ padding: 16, gap: 10 }}>
      <Text style={{ fontWeight: "700", fontSize: 15, color: tokens.text }}>Report Inappropriate Content</Text>
      {!validTarget && (
        <Text style={{ fontSize: 12.5, color: "#DC2626" }}>
          Missing content reference ID — open this form from an article or comment.
        </Text>
      )}
      <TextInput
        placeholder="Describe why this content should be reviewed..."
        placeholderTextColor={tokens.muted}
        value={reason}
        onChangeText={setReason}
        multiline
        style={{ borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10, minHeight: 72, color: tokens.text, backgroundColor: tokens.card }}
      />
      {errorMsg !== "" && <Text style={{ fontSize: 12.5, color: "#DC2626" }}>{errorMsg}</Text>}
      <Pressable
        onPress={() => void submitReport()}
        disabled={busy || !validTarget || !reason.trim()}
        style={{
          backgroundColor: busy || !validTarget || !reason.trim() ? "#94A3B8" : tokens.accent,
          paddingVertical: 10,
          borderRadius: 10,
          borderCurve: "continuous",
          alignItems: "center",
        }}
      >
        <Text style={{ color: "#FFFFFF", fontWeight: "600" }}>
          {busy ? "Submitting..." : sent ? "Report Queued" : "Submit Report"}
        </Text>
      </Pressable>
      {authorName.trim() !== "" && (
        <Pressable
          onPress={() => void handleBlockAuthor()}
          disabled={blocked}
          style={{
            borderWidth: 1,
            borderColor: blocked ? "#94A3B8" : "#DC2626",
            paddingVertical: 10,
            borderRadius: 10,
            borderCurve: "continuous",
            alignItems: "center",
          }}
        >
          <Text style={{ color: blocked ? "#94A3B8" : "#DC2626", fontWeight: "600", fontSize: 13 }}>
            {blocked ? "Author Hidden on This Device" : "Hide All Comments from " + authorName.trim()}
          </Text>
        </Pressable>
      )}
    </View>
  );
}
`
}

func buildWellKnownFiles(proj AppProject) (aasaJSON string, assetLinksJSON string) {
	bundleID := SanitizeBundleID(proj.Publish.BundleID, proj.Slug)
	teamID := nonEmpty(proj.Publish.IOSTeamID, "TEAMID0000")
	appID := fmt.Sprintf("%s.%s", teamID, bundleID)

	aasaObj := map[string]any{
		"applinks": map[string]any{
			"details": []map[string]any{
				{
					"appIDs":     []string{appID},
					"components": []map[string]any{{"/": "/product/*"}, {"/": "/post/*"}},
				},
			},
		},
	}
	ab, _ := json.MarshalIndent(aasaObj, "", "  ")
	aasaJSON = string(ab) + "\n"

	fingerprints := []string{}
	if dbg := strings.TrimSpace(proj.Publish.AndroidSHA256Debug); dbg != "" {
		fingerprints = append(fingerprints, dbg)
	}
	if rel := strings.TrimSpace(proj.Publish.AndroidSHA256Release); rel != "" {
		fingerprints = append(fingerprints, rel)
	}
	if len(fingerprints) == 0 {
		fingerprints = []string{"00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00"}
	}
	alObj := []map[string]any{
		{
			"relation": []string{"delegate_permission/common.handle_all_urls"},
			"target": map[string]any{
				"namespace":                "android_app",
				"package_name":             bundleID,
				"sha256_cert_fingerprints": fingerprints,
			},
		},
	}
	alb, _ := json.MarshalIndent(alObj, "", "  ")
	assetLinksJSON = string(alb) + "\n"
	return aasaJSON, assetLinksJSON
}

func buildPermissionDisclosureModalTSX() string {
	return `// Google Play Prominent Disclosure & Apple 5.1.1 Pre-Prompt Permission Modal
// Explains clearly WHY Camera, Notifications, or Biometrics are needed BEFORE triggering the OS prompt.
import React from "react";
import { Modal, Pressable, Text, View } from "react-native";

export type DisclosurePermissionKind = "camera" | "notifications" | "biometrics";

const PERMISSION_COPY: Record<DisclosurePermissionKind, { title: string; reason: string; privacyNote: string }> = {
  camera: {
    title: "Camera Access for SKU & Barcode Scanning",
    reason: "Allow camera access so you can scan product barcodes in-store and jump directly to the product page.",
    privacyNote: "Camera frames are processed locally on your device and are never uploaded or stored.",
  },
  notifications: {
    title: "Order & Release Notifications",
    reason: "Enable notifications to receive real-time order shipping updates and new release alerts.",
    privacyNote: "Only an anonymized SHA-256 device token is registered with your store; turn off anytime in Settings.",
  },
  biometrics: {
    title: "Face ID / Fingerprint Quick Unlock",
    reason: "Use your device biometrics to protect your saved account session and speed up sign-in.",
    privacyNote: "Biometric data never leaves your phone's hardware Secure Enclave / Android Keystore.",
  },
};

export function PermissionDisclosureModal({
  visible,
  kind,
  accentHex = "#0284C7",
  onAccept,
  onDecline,
}: {
  visible: boolean;
  kind: DisclosurePermissionKind;
  accentHex?: string;
  onAccept: () => void;
  onDecline: () => void;
}) {
  const copy = PERMISSION_COPY[kind];
  return (
    <Modal visible={visible} transparent animationType="fade">
      <View style={{ flex: 1, backgroundColor: "rgba(8,9,12,0.62)", justifyContent: "center", padding: 24 }}>
        <View style={{ backgroundColor: "#FFFFFF", borderRadius: 20, borderCurve: "continuous", padding: 22, gap: 12 }}>
          <Text style={{ fontSize: 11, fontWeight: "700", letterSpacing: 0.6, textTransform: "uppercase", color: accentHex }}>
            Permission Disclosure
          </Text>
          <Text style={{ fontSize: 17, fontWeight: "700", color: "#111318" }}>{copy.title}</Text>
          <Text style={{ fontSize: 13.5, color: "#334155", lineHeight: 20 }}>{copy.reason}</Text>
          <Text style={{ fontSize: 12, color: "#64748B", lineHeight: 18 }}>{copy.privacyNote}</Text>
          <View style={{ flexDirection: "row", gap: 10, marginTop: 6 }}>
            <Pressable
              onPress={onDecline}
              style={{ flex: 1, paddingVertical: 11, borderRadius: 12, borderCurve: "continuous", borderWidth: 1, borderColor: "#CBD5E1", alignItems: "center" }}
            >
              <Text style={{ color: "#334155", fontWeight: "600", fontSize: 13.5 }}>Not Now</Text>
            </Pressable>
            <Pressable
              onPress={onAccept}
              style={{ flex: 1, paddingVertical: 11, borderRadius: 12, borderCurve: "continuous", backgroundColor: accentHex, alignItems: "center" }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 13.5 }}>Continue</Text>
            </Pressable>
          </View>
        </View>
      </View>
    </Modal>
  );
}
`
}

func buildStoreSubmissionPackMD(proj AppProject, flags FeatureFlags, manifest ModularManifest) string {
	siteBase := strings.TrimRight(strings.TrimSpace(proj.Source.WPURL), "/")
	if siteBase == "" {
		siteBase = "https://your-wordpress-site.com"
	}
	webDeleteURL := siteBase + "/?sleek_delete_account=1"
	bundleID := nonEmpty(proj.Publish.BundleID, "com.sleeklocal."+strings.ReplaceAll(proj.Slug, "-", ""))

	digitalGoodsSection := "- **Status:** Physical goods / local services / editorial content (exempt from Apple Guideline 3.1.1 IAP mandate).\n- Standard WooCommerce Store API + authenticated web checkout handoff is permitted."
	if flags.IsDigitalGoods {
		digitalGoodsSection = "- **ACTION REQUIRED (Apple Guideline 3.1.1 / Google Play Billing):** This app uses an LMS / Membership / Digital Goods blueprint.\n- Digital courses or memberships purchased inside an iOS/Android app MUST use Apple StoreKit / Google Play Billing, OR operate as a Reader App with zero in-app digital checkout links."
	}

	var enabledPerms []string
	if flags.EnableBarcode {
		enabledPerms = append(enabledPerms, "- **Camera (`NSCameraUsageDescription` / `CAMERA`):** Product barcode & SKU scanning only (pre-prompted via `PermissionDisclosureModal.tsx`).")
	}
	if flags.EnableBiometric {
		enabledPerms = append(enabledPerms, "- **Biometrics (`NSFaceIDUsageDescription` / `USE_BIOMETRIC`):** Optional on-device session lock (biometrics never leave hardware enclave).")
	}
	if flags.EnablePush {
		enabledPerms = append(enabledPerms, "- **Notifications (`POST_NOTIFICATIONS`):** Order & content alerts using SHA-256 hashed external IDs (zero PII in push registry).")
	}
	if len(enabledPerms) == 0 {
		enabledPerms = append(enabledPerms, "- **Zero sensitive OS permissions requested** (only standard `INTERNET` access).")
	}

	var depNames []string
	for _, d := range manifest.Dependencies {
		depNames = append(depNames, fmt.Sprintf("`%s@%s`", d.Name, d.Version))
	}

	return fmt.Sprintf(`# Store Submission Pack — %s

> Generated automatically by **SleekLocal Press2App** for **Expo SDK %s** (Android Target API %d / 16 KB page-size ready).

## 1. App Identity
- **App Name:** %s
- **Bundle ID / Android Package:** `+"`%s`"+`
- **Version:** %s (Build %d)
- **WordPress Origin:** %s
- **Web Account Deletion URL (Google Play Data Safety):** %s

---

## 2. Apple App Store Review Notes & Demo Account (Guideline 2.1)

Paste the following into **App Store Connect -> App Review Information -> Notes** (update demo credentials before submitting):

`+"```text"+`
Demo Customer Account (Non-Admin):
- Email / Username: reviewer-demo@your-domain.com
- Password: [REPLACE_WITH_DEMO_CUSTOMER_PASSWORD]

Review Walkthrough:
1. Launch app and browse native catalog/content tabs (offline cache enabled).
2. Sign in with the demo customer account above (tokens stored in iOS Keychain via expo-secure-store).
3. Test in-app Account Deletion under Profile -> Delete Account (10-second confirmation + password check).
4. Test UGC content reporting on any article/comment via the Report option.
`+"```"+`

---

## 3. Apple Guideline 3.1.1 (Digital vs. Physical Goods)
%s

---

## 4. Apple Privacy Manifest (`+"`PrivacyInfo.xcprivacy`"+` / ITMS-91053)
- Embedded automatically in `+"`app.json`"+` under `+"`expo.ios.privacyManifests`"+`.
- `+"`NSPrivacyTracking`"+`: `+"`false`"+` (no cross-app ad tracking SDKs bundled).
- Required Reason APIs declared: `+"`UserDefaults (CA92.1)`"+`, `+"`FileTimestamp (C617.1)`"+`, `+"`DiskSpace (E174.1)`"+`.

---

## 5. Google Play Data Safety & Permissions Auto-Summary
- **Data collected:** Account identifier / email (solely for App Functionality & login; encrypted in transit via HTTPS; never sold or used for cross-app tracking).
- **In-app account deletion:** Wired via `+"`src/core/compliance/DeleteAccountScreen.tsx`"+` -> `+"`DELETE /wp-json/sleek/v1/account`"+`.
- **External Web Account Deletion URL:** `+"`%s`"+` (served publicly by the MIT `+"`sleeklocal-press2app-bridge`"+` WordPress plugin).
- **Broad Storage Permissions:** `+"`READ_EXTERNAL_STORAGE`"+`, `+"`WRITE_EXTERNAL_STORAGE`"+`, and `+"`MANAGE_EXTERNAL_STORAGE`"+` are explicitly blocked (`+"`android.blockedPermissions`"+`).
- **Active Permissions:**
%s

### Exact Bundled SDKs (%d Packages, Zero Unused Bloat)
%s

---

## 6. Google Play 2026 Release Checklist
1. **Target API 36 (Android 16):** Pre-configured in `+"`app.json`"+` via `+"`expo-build-properties`"+` (`+"`compileSdkVersion: 36`"+`, `+"`targetSdkVersion: 36`"+`).
2. **16 KB Memory Page Size:** Pre-aligned via Expo SDK %s + React Native `+"`0.88.2`"+` + Android NDK `+"`%s`"+`.
3. **Personal Developer Account Closed Testing Rule:** If publishing under a personal Google Play Console account created after Nov 2023, recruit **at least 12 opted-in testers continuously for 14 days** on a Closed Testing track before applying for Production access.
4. **Verify Deep Links:** Upload `+"`server_files/.well-known/apple-app-site-association`"+` and `+"`server_files/.well-known/assetlinks.json`"+` (or paste them into WP Admin -> Settings -> SleekLocal Press2App).
`,
		proj.Name, TargetExpoSDK, TargetAndroidAPI,
		proj.Name, bundleID, nonEmpty(proj.Publish.Version, "1.0.0"), proj.Publish.BuildNumber,
		siteBase, webDeleteURL,
		digitalGoodsSection,
		webDeleteURL,
		strings.Join(enabledPerms, "\n"),
		manifest.TotalDependencies,
		strings.Join(depNames, ", "),
		TargetExpoSDK, TargetAndroidNDK,
	)
}

// buildHapticsUtilTS emits src/core/utils/haptics.ts.
// Imports expo-haptics ONLY when EnableHaptics is true so zero unused packages are ever bundled.
func buildHapticsUtilTS(enabled bool) string {
	if !enabled {
		return `// Haptics disabled — zero expo-haptics dependency bundled.
export function triggerImpact(): void {}
export function triggerSuccess(): void {}
`
	}
	return `// Tactile Haptics helper powered by expo-haptics (emitted when EnableHaptics=true).
import { Platform } from "react-native";
import * as Haptics from "expo-haptics";

export function triggerImpact(): void {
  if (Platform.OS === "web") return;
  void Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Light).catch(() => {});
}

export function triggerSuccess(): void {
  if (Platform.OS === "web") return;
  void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success).catch(() => {});
}
`
}

// buildShareUtilTS emits src/core/utils/share.ts.
// Imports expo-sharing ONLY when EnableSharing is true; falls back to RN Share safely.
func buildShareUtilTS(enabled bool) string {
	if !enabled {
		return `// Standard React Native Share helper (zero expo-sharing dependency bundled).
import { Share } from "react-native";

export async function shareContent(opts: { title?: string; message: string; url?: string }): Promise<void> {
  try {
    const fullMsg = opts.url ? opts.message + "\n" + opts.url : opts.message;
    await Share.share({ title: opts.title, message: fullMsg, url: opts.url });
  } catch {
    // Ignore user share dismiss
  }
}
`
	}
	return `// Native Share helper using expo-sharing availability check + React Native Share sheet (emitted when EnableSharing=true).
import { Share } from "react-native";
import * as Sharing from "expo-sharing";

export async function shareContent(opts: { title?: string; message: string; url?: string; fileUri?: string }): Promise<void> {
  try {
    if (opts.fileUri && (await Sharing.isAvailableAsync())) {
      await Sharing.shareAsync(opts.fileUri, { dialogTitle: opts.title || "Share" });
      return;
    }
    const fullMsg = opts.url ? opts.message + "\n" + opts.url : opts.message;
    await Share.share({ title: opts.title, message: fullMsg, url: opts.url });
  } catch {
    // Ignore user share dismiss
  }
}
`
}

// buildPushUtilTSX emits src/core/utils/push.tsx.
// Emitted ONLY when EnablePush is true. Gates expo-notifications permission behind PermissionDisclosureModal,
// checks eas.projectId cleanly, retrieves getExpoPushTokenAsync({ projectId }), and registers with POST /wp-json/sleek/v1/push/register.
func buildPushUtilTSX() string {
	return `// SleekLocal Press2App — Expo Push Alerts Registration (gated by PermissionDisclosureModal)
import React, { useState } from "react";
import { Platform, Pressable, Text, View } from "react-native";
import AsyncStorage from "@react-native-async-storage/async-storage";
import Constants from "expo-constants";
import * as Notifications from "expo-notifications";
import { isOfflineSource, registerPushToken } from "../api/storeApi";
import { PermissionDisclosureModal } from "../compliance/PermissionDisclosureModal";
import { useThemeTokens } from "../../hooks/useThemeTokens";

const DEVICE_ID_KEY = "sleek_push_device_id_v1";

async function getOrCreateDeviceId(): Promise<string> {
  try {
    const existing = await AsyncStorage.getItem(DEVICE_ID_KEY);
    if (existing && existing.length >= 12) return existing;
    const fresh = "sleekdev_" + Math.random().toString(36).slice(2) + Date.now().toString(36);
    await AsyncStorage.setItem(DEVICE_ID_KEY, fresh);
    return fresh;
  } catch {
    return "sleekdev_fallback_" + Date.now().toString(36);
  }
}

export async function requestAndRegisterPushAlerts(): Promise<{ ok: boolean; message: string }> {
  if (Platform.OS === "web") {
    return { ok: false, message: "Push notifications are available on iOS and Android devices." };
  }
  if (isOfflineSource()) {
    return { ok: false, message: "Connect a live WordPress site with the Press2App Bridge to register push alerts." };
  }
  const perms = await Notifications.requestPermissionsAsync();
  if (perms.status !== "granted") {
    return { ok: false, message: "Notification permission was not granted." };
  }
  const projectId =
    (Constants.expoConfig?.extra as { eas?: { projectId?: string } } | undefined)?.eas?.projectId ||
    (Constants.easConfig as { projectId?: string } | null | undefined)?.projectId ||
    "";
  if (!projectId.trim()) {
    return {
      ok: false,
      message: "Push alerts need an Expo EAS Project ID configured in Publish settings before running in a standalone build.",
    };
  }
  const tokenRes = await Notifications.getExpoPushTokenAsync({ projectId: projectId.trim() });
  const expoToken = tokenRes.data;
  const deviceId = await getOrCreateDeviceId();
  await registerPushToken(expoToken, "expo", deviceId);
  return { ok: true, message: "Order & release alerts enabled on this device." };
}

export function PushRegistrationCard() {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";
  const [showDisclosure, setShowDisclosure] = useState(false);
  const [busy, setBusy] = useState(false);
  const [statusMsg, setStatusMsg] = useState("");

  const handleConfirm = async () => {
    setShowDisclosure(false);
    setBusy(true);
    setStatusMsg("");
    try {
      const res = await requestAndRegisterPushAlerts();
      setStatusMsg(res.message);
    } catch (err) {
      setStatusMsg(err instanceof Error ? err.message : "Could not enable push alerts.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <View
      style={{
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous",
        borderWidth: 1,
        borderColor: borderCol,
        padding: 14,
        gap: 8,
      }}
    >
      <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>Order &amp; Release Alerts</Text>
      <Text style={{ fontSize: 12.5, color: tokens.muted, lineHeight: 18 }}>
        Get real-time push alerts when your order ships or new updates drop.
      </Text>
      <Pressable
        disabled={busy}
        onPress={() => setShowDisclosure(true)}
        style={{
          alignSelf: "flex-start",
          backgroundColor: tokens.accent,
          paddingHorizontal: 14,
          paddingVertical: 9,
          borderRadius: 10,
          borderCurve: "continuous",
        }}
      >
        <Text style={{ color: "#FFFFFF", fontSize: 12.5, fontWeight: "700" }}>
          {busy ? "Enabling..." : "Enable Push Alerts"}
        </Text>
      </Pressable>
      {statusMsg !== "" && <Text style={{ fontSize: 12, color: tokens.muted }}>{statusMsg}</Text>}
      <PermissionDisclosureModal
        visible={showDisclosure}
        kind="notifications"
        accentHex={tokens.accent}
        onDecline={() => setShowDisclosure(false)}
        onAccept={() => void handleConfirm()}
      />
    </View>
  );
}
`
}

// buildAudioEpisodeBarTSX emits src/core/components/AudioEpisodeBar.tsx.
// Emitted ONLY when EnableAudio is true. Uses modern Expo SDK 58 expo-audio (never deprecated expo-av).
func buildAudioEpisodeBarTSX() string {
	return `// SleekLocal Press2App — Modern Expo SDK 58 Audio Episode Player Bar (expo-audio)
import React from "react";
import { Pressable, Text, View } from "react-native";
import { useAudioPlayer, useAudioPlayerStatus } from "expo-audio";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function extractAudioUrlFromHtml(html: string): string {
  const m = (html || "").match(/https?:\/\/[^\s"'<>]+\.(?:mp3|m4a|aac|wav|ogg)(?:\?[^\s"'<>]*)?/i);
  return m && m[0] ? m[0] : "";
}

function formatClock(sec: number): string {
  const s = Math.max(0, Math.floor(sec || 0));
  const m = Math.floor(s / 60);
  const rem = s % 60;
  return m + ":" + (rem < 10 ? "0" : "") + rem;
}

export function AudioEpisodeBar({ title, audioUrl }: { title: string; audioUrl: string }) {
  const tokens = useThemeTokens();
  const player = useAudioPlayer(audioUrl ? { uri: audioUrl } : null);
  const status = useAudioPlayerStatus(player);

  if (!audioUrl) return null;

  const isPlaying = Boolean(status.playing);
  const current = typeof status.currentTime === "number" ? status.currentTime : 0;
  const duration = typeof status.duration === "number" ? status.duration : 0;

  const togglePlay = () => {
    if (isPlaying) {
      player.pause();
    } else {
      player.play();
    }
  };

  return (
    <View
      style={{
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "space-between",
        gap: 10,
        padding: 12,
        borderRadius: 14,
        borderCurve: "continuous",
        backgroundColor: tokens.isDark ? "#1C2029" : "#0F172A",
      }}
    >
      <Pressable
        onPress={togglePlay}
        style={{ backgroundColor: tokens.accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999 }}
      >
        <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>
          {isPlaying ? "Pause" : "Play Audio"}
        </Text>
      </Pressable>
      <View style={{ flex: 1 }}>
        <Text style={{ color: "#F8FAFC", fontSize: 12.5, fontWeight: "700" }} numberOfLines={1}>
          {title}
        </Text>
        <Text style={{ color: "#94A3B8", fontSize: 11, fontVariant: ["tabular-nums"] }}>
          {formatClock(current)}{duration > 0 ? " / " + formatClock(duration) : ""}
        </Text>
      </View>
    </View>
  );
}
`
}
