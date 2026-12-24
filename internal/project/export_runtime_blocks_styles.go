package project

const blockRendererTmplTail = `    if (block.type === "profile_card") {
      return <ProfileHubBlock key={block.id} block={block} accent={accent} hasLegalLinksBlock={hasLegalLinksBlock} />;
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
      const rawRightBadge = typeof block.props?.right_badge === "string" ? block.props.right_badge.trim() : "";
      const isCartHeaderBadge =
        block.action?.target === "cart" ||
        /\b(cart|bag|order)\b/i.test(rawRightBadge);
      const rightBadgeEl =
        rawRightBadge !== "" ? (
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
              {rawRightBadge}{isCartHeaderBadge && itemCount > 0 ? " (" + itemCount + ")" : ""}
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
        const searchScreens = (schema.screens || []) as Array<{ id: string; blocks?: Array<{ visible?: boolean; type?: string }> }>;
        const targetScreenId =
          searchScreens.find((s) => s.id === "search")?.id ||
          searchScreens.find((s) => Array.isArray(s.blocks) && s.blocks.some((b) => b.visible !== false && b.type === "search_bar"))?.id ||
          searchScreens.find((s) => s.id === "shop")?.id ||
          searchScreens.find(
            (s) =>
              s.id !== "home" &&
              s.id !== "profile" &&
              s.id !== "product_detail" &&
              s.id !== "post_detail" &&
              Array.isArray(s.blocks) &&
              s.blocks.some((b) => b.visible !== false && (b.type === "listing_cards" || b.type === "product_grid" || b.type === "posts_feed" || b.type === "feature_cards"))
          )?.id ||
          searchScreens[1]?.id ||
          searchScreens[0]?.id ||
          "home";
        const searchRoute = resolveTabRoute(targetScreenId);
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
    schema.widgets.support_whatsapp ||
      schema.widgets.support_phone ||
      schema.widgets.support_email ||
      (schema.widgets as { support_chat_url?: string }).support_chat_url
  );
  const floatingPillTab = tokens.navigationMode !== "drawer_only" && tokens.tabBarStyle === "floating_pill";
  const centerActionTab = tokens.navigationMode !== "drawer_only" && tokens.tabBarStyle === "center_action";
  const bottomScrollPad =
    (hasSupportFab ? (floatingPillTab ? 156 : 96) : (floatingPillTab ? 104 : 28)) +
    (centerActionTab ? 36 : 0);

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
    const baseCols = isTablet ? 3 : 2;
    const numCols = gridViewMode === "list" ? 1 : baseCols;
    const accent = primaryListBlock.accent || tokens.accent;
    const showSortBar = primaryListBlock.props?.show_sort !== false;
    const showFilterSheet =
      typeof primaryListBlock.props?.show_filter_sheet === "boolean"
        ? primaryListBlock.props.show_filter_sheet
        : primaryListBlock.data_binding === "woo:all" || primaryListBlock.data_binding === "woo:featured";
    const activeFilterCount =
      (pricePreset !== "all" || minPriceText.trim() !== "" || maxPriceText.trim() !== "" ? 1 : 0) +
      (onSaleOnly ? 1 : 0) +
      (inStockOnly ? 1 : 0) +
      Object.values(selectedAttrFilters).filter(Boolean).length;
    return (
      <>
      <%s
        ref={listRef as never}
        key={"grid-cols-" + numCols}
        style={{ flex: 1, backgroundColor: tokens.bg }}
        contentContainerStyle={{ padding: isTablet ? 24 : 16, paddingBottom: bottomScrollPad, gap: tokens.spacing.sectionGap }}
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
              <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 8 }}>
                <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>{primaryListBlock.title}</Text>
                <View style={{ flexDirection: "row", alignItems: "center", gap: 8 }}>
                  {prodTotal > 0 && (
                    <Text style={{ fontSize: 12, color: tokens.muted, fontVariant: ["tabular-nums"] }}>
                      {prodTotal} items
                    </Text>
                  )}
                  {showSortBar && (
                    <View style={{ flexDirection: "row", borderWidth: 1, borderColor: borderCol, borderRadius: 8, overflow: "hidden", backgroundColor: tokens.card }}>
                      <Pressable
                        accessibilityRole="button"
                        accessibilityLabel="Grid view"
                        onPress={() => setGridViewMode("grid")}
                        style={{ paddingHorizontal: 8, paddingVertical: 5, backgroundColor: gridViewMode === "grid" ? accent : "transparent" }}
                      >
                        <Feather name="grid" size={14} color={gridViewMode === "grid" ? pickContrastInk(accent) : tokens.muted} />
                      </Pressable>
                      <Pressable
                        accessibilityRole="button"
                        accessibilityLabel="List view"
                        onPress={() => setGridViewMode("list")}
                        style={{ paddingHorizontal: 8, paddingVertical: 5, backgroundColor: gridViewMode === "list" ? accent : "transparent" }}
                      >
                        <Feather name="list" size={14} color={gridViewMode === "list" ? pickContrastInk(accent) : tokens.muted} />
                      </Pressable>
                    </View>
                  )}
                </View>
              </View>
              {(showSortBar || showFilterSheet) && (
              <ScrollView horizontal showsHorizontalScrollIndicator={false} contentContainerStyle={{ gap: 8 }}>
                {showFilterSheet && (
                  <Pressable
                    accessibilityRole="button"
                    accessibilityLabel="Open filters"
                    onPress={() => setFilterSheetOpen(true)}
                    style={{
                      flexDirection: "row",
                      alignItems: "center",
                      gap: 5,
                      paddingHorizontal: 11,
                      paddingVertical: 6,
                      borderRadius: 999,
                      backgroundColor: activeFilterCount > 0 ? accent : tokens.card,
                      borderWidth: 1,
                      borderColor: activeFilterCount > 0 ? accent : borderCol,
                    }}
                  >
                    <Feather name="sliders" size={12} color={activeFilterCount > 0 ? pickContrastInk(accent) : tokens.text} />
                    <Text style={{ fontSize: 11.5, fontWeight: "700", color: activeFilterCount > 0 ? pickContrastInk(accent) : tokens.text }}>
                      {activeFilterCount > 0 ? "Filters (" + activeFilterCount + ")" : "Filters"}
                    </Text>
                  </Pressable>
                )}
                {showSortBar && SORT_OPTIONS.map((opt, idx) => (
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
              )}
              {cartError !== "" && (
                <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: "rgba(220,38,38,0.3)", borderRadius: 12, padding: 10 }}>
                  <Text style={{ fontSize: 12.5, color: tokens.errorText, fontWeight: "600" }}>{cartError}</Text>
                </View>
              )}
              {prodError !== "" && (
                <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: "rgba(220,38,38,0.3)", borderRadius: 12, padding: 12, gap: 8 }}>
                  <Text style={{ fontSize: 12.5, color: tokens.errorText, fontWeight: "600" }}>{prodError}</Text>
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
        renderItem={({ item }: { item: StoreProduct }) => (
          <UnifiedProductCard
            item={item}
            accent={accent}
            showQuickAdd={primaryListBlock.props?.show_quick_add !== false}
            horizontal={gridViewMode === "list"}
            imageHeight={isTablet ? 180 : 152}
            recyclingPrefix="prod"
            cardStyle={gridViewMode === "list" ? { marginBottom: 8 } : { flex: 1, margin: 5 }}
          />
        )}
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
          <View style={{ gap: 12, marginTop: 12 }}>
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
      <Modal visible={filterSheetOpen} transparent animationType="slide" onRequestClose={() => setFilterSheetOpen(false)}>
        <KeyboardAvoidingView
          behavior={Platform.OS === "ios" ? "padding" : "height"}
          style={{ flex: 1, justifyContent: "flex-end", backgroundColor: "rgba(0,0,0,0.5)" }}
        >
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Close filter sheet"
            onPress={() => setFilterSheetOpen(false)}
            style={StyleSheet.absoluteFill}
          />
          <View
            style={{
              backgroundColor: tokens.bg,
              borderTopLeftRadius: 22,
              borderTopRightRadius: 22,
              borderCurve: "continuous",
              maxHeight: "82%%",
              padding: 18,
              gap: 14,
            }}
          >
            <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
              <Text style={{ fontSize: 17, fontWeight: "800", color: tokens.text }}>Filter Products</Text>
              <Pressable onPress={() => setFilterSheetOpen(false)} style={{ padding: 6 }}>
                <Feather name="x" size={20} color={tokens.muted} />
              </Pressable>
            </View>
            <ScrollView showsVerticalScrollIndicator={false} contentContainerStyle={{ gap: 14 }}>
              <View style={{ gap: 8 }}>
                <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>Price Range</Text>
                <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
                  {(
                    [
                      { id: "all", label: "All" },
                      { id: "under50", label: "Under $50" },
                      { id: "50_150", label: "$50–$150" },
                      { id: "over150", label: "$150+" },
                    ] as const
                  ).map((pr) => {
                    const active = pricePreset === pr.id && minPriceText === "" && maxPriceText === "";
                    return (
                      <Pressable
                        key={pr.id}
                        onPress={() => {
                          setPricePreset(pr.id);
                          setMinPriceText("");
                          setMaxPriceText("");
                        }}
                        style={{
                          paddingHorizontal: 12,
                          paddingVertical: 7,
                          borderRadius: 999,
                          backgroundColor: active ? accent : tokens.card,
                          borderWidth: 1,
                          borderColor: active ? accent : borderCol,
                        }}
                      >
                        <Text style={{ fontSize: 12, fontWeight: "700", color: active ? pickContrastInk(accent) : tokens.text }}>
                          {pr.label}
                        </Text>
                      </Pressable>
                    );
                  })}
                </View>
                <View style={{ flexDirection: "row", gap: 10 }}>
                  <TextInput
                    value={minPriceText}
                    onChangeText={(t) => {
                      setMinPriceText(t);
                      setPricePreset("all");
                    }}
                    keyboardType="numeric"
                    placeholder="Min price"
                    placeholderTextColor={tokens.muted}
                    style={{ flex: 1, minWidth: 0, backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, paddingHorizontal: 12, paddingVertical: 9, fontSize: 13 }}
                  />
                  <TextInput
                    value={maxPriceText}
                    onChangeText={(t) => {
                      setMaxPriceText(t);
                      setPricePreset("all");
                    }}
                    keyboardType="numeric"
                    placeholder="Max price"
                    placeholderTextColor={tokens.muted}
                    style={{ flex: 1, minWidth: 0, backgroundColor: tokens.card, color: tokens.text, borderWidth: 1, borderColor: borderCol, borderRadius: 10, paddingHorizontal: 12, paddingVertical: 9, fontSize: 13 }}
                  />
                </View>
              </View>

              <View style={{ flexDirection: "row", gap: 10 }}>
                <Pressable
                  onPress={() => setOnSaleOnly((v) => !v)}
                  style={{
                    flex: 1,
                    paddingVertical: 11,
                    paddingHorizontal: 12,
                    borderRadius: 12,
                    borderWidth: 1,
                    borderColor: onSaleOnly ? "#DC2626" : borderCol,
                    backgroundColor: onSaleOnly ? "rgba(220,38,38,0.14)" : tokens.card,
                    alignItems: "center",
                  }}
                >
                  <Text style={{ fontSize: 13, fontWeight: "700", color: onSaleOnly ? "#DC2626" : tokens.text }}>On Sale Only</Text>
                </Pressable>
                <Pressable
                  onPress={() => setInStockOnly((v) => !v)}
                  style={{
                    flex: 1,
                    paddingVertical: 11,
                    paddingHorizontal: 12,
                    borderRadius: 12,
                    borderWidth: 1,
                    borderColor: inStockOnly ? "#059669" : borderCol,
                    backgroundColor: inStockOnly ? "rgba(5,150,105,0.14)" : tokens.card,
                    alignItems: "center",
                  }}
                >
                  <Text style={{ fontSize: 13, fontWeight: "700", color: inStockOnly ? "#059669" : tokens.text }}>In Stock Only</Text>
                </Pressable>
              </View>

              {attrFacets.slice(0, 2).map((facet) => (
                <View key={facet.taxonomy} style={{ gap: 8 }}>
                  <Text style={{ fontSize: 13, fontWeight: "700", color: tokens.text }}>{facet.name}</Text>
                  <View style={{ flexDirection: "row", flexWrap: "wrap", gap: 8 }}>
                    {facet.terms.map((term) => {
                      const active = selectedAttrFilters[facet.taxonomy] === term.slug;
                      return (
                        <Pressable
                          key={term.slug}
                          onPress={() =>
                            setSelectedAttrFilters((prev) => ({
                              ...prev,
                              [facet.taxonomy]: active ? "" : term.slug,
                            }))
                          }
                          style={{
                            paddingHorizontal: 12,
                            paddingVertical: 7,
                            borderRadius: 10,
                            borderWidth: 1,
                            borderColor: active ? accent : borderCol,
                            backgroundColor: active ? accent : tokens.card,
                          }}
                        >
                          <Text style={{ fontSize: 12, fontWeight: "600", color: active ? pickContrastInk(accent) : tokens.text }}>
                            {term.name}
                          </Text>
                        </Pressable>
                      );
                    })}
                  </View>
                </View>
              ))}
            </ScrollView>

            <View style={{ flexDirection: "row", gap: 10, paddingTop: 6, borderTopWidth: StyleSheet.hairlineWidth, borderTopColor: borderCol }}>
              <Pressable
                onPress={() => {
                  setPricePreset("all");
                  setMinPriceText("");
                  setMaxPriceText("");
                  setOnSaleOnly(false);
                  setInStockOnly(false);
                  setSelectedAttrFilters({});
                }}
                style={{ flex: 1, paddingVertical: 12, borderRadius: 12, borderWidth: 1, borderColor: borderCol, alignItems: "center" }}
              >
                <Text style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>Clear All</Text>
              </Pressable>
              <Pressable
                onPress={() => setFilterSheetOpen(false)}
                style={{ flex: 1.5, paddingVertical: 12, borderRadius: 12, backgroundColor: accent, alignItems: "center" }}
              >
                <Text style={{ fontSize: 13.5, fontWeight: "700", color: pickContrastInk(accent) }}>Apply Filters</Text>
              </Pressable>
            </View>
          </View>
        </KeyboardAvoidingView>
      </Modal>
      </>
);
  }

  if (isPostsList && primaryListBlock) {
    const accent = primaryListBlock.accent || tokens.accent;
    return (
      <FlatList
        ref={listRef as never}
        style={{ flex: 1, backgroundColor: tokens.bg }}
        contentContainerStyle={{ padding: isTablet ? 24 : 16, paddingBottom: bottomScrollPad, gap: tokens.spacing.sectionGap }}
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
                <Text style={{ fontSize: 12.5, color: tokens.errorText, fontWeight: "600" }}>{postError}</Text>
                <Pressable
                  onPress={() => void loadPosts(1, true)}
                  style={{ alignSelf: "flex-start", backgroundColor: accent, paddingHorizontal: 12, paddingVertical: 6, borderRadius: 8 }}
                >
                  <Text style={{ color: pickContrastInk(accent), fontSize: 12, fontWeight: "700" }}>Retry</Text>
                </Pressable>
              </View>
            )}
          </View>
        }
        renderItem={({ item, index }) => {
          const fm = item._embedded?.["wp:featuredmedia"]?.[0];
          const hero =
            fm?.media_details?.sizes?.medium_large?.source_url ||
            fm?.media_details?.sizes?.medium?.source_url ||
            fm?.source_url ||
            "";
          const author = item._embedded?.author?.[0]?.name || "Editorial";
          const readMin = estimateReadingMinutes(item.content?.rendered || item.excerpt.rendered);
          const dateLabel = item.date ? item.date.slice(0, 10) : "";
          const showExcerpt = primaryListBlock.props?.show_excerpt !== false;
          const isLead = index === 0;
          const menuOpen = postMenuId === item.id;
          return (
            <Pressable
              onPress={() => router.push(("/post/" + item.id) as never)}
              style={({ pressed }) => ({
                opacity: pressed ? 0.92 : 1,
                backgroundColor: tokens.card,
                borderRadius: tokens.radius,
                borderCurve: "continuous",
                borderWidth: 1,
                borderColor: borderCol,
                overflow: "hidden",
                marginBottom: 10,
              })}
            >
              {isLead && hero !== "" && (
                <Image
                  source={{ uri: hero }}
                  recyclingKey={"post-" + item.id}
                  cachePolicy="memory-disk"
                  transition={140}
                  contentFit="cover"
                  style={{ width: "100%%", height: 176 }}
                />
              )}
              <View style={{ padding: 14, flexDirection: isLead ? "column" : "row", gap: 12, alignItems: isLead ? "stretch" : "flex-start" }}>
                <View style={{ flex: 1, gap: 5 }}>
                  <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
                    <Text style={{ flex: 1, fontSize: 11.5, fontWeight: "600", color: accent }} numberOfLines={1}>
                      {author} · {dateLabel} · {readMin} min
                    </Text>
                    <Pressable
                      accessibilityRole="button"
                      accessibilityLabel="More article actions"
                      hitSlop={8}
                      onPress={(e) => {
                        e.stopPropagation();
                        setPostMenuId(menuOpen ? null : item.id);
                      }}
                      style={{ width: 28, height: 28, borderRadius: 14, alignItems: "center", justifyContent: "center" }}
                    >
                      <Feather name="more-horizontal" size={16} color={tokens.muted} />
                    </Pressable>
                  </View>
                  <Text style={{ fontSize: isLead ? 17 : 15, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }} numberOfLines={2}>
                    {item.title.rendered}
                  </Text>
                  {showExcerpt && item.excerpt.rendered !== "" && (
                    <Text style={{ fontSize: 13, color: tokens.muted, lineHeight: 19 }} numberOfLines={isLead ? 3 : 2}>
                      {item.excerpt.rendered}
                    </Text>
                  )}
                  {menuOpen && (
                    <View style={{ flexDirection: "row", alignItems: "center", gap: 8, marginTop: 4 }}>
                      <Pressable
                        onPress={(e) => {
                          e.stopPropagation();
                          setPostMenuId(null);
                          router.push({ pathname: "/report-content", params: { targetId: String(item.id), targetType: "post" } } as never);
                        }}
                        style={{
                          flexDirection: "row",
                          alignItems: "center",
                          gap: 5,
                          paddingHorizontal: 10,
                          paddingVertical: 6,
                          borderRadius: 8,
                          borderWidth: 1,
                          borderColor: borderCol,
                          backgroundColor: tokens.bg,
                        }}
                      >
                        <Feather name="flag" size={12} color={tokens.muted} />
                        <Text style={{ fontSize: 12, fontWeight: "600", color: tokens.muted }}>Report Content</Text>
                      </Pressable>
                    </View>
                  )}
                </View>
                {!isLead && hero !== "" && (
                  <Image
                    source={{ uri: hero }}
                    recyclingKey={"post-thumb-" + item.id}
                    cachePolicy="memory-disk"
                    transition={140}
                    contentFit="cover"
                    style={{ width: 78, height: 78, borderRadius: Math.max(8, tokens.radius - 3) }}
                  />
                )}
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
          <View style={{ gap: 12 }}>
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
