package project

import (
	"encoding/json"
	"fmt"
	"strings"
)

func buildDeleteAccountScreenTSX() string {
	return `// App Store Guideline 5.1.1(v) & Google Play Data Safety — 10-Second Countdown Delete Account
// Calls WAF-safe POST /wp-json/sleek/v1/account/delete (so Cloudflare/ModSecurity never 403s HTTP DELETE).
import React, { useEffect, useState } from "react";
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Text, TextInput, View } from "react-native";
import { useRouter } from "expo-router";
import { deleteAccount, isOfflineSource } from "../api/storeApi";
import { useStore } from "../state/StoreContext";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function DeleteAccountScreen({ onDeleted }: { onDeleted?: () => void | Promise<void> }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { isLoggedIn } = useStore();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.16)" : "#CBD5E1";
  const [password, setPassword] = useState("");
  const [countdown, setCountdown] = useState(10);
  const [status, setStatus] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!isLoggedIn || countdown <= 0) return;
    const t = setTimeout(() => setCountdown((c) => c - 1), 1000);
    return () => clearTimeout(t);
  }, [isLoggedIn, countdown]);

  if (!isLoggedIn) {
    return (
      <View style={{ padding: 20, gap: 12 }}>
        <View
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 18,
            gap: 10,
          }}
        >
          <Text style={{ fontSize: 18, fontWeight: "700", color: tokens.text }}>Sign In Required</Text>
          <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
            Please sign in to your customer account before requesting permanent account deletion.
          </Text>
          <Pressable
            accessibilityRole="button"
            onPress={() => router.push("/account/login" as never)}
            style={{
              alignSelf: "flex-start",
              backgroundColor: tokens.accent,
              paddingHorizontal: 18,
              paddingVertical: 11,
              borderRadius: 12,
              borderCurve: "continuous",
              marginTop: 4,
            }}
          >
            <Text style={{ color: tokens.accentInk, fontWeight: "700", fontSize: 14 }}>Sign In</Text>
          </Pressable>
        </View>
      </View>
    );
  }

  const handleDelete = async () => {
    if (countdown > 0 || !password.trim() || busy) return;
    if (isOfflineSource()) {
      setStatus("Connect a live WordPress site with the Press2App Bridge to delete your account.");
      return;
    }
    setBusy(true);
    setStatus("");
    try {
      await deleteAccount(password);
      setStatus("Account permanently deleted.");
      await onDeleted?.();
    } catch (err) {
      setStatus("Could not delete account: " + (err instanceof Error ? err.message : "Request failed."));
    } finally {
      setBusy(false);
    }
  };

  return (
    <KeyboardAvoidingView
      style={{ flex: 1 }}
      behavior={Platform.OS === "ios" ? "padding" : "height"}
    >
      <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ padding: 20, gap: 12 }}>
        <Text style={{ fontSize: 18, fontWeight: "700", color: tokens.errorText }}>Delete Account</Text>
        <Text style={{ fontSize: 13, color: tokens.muted, lineHeight: 20 }}>
          Enter your current password to permanently delete your mobile customer account. Order history is anonymized per privacy rules. Accounts with publishing or store admin roles are protected and cannot be deleted from mobile.
        </Text>
        <TextInput
          secureTextEntry
          placeholder="Confirm password"
          placeholderTextColor={tokens.muted}
          value={password}
          onChangeText={setPassword}
          style={{ borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 12, color: tokens.text, backgroundColor: tokens.card }}
        />
        <Pressable
          onPress={() => void handleDelete()}
          disabled={countdown > 0 || !password.trim() || busy}
          style={{
            backgroundColor: countdown > 0 ? "#64748B" : "#DC2626",
            opacity: countdown > 0 || !password.trim() || busy ? 0.45 : 1,
            paddingVertical: 12,
            borderRadius: 12,
            borderCurve: "continuous",
            alignItems: "center",
          }}
        >
          <Text style={{ color: "#FFFFFF", fontWeight: "700", fontVariant: ["tabular-nums"] }}>
            {countdown > 0 ? "Wait " + countdown + "s before confirming" : busy ? "Deleting..." : "Permanently Delete Account"}
          </Text>
        </Pressable>
        {status !== "" && <Text style={{ fontSize: 12.5, color: tokens.muted }}>{status}</Text>}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
`
}

func buildForceUpdateModalTSX() string {
	return `import React from "react";
import { Linking, Modal, Platform, Pressable, Text, View } from "react-native";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function ForceUpdateModal({
  visible,
  minVersion,
  bundleId,
  storeUrl,
}: {
  visible: boolean;
  minVersion: string;
  bundleId?: string;
  storeUrl?: string;
}) {
  const tokens = useThemeTokens();
  const cleanStoreUrl = storeUrl && storeUrl.trim().startsWith("https://") ? storeUrl.trim() : "";
  const playUrl = bundleId
    ? "https://play.google.com/store/apps/details?id=" + encodeURIComponent(bundleId)
    : "";
  const targetUrl = cleanStoreUrl || (Platform.OS === "android" ? playUrl : "");

  const handleUpdate = () => {
    if (!targetUrl) return;
    void Linking.openURL(targetUrl).catch(() => {});
  };

  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={() => {}}>
      <View style={{ flex: 1, backgroundColor: "rgba(0,0,0,0.68)", justifyContent: "center", padding: 24 }}>
        <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: tokens.border, borderRadius: 18, borderCurve: "continuous", padding: 20, gap: 12 }}>
          <Text style={{ fontSize: 17, fontWeight: "700", color: tokens.text }}>Update Required</Text>
          <Text style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
            Please update to version {minVersion} or newer for the latest security and checkout improvements.
          </Text>
          {targetUrl !== "" ? (
            <Pressable
              onPress={handleUpdate}
              style={{ backgroundColor: tokens.accent, borderRadius: 12, borderCurve: "continuous", paddingVertical: 11, alignItems: "center" }}
            >
              <Text style={{ color: tokens.accentInk, fontWeight: "700" }}>Update Now</Text>
            </Pressable>
          ) : (
            <Text style={{ fontSize: 12.5, color: tokens.muted, textAlign: "center" }}>
              Open the App Store to install version {minVersion}.
            </Text>
          )}
        </View>
      </View>
    </Modal>
  );
}
`
}

func buildReportCommentSheetTSX() string {
	return `// Apple App Store Guideline 1.2 UGC Moderation — Report Content & Block Author Sheet
import React, { useState } from "react";
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Text, TextInput, View } from "react-native";
import Feather from "@expo/vector-icons/Feather";
import { blockAuthorName, isOfflineSource, submitUgcReport } from "../api/storeApi";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function ReportCommentSheet({
  targetId,
  targetType = "comment",
  authorName = "",
  onSubmitted,
  onBlocked,
}: {
  targetId: number;
  targetType?: "comment" | "post";
  authorName?: string;
  onSubmitted?: () => void;
  onBlocked?: (author: string) => void;
}) {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.16)" : "#CBD5E1";
  const [reason, setReason] = useState("");
  const [sent, setSent] = useState(false);
  const [blocked, setBlocked] = useState(false);
  const [busy, setBusy] = useState(false);
  const [errorMsg, setErrorMsg] = useState("");

  const validTarget = Number.isInteger(targetId) && targetId > 0;

  const submitReport = async () => {
    if (!validTarget || !reason.trim() || busy) return;
    if (isOfflineSource()) {
      setErrorMsg("Connect a live WordPress site with the Press2App Bridge to submit moderation reports.");
      return;
    }
    setBusy(true);
    setErrorMsg("");
    try {
      await submitUgcReport(targetId, targetType, reason);
      setSent(true);
      onSubmitted?.();
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Could not submit report right now.");
    } finally {
      setBusy(false);
    }
  };

  const handleBlockAuthor = async () => {
    const cleanAuthor = authorName.trim();
    if (!cleanAuthor || blocked) return;
    await blockAuthorName(cleanAuthor);
    setBlocked(true);
    onBlocked?.(cleanAuthor);
  };

  return (
    <KeyboardAvoidingView
      style={{ flex: 1 }}
      behavior={Platform.OS === "ios" ? "padding" : "height"}
    >
      <ScrollView keyboardShouldPersistTaps="handled" contentContainerStyle={{ padding: 16, gap: 10 }}>
        {sent ? (
          <View
            style={{
              backgroundColor: "rgba(5, 150, 105, 0.14)",
              borderWidth: 1,
              borderColor: "rgba(5, 150, 105, 0.35)",
              borderRadius: 14,
              padding: 18,
              alignItems: "center",
              gap: 8,
            }}
          >
            <View style={{ width: 40, height: 40, borderRadius: 20, backgroundColor: "#059669", alignItems: "center", justifyContent: "center" }}>
              <Feather name="check" size={20} color="#FFFFFF" />
            </View>
            <Text style={{ fontSize: 16, fontWeight: "800", color: "#059669" }}>Report Submitted</Text>
            <Text style={{ fontSize: 13, color: tokens.muted, textAlign: "center" }}>
              Thank you. Our moderation team will review this content shortly.
            </Text>
          </View>
        ) : (
        <>
        <Text style={{ fontWeight: "700", fontSize: 15, color: tokens.text }}>Report Inappropriate Content</Text>
        {!validTarget && (
          <Text style={{ fontSize: 12.5, color: tokens.errorText }}>
            Missing content reference ID — open this form from an article or comment.
          </Text>
        )}
        <TextInput
          placeholder="Describe why this content should be reviewed..."
          placeholderTextColor={tokens.muted}
          value={reason}
          onChangeText={setReason}
          multiline
          style={{ borderWidth: 1, borderColor: borderCol, borderRadius: 10, padding: 10, minHeight: 72, color: tokens.text, backgroundColor: tokens.card }}
        />
        {errorMsg !== "" && <Text style={{ fontSize: 12.5, color: tokens.errorText }}>{errorMsg}</Text>}
        <Pressable
          onPress={() => void submitReport()}
          disabled={busy || !validTarget || !reason.trim()}
          style={{
            backgroundColor: tokens.accent,
            opacity: busy || !validTarget || !reason.trim() ? 0.45 : 1,
            paddingVertical: 10,
            borderRadius: 10,
            borderCurve: "continuous",
            alignItems: "center",
          }}
        >
          <Text style={{ color: tokens.accentInk, fontWeight: "700" }}>
            {busy ? "Submitting..." : "Submit Report"}
          </Text>
        </Pressable>
        {authorName.trim() !== "" && (
          <Pressable
            onPress={() => void handleBlockAuthor()}
            disabled={blocked}
            style={{
              borderWidth: 1,
              borderColor: blocked ? "#94A3B8" : tokens.errorText,
              opacity: blocked ? 0.55 : 1,
              paddingVertical: 10,
              borderRadius: 10,
              borderCurve: "continuous",
              alignItems: "center",
            }}
          >
            <Text style={{ color: blocked ? "#94A3B8" : tokens.errorText, fontWeight: "600", fontSize: 13 }}>
              {blocked ? "Author Hidden on This Device" : "Hide All Comments from " + authorName.trim()}
            </Text>
          </Pressable>
        )}
        </>
        )}
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
`
}

func buildWellKnownFiles(proj AppProject) (aasaJSON string, assetLinksJSON string) {
	bundleID := SanitizeBundleID(proj.Publish.BundleID, proj.Slug)
	teamID := nonEmpty(proj.Publish.IOSTeamID, "TEAMID0000")
	appID := fmt.Sprintf("%s.%s", teamID, bundleID)

	aasaObj := map[string]any{
		"applinks": map[string]any{
			"details": []map[string]any{
				{
					"appIDs":     []string{appID},
					"components": []map[string]any{{"/": "/product/*"}, {"/": "/post/*"}},
				},
			},
		},
	}
	ab, _ := json.MarshalIndent(aasaObj, "", "  ")
	aasaJSON = string(ab) + "\n"

	fingerprints := []string{}
	if dbg := strings.TrimSpace(proj.Publish.AndroidSHA256Debug); dbg != "" {
		fingerprints = append(fingerprints, dbg)
	}
	if rel := strings.TrimSpace(proj.Publish.AndroidSHA256Release); rel != "" {
		fingerprints = append(fingerprints, rel)
	}
	if len(fingerprints) == 0 {
		fingerprints = []string{"00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00:00"}
	}
	alObj := []map[string]any{
		{
			"relation": []string{"delegate_permission/common.handle_all_urls"},
			"target": map[string]any{
				"namespace":                "android_app",
				"package_name":             bundleID,
				"sha256_cert_fingerprints": fingerprints,
			},
		},
	}
	alb, _ := json.MarshalIndent(alObj, "", "  ")
	assetLinksJSON = string(alb) + "\n"
	return aasaJSON, assetLinksJSON
}

func buildPermissionDisclosureModalTSX() string {
	return `// Google Play Prominent Disclosure & Apple 5.1.1 Pre-Prompt Permission Modal
// Explains clearly WHY Camera, Notifications, or Biometrics are needed BEFORE triggering the OS prompt.
// Supports inline={true} to render as an absolute overlay View when already inside a parent Modal (prevents iOS nested Modal bugs).
import React from "react";
import { Modal, Pressable, StyleSheet, Text, View } from "react-native";
import { pickContrastInk, useThemeTokens } from "../../hooks/useThemeTokens";

export type DisclosurePermissionKind = "camera" | "notifications" | "biometrics";

const PERMISSION_COPY: Record<DisclosurePermissionKind, { title: string; reason: string; privacyNote: string }> = {
  camera: {
    title: "Camera Access for SKU & Barcode Scanning",
    reason: "Allow camera access so you can scan product barcodes in-store and jump directly to the product page.",
    privacyNote: "Camera frames are processed locally on your device and are never uploaded or stored.",
  },
  notifications: {
    title: "Order & Release Notifications",
    reason: "Enable notifications to receive real-time order shipping updates and new release alerts.",
    privacyNote: "Only an anonymized SHA-256 device token is registered with your store; turn off anytime in Settings.",
  },
  biometrics: {
    title: "Face ID / Fingerprint Quick Unlock",
    reason: "Use your device biometrics to protect your saved account session and speed up sign-in.",
    privacyNote: "Biometric data never leaves your phone's hardware Secure Enclave / Android Keystore.",
  },
};

export function PermissionDisclosureModal({
  visible,
  kind,
  accentHex = "#0284C7",
  inline = false,
  onAccept,
  onDecline,
}: {
  visible: boolean;
  kind: DisclosurePermissionKind;
  accentHex?: string;
  inline?: boolean;
  onAccept: () => void;
  onDecline: () => void;
}) {
  const tokens = useThemeTokens();
  const copy = PERMISSION_COPY[kind];
  const btnBg = accentHex || tokens.accent;
  const btnInk = pickContrastInk(btnBg);
  const card = (
    <View style={{ backgroundColor: tokens.card, borderWidth: 1, borderColor: tokens.border, borderRadius: 20, borderCurve: "continuous", padding: 22, gap: 12 }}>
      <Text style={{ fontSize: 11, fontWeight: "700", letterSpacing: 0.6, textTransform: "uppercase", color: btnBg }}>
        Permission Disclosure
      </Text>
      <Text style={{ fontSize: 17, fontWeight: "700", color: tokens.text }}>{copy.title}</Text>
      <Text style={{ fontSize: 13.5, color: tokens.text, opacity: 0.9, lineHeight: 20 }}>{copy.reason}</Text>
      <Text style={{ fontSize: 12, color: tokens.muted, lineHeight: 18 }}>{copy.privacyNote}</Text>
      <View style={{ flexDirection: "row", gap: 10, marginTop: 6 }}>
        <Pressable
          accessibilityRole="button"
          onPress={onDecline}
          style={{ flex: 1, paddingVertical: 11, borderRadius: 12, borderCurve: "continuous", borderWidth: 1, borderColor: tokens.border, alignItems: "center" }}
        >
          <Text style={{ color: tokens.text, fontWeight: "600", fontSize: 13.5 }}>Not Now</Text>
        </Pressable>
        <Pressable
          accessibilityRole="button"
          onPress={onAccept}
          style={{ flex: 1, paddingVertical: 11, borderRadius: 12, borderCurve: "continuous", backgroundColor: btnBg, alignItems: "center" }}
        >
          <Text style={{ color: btnInk, fontWeight: "700", fontSize: 13.5 }}>Continue</Text>
        </Pressable>
      </View>
    </View>
  );

  if (inline) {
    if (!visible) return null;
    return (
      <View
        accessibilityViewIsModal
        style={[
          StyleSheet.absoluteFill,
          { zIndex: 50, backgroundColor: "rgba(8,9,12,0.72)", justifyContent: "center", padding: 24 },
        ]}
      >
        {card}
      </View>
    );
  }

  return (
    <Modal visible={visible} transparent animationType="fade" onRequestClose={onDecline}>
      <View style={{ flex: 1, backgroundColor: "rgba(8,9,12,0.62)", justifyContent: "center", padding: 24 }}>
        {card}
      </View>
    </Modal>
  );
}
`
}

func buildStoreSubmissionPackMD(proj AppProject, flags FeatureFlags, manifest ModularManifest) string {
	siteBase := strings.TrimRight(strings.TrimSpace(proj.Source.WPURL), "/")
	if siteBase == "" {
		siteBase = "https://your-wordpress-site.com"
	}
	webDeleteURL := siteBase + "/?sleek_delete_account=1"
	bundleID := nonEmpty(proj.Publish.BundleID, "com.sleeklocal."+strings.ReplaceAll(proj.Slug, "-", ""))
	sys := NormalizeSystemScreensConfig(proj.SystemScreens, proj)
	legal := sys.Legal

	privacyPublicURL := nonEmpty(legal.Privacy.PublicURL, siteBase+"/privacy-policy")
	termsPublicURL := nonEmpty(legal.Terms.PublicURL, siteBase+"/terms")
	refundsPublicURL := nonEmpty(legal.Refunds.PublicURL, siteBase+"/refund_returns")
	accessPublicURL := nonEmpty(legal.Accessibility.PublicURL, siteBase+"/accessibility")

	digitalGoodsSection := "- **Status:** Physical goods / local services / editorial content (exempt from Apple Guideline 3.1.1 IAP mandate).\n- Standard WooCommerce Store API + authenticated web checkout handoff is permitted."
	if flags.IsDigitalGoods {
		digitalGoodsSection = "- **ACTION REQUIRED (Apple Guideline 3.1.1 / Google Play Billing):** This app uses an LMS / Membership / Digital Goods blueprint.\n- Digital courses or memberships purchased inside an iOS/Android app MUST use Apple StoreKit / Google Play Billing, OR operate as a Reader App with zero in-app digital checkout links."
	}

	var enabledPerms []string
	if flags.EnableBarcode {
		enabledPerms = append(enabledPerms, "- **Camera (`NSCameraUsageDescription` / `CAMERA`):** Product barcode & SKU scanning only (pre-prompted via `PermissionDisclosureModal.tsx`; processed locally on-device, never uploaded).")
	}
	if flags.EnableBiometric {
		enabledPerms = append(enabledPerms, "- **Biometrics (`NSFaceIDUsageDescription` / `USE_BIOMETRIC`):** Optional on-device session lock (biometrics never leave hardware enclave).")
	}
	if flags.EnablePush {
		enabledPerms = append(enabledPerms, "- **Notifications (`POST_NOTIFICATIONS`):** Order & content alerts using SHA-256 hashed external IDs (zero PII in push registry; gated by ConsentGate when GDPR is enabled).")
	}
	if flags.EffectiveATTEnabled {
		enabledPerms = append(enabledPerms, "- **iOS App Tracking Transparency (`NSUserTrackingUsageDescription`):** Enabled via `expo-tracking-transparency` and strictly gated in `src/core/compliance/attGuard.ts`.")
	}
	if len(enabledPerms) == 0 {
		enabledPerms = append(enabledPerms, "- **Zero sensitive OS permissions requested** (only standard `INTERNET` access).")
	}

	// Dynamic Apple Privacy Nutrition Label rows matching enabled modules.
	trackingStr := "No"
	nsPrivacyTracking := "false"
	attSummary := "OFF (default — `expo-tracking-transparency` and `NSUserTrackingUsageDescription` omitted; zero unnecessary ATT prompt)."
	if flags.EffectiveATTEnabled {
		trackingStr = "Yes (ATT gated)"
		nsPrivacyTracking = "true"
		attSummary = "ON (`expo-tracking-transparency` + `NSUserTrackingUsageDescription` injected and gated behind `src/core/compliance/attGuard.ts`)."
	} else if flags.AudienceAgeRating == "family_kids" {
		attSummary = "BLOCKED (Family & Kids / COPPA audience strictly omits all cross-app tracking SDKs)."
	}

	appleRows := []string{
		fmt.Sprintf("| User ID / Account Identifier | Yes | Yes | %s | App Functionality (WordPress JWT login) |", trackingStr),
		fmt.Sprintf("| Email Address | Yes | Yes | %s | App Functionality (Account & receipts) |", trackingStr),
		fmt.Sprintf("| Name | Yes | Yes | %s | App Functionality (Profile display) |", trackingStr),
	}
	playRows := []string{
		"| Account Info (Name, Email, User ID) | Collected (Not Sold) | Yes (HTTPS) | App Functionality, Account Management |",
	}
	if flags.HasCommerce {
		appleRows = append(appleRows,
			fmt.Sprintf("| Physical Address | Yes | Yes | %s | App Functionality (Billing & shipping) |", trackingStr),
			fmt.Sprintf("| Phone Number | Yes | Yes | %s | App Functionality (Delivery contact) |", trackingStr),
			fmt.Sprintf("| Purchase History | Yes | Yes | %s | App Functionality (WooCommerce Orders) |", trackingStr),
		)
		playRows = append(playRows,
			"| Physical Address & Phone Number | Collected (Not Sold) | Yes (HTTPS) | Order Fulfillment & Shipping |",
			"| Purchase History | Collected (Not Sold) | Yes (HTTPS) | Order History & Re-Order |",
		)
	}
	if flags.EnablePush {
		appleRows = append(appleRows, fmt.Sprintf("| Device ID (SHA-256 Push Token) | Yes | No (Hashed) | %s | App Functionality (Order & content alerts) |", trackingStr))
		playRows = append(playRows, "| Device or Other IDs (Hashed Push Token) | Collected (Optional Opt-In) | Yes (HTTPS) | Push Notifications |")
	}
	if flags.EnableBarcode {
		appleRows = append(appleRows, "| Camera (Barcode Scanner) | No (On-device only) | No | No | Local SKU scanning only — frames never uploaded |")
		playRows = append(playRows, "| Camera (Barcode Scanner) | Not Collected (On-device only) | N/A | Local SKU lookup only |")
	}
	if flags.EnableBiometric {
		appleRows = append(appleRows, "| Biometrics (Face ID / Touch ID) | No (Hardware Enclave) | No | No | Local OS lock — never leaves device |")
		playRows = append(playRows, "| Biometrics (Fingerprint / Face Unlock) | Not Collected (Hardware Keystore) | N/A | On-device session unlock only |")
	}
	if flags.EnableUGCReport {
		playRows = append(playRows, "| User-Generated Content (Comments / Reports) | Collected when submitted | Yes (HTTPS) | App Functionality & Moderation |")
	}

	audienceLabel := "General 13+ (Standard)"
	if flags.AudienceAgeRating == "restricted_18" {
		audienceLabel = "18+ Restricted (Native First-Launch Age Gate active via `src/core/compliance/AgeGateModal.tsx`)"
	} else if flags.AudienceAgeRating == "family_kids" {
		audienceLabel = "Family & Kids / COPPA (All tracking SDKs blocked)"
	}

	grievanceLine := "Not configured (optional — add in Studio -> System Screens -> Legal if serving India under DPDP Act)."
	if legal.GrievanceOfficerName != "" || legal.GrievanceOfficerEmail != "" {
		grievanceLine = strings.TrimSpace(legal.GrievanceOfficerName + " " + legal.GrievanceOfficerEmail)
	}

	var depNames []string
	for _, d := range manifest.Dependencies {
		depNames = append(depNames, fmt.Sprintf("`%s@%s`", d.Name, d.Version))
	}

	return fmt.Sprintf(`# Store Submission Pack — %s

> Generated automatically by **SleekLocal Press2App** for **Expo SDK %s** (Android Target API %d / 16 KB page-size ready).

## 1. App Identity & Public Legal URLs
- **App Name:** %s
- **Bundle ID / Android Package:** `+"`%s`"+`
- **Version:** %s (Build %d)
- **WordPress Origin:** %s
- **Privacy Policy URL (Store Listing):** %s
- **Terms of Service URL:** %s
- **Refund Policy URL:** %s
- **Accessibility Statement URL (EAA / WCAG 2.2 AA):** %s
- **Web Account Deletion URL (Google Play Data Safety):** %s

---

## 2. Apple App Store Review Notes & Demo Account (Guideline 2.1)

Paste the following into **App Store Connect -> App Review Information -> Notes** (update demo credentials before submitting):

`+"```text"+`
Demo Customer Account (Non-Admin):
- Email / Username: reviewer-demo@your-domain.com
- Password: [REPLACE_WITH_DEMO_CUSTOMER_PASSWORD]

Review Walkthrough:
1. Launch app and browse native catalog/content tabs (offline cache enabled).
2. Sign in with the demo customer account above (tokens stored in iOS Keychain via expo-secure-store).
3. Inspect native Legal & Privacy pages under Profile -> Legal & Privacy (Privacy Policy, Terms, Refunds, Accessibility).
4. Test in-app Account Deletion under Profile -> Delete Account (10-second confirmation + password check).
5. Test UGC content reporting on any article/comment via the Report option.
`+"```"+`

---

## 3. Apple Guideline 3.1.1 (Digital vs. Physical Goods)
%s

---

## 4. Apple Privacy Manifest (`+"`PrivacyInfo.xcprivacy`"+`) & Apple Privacy Nutrition Label Cheat-Sheet
- Embedded automatically in `+"`app.json`"+` under `+"`expo.ios.privacyManifests`"+`.
- `+"`NSPrivacyTracking`"+`: `+"`%s`"+` — **iOS ATT Status:** %s
- Required Reason APIs declared: `+"`UserDefaults (CA92.1)`"+`, `+"`FileTimestamp (C617.1)`"+`, `+"`DiskSpace (E174.1)`"+`.

| Data Type | Collected | Linked to User | Used for Tracking | Purpose |
| :--- | :--- | :--- | :--- | :--- |
%s

---

## 5. Google Play Data Safety Cheat-Sheet & Permissions Auto-Summary
- **Does your app collect or share required user data?** Yes (Account & order fields strictly for App Functionality; **never sold**).
- **Is all user data encrypted in transit?** Yes (HTTPS / TLS required).
- **In-app account deletion:** Wired via `+"`src/core/compliance/DeleteAccountScreen.tsx`"+` -> `+"`POST /wp-json/sleek/v1/account/delete`"+`.
- **External Web Account Deletion URL:** `+"`%s`"+` (served publicly by the MIT `+"`sleeklocal-press2app-bridge`"+` WordPress plugin).
- **Broad Storage Permissions:** `+"`READ_EXTERNAL_STORAGE`"+`, `+"`WRITE_EXTERNAL_STORAGE`"+`, and `+"`MANAGE_EXTERNAL_STORAGE`"+` are explicitly blocked (`+"`android.blockedPermissions`"+`).

| Play Data Safety Category | Collection Status | Encrypted in Transit | Declared Purpose |
| :--- | :--- | :--- | :--- |
%s

### Active OS Permissions
%s

### Global Privacy & Regulatory Runtime Controls
- **GDPR / UK GDPR / ePrivacy Consent Gate (`+"`src/core/compliance/ConsentGate.tsx`"+`):** %t
- **US CCPA / CPRA Do Not Sell Toggle + `+"`Sec-GPC: 1`"+` WebView Header:** %t
- **India DPDP Act Registration Notice (`+"`src/app/account/register.tsx`"+`):** %t (Grievance Officer: %s)
- **Target Audience & Age Gate (COPPA):** %s
- **EU Accessibility Act (EAA 2025 / WCAG 2.2 AA):** Native `+"`src/app/legal/accessibility.tsx`"+`, `+"`>= 44pt`"+` touch targets, `+"`accessibilityRole`/`accessibilityLabel`"+`, and dynamic `+"`allowFontScaling`"+` enabled.

### Exact Bundled SDKs (%d Packages, Zero Unused Bloat)
%s

---

## 6. Google Play 2026 Release Checklist
1. **Target API %d (Android 16):** Pre-configured in `+"`app.json`"+` via `+"`expo-build-properties`"+` (`+"`compileSdkVersion: %d`"+`, `+"`targetSdkVersion: %d`"+`).
2. **16 KB Memory Page Size:** Pre-aligned via Expo SDK %s + React Native `+"`0.88.2`"+` + Android NDK `+"`%s`"+`.
3. **Personal Developer Account Closed Testing Rule:** If publishing under a personal Google Play Console account created after Nov 2023, recruit **at least 12 opted-in testers continuously for 14 days** on a Closed Testing track before applying for Production access.
4. **Verify Deep Links:** Upload `+"`server_files/.well-known/apple-app-site-association`"+` and `+"`server_files/.well-known/assetlinks.json`"+` (or paste them into WP Admin -> Settings -> SleekLocal Press2App).
`,
		proj.Name, TargetExpoSDK, TargetAndroidAPI,
		proj.Name, bundleID, nonEmpty(proj.Publish.Version, "1.0.0"), proj.Publish.BuildNumber,
		siteBase, privacyPublicURL, termsPublicURL, refundsPublicURL, accessPublicURL, webDeleteURL,
		digitalGoodsSection,
		nsPrivacyTracking, attSummary,
		strings.Join(appleRows, "\n"),
		webDeleteURL,
		strings.Join(playRows, "\n"),
		strings.Join(enabledPerms, "\n"),
		flags.EnableGDPRConsent,
		flags.EnableCCPAOptOut,
		flags.EnableDPDPNotice, grievanceLine,
		audienceLabel,
		manifest.TotalDependencies,
		strings.Join(depNames, ", "),
		TargetAndroidAPI, CompileAndroidAPI, TargetAndroidAPI,
		TargetExpoSDK, TargetAndroidNDK,
	)
}
