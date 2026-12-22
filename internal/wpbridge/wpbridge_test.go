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

	// Dedicated HTTP 401 Unauthorized branch (staging / HTTP Basic Auth / password protection)
	ts401 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("WWW-Authenticate", `Basic realm="Staging"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer ts401.Close()

	diag401, err := DiagnoseSite(context.Background(), ts401.URL)
	if err != nil {
		t.Fatalf("DiagnoseSite 401: %v", err)
	}
	if diag401.Healthy || len(diag401.Checks) == 0 || diag401.Checks[0].ID != "auth_required" {
		t.Fatalf("expected dedicated auth_required check on 401, got %+v", diag401.Checks)
	}
	if !strings.Contains(diag401.Checks[0].FixHint, "Basic Auth") || strings.Contains(strings.ToLower(diag401.Checks[0].FixHint), "maintenance") {
		t.Fatalf("expected staging Basic Auth hint on 401, got %q", diag401.Checks[0].FixHint)
	}

	// Missing Companion Plugin hint must reference 3. Publish → 4. WordPress Plugin & Updates
	tsNoBridge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wp-json/" {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"name":       "Plain WP Blog",
				"namespaces": []string{"wp/v2"},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer tsNoBridge.Close()

	diagNoBridge, err := DiagnoseSite(context.Background(), tsNoBridge.URL)
	if err != nil {
		t.Fatalf("DiagnoseSite no bridge: %v", err)
	}
	foundBridgeHint := false
	for _, chk := range diagNoBridge.Checks {
		if chk.ID == "bridge_plugin" {
			foundBridgeHint = strings.Contains(chk.FixHint, "3. Publish → 4. WordPress Plugin & Updates")
		}
	}
	if !foundBridgeHint {
		t.Fatalf("expected bridge_plugin hint to reference 3. Publish → 4. WordPress Plugin & Updates, got %+v", diagNoBridge.Checks)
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

func TestDiscoverLocalPressSitesBOMAndHTTPSPort(t *testing.T) {
	tmp := t.TempDir()
	pressHome := filepath.Join(tmp, "press-data")

	// Site 1: BOM-prefixed manifest with HTTPSEnabled=false and Port=0 -> MUST emit http:// (never https://).
	httpSiteDir := filepath.Join(pressHome, "sites", "plain-blog")
	if err := os.MkdirAll(httpSiteDir, 0o700); err != nil {
		t.Fatal(err)
	}
	httpManifest := "\xEF\xBB\xBF" + `slug = "plain-blog"
port = 0
domain = "plain-blog.test"
https_enabled = false
`
	if err := os.WriteFile(filepath.Join(httpSiteDir, "sleek.site.toml"), []byte(httpManifest), 0o600); err != nil {
		t.Fatal(err)
	}

	// Site 2: HTTPSEnabled=true listening on a local test TCP port -> Running MUST probe HTTPSPort.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer ts.Close()
	portPart := ts.URL[strings.LastIndex(ts.URL, ":")+1:]

	httpsSiteDir := filepath.Join(pressHome, "sites", "secure-shop")
	if err := os.MkdirAll(httpsSiteDir, 0o700); err != nil {
		t.Fatal(err)
	}
	httpsManifest := "\xEF\xBB\xBF" + `slug = "secure-shop"
port = 1
https_port = ` + portPart + `
domain = "secure-shop.test"
https_enabled = true
`
	if err := os.WriteFile(filepath.Join(httpsSiteDir, "sleek.site.toml"), []byte(httpsManifest), 0o600); err != nil {
		t.Fatal(err)
	}

	ptrPath := filepath.Join(tmp, "press-home.toml")
	ptrContent := "\xEF\xBB\xBF" + `home = "` + strings.ReplaceAll(pressHome, `\`, `\\`) + `"`
	if err := os.WriteFile(ptrPath, []byte(ptrContent), 0o600); err != nil {
		t.Fatal(err)
	}
	old := PressPointerPathOverride
	PressPointerPathOverride = ptrPath
	defer func() { PressPointerPathOverride = old }()

	disc := DiscoverLocalPressSites()
	if !disc.Installed || len(disc.Sites) != 2 {
		t.Fatalf("expected 2 discovered Press sites from BOM manifests, got %+v", disc)
	}
	bySlug := map[string]LocalPressSite{}
	for _, s := range disc.Sites {
		bySlug[s.Slug] = s
	}
	if bySlug["plain-blog"].URL != "http://plain-blog.test" {
		t.Fatalf("expected http:// URL when https_enabled=false, got %q", bySlug["plain-blog"].URL)
	}
	if !bySlug["secure-shop"].Running {
		t.Fatalf("expected secure-shop to report Running=true by probing https_port %s", portPart)
	}
}

func TestFetchPreviewDataUsesStarterKitFallback(t *testing.T) {
	// Empty site (returns 200 on /wp-json/ but no products/posts) -> falls back to requested starter kit.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/wp-json/" {
			_, _ = w.Write([]byte(`{"name":"Empty Cafe"}`))
			return
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	defer ts.Close()

	wantSample := SamplePreviewData("news-magazine")
	got, err := FetchPreviewData(context.Background(), ts.URL, "news-magazine")
	if err != nil {
		t.Fatalf("FetchPreviewData: %v", err)
	}
	if got.Live {
		t.Fatalf("expected fallback Live=false on empty site")
	}
	if len(got.Posts) == 0 || len(wantSample.Posts) == 0 || got.Posts[0].Title != wantSample.Posts[0].Title {
		t.Fatalf("expected news-magazine fallback sample data, got %+v", got.Posts)
	}
}

func TestFetchPreviewDataCurrencyMinorUnitsAndAffixes(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/wp-json/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"name": "Multi Currency Store"})
	})
	mux.HandleFunc("/wp-json/wc/store/v1/products", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{
				"id":   1,
				"name": "Matcha Tin",
				"prices": map[string]any{
					"price":               "1500",
					"regular_price":       "1800",
					"currency_symbol":     "¥",
					"currency_prefix":     "¥",
					"currency_suffix":     "",
					"currency_minor_unit": 0,
				},
			},
			{
				"id":   2,
				"name": "Oud Perfume",
				"prices": map[string]any{
					"price":               "12345",
					"regular_price":       "15000",
					"currency_symbol":     "KD",
					"currency_prefix":     "KD ",
					"currency_suffix":     "",
					"currency_minor_unit": 3,
				},
			},
			{
				"id":   3,
				"name": "French Roast",
				"prices": map[string]any{
					"price":               "1999",
					"currency_symbol":     "€",
					"currency_prefix":     "",
					"currency_suffix":     " €",
					"currency_minor_unit": 2,
				},
			},
			{
				"id":   4,
				"name": "Default Minor Unit Item",
				"prices": map[string]any{
					"price":           "2550",
					"currency_symbol": "$",
				},
			},
		})
	})
	mux.HandleFunc("/wp-json/wc/store/v1/products/categories", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	})
	mux.HandleFunc("/wp-json/wp/v2/posts", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	})

	ts := httptest.NewServer(mux)
	defer ts.Close()

	preview, err := FetchPreviewData(context.Background(), ts.URL)
	if err != nil {
		t.Fatalf("FetchPreviewData: %v", err)
	}
	if !preview.Live || len(preview.Products) != 4 {
		t.Fatalf("expected 4 live products, got %+v", preview.Products)
	}
	wantPrices := []string{"¥1500", "KD 12.345", "19.99 €", "$25.50"}
	for i, want := range wantPrices {
		if preview.Products[i].Price != want {
			t.Fatalf("product %d price = %q, want %q", i, preview.Products[i].Price, want)
		}
	}
	if preview.Products[0].RegularPrice != "¥1800" {
		t.Fatalf("JPY regular price = %q, want %q", preview.Products[0].RegularPrice, "¥1800")
	}
	if preview.Products[1].RegularPrice != "KD 15.000" {
		t.Fatalf("KWD regular price = %q, want %q", preview.Products[1].RegularPrice, "KD 15.000")
	}
}
