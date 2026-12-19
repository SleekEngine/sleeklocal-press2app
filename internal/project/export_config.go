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
	mode := strings.ToLower(strings.TrimSpace(theme.Mode))
	if mode != "light" && mode != "dark" && mode != "system" {
		mode = "light"
	}
	radius := strings.ToLower(strings.TrimSpace(theme.Radius))
	if radius != "sharp" && radius != "soft" && radius != "pill" {
		radius = "soft"
	}
	tabBarStyle := strings.ToLower(strings.TrimSpace(theme.TabBarStyle))
	if tabBarStyle != "standard" && tabBarStyle != "floating_pill" && tabBarStyle != "top_line" {
		tabBarStyle = "standard"
	}
	return fmt.Sprintf(`export interface ThemeTokensConfig {
  primary: string;
  primaryDark: string;
  mode: "light" | "dark" | "system";
  fontPreset: string;
  radius: "sharp" | "soft" | "pill";
  tabBarStyle: "standard" | "floating_pill" | "top_line";
}

export const ThemeTokens: ThemeTokensConfig = {
  primary: %q,
  primaryDark: %q,
  mode: %q,
  fontPreset: %q,
  radius: %q,
  tabBarStyle: %q,
};
`, nonEmpty(theme.PrimaryHex, "#0284C7"), nonEmpty(theme.DarkHex, "#38BDF8"),
		mode, nonEmpty(theme.FontPreset, "Inter Clean"), radius, tabBarStyle)
}


func buildExpoAppJSON(proj AppProject, flags FeatureFlags, outDir string, filesWritten *[]string) ([]byte, string, error) {
	splashBG := nonEmpty(proj.Publish.SplashBG, "#090E17")
	plugins := []any{
		[]any{"expo-router", map[string]any{"root": "./src/app"}},
		"expo-secure-store",
		[]any{"expo-splash-screen", map[string]any{
			"image":           "./assets/splash-icon.png",
			"backgroundColor": splashBG,
			"imageWidth":      200,
		}},
		[]any{"expo-build-properties", map[string]any{
			"android": map[string]any{
				"compileSdkVersion": TargetAndroidAPI,
				"targetSdkVersion":  TargetAndroidAPI,
				"ndkVersion":        TargetAndroidNDK,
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
			"NSPrivacyTracking":           false,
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
		if gsBytes, gErr := os.ReadFile(gsPath); gErr == nil && len(gsBytes) > 0 {
			if wErr := os.WriteFile(filepath.Join(outDir, "google-services.json"), gsBytes, 0o644); wErr == nil {
				androidObj["googleServicesFile"] = "./google-services.json"
				*filesWritten = append(*filesWritten, "google-services.json")
			}
		} else if strings.HasPrefix(gsPath, "./") || strings.HasSuffix(strings.ToLower(gsPath), ".json") {
			androidObj["googleServicesFile"] = gsPath
		}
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

export function useThemeTokens() {
  const scheme = useColorScheme();
  const isDark = ThemeTokens.mode === "dark" || (ThemeTokens.mode === "system" && scheme === "dark");
  const presetLower = ThemeTokens.fontPreset.toLowerCase();
  const isEditorial = presetLower.includes("serif");
  const isGeometric = presetLower.includes("geometric") || presetLower.includes("rounded");
  const headingFont = isEditorial
    ? Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, serif" })
: isGeometric
      ? Platform.select({ ios: "Avenir Next", android: "sans-serif-medium", default: "'Avenir Next', 'Poppins', sans-serif" })
: Platform.select({ ios: "System", android: "sans-serif", default: "system-ui, -apple-system, sans-serif" });
  const headingTracking = isEditorial ? -0.15: isGeometric ? 0.35: -0.3;
  return {
    isDark,
    accent: isDark ? ThemeTokens.primaryDark: ThemeTokens.primary,
    bg: isDark ? "#08090C": "#F8FAFC",
    card: isDark ? "#16181F": "#FFFFFF",
    text: isDark ? "#F1F2F6": "#111318",
    muted: isDark ? "#9CA3AF": "#525B6C",
    radius: ThemeTokens.radius === "sharp" ? 6: ThemeTokens.radius === "pill" ? 18: 12,
    tabBarStyle: ThemeTokens.tabBarStyle,
    fontPreset: ThemeTokens.fontPreset,
    headingFont,
    headingTracking,
  };
}
`
}

func buildScreenViewTSX() string {
	return `import React, { useState } from "react";
import { SafeAreaView } from "react-native-safe-area-context";
import schema from "../config/app-schema.json";
import { BlockRenderer, ScreenBlock } from "../components/BlockRenderer";
import { SupportFab } from "../core/components/SupportFab";
import { useThemeTokens } from "../hooks/useThemeTokens";

export function ScreenView({ screenId }: { screenId: string }) {
  const tokens = useThemeTokens();
  const [fabHidden, setFabHidden] = useState(false);
  const screen = schema.screens.find((s) => s.id === screenId);
  const blocks = (screen?.blocks ?? []) as ScreenBlock[];
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <BlockRenderer blocks={blocks} onScrollHideFab={setFabHidden} />
      <SupportFab
        hidden={fabHidden}
        whatsapp={schema.widgets.support_whatsapp}
        phone={schema.widgets.support_phone}
        email={schema.widgets.support_email}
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
		bioOpen = "\n <BiometricLockGate>"
		bioClose = "\n </BiometricLockGate>"
	}
	iosStoreURL := strings.TrimSpace(proj.Publish.IOSAppStoreURL)
	rootLayoutTSX := fmt.Sprintf(`import React, { useEffect, useState } from "react";
import Constants from "expo-constants";
import { Stack } from "expo-router";
import { StatusBar } from "expo-status-bar";
import { fetchBootstrap, isUpdateRequired } from "../core/api/bootstrap";
import { StoreProvider } from "../core/state/StoreContext";
import { OfflineBanner } from "../core/compliance/OfflineBanner";
import { ForceUpdateModal } from "../core/compliance/ForceUpdateModal";%s

export default function RootLayout() {
  const [offline, setOffline] = useState(false);
  const [updateMinVer, setUpdateMinVer] = useState("");
  const [iosStoreUrl, setIosStoreUrl] = useState(%q);

  useEffect(() => {
    let active = true;
    void fetchBootstrap().then(({ data, offline: isOff }) => {
      if (!active) return;
      setOffline(isOff);
      if (data.ios_app_store_url && data.ios_app_store_url.startsWith("https://")) {
        setIosStoreUrl(data.ios_app_store_url);
      }
      const currentVer = Constants.expoConfig?.version || "1.0.0";
      if (data.min_app_version && isUpdateRequired(currentVer, data.min_app_version)) {
        setUpdateMinVer(data.min_app_version);
      }
    });
    return () => {
      active = false;
    };
  }, []);

  return (
    <StoreProvider>
      <StatusBar style="auto" />
      <OfflineBanner offline={offline} />
      <ForceUpdateModal visible={updateMinVer !== ""} minVersion={updateMinVer} bundleId=%q storeUrl={iosStoreUrl || undefined} />%s
      <Stack screenOptions={{ headerShown: false }}>
        <Stack.Screen name="(tabs)" />
        <Stack.Screen name="product/[id]" options={{ headerShown: true, title: "Product" }} />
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
      </Stack>%s
    </StoreProvider>
);
}
`, bioImport, iosStoreURL, bundleID, bioOpen, bioClose)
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
  const { refreshProfile } = useStore();
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <DeleteAccountScreen
        onDeleted={() => {
          void refreshProfile();
          router.replace("/(tabs)/" as never);
        }}
      />
    </SafeAreaView>
);
}
`
}

func buildReportContentRouteTSX() string {
	return `import React from "react";
import { SafeAreaView } from "react-native-safe-area-context";
import { useLocalSearchParams, useRouter } from "expo-router";
import { ReportCommentSheet } from "../core/compliance/ReportCommentSheet";
import { useThemeTokens } from "../hooks/useThemeTokens";

export default function ReportContentRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const params = useLocalSearchParams<{ targetId?: string; targetType?: string; authorName?: string }>();
  const parsedId = parseInt(params.targetId || "0", 10);
  const targetId = Number.isInteger(parsedId) && parsedId > 0 ? parsedId: 0;
  const targetType = params.targetType === "post" ? "post": "comment";
  const authorName = typeof params.authorName === "string" ? params.authorName: "";
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <ReportCommentSheet
        targetId={targetId}
        targetType={targetType}
        authorName={authorName}
        onSubmitted={() => router.back()}
        onBlocked={() => router.back()}
      />
    </SafeAreaView>
);
}
`
}

func buildEasJSON() string {
	return `{
  "cli": {
    "version": ">= 15.0.0"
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


func buildTabsLayoutTSX(proj AppProject) string {
	declaredTabRoutes := map[string]bool{}
	var tabEntries []string
	for _, tab := range proj.BottomTabs {
		routeName := tab.ScreenID
		if routeName == "home" {
			routeName = "index"
		}
		if declaredTabRoutes[routeName] {
			continue
		}
		declaredTabRoutes[routeName] = true
		iconName := nonEmpty(tab.Icon, "circle")
		isCartTab := tab.ScreenID == "cart" || tab.Icon == "shopping-cart"
		if isCartTab {
			tabEntries = append(tabEntries, fmt.Sprintf(` <Tabs.Screen
        name=%q
        options={{
          title: %q,
          tabBarIcon: ({ color, size }) => <TabGlyph name=%q color={color} size={size} />,
          tabBarBadge: itemCount > 0 ? itemCount: undefined,
        }}
      />`, routeName, tab.Label, iconName))
		} else {
			tabEntries = append(tabEntries, fmt.Sprintf(` <Tabs.Screen
        name=%q
        options={{
          title: %q,
          tabBarIcon: ({ color, size }) => <TabGlyph name=%q color={color} size={size} />,
        }}
      />`, routeName, tab.Label, iconName))
		}
	}
	// Hide any non-detail screens that are not in BottomTabs using href: null.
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
			tabEntries = append(tabEntries, fmt.Sprintf(` <Tabs.Screen name=%q options={{ href: null, title: %q }} />`, routeName, scr.Title))
		}
	}
	return fmt.Sprintf(`import React from "react";
import type { ColorValue } from "react-native";
import { Tabs } from "expo-router";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import Feather from "@expo/vector-icons/Feather";
import { useStore } from "../../core/state/StoreContext";
import { useThemeTokens } from "../../hooks/useThemeTokens";

type FeatherGlyphName = React.ComponentProps<typeof Feather>["name"];

const TAB_ICON_MAP: Record<string, FeatherGlyphName> = {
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
  info: "info",
  settings: "settings",
};

function TabGlyph({ name, color, size }: { name: string; color: ColorValue; size: number }) {
  const glyph: FeatherGlyphName = TAB_ICON_MAP[(name || "").toLowerCase()] || "grid";
  return <Feather name={glyph} size={size} color={typeof color === "string" ? color : undefined} />;
}

export default function TabsLayout() {
  const { itemCount } = useStore();
  const tokens = useThemeTokens();
  const insets = useSafeAreaInsets();
  const bottomPad = Math.max(insets.bottom, 6);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";

  const computedTabBarStyle =
    tokens.tabBarStyle === "floating_pill"
      ? {
          position: "absolute" as const,
          left: 14,
          right: 14,
          bottom: Math.max(insets.bottom, 12),
          height: 66,
          paddingTop: 4,
          paddingBottom: 6,
          borderRadius: 999,
          borderTopWidth: 1,
          borderWidth: 1,
          borderColor: borderCol,
          backgroundColor: tokens.card,
          shadowColor: "#000000",
          shadowOpacity: 0.14,
          shadowRadius: 12,
          shadowOffset: { width: 0, height: 6 },
          elevation: 6,
        }
      : tokens.tabBarStyle === "top_line"
        ? {
            backgroundColor: tokens.card,
            borderTopWidth: 2,
            borderTopColor: tokens.accent,
            height: 64 + bottomPad,
            paddingTop: 4,
            paddingBottom: bottomPad,
          }
        : {
            backgroundColor: tokens.card,
            borderTopWidth: 1,
            borderTopColor: borderCol,
            height: 64 + bottomPad,
            paddingTop: 4,
            paddingBottom: bottomPad,
          };

  return (
    <Tabs
      screenOptions={{
        tabBarActiveTintColor: tokens.accent,
        tabBarInactiveTintColor: tokens.muted,
        tabBarStyle: computedTabBarStyle,
        tabBarIconStyle: {
          width: 24,
          height: 24,
          marginTop: 0,
          marginBottom: 2,
        },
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

func buildStudioPhotosTS() string {
	return `// SleekLocal Press2App — Bundled Studio Photography Resolver
// Supports merchant HTTPS image_url values as well as starter photography keys cleanly offline & online.
import type { ImageSource } from "expo-image";

const STUDIO_PHOTO_ASSETS: Record<string, ImageSource> = {
  "hero-desk": require("../../../assets/studio/studio-hero-desk.jpg"),
  herodesk: require("../../../assets/studio/studio-hero-desk.jpg"),
  "modern-shop": require("../../../assets/studio/studio-hero-desk.jpg"),
  keyboard: require("../../../assets/studio/studio-keyboard.jpg"),
  headphones: require("../../../assets/studio/studio-headphones.jpg"),
  "podcast-audio": require("../../../assets/studio/studio-headphones.jpg"),
  pourover: require("../../../assets/studio/studio-pourover.jpg"),
  "restaurant-cafe": require("../../../assets/studio/studio-pourover.jpg"),
  sling: require("../../../assets/studio/studio-sling.jpg"),
  fashion: require("../../../assets/studio/studio-fashion.jpg"),
  "boutique-fashion": require("../../../assets/studio/studio-fashion.jpg"),
  grocery: require("../../../assets/studio/studio-grocery.jpg"),
  "grocery-quick-add": require("../../../assets/studio/studio-grocery.jpg"),
  editorial: require("../../../assets/studio/studio-editorial.jpg"),
  "news-magazine": require("../../../assets/studio/studio-editorial.jpg"),
  "business-services": require("../../../assets/studio/studio-editorial.jpg"),
  "courses-lms": require("../../../assets/studio/studio-editorial.jpg"),
  "directory-listings": require("../../../assets/studio/studio-hero-desk.jpg"),
};

export function resolveBlockImageSource(
  imageUrl?: string,
  photoKey?: string,
  fallbackKey?: string
): ImageSource | null {
  const cleanUrl = (imageUrl || "").trim();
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
  return null;
}
`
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
