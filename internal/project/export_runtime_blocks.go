package project

import "fmt"

// buildBlockRendererTSX emits src/components/BlockRenderer.tsx:
// Virtualized paginated product_grid (FlatList or FlashList), live category_strip, debounced AbortController search_bar,
// live Store API cart_summary + coupons + shipping, complete profile_card My Account hub, virtualized posts_feed,
// live flash_sale_countdown, responsive bento_grid, and offline sample fallback ONLY when offline.
func buildBlockRendererTSX(flags FeatureFlags) string {
	listImport := ""
	listTag := "FlatList"
	listPerfProps := `initialNumToRender={4}
        maxToRenderPerBatch={4}
        windowSize={5}
        removeClippedSubviews={Platform.OS === "android"}`
	if flags.EnableFlashList {
		listImport = "\nimport { FlashList } from \"@shopify/flash-list\";"
		listTag = "FlashList"
		listPerfProps = `drawDistance={250}`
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
            onPress={() => void WebBrowser.openBrowserAsync(safeTarget).catch(() => {})}
            style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 10 }}
          >
            <Text style={{ color: pickContrastInk(accent), fontSize: 12.5, fontWeight: "700" }}>Open Page</Text>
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
  const { shouldSendGPC, canUseMarketingCookies } = useCompliance();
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
          accessibilityRole="link"
          onPress={() => void WebBrowser.openBrowserAsync(safeTarget).catch(() => {})}
          style={{ alignSelf: "flex-start", minHeight: 44, justifyContent: "center", backgroundColor: accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 10 }}
        >
          <Text style={{ color: pickContrastInk(accent), fontSize: 12.5, fontWeight: "700" }}>Open Page</Text>
        </Pressable>
      </View>
);
  }
  const webHeaders: Record<string, string> = shouldSendGPC ? { "Sec-GPC": "1" } : {};
  return (
    <View style={{ backgroundColor: tokens.card, borderRadius: tokens.radius, borderCurve: "continuous", borderWidth: 1, borderColor: borderCol, overflow: "hidden" }}>
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingHorizontal: 12, paddingVertical: 9, borderBottomWidth: 1, borderBottomColor: borderCol }}>
        <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }} numberOfLines={1}>{block.title}</Text>
        <Pressable accessibilityRole="link" onPress={() => void WebBrowser.openBrowserAsync(safeTarget).catch(() => {})} style={{ minHeight: 44, justifyContent: "center", paddingHorizontal: 6 }}>
          <Text style={{ fontSize: 11.5, fontWeight: "700", color: accent }}>Open</Text>
        </Pressable>
      </View>
      <View style={{ height: embedHeight }}>
        <WebView
          originWhitelist={["https://*", "http://*"]}
          source={{ uri: safeTarget, headers: webHeaders }}
          onShouldStartLoadWithRequest={(req) => {
            const target = (req.url || "").trim();
            if (!target) return false;
            if (isExternalAppScheme(target)) {
              void handleExternalCheckoutUrl(target);
              return false;
            }
            try {
              const parsed = new URL(target);
              if (parsed.protocol === "https:" || parsed.protocol === "http:") {
                return true;
              }
            } catch {
              // Reject malformed URLs
            }
            return false;
          }}
          thirdPartyCookiesEnabled={canUseMarketingCookies && !shouldSendGPC}
          style={{ flex: 1 }}
          startInLoadingState
        />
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
            <Text style={{ color: pickContrastInk(accent), fontWeight: "700", fontSize: 12 }}>Scan</Text>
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
.then((hit) => router.push(("/product/" + (hit.parent_id || hit.id)) as never))
.catch((err) => setError(err instanceof Error ? err.message: "No product found for SKU " + code));
        }}
      />`
	}

	tmpl := blockRendererTmplPart1 +
		blockRendererTmplCommerce +
		blockRendererTmplContent +
		blockRendererTmplBusiness +
		blockRendererTmplSwitch +
		blockRendererTmplTail
	return fmt.Sprintf(tmpl, listImport, barcodeImport, pushImport, webViewImport, barcodeState, barcodeBtn, barcodeModal, pushJSX, webEmbedBody, listTag, listPerfProps)
}

const blockRendererTmplPart1 = `// SleekLocal Press2App — Production Native BlockRenderer (39 Pure-JSON Blocks, Virtualized Catalogs, Live Cart, Account Hub, Live Posts)
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ActivityIndicator,
  FlatList,
  Linking,
  Modal,
  NativeScrollEvent,
  NativeSyntheticEvent,
  Platform,
  Pressable,
  RefreshControl,
  ScrollView,
  Share,
  StyleSheet,
  Switch,
  Text,
  TextInput,
  View,
  useWindowDimensions,
} from "react-native";%s%s%s%s
import { Image } from "expo-image";
import { useRouter } from "expo-router";
import * as WebBrowser from "expo-web-browser";
import Feather from "@expo/vector-icons/Feather";
import schema from "../config/app-schema.json";
import { pickContrastInk, useThemeTokens } from "../hooks/useThemeTokens";
import { AccentSurface } from "../core/components/AccentSurface";
import { useAppDrawer } from "../core/components/AppDrawer";
import { EmptyStateCard } from "../core/components/EmptyStateCard";
import { useCompliance } from "../core/compliance/ComplianceContext";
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
  fetchWordPressCPTPage,
  fetchWordPressPostsPage,
  getCachedProductsPageOffline,
  isOfflineSource,
  lookupBarcodeSKU,
  submitContactInquiry,
} from "../core/api/storeApi";
import { computeSalePercent, decodeHtmlEntities, estimateReadingMinutes, formatDecimalPrice, formatMinorPrice } from "../core/utils/html";
import { handleExternalCheckoutUrl, isExternalAppScheme, resolveTabRoute } from "../core/utils/deepLinks";
import { triggerImpact } from "../core/utils/haptics";
import { resolveBlockImageSource } from "../core/utils/studioPhotos";

const APP_ICON_ASSET = require("../../assets/icon.png");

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
    name: "Signature House Special",
    slug: "signature-special",
    type: "simple",
    short_description: "Sample catalog item — connect your WooCommerce store to stream live inventory.",
    average_rating: "4.9",
    on_sale: true,
    is_in_stock: true,
    prices: { price: "2400", regular_price: "3000", currency_symbol: "$", currency_minor_unit: 2 },
    images: [],
  },
  {
    id: 2,
    name: "Artisan Pour-Over Reserve",
    slug: "pourover",
    type: "simple",
    short_description: "Sample featured item — automatically replaced by your live products.",
    average_rating: "4.8",
    on_sale: false,
    is_in_stock: true,
    prices: { price: "1650", regular_price: "1650", currency_symbol: "$", currency_minor_unit: 2 },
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

  const isFullBleed = Boolean(
    block.props?.spacing &&
      typeof block.props.spacing === "object" &&
      (block.props.spacing as { full_bleed?: boolean }).full_bleed
  );
  const ink = pickContrastInk(accent);
  const isLightInk = ink === "#FFFFFF";
  return (
    <Pressable
      onPress={onPress}
      style={({ pressed }) => ({
        opacity: pressed ? 0.92: 1,
        borderRadius: isFullBleed ? 0 : 16,
        borderCurve: "continuous",
        backgroundColor: accent,
        padding: 16,
        gap: 8,
      })}
    >
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between" }}>
        <Text style={{ fontSize: 10.5, fontWeight: "800", color: ink, opacity: 0.9, letterSpacing: 0.6 }}>
          {typeof block.props?.badge === "string" ? block.props.badge: "FLASH SALE"}
        </Text>
        <View style={{ backgroundColor: isLightInk ? "rgba(0,0,0,0.22)" : "rgba(15,23,42,0.12)", paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 }}>
          <Text style={{ color: ink, fontSize: 12, fontWeight: "700", fontVariant: ["tabular-nums"] }}>
            {pad(h)}:{pad(m)}:{pad(s)}
          </Text>
        </View>
      </View>
      <Text style={{ fontSize: 17, fontWeight: "700", color: ink }}>{block.title}</Text>
      {typeof block.props?.subtitle === "string" && (
        <Text style={{ fontSize: 13, color: ink, opacity: 0.88 }}>{block.props.subtitle}</Text>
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
          <Text style={{ fontSize: 12.5, fontWeight: "600", color: selectedCategory === null ? pickContrastInk(accent): tokens.text }}>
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
              <Text style={{ fontSize: 12.5, fontWeight: "600", color: active ? pickContrastInk(accent): tokens.text }}>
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
    return () => {
      if (abortRef.current) {
        abortRef.current.abort();
        abortRef.current = null;
      }
    };
  }, []);

  useEffect(() => {
    const trimmed = query.trim();
    if (!trimmed) {
      if (abortRef.current) {
        abortRef.current.abort();
        abortRef.current = null;
      }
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
.then((res) => {
              if (!ctrl.signal.aborted) setProducts(res.items);
            })
.catch(() => {})
);
      }
      jobs.push(
        fetchWordPressPostsPage({ search: trimmed, perPage: 6, lang, signal: ctrl.signal })
.then((res) => {
            if (!ctrl.signal.aborted) setPosts(res.items);
          })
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
      router.push(("/product/" + (hit.parent_id || hit.id)) as never);
    } catch (err) {
      setError(err instanceof Error ? err.message: "No product found for SKU " + clean);
    }
  };

  const searchPlaceholder =
    typeof block.props?.placeholder === "string" && block.props.placeholder.trim()
      ? block.props.placeholder.trim()
      : block.title || "Search products & stories...";

  return (
    <View style={{ gap: 12 }}>
      <View style={{ flexDirection: "row", gap: 8, alignItems: "center" }}>
        <TextInput
          value={query}
          onChangeText={setQuery}
          placeholder={searchPlaceholder}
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
            <Text style={{ color: pickContrastInk(accent), fontWeight: "700", fontSize: 12.5 }}>Find</Text>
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

      {query.trim() !== "" && !loading && error === "" && products.length === 0 && posts.length === 0 && (() => {
        const es = (schema.system_screens as {
          empty_states?: { search?: { headline?: string; message?: string; cta_label?: string } };
        } | undefined)?.empty_states?.search;
        return (
          <EmptyStateCard
            icon="search"
            headline={es?.headline || "No matching results"}
            message={es?.message || "Try a shorter keyword or browse popular categories."}
            ctaLabel={es?.cta_label || "Clear Search"}
            onPress={() => setQuery("")}
          />
        );
      })()}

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
                  {formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol, p.prices.currency_prefix, p.prices.currency_suffix)}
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

`
