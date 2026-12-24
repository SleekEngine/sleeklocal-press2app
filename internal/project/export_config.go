package project

import (
	"encoding/json"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func renderThemeTokensTS(theme ThemeConfig) string {
	norm := NormalizeThemeConfig(theme)
	gradEnd := norm.GradientEndHex
	if gradEnd == "" {
		gradEnd = norm.PrimaryHex
	}
	return fmt.Sprintf(`export interface ThemeTokensConfig {
  primary: string;
  primaryDark: string;
  mode: "light" | "dark" | "system";
  fontPreset: string;
  radius: "sharp" | "soft" | "pill";
  navigationMode: "tabs" | "tabs_drawer" | "drawer_only";
  tabBarStyle: "standard" | "floating_pill" | "active_pill" | "top_line" | "dot" | "center_action";
  tabBarSurface: "auto" | "dark" | "brand";
  tabBarLabels: "always" | "active_only" | "icons_only";
  drawerHeaderStyle: "brand" | "profile";
  drawerLogoDisplay: "logo_text" | "logo_only" | "text_only";
  drawerLogoUrl: string;
  drawerSide: "left" | "right";
  drawerStyle: "slide_over" | "floating_card" | "scale_reveal";
  drawerShowCategories: boolean;
  colorStyle: "solid" | "gradient";
  gradientEnd: string;
  gradientAngle: 90 | 135 | 180;
  surfaceMood: "clean" | "warm_paper" | "midnight" | "tinted";
  density: "compact" | "balanced" | "airy";
}

export const ThemeTokens: ThemeTokensConfig = {
  primary: %q,
  primaryDark: %q,
  mode: %q,
  fontPreset: %q,
  radius: %q,
  navigationMode: %q,
  tabBarStyle: %q,
  tabBarSurface: %q,
  tabBarLabels: %q,
  drawerHeaderStyle: %q,
  drawerLogoDisplay: %q,
  drawerLogoUrl: %q,
  drawerSide: %q,
  drawerStyle: %q,
  drawerShowCategories: %t,
  colorStyle: %q,
  gradientEnd: %q,
  gradientAngle: %d,
  surfaceMood: %q,
  density: %q,
};
`, norm.PrimaryHex, norm.DarkHex, norm.Mode, norm.FontPreset, norm.Radius,
		norm.NavigationMode, norm.TabBarStyle, norm.TabBarSurface, norm.TabBarLabels,
		norm.DrawerHeaderStyle, norm.DrawerLogoDisplay, norm.DrawerLogoURL, norm.DrawerSide, norm.DrawerStyle, norm.DrawerShowCategories,
		norm.ColorStyle, gradEnd, norm.GradientAngle, norm.SurfaceMood, norm.Density)
}


func buildExpoAppJSON(proj AppProject, flags FeatureFlags, outDir string, filesWritten *[]string) ([]byte, string, error) {
	sys := NormalizeSystemScreensConfig(proj.SystemScreens, proj)
	splashBG := nonEmpty(sys.Splash.BgHex, nonEmpty(proj.Publish.SplashBG, "#090E17"))
	splashPluginCfg := map[string]any{
		"image":           "./assets/splash-icon.png",
		"backgroundColor": splashBG,
		"imageWidth":      200,
	}
	if strings.EqualFold(sys.Splash.Variant, "light") {
		splashPluginCfg["dark"] = map[string]any{
			"image":           "./assets/splash-icon.png",
			"backgroundColor": "#090E17",
		}
	}
	plugins := []any{
		[]any{"expo-router", map[string]any{"root": "./src/app"}},
		"expo-secure-store",
		[]any{"expo-splash-screen", splashPluginCfg},
		[]any{"expo-build-properties", map[string]any{
			"android": map[string]any{
				"compileSdkVersion":                    CompileAndroidAPI,
				"targetSdkVersion":                     TargetAndroidAPI,
				"ndkVersion":                           TargetAndroidNDK,
				"enableProguardInReleaseBuilds":        true,
				"enableShrinkResourcesInReleaseBuilds": true,
			},
		}},
	}
	iosInfoPlist := map[string]any{}
	androidPerms := []string{"android.permission.INTERNET"}
	if flags.EnableBarcode {
		camDesc := "Allow camera access to scan product barcodes and SKUs."
		iosInfoPlist["NSCameraUsageDescription"] = camDesc
		androidPerms = append(androidPerms, "android.permission.CAMERA")
		plugins = append(plugins, []any{"expo-camera", map[string]any{"cameraPermission": camDesc}})
	}
	if flags.EnableBiometric {
		faceDesc := "Allow Face ID unlock to protect your saved customer account."
		iosInfoPlist["NSFaceIDUsageDescription"] = faceDesc
		androidPerms = append(androidPerms, "android.permission.USE_BIOMETRIC")
		plugins = append(plugins, []any{"expo-local-authentication", map[string]any{"faceIDPermission": faceDesc}})
	}
	if flags.EnablePush {
		androidPerms = append(androidPerms, "android.permission.POST_NOTIFICATIONS")
		plugins = append(plugins, "expo-notifications")
	}
	if flags.EnableAudio {
		plugins = append(plugins, "expo-audio")
	}
	if flags.EffectiveATTEnabled {
		attDesc := fmt.Sprintf("Allow %s to measure campaign performance and deliver relevant updates across apps and websites.", nonEmpty(proj.Name, "this app"))
		iosInfoPlist["NSUserTrackingUsageDescription"] = attDesc
		plugins = append(plugins, []any{"expo-tracking-transparency", map[string]any{"userTrackingPermission": attDesc}})
	}
	bundleID := SanitizeBundleID(proj.Publish.BundleID, proj.Slug)
	wpHost := extractPublicHost(proj.Source.WPURL)
	// Accurate NSPrivacyCollectedDataTypes declaring every customer field sent to WordPress/WooCommerce.
	collectedDataTypes := []map[string]any{
		{
			"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypeUserID",
			"NSPrivacyCollectedDataTypeLinked":   true,
			"NSPrivacyCollectedDataTypeTracking": false,
			"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
		},
		{
			"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypeEmailAddress",
			"NSPrivacyCollectedDataTypeLinked":   true,
			"NSPrivacyCollectedDataTypeTracking": false,
			"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
		},
		{
			"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypeName",
			"NSPrivacyCollectedDataTypeLinked":   true,
			"NSPrivacyCollectedDataTypeTracking": false,
			"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
		},
	}
	if flags.HasCommerce {
		collectedDataTypes = append(collectedDataTypes,
			map[string]any{
				"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypePhysicalAddress",
				"NSPrivacyCollectedDataTypeLinked":   true,
				"NSPrivacyCollectedDataTypeTracking": false,
				"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
			},
			map[string]any{
				"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypePhoneNumber",
				"NSPrivacyCollectedDataTypeLinked":   true,
				"NSPrivacyCollectedDataTypeTracking": false,
				"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
			},
			map[string]any{
				"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypePurchaseHistory",
				"NSPrivacyCollectedDataTypeLinked":   true,
				"NSPrivacyCollectedDataTypeTracking": false,
				"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
			},
		)
	}
	iosObj := map[string]any{
		"supportsTablet":   true,
		"bundleIdentifier": bundleID,
		"privacyManifests": map[string]any{
			"NSPrivacyTracking":           flags.EffectiveATTEnabled,
			"NSPrivacyTrackingDomains":    []string{},
			"NSPrivacyCollectedDataTypes": collectedDataTypes,
			"NSPrivacyAccessedAPITypes": []map[string]any{
				{
					"NSPrivacyAccessedAPIType":        "NSPrivacyAccessedAPICategoryUserDefaults",
					"NSPrivacyAccessedAPITypeReasons": []string{"CA92.1"},
				},
				{
					"NSPrivacyAccessedAPIType":        "NSPrivacyAccessedAPICategoryFileTimestamp",
					"NSPrivacyAccessedAPITypeReasons": []string{"C617.1"},
				},
				{
					"NSPrivacyAccessedAPIType":        "NSPrivacyAccessedAPICategoryDiskSpace",
					"NSPrivacyAccessedAPITypeReasons": []string{"E174.1"},
				},
			},
		},
	}
	if len(iosInfoPlist) > 0 {
		iosObj["infoPlist"] = iosInfoPlist
	}
	if flags.HasDeepLinks && wpHost != "" {
		iosObj["associatedDomains"] = []string{"applinks:" + wpHost}
	}
	androidObj := map[string]any{
		"package":     bundleID,
		"permissions": androidPerms,
		"blockedPermissions": []string{
			"android.permission.READ_EXTERNAL_STORAGE",
			"android.permission.WRITE_EXTERNAL_STORAGE",
			"android.permission.MANAGE_EXTERNAL_STORAGE",
		},
		"adaptiveIcon": map[string]any{
			"foregroundImage": "./assets/adaptive-icon.png",
			"backgroundColor": splashBG,
		},
	}
	if flags.HasDeepLinks && wpHost != "" {
		androidObj["intentFilters"] = []map[string]any{
			{
				"action":     "VIEW",
				"autoVerify": true,
				"data": []map[string]any{
					{"scheme": "https", "host": wpHost, "pathPrefix": "/product"},
					{"scheme": "https", "host": wpHost, "pathPrefix": "/post"},
				},
				"category": []string{"BROWSABLE", "DEFAULT"},
			},
		}
	}
	if gsPath := strings.TrimSpace(proj.Publish.GoogleServicesJSONPath); gsPath != "" {
		gsBytes, gErr := ValidateGoogleServicesJSONFile(gsPath)
		if gErr != nil {
			return nil, "", gErr
		}
		if wErr := os.WriteFile(filepath.Join(outDir, "google-services.json"), gsBytes, 0o644); wErr != nil {
			return nil, "", wErr
		}
		androidObj["googleServicesFile"] = "./google-services.json"
		*filesWritten = append(*filesWritten, "google-services.json")
	}
	extraObj := map[string]any{
		"expoSdkTarget":  TargetExpoSDK,
		"androidApi":     TargetAndroidAPI,
		"wordpressUrl":   proj.Source.WPURL,
		"hybridCheckout": proj.Publish.HybridCheckout,
		"offlineCaching": proj.Publish.OfflineCaching,
		"features":       flags,
	}
	if easPID := strings.TrimSpace(proj.Publish.EASProjectID); easPID != "" {
		extraObj["eas"] = map[string]any{
			"projectId": easPID,
		}
	}
	appObj := map[string]any{
		"expo": map[string]any{
			"name":               proj.Name,
			"slug":               proj.Slug,
			"version":            nonEmpty(proj.Publish.Version, "1.0.0"),
			"scheme":             proj.Slug,
			"orientation":        "portrait",
			"icon":               "./assets/icon.png",
			"userInterfaceStyle": mapUserInterfaceStyle(proj.Theme.Mode),
			"ios":                iosObj,
			"android":            androidObj,
			"web": map[string]any{
				"favicon": "./assets/favicon.png",
			},
			"plugins": plugins,
			"extra":   extraObj,
		},
	}
	appBytes, err := json.MarshalIndent(appObj, "", " ")
	if err != nil {
		return nil, "", err
	}
	return appBytes, bundleID, nil
}

func buildEasIgnore() string {
	return `# Safe.easignore generated by SleekLocal Press2App
# Note:.easignore overrides.gitignore — keep secrets, keystores, and logs excluded!
node_modules/
.expo/
.git/
.env
.env.*
*.local
*.jks
*.keystore
*.p12
*.mobileprovision
*.log
tmp/
dist/
`
}

func buildTsConfigJSON() string {
	return `{
  "extends": "expo/tsconfig.base",
  "compilerOptions": {
    "strict": true
  }
}
`
}

func buildUseThemeTokensTS() string {
	return `import { Platform, useColorScheme } from "react-native";
import { ThemeTokens } from "../theme/tokens";
import { useOptionalThemeOverride } from "../core/state/StoreContext";

function parseHexRgb(hex: string): [number, number, number] {
  const clean = hex.replace("#", "").trim();
  const full = clean.length === 3 ? clean.split("").map((c) => c + c).join("") : clean;
  if (!/^[0-9a-fA-F]{6}$/.test(full)) return [37, 99, 235];
  return [
    parseInt(full.slice(0, 2), 16),
    parseInt(full.slice(2, 4), 16),
    parseInt(full.slice(4, 6), 16),
  ];
}

function rgbToHex(r: number, g: number, b: number): string {
  const clamp = (v: number) => Math.max(0, Math.min(255, Math.round(v)));
  return (
    "#" +
    [clamp(r), clamp(g), clamp(b)]
      .map((n) => n.toString(16).padStart(2, "0"))
      .join("")
      .toUpperCase()
  );
}

function computeRelativeLuminance(hex: string): number {
  const rgb = parseHexRgb(hex).map((v) => {
    const c = v / 255;
    return c <= 0.03928 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
  });
  return 0.2126 * rgb[0] + 0.7152 * rgb[1] + 0.0722 * rgb[2];
}

function contrastRatio(hexA: string, hexB: string): number {
  const l1 = computeRelativeLuminance(hexA);
  const l2 = computeRelativeLuminance(hexB);
  return (Math.max(l1, l2) + 0.05) / (Math.min(l1, l2) + 0.05);
}

export function pickContrastInk(hex: string): "#FFFFFF" | "#0F172A" {
  const onWhite = contrastRatio(hex, "#FFFFFF");
  const onDark = contrastRatio(hex, "#0F172A");
  if (onWhite >= 4.5 && onWhite >= onDark) return "#FFFFFF";
  if (onDark >= 4.5 && onDark > onWhite) return "#0F172A";
  return onWhite >= onDark ? "#FFFFFF" : "#0F172A";
}

function computeGradientVeil(startHex: string, endHex: string): { ink: "#FFFFFF" | "#0F172A"; veilAlpha: number } {
  const a = parseHexRgb(startHex);
  const b = parseHexRgb(endHex);
  const stops = [0, 0.25, 0.5, 0.75, 1].map((t) => [
    a[0] + (b[0] - a[0]) * t,
    a[1] + (b[1] - a[1]) * t,
    a[2] + (b[2] - a[2]) * t,
  ]);
  const stopHexes = stops.map(([r, g, bl]) => rgbToHex(r, g, bl));
  const minWhite = Math.min(...stopHexes.map((h) => contrastRatio(h, "#FFFFFF")));
  const minDark = Math.min(...stopHexes.map((h) => contrastRatio(h, "#0F172A")));
  if (minDark >= 4.5 && minDark > minWhite + 1.2) {
    return { ink: "#0F172A", veilAlpha: 0 };
  }
  if (minWhite >= 4.5) {
    return { ink: "#FFFFFF", veilAlpha: 0 };
  }
  const veil: [number, number, number] = [15, 23, 42];
  for (let alpha = 0.24; alpha <= 0.68; alpha += 0.04) {
    const minC = Math.min(
      ...stops.map(([sr, sg, sb]) => {
        const blended = rgbToHex(
          sr * (1 - alpha) + veil[0] * alpha,
          sg * (1 - alpha) + veil[1] * alpha,
          sb * (1 - alpha) + veil[2] * alpha
        );
        return contrastRatio(blended, "#FFFFFF");
      })
    );
    if (minC >= 4.5) {
      return { ink: "#FFFFFF", veilAlpha: Number(alpha.toFixed(2)) };
    }
  }
  return { ink: "#FFFFFF", veilAlpha: 0.68 };
}

export function useThemeTokens() {
  const scheme = useColorScheme();
  const themeOverride = useOptionalThemeOverride();
  const isDark =
    themeOverride !== null
      ? themeOverride === "dark"
      : ThemeTokens.mode === "dark" || (ThemeTokens.mode === "system" && scheme === "dark");
  const presetLower = ThemeTokens.fontPreset.toLowerCase();
  const isEditorial = presetLower.includes("serif");
  const isGeometric = presetLower.includes("geometric") || presetLower.includes("rounded");
  const headingFont = isEditorial
    ? Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, serif" })
    : isGeometric
      ? Platform.select({ ios: "Avenir Next", android: "sans-serif-medium", default: "'Avenir Next', 'Poppins', sans-serif" })
      : Platform.select({ ios: "System", android: "sans-serif", default: "system-ui, -apple-system, sans-serif" });
  const headingTracking = isEditorial ? -0.15 : isGeometric ? 0.35 : -0.3;
  const accent = isDark ? ThemeTokens.primaryDark : ThemeTokens.primary;
  const gradientStart = ThemeTokens.primary;
  const gradientEnd = ThemeTokens.gradientEnd || ThemeTokens.primary;
  const gradContrast = ThemeTokens.colorStyle === "gradient"
    ? computeGradientVeil(gradientStart, gradientEnd)
    : { ink: pickContrastInk(accent), veilAlpha: 0 };
  const bg = isDark
    ? ThemeTokens.surfaceMood === "midnight" ? "#07090F" : "#0A0C10"
    : ThemeTokens.surfaceMood === "warm_paper"
      ? "#FAF8F5"
      : ThemeTokens.surfaceMood === "tinted"
        ? "#F4F7FB"
        : "#F6F7F9";
  const card = isDark
    ? ThemeTokens.surfaceMood === "midnight" ? "#111622" : "#141821"
    : ThemeTokens.surfaceMood === "warm_paper"
      ? "#FFFDF9"
      : "#FFFFFF";
  const border = isDark ? "rgba(255, 255, 255, 0.11)" : "rgba(15, 23, 42, 0.09)";
  const spacing =
    ThemeTokens.density === "compact"
      ? { sectionGap: 10, cardPad: 10, rowGap: 8 }
      : ThemeTokens.density === "airy"
        ? { sectionGap: 20, cardPad: 16, rowGap: 14 }
        : { sectionGap: 14, cardPad: 13, rowGap: 10 };
  return {
    isDark,
    accent,
    accentInk: pickContrastInk(accent),
    surfaceInk: ThemeTokens.colorStyle === "gradient" ? gradContrast.ink : pickContrastInk(accent),
    colorStyle: ThemeTokens.colorStyle,
    gradientStart,
    gradientEnd,
    gradientVeilAlpha: gradContrast.veilAlpha,
    gradientAngle: ThemeTokens.gradientAngle,
    surfaceMood: ThemeTokens.surfaceMood,
    density: ThemeTokens.density,
    spacing,
    bg,
    card,
    border,
    text: isDark ? "#F8FAFC" : "#0F172A",
    muted: isDark ? "#94A3B8" : "#475569",
    errorText: isDark ? "#F87171" : "#DC2626",
    radius: ThemeTokens.radius === "sharp" ? 6 : ThemeTokens.radius === "pill" ? 18 : 12,
    navigationMode: ThemeTokens.navigationMode,
    tabBarStyle: ThemeTokens.tabBarStyle,
    tabBarSurface: ThemeTokens.tabBarSurface,
    tabBarLabels: ThemeTokens.tabBarLabels,
    drawerHeaderStyle: ThemeTokens.drawerHeaderStyle,
    drawerLogoDisplay: ThemeTokens.drawerLogoDisplay,
    drawerLogoUrl: ThemeTokens.drawerLogoUrl,
    drawerSide: ThemeTokens.drawerSide,
    drawerStyle: ThemeTokens.drawerStyle,
    drawerShowCategories: ThemeTokens.drawerShowCategories,
    fontPreset: ThemeTokens.fontPreset,
    headingFont,
    headingTracking,
  };
}
`
}

func buildAccentSurfaceTSX(enableGradient bool) string {
	if !enableGradient {
		return `import React from "react";
import { StyleProp, View, ViewStyle } from "react-native";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function AccentSurface({
  accentOverride,
  style,
  children,
}: {
  accentOverride?: string;
  style?: StyleProp<ViewStyle>;
  children?: React.ReactNode;
}) {
  const tokens = useThemeTokens();
  return <View style={[{ backgroundColor: accentOverride || tokens.accent }, style]}>{children}</View>;
}
`
	}
	return `import React from "react";
import { StyleProp, StyleSheet, View, ViewStyle } from "react-native";
import { LinearGradient } from "expo-linear-gradient";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function AccentSurface({
  accentOverride,
  style,
  children,
}: {
  accentOverride?: string;
  style?: StyleProp<ViewStyle>;
  children?: React.ReactNode;
}) {
  const tokens = useThemeTokens();
  if (accentOverride || tokens.colorStyle !== "gradient") {
    return <View style={[{ backgroundColor: accentOverride || tokens.accent }, style]}>{children}</View>;
  }
  const endPt =
    tokens.gradientAngle === 90
      ? { x: 1, y: 0 }
      : tokens.gradientAngle === 180
        ? { x: 0, y: 1 }
        : { x: 1, y: 1 };
  const veilAlpha = tokens.gradientVeilAlpha > 0
    ? tokens.gradientVeilAlpha
    : tokens.isDark
      ? 0.18
      : 0;
  return (
    <LinearGradient
      colors={[tokens.gradientStart, tokens.gradientEnd || tokens.gradientStart]}
      start={{ x: 0, y: 0 }}
      end={endPt}
      style={[{ overflow: "hidden" }, style]}
    >
      {veilAlpha > 0 && (
        <View
          pointerEvents="none"
          style={[
            StyleSheet.absoluteFill,
            { backgroundColor: "rgba(15, 23, 42, " + veilAlpha + ")" },
          ]}
        />
      )}
      {children}
    </LinearGradient>
  );
}
`
}

func buildScreenViewTSX() string {
	return `import React, { useEffect, useState } from "react";
import { KeyboardAvoidingView, Platform, Pressable, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useLocalSearchParams, useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../config/app-schema.json";
import { BlockRenderer, ScreenBlock } from "../components/BlockRenderer";
import { SupportFab } from "../core/components/SupportFab";
import { getCachedLiveScreenBlocks, hydrateLiveLayoutCache, subscribeLiveLayout } from "../core/api/bootstrap";
import { useThemeTokens } from "../hooks/useThemeTokens";

export function ScreenView({ screenId }: { screenId: string }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const params = useLocalSearchParams<{ categoryId?: string }>();
  const [fabHidden, setFabHidden] = useState(false);
  const [, setLiveLayoutRevision] = useState(0);

  useEffect(() => {
    const unsubscribe = subscribeLiveLayout(() => {
      setLiveLayoutRevision((rev) => rev + 1);
    });
    void hydrateLiveLayoutCache();
    return unsubscribe;
  }, []);

  const parsedCategoryId = params.categoryId ? parseInt(String(params.categoryId), 10) : NaN;
  const initialCategoryId = Number.isFinite(parsedCategoryId) && parsedCategoryId > 0 ? parsedCategoryId : null;
  const floatingPillPad = tokens.navigationMode !== "drawer_only" && tokens.tabBarStyle === "floating_pill";
  const centerActionPad = tokens.navigationMode !== "drawer_only" && tokens.tabBarStyle === "center_action";

  const screen = schema.screens.find((s) => s.id === screenId);
  const tabIds = ((schema.bottom_tabs || []) as Array<{ screen_id?: string }>).map((t) => t.screen_id || "");
  const isHiddenSecondaryPage =
    tokens.navigationMode !== "drawer_only" &&
    tabIds.length > 0 &&
    screenId !== "home" &&
    !tabIds.includes(screenId);
  const bundledBlocks = (screen?.blocks ?? []) as ScreenBlock[];
  const blocks = getCachedLiveScreenBlocks<ScreenBlock>(screenId, bundledBlocks);
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      {isHiddenSecondaryPage && (
        <View
          style={{
            flexDirection: "row",
            alignItems: "center",
            justifyContent: "space-between",
            paddingHorizontal: 14,
            paddingVertical: 10,
            borderBottomWidth: 1,
            borderBottomColor: tokens.border,
            backgroundColor: tokens.bg,
          }}
        >
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Go back"
            hitSlop={8}
            onPress={() => {
              if (router.canGoBack()) {
                router.back();
              } else {
                router.replace("/(tabs)/" as never);
              }
            }}
            style={{ flexDirection: "row", alignItems: "center", gap: 4, minHeight: 36, paddingRight: 8 }}
          >
            <Feather name="chevron-left" size={20} color={tokens.accent} />
            <Text style={{ fontSize: 15, fontWeight: "600", color: tokens.accent }}>Back</Text>
          </Pressable>
          <Text style={{ flex: 1, textAlign: "center", fontSize: 15.5, fontWeight: "700", color: tokens.text }} numberOfLines={1}>
            {screen?.title || "Page"}
          </Text>
          <View style={{ width: 58 }} />
        </View>
      )}
      <KeyboardAvoidingView
        style={{ flex: 1 }}
        behavior={Platform.OS === "ios" ? "padding" : "height"}
      >
        <BlockRenderer blocks={blocks} initialCategoryId={initialCategoryId} onScrollHideFab={setFabHidden} />
      </KeyboardAvoidingView>
      <SupportFab
        hidden={fabHidden}
        bottomOffset={floatingPillPad ? 96 : centerActionPad ? 60 : 24}
        whatsapp={schema.widgets.support_whatsapp}
        phone={schema.widgets.support_phone}
        email={schema.widgets.support_email}
        chatUrl={(schema.widgets as { support_chat_url?: string }).support_chat_url || ""}
      />
    </SafeAreaView>
  );
}
`
}

func buildRootLayoutTSX(proj AppProject, flags FeatureFlags, bundleID string) string {
	bioImport := ""
	bioOpen := ""
	bioClose := ""
	if flags.EnableBiometric {
		bioImport = "\nimport { BiometricLockGate } from \"../core/components/BiometricLockGate\";"
		bioOpen = "\n      <BiometricLockGate>"
		bioClose = "\n      </BiometricLockGate>"
	}
	iosStoreURL := strings.TrimSpace(proj.Publish.IOSAppStoreURL)
	rootLayoutTSX := fmt.Sprintf(`import React, { useCallback, useEffect, useState } from "react";
import AsyncStorage from "@react-native-async-storage/async-storage";
import Constants from "expo-constants";
import { Stack, useRootNavigationState, useRouter } from "expo-router";
import * as SplashScreen from "expo-splash-screen";
import { StatusBar } from "expo-status-bar";
import schema from "../config/app-schema.json";
import { fetchBootstrap, isUpdateRequired } from "../core/api/bootstrap";
import { StoreProvider } from "../core/state/StoreContext";
import { ComplianceProvider } from "../core/compliance/ComplianceContext";
import { ConsentGate } from "../core/compliance/ConsentGate";
import { AgeGateModal } from "../core/compliance/AgeGateModal";
import { DrawerProvider } from "../core/components/AppDrawer";
import { SplashTransitionOverlay } from "../core/components/SplashTransitionOverlay";
import { OfflineBanner } from "../core/compliance/OfflineBanner";
import { ForceUpdateModal } from "../core/compliance/ForceUpdateModal";
import { useThemeTokens } from "../hooks/useThemeTokens";
import { WELCOME_SEEN_KEY } from "./welcome";%s

void SplashScreen.preventAutoHideAsync().catch(() => {});

function ThemedRootStack({
  offline,
  onRetry,
  updateMinVer,
  bundleId,
  iosStoreUrl,
  bootReady,
  showSplashOverlay,
  onSplashDone,
}: {
  offline: boolean;
  onRetry: () => void;
  updateMinVer: string;
  bundleId: string;
  iosStoreUrl: string;
  bootReady: boolean;
  showSplashOverlay: boolean;
  onSplashDone: () => void;
}) {
  const tokens = useThemeTokens();
  return (
    <>
      <StatusBar style={tokens.isDark ? "light" : "dark"} />
      <OfflineBanner offline={offline} onRetry={onRetry} />
      <ForceUpdateModal visible={updateMinVer !== ""} minVersion={updateMinVer} bundleId={bundleId} storeUrl={iosStoreUrl || undefined} />
      <AgeGateModal />
      <ConsentGate />%s
      <Stack
        screenOptions={{
          headerShown: false,
          headerStyle: { backgroundColor: tokens.bg },
          headerTintColor: tokens.text,
          headerTitleStyle: { color: tokens.text, fontWeight: "700" },
          contentStyle: { backgroundColor: tokens.bg },
        }}
      >
        <Stack.Screen name="(tabs)" />
        <Stack.Screen name="welcome" options={{ headerShown: false }} />
        <Stack.Screen name="product/[id]" options={{ headerShown: true, title: "" }} />
        <Stack.Screen name="post/[id]" options={{ headerShown: true, title: "Article" }} />
        <Stack.Screen name="checkout" options={{ headerShown: true, title: "Checkout" }} />
        <Stack.Screen name="account/login" options={{ headerShown: true, title: "Sign In" }} />
        <Stack.Screen name="account/register" options={{ headerShown: true, title: "Create Account" }} />
        <Stack.Screen name="account/forgot-password" options={{ headerShown: true, title: "Reset Password" }} />
        <Stack.Screen name="account/orders" options={{ headerShown: true, title: "My Orders" }} />
        <Stack.Screen name="account/order/[id]" options={{ headerShown: true, title: "Order Details" }} />
        <Stack.Screen name="account/addresses" options={{ headerShown: true, title: "Saved Addresses" }} />
        <Stack.Screen name="account/downloads" options={{ headerShown: true, title: "Downloads" }} />
        <Stack.Screen name="account/wishlist" options={{ headerShown: true, title: "Saved & Wishlist" }} />
        <Stack.Screen name="delete-account" options={{ headerShown: true, title: "Delete Account" }} />
        <Stack.Screen name="report-content" options={{ headerShown: true, title: "Report Content" }} />
        <Stack.Screen name="legal/index" options={{ headerShown: true, title: "Legal & Privacy" }} />
        <Stack.Screen name="legal/privacy" options={{ headerShown: true, title: "Privacy Policy" }} />
        <Stack.Screen name="legal/terms" options={{ headerShown: true, title: "Terms of Service" }} />
        <Stack.Screen name="legal/refunds" options={{ headerShown: true, title: "Refund Policy" }} />
        <Stack.Screen name="legal/shipping" options={{ headerShown: true, title: "Shipping Policy" }} />
        <Stack.Screen name="legal/accessibility" options={{ headerShown: true, title: "Accessibility" }} />
        <Stack.Screen name="legal/imprint" options={{ headerShown: true, title: "Business Imprint" }} />
      </Stack>%s
      {showSplashOverlay && <SplashTransitionOverlay ready={bootReady} onDone={onSplashDone} />}
    </>
  );
}

export default function RootLayout() {
  const router = useRouter();
  const rootNavState = useRootNavigationState();
  const navReady = Boolean(rootNavState?.key);
  const [offline, setOffline] = useState(false);
  const [updateMinVer, setUpdateMinVer] = useState("");
  const [iosStoreUrl, setIosStoreUrl] = useState(%q);
  const [bootReady, setBootReady] = useState(false);
  const [pendingWelcome, setPendingWelcome] = useState(false);
  const [showSplashOverlay, setShowSplashOverlay] = useState(true);

  const runBootstrap = useCallback(async () => {
    const { data, offline: isOff } = await fetchBootstrap();
    setOffline(isOff);
    if (data.ios_app_store_url && data.ios_app_store_url.startsWith("https://")) {
      setIosStoreUrl(data.ios_app_store_url);
    }
    const currentVer = Constants.expoConfig?.version || "1.0.0";
    if (data.min_app_version && isUpdateRequired(currentVer, data.min_app_version)) {
      setUpdateMinVer(data.min_app_version);
    }
  }, []);

  useEffect(() => {
    let active = true;
    // Run remote bootstrap check non-blocking so slow or offline networks never stall app startup.
    void runBootstrap();
    const init = async () => {
      try {
        const welcomeEnabled = Boolean(
          (schema.system_screens as { welcome?: { enabled?: boolean } } | undefined)?.welcome?.enabled
        );
        if (welcomeEnabled && active) {
          const seen = await AsyncStorage.getItem(WELCOME_SEEN_KEY).catch(() => null);
          if (!seen && active) {
            setPendingWelcome(true);
          }
        }
      } finally {
        if (active) {
          setBootReady(true);
          void SplashScreen.hideAsync().catch(() => {});
        }
      }
    };
    void init();
    return () => {
      active = false;
    };
  }, [runBootstrap]);

  useEffect(() => {
    if (navReady && pendingWelcome) {
      setPendingWelcome(false);
      router.replace("/welcome" as never);
    }
  }, [navReady, pendingWelcome, router]);

  return (
    <StoreProvider>
      <ComplianceProvider>
        <DrawerProvider>
          <ThemedRootStack
            offline={offline}
            onRetry={() => void runBootstrap()}
            updateMinVer={updateMinVer}
            bundleId=%q
            iosStoreUrl={iosStoreUrl}
            bootReady={bootReady}
            showSplashOverlay={showSplashOverlay}
            onSplashDone={() => setShowSplashOverlay(false)}
          />
        </DrawerProvider>
      </ComplianceProvider>
    </StoreProvider>
  );
}
`, bioImport, bioOpen, bioClose, iosStoreURL, bundleID)
	return rootLayoutTSX
}

func buildDeleteAccountRouteTSX() string {
	return `import React from "react";
import { SafeAreaView } from "react-native-safe-area-context";
import { useRouter } from "expo-router";
import { DeleteAccountScreen } from "../core/compliance/DeleteAccountScreen";
import { useStore } from "../core/state/StoreContext";
import { useThemeTokens } from "../hooks/useThemeTokens";

export default function DeleteAccountRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { refreshProfile, clearLocalUserData } = useStore();
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <DeleteAccountScreen
        onDeleted={async () => {
          await clearLocalUserData();
          await refreshProfile();
          router.replace("/(tabs)/" as never);
        }}
      />
    </SafeAreaView>
);
}
`
}

func buildReportContentRouteTSX() string {
	return `import React, { useEffect, useRef } from "react";
import { SafeAreaView } from "react-native-safe-area-context";
import { useLocalSearchParams, useRouter } from "expo-router";
import { ReportCommentSheet } from "../core/compliance/ReportCommentSheet";
import { useThemeTokens } from "../hooks/useThemeTokens";

export default function ReportContentRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const backTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const params = useLocalSearchParams<{ targetId?: string; targetType?: string; authorName?: string }>();
  const parsedId = parseInt(params.targetId || "0", 10);
  const targetId = Number.isInteger(parsedId) && parsedId > 0 ? parsedId: 0;
  const targetType = params.targetType === "post" ? "post": "comment";
  const authorName = typeof params.authorName === "string" ? params.authorName: "";

  useEffect(() => {
    return () => {
      if (backTimerRef.current) {
        clearTimeout(backTimerRef.current);
        backTimerRef.current = null;
      }
    };
  }, []);

  const scheduleBack = (delayMs: number) => {
    if (backTimerRef.current) clearTimeout(backTimerRef.current);
    backTimerRef.current = setTimeout(() => {
      backTimerRef.current = null;
      router.back();
    }, delayMs);
  };

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <ReportCommentSheet
        targetId={targetId}
        targetType={targetType}
        authorName={authorName}
        onSubmitted={() => {
          scheduleBack(1100);
        }}
        onBlocked={() => {
          scheduleBack(900);
        }}
      />
    </SafeAreaView>
);
}
`
}

func buildEasJSON() string {
	return `{
  "cli": {
    "version": ">= 15.0.0",
    "appVersionSource": "local"
  },
  "build": {
    "preview": {
      "distribution": "internal",
      "android": {
        "buildType": "apk"
      }
    },
    "production": {
      "android": {
        "buildType": "app-bundle"
      },
      "ios": {
        "simulator": false
      }
    }
  }
}
`
}

func buildGitHubWorkflowYML(includeEAS bool) string {
	ghWorkflow := `name: Build Mobile App (Android & iOS)

on:
  workflow_dispatch:
    inputs:
      platform:
        description: "Target platform"
        required: true
        default: "android"
        type: choice
        options:
          - android
          - ios
          - all

jobs:
  typecheck:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: "22"
      - run: npm install
      - run: npm run typecheck
`
	if includeEAS {
			ghWorkflow += `
  eas-build:
    needs: typecheck
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: "22"
      - name: Configure Expo EAS
        env:
          EXPO_TOKEN: ${{ secrets.EXPO_TOKEN }}
        if: ${{ env.EXPO_TOKEN != '' }}
        uses: expo/expo-github-action@v8
        with:
          eas-version: latest
          token: ${{ secrets.EXPO_TOKEN }}
      - name: Install dependencies
        env:
          EXPO_TOKEN: ${{ secrets.EXPO_TOKEN }}
        if: ${{ env.EXPO_TOKEN != '' }}
        run: npm install
      - name: Run EAS Cloud Build
        env:
          EXPO_TOKEN: ${{ secrets.EXPO_TOKEN }}
        if: ${{ env.EXPO_TOKEN != '' }}
        run: eas build --platform ${{ inputs.platform || 'android' }} --profile preview --non-interactive
`
	}
	return ghWorkflow
}


func actionTabRouteName(idx int) string {
	return fmt.Sprintf("nav-action-%d", idx+1)
}

func isVirtualActionTab(tab BottomTab) bool {
	at := strings.ToLower(strings.TrimSpace(tab.ActionType))
	return at == "open_drawer" || at == "open_url"
}

func buildTabsLayoutTSX(proj AppProject) string {
	declaredTabRoutes := map[string]bool{}
	type resolvedTab struct {
		tab       BottomTab
		routeName string
		action    string
	}
	visibleTabs := make([]resolvedTab, 0, len(proj.BottomTabs))
	for idx, tab := range proj.BottomTabs {
		action := strings.ToLower(strings.TrimSpace(tab.ActionType))
		routeName := tab.ScreenID
		if action == "open_drawer" || action == "open_url" {
			routeName = actionTabRouteName(idx)
		} else if routeName == "home" {
			routeName = "index"
		}
		if routeName == "" || declaredTabRoutes[routeName] {
			continue
		}
		declaredTabRoutes[routeName] = true
		visibleTabs = append(visibleTabs, resolvedTab{tab: tab, routeName: routeName, action: action})
	}
	centerIdx := -1
	if len(visibleTabs) >= 3 {
		centerIdx = len(visibleTabs) / 2
	}
	var tabEntries []string
	for idx, item := range visibleTabs {
		tab := item.tab
		routeName := item.routeName
		iconName := nonEmpty(tab.Icon, "grid")
		isCartTab := item.action == "" && (tab.ScreenID == "cart" || tab.Icon == "shopping-cart")
		isCenter := idx == centerIdx
		iconExpr := fmt.Sprintf(`<TabGlyph name=%q color={color} size={size} focused={focused} styleMode={tokens.tabBarStyle} raised={tokens.tabBarStyle === "center_action" && %t} accent={raisedBg} accentInk={raisedInk} barBg={barBg} pillBg={pillBg} dotColor={activeTint} />`, iconName, isCenter)
		listenersExpr := ""
		if item.action == "open_drawer" {
			listenersExpr = `
        listeners={{
          tabPress: (e) => {
            e.preventDefault();
            openDrawer();
          },
        }}`
		} else if item.action == "open_url" {
			listenersExpr = fmt.Sprintf(`
        listeners={{
          tabPress: (e) => {
            e.preventDefault();
            openSafeTabUrl(%q);
          },
        }}`, strings.TrimSpace(tab.ActionTarget))
		}
		if isCartTab {
			badgeStyleExpr := ""
			if isCenter {
				badgeStyleExpr = "\n          tabBarBadgeStyle: tokens.tabBarStyle === \"center_action\" ? { marginTop: -12, marginLeft: 10 } : undefined,"
			}
			tabEntries = append(tabEntries, fmt.Sprintf(`      <Tabs.Screen
        name=%q
        options={{
          title: %q,
          tabBarIcon: ({ color, size, focused }) => %s,
          tabBarBadge: itemCount > 0 ? itemCount : undefined,%s
        }}%s
      />`, routeName, tab.Label, iconExpr, badgeStyleExpr, listenersExpr))
		} else {
			tabEntries = append(tabEntries, fmt.Sprintf(`      <Tabs.Screen
        name=%q
        options={{
          title: %q,
          tabBarIcon: ({ color, size, focused }) => %s,
        }}%s
      />`, routeName, tab.Label, iconExpr, listenersExpr))
		}
	}
	// Hide any non-detail screens that are not in BottomTabs using href: null.
	// In drawer_only mode with 0 visible tabs, keep the primary "index" route accessible as the root screen (the bar itself uses display: "none").
	for _, scr := range proj.Screens {
		if scr.Kind == "detail" {
			continue
		}
		routeName := scr.ID
		if routeName == "home" {
			routeName = "index"
		}
		if !declaredTabRoutes[routeName] {
			declaredTabRoutes[routeName] = true
			if len(visibleTabs) == 0 && routeName == "index" {
				tabEntries = append(tabEntries, fmt.Sprintf(`      <Tabs.Screen name=%q options={{ title: %q }} />`, routeName, scr.Title))
			} else {
				tabEntries = append(tabEntries, fmt.Sprintf(`      <Tabs.Screen name=%q options={{ href: null, title: %q }} />`, routeName, scr.Title))
			}
		}
	}
	if !declaredTabRoutes["index"] {
		declaredTabRoutes["index"] = true
		tabEntries = append(tabEntries, `      <Tabs.Screen name="index" options={{ title: "Home" }} />`)
	}
	return fmt.Sprintf(`import React from "react";
import { Linking, Text, View, type ColorValue } from "react-native";
import { Tabs } from "expo-router";
import * as WebBrowser from "expo-web-browser";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import Feather from "@expo/vector-icons/Feather";
import { useAppDrawer } from "../../core/components/AppDrawer";
import { useStore } from "../../core/state/StoreContext";
import { useThemeTokens } from "../../hooks/useThemeTokens";

type FeatherGlyphName = React.ComponentProps<typeof Feather>["name"];

const TAB_ICON_MAP: Record<string, FeatherGlyphName> = {
  menu: "menu",
  home: "home",
  "shopping-bag": "shopping-bag",
  "shopping-cart": "shopping-cart",
  search: "search",
  user: "user",
  contact: "mail",
  mail: "mail",
  email: "mail",
  inbox: "inbox",
  message: "message-circle",
  "message-circle": "message-circle",
  phone: "phone",
  newspaper: "book-open",
  "file-text": "file-text",
  bookmark: "bookmark",
  heart: "heart",
  calendar: "calendar",
  grid: "grid",
  compass: "compass",
  star: "star",
  layers: "layers",
  package: "package",
  "play-circle": "play-circle",
  headphones: "headphones",
  "book-open": "book-open",
  coffee: "coffee",
  briefcase: "briefcase",
  "map-pin": "map-pin",
  bell: "bell",
  tag: "tag",
  sparkles: "zap",
  zap: "zap",
  gift: "gift",
  truck: "truck",
  award: "award",
  globe: "globe",
  info: "info",
  settings: "settings",
  shield: "shield",
  "rotate-ccw": "rotate-ccw",
};

function openSafeTabUrl(raw: string) {
  const clean = (raw || "").trim();
  if (!clean) return;
  const lower = clean.toLowerCase();
  if (lower.startsWith("javascript:") || lower.startsWith("vbscript:") || lower.startsWith("data:") || lower.startsWith("file:")) {
    return;
  }
  if (/^(tel:|mailto:)/i.test(clean)) {
    void Linking.openURL(clean).catch(() => {});
    return;
  }
  if (/^https?:\/\//i.test(clean)) {
    void WebBrowser.openBrowserAsync(clean).catch(() => {});
  }
}

function TabGlyph({
  name,
  color,
  size,
  focused = false,
  styleMode = "standard",
  raised = false,
  accent = "#2563EB",
  accentInk = "#FFFFFF",
  barBg = "#FFFFFF",
  pillBg = "rgba(37,99,235,0.14)",
  dotColor = "#2563EB",
}: {
  name: string;
  color: ColorValue;
  size: number;
  focused?: boolean;
  styleMode?: string;
  raised?: boolean;
  accent?: string;
  accentInk?: string;
  barBg?: string;
  pillBg?: string;
  dotColor?: string;
}) {
  const glyph: FeatherGlyphName = TAB_ICON_MAP[(name || "").toLowerCase()] || "grid";
  const iconCol = typeof color === "string" ? color : undefined;
  if (raised) {
    return (
      <View
        style={{
          width: 52,
          height: 52,
          borderRadius: 999,
          backgroundColor: accent,
          borderWidth: 3,
          borderColor: barBg,
          alignItems: "center",
          justifyContent: "center",
          marginTop: -22,
          shadowColor: "#000000",
          shadowOpacity: 0.24,
          shadowRadius: 8,
          shadowOffset: { width: 0, height: 4 },
          elevation: 6,
        }}
      >
        <Feather name={glyph} size={size + 1} color={accentInk} />
      </View>
    );
  }
  if (styleMode === "top_line") {
    return (
      <View style={{ alignItems: "center", justifyContent: "center", paddingTop: 4, gap: 4 }}>
        <View
          style={{
            position: "absolute",
            top: -4,
            width: 22,
            height: 2.5,
            borderRadius: 999,
            backgroundColor: focused ? dotColor : "transparent",
          }}
        />
        <Feather name={glyph} size={size} color={iconCol} />
      </View>
    );
  }
  if (styleMode === "active_pill") {
    return (
      <View
        style={{
          paddingHorizontal: 14,
          paddingVertical: 4,
          borderRadius: 999,
          backgroundColor: focused ? pillBg : "transparent",
          alignItems: "center",
          justifyContent: "center",
        }}
      >
        <Feather name={glyph} size={size - 1} color={iconCol} />
      </View>
    );
  }
  if (styleMode === "dot") {
    return (
      <View style={{ alignItems: "center", justifyContent: "center", gap: 3 }}>
        <Feather name={glyph} size={size} color={iconCol} />
        <View
          style={{
            width: 4,
            height: 4,
            borderRadius: 999,
            backgroundColor: focused ? dotColor : "transparent",
          }}
        />
      </View>
    );
  }
  return <Feather name={glyph} size={size} color={iconCol} />;
}

export default function TabsLayout() {
  const { itemCount } = useStore();
  const { openDrawer } = useAppDrawer();
  const tokens = useThemeTokens();
  const insets = useSafeAreaInsets();
  const bottomPad = Math.max(insets.bottom, 6);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";

  const isBrandDarkInk = !tokens.isDark && tokens.accentInk !== "#FFFFFF";
  const barBg =
    tokens.tabBarSurface === "dark"
      ? "#0F172A"
      : tokens.tabBarSurface === "brand"
        ? tokens.isDark
          ? "#131C2E"
          : tokens.accent
        : tokens.card;
  const activeTint =
    tokens.tabBarSurface === "dark"
      ? "#FFFFFF"
      : tokens.tabBarSurface === "brand"
        ? tokens.isDark
          ? "#FFFFFF"
          : tokens.accentInk
        : tokens.accent;
  const inactiveTint =
    tokens.tabBarSurface === "dark"
      ? "#94A3B8"
      : tokens.tabBarSurface === "brand"
        ? isBrandDarkInk
          ? "rgba(15,23,42,0.58)"
          : "rgba(255,255,255,0.72)"
        : tokens.muted;
  const barBorder =
    tokens.tabBarSurface === "dark"
      ? "rgba(255,255,255,0.12)"
      : tokens.tabBarSurface === "brand"
        ? "transparent"
        : borderCol;
  const pillBg =
    tokens.tabBarSurface === "dark"
      ? "rgba(255,255,255,0.16)"
      : tokens.tabBarSurface === "brand"
        ? isBrandDarkInk
          ? "rgba(15,23,42,0.14)"
          : "rgba(255,255,255,0.22)"
        : tokens.isDark
          ? "rgba(255,255,255,0.12)"
          : tokens.accent + "1A";

  const raisedBg = tokens.tabBarSurface === "brand" ? tokens.accentInk : tokens.accent;
  const raisedInk = tokens.tabBarSurface === "brand" ? tokens.accent : tokens.accentInk;
  const showLabels = tokens.tabBarLabels !== "icons_only";
  const computedTabBarStyle =
    tokens.navigationMode === "drawer_only"
      ? { display: "none" as const }
      : tokens.tabBarStyle === "floating_pill"
        ? {
            position: "absolute" as const,
            left: 14,
            right: 14,
            bottom: Math.max(insets.bottom, 12),
            height: showLabels ? 66 : 58,
            paddingTop: 4,
            paddingBottom: 6,
            borderRadius: 999,
            borderTopWidth: 1,
            borderWidth: 1,
            borderColor: barBorder,
            backgroundColor: barBg,
            shadowColor: "#000000",
            shadowOpacity: 0.16,
            shadowRadius: 12,
            shadowOffset: { width: 0, height: 6 },
            elevation: 6,
          }
        : tokens.tabBarStyle === "top_line"
          ? {
              backgroundColor: barBg,
              borderTopWidth: 1,
              borderTopColor: barBorder,
              height: (showLabels ? 64 : 56) + bottomPad,
              paddingTop: 4,
              paddingBottom: bottomPad,
            }
          : tokens.tabBarStyle === "center_action"
            ? {
                backgroundColor: barBg,
                borderTopWidth: 1,
                borderTopColor: barBorder,
                height: (showLabels ? 68 : 58) + bottomPad,
                paddingTop: 4,
                paddingBottom: bottomPad,
                overflow: "visible" as const,
              }
            : {
                backgroundColor: barBg,
                borderTopWidth: 1,
                borderTopColor: barBorder,
                height: (showLabels ? 64 : 56) + bottomPad,
                paddingTop: 4,
                paddingBottom: bottomPad,
              };

  return (
    <Tabs
      screenOptions={{
        tabBarActiveTintColor: activeTint,
        tabBarInactiveTintColor: inactiveTint,
        tabBarShowLabel: showLabels,
        tabBarStyle: computedTabBarStyle,
        tabBarIconStyle: {
          width: tokens.tabBarStyle === "active_pill" || tokens.tabBarStyle === "center_action" ? 54 : 26,
          height: tokens.tabBarStyle === "center_action" ? 50 : tokens.tabBarStyle === "dot" ? 28 : 26,
          marginTop: 0,
          marginBottom: showLabels ? 2 : 0,
          overflow: "visible" as const,
        },
        tabBarLabel:
          tokens.tabBarLabels === "active_only"
            ? ({ focused, color, children }) =>
                focused ? (
                  <Text
                    style={{
                      fontSize: 11,
                      lineHeight: 15,
                      fontWeight: "600",
                      color,
                    }}
                    numberOfLines={1}
                  >
                    {children}
                  </Text>
                ) : null
            : undefined,
        tabBarLabelStyle: {
          fontSize: 11,
          lineHeight: 15,
          fontWeight: "600",
          marginTop: 0,
          marginBottom: 0,
        },
        tabBarItemStyle: {
          paddingVertical: 0,
          justifyContent: "center",
        },
        headerShown: false,
      }}
    >
%s
    </Tabs>
  );
}
`, strings.Join(tabEntries, "\n"))
}

type studioPhotoEntry struct {
	key      string
	filename string
}

var studioPhotoEntries = []studioPhotoEntry{
	{"hero-desk", "studio-hero-desk.jpg"},
	{"herodesk", "studio-hero-desk.jpg"},
	{"commerce-hero", "studio-commerce-hero.jpg"},
	{"commercehero", "studio-commerce-hero.jpg"},
	{"modern-shop", "studio-commerce-hero.jpg"},
	{"sneakers", "studio-sneakers.jpg"},
	{"smartwatch", "studio-smartwatch.jpg"},
	{"keyboard", "studio-keyboard.jpg"},
	{"headphones", "studio-headphones.jpg"},
	{"pourover", "studio-pourover.jpg"},
	{"sling", "studio-sling.jpg"},
	{"fashion", "studio-fashion.jpg"},
	{"boutique-fashion", "studio-fashion.jpg"},
	{"fashion-trench", "studio-fashion-trench.jpg"},
	{"fashiontrench", "studio-fashion-trench.jpg"},
	{"fashion-knit", "studio-fashion-knit.jpg"},
	{"fashionknit", "studio-fashion-knit.jpg"},
	{"fashion-tote", "studio-fashion-tote.jpg"},
	{"fashiontote", "studio-fashion-tote.jpg"},
	{"grocery", "studio-grocery.jpg"},
	{"grocery-quick-add", "studio-grocery.jpg"},
	{"grocery-produce", "studio-grocery-produce.jpg"},
	{"groceryproduce", "studio-grocery-produce.jpg"},
	{"grocery-bakery", "studio-grocery-bakery.jpg"},
	{"grocerybakery", "studio-grocery-bakery.jpg"},
	{"grocery-pantry", "studio-grocery-pantry.jpg"},
	{"grocerypantry", "studio-grocery-pantry.jpg"},
	{"editorial", "studio-editorial.jpg"},
	{"realestate", "studio-realestate.jpg"},
	{"directory-listings", "studio-realestate.jpg"},
	{"news", "studio-news.jpg"},
	{"news-magazine", "studio-news.jpg"},
	{"clinic", "studio-clinic.jpg"},
	{"business-services", "studio-clinic.jpg"},
	{"service-cleaning", "studio-service-cleaning.jpg"},
	{"servicecleaning", "studio-service-cleaning.jpg"},
	{"service-technician", "studio-service-technician.jpg"},
	{"servicetechnician", "studio-service-technician.jpg"},
	{"restaurant", "studio-restaurant.jpg"},
	{"restaurant-cafe", "studio-restaurant.jpg"},
	{"restaurant-bowl", "studio-restaurant-bowl.jpg"},
	{"restaurantbowl", "studio-restaurant-bowl.jpg"},
	{"restaurant-espresso", "studio-restaurant-espresso.jpg"},
	{"restaurantespresso", "studio-restaurant-espresso.jpg"},
	{"courses", "studio-courses.jpg"},
	{"courses-lms", "studio-courses.jpg"},
	{"podcast", "studio-podcast.jpg"},
	{"podcast-audio", "studio-podcast.jpg"},
	{"salon", "studio-salon.jpg"},
	{"salon-spa-booking", "studio-salon.jpg"},
	{"fitness", "studio-fitness.jpg"},
	{"fitness-gym-club", "studio-fitness.jpg"},
	{"events", "studio-events.jpg"},
	{"events-tickets", "studio-events.jpg"},
	{"travel", "studio-travel.jpg"},
	{"travel-hotel-guide", "studio-travel.jpg"},
	{"community", "studio-community.jpg"},
	{"community-club", "studio-community.jpg"},
	{"nonprofit", "studio-nonprofit.jpg"},
	{"nonprofit-charity", "studio-nonprofit.jpg"},
	{"auto", "studio-auto.jpg"},
	{"auto-motors", "studio-auto.jpg"},
	{"auto-suv", "studio-auto-suv.jpg"},
	{"autosuv", "studio-auto-suv.jpg"},
	{"auto-interior", "studio-auto-interior.jpg"},
	{"autointerior", "studio-auto-interior.jpg"},
	{"agency", "studio-agency.jpg"},
	{"agency-portfolio", "studio-agency.jpg"},
	{"electronics-megastore", "studio-headphones.jpg"},
	{"local-services-marketplace", "studio-service-cleaning.jpg"},
}

func studioPhotoFilenameForKey(raw string) (string, bool) {
	k := strings.ToLower(strings.TrimSpace(raw))
	if k == "" {
		return "", false
	}
	for _, entry := range studioPhotoEntries {
		if entry.key == k {
			return entry.filename, true
		}
	}
	return "", false
}

func collectStudioKeysFromValue(v any, included map[string]bool) {
	switch val := v.(type) {
	case string:
		if fname, ok := studioPhotoFilenameForKey(val); ok {
			included[fname] = true
		}
	case map[string]any:
		for k, sub := range val {
			lk := strings.ToLower(strings.TrimSpace(k))
			if lk == "photo_key" || lk == "photokey" || lk == "fallback_key" || lk == "image_key" {
				if s, ok := sub.(string); ok {
					if fname, found := studioPhotoFilenameForKey(s); found {
						included[fname] = true
					}
				}
				continue
			}
			collectStudioKeysFromValue(sub, included)
		}
	case []any:
		for _, item := range val {
			collectStudioKeysFromValue(item, included)
		}
	case []map[string]any:
		for _, item := range val {
			collectStudioKeysFromValue(item, included)
		}
	}
}

// collectReferencedStudioPhotoFiles inspects the project's screens, blocks, welcome slides,
// and starter kit ID to determine the exact minimal set of assets/studio/*.jpg files needed.
func collectReferencedStudioPhotoFiles(proj AppProject) map[string]bool {
	included := map[string]bool{}
	if fname, ok := studioPhotoFilenameForKey(proj.StarterKit); ok {
		included[fname] = true
	}
	for _, scr := range proj.Screens {
		for _, blk := range scr.Blocks {
			if len(blk.Props) > 0 {
				collectStudioKeysFromValue(blk.Props, included)
			}
		}
	}
	sys := NormalizeSystemScreensConfig(proj.SystemScreens, proj)
	for _, slide := range sys.Welcome.Slides {
		if fname, ok := studioPhotoFilenameForKey(slide.Photo); ok {
			included[fname] = true
		}
	}
	// For offline sample commerce apps, bundle the sample catalog studio photos (bounded to keep app size lean).
	if proj.Source.Mode == "sample" || strings.TrimSpace(proj.Source.WPURL) == "" {
		hasCommerce := false
		for _, scr := range proj.Screens {
			for _, blk := range scr.Blocks {
				if blk.Type == "product_grid" || blk.Type == "product_carousel" || blk.Type == "cart_summary" {
					hasCommerce = true
					break
				}
			}
			if hasCommerce {
				break
			}
		}
		if hasCommerce {
			for _, sampleFile := range []string{
				"studio-fashion-trench.jpg",
				"studio-sneakers.jpg",
				"studio-smartwatch.jpg",
				"studio-headphones.jpg",
				"studio-sling.jpg",
				"studio-pourover.jpg",
			} {
				if len(included) >= 8 {
					break
				}
				included[sampleFile] = true
			}
		}
	}
	if len(included) == 0 {
		included["studio-hero-desk.jpg"] = true
	}
	return included
}

func buildStudioPhotosTS(localMediaFiles []string, includedStudioFiles map[string]bool) string {
	var localEntries strings.Builder
	for _, fname := range localMediaFiles {
		if safe, err := validateStoredMediaFilename(fname); err == nil {
			fmt.Fprintf(&localEntries, "  %q: require(%q),\n", LocalAssetPrefix+safe, "../../../assets/media/"+safe)
		}
	}
	var studioEntries strings.Builder
	defaultPhotoKey := ""
	for _, entry := range studioPhotoEntries {
		if len(includedStudioFiles) > 0 && !includedStudioFiles[entry.filename] {
			continue
		}
		if defaultPhotoKey == "" {
			defaultPhotoKey = entry.key
		}
		fmt.Fprintf(&studioEntries, "  %q: require(%q),\n", entry.key, "../../../assets/studio/"+entry.filename)
	}
	if defaultPhotoKey == "" {
		defaultPhotoKey = "hero-desk"
		fmt.Fprintf(&studioEntries, "  %q: require(%q),\n", "hero-desk", "../../../assets/studio/studio-hero-desk.jpg")
	}
	return fmt.Sprintf(`// SleekLocal Press2App — Bundled Studio & Uploaded Media Resolver
// Supports uploaded local-asset:<file>, merchant HTTPS image_url values, and only the curated studio photography used by this app.
import type { ImageSource } from "expo-image";

const LOCAL_UPLOAD_ASSETS: Record<string, ImageSource> = {
%s};

const STUDIO_PHOTO_ASSETS: Record<string, ImageSource> = {
%s};

const DEFAULT_STUDIO_PHOTO: ImageSource | null = STUDIO_PHOTO_ASSETS[%q] || null;

export function resolveBlockImageSource(
  imageUrl?: string,
  photoKey?: string,
  fallbackKey?: string
): ImageSource | null {
  const cleanUrl = (imageUrl || "").trim();
  if (cleanUrl.startsWith("local-asset:") && LOCAL_UPLOAD_ASSETS[cleanUrl]) {
    return LOCAL_UPLOAD_ASSETS[cleanUrl];
  }
  if (cleanUrl.startsWith("https://") || cleanUrl.startsWith("http://")) {
    return { uri: cleanUrl };
  }
  const key = (photoKey || "").trim().toLowerCase();
  if (key && STUDIO_PHOTO_ASSETS[key]) {
    return STUDIO_PHOTO_ASSETS[key];
  }
  const fb = (fallbackKey || "").trim().toLowerCase();
  if (fb && STUDIO_PHOTO_ASSETS[fb]) {
    return STUDIO_PHOTO_ASSETS[fb];
  }
  if (key || fb) {
    return DEFAULT_STUDIO_PHOTO;
  }
  return null;
}
`, localEntries.String(), studioEntries.String(), defaultPhotoKey)
}

func parseHexColor(hexStr string, fallback color.RGBA) color.RGBA {
	s := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(s) != 6 {
		return fallback
	}
	r, err1 := strconv.ParseUint(s[0:2], 16, 8)
	g, err2 := strconv.ParseUint(s[2:4], 16, 8)
	b, err3 := strconv.ParseUint(s[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return fallback
	}
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}

func sanitizeIdent(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "Home"
	}
	return b.String()
}
