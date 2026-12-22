package project

const blockRendererTmplBusiness = `function PricingTiersBlock({
  block,
  accent,
  onAction,
}: {
  block: ScreenBlock;
  accent: string;
  onAction: () => void;
}) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
  const tiers = Array.isArray(block.props?.tiers)
    ? (block.props.tiers as Array<{
        name?: string;
        price?: string;
        cycle?: string;
        badge?: string;
        featured?: boolean;
        features?: string[];
        cta_label?: string;
      }>)
    : [];

  return (
    <View style={{ gap: 10 }}>
      <View style={{ gap: 2 }}>
        <Text allowFontScaling style={{ fontSize: 16 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
          {block.title || "Plans & Pricing"}
        </Text>
        {subtitle !== "" && (
          <Text allowFontScaling style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, textAlign: ov.textAlign }}>{subtitle}</Text>
        )}
      </View>
      <View style={{ gap: 10 }}>
        {tiers.map((tier, idx) => {
          const isFeatured = Boolean(tier.featured);
          const features = Array.isArray(tier.features) ? tier.features : [];
          return (
            <View
              key={idx}
              style={[
                getPresetCardStyle(block.style_preset, tokens, isFeatured ? accent : borderCol, ov.cardStyle),
                {
                  borderWidth: isFeatured ? 2 : 1,
                  borderColor: isFeatured ? accent : borderCol,
                  gap: 10,
                },
              ]}
            >
              <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                <Text allowFontScaling style={{ fontSize: 15.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
                  {tier.name || "Plan"}
                </Text>
                {tier.badge ? (
                  <View
                    style={{
                      backgroundColor: isFeatured ? accent : tokens.bg,
                      borderWidth: isFeatured ? 0 : 1,
                      borderColor: borderCol,
                      paddingHorizontal: 9,
                      paddingVertical: 3,
                      borderRadius: 999,
                    }}
                  >
                    <Text
                      allowFontScaling
                      style={{
                        fontSize: 10,
                        fontWeight: "800",
                        color: isFeatured ? pickContrastInk(accent) : accent,
                        letterSpacing: 0.4,
                      }}
                    >
                      {tier.badge}
                    </Text>
                  </View>
                ) : null}
              </View>
              <View style={{ flexDirection: "row", alignItems: "baseline", gap: 4 }}>
                <Text
                  allowFontScaling
                  style={{ fontSize: 24, fontWeight: "800", color: tokens.text, fontVariant: ["tabular-nums"] }}
                >
                  {tier.price || "$0"}
                </Text>
                {tier.cycle ? (
                  <Text allowFontScaling style={{ fontSize: 12.5, color: tokens.muted }}>{tier.cycle}</Text>
                ) : null}
              </View>
              {features.length > 0 && (
                <View style={{ gap: 5 }}>
                  {features.map((feat, fIdx) => (
                    <View key={fIdx} style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                      <Feather name="check" size={14} color={accent} />
                      <Text allowFontScaling style={{ flex: 1, fontSize: 13, color: tokens.text, lineHeight: 18 }}>
                        {feat}
                      </Text>
                    </View>
                  ))}
                </View>
              )}
              <Pressable
                accessibilityRole="button"
                accessibilityLabel={tier.cta_label || ("Select " + (tier.name || "Plan"))}
                onPress={() => {
                  triggerImpact();
                  onAction();
                }}
                style={({ pressed }) => ({ opacity: pressed ? 0.9 : 1, marginTop: 2 })}
              >
                {isFeatured ? (
                  <AccentSurface
                    accentOverride={block.accent || undefined}
                    style={{
                      minHeight: 44,
                      borderRadius: Math.max(8, tokens.radius - 2),
                      alignItems: "center",
                      justifyContent: "center",
                      paddingHorizontal: 14,
                    }}
                  >
                    <Text
                      allowFontScaling
                      style={{
                        fontSize: 13.5,
                        fontWeight: "700",
                        color: block.accent ? pickContrastInk(block.accent) : tokens.accentInk,
                      }}
                    >
                      {tier.cta_label || "Select Plan"}
                    </Text>
                  </AccentSurface>
                ) : (
                  <View
                    style={{
                      minHeight: 44,
                      borderRadius: Math.max(8, tokens.radius - 2),
                      borderWidth: 1,
                      borderColor: accent,
                      alignItems: "center",
                      justifyContent: "center",
                      paddingHorizontal: 14,
                    }}
                  >
                    <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: accent }}>
                      {tier.cta_label || "Select Plan"}
                    </Text>
                  </View>
                )}
              </Pressable>
            </View>
          );
        })}
      </View>
    </View>
  );
}

function BookingSlotsBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const dates = Array.isArray(block.props?.dates) && (block.props?.dates as string[]).length > 0
    ? (block.props.dates as string[])
    : ["Today", "Tomorrow", "Thu", "Fri", "Sat"];
  const slots = Array.isArray(block.props?.slots) && (block.props?.slots as string[]).length > 0
    ? (block.props.slots as string[])
    : ["9:30 AM", "11:00 AM", "1:30 PM", "3:00 PM", "4:30 PM"];
  const [selectedDate, setSelectedDate] = useState(dates[0]);
  const [selectedSlot, setSelectedSlot] = useState(slots[0]);
  const [guestName, setGuestName] = useState("");
  const [guestEmail, setGuestEmail] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [statusMsg, setStatusMsg] = useState("");
  const [statusError, setStatusError] = useState("");

  const bookingUrl = typeof block.props?.booking_url === "string" ? block.props.booking_url.trim() : "";
  const hasValidBookingUrl = /^https?:\/\//i.test(bookingUrl);
  const serviceLabel = typeof block.props?.service_label === "string" ? block.props.service_label.trim() : "";
  const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
  const buttonLabel = typeof block.props?.button_label === "string" ? block.props.button_label : "Confirm Reservation";

  const handleConfirm = async () => {
    triggerImpact();
    setStatusMsg("");
    setStatusError("");
    if (hasValidBookingUrl) {
      await WebBrowser.openBrowserAsync(bookingUrl).catch(() => {});
      return;
    }
    if (isOfflineSource()) {
      setStatusMsg("Reserved " + selectedDate + " at " + selectedSlot + " (offline preview).");
      return;
    }
    const cleanName = guestName.trim();
    const cleanEmail = guestEmail.trim();
    if (!cleanName || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(cleanEmail)) {
      setStatusError("Please enter your name and a valid email address so we can confirm your booking.");
      return;
    }
    setSubmitting(true);
    try {
      await submitContactInquiry({
        name: cleanName,
        email: cleanEmail,
        message: "Booking request: " + (serviceLabel || block.title) + " on " + selectedDate + " at " + selectedSlot,
      });
      setStatusMsg("Confirmed request for " + selectedDate + " at " + selectedSlot + ".");
      setGuestName("");
      setGuestEmail("");
    } catch (err) {
      setStatusError(err instanceof Error ? err.message : "Could not send booking request. Please check your connection and try again.");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 12 }]}>
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
        <View style={{ flex: 1, gap: 2 }}>
          <Text allowFontScaling style={{ fontSize: 16 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
            {block.title || "Book an Appointment"}
          </Text>
          {subtitle !== "" && (
            <Text allowFontScaling style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, textAlign: ov.textAlign }}>{subtitle}</Text>
          )}
        </View>
        {serviceLabel !== "" && (
          <View style={{ backgroundColor: tokens.bg, borderWidth: 1, borderColor: borderCol, paddingHorizontal: 9, paddingVertical: 4, borderRadius: 999 }}>
            <Text allowFontScaling style={{ fontSize: 10.5, fontWeight: "700", color: accent }}>{serviceLabel}</Text>
          </View>
        )}
      </View>

      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
        {dates.map((d) => {
          const active = d === selectedDate;
          return (
            <Pressable
              key={d}
              accessibilityRole="button"
              accessibilityLabel={"Select date " + d}
              onPress={() => {
                setSelectedDate(d);
                setStatusMsg("");
                setStatusError("");
              }}
              style={{
                minHeight: 44,
                paddingHorizontal: 14,
                borderRadius: 999,
                justifyContent: "center",
                backgroundColor: active ? accent : tokens.bg,
                borderWidth: 1,
                borderColor: active ? accent : borderCol,
              }}
            >
              <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "700", color: active ? pickContrastInk(accent) : tokens.text }}>
                {d}
              </Text>
            </Pressable>
          );
        })}
      </ScrollView>

      <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
        {slots.map((slot) => {
          const active = slot === selectedSlot;
          return (
            <Pressable
              key={slot}
              accessibilityRole="button"
              accessibilityLabel={"Select time " + slot}
              onPress={() => {
                setSelectedSlot(slot);
                setStatusMsg("");
                setStatusError("");
              }}
              style={{
                minHeight: 44,
                paddingHorizontal: 12,
                borderRadius: 10,
                justifyContent: "center",
                backgroundColor: active ? accent : tokens.bg,
                borderWidth: 1,
                borderColor: active ? accent : borderCol,
              }}
            >
              <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "700", color: active ? pickContrastInk(accent) : tokens.text, fontVariant: ["tabular-nums"] }}>
                {slot}
              </Text>
            </Pressable>
          );
        })}
      </View>

      {!hasValidBookingUrl && (
        <View style={{ flexDirection: "row", gap: 8 }}>
          <TextInput
            value={guestName}
            onChangeText={setGuestName}
            placeholder="Your name"
            placeholderTextColor={tokens.muted}
            style={{
              flex: 1,
              minHeight: 44,
              backgroundColor: tokens.bg,
              color: tokens.text,
              borderWidth: 1,
              borderColor: borderCol,
              borderRadius: 10,
              paddingHorizontal: 12,
              fontSize: 13,
            }}
          />
          <TextInput
            value={guestEmail}
            onChangeText={setGuestEmail}
            placeholder="Email"
            keyboardType="email-address"
            autoCapitalize="none"
            placeholderTextColor={tokens.muted}
            style={{
              flex: 1,
              minHeight: 44,
              backgroundColor: tokens.bg,
              color: tokens.text,
              borderWidth: 1,
              borderColor: borderCol,
              borderRadius: 10,
              paddingHorizontal: 12,
              fontSize: 13,
            }}
          />
        </View>
      )}

      <Pressable
        accessibilityRole="button"
        accessibilityLabel={buttonLabel}
        disabled={submitting}
        onPress={() => void handleConfirm()}
        style={({ pressed }) => ({ opacity: pressed || submitting ? 0.85 : 1 })}
      >
        <AccentSurface
          accentOverride={block.accent || undefined}
          style={{
            minHeight: 46,
            borderRadius: Math.max(8, tokens.radius - 2),
            alignItems: "center",
            justifyContent: "center",
            paddingHorizontal: 16,
          }}
        >
          <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: block.accent ? pickContrastInk(block.accent) : tokens.accentInk }}>
            {submitting ? "Confirming..." : buttonLabel + " · " + selectedDate + " " + selectedSlot}
          </Text>
        </AccentSurface>
      </Pressable>

      {statusError !== "" && (
        <Text allowFontScaling accessibilityRole="alert" style={{ fontSize: 12.5, fontWeight: "600", color: "#DC2626" }}>
          {statusError}
        </Text>
      )}
      {statusMsg !== "" && (
        <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "600", color: accent }}>{statusMsg}</Text>
      )}
    </View>
  );
}

function TeamGridBlock({
  block,
  accent,
  onAction,
}: {
  block: ScreenBlock;
  accent: string;
  onAction: () => void;
}) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const layout = block.props?.layout === "scroll" ? "scroll" : "grid";
  const members = Array.isArray(block.props?.members)
    ? (block.props.members as Array<{
        name?: string;
        role?: string;
        meta?: string;
        photo?: string;
        image_url?: string;
        initials?: string;
      }>)
    : [];

  const renderCard = (m: {
    name?: string;
    role?: string;
    meta?: string;
    photo?: string;
    image_url?: string;
    initials?: string;
  }, idx: number) => {
    const src = m.image_url || m.photo ? resolveBlockImageSource(m.image_url, m.photo) : null;
    const labelName = m.name || "Specialist";
    const init = m.initials || labelName.split(/\s+/).map((w) => w[0] || "").join("").slice(0, 2).toUpperCase();
    return (
      <Pressable
        key={idx}
        accessibilityRole="button"
        accessibilityLabel={labelName + (m.role ? ", " + m.role : "")}
        onPress={() => {
          triggerImpact();
          onAction();
        }}
        style={[
          getPresetCardStyle(block.style_preset, tokens, borderCol),
          {
            width: layout === "scroll" ? 168 : "48%%",
            gap: 8,
            alignItems: "center",
          },
        ]}
      >
        {src ? (
          <Image source={src} cachePolicy="memory-disk" contentFit="cover" style={{ width: 56, height: 56, borderRadius: 28 }} />
        ) : (
          <View
            style={{
              width: 52,
              height: 52,
              borderRadius: 26,
              backgroundColor: accent,
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: pickContrastInk(accent) }}>{init}</Text>
          </View>
        )}
        <View style={{ alignItems: "center", gap: 2 }}>
          <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text, textAlign: "center" }} numberOfLines={1}>
            {labelName}
          </Text>
          {m.role ? (
            <Text allowFontScaling style={{ fontSize: 11.5, color: tokens.muted, textAlign: "center" }} numberOfLines={1}>
              {m.role}
            </Text>
          ) : null}
          {m.meta ? (
            <Text allowFontScaling style={{ fontSize: 11, fontWeight: "700", color: accent, textAlign: "center", marginTop: 2 }} numberOfLines={1}>
              {m.meta}
            </Text>
          ) : null}
        </View>
      </Pressable>
    );
  };

  return (
    <View style={{ gap: 10 }}>
      <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
        {block.title || "Meet the Team"}
      </Text>
      {layout === "scroll" ? (
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
          {members.map(renderCard)}
        </ScrollView>
      ) : (
        <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 10 }}>
          {members.map(renderCard)}
        </View>
      )}
    </View>
  );
}

function LocationHoursBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const address = typeof block.props?.address === "string" ? block.props.address : "";
  const phone = typeof block.props?.phone === "string" ? block.props.phone.trim() : "";
  const mapQuery = typeof block.props?.map_query === "string" && block.props.map_query.trim() ? block.props.map_query.trim() : address;
  const isOpen = block.props?.is_open !== false;
  const statusLabel = typeof block.props?.status_label === "string" ? block.props.status_label : (isOpen ? "Open Now" : "Closed");
  const hours = Array.isArray(block.props?.hours)
    ? (block.props.hours as Array<{ day?: string; time?: string }>)
    : [];

  const openMaps = () => {
    if (!mapQuery) return;
    const encoded = encodeURIComponent(mapQuery);
    const url = Platform.OS === "ios"
      ? "https://maps.apple.com/?q=" + encoded
      : "https://maps.google.com/?q=" + encoded;
    void Linking.openURL(url).catch(() => {});
  };

  const callPhone = () => {
    const clean = phone.replace(/[^+\d]/g, "");
    if (!clean) return;
    void Linking.openURL("tel:" + clean).catch(() => {});
  };

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 10 }]}>
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
        <View style={{ flexDirection: "row", alignItems: "center", gap: 7, flex: 1 }}>
          <Feather name="map-pin" size={16} color={accent} />
          <Text allowFontScaling style={{ fontSize: 15.5 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign, flex: 1 }} numberOfLines={1}>
            {block.title || "Location & Hours"}
          </Text>
        </View>
        <View
          style={{
            backgroundColor: isOpen ? "rgba(16,185,129,0.16)" : "rgba(239,68,68,0.14)",
            paddingHorizontal: 9,
            paddingVertical: 4,
            borderRadius: 999,
          }}
        >
          <Text allowFontScaling style={{ fontSize: 10.5, fontWeight: "800", color: isOpen ? "#059669" : "#DC2626" }}>
            {statusLabel}
          </Text>
        </View>
      </View>

      {address !== "" && (
        <Text allowFontScaling style={{ fontSize: 13, color: tokens.muted, lineHeight: 19 }}>{address}</Text>
      )}

      {hours.length > 0 && (
        <View style={{ gap: 5, borderTopWidth: 1, borderTopColor: borderCol, paddingTop: 8 }}>
          {hours.map((row, idx) => (
            <View key={idx} style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
              <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }}>{row.day}</Text>
              <Text allowFontScaling style={{ fontSize: 12.5, color: tokens.muted, fontVariant: ["tabular-nums"] }}>{row.time}</Text>
            </View>
          ))}
        </View>
      )}

      <View style={{ flexDirection: "row", gap: 8, marginTop: 2 }}>
        {phone !== "" && (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={"Call " + phone}
            onPress={callPhone}
            style={{
              flex: 1,
              minHeight: 44,
              borderRadius: Math.max(8, tokens.radius - 2),
              borderWidth: 1,
              borderColor: borderCol,
              backgroundColor: tokens.bg,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "center",
              gap: 6,
            }}
          >
            <Feather name="phone" size={14} color={accent} />
            <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "700", color: tokens.text }}>Call</Text>
          </Pressable>
        )}
        {mapQuery !== "" && (
          <Pressable
            accessibilityRole="link"
            accessibilityLabel="Open location in Maps"
            onPress={openMaps}
            style={{
              flex: 1,
              minHeight: 44,
              borderRadius: Math.max(8, tokens.radius - 2),
              backgroundColor: accent,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "center",
              gap: 6,
            }}
          >
            <Feather name="navigation" size={14} color={pickContrastInk(accent)} />
            <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "700", color: pickContrastInk(accent) }}>Directions</Text>
          </Pressable>
        )}
      </View>
    </View>
  );
}

function StatsCounterBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const items = Array.isArray(block.props?.items)
    ? (block.props.items as Array<{ value?: string; label?: string; sub?: string }>)
    : [
        { value: "12K+", label: "Members" },
        { value: "4.9★", label: "Rating" },
        { value: "24h", label: "Support" },
      ];

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 8 }]}>
      {block.title ? (
        <Text allowFontScaling style={{ fontSize: 13.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.muted, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
          {block.title}
        </Text>
      ) : null}
      <View style={{ flexDirection: "row", gap: 8 }}>
        {items.slice(0, 3).map((it, idx) => (
          <View
            key={idx}
            style={{
              flex: 1,
              alignItems: "center",
              paddingVertical: 6,
              borderLeftWidth: idx > 0 ? 1 : 0,
              borderLeftColor: borderCol,
              gap: 2,
            }}
          >
            <Text
              allowFontScaling
              style={{ fontSize: 19, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"], fontFamily: tokens.headingFont }}
            >
              {it.value || "0"}
            </Text>
            <Text allowFontScaling style={{ fontSize: 11.5, fontWeight: "700", color: tokens.text, textAlign: "center" }}>
              {it.label || "Metric"}
            </Text>
            {it.sub ? (
              <Text allowFontScaling style={{ fontSize: 10, color: tokens.muted, textAlign: "center" }} numberOfLines={1}>
                {it.sub}
              </Text>
            ) : null}
          </View>
        ))}
      </View>
    </View>
  );
}

function LoyaltyCardBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { isLoggedIn, profile } = useStore();
  const [copied, setCopied] = useState(false);
  const syncOrders = block.props?.sync_orders === true || block.data_binding === "woo:orders";
  const programName = typeof block.props?.program_name === "string" ? block.props.program_name : (block.title || "Member Rewards");
  const tier = typeof block.props?.tier === "string" ? block.props.tier : "MEMBER PASS";
  const staticPointsLabel = typeof block.props?.points_label === "string" ? block.props.points_label : "";
  const total = typeof block.props?.stamps_total === "number" ? Math.max(1, Math.min(12, block.props.stamps_total)) : 8;
  const staticFilled = typeof block.props?.stamps_filled === "number" ? Math.max(0, block.props.stamps_filled) : 5;
  const completedOrders = Math.max(0, Number(profile?.completed_orders_count ?? 0) || 0);
  const liveModeActive = syncOrders && !isOfflineSource();
  const filled = liveModeActive
    ? isLoggedIn
      ? completedOrders > 0
        ? (completedOrders %% total === 0 ? total : completedOrders %% total)
        : 0
      : 0
    : staticFilled;
  const pointsLabel = liveModeActive
    ? isLoggedIn
      ? completedOrders + (completedOrders === 1 ? " order" : " orders")
      : "Live Sync"
    : staticPointsLabel;
  const customRewardLabel = typeof block.props?.reward_label === "string" ? block.props.reward_label : "";
  const remainingStamps = Math.max(0, total - filled);
  const rewardLabel = liveModeActive
    ? !isLoggedIn
      ? "Sign in to track your live order stamps"
      : remainingStamps === 0
        ? "Reward unlocked! Use your code at checkout"
        : remainingStamps + (remainingStamps === 1 ? " order left for your next reward" : " orders left for your next reward")
    : customRewardLabel || (remainingStamps + " visits left for your next reward");
  const code = typeof block.props?.code === "string" ? block.props.code.trim() : "";
  const ink = block.accent ? pickContrastInk(block.accent) : tokens.accentInk;

  const handleCopyCode = async () => {
    if (!code) return;
    triggerImpact();
    try {
      const nav = (globalThis as { navigator?: { clipboard?: { writeText?: (s: string) => Promise<void> } } }).navigator;
      if (nav?.clipboard?.writeText) {
        await nav.clipboard.writeText(code);
      } else {
        await Share.share({ message: code });
      }
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  return (
    <AccentSurface
      accentOverride={block.accent || undefined}
      style={{
        borderRadius: tokens.radius + 4,
        borderCurve: "continuous",
        padding: 16,
        gap: 12,
      }}
    >
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
        <View style={{ gap: 2, flex: 1 }}>
          <Text allowFontScaling style={{ fontSize: 10, fontWeight: "800", color: ink, opacity: 0.82, letterSpacing: 0.8 }}>
            {tier}
          </Text>
          <Text allowFontScaling style={{ fontSize: 17, fontWeight: "800", color: ink, fontFamily: tokens.headingFont }}>
            {programName}
          </Text>
        </View>
        {pointsLabel !== "" && (
          <View style={{ backgroundColor: "rgba(0,0,0,0.2)", paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999 }}>
            <Text allowFontScaling style={{ fontSize: 12, fontWeight: "800", color: "#FFFFFF", fontVariant: ["tabular-nums"] }}>
              {pointsLabel}
            </Text>
          </View>
        )}
      </View>

      <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 7 }}>
        {Array.from({ length: total }).map((_, idx) => {
          const isDone = idx < filled;
          return (
            <View
              key={idx}
              style={{
                width: 28,
                height: 28,
                borderRadius: 14,
                backgroundColor: isDone ? "#FFFFFF" : "rgba(255,255,255,0.22)",
                alignItems: "center",
                justifyContent: "center",
              }}
            >
              {isDone ? (
                <Feather name="check" size={14} color={accent} />
              ) : (
                <Text style={{ fontSize: 10.5, fontWeight: "700", color: ink, opacity: 0.8 }}>{idx + 1}</Text>
              )}
            </View>
          );
        })}
      </View>

      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
        <Text allowFontScaling style={{ flex: 1, fontSize: 12, color: ink, opacity: 0.9 }}>
          {rewardLabel}
        </Text>
        {liveModeActive && !isLoggedIn ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Sign in to track stamps"
            onPress={() => router.push("/account/login" as never)}
            style={{
              minHeight: 44,
              paddingHorizontal: 12,
              borderRadius: 999,
              backgroundColor: "rgba(0,0,0,0.24)",
              justifyContent: "center",
            }}
          >
            <Text allowFontScaling style={{ fontSize: 11.5, fontWeight: "800", color: "#FFFFFF" }}>
              Sign In
            </Text>
          </Pressable>
        ) : code !== "" ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={"Copy member code " + code}
            onPress={() => void handleCopyCode()}
            style={{
              minHeight: 44,
              paddingHorizontal: 12,
              borderRadius: 999,
              backgroundColor: "rgba(0,0,0,0.24)",
              justifyContent: "center",
            }}
          >
            <Text allowFontScaling style={{ fontSize: 11.5, fontWeight: "800", color: "#FFFFFF" }}>
              {copied ? "Copied: " + code : code}
            </Text>
          </Pressable>
        ) : null}
      </View>
    </AccentSurface>
  );
}

function ScheduleTimelineBlock({
  block,
  accent,
  onAction,
}: {
  block: ScreenBlock;
  accent: string;
  onAction: () => void;
}) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
  const items = Array.isArray(block.props?.items)
    ? (block.props.items as Array<{ time?: string; title?: string; meta?: string; tag?: string }>)
    : [];

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 10 }]}>
      <View style={{ gap: 2 }}>
        <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
          {block.title || "Schedule"}
        </Text>
        {subtitle !== "" && (
          <Text allowFontScaling style={{ fontSize: 12.5, color: tokens.muted }}>{subtitle}</Text>
        )}
      </View>
      <View style={{ gap: 0 }}>
        {items.map((item, idx) => (
          <Pressable
            key={idx}
            onPress={() => onAction()}
            style={{ flexDirection: "row", gap: 10, paddingBottom: idx < items.length - 1 ? 12 : 0 }}
          >
            <View style={{ alignItems: "center", width: 16 }}>
              <View style={{ width: 10, height: 10, borderRadius: 5, backgroundColor: accent, marginTop: 4 }} />
              {idx < items.length - 1 && (
                <View style={{ width: 2, flex: 1, backgroundColor: borderCol, marginTop: 4 }} />
              )}
            </View>
            <View style={{ flex: 1, gap: 3 }}>
              <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 6 }}>
                <Text allowFontScaling style={{ fontSize: 11.5, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                  {item.time || "TBD"}
                </Text>
                {item.tag ? (
                  <View style={{ backgroundColor: tokens.bg, borderWidth: 1, borderColor: borderCol, paddingHorizontal: 7, paddingVertical: 2, borderRadius: 999 }}>
                    <Text allowFontScaling style={{ fontSize: 9.5, fontWeight: "700", color: tokens.muted }}>{item.tag}</Text>
                  </View>
                ) : null}
              </View>
              <Text allowFontScaling style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>{item.title || "Session"}</Text>
              {item.meta ? (
                <Text allowFontScaling style={{ fontSize: 12, color: tokens.muted }}>{item.meta}</Text>
              ) : null}
            </View>
          </Pressable>
        ))}
      </View>
    </View>
  );
}

const QUICK_ACTION_ICON_MAP: Record<string, React.ComponentProps<typeof Feather>["name"]> = {
  tag: "tag",
  truck: "truck",
  gift: "gift",
  "message-circle": "message-circle",
  calendar: "calendar",
  "map-pin": "map-pin",
  phone: "phone",
  mail: "mail",
  heart: "heart",
  star: "star",
  "shopping-bag": "shopping-bag",
  "shopping-cart": "shopping-cart",
  search: "search",
  compass: "compass",
  "book-open": "book-open",
  headphones: "headphones",
  "play-circle": "play-circle",
  bell: "bell",
  award: "award",
  grid: "grid",
  layers: "layers",
  user: "user",
  home: "home",
  sparkles: "zap",
  zap: "zap",
  globe: "globe",
  bookmark: "bookmark",
  settings: "settings",
  users: "users",
};

function normalizeHex6(raw: string, fallback: string): string {
  const s = (raw || "").trim();
  if (/^#[0-9a-fA-F]{6}$/.test(s)) return s;
  if (/^#[0-9a-fA-F]{3}$/.test(s)) {
    return "#" + s[1] + s[1] + s[2] + s[2] + s[3] + s[3];
  }
  const fb = (fallback || "#2563EB").trim();
  if (/^#[0-9a-fA-F]{6}$/.test(fb)) return fb;
  if (/^#[0-9a-fA-F]{3}$/.test(fb)) {
    return "#" + fb[1] + fb[1] + fb[2] + fb[2] + fb[3] + fb[3];
  }
  return "#2563EB";
}

function QuickActionGridBlock({
  block,
  accent,
  onNavigate,
}: {
  block: ScreenBlock;
  accent: string;
  onNavigate: (target?: string) => void;
}) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.09)";
  const cols = block.props?.columns === 3 ? 3 : 4;
  const items = Array.isArray(block.props?.items)
    ? (block.props.items as Array<{ label?: string; icon?: string; target?: string; color?: string }>)
    : [
        { label: "Deals", icon: "tag", target: "shop" },
        { label: "Track", icon: "truck", target: "profile" },
        { label: "Rewards", icon: "gift", target: "profile" },
        { label: "Support", icon: "message-circle", target: "contact" },
      ];
  const itemBasis = cols === 3 ? "31%%" : "22.5%%";
  return (
    <View style={{ gap: 8 }}>
      {block.title && block.title.trim() !== "" && block.title !== "Quick Action Grid" && (
        <Text allowFontScaling style={{ fontSize: 15 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
          {block.title}
        </Text>
      )}
      <View style={{ flexDirection: "row", flexWrap: "wrap", justifyContent: "flex-start", gap: 8 }}>
        {items.map((it, idx) => {
          const tileAccent = normalizeHex6(typeof it.color === "string" ? it.color : "", accent);
          const glyph = QUICK_ACTION_ICON_MAP[(it.icon || "").toLowerCase()] || "grid";
          return (
            <Pressable
              key={idx}
              accessibilityRole="button"
              onPress={() => onNavigate(it.target)}
              style={({ pressed }) => ({
                width: itemBasis,
                alignItems: "center",
                gap: 6,
                paddingVertical: 10,
                paddingHorizontal: 4,
                borderRadius: tokens.radius,
                backgroundColor: tokens.card,
                borderWidth: 1,
                borderColor: borderCol,
                opacity: pressed ? 0.85 : 1,
              })}
            >
              <View
                style={{
                  width: 38,
                  height: 38,
                  borderRadius: 12,
                  backgroundColor: tileAccent + "1A",
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Feather name={glyph} size={18} color={tileAccent} />
              </View>
              <Text
                allowFontScaling
                numberOfLines={1}
                style={{ fontSize: 11.5 * ov.fontScale, fontWeight: "600", color: ov.textColor || tokens.text, textAlign: "center" }}
              >
                {it.label || "Shortcut"}
              </Text>
            </Pressable>
          );
        })}
      </View>
    </View>
  );
}

interface NormalizedListingCardItem {
  key: string;
  productId?: number;
  postId?: number;
  externalLink?: string;
  title: string;
  price?: string;
  badge?: string;
  location?: string;
  specs: string[];
  photo?: string;
  image_url?: string;
}

function ListingCardsBlock({
  block,
  accent,
  onAction,
}: {
  block: ScreenBlock;
  accent: string;
  onAction: () => void;
}) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang, isWishlisted, toggleWishlist } = useStore();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.09)";
  const [savedMap, setSavedMap] = useState<Record<string, boolean>>({});
  const [liveItems, setLiveItems] = useState<NormalizedListingCardItem[]>([]);
  const [loadingLive, setLoadingLive] = useState(false);

  const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
  const isCompact = block.props?.layout === "compact";
  const binding = (block.data_binding || "custom").trim().toLowerCase();
  const cptSlug = typeof block.props?.cpt_slug === "string" ? block.props.cpt_slug.trim().toLowerCase() : "";
  const limit = typeof block.props?.limit === "number" ? Math.max(1, Math.min(20, Math.round(block.props.limit))) : 6;
  const isLiveWoo = binding.startsWith("woo:");
  const isLivePosts = binding === "wp:latest_posts";
  const isLiveCPT = binding === "wp:cpt" && /^[a-z0-9][a-z0-9_-]{0,47}$/.test(cptSlug);
  const useLiveFeed = !isOfflineSource() && (isLiveWoo || isLivePosts || isLiveCPT);

  useEffect(() => {
    let active = true;
    if (!useLiveFeed) {
      setLiveItems([]);
      setLoadingLive(false);
      return;
    }
    setLoadingLive(true);
    const load = async () => {
      try {
        if (isLiveWoo) {
          const res = await fetchStoreProductsPage({
            page: 1,
            perPage: limit,
            featured: binding === "woo:featured" || undefined,
            onSale: binding === "woo:on_sale" || undefined,
            orderby: binding === "woo:newest" ? "date" : undefined,
            order: binding === "woo:newest" ? "desc" : undefined,
            lang,
          });
          if (!active) return;
          setLiveItems(
            res.items.map((p) => {
              const specs: string[] = [];
              if (p.categories?.[0]?.name) specs.push(p.categories[0].name);
              for (const attr of (p.attributes || []).slice(0, 2)) {
                const firstTerm = attr.terms?.[0]?.name;
                if (firstTerm) specs.push(attr.name + ": " + firstTerm);
              }
              if (specs.length < 2 && p.is_in_stock) specs.push("In Stock");
              return {
                key: "woo-" + p.id,
                productId: p.id,
                title: p.name,
                price: formatMinorPrice(
                  p.prices.price,
                  p.prices.currency_minor_unit,
                  p.prices.currency_symbol,
                  p.prices.currency_prefix,
                  p.prices.currency_suffix
                ),
                badge: p.on_sale ? "SALE" : (p.categories?.[0]?.name || "").toUpperCase().slice(0, 14) || undefined,
                location: p.short_description ? p.short_description.slice(0, 80) : undefined,
                specs: specs.slice(0, 3),
                image_url: p.images?.[0]?.src,
              };
            })
          );
        } else if (isLiveCPT) {
          const res = await fetchWordPressCPTPage(cptSlug, { page: 1, perPage: limit, lang });
          if (!active) return;
          setLiveItems(
            res.items.map((p) => {
              const fm = p._embedded?.["wp:featuredmedia"]?.[0];
              const thumb = fm?.media_details?.sizes?.medium_large?.source_url || fm?.media_details?.sizes?.medium?.source_url || fm?.source_url;
              const termName = p._embedded?.["wp:term"]?.[0]?.[0]?.name;
              const specs = p.listing_specs && p.listing_specs.length > 0
                ? p.listing_specs
                : [termName || "", p.date ? p.date.slice(0, 10) : ""].filter(Boolean);
              return {
                key: "cpt-" + p.id,
                externalLink: p.link,
                title: p.title.rendered,
                price: p.listing_price,
                badge: termName ? termName.toUpperCase().slice(0, 14) : cptSlug.toUpperCase().slice(0, 14),
                location: p.listing_location || (p.excerpt.rendered ? p.excerpt.rendered.slice(0, 80) : undefined),
                specs: specs.slice(0, 3),
                image_url: thumb,
              };
            })
          );
        } else if (isLivePosts) {
          const res = await fetchWordPressPostsPage({ page: 1, perPage: limit, lang });
          if (!active) return;
          setLiveItems(
            res.items.map((p) => {
              const fm = p._embedded?.["wp:featuredmedia"]?.[0];
              const thumb = fm?.media_details?.sizes?.medium_large?.source_url || fm?.media_details?.sizes?.medium?.source_url || fm?.source_url;
              const catName = p._embedded?.["wp:term"]?.[0]?.[0]?.name;
              const author = p._embedded?.author?.[0]?.name;
              const mins = estimateReadingMinutes(p.content?.rendered || p.excerpt.rendered);
              return {
                key: "post-" + p.id,
                postId: p.id,
                title: p.title.rendered,
                badge: catName ? catName.toUpperCase().slice(0, 14) : "FEATURED",
                location: [author, p.date ? p.date.slice(0, 10) : ""].filter(Boolean).join(" · ") || undefined,
                specs: [mins + " min read", catName || "Article"].filter(Boolean).slice(0, 3),
                image_url: thumb,
              };
            })
          );
        }
      } catch {
        if (active) setLiveItems([]);
      } finally {
        if (active) setLoadingLive(false);
      }
    };
    void load();
    return () => {
      active = false;
    };
  }, [useLiveFeed, isLiveWoo, isLivePosts, isLiveCPT, binding, cptSlug, limit, lang]);

  const staticItems: NormalizedListingCardItem[] = (Array.isArray(block.props?.items)
    ? (block.props.items as Array<{
        title?: string;
        price?: string;
        badge?: string;
        location?: string;
        specs?: string[];
        photo?: string;
        image_url?: string;
      }>)
    : []
  ).map((it, idx) => ({
    key: "custom-" + idx,
    title: it.title || "Featured Listing",
    price: it.price,
    badge: it.badge,
    location: it.location,
    specs: Array.isArray(it.specs) ? it.specs.slice(0, 3) : [],
    photo: it.photo,
    image_url: it.image_url,
  }));

  const items = useLiveFeed ? liveItems : staticItems;

  return (
    <View style={{ gap: 10 }}>
      <View style={{ gap: 2 }}>
        <Text allowFontScaling style={{ fontSize: 16 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
          {block.title || "Featured Listings"}
        </Text>
        {subtitle !== "" && (
          <Text allowFontScaling style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, textAlign: ov.textAlign }}>{subtitle}</Text>
        )}
      </View>
      {loadingLive ? (
        <ActivityIndicator color={accent} style={{ paddingVertical: 18 }} />
      ) : items.length === 0 ? (
        <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { alignItems: "center", paddingVertical: 18 }]}>
          <Text allowFontScaling style={{ fontSize: 13, color: tokens.muted }}>No live listings found yet.</Text>
        </View>
      ) : (
        <View style={{ gap: 12 }}>
          {items.map((item, idx) => {
            const imgSrc = resolveBlockImageSource(item.image_url, item.photo, idx === 0 ? "realestate" : "travel");
            const specs = item.specs.slice(0, 3);
            const isSaved = item.productId ? isWishlisted(item.productId) : Boolean(savedMap[item.key]);
            return (
              <Pressable
                key={item.key}
                onPress={() => {
                  if (item.productId) {
                    router.push(("/product/" + item.productId) as never);
                  } else if (item.postId) {
                    router.push(("/post/" + item.postId) as never);
                  } else if (item.externalLink && /^https?:\/\//i.test(item.externalLink)) {
                    void WebBrowser.openBrowserAsync(item.externalLink).catch(() => {});
                  } else {
                    onAction();
                  }
                }}
                style={[
                  getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
                  {
                    padding: 0,
                    overflow: "hidden",
                    flexDirection: isCompact ? "row" : "column",
                  },
                ]}
              >
                <View
                  style={
                    isCompact
                      ? { width: 118, minHeight: 118, position: "relative", backgroundColor: tokens.bg }
                      : { width: "100%%", height: 168, position: "relative", backgroundColor: tokens.bg }
                  }
                >
                  {imgSrc ? (
                    <Image
                      source={imgSrc}
                      cachePolicy="memory-disk"
                      contentFit="cover"
                      style={isCompact ? StyleSheet.absoluteFillObject : { width: "100%%", height: "100%%" }}
                    />
                  ) : null}
                  {item.price ? (
                    <View
                      style={{
                        position: "absolute",
                        left: 10,
                        bottom: 10,
                        backgroundColor: "rgba(15,23,42,0.84)",
                        paddingHorizontal: 10,
                        paddingVertical: 4,
                        borderRadius: 999,
                      }}
                    >
                      <Text style={{ fontSize: 12, fontWeight: "800", color: "#FFFFFF", fontVariant: ["tabular-nums"] }}>
                        {item.price}
                      </Text>
                    </View>
                  ) : null}
                  {item.badge && !isCompact ? (
                    <View
                      style={{
                        position: "absolute",
                        left: 10,
                        top: 10,
                        backgroundColor: accent,
                        paddingHorizontal: 8,
                        paddingVertical: 3,
                        borderRadius: 999,
                      }}
                    >
                      <Text style={{ fontSize: 9.5, fontWeight: "800", color: pickContrastInk(accent), letterSpacing: 0.4 }}>
                        {item.badge}
                      </Text>
                    </View>
                  ) : null}
                  <Pressable
                    accessibilityRole="button"
                    accessibilityLabel={isSaved ? "Remove from saved listings" : "Save listing"}
                    onPress={(e) => {
                      e.stopPropagation();
                      if (item.productId) {
                        toggleWishlist(item.productId);
                      } else {
                        setSavedMap((prev) => ({ ...prev, [item.key]: !prev[item.key] }));
                      }
                    }}
                    style={{
                      position: "absolute",
                      right: 10,
                      top: 10,
                      width: 34,
                      height: 34,
                      borderRadius: 999,
                      backgroundColor: "rgba(15,23,42,0.58)",
                      alignItems: "center",
                      justifyContent: "center",
                    }}
                  >
                    <Feather name="heart" size={16} color={isSaved ? "#F43F5E" : "#FFFFFF"} />
                  </Pressable>
                </View>
                <View style={{ flex: 1, padding: 12, gap: 6 }}>
                  <Text allowFontScaling style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }} numberOfLines={2}>
                    {item.title}
                  </Text>
                  {item.location ? (
                    <View style={{ flexDirection: "row", alignItems: "center", gap: 4 }}>
                      <Feather name="map-pin" size={12} color={tokens.muted} />
                      <Text allowFontScaling style={{ flex: 1, fontSize: 12, color: tokens.muted }} numberOfLines={1}>
                        {item.location}
                      </Text>
                    </View>
                  ) : null}
                  {specs.length > 0 && (
                    <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 6, marginTop: 2 }}>
                      {specs.map((sp, sIdx) => (
                        <View
                          key={sIdx}
                          style={{
                            paddingHorizontal: 8,
                            paddingVertical: 4,
                            borderRadius: 8,
                            backgroundColor: tokens.bg,
                            borderWidth: 1,
                            borderColor: borderCol,
                          }}
                        >
                          <Text allowFontScaling style={{ fontSize: 11, fontWeight: "600", color: tokens.text }}>
                            {sp}
                          </Text>
                        </View>
                      ))}
                    </View>
                  )}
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
