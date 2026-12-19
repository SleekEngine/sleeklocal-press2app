package project

func buildArticleTTSPlayerTSX() string {
	return `// SleekLocal Press2App — Multilingual 3,000-Char Chunked TTS Mini-Player (expo-speech)
// Emitted ONLY when Article Reader TTS is enabled in Studio.
import React, { useEffect, useRef, useState } from "react";
import { Pressable, Text, View } from "react-native";
import * as Speech from "expo-speech";

const MAX_CHUNK_CHARS = 3000;
const MULTILINGUAL_SENTENCE_SPLIT = /(?<=[.!?।。])\s+/u;

export function splitProseForSpeech(rawText: string, maxChars = MAX_CHUNK_CHARS): string[] {
  const cleaned = rawText.replace(/<[^>]+>/g, " ").replace(/\s+/g, " ").trim();
  if (!cleaned) return [];
  const sentences = cleaned.split(MULTILINGUAL_SENTENCE_SPLIT);
  const chunks: string[] = [];
  let current = "";
  for (const s of sentences) {
    if ((current + " " + s).trim().length <= maxChars) {
      current = (current + " " + s).trim();
    } else {
      if (current) chunks.push(current);
      if (s.length <= maxChars) {
        current = s;
      } else {
        for (let i = 0; i < s.length; i += maxChars) {
          chunks.push(s.slice(i, i + maxChars));
        }
        current = "";
      }
    }
  }
  if (current) chunks.push(current);
  return chunks;
}

interface ArticleTTSPlayerProps {
  title: string;
  bodyText: string;
  accentHex?: string;
}

export function ArticleTTSPlayer({ title, bodyText, accentHex = "#0284C7" }: ArticleTTSPlayerProps) {
  const [playing, setPlaying] = useState(false);
  const [rate, setRate] = useState(1.0);
  const [chunkIdx, setChunkIdx] = useState(0);
  const sessionIdRef = useRef(0);
  const chunks = splitProseForSpeech(title + ". " + bodyText);

  useEffect(() => {
    return () => {
      sessionIdRef.current += 1;
      void Speech.stop();
    };
  }, []);

  const speakFrom = (index: number, sessionId: number, speed: number) => {
    if (sessionId !== sessionIdRef.current || index >= chunks.length) {
      setPlaying(false);
      return;
    }
    setChunkIdx(index);
    Speech.speak(chunks[index], {
      rate: speed,
      onDone: () => speakFrom(index + 1, sessionId, speed),
      onStopped: () => {
        if (sessionId === sessionIdRef.current) setPlaying(false);
      },
      onError: () => {
        if (sessionId === sessionIdRef.current) setPlaying(false);
      },
    });
  };

  const togglePlay = () => {
    sessionIdRef.current += 1;
    const mySession = sessionIdRef.current;
    if (playing) {
      void Speech.stop();
      setPlaying(false);
      return;
    }
    setPlaying(true);
    speakFrom(0, mySession, rate);
  };

  const cycleRate = () => {
    const speeds = [0.75, 1.0, 1.25, 1.5, 2.0];
    const next = speeds[(speeds.indexOf(rate) + 1) % speeds.length];
    setRate(next);
    if (playing) {
      sessionIdRef.current += 1;
      void Speech.stop();
      speakFrom(chunkIdx, sessionIdRef.current, next);
    }
  };

  return (
    <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", padding: 12, borderRadius: 16, borderCurve: "continuous", backgroundColor: "#111318" }}>
      <Pressable onPress={togglePlay} style={{ backgroundColor: accentHex, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999 }}>
        <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12 }}>{playing ? "Stop Audio" : "Listen to Article"}</Text>
      </Pressable>
      <Text style={{ color: "#9CA3AF", fontSize: 11, fontVariant: ["tabular-nums"] }}>
        {chunks.length > 0 ? ` + "`Part ${chunkIdx + 1}/${chunks.length}`" + ` : "Ready"}
      </Text>
      <Pressable onPress={cycleRate} style={{ paddingHorizontal: 10, paddingVertical: 6, borderRadius: 999, backgroundColor: "rgba(255,255,255,0.1)" }}>
        <Text style={{ color: "#F1F2F6", fontWeight: "600", fontSize: 11, fontVariant: ["tabular-nums"] }}>{rate}x</Text>
      </Pressable>
    </View>
  );
}
`
}

// buildHapticsUtilTS emits src/core/utils/haptics.ts.
// Imports expo-haptics ONLY when EnableHaptics is true so zero unused packages are ever bundled.
func buildHapticsUtilTS(enabled bool) string {
	if !enabled {
		return `// Haptics disabled — zero expo-haptics dependency bundled.
export function triggerImpact(): void {}
export function triggerSuccess(): void {}
`
	}
	return `// Tactile Haptics helper powered by expo-haptics (emitted when EnableHaptics=true).
import { Platform } from "react-native";
import * as Haptics from "expo-haptics";

export function triggerImpact(): void {
  if (Platform.OS === "web") return;
  void Haptics.impactAsync(Haptics.ImpactFeedbackStyle.Light).catch(() => {});
}

export function triggerSuccess(): void {
  if (Platform.OS === "web") return;
  void Haptics.notificationAsync(Haptics.NotificationFeedbackType.Success).catch(() => {});
}
`
}

// buildShareUtilTS emits src/core/utils/share.ts.
// Imports expo-sharing ONLY when EnableSharing is true; falls back to RN Share safely.
func buildShareUtilTS(enabled bool) string {
	if !enabled {
		return `// Standard React Native Share helper (zero expo-sharing dependency bundled).
import { Share } from "react-native";

export async function shareContent(opts: { title?: string; message: string; url?: string }): Promise<void> {
  try {
    const fullMsg = opts.url ? opts.message + "\n" + opts.url : opts.message;
    await Share.share({ title: opts.title, message: fullMsg, url: opts.url });
  } catch {
    // Ignore user share dismiss
  }
}
`
	}
	return `// Native Share helper using expo-sharing availability check + React Native Share sheet (emitted when EnableSharing=true).
import { Share } from "react-native";
import * as Sharing from "expo-sharing";

export async function shareContent(opts: { title?: string; message: string; url?: string; fileUri?: string }): Promise<void> {
  try {
    if (opts.fileUri && (await Sharing.isAvailableAsync())) {
      await Sharing.shareAsync(opts.fileUri, { dialogTitle: opts.title || "Share" });
      return;
    }
    const fullMsg = opts.url ? opts.message + "\n" + opts.url : opts.message;
    await Share.share({ title: opts.title, message: fullMsg, url: opts.url });
  } catch {
    // Ignore user share dismiss
  }
}
`
}

// buildAudioEpisodeBarTSX emits src/core/components/AudioEpisodeBar.tsx.
// Emitted ONLY when EnableAudio is true. Uses modern Expo SDK 58 expo-audio (never deprecated expo-av).
func buildAudioEpisodeBarTSX() string {
	return `// SleekLocal Press2App — Modern Expo SDK 58 Audio Episode Player Bar (expo-audio)
import React from "react";
import { Pressable, Text, View } from "react-native";
import { useAudioPlayer, useAudioPlayerStatus } from "expo-audio";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function extractAudioUrlFromHtml(html: string): string {
  const m = (html || "").match(/https?:\/\/[^\s"'<>]+\.(?:mp3|m4a|aac|wav|ogg)(?:\?[^\s"'<>]*)?/i);
  return m && m[0] ? m[0] : "";
}

function formatClock(sec: number): string {
  const s = Math.max(0, Math.floor(sec || 0));
  const m = Math.floor(s / 60);
  const rem = s % 60;
  return m + ":" + (rem < 10 ? "0" : "") + rem;
}

export function AudioEpisodeBar({ title, audioUrl }: { title: string; audioUrl: string }) {
  const tokens = useThemeTokens();
  const player = useAudioPlayer(audioUrl ? { uri: audioUrl } : null);
  const status = useAudioPlayerStatus(player);

  if (!audioUrl) return null;

  const isPlaying = Boolean(status.playing);
  const current = typeof status.currentTime === "number" ? status.currentTime : 0;
  const duration = typeof status.duration === "number" ? status.duration : 0;

  const togglePlay = () => {
    if (isPlaying) {
      player.pause();
    } else {
      player.play();
    }
  };

  return (
    <View
      style={{
        flexDirection: "row",
        alignItems: "center",
        justifyContent: "space-between",
        gap: 10,
        padding: 12,
        borderRadius: 14,
        borderCurve: "continuous",
        backgroundColor: tokens.isDark ? "#1C2029" : "#0F172A",
      }}
    >
      <Pressable
        onPress={togglePlay}
        style={{ backgroundColor: tokens.accent, paddingHorizontal: 14, paddingVertical: 8, borderRadius: 999 }}
      >
        <Text style={{ color: "#FFFFFF", fontSize: 12, fontWeight: "700" }}>
          {isPlaying ? "Pause" : "Play Audio"}
        </Text>
      </Pressable>
      <View style={{ flex: 1 }}>
        <Text style={{ color: "#F8FAFC", fontSize: 12.5, fontWeight: "700" }} numberOfLines={1}>
          {title}
        </Text>
        <Text style={{ color: "#94A3B8", fontSize: 11, fontVariant: ["tabular-nums"] }}>
          {formatClock(current)}{duration > 0 ? " / " + formatClock(duration) : ""}
        </Text>
      </View>
    </View>
  );
}
`
}

// buildBiometricLockGateTSX emits src/core/components/BiometricLockGate.tsx (ONLY when EnableBiometric=true).
func buildBiometricLockGateTSX() string {
	return `// SleekLocal Press2App — Biometric Lock Gate (expo-local-authentication)
import React, { useCallback, useEffect, useState } from "react";
import { ActivityIndicator, Platform, Pressable, Text, View } from "react-native";
import * as LocalAuthentication from "expo-local-authentication";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export function BiometricLockGate({ children }: { children: React.ReactNode }) {
  const tokens = useThemeTokens();
  const [checking, setChecking] = useState(Platform.OS !== "web");
  const [unlocked, setUnlocked] = useState(Platform.OS === "web");
  const [statusMsg, setStatusMsg] = useState("");

  const promptUnlock = useCallback(async () => {
    if (Platform.OS === "web") {
      setUnlocked(true);
      setChecking(false);
      return;
    }
    setChecking(true);
    setStatusMsg("");
    try {
      const hasHardware = await LocalAuthentication.hasHardwareAsync();
      const isEnrolled = await LocalAuthentication.isEnrolledAsync();
      if (!hasHardware || !isEnrolled) {
        setUnlocked(true);
        return;
      }
      const res = await LocalAuthentication.authenticateAsync({
        promptMessage: "Unlock your account",
        fallbackLabel: "Use Device Passcode",
        cancelLabel: "Cancel",
      });
      if (res.success) {
        setUnlocked(true);
      } else {
        setStatusMsg("Authentication was cancelled. Tap below to try again.");
      }
    } catch {
      setUnlocked(true);
    } finally {
      setChecking(false);
    }
  }, []);

  useEffect(() => {
    void promptUnlock();
  }, [promptUnlock]);

  if (unlocked) {
    return <>{children}</>;
  }

  return (
    <View style={{ flex: 1, backgroundColor: tokens.bg, justifyContent: "center", alignItems: "center", padding: 24, gap: 14 }}>
      <Text style={{ fontSize: 20, fontWeight: "800", color: tokens.text }}>App Locked</Text>
      <Text style={{ fontSize: 13.5, color: tokens.muted, textAlign: "center", maxWidth: 320 }}>
        Verify with Face ID, Fingerprint, or your device passcode to continue.
      </Text>
      {checking ? (
        <ActivityIndicator size="large" color={tokens.accent} />
): (
        <Pressable
          onPress={() => void promptUnlock()}
          style={{ backgroundColor: tokens.accent, paddingHorizontal: 22, paddingVertical: 13, borderRadius: 12, borderCurve: "continuous" }}
        >
          <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14.5 }}>Unlock Now</Text>
        </Pressable>
)}
      {statusMsg !== "" && <Text style={{ fontSize: 12.5, color: tokens.muted, textAlign: "center" }}>{statusMsg}</Text>}
    </View>
);
}
`
}

// buildBarcodeScannerModalTSX emits src/core/components/BarcodeScannerModal.tsx (ONLY when EnableBarcode=true).
// Gates OS camera permission behind PermissionDisclosureModal (Google Play Prominent Disclosure).
func buildBarcodeScannerModalTSX() string {
	return `// SleekLocal Press2App — Live Camera SKU / Barcode Scanner Modal (expo-camera SDK 58)
import React, { useEffect, useRef, useState } from "react";
import { Modal, Pressable, Text, View } from "react-native";
import { BarcodeScanningResult, CameraView, useCameraPermissions } from "expo-camera";
import { PermissionDisclosureModal } from "../compliance/PermissionDisclosureModal";
import { useThemeTokens } from "../../hooks/useThemeTokens";

export interface BarcodeScannerModalProps {
  visible: boolean;
  accentHex: string;
  onClose: () => void;
  onScanned: (code: string) => void;
}

export function BarcodeScannerModal({ visible, accentHex, onClose, onScanned }: BarcodeScannerModalProps) {
  const tokens = useThemeTokens();
  const [permission, requestPermission] = useCameraPermissions();
  const [showDisclosure, setShowDisclosure] = useState(false);
  const handledRef = useRef(false);

  useEffect(() => {
    if (visible) {
      handledRef.current = false;
    } else {
      setShowDisclosure(false);
    }
  }, [visible]);

  const handleBarcode = (result: BarcodeScanningResult) => {
    if (handledRef.current) return;
    const data = (result.data || "").trim();
    if (!data) return;
    handledRef.current = true;
    onScanned(data);
  };

  return (
    <Modal visible={visible} animationType="slide" onRequestClose={onClose}>
      <View style={{ flex: 1, backgroundColor: "#08090C" }}>
        <View style={{ paddingTop: 52, paddingHorizontal: 18, paddingBottom: 14, flexDirection: "row", justifyContent: "space-between", alignItems: "center" }}>
          <Text style={{ color: "#FFFFFF", fontSize: 17, fontWeight: "800" }}>Scan Product Barcode</Text>
          <Pressable onPress={onClose} style={{ paddingHorizontal: 12, paddingVertical: 6, borderRadius: 999, backgroundColor: "rgba(255,255,255,0.14)" }}>
            <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 12.5 }}>Close</Text>
          </Pressable>
        </View>

        {!permission || !permission.granted ? (
          <View style={{ flex: 1, justifyContent: "center", alignItems: "center", padding: 24, gap: 14 }}>
            <Text style={{ color: "#FFFFFF", fontSize: 17, fontWeight: "700", textAlign: "center" }}>
              Camera Access Needed
            </Text>
            <Text style={{ color: "#9CA3AF", fontSize: 13.5, textAlign: "center", maxWidth: 320 }}>
              Allow camera access to scan product barcodes and look up matching WooCommerce SKUs instantly.
            </Text>
            <Pressable
              onPress={() => setShowDisclosure(true)}
              style={{ backgroundColor: accentHex || tokens.accent, paddingHorizontal: 20, paddingVertical: 12, borderRadius: 12 }}
            >
              <Text style={{ color: "#FFFFFF", fontWeight: "700", fontSize: 14 }}>Allow Camera</Text>
            </Pressable>
          </View>
): (
          <View style={{ flex: 1, overflow: "hidden" }}>
            <CameraView
              style={{ flex: 1 }}
              facing="back"
              barcodeScannerSettings={{
                barcodeTypes: ["ean13", "ean8", "upc_a", "upc_e", "code128", "code39", "qr"],
              }}
              onBarcodeScanned={handleBarcode}
            />
            <View style={{ position: "absolute", bottom: 36, left: 24, right: 24, alignItems: "center" }}>
              <View style={{ backgroundColor: "rgba(8,9,12,0.78)", paddingHorizontal: 16, paddingVertical: 10, borderRadius: 999 }}>
                <Text style={{ color: "#FFFFFF", fontSize: 13, fontWeight: "600" }}>
                  Point camera at any product barcode or SKU
                </Text>
              </View>
            </View>
          </View>
)}

        <PermissionDisclosureModal
          visible={showDisclosure}
          kind="camera"
          accentHex={accentHex || tokens.accent}
          onDecline={() => setShowDisclosure(false)}
          onAccept={() => {
            setShowDisclosure(false);
            void requestPermission();
          }}
        />
      </View>
    </Modal>
);
}
`
}
