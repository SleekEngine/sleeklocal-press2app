package ipc

import (
	"encoding/json"
	"regexp"
	"strings"
)

// RedactedPlaceholder replaces any sensitive token or credential in CLI/MCP/log output.
const RedactedPlaceholder = "«hidden»"

var (
	wooSecretPattern = regexp.MustCompile(`(?i)\b(ck|cs)_[a-f0-9]{20,}\b`)
	// highConfidenceSecretPatterns matches only unambiguous key prefixes/formats to avoid
	// false positives on normal coupon codes, product SKUs, or prose.
	highConfidenceSecretPatterns = []*regexp.Regexp{
		wooSecretPattern,
		regexp.MustCompile(`\bsk-(?:proj|live|ant|or-v1|or)-[A-Za-z0-9_-]{16,}\b`),
		regexp.MustCompile(`\bxai-[A-Za-z0-9_-]{16,}\b`),
		regexp.MustCompile(`\b(?:sk|rk)_live_[A-Za-z0-9]{16,}\b`),
		regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{35}\b`),
		regexp.MustCompile(`\b(?:ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|gho_[A-Za-z0-9]{20,})\b`),
		regexp.MustCompile(`\bexpo_[A-Za-z0-9_-]{16,}\b`),
		regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
		regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{12,}\b`),
		regexp.MustCompile(`\bgsk_[A-Za-z0-9]{16,}\b`),
		regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`),
		regexp.MustCompile(`(?i)[?&](?:api_key|apikey|consumer_key|consumer_secret|access_token|refresh_token|secret_key|private_key|expo_token|password|token|secret)=[^&\s"'<>]{6,}`),
		regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`),
	}
	secretPatterns = []*regexp.Regexp{
		wooSecretPattern,
		regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}\b`),
		regexp.MustCompile(`\bxai-[A-Za-z0-9_-]{16,}\b`),
		regexp.MustCompile(`\bsk_(live|test)_[A-Za-z0-9]{16,}\b`),
		regexp.MustCompile(`\bAIza[0-9A-Za-z_-]{20,}\b`),
		regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}\b`),
		regexp.MustCompile(`\bxox[baprs]-[A-Za-z0-9-]{12,}\b`),
		regexp.MustCompile(`\bgsk_[A-Za-z0-9]{16,}\b`),
		regexp.MustCompile(`\bexpo_[A-Za-z0-9_-]{16,}\b`),
		regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`),
		regexp.MustCompile(`\b[A-Za-z0-9]{4}(?: [A-Za-z0-9]{4}){5}\b`),
		regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/=-]{16,}`),
		regexp.MustCompile(`(?i)((?:consumer_secret|consumer_key|x-api-key|x-goog-api-key|api_key|apikey|secret_key|access_token|refresh_token|expo_token|password|private_key)\s*[:=]\s*["']?)([^\s"',}&]+)`),
	}
	sensitiveKeyFragments = []string{
		"secret",
		"password",
		"api_key",
		"apikey",
		"private_key",
		"consumer_key",
		"consumer_secret",
		"access_token",
		"refresh_token",
		"expo_token",
		"authorization",
		"bearer",
		"keystore_pass",
	}
)

// ContainsWooAdminSecret reports whether input contains a WooCommerce Admin API consumer key/secret (ck_/cs_).
// Press2App strictly forbids embedding WooCommerce admin keys inside mobile apps.
func ContainsWooAdminSecret(s string) bool {
	return wooSecretPattern.MatchString(s)
}

// ContainsAnySecret reports whether input contains any high-confidence API key, access token,
// WooCommerce admin credential, or PEM private key block.
func ContainsAnySecret(s string) bool {
	if s == "" {
		return false
	}
	for _, pat := range highConfidenceSecretPatterns {
		if pat.MatchString(s) {
			return true
		}
	}
	return false
}

// RedactString masks known API keys, tokens, WooCommerce ck_/cs_ credentials, and password assignments.
func RedactString(s string) string {
	if s == "" {
		return s
	}
	out := s
	n := len(secretPatterns)
	for i, pat := range secretPatterns {
		switch i {
		case n - 2: // Bearer <token>
			out = pat.ReplaceAllString(out, "${1}"+RedactedPlaceholder)
		case n - 1: // key=value or header: value
			out = pat.ReplaceAllString(out, "${1}"+RedactedPlaceholder)
		default:
			out = pat.ReplaceAllString(out, RedactedPlaceholder)
		}
	}
	return out
}

// RedactJSONValue recursively redacts sensitive object keys and string values in an arbitrary JSON-compatible value.
func RedactJSONValue(v any) any {
	switch t := v.(type) {
	case string:
		return RedactString(t)
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if isSensitiveKey(k) {
				if strings.EqualFold(strings.TrimSpace(k), "secrets") {
					if childMap, ok := val.(map[string]any); ok {
						out[k] = RedactJSONValue(childMap)
						continue
					}
				}
				if s, ok := val.(string); ok && strings.TrimSpace(s) == "" {
					out[k] = ""
				} else {
					out[k] = RedactedPlaceholder
				}
				continue
			}
			out[k] = RedactJSONValue(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = RedactJSONValue(item)
		}
		return out
	default:
		return v
	}
}

// RedactAny marshals v through JSON, applies recursive secret redaction, and returns a safe generic value.
func RedactAny(v any) any {
	if v == nil {
		return nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return RedactString(string(raw))
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return RedactString(string(raw))
	}
	return RedactJSONValue(generic)
}

func isSensitiveKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	for _, frag := range sensitiveKeyFragments {
		if strings.Contains(lower, frag) {
			return true
		}
	}
	return false
}
