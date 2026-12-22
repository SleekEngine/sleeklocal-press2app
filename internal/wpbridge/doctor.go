package wpbridge

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// DoctorCheck represents a single diagnostic check rendered in plain English inside 1. Connect.
type DoctorCheck struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Status  string `json:"status"` // "ok", "warn", "error", "info"
	Summary string `json:"summary"`
	FixHint string `json:"fix_hint,omitempty"`
}

// DiscoveredPlugin represents a detected WordPress plugin REST namespace in the Site Capability Map.
type DiscoveredPlugin struct {
	Namespace string `json:"namespace"`
	Name      string `json:"name"`
	Category  string `json:"category"` // "core", "commerce", "content", "custom"
	NativeFit string `json:"native_fit"`
}

// DiagnosisResult is returned by the 1-Click Connection Doctor.
type DiagnosisResult struct {
	URL                       string             `json:"url"`
	NormalizedURL             string             `json:"normalized_url"`
	SiteName                  string             `json:"site_name"`
	SiteDescription           string             `json:"site_description,omitempty"`
	Healthy                   bool               `json:"healthy"`
	WordPressRESTReady        bool               `json:"wordpress_rest_ready"`
	WooStoreAPIReady          bool               `json:"woo_store_api_ready"`
	StoreAPINonceDetected     bool               `json:"store_api_nonce_detected"`
	StoreAPICartTokenDetected bool               `json:"store_api_cart_token_detected"`
	BridgePluginReady         bool               `json:"bridge_plugin_ready"`
	BridgeFilesPresent        bool               `json:"bridge_files_present,omitempty"`
	BridgeVersion             string             `json:"bridge_version,omitempty"`
	CORSAllowed               bool               `json:"cors_allowed"`
	LatencyMS                 int64              `json:"latency_ms"`
	ProductsCount             int                `json:"products_count"`
	CategoriesCount           int                `json:"categories_count"`
	PostsCount                int                `json:"posts_count"`
	MediaCount                int                `json:"media_count"`
	Checks                    []DoctorCheck      `json:"checks"`
	Namespaces                []string           `json:"namespaces"`
	DiscoveredPlugins         []DiscoveredPlugin `json:"discovered_plugins"`
	RecommendedStarter        string             `json:"recommended_starter"`
	SecurityNote              string             `json:"security_note"`
}

// CapabilityMap is returned by wp_discover_apis for visual field mapping and AI agents.
type CapabilityMap struct {
	URL               string             `json:"url"`
	SiteName          string             `json:"site_name"`
	Namespaces        []string           `json:"namespaces"`
	Routes            []string           `json:"routes"`
	DiscoveredPlugins []DiscoveredPlugin `json:"discovered_plugins"`
	WooStoreAPIReady  bool               `json:"woo_store_api_ready"`
	BridgePluginReady bool               `json:"bridge_plugin_ready"`
}

// NormalizeSiteURL validates and normalizes a WordPress URL while rejecting embedded WooCommerce ck_/cs_ secrets,
// non-http(s) schemes (javascript:, ftp:, file:, data:, mailto:), and malformed hostnames.
func NormalizeSiteURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "WordPress website URL cannot be empty.", "Enter your website URL (for example, https://mystore.com).", false)
	}
	if strings.ContainsAny(s, " \t\r\n") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid WordPress URL %q.", raw), "Remove spaces and enter a valid http:// or https:// website URL.", false)
	}
	if ipc.ContainsWooAdminSecret(s) {
		return "", ipc.NewError(
			ipc.CodeSecretRejected,
			"Do not paste WooCommerce admin API keys into your website URL.",
			"Press2App connects safely through your public store feed and never stores admin keys in mobile apps.",
			false,
		)
	}

	if strings.Contains(s, "://") {
		lower := strings.ToLower(s)
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported URL scheme in %q.", raw), "Only http:// and https:// WordPress URLs are allowed.", false)
		}
	} else {
		// Reject non-HTTP scheme prefixes such as javascript:alert(1), mailto:, data:, file:, ftp:
		// while still allowing bare host:port like localhost:8080 or 127.0.0.1:18000.
		firstDelim := strings.IndexAny(s, "/?#")
		prefix := s
		if firstDelim >= 0 {
			prefix = s[:firstDelim]
		}
		if colonIdx := strings.IndexByte(prefix, ':'); colonIdx >= 0 {
			portPart := prefix[colonIdx+1:]
			if portPart == "" {
				return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported URL scheme in %q.", raw), "Only http:// and https:// WordPress URLs are allowed.", false)
			}
			for _, r := range portPart {
				if r < '0' || r > '9' {
					return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported URL scheme in %q.", raw), "Only http:// and https:// WordPress URLs are allowed.", false)
				}
			}
		}
		hostPrefix := strings.ToLower(prefix)
		if colonIdx := strings.IndexByte(hostPrefix, ':'); colonIdx >= 0 {
			hostPrefix = hostPrefix[:colonIdx]
		}
		if hostPrefix == "localhost" || hostPrefix == "127.0.0.1" || strings.HasSuffix(hostPrefix, ".test") {
			s = "http://" + s
		} else {
			s = "https://" + s
		}
	}

	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid WordPress URL %q.", raw), "Use a valid http:// or https:// website address.", false)
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid WordPress URL %q.", raw), "Use a valid http:// or https:// website address.", false)
	}
	if !isValidSiteHost(host) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid WordPress host %q.", raw), "Enter a valid website URL (for example, https://mystore.com).", false)
	}
	if port := u.Port(); port != "" {
		for _, r := range port {
			if r < '0' || r > '9' {
				return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid port in WordPress URL %q.", raw), "Use a valid numeric port (1-65535).", false)
			}
		}
	}
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	cleaned := strings.TrimRight(u.String(), "/")
	return cleaned, nil
}

func isValidSiteHost(host string) bool {
	if host == "localhost" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return true
	}
	if !strings.Contains(host, ".") || strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") {
		return false
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return false
	}
	for _, lbl := range labels {
		if len(lbl) == 0 || len(lbl) > 63 || strings.HasPrefix(lbl, "-") || strings.HasSuffix(lbl, "-") {
			return false
		}
		for _, r := range lbl {
			if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-') {
				return false
			}
		}
	}
	tld := labels[len(labels)-1]
	return len(tld) >= 2
}

func isLocalDevHost(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".test") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return true
	}
	return false
}

func newHTTPClient(targetURL string, timeout time.Duration) *http.Client {
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: timeout,
		MaxIdleConns:          4,
	}
	client := &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}
	// Only relax TLS verification for local dev hosts (.test / 127.0.0.1 / localhost),
	// and never allow redirecting from an insecure local client to a remote HTTPS host.
	if isLocalDevHost(targetURL) {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // local dev.test/loopback only
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("stopped after 10 redirects")
			}
			if req.URL != nil && strings.EqualFold(req.URL.Scheme, "https") && !isLocalDevHost(req.URL.String()) {
				return fmt.Errorf("refusing redirect from local dev host to remote HTTPS host %q without TLS verification", req.URL.Hostname())
			}
			return nil
		}
	}
	return client
}

type wpRootIndex struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Namespaces  []string       `json:"namespaces"`
	Routes      map[string]any `json:"routes"`
}

// DiagnoseSite runs the 1-Click Connection Doctor against any local or live WordPress / WooCommerce site.
func DiagnoseSite(ctx context.Context, rawURL string) (DiagnosisResult, error) {
	norm, err := NormalizeSiteURL(rawURL)
	if err != nil {
		return DiagnosisResult{}, err
	}

	res := DiagnosisResult{
		URL:                rawURL,
		NormalizedURL:      norm,
		Checks:             []DoctorCheck{},
		Namespaces:         []string{},
		DiscoveredPlugins:  []DiscoveredPlugin{},
		RecommendedStarter: "news-magazine",
		SecurityNote:       "Connects safely through WordPress & WooCommerce public feeds — zero admin API keys embedded in your mobile app.",
	}

	client := newHTTPClient(norm, 10*time.Second)
	started := time.Now()

	// 1. Probe /wp-json/
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, norm+"/wp-json/", nil)
	if err != nil {
		return res, err
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	res.LatencyMS = time.Since(started).Milliseconds()
	if err != nil {
		rawErr := ipc.RedactString(err.Error())
		summary := fmt.Sprintf("Could not reach %s — make sure the site is started in SleekLocal Press or online.", norm)
		if strings.Contains(strings.ToLower(rawErr), "timeout") || strings.Contains(strings.ToLower(rawErr), "deadline exceeded") {
			summary = fmt.Sprintf("Timed out connecting to %s — check that your WordPress server is running and responsive.", norm)
		} else if strings.Contains(strings.ToLower(rawErr), "no such host") {
			summary = fmt.Sprintf("Domain %s could not be found — check the spelling or your internet connection.", norm)
		} else if strings.Contains(strings.ToLower(rawErr), "x509") || strings.Contains(strings.ToLower(rawErr), "tls") {
			summary = fmt.Sprintf("SSL certificate error on %s — verify HTTPS is configured properly.", norm)
		}
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "reachability",
			Label:   "Site Reachability",
			Status:  "error",
			Summary: summary,
			FixHint: "Start your local SleekLocal Press site (or confirm your live website is online) and click Test Connection again.",
		})
		return res, nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	serverHeader := strings.ToLower(resp.Header.Get("Server"))
	cfRay := resp.Header.Get("CF-Ray")

	if resp.StatusCode == http.StatusUnauthorized {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "auth_required",
			Label:   "Site Password Protection",
			Status:  "error",
			Summary: "Your WordPress site asked for a username and password (HTTP 401), which is common on staging or password-protected sites.",
			FixHint: "Temporarily disable HTTP Basic Auth or site password-protection plugins for public app content, or connect your live site URL.",
		})
		return res, nil
	}

	if resp.StatusCode == http.StatusForbidden {
		blocker := "a WordPress security plugin or firewall"
		fix := "Allow mobile app access to `/wp-json/` in your WordPress security plugin (such as Wordfence, Solid Security, or iThemes)."
		if strings.Contains(serverHeader, "cloudflare") || cfRay != "" {
			blocker = "Cloudflare Firewall / Bot Fight Mode"
			fix = "In Cloudflare Dashboard → Security, add a rule allowing mobile app access to `/wp-json/`."
		}
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "firewall",
			Label:   "Firewall / Security Check",
			Status:  "error",
			Summary: fmt.Sprintf("Your site blocked app access via %s.", blocker),
			FixHint: fix,
		})
		return res, nil
	}

	if resp.StatusCode == http.StatusNotFound {
		if altIdx, ok := probePlainPermalinkREST(ctx, client, norm); ok {
			if strings.TrimSpace(altIdx.Name) != "" {
				res.SiteName = strings.TrimSpace(altIdx.Name)
			}
			res.Checks = append(res.Checks, DoctorCheck{
				ID:      "plain_permalinks",
				Label:   "Plain Permalinks Detected",
				Status:  "error",
				Summary: "WordPress is using Plain (?p=123) links, so the app content feed is turned off.",
				FixHint: "Open WordPress Admin → Settings → Permalinks, select 'Post name', and click Save Changes.",
			})
			return res, nil
		}
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "rest_index",
			Label:   "WordPress Content Feed",
			Status:  "error",
			Summary: "WordPress content feed returned 404 — Page Not Found.",
			FixHint: "Open WordPress Admin → Settings → Permalinks, select 'Post name', and click Save Changes (also make sure no plugin disables WordPress content feeds).",
		})
		return res, nil
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "rest_index",
			Label:   "WordPress Content Feed",
			Status:  "error",
			Summary: fmt.Sprintf("Your WordPress site returned an error (status %d).", resp.StatusCode),
			FixHint: "Check your WordPress hosting logs or temporarily turn off maintenance mode.",
		})
		return res, nil
	}

	var idx wpRootIndex
	if err := json.Unmarshal(body, &idx); err != nil {
		if altIdx, ok := probePlainPermalinkREST(ctx, client, norm); ok {
			if strings.TrimSpace(altIdx.Name) != "" {
				res.SiteName = strings.TrimSpace(altIdx.Name)
			}
			res.Checks = append(res.Checks, DoctorCheck{
				ID:      "plain_permalinks",
				Label:   "Plain Permalinks Detected",
				Status:  "error",
				Summary: "WordPress is using Plain (?p=123) links, so the app content feed is turned off.",
				FixHint: "Open WordPress Admin → Settings → Permalinks, select 'Post name', and click Save Changes.",
			})
			return res, nil
		}
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "rest_index",
			Label:   "WordPress Content Feed",
			Status:  "error",
			Summary: "This website did not return a standard WordPress content feed.",
			FixHint: "Make sure this URL points to a WordPress site and that no coming-soon or maintenance page is blocking app access.",
		})
		return res, nil
	}

	res.SiteName = strings.TrimSpace(idx.Name)
	if res.SiteName == "" {
		res.SiteName = norm
	}
	res.SiteDescription = strings.TrimSpace(idx.Description)
	res.Namespaces = append(res.Namespaces, idx.Namespaces...)
	sort.Strings(res.Namespaces)
	res.DiscoveredPlugins = classifyNamespaces(res.Namespaces)

	// Check CORS header
	acao := strings.TrimSpace(resp.Header.Get("Access-Control-Allow-Origin"))
	if acao != "" {
		res.CORSAllowed = true
	}

	// SSL Check
	if strings.HasPrefix(norm, "https://") {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "ssl",
			Label:   "HTTPS / SSL",
			Status:  "ok",
			Summary: "HTTPS is active (required by Apple App Store & Google Play).",
		})
	} else if isLocalDevHost(norm) {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "ssl",
			Label:   "Local Dev HTTP",
			Status:  "info",
			Summary: "Local development site detected — great for Studio design & local testing.",
			FixHint: "Switch to an https:// production URL before publishing to App Store / Google Play.",
		})
	} else {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "ssl",
			Label:   "HTTPS / SSL",
			Status:  "warn",
			Summary: "Site is using plain http:// instead of https://.",
			FixHint: "Enable free SSL (Let's Encrypt / Cloudflare) before publishing to iOS and Android stores.",
		})
	}

	// Check WP Core REST
	for _, ns := range res.Namespaces {
		if ns == "wp/v2" {
			res.WordPressRESTReady = true
		}
		if ns == "wc/store/v1" || ns == "wc/store" {
			res.WooStoreAPIReady = true
		}
		if ns == "sleek/v1" || ns == "press2app/v1" {
			res.BridgePluginReady = true
		}
	}

	if res.WordPressRESTReady {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "wp_rest",
			Label:   "WordPress Posts & Pages",
			Status:  "ok",
			Summary: "Posts, pages, categories, and media are ready — no plugin setup needed.",
		})
	} else {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "wp_rest",
			Label:   "WordPress Posts & Pages",
			Status:  "warn",
			Summary: "WordPress posts and pages feed is not publicly available.",
			FixHint: "Check if a security or membership plugin is blocking logged-out visitors from reading your site content feed.",
		})
	}

	// Probe WooCommerce Store API directly if listed (and inspect Nonce + Cart-Token headers)
	wooOK, wooHeaders := probeEndpointWithHeaders(ctx, client, norm+"/wp-json/wc/store/v1/products?per_page=1")
	if wooOK {
		res.WooStoreAPIReady = true
		res.RecommendedStarter = "modern-shop"
		// Also probe /wc/store/v1/cart for Store API Nonce + Cart-Token session headers
		_, cartHeaders := probeEndpointWithHeaders(ctx, client, norm+"/wp-json/wc/store/v1/cart")
		if wooHeaders.Get("Nonce") != "" || wooHeaders.Get("X-WC-Store-API-Nonce") != "" ||
			cartHeaders.Get("Nonce") != "" || cartHeaders.Get("X-WC-Store-API-Nonce") != "" {
			res.StoreAPINonceDetected = true
		}
		if wooHeaders.Get("Cart-Token") != "" || cartHeaders.Get("Cart-Token") != "" {
			res.StoreAPICartTokenDetected = true
		}
		summary := "Live products, categories, and shopping cart are ready — zero admin API keys needed."
		if res.StoreAPINonceDetected || res.StoreAPICartTokenDetected {
			summary = "Live products, categories, and shopping cart session are ready — zero admin API keys needed."
		}
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "woo_store_api",
			Label:   "WooCommerce Products & Cart",
			Status:  "ok",
			Summary: summary,
		})
	} else if res.WooStoreAPIReady {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "woo_store_api",
			Label:   "WooCommerce Products & Cart",
			Status:  "warn",
			Summary: "WooCommerce was detected, but the live product feed could not be reached.",
			FixHint: "Make sure WooCommerce 7.0+ is active and not blocked by a security plugin.",
		})
	} else {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "woo_store_api",
			Label:   "WooCommerce Products & Cart",
			Status:  "info",
			Summary: "WooCommerce not detected — ideal for News, Magazine, Blog, or Business app kits.",
		})
	}

	// Optional SleekLocal Press2App Companion Plugin detection (/wp-json/sleek/v1/bootstrap)
	if bootVer, bootOK := probeBridgeBootstrap(ctx, client, norm+"/wp-json/sleek/v1/bootstrap"); bootOK {
		res.BridgePluginReady = true
		res.BridgeVersion = bootVer
	}
	if res.BridgePluginReady {
		verNote := ""
		if res.BridgeVersion != "" {
			verNote = " v" + res.BridgeVersion
		}
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "bridge_plugin",
			Label:   "WordPress Companion Plugin" + verNote,
			Status:  "ok",
			Summary: "Customer login, checkout sync, orders, account deletion, and order push alerts are active.",
		})
	} else if localSiteHasBridgeFiles(norm) {
		res.BridgeFilesPresent = true
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "bridge_plugin",
			Label:   "WordPress Companion Plugin (Activate in WordPress Admin)",
			Status:  "warn",
			Summary: "Plugin files are installed on your site, but the plugin is not activated yet.",
			FixHint: "Open WordPress Admin → Plugins, click Activate on SleekLocal Press2App Bridge, then click Test Connection again.",
		})
	} else {
		res.Checks = append(res.Checks, DoctorCheck{
			ID:      "bridge_plugin",
			Label:   "WordPress Companion Plugin (Not Installed)",
			Status:  "warn",
			Summary: "Browsing works with zero plugins; install the free Companion Plugin (.zip) from 3. Publish for Checkout, Accounts, Orders, Account Deletion & Store Approval.",
			FixHint: "Download or 1-click install the free Companion Plugin from 3. Publish → 4. WordPress Plugin & Updates.",
		})
	}

	res.Healthy = res.WordPressRESTReady || res.WooStoreAPIReady
	if res.Healthy {
		if res.WooStoreAPIReady {
			if n, ok := parseTotalHeader(wooHeaders); ok {
				res.ProductsCount = n
			} else if n, ok := probeEndpointTotal(ctx, client, norm+"/wp-json/wc/store/v1/products?per_page=1"); ok {
				res.ProductsCount = n
			}
			if n, ok := probeEndpointTotal(ctx, client, norm+"/wp-json/wc/store/v1/products/categories?per_page=1"); ok {
				res.CategoriesCount = n
			}
		}
		if res.WordPressRESTReady {
			if n, ok := probeEndpointTotal(ctx, client, norm+"/wp-json/wp/v2/posts?per_page=1"); ok {
				res.PostsCount = n
			}
			if res.CategoriesCount == 0 {
				if n, ok := probeEndpointTotal(ctx, client, norm+"/wp-json/wp/v2/categories?per_page=1"); ok {
					res.CategoriesCount = n
				}
			}
			if n, ok := probeEndpointTotal(ctx, client, norm+"/wp-json/wp/v2/media?per_page=1&media_type=image"); ok {
				res.MediaCount = n
			}
		}
	}
	return res, nil
}

func parseTotalHeader(h http.Header) (int, bool) {
	if h == nil {
		return 0, false
	}
	raw := strings.TrimSpace(h.Get("X-WP-Total"))
	if raw == "" {
		return 0, false
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func probeEndpointTotal(ctx context.Context, client *http.Client, targetURL string) (int, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, false
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, false
	}
	if n, ok := parseTotalHeader(resp.Header); ok {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		return n, true
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return 0, false
	}
	var arr []any
	if json.Unmarshal(body, &arr) == nil {
		return len(arr), true
	}
	return 0, false
}

func probePlainPermalinkREST(ctx context.Context, client *http.Client, norm string) (wpRootIndex, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, norm+"/?rest_route=/", nil)
	if err != nil {
		return wpRootIndex{}, false
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return wpRootIndex{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return wpRootIndex{}, false
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil || len(raw) == 0 {
		return wpRootIndex{}, false
	}
	var alt wpRootIndex
	if err := json.Unmarshal(raw, &alt); err != nil {
		return wpRootIndex{}, false
	}
	if len(alt.Namespaces) == 0 && len(alt.Routes) == 0 {
		return wpRootIndex{}, false
	}
	return alt, true
}

func localSiteHasBridgeFiles(normURL string) bool {
	if !isLocalDevHost(normURL) {
		return false
	}
	disc := DiscoverLocalPressSites()
	for _, s := range disc.Sites {
		if !s.HasBridgePlugin {
			continue
		}
		if sNorm, err := NormalizeSiteURL(s.URL); err == nil && strings.EqualFold(sNorm, normURL) {
			return true
		}
		if s.Domain != "" {
			if dNorm, err := NormalizeSiteURL(s.Domain); err == nil && strings.EqualFold(dNorm, normURL) {
				return true
			}
		}
	}
	return false
}

// DiscoverAPIs scans /wp-json/ into a clean Site Capability Map for visual field mapping and AI agents.
func DiscoverAPIs(ctx context.Context, rawURL string) (CapabilityMap, error) {
	norm, err := NormalizeSiteURL(rawURL)
	if err != nil {
		return CapabilityMap{}, err
	}
	client := newHTTPClient(norm, 10*time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, norm+"/wp-json/", nil)
	if err != nil {
		return CapabilityMap{}, err
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.1")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return CapabilityMap{}, ipc.NewError(ipc.CodeNetworkError, fmt.Sprintf("Could not reach %s.", norm), "Check that your WordPress site is online.", true)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return CapabilityMap{}, ipc.NewError(ipc.CodeNetworkError, fmt.Sprintf("Your WordPress site returned status %d.", resp.StatusCode), "Run Connection Check to inspect firewall or permalink settings.", true)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		return CapabilityMap{}, err
	}
	var idx wpRootIndex
	if err := json.Unmarshal(body, &idx); err != nil {
		return CapabilityMap{}, ipc.NewError(ipc.CodeInvalidArgument, "This site did not return a standard WordPress content index.", "Confirm this URL points to a WordPress site.", false)
	}

	routes := make([]string, 0, len(idx.Routes))
	for r := range idx.Routes {
		routes = append(routes, r)
	}
	sort.Strings(routes)
	if len(routes) > 80 {
		routes = routes[:80]
	}
	sort.Strings(idx.Namespaces)

	cm := CapabilityMap{
		URL:               norm,
		SiteName:          idx.Name,
		Namespaces:        idx.Namespaces,
		Routes:            routes,
		DiscoveredPlugins: classifyNamespaces(idx.Namespaces),
	}
	for _, ns := range idx.Namespaces {
		if ns == "wc/store/v1" || ns == "wc/store" {
			cm.WooStoreAPIReady = true
		}
		if ns == "sleek/v1" || ns == "press2app/v1" {
			cm.BridgePluginReady = true
		}
	}
	return cm, nil
}

func probeEndpointWithHeaders(ctx context.Context, client *http.Client, target string) (bool, http.Header) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return false, http.Header{}
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.2")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return false, http.Header{}
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 32*1024))
	return resp.StatusCode >= 200 && resp.StatusCode < 300, resp.Header.Clone()
}

func probeBridgeBootstrap(ctx context.Context, client *http.Client, target string) (string, bool) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", false
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App/0.2")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		return "", false
	}
	var boot struct {
		BridgeVersion    string `json:"bridge_version"`
		APIConfigVersion string `json:"api_config_version"`
	}
	if json.Unmarshal(body, &boot) != nil {
		return "", false
	}
	if boot.BridgeVersion == "" && boot.APIConfigVersion == "" {
		return "", false
	}
	return boot.BridgeVersion, true
}

func classifyNamespaces(namespaces []string) []DiscoveredPlugin {
	out := make([]DiscoveredPlugin, 0, len(namespaces))
	for _, ns := range namespaces {
		lower := strings.ToLower(ns)
		switch {
		case lower == "wp/v2":
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "WordPress Posts & Pages", Category: "core", NativeFit: "Posts, Pages, Categories, Media"})
		case strings.HasPrefix(lower, "wc/store"):
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "WooCommerce Products & Cart", Category: "commerce", NativeFit: "Products, Categories, Cart & Safe Checkout"})
		case strings.HasPrefix(lower, "sleek/") || strings.HasPrefix(lower, "press2app/"):
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "WordPress Companion Plugin", Category: "core", NativeFit: "Customer Login, Checkout Sync, Orders & Push Alerts"})
		case strings.HasPrefix(lower, "acf/"):
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "Advanced Custom Fields (ACF)", Category: "content", NativeFit: "Custom Post Meta & Directory Cards"})
		case strings.HasPrefix(lower, "ldlms/"):
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "LearnDash LMS", Category: "custom", NativeFit: "Courses, Lessons & Progress Screens"})
		case strings.HasPrefix(lower, "tribe/events"):
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "The Events Calendar", Category: "content", NativeFit: "Event Feed & Detail Screens"})
		case strings.HasPrefix(lower, "buddypress/"):
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "BuddyPress Community", Category: "custom", NativeFit: "Activity Feed & Member Profiles"})
		case strings.HasPrefix(lower, "yoast/"):
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "Yoast SEO", Category: "content", NativeFit: "OpenGraph & Rich Share Previews"})
		case strings.HasPrefix(lower, "dokan/") || strings.HasPrefix(lower, "wcfmmp/"):
			out = append(out, DiscoveredPlugin{Namespace: ns, Name: "Multi-Vendor Marketplace", Category: "commerce", NativeFit: "Vendor Storefronts & Listings"})
		default:
			if !strings.HasPrefix(lower, "oembed/") && !strings.HasPrefix(lower, "wp-site-health/") && !strings.HasPrefix(lower, "wp-block-editor/") {
				out = append(out, DiscoveredPlugin{Namespace: ns, Name: ns, Category: "custom", NativeFit: "Auto-mappable via REST / AI Custom Block"})
			}
		}
	}
	return out
}
