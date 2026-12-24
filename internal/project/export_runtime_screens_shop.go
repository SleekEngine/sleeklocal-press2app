package project

// buildProductDetailRouteTSX emits src/app/product/[id].tsx:
// Flagship WooCommerce Product Detail Screen with 1:1 schema parity, dynamic native Stack header,
// Ionicons wishlist hearts, swipeable hero gallery + zero-dep lightbox, strikethrough & variable range pricing,
// smart color/image swatches, GutenbergRenderer rich description, Additional Info specs table,
// full-catalog 5-star review histogram + Write-a-Review modal, upsells/related with quick-add,
// recently viewed strip, layout-matched skeleton loader, and sticky safe-area bottom purchase bar.
func buildProductDetailRouteTSX() string {
	return `// SleekLocal Press2App — Production WooCommerce Product Detail Screen
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ActivityIndicator,
  KeyboardAvoidingView,
  Modal,
  Platform,
  Pressable,
  ScrollView,
  StyleSheet,
  Text,
  TextInput,
  View,
  useWindowDimensions,
  type NativeScrollEvent,
  type NativeSyntheticEvent,
} from "react-native";
import { Image } from "expo-image";
import { Stack, useLocalSearchParams, useRouter } from "expo-router";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import * as WebBrowser from "expo-web-browser";
import Feather from "@expo/vector-icons/Feather";
import Ionicons from "@expo/vector-icons/Ionicons";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";
import { GutenbergRenderer } from "../../core/components/GutenbergRenderer";
import { parseHtmlToGutenbergNodes } from "../../core/utils/gutenbergParser";
import {
  NormalizedVariation,
  ProductDetailExtra,
  ProductDetailSpecRow,
  ProductReview,
  ProductVariationsMatrix,
  SAMPLE_PRODUCTS,
  StoreProduct,
  fetchProductDetailExtra,
  fetchProductReviews,
  fetchProductVariations,
  fetchStoreProduct,
  fetchStoreProductsPage,
  fetchWordPressPageBySlug,
  findSampleProduct,
  isOfflineSource,
  normalizeAttrKey,
  submitContactInquiry,
  submitProductReview,
} from "../../core/api/storeApi";
import { computeSalePercent, formatDecimalPrice, formatMinorPrice } from "../../core/utils/html";
import { resolveDeepLinkTargetAsync, resolveTabRoute } from "../../core/utils/deepLinks";
import { shareContent } from "../../core/utils/share";
import { copyToClipboard } from "../../core/utils/clipboard";
import { triggerImpact, triggerSuccess } from "../../core/utils/haptics";
import { resolveBlockImageSource } from "../../core/utils/studioPhotos";

interface PdpBlockConfig {
  pdp_preset: "classic" | "editorial" | "compact";
  details_style: "tabs" | "accordion";
  show_buy_now: boolean;
  show_qty_stepper: boolean;
  show_specs: boolean;
  show_reviews: boolean;
  show_related: boolean;
  show_recent: boolean;
  show_trust_bar: boolean;
  show_sku_stock: boolean;
  show_size_guide: boolean;
  size_guide_slug: string;
  trust_item_1: string;
  trust_item_2: string;
}

const DEFAULT_PDP_CONFIG: PdpBlockConfig = {
  pdp_preset: "classic",
  details_style: "tabs",
  show_buy_now: true,
  show_qty_stepper: true,
  show_specs: true,
  show_reviews: true,
  show_related: true,
  show_recent: true,
  show_trust_bar: true,
  show_sku_stock: true,
  show_size_guide: false,
  size_guide_slug: "size-guide",
  trust_item_1: "Free shipping on qualifying orders",
  trust_item_2: "30-day easy returns · Secure checkout",
};

function readPdpBlockConfig(): PdpBlockConfig {
  const screens = (schema as { screens?: Array<{ id?: string; blocks?: Array<{ type?: string; props?: Record<string, unknown> }> }> }).screens || [];
  let props: Record<string, unknown> | undefined;
  for (const scr of screens) {
    for (const blk of scr.blocks || []) {
      if (blk.type === "product_detail") {
        props = blk.props;
        break;
      }
    }
    if (props) break;
  }
  if (!props) return DEFAULT_PDP_CONFIG;
  const presetRaw = String(props.pdp_preset || "classic").toLowerCase();
  const pdp_preset: "classic" | "editorial" | "compact" =
    presetRaw === "editorial" ? "editorial" : presetRaw === "compact" ? "compact" : "classic";
  const styleRaw = String(props.details_style || "tabs").toLowerCase();
  const details_style: "tabs" | "accordion" = styleRaw === "accordion" ? "accordion" : "tabs";
  const boolVal = (k: string, fallback: boolean): boolean =>
    typeof props?.[k] === "boolean" ? (props[k] as boolean) : fallback;
  const strVal = (k: string, fallback: string): string => {
    const v = props?.[k];
    return typeof v === "string" && v.trim() !== "" ? v.trim() : fallback;
  };
  return {
    pdp_preset,
    details_style,
    show_buy_now: boolVal("show_buy_now", DEFAULT_PDP_CONFIG.show_buy_now),
    show_qty_stepper: boolVal("show_qty_stepper", DEFAULT_PDP_CONFIG.show_qty_stepper),
    show_specs: boolVal("show_specs", DEFAULT_PDP_CONFIG.show_specs),
    show_reviews: boolVal("show_reviews", DEFAULT_PDP_CONFIG.show_reviews),
    show_related: boolVal("show_related", DEFAULT_PDP_CONFIG.show_related),
    show_recent: boolVal("show_recent", DEFAULT_PDP_CONFIG.show_recent),
    show_trust_bar: boolVal("show_trust_bar", DEFAULT_PDP_CONFIG.show_trust_bar),
    show_sku_stock: boolVal("show_sku_stock", DEFAULT_PDP_CONFIG.show_sku_stock),
    show_size_guide: boolVal("show_size_guide", DEFAULT_PDP_CONFIG.show_size_guide),
    size_guide_slug: strVal("size_guide_slug", DEFAULT_PDP_CONFIG.size_guide_slug),
    trust_item_1: strVal("trust_item_1", DEFAULT_PDP_CONFIG.trust_item_1),
    trust_item_2: strVal("trust_item_2", DEFAULT_PDP_CONFIG.trust_item_2),
  };
}

const COLOR_SWATCH_MAP: Record<string, string> = {
  black: "#111827",
  white: "#F8FAFC",
  navy: "#1E3A8A",
  blue: "#2563EB",
  cobalt: "#1D4ED8",
  coral: "#F97316",
  red: "#DC2626",
  crimson: "#B91C1C",
  rose: "#F43F5E",
  pink: "#EC4899",
  emerald: "#059669",
  green: "#16A34A",
  sage: "#84A98C",
  olive: "#65A30D",
  gold: "#D97706",
  amber: "#F59E0B",
  yellow: "#EAB308",
  orange: "#EA580C",
  purple: "#7C3AED",
  violet: "#8B5CF6",
  lavender: "#A78BFA",
  teal: "#0D9488",
  cyan: "#06B6D4",
  mint: "#34D399",
  brown: "#78350F",
  tan: "#D2B48C",
  beige: "#E5D3B3",
  sand: "#D6C5A9",
  cream: "#FFFDD0",
  camel: "#C19A6B",
  ivory: "#FFFFF0",
  charcoal: "#374151",
  graphite: "#4B5563",
  slate: "#64748B",
  silver: "#CBD5E1",
  titanium: "#94A3B8",
  gray: "#6B7280",
  grey: "#6B7280",
  khaki: "#BDB76B",
  burgundy: "#800020",
  maroon: "#7F1D1D",
  indigo: "#4F46E5",
  peach: "#FDBA74",
  terracotta: "#C2410C",
  espresso: "#3B2314",
};

function isColorAttribute(name: string, slug: string): boolean {
  const key = (name + " " + slug).toLowerCase();
  return key.includes("color") || key.includes("colour") || key.includes("finish") || key.includes("shade");
}

function resolveColorHex(label: string, value: string): string | null {
  const raw = (label || value || "").trim();
  if (/^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(raw)) return raw;
  const valRaw = (value || "").trim();
  if (/^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(valRaw)) return valRaw;
  const lower = raw.toLowerCase();
  if (COLOR_SWATCH_MAP[lower]) return COLOR_SWATCH_MAP[lower];
  const valLower = valRaw.toLowerCase();
  if (COLOR_SWATCH_MAP[valLower]) return COLOR_SWATCH_MAP[valLower];
  const words = lower.split(/[\s/_-]+/).filter(Boolean);
  for (const w of words) {
    if (COLOR_SWATCH_MAP[w]) return COLOR_SWATCH_MAP[w];
  }
  return null;
}

function isLightHex(hex: string): boolean {
  const clean = hex.replace("#", "");
  const full = clean.length === 3
    ? clean[0] + clean[0] + clean[1] + clean[1] + clean[2] + clean[2]
    : clean;
  if (full.length !== 6) return false;
  const r = parseInt(full.slice(0, 2), 16);
  const g = parseInt(full.slice(2, 4), 16);
  const b = parseInt(full.slice(4, 6), 16);
  const lum = (0.299 * r + 0.587 * g + 0.114 * b) / 255;
  return lum > 0.68;
}

function formatTrimmedRating(val: number): string {
  if (!Number.isFinite(val) || val <= 0) return "0";
  const rounded = Math.round(val * 10) / 10;
  return Number.isInteger(rounded) ? String(rounded) : rounded.toFixed(1);
}

function formatReviewDate(raw: string): string {
  const s = (raw || "").trim();
  if (!s) return "";
  const d = new Date(s);
  if (Number.isNaN(d.getTime())) return s.slice(0, 10);
  try {
    return d.toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" });
  } catch {
    return s.slice(0, 10);
  }
}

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
      if (!chosenVal) continue;
      const vVal = lookupNormalizedAttr(v.attributes || {}, slug);
      if (vVal === "") {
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
  const insets = useSafeAreaInsets();
  const tokens = useThemeTokens();
  const {
    cart,
    itemCount,
    addToCart,
    isWishlisted,
    toggleWishlist,
    recentProducts,
    recordRecentProduct,
    isLoggedIn,
    profile,
    lang,
  } = useStore();
  const pdpCfg = useMemo(() => readPdpBlockConfig(), []);

  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";
  const subtleBg = tokens.isDark ? "rgba(255,255,255,0.05)" : "rgba(15,23,42,0.04)";
  const mainScrollRef = useRef<React.ComponentRef<typeof ScrollView> | null>(null);
  const galleryScrollRef = useRef<React.ComponentRef<typeof ScrollView> | null>(null);
  const lightboxScrollRef = useRef<React.ComponentRef<typeof ScrollView> | null>(null);

  const [product, setProduct] = useState<StoreProduct | null>(null);
  const [detailExtra, setDetailExtra] = useState<ProductDetailExtra | null>(null);
  const [matrix, setMatrix] = useState<ProductVariationsMatrix | null>(null);
  const [selectedAttrs, setSelectedAttrs] = useState<Record<string, string>>({});
  const [groupedChildren, setGroupedChildren] = useState<StoreProduct[]>([]);
  const [groupedQty, setGroupedQty] = useState<Record<number, number>>({});
  const [reviews, setReviews] = useState<ProductReview[]>([]);
  const [reviewsPage, setReviewsPage] = useState(1);
  const [reviewsHasMore, setReviewsHasMore] = useState(false);
  const [related, setRelated] = useState<StoreProduct[]>([]);
  const [recentItems, setRecentItems] = useState<StoreProduct[]>([]);
  const [qty, setQty] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [retryTick, setRetryTick] = useState(0);

  const [adding, setAdding] = useState(false);
  const [buyingNow, setBuyingNow] = useState(false);
  const [justAdded, setJustAdded] = useState(false);
  const justAddedTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const skuTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const relatedTimersRef = useRef<Record<number, ReturnType<typeof setTimeout>>>({});
  const [relatedAddedMap, setRelatedAddedMap] = useState<Record<number, boolean>>({});
  const [feedback, setFeedback] = useState("");
  const [skuCopied, setSkuCopied] = useState(false);

  // Gallery & Lightbox state
  const [activeImageIdx, setActiveImageIdx] = useState(0);
  const [lightboxOpen, setLightboxOpen] = useState(false);
  const [lightboxIdx, setLightboxIdx] = useState(0);
  const [androidZoomed, setAndroidZoomed] = useState(false);

  // Scroll & Tabs / Accordion state
  const [scrolledPastTitle, setScrolledPastTitle] = useState(false);
  const titleOffsetYRef = useRef(260);
  const reviewsOffsetYRef = useRef(640);
  const [activeTab, setActiveTab] = useState<"description" | "specs" | "reviews">("description");
  const [openAccordions, setOpenAccordions] = useState<Record<string, boolean>>({
    description: true,
    specs: false,
    reviews: true,
  });

  // Write-a-Review modal state
  const [reviewModalOpen, setReviewModalOpen] = useState(false);
  const [reviewRating, setReviewRating] = useState(5);
  const [reviewText, setReviewText] = useState("");
  const [guestReviewerName, setGuestReviewerName] = useState("");
  const [guestReviewerEmail, setGuestReviewerEmail] = useState("");
  const [reviewSubmitting, setReviewSubmitting] = useState(false);
  const [reviewError, setReviewError] = useState("");
  const [reviewSuccessMsg, setReviewSuccessMsg] = useState("");
  const [sizeGuideOpen, setSizeGuideOpen] = useState(false);
  const [sizeGuideLoading, setSizeGuideLoading] = useState(false);
  const [sizeGuideHtml, setSizeGuideHtml] = useState("");
  const [sizeGuideTitle, setSizeGuideTitle] = useState("Size Guide");
  const [notifyModalOpen, setNotifyModalOpen] = useState(false);
  const [notifyEmail, setNotifyEmail] = useState("");
  const [notifySubmitting, setNotifySubmitting] = useState(false);
  const [notifyError, setNotifyError] = useState("");
  const [notifySuccess, setNotifySuccess] = useState(false);

  const openSizeGuideSheet = useCallback(() => {
    triggerImpact();
    setSizeGuideOpen(true);
    if (sizeGuideHtml || isOfflineSource()) return;
    setSizeGuideLoading(true);
    void fetchWordPressPageBySlug(pdpCfg.size_guide_slug)
      .then((pg) => {
        if (pg?.content?.rendered) {
          setSizeGuideHtml(pg.content.rendered);
          if (pg.title?.rendered) setSizeGuideTitle(pg.title.rendered);
        }
      })
      .catch(() => {})
      .finally(() => setSizeGuideLoading(false));
  }, [sizeGuideHtml, pdpCfg.size_guide_slug, lang]);

  useEffect(() => {
    return () => {
      if (justAddedTimerRef.current) clearTimeout(justAddedTimerRef.current);
      if (skuTimerRef.current) clearTimeout(skuTimerRef.current);
      Object.values(relatedTimersRef.current).forEach((t) => clearTimeout(t));
      relatedTimersRef.current = {};
    };
  }, []);

  const flashAddedConfirm = useCallback(() => {
    setJustAdded(true);
    triggerSuccess();
    if (justAddedTimerRef.current) clearTimeout(justAddedTimerRef.current);
    justAddedTimerRef.current = setTimeout(() => {
      justAddedTimerRef.current = null;
      setJustAdded(false);
    }, 1800);
  }, []);

  useEffect(() => {
    let active = true;
    if (!rawId) {
      setLoading(false);
      return;
    }
    if (isOfflineSource()) {
      const sampleProd = findSampleProduct(numericId > 0 ? numericId : rawId);
      setProduct(sampleProd);
      setDetailExtra(null);
      setMatrix(null);
      setSelectedAttrs({});
      setRelated(SAMPLE_PRODUCTS.filter((p) => p.id !== sampleProd.id));
      setReviews([]);
      setQty(1);
      setError("");
      setLoading(false);
      recordRecentProduct(sampleProd.id);
      return;
    }
    setLoading(true);
    setError("");
    setDetailExtra(null);
    setMatrix(null);
    setSelectedAttrs({});
    setActiveImageIdx(0);
    setScrolledPastTitle(false);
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

        const [prod, extra] = await Promise.all([
          fetchStoreProduct(targetId, lang),
          fetchProductDetailExtra(targetId),
        ]);
        if (!active) return;
        setProduct(prod);
        setDetailExtra(extra);
        const initMinQty = prod.add_to_cart?.minimum || 1;
        setQty(prod.sold_individually ? 1 : initMinQty);

        if (prod.type === "variable") {
          const mat = await fetchProductVariations(prod.id).catch(() => null);
          if (!active) return;
          if (mat) {
            setMatrix(mat);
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

        const curatedIds = [
          ...(extra?.upsell_ids || []),
          ...(extra?.related_ids || []),
        ].filter((rid, idx, arr) => rid > 0 && rid !== prod.id && arr.indexOf(rid) === idx).slice(0, 8);

        if (curatedIds.length > 0) {
          const rel = await fetchStoreProductsPage({ include: curatedIds, perPage: 8, lang }).catch(() => ({ items: [] as StoreProduct[] }));
          if (active) setRelated(rel.items.filter((p) => p.id !== prod.id).slice(0, 8));
        } else {
          const catId = prod.categories?.[0]?.id;
          if (catId) {
            const rel = await fetchStoreProductsPage({ category: catId, perPage: 8, lang }).catch(() => ({ items: [] as StoreProduct[] }));
            if (active) setRelated(rel.items.filter((p) => p.id !== prod.id).slice(0, 6));
          }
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

  // Hydrate Recently Viewed strip from StoreContext.recentProducts (excluding current product)
  useEffect(() => {
    let active = true;
    if (!pdpCfg.show_recent || !product || isOfflineSource()) {
      setRecentItems([]);
      return;
    }
    const otherIds = recentProducts.filter((pid) => pid > 0 && pid !== product.id).slice(0, 8);
    if (otherIds.length === 0) {
      setRecentItems([]);
      return;
    }
    void fetchStoreProductsPage({ include: otherIds, perPage: 8, lang })
      .then((res) => {
        if (!active) return;
        const byId = new Map<number, StoreProduct>();
        for (const item of res.items) byId.set(item.id, item);
        const ordered = otherIds.map((pid) => byId.get(pid)).filter((p): p is StoreProduct => Boolean(p));
        setRecentItems(ordered);
      })
      .catch(() => {
        if (active) setRecentItems([]);
      });
    return () => {
      active = false;
    };
  }, [pdpCfg.show_recent, product, recentProducts, lang]);

  const allAttrsSelected = useMemo(() => {
    if (!matrix || matrix.attributes.length === 0) return false;
    return matrix.attributes.every((a) => Boolean(selectedAttrs[a.slug]));
  }, [matrix, selectedAttrs]);

  const activeVariation = useMemo(() => {
    if (!matrix || matrix.variations.length === 0 || !allAttrsSelected) return null;
    return matchVariation(matrix.variations, selectedAttrs);
  }, [matrix, selectedAttrs, allAttrsSelected]);

  const galleryImages = useMemo(() => {
    const urls: string[] = [];
    if (activeVariation?.image) urls.push(activeVariation.image);
    for (const img of product?.images || []) {
      if (img.src && !urls.includes(img.src)) urls.push(img.src);
    }
    return urls;
  }, [activeVariation?.image, product]);

  // Auto-scroll gallery back to index 0 whenever selected variation swaps hero image
  useEffect(() => {
    if (activeVariation?.image) {
      setActiveImageIdx(0);
      galleryScrollRef.current?.scrollTo({ x: 0, animated: true });
    }
  }, [activeVariation?.image]);

  // Detect variation-image swatches per attribute (when variations have distinct images)
  const attrImageSwatches = useMemo(() => {
    const map: Record<string, Record<string, string>> = {};
    if (!matrix || matrix.variations.length === 0) return map;
    for (const attr of matrix.attributes) {
      const optImg: Record<string, string> = {};
      const distinctUrls = new Set<string>();
      for (const opt of attr.options) {
        const match = matrix.variations.find((v) => {
          const val = lookupNormalizedAttr(v.attributes || {}, attr.slug);
          return val !== "" && val.toLowerCase() === opt.value.toLowerCase() && Boolean(v.image);
        });
        if (match?.image) {
          optImg[opt.value] = match.image;
          distinctUrls.add(match.image);
        }
      }
      if (distinctUrls.size >= 2) {
        map[attr.slug] = optImg;
      }
    }
    return map;
  }, [matrix]);

  const specsRows = useMemo<ProductDetailSpecRow[]>(() => {
    if (detailExtra?.additional_info && detailExtra.additional_info.length > 0) {
      return detailExtra.additional_info;
    }
    const fallback: ProductDetailSpecRow[] = [];
    for (const attr of product?.attributes || []) {
      const vals = (attr.terms || []).map((t) => t.name).filter(Boolean);
      if (attr.name && vals.length > 0) {
        fallback.push({ label: attr.name, value: vals.join(", ") });
      }
    }
    if (product?.sku && !fallback.some((r) => r.label.toLowerCase() === "sku")) {
      fallback.push({ label: "SKU", value: product.sku });
    }
    return fallback;
  }, [detailExtra, product]);

  const shortDescHtml = detailExtra?.short_description_html || product?.short_description || "";
  const fullDescHtml = detailExtra?.description_html || product?.description || shortDescHtml;
  const shortDescNodes = useMemo(() => parseHtmlToGutenbergNodes(shortDescHtml), [shortDescHtml]);
  const fullDescNodes = useMemo(() => parseHtmlToGutenbergNodes(fullDescHtml), [fullDescHtml]);

  const hasBridgeRatingCounts = useMemo(() => {
    if (!detailExtra?.rating_counts) return false;
    const sum = [5, 4, 3, 2, 1].reduce((acc, s) => acc + (Number(detailExtra.rating_counts[String(s)]) || 0), 0);
    return sum > 0;
  }, [detailExtra]);

  const ratingHistogram = useMemo(() => {
    const counts: Record<number, number> = { 5: 0, 4: 0, 3: 0, 2: 0, 1: 0 };
    if (hasBridgeRatingCounts && detailExtra?.rating_counts) {
      for (const s of [5, 4, 3, 2, 1]) {
        counts[s] = Number(detailExtra.rating_counts[String(s)]) || 0;
      }
      return counts;
    }
    for (const r of reviews) {
      const star = Math.min(5, Math.max(1, Math.round(r.rating || 5)));
      counts[star] += 1;
    }
    return counts;
  }, [hasBridgeRatingCounts, detailExtra, reviews]);

  const histogramTotal = useMemo(
    () => [5, 4, 3, 2, 1].reduce((acc, s) => acc + (ratingHistogram[s] || 0), 0),
    [ratingHistogram]
  );

  const displayedReviewCount = Math.max(detailExtra?.review_count || 0, product?.review_count || 0, reviews.length);
  const displayedReviewAverage = useMemo(() => {
    const bridgeAvg = parseFloat(detailExtra?.average_rating || "0");
    if (Number.isFinite(bridgeAvg) && bridgeAvg > 0) return formatTrimmedRating(bridgeAvg);
    const metaAvg = parseFloat(product?.average_rating || "0");
    if (Number.isFinite(metaAvg) && metaAvg > 0) return formatTrimmedRating(metaAvg);
    if (reviews.length > 0) {
      const sum = reviews.reduce((acc, r) => acc + (Number(r.rating) || 0), 0);
      return formatTrimmedRating(sum / reviews.length);
    }
    return "0";
  }, [detailExtra?.average_rating, product?.average_rating, reviews]);

  const inCartQty = useMemo(() => {
    if (!product) return 0;
    const targetId = activeVariation?.id || product.id;
    return (cart.items || []).reduce((acc, item) => (item.id === targetId ? acc + item.quantity : acc), 0);
  }, [cart.items, product, activeVariation?.id]);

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

  const wished = product ? isWishlisted(product.id) : false;

  const displayPrice = useMemo(() => {
    if (!product) return "";
    if (isVariable && activeVariation) {
      return formatDecimalPrice(
        activeVariation.price,
        activeVariation.currency_symbol || product.prices.currency_symbol,
        activeVariation.currency_minor_unit ?? product.prices.currency_minor_unit,
        activeVariation.currency_prefix ?? product.prices.currency_prefix,
        activeVariation.currency_suffix ?? product.prices.currency_suffix
      );
    }
    if (isVariable) {
      if (detailExtra?.price_range && detailExtra.price_range.min_price && detailExtra.price_range.max_price && detailExtra.price_range.min_price !== detailExtra.price_range.max_price) {
        const minP = formatDecimalPrice(detailExtra.price_range.min_price, detailExtra.price_range.currency_symbol, detailExtra.price_range.currency_minor_unit);
        const maxP = formatDecimalPrice(detailExtra.price_range.max_price, detailExtra.price_range.currency_symbol, detailExtra.price_range.currency_minor_unit);
        return minP + " – " + maxP;
      }
      if (product.prices.price_range && product.prices.price_range.min_amount !== product.prices.price_range.max_amount) {
        const pr = product.prices.price_range;
        const minP = formatMinorPrice(pr.min_amount, pr.currency_minor_unit ?? product.prices.currency_minor_unit, pr.currency_symbol || product.prices.currency_symbol, pr.currency_prefix ?? product.prices.currency_prefix, pr.currency_suffix ?? product.prices.currency_suffix);
        const maxP = formatMinorPrice(pr.max_amount, pr.currency_minor_unit ?? product.prices.currency_minor_unit, pr.currency_symbol || product.prices.currency_symbol, pr.currency_prefix ?? product.prices.currency_prefix, pr.currency_suffix ?? product.prices.currency_suffix);
        return minP + " – " + maxP;
      }
    }
    return formatMinorPrice(
      product.prices.price,
      product.prices.currency_minor_unit,
      product.prices.currency_symbol,
      product.prices.currency_prefix,
      product.prices.currency_suffix
    );
  }, [product, isVariable, activeVariation, detailExtra]);

  const regularPriceDisplay = useMemo(() => {
    if (!product) return "";
    if (isVariable && activeVariation) {
      if (!activeVariation.on_sale || !activeVariation.regular_price) return "";
      return formatDecimalPrice(
        activeVariation.regular_price,
        activeVariation.currency_symbol || product.prices.currency_symbol,
        activeVariation.currency_minor_unit ?? product.prices.currency_minor_unit,
        activeVariation.currency_prefix ?? product.prices.currency_prefix,
        activeVariation.currency_suffix ?? product.prices.currency_suffix
      );
    }
    if (!isVariable && product.on_sale && product.prices.regular_price && product.prices.regular_price !== product.prices.price) {
      return formatMinorPrice(
        product.prices.regular_price,
        product.prices.currency_minor_unit,
        product.prices.currency_symbol,
        product.prices.currency_prefix,
        product.prices.currency_suffix
      );
    }
    return "";
  }, [product, isVariable, activeVariation]);

  const fallbackHeroSrc = useMemo(
    () => resolveBlockImageSource(product?.images?.[0]?.src, product?.slug, "hero-desk"),
    [product?.images, product?.slug]
  );

  const regularNum = isVariable && activeVariation
    ? parseFloat(activeVariation.regular_price || "0")
    : parseInt(product?.prices?.regular_price || "0", 10);
  const currentNum = isVariable && activeVariation
    ? parseFloat(activeVariation.price || "0")
    : parseInt(product?.prices?.price || "0", 10);
  const salePct = (isVariable ? activeVariation?.on_sale : product?.on_sale)
    ? computeSalePercent(regularNum, currentNum)
    : 0;

  const handleShare = useCallback(async () => {
    if (!product) return;
    triggerImpact();
    await shareContent({
      title: product.name,
      message: product.name + " - " + displayPrice,
      url: product.permalink || undefined,
    });
  }, [product, displayPrice]);

  const handleToggleWishlist = useCallback(() => {
    if (!product) return;
    triggerImpact();
    toggleWishlist(product.id);
  }, [product, toggleWishlist]);

  const headerOptions = useMemo(() => ({
    headerShown: true,
    headerStyle: { backgroundColor: tokens.bg },
    headerTintColor: tokens.text,
    headerShadowVisible: scrolledPastTitle,
    headerTitleStyle: { color: tokens.text, fontSize: 15, fontWeight: "700" as const },
    headerTitle: scrolledPastTitle && product ? product.name : "",
    headerRight: () => (
      <View style={{ flexDirection: "row", alignItems: "center", gap: 4 }}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={wished ? "Remove from saved" : "Save product"}
          onPress={handleToggleWishlist}
          style={({ pressed }) => ({
            width: 38,
            height: 38,
            borderRadius: 19,
            alignItems: "center",
            justifyContent: "center",
            opacity: pressed ? 0.7 : 1,
          })}
        >
          <Ionicons
            name={wished ? "heart" : "heart-outline"}
            size={21}
            color={wished ? "#F43F5E" : tokens.text}
          />
        </Pressable>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Share product"
          onPress={() => void handleShare()}
          style={({ pressed }) => ({
            width: 38,
            height: 38,
            borderRadius: 19,
            alignItems: "center",
            justifyContent: "center",
            opacity: pressed ? 0.7 : 1,
          })}
        >
          <Feather name="share-2" size={19} color={tokens.text} />
        </Pressable>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Open cart"
          onPress={() => router.push(resolveTabRoute("cart") as never)}
          style={({ pressed }) => ({
            width: 38,
            height: 38,
            borderRadius: 19,
            alignItems: "center",
            justifyContent: "center",
            opacity: pressed ? 0.7 : 1,
          })}
        >
          <Feather name="shopping-bag" size={19} color={tokens.text} />
          {itemCount > 0 && (
            <View
              style={{
                position: "absolute",
                top: 4,
                right: 3,
                minWidth: 16,
                height: 16,
                borderRadius: 8,
                paddingHorizontal: 4,
                backgroundColor: tokens.accent,
                alignItems: "center",
                justifyContent: "center",
              }}
            >
              <Text style={{ color: tokens.accentInk, fontSize: 10, fontWeight: "800", fontVariant: ["tabular-nums"] }}>
                {itemCount > 99 ? "99+" : itemCount}
              </Text>
            </View>
          )}
        </Pressable>
      </View>
    ),
  }), [tokens.bg, tokens.text, tokens.accent, tokens.accentInk, scrolledPastTitle, product, wished, itemCount, handleToggleWishlist, handleShare, router]);

  // Layout-matched skeleton loader (no lonely centered spinner)
  if (loading) {
    const skelColor = tokens.isDark ? "rgba(255,255,255,0.08)" : "rgba(15,23,42,0.08)";
    const skelHeight = pdpCfg.pdp_preset === "editorial" ? Math.min(400, width * 1.05) : pdpCfg.pdp_preset === "compact" ? 210 : Math.min(320, width * 0.85);
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg }}>
        <Stack.Screen options={{ headerShown: true, title: "", headerStyle: { backgroundColor: tokens.bg }, headerTintColor: tokens.text, headerShadowVisible: false }} />
        <ScrollView style={{ flex: 1 }} contentContainerStyle={{ paddingBottom: 24 }}>
          <View style={{ width, height: skelHeight, backgroundColor: skelColor }} />
          <View style={{ padding: 18, gap: 14 }}>
            <View style={{ flexDirection: "row", gap: 8 }}>
              <View style={{ width: 76, height: 22, borderRadius: 6, backgroundColor: skelColor }} />
              <View style={{ width: 92, height: 22, borderRadius: 6, backgroundColor: skelColor }} />
            </View>
            <View style={{ width: "86%", height: 24, borderRadius: 8, backgroundColor: skelColor }} />
            <View style={{ width: "52%", height: 20, borderRadius: 8, backgroundColor: skelColor }} />
            <View style={{ width: "40%", height: 28, borderRadius: 8, backgroundColor: skelColor }} />
            <View style={{ flexDirection: "row", gap: 10, marginTop: 6 }}>
              {[1, 2, 3, 4].map((n) => (
                <View key={n} style={{ width: 58, height: 36, borderRadius: 10, backgroundColor: skelColor }} />
              ))}
            </View>
            <View style={{ width: "100%", height: 76, borderRadius: 12, backgroundColor: skelColor, marginTop: 6 }} />
          </View>
        </ScrollView>
        <View style={{ borderTopWidth: StyleSheet.hairlineWidth, borderTopColor: borderCol, paddingHorizontal: 16, paddingTop: 12, paddingBottom: Math.max(12, insets.bottom), flexDirection: "row", gap: 10 }}>
          <View style={{ width: 98, height: 46, borderRadius: 12, backgroundColor: skelColor }} />
          <View style={{ flex: 1, height: 46, borderRadius: 12, backgroundColor: skelColor }} />
        </View>
      </View>
    );
  }

  if (error || !product) {
    return (
      <View style={{ flex: 1, backgroundColor: tokens.bg, padding: 24, justifyContent: "center" }}>
        <Stack.Screen options={{ headerShown: true, title: "Product", headerStyle: { backgroundColor: tokens.bg }, headerTintColor: tokens.text }} />
        <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: borderCol, borderRadius: tokens.radius, borderCurve: "continuous", padding: 18, gap: 10 }}>
          <Text style={{ fontSize: 17, fontWeight: "700", color: tokens.text }}>Could not load product #{id}</Text>
          <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
            {error || "Check your connection or confirm your WooCommerce store is reachable."}
          </Text>
          <View style={{ flexDirection: "row", gap: 10, marginTop: 4 }}>
            <Pressable
              onPress={() => setRetryTick((t) => t + 1)}
              style={{ backgroundColor: tokens.accent, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10, borderCurve: "continuous" }}
            >
              <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 13 }}>Retry</Text>
            </Pressable>
            <Pressable
              onPress={() => router.back()}
              style={{ borderWidth: 1, borderColor: borderCol, paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10, borderCurve: "continuous" }}
            >
              <Text style={{ color: tokens.text, fontWeight: "600", fontSize: 13 }}>Go Back</Text>
            </Pressable>
          </View>
        </View>
      </View>
    );
  }

  const displaySku = activeVariation?.sku || detailExtra?.sku || product.sku || "";
  const inStock = isVariable
    ? Boolean(
        !allAttrsSelected
          ? matrix?.variations.some((v) => v.purchasable && (v.stock_status === "instock" || v.stock_status === "onbackorder"))
          : activeVariation && activeVariation.purchasable && (activeVariation.stock_status === "instock" || activeVariation.stock_status === "onbackorder")
      )
    : Boolean(product.is_in_stock || product.is_on_backorder);

  const handleCopySku = async () => {
    if (!displaySku) return;
    triggerImpact();
    const ok = await copyToClipboard(displaySku);
    if (ok) {
      setSkuCopied(true);
      if (skuTimerRef.current) clearTimeout(skuTimerRef.current);
      skuTimerRef.current = setTimeout(() => {
        skuTimerRef.current = null;
        setSkuCopied(false);
      }, 1800);
    }
  };

  const performAddToCart = async (): Promise<boolean> => {
    setFeedback("");
    if (isGrouped) {
      const chosen = groupedChildren.filter((c) => (groupedQty[c.id] || 0) > 0);
      if (chosen.length === 0) {
        setFeedback("Select quantity for at least one item below.");
        return false;
      }
      for (const child of chosen) {
        await addToCart(child.id, groupedQty[child.id] || 1);
      }
      flashAddedConfirm();
      setFeedback("Added selected items to cart.");
      return true;
    }
    if (isVariable) {
      if (!allAttrsSelected || !activeVariation) {
        setFeedback("Please select all product options first.");
        return false;
      }
      const varPayload = (matrix?.attributes || [])
        .map((a) => ({
          attribute: a.slug,
          value: (selectedAttrs[a.slug] || "").trim(),
        }))
        .filter((pair) => pair.value !== "");
      await addToCart(activeVariation.id, soldIndividually ? 1 : qty, varPayload.length > 0 ? varPayload : undefined);
      flashAddedConfirm();
      setFeedback("Added variation to cart.");
      return true;
    }
    await addToCart(product.id, soldIndividually ? 1 : qty);
    flashAddedConfirm();
    setFeedback("Added to cart.");
    return true;
  };

  const handleAddToCart = async () => {
    if (adding || buyingNow) return;
    setAdding(true);
    try {
      await performAddToCart();
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : "Could not add to cart.");
    } finally {
      setAdding(false);
    }
  };

  const handleBuyNow = async () => {
    if (adding || buyingNow) return;
    setBuyingNow(true);
    try {
      const ok = await performAddToCart();
      if (ok) {
        router.push("/checkout" as never);
      }
    } catch (err) {
      setFeedback(err instanceof Error ? err.message : "Could not proceed to checkout.");
    } finally {
      setBuyingNow(false);
    }
  };

  const handleQuickAddRelated = async (rp: StoreProduct) => {
    if (rp.type === "variable" || rp.type === "grouped" || rp.type === "external" || !rp.is_in_stock) {
      router.push(("/product/" + rp.id) as never);
      return;
    }
    triggerImpact();
    try {
      await addToCart(rp.id, 1);
      triggerSuccess();
      setRelatedAddedMap((prev) => ({ ...prev, [rp.id]: true }));
      if (relatedTimersRef.current[rp.id]) clearTimeout(relatedTimersRef.current[rp.id]);
      relatedTimersRef.current[rp.id] = setTimeout(() => {
        delete relatedTimersRef.current[rp.id];
        setRelatedAddedMap((prev) => {
          const next = { ...prev };
          delete next[rp.id];
          return next;
        });
      }, 1700);
    } catch {
      router.push(("/product/" + rp.id) as never);
    }
  };

  const loadMoreReviews = async () => {
    const next = reviewsPage + 1;
    try {
      const res = await fetchProductReviews(product.id, next, 10);
      setReviews((prev) => [...prev, ...res.items]);
      setReviewsPage(next);
      setReviewsHasMore(res.hasMore);
    } catch {
      // Ignore pagination failure
    }
  };

  const handleSubmitReview = async () => {
    if (reviewSubmitting) return;
    setReviewError("");
    const trimmed = reviewText.trim();
    if (trimmed.length < 10) {
      setReviewError("Please write at least 10 characters for your review.");
      return;
    }
    if (!isLoggedIn) {
      if (!guestReviewerName.trim()) {
        setReviewError("Please enter your name.");
        return;
      }
      if (!guestReviewerEmail.trim() || !guestReviewerEmail.includes("@")) {
        setReviewError("Please enter a valid email address.");
        return;
      }
    }
    setReviewSubmitting(true);
    try {
      const res = await submitProductReview(product.id, {
        rating: reviewRating,
        review: trimmed,
        author_name: isLoggedIn ? profile?.display_name : guestReviewerName.trim(),
        author_email: isLoggedIn ? profile?.email : guestReviewerEmail.trim(),
      });
      triggerSuccess();
      setReviewSuccessMsg(res.message || "Review submitted!");
      setReviewText("");
      if (res.status === "approved") {
        const fresh = await fetchProductReviews(product.id, 1, 10).catch(() => null);
        if (fresh) {
          setReviews(fresh.items);
          setReviewsPage(1);
          setReviewsHasMore(fresh.hasMore);
        }
      }
    } catch (err) {
      setReviewError(err instanceof Error ? err.message : "Could not submit review right now.");
    } finally {
      setReviewSubmitting(false);
    }
  };

  const jumpToReviews = () => {
    if (!pdpCfg.show_reviews) return;
    setActiveTab("reviews");
    setOpenAccordions((prev) => ({ ...prev, reviews: true }));
    mainScrollRef.current?.scrollTo({ y: Math.max(0, reviewsOffsetYRef.current - 16), animated: true });
  };

  const handleMainScroll = (e: NativeSyntheticEvent<NativeScrollEvent>) => {
    const y = e.nativeEvent.contentOffset.y;
    const past = y > titleOffsetYRef.current + 18;
    if (past !== scrolledPastTitle) {
      setScrolledPastTitle(past);
    }
  };

  const heroPadX = pdpCfg.pdp_preset === "editorial" ? 0 : 14;
  const heroWidth = Math.max(200, width - heroPadX * 2);
  const heroHeight =
    pdpCfg.pdp_preset === "editorial"
      ? Math.min(440, Math.round(width * 1.15))
      : pdpCfg.pdp_preset === "compact"
      ? Math.min(230, Math.round(heroWidth * 0.625))
      : Math.min(350, Math.round(heroWidth * 0.92));
  const heroRadius = pdpCfg.pdp_preset === "editorial" ? 0 : 18;

  const isDigitalProduct = Boolean(product.is_virtual || product.is_downloadable);
  const effectiveTrust1 = isDigitalProduct ? "Instant digital delivery after checkout" : pdpCfg.trust_item_1;
  const effectiveTrust2 = pdpCfg.trust_item_2;

  const availableTabs: Array<{ id: "description" | "specs" | "reviews"; label: string }> = [
    { id: "description", label: "Description" },
    ...(pdpCfg.show_specs && specsRows.length > 0 ? [{ id: "specs" as const, label: "Specs (" + specsRows.length + ")" }] : []),
    ...(pdpCfg.show_reviews ? [{ id: "reviews" as const, label: "Reviews (" + displayedReviewCount + ")" }] : []),
  ];

  const renderDescriptionBody = () => (
    <View style={{ paddingTop: 10 }}>
      {fullDescNodes.length > 0 ? (
        <GutenbergRenderer accentHex={tokens.accent} dark={tokens.isDark} nodes={fullDescNodes} showFontControls={false} />
      ) : (
        <Text style={{ fontSize: 14, color: tokens.muted, lineHeight: 22 }}>
          No additional description provided for this product.
        </Text>
      )}
    </View>
  );

  const renderSpecsBody = () => (
    <View style={{ marginTop: 10, borderWidth: 1, borderColor: borderCol, borderRadius: 12, borderCurve: "continuous", overflow: "hidden" }}>
      {specsRows.map((row, idx) => (
        <View
          key={row.label + "-" + idx}
          style={{
            flexDirection: "row",
            paddingHorizontal: 12,
            paddingVertical: 10,
            backgroundColor: idx % 2 === 0 ? tokens.card : subtleBg,
            borderTopWidth: idx === 0 ? 0 : StyleSheet.hairlineWidth,
            borderTopColor: borderCol,
          }}
        >
          <Text style={{ width: "42%", fontSize: 13, fontWeight: "700", color: tokens.text, paddingRight: 8 }}>
            {row.label}
          </Text>
          <Text style={{ flex: 1, fontSize: 13, color: tokens.muted }}>{row.value}</Text>
        </View>
      ))}
    </View>
  );

  const renderReviewsBody = () => (
    <View style={{ gap: 12, paddingTop: 10 }}>
      {/* Rating Summary + Full-Catalog 5-Star Histogram */}
      <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderCurve: "continuous", borderWidth: 1, borderColor: borderCol, padding: 14, gap: 10 }}>
        <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10 }}>
          <View style={{ flexDirection: "row", alignItems: "baseline", gap: 6 }}>
            <Text style={{ fontSize: 28, fontWeight: "800", color: tokens.text, fontVariant: ["tabular-nums"] }}>
              {displayedReviewAverage}
            </Text>
            <View>
              <View style={{ flexDirection: "row", gap: 2 }}>
                {[1, 2, 3, 4, 5].map((s) => (
                  <Ionicons
                    key={s}
                    name={s <= Math.round(parseFloat(displayedReviewAverage) || 0) ? "star" : "star-outline"}
                    size={13}
                    color="#F59E0B"
                  />
                ))}
              </View>
              <Text style={{ fontSize: 11.5, color: tokens.muted, marginTop: 2 }}>
                {displayedReviewCount} {displayedReviewCount === 1 ? "review" : "reviews"}
              </Text>
            </View>
          </View>
          {(detailExtra ? detailExtra.reviews_allowed : true) && (
            <Pressable
              onPress={() => {
                triggerImpact();
                setReviewError("");
                setReviewSuccessMsg("");
                setReviewModalOpen(true);
              }}
              style={({ pressed }) => ({
                flexDirection: "row",
                alignItems: "center",
                gap: 5,
                paddingHorizontal: 12,
                paddingVertical: 8,
                borderRadius: 10,
                borderCurve: "continuous",
                backgroundColor: tokens.accent,
                opacity: pressed ? 0.8 : 1,
              })}
            >
              <Feather name="edit-3" size={13} color={tokens.accentInk} />
              <Text style={{ color: tokens.accentInk, fontSize: 12.5, fontWeight: "700" }}>Write a Review</Text>
            </Pressable>
          )}
        </View>

        {histogramTotal > 0 && (
          <View style={{ gap: 5 }}>
            {[5, 4, 3, 2, 1].map((star) => {
              const cnt = ratingHistogram[star] || 0;
              const pct = histogramTotal > 0 ? Math.round((cnt / histogramTotal) * 100) : 0;
              return (
                <View key={star} style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                  <Text style={{ width: 26, fontSize: 12, color: tokens.text, fontWeight: "600", fontVariant: ["tabular-nums"] }}>
                    {star}★
                  </Text>
                  <View style={{ flex: 1, height: 7, backgroundColor: borderCol, borderRadius: 999, overflow: "hidden" }}>
                    <View style={{ width: (pct + "%") as never, height: "100%", backgroundColor: "#F59E0B" }} />
                  </View>
                  <Text style={{ width: 30, fontSize: 11.5, color: tokens.muted, textAlign: "right", fontVariant: ["tabular-nums"] }}>
                    {cnt}
                  </Text>
                </View>
              );
            })}
            {!hasBridgeRatingCounts && displayedReviewCount > reviews.length && (
              <Text style={{ fontSize: 11, color: tokens.muted, marginTop: 2 }}>
                Based on recent reviews
              </Text>
            )}
          </View>
        )}
      </View>

      {reviews.length === 0 ? (
        <Text style={{ fontSize: 13, color: tokens.muted }}>
          No customer reviews yet. Be the first to share your thoughts!
        </Text>
      ) : (
        <View style={{ borderTopWidth: StyleSheet.hairlineWidth, borderTopColor: borderCol }}>
          {reviews.map((rev) => {
            const formattedDate = formatReviewDate(rev.date_created);
            return (
              <View
                key={rev.id}
                style={{
                  paddingVertical: 12,
                  borderBottomWidth: StyleSheet.hairlineWidth,
                  borderBottomColor: borderCol,
                  gap: 5,
                }}
              >
                <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                  <View style={{ flexDirection: "row", alignItems: "center", gap: 6, flex: 1 }}>
                    <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={1}>
                      {rev.reviewer}
                    </Text>
                    {rev.verified && (
                      <View style={{ flexDirection: "row", alignItems: "center", gap: 3, backgroundColor: "rgba(5,150,105,0.14)", paddingHorizontal: 6, paddingVertical: 2, borderRadius: 999 }}>
                        <Feather name="check-circle" size={10} color="#059669" />
                        <Text style={{ fontSize: 10.5, fontWeight: "700", color: "#059669" }}>Verified</Text>
                      </View>
                    )}
                  </View>
                  {formattedDate !== "" && (
                    <Text style={{ fontSize: 11.5, color: tokens.muted }}>{formattedDate}</Text>
                  )}
                </View>
                <View style={{ flexDirection: "row", gap: 2 }}>
                  {[1, 2, 3, 4, 5].map((s) => (
                    <Ionicons
                      key={s}
                      name={s <= Math.round(rev.rating || 5) ? "star" : "star-outline"}
                      size={12}
                      color="#F59E0B"
                    />
                  ))}
                </View>
                <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>{rev.review}</Text>
              </View>
            );
          })}
        </View>
      )}

      {reviewsHasMore && (
        <Pressable
          onPress={() => void loadMoreReviews()}
          style={({ pressed }) => ({
            alignSelf: "center",
            paddingHorizontal: 16,
            paddingVertical: 9,
            borderRadius: 10,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            opacity: pressed ? 0.7 : 1,
          })}
        >
          <Text style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }}>Load More Reviews</Text>
        </Pressable>
      )}
    </View>
  );

  const showStepperInBar = !isGrouped && !isExternal && !soldIndividually && inStock && pdpCfg.show_qty_stepper;
  const showBuyNowInBar = pdpCfg.show_buy_now && !isExternal && !isGrouped && inStock;

  return (
    <View style={{ flex: 1, backgroundColor: tokens.bg }}>
      <Stack.Screen options={headerOptions} />

      <ScrollView
        ref={mainScrollRef}
        style={{ flex: 1 }}
        contentContainerStyle={{ paddingBottom: 28 }}
        onScroll={handleMainScroll}
        scrollEventThrottle={16}
      >
        {/* Hero Image Gallery */}
        <View style={{ paddingHorizontal: heroPadX, paddingTop: pdpCfg.pdp_preset === "editorial" ? 0 : 8 }}>
          <View style={{ borderRadius: heroRadius, borderCurve: "continuous", overflow: "hidden", backgroundColor: subtleBg }}>
            {galleryImages.length > 0 ? (
              <ScrollView
                ref={galleryScrollRef}
                horizontal
                pagingEnabled
                showsHorizontalScrollIndicator={false}
                onMomentumScrollEnd={(e) => {
                  const idx = Math.round(e.nativeEvent.contentOffset.x / Math.max(1, heroWidth));
                  setActiveImageIdx(Math.max(0, Math.min(galleryImages.length - 1, idx)));
                }}
              >
                {galleryImages.map((uri, idx) => (
                  <Pressable
                    key={uri + "-" + idx}
                    onPress={() => {
                      setLightboxIdx(idx);
                      setAndroidZoomed(false);
                      setLightboxOpen(true);
                    }}
                  >
                    <Image
                      source={{ uri }}
                      recyclingKey={"pdp-" + product.id + "-" + idx}
                      contentFit="cover"
                      style={{ width: heroWidth, height: heroHeight }}
                    />
                  </Pressable>
                ))}
              </ScrollView>
            ) : fallbackHeroSrc ? (
              <Image
                source={fallbackHeroSrc}
                recyclingKey={"pdp-studio-" + product.id}
                contentFit="cover"
                style={{ width: heroWidth, height: heroHeight }}
              />
            ) : (
              <View style={{ width: heroWidth, height: heroHeight, alignItems: "center", justifyContent: "center" }}>
                <Feather name="image" size={32} color={tokens.muted} />
                <Text style={{ color: tokens.muted, marginTop: 6, fontSize: 12.5 }}>No Product Image</Text>
              </View>
            )}

            {/* Top-left Sale % Badge on Hero */}
            {salePct > 0 && (
              <View
                style={{
                  position: "absolute",
                  top: 12,
                  left: 12,
                  backgroundColor: "#DC2626",
                  paddingHorizontal: 9,
                  paddingVertical: 4,
                  borderRadius: 999,
                }}
              >
                <Text style={{ color: "#FFFFFF", fontSize: 11, fontWeight: "800", fontVariant: ["tabular-nums"] }}>
                  -{salePct}%
                </Text>
              </View>
            )}

            {/* Bottom-right 1 / N Counter Pill */}
            {galleryImages.length > 1 && (
              <View
                style={{
                  position: "absolute",
                  bottom: 12,
                  right: 12,
                  backgroundColor: "rgba(15,23,42,0.72)",
                  paddingHorizontal: 10,
                  paddingVertical: 4,
                  borderRadius: 999,
                }}
              >
                <Text style={{ color: "#FFFFFF", fontSize: 11.5, fontWeight: "700", fontVariant: ["tabular-nums"] }}>
                  {activeImageIdx + 1} / {galleryImages.length}
                </Text>
              </View>
            )}
          </View>

          {/* Pagination Dots + Horizontal Thumbnail Strip */}
          {galleryImages.length > 1 && (
            <View style={{ marginTop: 10, gap: 8 }}>
              <View style={{ flexDirection: "row", justifyContent: "center", gap: 6 }}>
                {galleryImages.map((uri, idx) => (
                  <View
                    key={"dot-" + uri + "-" + idx}
                    style={{
                      width: idx === activeImageIdx ? 18 : 6,
                      height: 6,
                      borderRadius: 999,
                      backgroundColor: idx === activeImageIdx ? tokens.accent : borderCol,
                    }}
                  />
                ))}
              </View>
              <ScrollView
                horizontal
                showsHorizontalScrollIndicator={false}
                contentContainerStyle={{ gap: 8, paddingHorizontal: pdpCfg.pdp_preset === "editorial" ? 16 : 2 }}
              >
                {galleryImages.map((uri, idx) => {
                  const active = idx === activeImageIdx;
                  return (
                    <Pressable
                      key={"thumb-" + uri + "-" + idx}
                      onPress={() => {
                        setActiveImageIdx(idx);
                        galleryScrollRef.current?.scrollTo({ x: idx * heroWidth, animated: true });
                      }}
                      style={{
                        width: 56,
                        height: 56,
                        borderRadius: 10,
                        borderCurve: "continuous",
                        overflow: "hidden",
                        borderWidth: active ? 2 : 1,
                        borderColor: active ? tokens.accent : borderCol,
                        opacity: active ? 1 : 0.72,
                      }}
                    >
                      <Image source={{ uri }} contentFit="cover" style={{ width: "100%", height: "100%" }} />
                    </Pressable>
                  );
                })}
              </ScrollView>
            </View>
          )}
        </View>

        {/* Above-the-Fold Buy Box */}
        <View style={{ paddingHorizontal: 18, paddingTop: 16, gap: 16 }}>
          {/* Meta cluster: Category + Stock + SKU */}
          <View style={{ gap: 8 }}>
            <View style={{ flexDirection: "row", flexWrap: "wrap", alignItems: "center", gap: 7 }}>
              {product.categories?.[0]?.name && (
                <View style={{ backgroundColor: subtleBg, paddingHorizontal: 9, paddingVertical: 4, borderRadius: 999 }}>
                  <Text style={{ color: tokens.muted, fontSize: 11, fontWeight: "700", textTransform: "uppercase" }}>
                    {product.categories[0].name}
                  </Text>
                </View>
              )}
              {pdpCfg.show_sku_stock && (
                <>
                  {isDigitalProduct && (
                    <View style={{ backgroundColor: "rgba(2,132,199,0.14)", paddingHorizontal: 8, paddingVertical: 4, borderRadius: 999 }}>
                      <Text style={{ color: tokens.accent, fontSize: 11, fontWeight: "700" }}>Digital Download</Text>
                    </View>
                  )}
                  {isBackorder ? (
                    <View style={{ backgroundColor: "rgba(217,119,6,0.16)", paddingHorizontal: 8, paddingVertical: 4, borderRadius: 999 }}>
                      <Text style={{ color: "#D97706", fontSize: 11, fontWeight: "700" }}>Backorder</Text>
                    </View>
                  ) : !inStock ? (
                    <View style={{ backgroundColor: tokens.isDark ? "rgba(248,113,113,0.16)" : "rgba(220,38,38,0.14)", paddingHorizontal: 8, paddingVertical: 4, borderRadius: 999 }}>
                      <Text style={{ color: tokens.errorText, fontSize: 11, fontWeight: "700" }}>Out of Stock</Text>
                    </View>
                  ) : typeof stockQty === "number" && stockQty > 0 && stockQty <= 12 ? (
                    <View style={{ backgroundColor: "rgba(217,119,6,0.14)", paddingHorizontal: 8, paddingVertical: 4, borderRadius: 999 }}>
                      <Text style={{ color: "#D97706", fontSize: 11, fontWeight: "700", fontVariant: ["tabular-nums"] }}>
                        Only {stockQty} left
                      </Text>
                    </View>
                  ) : (
                    <View style={{ backgroundColor: "rgba(5,150,105,0.14)", paddingHorizontal: 8, paddingVertical: 4, borderRadius: 999 }}>
                      <Text style={{ color: "#059669", fontSize: 11, fontWeight: "700" }}>In Stock</Text>
                    </View>
                  )}
                  {displaySku !== "" && (
                    <Pressable
                      onPress={() => void handleCopySku()}
                      style={({ pressed }) => ({
                        flexDirection: "row",
                        alignItems: "center",
                        gap: 4,
                        paddingHorizontal: 8,
                        paddingVertical: 4,
                        borderRadius: 999,
                        backgroundColor: skuCopied ? "rgba(5,150,105,0.14)" : subtleBg,
                        opacity: pressed ? 0.7 : 1,
                      })}
                    >
                      <Feather name={skuCopied ? "check" : "copy"} size={11} color={skuCopied ? "#059669" : tokens.muted} />
                      <Text selectable style={{ fontSize: 11, fontWeight: "600", color: skuCopied ? "#059669" : tokens.muted }}>
                        {skuCopied ? "Copied" : "SKU: " + displaySku}
                      </Text>
                    </Pressable>
                  )}
                </>
              )}
            </View>

            {/* Product Title */}
            <Text
              onLayout={(e) => {
                titleOffsetYRef.current = e.nativeEvent.layout.y + heroHeight;
              }}
              style={{ fontSize: 22, fontWeight: "800", color: tokens.text, lineHeight: 28, fontFamily: tokens.headingFont }}
            >
              {product.name}
            </Text>

            {/* Clickable Rating Summary Chip -> Smooth-Scrolls to Reviews */}
            {pdpCfg.show_reviews && (displayedReviewCount > 0 || parseFloat(displayedReviewAverage) > 0) && (
              <Pressable
                onPress={jumpToReviews}
                style={({ pressed }) => ({
                  flexDirection: "row",
                  alignItems: "center",
                  alignSelf: "flex-start",
                  gap: 5,
                  opacity: pressed ? 0.7 : 1,
                })}
              >
                <Ionicons name="star" size={14} color="#F59E0B" />
                <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text, fontVariant: ["tabular-nums"] }}>
                  {displayedReviewAverage}
                </Text>
                <Text style={{ fontSize: 13, color: tokens.muted }}>
                  ({displayedReviewCount} {displayedReviewCount === 1 ? "review" : "reviews"})
                </Text>
                <Feather name="chevron-right" size={14} color={tokens.muted} />
              </Pressable>
            )}

            {/* Price Row: Sale + Strikethrough Regular + Savings % Pill */}
            <View style={{ flexDirection: "row", alignItems: "baseline", flexWrap: "wrap", gap: 9, marginTop: 2 }}>
              <Text style={{ fontSize: 25, fontWeight: "800", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                {displayPrice}
              </Text>
              {regularPriceDisplay !== "" && (
                <Text style={{ fontSize: 15.5, color: tokens.muted, textDecorationLine: "line-through", fontVariant: ["tabular-nums"] }}>
                  {regularPriceDisplay}
                </Text>
              )}
              {salePct > 0 && (
                <View style={{ backgroundColor: "rgba(5,150,105,0.14)", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 6 }}>
                  <Text style={{ color: "#059669", fontSize: 11.5, fontWeight: "800", fontVariant: ["tabular-nums"] }}>
                    Save {salePct}%
                  </Text>
                </View>
              )}
            </View>

            {/* Short Description Above the Fold */}
            {shortDescNodes.length > 0 && (
              <View style={{ marginTop: 2 }}>
                <GutenbergRenderer accentHex={tokens.accent} dark={tokens.isDark} nodes={shortDescNodes} showFontControls={false} />
              </View>
            )}
          </View>

          {/* Smart Variation Swatches (Color Circles + Variation Image Thumbs + Pills) */}
          {isVariable && matrix && matrix.attributes.length > 0 && (
            <View style={{ gap: 14, paddingTop: 4 }}>
              {matrix.attributes.map((attr, attrIdx) => {
                const chosenVal = selectedAttrs[attr.slug] || "";
                const chosenLabel = attr.options.find((o) => o.value === chosenVal)?.label || chosenVal;
                const colorMode = isColorAttribute(attr.name, attr.slug);
                const imgMap = attrImageSwatches[attr.slug];
                const isSizeAttr = /size|fit|length|dimension/i.test(attr.name + " " + attr.slug);
                const hasSizeAttr = matrix.attributes.some((a) => /size|fit|length|dimension/i.test(a.name + " " + a.slug));
                const showSizeGuideLink = pdpCfg.show_size_guide && (isSizeAttr || (!hasSizeAttr && attrIdx === 0));
                return (
                  <View key={attr.slug} style={{ gap: 8 }}>
                    <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                      <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text, flex: 1 }}>
                        {attr.name}
                        {chosenLabel ? ": " : ""}
                        <Text style={{ fontWeight: "500", color: tokens.muted }}>{chosenLabel}</Text>
                      </Text>
                      <View style={{ flexDirection: "row", alignItems: "center", gap: 10 }}>
                        {showSizeGuideLink && (
                          <Pressable
                            accessibilityRole="button"
                            accessibilityLabel="Open Size Guide"
                            onPress={openSizeGuideSheet}
                            style={{ flexDirection: "row", alignItems: "center", gap: 2 }}
                          >
                            <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.accent }}>Size Guide</Text>
                            <Feather name="chevron-right" size={14} color={tokens.accent} />
                          </Pressable>
                        )}
                        {chosenVal !== "" && (
                          <Pressable
                            onPress={() => {
                              triggerImpact();
                              setSelectedAttrs((prev) => {
                                const next = { ...prev };
                                delete next[attr.slug];
                                return next;
                              });
                            }}
                          >
                            <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.muted }}>Clear</Text>
                          </Pressable>
                        )}
                      </View>
                    </View>
                    <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 9 }}>
                      {attr.options.map((opt) => {
                        const isSelected = chosenVal === opt.value;
                        const candidate = matchVariation(matrix.variations, { ...selectedAttrs, [attr.slug]: opt.value });
                        const oos = Boolean(candidate && (!candidate.purchasable || candidate.stock_status === "outofstock"));
                        const swatchImg = !colorMode && imgMap ? imgMap[opt.value] : undefined;
                        const swatchHex = colorMode ? resolveColorHex(opt.label, opt.value) : null;

                        if (swatchHex) {
                          const light = isLightHex(swatchHex);
                          return (
                            <Pressable
                              key={opt.value}
                              accessibilityRole="button"
                              accessibilityLabel={attr.name + " " + opt.label + (oos ? " out of stock" : "")}
                              onPress={() => {
                                triggerImpact();
                                setSelectedAttrs((prev) => ({ ...prev, [attr.slug]: opt.value }));
                              }}
                              style={({ pressed }) => ({
                                width: 34,
                                height: 34,
                                borderRadius: 17,
                                padding: 2,
                                borderWidth: isSelected ? 2 : 1,
                                borderColor: isSelected ? tokens.accent : borderCol,
                                alignItems: "center",
                                justifyContent: "center",
                                opacity: oos ? 0.35 : pressed ? 0.78 : 1,
                              })}
                            >
                              <View
                                style={{
                                  width: 26,
                                  height: 26,
                                  borderRadius: 13,
                                  backgroundColor: swatchHex,
                                  borderWidth: light ? 1 : 0,
                                  borderColor: "rgba(15,23,42,0.18)",
                                  alignItems: "center",
                                  justifyContent: "center",
                                }}
                              >
                                {isSelected && (
                                  <Feather name="check" size={14} color={light ? "#0F172A" : "#FFFFFF"} />
                                )}
                              </View>
                            </Pressable>
                          );
                        }

                        if (swatchImg) {
                          return (
                            <Pressable
                              key={opt.value}
                              accessibilityRole="button"
                              accessibilityLabel={attr.name + " " + opt.label}
                              onPress={() => {
                                triggerImpact();
                                setSelectedAttrs((prev) => ({ ...prev, [attr.slug]: opt.value }));
                              }}
                              style={({ pressed }) => ({
                                width: 46,
                                height: 46,
                                borderRadius: 10,
                                borderCurve: "continuous",
                                overflow: "hidden",
                                borderWidth: isSelected ? 2 : 1,
                                borderColor: isSelected ? tokens.accent : borderCol,
                                opacity: oos ? 0.38 : pressed ? 0.8 : 1,
                              })}
                            >
                              <Image source={{ uri: swatchImg }} contentFit="cover" style={{ width: "100%", height: "100%" }} />
                            </Pressable>
                          );
                        }

                        return (
                          <Pressable
                            key={opt.value}
                            onPress={() => {
                              triggerImpact();
                              setSelectedAttrs((prev) => ({ ...prev, [attr.slug]: opt.value }));
                            }}
                            style={({ pressed }) => ({
                              paddingHorizontal: 14,
                              paddingVertical: 9,
                              borderRadius: 10,
                              borderCurve: "continuous",
                              borderWidth: 1.5,
                              borderColor: isSelected ? tokens.accent : borderCol,
                              backgroundColor: isSelected ? tokens.accent : tokens.card,
                              opacity: oos ? 0.42 : pressed ? 0.78 : 1,
                            })}
                          >
                            <Text
                              style={{
                                color: isSelected ? tokens.accentInk : tokens.text,
                                fontSize: 13,
                                fontWeight: "600",
                                textDecorationLine: oos ? "line-through" : "none",
                              }}
                            >
                              {opt.label}
                            </Text>
                          </Pressable>
                        );
                      })}
                    </View>
                  </View>
                );
              })}
            </View>
          )}

          {pdpCfg.show_size_guide && (!isVariable || !matrix || matrix.attributes.length === 0) && (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Open Size Guide"
              onPress={openSizeGuideSheet}
              style={{ flexDirection: "row", alignItems: "center", alignSelf: "flex-start", gap: 4 }}
            >
              <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.accent }}>Size Guide</Text>
              <Feather name="chevron-right" size={14} color={tokens.accent} />
            </Pressable>
          )}

          {/* Grouped Product Children */}
          {isGrouped && groupedChildren.length > 0 && (
            <View style={{ gap: 8 }}>
              <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text }}>Included Items</Text>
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
                      borderCurve: "continuous",
                      padding: 10,
                      gap: 10,
                    }}
                  >
                    {child.images?.[0]?.src ? (
                      <Image source={{ uri: child.images[0].src }} contentFit="cover" style={{ width: 46, height: 46, borderRadius: 8 }} />
                    ) : null}
                    <View style={{ flex: 1 }}>
                      <Text style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }} numberOfLines={1}>{child.name}</Text>
                      <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                        {formatMinorPrice(child.prices.price, child.prices.currency_minor_unit, child.prices.currency_symbol, child.prices.currency_prefix, child.prices.currency_suffix)}
                      </Text>
                    </View>
                    <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                      <Pressable
                        onPress={() => {
                          triggerImpact();
                          setGroupedQty((prev) => ({ ...prev, [child.id]: Math.max(0, cQty - 1) }));
                        }}
                        style={{ width: 32, height: 32, borderRadius: 8, borderWidth: 1, borderColor: borderCol, alignItems: "center", justifyContent: "center" }}
                      >
                        <Text style={{ color: tokens.text, fontWeight: "700" }}>−</Text>
                      </Pressable>
                      <Text style={{ color: tokens.text, fontWeight: "700", minWidth: 20, textAlign: "center", fontVariant: ["tabular-nums"] }}>
                        {cQty}
                      </Text>
                      <Pressable
                        onPress={() => {
                          triggerImpact();
                          setGroupedQty((prev) => ({ ...prev, [child.id]: cQty + 1 }));
                        }}
                        style={{ width: 32, height: 32, borderRadius: 8, borderWidth: 1, borderColor: borderCol, alignItems: "center", justifyContent: "center" }}
                      >
                        <Text style={{ color: tokens.text, fontWeight: "700" }}>+</Text>
                      </Pressable>
                    </View>
                  </View>
                );
              })}
            </View>
          )}

          {soldIndividually && !isExternal && (
            <Text style={{ fontSize: 12, color: tokens.muted }}>Limited to 1 per order (sold individually).</Text>
          )}

          {/* Inline Cart Feedback Banner */}
          {feedback !== "" && (
            <View
              style={{
                flexDirection: "row",
                justifyContent: "space-between",
                alignItems: "center",
                gap: 8,
                backgroundColor: feedback.startsWith("Added") ? "rgba(5, 150, 105, 0.12)" : tokens.card,
                borderWidth: 1,
                borderColor: feedback.startsWith("Added") ? "rgba(5, 150, 105, 0.38)" : borderCol,
                borderRadius: 12,
                borderCurve: "continuous",
                padding: 11,
              }}
            >
              <View style={{ flexDirection: "row", alignItems: "center", gap: 7, flex: 1 }}>
                {feedback.startsWith("Added") && <Feather name="check-circle" size={15} color="#059669" />}
                <Text style={{ fontSize: 13, fontWeight: feedback.startsWith("Added") ? "600" : "400", color: feedback.startsWith("Added") ? "#059669" : tokens.text, flex: 1 }}>
                  {feedback}
                </Text>
              </View>
              <Pressable onPress={() => router.push(resolveTabRoute("cart") as never)}>
                <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.accent }}>View Cart</Text>
              </Pressable>
            </View>
          )}

          {/* Trust / Delivery Strip */}
          {pdpCfg.show_trust_bar && (
            <View
              style={{
                backgroundColor: subtleBg,
                borderRadius: 14,
                borderCurve: "continuous",
                borderWidth: StyleSheet.hairlineWidth,
                borderColor: borderCol,
                padding: 12,
                gap: 8,
              }}
            >
              <View style={{ flexDirection: "row", alignItems: "center", gap: 9 }}>
                <Feather name={isDigitalProduct ? "zap" : "truck"} size={15} color={tokens.accent} />
                <Text style={{ flex: 1, fontSize: 13, fontWeight: "600", color: tokens.text }}>{effectiveTrust1}</Text>
              </View>
              <View style={{ flexDirection: "row", alignItems: "center", gap: 9 }}>
                <Feather name={isDigitalProduct ? "shield" : "rotate-ccw"} size={15} color={tokens.accent} />
                <Text style={{ flex: 1, fontSize: 13, fontWeight: "500", color: tokens.muted }}>{effectiveTrust2}</Text>
              </View>
            </View>
          )}

          {/* Rich Content Sections: Tabs or Accordion */}
          <View
            onLayout={(e) => {
              reviewsOffsetYRef.current = e.nativeEvent.layout.y;
            }}
            style={{ borderTopWidth: StyleSheet.hairlineWidth, borderTopColor: borderCol, paddingTop: 16 }}
          >
            {pdpCfg.details_style === "tabs" ? (
              <View>
                <View style={{ flexDirection: "row", borderBottomWidth: StyleSheet.hairlineWidth, borderBottomColor: borderCol }}>
                  {availableTabs.map((tab) => {
                    const active = activeTab === tab.id;
                    return (
                      <Pressable
                        key={tab.id}
                        onPress={() => {
                          triggerImpact();
                          setActiveTab(tab.id);
                        }}
                        style={{
                          flex: 1,
                          paddingVertical: 11,
                          alignItems: "center",
                          borderBottomWidth: 2,
                          borderBottomColor: active ? tokens.accent : "transparent",
                        }}
                      >
                        <Text style={{ fontSize: 13, fontWeight: active ? "700" : "600", color: active ? tokens.accent : tokens.muted }}>
                          {tab.label}
                        </Text>
                      </Pressable>
                    );
                  })}
                </View>
                {activeTab === "description" && renderDescriptionBody()}
                {activeTab === "specs" && pdpCfg.show_specs && renderSpecsBody()}
                {activeTab === "reviews" && pdpCfg.show_reviews && renderReviewsBody()}
              </View>
            ) : (
              <View>
                {availableTabs.map((sec) => {
                  const isOpen = Boolean(openAccordions[sec.id]);
                  return (
                    <View key={sec.id} style={{ borderBottomWidth: StyleSheet.hairlineWidth, borderBottomColor: borderCol, paddingVertical: 12 }}>
                      <Pressable
                        onPress={() => {
                          triggerImpact();
                          setOpenAccordions((prev) => ({ ...prev, [sec.id]: !prev[sec.id] }));
                        }}
                        style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}
                      >
                        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>{sec.label}</Text>
                        <Feather name={isOpen ? "chevron-up" : "chevron-down"} size={18} color={tokens.muted} />
                      </Pressable>
                      {isOpen && (
                        <View style={{ paddingTop: 4 }}>
                          {sec.id === "description" && renderDescriptionBody()}
                          {sec.id === "specs" && renderSpecsBody()}
                          {sec.id === "reviews" && renderReviewsBody()}
                        </View>
                      )}
                    </View>
                  );
                })}
              </View>
            )}
          </View>

          {/* Product Tags */}
          {((detailExtra?.tags && detailExtra.tags.length > 0) || (product.tags && product.tags.length > 0)) && (
            <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 6 }}>
              {(detailExtra?.tags && detailExtra.tags.length > 0 ? detailExtra.tags : product.tags || []).map((tag) => (
                <View key={tag.id + "-" + tag.slug} style={{ paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999, backgroundColor: subtleBg }}>
                  <Text style={{ fontSize: 11.5, color: tokens.muted, fontWeight: "600" }}>#{tag.name}</Text>
                </View>
              ))}
            </View>
          )}

          {/* Upsells / Related Products with Circular + -> Emerald Check Quick-Add */}
          {pdpCfg.show_related && related.length > 0 && (
            <View style={{ gap: 10, paddingTop: 6 }}>
              <Text style={{ fontSize: 16.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
                You May Also Like
              </Text>
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 12 }}>
                {related.map((rp) => {
                  const isAdded = Boolean(relatedAddedMap[rp.id]);
                  const rpPrice = formatMinorPrice(
                    rp.prices.price,
                    rp.prices.currency_minor_unit,
                    rp.prices.currency_symbol,
                    rp.prices.currency_prefix,
                    rp.prices.currency_suffix
                  );
                  return (
                    <Pressable
                      key={rp.id}
                      onPress={() => router.push(("/product/" + rp.id) as never)}
                      style={{
                        width: 156,
                        backgroundColor: tokens.card,
                        borderRadius: 14,
                        borderCurve: "continuous",
                        borderWidth: 1,
                        borderColor: borderCol,
                        overflow: "hidden",
                      }}
                    >
                      <View style={{ position: "relative" }}>
                        {(() => {
                          const relSrc = resolveBlockImageSource(rp.images?.[0]?.src, rp.slug, "hero-desk");
                          return relSrc ? (
                            <Image source={relSrc} recyclingKey={"rel-" + rp.id} cachePolicy="memory-disk" contentFit="cover" style={{ width: 156, height: 120 }} />
                          ) : (
                            <View style={{ width: 156, height: 120, backgroundColor: subtleBg }} />
                          );
                        })()}
                        <Pressable
                          accessibilityRole="button"
                          accessibilityLabel={"Quick add " + rp.name}
                          onPress={(ev) => {
                            ev.stopPropagation();
                            void handleQuickAddRelated(rp);
                          }}
                          style={({ pressed }) => ({
                            position: "absolute",
                            right: 8,
                            bottom: 8,
                            width: 30,
                            height: 30,
                            borderRadius: 15,
                            backgroundColor: isAdded ? "#059669" : tokens.accent,
                            alignItems: "center",
                            justifyContent: "center",
                            opacity: pressed ? 0.8 : 1,
                          })}
                        >
                          <Feather name={isAdded ? "check" : "plus"} size={15} color={isAdded ? "#FFFFFF" : tokens.accentInk} />
                        </Pressable>
                      </View>
                      <View style={{ padding: 10, gap: 4 }}>
                        <Text style={{ fontSize: 13, fontWeight: "600", color: tokens.text }} numberOfLines={2}>
                          {rp.name}
                        </Text>
                        <Text style={{ fontSize: 13.5, fontWeight: "800", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                          {rpPrice}
                        </Text>
                      </View>
                    </Pressable>
                  );
                })}
              </ScrollView>
            </View>
          )}

          {/* Recently Viewed Strip (auto-hidden when empty) */}
          {pdpCfg.show_recent && recentItems.length > 0 && (
            <View style={{ gap: 10, paddingTop: 4 }}>
              <Text style={{ fontSize: 15.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
                Recently Viewed
              </Text>
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
                {recentItems.map((rp) => (
                  <Pressable
                    key={"rec-" + rp.id}
                    onPress={() => router.push(("/product/" + rp.id) as never)}
                    style={{
                      width: 122,
                      backgroundColor: tokens.card,
                      borderRadius: 12,
                      borderCurve: "continuous",
                      borderWidth: 1,
                      borderColor: borderCol,
                      overflow: "hidden",
                    }}
                  >
                    {(() => {
                      const recSrc = resolveBlockImageSource(rp.images?.[0]?.src, rp.slug, "hero-desk");
                      return recSrc ? (
                        <Image source={recSrc} recyclingKey={"rec-" + rp.id} contentFit="cover" style={{ width: 122, height: 88 }} />
                      ) : (
                        <View style={{ width: 122, height: 88, backgroundColor: subtleBg }} />
                      );
                    })()}
                    <View style={{ padding: 8, gap: 2 }}>
                      <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.text }} numberOfLines={1}>
                        {rp.name}
                      </Text>
                      <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                        {formatMinorPrice(rp?.prices?.price || "0", rp?.prices?.currency_minor_unit ?? 2, rp?.prices?.currency_symbol || "$", rp?.prices?.currency_prefix, rp?.prices?.currency_suffix)}
                      </Text>
                    </View>
                  </Pressable>
                ))}
              </ScrollView>
            </View>
          )}
        </View>
      </ScrollView>

      {/* Sticky Bottom Purchase Bar (Fixed above insets.bottom) */}
      <View
        style={{
          backgroundColor: tokens.bg,
          borderTopWidth: StyleSheet.hairlineWidth,
          borderTopColor: borderCol,
          paddingHorizontal: 14,
          paddingTop: 10,
          paddingBottom: Math.max(12, insets.bottom),
        }}
      >
        {isExternal ? (
          <Pressable
            onPress={() => {
              const target = product.external_url || product.add_to_cart?.url || product.permalink || "";
              if (/^https?:\/\//i.test(target)) void WebBrowser.openBrowserAsync(target).catch(() => {});
            }}
            style={({ pressed }) => ({
              backgroundColor: tokens.accent,
              paddingVertical: 14,
              borderRadius: 14,
              borderCurve: "continuous",
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "center",
              gap: 8,
              opacity: pressed ? 0.85 : 1,
            })}
          >
            <Feather name="external-link" size={16} color={tokens.accentInk} />
            <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 15 }}>
              {product.button_text || product.add_to_cart?.text || "View External Store"}
            </Text>
          </Pressable>
        ) : (
          <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
            {showStepperInBar && (
              <View
                style={{
                  flexDirection: "row",
                  alignItems: "center",
                  borderWidth: 1,
                  borderColor: borderCol,
                  backgroundColor: tokens.card,
                  borderRadius: 12,
                  borderCurve: "continuous",
                  height: 48,
                  paddingHorizontal: 4,
                }}
              >
                <Pressable
                  accessibilityRole="button"
                  accessibilityLabel="Decrease quantity"
                  onPress={() => {
                    triggerImpact();
                    setQty((q) => Math.max(minQty, q - stepQty));
                  }}
                  style={{ width: 32, height: 40, alignItems: "center", justifyContent: "center" }}
                >
                  <Text style={{ fontSize: 18, fontWeight: "700", color: tokens.text }}>−</Text>
                </Pressable>
                <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text, minWidth: 22, textAlign: "center", fontVariant: ["tabular-nums"] }}>
                  {qty}
                </Text>
                <Pressable
                  accessibilityRole="button"
                  accessibilityLabel="Increase quantity"
                  onPress={() => {
                    triggerImpact();
                    setQty((q) => Math.min(maxQty, q + stepQty));
                  }}
                  style={{ width: 32, height: 40, alignItems: "center", justifyContent: "center" }}
                >
                  <Text style={{ fontSize: 18, fontWeight: "700", color: tokens.text }}>+</Text>
                </Pressable>
              </View>
            )}

            {!isGrouped && !inStock ? (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Notify Me When Back in Stock"
                onPress={() => {
                  triggerImpact();
                  setNotifyError("");
                  setNotifySuccess(false);
                  if (!notifyEmail && profile?.email) {
                    setNotifyEmail(profile.email);
                  }
                  setNotifyModalOpen(true);
                }}
                style={({ pressed }) => ({
                  flex: 1,
                  height: 48,
                  backgroundColor: tokens.accent,
                  borderRadius: 13,
                  borderCurve: "continuous",
                  flexDirection: "row",
                  alignItems: "center",
                  justifyContent: "center",
                  gap: 8,
                  paddingHorizontal: 14,
                  opacity: pressed ? 0.85 : 1,
                })}
              >
                <Feather name="bell" size={16} color={tokens.accentInk} />
                <Text numberOfLines={1} style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 14.5 }}>
                  Notify Me When Back in Stock
                </Text>
              </Pressable>
            ) : (
            <Pressable
              disabled={adding || buyingNow}
              onPress={() => void handleAddToCart()}
              style={({ pressed }) => ({
                flex: 1,
                height: 48,
                backgroundColor: justAdded ? "#059669" : tokens.accent,
                borderRadius: 13,
                borderCurve: "continuous",
                flexDirection: "row",
                alignItems: "center",
                justifyContent: "center",
                gap: 6,
                paddingHorizontal: 10,
                opacity: pressed ? 0.85 : 1,
              })}
            >
              {adding ? (
                <ActivityIndicator size="small" color={tokens.accentInk} />
              ) : justAdded ? (
                <Feather name="check" size={16} color="#FFFFFF" />
              ) : null}
              <Text
                numberOfLines={1}
                style={{
                  color: justAdded ? "#FFFFFF" : tokens.accentInk,
                  fontWeight: "700",
                  fontSize: showBuyNowInBar ? 13.5 : 15,
                }}
              >
                {adding
                  ? "Adding..."
                  : justAdded
                  ? inCartQty > 0
                    ? "In Cart (" + inCartQty + ")"
                    : "Added"
                  : isBackorder
                  ? "Pre-Order"
                  : isGrouped
                  ? "Add Selected"
                  : "Add to Cart"}
              </Text>
            </Pressable>
            )}

            {showBuyNowInBar && (
              <Pressable
                disabled={adding || buyingNow}
                onPress={() => void handleBuyNow()}
                style={({ pressed }) => ({
                  height: 48,
                  paddingHorizontal: 14,
                  borderRadius: 13,
                  borderCurve: "continuous",
                  borderWidth: 1.5,
                  borderColor: tokens.accent,
                  backgroundColor: tokens.card,
                  alignItems: "center",
                  justifyContent: "center",
                  opacity: pressed ? 0.8 : 1,
                })}
              >
                {buyingNow ? (
                  <ActivityIndicator size="small" color={tokens.accent} />
                ) : (
                  <Text style={{ color: tokens.accent, fontWeight: "700", fontSize: 13.5 }}>Buy Now</Text>
                )}
              </Pressable>
            )}
          </View>
        )}
      </View>

      {/* Zero-Dep Swipeable Fullscreen Lightbox Modal */}
      <Modal visible={lightboxOpen} transparent animationType="fade" onRequestClose={() => setLightboxOpen(false)}>
        <View style={{ flex: 1, backgroundColor: "rgba(0,0,0,0.96)" }}>
          <View
            style={{
              position: "absolute",
              top: insets.top + 12,
              left: 16,
              right: 16,
              zIndex: 20,
              flexDirection: "row",
              justifyContent: "space-between",
              alignItems: "center",
            }}
          >
            <View style={{ backgroundColor: "rgba(255,255,255,0.14)", paddingHorizontal: 11, paddingVertical: 5, borderRadius: 999 }}>
              <Text style={{ color: "#FFFFFF", fontSize: 12.5, fontWeight: "700", fontVariant: ["tabular-nums"] }}>
                {lightboxIdx + 1} / {Math.max(1, galleryImages.length)}
              </Text>
            </View>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Close lightbox"
              onPress={() => setLightboxOpen(false)}
              style={{ width: 40, height: 40, borderRadius: 20, backgroundColor: "rgba(255,255,255,0.18)", alignItems: "center", justifyContent: "center" }}
            >
              <Feather name="x" size={20} color="#FFFFFF" />
            </Pressable>
          </View>

          <ScrollView
            ref={lightboxScrollRef}
            horizontal
            pagingEnabled
            showsHorizontalScrollIndicator={false}
            contentOffset={{ x: lightboxIdx * width, y: 0 }}
            onMomentumScrollEnd={(e) => {
              const idx = Math.round(e.nativeEvent.contentOffset.x / Math.max(1, width));
              setLightboxIdx(Math.max(0, Math.min(galleryImages.length - 1, idx)));
              setAndroidZoomed(false);
            }}
          >
            {galleryImages.map((uri, idx) => (
              <ScrollView
                key={"lb-" + uri + "-" + idx}
                style={{ width, flex: 1 }}
                contentContainerStyle={{ flexGrow: 1, justifyContent: "center", alignItems: "center" }}
                maximumZoomScale={3}
                minimumZoomScale={1}
                showsHorizontalScrollIndicator={false}
                showsVerticalScrollIndicator={false}
              >
                <Pressable
                  onPress={() => {
                    if (Platform.OS !== "ios") {
                      setAndroidZoomed((z) => !z);
                    }
                  }}
                >
                  <Image
                    source={{ uri }}
                    contentFit="contain"
                    style={{
                      width: androidZoomed ? width * 1.85 : width,
                      height: androidZoomed ? width * 2.1 : width * 1.15,
                    }}
                  />
                </Pressable>
              </ScrollView>
            ))}
          </ScrollView>
        </View>
      </Modal>

      {/* Size Guide Modal Sheet (WP Page -> GutenbergRenderer with Size Chart Fallback) */}
      <Modal visible={sizeGuideOpen} transparent animationType="slide" onRequestClose={() => setSizeGuideOpen(false)}>
        <View style={{ flex: 1, justifyContent: "flex-end", backgroundColor: "rgba(0,0,0,0.52)" }}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Close size guide"
            onPress={() => setSizeGuideOpen(false)}
            style={StyleSheet.absoluteFill}
          />
          <View
            style={{
              backgroundColor: tokens.bg,
              borderTopLeftRadius: 22,
              borderTopRightRadius: 22,
              borderCurve: "continuous",
              maxHeight: "78%",
              paddingHorizontal: 20,
              paddingTop: 18,
              paddingBottom: Math.max(20, insets.bottom + 10),
              gap: 12,
            }}
          >
            <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
              <Text style={{ fontSize: 17, fontWeight: "800", color: tokens.text }}>{sizeGuideTitle}</Text>
              <Pressable onPress={() => setSizeGuideOpen(false)} style={{ padding: 6 }}>
                <Feather name="x" size={20} color={tokens.muted} />
              </Pressable>
            </View>
            <ScrollView showsVerticalScrollIndicator={false}>
              {sizeGuideLoading ? (
                <ActivityIndicator color={tokens.accent} style={{ paddingVertical: 28 }} />
              ) : sizeGuideHtml !== "" ? (
                <GutenbergRenderer accentHex={tokens.accent} dark={tokens.isDark} nodes={parseHtmlToGutenbergNodes(sizeGuideHtml)} showFontControls={false} />
              ) : (
                <View style={{ borderWidth: 1, borderColor: borderCol, borderRadius: 12, overflow: "hidden" }}>
                  <View style={{ flexDirection: "row", backgroundColor: subtleBg, paddingVertical: 10, paddingHorizontal: 12 }}>
                    {["Size", "US", "EU", "Chest (cm)"].map((h) => (
                      <Text key={h} style={{ flex: 1, fontSize: 12.5, fontWeight: "800", color: tokens.text }}>{h}</Text>
                    ))}
                  </View>
                  {[
                    ["S", "4-6", "34-36", "86-91"],
                    ["M", "8-10", "38-40", "94-99"],
                    ["L", "12-14", "42-44", "102-107"],
                    ["XL", "16", "46", "110-116"],
                  ].map((row, idx) => (
                    <View
                      key={row[0]}
                      style={{
                        flexDirection: "row",
                        paddingVertical: 10,
                        paddingHorizontal: 12,
                        borderTopWidth: StyleSheet.hairlineWidth,
                        borderTopColor: borderCol,
                        backgroundColor: idx % 2 === 0 ? tokens.card : subtleBg,
                      }}
                    >
                      {row.map((cell, ci) => (
                        <Text key={ci} style={{ flex: 1, fontSize: 12.5, fontWeight: ci === 0 ? "700" : "500", color: tokens.text, fontVariant: ["tabular-nums"] }}>
                          {cell}
                        </Text>
                      ))}
                    </View>
                  ))}
                </View>
              )}
            </ScrollView>
          </View>
        </View>
      </Modal>

      {/* Out-of-Stock Back-in-Stock Notify Me Modal */}
      <Modal visible={notifyModalOpen} transparent animationType="slide" onRequestClose={() => setNotifyModalOpen(false)}>
        <KeyboardAvoidingView
          behavior={Platform.OS === "ios" ? "padding" : "height"}
          style={{ flex: 1, justifyContent: "flex-end", backgroundColor: "rgba(0,0,0,0.52)" }}
        >
          <View
            style={{
              backgroundColor: tokens.bg,
              borderTopLeftRadius: 22,
              borderTopRightRadius: 22,
              borderCurve: "continuous",
              paddingHorizontal: 20,
              paddingTop: 18,
              paddingBottom: Math.max(20, insets.bottom + 10),
              gap: 14,
            }}
          >
            <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
              <Text style={{ fontSize: 17, fontWeight: "800", color: tokens.text }}>Back-in-Stock Alert</Text>
              <Pressable onPress={() => setNotifyModalOpen(false)} style={{ padding: 6 }}>
                <Feather name="x" size={20} color={tokens.muted} />
              </Pressable>
            </View>
            {notifySuccess ? (
              <View style={{ backgroundColor: "rgba(5,150,105,0.12)", borderWidth: 1, borderColor: "rgba(5,150,105,0.35)", borderRadius: 14, padding: 16, gap: 8, alignItems: "center" }}>
                <Feather name="check-circle" size={28} color="#059669" />
                <Text style={{ fontSize: 15.5, fontWeight: "800", color: "#059669" }}>✓ We&apos;ll Notify You</Text>
                <Text style={{ fontSize: 13, color: tokens.muted, textAlign: "center", lineHeight: 19 }}>
                  We&apos;ll email you as soon as {product.name} is back in stock.
                </Text>
                <Pressable
                  onPress={() => setNotifyModalOpen(false)}
                  style={{ backgroundColor: "#059669", paddingHorizontal: 22, paddingVertical: 10, borderRadius: 10, marginTop: 4 }}
                >
                  <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 13.5 }}>Done</Text>
                </Pressable>
              </View>
            ) : (
              <>
                <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
                  Enter your email and we&apos;ll send a one-time alert when {product.name} returns.
                </Text>
                <TextInput
                  value={notifyEmail}
                  onChangeText={setNotifyEmail}
                  placeholder="you@example.com"
                  placeholderTextColor={tokens.muted}
                  keyboardType="email-address"
                  autoCapitalize="none"
                  style={{
                    borderWidth: 1,
                    borderColor: borderCol,
                    backgroundColor: tokens.card,
                    color: tokens.text,
                    borderRadius: 12,
                    paddingHorizontal: 13,
                    paddingVertical: 12,
                    fontSize: 14,
                  }}
                />
                {notifyError !== "" && (
                  <Text style={{ fontSize: 12.5, color: tokens.errorText, fontWeight: "600" }}>{notifyError}</Text>
                )}
                <Pressable
                  disabled={notifySubmitting}
                  onPress={async () => {
                    const clean = notifyEmail.trim();
                    if (!clean || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(clean)) {
                      setNotifyError("Please enter a valid email address.");
                      return;
                    }
                    setNotifyError("");
                    setNotifySubmitting(true);
                    try {
                      if (!isOfflineSource()) {
                        await submitContactInquiry({
                          name: profile?.display_name || "App Shopper",
                          email: clean,
                          subject: "Back in Stock Request",
                          message: "Notify when back in stock: " + product.name,
                          fields: {
                            Product: product.name,
                            ProductID: String(product.id),
                            SKU: displaySku || "N/A",
                          },
                        });
                      }
                      triggerSuccess();
                      setNotifySuccess(true);
                    } catch (err) {
                      setNotifyError(err instanceof Error ? err.message : "Could not save alert right now.");
                    } finally {
                      setNotifySubmitting(false);
                    }
                  }}
                  style={({ pressed }) => ({
                    backgroundColor: tokens.accent,
                    paddingVertical: 13,
                    borderRadius: 12,
                    borderCurve: "continuous",
                    alignItems: "center",
                    opacity: notifySubmitting || pressed ? 0.8 : 1,
                  })}
                >
                  <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 14.5 }}>
                    {notifySubmitting ? "Saving..." : "Notify Me"}
                  </Text>
                </Pressable>
              </>
            )}
          </View>
        </KeyboardAvoidingView>
      </Modal>

      {/* Write-a-Review Modal (Text + 1-5 Star Rating, KeyboardAvoidingView) */}
      <Modal visible={reviewModalOpen} transparent animationType="slide" onRequestClose={() => setReviewModalOpen(false)}>
        <KeyboardAvoidingView
          behavior={Platform.OS === "ios" ? "padding" : "height"}
          style={{ flex: 1, justifyContent: "flex-end", backgroundColor: "rgba(0,0,0,0.52)" }}
        >
          <View
            style={{
              backgroundColor: tokens.bg,
              borderTopLeftRadius: 22,
              borderTopRightRadius: 22,
              borderCurve: "continuous",
              paddingHorizontal: 20,
              paddingTop: 18,
              paddingBottom: Math.max(20, insets.bottom + 10),
              gap: 14,
            }}
          >
            <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
              <Text style={{ fontSize: 17, fontWeight: "800", color: tokens.text }}>Write a Review</Text>
              <Pressable onPress={() => setReviewModalOpen(false)} style={{ padding: 6 }}>
                <Feather name="x" size={20} color={tokens.muted} />
              </Pressable>
            </View>

            {reviewSuccessMsg !== "" ? (
              <View style={{ backgroundColor: "rgba(5,150,105,0.12)", borderWidth: 1, borderColor: "rgba(5,150,105,0.35)", borderRadius: 14, padding: 16, gap: 10, alignItems: "center" }}>
                <Feather name="check-circle" size={28} color="#059669" />
                <Text style={{ fontSize: 15, fontWeight: "700", color: "#059669" }}>Review Submitted</Text>
                <Text style={{ fontSize: 13, color: tokens.text, textAlign: "center", lineHeight: 19 }}>
                  {reviewSuccessMsg}
                </Text>
                <Pressable
                  onPress={() => setReviewModalOpen(false)}
                  style={{ backgroundColor: "#059669", paddingHorizontal: 20, paddingVertical: 10, borderRadius: 10, marginTop: 4 }}
                >
                  <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 13.5 }}>Done</Text>
                </Pressable>
              </View>
            ) : (
              <>
                <View style={{ gap: 6 }}>
                  <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>Your Rating</Text>
                  <View style={{ flexDirection: "row", gap: 8 }}>
                    {[1, 2, 3, 4, 5].map((star) => (
                      <Pressable
                        key={star}
                        onPress={() => {
                          triggerImpact();
                          setReviewRating(star);
                        }}
                        style={{ padding: 4 }}
                      >
                        <Ionicons
                          name={star <= reviewRating ? "star" : "star-outline"}
                          size={28}
                          color={star <= reviewRating ? "#F59E0B" : tokens.muted}
                        />
                      </Pressable>
                    ))}
                  </View>
                </View>

                {!isLoggedIn && (
                  <View style={{ flexDirection: "row", gap: 10 }}>
                    <TextInput
                      value={guestReviewerName}
                      onChangeText={setGuestReviewerName}
                      placeholder="Your name"
                      placeholderTextColor={tokens.muted}
                      style={{
                        flex: 1,
                        minWidth: 0,
                        borderWidth: 1,
                        borderColor: borderCol,
                        backgroundColor: tokens.card,
                        color: tokens.text,
                        borderRadius: 10,
                        paddingHorizontal: 12,
                        paddingVertical: 10,
                        fontSize: 13.5,
                      }}
                    />
                    <TextInput
                      value={guestReviewerEmail}
                      onChangeText={setGuestReviewerEmail}
                      placeholder="Email address"
                      placeholderTextColor={tokens.muted}
                      keyboardType="email-address"
                      autoCapitalize="none"
                      style={{
                        flex: 1,
                        minWidth: 0,
                        borderWidth: 1,
                        borderColor: borderCol,
                        backgroundColor: tokens.card,
                        color: tokens.text,
                        borderRadius: 10,
                        paddingHorizontal: 12,
                        paddingVertical: 10,
                        fontSize: 13.5,
                      }}
                    />
                  </View>
                )}

                <TextInput
                  value={reviewText}
                  onChangeText={setReviewText}
                  placeholder="Share what you liked about fit, quality, or delivery (min 10 chars)..."
                  placeholderTextColor={tokens.muted}
                  multiline
                  numberOfLines={4}
                  textAlignVertical="top"
                  style={{
                    minHeight: 96,
                    borderWidth: 1,
                    borderColor: borderCol,
                    backgroundColor: tokens.card,
                    color: tokens.text,
                    borderRadius: 12,
                    paddingHorizontal: 12,
                    paddingVertical: 10,
                    fontSize: 13.5,
                  }}
                />

                {reviewError !== "" && (
                  <Text style={{ fontSize: 12.5, color: tokens.errorText, fontWeight: "600" }}>{reviewError}</Text>
                )}

                <Pressable
                  disabled={reviewSubmitting}
                  onPress={() => void handleSubmitReview()}
                  style={({ pressed }) => ({
                    backgroundColor: tokens.accent,
                    paddingVertical: 13,
                    borderRadius: 12,
                    borderCurve: "continuous",
                    alignItems: "center",
                    opacity: reviewSubmitting || pressed ? 0.8 : 1,
                  })}
                >
                  <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 14.5 }}>
                    {reviewSubmitting ? "Submitting..." : "Submit Review"}
                  </Text>
                </Pressable>
              </>
            )}
          </View>
        </KeyboardAvoidingView>
      </Modal>
    </View>
  );
}
`
}
