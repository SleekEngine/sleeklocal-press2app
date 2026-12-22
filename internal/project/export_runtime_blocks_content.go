package project

const blockRendererTmplContent = `interface BlockVisualOverrides {
  containerStyle?: Record<string, string | number>;
  textColor?: string;
  fontFamily?: string;
  fontScale: number;
  textAlign?: "left" | "center" | "right";
  cardStyle?: string;
}

function resolveBlockVisualOverrides(
  block: ScreenBlock,
  tokens: { headingFont?: string }
): BlockVisualOverrides {
  const raw = block.props?.style;
  if (!raw || typeof raw !== "object") {
    return { fontScale: 1 };
  }
  const st = raw as {
    bg_color?: string;
    text_color?: string;
    font_preset?: string;
    font_size?: string;
    text_align?: string;
    radius?: string;
    card_style?: string;
  };
  const container: Record<string, string | number> = {};
  const bg = typeof st.bg_color === "string" ? st.bg_color.trim() : "";
  if (bg === "transparent" || /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(bg)) {
    container.backgroundColor = bg;
    if (bg !== "transparent") {
      container.padding = 10;
    }
  }
  if (st.radius === "sharp") container.borderRadius = 4;
  else if (st.radius === "soft") container.borderRadius = 12;
  else if (st.radius === "pill") container.borderRadius = 20;
  if (container.borderRadius !== undefined) {
    container.overflow = "hidden";
  }

  const rawText = typeof st.text_color === "string" ? st.text_color.trim() : "";
  const textColor = /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(rawText) ? rawText : undefined;

  let fontFamily: string | undefined;
  if (typeof st.font_preset === "string" && st.font_preset.trim() !== "") {
    const fp = st.font_preset.trim().toLowerCase();
    if (fp.includes("serif") || fp.includes("editorial")) {
      fontFamily = Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, serif" });
    } else if (fp.includes("geometric") || fp.includes("rounded")) {
      fontFamily = Platform.select({ ios: "Avenir Next", android: "sans-serif-medium", default: "'Avenir Next', sans-serif" });
    } else if (fp.includes("mono")) {
      fontFamily = Platform.select({ ios: "Menlo", android: "monospace", default: "monospace" });
    } else {
      fontFamily = tokens.headingFont;
    }
  }

  const fontScale =
    st.font_size === "sm" ? 0.9 : st.font_size === "lg" ? 1.15 : st.font_size === "xl" ? 1.25 : 1;

  const textAlign =
    st.text_align === "center" || st.text_align === "right" || st.text_align === "left"
      ? st.text_align
      : undefined;

  const cardStyle =
    typeof st.card_style === "string" && st.card_style.trim() !== "" ? st.card_style.trim() : undefined;

  return {
    containerStyle: Object.keys(container).length > 0 ? container : undefined,
    textColor,
    fontFamily,
    fontScale,
    textAlign,
    cardStyle,
  };
}

function TabbedFeedBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const { lang } = useStore();
  const isPosts = (block.data_binding || "").startsWith("wp:") || block.props?.feed_kind === "posts";
  const defaultTabs = Array.isArray(block.props?.tabs) && (block.props?.tabs as string[]).length > 0
    ? (block.props.tabs as string[])
: ["All", "Desk", "Audio", "Home"];
  const [activeTab, setActiveTab] = useState(defaultTabs[0]);
  const [categories, setCategories] = useState<StoreCategory[]>([]);
  const [products, setProducts] = useState<StoreProduct[]>([]);
  const [posts, setPosts] = useState<WordPressPost[]>([]);
  const limit = typeof block.props?.limit === "number" ? block.props.limit: 4;
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) return;
    const loader = isPosts ? fetchWordPressCategories(lang) : fetchStoreCategories(lang);
    void loader
      .then((list) => {
        if (active) setCategories(list);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [isPosts, lang]);

  useEffect(() => {
    let active = true;
    const isAll = activeTab.trim().toLowerCase() === "all";
    const tabLower = activeTab.trim().toLowerCase();
    if (isOfflineSource()) {
      if (isPosts) {
        const filtered = isAll
          ? SAMPLE_POSTS
          : SAMPLE_POSTS.filter((p) => (p.title.rendered + " " + p.excerpt.rendered).toLowerCase().includes(tabLower));
        setPosts(filtered.slice(0, limit));
      } else {
        const filtered = isAll
          ? SAMPLE_PRODUCTS
          : SAMPLE_PRODUCTS.filter((p) => (p.name + " " + p.short_description + " " + p.slug).toLowerCase().includes(tabLower));
        setProducts(filtered.slice(0, limit));
      }
      return;
    }
    const matchedCat = !isAll
      ? categories.find((c) => c.name.trim().toLowerCase() === tabLower || c.slug.trim().toLowerCase() === tabLower || String(c.id) === activeTab.trim())
      : undefined;
    const categoryArg = matchedCat ? matchedCat.id : /^\d+$/.test(activeTab.trim()) ? parseInt(activeTab.trim(), 10) : undefined;
    const searchArg = isAll || categoryArg !== undefined ? undefined : activeTab;

    if (isPosts) {
      void fetchWordPressPostsPage({ perPage: limit, category: categoryArg, search: searchArg, lang })
.then((res) => {
          if (active) setPosts(res.items);
        })
.catch(() => {});
    } else {
      void fetchStoreProductsPage({ perPage: limit, category: categoryArg, search: searchArg, lang })
.then((res) => {
          if (active) setProducts(res.items);
        })
.catch(() => {});
    }
    return () => {
      active = false;
    };
  }, [activeTab, categories, isPosts, limit, lang]);

  return (
    <View style={{ gap: 10 }}>
      <Text style={{ fontSize: 15.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
        {block.title}
      </Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
        {defaultTabs.map((t) => {
          const on = t === activeTab;
          return (
            <Pressable
              key={t}
              onPress={() => setActiveTab(t)}
              style={{
                paddingHorizontal: 13,
                paddingVertical: 7,
                borderRadius: 999,
                backgroundColor: on ? accent: tokens.card,
                borderWidth: 1,
                borderColor: on ? accent: borderCol,
              }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: on ? pickContrastInk(accent): tokens.text }}>{t}</Text>
            </Pressable>
);
        })}
      </ScrollView>
      {isPosts ? (
        <View style={{ gap: 8 }}>
          {posts.map((p) => {
            const fm = p._embedded?.["wp:featuredmedia"]?.[0];
            const thumb = fm?.media_details?.sizes?.medium?.source_url || fm?.source_url || "";
            return (
              <Pressable
                key={p.id}
                onPress={() => router.push(("/post/" + p.id) as never)}
                style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { flexDirection: "row", gap: 10, alignItems: "center" }]}
              >
                {thumb !== "" && (
                  <Image source={{ uri: thumb }} cachePolicy="memory-disk" contentFit="cover" style={{ width: 64, height: 64, borderRadius: 10 }} />
                )}
                <View style={{ flex: 1, gap: 4 }}>
                  <Text style={{ fontSize: 14 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{p.title.rendered}</Text>
                  <Text style={{ fontSize: 12 * ov.fontScale, color: tokens.muted, textAlign: ov.textAlign }} numberOfLines={2}>{p.excerpt.rendered}</Text>
                </View>
              </Pressable>
            );
          })}
        </View>
): (
        <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 10 }}>
          {products.map((p) => {
            const imgSrc = resolveBlockImageSource(p.images?.[0]?.src, p.slug, "hero-desk");
            return (
              <Pressable
                key={p.id}
                onPress={() => router.push(("/product/" + p.id) as never)}
                style={[
                  getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
                  {
                    width: "47%%",
                    padding: 0,
                    overflow: "hidden",
                  },
                ]}
              >
                {imgSrc ? (
                  <Image source={imgSrc} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: 104 }} />
                ) : null}
                <View style={{ padding: 10, gap: 4 }}>
                  <Text style={{ fontSize: 13 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, textAlign: ov.textAlign }} numberOfLines={2}>{p.name}</Text>
                  <Text style={{ fontSize: 13.5, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"], textAlign: ov.textAlign }}>
                    {formatMinorPrice(p.prices.price, p.prices.currency_minor_unit, p.prices.currency_symbol, p.prices.currency_prefix, p.prices.currency_suffix)}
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

function getPresetCardStyle(
  preset: string,
  tokens: { card: string; radius: number; accent: string; isDark: boolean; spacing?: { cardPad: number } },
  borderCol: string,
  cardStyleOverride?: string
) {
  const effectivePreset = (cardStyleOverride && cardStyleOverride.trim()) || preset;
  const basePad = tokens.spacing?.cardPad ?? 13;
  switch (effectivePreset) {
    case "flat":
      return {
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous" as const,
        borderWidth: 0,
        padding: basePad,
      };
    case "outlined":
    case "bordered":
      return {
        backgroundColor: "transparent",
        borderRadius: tokens.radius,
        borderCurve: "continuous" as const,
        borderWidth: 1.5,
        borderColor: borderCol,
        padding: basePad,
      };
    case "elevated":
      return {
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous" as const,
        borderWidth: 1,
        borderColor: borderCol,
        padding: basePad + 3,
        shadowColor: "#000000",
        shadowOpacity: tokens.isDark ? 0.25 : 0.08,
        shadowRadius: 10,
        shadowOffset: { width: 0, height: 4 },
        elevation: 3,
      };
    case "compact":
      return {
        backgroundColor: tokens.card,
        borderRadius: Math.max(6, tokens.radius - 2),
        borderCurve: "continuous" as const,
        borderWidth: 1,
        borderColor: borderCol,
        padding: Math.max(8, basePad - 3),
      };
    case "editorial":
      return {
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous" as const,
        borderWidth: 1,
        borderColor: borderCol,
        borderLeftWidth: 3,
        borderLeftColor: tokens.accent,
        padding: basePad + 3,
      };
    default:
      return {
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous" as const,
        borderWidth: 1,
        borderColor: borderCol,
        padding: 14,
      };
  }
}

function BentoGridBlock({
  block,
  accent,
  isTablet,
  onFallbackAction,
}: {
  block: ScreenBlock;
  accent: string;
  isTablet: boolean;
  onFallbackAction: () => void;
}) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const [liveProducts, setLiveProducts] = useState<StoreProduct[]>([]);
  const [loading, setLoading] = useState(!isOfflineSource());

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) {
      setLoading(false);
      return;
    }
    void fetchStoreProductsPage({ page: 1, perPage: 3, lang })
.then((res) => {
        if (active) setLiveProducts(res.items.slice(0, 3));
      })
.catch(() => {})
.finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [lang]);

  const primaryTile = block.props?.primary_tile as { badge?: string; title?: string; meta?: string; photo?: string; image_url?: string } | undefined;
  const secondaryTiles = Array.isArray(block.props?.secondary_tiles)
    ? (block.props.secondary_tiles as Array<{ badge?: string; title?: string; meta?: string; photo?: string; image_url?: string }>)
: [];
  const hasCustomTiles =
    block.data_binding === "custom" ||
    Boolean(primaryTile && (primaryTile.image_url || primaryTile.photo || primaryTile.title)) ||
    secondaryTiles.length > 0;

  // On live connected stores without explicit custom Bento tiles, render real WooCommerce products.
  if (!isOfflineSource() && !hasCustomTiles) {
    if (loading) {
      return (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <ActivityIndicator color={accent} />
        </View>
);
    }
    if (liveProducts.length === 0) {
      return null;
    }
    const primary = liveProducts[0];
    const secondary = liveProducts.slice(1, 3);
    const primaryPrice = formatMinorPrice(primary.prices.price, primary.prices.currency_minor_unit, primary.prices.currency_symbol, primary.prices.currency_prefix, primary.prices.currency_suffix);
    const primaryInk = pickContrastInk(accent);
    return (
      <View style={{ gap: 8 }}>
        <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        <View style={{ flexDirection: "row", gap: 10 }}>
          <Pressable
            onPress={() => router.push(("/product/" + primary.id) as never)}
            style={({ pressed }) => ({
              flex: isTablet ? 1.15: 1.08,
              minHeight: 176,
              opacity: pressed ? 0.92: 1,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              backgroundColor: accent,
              overflow: "hidden",
              justifyContent: "space-between",
            })}
          >
            {primary.images?.[0]?.src ? (
              <Image source={{ uri: primary.images[0].src }} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: 96 }} />
): null}
            <View style={{ padding: 12, gap: 3 }}>
              <Text style={{ fontSize: 10, fontWeight: "700", color: primaryInk, opacity: 0.85 }}>FEATURED</Text>
              <Text style={{ fontSize: 15, fontWeight: "700", color: primaryInk }} numberOfLines={2}>{primary.name}</Text>
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: primaryInk, opacity: 0.92, fontVariant: ["tabular-nums"] }}>{primaryPrice}</Text>
            </View>
          </Pressable>
          {secondary.length > 0 && (
            <View style={{ flex: isTablet ? 2: 0.92, flexDirection: isTablet ? "row": "column", gap: 10 }}>
              {secondary.map((item) => {
                const priceTxt = formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix);
                return (
                  <Pressable
                    key={item.id}
                    onPress={() => router.push(("/product/" + item.id) as never)}
                    style={({ pressed }) => ({
                      flex: 1,
                      minHeight: isTablet ? 176: 83,
                      opacity: pressed ? 0.92: 1,
                      borderRadius: tokens.radius,
                      borderCurve: "continuous",
                      backgroundColor: tokens.card,
                      borderWidth: 1,
                      borderColor: borderCol,
                      overflow: "hidden",
                      justifyContent: "space-between",
                    })}
                  >
                    {item.images?.[0]?.src ? (
                      <Image source={{ uri: item.images[0].src }} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: 48 }} />
): null}
                    <View style={{ padding: 10, gap: 2 }}>
                      <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }} numberOfLines={1}>{item.name}</Text>
                      <Text style={{ fontSize: 12, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>{priceTxt}</Text>
                    </View>
                  </Pressable>
);
              })}
            </View>
)}
        </View>
      </View>
);
  }

  // Offline sample preview or custom-configured Bento tiles with real photography support.
  const primarySrc = resolveBlockImageSource(primaryTile?.image_url, primaryTile?.photo, "hero-desk");
  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      <View style={{ flexDirection: "row", gap: 10 }}>
        <Pressable
          onPress={onFallbackAction}
          style={({ pressed }) => ({
            flex: isTablet ? 1.15: 1.08,
            minHeight: 168,
            opacity: pressed ? 0.92: 1,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            backgroundColor: accent,
            overflow: "hidden",
            justifyContent: "flex-end",
            position: "relative",
          })}
        >
          {primarySrc ? (
            <Image source={primarySrc} cachePolicy="memory-disk" contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
          <View style={{ backgroundColor: "rgba(9,14,23,0.58)", padding: 14, gap: 4 }}>
            <Text style={{ fontSize: 10, fontWeight: "700", color: "rgba(255,255,255,0.88)" }}>{primaryTile?.badge || "COLLECTION"}</Text>
            <Text style={{ fontSize: 16, fontWeight: "700", color: "#FFFFFF", fontFamily: tokens.headingFont }}>{primaryTile?.title || block.title}</Text>
            {primaryTile?.meta ? <Text style={{ fontSize: 12, color: "rgba(255,255,255,0.85)" }}>{primaryTile.meta}</Text>: null}
          </View>
        </Pressable>
        {secondaryTiles.length > 0 && (
          <View style={{ flex: isTablet ? 2: 0.92, flexDirection: isTablet ? "row": "column", gap: 10 }}>
            {secondaryTiles.slice(0, 2).map((tile, tIdx) => {
              const tileSrc = resolveBlockImageSource(tile.image_url, tile.photo, tIdx === 0 ? "keyboard": "headphones");
              return (
              <Pressable
                key={tIdx}
                onPress={onFallbackAction}
                style={({ pressed }) => [
                  getPresetCardStyle(block.style_preset, tokens, borderCol),
                  {
                    flex: 1,
                    minHeight: isTablet ? 168: 79,
                    opacity: pressed ? 0.92: 1,
                    padding: 0,
                    overflow: "hidden",
                    justifyContent: "space-between",
                  },
                ]}
              >
                {tileSrc ? (
                  <Image source={tileSrc} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: 46 }} />
): null}
                <View style={{ padding: 10, gap: 2 }}>
                  <Text style={{ fontSize: 10, fontWeight: "700", color: accent }}>{tile.badge || "COLLECTION"}</Text>
                  <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={1}>{tile.title || "Collection"}</Text>
                  {tile.meta ? <Text style={{ fontSize: 11.5, color: tokens.muted }} numberOfLines={1}>{tile.meta}</Text>: null}
                </View>
              </Pressable>
);
            })}
          </View>
)}
      </View>
    </View>
);
}

function FaqAccordionBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const [openIdx, setOpenIdx] = useState<number | null>(0);
  const faqItems = Array.isArray(block.props?.items)
    ? (block.props.items as Array<{ q?: string; a?: string }>)
: [];

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 8 }]}>
      <Text style={{ fontSize: 15.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
      {faqItems.map((item, idx) => {
        const isOpen = openIdx === idx;
        return (
          <View key={idx} style={{ borderTopWidth: idx > 0 ? 1: 0, borderTopColor: borderCol, paddingTop: idx > 0 ? 8: 0 }}>
            <Pressable
              onPress={() => setOpenIdx(isOpen ? null: idx)}
              style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8, paddingVertical: 4 }}
            >
              <Text style={{ flex: 1, fontSize: 13.5 * ov.fontScale, fontWeight: "600", color: ov.textColor || tokens.text, textAlign: ov.textAlign }}>{item.q || "Question"}</Text>
              <Text style={{ fontSize: 16, fontWeight: "700", color: accent }}>{isOpen ? "−": "+"}</Text>
            </Pressable>
            {isOpen && item.a ? (
              <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, lineHeight: 19, paddingTop: 4, textAlign: ov.textAlign }}>{item.a}</Text>
): null}
          </View>
);
      })}
    </View>
);
}

function ReviewsCarouselBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const forceCustom = block.data_binding === "custom";
  const [liveReviews, setLiveReviews] = useState<ProductReview[]>([]);
  const [loaded, setLoaded] = useState(isOfflineSource() || forceCustom);

  useEffect(() => {
    let active = true;
    if (isOfflineSource() || forceCustom) return;
    void fetchRecentStoreReviews(6)
.then((items) => {
        if (active) setLiveReviews(items);
      })
.catch(() => {})
.finally(() => {
        if (active) setLoaded(true);
      });
    return () => {
      active = false;
    };
  }, [forceCustom]);

  // Live stores display real WooCommerce reviews unless data_binding === "custom"; "Verified" badge is rendered ONLY when WooCommerce returns verified === true.
  if (!isOfflineSource() && !forceCustom) {
    if (!loaded) {
      return (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 14.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
          <ActivityIndicator color={accent} />
        </View>
);
    }
    if (liveReviews.length === 0) {
      return null;
    }
    return (
      <View style={{ gap: 8 }}>
        <Text style={{ fontSize: 14.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
          {liveReviews.map((rev) => (
            <View
              key={rev.id}
              style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { width: 230, padding: 12, gap: 6 }]}
            >
              <Text style={{ color: "#F59E0B", fontSize: 12, fontWeight: "800" }}>
                {"★".repeat(Math.min(5, Math.max(1, rev.rating || 5)))}
              </Text>
              <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, lineHeight: 18, textAlign: ov.textAlign }} numberOfLines={4}>
                {rev.review}
              </Text>
              <Text style={{ fontSize: 11.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, textAlign: ov.textAlign }}>
                {rev.reviewer}{rev.verified === true ? " · Verified": ""}
              </Text>
            </View>
))}
        </ScrollView>
      </View>
);
  }

  // Offline / custom typed quotes ONLY — NEVER fabricate a "Verified" badge on manually typed quotes!
  const customReviews = Array.isArray(block.props?.reviews)
    ? (block.props.reviews as Array<{ author?: string; rating?: number; quote?: string; review?: string; text?: string }>)
: [];
  if (customReviews.length === 0) return null;
  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 14.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
        {customReviews.map((rev, idx) => (
          <View
            key={idx}
            style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { width: 220, padding: 12, gap: 6 }]}
          >
            <Text style={{ color: "#F59E0B", fontSize: 12, fontWeight: "800" }}>
              {"★".repeat(Math.min(5, Math.max(1, rev.rating || 5)))}
            </Text>
            <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, lineHeight: 18, textAlign: ov.textAlign }}>
              {rev.quote || rev.review || rev.text || ""}
            </Text>
            <Text style={{ fontSize: 11.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, textAlign: ov.textAlign }}>
              {rev.author || "Customer"}
            </Text>
          </View>
))}
      </ScrollView>
    </View>
);
}

const EMAIL_FIELD_ALIASES = ["email", "e-mail", "correo", "courriel", "mail", "epost", "e-post"];

function isEmailFieldLabel(label: string): boolean {
  const low = (label || "").toLowerCase();
  return EMAIL_FIELD_ALIASES.some((alias) => low.includes(alias));
}

function ContactFormBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";
  const fields = Array.isArray(block.props?.fields) && (block.props.fields as string[]).length > 0
    ? (block.props.fields as string[]).map((f) => String(f))
: ["Name", "Email", "Message"];
  const buttonLabel = typeof block.props?.button_label === "string" ? block.props.button_label: "Send Inquiry";

  const [values, setValues] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState(false);
  const [feedback, setFeedback] = useState("");
  const [isError, setIsError] = useState(false);

  const handleSubmit = async () => {
    if (busy) return;
    let email = "";
    let name = "";
    let message = "";
    for (const f of fields) {
      const val = (values[f] || "").trim();
      const low = f.toLowerCase();
      if (!email && (isEmailFieldLabel(f) || /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(val))) email = val;
      else if (!name && (low.includes("name") || low.includes("nombre") || low.includes("nom"))) name = val;
      else if (!message && (low.includes("message") || low.includes("question") || low.includes("note") || low.includes("mensaje") || low.includes("nachricht"))) message = val;
    }
    if (!email) {
      for (const f of fields) {
        const val = (values[f] || "").trim();
        if (val.includes("@")) {
          email = val;
          break;
        }
      }
    }
    if (!email || !email.includes("@")) {
      setIsError(true);
      setFeedback("Please enter a valid email address.");
      return;
    }
    const nonEmptyCount = Object.values(values).filter((v) => v.trim().length > 0).length;
    if (nonEmptyCount === 0) {
      setIsError(true);
      setFeedback("Please fill in the form fields before submitting.");
      return;
    }
    if (isOfflineSource()) {
      setIsError(false);
      setFeedback("Connect a live WordPress site with the Press2App Bridge to deliver inquiries.");
      return;
    }
    setBusy(true);
    setFeedback("");
    setIsError(false);
    try {
      const res = await submitContactInquiry({
        name,
        email,
        subject: block.title || "Mobile App Inquiry",
        message,
        fields: values,
      });
      setIsError(false);
      setFeedback(res.message || "Thank you — your inquiry has been sent.");
      setValues({});
      triggerImpact();
    } catch (err) {
      setIsError(true);
      setFeedback(err instanceof Error ? err.message: "Could not send inquiry. Please try again.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 10 }]}>
      <Text style={{ fontSize: 16 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
      {typeof block.props?.subtitle === "string" && (
        <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, textAlign: ov.textAlign }}>{block.props.subtitle}</Text>
)}
      {fields.map((fieldLabel) => {
        const low = fieldLabel.toLowerCase();
        const isMultiline = low.includes("message") || low.includes("question") || low.includes("detail") || low.includes("note") || low.includes("mensaje");
        const isEmail = isEmailFieldLabel(fieldLabel);
        return (
          <View key={fieldLabel} style={{ gap: 4 }}>
            <Text style={{ fontSize: 12 * ov.fontScale, fontWeight: "600", color: ov.textColor || tokens.text }}>{fieldLabel}</Text>
            <TextInput
              value={values[fieldLabel] || ""}
              onChangeText={(txt) => setValues((prev) => ({...prev, [fieldLabel]: txt }))}
              placeholder={fieldLabel}
              placeholderTextColor={tokens.muted}
              keyboardType={isEmail ? "email-address": "default"}
              autoCapitalize={isEmail ? "none": "sentences"}
              multiline={isMultiline}
              style={{
                borderWidth: 1,
                borderColor: borderCol,
                borderRadius: Math.max(8, tokens.radius - 2),
                paddingHorizontal: 12,
                paddingVertical: 10,
                minHeight: isMultiline ? 76: 42,
                color: tokens.text,
                backgroundColor: tokens.bg,
                fontSize: 13.5,
              }}
            />
          </View>
);
      })}
      {feedback !== "" && (
        <View
          accessibilityRole="alert"
          style={{
            paddingHorizontal: 12,
            paddingVertical: 10,
            borderRadius: 10,
            borderWidth: 1,
            borderColor: isError ? "rgba(220, 38, 38, 0.35)" : "rgba(5, 150, 105, 0.35)",
            backgroundColor: isError ? "rgba(220, 38, 38, 0.08)" : "rgba(5, 150, 105, 0.1)",
          }}
        >
          <Text style={{ fontSize: 12.5, color: isError ? "#DC2626" : "#059669", fontWeight: "600" }}>
            {feedback}
          </Text>
        </View>
)}
      <Pressable
        disabled={busy}
        onPress={() => void handleSubmit()}
        style={{
          backgroundColor: busy ? "#94A3B8": accent,
          paddingVertical: 12,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          alignItems: "center",
        }}
      >
        <Text style={{ color: busy ? "#FFFFFF" : pickContrastInk(accent), fontSize: 14, fontWeight: "700" }}>
          {busy ? "Sending...": buttonLabel}
        </Text>
      </Pressable>
    </View>
);
}

function WebEmbedBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)": "rgba(15,23,42,0.1)";
  const rawUrl =
    (typeof block.props?.url === "string" && block.props.url.trim()) ||
    (typeof block.props?.path === "string" && block.props.path.trim()) ||
    (block.action?.target || "").trim();
  const wpBase = (WORDPRESS_URL || "").replace(/\/+$/, "");
  const resolvedUrl = rawUrl.startsWith("http://") || rawUrl.startsWith("https://")
    ? rawUrl
: rawUrl && wpBase && !wpBase.startsWith("offline://")
      ? wpBase + (rawUrl.startsWith("/") ? rawUrl: "/" + rawUrl)
: "";
%s
}

function InlineProductGridBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang, recentProducts } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const limit = typeof block.props?.limit === "number" ? block.props.limit: 4;
  const [items, setItems] = useState<StoreProduct[]>([]);

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) {
      setItems(SAMPLE_PRODUCTS.slice(0, limit));
      return;
    }
    const binding = (block.data_binding || "").toLowerCase();
    const isFeatured = binding === "woo:featured";
    const isOnSale = binding === "woo:on_sale";
    const isNewest = binding === "woo:newest";
    const isRecent = binding === "woo:recent_viewed";
    if (isRecent && recentProducts.length === 0) {
      setItems([]);
      return;
    }
    void fetchStoreProductsPage({
      page: 1,
      perPage: limit,
      featured: isFeatured || undefined,
      onSale: isOnSale || undefined,
      orderby: isNewest ? "date": undefined,
      order: isNewest ? "desc": undefined,
      include: isRecent ? recentProducts.slice(0, limit): undefined,
      lang,
    })
.then((res) => {
        if (active) setItems(res.items);
      })
.catch(() => {});
    return () => {
      active = false;
    };
  }, [block.data_binding, limit, lang, recentProducts]);

  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 10 }}>
        {items.map((item) => (
          <Pressable
            key={item.id}
            onPress={() => router.push(("/product/" + item.id) as never)}
            style={{
              width: "47%%",
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              overflow: "hidden",
            }}
          >
            {item.images?.[0]?.src ? (
              <Image source={{ uri: item.images[0].src }} cachePolicy="memory-disk" contentFit="cover" style={{ width: "100%%", height: 112 }} />
): null}
            <View style={{ padding: 10, gap: 4 }}>
              <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }} numberOfLines={2}>{item.name}</Text>
              <Text style={{ fontSize: 13.5, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
                {formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix)}
              </Text>
            </View>
          </Pressable>
))}
      </View>
    </View>
);
}

function InlinePostsFeedBlock({ block }: { block: ScreenBlock }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { lang } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const limit = typeof block.props?.limit === "number" ? block.props.limit: 4;
  const [items, setItems] = useState<WordPressPost[]>([]);

  useEffect(() => {
    let active = true;
    if (isOfflineSource()) {
      setItems(SAMPLE_POSTS.slice(0, limit));
      return;
    }
    void fetchWordPressPostsPage({ page: 1, perPage: limit, lang })
.then((res) => {
        if (active) setItems(res.items);
      })
.catch(() => {});
    return () => {
      active = false;
    };
  }, [limit, lang]);

  return (
    <View style={{ gap: 8 }}>
      <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
      {items.map((p) => (
        <Pressable
          key={p.id}
          onPress={() => router.push(("/post/" + p.id) as never)}
          style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 4 }]}
        >
          <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{p.title.rendered}</Text>
          {p.excerpt?.rendered ? (
            <Text style={{ fontSize: 12.5, color: tokens.muted }} numberOfLines={2}>{p.excerpt.rendered}</Text>
): null}
        </Pressable>
))}
    </View>
);
}

`
