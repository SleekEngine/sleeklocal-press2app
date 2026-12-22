package project

// buildCheckoutWebViewTSX emits src/core/components/CheckoutWebView.tsx.
// When hasCommerce is true, uses react-native-webview with authenticated POST handoff,
// non-HTTP bank scheme / Android intent:// fallback interception, and multi-pattern Thank-You detection.
// When hasCommerce is false, emits a WebBrowser fallback so non-commerce kits keep 0 WebView dependencies.
func buildCheckoutWebViewTSX(hasCommerce bool) string {
	if !hasCommerce {
		return `import React from "react";
import { Pressable, Text, View } from "react-native";
import * as WebBrowser from "expo-web-browser";
import { WORDPRESS_URL } from "../api/storeApi";
import { pickContrastInk } from "../../hooks/useThemeTokens";

export interface CheckoutWebViewProps {
  checkoutUrl: string;
  handoffToken: string;
  accentHex: string;
  orderReceivedEndpoint?: string;
  sendGPC?: boolean;
  allowMarketingCookies?: boolean;
  onOrderComplete: (orderId?: number) => void;
  onOpenExternal: () => void;
}

function isTrustedCheckoutOrigin(targetUrl: string): boolean {
  try {
    const target = new URL(targetUrl);
    const store = new URL(WORDPRESS_URL);
    return (target.protocol === "https:" || target.protocol === "http:") && target.origin.toLowerCase() === store.origin.toLowerCase();
  } catch {
    return false;
  }
}

export function CheckoutWebView({ checkoutUrl, accentHex, onOpenExternal }: CheckoutWebViewProps) {
  const validOrigin = isTrustedCheckoutOrigin(checkoutUrl);
  if (!validOrigin) {
    return (
      <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 10 }}>
        <Text style={{ fontSize: 16, fontWeight: "700", color: "#DC2626", textAlign: "center" }}>
          Checkout Origin Mismatch
        </Text>
        <Text style={{ fontSize: 13.5, color: "#525B6C", textAlign: "center" }}>
          Refused to open checkout because the checkout URL does not match your connected store domain.
        </Text>
      </View>
    );
  }
  return (
    <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 12 }}>
      <Text style={{ fontSize: 16, fontWeight: "700", textAlign: "center" }}>Secure Checkout</Text>
      <Text style={{ fontSize: 13.5, color: "#525B6C", textAlign: "center" }}>
        Continue in your system browser to complete checkout securely.
      </Text>
      <Pressable
        onPress={() => {
          onOpenExternal();
          void WebBrowser.openBrowserAsync(checkoutUrl).catch(() => {});
        }}
        style={{ backgroundColor: accentHex, paddingHorizontal: 20, paddingVertical: 12, borderRadius: 12, borderCurve: "continuous" }}
      >
        <Text style={{ color: pickContrastInk(accentHex), fontWeight: "700" }}>Open in System Browser</Text>
      </Pressable>
    </View>
);
}
`
	}

	return `import React, { useEffect, useMemo, useRef } from "react";
import { ActivityIndicator, BackHandler, Platform, Text, View } from "react-native";
import { WebView, WebViewMessageEvent } from "react-native-webview";
import { WORDPRESS_URL } from "../api/storeApi";
import { handleExternalCheckoutUrl, isExternalAppScheme } from "../utils/deepLinks";

export interface CheckoutWebViewProps {
  checkoutUrl: string;
  handoffToken: string;
  accentHex: string;
  orderReceivedEndpoint?: string;
  sendGPC?: boolean;
  allowMarketingCookies?: boolean;
  onOrderComplete: (orderId?: number) => void;
  onOpenExternal: () => void;
}

function getStoreOrigin(): string {
  try {
    return new URL(WORDPRESS_URL).origin.toLowerCase();
  } catch {
    return "";
  }
}

function isSameStoreOrigin(url: string): boolean {
  const storeOrigin = getStoreOrigin();
  if (!storeOrigin || !url) return false;
  try {
    const parsed = new URL(url);
    return (parsed.protocol === "https:" || parsed.protocol === "http:") && parsed.origin.toLowerCase() === storeOrigin;
  } catch {
    return false;
  }
}

function isThankYouUrl(url: string, endpoint = "order-received"): boolean {
  if (!isSameStoreOrigin(url)) return false;
  try {
    const pathname = new URL(url).pathname.toLowerCase();
    const ep = (endpoint || "order-received").trim().toLowerCase().replace(/^\/+|\/+$/g, "");
    return (
      (ep !== "" && (pathname.includes("/" + ep + "/") || pathname.endsWith("/" + ep))) ||
      pathname.includes("/order-received/") ||
      pathname.includes("/order-confirmation")
    );
  } catch {
    return false;
  }
}

function extractOrderIdFromUrl(url: string, endpoint = "order-received"): number | undefined {
  let pathname = "";
  try {
    pathname = new URL(url).pathname;
  } catch {
    return undefined;
  }
  const ep = (endpoint || "order-received").trim().replace(/^\/+|\/+$/g, "").replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
  if (ep) {
    const dynRe = new RegExp(ep + "\\/(\\d+)", "i");
    const dm = pathname.match(dynRe);
    if (dm && dm[1]) {
      const id = parseInt(dm[1], 10);
      if (Number.isFinite(id)) return id;
    }
  }
  const m = pathname.match(/order-received\/(\d+)/i);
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
  sendGPC = false,
  allowMarketingCookies = true,
  onOrderComplete,
}: CheckoutWebViewProps) {
  const webViewRef = useRef<WebView>(null);
  const canGoBackRef = useRef(false);
  const checkoutOriginValid = useMemo(() => isSameStoreOrigin(checkoutUrl), [checkoutUrl]);
  const postBody = "sleek_handoff_token=" + encodeURIComponent(handoffToken);

  const webSource = useMemo(() => {
    const headers: Record<string, string> = {
      "Content-Type": "application/x-www-form-urlencoded",
    };
    if (sendGPC) {
      headers["Sec-GPC"] = "1";
    }
    return {
      uri: checkoutUrl,
      method: "POST",
      headers,
      body: postBody,
    };
  }, [checkoutUrl, postBody, sendGPC]);

  const gpcBeforeLoadScript = useMemo(
    () =>
      sendGPC
        ? "(function(){try{Object.defineProperty(navigator,'globalPrivacyControl',{value:true,configurable:true});}catch(e){}})();true;"
        : undefined,
    [sendGPC]
  );

  useEffect(() => {
    if (Platform.OS !== "android") return;
    const sub = BackHandler.addEventListener("hardwareBackPress", () => {
      if (canGoBackRef.current && webViewRef.current) {
        webViewRef.current.goBack();
        return true;
      }
      return false;
    });
    return () => sub.remove();
  }, []);

  if (!checkoutOriginValid) {
    return (
      <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 10 }}>
        <Text style={{ fontSize: 16, fontWeight: "700", color: "#DC2626", textAlign: "center" }}>
          Checkout Origin Mismatch
        </Text>
        <Text style={{ fontSize: 13.5, color: "#525B6C", textAlign: "center" }}>
          Refused to send checkout session token because the checkout URL does not match your connected store domain.
        </Text>
      </View>
    );
  }

  const handleMessage = (event: WebViewMessageEvent) => {
    if (!isSameStoreOrigin(event.nativeEvent.url || "")) {
      return;
    }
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
      ref={webViewRef}
      originWhitelist={["https://*", "http://*"]}
      source={webSource}
      injectedJavaScriptBeforeContentLoaded={gpcBeforeLoadScript}
      startInLoadingState
      renderLoading={() => (
        <View style={{ flex: 1, justifyContent: "center", alignItems: "center" }}>
          <ActivityIndicator size="large" color={accentHex} />
        </View>
)}
      onMessage={handleMessage}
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
      onNavigationStateChange={(nav) => {
        canGoBackRef.current = Boolean(nav.canGoBack);
        if (nav.url && isThankYouUrl(nav.url, orderReceivedEndpoint)) {
          onOrderComplete(extractOrderIdFromUrl(nav.url, orderReceivedEndpoint));
        }
      }}
      setSupportMultipleWindows={false}
      javaScriptEnabled
      domStorageEnabled
      sharedCookiesEnabled
      thirdPartyCookiesEnabled={allowMarketingCookies && !sendGPC}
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
import { WORDPRESS_URL } from "../api/storeApi";
import { pickContrastInk } from "../../hooks/useThemeTokens";

export interface CheckoutWebViewProps {
  checkoutUrl: string;
  handoffToken: string;
  accentHex: string;
  orderReceivedEndpoint?: string;
  sendGPC?: boolean;
  allowMarketingCookies?: boolean;
  onOrderComplete: (orderId?: number) => void;
  onOpenExternal: () => void;
}

function isSameStoreOrigin(url: string): boolean {
  try {
    const target = new URL(url);
    const store = new URL(WORDPRESS_URL);
    return (target.protocol === "https:" || target.protocol === "http:") && target.origin.toLowerCase() === store.origin.toLowerCase();
  } catch {
    return false;
  }
}

function submitCheckoutPostForm(checkoutUrl: string, handoffToken: string): boolean {
  if (typeof document === "undefined" || !checkoutUrl || !handoffToken || !isSameStoreOrigin(checkoutUrl)) {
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

export function CheckoutWebView({ checkoutUrl, handoffToken, accentHex, sendGPC = false, onOrderComplete, onOpenExternal }: CheckoutWebViewProps) {
  if (!isSameStoreOrigin(checkoutUrl)) {
    return (
      <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 10 }}>
        <Text style={{ fontSize: 17, fontWeight: "700", color: "#DC2626", textAlign: "center" }}>
          Checkout Origin Mismatch
        </Text>
        <Text style={{ fontSize: 13.5, color: "#525B6C", textAlign: "center", maxWidth: 420 }}>
          Refused to submit checkout session token because the checkout URL does not match your connected store domain.
        </Text>
      </View>
    );
  }
  return (
    <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 14 }}>
      <Text style={{ fontSize: 17, fontWeight: "700", textAlign: "center" }}>Secure WooCommerce Checkout</Text>
      <Text style={{ fontSize: 13.5, color: "#525B6C", textAlign: "center", maxWidth: 420 }}>
        Your single-use checkout handoff is ready. Open checkout in your browser to complete payment via your store gateways.
      </Text>
      {sendGPC && (
        <Text style={{ fontSize: 12, color: "#475569", textAlign: "center" }}>
          Privacy preference active (Global Privacy Control).
        </Text>
      )}
      <Pressable
        onPress={() => {
          onOpenExternal();
          if (!submitCheckoutPostForm(checkoutUrl, handoffToken)) {
            void WebBrowser.openBrowserAsync(checkoutUrl).catch(() => {});
          }
        }}
        style={{ backgroundColor: accentHex, paddingHorizontal: 20, paddingVertical: 12, borderRadius: 12, borderCurve: "continuous" }}
      >
        <Text style={{ color: pickContrastInk(accentHex), fontWeight: "700" }}>Open Checkout in Browser</Text>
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
import { useCompliance } from "../core/compliance/ComplianceContext";

export default function CheckoutRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { cart, clearCart } = useStore();
  const { shouldSendGPC, canUseMarketingCookies } = useCompliance();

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
            <Text style={{ color: tokens.accentInk, fontWeight: "700" }}>View Order Details</Text>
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
                <Text style={{ color: tokens.accentInk, fontWeight: "700" }}>Sign In Again</Text>
              </Pressable>
)}
            <Pressable
              onPress={() => router.back()}
              style={{ alignSelf: "flex-start", backgroundColor: reloginNeeded ? tokens.card: tokens.accent, borderWidth: reloginNeeded ? 1: 0, borderColor: tokens.isDark ? "rgba(255,255,255,0.14)": "rgba(15,23,42,0.14)", paddingHorizontal: 16, paddingVertical: 10, borderRadius: 10 }}
            >
              <Text style={{ color: reloginNeeded ? tokens.text: tokens.accentInk, fontWeight: "700" }}>Return to Cart</Text>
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
          sendGPC={shouldSendGPC}
          allowMarketingCookies={canUseMarketingCookies}
          onOrderComplete={handleOrderComplete}
          onOpenExternal={() => {}}
        />
)}
    </SafeAreaView>
);
}
`
}
