package project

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
