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
  const { addToCart, itemCount, lang, recentProducts, cartError } = useStore();
  const mountedRef = useRef(true);
  useEffect(() => {
    return () => {
      mountedRef.current = false;
    };
  }, []);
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
  const hasCheckoutHandoff = useMemo(() => visibleBlocks.some((b) => b.type === "checkout_handoff"), [visibleBlocks]);
  const hasLegalLinksBlock = useMemo(() => visibleBlocks.some((b) => b.type === "legal_links"), [visibleBlocks]);

  // Identify primary virtualized list block (product_grid or posts_feed) to avoid nested ScrollView warnings
  const listBlockIdx = visibleBlocks.findIndex((b) => b.type === "product_grid" || b.type === "posts_feed");
  const primaryListBlock = listBlockIdx >= 0 ? visibleBlocks[listBlockIdx]: null;
  const headerBlocks = listBlockIdx >= 0 ? visibleBlocks.slice(0, listBlockIdx): visibleBlocks;
  const footerBlocks = listBlockIdx >= 0 ? visibleBlocks.slice(listBlockIdx + 1): [];

  // Shared catalog/feed filter state
  const [selectedCategory, setSelectedCategory] = useState<number | null>(initialCategoryId);
  const [selectedCategoryName, setSelectedCategoryName] = useState<string>("All");
  const [sortIdx, setSortIdx] = useState(0);
  const [onSaleOnly, setOnSaleOnly] = useState(false);
  const [inStockOnly, setInStockOnly] = useState(false);
  const [gridViewMode, setGridViewMode] = useState<"grid" | "list">("grid");
  const [filterSheetOpen, setFilterSheetOpen] = useState(false);
  const [pricePreset, setPricePreset] = useState<"all" | "under50" | "50_150" | "over150">("all");
  const [minPriceText, setMinPriceText] = useState("");
  const [maxPriceText, setMaxPriceText] = useState("");
  const [attrFacets, setAttrFacets] = useState<StoreAttributeFacet[]>([]);
  const [selectedAttrFilters, setSelectedAttrFilters] = useState<Record<string, string>>({});
  const [postMenuId, setPostMenuId] = useState<number | null>(null);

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
        const parsedMin = minPriceText.trim() !== "" ? parseFloat(minPriceText) : pricePreset === "50_150" ? 50 : pricePreset === "over150" ? 150 : undefined;
        const parsedMax = maxPriceText.trim() !== "" ? parseFloat(maxPriceText) : pricePreset === "under50" ? 50 : pricePreset === "50_150" ? 150 : undefined;
        const minMinor = typeof parsedMin === "number" && Number.isFinite(parsedMin) ? Math.round(parsedMin * 100) : undefined;
        const maxMinor = typeof parsedMax === "number" && Number.isFinite(parsedMax) ? Math.round(parsedMax * 100) : undefined;
        const attrPairs = Object.entries(selectedAttrFilters).filter(([, term]) => Boolean(term));
        let filtered = SAMPLE_PRODUCTS.slice();
        if (selectedCategory !== null && selectedCategory !== undefined) {
          const byCat = filtered.filter((p) => (p.categories || []).some((c) => c.id === selectedCategory));
          if (byCat.length > 0) filtered = byCat;
        }
        if (onSaleOnly || (primaryListBlock?.data_binding || "").toLowerCase() === "woo:on_sale") {
          filtered = filtered.filter((p) => Boolean(p.on_sale));
        }
        if (inStockOnly) {
          filtered = filtered.filter((p) => Boolean(p.is_in_stock || p.is_on_backorder));
        }
        if (minMinor !== undefined) {
          filtered = filtered.filter((p) => (parseInt(p.prices?.price || "0", 10) || 0) >= minMinor);
        }
        if (maxMinor !== undefined) {
          filtered = filtered.filter((p) => (parseInt(p.prices?.price || "0", 10) || 0) <= maxMinor);
        }
        if (attrPairs.length > 0) {
          filtered = filtered.filter((p) =>
            attrPairs.every(([tax, slug]) =>
              (p.attributes || []).some((a) => a.taxonomy === tax && (a.terms || []).some((t) => t.slug === slug))
            )
          );
        }
        if (activeSort.orderby === "price") {
          filtered.sort((a, b) => {
            const pa = parseInt(a.prices?.price || "0", 10) || 0;
            const pb = parseInt(b.prices?.price || "0", 10) || 0;
            return activeSort.order === "desc" ? pb - pa : pa - pb;
          });
        } else if (activeSort.orderby === "rating") {
          filtered.sort((a, b) => (parseFloat(b.average_rating || "0") || 0) - (parseFloat(a.average_rating || "0") || 0));
        } else if (activeSort.orderby === "popularity") {
          filtered.sort((a, b) => (b.review_count || 0) - (a.review_count || 0));
        } else if (activeSort.orderby === "date") {
          filtered.sort((a, b) => b.id - a.id);
        }
        setProducts(filtered);
        setProdPage(1);
        setProdTotalPages(1);
        setProdHasMore(false);
        setProdTotal(filtered.length);
        setProdRefreshing(false);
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
        const parsedMin = minPriceText.trim() !== "" ? parseFloat(minPriceText) : pricePreset === "50_150" ? 50 : pricePreset === "over150" ? 150 : undefined;
        const parsedMax = maxPriceText.trim() !== "" ? parseFloat(maxPriceText) : pricePreset === "under50" ? 50 : pricePreset === "50_150" ? 150 : undefined;
        const attrPairs = Object.entries(selectedAttrFilters)
          .filter(([, term]) => Boolean(term))
          .map(([attribute, term]) => ({ attribute, term }));
        const res = await fetchStoreProductsPage({
          page: pageNum,
          perPage: prodPerPage,
          category: selectedCategory ?? undefined,
          orderby: effOrderby,
          order: effOrder,
          featured: bindFeatured || undefined,
          onSale: onSaleOnly || bindOnSale || undefined,
          inStock: inStockOnly || undefined,
          minPrice: typeof parsedMin === "number" && Number.isFinite(parsedMin) ? Math.round(parsedMin * 100) : undefined,
          maxPrice: typeof parsedMax === "number" && Number.isFinite(parsedMax) ? Math.round(parsedMax * 100) : undefined,
          attributes: attrPairs.length > 0 ? attrPairs : undefined,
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
        if (prodAbortRef.current === ctrl && mountedRef.current) {
          loadingMoreRef.current = false;
          setProdLoading(false);
          setProdLoadingMore(false);
          setProdRefreshing(false);
        }
      }
    },
    [isProductList, primaryListBlock?.data_binding, prodPerPage, sortIdx, selectedCategory, activeSort.orderby, activeSort.order, onSaleOnly, inStockOnly, pricePreset, minPriceText, maxPriceText, selectedAttrFilters, recentProducts, lang]
);

  useEffect(() => {
    let active = true;
    if (!isProductList || isOfflineSource()) return;
    void fetchStoreCollectionData(lang)
      .then((facets) => {
        if (active) setAttrFacets(facets);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [isProductList, lang]);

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
        if (!mountedRef.current) return;
        setPosts((prev) => (reset ? res.items: [...prev,...res.items]));
        setPostPage(res.page);
        setPostTotalPages(Math.max(1, res.totalPages || 1));
        setPostTotal(res.total);
        setPostHasMore(res.hasMore);
      } catch (err) {
        if (mountedRef.current) {
          setPostError(err instanceof Error ? err.message: "Could not load posts.");
        }
      } finally {
        loadingMoreRef.current = false;
        if (mountedRef.current) {
          setPostLoading(false);
          setPostLoadingMore(false);
          setPostRefreshing(false);
        }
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
    const baseMt = preset === "roomy" ? 10 : 0;
    const baseMb = preset === "roomy" ? 10 : 0;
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
      return (
        <HeroSliderBlock
          key={block.id}
          block={block}
          accent={accent}
          screenHorizPad={screenHorizPad}
          onAction={(target) => void handleAction(target ? { type: "open_screen", target } : block.action)}
        />
      );
    }

    if (block.type === "cta_banner") {
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
      const ctaLabel = typeof block.props?.cta_label === "string" ? block.props.cta_label : "Open";
      const ctaPreset =
        block.props?.cta_preset === "gradient_card" || block.props?.cta_preset === "soft_split" || block.props?.cta_preset === "minimal_bar"
          ? block.props.cta_preset
          : "soft_split";
      if (ctaPreset === "gradient_card") {
        const cardInk = block.accent ? pickContrastInk(block.accent) : tokens.surfaceInk;
        return (
          <Pressable key={block.id} onPress={() => void handleAction(block.action)} style={({ pressed }) => ({ opacity: pressed ? 0.92 : 1 })}>
            <AccentSurface
              accentOverride={block.accent || undefined}
              style={{ borderRadius: fullBleed ? 0 : tokens.radius + 2, borderCurve: "continuous", padding: 16, gap: 8 }}
            >
              <Text style={{ fontSize: 17 * ov.fontScale, fontWeight: "800", color: cardInk, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
              {subtitle !== "" && <Text style={{ fontSize: 13 * ov.fontScale, color: cardInk, opacity: 0.9, lineHeight: 19 * ov.fontScale, textAlign: ov.textAlign }}>{subtitle}</Text>}
              {ctaLabel !== "" && (
                <View style={{ alignSelf: "flex-start", backgroundColor: cardInk === "#FFFFFF" ? "#FFFFFF" : "#0F172A", paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999, marginTop: 2 }}>
                  <Text style={{ fontSize: 12.5, fontWeight: "800", color: cardInk === "#FFFFFF" ? "#0F172A" : "#FFFFFF" }}>{ctaLabel} →</Text>
                </View>
              )}
            </AccentSurface>
          </Pressable>
        );
      }
      if (ctaPreset === "minimal_bar") {
        return (
          <Pressable
            key={block.id}
            onPress={() => void handleAction(block.action)}
            style={({ pressed }) => ({
              opacity: pressed ? 0.92 : 1,
              backgroundColor: tokens.card,
              borderRadius: fullBleed ? 0 : Math.max(8, tokens.radius - 2),
              borderWidth: 1,
              borderColor: borderCol,
              borderLeftWidth: 3,
              borderLeftColor: accent,
              padding: 13,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "space-between",
              gap: 10,
            })}
          >
            <View style={{ flex: 1, gap: 2 }}>
              <Text style={{ fontSize: 15 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont }}>{block.title}</Text>
              {subtitle !== "" && <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted }}>{subtitle}</Text>}
            </View>
            {ctaLabel !== "" && <Text style={{ fontSize: 12.5, fontWeight: "800", color: accent }}>{ctaLabel} →</Text>}
          </Pressable>
        );
      }
      return (
        <Pressable
          key={block.id}
          onPress={() => void handleAction(block.action)}
          style={({ pressed }) => [
            getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
            {
              opacity: pressed ? 0.92 : 1,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "space-between",
              gap: 12,
              ...(fullBleed ? { borderRadius: 0 } : {}),
            },
          ]}
        >
          <View style={{ flex: 1, gap: 4 }}>
            <Text style={{ fontSize: 16 * ov.fontScale, fontWeight: "800", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
            {subtitle !== "" && <Text style={{ fontSize: 12.5 * ov.fontScale, color: ov.textColor || tokens.muted, lineHeight: 18 * ov.fontScale, textAlign: ov.textAlign }}>{subtitle}</Text>}
          </View>
          {ctaLabel !== "" && (
            <AccentSurface
              accentOverride={block.accent || undefined}
              style={{ paddingHorizontal: 14, paddingVertical: 9, borderRadius: 999 }}
            >
              <Text style={{ fontSize: 12.5, fontWeight: "700", color: block.accent ? pickContrastInk(block.accent) : tokens.surfaceInk }}>
                {ctaLabel}
              </Text>
            </AccentSurface>
          )}
        </Pressable>
      );
    }

    if (block.type === "feature_cards") {
      type FeatureItem = { title?: string; meta?: string; desc?: string; icon?: string; category?: string; photo?: string; image_url?: string; target?: string };
      const allItems = Array.isArray(block.props?.items) ? (block.props.items as FeatureItem[]) : [];
      const catNames = Array.from(new Set(allItems.map((it) => (it.category || "").trim()).filter(Boolean)));
      const filteredItems =
        selectedCategoryName !== "All"
          ? allItems.filter((it) => {
              const needle = selectedCategoryName.toLowerCase();
              if ((it.category || "").toLowerCase() === needle) return true;
              const hay = ((it.title || "") + " " + (it.desc || "") + " " + (it.meta || "")).toLowerCase();
              return hay.includes(needle);
            })
          : allItems;
      const shownItems = filteredItems.length > 0 ? filteredItems : allItems;
      const accentHex6 = normalizeHex6(accent, tokens.accent);
      return (
        <View key={block.id} style={{ gap: 9 }}>
          <Text style={{ fontSize: 15.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
          {catNames.length > 1 && (
            <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 7 }}>
              {["All", ...catNames].map((cn) => {
                const active = selectedCategoryName === cn;
                return (
                  <Pressable
                    key={cn}
                    onPress={() => setSelectedCategoryName(cn)}
                    style={{
                      paddingHorizontal: 12,
                      paddingVertical: 6,
                      borderRadius: 999,
                      backgroundColor: active ? accent : tokens.card,
                      borderWidth: 1,
                      borderColor: active ? accent : borderCol,
                    }}
                  >
                    <Text style={{ fontSize: 12, fontWeight: "700", color: active ? pickContrastInk(accent) : tokens.text }}>{cn}</Text>
                  </Pressable>
                );
              })}
            </ScrollView>
          )}
          <View style={{ gap: 8 }}>
            {shownItems.map((item, idx) => {
              const thumbSrc = item.image_url || item.photo ? resolveBlockImageSource(item.image_url, item.photo) : null;
              const glyph = QUICK_ACTION_ICON_MAP[(item.icon || "").toLowerCase()] || "zap";
              return (
                <Pressable
                  key={idx}
                  onPress={() => void handleAction(item.target ? { type: "open_screen", target: item.target } : block.action)}
                  style={[getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle), { flexDirection: "row", alignItems: "center", gap: 11 }]}
                >
                  {thumbSrc ? (
                    <Image source={thumbSrc} cachePolicy="memory-disk" contentFit="cover" style={{ width: 46, height: 46, borderRadius: 10 }} />
                  ) : (
                    <View style={{ width: 38, height: 38, borderRadius: 10, backgroundColor: accentHex6 + "18", alignItems: "center", justifyContent: "center" }}>
                      <Feather name={glyph} size={17} color={accent} />
                    </View>
                  )}
                  <View style={{ flex: 1, gap: 3 }}>
                    <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                      <Text style={{ flex: 1, fontSize: 14.5 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont }}>{item.title || block.title}</Text>
                      {item.meta ? <Text style={{ fontSize: 12, fontWeight: "700", color: accent }}>{item.meta}</Text> : null}
                    </View>
                    {item.desc ? <Text style={{ fontSize: 12.5 * ov.fontScale, color: tokens.muted, lineHeight: 18 * ov.fontScale }}>{item.desc}</Text> : null}
                  </View>
                  {item.target ? <Feather name="chevron-right" size={16} color={tokens.muted} /> : null}
                </Pressable>
              );
            })}
          </View>
        </View>
      );
    }

    if (block.type === "contact_form") {
      return <ContactFormBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "rich_text") {
      return <RichTextBlock key={block.id} block={block} accent={accent} />;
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
      return <CartSummaryBlock key={block.id} block={block} accent={accent} hideCheckoutCta={hasCheckoutHandoff} />;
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
      const layout = block.props?.layout === "1-up" ? "1-up" : "2-up";
      const banners = Array.isArray(block.props?.banners)
        ? (block.props.banners as Array<{ badge?: string; title?: string; subtitle?: string; cta?: string; photo?: string; image_url?: string; target?: string }>)
        : [
            { badge: "LIMITED", title: "Desk Essentials", subtitle: "Up to 25%% off", photo: "keyboard" },
            { badge: "SPONSOR", title: "Studio Audio", subtitle: "Free 2-day shipping", photo: "headphones" },
          ];
      return (
        <View key={block.id} style={{ gap: 8 }}>
          {block.title && block.title.trim() !== "" && (
            <Text style={{ fontSize: 15.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          )}
          <View style={{ flexDirection: layout === "1-up" ? "column" : "row", flexWrap: layout === "1-up" ? "nowrap" : "wrap", gap: 10 }}>
            {banners.map((bn, idx) => {
              const imgSrc = resolveBlockImageSource(bn.image_url, bn.photo, idx === 0 ? "keyboard" : "headphones");
              return (
                <Pressable
                  key={idx}
                  onPress={() => void handleAction(bn.target ? { type: "open_screen", target: bn.target } : block.action)}
                  style={[
                    getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
                    {
                      width: layout === "1-up" ? "100%%" : "48%%",
                      minHeight: layout === "1-up" ? 136 : 128,
                      backgroundColor: "#0F131A",
                      borderColor: borderCol,
                      padding: 0,
                      overflow: "hidden",
                      justifyContent: "flex-end",
                      position: "relative",
                    },
                  ]}
                >
                  {imgSrc ? (
                    <Image source={imgSrc} cachePolicy="memory-disk" contentFit="cover" style={StyleSheet.absoluteFill} />
                  ) : null}
                  <HeroScrimOverlay />
                  <View style={{ padding: 12, gap: 4 }}>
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
                    ) : null}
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
        </View>
      );
    }

    if (block.type === "brand_strip") {
      const rawBrands = Array.isArray(block.props?.brands)
        ? (block.props.brands as Array<string | { name?: string; logo_url?: string; image_url?: string; photo?: string }>)
        : ["Nordic", "Kova", "Aether", "Loom", "Solis"];
      const brandLogos = (block.props?.brand_logos && typeof block.props.brand_logos === "object"
        ? (block.props.brand_logos as Record<string, string>)
        : {});
      const brands = rawBrands.map((b) =>
        typeof b === "string"
          ? { name: b, logoUrl: brandLogos[b] || "", photo: "" }
          : { name: b?.name || "Brand", logoUrl: b?.logo_url || b?.image_url || brandLogos[b?.name || ""] || "", photo: b?.photo || "" }
      );
      return (
        <View key={block.id} style={{ gap: 8 }}>
          <Text style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
          <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
            {brands.map((br, idx) => {
              const logoSrc = br.logoUrl || br.photo ? resolveBlockImageSource(br.logoUrl, br.photo) : null;
              return (
                <Pressable
                  key={br.name + "-" + idx}
                  onPress={() => void handleAction(block.action)}
                  style={{
                    paddingHorizontal: logoSrc ? 12 : 14,
                    paddingVertical: 8,
                    borderRadius: Math.max(10, tokens.radius),
                    backgroundColor: tokens.card,
                    borderWidth: 1,
                    borderColor: borderCol,
                    flexDirection: "row",
                    alignItems: "center",
                    gap: 8,
                  }}
                >
                  {logoSrc ? (
                    <Image source={logoSrc} cachePolicy="memory-disk" contentFit="contain" style={{ width: 24, height: 20, borderRadius: 4 }} />
                  ) : null}
                  <Text style={{ fontSize: 12.5, fontWeight: "700", color: tokens.text }}>{br.name}</Text>
                </Pressable>
              );
            })}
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
            const iconKey = (it.icon || "").trim().toLowerCase();
            const glyph = QUICK_ACTION_ICON_MAP[iconKey] || "check-circle";
            return (
              <View key={idx} style={{ flex: 1, minWidth: 0, alignItems: "center", gap: 3 }}>
                <Feather name={glyph} size={16} color={accent} />
                <Text style={{ fontSize: 12 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, textAlign: "center" }}>{it.label}</Text>
                {it.sub ? <Text style={{ fontSize: 10.5 * ov.fontScale, color: tokens.muted, textAlign: "center" }}>{it.sub}</Text>: null}
              </View>
            );
          })}
        </View>
);
    }

    if (block.type === "spacer_divider") {
      const sz = block.props?.size === "sm" ? 10 : block.props?.size === "lg" ? 28 : 18;
      const divStyle =
        block.props?.divider_style === "space" || block.props?.divider_style === "hairline" || block.props?.divider_style === "dashed"
          ? block.props.divider_style
          : block.props?.show_divider === false
            ? "space"
            : "hairline";
      const label = typeof block.props?.label === "string" ? block.props.label.trim() : "";
      if (divStyle === "space" && label === "") {
        return <View key={block.id} style={{ paddingVertical: sz / 2 }} />;
      }
      return (
        <View key={block.id} style={{ paddingVertical: sz / 2, flexDirection: "row", alignItems: "center", gap: 10 }}>
          {divStyle !== "space" && (
            <View style={{ flex: 1, borderTopWidth: 1, borderStyle: divStyle === "dashed" ? "dashed" : "solid", borderColor: borderCol }} />
          )}
          {label !== "" && (
            <Text style={{ fontSize: 10.5, fontWeight: "700", color: tokens.muted, letterSpacing: 0.8, textTransform: "uppercase" }}>
              {label}
            </Text>
          )}
          {divStyle !== "space" && (
            <View style={{ flex: 1, borderTopWidth: 1, borderStyle: divStyle === "dashed" ? "dashed" : "solid", borderColor: borderCol }} />
          )}
        </View>
      );
    }

    if (block.type === "pricing_tiers") {
      return (
        <PricingTiersBlock
          key={block.id}
          block={block}
          accent={accent}
          onAction={(target) => void handleAction(target ? { type: "open_screen", target } : block.action)}
        />
      );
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

    if (block.type === "category_grid") {
      return <CategoryGridBlock key={block.id} block={block} accent={accent} onFallbackAction={() => void handleAction(block.action)} />;
    }

    if (block.type === "image_gallery") {
      return <ImageGalleryBlock key={block.id} block={block} />;
    }

    if (block.type === "menu_list") {
      return <MenuListBlock key={block.id} block={block} accent={accent} onBookAction={() => void handleAction(block.action)} />;
    }

    if (block.type === "newsletter_card") {
      return <NewsletterCardBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "order_status_card") {
      return <OrderStatusCardBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "before_after") {
      return <BeforeAfterBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "legal_links") {
      const links: Array<{ label: string; icon: React.ComponentProps<typeof Feather>["name"]; route?: string; action?: () => void; danger?: boolean }> = [];
      if (block.props?.show_privacy !== false) links.push({ label: "Privacy Policy", icon: "lock", route: "/legal/privacy" });
      if (block.props?.show_terms !== false) links.push({ label: "Terms of Service", icon: "file-text", route: "/legal/terms" });
      if (block.props?.show_refunds !== false) links.push({ label: "Refund Policy", icon: "rotate-ccw", route: "/legal/refunds" });
      if (block.props?.show_accessibility !== false) links.push({ label: "Accessibility", icon: "shield", route: "/legal/accessibility" });
      if (block.props?.show_cookie_settings !== false && gdprEnabled) links.push({ label: "Privacy Settings", icon: "sliders", action: () => openConsentPreferences() });
      links.push({ label: "Legal Center", icon: "info", route: "/legal" });
      if (block.props?.show_delete_account !== false) links.push({ label: "Delete Account", icon: "trash-2", route: "/delete-account", danger: true });
      const subtitle = typeof block.props?.subtitle === "string" ? block.props.subtitle : "";
      const accentHex6 = normalizeHex6(accent, tokens.accent);
      return (
        <View key={block.id} style={{ gap: 8 }}>
          <View style={{ gap: 2 }}>
            <Text allowFontScaling style={{ fontSize: 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>
              {block.title || "Legal & Privacy"}
            </Text>
            {subtitle !== "" && (
              <Text allowFontScaling style={{ fontSize: 12, color: tokens.muted }}>{subtitle}</Text>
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
            {links.map((lk, idx) => (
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
                style={({ pressed }) => ({
                  minHeight: 48,
                  paddingHorizontal: 14,
                  paddingVertical: 11,
                  borderTopWidth: idx > 0 ? 1 : 0,
                  borderTopColor: borderCol,
                  flexDirection: "row",
                  alignItems: "center",
                  justifyContent: "space-between",
                  gap: 10,
                  opacity: pressed ? 0.85 : 1,
                })}
              >
                <View style={{ flexDirection: "row", alignItems: "center", gap: 10, flex: 1 }}>
                  <View
                    style={{
                      width: 28,
                      height: 28,
                      borderRadius: 8,
                      backgroundColor: lk.danger ? "rgba(220,38,38,0.12)" : accentHex6 + "18",
                      alignItems: "center",
                      justifyContent: "center",
                    }}
                  >
                    <Feather name={lk.icon} size={14} color={lk.danger ? tokens.errorText : accent} />
                  </View>
                  <Text allowFontScaling style={{ fontSize: 14, fontWeight: lk.danger ? "700" : "600", color: lk.danger ? tokens.errorText : tokens.text }}>
                    {lk.label}
                  </Text>
                </View>
                <Feather name="chevron-right" size={16} color={lk.danger ? tokens.errorText : tokens.muted} />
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
            <Text style={{ color: block.accent ? pickContrastInk(block.accent) : (tokens.colorStyle === "gradient" ? tokens.surfaceInk : tokens.accentInk), fontSize: 15, fontWeight: "700" }}>
              {typeof block.props?.button_label === "string" ? block.props.button_label : block.title || "Proceed to Checkout"}
            </Text>
            <Text style={{ color: block.accent ? pickContrastInk(block.accent) : (tokens.colorStyle === "gradient" ? tokens.surfaceInk : tokens.accentInk), opacity: 0.88, fontSize: 11.5, textAlign: "center" }}>
              {shopperNote}
            </Text>
          </AccentSurface>
        </Pressable>
      );
    }

`
