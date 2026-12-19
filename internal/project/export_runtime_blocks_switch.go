package project

const blockRendererTmplSwitch = `export function BlockRenderer({
  blocks,
  onScrollHideFab,
}: {
  blocks: ScreenBlock[];
  onScrollHideFab?: (hidden: boolean) => void;
}) {
  const router = useRouter();
  const { width } = useWindowDimensions();
  const tokens = useThemeTokens();
  const { addToCart, isWishlisted, toggleWishlist, itemCount, lang, recentProducts } = useStore();
  const lastScrollYRef = useRef(0);
  const handleScroll = useCallback(
    (e: NativeSyntheticEvent<NativeScrollEvent>) => {
      if (!onScrollHideFab) return;
      const y = e.nativeEvent.contentOffset.y;
      const dy = y - lastScrollYRef.current;
      if (y <= 12) {
        onScrollHideFab(false);
      } else if (dy > 14) {
        onScrollHideFab(true);
      } else if (dy < -10) {
        onScrollHideFab(false);
      }
      lastScrollYRef.current = y;
    },
    [onScrollHideFab]
);
  const isTablet = width >= 600;
  const visibleBlocks = useMemo(() => blocks.filter((b) => b.visible), [blocks]);

  // Identify primary virtualized list block (product_grid or posts_feed) to avoid nested ScrollView warnings
  const listBlockIdx = visibleBlocks.findIndex((b) => b.type === "product_grid" || b.type === "posts_feed");
  const primaryListBlock = listBlockIdx >= 0 ? visibleBlocks[listBlockIdx]: null;
  const headerBlocks = listBlockIdx >= 0 ? visibleBlocks.slice(0, listBlockIdx): visibleBlocks;
  const footerBlocks = listBlockIdx >= 0 ? visibleBlocks.slice(listBlockIdx + 1): [];

  // Shared catalog/feed filter state
  const [selectedCategory, setSelectedCategory] = useState<number | null>(null);
  const [sortIdx, setSortIdx] = useState(0);
  const [onSaleOnly, setOnSaleOnly] = useState(false);
  const [inStockOnly, setInStockOnly] = useState(false);

  // Paginated product state
  const [products, setProducts] = useState<StoreProduct[]>([]);
  const [prodPage, setProdPage] = useState(1);
  const [prodHasMore, setProdHasMore] = useState(false);
  const [prodTotal, setProdTotal] = useState(0);
  const [prodLoading, setProdLoading] = useState(false);
  const [prodRefreshing, setProdRefreshing] = useState(false);
  const [prodError, setProdError] = useState("");
  const loadingMoreRef = useRef(false);

  // Paginated posts state
  const [posts, setPosts] = useState<WordPressPost[]>([]);
  const [postPage, setPostPage] = useState(1);
  const [postHasMore, setPostHasMore] = useState(false);
  const [postLoading, setPostLoading] = useState(false);
  const [postRefreshing, setPostRefreshing] = useState(false);
  const [postError, setPostError] = useState("");

  const activeSort = SORT_OPTIONS[sortIdx] || SORT_OPTIONS[0];
  const isProductList = primaryListBlock?.type === "product_grid";
  const isPostsList = primaryListBlock?.type === "posts_feed";

  const loadProducts = useCallback(
    async (pageNum: number, reset: boolean) => {
      if (!isProductList) return;
      if (loadingMoreRef.current && !reset) return;
      if (isOfflineSource()) {
        setProducts(SAMPLE_PRODUCTS);
        setProdHasMore(false);
        setProdTotal(SAMPLE_PRODUCTS.length);
        return;
      }
      loadingMoreRef.current = true;
      if (reset) setProdLoading(true);
      setProdError("");
      try {
        const binding = (primaryListBlock?.data_binding || "").toLowerCase();
        const bindFeatured = binding === "woo:featured";
        const bindOnSale = binding === "woo:on_sale";
        const bindNewest = binding === "woo:newest";
        const bindRecent = binding === "woo:recent_viewed";
        const effOrderby = bindNewest && sortIdx === 0 ? "date": activeSort.orderby;
        const effOrder = bindNewest && sortIdx === 0 ? "desc": activeSort.order;
        const res = await fetchStoreProductsPage({
          page: pageNum,
          perPage: 20,
          category: selectedCategory ?? undefined,
          orderby: effOrderby,
          order: effOrder,
          featured: bindFeatured || undefined,
          onSale: onSaleOnly || bindOnSale || undefined,
          inStock: inStockOnly || undefined,
          include: bindRecent && recentProducts.length > 0 ? recentProducts: undefined,
          lang,
        });
        setProducts((prev) => (reset ? res.items: [...prev,...res.items]));
        setProdPage(res.page);
        setProdHasMore(res.hasMore);
        setProdTotal(res.total);
        if (pageNum === 1 && res.items.length > 0 && !selectedCategory && !onSaleOnly && !inStockOnly) {
          void cacheProductsPageOffline(res.items);
        }
      } catch (err) {
        if (pageNum === 1) {
          const cached = await getCachedProductsPageOffline();
          if (cached.length > 0) {
            setProducts(cached);
            setProdHasMore(false);
            setProdTotal(cached.length);
            setProdError("");
            return;
          }
        }
        setProdError(err instanceof Error ? err.message: "Could not load catalog.");
      } finally {
        loadingMoreRef.current = false;
        setProdLoading(false);
        setProdRefreshing(false);
      }
    },
    [isProductList, primaryListBlock?.data_binding, sortIdx, selectedCategory, activeSort.orderby, activeSort.order, onSaleOnly, inStockOnly, recentProducts, lang]
);

  const loadPosts = useCallback(
    async (pageNum: number, reset: boolean) => {
      if (!isPostsList) return;
      if (loadingMoreRef.current && !reset) return;
      if (isOfflineSource()) {
        setPosts(SAMPLE_POSTS);
        setPostHasMore(false);
        return;
      }
      loadingMoreRef.current = true;
      if (reset) setPostLoading(true);
      setPostError("");
      try {
        const res = await fetchWordPressPostsPage({
          page: pageNum,
          perPage: 10,
          category: selectedCategory ?? undefined,
          lang,
        });
        setPosts((prev) => (reset ? res.items: [...prev,...res.items]));
        setPostPage(res.page);
        setPostHasMore(res.hasMore);
      } catch (err) {
        setPostError(err instanceof Error ? err.message: "Could not load posts.");
      } finally {
        loadingMoreRef.current = false;
        setPostLoading(false);
        setPostRefreshing(false);
      }
    },
    [isPostsList, selectedCategory, lang]
);

  useEffect(() => {
    if (isProductList) {
      void loadProducts(1, true);
    } else if (isPostsList) {
      void loadPosts(1, true);
    }
  }, [isProductList, isPostsList, loadProducts, loadPosts]);

  const firstTabForKind = (kind: "product" | "post"): string => {
    const tabIds = (schema.bottom_tabs || []).map((t) => t.screen_id);
    const matching = (schema.screens || []).find(
      (s) =>
        s.kind !== "detail" &&
        tabIds.includes(s.id) &&
        (s.blocks || []).some((b) => (kind === "product" ? b.type === "product_grid": b.type === "posts_feed"))
);
    if (matching) {
      return "/(tabs)/" + (matching.id === "home" ? "": matching.id);
    }
    return "/(tabs)/";
  };

  // Route actions strictly to positive integer IDs or the real matching catalog/feed tab.
  const handleAction = async (action?: { type: string; target?: string }) => {
    if (!action || action.type === "none") return;
    const rawTarget = (action.target || "").trim();
    if (action.type === "open_screen" && rawTarget) {
      router.push(("/(tabs)/" + (rawTarget === "home" ? "": rawTarget)) as never);
    } else if (action.type === "open_product") {
      if (/^\d+$/.test(rawTarget) && parseInt(rawTarget, 10) > 0) {
        router.push(("/product/" + rawTarget) as never);
      } else {
        router.push(firstTabForKind("product") as never);
      }
    } else if (action.type === "open_post") {
      if (/^\d+$/.test(rawTarget) && parseInt(rawTarget, 10) > 0) {
        router.push(("/post/" + rawTarget) as never);
      } else {
        router.push(firstTabForKind("post") as never);
      }
    } else if (action.type === "add_to_cart") {
      if (/^\d+$/.test(rawTarget) && parseInt(rawTarget, 10) > 0) {
        try {
          await addToCart(parseInt(rawTarget, 10), 1);
          triggerImpact();
        } catch {
          // Handled in StoreContext cartError
        }
      } else {
        router.push(firstTabForKind("product") as never);
      }
    } else if (action.type === "open_url" && rawTarget) {
      if (rawTarget === "/checkout") {
        triggerImpact();
        router.push("/checkout" as never);
        return;
      }
      const base = (schema.source?.wp_url || "").replace(/\/+$/, "");
      const target = rawTarget.startsWith("http") ? rawTarget: base + rawTarget;
      if (target.startsWith("http")) {
        await WebBrowser.openBrowserAsync(target);
      }
    }
  };

  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";

  const renderStaticBlock = (block: ScreenBlock) => {
    const accent = block.accent || tokens.accent;

    if (block.type === "hero_slider") {
      const badge = typeof block.props?.badge === "string" ? block.props.badge: "";
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle: "";
      const ctaLabel = typeof block.props?.cta_label === "string" ? block.props.cta_label: "Explore";
      const imageUrl = typeof block.props?.image_url === "string" ? block.props.image_url.trim(): "";
      const photoKey = typeof block.props?.photo === "string" ? block.props.photo.trim(): "";
      const heroSrc = resolveBlockImageSource(imageUrl, photoKey, schema.starter_kit || "hero-desk");
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction(block.action)}
          style={({ pressed }) => [
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              opacity: pressed ? 0.94: 1,
              borderRadius: tokens.radius + 4,
              backgroundColor: accent,
              borderWidth: 0,
              padding: 0,
              overflow: "hidden",
              minHeight: 196,
              justifyContent: "flex-end",
              position: "relative",
            },
          ]}
        >
          {heroSrc ? (
            <Image source={heroSrc} contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
          <View style={{ backgroundColor: "rgba(9,14,23,0.52)", padding: 18, gap: 8 }}>
            {badge !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: "rgba(255,255,255,0.22)", paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 }}>
                <Text style={{ fontSize: 10.5, fontWeight: "800", color: "#FFFFFF", letterSpacing: 0.5 }}>{badge}</Text>
              </View>
)}
            <Text style={{ fontSize: 21, fontWeight: "800", color: "#FFFFFF", lineHeight: 27, fontFamily: tokens.headingFont }}>
              {block.title}
            </Text>
            {subtitle !== "" && (
              <Text style={{ fontSize: 13.5, color: "rgba(255,255,255,0.9)", lineHeight: 19 }}>{subtitle}</Text>
)}
            {ctaLabel !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: "#FFFFFF", paddingHorizontal: 15, paddingVertical: 9, borderRadius: 999, marginTop: 4 }}>
                <Text style={{ fontSize: 12.5, fontWeight: "800", color: accent }}>{ctaLabel}</Text>
              </View>
)}
          </View>
        </Pressable>
);
    }

    if (block.type === "cta_banner") {
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle: "";
      const ctaLabel = typeof block.props?.cta_label === "string" ? block.props.cta_label: "";
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction(block.action)}
          style={({ pressed }) => [
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              opacity: pressed ? 0.92: 1,
              gap: 8,
            },
          ]}
        >
          <Text style={{ fontSize: 16.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          {subtitle !== "" && <Text style={{ fontSize: 13, color: tokens.muted, lineHeight: 19 }}>{subtitle}</Text>}
          {ctaLabel !== "" && (
            <View style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999, marginTop: 2 }}>
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: "#FFFFFF" }}>{ctaLabel}</Text>
            </View>
)}
        </Pressable>
);
    }

    if (block.type === "feature_cards") {
      const items = Array.isArray(block.props?.items)
        ? (block.props.items as Array<{ title?: string; meta?: string; desc?: string }>)
: [];
      return (
        <View key={block.id} style={{ gap: 8 }}>
          <Text style={{ fontSize: 15.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <View style={{ gap: 8 }}>
            {items.map((item, idx) => (
              <Pressable
                key={idx}
                onPress={() => void handleAction(block.action)}
                style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 4 }]}
              >
                <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                  <Text style={{ flex: 1, fontSize: 14.5, fontWeight: "700", color: tokens.text }}>{item.title || block.title}</Text>
                  {item.meta ? (
                    <Text style={{ fontSize: 12, fontWeight: "700", color: accent }}>{item.meta}</Text>
): null}
                </View>
                {item.desc ? <Text style={{ fontSize: 12.5, color: tokens.muted, lineHeight: 18 }}>{item.desc}</Text>: null}
              </Pressable>
))}
          </View>
        </View>
);
    }

    if (block.type === "contact_form") {
      return <ContactFormBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "rich_text") {
      const body = typeof block.props?.body === "string" ? block.props.body: "";
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle: "";
      return (
        <View key={block.id} style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 6 }]}>
          <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          {subtitle !== "" && <Text style={{ fontSize: 13, fontWeight: "600", color: accent }}>{subtitle}</Text>}
          {body !== "" && <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 21 }}>{body}</Text>}
        </View>
);
    }

    if (block.type === "web_embed") {
      return <WebEmbedBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "product_grid") {
      return <InlineProductGridBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "posts_feed") {
      return <InlinePostsFeedBlock key={block.id} block={block} />;
    }

    if (block.type === "product_detail") {
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction({ type: "open_product", target: block.action?.target })}
          style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 4 }]}
        >
          <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <Text style={{ fontSize: 12.5, color: tokens.muted }}>Select any product to view gallery, variants, and reviews.</Text>
        </Pressable>
);
    }

    if (block.type === "post_detail") {
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction({ type: "open_post", target: block.action?.target })}
          style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 4 }]}
        >
          <Text style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <Text style={{ fontSize: 12.5, color: tokens.muted }}>Select any article to open the full native reader.</Text>
        </Pressable>
);
    }

    if (block.type === "bento_grid") {
      return (
        <BentoGridBlock
          key={block.id}
          block={block}
          accent={accent}
          isTablet={isTablet}
          onFallbackAction={() => void handleAction(block.action)}
        />
);
    }

    if (block.type === "category_strip" || block.type === "categories_bar") {
      return (
        <CategoriesBarBlock
          key={block.id}
          block={block}
          accent={accent}
          selectedCategory={selectedCategory}
          onSelectCategory={primaryListBlock ? (id) => setSelectedCategory(id): undefined}
          onNavigate={() => void handleAction(block.action)}
        />
);
    }

    if (block.type === "flash_sale_countdown") {
      return (
        <FlashSaleCountdownBlock
          key={block.id}
          block={block}
          accent={accent}
          onPress={() => void handleAction(block.action)}
        />
);
    }

    if (block.type === "search_bar") {
      return <SearchBarBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "cart_summary") {
      return <CartSummaryBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "announcement_bar") {
      return <AnnouncementBarBlock key={block.id} block={block} accent={accent} onPress={() => void handleAction(block.action)} />;
    }

    if (block.type === "product_carousel") {
      return <ProductCarouselBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "stories_bar") {
      return <StoriesBarBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "tabbed_feed") {
      return <TabbedFeedBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "promo_banner_grid") {
      const layout = block.props?.layout === "1-up" ? "1-up": "2-up";
      const banners = Array.isArray(block.props?.banners)
        ? (block.props.banners as Array<{ badge?: string; title?: string; subtitle?: string; cta?: string; photo?: string; image_url?: string }>)
: [
            { badge: "LIMITED", title: "Desk Essentials", subtitle: "Up to 25%% off", photo: "keyboard" },
            { badge: "SPONSOR", title: "Studio Audio", subtitle: "Free 2-day shipping", photo: "headphones" },
          ];
      const shown = layout === "1-up" ? banners.slice(0, 1): banners.slice(0, 2);
      return (
        <View key={block.id} style={{ flexDirection: layout === "1-up" ? "column": "row", gap: 10 }}>
          {shown.map((bn, idx) => {
            const imgSrc = resolveBlockImageSource(bn.image_url, bn.photo, idx === 0 ? "keyboard": "headphones");
            return (
            <Pressable
              key={idx}
              onPress={() => void handleAction(block.action)}
              style={[
                getPresetCardStyle(block.style_preset, tokens, borderCol),
                {
                  flex: 1,
                  minHeight: layout === "1-up" ? 132: 124,
                  backgroundColor: idx === 0 ? accent: "#161B26",
                  borderColor: idx === 0 ? accent: borderCol,
                  padding: 0,
                  overflow: "hidden",
                  justifyContent: "flex-end",
                  position: "relative",
                },
              ]}
            >
              {imgSrc ? (
                <Image source={imgSrc} contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
              <View style={{ backgroundColor: "rgba(9,14,23,0.58)", padding: 12, gap: 3 }}>
                <Text style={{ fontSize: 10, fontWeight: "800", color: "rgba(255,255,255,0.88)" }}>
                  {bn.badge || "PROMO"}
                </Text>
                <Text style={{ fontSize: 14.5, fontWeight: "700", color: "#FFFFFF", fontFamily: tokens.headingFont }}>
                  {bn.title || block.title}
                </Text>
                {bn.subtitle ? (
                  <Text style={{ fontSize: 12, color: "rgba(255,255,255,0.86)" }}>
                    {bn.subtitle}
                  </Text>
): null}
              </View>
            </Pressable>
);
          })}
        </View>
);
    }

    if (block.type === "brand_strip") {
      const brands = Array.isArray(block.props?.brands)
        ? (block.props.brands as string[])
: ["Nordic", "Kova", "Aether", "Loom", "Solis"];
      return (
        <View key={block.id} style={{ gap: 8 }}>
          <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text }}>{block.title}</Text>
          <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
            {brands.map((br) => (
              <Pressable
                key={br}
                onPress={() => void handleAction(block.action)}
                style={{
                  paddingHorizontal: 14,
                  paddingVertical: 8,
                  borderRadius: 999,
                  backgroundColor: tokens.card,
                  borderWidth: 1,
                  borderColor: borderCol,
                }}
              >
                <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.text }}>{br}</Text>
              </Pressable>
))}
          </ScrollView>
        </View>
);
    }

    if (block.type === "reviews_carousel") {
      return <ReviewsCarouselBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "video_spotlight") {
      const videoUrl = typeof block.props?.video_url === "string" ? block.props.video_url.trim(): "";
      const safeUrl = videoUrl.startsWith("https://") || videoUrl.startsWith("http://") ? videoUrl: "";
      const posterUrl = typeof block.props?.image_url === "string" ? block.props.image_url.trim(): "";
      const photoKey = typeof block.props?.photo === "string" ? block.props.photo.trim(): "";
      const posterSrc = resolveBlockImageSource(posterUrl, photoKey, "editorial");
      return (
        <Pressable
          key={block.id}
          disabled={!safeUrl}
          onPress={() => {
            if (safeUrl) {
              void WebBrowser.openBrowserAsync(safeUrl);
            }
          }}
          style={[
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              backgroundColor: "#0F172A",
              borderWidth: 0,
              padding: 0,
              minHeight: 156,
              overflow: "hidden",
              justifyContent: "flex-end",
              position: "relative",
            },
          ]}
        >
          {posterSrc ? (
            <Image source={posterSrc} contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
          <View style={{ backgroundColor: "rgba(9,14,23,0.66)", padding: 18, gap: 6 }}>
            <Text style={{ fontSize: 10.5, fontWeight: "800", color: "#38BDF8" }}>
              {typeof block.props?.badge === "string" ? block.props.badge: "VIDEO"} · {typeof block.props?.duration === "string" ? block.props.duration: "1:45"}
            </Text>
            <Text style={{ fontSize: 16, fontWeight: "800", color: "#FFFFFF", fontFamily: tokens.headingFont }}>{block.title}</Text>
            {typeof block.props?.subtitle === "string" && (
              <Text style={{ fontSize: 12.5, color: "rgba(255,255,255,0.84)" }}>{block.props.subtitle}</Text>
)}
            <View style={{ alignSelf: "flex-start", backgroundColor: safeUrl ? accent: "rgba(148,163,184,0.45)", paddingHorizontal: 14, paddingVertical: 7, borderRadius: 999, marginTop: 4 }}>
              <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>
                {safeUrl ? "Watch Video": "Add Video URL in Studio"}
              </Text>
            </View>
          </View>
        </Pressable>
);
    }

    if (block.type === "trust_strip") {
      const items = Array.isArray(block.props?.items)
        ? (block.props.items as Array<{ label?: string; sub?: string }>)
: [
            { label: "Free Shipping", sub: "Over $75" },
            { label: "30-Day Returns", sub: "Hassle-free" },
            { label: "Support 9-6", sub: "Live chat" },
          ];
      return (
        <View
          key={block.id}
          style={[
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              flexDirection: "row",
              gap: 8,
            },
          ]}
        >
          {items.slice(0, 3).map((it, idx) => (
            <View key={idx} style={{ flex: 1, alignItems: "center", gap: 2 }}>
              <Text style={{ fontSize: 12, fontWeight: "700", color: tokens.text, textAlign: "center" }}>{it.label}</Text>
              {it.sub ? <Text style={{ fontSize: 10.5, color: tokens.muted, textAlign: "center" }}>{it.sub}</Text>: null}
            </View>
))}
        </View>
);
    }

    if (block.type === "spacer_divider") {
      const sz = block.props?.size === "sm" ? 10: block.props?.size === "lg" ? 28: 18;
      const showLine = block.props?.show_divider !== false;
      return (
        <View key={block.id} style={{ paddingVertical: sz / 2 }}>
          {showLine && <View style={{ height: 1, backgroundColor: borderCol }} />}
        </View>
);
    }

    if (block.type === "checkout_handoff") {
      if (itemCount === 0) {
        return null;
      }
      const rawNote = typeof block.props?.note === "string" ? block.props.note : "";
      const shopperNote =
        rawNote && !/woocommerce store api|authenticated woocommerce/i.test(rawNote)
          ? rawNote
          : "Secure checkout with full card, wallet & coupon support.";
      return (
        <Pressable
          key={block.id}
          onPress={() => {
            triggerImpact();
            router.push("/checkout" as never);
          }}
          style={({ pressed }) => ({
            opacity: pressed ? 0.9: 1,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            backgroundColor: accent,
            padding: 16,
            gap: 4,
            alignItems: "center",
          })}
        >
          <Text style={{ color: "#FFFFFF", fontSize: 15, fontWeight: "700" }}>
            {typeof block.props?.button_label === "string" ? block.props.button_label: block.title || "Proceed to Checkout"}
          </Text>
          <Text style={{ color: "rgba(255,255,255,0.88)", fontSize: 11.5, textAlign: "center" }}>{shopperNote}</Text>
        </Pressable>
);
    }

`
