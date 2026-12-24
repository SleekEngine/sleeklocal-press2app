package project

// buildAppDrawerTSX emits src/core/components/AppDrawer.tsx:
// Lightweight zero-bloat animated Slide-Out Navigation Drawer (0 extra npm deps).
func buildAppDrawerTSX() string {
	return `// SleekLocal Press2App — Lightweight Animated Slide-Out Navigation Drawer (0 extra deps)
import React, { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";
import {
  Animated,
  BackHandler,
  Linking,
  Modal,
  Pressable,
  ScrollView,
  StyleSheet,
  Switch,
  Text,
  View,
  useWindowDimensions,
} from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { Image } from "expo-image";
import * as WebBrowser from "expo-web-browser";
import { useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { fetchStoreCategories, fetchWordPressCategories, isOfflineSource, type StoreCategory } from "../api/storeApi";
import { useStore } from "../state/StoreContext";
import { resolveTabRoute } from "../utils/deepLinks";
import { resolveBlockImageSource } from "../utils/studioPhotos";

const APP_ICON_ASSET = require("../../../assets/icon.png");

type FeatherGlyphName = React.ComponentProps<typeof Feather>["name"];

const DRAWER_ICON_MAP: Record<string, FeatherGlyphName> = {
  menu: "menu",
  home: "home",
  "shopping-bag": "shopping-bag",
  "shopping-cart": "shopping-cart",
  search: "search",
  user: "user",
  package: "package",
  heart: "heart",
  shield: "shield",
  "file-text": "file-text",
  "rotate-ccw": "rotate-ccw",
  newspaper: "book-open",
  "book-open": "book-open",
  compass: "compass",
  mail: "mail",
  phone: "phone",
  "map-pin": "map-pin",
  headphones: "headphones",
  "play-circle": "play-circle",
  layers: "layers",
  grid: "grid",
  tag: "tag",
  sparkles: "zap",
  zap: "zap",
  bell: "bell",
  gift: "gift",
  truck: "truck",
  award: "award",
  "message-circle": "message-circle",
  globe: "globe",
  bookmark: "bookmark",
  info: "info",
  "help-circle": "help-circle",
  calendar: "calendar",
  star: "star",
  settings: "settings",
};

interface DrawerNavItem {
  id: string;
  label: string;
  icon?: string;
  target: string;
  section?: string;
}

interface DrawerContextValue {
  isOpen: boolean;
  openDrawer: () => void;
  closeDrawer: () => void;
}

const DrawerContext = createContext<DrawerContextValue>({
  isOpen: false,
  openDrawer: () => {},
  closeDrawer: () => {},
});

export function useAppDrawer(): DrawerContextValue {
  return useContext(DrawerContext);
}

function makeMonogram(name: string): string {
  const words = (name || "App").trim().split(/\s+/).filter(Boolean);
  if (words.length >= 2) {
    return (words[0][0] + words[1][0]).toUpperCase();
  }
  return (words[0] || "AP").slice(0, 2).toUpperCase();
}

const SAMPLE_DRAWER_CATEGORIES: Array<{ id: number; name: string }> = [
  { id: 1, name: "Featured" },
  { id: 2, name: "New Arrivals" },
  { id: 3, name: "Best Sellers" },
  { id: 4, name: "Special Offers" },
];

const SAMPLE_WP_DRAWER_CATEGORIES: Array<{ id: number; name: string }> = [
  { id: 1, name: "Featured" },
  { id: 2, name: "Guides" },
  { id: 3, name: "Latest News" },
  { id: 4, name: "Topics" },
];

export function DrawerProvider({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { setThemeOverride, user, profile, isLoggedIn, lang } = useStore();
  const { width: windowWidth } = useWindowDimensions();
  const [visible, setVisible] = useState(false);
  const [drawerCategories, setDrawerCategories] = useState<Array<{ id: number; name: string }>>([]);
  const isRight = tokens.drawerSide === "right";
  const drawerStyle = tokens.drawerStyle || "slide_over";
  const isFloatingCard = drawerStyle === "floating_card";
  const isScaleReveal = drawerStyle === "scale_reveal";
  const drawerWidth = Math.min(
    isScaleReveal ? 264 : isFloatingCard ? 296 : 308,
    Math.round(windowWidth * (isScaleReveal ? 0.68 : isFloatingCard ? 0.78 : 0.82))
  );
  const hiddenX = isRight ? drawerWidth + (isFloatingCard ? 24 : 0) : -(drawerWidth + (isFloatingCard ? 24 : 0));
  const progress = useRef(new Animated.Value(0)).current;

  const openDrawer = useCallback(() => {
    setVisible(true);
  }, []);

  const closeDrawer = useCallback(() => {
    Animated.timing(progress, {
      toValue: 0,
      duration: isScaleReveal ? 220 : 195,
      useNativeDriver: true,
    }).start(() => setVisible(false));
  }, [progress, isScaleReveal]);

  useEffect(() => {
    if (!visible) return;
    progress.setValue(0);
    Animated.timing(progress, {
      toValue: 1,
      duration: isScaleReveal ? 250 : 220,
      useNativeDriver: true,
    }).start();
  }, [visible, progress, isScaleReveal]);

  useEffect(() => {
    if (!visible || !isScaleReveal) return;
    const sub = BackHandler.addEventListener("hardwareBackPress", () => {
      closeDrawer();
      return true;
    });
    return () => sub.remove();
  }, [visible, isScaleReveal, closeDrawer]);

  const panelTranslateX = progress.interpolate({
    inputRange: [0, 1],
    outputRange: [hiddenX, 0],
  });
  const panelScale = progress.interpolate({
    inputRange: [0, 1],
    outputRange: [isFloatingCard ? 0.96 : 1, 1],
  });
  const contentTranslateX = progress.interpolate({
    inputRange: [0, 1],
    outputRange: [0, isRight ? -Math.round(drawerWidth * 0.96) : Math.round(drawerWidth * 0.96)],
  });
  const contentScale = progress.interpolate({
    inputRange: [0, 1],
    outputRange: [1, 0.87],
  });

  const drawerScreens = (schema.screens || []) as Array<{
    id?: string;
    blocks?: Array<{ type?: string; props?: Record<string, unknown> }>;
  }>;
  const hasCommerceDrawer = drawerScreens.some(
    (s) =>
      s.id === "shop" ||
      s.id === "cart" ||
      (s.blocks || []).some((b) => b.type === "product_grid" || b.type === "cart_summary")
  );
  const editorialScreen =
    drawerScreens.find((s) => (s.blocks || []).some((b) => b.type === "posts_feed")) ||
    drawerScreens[0];

  useEffect(() => {
    if (!visible || !tokens.drawerShowCategories || drawerCategories.length > 0) return;
    const fallbackCats = hasCommerceDrawer ? SAMPLE_DRAWER_CATEGORIES : SAMPLE_WP_DRAWER_CATEGORIES;
    if (isOfflineSource()) {
      setDrawerCategories(fallbackCats);
      return;
    }
    let active = true;
    const fetcher = hasCommerceDrawer ? fetchStoreCategories(lang) : fetchWordPressCategories(lang);
    void fetcher
      .then((cats: StoreCategory[]) => {
        if (!active) return;
        if (cats.length > 0) {
          setDrawerCategories(cats.slice(0, 8).map((c) => ({ id: c.id, name: c.name })));
        } else if (hasCommerceDrawer) {
          void fetchWordPressCategories(lang)
            .then((wpCats) => {
              if (!active) return;
              setDrawerCategories(
                wpCats.length > 0 ? wpCats.slice(0, 8).map((c) => ({ id: c.id, name: c.name })) : fallbackCats
              );
            })
            .catch(() => {
              if (active) setDrawerCategories(fallbackCats);
            });
        } else {
          setDrawerCategories(fallbackCats);
        }
      })
      .catch(() => {
        if (active) setDrawerCategories(fallbackCats);
      });
    return () => {
      active = false;
    };
  }, [visible, tokens.drawerShowCategories, drawerCategories.length, lang, hasCommerceDrawer]);

  const rawItems = ((schema.theme as { drawer_items?: DrawerNavItem[] } | undefined)?.drawer_items || []) as DrawerNavItem[];
  const showThemeToggle = (schema.theme as { drawer_show_theme_toggle?: boolean } | undefined)?.drawer_show_theme_toggle !== false;
  const drawerLogoDisplay = tokens.drawerLogoDisplay || "logo_text";
  const drawerLogoUrl = (tokens.drawerLogoUrl || "").trim();
  const homeHeaderLogoUrl = (() => {
    const homeScr = drawerScreens.find((s) => s.id === "home") || drawerScreens[0];
    const hdr = (homeScr?.blocks || []).find((b) => b.type === "header");
    return typeof hdr?.props?.logo_url === "string" ? hdr.props.logo_url.trim() : "";
  })();
  const explicitDrawerLogoUrl = drawerLogoUrl || homeHeaderLogoUrl;
  const drawerLogoSrc =
    drawerLogoDisplay !== "text_only"
      ? (resolveBlockImageSource(explicitDrawerLogoUrl, "", "") || APP_ICON_ASSET)
      : null;
  const mainItems = rawItems.filter((it) => it.section !== "legal");
  const legalItems = rawItems.filter((it) => it.section === "legal");
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.09)";
  const catalogRoute = hasCommerceDrawer
    ? resolveTabRoute("shop")
    : resolveTabRoute(editorialScreen?.id || "home");

  const navTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => {
    return () => {
      if (navTimerRef.current) {
        clearTimeout(navTimerRef.current);
        navTimerRef.current = null;
      }
    };
  }, []);

  const navigateTarget = (target: string) => {
    closeDrawer();
    const clean = (target || "").trim();
    if (!clean) return;
    const lower = clean.toLowerCase();
    if (
      lower.startsWith("javascript:") ||
      lower.startsWith("vbscript:") ||
      lower.startsWith("data:") ||
      lower.startsWith("file:")
    ) {
      return;
    }
    if (/^(tel:|mailto:)/i.test(clean)) {
      if (navTimerRef.current) clearTimeout(navTimerRef.current);
      navTimerRef.current = setTimeout(() => {
        navTimerRef.current = null;
        void Linking.openURL(clean).catch(() => {});
      }, 220);
      return;
    }
    if (/^https?:\/\//i.test(clean)) {
      if (navTimerRef.current) clearTimeout(navTimerRef.current);
      navTimerRef.current = setTimeout(() => {
        navTimerRef.current = null;
        void WebBrowser.openBrowserAsync(clean).catch(() => {});
      }, 220);
      return;
    }
    if (clean.startsWith("legal:")) {
      const slug = clean.slice("legal:".length);
      router.push(("/legal/" + slug) as never);
      return;
    }
    if (clean.startsWith("/")) {
      router.push(clean as never);
      return;
    }
    router.push(resolveTabRoute(clean) as never);
  };

  const drawerSurface = (
    <SafeAreaView style={{ flex: 1 }}>
              {/* Drawer Header: Brand or User Profile */}
              {tokens.drawerHeaderStyle === "profile" ? (
                <View
                  style={{
                    paddingHorizontal: 18,
                    paddingVertical: 16,
                    borderBottomWidth: 1,
                    borderBottomColor: borderCol,
                    gap: 10,
                  }}
                >
                  <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10 }}>
                    <View style={{ flexDirection: "row", alignItems: "center", gap: 11, flex: 1 }}>
                      <View
                        style={{
                          width: 42,
                          height: 42,
                          borderRadius: 999,
                          backgroundColor: tokens.accent,
                          alignItems: "center",
                          justifyContent: "center",
                        }}
                      >
                        {isLoggedIn && user ? (
                          <Text style={{ color: tokens.accentInk, fontWeight: "800", fontSize: 15 }}>
                            {makeMonogram(user.display_name || "Member")}
                          </Text>
                        ) : (
                          <Feather name="user" size={19} color={tokens.accentInk} />
                        )}
                      </View>
                      <View style={{ flex: 1 }}>
                        <Text
                          style={{ fontSize: 15.5, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}
                          numberOfLines={1}
                        >
                          {isLoggedIn && user ? user.display_name || "Member" : "Welcome, Guest"}
                        </Text>
                        <Text style={{ fontSize: 11.5, color: tokens.muted }} numberOfLines={1}>
                          {isLoggedIn && user ? profile?.email || "Connected Account" : "Sign in to sync orders & favorites"}
                        </Text>
                      </View>
                    </View>
                    <Pressable
                      onPress={closeDrawer}
                      accessibilityRole="button"
                      accessibilityLabel="Close menu"
                      style={{ width: 44, height: 44, borderRadius: 999, alignItems: "center", justifyContent: "center" }}
                    >
                      <Feather name="x" size={20} color={tokens.muted} />
                    </Pressable>
                  </View>
                  {!isLoggedIn && (
                    <Pressable
                      onPress={() => navigateTarget("/account/login")}
                      accessibilityRole="button"
                      style={{
                        backgroundColor: tokens.accent,
                        borderRadius: 10,
                        paddingVertical: 9,
                        alignItems: "center",
                      }}
                    >
                      <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 13 }}>
                        Sign In / Create Account
                      </Text>
                    </Pressable>
                  )}
                </View>
              ) : (
                <View
                  style={{
                    paddingHorizontal: 18,
                    paddingVertical: 16,
                    borderBottomWidth: 1,
                    borderBottomColor: borderCol,
                    flexDirection: "row",
                    alignItems: "center",
                    justifyContent: "space-between",
                    gap: 12,
                  }}
                >
                  {drawerLogoDisplay === "logo_only" ? (
                    <View style={{ flexDirection: "row", alignItems: "center", flex: 1 }}>
                      {drawerLogoSrc ? (
                        <Image
                          source={drawerLogoSrc}
                          contentFit="contain"
                          contentPosition="left"
                          cachePolicy="memory-disk"
                          accessibilityLabel={schema.name}
                          style={{ height: 34, width: 160, borderRadius: 6 }}
                        />
                      ) : (
                        <View
                          style={{
                            width: 38,
                            height: 38,
                            borderRadius: 11,
                            backgroundColor: tokens.accent,
                            alignItems: "center",
                            justifyContent: "center",
                          }}
                        >
                          <Text style={{ color: tokens.accentInk, fontWeight: "800", fontSize: 14 }}>
                            {makeMonogram(schema.name)}
                          </Text>
                        </View>
                      )}
                    </View>
                  ) : (
                    <View style={{ flexDirection: "row", alignItems: "center", gap: 11, flex: 1 }}>
                      {drawerLogoDisplay !== "text_only" && (
                        drawerLogoSrc ? (
                          <Image
                            source={drawerLogoSrc}
                            contentFit="contain"
                            contentPosition="left"
                            cachePolicy="memory-disk"
                            accessibilityLabel={schema.name}
                            style={
                              explicitDrawerLogoUrl
                                ? { height: 34, width: 72, borderRadius: 8 }
                                : { width: 38, height: 38, borderRadius: 11 }
                            }
                          />
                        ) : (
                          <View
                            style={{
                              width: 38,
                              height: 38,
                              borderRadius: 11,
                              backgroundColor: tokens.accent,
                              alignItems: "center",
                              justifyContent: "center",
                            }}
                          >
                            <Text style={{ color: tokens.accentInk, fontWeight: "800", fontSize: 14 }}>
                              {makeMonogram(schema.name)}
                            </Text>
                          </View>
                        )
                      )}
                      <View style={{ flex: 1 }}>
                        <Text
                          style={{ fontSize: 16, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}
                          numberOfLines={1}
                        >
                          {schema.name}
                        </Text>
                        <Text style={{ fontSize: 11.5, color: tokens.muted }} numberOfLines={1}>
                          {((schema.source as { site_name?: string } | undefined)?.site_name || "Navigation Menu")}
                        </Text>
                      </View>
                    </View>
                  )}
                  <Pressable
                    onPress={closeDrawer}
                    accessibilityRole="button"
                    accessibilityLabel="Close menu"
                    style={{ width: 44, height: 44, borderRadius: 999, alignItems: "center", justifyContent: "center" }}
                  >
                    <Feather name="x" size={20} color={tokens.muted} />
                  </Pressable>
                </View>
              )}

              <ScrollView style={{ flex: 1 }} contentContainerStyle={{ padding: 12, gap: 4 }}>
                {mainItems.map((item) => {
                  const glyph = DRAWER_ICON_MAP[(item.icon || "").toLowerCase()] || "chevron-right";
                  return (
                    <Pressable
                      key={item.id}
                      onPress={() => navigateTarget(item.target)}
                      accessibilityRole="button"
                      style={({ pressed }) => ({
                        flexDirection: "row",
                        alignItems: "center",
                        gap: 12,
                        paddingHorizontal: 12,
                        paddingVertical: 12,
                        borderRadius: 12,
                        backgroundColor: pressed ? (tokens.isDark ? "rgba(255,255,255,0.06)" : "rgba(15,23,42,0.05)") : "transparent",
                      })}
                    >
                      <Feather name={glyph} size={18} color={tokens.accent} />
                      <Text style={{ flex: 1, fontSize: 14.5, fontWeight: "600", color: tokens.text }} numberOfLines={1}>
                        {item.label}
                      </Text>
                      <Feather name="chevron-right" size={15} color={tokens.muted} />
                    </Pressable>
                  );
                })}

                {tokens.drawerShowCategories && drawerCategories.length > 0 && (
                  <View style={{ marginTop: 10, paddingTop: 10, borderTopWidth: 1, borderTopColor: borderCol, gap: 2 }}>
                    <Text
                      style={{
                        fontSize: 10.5,
                        fontWeight: "700",
                        letterSpacing: 0.6,
                        color: tokens.muted,
                        paddingHorizontal: 12,
                        marginBottom: 4,
                        textTransform: "uppercase",
                      }}
                    >
                      Categories
                    </Text>
                    {drawerCategories.map((cat) => (
                      <Pressable
                        key={cat.id}
                        onPress={() => {
                          closeDrawer();
                          router.push({ pathname: catalogRoute as never, params: { categoryId: String(cat.id) } } as never);
                        }}
                        accessibilityRole="button"
                        style={({ pressed }) => ({
                          flexDirection: "row",
                          alignItems: "center",
                          gap: 12,
                          minHeight: 42,
                          paddingHorizontal: 12,
                          paddingVertical: 9,
                          borderRadius: 10,
                          backgroundColor: pressed ? (tokens.isDark ? "rgba(255,255,255,0.06)" : "rgba(15,23,42,0.05)") : "transparent",
                        })}
                      >
                        <Feather name="tag" size={16} color={tokens.accent} />
                        <Text style={{ flex: 1, fontSize: 13.5, fontWeight: "600", color: tokens.text }} numberOfLines={1}>
                          {cat.name}
                        </Text>
                        <Feather name="chevron-right" size={14} color={tokens.muted} />
                      </Pressable>
                    ))}
                  </View>
                )}

                {legalItems.length > 0 && (
                  <View style={{ marginTop: 12, paddingTop: 12, borderTopWidth: 1, borderTopColor: borderCol, gap: 2 }}>
                    <Text
                      style={{
                        fontSize: 10.5,
                        fontWeight: "700",
                        letterSpacing: 0.6,
                        color: tokens.muted,
                        paddingHorizontal: 12,
                        marginBottom: 4,
                        textTransform: "uppercase",
                      }}
                    >
                      Legal &amp; Policies
                    </Text>
                    {legalItems.map((item) => {
                      const glyph = DRAWER_ICON_MAP[(item.icon || "").toLowerCase()] || "file-text";
                      return (
                      <Pressable
                        key={item.id}
                        onPress={() => navigateTarget(item.target)}
                        accessibilityRole="button"
                        accessibilityLabel={item.label}
                        style={({ pressed }) => ({
                          flexDirection: "row",
                          alignItems: "center",
                          gap: 12,
                          minHeight: 44,
                          paddingHorizontal: 12,
                          paddingVertical: 10,
                          borderRadius: 10,
                          backgroundColor: pressed ? (tokens.isDark ? "rgba(255,255,255,0.06)" : "rgba(15,23,42,0.05)") : "transparent",
                        })}
                      >
                          <Feather name={glyph} size={16} color={tokens.muted} />
                          <Text style={{ flex: 1, fontSize: 13.5, fontWeight: "500", color: tokens.muted }} numberOfLines={1}>
                            {item.label}
                          </Text>
                        </Pressable>
                      );
                    })}
                  </View>
                )}
              </ScrollView>

              {showThemeToggle && (
                <View
                  style={{
                    paddingHorizontal: 18,
                    paddingVertical: 14,
                    borderTopWidth: 1,
                    borderTopColor: borderCol,
                    flexDirection: "row",
                    alignItems: "center",
                    justifyContent: "space-between",
                  }}
                >
                  <View style={{ flexDirection: "row", alignItems: "center", gap: 10 }}>
                    <Feather name={tokens.isDark ? "moon" : "sun"} size={17} color={tokens.accent} />
                    <Text style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>Dark Appearance</Text>
                  </View>
                  <Switch
                    value={tokens.isDark}
                    onValueChange={(next) => setThemeOverride(next ? "dark" : "light")}
                    trackColor={{ false: "rgba(148,163,184,0.4)", true: tokens.accent }}
                    thumbColor="#FFFFFF"
                  />
                </View>
              )}
            </SafeAreaView>
  );

  if (isScaleReveal) {
    const revealBg = tokens.isDark ? "#060911" : "#E8EFF9";
    return (
      <DrawerContext.Provider value={{ isOpen: visible, openDrawer, closeDrawer }}>
        <View style={{ flex: 1, backgroundColor: revealBg }}>
          {visible && (
            <Animated.View
              style={{
                position: "absolute",
                top: 0,
                bottom: 0,
                left: isRight ? undefined : 0,
                right: isRight ? 0 : undefined,
                width: drawerWidth,
                backgroundColor: revealBg,
                opacity: progress,
              }}
            >
              {drawerSurface}
            </Animated.View>
          )}
          <Animated.View
            style={{
              flex: 1,
              backgroundColor: tokens.bg,
              borderRadius: visible ? 22 : 0,
              overflow: visible ? "hidden" : "visible",
              shadowColor: "#000000",
              shadowOpacity: visible ? 0.28 : 0,
              shadowRadius: visible ? 22 : 0,
              shadowOffset: { width: isRight ? 6 : -6, height: 6 },
              elevation: visible ? 14 : 0,
              transform: [{ translateX: contentTranslateX }, { scale: contentScale }],
            }}
          >
            {children}
            {visible && (
              <Pressable
                style={StyleSheet.absoluteFill}
                onPress={closeDrawer}
                accessibilityRole="button"
                accessibilityLabel="Close navigation drawer"
              />
            )}
          </Animated.View>
        </View>
      </DrawerContext.Provider>
    );
  }

  return (
    <DrawerContext.Provider value={{ isOpen: visible, openDrawer, closeDrawer }}>
      {children}
      <Modal visible={visible} transparent animationType="none" onRequestClose={closeDrawer}>
        <View
          style={{
            flex: 1,
            flexDirection: isRight ? "row-reverse" : "row",
            paddingVertical: isFloatingCard ? 14 : 0,
            paddingHorizontal: isFloatingCard ? 10 : 0,
          }}
        >
          <Animated.View
            style={{
              position: "absolute",
              top: 0,
              right: 0,
              bottom: 0,
              left: 0,
              backgroundColor: isFloatingCard ? "rgba(9, 12, 18, 0.44)" : "rgba(9, 12, 18, 0.54)",
              opacity: progress,
            }}
          >
            <Pressable style={{ flex: 1 }} onPress={closeDrawer} accessibilityLabel="Close navigation drawer" />
          </Animated.View>

          <Animated.View
            style={{
              width: drawerWidth,
              height: "100%",
              backgroundColor: tokens.card,
              borderRadius: isFloatingCard ? 22 : 0,
              borderWidth: isFloatingCard ? 1 : 0,
              borderRightWidth: isFloatingCard ? 1 : (isRight ? 0 : 1),
              borderLeftWidth: isFloatingCard ? 1 : (isRight ? 1 : 0),
              borderColor: borderCol,
              overflow: isFloatingCard ? "hidden" : "visible",
              transform: [{ translateX: panelTranslateX }, { scale: panelScale }],
              shadowColor: "#000000",
              shadowOpacity: isFloatingCard ? 0.3 : 0.25,
              shadowRadius: isFloatingCard ? 22 : 16,
              shadowOffset: { width: isRight ? -4 : 4, height: isFloatingCard ? 6 : 0 },
              elevation: 14,
            }}
          >
            {drawerSurface}
          </Animated.View>
        </View>
      </Modal>
    </DrawerContext.Provider>
  );
}
`
}

// buildEmptyStateCardTSX emits src/core/components/EmptyStateCard.tsx for Empty Cart, Search, Orders, and Wishlist.
func buildEmptyStateCardTSX() string {
	return `// SleekLocal Press2App — Customizable Native Empty State Card
import React from "react";
import { Pressable, Text, View } from "react-native";
import Feather from "@expo/vector-icons/Feather";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";

type FeatherGlyphName = React.ComponentProps<typeof Feather>["name"];

export function EmptyStateCard({
  icon,
  headline,
  message,
  ctaLabel,
  onPress,
}: {
  icon: FeatherGlyphName;
  headline: string;
  message: string;
  ctaLabel?: string;
  onPress?: () => void;
}) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.09)";
  const styleKind =
    (schema.system_screens as { empty_states?: { illustration_style?: string } } | undefined)?.empty_states?.illustration_style ||
    "icon_badge";

  return (
    <View
      style={{
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous",
        borderWidth: 1,
        borderColor: borderCol,
        padding: 24,
        alignItems: "center",
        gap: 10,
      }}
    >
      {styleKind !== "minimal" && (
        <View
          style={{
            width: 56,
            height: 56,
            borderRadius: 999,
            alignItems: "center",
            justifyContent: "center",
            backgroundColor: styleKind === "outlined" ? "transparent" : tokens.isDark ? "rgba(255,255,255,0.07)" : "rgba(15,23,42,0.05)",
            borderWidth: styleKind === "outlined" ? 1.5 : 0,
            borderColor: styleKind === "outlined" ? tokens.accent : "transparent",
          }}
        >
          <Feather name={icon} size={24} color={tokens.accent} />
        </View>
      )}
      <Text style={{ fontSize: 16, fontWeight: "700", color: tokens.text, textAlign: "center", fontFamily: tokens.headingFont }}>
        {headline}
      </Text>
      <Text style={{ fontSize: 13, color: tokens.muted, textAlign: "center", lineHeight: 19 }}>
        {message}
      </Text>
      {ctaLabel && onPress ? (
        <Pressable
          onPress={onPress}
          accessibilityRole="button"
          style={{
            marginTop: 4,
            backgroundColor: tokens.accent,
            paddingHorizontal: 18,
            paddingVertical: 11,
            borderRadius: 12,
            borderCurve: "continuous",
          }}
        >
          <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 13 }}>{ctaLabel}</Text>
        </Pressable>
      ) : null}
    </View>
  );
}
`
}

// buildSplashOverlayTSX emits src/core/components/SplashTransitionOverlay.tsx:
// Smoothly bridges native expo-splash-screen into the live app with zero flash (supports solid/gradient bg, tagline & subtle loader).
func buildSplashOverlayTSX(enableGradient bool) string {
	gradImport := ""
	bgWrapperOpen := `    <View style={{ flex: 1, backgroundColor: bgHex, alignItems: "center", justifyContent: "center", padding: 28, gap: 14 }}>`
	bgWrapperClose := `    </View>`
	if enableGradient {
		gradImport = "\nimport { LinearGradient } from \"expo-linear-gradient\";"
		bgWrapperOpen = `    <LinearGradient
      colors={isGradient ? [bgHex, gradEnd] : [bgHex, bgHex]}
      start={{ x: 0, y: 0 }}
      end={{ x: 1, y: 1 }}
      style={{ flex: 1, alignItems: "center", justifyContent: "center", padding: 28, gap: 14 }}
    >`
		bgWrapperClose = `    </LinearGradient>`
	}
	return `// SleekLocal Press2App — Smooth Zero-Flash Launch Splash Transition Overlay
import React, { useEffect, useRef } from "react";
import { ActivityIndicator, Animated, Text, View } from "react-native";
import { Image } from "expo-image";` + gradImport + `
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";

const SPLASH_ICON = require("../../../assets/splash-icon.png");

function makeSplashMonogram(name: string): string {
  const words = (name || "App").trim().split(/\s+/).filter(Boolean);
  if (words.length >= 2) return (words[0][0] + words[1][0]).toUpperCase();
  return (words[0] || "AP").slice(0, 2).toUpperCase();
}

export function SplashTransitionOverlay({ ready, onDone }: { ready: boolean; onDone: () => void }) {
  const tokens = useThemeTokens();
  const opacity = useRef(new Animated.Value(1)).current;
  const dot0 = useRef(new Animated.Value(0.35)).current;
  const dot1 = useRef(new Animated.Value(0.35)).current;
  const dot2 = useRef(new Animated.Value(0.35)).current;
  const splash = (schema.system_screens as {
    splash?: {
      bg_style?: string;
      bg_hex?: string;
      gradient_end_hex?: string;
      show_logo?: boolean;
      logo_mode?: string;
      tagline?: string;
      variant?: string;
      loader?: string;
    };
  } | undefined)?.splash;

  const isLight = splash?.variant === "light";
  const showLogo = splash?.show_logo !== false;
  const logoMode = (splash?.logo_mode || "auto").toLowerCase();
  const iconInitials =
    (((schema as { publish?: { icon_initials?: string } }).publish?.icon_initials) || "").trim() ||
    makeSplashMonogram(schema.name);
  const bgHex = splash?.bg_hex || (isLight ? "#FFFFFF" : "#090E17");
  const gradEnd = splash?.gradient_end_hex || tokens.accent;
  const isGradient = splash?.bg_style === "gradient";
  const fgColor = isLight ? "#0F172A" : "#F8FAFC";
  const subColor = isLight ? "#475569" : "rgba(248,250,252,0.72)";
  const loader = splash?.loader || "none";
  const useNative = process.env.EXPO_OS !== "web";

  useEffect(() => {
    if (loader !== "dots") return;
    const pulse = (val: typeof dot0, delay: number) =>
      Animated.loop(
        Animated.sequence([
          Animated.delay(delay),
          Animated.timing(val, { toValue: 1, duration: 320, useNativeDriver: useNative }),
          Animated.timing(val, { toValue: 0.3, duration: 320, useNativeDriver: useNative }),
          Animated.delay(Math.max(0, 320 - delay)),
        ])
      );
    const anims = [pulse(dot0, 0), pulse(dot1, 140), pulse(dot2, 280)];
    anims.forEach((a) => a.start());
    return () => {
      anims.forEach((a) => a.stop());
    };
  }, [loader, dot0, dot1, dot2, useNative]);

  useEffect(() => {
    if (!ready) return;
    const delayMs = loader !== "none" ? 280 : 90;
    let finished = false;
    const finishOnce = () => {
      if (finished) return;
      finished = true;
      onDone();
    };
    const timer = setTimeout(() => {
      Animated.timing(opacity, {
        toValue: 0,
        duration: 200,
        useNativeDriver: useNative,
      }).start(() => finishOnce());
    }, delayMs);
    const safetyTimer = setTimeout(finishOnce, delayMs + 340);
    return () => {
      clearTimeout(timer);
      clearTimeout(safetyTimer);
    };
  }, [ready, loader, opacity, onDone, useNative]);

  return (
    <Animated.View
      pointerEvents="none"
      style={{
        position: "absolute",
        top: 0,
        right: 0,
        bottom: 0,
        left: 0,
        zIndex: 99,
        opacity,
      }}
    >
` + bgWrapperOpen + `
      {showLogo && (
        logoMode === "monogram" ? (
          <View
            style={{
              width: 84,
              height: 84,
              borderRadius: 22,
              borderCurve: "continuous",
              backgroundColor: tokens.accent,
              borderWidth: 1.5,
              borderColor: isLight ? "rgba(15,23,42,0.14)" : "rgba(255,255,255,0.28)",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Text style={{ color: tokens.accentInk, fontSize: 30, fontWeight: "800", fontFamily: tokens.headingFont }}>
              {iconInitials.slice(0, 2).toUpperCase()}
            </Text>
          </View>
        ) : (
          <View
            style={{
              width: 84,
              height: 84,
              borderRadius: 22,
              borderCurve: "continuous",
              overflow: "hidden",
              borderWidth: 1.5,
              borderColor: isLight ? "rgba(15,23,42,0.12)" : "rgba(255,255,255,0.22)",
              alignItems: "center",
              justifyContent: "center",
            }}
          >
            <Image source={SPLASH_ICON} contentFit="cover" style={{ width: 84, height: 84 }} />
          </View>
        )
      )}
      <Text style={{ fontSize: 22, fontWeight: "800", color: fgColor, fontFamily: tokens.headingFont, textAlign: "center" }}>
        {schema.name}
      </Text>
      {splash?.tagline ? (
        <Text style={{ fontSize: 13.5, color: subColor, textAlign: "center", maxWidth: 260, lineHeight: 20 }}>
          {splash.tagline}
        </Text>
      ) : null}
      {loader === "spinner" && <ActivityIndicator color={isLight ? tokens.accent : "#FFFFFF"} style={{ marginTop: 10 }} />}
      {loader === "dots" && (
        <View style={{ flexDirection: "row", gap: 7, marginTop: 10 }}>
          {[dot0, dot1, dot2].map((dotAnim, i) => (
            <Animated.View
              key={i}
              style={{
                width: 8,
                height: 8,
                borderRadius: 999,
                backgroundColor: isLight ? tokens.accent : "#FFFFFF",
                opacity: dotAnim,
                transform: [
                  {
                    scale: dotAnim.interpolate({
                      inputRange: [0.3, 1],
                      outputRange: [0.82, 1.16],
                    }),
                  },
                ],
              }}
            />
          ))}
        </View>
      )}
` + bgWrapperClose + `
    </Animated.View>
  );
}
`
}

// buildWelcomeRouteTSX emits src/app/welcome.tsx:
// Optional First-Launch Welcome / Onboarding Slides (2-4 swipeable slides, shown once via AsyncStorage).
func buildWelcomeRouteTSX() string {
	return `// SleekLocal Press2App — First-Launch Welcome / Onboarding Slides
import React, { useRef, useState } from "react";
import { FlatList, Pressable, Text, View, useWindowDimensions } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import AsyncStorage from "@react-native-async-storage/async-storage";
import { Image } from "expo-image";
import { useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../config/app-schema.json";
import { useThemeTokens } from "../hooks/useThemeTokens";
import { resolveBlockImageSource } from "../core/utils/studioPhotos";

export const WELCOME_SEEN_KEY = "sleek_welcome_seen_v1";

type FeatherGlyphName = React.ComponentProps<typeof Feather>["name"];

interface WelcomeSlide {
  id: string;
  icon?: string;
  title: string;
  subtitle: string;
  photo?: string;
  image_url?: string;
}

const SLIDE_ICON_MAP: Record<string, FeatherGlyphName> = {
  sparkles: "star",
  "shopping-bag": "shopping-bag",
  bell: "bell",
  heart: "heart",
  truck: "truck",
  shield: "shield",
  compass: "compass",
  zap: "zap",
};

export default function WelcomeOnboardingRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { width } = useWindowDimensions();
  const listRef = useRef<React.ComponentRef<typeof FlatList<WelcomeSlide>> | null>(null);
  const [activeIdx, setActiveIdx] = useState(0);

  const welcomeCfg = (schema.system_screens as {
    welcome?: {
      skip_label?: string;
      cta_label?: string;
      slides?: WelcomeSlide[];
    };
  } | undefined)?.welcome;

  const slides: WelcomeSlide[] =
    welcomeCfg?.slides && welcomeCfg.slides.length > 0
      ? welcomeCfg.slides
      : [
          {
            id: "s1",
            icon: "sparkles",
            title: "Welcome to " + schema.name,
            subtitle: "Fast, calm native browsing synced directly with WordPress.",
          },
          {
            id: "s2",
            icon: "shopping-bag",
            title: "Built for Everyday Speed",
            subtitle: "Browse offline, save favorites, and check out seamlessly.",
          },
        ];

  const skipLabel = welcomeCfg?.skip_label || "Skip";
  const ctaLabel = welcomeCfg?.cta_label || "Get Started";
  const isLast = activeIdx >= slides.length - 1;

  const finishOnboarding = async () => {
    try {
      await AsyncStorage.setItem(WELCOME_SEEN_KEY, "1");
    } catch {
      // Ignore storage error
    }
    router.replace("/(tabs)/" as never);
  };

  const handlePrimary = () => {
    if (isLast) {
      void finishOnboarding();
      return;
    }
    const next = Math.min(slides.length - 1, activeIdx + 1);
    setActiveIdx(next);
    listRef.current?.scrollToIndex({ index: next, animated: true });
  };

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <View style={{ flexDirection: "row", justifyContent: "flex-end", paddingHorizontal: 20, paddingTop: 8 }}>
        <Pressable onPress={() => void finishOnboarding()} accessibilityRole="button" style={{ padding: 8 }}>
          <Text style={{ fontSize: 13.5, fontWeight: "600", color: tokens.muted }}>{skipLabel}</Text>
        </Pressable>
      </View>

      <FlatList
        ref={listRef}
        horizontal
        pagingEnabled
        showsHorizontalScrollIndicator={false}
        data={slides}
        keyExtractor={(item, idx) => item.id || String(idx)}
        getItemLayout={(_, index) => ({ length: width, offset: width * index, index })}
        onScrollToIndexFailed={({ index }) => {
          listRef.current?.scrollToOffset({ offset: Math.max(0, index * width), animated: true });
        }}
        onMomentumScrollEnd={(ev) => {
          const idx = Math.round(ev.nativeEvent.contentOffset.x / Math.max(1, width));
          setActiveIdx(Math.max(0, Math.min(slides.length - 1, idx)));
        }}
        renderItem={({ item }) => {
          const imgSrc = resolveBlockImageSource(item.image_url, item.photo);
          const glyph = SLIDE_ICON_MAP[(item.icon || "").toLowerCase()] || "star";
          return (
            <View style={{ width, paddingHorizontal: 28, justifyContent: "center", alignItems: "center", gap: 20 }}>
              {imgSrc ? (
                <Image
                  source={imgSrc}
                  cachePolicy="memory-disk"
                  contentFit="cover"
                  style={{ width: Math.min(280, width - 56), height: 240, borderRadius: 24 }}
                />
              ) : (
                <View
                  style={{
                    width: 112,
                    height: 112,
                    borderRadius: 32,
                    borderCurve: "continuous",
                    backgroundColor: tokens.card,
                    borderWidth: 1,
                    borderColor: tokens.border,
                    alignItems: "center",
                    justifyContent: "center",
                  }}
                >
                  <Feather name={glyph} size={42} color={tokens.accent} />
                </View>
              )}
              <View style={{ alignItems: "center", gap: 10, maxWidth: 310 }}>
                <Text
                  style={{
                    fontSize: 24,
                    fontWeight: "800",
                    color: tokens.text,
                    textAlign: "center",
                    fontFamily: tokens.headingFont,
                  }}
                >
                  {item.title}
                </Text>
                <Text style={{ fontSize: 14.5, color: tokens.muted, textAlign: "center", lineHeight: 22 }}>
                  {item.subtitle}
                </Text>
              </View>
            </View>
          );
        }}
      />

      <View style={{ paddingHorizontal: 24, paddingBottom: 24, gap: 18 }}>
        <View style={{ flexDirection: "row", justifyContent: "center", gap: 7 }}>
          {slides.map((s, idx) => (
            <View
              key={s.id || String(idx)}
              style={{
                width: idx === activeIdx ? 22 : 7,
                height: 7,
                borderRadius: 999,
                backgroundColor: idx === activeIdx ? tokens.accent : tokens.border,
              }}
            />
          ))}
        </View>

        <Pressable
          onPress={handlePrimary}
          accessibilityRole="button"
          style={{
            backgroundColor: tokens.accent,
            paddingVertical: 15,
            borderRadius: 14,
            borderCurve: "continuous",
            alignItems: "center",
          }}
        >
          <Text style={{ color: tokens.accentInk, fontSize: 15, fontWeight: "800" }}>
            {isLast ? ctaLabel : "Next"}
          </Text>
        </Pressable>
      </View>
    </SafeAreaView>
  );
}
`
}

// buildNotFoundRouteTSX emits src/app/+not-found.tsx:
// Branded 404 Not Found screen replacing Expo Router's default unstyled fallback.
func buildNotFoundRouteTSX() string {
	return `// SleekLocal Press2App — Branded 404 Not Found Screen
import React from "react";
import { Pressable, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../config/app-schema.json";
import { useThemeTokens } from "../hooks/useThemeTokens";

export default function NotFoundScreen() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const cfg = (schema.system_screens as {
    offline_not_found?: {
      not_found_headline?: string;
      not_found_message?: string;
      not_found_cta_label?: string;
    };
  } | undefined)?.offline_not_found;

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", alignItems: "center", padding: 28 }}>
      <View
        style={{
          width: "100%",
          maxWidth: 340,
          backgroundColor: tokens.card,
          borderRadius: tokens.radius + 4,
          borderCurve: "continuous",
          borderWidth: 1,
          borderColor: tokens.border,
          padding: 26,
          alignItems: "center",
          gap: 12,
        }}
      >
        <View
          style={{
            width: 60,
            height: 60,
            borderRadius: 999,
            backgroundColor: tokens.isDark ? "rgba(255,255,255,0.08)" : "rgba(15,23,42,0.05)",
            alignItems: "center",
            justifyContent: "center",
          }}
        >
          <Feather name="compass" size={26} color={tokens.accent} />
        </View>
        <Text style={{ fontSize: 11.5, fontWeight: "800", letterSpacing: 1, color: tokens.accent }}>404</Text>
        <Text
          style={{
            fontSize: 20,
            fontWeight: "800",
            color: tokens.text,
            textAlign: "center",
            fontFamily: tokens.headingFont,
          }}
        >
          {cfg?.not_found_headline || "Page not found"}
        </Text>
        <Text style={{ fontSize: 13.5, color: tokens.muted, textAlign: "center", lineHeight: 20 }}>
          {cfg?.not_found_message || "The screen or link you opened isn't available in this app."}
        </Text>
        <Pressable
          onPress={() => router.replace("/(tabs)/" as never)}
          accessibilityRole="button"
          style={{
            marginTop: 6,
            backgroundColor: tokens.accent,
            paddingHorizontal: 20,
            paddingVertical: 12,
            borderRadius: 12,
            borderCurve: "continuous",
          }}
        >
          <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 14 }}>
            {cfg?.not_found_cta_label || "Back to Home"}
          </Text>
        </Pressable>
      </View>
    </SafeAreaView>
  );
}
`
}
