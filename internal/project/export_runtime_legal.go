package project

import "fmt"

// buildAttGuardTS emits src/core/compliance/attGuard.ts.
// When attEnabled is false (default or Family/Kids), zero expo-tracking-transparency code or imports are emitted.
func buildAttGuardTS(attEnabled bool) string {
	if !attEnabled {
		return `// iOS App Tracking Transparency (ATT) is OFF — zero tracking SDKs bundled.
export type ATTAuthorizationStatus = "unavailable" | "denied" | "restricted" | "undetermined" | "granted";

export async function getTrackingStatus(): Promise<ATTAuthorizationStatus> {
  return "unavailable";
}

export async function requestTrackingIfAllowed(_userConsented: boolean): Promise<ATTAuthorizationStatus> {
  return "unavailable";
}
`
	}
	return `// iOS App Tracking Transparency (ATT) Guard (emitted ONLY when Cross-App Tracking is enabled & Audience != Family/Kids).
import { Platform } from "react-native";
import * as TrackingTransparency from "expo-tracking-transparency";

export type ATTAuthorizationStatus = "unavailable" | "denied" | "restricted" | "undetermined" | "granted";

export async function getTrackingStatus(): Promise<ATTAuthorizationStatus> {
  if (Platform.OS !== "ios") return "unavailable";
  try {
    const res = await TrackingTransparency.getTrackingPermissionsAsync();
    const raw = String(res.status || "");
    if (raw === "granted") return "granted";
    if (raw === "restricted") return "restricted";
    if (raw === "denied") return "denied";
    return "undetermined";
  } catch {
    return "unavailable";
  }
}

// Strictly gates iOS ATT prompt behind explicit user consent and never re-prompts after denied/restricted.
export async function requestTrackingIfAllowed(userConsented: boolean): Promise<ATTAuthorizationStatus> {
  if (Platform.OS !== "ios" || !userConsented) {
    return "denied";
  }
  try {
    const current = await TrackingTransparency.getTrackingPermissionsAsync();
    const curRaw = String(current.status || "");
    if (curRaw === "granted") return "granted";
    if (curRaw === "denied") return "denied";
    if (curRaw === "restricted") return "restricted";
    const res = await TrackingTransparency.requestTrackingPermissionsAsync();
    const nextRaw = String(res.status || "");
    if (nextRaw === "granted") return "granted";
    if (nextRaw === "restricted") return "restricted";
    return "denied";
  } catch {
    return "unavailable";
  }
}
`
}

// buildComplianceContextTSX emits src/core/compliance/ComplianceContext.tsx:
// Persists GDPR/ePrivacy consent, US CCPA/CPRA Do-Not-Sell + Sec-GPC, COPPA/18+ Age Gate, and iOS ATT state.
func buildComplianceContextTSX() string {
	return `// SleekLocal Press2App — Runtime Privacy & Global Compliance Controller
// Enforces GDPR/UK GDPR/ePrivacy consent gating, US CCPA/CPRA + Sec-GPC, India DPDP, COPPA/Age Gate & iOS ATT.
import React, { createContext, useCallback, useContext, useEffect, useState } from "react";
import AsyncStorage from "@react-native-async-storage/async-storage";
import schema from "../../config/app-schema.json";
import { ATTAuthorizationStatus, getTrackingStatus, requestTrackingIfAllowed } from "./attGuard";

export const PRIVACY_CONSENT_STORAGE_KEY = "sleek_privacy_consent_v1";
export const AGE_VERIFIED_STORAGE_KEY = "sleek_age_verified_v1";
export const CONSENT_POLICY_VERSION = "2026.1";

export interface ConsentPreferences {
  version: string;
  decidedAt: string;
  essential: true;
  analytics: boolean;
  marketing: boolean;
  push: boolean;
  ccpaDoNotSell: boolean;
}

interface ComplianceSchemaConfig {
  enable_gdpr_consent?: boolean;
  enable_ccpa_opt_out?: boolean;
  enable_dpdp_notice?: boolean;
  enable_cross_app_tracking?: boolean;
  audience_age_rating?: "general_13" | "restricted_18" | "family_kids" | string;
}

export interface ComplianceContextValue {
  hydrated: boolean;
  gdprEnabled: boolean;
  ccpaEnabled: boolean;
  dpdpEnabled: boolean;
  attEnabled: boolean;
  audienceRating: "general_13" | "restricted_18" | "family_kids";
  consent: ConsentPreferences;
  consentDecided: boolean;
  consentModalOpen: boolean;
  consentManualOpen: boolean;
  openConsentPreferences: () => void;
  closeConsentPreferences: () => void;
  acceptEssentialOnly: () => Promise<void>;
  acceptAllConsent: () => Promise<void>;
  saveConsentPreferences: (partial: Partial<Omit<ConsentPreferences, "essential" | "version" | "decidedAt">>) => Promise<void>;
  setCcpaDoNotSell: (optOut: boolean) => Promise<void>;
  canUseNonEssentialSDKs: boolean;
  canRegisterPush: boolean;
  canUseMarketingCookies: boolean;
  shouldSendGPC: boolean;
  attStatus: ATTAuthorizationStatus;
  ageGateRequired: boolean;
  ageVerified: boolean;
  confirmAgeVerified: () => Promise<void>;
}

const DEFAULT_CONSENT: ConsentPreferences = {
  version: CONSENT_POLICY_VERSION,
  decidedAt: "",
  essential: true,
  analytics: false,
  marketing: false,
  push: false,
  ccpaDoNotSell: false,
};

function readComplianceSchema(): ComplianceSchemaConfig {
  return ((schema as { compliance?: ComplianceSchemaConfig }).compliance || {}) as ComplianceSchemaConfig;
}

const ComplianceContext = createContext<ComplianceContextValue | null>(null);

export function ComplianceProvider({ children }: { children: React.ReactNode }) {
  const cfg = readComplianceSchema();
  const audienceRaw = (cfg.audience_age_rating || "general_13").toLowerCase();
  const audienceRating: "general_13" | "restricted_18" | "family_kids" =
    audienceRaw === "restricted_18"
      ? "restricted_18"
      : audienceRaw === "family_kids"
        ? "family_kids"
        : "general_13";

  const gdprEnabled = Boolean(cfg.enable_gdpr_consent);
  const ccpaEnabled = Boolean(cfg.enable_ccpa_opt_out);
  const dpdpEnabled = Boolean(cfg.enable_dpdp_notice);
  // COPPA Family/Kids strictly blocks cross-app tracking even if toggled.
  const attEnabled = Boolean(cfg.enable_cross_app_tracking) && audienceRating !== "family_kids";
  const ageGateRequired = audienceRating === "restricted_18";

  const [hydrated, setHydrated] = useState(false);
  const [consent, setConsent] = useState<ConsentPreferences>(DEFAULT_CONSENT);
  const [consentDecided, setConsentDecided] = useState(!gdprEnabled);
  const [consentModalOpen, setConsentModalOpen] = useState(false);
  const [consentManualOpen, setConsentManualOpen] = useState(false);
  const [attStatus, setAttStatus] = useState<ATTAuthorizationStatus>("unavailable");
  const [ageVerified, setAgeVerified] = useState(!ageGateRequired);

  useEffect(() => {
    let active = true;
    const hydrate = async () => {
      let ccpaOptedOut = false;
      try {
        const [rawConsent, rawAge] = await Promise.all([
          AsyncStorage.getItem(PRIVACY_CONSENT_STORAGE_KEY),
          AsyncStorage.getItem(AGE_VERIFIED_STORAGE_KEY),
        ]);
        if (!active) return;

        if (ageGateRequired) {
          setAgeVerified(rawAge === "verified_18");
        } else {
          setAgeVerified(true);
        }

        if (rawConsent) {
          const parsed = JSON.parse(rawConsent) as Partial<ConsentPreferences>;
          const loaded: ConsentPreferences = {
            version: parsed.version || CONSENT_POLICY_VERSION,
            decidedAt: parsed.decidedAt || new Date().toISOString(),
            essential: true,
            analytics: audienceRating === "family_kids" ? false : Boolean(parsed.analytics),
            marketing: audienceRating === "family_kids" ? false : Boolean(parsed.marketing),
            push: Boolean(parsed.push),
            ccpaDoNotSell: Boolean(parsed.ccpaDoNotSell),
          };
          ccpaOptedOut = loaded.ccpaDoNotSell;
          setConsent(loaded);
          const hasValidDecision = Boolean(parsed.decidedAt) && loaded.version === CONSENT_POLICY_VERSION;
          setConsentDecided(!gdprEnabled || hasValidDecision);
          if (gdprEnabled && !hasValidDecision) {
            setConsentModalOpen(true);
          }
        } else {
          setConsentDecided(!gdprEnabled);
          if (gdprEnabled) {
            setConsentModalOpen(true);
          }
        }

        if (attEnabled) {
          const curAtt = await getTrackingStatus();
          if (!active) return;
          setAttStatus(curAtt);
          if (!gdprEnabled && curAtt === "undetermined" && !ccpaOptedOut) {
            const nextAtt = await requestTrackingIfAllowed(true);
            if (active) setAttStatus(nextAtt);
          }
        }
      } catch {
        if (active) {
          setConsentDecided(!gdprEnabled);
          if (gdprEnabled) setConsentModalOpen(true);
        }
      } finally {
        if (active) setHydrated(true);
      }
    };
    void hydrate();
    return () => {
      active = false;
    };
  }, [ageGateRequired, attEnabled, audienceRating, gdprEnabled]);

  const persistConsent = useCallback(
    async (next: ConsentPreferences) => {
      const sanitized: ConsentPreferences = {
        ...next,
        essential: true,
        version: CONSENT_POLICY_VERSION,
        decidedAt: new Date().toISOString(),
        analytics: audienceRating === "family_kids" ? false : next.analytics,
        marketing: audienceRating === "family_kids" ? false : next.marketing,
      };
      setConsent(sanitized);
      setConsentDecided(true);
      setConsentModalOpen(false);
      setConsentManualOpen(false);
      try {
        await AsyncStorage.setItem(PRIVACY_CONSENT_STORAGE_KEY, JSON.stringify(sanitized));
      } catch {
        // Ignore storage write errors
      }
      if (attEnabled && sanitized.marketing && !sanitized.ccpaDoNotSell) {
        const st = await requestTrackingIfAllowed(true);
        setAttStatus(st);
      }
    },
    [attEnabled, audienceRating]
  );

  const acceptEssentialOnly = useCallback(async () => {
    await persistConsent({
      ...consent,
      analytics: false,
      marketing: false,
      push: false,
    });
  }, [consent, persistConsent]);

  const acceptAllConsent = useCallback(async () => {
    await persistConsent({
      ...consent,
      analytics: audienceRating !== "family_kids",
      marketing: audienceRating !== "family_kids" && !consent.ccpaDoNotSell,
      push: true,
    });
  }, [audienceRating, consent, persistConsent]);

  const saveConsentPreferences = useCallback(
    async (partial: Partial<Omit<ConsentPreferences, "essential" | "version" | "decidedAt">>) => {
      await persistConsent({
        ...consent,
        ...partial,
        essential: true,
      });
    },
    [consent, persistConsent]
  );

  const setCcpaDoNotSell = useCallback(
    async (optOut: boolean) => {
      await persistConsent({
        ...consent,
        ccpaDoNotSell: optOut,
        marketing: optOut ? false : consent.marketing,
      });
    },
    [consent, persistConsent]
  );

  const confirmAgeVerified = useCallback(async () => {
    setAgeVerified(true);
    try {
      await AsyncStorage.setItem(AGE_VERIFIED_STORAGE_KEY, "verified_18");
    } catch {
      // Ignore storage write errors
    }
  }, []);

  const canUseNonEssentialSDKs =
    audienceRating !== "family_kids" && (!gdprEnabled || (consentDecided && consent.analytics));
  const canRegisterPush = !gdprEnabled || (consentDecided && consent.push);
  const canUseMarketingCookies =
    audienceRating !== "family_kids" && !consent.ccpaDoNotSell && (!gdprEnabled || (consentDecided && consent.marketing));
  const shouldSendGPC = (ccpaEnabled && consent.ccpaDoNotSell) || (gdprEnabled && !canUseMarketingCookies);

  return (
    <ComplianceContext.Provider
      value={{
        hydrated,
        gdprEnabled,
        ccpaEnabled,
        dpdpEnabled,
        attEnabled,
        audienceRating,
        consent,
        consentDecided,
        consentModalOpen,
        consentManualOpen,
        openConsentPreferences: () => {
          setConsentManualOpen(true);
          setConsentModalOpen(true);
        },
        closeConsentPreferences: () => {
          setConsentManualOpen(false);
          if (consentDecided) setConsentModalOpen(false);
        },
        acceptEssentialOnly,
        acceptAllConsent,
        saveConsentPreferences,
        setCcpaDoNotSell,
        canUseNonEssentialSDKs,
        canRegisterPush,
        canUseMarketingCookies,
        shouldSendGPC,
        attStatus,
        ageGateRequired,
        ageVerified,
        confirmAgeVerified,
      }}
    >
      {children}
    </ComplianceContext.Provider>
  );
}

export function useCompliance(): ComplianceContextValue {
  const ctx = useContext(ComplianceContext);
  if (!ctx) {
    throw new Error("useCompliance must be used inside ComplianceProvider");
  }
  return ctx;
}
`
}

// buildConsentGateTSX emits src/core/compliance/ConsentGate.tsx:
// GDPR / UK GDPR / ePrivacy first-launch & re-openable consent sheet with equal-weight choices.
func buildConsentGateTSX() string {
	return `// SleekLocal Press2App — GDPR / UK GDPR / ePrivacy First-Launch Consent Gate
// Non-dark-pattern equal-weight choices (Essential Only / Accept All / Manage Preferences), re-openable from Profile.
import React, { useEffect, useMemo, useState } from "react";
import { Modal, Pressable, ScrollView, Switch, Text, View } from "react-native";
import { usePathname, useRouter } from "expo-router";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useCompliance } from "./ComplianceContext";

export function ConsentGate() {
  const router = useRouter();
  const pathname = usePathname() || "";
  const tokens = useThemeTokens();
  const {
    hydrated,
    gdprEnabled,
    consent,
    consentDecided,
    consentModalOpen,
    consentManualOpen,
    audienceRating,
    ageGateRequired,
    ageVerified,
    closeConsentPreferences,
    acceptEssentialOnly,
    acceptAllConsent,
    saveConsentPreferences,
  } = useCompliance();

  const [manageOpen, setManageOpen] = useState(false);
  const [analytics, setAnalytics] = useState(consent.analytics);
  const [marketing, setMarketing] = useState(consent.marketing);
  const [push, setPush] = useState(consent.push);

  useEffect(() => {
    setAnalytics(consent.analytics);
    setMarketing(consent.marketing);
    setPush(consent.push);
  }, [consent, consentModalOpen]);

  // Sequence strictly after 18+ Age Gate (prevents dual-Modal freeze on iOS),
  // and pause auto-display while user is actively reading /legal/* before consenting (unless opened manually).
  if (
    !hydrated ||
    !gdprEnabled ||
    !consentModalOpen ||
    (ageGateRequired && !ageVerified) ||
    (!consentManualOpen && pathname.startsWith("/legal"))
  ) {
    return null;
  }

  const borderCol = tokens.isDark ? "rgba(255,255,255,0.14)" : "rgba(15,23,42,0.14)";
  const isFamilyKids = audienceRating === "family_kids";

  return (
    <Modal
      visible={consentModalOpen}
      transparent
      animationType="fade"
      onRequestClose={() => {
        if (consentDecided) closeConsentPreferences();
      }}
    >
      <View style={{ flex: 1, backgroundColor: "rgba(9,12,18,0.68)", justifyContent: "flex-end", padding: 14 }}>
        <View
          accessibilityViewIsModal
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius + 8,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            maxHeight: "88%",
            overflow: "hidden",
          }}
        >
          <ScrollView contentContainerStyle={{ padding: 20, gap: 14 }}>
            <View style={{ gap: 6 }}>
              <Text
                allowFontScaling
                style={{ fontSize: 11, fontWeight: "700", letterSpacing: 0.7, textTransform: "uppercase", color: tokens.accent }}
              >
                Privacy &amp; Cookie Consent
              </Text>
              <Text
                allowFontScaling
                style={{ fontSize: 19, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}
              >
                Your Privacy Choices in {schema.name}
              </Text>
              <Text allowFontScaling style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
                Essential storage keeps your cart, login session, and offline cache working. Optional analytics, marketing cookies, and push notifications stay off until you choose to enable them.
              </Text>
            </View>

            {manageOpen && (
              <View
                style={{
                  borderWidth: 1,
                  borderColor: borderCol,
                  borderRadius: tokens.radius,
                  padding: 12,
                  gap: 12,
                  backgroundColor: tokens.bg,
                }}
              >
                <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10, minHeight: 44 }}>
                  <View style={{ flex: 1 }}>
                    <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>Essential Only</Text>
                    <Text allowFontScaling style={{ fontSize: 12, color: tokens.muted }}>
                      Required for sign-in, shopping cart, and security. Always active.
                    </Text>
                  </View>
                  <Text allowFontScaling style={{ fontSize: 11.5, fontWeight: "700", color: tokens.accent }}>Always On</Text>
                </View>

                {!isFamilyKids && (
                  <>
                    <View style={{ height: 1, backgroundColor: borderCol }} />
                    <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10, minHeight: 44 }}>
                      <View style={{ flex: 1 }}>
                        <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>Analytics &amp; Performance</Text>
                        <Text allowFontScaling style={{ fontSize: 12, color: tokens.muted }}>
                          Helps improve stability and page speed without selling personal data.
                        </Text>
                      </View>
                      <Switch
                        accessibilityLabel="Allow analytics and performance measurement"
                        value={analytics}
                        onValueChange={setAnalytics}
                        trackColor={{ false: "rgba(148,163,184,0.4)", true: tokens.accent }}
                        thumbColor="#FFFFFF"
                      />
                    </View>

                    <View style={{ height: 1, backgroundColor: borderCol }} />
                    <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10, minHeight: 44 }}>
                      <View style={{ flex: 1 }}>
                        <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>WebView Marketing Cookies</Text>
                        <Text allowFontScaling style={{ fontSize: 12, color: tokens.muted }}>
                          Allows third-party cookies inside embedded web checkout pages.
                        </Text>
                      </View>
                      <Switch
                        accessibilityLabel="Allow third-party marketing cookies in web views"
                        value={marketing}
                        onValueChange={setMarketing}
                        trackColor={{ false: "rgba(148,163,184,0.4)", true: tokens.accent }}
                        thumbColor="#FFFFFF"
                      />
                    </View>
                  </>
                )}

                <View style={{ height: 1, backgroundColor: borderCol }} />
                <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10, minHeight: 44 }}>
                  <View style={{ flex: 1 }}>
                    <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>Push Notifications</Text>
                    <Text allowFontScaling style={{ fontSize: 12, color: tokens.muted }}>
                      Receive order status updates and optional release alerts.
                    </Text>
                  </View>
                  <Switch
                    accessibilityLabel="Allow push notification registration"
                    value={push}
                    onValueChange={setPush}
                    trackColor={{ false: "rgba(148,163,184,0.4)", true: tokens.accent }}
                    thumbColor="#FFFFFF"
                  />
                </View>
              </View>
            )}

            {/* Equal-weight GDPR non-dark-pattern buttons (>= 44pt tap targets) */}
            <View style={{ flexDirection: "row", gap: 10 }}>
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Accept essential cookies only"
                onPress={() => void acceptEssentialOnly()}
                style={{
                  flex: 1,
                  minHeight: 46,
                  paddingHorizontal: 12,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  borderWidth: 1.5,
                  borderColor: tokens.accent,
                  backgroundColor: tokens.card,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text, textAlign: "center" }}>
                  Essential Only
                </Text>
              </Pressable>

              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Accept all privacy preferences"
                onPress={() => void acceptAllConsent()}
                style={{
                  flex: 1,
                  minHeight: 46,
                  paddingHorizontal: 12,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  borderWidth: 1.5,
                  borderColor: tokens.accent,
                  backgroundColor: tokens.accent,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.accentInk, textAlign: "center" }}>
                  Accept All
                </Text>
              </Pressable>
            </View>

            {manageOpen ? (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Save custom privacy preferences"
                onPress={() =>
                  void saveConsentPreferences({
                    analytics: isFamilyKids ? false : analytics,
                    marketing: isFamilyKids ? false : marketing,
                    push,
                  })
                }
                style={{
                  minHeight: 46,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  borderWidth: 1,
                  borderColor: borderCol,
                  backgroundColor: tokens.bg,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>
                  Save My Preferences
                </Text>
              </Pressable>
            ) : (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Manage privacy preferences"
                onPress={() => setManageOpen(true)}
                style={{
                  minHeight: 44,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  borderWidth: 1,
                  borderColor: borderCol,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>
                  Manage Preferences
                </Text>
              </Pressable>
            )}

            <View style={{ flexDirection: "row", justifyContent: "space-between", alignItems: "center", gap: 10 }}>
              <Pressable
                accessibilityRole="link"
                accessibilityLabel="Read Privacy Policy"
                onPress={() => {
                  if (consentDecided) closeConsentPreferences();
                  router.push("/legal/privacy" as never);
                }}
                style={{ minHeight: 44, justifyContent: "center" }}
              >
                <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "600", color: tokens.accent }}>
                  Read Privacy Policy
                </Text>
              </Pressable>
              {consentDecided && (
                <Pressable
                  accessibilityRole="button"
                  accessibilityLabel="Close privacy preferences"
                  onPress={closeConsentPreferences}
                  style={{ minHeight: 44, justifyContent: "center", paddingHorizontal: 8 }}
                >
                  <Text allowFontScaling style={{ fontSize: 12.5, fontWeight: "600", color: tokens.muted }}>
                    Close
                  </Text>
                </Pressable>
              )}
            </View>
          </ScrollView>
        </View>
      </View>
    </Modal>
  );
}
`
}

// buildAgeGateModalTSX emits src/core/compliance/AgeGateModal.tsx for 18+ Restricted apps.
func buildAgeGateModalTSX() string {
	return `// SleekLocal Press2App — Native 18+ Age Verification Gate (COPPA / Restricted Audience)
import React, { useState } from "react";
import { Modal, Pressable, StyleSheet, Text, View } from "react-native";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useCompliance } from "./ComplianceContext";

export function AgeGateModal() {
  const tokens = useThemeTokens();
  const { hydrated, ageGateRequired, ageVerified, confirmAgeVerified } = useCompliance();
  const [denied, setDenied] = useState(false);

  if (!ageGateRequired || ageVerified) {
    return null;
  }

  // Prevent pre-hydration 18+ content flash while AsyncStorage loads prior verification.
  if (!hydrated) {
    return (
      <View
        style={[
          StyleSheet.absoluteFill,
          { zIndex: 9998, elevation: 18, backgroundColor: tokens.bg },
        ]}
      />
    );
  }

  const borderCol = tokens.isDark ? "rgba(255,255,255,0.14)" : "rgba(15,23,42,0.14)";

  return (
    <Modal visible transparent animationType="fade" onRequestClose={() => {}}>
      <View style={{ flex: 1, backgroundColor: "rgba(9,12,18,0.84)", justifyContent: "center", padding: 24 }}>
        <View
          accessibilityViewIsModal
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius + 8,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 24,
            gap: 14,
          }}
        >
          <Text allowFontScaling style={{ fontSize: 11, fontWeight: "800", letterSpacing: 0.7, textTransform: "uppercase", color: tokens.accent }}>
            Age Verification (18+)
          </Text>
          <Text allowFontScaling style={{ fontSize: 20, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
            Confirm You Are 18 or Older
          </Text>
          <Text allowFontScaling style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 20 }}>
            {schema.name} contains age-restricted products or content intended solely for adults aged 18 and above.
          </Text>
          {denied ? (
            <View style={{ gap: 10 }}>
              <View
                accessibilityRole="alert"
                style={{
                  padding: 12,
                  borderRadius: tokens.radius,
                  backgroundColor: tokens.isDark ? "rgba(248,113,113,0.12)" : "rgba(220,38,38,0.1)",
                  borderWidth: 1,
                  borderColor: tokens.isDark ? "rgba(248,113,113,0.35)" : "rgba(220,38,38,0.3)",
                }}
              >
                <Text allowFontScaling style={{ fontSize: 13, color: tokens.errorText, fontWeight: "600", lineHeight: 19 }}>
                  Access restricted. You must be at least 18 years old to enter this application.
                </Text>
              </View>
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Change age selection"
                onPress={() => setDenied(false)}
                style={{
                  minHeight: 44,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  borderWidth: 1,
                  borderColor: borderCol,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Text allowFontScaling style={{ color: tokens.text, fontSize: 13.5, fontWeight: "600" }}>
                  Change Selection
                </Text>
              </Pressable>
            </View>
          ) : (
            <View style={{ gap: 10, marginTop: 4 }}>
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Confirm I am 18 years or older"
                onPress={() => void confirmAgeVerified()}
                style={{
                  minHeight: 46,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  backgroundColor: tokens.accent,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Text allowFontScaling style={{ color: tokens.accentInk, fontSize: 14, fontWeight: "700" }}>
                  I am 18 or older — Enter
                </Text>
              </Pressable>
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="I am under 18 years old"
                onPress={() => setDenied(true)}
                style={{
                  minHeight: 46,
                  borderRadius: tokens.radius,
                  borderCurve: "continuous",
                  borderWidth: 1,
                  borderColor: borderCol,
                  alignItems: "center",
                  justifyContent: "center",
                }}
              >
                <Text allowFontScaling style={{ color: tokens.text, fontSize: 14, fontWeight: "600" }}>
                  I am under 18
                </Text>
              </Pressable>
            </View>
          )}
        </View>
      </View>
    </Modal>
  );
}
`
}

// buildLegalDocumentScreenTSX emits src/core/compliance/LegalDocumentScreen.tsx:
// Supports Mode A (Live WordPress Sync via wp/v2/pages rendered cleanly natively via GutenbergRenderer)
// OR Mode B (Built-in Editable Native Starter Drafts).
func buildLegalDocumentScreenTSX() string {
	return `// SleekLocal Press2App — Native Legal Document Screen (Live WordPress Sync OR Editable Native Draft)
import React, { useEffect, useMemo, useState } from "react";
import { ActivityIndicator, Linking, Pressable, ScrollView, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import * as WebBrowser from "expo-web-browser";
import { useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { fetchWordPressPageBySlug, isOfflineSource } from "../api/storeApi";
import { GutenbergRenderer } from "../components/GutenbergRenderer";
import { parseHtmlToGutenbergNodes } from "../utils/gutenbergParser";
import { useCompliance } from "./ComplianceContext";

export type LegalPolicyKey = "privacy" | "terms" | "refunds" | "shipping" | "accessibility" | "imprint";

interface LegalPolicySchemaItem {
  enabled?: boolean;
  mode?: "wp_sync" | "native_draft" | string;
  title?: string;
  wp_slug?: string;
  wp_page_id?: number;
  public_url?: string;
  body?: string;
}

interface LegalSchemaConfig {
  company_name?: string;
  contact_email?: string;
  grievance_officer_name?: string;
  grievance_officer_email?: string;
  privacy?: LegalPolicySchemaItem;
  terms?: LegalPolicySchemaItem;
  refunds?: LegalPolicySchemaItem;
  shipping?: LegalPolicySchemaItem;
  accessibility?: LegalPolicySchemaItem;
  imprint?: LegalPolicySchemaItem;
}

export function LegalDocumentScreen({ policyKey }: { policyKey: LegalPolicyKey }) {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { gdprEnabled, openConsentPreferences } = useCompliance();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.11)" : "rgba(15,23,42,0.1)";

  const legalCfg = ((schema.system_screens as { legal?: LegalSchemaConfig } | undefined)?.legal || {}) as LegalSchemaConfig;
  const policy = (legalCfg[policyKey] || {}) as LegalPolicySchemaItem;

  const isWpSync = policy.mode === "wp_sync" && !isOfflineSource();
  const [loading, setLoading] = useState(isWpSync);
  const [liveHtml, setLiveHtml] = useState("");
  const [liveTitle, setLiveTitle] = useState("");
  const [liveLink, setLiveLink] = useState(policy.public_url || "");
  const [syncFallback, setSyncFallback] = useState(false);

  useEffect(() => {
    let active = true;
    if (!isWpSync) {
      setLoading(false);
      return;
    }
    setLoading(true);
    setSyncFallback(false);
    void fetchWordPressPageBySlug(policy.wp_slug || policyKey, policy.wp_page_id)
      .then((pg) => {
        if (!active) return;
        if (pg && pg.content?.rendered) {
          setLiveTitle(pg.title?.rendered || policy.title || "");
          setLiveHtml(pg.content.rendered);
          if (pg.link) setLiveLink(pg.link);
        } else {
          setSyncFallback(true);
        }
      })
      .catch(() => {
        if (active) setSyncFallback(true);
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [isWpSync, policy.title, policy.wp_page_id, policy.wp_slug, policyKey]);

  const title = liveTitle || policy.title || "Legal Policy";
  const liveNodes = useMemo(() => (liveHtml ? parseHtmlToGutenbergNodes(liveHtml) : []), [liveHtml]);
  const paragraphs = (policy.body || "")
    .split(/\n{2,}/)
    .map((p) => p.trim())
    .filter(Boolean);
  const publicUrl = (liveLink || policy.public_url || "").trim();
  const hasGrievanceOfficer = Boolean(legalCfg.grievance_officer_name || legalCfg.grievance_officer_email);

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }} edges={["bottom"]}>
      <ScrollView contentContainerStyle={{ padding: 18, gap: 14 }}>
        <View style={{ gap: 6 }}>
          <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
            <Text
              allowFontScaling
              style={{ fontSize: 11, fontWeight: "700", letterSpacing: 0.6, textTransform: "uppercase", color: tokens.accent }}
            >
              {isWpSync && !syncFallback ? "Synced from WordPress" : "Native Legal Document"}
            </Text>
            {publicUrl.startsWith("https://") && (
              <Pressable
                accessibilityRole="link"
                accessibilityLabel="Open public web version"
                onPress={() => void WebBrowser.openBrowserAsync(publicUrl).catch(() => {})}
                style={{ minHeight: 44, paddingHorizontal: 8, justifyContent: "center" }}
              >
                <Text allowFontScaling style={{ fontSize: 12, fontWeight: "600", color: tokens.accent }}>
                  Web Version
                </Text>
              </Pressable>
            )}
          </View>
          <Text
            allowFontScaling
            style={{ fontSize: 22, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}
          >
            {title}
          </Text>
          {legalCfg.company_name ? (
            <Text allowFontScaling style={{ fontSize: 12.5, color: tokens.muted }}>
              {legalCfg.company_name}
              {legalCfg.contact_email ? " · " + legalCfg.contact_email : ""}
            </Text>
          ) : null}
        </View>

        <View
          style={{
            backgroundColor: tokens.card,
            borderRadius: tokens.radius + 2,
            borderCurve: "continuous",
            borderWidth: 1,
            borderColor: borderCol,
            padding: 16,
            gap: 10,
          }}
        >
          {loading ? (
            <View style={{ paddingVertical: 24, alignItems: "center", gap: 10 }}>
              <ActivityIndicator size="small" color={tokens.accent} />
              <Text allowFontScaling style={{ fontSize: 12.5, color: tokens.muted }}>
                Loading latest policy from WordPress...
              </Text>
            </View>
          ) : liveNodes.length > 0 ? (
            <GutenbergRenderer nodes={liveNodes} accentHex={tokens.accent} dark={tokens.isDark} />
          ) : paragraphs.length > 0 ? (
            paragraphs.map((para, idx) => {
              const lines = para.split("\n");
              const isHeading = lines.length > 1 && lines[0].length < 72;
              return (
                <View key={idx} style={{ gap: 4 }}>
                  {isHeading ? (
                    <>
                      <Text allowFontScaling style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text }}>
                        {lines[0]}
                      </Text>
                      <Text allowFontScaling style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 21 }}>
                        {lines.slice(1).join("\n")}
                      </Text>
                    </>
                  ) : (
                    <Text allowFontScaling style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 21 }}>
                      {para}
                    </Text>
                  )}
                </View>
              );
            })
          ) : (
            <Text allowFontScaling style={{ fontSize: 13.5, color: tokens.muted, lineHeight: 21 }}>
              {syncFallback
                ? "Could not load the latest policy from your WordPress site right now. Please check your connection or use Web Version above."
                : "Policy details will appear here once published."}
            </Text>
          )}
        </View>

        {/* India DPDP Act Grievance / Privacy Officer + Data Erasure Workflow */}
        {policyKey === "privacy" && (
          <View
            style={{
              backgroundColor: tokens.card,
              borderRadius: tokens.radius + 2,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 16,
              gap: 10,
            }}
          >
            <Text allowFontScaling style={{ fontSize: 14.5, fontWeight: "700", color: tokens.text }}>
              Privacy Rights &amp; Data Controls
            </Text>
            {hasGrievanceOfficer && (
              <View style={{ gap: 3 }}>
                <Text allowFontScaling style={{ fontSize: 12, fontWeight: "700", color: tokens.muted, textTransform: "uppercase" }}>
                  Data Grievance / Privacy Officer
                </Text>
                {legalCfg.grievance_officer_name ? (
                  <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>
                    {legalCfg.grievance_officer_name}
                  </Text>
                ) : null}
                {legalCfg.grievance_officer_email ? (
                  <Pressable
                    accessibilityRole="link"
                    accessibilityLabel={"Email Grievance Officer " + legalCfg.grievance_officer_email}
                    onPress={() => void Linking.openURL("mailto:" + legalCfg.grievance_officer_email).catch(() => {})}
                    style={{ minHeight: 44, justifyContent: "center" }}
                  >
                    <Text allowFontScaling style={{ fontSize: 13, fontWeight: "600", color: tokens.accent }}>
                      {legalCfg.grievance_officer_email}
                    </Text>
                  </Pressable>
                ) : null}
              </View>
            )}

            {gdprEnabled && (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Manage privacy and cookie preferences"
                onPress={openConsentPreferences}
                style={{
                  minHeight: 44,
                  paddingHorizontal: 14,
                  borderRadius: tokens.radius,
                  borderWidth: 1,
                  borderColor: borderCol,
                  flexDirection: "row",
                  alignItems: "center",
                  justifyContent: "space-between",
                }}
              >
                <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>
                  Privacy &amp; Cookie Settings
                </Text>
                <Feather name="sliders" size={16} color={tokens.accent} />
              </Pressable>
            )}

            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Request data erasure or delete account"
              onPress={() => router.push("/delete-account" as never)}
              style={{
                minHeight: 44,
                paddingHorizontal: 14,
                borderRadius: tokens.radius,
                borderWidth: 1,
                borderColor: "rgba(220,38,38,0.35)",
                backgroundColor: "rgba(220,38,38,0.08)",
                flexDirection: "row",
                alignItems: "center",
                justifyContent: "space-between",
              }}
            >
              <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.errorText }}>
                Delete Account / Request Data Erasure
              </Text>
              <Feather name="trash-2" size={16} color={tokens.errorText} />
            </Pressable>
          </View>
        )}
      </ScrollView>
    </SafeAreaView>
  );
}
`
}

// buildLegalHubRouteTSX emits src/app/legal/index.tsx:
// Central Legal & Privacy Hub linking all enabled native legal routes, GDPR preferences, CCPA opt-out, DPDP Grievance Officer, and Delete Account.
func buildLegalHubRouteTSX() string {
	return `// SleekLocal Press2App — Legal & Privacy Center Hub
import React from "react";
import { Linking, Pressable, ScrollView, Switch, Text, View } from "react-native";
import { SafeAreaView } from "react-native-safe-area-context";
import { useRouter } from "expo-router";
import Feather from "@expo/vector-icons/Feather";
import schema from "../../config/app-schema.json";
import { useThemeTokens } from "../../hooks/useThemeTokens";
import { useCompliance } from "../../core/compliance/ComplianceContext";

interface LegalItemCfg {
  enabled?: boolean;
  title?: string;
}

export default function LegalHubRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { gdprEnabled, ccpaEnabled, consent, openConsentPreferences, setCcpaDoNotSell } = useCompliance();
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.11)" : "rgba(15,23,42,0.1)";

  const legal = (schema.system_screens as {
    legal?: {
      company_name?: string;
      contact_email?: string;
      grievance_officer_name?: string;
      grievance_officer_email?: string;
      privacy?: LegalItemCfg;
      terms?: LegalItemCfg;
      refunds?: LegalItemCfg;
      shipping?: LegalItemCfg;
      accessibility?: LegalItemCfg;
      imprint?: LegalItemCfg;
    };
  } | undefined)?.legal;

  const rows: Array<{ key: string; route: string; label: string; enabled: boolean }> = [
    { key: "privacy", route: "/legal/privacy", label: legal?.privacy?.title || "Privacy Policy", enabled: true },
    { key: "terms", route: "/legal/terms", label: legal?.terms?.title || "Terms of Service", enabled: legal?.terms?.enabled !== false },
    { key: "refunds", route: "/legal/refunds", label: legal?.refunds?.title || "Refund & Return Policy", enabled: legal?.refunds?.enabled !== false },
    { key: "shipping", route: "/legal/shipping", label: legal?.shipping?.title || "Shipping & Delivery Policy", enabled: Boolean(legal?.shipping?.enabled) },
    { key: "accessibility", route: "/legal/accessibility", label: legal?.accessibility?.title || "Accessibility Statement", enabled: legal?.accessibility?.enabled !== false },
    { key: "imprint", route: "/legal/imprint", label: legal?.imprint?.title || "Business Disclosure (Imprint)", enabled: Boolean(legal?.imprint?.enabled) },
  ].filter((r) => r.enabled);

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }} edges={["bottom"]}>
      <ScrollView contentContainerStyle={{ padding: 18, gap: 14 }}>
        <View style={{ gap: 4 }}>
          <Text allowFontScaling style={{ fontSize: 22, fontWeight: "800", color: tokens.text, fontFamily: tokens.headingFont }}>
            Legal &amp; Privacy Center
          </Text>
          <Text allowFontScaling style={{ fontSize: 13, color: tokens.muted }}>
            Policies, privacy preferences, and account data rights for {legal?.company_name || schema.name}.
          </Text>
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
          {rows.map((row, idx) => (
            <Pressable
              key={row.key}
              accessibilityRole="button"
              accessibilityLabel={"Open " + row.label}
              onPress={() => router.push(row.route as never)}
              style={{
                minHeight: 50,
                paddingHorizontal: 14,
                paddingVertical: 12,
                borderBottomWidth: idx < rows.length - 1 ? 1 : 0,
                borderBottomColor: borderCol,
                flexDirection: "row",
                alignItems: "center",
                justifyContent: "space-between",
              }}
            >
              <Text allowFontScaling style={{ fontSize: 14.5, fontWeight: "600", color: tokens.text }}>{row.label}</Text>
              <Feather name="chevron-right" size={16} color={tokens.muted} />
            </Pressable>
          ))}
        </View>

        {(gdprEnabled || ccpaEnabled) && (
          <View
            style={{
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 14,
              gap: 12,
            }}
          >
            <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.text }}>
              Your Privacy Controls
            </Text>
            {gdprEnabled && (
              <Pressable
                accessibilityRole="button"
                accessibilityLabel="Open Privacy and Cookie Settings"
                onPress={openConsentPreferences}
                style={{
                  minHeight: 44,
                  paddingHorizontal: 12,
                  borderRadius: tokens.radius - 2,
                  borderWidth: 1,
                  borderColor: borderCol,
                  flexDirection: "row",
                  alignItems: "center",
                  justifyContent: "space-between",
                }}
              >
                <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>
                  Privacy &amp; Cookie Settings
                </Text>
                <Feather name="sliders" size={16} color={tokens.accent} />
              </Pressable>
            )}
            {ccpaEnabled && (
              <View style={{ flexDirection: "row", alignItems: "center", justifyContent: "space-between", gap: 10, minHeight: 44 }}>
                <View style={{ flex: 1 }}>
                  <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "600", color: tokens.text }}>
                    Do Not Sell or Share My Personal Information
                  </Text>
                  <Text allowFontScaling style={{ fontSize: 11.5, color: tokens.muted }}>
                    Sends Sec-GPC: 1 header in web views and disables marketing cookies.
                  </Text>
                </View>
                <Switch
                  accessibilityLabel="Do Not Sell or Share My Personal Information"
                  value={consent.ccpaDoNotSell}
                  onValueChange={(v) => void setCcpaDoNotSell(v)}
                  trackColor={{ false: "rgba(148,163,184,0.4)", true: tokens.accent }}
                  thumbColor="#FFFFFF"
                />
              </View>
            )}
          </View>
        )}

        {(legal?.grievance_officer_name || legal?.grievance_officer_email) && (
          <View
            style={{
              backgroundColor: tokens.card,
              borderRadius: tokens.radius,
              borderCurve: "continuous",
              borderWidth: 1,
              borderColor: borderCol,
              padding: 14,
              gap: 4,
            }}
          >
            <Text allowFontScaling style={{ fontSize: 12, fontWeight: "700", color: tokens.muted, textTransform: "uppercase" }}>
              Data Grievance / Privacy Officer
            </Text>
            {legal?.grievance_officer_name ? (
              <Text allowFontScaling style={{ fontSize: 14, fontWeight: "700", color: tokens.text }}>
                {legal.grievance_officer_name}
              </Text>
            ) : null}
            {legal?.grievance_officer_email ? (
              <Pressable
                accessibilityRole="link"
                onPress={() => void Linking.openURL("mailto:" + legal.grievance_officer_email).catch(() => {})}
                style={{ minHeight: 44, justifyContent: "center" }}
              >
                <Text allowFontScaling style={{ fontSize: 13, fontWeight: "600", color: tokens.accent }}>
                  {legal.grievance_officer_email}
                </Text>
              </Pressable>
            ) : null}
          </View>
        )}

        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Delete Account or Request Data Erasure"
          onPress={() => router.push("/delete-account" as never)}
          style={{
            minHeight: 46,
            paddingHorizontal: 14,
            borderRadius: tokens.radius,
            borderWidth: 1,
            borderColor: "rgba(220,38,38,0.35)",
            backgroundColor: "rgba(220,38,38,0.08)",
            flexDirection: "row",
            alignItems: "center",
            justifyContent: "space-between",
          }}
        >
          <Text allowFontScaling style={{ fontSize: 13.5, fontWeight: "700", color: tokens.errorText }}>
            Delete Account / Request Data Erasure
          </Text>
          <Feather name="trash-2" size={16} color={tokens.errorText} />
        </Pressable>
      </ScrollView>
    </SafeAreaView>
  );
}
`
}

// buildLegalPolicyRouteTSX emits one native route under src/app/legal/<key>.tsx.
func buildLegalPolicyRouteTSX(policyKey, componentName string) string {
	return fmt.Sprintf(`import React from "react";
import { LegalDocumentScreen } from "../../core/compliance/LegalDocumentScreen";

export default function %s() {
  return <LegalDocumentScreen policyKey=%q />;
}
`, componentName, policyKey)
}
