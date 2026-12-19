package wpbridge

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestDiagnoseAndFetchLiveWooStoreAPI(t *testing.T) {
	var seenPostsEmbed string
	mux := http.NewServeMux()
	mux.HandleFunc("/wp-json/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name":        "Demo Woo Store",
			"description": "Fast local shop",
			"namespaces":  []string{"wp/v2", "wc/store/v1", "sleek/v1", "acf/v3"},
			"routes": map[string]any{
				"/wp/v2/posts":          map[string]any{},
				"/wc/store/v1/products": map[string]any{},
				"/sleek/v1/bootstrap":   map[string]any{},
			},
		})
	})
	mux.HandleFunc("/wp-json/sleek/v1/bootstrap", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("ETag", `"v1-abc"`)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"bridge_version":     "1.0.0",
			"api_config_version": "1",
			"woo_active":         true,
		})
	})
	mux.HandleFunc("/wp-json/wc/store/v1/cart", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Nonce", "test-nonce-123")
		w.Header().Set("Cart-Token", "test-cart-token-456")
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
	})
	mux.HandleFunc("/wp-json/wc/store/v1/products", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Nonce", "test-nonce-123")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"id":                101,
				"name":              "Mint Cyan Tumbler",
				"short_description": "<p>Insulated stainless mug</p>",
				"on_sale":           true,
				"is_in_stock":       true,
				"average_rating":    "4.9",
				"prices": map[string]any{
					"price":               "2499",
					"regular_price":       "2999",
					"currency_symbol":     "$",
					"currency_minor_unit": 2,
				},
				"categories": []map[string]any{{"id": 1, "name": "Drinkware"}},
			},
		})
	})
	mux.HandleFunc("/wp-json/wc/store/v1/products/categories", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{{"id": 1, "name": "Drinkware", "count": 5}})
	})
	mux.HandleFunc("/wp-json/wp/v2/posts", func(w http.ResponseWriter, r *http.Request) {
		seenPostsEmbed = r.URL.Query().Get("_embed")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"id":      7,
				"date":    "2026-12-16T10:00:00",
				"title":   map[string]any{"rendered": "Launch Announcement"},
				"excerpt": map[string]any{"rendered": "<p>Welcome to our mobile app.</p>"},
			},
		})
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	diag, err := DiagnoseSite(context.Background(), ts.URL)
	if err != nil {
		t.Fatalf("DiagnoseSite: %v", err)
	}
	if !diag.Healthy || !diag.WordPressRESTReady || !diag.WooStoreAPIReady || !diag.CORSAllowed {
		t.Fatalf("unexpected diagnosis: %+v", diag)
	}
	if !diag.StoreAPINonceDetected || !diag.StoreAPICartTokenDetected {
		t.Fatalf("expected Store API Nonce and Cart-Token detection, got %+v", diag)
	}
	if !diag.BridgePluginReady || diag.BridgeVersion != "1.0.0" {
		t.Fatalf("expected Bridge plugin v1.0.0 detection, got %+v", diag)
	}
	if diag.RecommendedStarter != "modern-shop" {
		t.Fatalf("expected recommended starter modern-shop, got %q", diag.RecommendedStarter)
	}

	capMap, err := DiscoverAPIs(context.Background(), ts.URL)
	if err != nil {
		t.Fatalf("DiscoverAPIs: %v", err)
	}
	if !capMap.WooStoreAPIReady || !capMap.BridgePluginReady || len(capMap.DiscoveredPlugins) < 4 {
		t.Fatalf("unexpected capability map: %+v", capMap)
	}

	preview, err := FetchPreviewData(context.Background(), ts.URL)
	if err != nil {
		t.Fatalf("FetchPreviewData: %v", err)
	}
	if seenPostsEmbed != "wp:featuredmedia,author,wp:term" {
		t.Fatalf("expected selective _embed=wp:featuredmedia,author,wp:term, got %q", seenPostsEmbed)
	}
	if !preview.Live || len(preview.Products) != 1 || preview.Products[0].Price != "$24.99" {
		t.Fatalf("unexpected preview products: %+v", preview.Products)
	}
	if len(preview.Posts) != 1 || preview.Posts[0].Title != "Launch Announcement" {
		t.Fatalf("unexpected preview posts: %+v", preview.Posts)
	}
}

func TestConnectionDoctor403AndSecretRejection(t *testing.T) {
	if _, err := NormalizeSiteURL("https://shop.example.com?consumer_key=ck_1234567890abcdef1234567890abcdef12345678"); err == nil {
		t.Fatal("expected ck_ secret URL to be rejected")
	} else if ipc.AsAPIError(err).Code != ipc.CodeSecretRejected {
		t.Fatalf("expected SECRET_REJECTED, got %v", err)
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Server", "cloudflare")
		w.Header().Set("CF-Ray", "12345")
		w.WriteHeader(http.StatusForbidden)
	}))
	defer ts.Close()

	diag, err := DiagnoseSite(context.Background(), ts.URL)
	if err != nil {
		t.Fatalf("DiagnoseSite 403: %v", err)
	}
	if diag.Healthy || len(diag.Checks) == 0 || !strings.Contains(diag.Checks[0].Summary, "Cloudflare") {
		t.Fatalf("expected Cloudflare 403 diagnostic, got %+v", diag)
	}
}

func TestDiscoverLocalPressSites(t *testing.T) {
	tmp := t.TempDir()
	pressHome := filepath.Join(tmp, "press-data")
	siteDir := filepath.Join(pressHome, "sites", "my-shop")
	if err := os.MkdirAll(filepath.Join(siteDir, "public", "wp-content", "plugins", "woocommerce"), 0o700); err != nil {
		t.Fatal(err)
	}
	manifest := `slug = "my-shop"
port = 8081
domain = "my-shop.test"
https_enabled = true
php_version = "8.4"
wp_version = "6.8"
`
	if err := os.WriteFile(filepath.Join(siteDir, "sleek.site.toml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	ptrPath := filepath.Join(tmp, "press-home.toml")
	if err := os.WriteFile(ptrPath, []byte(`home = "`+strings.ReplaceAll(pressHome, `\`, `\\`)+`"`), 0o600); err != nil {
		t.Fatal(err)
	}
	old := PressPointerPathOverride
	PressPointerPathOverride = ptrPath
	defer func() { PressPointerPathOverride = old }()

	disc := DiscoverLocalPressSites()
	if !disc.Installed || len(disc.Sites) != 1 {
		t.Fatalf("expected 1 local Press site, got %+v", disc)
	}
	s := disc.Sites[0]
	if s.Slug != "my-shop" || s.URL != "https://my-shop.test" || !s.HasWooCommerce {
		t.Fatalf("unexpected discovered site: %+v", s)
	}
}

// Regression test for NormalizeSiteURL clears url.ForceQuery so bare trailing '?' never leaks into /wp-json/ probes.
func TestNormalizeSiteURLStripsForceQuery(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{"https://shop.example.com?", "https://shop.example.com"},
		{"https://shop.example.com/?", "https://shop.example.com"},
		{"shop.test?", "http://shop.test"},
		{"http://127.0.0.1:8080?", "http://127.0.0.1:8080"},
		{"https://shop.example.com/blog/?a=1#frag", "https://shop.example.com/blog"},
	}
	for _, tc := range cases {
		got, err := NormalizeSiteURL(tc.raw)
		if err != nil {
			t.Fatalf("NormalizeSiteURL(%q) unexpected error: %v", tc.raw, err)
		}
		if got != tc.want || strings.Contains(got, "?") {
			t.Fatalf("NormalizeSiteURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
	if _, err := NormalizeSiteURL("00?"); err == nil {
		t.Fatalf("NormalizeSiteURL(%q) expected invalid host error", "00?")
	}
}
