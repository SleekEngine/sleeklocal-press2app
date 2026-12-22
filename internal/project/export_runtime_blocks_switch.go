package project

const blockRendererTmplSwitch = `export function BlockRenderer({
  blocks,
  initialCategoryId = null,
  onScrollHideFab,
}: {
  blocks: ScreenBlock[];
  initialCategoryId?: number | null;
  onScrollHideFab?: (hidden: boolean) => void;
}) {
  const router = useRouter();
  const { width } = useWindowDimensions();
  const tokens = useThemeTokens();
  const { openDrawer } = useAppDrawer();
  const { gdprEnabled, openConsentPreferences } = useCompliance();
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
  const [selectedCategory, setSelectedCategory] = useState<number | null>(initialCategoryId);
  const [sortIdx, setSortIdx] = useState(0);
  const [onSaleOnly, setOnSaleOnly] = useState(false);
  const [inStockOnly, setInStockOnly] = useState(false);

  useEffect(() => {
    if (initialCategoryId !== null && initialCategoryId !== undefined) {
      setSelectedCategory(initialCategoryId);
    }
  }, [initialCategoryId]);

  // Paginated product state
  const [products, setProducts] = useState<StoreProduct[]>([]);
  const [prodPage, setProdPage] = useState(1);
  const [prodTotalPages, setProdTotalPages] = useState(1);
  const [prodHasMore, setProdHasMore] = useState(false);
  const [prodTotal, setProdTotal] = useState(0);
  const [prodLoading, setProdLoading] = useState(false);
  const [prodLoadingMore, setProdLoadingMore] = useState(false);
  const [prodRefreshing, setProdRefreshing] = useState(false);
  const [prodError, setProdError] = useState("");
  const loadingMoreRef = useRef(false);
  const prodAbortRef = useRef<AbortController | null>(null);
  const listRef = useRef<{ scrollToOffset?: (opts: { offset: number; animated?: boolean }) => void } | null>(null);

  // Paginated posts state
  const [posts, setPosts] = useState<WordPressPost[]>([]);
  const [postPage, setPostPage] = useState(1);
  const [postTotalPages, setPostTotalPages] = useState(1);
  const [postTotal, setPostTotal] = useState(0);
  const [postHasMore, setPostHasMore] = useState(false);
  const [postLoading, setPostLoading] = useState(false);
  const [postLoadingMore, setPostLoadingMore] = useState(false);
  const [postRefreshing, setPostRefreshing] = useState(false);
  const [postError, setPostError] = useState("");

  const activeSort = SORT_OPTIONS[sortIdx] || SORT_OPTIONS[0];
  const isProductList = primaryListBlock?.type === "product_grid";
  const isPostsList = primaryListBlock?.type === "posts_feed";
  const rawPagStyle = typeof primaryListBlock?.props?.pagination_style === "string" ? primaryListBlock.props.pagination_style : "infinite";
  const paginationStyle: "infinite" | "load_more" | "numbered" =
    rawPagStyle === "load_more" || rawPagStyle === "numbered" ? rawPagStyle : "infinite";
  const rawPerPage = typeof primaryListBlock?.props?.per_page === "number" ? primaryListBlock.props.per_page : 0;
  const prodPerPage = rawPerPage >= 4 && rawPerPage <= 40 ? Math.round(rawPerPage) : 20;
  const postPerPage = rawPerPage >= 4 && rawPerPage <= 40 ? Math.round(rawPerPage) : 10;

  const loadProducts = useCallback(
    async (pageNum: number, reset: boolean) => {
      if (!isProductList) return;
      if (loadingMoreRef.current && !reset) return;
      if (isOfflineSource()) {
        setProducts(SAMPLE_PRODUCTS);
        setProdPage(1);
        setProdTotalPages(1);
        setProdHasMore(false);
        setProdTotal(SAMPLE_PRODUCTS.length);
        return;
      }
      if (reset && prodAbortRef.current) {
        prodAbortRef.current.abort();
      }
      const ctrl = new AbortController();
      prodAbortRef.current = ctrl;
      loadingMoreRef.current = true;
      if (reset) setProdLoading(true);
      else setProdLoadingMore(true);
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
          perPage: prodPerPage,
          category: selectedCategory ?? undefined,
          orderby: effOrderby,
          order: effOrder,
          featured: bindFeatured || undefined,
          onSale: onSaleOnly || bindOnSale || undefined,
          inStock: inStockOnly || undefined,
          include: bindRecent && recentProducts.length > 0 ? recentProducts: undefined,
          lang,
          signal: ctrl.signal,
        });
        if (ctrl.signal.aborted) return;
        setProducts((prev) => (reset ? res.items: [...prev,...res.items]));
        setProdPage(res.page);
        setProdTotalPages(Math.max(1, res.totalPages || 1));
        setProdHasMore(res.hasMore);
        setProdTotal(res.total);
        if (pageNum === 1 && res.items.length > 0 && !selectedCategory && !onSaleOnly && !inStockOnly) {
          void cacheProductsPageOffline(res.items);
        }
      } catch (err) {
        if (ctrl.signal.aborted) return;
        const hasActiveFilter = Boolean(selectedCategory || onSaleOnly || inStockOnly);
        if (pageNum === 1 && !hasActiveFilter) {
          const cached = await getCachedProductsPageOffline();
          if (cached.length > 0) {
            setProducts(cached);
            setProdPage(1);
            setProdTotalPages(1);
            setProdHasMore(false);
            setProdTotal(cached.length);
            setProdError("");
            return;
          }
        }
        setProdError(err instanceof Error ? err.message: "Could not load catalog.");
      } finally {
        if (prodAbortRef.current === ctrl) {
          loadingMoreRef.current = false;
          setProdLoading(false);
          setProdLoadingMore(false);
          setProdRefreshing(false);
        }
      }
    },
    [isProductList, primaryListBlock?.data_binding, prodPerPage, sortIdx, selectedCategory, activeSort.orderby, activeSort.order, onSaleOnly, inStockOnly, recentProducts, lang]
);

  const loadPosts = useCallback(
    async (pageNum: number, reset: boolean) => {
      if (!isPostsList) return;
      if (loadingMoreRef.current && !reset) return;
      if (isOfflineSource()) {
        setPosts(SAMPLE_POSTS);
        setPostPage(1);
        setPostTotalPages(1);
        setPostTotal(SAMPLE_POSTS.length);
        setPostHasMore(false);
        return;
      }
      loadingMoreRef.current = true;
      if (reset) setPostLoading(true);
      else setPostLoadingMore(true);
      setPostError("");
      try {
        const res = await fetchWordPressPostsPage({
          page: pageNum,
          perPage: postPerPage,
          category: selectedCategory ?? undefined,
          lang,
        });
        setPosts((prev) => (reset ? res.items: [...prev,...res.items]));
        setPostPage(res.page);
        setPostTotalPages(Math.max(1, res.totalPages || 1));
        setPostTotal(res.total);
        setPostHasMore(res.hasMore);
      } catch (err) {
        setPostError(err instanceof Error ? err.message: "Could not load posts.");
      } finally {
        loadingMoreRef.current = false;
        setPostLoading(false);
        setPostLoadingMore(false);
        setPostRefreshing(false);
      }
    },
    [isPostsList, postPerPage, selectedCategory, lang]
);

  useEffect(() => {
    if (isProductList) {
      void loadProducts(1, true);
    } else if (isPostsList) {
      void loadPosts(1, true);
    }
    return () => {
      if (prodAbortRef.current) {
        prodAbortRef.current.abort();
        prodAbortRef.current = null;
      }
    };
  }, [isProductList, isPostsList, loadProducts, loadPosts]);

  const firstTabForKind = (kind: "product" | "post"): string => {
    const rawTabs = ((schema.bottom_tabs || []) as Array<{ screen_id?: string }>);
    const tabIds = rawTabs.map((t) => t.screen_id || "").filter(Boolean);
    const matching = (schema.screens || []).find(
      (s) =>
        s.kind !== "detail" &&
        (tabIds.length === 0 || tabIds.includes(s.id)) &&
        (s.blocks || []).some((b) => (kind === "product" ? b.type === "product_grid": b.type === "posts_feed"))
    );
    if (matching) {
      return resolveTabRoute(matching.id);
    }
    return resolveTabRoute();
  };

  // Route actions strictly to positive integer IDs or the real matching catalog/feed tab.
  const handleAction = async (action?: { type: string; target?: string }) => {
    if (!action || action.type === "none") return;
    const rawTarget = (action.target || "").trim();
    if (action.type === "open_screen" && rawTarget) {
      router.push(resolveTabRoute(rawTarget) as never);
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
      if (/^(tel:|mailto:)/i.test(rawTarget)) {
        await Linking.openURL(rawTarget);
        return;
      }
      const base = (schema.source?.wp_url || "").replace(/\/+$/, "");
      const target = rawTarget.startsWith("http") ? rawTarget : base + rawTarget;
      if (target.startsWith("http")) {
        await WebBrowser.openBrowserAsync(target);
      }
    }
  };

  const borderCol = tokens.isDark ? "rgba(255,255,255,0.08)": "rgba(15,23,42,0.08)";
  const screenHorizPad = isTablet ? 24 : 16;

  const isBlockFullBleed = (block: ScreenBlock): boolean => {
    const raw = block.props?.spacing;
    return Boolean(raw && typeof raw === "object" && (raw as { full_bleed?: boolean }).full_bleed);
  };

  const getBlockSpacingStyle = (block: ScreenBlock): Record<string, number> | undefined => {
    const raw = block.props?.spacing;
    if (!raw || typeof raw !== "object") return undefined;
    const sp = raw as {
      preset?: string;
      full_bleed?: boolean;
      mt?: number;
      mb?: number;
      py?: number;
      px?: number;
    };
    const preset = sp.preset === "tight" || sp.preset === "roomy" ? sp.preset : "normal";
    const fullBleed = Boolean(sp.full_bleed);
    const clampPx = (v: number) => Math.max(0, Math.min(32, Math.round(v)));
    const baseMt = preset === "tight" ? -4 : preset === "roomy" ? 10 : 0;
    const baseMb = preset === "tight" ? -4 : preset === "roomy" ? 10 : 0;
    const basePy = preset === "roomy" ? 6 : 0;
    const mt = typeof sp.mt === "number" && Number.isFinite(sp.mt) ? clampPx(sp.mt) : baseMt;
    const mb = typeof sp.mb === "number" && Number.isFinite(sp.mb) ? clampPx(sp.mb) : baseMb;
    const py = typeof sp.py === "number" && Number.isFinite(sp.py) ? clampPx(sp.py) : basePy;
    const px = typeof sp.px === "number" && Number.isFinite(sp.px) ? clampPx(sp.px) : 0;
    const out: Record<string, number> = {};
    if (mt !== 0) out.marginTop = mt;
    if (mb !== 0) out.marginBottom = mb;
    if (py !== 0) out.paddingVertical = py;
    if (px !== 0) out.paddingHorizontal = px;
    if (fullBleed) {
      out.marginHorizontal = -screenHorizPad;
      out.borderRadius = 0;
    }
    return Object.keys(out).length > 0 ? out : undefined;
  };

  const getBlockCustomStyle = (block: ScreenBlock): Record<string, string | number> | undefined => {
    return resolveBlockVisualOverrides(block, tokens).containerStyle;
  };

  const renderStaticBlockInner = (block: ScreenBlock) => {
    const accent = block.accent || tokens.accent;
    const fullBleed = isBlockFullBleed(block);
    const ov = resolveBlockVisualOverrides(block, tokens);

    if (block.type === "hero_slider") {
      const badge = typeof block.props?.badge === "string" ? block.props.badge : "";
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
      const ctaLabel = typeof block.props?.cta_label === "string" ? block.props.cta_label : "Explore";
      const imageUrl = typeof block.props?.image_url === "string" ? block.props.image_url.trim() : "";
      const photoKey = typeof block.props?.photo === "string" ? block.props.photo.trim() : "";
      const imageFit = block.props?.image_fit === "contain" ? "contain" : "cover";
      const imageFocal = block.props?.image_focal === "top" || block.props?.image_focal === "bottom" ? block.props.image_focal : "center";
      const heroStyle =
        block.props?.hero_style === "full_bleed" || block.props?.hero_style === "split_promo"
          ? block.props.hero_style
          : "card";
      const heroSrc = resolveBlockImageSource(imageUrl, photoKey, schema.starter_kit || "hero-desk");

      if (heroStyle === "split_promo") {
        return (
          <Pressable
            key={block.id}
            onPress={() => void handleAction(block.action)}
            style={({ pressed }) => [
              getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
              {
                opacity: pressed ? 0.94 : 1,
                borderRadius: fullBleed ? 0 : tokens.radius + 4,
                padding: 14,
                flexDirection: "row",
                alignItems: "center",
                gap: 12,
                backgroundColor: tokens.card,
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
                {block.title}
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
            <View style={{ flex: 0.95, aspectRatio: 0.92, borderRadius: tokens.radius, overflow: "hidden", backgroundColor: tokens.bg }}>
              {heroSrc ? (
                <Image source={heroSrc} cachePolicy="memory-disk" contentFit={imageFit} contentPosition={imageFocal} style={{ width: "100%%", height: "100%%" }} />
              ) : null}
            </View>
          </Pressable>
        );
      }

      const isFullBleedHero = heroStyle === "full_bleed";
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction(block.action)}
          style={({ pressed }) => [
            getPresetCardStyle(block.style_preset, tokens, borderCol),
            {
              opacity: pressed ? 0.94 : 1,
              borderRadius: fullBleed || isFullBleedHero ? 0 : tokens.radius + 4,
              marginHorizontal: isFullBleedHero && !fullBleed ? -screenHorizPad : 0,
              backgroundColor: accent,
              borderWidth: 0,
              padding: 0,
              overflow: "hidden",
              minHeight: isFullBleedHero ? 268 : 196,
              justifyContent: "flex-end",
              position: "relative",
            },
          ]}
        >
          {heroSrc ? (
            <Image source={heroSrc} cachePolicy="memory-disk" contentFit={imageFit} contentPosition={imageFocal} style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
          ) : null}
          <View style={{ backgroundColor: isFullBleedHero ? "rgba(9,14,23,0.58)" : "rgba(9,14,23,0.52)", padding: isFullBleedHero ? 20 : 18, gap: 8 }}>
            {badge !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: "rgba(255,255,255,0.22)", paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999 }}>
                <Text style={{ fontSize: 10.5, fontWeight: "800", color: "#FFFFFF", letterSpacing: 0.5 }}>{badge}</Text>
              </View>
            )}
            <Text style={{ fontSize: (isFullBleedHero ? 25 : 21) * ov.fontScale, fontWeight: "800", color: ov.textColor || "#FFFFFF", lineHeight: (isFullBleedHero ? 31 : 27) * ov.fontScale, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
              {block.title}
            </Text>
            {subtitle !== "" && (
              <Text style={{ fontSize: 13.5 * ov.fontScale, color: ov.textColor || "rgba(255,255,255,0.9)", lineHeight: 19 * ov.fontScale, textAlign: ov.textAlign }}>{subtitle}</Text>
            )}
            {ctaLabel !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: "#FFFFFF", paddingHorizontal: 15, paddingVertical: 9, borderRadius: 999, marginTop: 4 }}>
                <Text style={{ fontSize: 12.5, fontWeight: "800", color: "#0F172A" }}>{ctaLabel}</Text>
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
            getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
            {
              opacity: pressed ? 0.92: 1,
              gap: 8,
              ...(fullBleed ? { borderRadius: 0 } : {}),
            },
          ]}
        >
          <Text style={{ fontSize: 16.5 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
          {subtitle !== "" && <Text style={{ fontSize: 13 * ov.fontScale, color: ov.textColor || tokens.muted, lineHeight: 19 * ov.fontScale, textAlign: ov.textAlign }}>{subtitle}</Text>}
          {ctaLabel !== "" && (
            <AccentSurface
              accentOverride={block.accent || undefined}
              style={{ alignSelf: ov.textAlign === "center" ? "center" : ov.textAlign === "right" ? "flex-end" : "flex-start", paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999, marginTop: 2 }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: block.accent ? pickContrastInk(block.accent) : tokens.accentInk }}>
                {ctaLabel}
              </Text>
            </AccentSurface>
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
          <Text style={{ fontSize: 15.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
          <View style={{ gap: 8 }}>
            {items.map((item, idx) => (
              <Pressable
                key={idx}
                onPress={() => void handleAction(block.action)}
                style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 4 }]}
              >
                <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                  <Text style={{ flex: 1, fontSize: 14.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{item.title || block.title}</Text>
                  {item.meta ? (
                    <Text style={{ fontSize: 12, fontWeight: "700", color: accent }}>{item.meta}</Text>
): null}
                </View>
                {item.desc ? <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, lineHeight: 18 * ov.fontScale, textAlign: ov.textAlign }}>{item.desc}</Text>: null}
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
        <View key={block.id} style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { gap: 6 }]}>
          <Text style={{ fontSize: 16 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
          {subtitle !== "" && <Text style={{ fontSize: 13 * ov.fontScale, fontWeight: "600", color: accent, textAlign: ov.textAlign }}>{subtitle}</Text>}
          {body !== "" && <Text style={{ fontSize: 13.5 * ov.fontScale, color: ov.textColor || tokens.muted, lineHeight: 21 * ov.fontScale, textAlign: ov.textAlign }}>{body}</Text>}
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
      return (
        <View key={block.id} style={{ flexDirection: layout === "1-up" ? "column": "row", flexWrap: layout === "1-up" ? "nowrap" : "wrap", gap: 10 }}>
          {banners.map((bn, idx) => {
            const imgSrc = resolveBlockImageSource(bn.image_url, bn.photo, idx === 0 ? "keyboard": "headphones");
            return (
            <Pressable
              key={idx}
              onPress={() => void handleAction(block.action)}
              style={[
                getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
                {
                  width: layout === "1-up" ? "100%%" : "48%%",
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
                <Image source={imgSrc} cachePolicy="memory-disk" contentFit="cover" style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
              <View style={{ backgroundColor: "rgba(9,14,23,0.58)", padding: 12, gap: 4 }}>
                <Text style={{ fontSize: 10, fontWeight: "800", color: "rgba(255,255,255,0.88)" }}>
                  {bn.badge || "PROMO"}
                </Text>
                <Text style={{ fontSize: 14.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || "#FFFFFF", fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>
                  {bn.title || block.title}
                </Text>
                {bn.subtitle ? (
                  <Text style={{ fontSize: 12 * ov.fontScale, color: "rgba(255,255,255,0.86)", textAlign: ov.textAlign }}>
                    {bn.subtitle}
                  </Text>
): null}
                {bn.cta ? (
                  <View style={{ alignSelf: "flex-start", backgroundColor: "#FFFFFF", paddingHorizontal: 10, paddingVertical: 4, borderRadius: 999, marginTop: 2 }}>
                    <Text style={{ fontSize: 11, fontWeight: "800", color: "#0F172A" }}>{bn.cta}</Text>
                  </View>
                ) : null}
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
      const hasFallbackAction = Boolean(block.action && block.action.type && block.action.type !== "none");
      const customCta = typeof block.props?.cta_label === "string" ? block.props.cta_label.trim() : "";
      const ctaText = safeUrl ? (customCta || "Watch Video") : hasFallbackAction ? (customCta || "Explore") : "";
      const posterUrl = typeof block.props?.image_url === "string" ? block.props.image_url.trim(): "";
      const photoKey = typeof block.props?.photo === "string" ? block.props.photo.trim(): "";
      const imageFit = block.props?.image_fit === "contain" ? "contain" : "cover";
      const imageFocal = block.props?.image_focal === "top" || block.props?.image_focal === "bottom" ? block.props.image_focal : "center";
      const posterSrc = resolveBlockImageSource(posterUrl, photoKey, "editorial");
      return (
        <Pressable
          key={block.id}
          disabled={!safeUrl && !hasFallbackAction}
          onPress={() => {
            if (safeUrl) {
              void WebBrowser.openBrowserAsync(safeUrl).catch(() => {});
            } else if (hasFallbackAction) {
              void handleAction(block.action);
            }
          }}
          style={[
            getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
            {
              backgroundColor: "#0F172A",
              borderWidth: 0,
              padding: 0,
              minHeight: 156,
              overflow: "hidden",
              justifyContent: "flex-end",
              position: "relative",
              ...(fullBleed ? { borderRadius: 0 } : {}),
            },
          ]}
        >
          {posterSrc ? (
            <Image source={posterSrc} cachePolicy="memory-disk" contentFit={imageFit} contentPosition={imageFocal} style={{ position: "absolute", top: 0, right: 0, bottom: 0, left: 0 }} />
): null}
          <View style={{ backgroundColor: "rgba(9,14,23,0.66)", padding: 18, gap: 6 }}>
            <Text style={{ fontSize: 10.5, fontWeight: "800", color: "#38BDF8" }}>
              {typeof block.props?.badge === "string" ? block.props.badge: "VIDEO"} · {typeof block.props?.duration === "string" ? block.props.duration: "1:45"}
            </Text>
            <Text style={{ fontSize: 16 * ov.fontScale, fontWeight: "800", color: ov.textColor || "#FFFFFF", fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
            {typeof block.props?.subtitle === "string" && (
              <Text style={{ fontSize: 12.5 * ov.fontScale, color: "rgba(255,255,255,0.84)", textAlign: ov.textAlign }}>{block.props.subtitle}</Text>
)}
            {ctaText !== "" && (
              <View style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 14, paddingVertical: 7, borderRadius: 999, marginTop: 4 }}>
                <Text style={{ color: pickContrastInk(accent), fontSize: 12, fontWeight: "700" }}>
                  {ctaText}
                </Text>
              </View>
            )}
          </View>
        </Pressable>
);
    }

    if (block.type === "trust_strip") {
      const items = Array.isArray(block.props?.items)
        ? (block.props.items as Array<{ icon?: string; label?: string; sub?: string }>)
: [
            { icon: "truck", label: "Free Shipping", sub: "Over $75" },
            { icon: "shield", label: "30-Day Returns", sub: "Hassle-free" },
            { icon: "message-circle", label: "Support 9-6", sub: "Live chat" },
          ];
      return (
        <View
          key={block.id}
          style={[
            getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
            {
              flexDirection: "row",
              gap: 8,
            },
          ]}
        >
          {items.slice(0, 3).map((it, idx) => {
            const glyph = it.icon ? QUICK_ACTION_ICON_MAP[it.icon.toLowerCase()] || (it.icon === "shield" ? "shield" : undefined) : undefined;
            return (
              <View key={idx} style={{ flex: 1, alignItems: "center", gap: 3 }}>
                {glyph ? <Feather name={glyph} size={16} color={accent} /> : null}
                <Text style={{ fontSize: 12 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, textAlign: "center" }}>{it.label}</Text>
                {it.sub ? <Text style={{ fontSize: 10.5 * ov.fontScale, color: tokens.muted, textAlign: "center" }}>{it.sub}</Text>: null}
              </View>
            );
          })}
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

    if (block.type === "pricing_tiers") {
      return <PricingTiersBlock key={block.id} block={block} accent={accent} onAction={() => void handleAction(block.action)} />;
    }

    if (block.type === "booking_slots") {
      return <BookingSlotsBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "team_grid") {
      return <TeamGridBlock key={block.id} block={block} accent={accent} onAction={() => void handleAction(block.action)} />;
    }

    if (block.type === "location_hours") {
      return <LocationHoursBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "stats_counter") {
      return <StatsCounterBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "loyalty_card") {
      return <LoyaltyCardBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "schedule_timeline") {
      return <ScheduleTimelineBlock key={block.id} block={block} accent={accent} onAction={() => void handleAction(block.action)} />;
    }

    if (block.type === "quick_action_grid") {
      return (
        <QuickActionGridBlock
          key={block.id}
          block={block}
          accent={accent}
          onNavigate={(target) => {
            if (target) {
              void handleAction({ type: "open_screen", target });
            } else {
              void handleAction(block.action);
            }
          }}
        />
      );
    }

    if (block.type === "listing_cards") {
      return <ListingCardsBlock key={block.id} block={block} accent={accent} onAction={() => void handleAction(block.action)} />;
    }

    if (block.type === "legal_links") {
      const links: Array<{ label: string; route?: string; action?: () => void }> = [];
      if (block.props?.show_privacy !== false) links.push({ label: "Privacy Policy", route: "/legal/privacy" });
      if (block.props?.show_terms !== false) links.push({ label: "Terms of Service", route: "/legal/terms" });
      if (block.props?.show_refunds !== false) links.push({ label: "Refund Policy", route: "/legal/refunds" });
      if (block.props?.show_accessibility !== false) links.push({ label: "Accessibility", route: "/legal/accessibility" });
      if (block.props?.show_cookie_settings !== false && gdprEnabled) links.push({ label: "Privacy Settings", action: () => openConsentPreferences() });
      links.push({ label: "Legal Center", route: "/legal" });
      if (block.props?.show_delete_account !== false) links.push({ label: "Delete Account", route: "/delete-account" });
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
      return (
        <View key={block.id} style={[getPresetCardStyle(block.style_preset, tokens, borderCol), { gap: 8 }]}>
          <Text allowFontScaling style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>
            {block.title || "Legal & Privacy"}
          </Text>
          {subtitle !== "" && (
            <Text allowFontScaling style={{ fontSize: 12, color: tokens.muted }}>{subtitle}</Text>
          )}
          <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
            {links.map((lk) => (
              <Pressable
                key={lk.label}
                accessibilityRole="link"
                accessibilityLabel={lk.label}
                onPress={() => {
                  if (lk.action) {
                    lk.action();
                  } else if (lk.route) {
                    router.push(lk.route as never);
                  }
                }}
                style={{
                  minHeight: 44,
                  paddingHorizontal: 12,
                  borderRadius: 999,
                  borderWidth: 1,
                  borderColor: borderCol,
                  backgroundColor: tokens.bg,
                  justifyContent: "center",
                }}
              >
                <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "600", color: tokens.text }}>{lk.label}</Text>
              </Pressable>
            ))}
          </View>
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
          style={({ pressed }) => ({ opacity: pressed ? 0.9 : 1 })}
        >
          <AccentSurface
            accentOverride={block.accent || undefined}
            style={{
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              padding: tokens.spacing.cardPad + 3,
              gap: 4,
              alignItems: "center",
            }}
          >
            <Text style={{ color: block.accent ? pickContrastInk(block.accent) : tokens.accentInk, fontSize: 15, fontWeight: "700" }}>
              {typeof block.props?.button_label === "string" ? block.props.button_label : block.title || "Proceed to Checkout"}
            </Text>
            <Text style={{ color: block.accent ? pickContrastInk(block.accent) : tokens.accentInk, opacity: 0.88, fontSize: 11.5, textAlign: "center" }}>
              {shopperNote}
            </Text>
          </AccentSurface>
        </Pressable>
      );
    }

`
