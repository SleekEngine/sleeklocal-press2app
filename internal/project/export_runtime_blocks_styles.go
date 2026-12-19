package project

const blockRendererTmplTail = `    if (block.type === "profile_card") {
      return <ProfileHubBlock key={block.id} block={block} accent={accent} />;
    }

    if (block.type === "header") {
      return (
        <View key={block.id} style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", paddingVertical: 4 }}>
          <View>
            <Text style={{ fontSize: 22, fontWeight: "800", color: tokens.text }}>{block.title}</Text>
            {typeof block.props?.subtitle === "string" && (
              <Text style={{ fontSize: 12.5, color: tokens.muted }}>{block.props.subtitle}</Text>
)}
          </View>
          {typeof block.props?.right_badge === "string" && (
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
                {block.props.right_badge}{block.action?.target === "cart" && itemCount > 0 ? " (" + itemCount + ")": ""}
              </Text>
            </Pressable>
)}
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
          getPresetCardStyle(block.style_preset, tokens, borderCol),
          { opacity: pressed ? 0.9: 1, gap: 4 },
        ]}
      >
        <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text, fontFamily: tokens.headingFont }}>{block.title}</Text>
        {typeof block.props?.subtitle === "string" && (
          <Text style={{ fontSize: 13.5, color: tokens.muted }}>{block.props.subtitle}</Text>
)}
        {typeof block.props?.body === "string" && (
          <Text style={{ fontSize: 13.5, color: tokens.muted }}>{block.props.body}</Text>
)}
      </Pressable>
);
  };

  if (isProductList && primaryListBlock) {
    const numCols = isTablet ? 3: 2;
    const accent = primaryListBlock.accent || tokens.accent;
    return (
      <%s
        key={"grid-cols-" + numCols}
        style={{ flex: 1, backgroundColor: tokens.bg }}
        contentContainerStyle={{ padding: isTablet ? 24: 16, gap: 12 }}
        onScroll={handleScroll}
        scrollEventThrottle={32}
        data={products}
        numColumns={numCols}
        keyExtractor={(item: StoreProduct) => String(item.id)}
        onEndReachedThreshold={0.4}
        onEndReached={() => {
          if (prodHasMore && !loadingMoreRef.current) {
            void loadProducts(prodPage + 1, false);
          }
        }}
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
          <View style={{ gap: 12, marginBottom: 12 }}>
            {headerBlocks.map(renderStaticBlock)}
            <View style={{ gap: 8 }}>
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
                    <Text style={{ fontSize: 11.5, fontWeight: "600", color: sortIdx === idx ? "#FFFFFF": tokens.text }}>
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
                    <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>Retry</Text>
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
                {item.images?.[0]?.src ? (
                  <Image
                    source={{ uri: item.images[0].src }}
                    recyclingKey={"prod-" + item.id}
                    contentFit="cover"
                    style={{ width: "100%%", height: 152 }}
                  />
): (
                  <View style={{ width: "100%%", height: 152, backgroundColor: borderCol, justifyContent: "center", alignItems: "center" }}>
                    <Text style={{ fontSize: 11, color: tokens.muted }}>No Image</Text>
                  </View>
)}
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
                    {formatMinorPrice(item.prices.price, item.prices.currency_minor_unit, item.prices.currency_symbol)}
                  </Text>
                  {item.on_sale && regular > current && (
                    <Text style={{ fontSize: 11.5, color: tokens.muted, textDecorationLine: "line-through", fontVariant: ["tabular-nums"] }}>
                      {formatMinorPrice(item.prices.regular_price, item.prices.currency_minor_unit, item.prices.currency_symbol)}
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
                    <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>Add to Cart</Text>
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
          <View style={{ gap: 12, marginTop: 12, paddingBottom: (schema.widgets.support_whatsapp || schema.widgets.support_phone || schema.widgets.support_email) ? 96 : 28 }}>
            {prodHasMore && <ActivityIndicator color={accent} />}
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
        style={{ flex: 1, backgroundColor: tokens.bg }}
        contentContainerStyle={{ padding: isTablet ? 24: 16, gap: 12 }}
        onScroll={handleScroll}
        scrollEventThrottle={32}
        data={posts}
        keyExtractor={(item) => String(item.id)}
        onEndReachedThreshold={0.4}
        onEndReached={() => {
          if (postHasMore && !loadingMoreRef.current) {
            void loadPosts(postPage + 1, false);
          }
        }}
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
            <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text }}>{primaryListBlock.title}</Text>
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
          const hero = item._embedded?.["wp:featuredmedia"]?.[0]?.source_url || "";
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
          <View style={{ gap: 12, paddingBottom: (schema.widgets.support_whatsapp || schema.widgets.support_phone || schema.widgets.support_email) ? 96 : 28 }}>
            {postHasMore && <ActivityIndicator color={accent} />}
            {footerBlocks.map(renderStaticBlock)}
          </View>
        }
      />
);
  }

  const hasSupportFab = Boolean(
    schema.widgets.support_whatsapp || schema.widgets.support_phone || schema.widgets.support_email
  );
  return (
    <ScrollView
      onScroll={handleScroll}
      scrollEventThrottle={32}
      contentContainerStyle={{ padding: isTablet ? 24: 16, paddingBottom: hasSupportFab ? 96 : 28, gap: 12 }}
      style={{ flex: 1, backgroundColor: tokens.bg }}
    >
      {visibleBlocks.map(renderStaticBlock)}
    </ScrollView>
);
}
`
