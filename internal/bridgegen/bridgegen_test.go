package bridgegen

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
)

func TestBuildAndGenerateBridgeZipSecurityInvariants(t *testing.T) {
	tmp := t.TempDir()
	res, err := GenerateZip(tmp, "")
	if err != nil {
		t.Fatalf("GenerateZip: %v", err)
	}
	if !strings.HasSuffix(res.Path, ZipFileName) {
		t.Fatalf("expected %s suffix, got %s", ZipFileName, res.Path)
	}
	if res.SizeBytes < 2000 || len(res.SHA256) != 64 {
		t.Fatalf("unexpected zip metadata: %+v", res)
	}

	raw, err := os.ReadFile(res.Path)
	if err != nil {
		t.Fatalf("read zip: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("invalid zip archive: %v", err)
	}

	fileMap := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", f.Name, err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read zip entry %s: %v", f.Name, err)
		}
		fileMap[f.Name] = string(b)
	}

	mainPHP, ok := fileMap[PluginSlug+"/sleeklocal-press2app-bridge.php"]
	if !ok {
		t.Fatalf("missing main PHP file in zip; got %v", res.Files)
	}
	shellPHP, ok := fileMap[PluginSlug+"/templates/checkout-shell.php"]
	if !ok {
		t.Fatalf("missing checkout-shell.php template in zip")
	}
	if _, ok := fileMap[PluginSlug+"/LICENSE"]; !ok {
		t.Fatalf("missing LICENSE in zip")
	}

	includeFiles := []string{
		"includes/security.php",
		"includes/auth.php",
		"includes/catalog.php",
		"includes/checkout.php",
		"includes/ugc-contact.php",
		"includes/push-app-only.php",
		"includes/admin-ui.php",
	}
	var allPHPBuilder strings.Builder
	allPHPBuilder.WriteString(mainPHP)
	allPHPBuilder.WriteString("\n")
	for _, rel := range includeFiles {
		body, exists := fileMap[PluginSlug+"/"+rel]
		if !exists {
			t.Fatalf("missing bridge module %s in zip; got %v", rel, res.Files)
		}
		if !strings.HasPrefix(body, "<?php") {
			t.Fatalf("bridge module %s must begin with <?php", rel)
		}
		if strings.Contains(body, "\r\n") {
			t.Fatalf("bridge module %s must use normalized LF line endings in generated zip", rel)
		}
		if !strings.Contains(mainPHP, "'"+rel+"'") {
			t.Fatalf("main loader must require_once %s", rel)
		}
		allPHPBuilder.WriteString(body)
		allPHPBuilder.WriteString("\n")
	}
	allPHP := allPHPBuilder.String()

	// PHP syntax sanity checks: balanced <?php tag, braces, no raw ck_/cs_ secrets, no __return_true on permission_callback.
	if !strings.HasPrefix(mainPHP, "<?php") || !strings.HasPrefix(shellPHP, "<?php") {
		t.Fatal("PHP files must begin with <?php")
	}
	if strings.Contains(allPHP, "'permission_callback' => '__return_true'") ||
		strings.Contains(allPHP, `"permission_callback" => "__return_true"`) ||
		strings.Contains(allPHP, "__return_true") {
		t.Fatal("Bridge plugin MUST NOT use __return_true for permission_callback")
	}

	// Zero ck_/cs_ keys anywhere in zip
	wooSecretRe := regexp.MustCompile(`(?i)\b(ck|cs)_[a-f0-9]{16,}\b`)
	for name, body := range fileMap {
		if ipc.ContainsWooAdminSecret(body) || wooSecretRe.MatchString(body) {
			t.Fatalf("WooCommerce admin key pattern detected in %s", name)
		}
		if strings.Contains(body, "fcm.googleapis.com/fcm/send") {
			t.Fatalf("Legacy FCM endpoint detected in %s", name)
		}
	}

	// Verify every required route, security guard, and feature is present
	mustContain := []string{
		"class_exists( 'WooCommerce' )",
		"bin2hex( random_bytes( 32 ) )",
		"sleek_p2a_jwt_secret",
		"'/bootstrap'",
		"'/auth/login'",
		"sleek_newsletter_subscribe",
		"sleek_back_in_stock_request",
		"WC_Points_Rewards_Manager",
		"woo_wallet",
		"loyalty_points",
		"'/auth/register'",
		"'/auth/refresh'",
		"'/auth/logout'",
		"'/account'",
		"'/checkout/session'",
		"'/barcode/(?P<sku>",
		"'/ugc/report'",
		"'/push/register'",
		"random_bytes( 32 )",
		"delete_transient",
		"wc_get_checkout_url()",
		"wp_safe_redirect(",
		"sleek_p2a_checkout_shell_head_css",
		"woocommerce_thankyou",
		"window.SleekBridge.postMessage",
		"Mobile App",
		"administrator",
		"shop_manager",
		"$wpdb->prepare(",
		"_sku",
		"fcm.googleapis.com/v1/projects/",
		"exp.host/--/api/v2/push/send",
		"apple-app-site-association",
		"assetlinks.json",
		"sleek_p2a_app_only_mode",
		"sleek_delete_account",
		"web_delete_account_url",
		"sleek_p2a_render_web_delete_account_page",
		"sleek_p2a_web_delete_account",
		"304",
		"ETag",
	}
	for _, needle := range mustContain {
		if !strings.Contains(allPHP, needle) {
			t.Fatalf("expected bridge PHP to contain %q", needle)
		}
	}
	if !strings.Contains(shellPHP, "wc_get_checkout_url") {
		t.Fatal("checkout-shell.php must redirect fallback callers to wc_get_checkout_url()")
	}

	// Bridge security hardening checks:
	// 1. Refresh route must NOT revoke stored refresh token on unauthenticated mismatch (prevents logout DoS).
	refreshStart := strings.Index(allPHP, "function sleek_p2a_route_auth_refresh(")
	refreshEnd := strings.Index(allPHP, "function sleek_p2a_route_auth_logout(")
	if refreshStart < 0 || refreshEnd <= refreshStart {
		t.Fatal("could not locate sleek_p2a_route_auth_refresh function bounds")
	}
	refreshBody := allPHP[refreshStart:refreshEnd]
	if strings.Contains(refreshBody, "sleek_p2a_revoke_refresh_token(") {
		t.Fatal("sleek_p2a_route_auth_refresh MUST NOT revoke stored refresh token on mismatched guess (logout DoS)")
	}

	// 2. Single-use checkout handoff & wp_set_auth_cookie() must run on template_redirect and 303 PRG onto real wc_get_checkout_url().
	if !strings.Contains(allPHP, "add_action( 'template_redirect', 'sleek_p2a_checkout_redeem_handoff'") {
		t.Fatal("checkout handoff redemption must hook template_redirect before headers are sent")
	}
	if strings.Contains(allPHP, "add_filter( 'template_include'") {
		t.Fatal("checkout handoff must NOT override template_include; it must 303 PRG redirect onto wc_get_checkout_url()")
	}

	// 3. Admin settings JSON validation + /.well-known served via wp_json_encode()
	if !strings.Contains(allPHP, "sleek_p2a_validate_optional_json") || !strings.Contains(allPHP, "notice-error") {
		t.Fatal("admin settings must validate aasa_json, assetlinks_json, and ota_layout with json_decode and show notice-error")
	}
	wkStart := strings.Index(allPHP, "function sleek_p2a_serve_well_known(")
	wkEnd := strings.Index(allPHP, "add_action( 'init', 'sleek_p2a_serve_well_known'")
	if wkStart < 0 || wkEnd <= wkStart {
		t.Fatal("could not locate sleek_p2a_serve_well_known")
	}
	if !strings.Contains(allPHP[wkStart:wkEnd], "wp_json_encode(") {
		t.Fatal("sleek_p2a_serve_well_known must serve validated JSON via wp_json_encode()")
	}

	// Verify deterministic zip bytes
	b1, _, err := BuildZipBytes()
	if err != nil {
		t.Fatal(err)
	}
	b2, _, err := BuildZipBytes()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b1, b2) {
		t.Fatal("BuildZipBytes must be deterministic")
	}
}

func TestInstallToLocalPressSiteAndPathValidation(t *testing.T) {
	tmp := t.TempDir()
	pressHome := filepath.Join(tmp, "press-data")
	siteDir := filepath.Join(pressHome, "sites", "demo-shop")
	pluginsDir := filepath.Join(siteDir, "public", "wp-content", "plugins")
	if err := os.MkdirAll(pluginsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `slug = "demo-shop"
port = 8089
domain = "demo-shop.test"
https_enabled = true
`
	if err := os.WriteFile(filepath.Join(siteDir, "sleek.site.toml"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	ptrPath := filepath.Join(tmp, "press-home.toml")
	if err := os.WriteFile(ptrPath, []byte(`home = "`+strings.ReplaceAll(pressHome, `\`, `\\`)+`"`), 0o600); err != nil {
		t.Fatal(err)
	}

	old := wpbridge.PressPointerPathOverride
	wpbridge.PressPointerPathOverride = ptrPath
	defer func() { wpbridge.PressPointerPathOverride = old }()

	// Reject traversal slug
	if _, err := InstallToLocalPressSite("../evil"); err == nil {
		t.Fatal("expected traversal slug to be rejected")
	}

	// Valid local install
	res, err := InstallToLocalPressSite("demo-shop")
	if err != nil {
		t.Fatalf("InstallToLocalPressSite: %v", err)
	}
	expectedMain := filepath.Join(pluginsDir, PluginSlug, "sleeklocal-press2app-bridge.php")
	if _, err := os.Stat(expectedMain); err != nil {
		t.Fatalf("expected installed plugin file %s: %v", expectedMain, err)
	}
	for _, rel := range []string{
		"includes/security.php",
		"includes/auth.php",
		"includes/catalog.php",
		"includes/checkout.php",
		"includes/ugc-contact.php",
		"includes/push-app-only.php",
		"includes/admin-ui.php",
	} {
		incPath := filepath.Join(pluginsDir, PluginSlug, filepath.FromSlash(rel))
		if _, err := os.Stat(incPath); err != nil {
			t.Fatalf("expected installed bridge module %s: %v", incPath, err)
		}
	}
	if res.PressSlug != "demo-shop" || len(res.FilesWritten) < 11 {
		t.Fatalf("unexpected install result: %+v", res)
	}
}

func readBridgeMainPHP(t *testing.T) string {
	t.Helper()
	b, _, err := BuildZipBytes()
	if err != nil {
		t.Fatalf("BuildZipBytes: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	byName := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		byName[f.Name] = string(raw)
	}
	ordered := []string{
		PluginSlug + "/sleeklocal-press2app-bridge.php",
		PluginSlug + "/includes/security.php",
		PluginSlug + "/includes/auth.php",
		PluginSlug + "/includes/catalog.php",
		PluginSlug + "/includes/checkout.php",
		PluginSlug + "/includes/ugc-contact.php",
		PluginSlug + "/includes/push-app-only.php",
		PluginSlug + "/includes/admin-ui.php",
	}
	var out strings.Builder
	for _, name := range ordered {
		body, ok := byName[name]
		if !ok {
			t.Fatalf("expected %s in generated bridge zip", name)
		}
		out.WriteString(strings.ReplaceAll(body, "\r\n", "\n"))
		out.WriteString("\n")
	}
	return out.String()
}

// Regression test for _sleek_user_id param spoofing must be impossible.
func TestBridgeCheckoutSessionIgnoresSpoofedUserID(t *testing.T) {
	mainPHP := readBridgeMainPHP(t)

	forbidden := []string{
		"$request->set_param( '_sleek_user_id'",
		"$request->get_param( '_sleek_user_id'",
		"$request->set_param( '_sleek_cart_token'",
		"$request->get_param( '_sleek_cart_token'",
	}
	for _, bad := range forbidden {
		if strings.Contains(mainPHP, bad) {
			t.Fatalf("bridge PHP still uses spoofable request param %q", bad)
		}
	}

	required := []string{
		"function sleek_p2a_reset_request_auth_state()",
		"function sleek_p2a_set_auth_user_id(",
		"function sleek_p2a_get_auth_user_id()",
		"0 === strpos( strtolower( $k ), '_sleek_' )",
		"'auth_verified' => ( $user_id > 0 )",
		"if ( $session_uid > 0 && ! empty( $session['auth_verified'] ) )",
	}
	for _, req := range required {
		if !strings.Contains(mainPHP, req) {
			t.Fatalf("missing required guard %q", req)
		}
	}

	// Verify every permission callback resets auth state at entry.
	permFns := []string{
		"function sleek_p2a_perm_public_readonly(",
		"function sleek_p2a_perm_auth_public_post(",
		"function sleek_p2a_perm_auth_refresh(",
		"function sleek_p2a_perm_contact_post(",
		"function sleek_p2a_perm_jwt_auth(",
		"function sleek_p2a_perm_jwt_or_cart_token(",
		"function sleek_p2a_perm_push_register(",
		"function sleek_p2a_perm_ugc_report(",
	}
	for _, sig := range permFns {
		idx := strings.Index(mainPHP, sig)
		if idx < 0 {
			t.Fatalf("missing permission callback %s", sig)
		}
		snippet := mainPHP[idx : idx+220]
		if !strings.Contains(snippet, "sleek_p2a_reset_request_auth_state();") {
			t.Fatalf("permission callback %s must call sleek_p2a_reset_request_auth_state() at start", sig)
		}
	}
}

// Regression test.
func TestBridgeSecurityHardeningRegressions(t *testing.T) {
	mainPHP := readBridgeMainPHP(t)

	checks := []struct {
		id     string
		needle string
	}{
		{"", "woocommerce_enable_myaccount_registration"},
		{"-push", "sleek_p2a_user_push_tokens"},
		{"-push-guest", "sleek_p2a_guest_push_tokens"},
		{"-ugc", "is_user_logged_in() && $nonce && wp_verify_nonce("},
		{"/-atomic", "function sleek_p2a_claim_checkout_session("},
		{"/-wpdb-delete", "$wpdb->delete("},
		{"/-410", "sleek_p2a_checkout_abort( 410,"},
		{"-origin", "HTTP_ORIGIN"},
		{"-delete-rl", "sleek_p2a_rate_limit_check( 'delete_account_u_' . $user_id, 5, 900, 'u:' . $user_id )"},
		{"-ip-filter", "apply_filters( 'sleek_p2a_client_ip', $resolved )"},
		{"-iss", "sleek_invalid_issuer"},
		{"-nbf", "sleek_token_not_yet_valid"},
		{"-ver", "sleek_p2a_token_version"},
		{"-multi-refresh", "sleek_p2a_refresh_tokens"},
		{"-woo-gate", "if ( sleek_p2a_woo_active() && isset( $_GET['sleek_checkout'] )"},
		{"-subdir", "function sleek_p2a_relative_request_path()"},
	}
	for _, tc := range checks {
		if !strings.Contains(mainPHP, tc.needle) {
			t.Fatalf("%s regression: missing %q in sleeklocal-press2app-bridge.php", tc.id, tc.needle)
		}
	}
}

// Regression test for GenerateZip refuses to overwrite an existing arbitrary.zip file.
func TestBridgeGenerateRefusesOverwriteForeignZip(t *testing.T) {
	tmp := t.TempDir()
	foreignZip := filepath.Join(tmp, "user-backup.zip")
	if err := os.WriteFile(foreignZip, []byte("precious-user-backup"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateZip(foreignZip, ""); err == nil {
		t.Fatal("GenerateZip overwrote an existing foreign.zip file")
	}
	raw, _ := os.ReadFile(foreignZip)
	if string(raw) != "precious-user-backup" {
		t.Fatal("foreign zip content was modified")
	}
	// Overwriting an existing sleeklocal-press2app-bridge.zip IS allowed.
	bridgeZip := filepath.Join(tmp, ZipFileName)
	if _, err := GenerateZip(bridgeZip, ""); err != nil {
		t.Fatalf("first GenerateZip failed: %v", err)
	}
	if _, err := GenerateZip(bridgeZip, ""); err != nil {
		t.Fatalf("re-generating %s should succeed, got %v", ZipFileName, err)
	}
}

// Regression test for Bridge security, routes, and anti-cache headers:
// Verifies anti-cache headers, normalized variations endpoint, full customer account/order routes,
// strict named permission_callback on every route, IDOR ownership checks, strict profile allowlist,
// and WAF-safe POST /account/delete alias.
func TestBridgeMilestone45RoutesSecurityAndHeaders(t *testing.T) {
	mainPHP := readBridgeMainPHP(t)

	// 1. Every register_rest_route block must use a named sleek_p2a_perm_* permission_callback (never __return_true or closure)
	regCount := strings.Count(mainPHP, "register_rest_route(")
	permMatches := regexp.MustCompile(`'permission_callback'\s*=>\s*'sleek_p2a_perm_[a-z_]+'`).FindAllString(mainPHP, -1)
	if regCount < 16 {
		t.Fatalf("expected at least 16 registered Bridge routes, got %d", regCount)
	}
	// Note: /account/profile registers 2 method blocks (GET + EDITABLE) inside 1 register_rest_route call.
	if len(permMatches) < regCount+1 {
		t.Fatalf("expected every route handler to declare a named sleek_p2a_perm_* callback: routes=%d, named_perms=%d", regCount, len(permMatches))
	}
	if strings.Contains(mainPHP, "__return_true") {
		t.Fatal("Bridge PHP must never contain __return_true")
	}

	// 2. Anti-cache poisoning headers on dynamic routes
	for _, needle := range []string{
		"function sleek_p2a_nocache_headers(",
		"Cache-Control', 'no-store, no-cache, must-revalidate, max-age=0'",
		"Pragma', 'no-cache'",
		"X-LiteSpeed-Cache-Control', 'no-cache'",
		"add_filter( 'rest_post_dispatch', 'sleek_p2a_rest_post_dispatch_nocache'",
	} {
		if !strings.Contains(mainPHP, needle) {
			t.Fatalf("missing anti-cache guard %q", needle)
		}
	}

	// 3. New routes & edge-case guards
	required := []string{
		"'/auth/forgot-password'",
		"'/account/delete'",
		"'/account/profile'",
		"'/account/orders'",
		"'/account/orders/(?P<id>\\d+)'",
		"'/account/orders/(?P<id>\\d+)/cancel'",
		"'/account/downloads'",
		"'/products/(?P<id>\\d+)/variations'",
		"retrieve_password(",
		"function sleek_p2a_allowed_billing_fields()",
		"function sleek_p2a_allowed_shipping_fields()",
		"(int) $order->get_customer_id() !== $uid",
		"'status' => 409",
		"'X-WP-Total'",
		"'X-WP-TotalPages'",
		"wc_get_customer_available_downloads(",
		"'parent' === $raw_manage_stock",
		"$variation->get_manage_stock();",
		"'publish' !== $post->post_status",
		"html_entity_decode(",
	}
	for _, needle := range required {
		if !strings.Contains(mainPHP, needle) {
			t.Fatalf("Bridge missing required route or guard: %q", needle)
		}
	}

	// 4. Profile update must strictly allowlist fields and NEVER assign role/capabilities/user_pass
	profStart := strings.Index(mainPHP, "function sleek_p2a_route_account_profile_update(")
	profEnd := strings.Index(mainPHP, "function sleek_p2a_route_account_orders(")
	if profStart < 0 || profEnd <= profStart {
		t.Fatal("could not locate sleek_p2a_route_account_profile_update bounds")
	}
	profBody := mainPHP[profStart:profEnd]
	for _, forbidden := range []string{"'role'", "'capabilities'", "'user_pass'", "set_role("} {
		if strings.Contains(profBody, forbidden) {
			t.Fatalf("profile update handler must NEVER touch privileged field %q", forbidden)
		}
	}
}

// Regression test for Bridge checkout session, auth, and security invariants:
// Verifies cross-UA checkout, strict allowlists, and token/nonce guards.
func TestBridgeKiroSecurityRegressions(t *testing.T) {
	mainPHP := readBridgeMainPHP(t)

	// Cross-User-Agent checkout MUST NOT abort on UA hash mismatch.
	for _, forbidden := range []string{
		"Checkout Session Mismatch",
		"hash_equals( $expected_ua, $req_ua_hash)",
		"'ua_hash'",
	} {
		if strings.Contains(mainPHP, forbidden) {
			t.Fatalf("checkout handoff still contains brittle UA check %q", forbidden)
		}
	}

	// Required guards across..034
	required := []struct {
		id     string
		needle string
	}{
		{"-hydrate", "function sleek_p2a_hydrate_wc_cart("},
		{"-init-session", "WC()->initialize_session()"},
		{"-load-cart", "wc_load_cart()"},
		{"-empty-cart", "WC()->cart->empty_cart( true )"},
		{"-add-to-cart", "WC()->cart->add_to_cart("},
		{"-apply-coupon", "WC()->cart->apply_coupon("},
		{"-calc-totals", "WC()->cart->calculate_totals()"},
		{"-merge-route", "'/cart/merge'"},
		{"-merge-hook", "add_action( 'sleek_merge_guest_cart', 'sleek_p2a_handle_merge_guest_cart'"},
		{"-refresh-bucket", "function sleek_p2a_perm_auth_refresh("},
		{"-proxy-mode", "sleek_p2a_proxy_mode"},
		{"-cache-incr", "wp_cache_incr("},
		{"-cancel-filter", "woocommerce_valid_order_statuses_for_cancel"},
		{"-has-status", "$order->has_status( $valid_statuses )"},
		{"-edit-posts", "user_can( $user, 'edit_posts' )"},
		{"-parent-visible", "$parent->is_visible()"},
		{"-password-check", "post_password_required("},
		{"-donotcache", "define( 'DONOTCACHEPAGE', true )"},
		{"-nocache-headers", "nocache_headers()"},
		{"-litespeed", "X-LiteSpeed-Cache-Control: no-cache"},
		{"-is-checkout", "is_checkout()"},
		{"-order-received", "is_wc_endpoint_url( 'order-received' )"},
		{"-order-pay", "is_wc_endpoint_url( 'order-pay' )"},
		{"-wc-api", "'/wc-api/'"},
		{"-signed-shell", "sleek_p2a_sign_app_shell_cookie"},
		{"-verify-shell", "sleek_p2a_verify_app_shell_cookie"},
		{"-guest-wipe", "wp_clear_auth_cookie()"},
		{"-session-destroy", "WP_Session_Tokens::get_instance("},
		{"-bearer-401", "sleek_p2a_request_has_bearer_header("},
		{"-app-only-403", "status_header( 403 )"},
		{"-app-only-noindex", "X-Robots-Tag: noindex, nofollow, noarchive"},
		{"-inquiry-cpt", "'sleek_p2a_inquiry'"},
		{"-async-push", "as_enqueue_async_action("},
		{"-ipv6-cidr", "inet_pton("},
		{"-atomic-sql-rl", "ON DUPLICATE KEY UPDATE"},
		{"-batched-anon", "sleek_p2a_anonymize_customer_orders("},
		{"-ugc-uuid", "wp_generate_uuid4()"},
		{"-ugc-hold", "wp_set_comment_status("},
		{"-push-validate", "function sleek_p2a_is_valid_push_token("},
		{"-order-push", "add_action( 'woocommerce_order_status_changed', 'sleek_p2a_on_order_status_changed'"},
		{"-ugc-table", "sleek_p2a_ugc_moderate"},
		{"-resolve-url", "'/resolve-url'"},
		{"-contact", "'/contact'"},
		{"-wp-login", "do_action( 'wp_login', $user->user_login, $user )"},
		{"-2fa", "function sleek_p2a_user_has_2fa_enabled("},
		{"-woo-customer", "wc_create_new_customer("},
		{"-rotated-hashes", "sleek_p2a_rotated_refresh_hashes"},
		{"-reuse-handler", "function sleek_p2a_handle_refresh_reuse("},
		{"-reused-err", "sleek_refresh_reused"},
		{"-order-received-ep", "woocommerce_checkout_order_received_endpoint"},
	}
	for _, tc := range required {
		if !strings.Contains(mainPHP, tc.needle) {
			t.Fatalf("%s regression: missing %q in sleeklocal-press2app-bridge.php", tc.id, tc.needle)
		}
	}

	// Registration must NOT leak email existence via 409 sleek_email_exists.
	if strings.Contains(mainPHP, "sleek_email_exists") {
		t.Fatal("registration still leaks email existence via sleek_email_exists")
	}
}

func TestBridgeProxyCheckoutAuthAndCommentsHardening(t *testing.T) {
	mainPHP := readBridgeMainPHP(t)

	// 1. Proxy allowlist must fail CLOSED when empty, walk X-Forwarded-For right-to-left, and warn in WP-Admin.
	allowStart := strings.Index(mainPHP, "function sleek_p2a_ip_in_allowlist(")
	allowEnd := strings.Index(mainPHP, "function sleek_p2a_get_client_ip(")
	if allowStart < 0 || allowEnd <= allowStart {
		t.Fatal("could not locate sleek_p2a_ip_in_allowlist bounds")
	}
	allowBody := mainPHP[allowStart:allowEnd]
	if !strings.Contains(allowBody, "if ( empty( $clean ) ) {\n\t\treturn false;") {
		t.Fatal("sleek_p2a_ip_in_allowlist must fail CLOSED (return false) when allowlist is empty")
	}
	for _, needle := range []string{
		"array_reverse( $xff_parts )",
		"function sleek_p2a_proxy_allowlist_admin_notice()",
		"function sleek_p2a_cleanup_expired_rate_limits()",
		"sleek_p2a_cleanup_rl_cron",
		"CAST(option_value AS UNSIGNED) < %d",
		"sleek_p2a_rate_limit_check( 'auth_refresh_ip', 120, 60 )",
		"sleek_p2a_rate_limit_check( 'auth_refresh_tok', 60, 60",
	} {
		if !strings.Contains(mainPHP, needle) {
			t.Fatalf("bridge proxy/rate-limit hardening missing %q", needle)
		}
	}

	// 2. Checkout handoff: strict POST-only redemption, expire sleek_handoff_token cookie, rate limit,
	// Origin "null" + configured CORS support, signed-only attribution, and JSON_HEX_TAG | JSON_HEX_AMP.
	chkStart := strings.Index(mainPHP, "function sleek_p2a_checkout_redeem_handoff(")
	chkEnd := strings.Index(mainPHP, "add_action( 'template_redirect', 'sleek_p2a_checkout_redeem_handoff'")
	if chkStart < 0 || chkEnd <= chkStart {
		t.Fatal("could not locate sleek_p2a_checkout_redeem_handoff bounds")
	}
	chkBody := mainPHP[chkStart:chkEnd]
	if strings.Contains(chkBody, "elseif ( isset( $_COOKIE['sleek_handoff_token'] ) )") {
		t.Fatal("checkout handoff must not redeem tokens from GET/cookie fallback")
	}
	for _, needle := range []string{
		"if ( 'POST' !== $req_method )",
		"unset( $_COOKIE['sleek_handoff_token'] )",
		"sleek_p2a_rate_limit_check( 'checkout_handoff', 30, 60 )",
		"'null' !== strtolower( $raw_origin )",
		"sleek_p2a_allowed_checkout_origins",
	} {
		if !strings.Contains(chkBody, needle) {
			t.Fatalf("checkout handoff missing required guard %q", needle)
		}
	}

	attrStart := strings.Index(mainPHP, "function sleek_p2a_stamp_order_attribution(")
	attrEnd := strings.Index(mainPHP, "add_action( 'woocommerce_checkout_create_order'")
	if attrStart < 0 || attrEnd <= attrStart {
		t.Fatal("could not locate sleek_p2a_stamp_order_attribution bounds")
	}
	attrBody := mainPHP[attrStart:attrEnd]
	if strings.Contains(attrBody, "$_GET['sleek_app_shell']") || strings.Contains(attrBody, "$_GET['sleek_checkout']") {
		t.Fatal("order attribution must not trust unsigned $_GET parameters")
	}
	if !strings.Contains(mainPHP, "wp_json_encode( $payload, JSON_HEX_TAG | JSON_HEX_AMP )") {
		t.Fatal("thankyou bridge script must pass JSON_HEX_TAG | JSON_HEX_AMP to wp_json_encode")
	}

	// 3. Apache auth header fallback, safe register explode + username collision retry, CORS headers,
	// 8-second refresh rotation grace window, cart_merged flag, currency_minor_unit, and /comments route.
	if strings.Contains(mainPHP, "current( explode(") {
		t.Fatal("auth register must not call current( explode(...) )")
	}
	for _, needle := range []string{
		"REDIRECT_HTTP_AUTHORIZATION",
		"username_exists( $candidate_user )",
		"'cart_merged'   => $cart_merged",
		"function sleek_p2a_record_refresh_grace(",
		"function sleek_p2a_find_refresh_grace(",
		"rest_allowed_cors_headers",
		"rest_exposed_cors_headers",
		"'Cart-Token'",
		"'If-None-Match'",
		"'ETag'",
		"'Nonce'",
		"'X-WP-Total'",
		"'currency_minor_unit'",
		"'/comments'",
		"function sleek_p2a_perm_comment_post(",
		"function sleek_p2a_route_comments_create(",
		"wp_insert_comment(",
		"function sleek_p2a_etag_matches(",
		"0 === stripos( $t, 'W/' )",
		"if ( ! $product || ! $product->is_visible() )",
		"$allowed_types = array( 'comment', 'post', 'product', 'review', 'user', 'other' )",
		"$pending_reports = array()",
		"$max_bytes = 65536",
		"function sleek_p2a_current_request_path()",
		"function sleek_p2a_count_completed_orders(",
		"'completed_orders_count' => sleek_p2a_count_completed_orders(",
	} {
		if !strings.Contains(mainPHP, needle) {
			t.Fatalf("bridge auth/CORS/comments hardening missing %q", needle)
		}
	}
	if strings.Contains(mainPHP, "wp_generate_password(") {
		t.Fatal("bridge PHP should generate JWT secrets via bin2hex(random_bytes(32)), not filterable wp_generate_password")
	}
	if strings.Contains(mainPHP, "strtok(") {
		t.Fatal("bridge PHP should parse REQUEST_URI path via wp_parse_url(..., PHP_URL_PATH), not strtok")
	}
	// Verify 2FA is enforced on /auth/login, /auth/refresh, and web delete-account page.
	if strings.Count(mainPHP, "sleek_p2a_user_has_2fa_enabled(") < 4 {
		t.Fatalf("expected sleek_p2a_user_has_2fa_enabled enforced across login, refresh, and web delete account")
	}
}

func TestBridgeProductDetailAndReviewEndpoints(t *testing.T) {
	mainPHP := readBridgeMainPHP(t)

	// Verify /products/{id}/detail route and fields
	for _, needle := range []string{
		"'/products/(?P<id>\\d+)/detail'",
		"function sleek_p2a_route_product_detail(",
		"'additional_info'",
		"'rating_counts'",
		"'reviews_allowed'",
		"'upsell_ids'",
		"'cross_sell_ids'",
		"'related_ids'",
		"wc_get_related_products(",
		"wp_kses_post(",
		"'description_html'",
		"'short_description_html'",
		"'price_range'",
		"apply_filters( 'sleek_prepare_product_detail'",
		"$attr->get_visible()",
	} {
		if !strings.Contains(mainPHP, needle) {
			t.Fatalf("Bridge /detail endpoint missing %q", needle)
		}
	}

	// Verify /products/{id}/reviews route, permission callback, 5/hr rate limit, validation, and verified buyer checks
	for _, needle := range []string{
		"'/products/(?P<id>\\d+)/reviews'",
		"function sleek_p2a_perm_review_post(",
		"function sleek_p2a_route_product_review_create(",
		"sleek_p2a_rate_limit_check( 'review_post_u_' . (int) $user->ID, 5, 3600, 'u:' . (int) $user->ID )",
		"sleek_p2a_rate_limit_check( 'review_post_guest', 5, 3600 )",
		"get_option( 'comment_registration'",
		"get_option( 'woocommerce_review_rating_verification_required'",
		"wc_customer_bought_product(",
		"get_option( 'comment_moderation'",
		"'comment_type'         => 'review'",
		"update_comment_meta( (int) $comment_id, 'rating'",
		"update_comment_meta( (int) $comment_id, 'verified'",
		"sleek_p2a_nocache_headers(",
	} {
		if !strings.Contains(mainPHP, needle) {
			t.Fatalf("Bridge POST /reviews endpoint missing %q", needle)
		}
	}

	// Confirm sleek_p2a_perm_review_post resets auth state at entry and blocks forbidden query auth
	idx := strings.Index(mainPHP, "function sleek_p2a_perm_review_post(")
	if idx < 0 {
		t.Fatal("missing sleek_p2a_perm_review_post")
	}
	snippet := mainPHP[idx : idx+240]
	if !strings.Contains(snippet, "sleek_p2a_reset_request_auth_state();") {
		t.Fatal("sleek_p2a_perm_review_post must call sleek_p2a_reset_request_auth_state() at start")
	}
	if !strings.Contains(snippet, "sleek_p2a_has_forbidden_query_auth(") {
		t.Fatal("sleek_p2a_perm_review_post must reject forbidden query auth")
	}
}

func TestBridgeOrderKeyIDORAndReviewVerificationGuards(t *testing.T) {
	mainPHP := readBridgeMainPHP(t)

	// Order-received thankyou and footer bridges must verify key_is_valid and customer ownership before printing order_key.
	tyStart := strings.Index(mainPHP, "function sleek_p2a_woocommerce_thankyou_bridge(")
	tyEnd := strings.Index(mainPHP, "add_action( 'wp_footer', 'sleek_p2a_footer_order_received_bridge'")
	if tyStart < 0 || tyEnd <= tyStart {
		t.Fatal("could not locate thankyou / footer order_received bridge bounds")
	}
	tyBody := mainPHP[tyStart:tyEnd]
	for _, needle := range []string{
		"function_exists( 'wc_get_order' )",
		"is_a( $order, 'WC_Order' )",
		"key_is_valid",
		"get_customer_id()",
		"current_user_can( 'view_order'",
	} {
		if strings.Count(tyBody, needle) < 2 {
			t.Fatalf("expected both thankyou and footer bridges to guard %q, found %d times", needle, strings.Count(tyBody, needle))
		}
	}

	// Product review creation must never call wc_customer_bought_product() for unauthenticated guests
	// and must enforce global reviews enabled + moderation when a guest uses an existing registered email.
	revStart := strings.Index(mainPHP, "function sleek_p2a_route_product_review_create(")
	revEnd := strings.Index(mainPHP, "function sleek_p2a_route_barcode_lookup(")
	if revStart < 0 || revEnd <= revStart {
		t.Fatal("could not locate sleek_p2a_route_product_review_create bounds")
	}
	revBody := mainPHP[revStart:revEnd]
	for _, needle := range []string{
		"wc_reviews_enabled",
		"if ( $verification_required && $uid <= 0 )",
		"if ( $uid > 0 && function_exists( 'wc_customer_bought_product' ) )",
		"email_exists( $author_email )",
		"'trash' === $approved",
	} {
		if !strings.Contains(revBody, needle) {
			t.Fatalf("product review creation missing required guard %q", needle)
		}
	}

	// Refresh rotation grace must use encrypted per-user meta (_sleek_p2a_rfg) and never plaintext wp_options transients.
	if strings.Contains(mainPHP, "sleek_rfg_") {
		t.Fatal("refresh rotation grace must not store plaintext tokens in sleek_rfg_* transients")
	}
	for _, needle := range []string{
		"_sleek_p2a_rfg",
		"openssl_encrypt(",
		"aes-256-gcm",
		"is_object( $wallet_obj->wallet )",
		"catch ( Throwable $e )",
		"is_numeric( $raw_bal )",
		"'' !== (string) $post->post_password",
		"auth_login_acct",
		"auth_checkout",
		"'edit_post'              => 'manage_options'",
	} {
		if !strings.Contains(mainPHP, needle) {
			t.Fatalf("bridge hardening missing %q", needle)
		}
	}
}
