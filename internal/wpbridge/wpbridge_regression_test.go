package wpbridge

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeSiteURLRejectsInvalidSchemesAndHosts(t *testing.T) {
	badURLs := []string{
		"javascript:alert(1)",
		"JAVASCRIPT:void(0)",
		"ftp://example.com",
		"file:///C:/Windows/win.ini",
		"data:text/html,<h1>hi</h1>",
		"mailto:owner@example.com",
		"not-a-url",
		"http://not-a-url",
		"https://bad host.com",
		"",
	}
	for _, raw := range badURLs {
		if got, err := NormalizeSiteURL(raw); err == nil {
			t.Errorf("NormalizeSiteURL(%q) unexpectedly succeeded with %q", raw, got)
		}
	}

	goodCases := map[string]string{
		"https://mystore.com/":   "https://mystore.com",
		"http://127.0.0.1:18000": "http://127.0.0.1:18000",
		"localhost:8080":         "http://localhost:8080",
		"bakery.test":            "http://bakery.test",
		"shop.example.org":       "https://shop.example.org",
	}
	for raw, want := range goodCases {
		got, err := NormalizeSiteURL(raw)
		if err != nil {
			t.Errorf("NormalizeSiteURL(%q) returned unexpected error: %v", raw, err)
			continue
		}
		if got != want {
			t.Errorf("NormalizeSiteURL(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestDiagnoseSiteDetectsPlainPermalinks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wp-json/" {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/" && r.URL.Query().Get("rest_route") == "/" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"name":"Plain Permalink Blog","namespaces":["wp/v2"],"routes":{"/":{}}}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	res, err := DiagnoseSite(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("DiagnoseSite returned error: %v", err)
	}
	if res.Healthy {
		t.Fatalf("expected Healthy=false when /wp-json/ returns 404 with plain permalinks")
	}
	if res.SiteName != "Plain Permalink Blog" {
		t.Errorf("SiteName = %q, want %q", res.SiteName, "Plain Permalink Blog")
	}
	found := false
	for _, chk := range res.Checks {
		if chk.ID == "plain_permalinks" && chk.Status == "error" {
			found = true
			if !strings.Contains(strings.ToLower(chk.Summary), "plain") {
				t.Errorf("expected plain permalink summary, got %q", chk.Summary)
			}
			if !strings.Contains(chk.FixHint, "Post name") {
				t.Errorf("expected Post name fix hint, got %q", chk.FixHint)
			}
		}
	}
	if !found {
		t.Fatalf("expected plain_permalinks check in %+v", res.Checks)
	}
}
