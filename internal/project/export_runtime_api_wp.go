package project

const storeApiTmplEndpoints = `export async function fetchStoreProductsPage(opts: ProductQueryOptions = {}): Promise<PaginatedResult<StoreProduct>> {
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
  if (opts.attributes && opts.attributes.length > 0) {
    opts.attributes.forEach((pair, idx) => {
      if (pair.attribute && pair.term) {
        params.set("attributes[" + idx + "][attribute]", pair.attribute);
        params.set("attributes[" + idx + "][slug]", pair.term);
        params.set("attributes[" + idx + "][operator]", "in");
      }
    });
  }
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

let NON_ALNUM_ATTR_RE: RegExp;
try {
  NON_ALNUM_ATTR_RE = new RegExp("[^\\p{L}\\p{N}-]", "gu");
} catch {
  NON_ALNUM_ATTR_RE = /[^a-z0-9-]/g;
}

export function normalizeAttrKey(raw: string): string {
  return decodeHtmlEntities(raw || "")
    .trim()
    .toLowerCase()
    .replace(/^attribute_/, "")
    .replace(/^pa_/, "")
    .replace(/[\s_]+/g, "-")
    .replace(NON_ALNUM_ATTR_RE, "");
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
          currency_prefix: v.currency_prefix ? decodeHtmlEntities(v.currency_prefix) : undefined,
          currency_suffix: v.currency_suffix ? decodeHtmlEntities(v.currency_suffix) : undefined,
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

  // Cap zero-plugin fallback variation hydration at 24 items (in batches of 4) to prevent N+1 HTTP storms
  // when the companion Bridge plugin is not installed.
  const rawVars = (prod.variations || []).slice(0, 24);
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
      currency_minor_unit: minorUnit,
      currency_prefix: priceSrc.currency_prefix,
      currency_suffix: priceSrc.currency_suffix,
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

export async function fetchStoreCollectionData(lang?: string): Promise<StoreAttributeFacet[]> {
  if (isOfflineSource()) return [];
  try {
    const attrRes = await fetch(baseUrl() + "/wp-json/wc/store/v1/products/attributes", {
      headers: await storeHeaders(),
    });
    if (!attrRes.ok) return [];
    const rawAttrs = await safeJson<Array<{ id: number; name: string; taxonomy: string }>>(attrRes);
    const topAttrs = (Array.isArray(rawAttrs) ? rawAttrs : []).filter((a) => a.taxonomy).slice(0, 2);
    if (topAttrs.length === 0) return [];

    const qs = new URLSearchParams();
    topAttrs.forEach((a, idx) => {
      qs.set("calculate_attribute_counts[" + idx + "][taxonomy]", a.taxonomy);
      qs.set("calculate_attribute_counts[" + idx + "][query_type]", "or");
    });
    appendLangParam(qs, lang);
    const colRes = await fetch(baseUrl() + "/wp-json/wc/store/v1/products/collection-data?" + qs.toString(), {
      headers: await storeHeaders(),
    });
    const colData = colRes.ok
      ? await safeJson<{ attribute_counts?: Array<{ term: number; count: number }> }>(colRes).catch(() => ({ attribute_counts: [] }))
      : { attribute_counts: [] };
    const countMap = new Map<number, number>();
    for (const c of colData.attribute_counts || []) {
      countMap.set(c.term, c.count);
    }

    const facets: StoreAttributeFacet[] = [];
    for (const attr of topAttrs) {
      const termRes = await fetch(
        baseUrl() + "/wp-json/wc/store/v1/products/attributes/" + attr.id + "/terms?per_page=12&hide_empty=true",
        { headers: await storeHeaders() }
      ).catch(() => null);
      if (!termRes || !termRes.ok) continue;
      const rawTerms = await safeJson<Array<{ id: number; name: string; slug: string; count?: number }>>(termRes).catch(() => []);
      const terms = (Array.isArray(rawTerms) ? rawTerms : [])
        .map((t) => ({
          slug: t.slug,
          name: decodeHtmlEntities(t.name || t.slug),
          count: countMap.get(t.id) ?? (t.count || 0),
        }))
        .filter((t) => t.slug && t.name);
      if (terms.length > 0) {
        facets.push({
          taxonomy: attr.taxonomy,
          name: decodeHtmlEntities(attr.name || attr.taxonomy),
          terms: terms.slice(0, 8),
        });
      }
    }
    return facets;
  } catch {
    return [];
  }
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

export async function fetchProductDetailExtra(productId: number): Promise<ProductDetailExtra | null> {
  if (isOfflineSource() || productId <= 0) {
    return null;
  }
  try {
    const res = await fetch(baseUrl() + "/wp-json/sleek/v1/products/" + encodeURIComponent(String(productId)) + "/detail", {
      headers: { Accept: "application/json" },
    });
    if (!res.ok) return null;
    const data = await safeJson<ProductDetailExtra>(res);
    return {
      ...data,
      additional_info: Array.isArray(data.additional_info)
        ? data.additional_info.map((row) => ({
            label: decodeHtmlEntities(row.label || ""),
            value: decodeHtmlEntities(row.value || ""),
          }))
        : [],
      tags: Array.isArray(data.tags)
        ? data.tags.map((t) => ({ ...t, name: decodeHtmlEntities(t.name || "") }))
        : [],
      price_range: data.price_range
        ? {
            ...data.price_range,
            currency_symbol: decodeHtmlEntities(data.price_range.currency_symbol || "$"),
          }
        : null,
    };
  } catch {
    return null;
  }
}

export async function submitProductReview(
  productId: number,
  payload: SubmitProductReviewPayload
): Promise<SubmitProductReviewResult> {
  if (isOfflineSource()) {
    throw new Error("Connect a live WordPress store to submit reviews.");
  }
  const body = JSON.stringify({
    rating: Math.max(1, Math.min(5, Math.round(payload.rating))),
    review: (payload.review || "").trim(),
    author_name: (payload.author_name || "").trim() || undefined,
    author_email: (payload.author_email || "").trim() || undefined,
  });
  const loggedIn = await hasStoredSession();
  if (loggedIn) {
    const { data } = await authBridgeFetch<SubmitProductReviewResult>(
      "/wp-json/sleek/v1/products/" + encodeURIComponent(String(productId)) + "/reviews",
      { method: "POST", body }
    );
    return data;
  }
  const res = await fetch(
    baseUrl() + "/wp-json/sleek/v1/products/" + encodeURIComponent(String(productId)) + "/reviews",
    {
      method: "POST",
      headers: { Accept: "application/json", "Content-Type": "application/json" },
      body,
    }
  );
  return safeJson<SubmitProductReviewResult>(res);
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
    const state = await readOfflineDemoCartState();
    return buildOfflineDemoCart(state);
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
    await clearStoredAuthTokens(true);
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

export async function lookupBarcodeSKU(sku: string): Promise<{ id: number; parent_id?: number; title: string; slug: string; price: string }> {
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
): Promise<{ user: AuthUser; cart_merged?: boolean }> {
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
  const data = await safeJson<{ access_token: string; refresh_token: string; user: AuthUser; cart_merged?: boolean }>(res);
  await safeSetSecure(JWT_ACCESS_KEY, data.access_token);
  await safeSetSecure(JWT_REFRESH_KEY, data.refresh_token);
  await safeSetSecure(JWT_USER_ID_KEY, String(data.user.id));
  return { user: data.user, cart_merged: data.cart_merged };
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

const SAFE_CPT_SLUG_RE = /^[a-z0-9][a-z0-9_-]{0,47}$/;

function pickListingMetaString(obj: Record<string, unknown> | undefined, keys: string[]): string {
  if (!obj || typeof obj !== "object") return "";
  for (const k of keys) {
    const val = obj[k];
    if (typeof val === "string" && val.trim() !== "") return decodeHtmlEntities(stripHtml(val)).trim();
    if (typeof val === "number" && Number.isFinite(val)) return String(val);
  }
  return "";
}

export async function fetchWordPressCPTPage(
  cptSlug: string,
  opts: PostQueryOptions = {}
): Promise<PaginatedResult<WordPressPost>> {
  const page = opts.page && opts.page > 0 ? opts.page : 1;
  const perPage = opts.perPage && opts.perPage > 0 ? opts.perPage : 8;
  const cleanSlug = (cptSlug || "").trim().toLowerCase();
  if (isOfflineSource() || !SAFE_CPT_SLUG_RE.test(cleanSlug)) {
    return { items: [], total: 0, totalPages: 1, page, hasMore: false };
  }
  const params = new URLSearchParams({
    page: String(page),
    per_page: String(perPage),
    _embed: "wp:featuredmedia,author,wp:term",
  });
  if (opts.search && opts.search.trim()) params.set("search", opts.search.trim());
  appendLangParam(params, opts.lang);

  const res = await fetch(baseUrl() + "/wp-json/wp/v2/" + cleanSlug + "?" + params.toString(), {
    headers: { Accept: "application/json" },
    signal: opts.signal,
  });
  const raw = await safeJson<WordPressPost[]>(res);
  const items = (Array.isArray(raw) ? raw : []).map((entry) => {
    const norm = normalizePost(entry);
    const metaSource = (entry.acf && typeof entry.acf === "object" ? entry.acf : entry.meta) as
      | Record<string, unknown>
      | undefined;
    const price = pickListingMetaString(metaSource, ["price", "listing_price", "fave_property_price", "property_price", "rate", "cost"]);
    const location = pickListingMetaString(metaSource, ["location", "address", "city", "fave_property_address", "property_address", "neighborhood"]);
    const specs: string[] = [];
    const beds = pickListingMetaString(metaSource, ["bedrooms", "beds", "fave_property_bedrooms"]);
    if (beds) specs.push(beds + " Beds");
    const baths = pickListingMetaString(metaSource, ["bathrooms", "baths", "fave_property_bathrooms"]);
    if (baths) specs.push(baths + " Baths");
    const area = pickListingMetaString(metaSource, ["area", "sqft", "size", "fave_property_size", "mileage", "duration"]);
    if (area) specs.push(area);
    return {
      ...norm,
      listing_price: price || undefined,
      listing_location: location || undefined,
      listing_specs: specs.length > 0 ? specs.slice(0, 3) : undefined,
    };
  });
  return parsePagination(items, res.headers, page, perPage);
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

export async function fetchWordPressPageBySlug(slug: string, pageId?: number): Promise<WordPressPage | null> {
  if (isOfflineSource()) return null;
  try {
    if (pageId && pageId > 0) {
      const resById = await fetch(baseUrl() + "/wp-json/wp/v2/pages/" + encodeURIComponent(String(pageId)), {
        headers: { Accept: "application/json" },
      });
      if (resById.ok) {
        const pg = await safeJson<WordPressPage>(resById);
        return {
          ...pg,
          title: { rendered: decodeHtmlEntities(stripHtml(pg.title?.rendered || "")) },
          content: { rendered: pg.content?.rendered || "" },
        };
      }
    }
    const cleanSlug = (slug || "").trim().replace(/^\/+|\/+$/g, "");
    if (!cleanSlug) return null;
    const params = new URLSearchParams({ slug: cleanSlug, per_page: "1" });
    const res = await fetch(baseUrl() + "/wp-json/wp/v2/pages?" + params.toString(), {
      headers: { Accept: "application/json" },
    });
    if (!res.ok) return null;
    const list = await safeJson<WordPressPage[]>(res);
    if (!Array.isArray(list) || list.length === 0) return null;
    const pg = list[0];
    return {
      ...pg,
      title: { rendered: decodeHtmlEntities(stripHtml(pg.title?.rendered || "")) },
      content: { rendered: pg.content?.rendered || "" },
    };
  } catch {
    return null;
  }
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
  if (isOfflineSource()) {
    throw new Error("Connect your live WordPress site to post comments.");
  }
  const trimmed = content.trim();
  const loggedIn = await hasStoredSession();
  if (loggedIn) {
    try {
      const { data: created } = await authBridgeFetch<WordPressComment>("/wp-json/sleek/v1/comments", {
        method: "POST",
        body: JSON.stringify({
          post: postId,
          content: trimmed,
          parent: parentId,
        }),
      });
      const st = created.status === "hold" ? "hold" : "approved";
      return {
        status: st,
        comment: {
          ...created,
          author_name: decodeHtmlEntities(created.author_name || authorName || "You"),
          content: { rendered: stripHtml(created.content?.rendered || trimmed) },
        },
      };
    } catch (err) {
      const errObj = err as Error & { status?: number; code?: string };
      if (errObj?.status === 409) {
        throw new Error("Duplicate comment detected — it looks like you already posted this.");
      }
      // Only fall back to public /wp/v2/comments when connected to an older Bridge without /sleek/v1/comments.
      if (errObj?.status !== 404 && errObj?.code !== "rest_no_route") {
        throw err;
      }
    }
  }

  const body: Record<string, unknown> = {
    post: postId,
    content: trimmed,
    parent: parentId,
  };
  if (authorName && authorName.trim()) body.author_name = authorName.trim();
  if (authorEmail && authorEmail.trim()) body.author_email = authorEmail.trim();

  // Never attach Bridge JWT Authorization or WooCommerce Nonce headers to public /wp/v2/comments.
  const res = await fetch(baseUrl() + "/wp-json/wp/v2/comments", {
    method: "POST",
    headers: { Accept: "application/json", "Content-Type": "application/json" },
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
      content: { rendered: stripHtml(created.content?.rendered || trimmed) },
    },
  };
}

export const SAMPLE_PRODUCTS: StoreProduct[] = [
  {
    id: 1,
    name: "Tailored Wool Trench Coat",
    slug: "fashion-trench",
    type: "simple",
    sku: "DEMO-001",
    short_description: "Structured double-breasted wool blend trench built for crisp everyday layering.",
    description:
      "<p>Crafted from a breathable Italian wool blend with clean modern tailoring and storm-flap detailing. Connect your live WooCommerce store in Step 1 to stream real inventory automatically.</p><ul><li>Soft satin half-lining for effortless layering</li><li>Verified quality materials and easy 30-day returns</li></ul>",
    average_rating: "4.9",
    review_count: 34,
    on_sale: true,
    is_in_stock: true,
    categories: [{ id: 101, name: "Apparel", slug: "apparel" }],
    attributes: [
      { id: 1, name: "Color", taxonomy: "pa_color", terms: [{ name: "Camel", slug: "camel" }, { name: "Charcoal", slug: "charcoal" }] },
      { id: 2, name: "Size", taxonomy: "pa_size", terms: [{ name: "S", slug: "s" }, { name: "M", slug: "m" }, { name: "L", slug: "l" }] },
    ],
    prices: { price: "14800", regular_price: "18500", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
  {
    id: 2,
    name: "CloudStride Runner Sneakers",
    slug: "sneakers",
    type: "simple",
    sku: "DEMO-002",
    short_description: "Featherlight knit running sneakers with responsive dual-density cushioning.",
    description:
      "<p>Engineered for all-day comfort with a breathable engineered mesh upper and grippy outsole. Connect your live store to display your full footwear catalog and variations.</p><ul><li>Ultra-light 235g midsole geometry</li><li>Removable anatomical insole</li></ul>",
    average_rating: "4.8",
    review_count: 28,
    on_sale: false,
    is_in_stock: true,
    categories: [{ id: 102, name: "Footwear", slug: "footwear" }],
    attributes: [
      { id: 1, name: "Color", taxonomy: "pa_color", terms: [{ name: "Chalk", slug: "chalk" }, { name: "Slate", slug: "slate" }] },
      { id: 2, name: "Size", taxonomy: "pa_size", terms: [{ name: "US 8", slug: "us-8" }, { name: "US 9", slug: "us-9" }, { name: "US 10", slug: "us-10" }] },
    ],
    prices: { price: "11200", regular_price: "11200", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
  {
    id: 3,
    name: "Apex Titanium Smartwatch",
    slug: "smartwatch",
    type: "simple",
    sku: "DEMO-003",
    short_description: "Sapphire-glass GPS smartwatch with 10-day battery and live health metrics.",
    description:
      "<p>Brushed Grade-5 titanium case with bright AMOLED display, swim-proof 5ATM rating, and effortless notification sync.</p><ul><li>10-day battery life on a single charge</li><li>Interchangeable fluoroelastomer and leather bands</li></ul>",
    average_rating: "4.9",
    review_count: 41,
    on_sale: true,
    is_in_stock: true,
    categories: [{ id: 103, name: "Accessories", slug: "accessories" }],
    attributes: [
      { id: 3, name: "Finish", taxonomy: "pa_finish", terms: [{ name: "Natural Titanium", slug: "titanium" }, { name: "Obsidian", slug: "obsidian" }] },
    ],
    prices: { price: "18900", regular_price: "22900", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
  {
    id: 4,
    name: "Studio ANC Wireless Headphones",
    slug: "headphones",
    type: "simple",
    sku: "DEMO-004",
    short_description: "Reference-grade active noise cancellation with 45 hours of playback.",
    description:
      "<p>Custom 40mm acoustic drivers tuned for warm lows and crisp vocal clarity, wrapped in memory-foam ear cushions.</p><ul><li>Adaptive noise cancellation + transparency mode</li><li>USB-C fast charge: 10 min gives 5 hours</li></ul>",
    average_rating: "4.8",
    review_count: 19,
    on_sale: false,
    is_in_stock: true,
    categories: [{ id: 104, name: "Audio", slug: "audio" }],
    attributes: [
      { id: 1, name: "Color", taxonomy: "pa_color", terms: [{ name: "Matte Black", slug: "black" }, { name: "Silver Mist", slug: "silver" }] },
    ],
    prices: { price: "15900", regular_price: "15900", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
  {
    id: 5,
    name: "Everyday Minimal Crossbody Sling",
    slug: "sling",
    type: "simple",
    sku: "DEMO-005",
    short_description: "Weather-resistant ballistic nylon sling with magnetic quick-release buckle.",
    description:
      "<p>Compact 4L organizer built for daily essentials, phone, passport, and compact camera with dedicated microfiber-lined pocket.</p><ul><li>Water-repellent YKK AquaGuard zippers</li><li>Ambidextrous padded strap</li></ul>",
    average_rating: "4.7",
    review_count: 16,
    on_sale: true,
    is_in_stock: true,
    categories: [{ id: 103, name: "Accessories", slug: "accessories" }],
    attributes: [
      { id: 1, name: "Color", taxonomy: "pa_color", terms: [{ name: "Jet Black", slug: "jet-black" }, { name: "Olive", slug: "olive" }] },
    ],
    prices: { price: "6400", regular_price: "7800", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
  {
    id: 6,
    name: "Artisan Ceramic Pour-Over Set",
    slug: "pourover",
    type: "simple",
    sku: "DEMO-006",
    short_description: "Hand-glazed stoneware dripper and carafe crafted for clean morning rituals.",
    description:
      "<p>Precision-ribbed ceramic cone promotes even extraction and heat retention for bright, balanced cups every morning.</p><ul><li>Dishwasher-safe matte stoneware glaze</li><li>Includes 40 unbleached paper filters</li></ul>",
    average_rating: "4.9",
    review_count: 22,
    on_sale: false,
    is_in_stock: true,
    categories: [{ id: 105, name: "Home & Lifestyle", slug: "home" }],
    attributes: [
      { id: 3, name: "Finish", taxonomy: "pa_finish", terms: [{ name: "Ivory Stone", slug: "ivory" }, { name: "Matte Charcoal", slug: "charcoal" }] },
    ],
    prices: { price: "4200", regular_price: "4200", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
];

export const SAMPLE_POSTS: WordPressPost[] = [
  {
    id: 1,
    date: "2026-01-15T10:00:00",
    title: { rendered: "Welcome to Your Offline Sample Reader" },
    excerpt: { rendered: "Connect a live WordPress URL in Step 1 to stream real posts, Gutenberg blocks, and comments." },
    content: {
      rendered:
        "<p>This offline sample article lets you verify typography, Gutenberg block rendering, offline caching, and navigation before connecting a live WordPress site.</p><blockquote><p>Connect your live WordPress site anytime to stream real editorial posts, featured photography, and threaded reader comments.</p></blockquote><p>All layout choices, theme colors, and reading controls carry straight through to your connected site.</p>",
    },
  },
  {
    id: 2,
    date: "2026-01-12T09:30:00",
    title: { rendered: "Designing Calm Mobile Reading Experiences" },
    excerpt: { rendered: "Clean typography, fast image caching, and distraction-free article layouts built for mobile." },
    content: {
      rendered:
        "<p>Readers stay longer when articles open instantly with generous line height, clear hierarchy, and reliable offline support.</p><p>Connect your WordPress site in Step 1 to populate this archive with your own published posts.</p>",
    },
  },
];

export function findSampleProduct(idOrSlug: number | string): StoreProduct {
  const num = typeof idOrSlug === "number" ? idOrSlug : parseInt(String(idOrSlug || "0"), 10);
  if (Number.isFinite(num) && num > 0) {
    const byId = SAMPLE_PRODUCTS.find((p) => p.id === num);
    if (byId) return byId;
  }
  const slug = String(idOrSlug || "").trim().toLowerCase();
  if (slug) {
    const bySlug = SAMPLE_PRODUCTS.find((p) => p.slug.toLowerCase() === slug);
    if (bySlug) return bySlug;
  }
  return SAMPLE_PRODUCTS[0];
}

export function findSamplePost(idOrSlug: number | string): WordPressPost {
  const num = typeof idOrSlug === "number" ? idOrSlug : parseInt(String(idOrSlug || "0"), 10);
  if (Number.isFinite(num) && num > 0) {
    const byId = SAMPLE_POSTS.find((p) => p.id === num);
    if (byId) return byId;
  }
  return SAMPLE_POSTS[0];
}
`
