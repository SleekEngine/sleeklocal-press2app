package wpbridge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiscoverWordPressLegalPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/wp-json/wp/v2/pages" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		pages := []map[string]any{
			{"id": 10, "slug": "privacy-policy", "status": "publish", "link": "http://" + r.Host + "/privacy-policy/", "title": map[string]string{"rendered": "Privacy Policy"}},
			{"id": 11, "slug": "terms", "status": "publish", "link": "http://" + r.Host + "/terms/", "title": map[string]string{"rendered": "Terms &amp; Conditions"}},
			{"id": 12, "slug": "refund_returns", "status": "publish", "link": "http://" + r.Host + "/refund_returns/", "title": map[string]string{"rendered": "Refund and Returns Policy"}},
			{"id": 13, "slug": "shipping-policy", "status": "publish", "link": "http://" + r.Host + "/shipping-policy/", "title": map[string]string{"rendered": "Shipping &amp; Delivery"}},
			{"id": 14, "slug": "accessibility", "status": "publish", "link": "http://" + r.Host + "/accessibility/", "title": map[string]string{"rendered": "Accessibility Statement"}},
			{"id": 15, "slug": "impressum", "status": "publish", "link": "http://" + r.Host + "/impressum/", "title": map[string]string{"rendered": "Impressum"}},
			{"id": 16, "slug": "about-us", "status": "publish", "link": "http://" + r.Host + "/about-us/", "title": map[string]string{"rendered": "About Us"}},
		}
		_ = json.NewEncoder(w).Encode(pages)
	}))
	defer srv.Close()

	res, err := DiscoverWordPressLegalPages(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("DiscoverWordPressLegalPages failed: %v", err)
	}
	if res.TotalPages != 7 {
		t.Fatalf("expected 7 total pages, got %d", res.TotalPages)
	}
	for _, key := range []string{"privacy", "terms", "refunds", "shipping", "accessibility", "imprint"} {
		hit, ok := res.Matches[key]
		if !ok || hit.PageID <= 0 || hit.URL == "" {
			t.Fatalf("expected match for %q, got %+v", key, res.Matches)
		}
	}
	if res.Matches["terms"].Title != "Terms & Conditions" {
		t.Fatalf("expected HTML entities decoded in title, got %q", res.Matches["terms"].Title)
	}
}

func TestFetchWordPressLegalPagePreview(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/wp-json/wp/v2/pages/10" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":     10,
				"slug":   "privacy-policy",
				"status": "publish",
				"link":   "http://" + r.Host + "/privacy-policy/",
				"title":  map[string]string{"rendered": "Privacy &amp; Data Policy"},
				"content": map[string]string{
					"rendered": "<h2>1. Overview</h2><p>We respect your privacy.</p><ul><li>Zero tracking</li><li>Fast deletion</li></ul>",
				},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	prev, err := FetchWordPressLegalPagePreview(context.Background(), srv.URL, "privacy-policy", 10)
	if err != nil {
		t.Fatalf("FetchWordPressLegalPagePreview failed: %v", err)
	}
	if prev.Title != "Privacy & Data Policy" || prev.PageID != 10 {
		t.Fatalf("unexpected preview metadata: %+v", prev)
	}
	if prev.BodyText == "" || prev.BodyText == "<h2>1. Overview</h2>" {
		t.Fatalf("expected cleaned readable paragraphs, got %q", prev.BodyText)
	}
}
