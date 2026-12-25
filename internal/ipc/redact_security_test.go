package ipc

import (
	"strings"
	"testing"
)

// Regression test for redact raw JWTs, x-api-key, x-goog-api-key, Groq gsk_ keys, and WP app passwords.
func TestRedactJWTAndHeaderKeys(t *testing.T) {
	samples := []struct {
		name   string
		input  string
		secret string
	}{
		{"raw-jwt", "Authorization: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOjEsImV4cCI6OTk5OTk5OTk5OX0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9"},
		{"x-api-key", "x-api-key: 9f8e7d6c5b4a3210fedcba9876543210", "9f8e7d6c5b4a3210fedcba9876543210"},
		{"x-goog-api-key", "x-goog-api-key=secret_google_header_value_12345", "secret_google_header_value_12345"},
		{"groq-gsk", "key=gsk_abcdefghijklmnopqrstuvwxyz1234", "gsk_abcdefghijklmnopqrstuvwxyz1234"},
		{"openrouter-key", "Authorization: Bearer sk-or-v1-1234567890abcdef1234567890abcdef", "sk-or-v1-1234567890abcdef1234567890abcdef"},
		{"xai-key", "x-api-key=xai-1234567890abcdef1234567890abcdef", "xai-1234567890abcdef1234567890abcdef"},
		{"wp-app-pass", "pw abcd efgh ijkl mnop qrst uvwx done", "abcd efgh ijkl mnop qrst uvwx"},
	}
	for _, tc := range samples {
		out := RedactString(tc.input)
		if strings.Contains(out, tc.secret) {
			t.Fatalf(" regression (%s): secret leaked in %q", tc.name, out)
		}
		if !strings.Contains(out, RedactedPlaceholder) {
			t.Fatalf(" regression (%s): expected redaction placeholder in %q", tc.name, out)
		}
	}
}

func TestContainsAnySecretHighConfidenceAndNoFalsePositives(t *testing.T) {
	secrets := []struct {
		name string
		val  string
	}{
		{"openai-proj", "key=sk-proj-AbCdEfGhIjKlMnOpQrStUvWxYz012345"},
		{"openai-live", "sk-live-1234567890abcdef123456"},
		{"anthropic", "sk-ant-api03-1234567890abcdef1234567890"},
		{"openrouter", "sk-or-v1-1234567890abcdef1234567890abcdef"},
		{"xai", "xai-1234567890abcdef1234567890abcdef"},
		{"stripe-live", "sk_live_51AbCdEfGhIjKlMnOpQrSt"},
		{"stripe-restricted", "rk_live_51AbCdEfGhIjKlMnOpQrSt"},
		{"google-gemini", "AIzaSyD-1234567890abcdefghijKLMNOPQRS12"},
		{"github-pat", "ghp_1234567890abcdefghijklmnop"},
		{"github-fine-pat", "github_pat_11ABCDEFG0123456789_abcdefghijk"},
		{"github-oauth", "gho_1234567890abcdefghijklmnop"},
		{"expo", "expo_1234567890abcdefghijklmnop"},
		{"woo-ck", "ck_0123456789abcdef0123456789abcdef01234567"},
		{"woo-cs", "cs_0123456789abcdef0123456789abcdef01234567"},
		{"aws-akia", "AKIAIOSFODNN7EXAMPLE"},
		{"pem-private-key", "-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQEA"},
		{"slack-xoxb", "xoxb-123456789012-123456789012-abcdefghijklmnop"},
		{"groq-gsk", "gsk_abcdefghijklmnopqrstuvwxyz1234"},
		{"jwt-token", "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOjEsImV4cCI6OTk5OTk5OTk5OX0.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c"},
		{"query-api-key", "https://chat.example.com/embed?api_key=supersecret98765"},
	}
	for _, tc := range secrets {
		if !ContainsAnySecret(tc.val) {
			t.Fatalf("ContainsAnySecret(%s) = false, want true", tc.name)
		}
	}

	benign := []string{
		"SAVE20",
		"HEARTH10",
		"VOLT-8841",
		"Free shipping on orders over $75 with code WINTER25",
		"SKU-99102-BLK",
		"expo_sdk_58",
		"https://shop.example.com/product/minimal-desk-lamp",
	}
	for _, s := range benign {
		if ContainsAnySecret(s) {
			t.Fatalf("ContainsAnySecret(%q) = true, want false (false positive)", s)
		}
	}
}

func TestRedactAnyPreservesSecretsStatusMapAndRedactsInnerSecrets(t *testing.T) {
	status := map[string]any{
		"healthy": true,
		"secrets": SecretStatusResult{
			EncryptedWithDPAPI: true,
			Providers: []SecretStatusEntry{
				{Provider: "gemini", Configured: true, Masked: "AIza...1234"},
			},
			Warning: "raw token sk-proj-AbCdEfGhIjKlMnOpQrStUvWxYz012345",
		},
		"api_key": "sk-proj-AbCdEfGhIjKlMnOpQrStUvWxYz012345",
	}
	out, ok := RedactAny(status).(map[string]any)
	if !ok {
		t.Fatalf("expected map[string]any, got %T", out)
	}
	if out["api_key"] != RedactedPlaceholder {
		t.Fatalf("expected top-level api_key redacted, got %v", out["api_key"])
	}
	secMap, ok := out["secrets"].(map[string]any)
	if !ok {
		t.Fatalf("expected nested secrets status object preserved as map, got %T (%v)", out["secrets"], out["secrets"])
	}
	if enc, _ := secMap["encrypted_with_dpapi"].(bool); !enc {
		t.Fatalf("expected encrypted_with_dpapi=true preserved, got %+v", secMap)
	}
	if warn, _ := secMap["warning"].(string); strings.Contains(warn, "sk-proj-") || !strings.Contains(warn, RedactedPlaceholder) {
		t.Fatalf("expected secret inside nested secrets.warning redacted, got %q", warn)
	}
}
