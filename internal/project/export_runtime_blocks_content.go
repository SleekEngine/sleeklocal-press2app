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
    text_size?: string;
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

  const sizeToken = (st.text_size || st.font_size || "").trim().toLowerCase();
  const fontScale =
    sizeToken === "sm" ? 0.9 : sizeToken === "lg" ? 1.15 : sizeToken === "xl" ? 1.25 : 1;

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
          {products.map((p) => (
            <UnifiedProductCard
              key={p.id}
              item={p}
              accent={accent}
              imageHeight={108}
              recyclingPrefix="tab-p"
              cardStyle={{ width: "47%%" }}
            />
          ))}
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
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.08)";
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

  type NormalizedBentoTile = {
    key: string;
    badge: string;
    title: string;
    meta?: string;
    imgSrc: ReturnType<typeof resolveBlockImageSource>;
    onPress: () => void;
  };

  let primaryItem: NormalizedBentoTile | null = null;
  let secondaryItems: NormalizedBentoTile[] = [];

  if (!isOfflineSource() && !hasCustomTiles) {
    if (loading) {
      return (
        <View style={{ gap: 8 }}>
          <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <ActivityIndicator color={accent} />
        </View>
      );
    }
    if (liveProducts.length === 0) return null;
    const p0 = liveProducts[0];
    primaryItem = {
      key: "live-" + p0.id,
      badge: (p0.categories?.[0]?.name || "FEATURED").toUpperCase().slice(0, 14),
      title: p0.name,
      meta: formatMinorPrice(p0.prices.price, p0.prices.currency_minor_unit, p0.prices.currency_symbol, p0.prices.currency_prefix, p0.prices.currency_suffix),
      imgSrc: resolveBlockImageSource(p0.images?.[0]?.src, p0.slug, "hero-desk"),
      onPress: () => router.push(("/product/" + p0.id) as never),
    };
    secondaryItems = liveProducts.slice(1, 3).map((item, idx) => ({
      key: "live-" + item.id,
      badge: (item.categories?.[0]?.name || "PICK").toUpperCase().slice(0, 14),
      title: item.name,
      meta: formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix),
      imgSrc: resolveBlockImageSource(item.images?.[0]?.src, item.slug, idx === 0 ? "keyboard" : "headphones"),
      onPress: () => router.push(("/product/" + item.id) as never),
    }));
  } else {
    primaryItem = {
      key: "custom-primary",
      badge: (primaryTile?.badge || "FEATURED").toUpperCase(),
      title: primaryTile?.title || block.title || "Featured Collection",
      meta: primaryTile?.meta,
      imgSrc: resolveBlockImageSource(primaryTile?.image_url, primaryTile?.photo, "hero-desk"),
      onPress: onFallbackAction,
    };
    secondaryItems = secondaryTiles.slice(0, 2).map((tile, tIdx) => ({
      key: "custom-sec-" + tIdx,
      badge: (tile.badge || "PICK").toUpperCase(),
      title: tile.title || "Collection",
      meta: tile.meta,
      imgSrc: resolveBlockImageSource(tile.image_url, tile.photo, tIdx === 0 ? "keyboard" : "headphones"),
      onPress: onFallbackAction,
    }));
  }

  return (
    <View style={{ gap: 9 }}>
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "baseline", gap: 8 }}>
        <Text style={{ fontSize: 15.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        <Pressable onPress={onFallbackAction} hitSlop={6}>
          <Text style={{ fontSize: 12.5, fontWeight: "700", color: accent }}>Explore →</Text>
        </Pressable>
      </View>
      <View style={{ flexDirection: "row", gap: 10 }}>
        <Pressable
          onPress={primaryItem.onPress}
          style={({ pressed }) => ({
            flex: isTablet ? 1.15 : 1.08,
            minHeight: 192,
            opacity: pressed ? 0.92 : 1,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            backgroundColor: "#0F131A",
            borderWidth: 1,
            borderColor: borderCol,
            overflow: "hidden",
            justifyContent: "space-between",
            padding: 13,
            position: "relative",
          })}
        >
          {primaryItem.imgSrc ? (
            <Image source={primaryItem.imgSrc} cachePolicy="memory-disk" contentFit="cover" style={StyleSheet.absoluteFill} />
          ) : null}
          <HeroScrimOverlay />
          <View style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 8, paddingVertical: 3, borderRadius: 999 }}>
            <Text style={{ fontSize: 9.5, fontWeight: "800", color: pickContrastInk(accent), letterSpacing: 0.5 }}>{primaryItem.badge}</Text>
          </View>
          <View style={{ gap: 4 }}>
            <Text style={{ fontSize: 16, fontWeight: "800", color: "#FFFFFF", fontFamily: tokens.headingFont }} numberOfLines={2}>
              {primaryItem.title}
            </Text>
            {primaryItem.meta ? (
              <View style={{ alignSelf: "flex-start", backgroundColor: "rgba(15,23,42,0.72)", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 999 }}>
                <Text style={{ fontSize: 11.5, fontWeight: "700", color: "#FFFFFF", fontVariant: ["tabular-nums"] }}>{primaryItem.meta}</Text>
              </View>
            ) : null}
          </View>
        </Pressable>

        {secondaryItems.length > 0 && (
          <View style={{ flex: isTablet ? 2 : 0.92, flexDirection: isTablet ? "row" : "column", gap: 10 }}>
            {secondaryItems.map((tile) => (
              <Pressable
                key={tile.key}
                onPress={tile.onPress}
                style={({ pressed }) => ({
                  flex: 1,
                  minHeight: isTablet ? 192 : 91,
                  opacity: pressed ? 0.92 : 1,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  backgroundColor: "#0F131A",
                  borderWidth: 1,
                  borderColor: borderCol,
                  overflow: "hidden",
                  justifyContent: "space-between",
                  padding: 10,
                  position: "relative",
                })}
              >
                {tile.imgSrc ? (
                  <Image source={tile.imgSrc} cachePolicy="memory-disk" contentFit="cover" style={StyleSheet.absoluteFill} />
                ) : null}
                <HeroScrimOverlay />
                <View style={{ alignSelf: "flex-start", backgroundColor: "rgba(15,23,42,0.72)", paddingHorizontal: 7, paddingVertical: 2.5, borderRadius: 999 }}>
                  <Text style={{ fontSize: 9, fontWeight: "800", color: "#F8FAFC", letterSpacing: 0.5 }}>{tile.badge}</Text>
                </View>
                <View style={{ gap: 3 }}>
                  <Text style={{ fontSize: 13.5, fontWeight: "800", color: "#FFFFFF" }} numberOfLines={1}>{tile.title}</Text>
                  {tile.meta ? (
                    <View style={{ alignSelf: "flex-start", backgroundColor: "rgba(15,23,42,0.7)", paddingHorizontal: 7, paddingVertical: 2, borderRadius: 999 }}>
                      <Text style={{ fontSize: 11, fontWeight: "700", color: "#FFFFFF", fontVariant: ["tabular-nums"] }}>{tile.meta}</Text>
                    </View>
                  ) : null}
                </View>
              </Pressable>
            ))}
          </View>
        )}
      </View>
    </View>
  );
}

interface HeroSlideItem {
  title?: string;
  subtitle?: string;
  badge?: string;
  cta_label?: string;
  image_url?: string;
  photo?: string;
  action_target?: string;
}

function HeroSliderBlock({
  block,
  accent,
  screenHorizPad,
  onAction,
}: {
  block: ScreenBlock;
  accent: string;
  screenHorizPad: number;
  onAction: (target?: string) => void;
}) {
  const { width: windowWidth } = useWindowDimensions();
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.09)";
  const fullBleed = Boolean(
    block.props?.spacing &&
      typeof block.props.spacing === "object" &&
      (block.props.spacing as { full_bleed?: boolean }).full_bleed
  );
  const heroStyle =
    block.props?.hero_style === "full_bleed" || block.props?.hero_style === "split_promo"
      ? block.props.hero_style
      : "card";
  const imageFit = block.props?.image_fit === "contain" ? "contain" : "cover";
  const imageFocal = block.props?.image_focal === "top" || block.props?.image_focal === "bottom" ? block.props.image_focal : "center";

  const rawSlides = Array.isArray(block.props?.slides)
    ? (block.props.slides as HeroSlideItem[]).filter((s) => s && typeof s === "object").slice(0, 5)
    : [];
  const slides: HeroSlideItem[] =
    rawSlides.length > 0
      ? rawSlides
      : [
          {
            title: block.title,
            subtitle: typeof block.props?.subtitle === "string" ? block.props.subtitle : "",
            badge: typeof block.props?.badge === "string" ? block.props.badge : "",
            cta_label: typeof block.props?.cta_label === "string" ? block.props.cta_label : "Explore",
            image_url: typeof block.props?.image_url === "string" ? block.props.image_url : "",
            photo: typeof block.props?.photo === "string" ? block.props.photo : "",
          },
        ];

  const [activeIdx, setActiveIdx] = useState(0);
  const isFullBleedHero = heroStyle === "full_bleed";
  const slideWidth = Math.max(240, isFullBleedHero || fullBleed ? windowWidth : windowWidth - screenHorizPad * 2);

  const renderSingleSlide = (slide: HeroSlideItem, idx: number) => {
    const title = (slide.title && slide.title.trim()) || block.title;
    const subtitle = typeof slide.subtitle === "string" ? slide.subtitle : "";
    const badge = typeof slide.badge === "string" ? slide.badge.trim() : "";
    const ctaLabel = (slide.cta_label && slide.cta_label.trim()) || "Explore";
    const heroSrc = resolveBlockImageSource(slide.image_url, slide.photo, schema.starter_kit || "hero-desk");

    if (heroStyle === "split_promo") {
      return (
        <Pressable
          key={idx}
          onPress={() => onAction(slide.action_target)}
          style={({ pressed }) => [
            getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
            {
              width: slideWidth,
              opacity: pressed ? 0.94 : 1,
              borderRadius: fullBleed ? 0 : tokens.radius + 4,
              padding: 14,
              flexDirection: "row",
              alignItems: "center",
              gap: 12,
              backgroundColor: tokens.card,
              maxHeight: windowWidth >= 600 ? 220 : undefined,
            },
          ]}
        >
          <View style={{ flex: 1.25, gap: 6 }}>
            {badge !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: normalizeHex6(accent, tokens.accent) + "1A", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 999 }}>
                <Text style={{ fontSize: 10, fontWeight: "800", color: accent, letterSpacing: 0.5 }}>{badge}</Text>
              </View>
            )}
            <Text style={{ fontSize: 18 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, lineHeight: 23 * ov.fontScale, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
              {title}
            </Text>
            {subtitle !== "" && (
              <Text style={{ fontSize: 12.5 * ov.fontScale, color: ov.textColor || tokens.muted, lineHeight: 17 * ov.fontScale, textAlign: ov.textAlign }} numberOfLines={3}>{subtitle}</Text>
            )}
            {ctaLabel !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 13, paddingVertical: 8, borderRadius: 999, marginTop: 2 }}>
                <Text style={{ fontSize: 12, fontWeight: "700", color: pickContrastInk(accent) }}>{ctaLabel}</Text>
              </View>
            )}
          </View>
          <View style={{ flex: 0.95, aspectRatio: windowWidth >= 600 ? 1.25 : 0.92, maxHeight: windowWidth >= 600 ? 190 : undefined, borderRadius: tokens.radius, overflow: "hidden", backgroundColor: tokens.bg, position: "relative" }}>
            {heroSrc ? (
              <Image source={heroSrc} cachePolicy="memory-disk" contentFit={imageFit} contentPosition={imageFocal} style={{ width: "100%%", height: "100%%" }} />
            ) : null}
            {tokens.isDark && (
              <View pointerEvents="none" style={[StyleSheet.absoluteFill, { backgroundColor: "rgba(9,12,20,0.22)" }]} />
            )}
          </View>
        </Pressable>
      );
    }

    return (
      <Pressable
        key={idx}
        onPress={() => onAction(slide.action_target)}
        style={({ pressed }) => [
          getPresetCardStyle(block.style_preset, tokens, borderCol),
          {
            width: slideWidth,
            opacity: pressed ? 0.94 : 1,
            borderRadius: fullBleed || isFullBleedHero ? 0 : tokens.radius + 4,
            backgroundColor: "#0F131A",
            borderWidth: 0,
            padding: 0,
            overflow: "hidden",
            minHeight: isFullBleedHero ? 268 : 204,
            justifyContent: "flex-end",
            position: "relative",
          },
        ]}
      >
        {heroSrc ? (
          <Image source={heroSrc} cachePolicy="memory-disk" contentFit={imageFit} contentPosition={imageFocal} style={StyleSheet.absoluteFill} />
        ) : null}
        <HeroScrimOverlay fullBleed={isFullBleedHero} />
        <View style={{ padding: isFullBleedHero ? 20 : 18, gap: 8 }}>
          {badge !== "" && (
            <View style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 }}>
              <Text style={{ fontSize: 10.5, fontWeight: "800", color: pickContrastInk(accent), letterSpacing: 0.5 }}>{badge}</Text>
            </View>
          )}
          <Text style={{ fontSize: (isFullBleedHero ? 25 : 21) * ov.fontScale, fontWeight: "800", color: ov.textColor || "#FFFFFF", lineHeight: (isFullBleedHero ? 31 : 27) * ov.fontScale, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
            {title}
          </Text>
          {subtitle !== "" && (
            <Text style={{ fontSize: 13.5 * ov.fontScale, color: ov.textColor || "rgba(255,255,255,0.9)", lineHeight: 19 * ov.fontScale, textAlign: ov.textAlign }}>{subtitle}</Text>
          )}
          {ctaLabel !== "" && (
            <View style={{ alignSelf: "flex-start", backgroundColor: "#FFFFFF", paddingHorizontal: 15, paddingVertical: 9, borderRadius: 999, marginTop: 4 }}>
              <Text style={{ fontSize: 12.5, fontWeight: "800", color: "#0F172A" }}>{ctaLabel} →</Text>
            </View>
          )}
        </View>
      </Pressable>
    );
  };

  if (slides.length <= 1) {
    return (
      <View style={isFullBleedHero && !fullBleed ? { marginHorizontal: -screenHorizPad } : undefined}>
        {renderSingleSlide(slides[0], 0)}
      </View>
    );
  }

  return (
    <View style={[{ gap: 8 }, isFullBleedHero && !fullBleed ? { marginHorizontal: -screenHorizPad } : undefined]}>
      <FlatList
        horizontal
        pagingEnabled
        showsHorizontalScrollIndicator={false}
        data={slides}
        keyExtractor={(_, idx) => block.id + "-slide-" + idx}
        renderItem={({ item, index }) => renderSingleSlide(item, index)}
        onMomentumScrollEnd={(ev) => {
          const idx = Math.round(ev.nativeEvent.contentOffset.x / Math.max(1, slideWidth));
          setActiveIdx(Math.max(0, Math.min(slides.length - 1, idx)));
        }}
      />
      <View style={{ flexDirection: "row", justifyContent: "center", alignItems: "center", gap: 6 }}>
        {slides.map((_, idx) => (
          <View
            key={idx}
            style={{
              width: idx === activeIdx ? 18 : 6,
              height: 6,
              borderRadius: 999,
              backgroundColor: idx === activeIdx ? accent : borderCol,
            }}
          />
        ))}
      </View>
    </View>
  );
}

function RichTextBlock({ block, accent }: { block: ScreenBlock; accent: string }) {
  const tokens = useThemeTokens();
  const ov = resolveBlockVisualOverrides(block, tokens);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.09)";
  const wpPageSlug = typeof block.props?.wp_page_slug === "string" ? block.props.wp_page_slug.trim() : "";
  const staticBody = typeof block.props?.body === "string" ? block.props.body : "";
  const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
  const [syncedBody, setSyncedBody] = useState("");

  useEffect(() => {
    let active = true;
    if (!wpPageSlug || isOfflineSource()) {
      setSyncedBody("");
      return;
    }
    void fetchWordPressPageBySlug(wpPageSlug)
      .then((pg) => {
        if (active && pg?.content?.rendered) {
          setSyncedBody(stripHtml(pg.content.rendered));
        }
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [wpPageSlug]);

  const contentText = syncedBody || staticBody;
  const lines = contentText.split(/\r?\n/);

  const renderInline = (line: string, keyPrefix: string) => {
    const parts = line.split(/(\*\*[^*]+\*\*|\*[^*]+\*|\[[^\]]+\]\(https?:\/\/[^)]+\))/g);
    return parts.map((tok, idx) => {
      if (tok.startsWith("**") && tok.endsWith("**") && tok.length > 4) {
        return <Text key={keyPrefix + "-" + idx} style={{ fontWeight: "700", color: ov.textColor || tokens.text }}>{tok.slice(2, -2)}</Text>;
      }
      if (tok.startsWith("*") && tok.endsWith("*") && tok.length > 2) {
        return <Text key={keyPrefix + "-" + idx} style={{ fontStyle: "italic" }}>{tok.slice(1, -1)}</Text>;
      }
      const lm = tok.match(/^\[([^\]]+)\]\((https?:\/\/[^)]+)\)$/);
      if (lm) {
        return (
          <Text
            key={keyPrefix + "-" + idx}
            onPress={() => void WebBrowser.openBrowserAsync(lm[2]).catch(() => {})}
            style={{ color: accent, fontWeight: "600", textDecorationLine: "underline" }}
          >
            {lm[1]}
          </Text>
        );
      }
      return <React.Fragment key={keyPrefix + "-" + idx}>{tok}</React.Fragment>;
    });
  };

  return (
    <View style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 7 }]}>
      <Text style={{ fontSize: 16 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
        {block.title}
      </Text>
      {subtitle !== "" && (
        <Text style={{ fontSize: 13 * ov.fontScale, fontWeight: "600", color: accent, textAlign: ov.textAlign }}>{subtitle}</Text>
      )}
      {contentText !== "" && (
        <View style={{ gap: 6 }}>
          {lines.map((rawLine, idx) => {
            const line = rawLine.trim();
            if (!line) return <View key={idx} style={{ height: 4 }} />;
            if (line.startsWith("## ")) {
              return (
                <Text key={idx} style={{ fontSize: 15 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, marginTop: 2, textAlign: ov.textAlign }}>
                  {renderInline(line.slice(3), "h-" + idx)}
                </Text>
              );
            }
            if (line.startsWith("- ") || line.startsWith("• ")) {
              return (
                <View key={idx} style={{ flexDirection: "row", gap: 6 }}>
                  <Text style={{ color: accent, fontWeight: "800", fontSize: 13.5 * ov.fontScale }}>•</Text>
                  <Text style={{ flex: 1, fontSize: 13.5 * ov.fontScale, color: ov.textColor || tokens.muted, lineHeight: 20 * ov.fontScale, textAlign: ov.textAlign }}>
                    {renderInline(line.slice(2), "li-" + idx)}
                  </Text>
                </View>
              );
            }
            return (
              <Text key={idx} style={{ fontSize: 13.5 * ov.fontScale, color: ov.textColor || tokens.muted, lineHeight: 21 * ov.fontScale, textAlign: ov.textAlign }}>
                {renderInline(line, "p-" + idx)}
              </Text>
            );
          })}
        </View>
      )}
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
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)" : "rgba(15,23,42,0.08)";
  const accentHex6 = normalizeHex6(accent, tokens.accent);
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

  const toInitials = (name: string) =>
    (name || "C")
      .trim()
      .split(/\s+/)
      .map((w) => w[0] || "")
      .join("")
      .slice(0, 2)
      .toUpperCase();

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
    const avgLive = (liveReviews.reduce((s, r) => s + Math.min(5, Math.max(1, r.rating || 5)), 0) / Math.max(1, liveReviews.length)).toFixed(1);
    return (
      <View style={{ gap: 9 }}>
        <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
          <Text style={{ fontSize: 15 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont }}>{block.title}</Text>
          <View style={{ flexDirection: "row", alignItems: "center", gap: 4, backgroundColor: accentHex6 + "18", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 999 }}>
            <Ionicons name="star" size={11} color="#F59E0B" />
            <Text style={{ fontSize: 11, fontWeight: "700", color: accent }}>{avgLive} · Verified Customer Reviews</Text>
          </View>
        </View>
        <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
          {liveReviews.map((rev) => (
            <View
              key={rev.id}
              style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { width: 242, padding: 13, gap: 7 }]}
            >
              <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                <View style={{ width: 30, height: 30, borderRadius: 15, backgroundColor: accentHex6 + "22", alignItems: "center", justifyContent: "center" }}>
                  <Text style={{ fontSize: 11, fontWeight: "800", color: accent }}>{toInitials(rev.reviewer)}</Text>
                </View>
                <View style={{ flex: 1 }}>
                  <Text style={{ fontSize: 12.5, fontWeight: "700", color: ov.textColor || tokens.text }} numberOfLines={1}>
                    {rev.reviewer}{rev.verified === true ? " · Verified" : ""}
                  </Text>
                  <Text style={{ fontSize: 10.5, color: tokens.muted }}>
                    {rev.date_created ? rev.date_created.slice(0, 10) : "Recent"}
                  </Text>
                </View>
              </View>
              <Text style={{ color: "#F59E0B", fontSize: 12, fontWeight: "800" }}>
                {"★".repeat(Math.min(5, Math.max(1, rev.rating || 5)))}
              </Text>
              <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, lineHeight: 18, textAlign: ov.textAlign }} numberOfLines={4}>
                {rev.review}
              </Text>
            </View>
          ))}
        </ScrollView>
      </View>
    );
  }

  // Offline / custom typed quotes ONLY — NEVER fabricate a "Verified" badge on manually typed quotes!
  const customReviews = Array.isArray(block.props?.reviews)
    ? (block.props.reviews as Array<{ author?: string; rating?: number; quote?: string; review?: string; text?: string; date?: string }>)
    : [];
  if (customReviews.length === 0) return null;
  const avgCustom = (customReviews.reduce((s, r) => s + Math.min(5, Math.max(1, r.rating || 5)), 0) / Math.max(1, customReviews.length)).toFixed(1);
  return (
    <View style={{ gap: 9 }}>
      <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
        <Text style={{ fontSize: 15 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont }}>{block.title}</Text>
        <View style={{ flexDirection: "row", alignItems: "center", gap: 4, backgroundColor: accentHex6 + "18", paddingHorizontal: 8, paddingVertical: 3, borderRadius: 999 }}>
          <Ionicons name="star" size={11} color="#F59E0B" />
          <Text style={{ fontSize: 11, fontWeight: "700", color: accent }}>{avgCustom} · Customer Reviews</Text>
        </View>
      </View>
      <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 10 }}>
        {customReviews.map((rev, idx) => (
          <View
            key={idx}
            style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { width: 236, padding: 13, gap: 7 }]}
          >
            <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
              <View style={{ width: 30, height: 30, borderRadius: 15, backgroundColor: accentHex6 + "22", alignItems: "center", justifyContent: "center" }}>
                <Text style={{ fontSize: 11, fontWeight: "800", color: accent }}>{toInitials(rev.author || "Customer")}</Text>
              </View>
              <View style={{ flex: 1 }}>
                <Text style={{ fontSize: 12.5, fontWeight: "700", color: ov.textColor || tokens.text }} numberOfLines={1}>
                  {rev.author || "Customer"}
                </Text>
                <Text style={{ fontSize: 10.5, color: tokens.muted }}>
                  {rev.date || (idx === 0 ? "2 days ago" : "1 week ago")}
                </Text>
              </View>
            </View>
            <Text style={{ color: "#F59E0B", fontSize: 12, fontWeight: "800" }}>
              {"★".repeat(Math.min(5, Math.max(1, rev.rating || 5)))}
            </Text>
            <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, lineHeight: 18, textAlign: ov.textAlign }}>
              {rev.quote || rev.review || rev.text || ""}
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
          <Text style={{ fontSize: 12.5, color: isError ? tokens.errorText : "#059669", fontWeight: "600" }}>
            {feedback}
          </Text>
        </View>
)}
      <Pressable
        disabled={busy}
        onPress={() => void handleSubmit()}
        style={{
          backgroundColor: accent,
          opacity: busy ? 0.45 : 1,
          paddingVertical: 12,
          borderRadius: tokens.radius,
          borderCurve: "continuous",
          alignItems: "center",
        }}
      >
        <Text style={{ color: pickContrastInk(accent), fontSize: 14, fontWeight: "700" }}>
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
          <UnifiedProductCard
            key={item.id}
            item={item}
            accent={accent}
            imageHeight={116}
            recyclingPrefix="inl-p"
            cardStyle={{ width: "47%%" }}
          />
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
