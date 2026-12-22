package project

const blockRendererTmplTail = `    if (block.type === "profile_card") {
      return <ProfileHubBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "header") {
      const themeObj = schema.theme as { drawer_enabled?: boolean; navigation_mode?: string } | undefined;
      const drawerEnabled =
        Boolean(themeObj?.drawer_enabled) ||
        themeObj?.navigation_mode === "tabs_drawer" ||
        themeObj?.navigation_mode === "drawer_only";
      const drawerOnRight = tokens.drawerSide === "right";
      const headerStyle =
        block.props?.header_style === "search" || block.props?.header_style === "editorial"
          ? block.props.header_style
          : "standard";
      const logoDisplay =
        block.props?.logo_display === "logo_text" || block.props?.logo_display === "logo_only"
          ? block.props.logo_display
          : "text";
      const logoUrl = typeof block.props?.logo_url === "string" ? block.props.logo_url.trim() : "";
      const headerLogoSrc =
        logoDisplay !== "text" ? (resolveBlockImageSource(logoUrl, "", "") || APP_ICON_ASSET) : null;
      const searchPlaceholder =
        typeof block.props?.search_placeholder === "string" && block.props.search_placeholder.trim()
          ? block.props.search_placeholder.trim()
          : "Search products, brands, or topics...";
      const menuBtn = drawerEnabled ? (
        <Pressable
          onPress={openDrawer}
          accessibilityRole="button"
          accessibilityLabel="Open navigation menu"
          style={{
            width: 44,
            height: 44,
            marginLeft: drawerOnRight ? 0 : -6,
            marginRight: drawerOnRight ? -6 : 0,
            borderRadius: 12,
            alignItems: "center",
            justifyContent: "center",
          }}
        >
          <Feather name="menu" size={21} color={tokens.text} />
        </Pressable>
      ) : null;
      const rightBadgeEl =
        typeof block.props?.right_badge === "string" && block.props.right_badge.trim() !== "" ? (
          <Pressable
            onPress={() => void handleAction(block.action)}
            style={{
              backgroundColor: tokens.card,
              borderWidth: 1,
              borderColor: borderCol,
              paddingHorizontal: 12,
              paddingVertical: 7,
              borderRadius: 999,
            }}
          >
            <Text style={{ fontSize: 12, fontWeight: "700", color: accent, fontVariant: ["tabular-nums"] }}>
              {block.props.right_badge}{block.action?.target === "cart" && itemCount > 0 ? " (" + itemCount + ")" : ""}
            </Text>
          </Pressable>
        ) : null;

      if (headerStyle === "editorial") {
        return (
          <View key={block.id} style={{ paddingVertical: 6, gap: 6, borderBottomWidth: 1, borderBottomColor: borderCol }}>
            <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
              <View style={{ width: 44, alignItems: "flex-start" }}>{!drawerOnRight ? menuBtn : null}</View>
              <View style={{ flex: 1, alignItems: "center", gap: 2 }}>
                {typeof block.props?.subtitle === "string" && block.props.subtitle.trim() !== "" && (
                  <Text style={{ fontSize: 10, fontWeight: "700", letterSpacing: 1.1, textTransform: "uppercase", color: accent }} numberOfLines={1}>
                    {block.props.subtitle}
                  </Text>
                )}
                {logoDisplay === "logo_only" && headerLogoSrc ? (
                  <Image
                    source={headerLogoSrc}
                    contentFit="contain"
                    contentPosition="center"
                    cachePolicy="memory-disk"
                    accessibilityLabel={block.title}
                    style={{ height: 30, width: 150, borderRadius: 6 }}
                  />
                ) : (
                  <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "center", gap: 8 }}>
                    {logoDisplay === "logo_text" && headerLogoSrc ? (
                      <Image
                        source={headerLogoSrc}
                        contentFit="contain"
                        contentPosition="center"
                        cachePolicy="memory-disk"
                        accessibilityLabel={block.title}
                        style={{ height: 26, width: logoUrl ? 64 : 26, borderRadius: 6 }}
                      />
                    ) : null}
                    <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont, textAlign: "center" }} numberOfLines={1}>
                      {block.title}
                    </Text>
                  </View>
                )}
              </View>
              <View style={{ minWidth: 44, alignItems: "flex-end", flexDirection: "row", justifyContent: "flex-end", gap: 4 }}>
                {rightBadgeEl}
                {drawerOnRight ? menuBtn : null}
              </View>
            </View>
          </View>
        );
      }

      if (headerStyle === "search") {
        const searchRoute = resolveTabRoute(schema.screens.some((s) => s.id === "search") ? "search" : "shop");
        return (
          <View key={block.id} style={{ paddingVertical: 4, gap: 10 }}>
            <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 10 }}>
              <View style={{ flexDirection: "row", alignItems: "center", gap: 8, flex: 1 }}>
                {!drawerOnRight && menuBtn}
                {logoDisplay === "logo_only" && headerLogoSrc ? (
                  <Image
                    source={headerLogoSrc}
                    contentFit="contain"
                    contentPosition="left"
                    cachePolicy="memory-disk"
                    accessibilityLabel={block.title}
                    style={{ height: 30, width: 150, borderRadius: 6 }}
                  />
                ) : (
                  <>
                    {logoDisplay === "logo_text" && headerLogoSrc ? (
                      <Image
                        source={headerLogoSrc}
                        contentFit="contain"
                        contentPosition="left"
                        cachePolicy="memory-disk"
                        accessibilityLabel={block.title}
                        style={{ height: 26, width: logoUrl ? 64 : 26, borderRadius: 6 }}
                      />
                    ) : null}
                    <View style={{ flex: 1 }}>
                      <Text style={{ fontSize: 19, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }} numberOfLines={1}>
                        {block.title}
                      </Text>
                      {typeof block.props?.subtitle === "string" && block.props.subtitle.trim() !== "" && (
                        <Text style={{ fontSize: 11.5, color: tokens.muted }} numberOfLines={1}>{block.props.subtitle}</Text>
                      )}
                    </View>
                  </>
                )}
              </View>
              <View style={{ flexDirection: "row", alignItems: "center", gap: 6 }}>
                {rightBadgeEl}
                {drawerOnRight && menuBtn}
              </View>
            </View>
            <Pressable
              accessibilityRole="search"
              onPress={() => router.push(searchRoute as never)}
              style={{
                flexDirection: "row",
                alignItems: "center",
                gap: 9,
                paddingHorizontal: 13,
                paddingVertical: 10,
                borderRadius: 999,
                backgroundColor: tokens.card,
                borderWidth: 1,
                borderColor: borderCol,
              }}
            >
              <Feather name="search" size={16} color={accent} />
              <Text style={{ flex: 1, fontSize: 13, color: tokens.muted }} numberOfLines={1}>
                {searchPlaceholder}
              </Text>
            </Pressable>
          </View>
        );
      }

      return (
        <View key={block.id} style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingVertical: 4, gap: 10 }}>
          <View style={{ flexDirection: "row", alignItems: "center", gap: 10, flex: 1 }}>
            {!drawerOnRight && menuBtn}
            {logoDisplay === "logo_only" && headerLogoSrc ? (
              <Image
                source={headerLogoSrc}
                contentFit="contain"
                contentPosition="left"
                cachePolicy="memory-disk"
                accessibilityLabel={block.title}
                style={{ height: 30, width: 150, borderRadius: 6 }}
              />
            ) : (
              <>
                {logoDisplay === "logo_text" && headerLogoSrc ? (
                  <Image
                    source={headerLogoSrc}
                    contentFit="contain"
                    contentPosition="left"
                    cachePolicy="memory-disk"
                    accessibilityLabel={block.title}
                    style={{ height: 26, width: logoUrl ? 64 : 26, borderRadius: 6 }}
                  />
                ) : null}
                <View style={{ flex: 1 }}>
                  <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }} numberOfLines={1}>
                    {block.title}
                  </Text>
                  {typeof block.props?.subtitle === "string" && (
                    <Text style={{ fontSize: 12.5, color: tokens.muted }} numberOfLines={1}>{block.props.subtitle}</Text>
                  )}
                </View>
              </>
            )}
          </View>
          <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
            {rightBadgeEl}
            {drawerOnRight && menuBtn}
          </View>
        </View>
);
    }

    if (block.type === "faq_accordion" && Array.isArray(block.props?.items)) {
      return <FaqAccordionBlock key={block.id} block={block} accent={accent} />;
    }

    return (
      <Pressable
        key={block.id}
        onPress={() => void handleAction(block.action)}
        style={({ pressed }) => [
          getPresetCardStyle(block.style_preset, tokens, borderCol, ov.cardStyle),
          { opacity: pressed ? 0.9: 1, gap: 4 },
        ]}
      >
        <Text style={{ fontSize: 16 * ov.fontScale, fontWeight: "700", color: ov.textColor || tokens.text, fontFamily: ov.fontFamily || tokens.headingFont, textAlign: ov.textAlign }}>{block.title}</Text>
        {typeof block.props?.subtitle === "string" && (
          <Text style={{ fontSize: 13.5 * ov.fontScale, color: ov.textColor || tokens.muted, textAlign: ov.textAlign }}>{block.props.subtitle}</Text>
)}
        {typeof block.props?.body === "string" && (
          <Text style={{ fontSize: 13.5 * ov.fontScale, color: ov.textColor || tokens.muted, textAlign: ov.textAlign }}>{block.props.body}</Text>
)}
      </Pressable>
);
  };

  const renderStaticBlock = (block: ScreenBlock) => {
    const node = renderStaticBlockInner(block);
    if (!node) return null;
    const spacingStyle = getBlockSpacingStyle(block);
    const customStyle = getBlockCustomStyle(block);
    if (!spacingStyle && !customStyle) return node;
    return (
      <View key={block.id} style={[customStyle, spacingStyle]}>
        {node}
      </View>
    );
  };

  const hasSupportFab = Boolean(
    schema.widgets.support_whatsapp || schema.widgets.support_phone || schema.widgets.support_email
  );
  const floatingPillTab = tokens.navigationMode !== "drawer_only" && tokens.tabBarStyle === "floating_pill";
  const bottomScrollPad = hasSupportFab
    ? (floatingPillTab ? 156 : 96)
    : (floatingPillTab ? 104 : 28);

  const renderPaginationFooter = (
    page: number,
    totalPages: number,
    loadedCount: number,
    totalCount: number,
    hasMore: boolean,
    isLoadingMore: boolean,
    accent: string,
    noun: string,
    onLoadNext: () => void,
    onSelectPage: (nextPage: number) => void
  ) => {
    if (paginationStyle === "infinite") {
      return hasMore ? <ActivityIndicator color={accent} style={{ paddingVertical: 8 }} /> : null;
    }
    if (paginationStyle === "load_more") {
      if (!hasMore) return null;
      return (
        <View style={{ alignItems: "center", gap: 6, paddingVertical: 6 }}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={"Load more " + noun}
            disabled={isLoadingMore}
            onPress={onLoadNext}
            style={({ pressed }) => ({
              minHeight: 44,
              minWidth: 180,
              paddingHorizontal: 20,
              borderRadius: 999,
              borderWidth: 1,
              borderColor: accent,
              backgroundColor: pressed ? accent : tokens.card,
              flexDirection: "row",
              alignItems: "center",
              justifyContent: "center",
              gap: 8,
            })}
          >
            {isLoadingMore ? (
              <ActivityIndicator size="small" color={accent} />
            ) : (
              <Text style={{ fontSize: 13, fontWeight: "700", color: accent }}>
                Load More {noun}
              </Text>
            )}
          </Pressable>
          {totalCount > 0 && (
            <Text style={{ fontSize: 11.5, color: tokens.muted, fontVariant: ["tabular-nums"] }}>
              Showing {loadedCount} of {totalCount}
            </Text>
          )}
        </View>
      );
    }
    if (totalPages <= 1) return null;
    const pages: Array<number | "ellipsis"> = [];
    const maxVisible = 5;
    if (totalPages <= maxVisible) {
      for (let i = 1; i <= totalPages; i += 1) pages.push(i);
    } else {
      pages.push(1);
      const start = Math.max(2, Math.min(page - 1, totalPages - 3));
      const end = Math.min(totalPages - 1, Math.max(page + 1, 4));
      if (start > 2) pages.push("ellipsis");
      for (let i = start; i <= end; i += 1) pages.push(i);
      if (end < totalPages - 1) pages.push("ellipsis");
      pages.push(totalPages);
    }
    return (
      <View style={{ alignItems: "center", gap: 8, paddingVertical: 8 }}>
        <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "center", flexWrap: "wrap", gap: 6 }}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Previous page"
            disabled={page <= 1}
            onPress={() => onSelectPage(Math.max(1, page - 1))}
            style={{
              minWidth: 38,
              height: 38,
              borderRadius: 10,
              borderWidth: 1,
              borderColor: borderCol,
              backgroundColor: tokens.card,
              alignItems: "center",
              justifyContent: "center",
              opacity: page <= 1 ? 0.4 : 1,
            }}
          >
            <Feather name="chevron-left" size={16} color={tokens.text} />
          </Pressable>
          {pages.map((entry, idx) =>
            entry === "ellipsis" ? (
              <Text key={"el-" + idx} style={{ paddingHorizontal: 4, color: tokens.muted, fontWeight: "700" }}>…</Text>
            ) : (
              <Pressable
                key={"pg-" + entry}
                accessibilityRole="button"
                accessibilityLabel={"Page " + entry}
                onPress={() => onSelectPage(entry)}
                style={{
                  minWidth: 38,
                  height: 38,
                  paddingHorizontal: 10,
                  borderRadius: 10,
                  borderWidth: 1,
                  borderColor: entry === page ? accent : borderCol,
                  backgroundColor: entry === page ? accent : tokens.card,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Text
                  style={{
                    fontSize: 13,
                    fontWeight: "700",
                    color: entry === page ? pickContrastInk(accent) : tokens.text,
                    fontVariant: ["tabular-nums"],
                  }}
                >
                  {entry}
                </Text>
              </Pressable>
            )
          )}
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Next page"
            disabled={page >= totalPages}
            onPress={() => onSelectPage(Math.min(totalPages, page + 1))}
            style={{
              minWidth: 38,
              height: 38,
              borderRadius: 10,
              borderWidth: 1,
              borderColor: borderCol,
              backgroundColor: tokens.card,
              alignItems: "center",
              justifyContent: "center",
              opacity: page >= totalPages ? 0.4 : 1,
            }}
          >
            <Feather name="chevron-right" size={16} color={tokens.text} />
          </Pressable>
        </View>
        <Text style={{ fontSize: 11.5, color: tokens.muted, fontVariant: ["tabular-nums"] }}>
          Page {page} of {totalPages}
        </Text>
      </View>
    );
  };

  if (isProductList && primaryListBlock) {
    const numCols = isTablet ? 3: 2;
    const accent = primaryListBlock.accent || tokens.accent;
    return (
      <%s
        ref={listRef as never}
        key={"grid-cols-" + numCols}
        style={{ flex: 1, backgroundColor: tokens.bg }}
        contentContainerStyle={{ padding: isTablet ? 24 : 16, gap: tokens.spacing.sectionGap }}
        onScroll={handleScroll}
        scrollEventThrottle={32}
        data={products}
        numColumns={numCols}
        %s
        keyExtractor={(item: StoreProduct) => String(item.id)}
        onEndReachedThreshold={0.4}
        onEndReached={
          paginationStyle === "infinite"
            ? () => {
                if (prodHasMore && !loadingMoreRef.current) {
                  void loadProducts(prodPage + 1, false);
                }
              }
            : undefined
        }
        refreshControl={
          <RefreshControl
            refreshing={prodRefreshing}
            onRefresh={() => {
              setProdRefreshing(true);
              void loadProducts(1, true);
            }}
          />
        }
        ListHeaderComponent={
          <View style={{ gap: tokens.spacing.sectionGap, marginBottom: tokens.spacing.sectionGap }}>
            {headerBlocks.map(renderStaticBlock)}
            <View style={[{ gap: 8 }, getBlockSpacingStyle(primaryListBlock)]}>
              <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
                <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>{primaryListBlock.title}</Text>
                {prodTotal > 0 && (
                  <Text style={{ fontSize: 12, color: tokens.muted, fontVariant: ["tabular-nums"] }}>
                    {prodTotal} items
                  </Text>
)}
              </View>
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
                {SORT_OPTIONS.map((opt, idx) => (
                  <Pressable
                    key={opt.id}
                    onPress={() => setSortIdx(idx)}
                    style={{
                      paddingHorizontal: 11,
                      paddingVertical: 6,
                      borderRadius: 999,
                      backgroundColor: sortIdx === idx ? accent: tokens.card,
                      borderWidth: 1,
                      borderColor: sortIdx === idx ? accent: borderCol,
                    }}
                  >
                    <Text style={{ fontSize: 11.5, fontWeight: "600", color: sortIdx === idx ? pickContrastInk(accent) : tokens.text }}>
                      {opt.label}
                    </Text>
                  </Pressable>
))}
                <Pressable
                  onPress={() => setOnSaleOnly((v) => !v)}
                  style={{
                    paddingHorizontal: 11,
                    paddingVertical: 6,
                    borderRadius: 999,
                    backgroundColor: onSaleOnly ? "#DC2626": tokens.card,
                    borderWidth: 1,
                    borderColor: onSaleOnly ? "#DC2626": borderCol,
                  }}
                >
                  <Text style={{ fontSize: 11.5, fontWeight: "600", color: onSaleOnly ? "#FFFFFF": tokens.text }}>On Sale</Text>
                </Pressable>
                <Pressable
                  onPress={() => setInStockOnly((v) => !v)}
                  style={{
                    paddingHorizontal: 11,
                    paddingVertical: 6,
                    borderRadius: 999,
                    backgroundColor: inStockOnly ? "#059669": tokens.card,
                    borderWidth: 1,
                    borderColor: inStockOnly ? "#059669": borderCol,
                  }}
                >
                  <Text style={{ fontSize: 11.5, fontWeight: "600", color: inStockOnly ? "#FFFFFF": tokens.text }}>In Stock</Text>
                </Pressable>
              </ScrollView>
              {prodError !== "" && (
                <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: "rgba(220,38,38,0.3)", borderRadius: 12, padding: 12, gap: 8 }}>
                  <Text style={{ fontSize: 12.5, color: "#DC2626", fontWeight: "600" }}>{prodError}</Text>
                  <Pressable
                    onPress={() => void loadProducts(1, true)}
                    style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 12, paddingVertical: 6, borderRadius: 8 }}
                  >
                    <Text style={{ color: pickContrastInk(accent), fontSize: 12, fontWeight: "700" }}>Retry</Text>
                  </Pressable>
                </View>
              )}
            </View>
          </View>
        }
        renderItem={({ item }: { item: StoreProduct }) => {
          const regular = parseInt(item.prices.regular_price || "0", 10);
          const current = parseInt(item.prices.price || "0", 10);
          const pct = item.on_sale ? computeSalePercent(regular, current): 0;
          const wished = isWishlisted(item.id);
          const canQuickAdd = (item.type === "simple" || !item.type) && (item.is_in_stock || item.is_on_backorder);
          return (
            <Pressable
              onPress={() => router.push(("/product/" + item.id) as never)}
              style={({ pressed }) => ({
                flex: 1,
                margin: 5,
                opacity: pressed ? 0.92: 1,
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                overflow: "hidden",
              })}
            >
              <View style={{ position: "relative" }}>
                {(() => {
                  const cardSrc = resolveBlockImageSource(item.images?.[0]?.src, item.slug, "hero-desk");
                  return cardSrc ? (
                    <Image
                      source={cardSrc}
                      recyclingKey={"prod-" + item.id}
                      cachePolicy="memory-disk"
                      transition={140}
                      contentFit="cover"
                      style={{ width: "100%%", height: 152 }}
                    />
                  ) : (
                    <View style={{ width: "100%%", height: 152, backgroundColor: borderCol, justifyContent: "center", alignItems: "center" }}>
                      <Text style={{ fontSize: 11, color: tokens.muted }}>No Image</Text>
                    </View>
                  );
                })()}
                {pct > 0 && (
                  <View style={{ position: "absolute", top: 8, left: 8, backgroundColor: "#DC2626", paddingHorizontal: 7, paddingVertical: 3, borderRadius: 6 }}>
                    <Text style={{ color: "#FFFFFF", fontSize: 10.5, fontWeight: "800", fontVariant: ["tabular-nums"] }}>-{pct}%%</Text>
                  </View>
)}
                <Pressable
                  onPress={() => toggleWishlist(item.id)}
                  style={{ position: "absolute", top: 8, right: 8, backgroundColor: "rgba(15,23,42,0.65)", paddingHorizontal: 8, paddingVertical: 4, borderRadius: 999 }}
                >
                  <Text style={{ color: wished ? "#F43F5E": "#FFFFFF", fontSize: 11, fontWeight: "700" }}>
                    {wished ? "Saved": "Save"}
                  </Text>
                </Pressable>
              </View>
              <View style={{ padding: 10, gap: 5 }}>
                <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }} numberOfLines={2}>
                  {item.name}
                </Text>
                <View style={{ flexDirection: "row", alignItems: "center", gap: 6 }}>
                  <Text style={{ fontSize: 14, fontWeight: "800", color: accent, fontVariant: ["tabular-nums"] }}>
                    {formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix)}
                  </Text>
                  {item.on_sale && regular > current && (
                    <Text style={{ fontSize: 11.5, color: tokens.muted, textDecorationLine: "line-through", fontVariant: ["tabular-nums"] }}>
                      {formatMinorPrice(item.prices.regular_price, item.prices.currency_minor_unit, item.prices.currency_symbol, item.prices.currency_prefix, item.prices.currency_suffix)}
                    </Text>
)}
                </View>
                {!item.is_in_stock && !item.is_on_backorder ? (
                  <Text style={{ fontSize: 11, fontWeight: "700", color: "#DC2626" }}>Out of Stock</Text>
): item.is_on_backorder ? (
                  <Text style={{ fontSize: 11, fontWeight: "700", color: "#D97706" }}>Backorder</Text>
): null}
                {canQuickAdd && primaryListBlock.props?.show_quick_add !== false && (
                  <Pressable
                    onPress={() => void addToCart(item.id, 1).catch(() => {})}
                    style={{
                      marginTop: 4,
                      backgroundColor: accent,
                      paddingVertical: 7,
                      borderRadius: 9,
                      borderCurve: "continuous",
                      alignItems: "center",
                    }}
                  >
                    <Text style={{ color: pickContrastInk(accent), fontSize: 12, fontWeight: "700" }}>Add to Cart</Text>
                  </Pressable>
)}
              </View>
            </Pressable>
);
        }}
        ListEmptyComponent={
          prodLoading ? (
            <View style={{ flexDirection: "row", gap: 10 }}>
              {[1, 2].map((k) => (
                <View key={k} style={{ flex: 1, height: 220, borderRadius: tokens.radius, backgroundColor: borderCol }} />
))}
            </View>
): (
            <View style={{ padding: 24, alignItems: "center" }}>
              <Text style={{ color: tokens.muted, fontSize: 13.5 }}>No products match your filters.</Text>
            </View>
)
        }
        ListFooterComponent={
          <View style={{ gap: 12, marginTop: 12, paddingBottom: bottomScrollPad }}>
            {renderPaginationFooter(
              prodPage,
              prodTotalPages,
              products.length,
              prodTotal,
              prodHasMore,
              prodLoadingMore,
              accent,
              "Products",
              () => void loadProducts(prodPage + 1, false),
              (nextPage) => {
                void loadProducts(nextPage, true);
                listRef.current?.scrollToOffset?.({ offset: 0, animated: true });
              }
            )}
            {footerBlocks.map(renderStaticBlock)}
          </View>
        }
      />
);
  }

  if (isPostsList && primaryListBlock) {
    const accent = primaryListBlock.accent || tokens.accent;
    return (
      <FlatList
        ref={listRef as never}
        style={{ flex: 1, backgroundColor: tokens.bg }}
        contentContainerStyle={{ padding: isTablet ? 24 : 16, gap: tokens.spacing.sectionGap }}
        onScroll={handleScroll}
        scrollEventThrottle={32}
        data={posts}
        initialNumToRender={4}
        maxToRenderPerBatch={4}
        windowSize={5}
        removeClippedSubviews={Platform.OS === "android"}
        keyExtractor={(item) => String(item.id)}
        onEndReachedThreshold={0.4}
        onEndReached={
          paginationStyle === "infinite"
            ? () => {
                if (postHasMore && !loadingMoreRef.current) {
                  void loadPosts(postPage + 1, false);
                }
              }
            : undefined
        }
        refreshControl={
          <RefreshControl
            refreshing={postRefreshing}
            onRefresh={() => {
              setPostRefreshing(true);
              void loadPosts(1, true);
            }}
          />
        }
        ListHeaderComponent={
          <View style={{ gap: 12, marginBottom: 4 }}>
            {headerBlocks.map(renderStaticBlock)}
            <View style={getBlockSpacingStyle(primaryListBlock)}>
              <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>{primaryListBlock.title}</Text>
            </View>
            {postError !== "" && (
              <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: "rgba(220,38,38,0.3)", borderRadius: 12, padding: 12, gap: 8 }}>
                <Text style={{ fontSize: 12.5, color: "#DC2626", fontWeight: "600" }}>{postError}</Text>
                <Pressable
                  onPress={() => void loadPosts(1, true)}
                  style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 12, paddingVertical: 6, borderRadius: 8 }}
                >
                  <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>Retry</Text>
                </Pressable>
              </View>
            )}
          </View>
        }
        renderItem={({ item }) => {
          const fm = item._embedded?.["wp:featuredmedia"]?.[0];
          const hero =
            fm?.media_details?.sizes?.medium_large?.source_url ||
            fm?.media_details?.sizes?.medium?.source_url ||
            fm?.source_url ||
            "";
          const author = item._embedded?.author?.[0]?.name || "Editorial";
          const readMin = estimateReadingMinutes(item.content?.rendered || item.excerpt.rendered);
          const dateLabel = item.date ? item.date.slice(0, 10): "";
          return (
            <Pressable
              onPress={() => router.push(("/post/" + item.id) as never)}
              style={({ pressed }) => ({
                opacity: pressed ? 0.92: 1,
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                overflow: "hidden",
                marginBottom: 10,
              })}
            >
              {hero !== "" && (
                <Image
                  source={{ uri: hero }}
                  recyclingKey={"post-" + item.id}
                  cachePolicy="memory-disk"
                  transition={140}
                  contentFit="cover"
                  style={{ width: "100%%", height: 170 }}
                />
)}
              <View style={{ padding: 14, gap: 6 }}>
                <Text style={{ fontSize: 11.5, fontWeight: "600", color: accent }}>
                  {author} · {dateLabel} · {readMin} min read
                </Text>
                <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }} numberOfLines={2}>
                  {item.title.rendered}
                </Text>
                {item.excerpt.rendered !== "" && (
                  <Text style={{ fontSize: 13, color: tokens.muted, lineHeight: 19 }} numberOfLines={3}>
                    {item.excerpt.rendered}
                  </Text>
)}
                <Pressable
                  onPress={() => router.push({ pathname: "/report-content", params: { targetId: String(item.id), targetType: "post" } } as never)}
                  style={{
                    marginTop: 4,
                    alignSelf: "flex-start",
                    paddingHorizontal: 10,
                    paddingVertical: 5,
                    borderRadius: 8,
                    borderCurve: "continuous",
                    borderWidth: 1,
                    borderColor: borderCol,
                  }}
                >
                  <Text style={{ fontSize: 11.5, fontWeight: "600", color: tokens.muted }}>Report</Text>
                </Pressable>
              </View>
            </Pressable>
);
        }}
        ListEmptyComponent={
          postLoading ? (
            <ActivityIndicator color={accent} style={{ padding: 24 }} />
): (
            <Text style={{ color: tokens.muted, textAlign: "center", padding: 24 }}>No articles found.</Text>
)
        }
        ListFooterComponent={
          <View style={{ gap: 12, paddingBottom: bottomScrollPad }}>
            {renderPaginationFooter(
              postPage,
              postTotalPages,
              posts.length,
              postTotal,
              postHasMore,
              postLoadingMore,
              accent,
              "Articles",
              () => void loadPosts(postPage + 1, false),
              (nextPage) => {
                void loadPosts(nextPage, true);
                listRef.current?.scrollToOffset?.({ offset: 0, animated: true });
              }
            )}
            {footerBlocks.map(renderStaticBlock)}
          </View>
        }
      />
);
  }

  return (
    <FlatList
      data={visibleBlocks}
      keyExtractor={(item) => item.id}
      renderItem={({ item }) => <View>{renderStaticBlock(item)}</View>}
      initialNumToRender={5}
      maxToRenderPerBatch={4}
      windowSize={5}
      removeClippedSubviews={Platform.OS === "android"}
      onScroll={handleScroll}
      scrollEventThrottle={32}
      contentContainerStyle={{ padding: isTablet ? 24: 16, paddingBottom: bottomScrollPad, gap: tokens.spacing.sectionGap }}
      style={{ flex: 1, backgroundColor: tokens.bg }}
    />
);
}
`
