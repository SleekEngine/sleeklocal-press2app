package project

const blockRendererTmplBusiness = `function PricingTiersBlock({
  block,
  accent,
  onAction,
}: {
  block: ScreenBlock;
  accent: string;
  onAction: (target?: string) => void;
}) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
  const tiers = Array.isArray(block.props?.tiers)
    ? (block.props.tiers as Array<{
        name?: string;
        price?: string;
        compare_price?: string;
        cycle?: string;
        badge?: string;
        featured?: boolean;
        features?: string[];
        cta_label?: string;
        cta_target?: string;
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
              <View style={{ flexDirection: "row", alignItems: "baseline", gap: 6 }}>
                <Text
                  allowFontScaling
                  style={{ fontSize: 24, fontWeight: "800", color: tokens.text, fontVariant: ["tabular-nums"] }}
                >
                  {tier.price || "$0"}
                </Text>
                {tier.compare_price ? (
                  <Text
                    allowFontScaling
                    style={{ fontSize: 13.5, color: tokens.muted, textDecorationLine: "line-through", fontVariant: ["tabular-nums"] }}
                  >
                    {tier.compare_price}
                  </Text>
                ) : null}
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
                  onAction(tier.cta_target);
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
                        color: block.accent ? pickContrastInk(block.accent) : tokens.surfaceInk,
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
  const { width: winWidth } = useWindowDimensions();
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
  const [guestNotes, setGuestNotes] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [statusMsg, setStatusMsg] = useState("");
  const [statusError, setStatusError] = useState("");
  const stackInputs = winWidth < 380;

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
        message: "Booking request: " + (serviceLabel || block.title) + " on " + selectedDate + " at " + selectedSlot + (guestNotes.trim() ? " | Notes: " + guestNotes.trim() : ""),
      });
      setStatusMsg("Confirmed request for " + selectedDate + " at " + selectedSlot + ".");
      setGuestName("");
      setGuestEmail("");
      setGuestNotes("");
    } catch (err) {
      setStatusError(err instanceof Error ? err.message : "Could not send booking request. Please check your connection and try again.");
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 12 }]}>
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "flex-start", gap: 8 }}>
        <View style={{ flex: 1, gap: 4 }}>
          <View style={{ flexDirection: "row", alignItems: "center", gap: 6, flexWrap: "wrap" }}>
            <Text allowFontScaling style={{ fontSize: 16 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
              {block.title || "Book an Appointment"}
            </Text>
            <View
              style={{
                backgroundColor: hasValidBookingUrl ? "rgba(5,150,105,0.14)" : tokens.bg,
                borderWidth: 1,
                borderColor: hasValidBookingUrl ? "rgba(5,150,105,0.32)" : borderCol,
                paddingHorizontal: 8,
                paddingVertical: 2.5,
                borderRadius: 999,
              }}
            >
              <Text allowFontScaling style={{ fontSize: 10, fontWeight: "700", color: hasValidBookingUrl ? "#059669" : tokens.muted }}>
                {hasValidBookingUrl ? "Instant Booking Link" : "Booking Request"}
              </Text>
            </View>
          </View>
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
                width: slots.length === 4 ? ("48%%" as never) : undefined,
                minHeight: 44,
                paddingHorizontal: 12,
                borderRadius: 10,
                alignItems: "center",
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
        <View style={{ gap: 8 }}>
          <View style={{ flexDirection: stackInputs ? "column" : "row", gap: 8 }}>
            <TextInput
              value={guestName}
              onChangeText={setGuestName}
              placeholder="Your name"
              placeholderTextColor={tokens.muted}
              style={{
                flex: stackInputs ? undefined : 1,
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
              placeholder="Email address"
              keyboardType="email-address"
              autoCapitalize="none"
              placeholderTextColor={tokens.muted}
              style={{
                flex: stackInputs ? undefined : 1,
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
          <TextInput
            value={guestNotes}
            onChangeText={setGuestNotes}
            placeholder="Notes (optional)"
            placeholderTextColor={tokens.muted}
            style={{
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
          <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: block.accent ? pickContrastInk(block.accent) : tokens.surfaceInk }}>
            {submitting ? "Confirming..." : buttonLabel + " · " + selectedDate + " " + selectedSlot}
          </Text>
        </AccentSurface>
      </Pressable>

      {statusError !== "" && (
        <Text allowFontScaling accessibilityRole="alert" style={{ fontSize: 12.5, fontWeight: "600", color: tokens.errorText }}>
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
  const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle.trim() : "";
  const hasAction = Boolean(block.action && block.action.type && block.action.type !== "none");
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
        disabled={!hasAction}
        accessibilityRole={hasAction ? "button" : "text"}
        accessibilityLabel={labelName + (m.role ? ", " + m.role : "")}
        onPress={() => {
          if (!hasAction) return;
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
      <View style={{ gap: 2 }}>
        <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
          {block.title || "Meet the Team"}
        </Text>
        {subtitle !== "" && (
          <Text allowFontScaling style={{ fontSize: 12.5, color: tokens.muted }}>{subtitle}</Text>
        )}
      </View>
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

function evaluateLocalHoursOpen(hours: Array<{ day?: string; time?: string }>, fallbackOpen: boolean): { isOpen: boolean; label: string } {
  if (!Array.isArray(hours) || hours.length === 0) {
    return { isOpen: fallbackOpen, label: fallbackOpen ? "Open Now" : "Closed" };
  }
  const now = new Date();
  const days = ["sun", "mon", "tue", "wed", "thu", "fri", "sat"];
  const today = now.getDay();
  const mins = now.getHours() * 60 + now.getMinutes();
  const parseClock = (t: string): number | null => {
    const m = t.trim().match(/^(\d{1,2})(?::(\d{2}))?\s*(am|pm)?$/i);
    if (!m) return null;
    let h = parseInt(m[1], 10);
    const mn = m[2] ? parseInt(m[2], 10) : 0;
    const ap = (m[3] || "").toLowerCase();
    if (ap === "pm" && h < 12) h += 12;
    if (ap === "am" && h === 12) h = 0;
    return h * 60 + mn;
  };
  for (const row of hours) {
    if (!row.day || !row.time) continue;
    const lowDay = row.day.toLowerCase();
    let matched = lowDay.includes("daily") || lowDay.includes("every") || lowDay.includes(days[today]);
    const range = lowDay.match(/(sun|mon|tue|wed|thu|fri|sat)[a-z]*\s*[-–to]+\s*(sun|mon|tue|wed|thu|fri|sat)/i);
    if (range) {
      const a = days.indexOf(range[1].slice(0, 3).toLowerCase());
      const b = days.indexOf(range[2].slice(0, 3).toLowerCase());
      if (a >= 0 && b >= 0) matched = a <= b ? today >= a && today <= b : today >= a || today <= b;
    }
    if (!matched) continue;
    if (row.time.toLowerCase().includes("closed")) return { isOpen: false, label: "Closed Today" };
    const parts = row.time.split(/[-–]/);
    if (parts.length === 2) {
      const st = parseClock(parts[0]);
      const en = parseClock(parts[1]);
      if (st !== null && en !== null) {
        const openNow = en >= st ? mins >= st && mins < en : mins >= st || mins < en;
        return { isOpen: openNow, label: openNow ? "Open Now" : "Closed Now" };
      }
    }
  }
  return { isOpen: fallbackOpen, label: fallbackOpen ? "Open Now" : "Closed" };
}

function LocationHoursBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const address = typeof block.props?.address === "string" ? block.props.address : "";
  const phone = typeof block.props?.phone === "string" ? block.props.phone.trim() : "";
  const mapQuery = typeof block.props?.map_query === "string" && block.props.map_query.trim() ? block.props.map_query.trim() : address;
  const hours = Array.isArray(block.props?.hours)
    ? (block.props.hours as Array<{ day?: string; time?: string }>)
    : [];
  const liveClock = evaluateLocalHoursOpen(hours, block.props?.is_open !== false);
  const isOpen = liveClock.isOpen;
  const statusLabel = typeof block.props?.status_label === "string" && block.props.status_label.trim() ? block.props.status_label : liveClock.label;
  const accentHex6 = normalizeHex6(accent, tokens.accent);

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
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { padding: 0, overflow: "hidden" }]}>
      {/* Stylized Map Preview Header */}
      <Pressable
        accessibilityRole="link"
        accessibilityLabel="Open location preview in Maps"
        onPress={openMaps}
        style={{
          height: 92,
          backgroundColor: tokens.isDark ? "#131B2C" : "#EEF2F7",
          borderBottomWidth: 1,
          borderBottomColor: borderCol,
          alignItems: "center",
          justifyContent: "center",
          position: "relative",
        }}
      >
        <View
          style={{
            width: 38,
            height: 38,
            borderRadius: 19,
            backgroundColor: accent,
            alignItems: "center",
            justifyContent: "center",
          }}
        >
          <Feather name="map-pin" size={18} color={pickContrastInk(accent)} />
        </View>
        <View
          style={{
            position: "absolute",
            top: 9,
            right: 10,
            backgroundColor: isOpen ? "rgba(16,185,129,0.18)" : "rgba(239,68,68,0.16)",
            paddingHorizontal: 9,
            paddingVertical: 4,
            borderRadius: 999,
          }}
        >
          <Text allowFontScaling style={{ fontSize: 10.5, fontWeight: "800", color: isOpen ? (tokens.isDark ? "#34D399" : "#047857") : tokens.errorText }}>
            {statusLabel}
          </Text>
        </View>
        <View
          style={{
            position: "absolute",
            bottom: 8,
            left: 10,
            backgroundColor: tokens.card,
            borderWidth: 1,
            borderColor: borderCol,
            paddingHorizontal: 9,
            paddingVertical: 3,
            borderRadius: 999,
          }}
        >
          <Text style={{ fontSize: 10, fontWeight: "700", color: tokens.text }}>Open in Maps</Text>
        </View>
      </Pressable>

      <View style={{ padding: 14, gap: 10 }}>
        <View style={{ flexDirection: "row", alignItems: "center", gap: 7 }}>
          <Feather name="clock" size={15} color={accent} />
          <Text allowFontScaling style={{ fontSize: 15.5 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign, flex: 1 }} numberOfLines={1}>
            {block.title || "Location & Hours"}
          </Text>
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
              <Feather name="phone" size={14} color={accentHex6} />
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
    </View>
  );
}

function StatsCounterBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const accentHex6 = normalizeHex6(accent, tokens.accent);
  const items = Array.isArray(block.props?.items)
    ? (block.props.items as Array<{ value?: string; label?: string; sub?: string; icon?: string }>)
    : [
        { value: "12K+", label: "Members", icon: "users" },
        { value: "4.9★", label: "Rating", icon: "star" },
        { value: "24h", label: "Support", icon: "clock" },
      ];
  const defaultIcons: Array<React.ComponentProps<typeof Feather>["name"]> = ["users", "star", "clock"];

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 8 }]}>
      {block.title ? (
        <Text allowFontScaling style={{ fontSize: 13.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.muted, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
          {block.title}
        </Text>
      ) : null}
      <View style={{ flexDirection: "row" }}>
        {items.slice(0, 3).map((it, idx) => {
          const iconName = QUICK_ACTION_ICON_MAP[(it.icon || "").toLowerCase()] || defaultIcons[idx %% defaultIcons.length];
          return (
            <View
              key={idx}
              style={{
                flex: 1,
                alignItems: "center",
                paddingVertical: 6,
                paddingHorizontal: 6,
                borderLeftWidth: idx > 0 ? 1 : 0,
                borderLeftColor: borderCol,
                gap: 3,
              }}
            >
              <View style={{ width: 28, height: 28, borderRadius: 8, backgroundColor: accentHex6 + "18", alignItems: "center", justifyContent: "center", marginBottom: 2 }}>
                <Feather name={iconName} size={14} color={accent} />
              </View>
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
          );
        })}
      </View>
    </View>
  );
}

function LoyaltyCardBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { isLoggedIn, profile } = useStore();
  const [copied, setCopied] = useState(false);
  const rawPointsSource = typeof block.props?.points_source === "string" ? block.props.points_source : "";
  const pointsSource: "custom" | "orders" | "woo_points" =
    rawPointsSource === "woo_points"
      ? "woo_points"
      : rawPointsSource === "orders" || block.props?.sync_orders === true || block.data_binding === "woo:orders"
        ? "orders"
        : "custom";
  const syncOrders = pointsSource !== "custom";
  const programName = typeof block.props?.program_name === "string" ? block.props.program_name : (block.title || "Member Rewards");
  const tier = typeof block.props?.tier === "string" ? block.props.tier : "MEMBER PASS";
  const staticPointsLabel = typeof block.props?.points_label === "string" ? block.props.points_label : "";
  const total = typeof block.props?.stamps_total === "number" ? Math.max(1, Math.min(12, block.props.stamps_total)) : 8;
  const staticFilled = typeof block.props?.stamps_filled === "number" ? Math.max(0, block.props.stamps_filled) : 5;
  const completedOrders = Math.max(0, Number(profile?.completed_orders_count ?? 0) || 0);
  const hasLivePluginPoints = pointsSource === "woo_points" && typeof profile?.loyalty_points === "number";
  const livePluginPoints = hasLivePluginPoints ? Math.max(0, Number(profile?.loyalty_points ?? 0)) : 0;
  const livePluginLabel = (profile?.loyalty_points_label || "pts").trim();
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
      ? hasLivePluginPoints
        ? livePluginLabel.length === 1 && !/[a-z]/i.test(livePluginLabel)
          ? livePluginLabel + livePluginPoints.toFixed(2)
          : Math.round(livePluginPoints) + " " + livePluginLabel
        : completedOrders + (completedOrders === 1 ? " order" : " orders")
      : pointsSource === "woo_points" ? "Woo Points" : "Live Sync"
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
  const ink = block.accent ? pickContrastInk(block.accent) : tokens.surfaceInk;

  const copyTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => {
    return () => {
      if (copyTimerRef.current) {
        clearTimeout(copyTimerRef.current);
        copyTimerRef.current = null;
      }
    };
  }, []);

  const handleCopyCode = async () => {
    if (!code) return;
    triggerImpact();
    const ok = await copyToClipboard(code);
    if (ok) {
      setCopied(true);
      if (copyTimerRef.current) clearTimeout(copyTimerRef.current);
      copyTimerRef.current = setTimeout(() => {
        copyTimerRef.current = null;
        setCopied(false);
      }, 2000);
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

      {(() => {
        const stampsPerRow = total === 10 ? 5 : total > 6 ? Math.ceil(total / 2) : total;
        const stampRows: number[][] = [];
        for (let i = 0; i < total; i += stampsPerRow) {
          const row: number[] = [];
          for (let j = i; j < Math.min(total, i + stampsPerRow); j++) row.push(j);
          stampRows.push(row);
        }
        const stampCheckInk = pickContrastInk(accent) === "#FFFFFF" ? accent : "#065F46";
        return (
          <View style={{ gap: 8 }}>
            {stampRows.map((row, rIdx) => (
              <View key={rIdx} style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                {row.map((idx) => {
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
                        <Feather name="check" size={14} color={stampCheckInk} />
                      ) : (
                        <Text style={{ fontSize: 10.5, fontWeight: "700", color: ink, opacity: 0.8 }}>{idx + 1}</Text>
                      )}
                    </View>
                  );
                })}
              </View>
            ))}
          </View>
        );
      })()}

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
              backgroundColor: copied ? "#059669" : "rgba(0,0,0,0.24)",
              flexDirection: "row",
              alignItems: "center",
              gap: 5,
              justifyContent: "center",
            }}
          >
            {copied && <Feather name="check" size={12} color="#FFFFFF" />}
            <Text allowFontScaling style={{ fontSize: 11.5, fontWeight: "800", color: "#FFFFFF" }}>
              {copied ? "Copied" : code}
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
        {items.map((item, idx) => {
          const accentHex6 = normalizeHex6(accent, tokens.accent);
          return (
            <Pressable
              key={idx}
              onPress={() => onAction()}
              style={{ flexDirection: "row", gap: 10, paddingBottom: idx < items.length - 1 ? 14 : 0 }}
            >
              <View style={{ alignItems: "center", width: 18 }}>
                <View style={{ width: 14, height: 14, borderRadius: 7, backgroundColor: accentHex6 + "26", alignItems: "center", justifyContent: "center", marginTop: 3 }}>
                  <View style={{ width: 8, height: 8, borderRadius: 4, backgroundColor: accent }} />
                </View>
                {idx < items.length - 1 && (
                  <View style={{ width: 2, flex: 1, backgroundColor: accentHex6 + "44", marginTop: 4, borderRadius: 999 }} />
                )}
              </View>
              <View style={{ flex: 1, gap: 4 }}>
                <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 6 }}>
                  <View style={{ backgroundColor: accentHex6 + "18", paddingHorizontal: 8, paddingVertical: 2.5, borderRadius: 999 }}>
                    <Text allowFontScaling style={{ fontSize: 11, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
                      {item.time || "TBD"}
                    </Text>
                  </View>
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
          );
        })}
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
  lock: "lock",
  clock: "clock",
  shield: "shield",
  "check-circle": "check-circle",
  "credit-card": "credit-card",
  "refresh-cw": "refresh-cw",
  "thumbs-up": "thumbs-up",
  check: "check",
  package: "package",
  "life-buoy": "life-buoy",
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
          const rawAccent = normalizeHex6(typeof it.color === "string" ? it.color : "", accent);
          const tileAccent = tokens.isDark && pickContrastInk(rawAccent) === "#FFFFFF" ? accent : rawAccent;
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
  const rawCptSlug = typeof block.props?.cpt_slug === "string" ? block.props.cpt_slug.trim().toLowerCase() : "";
  const derivedCptSlug = rawCptSlug || (binding.startsWith("wp:cpt_") ? binding.slice("wp:cpt_".length) : "");
  const limit = typeof block.props?.limit === "number" ? Math.max(1, Math.min(20, Math.round(block.props.limit))) : 6;
  const isLiveWoo = binding.startsWith("woo:");
  const isLivePosts = binding === "wp:latest_posts";
  const isLiveCPT = (binding === "wp:cpt" || binding.startsWith("wp:cpt_")) && /^[a-z0-9][a-z0-9_-]{0,47}$/.test(derivedCptSlug);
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
          let cptRes = await fetchWordPressCPTPage(derivedCptSlug, { page: 1, perPage: limit, lang }).catch(() => null);
          if (!cptRes || cptRes.items.length === 0) {
            const fallbackPosts = await fetchWordPressPostsPage({ page: 1, perPage: limit, lang }).catch(() => ({ items: [] as WordPressPost[] }));
            if (!active) return;
            setLiveItems(
              fallbackPosts.items.map((p) => {
                const fm = p._embedded?.["wp:featuredmedia"]?.[0];
                const thumb = fm?.media_details?.sizes?.medium_large?.source_url || fm?.media_details?.sizes?.medium?.source_url || fm?.source_url;
                const catName = p._embedded?.["wp:term"]?.[0]?.[0]?.name;
                return {
                  key: "cpt-fb-" + p.id,
                  postId: p.id,
                  title: p.title.rendered,
                  badge: catName ? catName.toUpperCase().slice(0, 14) : derivedCptSlug.toUpperCase().slice(0, 14),
                  location: p.excerpt.rendered ? p.excerpt.rendered.slice(0, 80) : undefined,
                  specs: [catName || "Listing", p.date ? p.date.slice(0, 10) : ""].filter(Boolean).slice(0, 3),
                  image_url: thumb,
                };
              })
            );
            return;
          }
          if (!active) return;
          setLiveItems(
            cptRes.items.map((p) => {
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
                badge: termName ? termName.toUpperCase().slice(0, 14) : derivedCptSlug.toUpperCase().slice(0, 14),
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
  }, [useLiveFeed, isLiveWoo, isLivePosts, isLiveCPT, binding, derivedCptSlug, limit, lang]);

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
                      style={isCompact ? StyleSheet.absoluteFill : { width: "100%%", height: "100%%" }}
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

function CategoryGridBlock({
  block,
  accent,
  onFallbackAction,
}: {
  block: ScreenBlock;
  accent: string;
  onFallbackAction: () => void;
}) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { width } = useWindowDimensions();
  const { lang } = useStore();
  const isWP = (block.data_binding || "").toLowerCase().startsWith("wp:");
  const cols = width >= 600 ? 3 : block.props?.columns === 3 ? 3 : 2;
  const cardStyle = block.props?.card_style === "clean_tile" ? "clean_tile" : "photo_overlay";
  const showCount = block.props?.show_count !== false;
  const showSubcategories = block.props?.show_subcategories !== false;
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";

  const [allCats, setAllCats] = useState<StoreCategory[]>([]);
  const [parentCat, setParentCat] = useState<StoreCategory | null>(null);

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) {
      setAllCats([
        { id: 101, name: "Footwear", slug: "footwear", count: 14, parent: 0 },
        { id: 102, name: "Watches", slug: "watches", count: 9, parent: 0 },
        { id: 103, name: "Audio", slug: "audio", count: 11, parent: 0 },
        { id: 104, name: "Desk", slug: "desk", count: 7, parent: 0 },
        { id: 201, name: "Running Shoes", slug: "footwear", count: 6, parent: 101 },
        { id: 202, name: "Everyday Trainers", slug: "footwear", count: 8, parent: 101 },
      ]);
      return;
    }
    const loader = isWP ? fetchWordPressCategories(lang) : fetchStoreCategories(lang);
    void loader
      .then((list) => {
        if (active) setAllCats(list);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [isWP, lang]);

  const displayedCats = useMemo(() => {
    if (!showSubcategories) return allCats;
    if (parentCat) {
      const kids = allCats.filter((c) => Number(c.parent || 0) === parentCat.id);
      return kids.length > 0 ? kids : allCats;
    }
    const topLevel = allCats.filter((c) => !c.parent || Number(c.parent) === 0);
    return topLevel.length > 0 ? topLevel : allCats;
  }, [allCats, parentCat, showSubcategories]);

  const hasChildren = (catId: number) => showSubcategories && allCats.some((c) => Number(c.parent || 0) === catId);

  const handleCatTap = (cat: StoreCategory) => {
    triggerImpact();
    if (!parentCat && hasChildren(cat.id)) {
      setParentCat(cat);
      return;
    }
    const targetRoute = resolveTabRoute(isWP ? "blog" : "shop");
    if (targetRoute) {
      router.push({ pathname: targetRoute as never, params: { categoryId: String(cat.id) } } as never);
    } else {
      onFallbackAction();
    }
  };

  const cardWidthPct = cols === 3 ? "31.5%%" : "48.2%%";

  return (
    <View style={{ gap: 10 }}>
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
        <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
          {parentCat ? parentCat.name : block.title || "Categories"}
        </Text>
        {parentCat && (
          <Pressable
            accessibilityRole="button"
            onPress={() => setParentCat(null)}
            style={{
              flexDirection: "row",
              alignItems: "center",
              gap: 4,
              paddingHorizontal: 10,
              paddingVertical: 5,
              borderRadius: 999,
              backgroundColor: tokens.card,
              borderWidth: 1,
              borderColor: borderCol,
            }}
          >
            <Feather name="arrow-left" size={12} color={accent} />
            <Text style={{ fontSize: 11.5, fontWeight: "700", color: accent }}>All Categories</Text>
          </Pressable>
        )}
      </View>

      <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 10 }}>
        {displayedCats.map((cat) => {
          const catLower = (cat.name + " " + cat.slug).toLowerCase();
          const semanticKey =
            catLower.includes("footwear") || catLower.includes("shoe") || catLower.includes("sneaker")
              ? "sneakers"
              : catLower.includes("watch") || catLower.includes("wearable")
                ? "smartwatch"
                : catLower.includes("audio") || catLower.includes("headphone")
                  ? "headphones"
                  : catLower.includes("desk") || catLower.includes("keyboard") || catLower.includes("workstation")
                    ? "keyboard"
                    : catLower.includes("carry") || catLower.includes("sling")
                      ? "sling"
                      : catLower.includes("coffee") || catLower.includes("espresso")
                        ? "pourover"
                        : catLower.includes("produce")
                          ? "grocery-produce"
                          : catLower.includes("bakery") || catLower.includes("sourdough")
                            ? "grocery-bakery"
                            : catLower.includes("pantry") || catLower.includes("dairy")
                              ? "grocery-pantry"
                              : catLower.includes("outerwear") || catLower.includes("trench")
                                ? "fashion-trench"
                                : catLower.includes("knit")
                                  ? "fashion-knit"
                                  : catLower.includes("bag") || catLower.includes("tote")
                                    ? "fashion-tote"
                                    : cat.slug;
          const imgSrc = resolveBlockImageSource(cat.image?.src, semanticKey, "commerce-hero");
          const canDrill = !parentCat && hasChildren(cat.id);
          return (
            <Pressable
              key={cat.id}
              onPress={() => handleCatTap(cat)}
              style={({ pressed }) => ({
                width: cardWidthPct as never,
                opacity: pressed ? 0.9 : 1,
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                overflow: "hidden",
              })}
            >
              {cardStyle === "photo_overlay" ? (
                <View style={{ height: cols === 3 ? 98 : 118, position: "relative", backgroundColor: "#0F172A" }}>
                  {imgSrc ? (
                    <Image source={imgSrc} recyclingKey={"catg-" + cat.id} cachePolicy="memory-disk" contentFit="cover" style={StyleSheet.absoluteFill} />
                  ) : null}
                  <HeroScrimOverlay />
                  {showCount && (
                    <View style={{ position: "absolute", top: 8, right: 8, backgroundColor: "rgba(15,23,42,0.74)", paddingHorizontal: 7, paddingVertical: 2.5, borderRadius: 999 }}>
                      <Text style={{ color: "#FFFFFF", fontSize: 10.5, fontWeight: "700", fontVariant: ["tabular-nums"] }}>{cat.count}</Text>
                    </View>
                  )}
                  <View style={{ position: "absolute", left: 10, right: 10, bottom: 9, flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 4 }}>
                    <Text numberOfLines={1} style={{ flex: 1, color: "#FFFFFF", fontSize: 13.5, fontWeight: "700" }}>{cat.name}</Text>
                    {canDrill && <Feather name="chevron-right" size={14} color="#FFFFFF" />}
                  </View>
                </View>
              ) : (
                <>
                  <View style={{ height: cols === 3 ? 76 : 92, backgroundColor: borderCol }}>
                    {imgSrc ? (
                      <Image source={imgSrc} recyclingKey={"catg-t-" + cat.id} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: "100%%" }} />
                    ) : null}
                  </View>
                  <View style={{ padding: 10, flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 4 }}>
                    <View style={{ flex: 1 }}>
                      <Text numberOfLines={1} style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>{cat.name}</Text>
                      {showCount && (
                        <Text style={{ fontSize: 11, color: tokens.muted, fontVariant: ["tabular-nums"] }}>{cat.count} items</Text>
                      )}
                    </View>
                    {canDrill && <Feather name="chevron-right" size={14} color={tokens.muted} />}
                  </View>
                </>
              )}
            </Pressable>
          );
        })}
      </View>
    </View>
  );
}

function ImageGalleryBlock({ block }: { block: ScreenBlock }) {
  const tokens = useThemeTokens();
  const { width } = useWindowDimensions();
  const layout = block.props?.layout === "grid_3" ? "grid_3" : block.props?.layout === "strip" ? "strip" : "grid_2";
  const aspect = block.props?.aspect === "portrait" ? "portrait" : block.props?.aspect === "wide" ? "wide" : "square";
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";
  const [lightboxIdx, setLightboxIdx] = useState<number | null>(null);

  const items = Array.isArray(block.props?.items) && (block.props.items as unknown[]).length > 0
    ? (block.props.items as Array<{ photo?: string; image_url?: string; caption?: string }>)
    : [
        { photo: "hero-desk", caption: "Studio Desk Collection" },
        { photo: "keyboard", caption: "Precision Tactile Craft" },
        { photo: "headphones", caption: "Acoustic Focus Series" },
        { photo: "pourover", caption: "Everyday Ceramic Craft" },
      ];

  const tileRatio = aspect === "portrait" ? 0.75 : aspect === "wide" ? 1.6 : 1;
  const tileWidthPct = layout === "grid_3" ? "31.5%%" : "48.2%%";

  return (
    <View style={{ gap: 10 }}>
      <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between" }}>
        <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
          {block.title || "Photo Gallery"}
        </Text>
        <Text style={{ fontSize: 11.5, color: tokens.muted, fontVariant: ["tabular-nums"] }}>{items.length} photos</Text>
      </View>

      {layout === "strip" ? (
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
          {items.map((it, idx) => {
            const src = resolveBlockImageSource(it.image_url, it.photo, "editorial");
            const cardW = aspect === "wide" ? 220 : 152;
            return (
              <Pressable
                key={idx}
                onPress={() => setLightboxIdx(idx)}
                style={{
                  width: cardW,
                  height: Math.round(cardW / tileRatio),
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  overflow: "hidden",
                  borderWidth: 1,
                  borderColor: borderCol,
                  backgroundColor: tokens.card,
                }}
              >
                {src ? <Image source={src} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: "100%%" }} /> : null}
              </Pressable>
            );
          })}
        </ScrollView>
      ) : (
        <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 9 }}>
          {items.map((it, idx) => {
            const src = resolveBlockImageSource(it.image_url, it.photo, "editorial");
            return (
              <Pressable
                key={idx}
                onPress={() => setLightboxIdx(idx)}
                style={{
                  width: tileWidthPct as never,
                  aspectRatio: tileRatio,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  overflow: "hidden",
                  borderWidth: 1,
                  borderColor: borderCol,
                  backgroundColor: tokens.card,
                }}
              >
                {src ? <Image source={src} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: "100%%" }} /> : null}
              </Pressable>
            );
          })}
        </View>
      )}

      <Modal visible={lightboxIdx !== null} transparent animationType="fade" onRequestClose={() => setLightboxIdx(null)}>
        <View style={{ flex: 1, backgroundColor: "rgba(0,0,0,0.96)", justifyContent: "space-between", paddingVertical: 48 }}>
          <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingHorizontal: 18 }}>
            <View style={{ backgroundColor: "rgba(255,255,255,0.16)", paddingHorizontal: 11, paddingVertical: 5, borderRadius: 999 }}>
              <Text style={{ color: "#FFFFFF", fontSize: 12.5, fontWeight: "700", fontVariant: ["tabular-nums"] }}>
                {(lightboxIdx ?? 0) + 1} / {items.length}
              </Text>
            </View>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Close lightbox"
              onPress={() => setLightboxIdx(null)}
              style={{ width: 40, height: 40, borderRadius: 20, backgroundColor: "rgba(255,255,255,0.18)", alignItems: "center", justifyContent: "center" }}
            >
              <Feather name="x" size={20} color="#FFFFFF" />
            </Pressable>
          </View>

          {lightboxIdx !== null && (
            <FlatList
              data={items}
              horizontal
              pagingEnabled
              showsHorizontalScrollIndicator={false}
              initialScrollIndex={lightboxIdx}
              getItemLayout={(_, index) => ({ length: width, offset: width * index, index })}
              keyExtractor={(_, idx) => "gal-" + idx}
              onMomentumScrollEnd={(e) => {
                const idx = Math.round(e.nativeEvent.contentOffset.x / Math.max(1, width));
                setLightboxIdx(Math.max(0, Math.min(items.length - 1, idx)));
              }}
              renderItem={({ item }) => {
                const src = resolveBlockImageSource(item.image_url, item.photo, "editorial");
                return (
                  <View style={{ width, alignItems: "center", justifyContent: "center", paddingHorizontal: 14, gap: 12 }}>
                    {src ? (
                      <Image source={src} contentFit="contain" style={{ width: width - 28, height: width * 1.05 }} />
                    ) : null}
                    {item.caption ? (
                      <Text style={{ color: "rgba(255,255,255,0.9)", fontSize: 13.5, textAlign: "center" }}>{item.caption}</Text>
                    ) : null}
                  </View>
                );
              }}
            />
          )}
        </View>
      </Modal>
    </View>
  );
}

function MenuListBlock({
  block,
  accent,
  onBookAction,
}: {
  block: ScreenBlock;
  accent: string;
  onBookAction: () => void;
}) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { addToCart, lang } = useStore();
  const isWoo = (block.data_binding || "").toLowerCase().startsWith("woo:");
  const showPhotos = block.props?.show_photos !== false;
  const buttonAction = block.props?.button_action === "book" ? "book" : "quick_add";
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";
  const accentHex6 = normalizeHex6(accent, tokens.accent);
  const [wooItems, setWooItems] = useState<StoreProduct[]>([]);
  const [addedMap, setAddedMap] = useState<Record<string, boolean>>({});

  useEffect(() => {
    let active = true;
    if (!isWoo) return;
    if (isOfflineSource()) {
      setWooItems(SAMPLE_PRODUCTS.slice(0, 6));
      return;
    }
    void fetchStoreProductsPage({ perPage: 10, lang })
      .then((res) => {
        if (active) setWooItems(res.items);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [isWoo, lang]);

  type RowItem = { key: string; productId?: number; title: string; price: string; tag: string; desc: string; imageSrc: ReturnType<typeof resolveBlockImageSource> };
  const rows: RowItem[] = isWoo
    ? wooItems.map((p) => ({
        key: "w-" + p.id,
        productId: p.id,
        title: p.name,
        price: formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol, p.prices.currency_prefix, p.prices.currency_suffix),
        tag: p.categories?.[0]?.name || "",
        desc: stripHtml(p.short_description || ""),
        imageSrc: resolveBlockImageSource(p.images?.[0]?.src, p.slug, "hero-desk"),
      }))
    : (Array.isArray(block.props?.items) && (block.props.items as unknown[]).length > 0
        ? (block.props.items as Array<{ title?: string; price?: string; tag?: string; desc?: string; photo?: string; image_url?: string }>)
        : [
            { title: "Signature Pour-Over Flight", price: "$14", tag: "15 min", desc: "Three single-origin seasonal roasts brewed tableside.", photo: "pourover" },
            { title: "Artisan Sourdough Tartine", price: "$16", tag: "Vegan", desc: "Whipped cashew ricotta, roasted figs, and thyme honey.", photo: "restaurant" },
          ]
      ).map((it, idx) => ({
        key: "c-" + idx,
        title: it.title || "Item " + (idx + 1),
        price: it.price || "$18",
        tag: it.tag || "",
        desc: it.desc || "",
        imageSrc: resolveBlockImageSource(it.image_url, it.photo, "restaurant"),
      }));

  const menuTimersRef = useRef<Record<string, ReturnType<typeof setTimeout>>>({});
  useEffect(() => {
    return () => {
      Object.values(menuTimersRef.current).forEach((t) => clearTimeout(t));
      menuTimersRef.current = {};
    };
  }, []);

  const handleActionPress = async (row: RowItem) => {
    triggerImpact();
    if (buttonAction === "book") {
      onBookAction();
      return;
    }
    if (row.productId) {
      try {
        await addToCart(row.productId, 1);
      } catch {
        router.push(("/product/" + row.productId) as never);
        return;
      }
    }
    setAddedMap((prev) => ({ ...prev, [row.key]: true }));
    if (menuTimersRef.current[row.key]) clearTimeout(menuTimersRef.current[row.key]);
    menuTimersRef.current[row.key] = setTimeout(() => {
      delete menuTimersRef.current[row.key];
      setAddedMap((prev) => {
        const next = { ...prev };
        delete next[row.key];
        return next;
      });
    }, 1600);
  };

  return (
    <View style={{ gap: 10 }}>
      <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
        {block.title || "Menu & Services"}
      </Text>
      <View style={{ gap: 9 }}>
        {rows.map((row) => {
          const confirmed = Boolean(addedMap[row.key]);
          return (
            <Pressable
              key={row.key}
              onPress={() => {
                if (row.productId) router.push(("/product/" + row.productId) as never);
              }}
              style={{
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                padding: 10,
                flexDirection: "row",
                alignItems: "center",
                gap: 11,
              }}
            >
              {showPhotos && (
                <View style={{ width: 64, height: 64, borderRadius: Math.max(8, tokens.radius - 3), overflow: "hidden", backgroundColor: borderCol }}>
                  {row.imageSrc ? <Image source={row.imageSrc} cachePolicy="memory-disk" contentFit="cover" style={{ width: 64, height: 64 }} /> : null}
                </View>
              )}
              <View style={{ flex: 1, gap: 3 }}>
                <View style={{ flexDirection: "row", alignItems: "center", flexWrap: "wrap", gap: 6 }}>
                  <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }} numberOfLines={1}>{row.title}</Text>
                  {row.tag !== "" && (
                    <View style={{ backgroundColor: accentHex6 + "18", paddingHorizontal: 7, paddingVertical: 2, borderRadius: 999 }}>
                      <Text style={{ fontSize: 10.5, fontWeight: "700", color: accent }}>{row.tag}</Text>
                    </View>
                  )}
                </View>
                {row.desc !== "" && (
                  <Text style={{ fontSize: 12, color: tokens.muted, lineHeight: 17 }} numberOfLines={2}>{row.desc}</Text>
                )}
                <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", marginTop: 2 }}>
                  <Text style={{ fontSize: 14.5, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>{row.price}</Text>
                  {buttonAction === "book" ? (
                    <Pressable
                      onPress={() => void handleActionPress(row)}
                      style={{ backgroundColor: accent, paddingHorizontal: 13, paddingVertical: 6, borderRadius: 999 }}
                    >
                      <Text style={{ color: pickContrastInk(accent), fontSize: 12, fontWeight: "700" }}>Book</Text>
                    </Pressable>
                  ) : (
                    <Pressable
                      accessibilityRole="button"
                      accessibilityLabel={"Add " + row.title}
                      onPress={() => void handleActionPress(row)}
                      style={{
                        width: 32,
                        height: 32,
                        borderRadius: 16,
                        backgroundColor: confirmed ? "#059669" : accent,
                        alignItems: "center",
                        justifyContent: "center",
                      }}
                    >
                      <Feather name={confirmed ? "check" : "plus"} size={15} color={confirmed ? "#FFFFFF" : pickContrastInk(accent)} />
                    </Pressable>
                  )}
                </View>
              </View>
            </Pressable>
          );
        })}
      </View>
    </View>
  );
}

function NewsletterCardBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const incentive =
    typeof block.props?.incentive === "string" && block.props.incentive.trim()
      ? block.props.incentive.trim()
      : "Get 10%% off your first order & early access to new drops.";
  const buttonLabel =
    typeof block.props?.button_label === "string" && block.props.button_label.trim()
      ? block.props.button_label.trim()
      : "Subscribe";
  const isGradient = block.props?.card_style === "brand_gradient";
  const accentHex6 = normalizeHex6(accent, tokens.accent);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)" : "rgba(15,23,42,0.12)";
  const ink = block.accent ? pickContrastInk(block.accent) : tokens.surfaceInk;

  const [email, setEmail] = useState("");
  const [busy, setBusy] = useState(false);
  const [errMsg, setErrMsg] = useState("");
  const [subscribed, setSubscribed] = useState(false);

  const handleSubmit = async () => {
    const clean = email.trim();
    if (!clean || !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(clean)) {
      setErrMsg("Please enter a valid email address.");
      return;
    }
    setErrMsg("");
    setBusy(true);
    try {
      if (!isOfflineSource()) {
        await submitContactInquiry({
          name: "App Subscriber",
          email: clean,
          subject: "Newsletter Signup",
          message: "Newsletter signup from mobile app.",
        });
      }
      triggerImpact();
      setSubscribed(true);
      setEmail("");
    } catch (err) {
      setErrMsg(err instanceof Error ? err.message : "Could not subscribe right now.");
    } finally {
      setBusy(false);
    }
  };

  const innerContent = (
    <View style={{ gap: 10 }}>
      <View style={{ flexDirection: "row", alignItems: "center", gap: 7 }}>
        <Feather name="mail" size={16} color={isGradient ? ink : accent} />
        <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: isGradient ? ink : tokens.text, fontFamily: tokens.headingFont }}>
          {block.title || "Join Our Newsletter"}
        </Text>
      </View>
      <Text allowFontScaling style={{ fontSize: 12.5, color: isGradient ? ink : tokens.muted, opacity: isGradient ? 0.9 : 1, lineHeight: 18 }}>
        {incentive}
      </Text>
      {subscribed ? (
        <View style={{ alignSelf: "flex-start", flexDirection: "row", alignItems: "center", gap: 6, backgroundColor: "#059669", paddingHorizontal: 13, paddingVertical: 8, borderRadius: 999 }}>
          <Feather name="check" size={14} color="#FFFFFF" />
          <Text style={{ color: "#FFFFFF", fontSize: 13, fontWeight: "700" }}>✓ Subscribed</Text>
        </View>
      ) : (
        <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
          <TextInput
            value={email}
            onChangeText={(t) => {
              setEmail(t);
              if (errMsg) setErrMsg("");
            }}
            placeholder="Enter your email"
            placeholderTextColor={isGradient ? "#64748B" : tokens.muted}
            keyboardType="email-address"
            autoCapitalize="none"
            style={{
              flex: 1,
              height: 44,
              paddingHorizontal: 14,
              borderRadius: 999,
              borderWidth: 1,
              borderColor: errMsg ? "#EF4444" : isGradient ? "rgba(255,255,255,0.35)" : borderCol,
              backgroundColor: isGradient ? "#FFFFFF" : tokens.card,
              color: isGradient ? "#0F172A" : tokens.text,
              fontSize: 13.5,
            }}
          />
          <Pressable
            disabled={busy}
            onPress={() => void handleSubmit()}
            style={{
              height: 44,
              paddingHorizontal: 16,
              borderRadius: 999,
              backgroundColor: isGradient ? "#0F172A" : accent,
              alignItems: "center",
              justifyContent: "center",
              opacity: busy ? 0.7 : 1,
            }}
          >
            <Text style={{ color: isGradient ? "#FFFFFF" : pickContrastInk(accent), fontSize: 13, fontWeight: "700" }}>
              {busy ? "..." : buttonLabel}
            </Text>
          </Pressable>
        </View>
      )}
      {errMsg !== "" && (
        <Text style={{ fontSize: 12, fontWeight: "600", color: isGradient ? "#FEF08A" : tokens.errorText }}>{errMsg}</Text>
      )}
    </View>
  );

  if (isGradient) {
    return (
      <AccentSurface accentOverride={block.accent || undefined} style={{ borderRadius: tokens.radius + 2, borderCurve: "continuous", padding: 16 }}>
        {innerContent}
      </AccentSurface>
    );
  }
  return (
    <View
      style={{
        backgroundColor: tokens.isDark ? accentHex6 + "1E" : accentHex6 + "12",
        borderWidth: 1,
        borderColor: accentHex6 + "40",
        borderRadius: tokens.radius + 2,
        borderCurve: "continuous",
        padding: 16,
      }}
    >
      {innerContent}
    </View>
  );
}

function OrderStatusCardBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { isLoggedIn } = useStore();
  const [activeOrder, setActiveOrder] = useState<OrderSummary | null>(null);
  const showOnHome = block.props?.show_on_home !== false;
  const accentHex6 = normalizeHex6(accent, tokens.accent);

  useEffect(() => {
    let active = true;
    if (!showOnHome || !isLoggedIn || isOfflineSource()) {
      setActiveOrder(null);
      return;
    }
    void fetchAccountOrders(1, "any", 1)
      .then((res) => {
        if (!active) return;
        const latest = res.items?.[0];
        if (latest && (latest.status === "processing" || latest.status === "on-hold" || latest.status === "pending")) {
          setActiveOrder(latest);
        } else {
          setActiveOrder(null);
        }
      })
      .catch(() => {
        if (active) setActiveOrder(null);
      });
    return () => {
      active = false;
    };
  }, [showOnHome, isLoggedIn]);

  if (!activeOrder) return null;

  const statusDot = activeOrder.status === "processing" ? "#059669" : "#F59E0B";
  return (
    <Pressable
      accessibilityRole="button"
      onPress={() => router.push(("/account/order/" + activeOrder.id) as never)}
      style={({ pressed }) => ({
        opacity: pressed ? 0.9 : 1,
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous",
        borderWidth: 1,
        borderColor: accentHex6 + "45",
        padding: 12,
        flexDirection: "row",
        alignItems: "center",
        gap: 11,
      })}
    >
      <View style={{ width: 38, height: 38, borderRadius: 19, backgroundColor: accentHex6 + "1A", alignItems: "center", justifyContent: "center", position: "relative" }}>
        <Feather name="package" size={18} color={accent} />
        <View style={{ position: "absolute", top: 2, right: 2, width: 9, height: 9, borderRadius: 5, backgroundColor: statusDot, borderWidth: 1.5, borderColor: tokens.card }} />
      </View>
      <View style={{ flex: 1, gap: 2 }}>
        <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={1}>
          Order #{activeOrder.order_number} · {activeOrder.status_label || activeOrder.status}
        </Text>
        <Text style={{ fontSize: 12, color: tokens.muted }} numberOfLines={1}>
          Track live order progress →
        </Text>
      </View>
      <Feather name="chevron-right" size={18} color={accent} />
    </Pressable>
  );
}

function BeforeAfterBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)" : "rgba(15,23,42,0.12)";
  const beforeLabel = typeof block.props?.before_label === "string" && block.props.before_label.trim() ? block.props.before_label.trim() : "Before";
  const afterLabel = typeof block.props?.after_label === "string" && block.props.after_label.trim() ? block.props.after_label.trim() : "After";
  const caption = typeof block.props?.caption === "string" ? block.props.caption.trim() : "";
  const beforeSrc = resolveBlockImageSource(
    typeof block.props?.before_image_url === "string" ? block.props.before_image_url : "",
    typeof block.props?.before_photo === "string" ? block.props.before_photo : "salon",
    "salon"
  );
  const afterSrc = resolveBlockImageSource(
    typeof block.props?.after_image_url === "string" ? block.props.after_image_url : "",
    typeof block.props?.after_photo === "string" ? block.props.after_photo : "editorial",
    "editorial"
  );

  const [boxWidth, setBoxWidth] = useState(320);
  const [ratio, setRatio] = useState(0.5);
  const ratioRef = useRef(0.5);
  const startRatioRef = useRef(0.5);
  const boxWidthRef = useRef(320);

  const panResponder = useMemo(
    () =>
      PanResponder.create({
        onStartShouldSetPanResponder: () => false,
        onMoveShouldSetPanResponder: (_, g) => Math.abs(g.dx) > Math.abs(g.dy) && Math.abs(g.dx) > 4,
        onPanResponderGrant: () => {
          startRatioRef.current = ratioRef.current;
        },
        onPanResponderMove: (_, gestureState) => {
          const w = Math.max(100, boxWidthRef.current);
          const next = Math.max(0.06, Math.min(0.94, startRatioRef.current + gestureState.dx / w));
          ratioRef.current = next;
          setRatio(next);
        },
      }),
    []
  );

  const clipWidth = Math.round(boxWidth * ratio);
  const handleInk = pickContrastInk(accent);

  return (
    <View style={{ gap: 8 }}>
      {block.title ? (
        <Text allowFontScaling style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
          {block.title}
        </Text>
      ) : null}
      <View
        onLayout={(e) => {
          const w = e.nativeEvent.layout.width;
          if (w > 40) {
            boxWidthRef.current = w;
            setBoxWidth(w);
          }
        }}
        {...panResponder.panHandlers}
        style={{
          height: 224,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          overflow: "hidden",
          borderWidth: 1,
          borderColor: borderCol,
          backgroundColor: tokens.card,
          position: "relative",
        }}
      >
        {afterSrc ? <Image source={afterSrc} cachePolicy="memory-disk" contentFit="cover" style={StyleSheet.absoluteFill} /> : null}
        <View style={{ position: "absolute", top: 0, left: 0, bottom: 0, width: clipWidth, overflow: "hidden" }}>
          {beforeSrc ? <Image source={beforeSrc} cachePolicy="memory-disk" contentFit="cover" style={{ width: boxWidth, height: 224 }} /> : null}
        </View>
        <View style={{ position: "absolute", top: 10, left: 10, backgroundColor: "rgba(15,23,42,0.74)", paddingHorizontal: 9, paddingVertical: 4, borderRadius: 999 }}>
          <Text style={{ color: "#FFFFFF", fontSize: 11, fontWeight: "700" }}>{beforeLabel}</Text>
        </View>
        <View style={{ position: "absolute", top: 10, right: 10, backgroundColor: "rgba(15,23,42,0.74)", paddingHorizontal: 9, paddingVertical: 4, borderRadius: 999 }}>
          <Text style={{ color: "#FFFFFF", fontSize: 11, fontWeight: "700" }}>{afterLabel}</Text>
        </View>
        <View style={{ position: "absolute", top: 0, bottom: 0, left: clipWidth - 1, width: 2, backgroundColor: "#FFFFFF" }} />
        <View
          style={{
            position: "absolute",
            top: 94,
            left: clipWidth - 18,
            width: 36,
            height: 36,
            borderRadius: 18,
            backgroundColor: accent,
            borderWidth: 2,
            borderColor: "#FFFFFF",
            flexDirection: "row",
            alignItems: "center",
            justifyContent: "center",
          }}
        >
          <Feather name="chevron-left" size={14} color={handleInk} />
          <Feather name="chevron-right" size={14} color={handleInk} />
        </View>
      </View>
      {caption !== "" && (
        <Text allowFontScaling style={{ fontSize: 12, color: tokens.muted }}>{caption}</Text>
      )}
    </View>
  );
}

`
