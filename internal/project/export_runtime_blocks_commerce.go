package project

const blockRendererTmplCommerce = `function CartSummaryBlock({
  block,
  accent,
  hideCheckoutCta = false,
}: {
  block: ScreenBlock;
  accent: string;
  hideCheckoutCta?: boolean;
}) {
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
  const [couponError, setCouponError] = useState(false);
  const [orderNotes, setOrderNotes] = useState("");
  const orderNotesEnabled = Boolean(block.props?.order_notes_enabled);
  const promoPlaceholder =
    typeof block.props?.promo_placeholder === "string" && block.props.promo_placeholder.trim()
      ? "Enter coupon (e.g. " + block.props.promo_placeholder.trim().toUpperCase() + ")"
      : "Enter coupon code";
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
    const clean = couponCode.trim();
    if (!clean) {
      setCouponError(true);
      setCouponFeedback("Enter a promo code first.");
      return;
    }
    setCouponFeedback("");
    setCouponError(false);
    try {
      await applyCoupon(clean);
      setCouponCode("");
      setCouponError(false);
      setCouponFeedback("Coupon applied.");
    } catch (err) {
      setCouponError(true);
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
        <View style={{ backgroundColor: tokens.isDark ? "rgba(248,113,113,0.12)" : "rgba(220,38,38,0.1)", borderWidth: 1, borderColor: tokens.errorText, borderRadius: 12, padding: 12, gap: 4 }}>
          {cartError !== "" && <Text style={{ color: tokens.errorText, fontSize: 12.5, fontWeight: "600" }}>{cartError}</Text>}
          {(cart.errors || []).map((e, idx) => (
            <Text key={idx} style={{ color: tokens.errorText, fontSize: 12.5 }}>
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
                <Pressable
                  accessibilityRole="button"
                  accessibilityLabel={"Remove " + item.name}
                  hitSlop={8}
                  onPress={() => void handleRemoveItem(item.key)}
                  style={{ flexDirection: "row", alignItems: "center", gap: 4, paddingVertical: 4, paddingHorizontal: 6 }}
                >
                  <Feather name="trash-2" size={14} color={tokens.errorText} />
                  <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.errorText }}>Remove</Text>
                </Pressable>
              </View>
            </View>
          </View>
);
      })}

      {orderNotesEnabled && (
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
          <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>Kitchen / Order Notes</Text>
          <TextInput
            value={orderNotes}
            onChangeText={setOrderNotes}
            placeholder="Allergies, spice level, or preparation instructions..."
            placeholderTextColor={tokens.muted}
            multiline
            numberOfLines={2}
            style={{
              color: tokens.text,
              borderWidth: 1,
              borderColor: borderCol,
              borderRadius: 10,
              paddingHorizontal: 12,
              paddingVertical: 8,
              fontSize: 13,
              minHeight: 54,
              textAlignVertical: "top",
            }}
          />
        </View>
      )}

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
            onChangeText={(txt) => {
              setCouponCode(txt);
              if (couponFeedback) setCouponFeedback("");
            }}
            placeholder={promoPlaceholder}
            placeholderTextColor={tokens.muted}
            autoCapitalize="characters"
            style={{
              flex: 1,
              color: tokens.text,
              borderWidth: 1,
              borderColor: couponError ? tokens.errorText : borderCol,
              borderRadius: 10,
              paddingHorizontal: 12,
              paddingVertical: 8,
              fontSize: 13,
            }}
          />
          <Pressable
            disabled={cartBusy}
            onPress={() => void handleApplyCoupon()}
            style={{ backgroundColor: accent, opacity: cartBusy ? 0.45 : 1, borderRadius: 10, paddingHorizontal: 16, justifyContent: "center" }}
          >
            <Text style={{ color: pickContrastInk(accent), fontWeight: "700", fontSize: 12.5 }}>Apply</Text>
          </Pressable>
        </View>
        {couponFeedback !== "" && (
          <Text style={{ fontSize: 12, fontWeight: "600", color: couponError ? tokens.errorText : "#059669" }}>
            {couponFeedback}
          </Text>
        )}
        {cart.coupons.length > 0 && (
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
            {cart.coupons.map((c) => (
              <Pressable
                key={c.code}
                accessibilityRole="button"
                accessibilityLabel={"Remove coupon " + c.code}
                onPress={() => void removeCoupon(c.code)}
                style={{
                  flexDirection: "row",
                  alignItems: "center",
                  gap: 6,
                  paddingHorizontal: 10,
                  paddingVertical: 6,
                  borderRadius: 999,
                  backgroundColor: "rgba(5,150,105,0.14)",
                  borderWidth: 1,
                  borderColor: "rgba(5,150,105,0.35)",
                }}
              >
                <Feather name="check" size={12} color="#059669" />
                <Text style={{ fontSize: 12, fontWeight: "700", color: "#059669" }}>{c.code.toUpperCase()}</Text>
                <Feather name="x" size={13} color="#059669" />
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

        {!hideCheckoutCta && (
          <Pressable
            disabled={cartBusy}
            onPress={() => void handleProceedCheckout()}
            style={{
              marginTop: 10,
              backgroundColor: accent,
              opacity: cartBusy ? 0.5 : 1,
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
        )}
        <Pressable onPress={() => void refreshCart()} style={{ alignItems: "center", paddingTop: 4 }}>
          <Text style={{ fontSize: 12, color: tokens.muted }}>Refresh Cart</Text>
        </Pressable>
      </View>
    </View>
);
}

function ProfileHubBlock({
  block,
  accent,
  hasLegalLinksBlock = false,
}: {
  block: ScreenBlock;
  accent: string;
  hasLegalLinksBlock?: boolean;
}) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { user, profile, isLoggedIn, logout, wishlist } = useStore();
  const { gdprEnabled, ccpaEnabled, consent, openConsentPreferences, setCcpaDoNotSell } = useCompliance();
  const [biometricOn, setBiometricOn] = useState(
    Boolean(block.props?.enable_biometric ?? (schema as { publish?: { enable_biometric?: boolean } }).publish?.enable_biometric)
  );
  const [alertsOn, setAlertsOn] = useState(true);
  const [latestOrder, setLatestOrder] = useState<OrderSummary | null>(null);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    void AsyncStorage.getItem("sleek_biometric_pref_v1").then((val) => {
      if (!active) return;
      if (val === "1") setBiometricOn(true);
      else if (val === "0") setBiometricOn(false);
    }).catch(() => {});
    return () => {
      active = false;
    };
  }, []);

  const starterKit = String((schema as { starter_kit?: string }).starter_kit || "");
  const isCommerceKit = useMemo(() => {
    const screens = (schema.screens || []) as Array<{ id?: string; blocks?: Array<{ type?: string }> }>;
    return (
      ["modern-shop", "boutique-fashion", "grocery-quick-add", "restaurant-cafe", "electronics-megastore"].includes(starterKit) ||
      screens.some((s) => s.id === "cart" || (s.blocks || []).some((b) => b.type === "cart_summary"))
    );
  }, [starterKit]);
  const isBookingOrServiceKit = useMemo(() => {
    return (
      !isCommerceKit &&
      [
        "fitness-gym-club",
        "salon-spa-booking",
        "business-services",
        "local-services-marketplace",
        "auto-motors",
        "events-tickets",
        "travel-hotel-guide",
        "directory-listings",
      ].includes(starterKit)
    );
  }, [isCommerceKit, starterKit]);

  useEffect(() => {
    let active = true;
    if (!isCommerceKit || !isLoggedIn || isOfflineSource()) {
      setLatestOrder(null);
      return;
    }
    void fetchAccountOrders(1, "any", 1)
      .then((res) => {
        if (active && res.items.length > 0) setLatestOrder(res.items[0]);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [isCommerceKit, isLoggedIn]);

  const toggleBiometric = (next: boolean) => {
    triggerImpact();
    setBiometricOn(next);
    void AsyncStorage.setItem("sleek_biometric_pref_v1", next ? "1" : "0").catch(() => {});
  };

  const displayName = (isLoggedIn && (profile?.display_name || user?.display_name)) || "Guest Member";
  const initials = displayName
    .trim()
    .split(/\s+/)
    .map((w) => w[0] || "")
    .join("")
    .slice(0, 2)
    .toUpperCase() || "ME";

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

  const allLegalRows: Array<{ label: string; route: string; icon: React.ComponentProps<typeof Feather>["name"]; enabled: boolean }> = [
    { label: legalCfg?.privacy?.title || "Privacy Policy", route: "/legal/privacy", icon: "lock", enabled: true },
    { label: legalCfg?.terms?.title || "Terms of Service", route: "/legal/terms", icon: "file-text", enabled: legalCfg?.terms?.enabled !== false },
    { label: legalCfg?.refunds?.title || "Refund & Return Policy", route: "/legal/refunds", icon: "rotate-ccw", enabled: legalCfg?.refunds?.enabled !== false },
    { label: legalCfg?.shipping?.title || "Shipping Policy", route: "/legal/shipping", icon: "truck", enabled: Boolean(legalCfg?.shipping?.enabled) },
    { label: legalCfg?.accessibility?.title || "Accessibility Statement", route: "/legal/accessibility", icon: "shield", enabled: legalCfg?.accessibility?.enabled !== false },
    { label: legalCfg?.imprint?.title || "Business Imprint", route: "/legal/imprint", icon: "info", enabled: Boolean(legalCfg?.imprint?.enabled) },
  ];
  const legalRows = allLegalRows.filter((r) => r.enabled);

  const quickTiles: Array<{
    key: string;
    label: string;
    sub: string;
    icon: React.ComponentProps<typeof Feather>["name"];
    onPress: () => void;
  }> = isCommerceKit
    ? [
        { key: "orders", label: "Orders", sub: isLoggedIn ? "Track & history" : "Sign in", icon: "package", onPress: () => router.push((isLoggedIn ? "/account/orders" : "/account/login") as never) },
        { key: "wishlist", label: "Wishlist", sub: wishlist.length + " saved", icon: "heart", onPress: () => router.push("/account/wishlist" as never) },
        { key: "addresses", label: "Addresses", sub: isLoggedIn ? "Saved book" : "Sign in", icon: "map-pin", onPress: () => router.push((isLoggedIn ? "/account/addresses" : "/account/login") as never) },
        { key: "downloads", label: "Downloads", sub: isLoggedIn ? "Digital files" : "Sign in", icon: "download", onPress: () => router.push((isLoggedIn ? "/account/downloads" : "/account/login") as never) },
      ]
    : isBookingOrServiceKit
      ? [
          { key: "bookings", label: "My Bookings", sub: "Upcoming slots", icon: "calendar", onPress: () => router.push((isLoggedIn ? "/account/orders" : "/account/login") as never) },
          { key: "checkins", label: "Check-Ins", sub: "Active streak", icon: "check-circle", onPress: () => router.push("/account/wishlist" as never) },
          { key: "passes", label: "Passes", sub: "Member card", icon: "award", onPress: () => router.push((isLoggedIn ? "/account/orders" : "/account/login") as never) },
          { key: "support", label: "Support", sub: "Help center", icon: "life-buoy", onPress: () => router.push("/legal" as never) },
        ]
      : [
          { key: "saved", label: "Saved", sub: wishlist.length + " items", icon: "bookmark", onPress: () => router.push("/account/wishlist" as never) },
          { key: "alerts", label: "Alerts", sub: alertsOn ? "Active" : "Paused", icon: "bell", onPress: () => setAlertsOn((v) => !v) },
          { key: "offline", label: starterKit === "podcast-audio" ? "Audio Queue" : "Offline", sub: starterKit === "podcast-audio" ? "Ready" : "Reading list", icon: starterKit === "podcast-audio" ? "headphones" : "book-open", onPress: () => router.push("/account/wishlist" as never) },
          { key: "support", label: "Support", sub: "Help center", icon: "life-buoy", onPress: () => router.push("/legal" as never) },
        ];

  const accentHex6 = normalizeHex6(accent, tokens.accent);

  return (
    <View style={{ gap: 12 }}>
      {/* Avatar + Member Identity Card */}
      <View
        style={{
          backgroundColor: tokens.card,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: borderCol,
          padding: 15,
          gap: 12,
        }}
      >
        <View style={{ flexDirection: "row", alignItems: "center", gap: 12 }}>
          <View
            style={{
              width: 48,
              height: 48,
              borderRadius: 24,
              backgroundColor: accent,
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            {isLoggedIn ? (
              <Text style={{ color: pickContrastInk(accent), fontSize: 17, fontWeight: "800" }}>{initials}</Text>
            ) : (
              <Feather name="user" size={22} color={pickContrastInk(accent)} />
            )}
          </View>
          <View style={{ flex: 1, gap: 2 }}>
            <Text style={{ fontSize: 16.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }} numberOfLines={1}>
              {isLoggedIn ? displayName : (block.title || "Customer Account")}
            </Text>
            <Text style={{ fontSize: 12.5, color: tokens.muted }} numberOfLines={1}>
              {isLoggedIn && profile?.email
                ? profile.email
                : isLoggedIn
                  ? "Signed in member"
                  : "Sign in to sync orders, addresses & saved items"}
            </Text>
          </View>
        </View>
        {!isLoggedIn && (
          <View style={{ flexDirection: "row", gap: 10 }}>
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
        )}
      </View>

      {/* 2x2 Icon Quick Tiles */}
      <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 10 }}>
        {quickTiles.map((tile) => (
          <Pressable
            key={tile.key}
            accessibilityRole="button"
            accessibilityLabel={tile.label}
            onPress={() => {
              triggerImpact();
              tile.onPress();
            }}
            style={({ pressed }) => ({
              width: "48%%",
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 12,
              flexDirection: "row",
              alignItems: "center",
              gap: 10,
              opacity: pressed ? 0.88 : 1,
            })}
          >
            <View
              style={{
                width: 36,
                height: 36,
                borderRadius: 10,
                backgroundColor: accentHex6 + "1A",
                alignItems: "center",
                justifyContent: "center",
              }}
            >
              <Feather name={tile.icon} size={17} color={accent} />
            </View>
            <View style={{ flex: 1 }}>
              <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={1}>{tile.label}</Text>
              <Text style={{ fontSize: 11, color: tokens.muted }} numberOfLines={1}>{tile.sub}</Text>
            </View>
          </Pressable>
        ))}
      </View>

      {/* Live Buy Again Card from Latest Order */}
      {isCommerceKit && latestOrder && (
        <View
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 13,
            flexDirection: "row",
            alignItems: "center",
            justifyContent: "space-between",
            gap: 10,
          }}
        >
          <View style={{ flex: 1, gap: 2 }}>
            <Text style={{ fontSize: 11, fontWeight: "700", color: tokens.muted }}>
              Recent Order #{latestOrder.order_number} · {latestOrder.status_label}
            </Text>
            <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={1}>
              {latestOrder.first_item_name || latestOrder.item_count + " item(s)"}
            </Text>
          </View>
          <Pressable
            accessibilityRole="button"
            onPress={() => router.push(("/account/order/" + latestOrder.id) as never)}
            style={{
              backgroundColor: accent,
              paddingHorizontal: 13,
              paddingVertical: 8,
              borderRadius: 999,
              flexDirection: "row",
              alignItems: "center",
              gap: 5,
            }}
          >
            <Feather name="rotate-ccw" size={12} color={pickContrastInk(accent)} />
            <Text style={{ color: pickContrastInk(accent), fontSize: 12, fontWeight: "700" }}>Buy Again</Text>
          </Pressable>
        </View>
      )}

      {/* Grouped Settings Card (Notifications, Biometric Lock, Legal & Privacy, Sign Out) */}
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
        <View
          style={{
            minHeight: 50,
            paddingHorizontal: 14,
            paddingVertical: 10,
            flexDirection: "row",
            alignItems: "center",
            justifyContent: "space-between",
            gap: 10,
          }}
        >
          <View style={{ flexDirection: "row", alignItems: "center", gap: 10, flex: 1 }}>
            <Feather name="bell" size={16} color={accent} />
            <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }}>Notifications &amp; Alerts</Text>
          </View>
          <Switch
            accessibilityLabel="Notifications and alerts"
            value={alertsOn}
            onValueChange={setAlertsOn}
            trackColor={{ false: "rgba(148,163,184,0.4)", true: accent }}
            thumbColor="#FFFFFF"
          />
        </View>

        <View
          style={{
            minHeight: 50,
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
          <View style={{ flexDirection: "row", alignItems: "center", gap: 10, flex: 1 }}>
            <Feather name="shield" size={16} color={accent} />
            <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }}>Biometric App Lock</Text>
          </View>
          <Switch
            accessibilityLabel="Biometric App Lock"
            value={biometricOn}
            onValueChange={toggleBiometric}
            trackColor={{ false: "rgba(148,163,184,0.4)", true: accent }}
            thumbColor="#FFFFFF"
          />
        </View>

        <Pressable
          accessibilityRole="button"
          onPress={() => router.push("/legal" as never)}
          style={{
            minHeight: 48,
            paddingHorizontal: 14,
            paddingVertical: 10,
            borderTopWidth: 1,
            borderTopColor: borderCol,
            flexDirection: "row",
            alignItems: "center",
            justifyContent: "space-between",
          }}
        >
          <View style={{ flexDirection: "row", alignItems: "center", gap: 10 }}>
            <Feather name="file-text" size={16} color={accent} />
            <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }}>Legal &amp; Privacy</Text>
          </View>
          <Feather name="chevron-right" size={16} color={tokens.muted} />
        </Pressable>

        {isLoggedIn && (
          <Pressable
            accessibilityRole="button"
            onPress={() => void logout()}
            style={{
              minHeight: 48,
              paddingHorizontal: 14,
              paddingVertical: 10,
              borderTopWidth: 1,
              borderTopColor: borderCol,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "space-between",
            }}
          >
            <View style={{ flexDirection: "row", alignItems: "center", gap: 10 }}>
              <Feather name="log-out" size={16} color={tokens.muted} />
              <Text style={{ fontSize: 14, fontWeight: "600", color: tokens.text }}>Sign Out</Text>
            </View>
            <Feather name="chevron-right" size={16} color={tokens.muted} />
          </Pressable>
        )}

        {isLoggedIn && !hasLegalLinksBlock && block.props?.show_delete_account !== false && (
          <Pressable
            accessibilityRole="button"
            onPress={() => router.push("/delete-account" as never)}
            style={{
              minHeight: 48,
              paddingHorizontal: 14,
              paddingVertical: 10,
              borderTopWidth: 1,
              borderTopColor: borderCol,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "space-between",
            }}
          >
            <View style={{ flexDirection: "row", alignItems: "center", gap: 10 }}>
              <Feather name="trash-2" size={16} color={tokens.errorText} />
              <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.errorText }}>Delete Account</Text>
            </View>
            <Feather name="chevron-right" size={16} color={tokens.errorText} />
          </Pressable>
        )}
      </View>

      {/* Embedded Legal & Privacy section ONLY when screen does not already include a separate legal_links block */}
      {!hasLegalLinksBlock && (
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
              <View style={{ flexDirection: "row", alignItems: "center", gap: 10 }}>
                <Feather name={row.icon} size={15} color={accent} />
                <Text allowFontScaling style={{ fontSize: 14, fontWeight: "600", color: tokens.text }}>{row.label}</Text>
              </View>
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
  const [copied, setCopied] = useState(false);
  const copyTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => {
    return () => {
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
    };
  }, []);
  if (dismissed) return null;
  const msg = typeof block.props?.message === "string" ? block.props.message: block.title || "Free shipping over $75";
  const code = typeof block.props?.code === "string" ? block.props.code.trim(): "";
  const dismissible = block.props?.dismissible !== false;
  const ink = pickContrastInk(accent);
  const pillBg = ink === "#FFFFFF" ? "rgba(255,255,255,0.22)" : "rgba(15,23,42,0.12)";

  const handleCopyPromo = async () => {
    if (!code) return;
    triggerImpact();
    const ok = await copyToClipboard(code);
    if (ok) {
      setCopied(true);
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
      copyTimerRef.current = setTimeout(() => {
        copyTimerRef.current = null;
        setCopied(false);
      }, 1800);
    }
  };

  return (
    <Pressable
      onPress={code ? () => void handleCopyPromo() : onPress}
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
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={"Copy promo code " + code}
          onPress={() => void handleCopyPromo()}
          style={{
            backgroundColor: copied ? "#059669" : pillBg,
            paddingHorizontal: 9,
            paddingVertical: 4,
            borderRadius: 999,
            flexDirection: "row",
            alignItems: "center",
            gap: 4,
          }}
        >
          {copied && <Feather name="check" size={11} color="#FFFFFF" />}
          <Text style={{ color: copied ? "#FFFFFF" : ink, fontSize: 11, fontWeight: "800" }}>
            {copied ? "Copied" : code}
          </Text>
        </Pressable>
      )}
      {dismissible && (
        <Pressable accessibilityRole="button" accessibilityLabel="Dismiss announcement" onPress={() => setDismissed(true)} hitSlop={8}>
          <Feather name="x" size={14} color={ink} />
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
          <UnifiedProductCard
            key={p.id}
            item={p}
            accent={accent}
            imageHeight={112}
            recyclingPrefix="car"
            cardStyle={{ width: 156 }}
          />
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
  cta_target?: string;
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

            <View style={{ flex: 1, flexDirection: "row", alignItems: "center" }}>
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Previous story"
                onPress={() => setOpenIdx((i) => (i !== null && i > 0 ? i - 1 : 0))}
                style={{ flex: 1, height: "100%%", justifyContent: "center" }}
              />
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Next story"
                onPress={() => setOpenIdx((i) => (i !== null && i + 1 < stories.length ? i + 1 : null))}
                style={{ flex: 1, height: "100%%", justifyContent: "center" }}
              />
              <View pointerEvents="none" style={{ position: "absolute", left: 0, right: 0, gap: 10 }}>
                <Text style={{ color: "#FFFFFF", fontSize: 28, fontWeight: "800" }}>{current.headline || current.label}</Text>
                {current.subtitle ? <Text style={{ color: "rgba(255,255,255,0.9)", fontSize: 15, lineHeight: 22 }}>{current.subtitle}</Text> : null}
              </View>
            </View>

            <View style={{ gap: 12, paddingBottom: 18 }}>
              <Pressable
                onPress={() => {
                  const tgt = current.cta_target || current.target || "shop";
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
