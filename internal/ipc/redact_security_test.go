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
