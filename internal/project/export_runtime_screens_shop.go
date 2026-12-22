package project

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
import { resolveDeepLinkTargetAsync, resolveTabRoute } from "../../core/utils/deepLinks";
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
  const rawId = String(id || "").trim();
  const numericId = /^\d+$/.test(rawId) ? parseInt(rawId, 10) : 0;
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
    if (!rawId || isOfflineSource()) {
      setLoading(false);
      return;
    }
    setLoading(true);
    setError("");
    void (async () => {
      try {
        let targetId = numericId;
        if (targetId <= 0) {
          const resolved = await resolveDeepLinkTargetAsync("/product/" + rawId);
          if (resolved && resolved.kind === "product" && resolved.id > 0) {
            targetId = resolved.id;
          }
        }
        if (!active) return;
        if (targetId <= 0) {
          setError("Could not resolve product link.");
          return;
        }
        recordRecentProduct(targetId);
        const prod = await fetchStoreProduct(targetId, lang);
        if (!active) return;
        setProduct(prod);
        const initMinQty = prod.add_to_cart?.minimum || 1;
        setQty(prod.sold_individually ? 1 : initMinQty);

        if (prod.type === "variable") {
          const mat = await fetchProductVariations(prod.id).catch(() => null);
          if (!active) return;
          if (mat) {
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
        }

        if (prod.type === "grouped" && prod.grouped_products && prod.grouped_products.length > 0) {
          const kids = await fetchStoreProductsPage({ include: prod.grouped_products, perPage: 50, lang }).catch(() => ({ items: [] as StoreProduct[] }));
          if (active) setGroupedChildren(kids.items);
        }

        const rev = await fetchProductReviews(prod.id, 1, 10).catch(() => ({ items: [] as ProductReview[], hasMore: false }));
        if (active) {
          setReviews(rev.items);
          setReviewsPage(1);
          setReviewsHasMore(rev.hasMore);
        }

        const catId = prod.categories?.[0]?.id;
        if (catId) {
          const rel = await fetchStoreProductsPage({ category: catId, perPage: 6, lang }).catch(() => ({ items: [] as StoreProduct[] }));
          if (active) setRelated(rel.items.filter((p) => p.id !== prod.id).slice(0, 4));
        }
      } catch (err) {
        if (active) setError(err instanceof Error ? err.message : "Could not load product.");
      } finally {
        if (active) setLoading(false);
      }
    })();

    return () => {
      active = false;
    };
  }, [rawId, numericId, lang, recordRecentProduct, retryTick]);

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

  const isVariable = product?.type === "variable";
  const isExternal = product?.type === "external";
  const isGrouped = product?.type === "grouped";
  const soldIndividually = Boolean(product?.sold_individually || matrix?.sold_individually);
  const isBackorder = isVariable
    ? activeVariation?.stock_status === "onbackorder" || Boolean(activeVariation?.backorders_allowed && activeVariation?.stock_status !== "instock")
    : Boolean(product?.is_on_backorder);
  const stockQty = isVariable ? activeVariation?.stock_quantity : product?.low_stock_remaining;
  const minQty = product?.add_to_cart?.minimum || 1;
  const maxQty = soldIndividually ? 1 : (stockQty && stockQty > 0 && !isBackorder ? stockQty : product?.add_to_cart?.maximum || 99);
  const stepQty = product?.add_to_cart?.multiple_of || 1;

  useEffect(() => {
    setQty((q) => Math.max(minQty, Math.min(maxQty, q)));
  }, [minQty, maxQty]);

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
              <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 13 }}>Retry</Text>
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

  const displaySku = activeVariation?.sku || product.sku || "";
  const inStock = isVariable
    ? Boolean(activeVariation && activeVariation.purchasable && (activeVariation.stock_status === "instock" || activeVariation.stock_status === "onbackorder"))
    : Boolean(product.is_in_stock || product.is_on_backorder);

  const displayPrice = isVariable && activeVariation
    ? formatDecimalPrice(
        activeVariation.price,
        activeVariation.currency_symbol || product.prices.currency_symbol,
        activeVariation.currency_minor_unit ?? product.prices.currency_minor_unit,
        activeVariation.currency_prefix ?? product.prices.currency_prefix,
        activeVariation.currency_suffix ?? product.prices.currency_suffix
      )
    : formatMinorPrice(
        product.prices.price,
        product.prices.currency_minor_unit,
        product.prices.currency_symbol,
        product.prices.currency_prefix,
        product.prices.currency_suffix
      );

  const regularNum = isVariable && activeVariation
    ? parseFloat(activeVariation.regular_price || "0")
: parseInt(product.prices.regular_price || "0", 10);
  const currentNum = isVariable && activeVariation
    ? parseFloat(activeVariation.price || "0")
: parseInt(product.prices.price || "0", 10);
  const salePct = (isVariable ? activeVariation?.on_sale: product.on_sale)
    ? computeSalePercent(regularNum, currentNum)
: 0;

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
        const varPayload = (matrix?.attributes || [])
          .map((a) => ({
            attribute: a.slug,
            value: (selectedAttrs[a.slug] || "").trim(),
          }))
          .filter((pair) => pair.value !== "");
        await addToCart(activeVariation.id, soldIndividually ? 1 : qty, varPayload.length > 0 ? varPayload : undefined);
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
                        <Text style={{ color: isSelected ? tokens.accentInk : tokens.text, fontSize: 12.5, fontWeight: "600" }}>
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
                      {formatMinorPrice(child.prices.price, child.prices.currency_minor_unit, child.prices.currency_symbol, child.prices.currency_prefix, child.prices.currency_suffix)}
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
              if (/^https?:\/\//i.test(target)) void WebBrowser.openBrowserAsync(target).catch(() => {});
            }}
            style={{ backgroundColor: tokens.accent, paddingVertical: 14, borderRadius: 14, borderCurve: "continuous", alignItems: "center" }}
          >
            <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 15 }}>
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
              <Text style={{ color: !isGrouped && !inStock ? "#FFFFFF" : tokens.accentInk, fontWeight: "700", fontSize: 15 }}>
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
            <Pressable onPress={() => router.push(resolveTabRoute("cart") as never)}>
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
                    <Image source={{ uri: rp.images[0].src }} recyclingKey={"rel-" + rp.id} cachePolicy="memory-disk" contentFit="cover" style={{ width: 150, height: 110 }} />
): (
                    <View style={{ width: 150, height: 110, backgroundColor: borderCol }} />
)}
                  <View style={{ padding: 8, gap: 2 }}>
                    <Text style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }} numberOfLines={2}>{rp.name}</Text>
                    <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                      {formatMinorPrice(rp.prices.price, rp.prices.currency_minor_unit, rp.prices.currency_symbol, rp.prices.currency_prefix, rp.prices.currency_suffix)}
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
