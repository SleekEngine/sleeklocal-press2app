package project

const blockRendererTmplCommerce = `function CartSummaryBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const {
    cart,
    cartLoading,
    cartBusy,
    cartError,
    refreshCart,
    updateQty,
    removeItem,
    applyCoupon,
    removeCoupon,
    chooseShippingRate,
  } = useStore();
  const [couponCode, setCouponCode] = useState("");
  const [couponFeedback, setCouponFeedback] = useState("");
  const [localQty, setLocalQty] = useState<Record<string, number>>({});
  const timersRef = useRef<Record<string, ReturnType<typeof setTimeout>>>({});
  const pendingQtyRef = useRef<Record<string, number>>({});
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    const next: Record<string, number> = {};
    for (const item of cart.items) next[item.key] = item.quantity;
    setLocalQty(next);
  }, [cart.items]);

  useEffect(() => {
    return () => {
      Object.values(timersRef.current).forEach((t) => clearTimeout(t));
      timersRef.current = {};
      pendingQtyRef.current = {};
    };
  }, []);

  const cancelPendingQty = (key: string) => {
    if (timersRef.current[key]) {
      clearTimeout(timersRef.current[key]);
      delete timersRef.current[key];
    }
    delete pendingQtyRef.current[key];
  };

  const scheduleQty = (key: string, nextQty: number) => {
    setLocalQty((prev) => ({...prev, [key]: nextQty }));
    pendingQtyRef.current[key] = nextQty;
    if (timersRef.current[key]) clearTimeout(timersRef.current[key]);
    timersRef.current[key] = setTimeout(() => {
      delete timersRef.current[key];
      delete pendingQtyRef.current[key];
      void updateQty(key, nextQty);
    }, 250);
  };

  const handleRemoveItem = async (key: string) => {
    cancelPendingQty(key);
    await removeItem(key);
  };

  const handleProceedCheckout = async () => {
    const pendingEntries = Object.entries(pendingQtyRef.current);
    for (const [k] of pendingEntries) {
      cancelPendingQty(k);
    }
    for (const [k, q] of pendingEntries) {
      await updateQty(k, q);
    }
    router.push("/checkout" as never);
  };

  const handleApplyCoupon = async () => {
    if (!couponCode.trim()) return;
    setCouponFeedback("");
    try {
      await applyCoupon(couponCode.trim());
      setCouponCode("");
      setCouponFeedback("Coupon applied.");
    } catch (err) {
      setCouponFeedback(err instanceof Error ? err.message: "Could not apply coupon.");
    }
  };

  if (cartLoading && cart.items.length === 0) {
    return (
      <View style={{ padding: 24, alignItems: "center" }}>
        <ActivityIndicator color={accent} />
      </View>
);
  }

  if (cart.items.length === 0) {
    const es = (schema.system_screens as {
      empty_states?: { cart?: { headline?: string; message?: string; cta_label?: string } };
    } | undefined)?.empty_states?.cart;
    return (
      <EmptyStateCard
        icon="shopping-cart"
        headline={es?.headline || "Your cart is empty"}
        message={es?.message || "Add products from the catalog to start checkout."}
        ctaLabel={es?.cta_label || "Browse Catalog"}
        onPress={() => router.push(resolveTabRoute("shop") as never)}
      />
    );
  }

  const unit = typeof cart.totals.currency_minor_unit === "number"
    ? Math.max(0, Math.min(6, Math.round(cart.totals.currency_minor_unit)))
    : 2;
  const sym = cart.totals.currency_symbol || "$";
  const cPrefix = cart.totals.currency_prefix;
  const cSuffix = cart.totals.currency_suffix;
  const rawThreshold =
    typeof block.props?.free_shipping_threshold === "number"
      ? block.props.free_shipping_threshold
: schema.widgets.free_shipping_threshold;
  const freeShipThreshold = Number.isFinite(rawThreshold) ? rawThreshold: 75;
  const subtotalMajor = (parseInt(cart.totals.total_items || "0", 10) || 0) / Math.pow(10, unit);
  const remainingForFreeShip = Math.max(0, freeShipThreshold - subtotalMajor);
  const freeShipPct =
    freeShipThreshold > 0 ? Math.min(100, Math.round((subtotalMajor / freeShipThreshold) * 100)): 100;

  return (
    <View style={{ gap: 12 }}>
      {freeShipThreshold > 0 && (
        <View
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 12,
            gap: 8,
          }}
        >
          <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
            <Text style={{ fontSize: 13, fontWeight: "700", color: remainingForFreeShip <= 0 ? "#059669": tokens.text }}>
              {remainingForFreeShip <= 0
                ? "You unlocked Free Shipping!"
: "Add " + formatDecimalPrice(remainingForFreeShip, sym, unit, cPrefix, cSuffix) + " more for Free Shipping"}
            </Text>
            <Text style={{ fontSize: 11.5, color: tokens.muted, fontVariant: ["tabular-nums"] }}>
              {freeShipPct}%%
            </Text>
          </View>
          <View style={{ height: 6, borderRadius: 999, backgroundColor: borderCol, flexDirection: "row", overflow: "hidden" }}>
            <View style={{ flex: Math.max(2, freeShipPct), backgroundColor: remainingForFreeShip <= 0 ? "#10B981": accent, borderRadius: 999 }} />
            <View style={{ flex: Math.max(0, 100 - freeShipPct) }} />
          </View>
        </View>
)}
      {(cartError !== "" || (cart.errors && cart.errors.length > 0)) && (
        <View style={{ backgroundColor: "rgba(220,38,38,0.1)", borderWidth: 1, borderColor: "#DC2626", borderRadius: 12, padding: 12, gap: 4 }}>
          {cartError !== "" && <Text style={{ color: "#DC2626", fontSize: 12.5, fontWeight: "600" }}>{cartError}</Text>}
          {(cart.errors || []).map((e, idx) => (
            <Text key={idx} style={{ color: "#DC2626", fontSize: 12.5 }}>
              {e.message}
            </Text>
))}
        </View>
)}

      {cart.items.map((item) => {
        const qty = localQty[item.key] ?? item.quantity;
        const minQ = item.quantity_limits?.minimum ?? 1;
        const maxQ = item.quantity_limits?.maximum ?? 99;
        const step = item.quantity_limits?.multiple_of ?? 1;
        const editable = item.quantity_limits?.editable !== false;
        return (
          <View
            key={item.key}
            style={{
              flexDirection: "row",
              gap: 12,
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 12,
            }}
          >
            {item.images?.[0]?.src ? (
              <Image
                source={{ uri: item.images[0].src }}
                recyclingKey={"cart-" + item.key}
                contentFit="cover"
                style={{ width: 68, height: 68, borderRadius: 10 }}
              />
): (
              <View style={{ width: 68, height: 68, borderRadius: 10, backgroundColor: borderCol }} />
)}
            <View style={{ flex: 1, gap: 4 }}>
              <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }} numberOfLines={2}>
                {item.name}
              </Text>
              {item.variation && item.variation.length > 0 && (
                <Text style={{ fontSize: 11.5, color: tokens.muted }}>
                  {item.variation.map((v) => v.attribute + ": " + v.value).join(" · ")}
                </Text>
)}
              <Text style={{ fontSize: 13.5, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(item.totals.line_total, item.totals.currency_minor_unit, item.totals.currency_symbol, item.totals.currency_prefix, item.totals.currency_suffix)}
              </Text>
              <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", marginTop: 4 }}>
                {editable ? (
                  <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                    <Pressable
                      onPress={() => scheduleQty(item.key, Math.max(minQ - step <= 0 ? 0: minQ, qty - step))}
                      style={{ width: 28, height: 28, borderRadius: 8, borderWidth: 1, borderColor: borderCol, alignItems: "center", justifyContent: "center" }}
                    >
                      <Text style={{ color: tokens.text, fontWeight: "700" }}>-</Text>
                    </Pressable>
                    <Text style={{ color: tokens.text, fontWeight: "700", minWidth: 22, textAlign: "center", fontVariant: ["tabular-nums"] }}>
                      {qty}
                    </Text>
                    <Pressable
                      onPress={() => scheduleQty(item.key, Math.min(maxQ, qty + step))}
                      style={{ width: 28, height: 28, borderRadius: 8, borderWidth: 1, borderColor: borderCol, alignItems: "center", justifyContent: "center" }}
                    >
                      <Text style={{ color: tokens.text, fontWeight: "700" }}>+</Text>
                    </Pressable>
                  </View>
): (
                  <Text style={{ fontSize: 11.5, color: tokens.muted }}>Sold individually (Qty 1)</Text>
)}
                <Pressable onPress={() => void handleRemoveItem(item.key)}>
                  <Text style={{ fontSize: 12, fontWeight: "600", color: "#DC2626" }}>Remove</Text>
                </Pressable>
              </View>
            </View>
          </View>
);
      })}

      {/* Multiple Coupons */}
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          padding: 12,
          gap: 10,
        }}
      >
        <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>Coupons</Text>
        <View style={{ flexDirection: "row", gap: 8 }}>
          <TextInput
            value={couponCode}
            onChangeText={setCouponCode}
            placeholder="Enter coupon code"
            placeholderTextColor={tokens.muted}
            autoCapitalize="characters"
            style={{
              flex: 1,
              color: tokens.text,
              borderWidth: 1,
              borderColor: borderCol,
              borderRadius: 10,
              paddingHorizontal: 12,
              paddingVertical: 8,
              fontSize: 13,
            }}
          />
          <Pressable
            disabled={cartBusy || !couponCode.trim()}
            onPress={() => void handleApplyCoupon()}
            style={{ backgroundColor: accent, borderRadius: 10, paddingHorizontal: 16, justifyContent: "center" }}
          >
            <Text style={{ color: pickContrastInk(accent), fontWeight: "700", fontSize: 12.5 }}>Apply</Text>
          </Pressable>
        </View>
        {couponFeedback !== "" && <Text style={{ fontSize: 12, color: tokens.muted }}>{couponFeedback}</Text>}
        {cart.coupons.length > 0 && (
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
            {cart.coupons.map((c) => (
              <Pressable
                key={c.code}
                onPress={() => void removeCoupon(c.code)}
                style={{
                  flexDirection: "row",
                  alignItems: "center",
                  gap: 6,
                  paddingHorizontal: 10,
                  paddingVertical: 5,
                  borderRadius: 999,
                  backgroundColor: "rgba(2,132,199,0.12)",
                }}
              >
                <Text style={{ fontSize: 12, fontWeight: "700", color: accent }}>{c.code.toUpperCase()}</Text>
                <Text style={{ fontSize: 12, color: "#DC2626", fontWeight: "700" }}>x</Text>
              </Pressable>
))}
          </View>
)}
      </View>

      {/* Shipping Rate Selector */}
      {cart.shipping_rates && cart.shipping_rates.length > 0 && (
        <View
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 12,
            gap: 8,
          }}
        >
          <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>Shipping Method</Text>
          {cart.shipping_rates.map((pkg) =>
            (pkg.shipping_rates || []).map((rate) => (
              <Pressable
                key={pkg.package_id + "-" + rate.rate_id}
                onPress={() => void chooseShippingRate(pkg.package_id, rate.rate_id)}
                style={{
                  flexDirection: "row",
                  justifyContent: "space-between",
                  alignItems: "center",
                  padding: 10,
                  borderRadius: 10,
                  borderWidth: 1,
                  borderColor: rate.selected ? accent: borderCol,
                }}
              >
                <Text style={{ fontSize: 13, fontWeight: rate.selected ? "700": "500", color: tokens.text }}>
                  {decodeHtmlEntities(rate.name)}
                </Text>
                <Text style={{ fontSize: 13, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                  {formatMinorPrice(rate.price, rate.currency_minor_unit, rate.currency_symbol, rate.currency_prefix, rate.currency_suffix)}
                </Text>
              </Pressable>
))
)}
        </View>
)}

      {/* Server-Authoritative Totals Breakdown */}
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          padding: 14,
          gap: 6,
        }}
      >
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.muted, fontSize: 13 }}>
            Subtotal{cart.totals.display_cart_prices_including_tax ? " (incl. tax)": ""}
          </Text>
          <Text style={{ color: tokens.text, fontWeight: "600", fontVariant: ["tabular-nums"] }}>
            {formatMinorPrice(cart.totals.total_items, unit, sym, cPrefix, cSuffix)}
          </Text>
        </View>
        {parseInt(cart.totals.total_discount || "0", 10) > 0 && (
          <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
            <Text style={{ color: "#059669", fontSize: 13 }}>Discount</Text>
            <Text style={{ color: "#059669", fontWeight: "700", fontVariant: ["tabular-nums"] }}>
              -{formatMinorPrice(cart.totals.total_discount, unit, sym, cPrefix, cSuffix)}
            </Text>
          </View>
)}
        {parseInt(cart.totals.total_shipping || "0", 10) > 0 && (
          <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
            <Text style={{ color: tokens.muted, fontSize: 13 }}>Shipping</Text>
            <Text style={{ color: tokens.text, fontWeight: "600", fontVariant: ["tabular-nums"] }}>
              {formatMinorPrice(cart.totals.total_shipping, unit, sym, cPrefix, cSuffix)}
            </Text>
          </View>
)}
        {parseInt(cart.totals.total_fees || "0", 10) > 0 && (
          <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
            <Text style={{ color: tokens.muted, fontSize: 13 }}>Fees</Text>
            <Text style={{ color: tokens.text, fontWeight: "600", fontVariant: ["tabular-nums"] }}>
              {formatMinorPrice(cart.totals.total_fees, unit, sym, cPrefix, cSuffix)}
            </Text>
          </View>
)}
        {!cart.totals.display_cart_prices_including_tax && parseInt(cart.totals.total_tax || "0", 10) > 0 && (
          <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
            <Text style={{ color: tokens.muted, fontSize: 13 }}>Tax</Text>
            <Text style={{ color: tokens.text, fontWeight: "600", fontVariant: ["tabular-nums"] }}>
              {formatMinorPrice(cart.totals.total_tax, unit, sym, cPrefix, cSuffix)}
            </Text>
          </View>
)}
        <View style={{ height: 1, backgroundColor: borderCol, marginVertical: 4 }} />
        <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
          <Text style={{ color: tokens.text, fontSize: 15, fontWeight: "700" }}>Total</Text>
          <Text style={{ color: tokens.text, fontSize: 16, fontWeight: "800", fontVariant: ["tabular-nums"] }}>
            {formatMinorPrice(cart.totals.total_price, unit, sym, cPrefix, cSuffix)}
          </Text>
        </View>

        <Pressable
          disabled={cartBusy}
          onPress={() => void handleProceedCheckout()}
          style={{
            marginTop: 10,
            backgroundColor: accent,
            paddingVertical: 13,
            borderRadius: 12,
            borderCurve: "continuous",
            alignItems: "center",
          }}
        >
          <Text style={{ color: pickContrastInk(accent), fontWeight: "700", fontSize: 14 }}>
            {cartBusy ? "Updating Cart...": "Proceed to Checkout"}
          </Text>
        </Pressable>
        <Pressable onPress={() => void refreshCart()} style={{ alignItems: "center", paddingTop: 4 }}>
          <Text style={{ fontSize: 12, color: tokens.muted }}>Refresh Cart</Text>
        </Pressable>
      </View>
    </View>
);
}

function ProfileHubBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { user, profile, isLoggedIn, logout, wishlist } = useStore();
  const { gdprEnabled, ccpaEnabled, consent, openConsentPreferences, setCcpaDoNotSell } = useCompliance();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  const legalCfg = (schema.system_screens as {
    legal?: {
      privacy?: { enabled?: boolean; title?: string };
      terms?: { enabled?: boolean; title?: string };
      refunds?: { enabled?: boolean; title?: string };
      shipping?: { enabled?: boolean; title?: string };
      accessibility?: { enabled?: boolean; title?: string };
      imprint?: { enabled?: boolean; title?: string };
    };
  } | undefined)?.legal;

  const legalRows: Array<{ label: string; route: string; enabled: boolean }> = [
    { label: legalCfg?.privacy?.title || "Privacy Policy", route: "/legal/privacy", enabled: true },
    { label: legalCfg?.terms?.title || "Terms of Service", route: "/legal/terms", enabled: legalCfg?.terms?.enabled !== false },
    { label: legalCfg?.refunds?.title || "Refund & Return Policy", route: "/legal/refunds", enabled: legalCfg?.refunds?.enabled !== false },
    { label: legalCfg?.shipping?.title || "Shipping Policy", route: "/legal/shipping", enabled: Boolean(legalCfg?.shipping?.enabled) },
    { label: legalCfg?.accessibility?.title || "Accessibility Statement", route: "/legal/accessibility", enabled: legalCfg?.accessibility?.enabled !== false },
    { label: legalCfg?.imprint?.title || "Business Imprint", route: "/legal/imprint", enabled: Boolean(legalCfg?.imprint?.enabled) },
  ].filter((r) => r.enabled);

  const navRows: Array<{ label: string; sub: string; route: string; authOnly?: boolean }> = [
    { label: "My Orders", sub: "Track shipments, cancel pending & 1-tap re-order", route: "/account/orders", authOnly: true },
    { label: "Saved Addresses", sub: "Billing & shipping addresses synced with your store", route: "/account/addresses", authOnly: true },
    { label: "Downloads", sub: "Authorized digital files & receipts", route: "/account/downloads", authOnly: true },
    { label: "Wishlist & Offline Saved", sub: wishlist.length + " wishlisted items + saved offline articles", route: "/account/wishlist" },
  ];

  return (
    <View style={{ gap: 12 }}>
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          padding: 16,
          gap: 10,
        }}
      >
        {isLoggedIn && user ? (
          <>
            <Text style={{ fontSize: 11, fontWeight: "700", color: accent, textTransform: "uppercase" }}>Signed In</Text>
            <Text style={{ fontSize: 18, fontWeight: "700", color: tokens.text }}>
              {profile?.display_name || user.display_name}
            </Text>
            {profile?.email ? <Text style={{ fontSize: 13, color: tokens.muted }}>{profile.email}</Text>: null}
            <Pressable
              onPress={() => void logout()}
              style={{
                alignSelf: "flex-start",
                paddingHorizontal: 14,
                paddingVertical: 8,
                borderRadius: 10,
                borderWidth: 1,
                borderColor: borderCol,
              }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }}>Sign Out</Text>
            </Pressable>
          </>
): (
          <>
            <Text style={{ fontSize: 17, fontWeight: "700", color: tokens.text }}>{block.title || "Customer Account"}</Text>
            <Text style={{ fontSize: 13, color: tokens.muted }}>
              Sign in to view orders, sync addresses, download digital purchases, and preserve your cart.
            </Text>
            <View style={{ flexDirection: "row", gap: 10, marginTop: 4 }}>
              <Pressable
                onPress={() => router.push("/account/login" as never)}
                style={{ flex: 1, backgroundColor: accent, paddingVertical: 11, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
              >
                <Text style={{ color: pickContrastInk(accent), fontWeight: "700", fontSize: 13.5 }}>Sign In</Text>
              </Pressable>
              <Pressable
                onPress={() => router.push("/account/register" as never)}
                style={{ flex: 1, borderWidth: 1, borderColor: borderCol, paddingVertical: 11, borderRadius: 12, borderCurve: "continuous", alignItems: "center" }}
              >
                <Text style={{ color: tokens.text, fontWeight: "700", fontSize: 13.5 }}>Create Account</Text>
              </Pressable>
            </View>
          </>
)}
      </View>

      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          overflow: "hidden",
        }}
      >
        {navRows
.filter((r) => !r.authOnly || isLoggedIn)
.map((row, idx, arr) => (
            <Pressable
              key={row.route}
              onPress={() => router.push(row.route as never)}
              style={{
                padding: 14,
                borderBottomWidth: idx < arr.length - 1 ? 1: 0,
                borderBottomColor: borderCol,
                gap: 2,
              }}
            >
              <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text }}>{row.label}</Text>
              <Text style={{ fontSize: 12, color: tokens.muted }}>{row.sub}</Text>
            </Pressable>
))}
      </View>

      {/* Native Legal & Privacy Center Links + GDPR Cookie Preferences + CCPA Do Not Sell/Share */}
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          overflow: "hidden",
        }}
      >
        <View style={{ paddingHorizontal: 14, paddingTop: 12, paddingBottom: 6 }}>
          <Text allowFontScaling style={{ fontSize: 11, fontWeight: "700", color: tokens.muted, textTransform: "uppercase", letterSpacing: 0.5 }}>
            Legal &amp; Privacy
          </Text>
        </View>
        {legalRows.map((row) => (
          <Pressable
            key={row.route}
            accessibilityRole="button"
            accessibilityLabel={"Open " + row.label}
            onPress={() => router.push(row.route as never)}
            style={{
              minHeight: 46,
              paddingHorizontal: 14,
              paddingVertical: 10,
              borderTopWidth: 1,
              borderTopColor: borderCol,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "space-between",
            }}
          >
            <Text allowFontScaling style={{ fontSize: 14, fontWeight: "600", color: tokens.text }}>{row.label}</Text>
            <Feather name="chevron-right" size={16} color={tokens.muted} />
          </Pressable>
        ))}
        {gdprEnabled && (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Privacy and Cookie Settings"
            onPress={openConsentPreferences}
            style={{
              minHeight: 46,
              paddingHorizontal: 14,
              paddingVertical: 10,
              borderTopWidth: 1,
              borderTopColor: borderCol,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "space-between",
            }}
          >
            <Text allowFontScaling style={{ fontSize: 14, fontWeight: "600", color: tokens.accent }}>
              Privacy &amp; Cookie Settings
            </Text>
            <Feather name="sliders" size={15} color={tokens.accent} />
          </Pressable>
        )}
        {ccpaEnabled && (
          <View
            style={{
              minHeight: 54,
              paddingHorizontal: 14,
              paddingVertical: 10,
              borderTopWidth: 1,
              borderTopColor: borderCol,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "space-between",
              gap: 10,
            }}
          >
            <View style={{ flex: 1 }}>
              <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>
                Do Not Sell or Share My Personal Information
              </Text>
              <Text allowFontScaling style={{ fontSize: 11.5, color: tokens.muted }}>
                Sends Sec-GPC: 1 in web views and limits marketing cookies.
              </Text>
            </View>
            <Switch
              accessibilityLabel="Do Not Sell or Share My Personal Information"
              value={consent.ccpaDoNotSell}
              onValueChange={(v) => void setCcpaDoNotSell(v)}
              trackColor={{ false: "rgba(148,163,184,0.4)", true: accent }}
              thumbColor="#FFFFFF"
            />
          </View>
        )}
      </View>

      {isLoggedIn && user && block.props?.show_delete_account !== false && (
        <View style={{ gap: 6, marginTop: 4 }}>
          <Text style={{ fontSize: 11.5, fontWeight: "700", color: tokens.muted, textTransform: "uppercase" }}>
            Account Management
          </Text>
          <Pressable
            onPress={() => router.push("/delete-account" as never)}
            style={{
              alignSelf: "flex-start",
              paddingHorizontal: 14,
              paddingVertical: 9,
              borderRadius: 10,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: "rgba(220, 38, 38, 0.35)",
              backgroundColor: "rgba(220, 38, 38, 0.08)",
            }}
          >
            <Text style={{ fontSize: 12.5, fontWeight: "700", color: "#DC2626" }}>Delete Account</Text>
          </Pressable>
        </View>
)}%s
    </View>
);
}

function AnnouncementBarBlock({
  block,
  accent,
  onPress,
}: {
  block: ScreenBlock;
  accent: string;
  onPress: () => void;
}) {
  const [dismissed, setDismissed] = useState(false);
  if (dismissed) return null;
  const msg = typeof block.props?.message === "string" ? block.props.message: block.title || "Free shipping over $75";
  const code = typeof block.props?.code === "string" ? block.props.code: "";
  const dismissible = block.props?.dismissible !== false;
  const ink = pickContrastInk(accent);
  const pillBg = ink === "#FFFFFF" ? "rgba(255,255,255,0.22)" : "rgba(15,23,42,0.12)";
  return (
    <Pressable
      onPress={onPress}
      style={{
        backgroundColor: accent,
        borderRadius: 10,
        borderCurve: "continuous",
        paddingHorizontal: 12,
        paddingVertical: 9,
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "space-between",
        gap: 8,
      }}
    >
      <Text style={{ color: ink, fontSize: 12.5, fontWeight: "700", flex: 1 }} numberOfLines={1}>
        {msg}
      </Text>
      {code !== "" && (
        <View style={{ backgroundColor: pillBg, paddingHorizontal: 8, paddingVertical: 3, borderRadius: 999 }}>
          <Text style={{ color: ink, fontSize: 11, fontWeight: "800" }}>{code}</Text>
        </View>
)}
      {dismissible && (
        <Pressable onPress={() => setDismissed(true)} hitSlop={8}>
          <Text style={{ color: ink, fontSize: 13, fontWeight: "700" }}>x</Text>
        </Pressable>
)}
    </Pressable>
);
}

function ProductCarouselBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { recentProducts, lang } = useStore();
  const [items, setItems] = useState<StoreProduct[]>([]);
  const mode =
    block.data_binding === "woo:recent_viewed" || block.props?.mode === "recent_viewed"
      ? "recent_viewed"
: block.data_binding === "woo:on_sale" || block.props?.mode === "on_sale"
        ? "on_sale"
: block.data_binding === "woo:newest" || block.props?.mode === "newest"
          ? "newest"
: "featured";
  const limit = typeof block.props?.limit === "number" ? block.props.limit: 6;
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    if (mode === "recent_viewed") {
      if (recentProducts.length === 0) {
        setItems([]);
        return;
      }
      if (isOfflineSource()) {
        const mapped = SAMPLE_PRODUCTS.filter((p) => recentProducts.includes(p.id));
        setItems(mapped.slice(0, limit));
        return;
      }
      void fetchStoreProductsPage({ include: recentProducts.slice(0, limit), perPage: limit, lang })
.then((res) => {
          if (active) setItems(res.items);
        })
.catch(() => {});
      return () => {
        active = false;
      };
    }
    if (isOfflineSource()) {
      setItems(SAMPLE_PRODUCTS.slice(0, limit));
      return;
    }
    void fetchStoreProductsPage({
      perPage: limit,
      orderby: mode === "newest" ? "date": "popularity",
      order: "desc",
      onSale: mode === "on_sale" ? true: undefined,
      lang,
    })
.then((res) => {
        if (active) setItems(res.items);
      })
.catch(() => {});
    return () => {
      active = false;
    };
  }, [mode, limit, recentProducts, lang]);

  // Auto-hide Recently Viewed carousel when visitor has 0 viewed history
  if (mode === "recent_viewed" && items.length === 0) {
    return null;
  }

  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text }}>{block.title}</Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
        {items.map((p) => (
          <Pressable
            key={p.id}
            onPress={() => router.push(("/product/" + p.id) as never)}
            style={{
              width: 152,
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              overflow: "hidden",
            }}
          >
            {(() => {
              const cardSrc = resolveBlockImageSource(p.images?.[0]?.src, p.slug, "hero-desk");
              return cardSrc ? (
                <Image source={cardSrc} recyclingKey={"car-" + p.id} cachePolicy="memory-disk" contentFit="cover" style={{ width: 152, height: 112 }} />
              ) : (
                <View style={{ width: 152, height: 112, backgroundColor: borderCol }} />
              );
            })()}
            <View style={{ padding: 10, gap: 3 }}>
              <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }} numberOfLines={1}>
                {p.name}
              </Text>
              <Text style={{ fontSize: 13.5, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol, p.prices.currency_prefix, p.prices.currency_suffix)}
              </Text>
            </View>
          </Pressable>
))}
      </ScrollView>
    </View>
);
}

interface StoryItem {
  id?: string;
  label: string;
  badge?: string;
  headline?: string;
  subtitle?: string;
  cta_label?: string;
  target?: string;
  color?: string;
  photo?: string;
  image_url?: string;
}

function StoriesBarBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const stories: StoryItem[] = Array.isArray(block.props?.stories)
    ? (block.props.stories as StoryItem[])
: [
        { id: "s1", label: "New Drops", badge: "NEW", headline: "Winter Collection", subtitle: "Fresh tactile essentials.", cta_label: "Shop Now", target: "shop", color: accent, photo: "hero-desk" },
        { id: "s2", label: "Flash Sale", badge: "20%% OFF", headline: "48-Hour Deals", subtitle: "Save on featured picks.", cta_label: "Shop Sale", target: "shop", color: "#E11D48", photo: "headphones" },
      ];
  const [openIdx, setOpenIdx] = useState<number | null>(null);
  const current = openIdx !== null ? stories[openIdx]: null;
  const currentImg = current ? resolveBlockImageSource(current.image_url, current.photo, "hero-desk"): null;

  return (
    <View style={{ gap: 8 }}>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 12 }}>
        {stories.map((st, idx) => {
          const thumbSrc = resolveBlockImageSource(st.image_url, st.photo, idx === 0 ? "hero-desk": idx === 1 ? "headphones": "keyboard");
          return (
          <Pressable key={st.id || String(idx)} onPress={() => setOpenIdx(idx)} style={{ alignItems: "center", gap: 5, width: 68 }}>
            <View
              style={{
                width: 60,
                height: 60,
                borderRadius: 999,
                borderWidth: 2,
                borderColor: st.color || accent,
                padding: 3,
                justifyContent: "center",
                alignItems: "center",
              }}
            >
              <View
                style={{
                  width: 50,
                  height: 50,
                  borderRadius: 999,
                  backgroundColor: st.color || accent,
                  justifyContent: "center",
                  alignItems: "center",
                  overflow: "hidden",
                }}
              >
                {thumbSrc ? (
                  <Image source={thumbSrc} cachePolicy="memory-disk" contentFit="cover" style={{ width: 50, height: 50 }} />
): (
                  <Text style={{ color: "#FFFFFF", fontSize: 10, fontWeight: "800" }} numberOfLines={1}>
                    {(st.badge || st.label).slice(0, 5)}
                  </Text>
)}
              </View>
            </View>
            <Text style={{ fontSize: 11, fontWeight: "600", color: tokens.text }} numberOfLines={1}>
              {st.label}
            </Text>
          </Pressable>
);
        })}
      </ScrollView>

      <Modal visible={current !== null} animationType="fade" transparent onRequestClose={() => setOpenIdx(null)}>
        {current && (
          <View style={{ flex: 1, backgroundColor: current.color || accent, padding: 24, justifyContent: "space-between", position: "relative" }}>
            {currentImg ? (
              <Image source={currentImg} cachePolicy="memory-disk" contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0, opacity: 0.34 }} />
): null}
            <View style={{ gap: 12, paddingTop: 28 }}>
              <View style={{ flexDirection: "row", gap: 6 }}>
                {stories.map((_, i) => (
                  <View
                    key={i}
                    style={{
                      flex: 1,
                      height: 3,
                      borderRadius: 999,
                      backgroundColor: openIdx !== null && i <= openIdx ? "#FFFFFF": "rgba(255,255,255,0.3)",
                    }}
                  />
))}
              </View>
              <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
                <Text style={{ color: "#FFFFFF", fontSize: 13, fontWeight: "800" }}>{current.badge || current.label}</Text>
                <Pressable onPress={() => setOpenIdx(null)} style={{ paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999, backgroundColor: "rgba(0,0,0,0.28)" }}>
                  <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12 }}>Close</Text>
                </Pressable>
              </View>
            </View>

            <View style={{ gap: 10 }}>
              <Text style={{ color: "#FFFFFF", fontSize: 28, fontWeight: "800" }}>{current.headline || current.label}</Text>
              {current.subtitle ? <Text style={{ color: "rgba(255,255,255,0.9)", fontSize: 15, lineHeight: 22 }}>{current.subtitle}</Text>: null}
            </View>

            <View style={{ gap: 12, paddingBottom: 18 }}>
              <Pressable
                onPress={() => {
                  const tgt = current.target || "shop";
                  setOpenIdx(null);
                  router.push(resolveTabRoute(tgt) as never);
                }}
                style={{ backgroundColor: "#FFFFFF", paddingVertical: 14, borderRadius: 14, borderCurve: "continuous", alignItems: "center" }}
              >
                <Text style={{ color: "#111318", fontWeight: "800", fontSize: 15 }}>{current.cta_label || "Shop Now"}</Text>
              </Pressable>
              <View style={{ flexDirection: "row", justifyContent: "space-between" }}>
                <Pressable onPress={() => setOpenIdx((i) => (i !== null && i > 0 ? i - 1: 0))}>
                  <Text style={{ color: "rgba(255,255,255,0.85)", fontWeight: "600" }}>Previous</Text>
                </Pressable>
                <Pressable
                  onPress={() =>
                    setOpenIdx((i) => (i !== null && i + 1 < stories.length ? i + 1: null))
                  }
                >
                  <Text style={{ color: "#FFFFFF", fontWeight: "700" }}>
                    {openIdx !== null && openIdx + 1 < stories.length ? "Next": "Done"}
                  </Text>
                </Pressable>
              </View>
            </View>
          </View>
)}
      </Modal>
    </View>
);
}

`
