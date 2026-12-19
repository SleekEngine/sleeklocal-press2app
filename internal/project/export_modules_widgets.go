package project

func buildOfflineBannerTSX() string {
	return `import React from "react";
import { Text, View } from "react-native";

export function OfflineBanner({ offline }: { offline: boolean }) {
  if (!offline) return null;
  return (
    <View style={{ backgroundColor: "#111318", paddingVertical: 8, paddingHorizontal: 14, alignItems: "center" }}>
      <Text style={{ color: "#F1F2F6", fontSize: 12, fontWeight: "600" }}>
        Offline Mode — Viewing cached products &amp; articles
      </Text>
    </View>
  );
}
`
}

// buildPushUtilTSX emits src/core/utils/push.tsx.
// Emitted ONLY when EnablePush is true. Gates expo-notifications permission behind PermissionDisclosureModal,
// checks eas.projectId cleanly, retrieves getExpoPushTokenAsync({ projectId }), and registers with POST /wp-json/sleek/v1/push/register.
func buildPushUtilTSX() string {
	return `// SleekLocal Press2App — Expo Push Alerts Registration (gated by PermissionDisclosureModal)
import React, { useState } from "react";
import { Platform, Pressable, Text, View } from "react-native";
import AsyncStorage from "@react-native-async-storage/async-storage";
import Constants from "expo-constants";
import * as Notifications from "expo-notifications";
import { isOfflineSource, registerPushToken } from "../api/storeApi";
import { PermissionDisclosureModal } from "../compliance/PermissionDisclosureModal";
import { useThemeTokens } from "../../hooks/useThemeTokens";

const DEVICE_ID_KEY = "sleek_push_device_id_v1";

async function getOrCreateDeviceId(): Promise<string> {
  try {
    const existing = await AsyncStorage.getItem(DEVICE_ID_KEY);
    if (existing && existing.length >= 12) return existing;
    const fresh = "sleekdev_" + Math.random().toString(36).slice(2) + Date.now().toString(36);
    await AsyncStorage.setItem(DEVICE_ID_KEY, fresh);
    return fresh;
  } catch {
    return "sleekdev_fallback_" + Date.now().toString(36);
  }
}

export async function requestAndRegisterPushAlerts(): Promise<{ ok: boolean; message: string }> {
  if (Platform.OS === "web") {
    return { ok: false, message: "Push notifications are available on iOS and Android devices." };
  }
  if (isOfflineSource()) {
    return { ok: false, message: "Connect a live WordPress site with the Press2App Bridge to register push alerts." };
  }
  const perms = await Notifications.requestPermissionsAsync();
  if (perms.status !== "granted") {
    return { ok: false, message: "Notification permission was not granted." };
  }
  const projectId =
    (Constants.expoConfig?.extra as { eas?: { projectId?: string } } | undefined)?.eas?.projectId ||
    (Constants.easConfig as { projectId?: string } | null | undefined)?.projectId ||
    "";
  if (!projectId.trim()) {
    return {
      ok: false,
      message: "Push alerts need an Expo EAS Project ID configured in Publish settings before running in a standalone build.",
    };
  }
  const tokenRes = await Notifications.getExpoPushTokenAsync({ projectId: projectId.trim() });
  const expoToken = tokenRes.data;
  const deviceId = await getOrCreateDeviceId();
  await registerPushToken(expoToken, "expo", deviceId);
  return { ok: true, message: "Order & release alerts enabled on this device." };
}

export function PushRegistrationCard() {
  const tokens = useThemeTokens();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";
  const [showDisclosure, setShowDisclosure] = useState(false);
  const [busy, setBusy] = useState(false);
  const [statusMsg, setStatusMsg] = useState("");

  const handleConfirm = async () => {
    setShowDisclosure(false);
    setBusy(true);
    setStatusMsg("");
    try {
      const res = await requestAndRegisterPushAlerts();
      setStatusMsg(res.message);
    } catch (err) {
      setStatusMsg(err instanceof Error ? err.message : "Could not enable push alerts.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <View
      style={{
        backgroundColor: tokens.card,
        borderRadius: tokens.radius,
        borderCurve: "continuous",
        borderWidth: 1,
        borderColor: borderCol,
        padding: 14,
        gap: 8,
      }}
    >
      <Text style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>Order &amp; Release Alerts</Text>
      <Text style={{ fontSize: 12.5, color: tokens.muted, lineHeight: 18 }}>
        Get real-time push alerts when your order ships or new updates drop.
      </Text>
      <Pressable
        disabled={busy}
        onPress={() => setShowDisclosure(true)}
        style={{
          alignSelf: "flex-start",
          backgroundColor: tokens.accent,
          paddingHorizontal: 14,
          paddingVertical: 9,
          borderRadius: 10,
          borderCurve: "continuous",
        }}
      >
        <Text style={{ color: "#FFFFFF", fontSize: 12.5, fontWeight: "700" }}>
          {busy ? "Enabling..." : "Enable Push Alerts"}
        </Text>
      </Pressable>
      {statusMsg !== "" && <Text style={{ fontSize: 12, color: tokens.muted }}>{statusMsg}</Text>}
      <PermissionDisclosureModal
        visible={showDisclosure}
        kind="notifications"
        accentHex={tokens.accent}
        onDecline={() => setShowDisclosure(false)}
        onAccept={() => void handleConfirm()}
      />
    </View>
  );
}
`
}

// buildSupportFabTSX emits src/core/components/SupportFab.tsx:
// Optional floating WhatsApp / Call / Email FAB that auto-hides on scroll down and stays invisible when unconfigured.
func buildSupportFabTSX() string {
	return `// SleekLocal Press2App — Optional Floating Support / WhatsApp FAB (0 extra deps)
import React, { useState } from "react";
import { Linking, Modal, Pressable, Text, View } from "react-native";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export interface SupportFabProps {
  hidden?: boolean;
  whatsapp?: string;
  phone?: string;
  email?: string;
}

export function SupportFab({ hidden = false, whatsapp = "", phone = "", email = "" }: SupportFabProps) {
  const tokens = useThemeTokens();
  const [sheetOpen, setSheetOpen] = useState(false);

  const cleanWa = whatsapp.replace(/[^0-9]/g, "");
  const cleanPhone = phone.trim();
  const cleanEmail = email.trim();
  if (!cleanWa && !cleanPhone && !cleanEmail) {
    return null;
  }

  const borderCol = tokens.isDark ? "rgba(255,255,255,0.12)": "rgba(15,23,42,0.12)";

  return (
    <>
      {!hidden && (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Open support options"
          onPress={() => setSheetOpen(true)}
          style={{
            position: "absolute",
            right: 16,
            bottom: 24,
            height: 48,
            paddingHorizontal: 16,
            borderRadius: 999,
            backgroundColor: "#16A34A",
            justifyContent: "center",
            alignItems: "center",
            shadowColor: "#000000",
            shadowOpacity: 0.24,
            shadowRadius: 10,
            shadowOffset: { width: 0, height: 4 },
            elevation: 6,
          }}
        >
          <Text style={{ color: "#FFFFFF", fontSize: 13.5, fontWeight: "800" }}>Help</Text>
        </Pressable>
)}

      <Modal visible={sheetOpen} transparent animationType="slide" onRequestClose={() => setSheetOpen(false)}>
        <Pressable
          onPress={() => setSheetOpen(false)}
          style={{ flex: 1, backgroundColor: "rgba(0,0,0,0.48)", justifyContent: "flex-end", padding: 16 }}
        >
          <Pressable
            onPress={(e) => e.stopPropagation()}
            style={{
              backgroundColor: tokens.card,
              borderRadius: 18,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 18,
              gap: 10,
            }}
          >
            <Text style={{ fontSize: 16, fontWeight: "800", color: tokens.text }}>Contact Support</Text>
            {cleanWa !== "" && (
              <Pressable
                onPress={() => {
                  setSheetOpen(false);
                  void Linking.openURL("https://wa.me/" + cleanWa);
                }}
                style={{ backgroundColor: "#16A34A", paddingVertical: 12, borderRadius: 12, alignItems: "center" }}
              >
                <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14 }}>Chat on WhatsApp</Text>
              </Pressable>
)}
            {cleanPhone !== "" && (
              <Pressable
                onPress={() => {
                  setSheetOpen(false);
                  void Linking.openURL("tel:" + cleanPhone);
                }}
                style={{ backgroundColor: tokens.accent, paddingVertical: 12, borderRadius: 12, alignItems: "center" }}
              >
                <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14 }}>Call {cleanPhone}</Text>
              </Pressable>
)}
            {cleanEmail !== "" && (
              <Pressable
                onPress={() => {
                  setSheetOpen(false);
                  void Linking.openURL("mailto:" + cleanEmail);
                }}
                style={{ borderWidth: 1, borderColor: borderCol, paddingVertical: 12, borderRadius: 12, alignItems: "center" }}
              >
                <Text style={{ color: tokens.text, fontWeight: "700", fontSize: 14 }}>Email {cleanEmail}</Text>
              </Pressable>
)}
            <Pressable onPress={() => setSheetOpen(false)} style={{ paddingVertical: 8, alignItems: "center" }}>
              <Text style={{ color: tokens.muted, fontWeight: "600", fontSize: 13 }}>Close</Text>
            </Pressable>
          </Pressable>
        </Pressable>
      </Modal>
    </>
);
}
`
}
