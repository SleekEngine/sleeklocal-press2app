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
	gradImport := ""
	heroScrimComp := `function HeroScrimOverlay({ fullBleed = false }: { fullBleed?: boolean }) {
  return (
    <View pointerEvents="none" style={StyleSheet.absoluteFill}>
      <View style={{ flex: 1, backgroundColor: fullBleed ? "rgba(8,11,18,0.12)" : "rgba(8,11,18,0.2)" }} />
      <View style={{ flex: 1, backgroundColor: fullBleed ? "rgba(8,11,18,0.44)" : "rgba(8,11,18,0.48)" }} />
      <View style={{ flex: 1.4, backgroundColor: fullBleed ? "rgba(8,11,18,0.86)" : "rgba(8,11,18,0.82)" }} />
    </View>
  );
}`
	if flags.EnableGradient {
		gradImport = "\nimport { LinearGradient } from \"expo-linear-gradient\";"
		heroScrimComp = `function HeroScrimOverlay({ fullBleed = false }: { fullBleed?: boolean }) {
  return (
    <LinearGradient
      pointerEvents="none"
      colors={fullBleed ? ["rgba(8,11,18,0.12)", "rgba(8,11,18,0.45)", "rgba(8,11,18,0.88)"] : ["rgba(8,11,18,0.18)", "rgba(8,11,18,0.5)", "rgba(8,11,18,0.84)"]}
      locations={[0, 0.52, 1]}
      start={{ x: 0, y: 0 }}
      end={{ x: 0, y: 1 }}
      style={StyleSheet.absoluteFill}
    />
  );
}`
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
		webViewImport = "\nimport { WebView } from \"react-native-webview\";\nconst NativeWebView = WebView as unknown as React.ComponentType<Record<string, unknown>>;"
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
  const hideChrome = block.props?.hide_chrome !== false;
  const hideChromeJS = "(function(){try{var s=document.createElement('style');s.textContent='header, footer, nav, .site-header, .site-footer, #masthead, #colophon, .cookie-notice { display: none !important; } body { padding-top: 0 !important; margin-top: 0 !important; }';document.head.appendChild(s);}catch(e){}true;})();";
  return (
    <View style={{ backgroundColor: tokens.card, borderRadius: tokens.radius, borderCurve: "continuous", borderWidth: 1, borderColor: borderCol, overflow: "hidden" }}>
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingHorizontal: 12, paddingVertical: 9, borderBottomWidth: 1, borderBottomColor: borderCol }}>
        <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }} numberOfLines={1}>{block.title}</Text>
        <Pressable accessibilityRole="link" onPress={() => void WebBrowser.openBrowserAsync(safeTarget).catch(() => {})} style={{ minHeight: 44, justifyContent: "center", paddingHorizontal: 6 }}>
          <Text style={{ fontSize: 11.5, fontWeight: "700", color: accent }}>Open</Text>
        </Pressable>
      </View>
      <View style={{ height: embedHeight }}>
        <NativeWebView
          originWhitelist={["https://*", "http://*"]}
          source={{ uri: safeTarget, headers: webHeaders }}
          injectedJavaScript={hideChrome ? hideChromeJS : undefined}
          onShouldStartLoadWithRequest={(req: { url?: string }) => {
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
	return fmt.Sprintf(tmpl, listImport, barcodeImport, pushImport, webViewImport, gradImport, heroScrimComp, barcodeState, barcodeBtn, barcodeModal, pushJSX, webEmbedBody, listTag, listPerfProps)
}

const blockRendererTmplPart1 = `// SleekLocal Press2App — Production Native BlockRenderer (45 Pure-JSON Blocks, Virtualized Catalogs, Live Cart, Account Hub, Live Posts)
import React, { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  ActivityIndicator,
  FlatList,
  KeyboardAvoidingView,
  Linking,
  Modal,
  NativeScrollEvent,
  NativeSyntheticEvent,
  PanResponder,
  Platform,
  Pressable,
  RefreshControl,
  ScrollView,
  StyleSheet,
  Switch,
  Text,
  TextInput,
  View,
  useWindowDimensions,
} from "react-native";%s%s%s%s%s
import AsyncStorage from "@react-native-async-storage/async-storage";
import { Image } from "expo-image";
import { useRouter } from "expo-router";
import * as WebBrowser from "expo-web-browser";
import Feather from "@expo/vector-icons/Feather";
import Ionicons from "@expo/vector-icons/Ionicons";
import schema from "../config/app-schema.json";
import { pickContrastInk, useThemeTokens } from "../hooks/useThemeTokens";
import { AccentSurface } from "../core/components/AccentSurface";
import { useAppDrawer } from "../core/components/AppDrawer";
import { EmptyStateCard } from "../core/components/EmptyStateCard";
import { useCompliance } from "../core/compliance/ComplianceContext";
import { useStore } from "../core/state/StoreContext";
import {
  OrderSummary,
  ProductReview,
  SAMPLE_POSTS,
  SAMPLE_PRODUCTS,
  StoreAttributeFacet,
  StoreCategory,
  StoreProduct,
  WORDPRESS_URL,
  WordPressPost,
  cacheProductsPageOffline,
  fetchAccountOrders,
  fetchRecentStoreReviews,
  fetchStoreCategories,
  fetchStoreCollectionData,
  fetchStoreProductsPage,
  fetchWordPressCategories,
  fetchWordPressCPTPage,
  fetchWordPressPageBySlug,
  fetchWordPressPostsPage,
  getCachedProductsPageOffline,
  isOfflineSource,
  lookupBarcodeSKU,
  submitContactInquiry,
} from "../core/api/storeApi";
import { computeSalePercent, decodeHtmlEntities, estimateReadingMinutes, formatDecimalPrice, formatMinorPrice, stripHtml } from "../core/utils/html";
import { handleExternalCheckoutUrl, isExternalAppScheme, resolveTabRoute } from "../core/utils/deepLinks";
import { copyToClipboard } from "../core/utils/clipboard";
import { triggerImpact } from "../core/utils/haptics";
import { resolveBlockImageSource } from "../core/utils/studioPhotos";

const APP_ICON_ASSET = require("../../assets/icon.png");

%s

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

function ProductQuickAddButton({
  product,
  accent,
  size = 32,
}: {
  product: StoreProduct;
  accent: string;
  size?: number;
}) {
  const { cart, addToCart, updateQty, removeItem } = useStore();
  const [busy, setBusy] = useState(false);

  const canQuickAdd = (product.type === "simple" || !product.type) && (product.is_in_stock || product.is_on_backorder);
  if (!canQuickAdd) return null;

  const matchingItems = (cart.items || []).filter((ci) => ci.id === product.id);
  const primaryItem = matchingItems[0];
  const inCartQty = matchingItems.reduce((sum, ci) => sum + (ci.quantity || 0), 0);

  const onIncrement = async () => {
    if (busy) return;
    triggerImpact();
    setBusy(true);
    try {
      await addToCart(product.id, 1);
    } catch {
      // Errors surface via store cartError state
    } finally {
      setBusy(false);
    }
  };

  const onDecrement = async () => {
    if (busy || !primaryItem) return;
    triggerImpact();
    setBusy(true);
    try {
      if (primaryItem.quantity > 1) {
        await updateQty(primaryItem.key, primaryItem.quantity - 1);
      } else {
        await removeItem(primaryItem.key);
      }
    } catch {
      // Errors surface via store cartError state
    } finally {
      setBusy(false);
    }
  };

  if (inCartQty >= 1) {
    return (
      <View
        style={{
          height: size,
          minWidth: 74,
          borderRadius: 999,
          backgroundColor: "#059669",
          flexDirection: "row",
          alignItems: "center",
          justifyContent: "space-between",
          paddingHorizontal: 2,
          opacity: busy ? 0.8 : 1,
        }}
      >
        <Pressable
          disabled={busy}
          accessibilityRole="button"
          accessibilityLabel={
            inCartQty === 1
              ? "Remove " + product.name + " from cart"
              : "Decrease quantity of " + product.name
          }
          hitSlop={4}
          onPress={() => void onDecrement()}
          style={({ pressed }) => ({
            width: 24,
            height: size - 4,
            borderRadius: 999,
            alignItems: "center",
            justifyContent: "center",
            opacity: pressed ? 0.72 : 1,
          })}
        >
          <Feather name="minus" size={13} color="#FFFFFF" />
        </Pressable>
        <Text
          style={{
            minWidth: 18,
            textAlign: "center",
            color: "#FFFFFF",
            fontSize: 12,
            fontWeight: "800",
            fontVariant: ["tabular-nums"],
          }}
        >
          {busy ? "·" : inCartQty}
        </Text>
        <Pressable
          disabled={busy}
          accessibilityRole="button"
          accessibilityLabel={"Increase quantity of " + product.name}
          hitSlop={4}
          onPress={() => void onIncrement()}
          style={({ pressed }) => ({
            width: 24,
            height: size - 4,
            borderRadius: 999,
            alignItems: "center",
            justifyContent: "center",
            opacity: pressed ? 0.72 : 1,
          })}
        >
          <Feather name="plus" size={13} color="#FFFFFF" />
        </Pressable>
      </View>
    );
  }

  return (
    <Pressable
      disabled={busy}
      accessibilityRole="button"
      accessibilityLabel={"Add " + product.name + " to cart"}
      hitSlop={6}
      onPress={() => void onIncrement()}
      style={({ pressed }) => ({
        width: size,
        height: size,
        borderRadius: 999,
        backgroundColor: accent,
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "center",
        opacity: busy ? 0.8 : pressed ? 0.88 : 1,
      })}
    >
      {busy ? (
        <ActivityIndicator size="small" color={pickContrastInk(accent)} />
      ) : (
        <Feather name="plus" size={15} color={pickContrastInk(accent)} />
      )}
    </Pressable>
  );
}

function UnifiedProductCard({
  item,
  accent,
  showQuickAdd = true,
  imageHeight = 148,
  horizontal = false,
  cardStyle,
  recyclingPrefix = "prod",
}: {
  item: StoreProduct;
  accent: string;
  showQuickAdd?: boolean;
  imageHeight?: number;
  horizontal?: boolean;
  cardStyle?: Record<string, unknown>;
  recyclingPrefix?: string;
}) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { isWishlisted, toggleWishlist } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";
  const regular = parseInt(item.prices.regular_price || "0", 10);
  const current = parseInt(item.prices.price || "0", 10);
  const pct = item.on_sale ? computeSalePercent(regular, current) : 0;
  const wished = isWishlisted(item.id);
  const cardSrc = resolveBlockImageSource(item.images?.[0]?.src, item.slug, "hero-desk");
  const ratingVal = parseFloat(item.average_rating || "0");

  if (horizontal) {
    return (
      <Pressable
        onPress={() => router.push(("/product/" + item.id) as never)}
        style={({ pressed }) => [
          {
            opacity: pressed ? 0.92 : 1,
            backgroundColor: tokens.card,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 10,
            flexDirection: "row",
            alignItems: "center",
            gap: 12,
          },
          cardStyle,
        ]}
      >
        <View style={{ width: 84, height: 84, borderRadius: Math.max(8, tokens.radius - 3), overflow: "hidden", position: "relative", backgroundColor: borderCol }}>
          {cardSrc ? (
            <Image
              source={cardSrc}
              recyclingKey={recyclingPrefix + "-h-" + item.id}
              cachePolicy="memory-disk"
              transition={140}
              contentFit="cover"
              style={{ width: "100%%", height: "100%%" }}
            />
          ) : null}
          {pct > 0 && (
            <View style={{ position: "absolute", top: 5, left: 5, backgroundColor: "#DC2626", paddingHorizontal: 5, paddingVertical: 2, borderRadius: 5 }}>
              <Text style={{ color: "#FFFFFF", fontSize: 9.5, fontWeight: "800" }}>-{pct}%%</Text>
            </View>
          )}
        </View>
        <View style={{ flex: 1, gap: 4 }}>
          <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 6 }}>
            {ratingVal > 0 ? (
              <View style={{ flexDirection: "row", alignItems: "center", gap: 4 }}>
                <Ionicons name="star" size={11} color="#F59E0B" />
                <Text style={{ fontSize: 11, fontWeight: "600", color: tokens.muted }}>{ratingVal.toFixed(1)}</Text>
              </View>
            ) : <View />}
            <Pressable
              accessibilityRole="button"
              accessibilityLabel={wished ? "Remove " + item.name + " from wishlist" : "Save " + item.name + " to wishlist"}
              hitSlop={6}
              onPress={() => {
                triggerImpact();
                toggleWishlist(item.id);
              }}
            >
              <Ionicons name={wished ? "heart" : "heart-outline"} size={17} color={wished ? "#F43F5E" : tokens.muted} />
            </Pressable>
          </View>
          <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }} numberOfLines={2}>
            {item.name}
          </Text>
          <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8, marginTop: 2 }}>
            <View style={{ flexDirection: "row", alignItems: "baseline", gap: 6 }}>
              <Text style={{ fontSize: 14.5, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix)}
              </Text>
              {item.on_sale && regular > current && (
                <Text style={{ fontSize: 11.5, color: tokens.muted, textDecorationLine: "line-through", fontVariant: ["tabular-nums"] }}>
                  {formatMinorPrice(item.prices.regular_price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix)}
                </Text>
              )}
            </View>
            {showQuickAdd && <ProductQuickAddButton product={item} accent={accent} size={32} />}
          </View>
        </View>
      </Pressable>
    );
  }

  return (
    <Pressable
      onPress={() => router.push(("/product/" + item.id) as never)}
      style={({ pressed }) => [
        {
          opacity: pressed ? 0.92 : 1,
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          overflow: "hidden",
        },
        cardStyle,
      ]}
    >
      <View style={{ position: "relative" }}>
        {cardSrc ? (
          <Image
            source={cardSrc}
            recyclingKey={recyclingPrefix + "-" + item.id}
            cachePolicy="memory-disk"
            transition={140}
            contentFit="cover"
            style={{ width: "100%%", height: imageHeight }}
          />
        ) : (
          <View style={{ width: "100%%", height: imageHeight, backgroundColor: borderCol, justifyContent: "center", alignItems: "center" }}>
            <Text style={{ fontSize: 11, color: tokens.muted }}>No Image</Text>
          </View>
        )}
        {pct > 0 && (
          <View style={{ position: "absolute", top: 8, left: 8, backgroundColor: "#DC2626", paddingHorizontal: 7, paddingVertical: 3, borderRadius: 6 }}>
            <Text style={{ color: "#FFFFFF", fontSize: 10.5, fontWeight: "800", fontVariant: ["tabular-nums"] }}>-{pct}%%</Text>
          </View>
        )}
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={wished ? "Remove " + item.name + " from wishlist" : "Save " + item.name + " to wishlist"}
          hitSlop={6}
          onPress={() => {
            triggerImpact();
            toggleWishlist(item.id);
          }}
          style={{
            position: "absolute",
            top: 8,
            right: 8,
            width: 32,
            height: 32,
            borderRadius: 16,
            backgroundColor: "rgba(15,23,42,0.65)",
            alignItems: "center",
            justifyContent: "center",
          }}
        >
          <Ionicons name={wished ? "heart" : "heart-outline"} size={16} color={wished ? "#F43F5E" : "#FFFFFF"} />
        </Pressable>
      </View>
      <View style={{ padding: 10, gap: 5 }}>
        {ratingVal > 0 && (
          <View style={{ flexDirection: "row", alignItems: "center", gap: 4 }}>
            <Ionicons name="star" size={11} color="#F59E0B" />
            <Text style={{ fontSize: 11, fontWeight: "600", color: tokens.muted, fontVariant: ["tabular-nums"] }}>
              {ratingVal.toFixed(1)}
            </Text>
          </View>
        )}
        <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={2}>
          {item.name}
        </Text>
        <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 6, marginTop: 2 }}>
          <View style={{ flex: 1, flexDirection: "row", alignItems: "baseline", gap: 5, flexWrap: "wrap" }}>
            <Text style={{ fontSize: 14, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
              {formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix)}
            </Text>
            {item.on_sale && regular > current && (
              <Text style={{ fontSize: 11, color: tokens.muted, textDecorationLine: "line-through", fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(item.prices.regular_price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix)}
              </Text>
            )}
          </View>
          {showQuickAdd && <ProductQuickAddButton product={item} accent={accent} size={30} />}
        </View>
        {!item.is_in_stock && !item.is_on_backorder ? (
          <Text style={{ fontSize: 11, fontWeight: "700", color: tokens.errorText }}>Out of Stock</Text>
        ) : item.is_on_backorder ? (
          <Text style={{ fontSize: 11, fontWeight: "700", color: "#D97706" }}>Backorder</Text>
        ) : null}
      </View>
    </Pressable>
  );
}

function FlashSaleCountdownBlock({
  block,
  accent,
  onPress,
}: {
  block: ScreenBlock;
  accent: string;
  onPress: () => void;
}) {
  const tokens = useThemeTokens();
  const initialHrs = typeof block.props?.hours_remaining === "number" ? block.props.hours_remaining : 8;
  const [secondsLeft, setSecondsLeft] = useState(Math.max(60, Math.round(initialHrs * 3600)));

  useEffect(() => {
    const t = setInterval(() => setSecondsLeft((s) => (s > 0 ? s - 1 : 0)), 1000);
    return () => clearInterval(t);
  }, []);

  const h = Math.floor(secondsLeft / 3600);
  const m = Math.floor((secondsLeft %% 3600) / 60);
  const s = secondsLeft %% 60;
  const pad = (n: number) => (n < 10 ? "0" + n : String(n));

  const isFullBleed = Boolean(
    block.props?.spacing &&
      typeof block.props.spacing === "object" &&
      (block.props.spacing as { full_bleed?: boolean }).full_bleed
  );
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)" : "rgba(15,23,42,0.1)";
  const accentHex6 = normalizeHex6(accent, tokens.accent);
  const surfaceBg = tokens.isDark ? accentHex6 + "1E" : accentHex6 + "12";
  const ctaLabel = typeof block.props?.cta_label === "string" ? block.props.cta_label.trim() : "";
  const ink = pickContrastInk(accent);

  return (
    <Pressable
      onPress={onPress}
      style={({ pressed }) => ({
        opacity: pressed ? 0.92 : 1,
        borderRadius: isFullBleed ? 0 : tokens.radius,
        borderCurve: "continuous",
        backgroundColor: surfaceBg,
        borderWidth: 1,
        borderColor: accentHex6 + "48",
        padding: 14,
        gap: 10,
      })}
    >
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
        <View style={{ backgroundColor: accent, paddingHorizontal: 9, paddingVertical: 4, borderRadius: 999 }}>
          <Text style={{ fontSize: 10, fontWeight: "800", color: ink, letterSpacing: 0.6 }}>
            {typeof block.props?.badge === "string" ? block.props.badge : "FLASH SALE"}
          </Text>
        </View>
        <View style={{ flexDirection: "row", alignItems: "center", gap: 4 }}>
          {[pad(h), pad(m), pad(s)].map((unitVal, uIdx) => (
            <React.Fragment key={uIdx}>
              {uIdx > 0 && <Text style={{ color: accent, fontWeight: "800", fontSize: 12 }}>:</Text>}
              <View
                style={{
                  minWidth: 28,
                  paddingHorizontal: 6,
                  paddingVertical: 4,
                  borderRadius: 7,
                  backgroundColor: tokens.card,
                  borderWidth: 1,
                  borderColor: borderCol,
                  alignItems: "center",
                }}
              >
                <Text style={{ color: accent, fontSize: 12.5, fontWeight: "800", fontVariant: ["tabular-nums"] }}>
                  {unitVal}
                </Text>
              </View>
            </React.Fragment>
          ))}
        </View>
      </View>
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10 }}>
        <View style={{ flex: 1, gap: 3 }}>
          <Text style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          {typeof block.props?.subtitle === "string" && block.props.subtitle.trim() !== "" && (
            <Text style={{ fontSize: 12.5, color: tokens.muted }}>{block.props.subtitle}</Text>
          )}
        </View>
        {ctaLabel !== "" && (
          <View style={{ backgroundColor: accent, paddingHorizontal: 13, paddingVertical: 8, borderRadius: 999 }}>
            <Text style={{ color: ink, fontSize: 12, fontWeight: "800" }}>{ctaLabel}</Text>
          </View>
        )}
      </View>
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
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang } = useStore();
  const [cats, setCats] = useState<StoreCategory[]>([]);
  const isWP = (block.data_binding || "").startsWith("wp:");
  const layoutStyle =
    block.props?.layout_style === "photo_circles" || block.props?.layout_style === "photo_cards"
      ? block.props.layout_style
      : "pills";
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) {
      const sampleCats: StoreCategory[] = [
        { id: 101, name: "Featured", slug: "hero-desk", count: 8 },
        { id: 102, name: "Audio", slug: "headphones", count: 5 },
        { id: 103, name: "Workspace", slug: "keyboard", count: 6 },
        { id: 104, name: "Everyday", slug: "sneakers", count: 4 },
      ];
      setCats(sampleCats);
      return;
    }
    const loader = isWP ? fetchWordPressCategories(lang) : fetchStoreCategories(lang);
    void loader
      .then((list) => {
        if (active) setCats(list);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [isWP, lang]);

  const handleCategoryPress = (catId: number | null) => {
    if (onSelectCategory) {
      onSelectCategory(catId);
      return;
    }
    const shopRoute = resolveTabRoute(isWP ? "topics" : "shop");
    if (catId !== null) {
      router.push({ pathname: shopRoute as never, params: { categoryId: String(catId) } } as never);
    } else {
      onNavigate();
    }
  };

  if (layoutStyle === "photo_circles") {
    return (
      <View style={{ gap: 10 }}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 12 }}>
          <Pressable
            onPress={() => handleCategoryPress(null)}
            style={{ alignItems: "center", gap: 5, width: 64 }}
          >
            <View
              style={{
                width: 56,
                height: 56,
                borderRadius: 28,
                padding: 2,
                borderWidth: 2,
                borderColor: selectedCategory === null ? accent : borderCol,
                overflow: "hidden",
                backgroundColor: tokens.card,
                alignItems: "center",
                justifyContent: "center",
              }}
            >
              <Feather name="grid" size={20} color={selectedCategory === null ? accent : tokens.muted} />
            </View>
            <Text style={{ fontSize: 11, fontWeight: selectedCategory === null ? "700" : "600", color: selectedCategory === null ? accent : tokens.text }} numberOfLines={1}>
              All
            </Text>
          </Pressable>
          {cats.map((c) => {
            const active = selectedCategory === c.id;
            const imgSrc = resolveBlockImageSource(c.image?.src, c.slug, "hero-desk");
            return (
              <Pressable
                key={c.id}
                onPress={() => handleCategoryPress(c.id)}
                style={{ alignItems: "center", gap: 5, width: 64 }}
              >
                <View
                  style={{
                    width: 56,
                    height: 56,
                    borderRadius: 28,
                    padding: 2,
                    borderWidth: 2,
                    borderColor: active ? accent : borderCol,
                    overflow: "hidden",
                    backgroundColor: tokens.card,
                  }}
                >
                  {imgSrc ? (
                    <Image source={imgSrc} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: "100%%", borderRadius: 26 }} />
                  ) : null}
                </View>
                <Text style={{ fontSize: 11, fontWeight: active ? "700" : "600", color: active ? accent : tokens.text }} numberOfLines={1}>
                  {c.name}
                </Text>
              </Pressable>
            );
          })}
        </ScrollView>
      </View>
    );
  }

  if (layoutStyle === "photo_cards") {
    return (
      <View style={{ gap: 10 }}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
          {cats.map((c) => {
            const active = selectedCategory === c.id;
            const imgSrc = resolveBlockImageSource(c.image?.src, c.slug, "hero-desk");
            return (
              <Pressable
                key={c.id}
                onPress={() => handleCategoryPress(c.id)}
                style={{
                  width: 116,
                  height: 72,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  overflow: "hidden",
                  borderWidth: active ? 2 : 1,
                  borderColor: active ? accent : borderCol,
                  backgroundColor: "#0F172A",
                  justifyContent: "flex-end",
                  position: "relative",
                }}
              >
                {imgSrc ? (
                  <Image source={imgSrc} cachePolicy="memory-disk" contentFit="cover" style={StyleSheet.absoluteFill} />
                ) : null}
                <HeroScrimOverlay />
                <View style={{ padding: 8 }}>
                  <Text style={{ fontSize: 12, fontWeight: "800", color: "#FFFFFF" }} numberOfLines={1}>
                    {c.name}
                  </Text>
                </View>
              </Pressable>
            );
          })}
        </ScrollView>
      </View>
    );
  }

  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>{block.title}</Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
        <Pressable
          onPress={() => handleCategoryPress(null)}
          style={{
            paddingHorizontal: 14,
            paddingVertical: 8,
            borderRadius: 999,
            backgroundColor: selectedCategory === null ? accent : tokens.card,
            borderWidth: 1,
            borderColor: selectedCategory === null ? accent : borderCol,
          }}
        >
          <Text style={{ fontSize: 12.5, fontWeight: "600", color: selectedCategory === null ? pickContrastInk(accent) : tokens.text }}>
            All
          </Text>
        </Pressable>
        {cats.map((c) => {
          const active = selectedCategory === c.id;
          return (
            <Pressable
              key={c.id}
              onPress={() => handleCategoryPress(c.id)}
              style={{
                paddingHorizontal: 14,
                paddingVertical: 8,
                borderRadius: 999,
                backgroundColor: active ? accent : tokens.card,
                borderWidth: 1,
                borderColor: active ? accent : borderCol,
              }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "600", color: active ? pickContrastInk(accent) : tokens.text }}>
                {c.name}{c.count > 0 ? " (" + c.count + ")" : ""}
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
        <View
          style={{
            flex: 1,
            flexDirection: "row",
            alignItems: "center",
            backgroundColor: tokens.card,
            borderWidth: 1,
            borderColor: borderCol,
            borderRadius: tokens.radius,
            paddingHorizontal: 12,
          }}
        >
          <Feather name="search" size={16} color={tokens.muted} />
          <TextInput
            value={query}
            onChangeText={setQuery}
            placeholder={searchPlaceholder}
            placeholderTextColor={tokens.muted}
            returnKeyType="search"
            style={{
              flex: 1,
              color: tokens.text,
              paddingHorizontal: 8,
              paddingVertical: 11,
              fontSize: 14,
            }}
          />
          {query.length > 0 && (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Clear search"
              hitSlop={8}
              onPress={() => setQuery("")}
              style={{
                width: 24,
                height: 24,
                borderRadius: 12,
                backgroundColor: borderCol,
                alignItems: "center",
                justifyContent: "center",
              }}
            >
              <Feather name="x" size={13} color={tokens.text} />
            </Pressable>
          )}
        </View>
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

      {!query.trim() && (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.muted }}>POPULAR SEARCHES</Text>
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
            {(Array.isArray(block.props?.recent_searches) && (block.props?.recent_searches as string[]).length > 0
              ? (block.props.recent_searches as string[])
              : isWpOnly
                ? ["Latest", "Guides", "Featured", "Reviews"]
                : ["Featured", "New Arrivals", "On Sale", "Best Sellers"]
            ).map((chip) => (
              <Pressable
                key={chip}
                onPress={() => setQuery(chip)}
                style={{
                  backgroundColor: tokens.card,
                  borderWidth: 1,
                  borderColor: borderCol,
                  borderRadius: 999,
                  paddingHorizontal: 12,
                  paddingVertical: 6,
                  flexDirection: "row",
                  alignItems: "center",
                  gap: 5,
                }}
              >
                <Feather name="trending-up" size={12} color={accent} />
                <Text style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }}>{chip}</Text>
              </Pressable>
            ))}
          </View>
        </View>
      )}

      {loading && <ActivityIndicator color={accent} />}
      {error !== "" && <Text style={{ color: tokens.errorText, fontSize: 12.5 }}>{error}</Text>}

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
          {products.map((p) => {
            const thumbSrc = resolveBlockImageSource(p.images?.[0]?.src, p.slug, "hero-desk");
            return (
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
                {thumbSrc ? (
                  <Image
                    source={thumbSrc}
                    recyclingKey={"srch-p-" + p.id}
                    contentFit="cover"
                    style={{ width: 52, height: 52, borderRadius: 8 }}
                  />
                ) : (
                  <View style={{ width: 52, height: 52, borderRadius: 8, backgroundColor: borderCol }} />
                )}
                <View style={{ flex: 1, gap: 2 }}>
                  <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }} numberOfLines={1}>
                    {p.name}
                  </Text>
                  <Text style={{ fontSize: 13, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                    {formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol, p.prices.currency_prefix, p.prices.currency_suffix)}
                  </Text>
                </View>
                <ProductQuickAddButton product={p} accent={accent} size={32} />
              </Pressable>
            );
          })}
        </View>
      )}

      {posts.length > 0 && (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.muted }}>ARTICLES ({posts.length})</Text>
          {posts.map((post) => {
            const fm = post._embedded?.["wp:featuredmedia"]?.[0];
            const artThumb = fm?.media_details?.sizes?.medium?.source_url || fm?.source_url || "";
            const artSrc = resolveBlockImageSource(artThumb, "", "editorial");
            return (
              <Pressable
                key={post.id}
                onPress={() => router.push(("/post/" + post.id) as never)}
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
                {artSrc ? (
                  <Image
                    source={artSrc}
                    recyclingKey={"srch-a-" + post.id}
                    contentFit="cover"
                    style={{ width: 52, height: 52, borderRadius: 8 }}
                  />
                ) : (
                  <View style={{ width: 52, height: 52, borderRadius: 8, backgroundColor: borderCol }} />
                )}
                <View style={{ flex: 1, gap: 3 }}>
                  <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }} numberOfLines={2}>
                    {post.title.rendered}
                  </Text>
                  <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={1}>
                    {post.excerpt.rendered}
                  </Text>
                </View>
              </Pressable>
            );
          })}
        </View>
      )}
    </View>
);
}

`
