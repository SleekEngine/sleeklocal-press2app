package project

// buildAccountLoginRouteTSX emits src/app/account/login.tsx.
func buildAccountLoginRouteTSX() string {
	return `import React, { useState } from "react";
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Text, TextInput, View } from "react-native";
import { useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";
import { resolveTabRoute } from "../../core/utils/deepLinks";

function makeMonogram(name: string): string {
  const words = (name || "App").trim().split(/\s+/).filter(Boolean);
  if (words.length >= 2) return (words[0][0] + words[1][0]).toUpperCase();
  return (words[0] || "AP").slice(0, 2).toUpperCase();
}

export default function AccountLoginRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { login } = useStore();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  const authCfg = (schema.system_screens as {
    auth?: {
      header_style?: string;
      show_logo?: boolean;
      headline?: string;
      subtitle?: string;
      allow_guest_browse?: boolean;
    };
  } | undefined)?.auth;
  const headerStyle = authCfg?.header_style || "branded";
  const showLogo = authCfg?.show_logo !== false;
  const allowGuest = authCfg?.allow_guest_browse !== false;
  const isCentered = headerStyle === "centered";

  const handleSubmit = async () => {
    if (!username.trim() || !password) {
      setError("Enter both your email/username and password.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      await login(username, password);
      router.replace(resolveTabRoute("profile") as never);
    } catch (err) {
      setError(err instanceof Error ? err.message: "Invalid credentials.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <KeyboardAvoidingView
      style={{ flex: 1, backgroundColor: tokens.bg }}
      behavior={Platform.OS === "ios" ? "padding" : "height"}
    >
    <ScrollView
      keyboardShouldPersistTaps="handled"
      style={{ flex: 1, backgroundColor: tokens.bg }}
      contentContainerStyle={{ padding: 20, gap: 14 }}
    >
      <View
        style={{
          alignItems: isCentered ? "center" : "flex-start",
          gap: 8,
          padding: headerStyle === "branded" ? 18 : 4,
          borderRadius: headerStyle === "branded" ? tokens.radius + 4 : 0,
          backgroundColor: headerStyle === "branded" ? tokens.card : "transparent",
          borderWidth: headerStyle === "branded" ? 1 : 0,
          borderColor: borderCol,
        }}
      >
        {showLogo && (
          <View
            style={{
              width: 48,
              height: 48,
              borderRadius: 14,
              backgroundColor: tokens.accent,
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Text style={{ color: tokens.accentInk, fontWeight: "800", fontSize: 17 }}>{makeMonogram(schema.name)}</Text>
          </View>
        )}
        <Text
          style={{
            fontSize: 22,
            fontWeight: "800",
            color: tokens.text,
            fontFamily: tokens.headingFont,
            textAlign: isCentered ? "center" : "left",
          }}
        >
          {authCfg?.headline || "Welcome back"}
        </Text>
        <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20, textAlign: isCentered ? "center" : "left" }}>
          {authCfg?.subtitle || "Your guest cart is preserved automatically when you sign in."}
        </Text>
      </View>

      <TextInput
        value={username}
        onChangeText={setUsername}
        placeholder="Email or username"
        placeholderTextColor={tokens.muted}
        autoCapitalize="none"
        style={{ backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 13 }}
      />
      <View
        style={{
          flexDirection: "row",
          alignItems: "center",
          backgroundColor: tokens.card,
          borderWidth: 1,
          borderColor: borderCol,
          borderRadius: 12,
        }}
      >
        <TextInput
          value={password}
          onChangeText={setPassword}
          placeholder="Password"
          placeholderTextColor={tokens.muted}
          secureTextEntry={!showPassword}
          style={{ flex: 1, color: tokens.text, padding: 13 }}
        />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={showPassword ? "Hide password" : "Show password"}
          onPress={() => setShowPassword((v) => !v)}
          style={{ width: 44, height: 44, alignItems: "center", justifyContent: "center" }}
        >
          <Feather name={showPassword ? "eye-off" : "eye"} size={18} color={tokens.muted} />
        </Pressable>
      </View>
      {error !== "" && <Text style={{ color: tokens.errorText, fontSize: 13 }}>{error}</Text>}
      <Pressable
        disabled={busy || !username.trim() || !password}
        onPress={() => void handleSubmit()}
        style={{
          backgroundColor: tokens.accent,
          opacity: busy || !username.trim() || !password ? 0.45 : 1,
          paddingVertical: 13,
          borderRadius: 12,
          borderCurve: "continuous",
          alignItems: "center",
        }}
      >
        <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 14.5 }}>{busy ? "Signing In...": "Sign In"}</Text>
      </Pressable>
      <View style={{ flexDirection: "row", justifyContent: "space-between", paddingTop: 6 }}>
        <Pressable onPress={() => router.push("/account/forgot-password" as never)}>
          <Text style={{ color: tokens.accent, fontWeight: "600", fontSize: 13 }}>Forgot Password?</Text>
        </Pressable>
        <Pressable onPress={() => router.push("/account/register" as never)}>
          <Text style={{ color: tokens.accent, fontWeight: "600", fontSize: 13 }}>Create Account</Text>
        </Pressable>
      </View>
      {allowGuest && (
        <Pressable
          onPress={() => router.replace("/(tabs)/" as never)}
          style={{
            marginTop: 6,
            paddingVertical: 12,
            borderRadius: 12,
            borderWidth: 1,
            borderColor: borderCol,
            alignItems: "center",
          }}
        >
          <Text style={{ color: tokens.muted, fontWeight: "600", fontSize: 13.5 }}>Continue as Guest</Text>
        </Pressable>
      )}
    </ScrollView>
    </KeyboardAvoidingView>
);
}
`
}

// buildAccountRegisterRouteTSX emits src/app/account/register.tsx.
func buildAccountRegisterRouteTSX() string {
	return `import React, { useState } from "react";
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Switch, Text, TextInput, View } from "react-native";
import { useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useStore } from "../../core/state/StoreContext";
import { useCompliance } from "../../core/compliance/ComplianceContext";
import { resolveTabRoute } from "../../core/utils/deepLinks";

function makeMonogram(name: string): string {
  const words = (name || "App").trim().split(/\s+/).filter(Boolean);
  if (words.length >= 2) return (words[0][0] + words[1][0]).toUpperCase();
  return (words[0] || "AP").slice(0, 2).toUpperCase();
}

export default function AccountRegisterRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { register } = useStore();
  const { dpdpEnabled } = useCompliance();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [dpdpConsentAccepted, setDpdpConsentAccepted] = useState(!dpdpEnabled);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";
  const legalCfg = (schema.system_screens as {
    legal?: { grievance_officer_name?: string; grievance_officer_email?: string };
  } | undefined)?.legal;

  const authCfg = (schema.system_screens as {
    auth?: {
      header_style?: string;
      show_logo?: boolean;
      register_headline?: string;
      register_subtitle?: string;
      allow_guest_browse?: boolean;
    };
  } | undefined)?.auth;
  const headerStyle = authCfg?.header_style || "branded";
  const showLogo = authCfg?.show_logo !== false;
  const allowGuest = authCfg?.allow_guest_browse !== false;
  const isCentered = headerStyle === "centered";

  const handleSubmit = async () => {
    if (!email.trim() || password.length < 8) {
      setError("Enter a valid email and a password of at least 8 characters.");
      return;
    }
    if (dpdpEnabled && !dpdpConsentAccepted) {
      setError("Please confirm the data processing notice before creating your account.");
      return;
    }
    setBusy(true);
    setError("");
    try {
      await register(email, password, name);
      router.replace(resolveTabRoute("profile") as never);
    } catch (err) {
      setError(err instanceof Error ? err.message: "Registration failed.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <KeyboardAvoidingView
      style={{ flex: 1, backgroundColor: tokens.bg }}
      behavior={Platform.OS === "ios" ? "padding" : "height"}
    >
    <ScrollView
      keyboardShouldPersistTaps="handled"
      style={{ flex: 1, backgroundColor: tokens.bg }}
      contentContainerStyle={{ padding: 20, gap: 14 }}
    >
      <View
        style={{
          alignItems: isCentered ? "center" : "flex-start",
          gap: 8,
          padding: headerStyle === "branded" ? 18 : 4,
          borderRadius: headerStyle === "branded" ? tokens.radius + 4 : 0,
          backgroundColor: headerStyle === "branded" ? tokens.card : "transparent",
          borderWidth: headerStyle === "branded" ? 1 : 0,
          borderColor: borderCol,
        }}
      >
        {showLogo && (
          <View
            style={{
              width: 48,
              height: 48,
              borderRadius: 14,
              backgroundColor: tokens.accent,
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Text style={{ color: tokens.accentInk, fontWeight: "800", fontSize: 17 }}>{makeMonogram(schema.name)}</Text>
          </View>
        )}
        <Text
          style={{
            fontSize: 22,
            fontWeight: "800",
            color: tokens.text,
            fontFamily: tokens.headingFont,
            textAlign: isCentered ? "center" : "left",
          }}
        >
          {authCfg?.register_headline || "Create your account"}
        </Text>
        {authCfg?.register_subtitle ? (
          <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20, textAlign: isCentered ? "center" : "left" }}>
            {authCfg.register_subtitle}
          </Text>
        ) : null}
      </View>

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
      <View
        style={{
          flexDirection: "row",
          alignItems: "center",
          backgroundColor: tokens.card,
          borderWidth: 1,
          borderColor: borderCol,
          borderRadius: 12,
        }}
      >
        <TextInput
          value={password}
          onChangeText={setPassword}
          placeholder="Password (min 8 characters)"
          placeholderTextColor={tokens.muted}
          secureTextEntry={!showPassword}
          style={{ flex: 1, color: tokens.text, padding: 13 }}
        />
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={showPassword ? "Hide password" : "Show password"}
          onPress={() => setShowPassword((v) => !v)}
          style={{ width: 44, height: 44, alignItems: "center", justifyContent: "center" }}
        >
          <Feather name={showPassword ? "eye-off" : "eye"} size={18} color={tokens.muted} />
        </Pressable>
      </View>

      {/* India DPDP Act Itemized Personal Data Purpose Notice */}
      {dpdpEnabled && (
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
          <Text allowFontScaling style={{ fontSize: 12, fontWeight: "700", color: tokens.accent, textTransform: "uppercase" }}>
            Personal Data Notice (DPDP Act)
          </Text>
          <Text allowFontScaling style={{ fontSize: 12.5, color: tokens.muted, lineHeight: 18 }}>
            • Data collected: Full name, email address, and encrypted account credentials.{"\n"}
            • Specific purpose: Account authentication, order fulfillment, and customer support.{"\n"}
            • Your rights: Withdraw consent or permanently erase your account anytime from Profile → Delete Account.
            {legalCfg?.grievance_officer_email ? "\n• Grievance Officer: " + (legalCfg.grievance_officer_name ? legalCfg.grievance_officer_name + " (" + legalCfg.grievance_officer_email + ")" : legalCfg.grievance_officer_email) : ""}
          </Text>
          <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10, minHeight: 44 }}>
            <Text allowFontScaling style={{ flex: 1, fontSize: 12.5, fontWeight: "600", color: tokens.text }}>
              I consent to the collection and use of my personal data for the purposes listed above.
            </Text>
            <Switch
              accessibilityLabel="Consent to itemized personal data notice"
              value={dpdpConsentAccepted}
              onValueChange={setDpdpConsentAccepted}
              trackColor={{ false: "rgba(148,163,184,0.4)", true: tokens.accent }}
              thumbColor="#FFFFFF"
            />
          </View>
          <View style={{ flexDirection: "row", gap: 14 }}>
            <Pressable
              accessibilityRole="link"
              onPress={() => router.push("/legal/privacy" as never)}
              style={{ minHeight: 44, justifyContent: "center" }}
            >
              <Text allowFontScaling style={{ fontSize: 12, fontWeight: "600", color: tokens.accent }}>Privacy Policy</Text>
            </Pressable>
            <Pressable
              accessibilityRole="link"
              onPress={() => router.push("/legal/terms" as never)}
              style={{ minHeight: 44, justifyContent: "center" }}
            >
              <Text allowFontScaling style={{ fontSize: 12, fontWeight: "600", color: tokens.accent }}>Terms of Service</Text>
            </Pressable>
          </View>
        </View>
      )}

      {error !== "" && <Text style={{ color: tokens.errorText, fontSize: 13 }}>{error}</Text>}
      <Pressable
        accessibilityRole="button"
        disabled={busy || (dpdpEnabled && !dpdpConsentAccepted)}
        onPress={() => void handleSubmit()}
        style={{
          minHeight: 46,
          backgroundColor: tokens.accent,
          opacity: busy || (dpdpEnabled && !dpdpConsentAccepted) ? 0.45 : 1,
          paddingVertical: 13,
          borderRadius: 12,
          borderCurve: "continuous",
          alignItems: "center",
          justifyContent: "center",
        }}
      >
        <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 14.5 }}>{busy ? "Creating...": "Create Account"}</Text>
      </Pressable>
      {allowGuest && (
        <Pressable
          onPress={() => router.replace("/(tabs)/" as never)}
          style={{
            marginTop: 4,
            paddingVertical: 12,
            borderRadius: 12,
            borderWidth: 1,
            borderColor: borderCol,
            alignItems: "center",
          }}
        >
          <Text style={{ color: tokens.muted, fontWeight: "600", fontSize: 13.5 }}>Continue as Guest</Text>
        </Pressable>
      )}
    </ScrollView>
    </KeyboardAvoidingView>
);
}
`
}

// buildAccountForgotPasswordRouteTSX emits src/app/account/forgot-password.tsx.
func buildAccountForgotPasswordRouteTSX() string {
	return `import React, { useState } from "react";
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Text, TextInput } from "react-native";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { forgotPassword } from "../../core/api/storeApi";

export default function AccountForgotPasswordRoute() {
  const tokens = useThemeTokens();
  const [login, setLogin] = useState("");
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  const handleSubmit = async () => {
    if (busy) return;
    if (!login.trim()) {
      setError("Please enter your account email or username.");
      return;
    }
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const res = await forgotPassword(login);
      setMessage(res.message || "If an account matches that email, reset instructions have been sent.");
    } catch (err) {
      setError(err instanceof Error ? err.message: "Could not process reset request.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <KeyboardAvoidingView
      style={{ flex: 1, backgroundColor: tokens.bg }}
      behavior={Platform.OS === "ios" ? "padding" : "height"}
    >
    <ScrollView
      keyboardShouldPersistTaps="handled"
      style={{ flex: 1, backgroundColor: tokens.bg }}
      contentContainerStyle={{ padding: 20, gap: 14 }}
    >
      <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text }}>Reset Password</Text>
      <Text style={{ fontSize: 13.5, color: tokens.muted }}>
        Enter your account email or username to receive password reset instructions.
      </Text>
      <TextInput
        value={login}
        onChangeText={(v) => {
          setLogin(v);
          if (error) setError("");
        }}
        placeholder="Email or username"
        placeholderTextColor={tokens.muted}
        autoCapitalize="none"
        style={{ backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 12, padding: 13 }}
      />
      {error !== "" && <Text style={{ color: tokens.errorText, fontSize: 13 }}>{error}</Text>}
      <Pressable
        disabled={busy || !login.trim()}
        onPress={() => void handleSubmit()}
        style={{
          backgroundColor: tokens.accent,
          opacity: busy || !login.trim() ? 0.45 : 1,
          paddingVertical: 13,
          borderRadius: 12,
          borderCurve: "continuous",
          alignItems: "center",
        }}
      >
        <Text style={{ color: tokens.accentInk, fontWeight: "700" }}>{busy ? "Sending...": "Send Reset Link"}</Text>
      </Pressable>
      {message !== "" && <Text style={{ fontSize: 13, color: tokens.text, lineHeight: 20 }}>{message}</Text>}
    </ScrollView>
    </KeyboardAvoidingView>
);
}
`
}

// buildAccountOrdersRouteTSX emits src/app/account/orders.tsx (status filter tabs + pagination).
func buildAccountOrdersRouteTSX() string {
	return `import React, { useCallback, useEffect, useRef, useState } from "react";
import { ActivityIndicator, FlatList, Pressable, RefreshControl, ScrollView, Text, View } from "react-native";
import { useRouter } from "expo-router";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { EmptyStateCard } from "../../core/components/EmptyStateCard";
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
  const loadingMoreRef = useRef(false);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  const load = useCallback(async (pageNum: number, reset: boolean) => {
    if (!reset && loadingMoreRef.current) return;
    if (reset) {
      setLoading(true);
    } else {
      loadingMoreRef.current = true;
    }
    setError("");
    try {
      const res = await fetchAccountOrders(pageNum, status, 10);
      setOrders((prev) => {
        if (reset) return res.items;
        const seen = new Set<number>();
        const merged: OrderSummary[] = [];
        for (const item of [...prev, ...res.items]) {
          if (!seen.has(item.id)) {
            seen.add(item.id);
            merged.push(item);
          }
        }
        return merged;
      });
      setPage(res.page);
      setHasMore(res.hasMore);
    } catch (err) {
      setError(err instanceof Error ? err.message: "Could not load orders.");
    } finally {
      loadingMoreRef.current = false;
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
        if (hasMore && !loading && !loadingMoreRef.current) void load(page + 1, false);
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
                <Text style={{ fontSize: 12.5, fontWeight: "600", color: status === tab.id ? tokens.accentInk : tokens.text }}>
                  {tab.label}
                </Text>
              </Pressable>
))}
          </ScrollView>
          {error !== "" && orders.length > 0 && (
            <View
              style={{
                flexDirection: "row",
                alignItems: "center",
                justifyContent: "space-between",
                gap: 10,
                padding: 12,
                borderRadius: 12,
                borderWidth: 1,
                borderColor: tokens.isDark ? "rgba(248,113,113,0.35)" : "rgba(220,38,38,0.28)",
                backgroundColor: tokens.isDark ? "rgba(248,113,113,0.12)" : "rgba(220,38,38,0.06)",
              }}
            >
              <Text style={{ flex: 1, color: tokens.errorText, fontSize: 13 }}>{error}</Text>
              <Pressable
                accessibilityRole="button"
                onPress={() => void load(1, true)}
                style={{ paddingHorizontal: 12, paddingVertical: 7, borderRadius: 8, backgroundColor: tokens.accent }}
              >
                <Text style={{ color: tokens.accentInk, fontSize: 12, fontWeight: "700" }}>Retry</Text>
              </Pressable>
            </View>
          )}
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
              {formatDecimalPrice(item.total, item.currency_symbol, item.currency_minor_unit ?? 2, item.currency_prefix, item.currency_suffix)}
            </Text>
          </View>
        </Pressable>
)}
      ListEmptyComponent={
        loading ? (
          <ActivityIndicator color={tokens.accent} style={{ padding: 24 }} />
        ) : error !== "" ? (
          <View
            style={{
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: tokens.isDark ? "rgba(248,113,113,0.35)" : "rgba(220,38,38,0.28)",
              padding: 22,
              alignItems: "center",
              gap: 10,
            }}
          >
            <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.errorText, textAlign: "center" }}>
              Could Not Load Orders
            </Text>
            <Text style={{ fontSize: 13, color: tokens.muted, textAlign: "center", lineHeight: 19 }}>
              {error}
            </Text>
            <Pressable
              accessibilityRole="button"
              onPress={() => void load(1, true)}
              style={{
                marginTop: 4,
                backgroundColor: tokens.accent,
                paddingHorizontal: 18,
                paddingVertical: 11,
                borderRadius: 12,
                borderCurve: "continuous",
              }}
            >
              <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 13 }}>Retry</Text>
            </Pressable>
          </View>
        ) : (() => {
          const es = (schema.system_screens as {
            empty_states?: { orders?: { headline?: string; message?: string; cta_label?: string } };
          } | undefined)?.empty_states?.orders;
          return (
            <EmptyStateCard
              icon="package"
              headline={es?.headline || "No orders yet"}
              message={es?.message || "Your completed purchases and shipment tracking will appear here."}
              ctaLabel={es?.cta_label || "Start Shopping"}
              onPress={() => router.replace("/(tabs)/" as never)}
            />
          );
        })()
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
import { ActivityIndicator, Alert, Pressable, ScrollView, Text, View } from "react-native";
import { useLocalSearchParams, useRouter } from "expo-router";
import * as WebBrowser from "expo-web-browser";
import { useThemeTokens } from "../../../hooks/useThemeTokens";
import { useStore } from "../../../core/state/StoreContext";
import { OrderDetail, cancelAccountOrder, fetchAccountOrderDetail } from "../../../core/api/storeApi";
import { formatDecimalPrice } from "../../../core/utils/html";
import { resolveTabRoute } from "../../../core/utils/deepLinks";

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

  const confirmCancelOrder = () => {
    if (!order || busy) return;
    Alert.alert(
      "Cancel Order?",
      "Are you sure you want to cancel order #" + order.order_number + "? This action cannot be undone.",
      [
        { text: "Keep Order", style: "cancel" },
        { text: "Cancel Order", style: "destructive", onPress: () => void handleCancel() },
      ]
    );
  };

  // Per-item isolated 1-Tap Re-Order: forwards variation attributes only for variable items and tolerates partial OOS.
  const handleReorder = async () => {
    if (!order || busy) return;
    setBusy(true);
    setFeedback("");
    let addedCount = 0;
    const failedNames: string[] = [];
    try {
      for (const item of order.items) {
        const targetId = item.variation_id > 0 ? item.variation_id : item.product_id;
        const freshVariation = item.variation_id > 0
          ? (item.meta_data || [])
              .filter((m) => m.key && !m.key.startsWith("_"))
              .map((m) => ({ attribute: m.key, value: m.value }))
          : [];
        try {
          await addToCart(targetId, item.quantity, freshVariation.length > 0 ? freshVariation : undefined);
          addedCount += 1;
        } catch {
          failedNames.push(item.name || ("Item #" + targetId));
        }
      }
      if (addedCount > 0 && failedNames.length === 0) {
        router.push(resolveTabRoute("cart") as never);
      } else if (addedCount > 0) {
        setFeedback("Added " + addedCount + " of " + order.items.length + " items to cart. Unavailable: " + failedNames.join(", "));
      } else {
        setFeedback("Could not re-add items from this order.");
      }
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
        <Text style={{ color: tokens.errorText, fontSize: 14 }}>{error || "Order not found."}</Text>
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
          <Text style={{ fontSize: 13, fontWeight: "600", color: tokens.errorText }}>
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
                      <Text style={{ fontSize: 10.5, fontWeight: "800", color: reached ? tokens.accentInk : tokens.muted }}>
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
              {formatDecimalPrice(item.total, sym, order.currency_minor_unit ?? 2, order.currency_prefix, order.currency_suffix)}
            </Text>
          </View>
))}
      </View>

      <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 5 }}>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted }}>Subtotal</Text>
          <Text style={{ color: tokens.text, fontVariant: ["tabular-nums"] }}>{formatDecimalPrice(order.subtotal, sym, order.currency_minor_unit ?? 2, order.currency_prefix, order.currency_suffix)}</Text>
        </View>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted }}>Discount</Text>
          <Text style={{ color: "#059669", fontVariant: ["tabular-nums"] }}>-{formatDecimalPrice(order.discount_total, sym, order.currency_minor_unit ?? 2, order.currency_prefix, order.currency_suffix)}</Text>
        </View>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted }}>Shipping</Text>
          <Text style={{ color: tokens.text, fontVariant: ["tabular-nums"] }}>{formatDecimalPrice(order.shipping_total, sym, order.currency_minor_unit ?? 2, order.currency_prefix, order.currency_suffix)}</Text>
        </View>
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted }}>Tax</Text>
          <Text style={{ color: tokens.text, fontVariant: ["tabular-nums"] }}>{formatDecimalPrice(order.total_tax, sym, order.currency_minor_unit ?? 2, order.currency_prefix, order.currency_suffix)}</Text>
        </View>
        <View style={{ flexDirection: "row", justifyContent: "space-between", paddingTop: 6, borderTopWidth: 1, borderTopColor: borderCol }}>
          <Text style={{ fontWeight: "800", color: tokens.text }}>Total</Text>
          <Text style={{ fontWeight: "800", color: tokens.text, fontVariant: ["tabular-nums"] }}>{formatDecimalPrice(order.total, sym, order.currency_minor_unit ?? 2, order.currency_prefix, order.currency_suffix)}</Text>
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
          <Text style={{ color: tokens.accentInk, fontWeight: "700" }}>{busy ? "Working...": "1-Tap Re-Order"}</Text>
        </Pressable>
        {order.payment_url !== "" && (
          <Pressable
            onPress={() => {
              if (/^https?:\/\//i.test(order.payment_url)) void WebBrowser.openBrowserAsync(order.payment_url).catch(() => {});
            }}
            style={{ backgroundColor: "#059669", paddingVertical: 12, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
          >
            <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>Pay Order Now</Text>
          </Pressable>
)}
        {order.can_cancel && (
          <Pressable
            disabled={busy}
            onPress={confirmCancelOrder}
            style={{ borderWidth: 1, borderColor: tokens.errorText, paddingVertical: 12, borderRadius: 12, borderCurve: "continuous", alignItems: "center", opacity: busy ? 0.45 : 1 }}
          >
            <Text style={{ color: tokens.errorText, fontWeight: "700" }}>Cancel Order</Text>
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
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Switch, Text, TextInput, View } from "react-native";
import Feather from "@expo/vector-icons/Feather";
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

function addressesMatch(a: CustomerAddress, b: CustomerAddress): boolean {
  const keys: Array<keyof CustomerAddress> = ["first_name", "last_name", "address_1", "city", "state", "postcode", "country"];
  return keys.every((k) => (a[k] || "").trim() === (b[k] || "").trim());
}

export default function AccountAddressesRoute() {
  const tokens = useThemeTokens();
  const { profile, refreshProfile, saveProfile } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  const [displayName, setDisplayName] = useState("");
  const [billing, setBilling] = useState<CustomerAddress>(EMPTY_ADDR);
  const [shipping, setShipping] = useState<CustomerAddress>(EMPTY_ADDR);
  const [sameAsBilling, setSameAsBilling] = useState(false);
  const [saving, setSaving] = useState(false);
  const [savedOk, setSavedOk] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    void refreshProfile();
  }, [refreshProfile]);

  useEffect(() => {
    if (!profile) return;
    setDisplayName(profile.display_name || "");
    const nextBilling = {...EMPTY_ADDR,...profile.billing };
    const nextShipping = {...EMPTY_ADDR,...profile.shipping };
    setBilling(nextBilling);
    setShipping(nextShipping);
    if (nextBilling.address_1 && addressesMatch(nextBilling, nextShipping)) {
      setSameAsBilling(true);
    }
  }, [profile]);

  const handleToggleSameAsBilling = (next: boolean) => {
    setSameAsBilling(next);
    if (next) {
      setShipping({...billing });
    }
  };

  const handleSave = async () => {
    setSaving(true);
    setSavedOk(false);
    setError("");
    try {
      const resolvedShipping = sameAsBilling ? {...billing } : shipping;
      await saveProfile({ display_name: displayName, billing, shipping: resolvedShipping });
      if (sameAsBilling) setShipping(resolvedShipping);
      setSavedOk(true);
    } catch (err) {
      setError(err instanceof Error ? err.message: "Could not save addresses.");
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
          onChangeText={(v) => {
            setSavedOk(false);
            setAddr((prev) => ({...prev, [key]: v }));
          }}
          placeholder={label}
          placeholderTextColor={tokens.muted}
          style={{ color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 11, fontSize: 13.5 }}
        />
))}
    </View>
);

  return (
    <KeyboardAvoidingView
      style={{ flex: 1, backgroundColor: tokens.bg }}
      behavior={Platform.OS === "ios" ? "padding" : "height"}
    >
    <ScrollView
      keyboardShouldPersistTaps="handled"
      style={{ flex: 1, backgroundColor: tokens.bg }}
      contentContainerStyle={{ padding: 18, gap: 14, paddingBottom: 36 }}
    >
      <View style={{ backgroundColor: tokens.card, borderRadius: 14, borderWidth: 1, borderColor: borderCol, padding: 14, gap: 8 }}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text }}>Display Name</Text>
        <TextInput
          value={displayName}
          onChangeText={(v) => {
            setSavedOk(false);
            setDisplayName(v);
          }}
          placeholder="Display name"
          placeholderTextColor={tokens.muted}
          style={{ color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 11, fontSize: 13.5 }}
        />
      </View>

      {renderFields("Billing Address", billing, setBilling, true)}

      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: 14,
          borderWidth: 1,
          borderColor: borderCol,
          paddingHorizontal: 14,
          paddingVertical: 12,
          flexDirection: "row",
          alignItems: "center",
          justifyContent: "space-between",
          gap: 10,
        }}
      >
        <View style={{ flex: 1 }}>
          <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>Same as Billing</Text>
          <Text style={{ fontSize: 12, color: tokens.muted }}>Use your billing address for shipping deliveries.</Text>
        </View>
        <Switch
          accessibilityLabel="Shipping address same as billing"
          value={sameAsBilling}
          onValueChange={handleToggleSameAsBilling}
          trackColor={{ false: "rgba(148,163,184,0.4)", true: tokens.accent }}
          thumbColor="#FFFFFF"
        />
      </View>

      {!sameAsBilling && renderFields("Shipping Address", shipping, setShipping, false)}

      {error !== "" && <Text style={{ fontSize: 13, color: tokens.errorText }}>{error}</Text>}
      {savedOk && (
        <View
          style={{
            flexDirection: "row",
            alignItems: "center",
            gap: 8,
            paddingHorizontal: 12,
            paddingVertical: 10,
            borderRadius: 12,
            backgroundColor: tokens.isDark ? "rgba(16,185,129,0.16)" : "rgba(5,150,105,0.1)",
            borderWidth: 1,
            borderColor: tokens.isDark ? "rgba(52,211,153,0.35)" : "rgba(5,150,105,0.28)",
          }}
        >
          <Feather name="check-circle" size={16} color={tokens.isDark ? "#34D399" : "#059669"} />
          <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.isDark ? "#34D399" : "#059669" }}>
            ✓ Saved — Profile and addresses updated.
          </Text>
        </View>
      )}
      <Pressable
        disabled={saving}
        onPress={() => void handleSave()}
        style={{ backgroundColor: tokens.accent, opacity: saving ? 0.45 : 1, paddingVertical: 14, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
      >
        <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 14.5 }}>{saving ? "Saving...": "Save Profile & Addresses"}</Text>
      </Pressable>
    </ScrollView>
    </KeyboardAvoidingView>
);
}
`
}

// buildAccountDownloadsRouteTSX emits src/app/account/downloads.tsx.
func buildAccountDownloadsRouteTSX() string {
	return `import React, { useEffect, useState } from "react";
import { ActivityIndicator, Pressable, ScrollView, Text, View } from "react-native";
import { useRouter } from "expo-router";
import * as WebBrowser from "expo-web-browser";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { EmptyStateCard } from "../../core/components/EmptyStateCard";
import { CustomerDownload, fetchAccountDownloads } from "../../core/api/storeApi";

export default function AccountDownloadsRoute() {
  const router = useRouter();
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
      {error !== "" && <Text style={{ color: tokens.errorText, fontSize: 13 }}>{error}</Text>}
      {downloads.length === 0 ? (
        <EmptyStateCard
          icon="download"
          headline="No downloads yet"
          message="Your purchased digital files, guides, and licenses will appear here."
          ctaLabel="Browse Store"
          onPress={() => router.replace("/(tabs)/" as never)}
        />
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
                if (/^https?:\/\//i.test(dl.download_url)) void WebBrowser.openBrowserAsync(dl.download_url).catch(() => {});
              }}
              style={{ alignSelf: "flex-start", backgroundColor: tokens.accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 10, marginTop: 4 }}
            >
              <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 12.5 }}>Download File</Text>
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
	return `import React, { useEffect, useRef, useState } from "react";
import { Pressable, ScrollView, Text, View } from "react-native";
import AsyncStorage from "@react-native-async-storage/async-storage";
import { Image } from "expo-image";
import { useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { EmptyStateCard } from "../../core/components/EmptyStateCard";
import { useStore } from "../../core/state/StoreContext";
import { SAMPLE_PRODUCTS, StoreProduct, fetchStoreProductsPage, isOfflineSource } from "../../core/api/storeApi";
import { CachedArticle, hydrateOfflineArticles, removeCachedArticle } from "../../core/storage/offlineReader";
import { formatMinorPrice } from "../../core/utils/html";
import { shareContent } from "../../core/utils/share";
import { resolveBlockImageSource } from "../../core/utils/studioPhotos";

const WISHLIST_SNAPSHOT_KEY = "sleek_wishlist_cache_v1";

export default function AccountWishlistRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { wishlist, toggleWishlist, addToCart, lang } = useStore();
  const [products, setProducts] = useState<StoreProduct[]>([]);
  const [articles, setArticles] = useState<CachedArticle[]>([]);
  const [movedId, setMovedId] = useState<number | null>(null);
  const movedTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    return () => {
      if (movedTimerRef.current) {
        clearTimeout(movedTimerRef.current);
        movedTimerRef.current = null;
      }
    };
  }, []);

  useEffect(() => {
    let active = true;
    void hydrateOfflineArticles().then((list) => {
      if (active) setArticles(list);
    });
    if (wishlist.length === 0) {
      setProducts([]);
      return () => {
        active = false;
      };
    }
    if (isOfflineSource()) {
      const idSet = new Set(wishlist);
      const sampleMatched = SAMPLE_PRODUCTS.filter((p) => idSet.has(p.id));
      setProducts(sampleMatched);
      return () => {
        active = false;
      };
    }
    void AsyncStorage.getItem(WISHLIST_SNAPSHOT_KEY)
      .then((raw) => {
        if (!active || !raw) return;
        const parsed = JSON.parse(raw) as StoreProduct[];
        if (Array.isArray(parsed)) {
          const idSet = new Set(wishlist);
          const matched = parsed.filter((p) => idSet.has(p.id));
          if (matched.length > 0) setProducts(matched);
        }
      })
      .catch(() => {});

    void fetchStoreProductsPage({ include: wishlist, perPage: 50, lang })
      .then((res) => {
        if (!active) return;
        setProducts(res.items);
        void AsyncStorage.setItem(WISHLIST_SNAPSHOT_KEY, JSON.stringify(res.items)).catch(() => {});
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [wishlist, lang]);

  const handleMoveToCart = async (productId: number) => {
    try {
      await addToCart(productId, 1);
      setMovedId(productId);
      if (movedTimerRef.current) clearTimeout(movedTimerRef.current);
      movedTimerRef.current = setTimeout(() => {
        movedTimerRef.current = null;
        setMovedId((prev) => (prev === productId ? null : prev));
      }, 1800);
    } catch {
      // Handled gracefully
    }
  };

  const handleShareWishlist = async () => {
    const lines = products.length > 0
      ? products.map((p) => "- " + p.name + (p.permalink ? " (" + p.permalink + ")" : ""))
      : wishlist.map((pid) => "- Saved Item #" + pid);
    if (lines.length === 0) return;
    await shareContent({
      title: schema.name + " Wishlist",
      message: "My Wishlist from " + schema.name + ":\n" + lines.join("\n"),
    });
  };

  return (
    <ScrollView style={{ flex: 1, backgroundColor: tokens.bg }} contentContainerStyle={{ padding: 18, gap: 16 }}>
      <View style={{ gap: 8 }}>
        <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
          <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>Wishlist ({wishlist.length})</Text>
          {wishlist.length > 0 && (
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Share Wishlist"
              onPress={() => void handleShareWishlist()}
              style={({ pressed }) => ({
                flexDirection: "row",
                alignItems: "center",
                gap: 6,
                paddingHorizontal: 11,
                paddingVertical: 7,
                borderRadius: 999,
                borderWidth: 1,
                borderColor: borderCol,
                backgroundColor: tokens.card,
                opacity: pressed ? 0.8 : 1,
              })}
            >
              <Feather name="share-2" size={13} color={tokens.accent} />
              <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.accent }}>Share Wishlist</Text>
            </Pressable>
          )}
        </View>
        {products.length === 0 && wishlist.length === 0 ? (() => {
          const es = (schema.system_screens as {
            empty_states?: { wishlist?: { headline?: string; message?: string; cta_label?: string } };
          } | undefined)?.empty_states?.wishlist;
          return (
            <EmptyStateCard
              icon="heart"
              headline={es?.headline || "Nothing saved yet"}
              message={es?.message || "Tap Save on any item to keep it handy for later."}
              ctaLabel={es?.cta_label || "Explore Picks"}
              onPress={() => router.replace("/(tabs)/" as never)}
            />
          );
        })() : products.length === 0 ? (
          wishlist.map((pid) => (
            <Pressable
              key={pid}
              onPress={() => router.push(("/product/" + pid) as never)}
              style={{ flexDirection: "row", alignItems: "center", gap: 12, backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 12 }}
            >
              <View style={{ width: 44, height: 44, borderRadius: 8, backgroundColor: borderCol, alignItems: "center", justifyContent: "center" }}>
                <Feather name="heart" size={18} color={tokens.accent} />
              </View>
              <View style={{ flex: 1 }}>
                <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }}>Saved Item #{pid}</Text>
                <Text style={{ fontSize: 12, color: tokens.muted }}>Connect online to refresh live pricing</Text>
              </View>
              <Pressable onPress={() => toggleWishlist(pid)} style={{ padding: 6 }}>
                <Text style={{ fontSize: 12, color: tokens.errorText, fontWeight: "600" }}>Remove</Text>
              </Pressable>
            </Pressable>
          ))
        ) : (
          products.map((p) => (
            <View
              key={p.id}
              style={{ backgroundColor: tokens.card, borderRadius: 12, borderWidth: 1, borderColor: borderCol, padding: 11, gap: 10 }}
            >
              <Pressable
                onPress={() => router.push(("/product/" + p.id) as never)}
                style={{ flexDirection: "row", alignItems: "center", gap: 12 }}
              >
                {(() => {
                  const thumbSrc = resolveBlockImageSource(p.images?.[0]?.src, p.slug, "hero-desk");
                  return thumbSrc ? (
                    <Image source={thumbSrc} recyclingKey={"wish-" + p.id} cachePolicy="memory-disk" contentFit="cover" style={{ width: 56, height: 56, borderRadius: 8 }} />
                  ) : (
                    <View style={{ width: 56, height: 56, borderRadius: 8, backgroundColor: borderCol }} />
                  );
                })()}
                <View style={{ flex: 1, gap: 2 }}>
                  <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }} numberOfLines={1}>{p.name}</Text>
                  <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.accent, fontVariant: ["tabular-nums"] }}>
                    {formatMinorPrice(p?.prices?.price || "0", p?.prices?.currency_minor_unit ?? 2, p?.prices?.currency_symbol || "$", p?.prices?.currency_prefix, p?.prices?.currency_suffix)}
                  </Text>
                </View>
              </Pressable>
              <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
                <Pressable
                  accessibilityRole="button"
                  onPress={() => void handleMoveToCart(p.id)}
                  style={{
                    flex: 1,
                    flexDirection: "row",
                    alignItems: "center",
                    justifyContent: "center",
                    gap: 6,
                    backgroundColor: movedId === p.id ? "#059669" : tokens.accent,
                    paddingVertical: 9,
                    borderRadius: 9,
                  }}
                >
                  <Feather name={movedId === p.id ? "check" : "shopping-bag"} size={14} color={movedId === p.id ? "#FFFFFF" : tokens.accentInk} />
                  <Text style={{ fontSize: 12.5, fontWeight: "700", color: movedId === p.id ? "#FFFFFF" : tokens.accentInk }}>
                    {movedId === p.id ? "Added to Cart" : "Move to Cart"}
                  </Text>
                </Pressable>
                <Pressable
                  accessibilityRole="button"
                  onPress={() => toggleWishlist(p.id)}
                  style={{ paddingHorizontal: 12, paddingVertical: 9, borderRadius: 9, borderWidth: 1, borderColor: borderCol }}
                >
                  <Text style={{ fontSize: 12, color: tokens.errorText, fontWeight: "600" }}>Remove</Text>
                </Pressable>
              </View>
            </View>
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
                <Text style={{ fontSize: 12, color: tokens.errorText, fontWeight: "600", marginTop: 4 }}>Remove Offline Copy</Text>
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
