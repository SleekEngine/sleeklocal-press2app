<?php
/**
 * Plugin Name:       SleekLocal Press2App Bridge
 * Plugin URI:        https://github.com/SleekEngine/sleeklocal-press2app
 * Description:       Hardened, zero-bloat MIT companion bridge for SleekLocal Press2App native mobile apps. Provides short-lived HS256 JWT auth with rotating refresh tokens, ETag bootstrap, 60-second single-use headerless checkout handoff, safe Delete Account, prepared SKU barcode lookup, UGC reporting, PII-safe FCM HTTP v1 / Expo Push registration, .well-known deep links, and optional App-Only Mode.
 * Version:           1.0.0
 * Requires at least: 6.2
 * Requires PHP:      7.4
 * Author:            SleekEngine
 * License:           MIT
 * License URI:       https://opensource.org/licenses/MIT
 * Text Domain:       sleeklocal-press2app-bridge
 */

if ( ! defined( 'ABSPATH' ) ) {
	exit;
}

define( 'SLEEK_P2A_VERSION', '1.0.0' );
define( 'SLEEK_P2A_PLUGIN_DIR', plugin_dir_path( __FILE__ ) );
define( 'SLEEK_P2A_JWT_TTL', 900 );       // 15 minutes short-lived access token
define( 'SLEEK_P2A_REFRESH_TTL', 2592000 ); // 30 days rotating refresh token
define( 'SLEEK_P2A_CHECKOUT_TTL', 60 );   // 60 seconds single-use checkout handoff

/**
 * Activation: generate high-entropy HS256 JWT secret with autoload = false.
 */
function sleek_p2a_activate() {
	if ( ! get_option( 'sleek_p2a_jwt_secret' ) ) {
		add_option( 'sleek_p2a_jwt_secret', wp_generate_password( 64, true, true ), '', 'no' );
	}
	if ( ! get_option( 'sleek_p2a_api_config_version' ) ) {
		add_option( 'sleek_p2a_api_config_version', '1', '', 'no' );
	}
}
register_activation_hook( __FILE__, 'sleek_p2a_activate' );

/**
 * Retrieve signing secret safely (never falls back to static hardcoded secret).
 */
function sleek_p2a_get_jwt_secret() {
	$secret = get_option( 'sleek_p2a_jwt_secret', '' );
	if ( ! is_string( $secret ) || strlen( $secret ) < 32 ) {
		$secret = wp_generate_password( 64, true, true );
		update_option( 'sleek_p2a_jwt_secret', $secret, false );
	}
	return $secret;
}

/**
 * Safe check for active WooCommerce without ever fataling WordPress.
 */
function sleek_p2a_woo_active() {
	return class_exists( 'WooCommerce' );
}

/**
 * Decode HTML entities cleanly for mobile JSON payloads (zero raw &#8217; or &amp;).
 */
function sleek_p2a_decode_label( $raw ) {
	if ( ! is_string( $raw ) && ! is_numeric( $raw ) ) {
		return '';
	}
	return html_entity_decode( (string) $raw, ENT_QUOTES | ENT_HTML5, 'UTF-8' );
}

/**
 * Apply anti-cache poisoning headers on all dynamic user/session/cart/checkout responses
 * so Cloudflare, LiteSpeed Cache, Varnish, and WP Rocket never cache private JSON.
 */
function sleek_p2a_nocache_headers( WP_REST_Response $res ) {
	$res->header( 'Cache-Control', 'no-store, no-cache, must-revalidate, max-age=0' );
	$res->header( 'Pragma', 'no-cache' );
	$res->header( 'X-LiteSpeed-Cache-Control', 'no-cache' );
	return $res;
}

/**
 * Defense-in-depth: guarantee no-store / LiteSpeed no-cache on dynamic Bridge routes even for WP_Error responses.
 */
function sleek_p2a_rest_post_dispatch_nocache( $result, $server, $request ) {
	if ( ! ( $result instanceof WP_REST_Response ) || ! ( $request instanceof WP_REST_Request ) ) {
		return $result;
	}
	$route = (string) $request->get_route();
	if ( 0 !== strpos( $route, '/sleek/v1/' ) ) {
		return $result;
	}
	foreach ( array( '/sleek/v1/auth/', '/sleek/v1/account', '/sleek/v1/checkout/', '/sleek/v1/cart/', '/sleek/v1/push/', '/sleek/v1/ugc/', '/sleek/v1/contact' ) as $dyn_prefix ) {
		if ( 0 === strpos( $route, $dyn_prefix ) ) {
			return sleek_p2a_nocache_headers( $result );
		}
	}
	return $result;
}
add_filter( 'rest_post_dispatch', 'sleek_p2a_rest_post_dispatch_nocache', 20, 3 );

/**
 * Guarantee HTML pages (web delete-account form, checkout handoff, abort pages) are never cached by
 * LiteSpeed, WP Rocket, Cloudflare APO, or reverse proxies so nonces and handoffs never go stale.
 */
function sleek_p2a_send_html_nocache_headers() {
	if ( ! defined( 'DONOTCACHEPAGE' ) ) {
		define( 'DONOTCACHEPAGE', true );
	}
	if ( ! headers_sent() ) {
		nocache_headers();
		header( 'Cache-Control: no-store, no-cache, must-revalidate, max-age=0', true );
		header( 'Pragma: no-cache', true );
		header( 'X-LiteSpeed-Cache-Control: no-cache', true );
	}
}

/**
 * Request-scoped authenticated identity (NEVER stored in or read from WP_REST_Request params).
 */
$GLOBALS['sleek_p2a_auth_user_id']    = 0;
$GLOBALS['sleek_p2a_auth_cart_token'] = '';

function sleek_p2a_reset_request_auth_state() {
	$GLOBALS['sleek_p2a_auth_user_id']    = 0;
	$GLOBALS['sleek_p2a_auth_cart_token'] = '';
}

function sleek_p2a_set_auth_user_id( $uid ) {
	$GLOBALS['sleek_p2a_auth_user_id'] = max( 0, (int) $uid );
}

function sleek_p2a_get_auth_user_id() {
	return isset( $GLOBALS['sleek_p2a_auth_user_id'] ) ? max( 0, (int) $GLOBALS['sleek_p2a_auth_user_id'] ) : 0;
}

function sleek_p2a_set_auth_cart_token( $token ) {
	$GLOBALS['sleek_p2a_auth_cart_token'] = sanitize_text_field( (string) $token );
}

function sleek_p2a_get_auth_cart_token() {
	return isset( $GLOBALS['sleek_p2a_auth_cart_token'] ) ? (string) $GLOBALS['sleek_p2a_auth_cart_token'] : '';
}

/**
 * Reject forbidden query-string auth tokens and internal _sleek_* parameter overrides globally.
 */
function sleek_p2a_has_forbidden_query_auth( WP_REST_Request $request ) {
	$query = (array) $request->get_query_params();
	foreach ( array( 'token', 'jwt', 'woo_cookie', 'app-builder-token', 'consumer_key', 'consumer_secret', '_sleek_user_id', '_sleek_cart_token' ) as $bad ) {
		if ( isset( $query[ $bad ] ) && '' !== (string) $query[ $bad ] ) {
			return true;
		}
	}
	// Defense-in-depth: block any client-supplied _sleek_* parameter across query, body, or JSON.
	$all_sources = array(
		$query,
		(array) $request->get_body_params(),
		(array) $request->get_json_params(),
	);
	foreach ( $all_sources as $src ) {
		foreach ( $src as $k => $v ) {
			if ( is_string( $k ) && 0 === strpos( strtolower( $k ), '_sleek_' ) ) {
				return true;
			}
		}
	}
	return false;
}

/**
 * Base64URL helpers for RFC 7519 HS256 JWT.
 */
function sleek_p2a_b64url_encode( $data ) {
	return rtrim( strtr( base64_encode( $data ), '+/', '-_' ), '=' );
}

function sleek_p2a_b64url_decode( $data ) {
	$rem = strlen( $data ) % 4;
	if ( $rem > 0 ) {
		$data .= str_repeat( '=', 4 - $rem );
	}
	return base64_decode( strtr( $data, '-_', '+/' ) );
}

/**
 * Per-user JWT token version for immediate revocation on logout or password change.
 */
function sleek_p2a_get_token_version( $user_id ) {
	$ver = (int) get_user_meta( (int) $user_id, 'sleek_p2a_token_version', true );
	return $ver > 0 ? $ver : 1;
}

function sleek_p2a_bump_token_version( $user_id ) {
	$next = sleek_p2a_get_token_version( $user_id ) + 1;
	update_user_meta( (int) $user_id, 'sleek_p2a_token_version', $next );
	return $next;
}

function sleek_p2a_on_password_changed( $user ) {
	if ( $user instanceof WP_User && ! empty( $user->ID ) ) {
		sleek_p2a_bump_token_version( (int) $user->ID );
		sleek_p2a_revoke_refresh_token( (int) $user->ID );
	}
}
add_action( 'after_password_reset', 'sleek_p2a_on_password_changed', 10, 1 );

function sleek_p2a_on_profile_update( $user_id, $old_user_data ) {
	$new_user = get_user_by( 'id', (int) $user_id );
	if ( $new_user && $old_user_data instanceof WP_User && $new_user->user_pass !== $old_user_data->user_pass ) {
		sleek_p2a_bump_token_version( (int) $user_id );
		sleek_p2a_revoke_refresh_token( (int) $user_id );
	}
}
add_action( 'profile_update', 'sleek_p2a_on_profile_update', 10, 2 );

/**
 * Issue a short-lived HS256 JWT (default 900s).
 */
function sleek_p2a_issue_jwt( $user_id ) {
	$now     = time();
	$header  = array( 'alg' => 'HS256', 'typ' => 'JWT' );
	$payload = array(
		'iss' => home_url( '/' ),
		'iat' => $now,
		'nbf' => $now,
		'exp' => $now + SLEEK_P2A_JWT_TTL,
		'sub' => (int) $user_id,
		'ver' => sleek_p2a_get_token_version( $user_id ),
		'jti' => bin2hex( random_bytes( 16 ) ),
	);
	$segments  = sleek_p2a_b64url_encode( wp_json_encode( $header ) ) . '.' . sleek_p2a_b64url_encode( wp_json_encode( $payload ) );
	$signature = hash_hmac( 'sha256', $segments, sleek_p2a_get_jwt_secret(), true );
	return $segments . '.' . sleek_p2a_b64url_encode( $signature );
}

/**
 * Extract and verify Authorization: Bearer <jwt> exclusively (never query string).
 */
function sleek_p2a_verify_bearer_jwt( WP_REST_Request $request ) {
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Authentication tokens in query strings or internal parameter overrides are forbidden. Use Authorization: Bearer.', array( 'status' => 400 ) );
	}
	$auth = $request->get_header( 'authorization' );
	if ( empty( $auth ) && isset( $_SERVER['HTTP_AUTHORIZATION'] ) ) {
		$auth = sanitize_text_field( wp_unslash( $_SERVER['HTTP_AUTHORIZATION'] ) );
	}
	if ( ! is_string( $auth ) || 0 !== stripos( trim( $auth ), 'Bearer ' ) ) {
		return new WP_Error( 'sleek_missing_bearer', 'Missing Authorization: Bearer token.', array( 'status' => 401 ) );
	}
	$token = trim( substr( trim( $auth ), 7 ) );
	$parts = explode( '.', $token );
	if ( 3 !== count( $parts ) ) {
		return new WP_Error( 'sleek_invalid_jwt', 'Malformed JWT.', array( 'status' => 401 ) );
	}
	list( $h64, $p64, $s64 ) = $parts;
	$header = json_decode( sleek_p2a_b64url_decode( $h64 ), true );
	if ( ! is_array( $header ) || ( $header['alg'] ?? '' ) !== 'HS256' ) {
		return new WP_Error( 'sleek_invalid_alg', 'Unsupported JWT algorithm.', array( 'status' => 401 ) );
	}
	$expected_sig = sleek_p2a_b64url_encode( hash_hmac( 'sha256', $h64 . '.' . $p64, sleek_p2a_get_jwt_secret(), true ) );
	if ( ! hash_equals( $expected_sig, $s64 ) ) {
		return new WP_Error( 'sleek_bad_signature', 'Invalid JWT signature.', array( 'status' => 401 ) );
	}
	$payload = json_decode( sleek_p2a_b64url_decode( $p64 ), true );
	if ( ! is_array( $payload ) || empty( $payload['sub'] ) || empty( $payload['exp'] ) ) {
		return new WP_Error( 'sleek_invalid_claims', 'Invalid JWT claims.', array( 'status' => 401 ) );
	}
	$expected_iss = rtrim( (string) home_url( '/' ), '/' );
	$actual_iss   = rtrim( (string) ( $payload['iss'] ?? '' ), '/' );
	if ( '' === $actual_iss || ! hash_equals( $expected_iss, $actual_iss ) ) {
		return new WP_Error( 'sleek_invalid_issuer', 'Invalid JWT issuer.', array( 'status' => 401 ) );
	}
	if ( isset( $payload['nbf'] ) && time() < (int) $payload['nbf'] ) {
		return new WP_Error( 'sleek_token_not_yet_valid', 'Access token is not valid yet.', array( 'status' => 401 ) );
	}
	if ( time() >= (int) $payload['exp'] ) {
		return new WP_Error( 'sleek_token_expired', 'Access token expired. Use /sleek/v1/auth/refresh.', array( 'status' => 401 ) );
	}
	$uid = (int) $payload['sub'];
	if ( (int) ( $payload['ver'] ?? 0 ) !== sleek_p2a_get_token_version( $uid ) ) {
		return new WP_Error( 'sleek_token_revoked', 'Access token has been revoked. Please log in again.', array( 'status' => 401 ) );
	}
	$user = get_user_by( 'id', $uid );
	if ( ! $user ) {
		return new WP_Error( 'sleek_user_missing', 'User account not found.', array( 'status' => 401 ) );
	}
	return $user;
}

/**
 * Issue a rotating refresh token (only SHA-256 hashes are stored; supports up to 5 concurrent devices per user).
 */
function sleek_p2a_issue_refresh_token( $user_id, $replace_hash = '' ) {
	$uid  = (int) $user_id;
	$now  = time();
	$raw  = bin2hex( random_bytes( 32 ) );
	$hash = hash( 'sha256', $raw );

	$existing = get_user_meta( $uid, 'sleek_p2a_refresh_tokens', true );
	if ( ! is_array( $existing ) ) {
		$existing = array();
	}
	$active = array();
	foreach ( $existing as $entry ) {
		if ( ! is_array( $entry ) || empty( $entry['hash'] ) || empty( $entry['exp'] ) ) {
			continue;
		}
		if ( $now >= (int) $entry['exp'] ) {
			continue;
		}
		if ( '' !== $replace_hash && hash_equals( (string) $entry['hash'], (string) $replace_hash ) ) {
			continue;
		}
		$active[] = $entry;
	}
	$active[] = array(
		'hash'       => $hash,
		'exp'        => $now + SLEEK_P2A_REFRESH_TTL,
		'created_at' => $now,
	);
	$active = array_slice( $active, -5 );
	update_user_meta( $uid, 'sleek_p2a_refresh_tokens', $active );

	// Record rotated token hash in a short ring buffer to detect stolen refresh-token replay.
	if ( '' !== $replace_hash ) {
		$rotated = get_user_meta( $uid, 'sleek_p2a_rotated_refresh_hashes', true );
		if ( ! is_array( $rotated ) ) {
			$rotated = array();
		}
		$rotated[] = (string) $replace_hash;
		$rotated   = array_slice( array_values( array_unique( $rotated ) ), -20 );
		update_user_meta( $uid, 'sleek_p2a_rotated_refresh_hashes', $rotated );
	}
	return $raw;
}

function sleek_p2a_revoke_refresh_token( $user_id ) {
	$uid = (int) $user_id;
	delete_user_meta( $uid, 'sleek_p2a_refresh_tokens' );
	delete_user_meta( $uid, 'sleek_p2a_rotated_refresh_hashes' );
	delete_user_meta( $uid, 'sleek_p2a_refresh_hash' );
	delete_user_meta( $uid, 'sleek_p2a_refresh_exp' );
}

/**
 * Detect replay of a previously rotated refresh token; if replayed, revoke all sessions for that user.
 * Unauthenticated random guesses never match rotated hashes and therefore cannot trigger logout DoS.
 */
function sleek_p2a_handle_refresh_reuse( $user_id, $candidate_hash ) {
	$uid     = (int) $user_id;
	$rotated = get_user_meta( $uid, 'sleek_p2a_rotated_refresh_hashes', true );
	if ( ! is_array( $rotated ) || empty( $rotated ) ) {
		return false;
	}
	foreach ( $rotated as $old_hash ) {
		if ( is_string( $old_hash ) && '' !== $old_hash && hash_equals( $old_hash, (string) $candidate_hash ) ) {
			sleek_p2a_bump_token_version( $uid );
			sleek_p2a_revoke_refresh_token( $uid );
			return true;
		}
	}
	return false;
}

/**
 * Check whether an IP address matches an optional comma/newline-separated allowlist (exact IP or IPv4/IPv6 CIDR).
 */
function sleek_p2a_ip_in_allowlist( $ip, $raw_list ) {
	$entries = preg_split( '/[\r\n,]+/', trim( (string) $raw_list ) );
	if ( ! is_array( $entries ) ) {
		return true;
	}
	$clean = array();
	foreach ( $entries as $e ) {
		$e = trim( (string) $e );
		if ( '' !== $e ) {
			$clean[] = $e;
		}
	}
	if ( empty( $clean ) ) {
		return true;
	}
	$ip_bin = @inet_pton( (string) $ip );
	foreach ( $clean as $rule ) {
		if ( $rule === $ip ) {
			return true;
		}
		if ( false !== $ip_bin ) {
			if ( false === strpos( $rule, '/' ) ) {
				$rule_bin = @inet_pton( $rule );
				if ( false !== $rule_bin && $rule_bin === $ip_bin ) {
					return true;
				}
				continue;
			}
			list( $subnet, $mask ) = explode( '/', $rule, 2 );
			$sub_bin               = @inet_pton( trim( $subnet ) );
			if ( false === $sub_bin || strlen( $sub_bin ) !== strlen( $ip_bin ) ) {
				continue;
			}
			$max_bits = strlen( $ip_bin ) * 8;
			if ( ! is_numeric( trim( $mask ) ) ) {
				continue;
			}
			$bits = (int) trim( $mask );
			if ( $bits < 0 || $bits > $max_bits ) {
				continue;
			}
			$full_bytes = intdiv( $bits, 8 );
			$rem_bits   = $bits % 8;
			$matched    = true;
			if ( $full_bytes > 0 && substr( $ip_bin, 0, $full_bytes ) !== substr( $sub_bin, 0, $full_bytes ) ) {
				$matched = false;
			}
			if ( $matched && $rem_bits > 0 ) {
				$mask_byte = ( 0xFF << ( 8 - $rem_bits ) ) & 0xFF;
				if ( ( ord( $ip_bin[ $full_bytes ] ) & $mask_byte ) !== ( ord( $sub_bin[ $full_bytes ] ) & $mask_byte ) ) {
					$matched = false;
				}
			}
			if ( $matched ) {
				return true;
			}
		}
	}
	return false;
}

/**
 * Resolve client IP safely (supports Direct REMOTE_ADDR, Cloudflare CF-Connecting-IP, or Reverse Proxy X-Forwarded-For
 * configured via WP-Admin Settings -> SleekLocal Press2App, plus sleek_p2a_client_ip filter).
 */
function sleek_p2a_get_client_ip() {
	$remote_addr = isset( $_SERVER['REMOTE_ADDR'] ) ? sanitize_text_field( wp_unslash( $_SERVER['REMOTE_ADDR'] ) ) : 'unknown';
	$resolved    = $remote_addr;

	$proxy_mode      = (string) get_option( 'sleek_p2a_proxy_mode', 'direct' );
	$trusted_proxies = (string) get_option( 'sleek_p2a_trusted_proxies', '' );
	if ( 'direct' !== $proxy_mode && sleek_p2a_ip_in_allowlist( $remote_addr, $trusted_proxies ) ) {
		$candidate = '';
		if ( 'cloudflare' === $proxy_mode && ! empty( $_SERVER['HTTP_CF_CONNECTING_IP'] ) ) {
			$candidate = trim( sanitize_text_field( wp_unslash( $_SERVER['HTTP_CF_CONNECTING_IP'] ) ) );
		} elseif ( 'xff' === $proxy_mode && ! empty( $_SERVER['HTTP_X_FORWARDED_FOR'] ) ) {
			$xff_parts = explode( ',', sanitize_text_field( wp_unslash( $_SERVER['HTTP_X_FORWARDED_FOR'] ) ) );
			$candidate = trim( (string) ( $xff_parts[0] ?? '' ) );
		}
		if ( '' !== $candidate && false !== filter_var( $candidate, FILTER_VALIDATE_IP ) ) {
			$resolved = $candidate;
		}
	}

	$filtered = apply_filters( 'sleek_p2a_client_ip', $resolved );
	if ( is_string( $filtered ) && '' !== trim( $filtered ) ) {
		return sanitize_text_field( $filtered );
	}
	return $resolved;
}

/**
 * Fixed-window atomic rate limiter using wp_cache_incr() when an external object cache is active,
 * or atomic SQL INSERT ... ON DUPLICATE KEY UPDATE against wp_options with fixed-window keys
 * so concurrent requests cannot race and blocked retries never extend the lockout window.
 */
function sleek_p2a_rate_limit_check( $bucket, $max_requests = 60, $window_seconds = 60, $subject = '' ) {
	$win_sec   = max( 1, (int) $window_seconds );
	$window_id = (int) floor( time() / $win_sec );
	$subj      = '' !== (string) $subject ? (string) $subject : sleek_p2a_get_client_ip();
	$key       = 'sleek_rl_' . substr( hash( 'sha256', $bucket . '|' . $subj . '|' . $window_id ), 0, 20 );

	if ( wp_using_ext_object_cache() ) {
		wp_cache_add( $key, 0, 'sleek_p2a_rl', $win_sec + 5 );
		$count = (int) wp_cache_incr( $key, 1, 'sleek_p2a_rl' );
		if ( $count > $max_requests ) {
			return new WP_Error( 'sleek_rate_limited', 'Too many requests. Please slow down.', array( 'status' => 429 ) );
		}
		return true;
	}

	global $wpdb;
	$opt_name     = '_transient_' . $key;
	$timeout_name = '_transient_timeout_' . $key;
	$expires_at   = ( $window_id + 1 ) * $win_sec + 5;

	$inserted = $wpdb->query(
		$wpdb->prepare(
			"INSERT INTO {$wpdb->options} (option_name, option_value, autoload) VALUES (%s, '1', 'no') ON DUPLICATE KEY UPDATE option_value = CAST(option_value AS UNSIGNED) + 1",
			$opt_name
		)
	);
	if ( false !== $inserted && '' === $wpdb->last_error ) {
		$wpdb->query(
			$wpdb->prepare(
				"INSERT IGNORE INTO {$wpdb->options} (option_name, option_value, autoload) VALUES (%s, %s, 'no')",
				$timeout_name,
				(string) $expires_at
			)
		);
		$count = (int) $wpdb->get_var(
			$wpdb->prepare(
				"SELECT option_value FROM {$wpdb->options} WHERE option_name = %s LIMIT 1",
				$opt_name
			)
		);
		if ( $count > $max_requests ) {
			return new WP_Error( 'sleek_rate_limited', 'Too many requests. Please slow down.', array( 'status' => 429 ) );
		}
		return true;
	}

	// Fallback for non-MySQL DB drop-ins: fixed-window transient preserving reset_at without sliding TTL.
	$remaining = max( 1, ( ( $window_id + 1 ) * $win_sec ) - time() );
	$cur       = (int) get_transient( $key );
	if ( $cur >= $max_requests ) {
		return new WP_Error( 'sleek_rate_limited', 'Too many requests. Please slow down.', array( 'status' => 429 ) );
	}
	set_transient( $key, $cur + 1, $remaining );
	return true;
}

/**
 * Strict named permission callbacks on every route (no permissive wildcard callbacks).
 * Always resets request-scoped auth state to 0 before evaluating credentials.
 */
function sleek_p2a_perm_public_readonly( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	// Avoid writing wp_options transient rows on every public catalog read when no external object cache is active.
	if ( wp_using_ext_object_cache() || apply_filters( 'sleek_p2a_rate_limit_public_reads_db', false ) ) {
		return sleek_p2a_rate_limit_check( 'public_read', 120, 60 );
	}
	return true;
}

function sleek_p2a_perm_auth_public_post( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	return sleek_p2a_rate_limit_check( 'auth_post', 30, 60 );
}

/**
 * Dedicated per-token rate limit bucket for POST /sleek/v1/auth/refresh (60/min per token SHA-256)
 * so Cloudflare/carrier-NAT users never share the IP login bucket.
 */
function sleek_p2a_perm_auth_refresh( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	$body = (array) $request->get_json_params();
	$raw  = (string) ( $body['refresh_token'] ?? '' );
	if ( strlen( $raw ) >= 32 ) {
		return sleek_p2a_rate_limit_check( 'auth_refresh_tok', 60, 60, hash( 'sha256', $raw ) );
	}
	return sleek_p2a_rate_limit_check( 'auth_refresh_ip', 30, 60 );
}

function sleek_p2a_perm_contact_post( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	return sleek_p2a_rate_limit_check( 'contact_post', 10, 600 );
}

function sleek_p2a_perm_jwt_auth( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	$user = sleek_p2a_verify_bearer_jwt( $request );
	if ( is_wp_error( $user ) ) {
		return $user;
	}
	sleek_p2a_set_auth_user_id( (int) $user->ID );
	return true;
}

/**
 * Detect whether the incoming REST request explicitly supplied an Authorization: Bearer header.
 */
function sleek_p2a_request_has_bearer_header( WP_REST_Request $request ) {
	$auth = $request->get_header( 'authorization' );
	if ( empty( $auth ) && isset( $_SERVER['HTTP_AUTHORIZATION'] ) ) {
		$auth = sanitize_text_field( wp_unslash( $_SERVER['HTTP_AUTHORIZATION'] ) );
	}
	return is_string( $auth ) && 0 === stripos( trim( $auth ), 'Bearer ' );
}

function sleek_p2a_perm_jwt_or_cart_token( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	if ( sleek_p2a_request_has_bearer_header( $request ) ) {
		$user = sleek_p2a_verify_bearer_jwt( $request );
		if ( is_wp_error( $user ) ) {
			return $user;
		}
		sleek_p2a_set_auth_user_id( (int) $user->ID );
		return true;
	}
	$cart_token = trim( (string) $request->get_header( 'cart-token' ) );
	if ( '' !== $cart_token && strlen( $cart_token ) >= 12 ) {
		$rl = sleek_p2a_rate_limit_check( 'guest_checkout', 30, 60 );
		if ( is_wp_error( $rl ) ) {
			return $rl;
		}
		sleek_p2a_set_auth_user_id( 0 );
		sleek_p2a_set_auth_cart_token( $cart_token );
		return true;
	}
	return new WP_Error( 'sleek_checkout_unauthorized', 'Provide Authorization: Bearer JWT or a valid WooCommerce Store API Cart-Token header.', array( 'status' => 401 ) );
}

function sleek_p2a_perm_push_register( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	if ( sleek_p2a_request_has_bearer_header( $request ) ) {
		$user = sleek_p2a_verify_bearer_jwt( $request );
		if ( is_wp_error( $user ) ) {
			return $user;
		}
		sleek_p2a_set_auth_user_id( (int) $user->ID );
		return true;
	}
	$device_id = trim( (string) $request->get_param( 'device_id' ) );
	if ( strlen( $device_id ) >= 12 ) {
		sleek_p2a_set_auth_user_id( 0 );
		$dev_rl = sleek_p2a_rate_limit_check( 'push_guest_dev', 5, 60, hash( 'sha256', $device_id ) );
		if ( is_wp_error( $dev_rl ) ) {
			return $dev_rl;
		}
		$global_rl = sleek_p2a_rate_limit_check( 'push_guest_global', 60, 60, 'global' );
		if ( is_wp_error( $global_rl ) ) {
			return $global_rl;
		}
		return sleek_p2a_rate_limit_check( 'push_guest', 10, 60 );
	}
	return new WP_Error( 'sleek_push_unauthorized', 'Provide Bearer JWT or a valid device_id (>= 12 chars).', array( 'status' => 401 ) );
}

function sleek_p2a_perm_ugc_report( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	if ( sleek_p2a_request_has_bearer_header( $request ) ) {
		$user = sleek_p2a_verify_bearer_jwt( $request );
		if ( is_wp_error( $user ) ) {
			return $user;
		}
		sleek_p2a_set_auth_user_id( (int) $user->ID );
		return sleek_p2a_rate_limit_check( 'ugc_report_u_' . (int) $user->ID, 15, 60 );
	}
	$nonce = $request->get_header( 'x-wp-nonce' );
	if ( is_user_logged_in() && $nonce && wp_verify_nonce( $nonce, 'wp_rest' ) ) {
		$uid = (int) get_current_user_id();
		if ( $uid > 0 ) {
			sleek_p2a_set_auth_user_id( $uid );
			return sleek_p2a_rate_limit_check( 'ugc_report_u_' . $uid, 15, 60 );
		}
	}
	// Allow strictly rate-limited guest UGC reports so unauthenticated readers can flag abusive content (Apple Guideline 1.2).
	sleek_p2a_set_auth_user_id( 0 );
	return sleek_p2a_rate_limit_check( 'ugc_report_guest', 8, 300 );
}

/**
 * Register all /wp-json/sleek/v1/* endpoints.
 */
function sleek_p2a_register_routes() {
	$ns = 'sleek/v1';

	register_rest_route( $ns, '/bootstrap', array(
		'methods'             => WP_REST_Server::READABLE,
		'callback'            => 'sleek_p2a_route_bootstrap',
		'permission_callback' => 'sleek_p2a_perm_public_readonly',
	) );

	register_rest_route( $ns, '/auth/login', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_auth_login',
		'permission_callback' => 'sleek_p2a_perm_auth_public_post',
	) );

	register_rest_route( $ns, '/auth/register', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_auth_register',
		'permission_callback' => 'sleek_p2a_perm_auth_public_post',
	) );

	register_rest_route( $ns, '/auth/refresh', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_auth_refresh',
		'permission_callback' => 'sleek_p2a_perm_auth_refresh',
	) );

	register_rest_route( $ns, '/auth/logout', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_auth_logout',
		'permission_callback' => 'sleek_p2a_perm_jwt_auth',
	) );

	register_rest_route( $ns, '/auth/forgot-password', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_auth_forgot_password',
		'permission_callback' => 'sleek_p2a_perm_auth_public_post',
	) );

	register_rest_route( $ns, '/account', array(
		'methods'             => WP_REST_Server::DELETABLE,
		'callback'            => 'sleek_p2a_route_delete_account',
		'permission_callback' => 'sleek_p2a_perm_jwt_auth',
	) );

	register_rest_route( $ns, '/account/delete', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_delete_account',
		'permission_callback' => 'sleek_p2a_perm_jwt_auth',
	) );

	register_rest_route( $ns, '/account/profile', array(
		array(
			'methods'             => WP_REST_Server::READABLE,
			'callback'            => 'sleek_p2a_route_account_profile_get',
			'permission_callback' => 'sleek_p2a_perm_jwt_auth',
		),
		array(
			'methods'             => WP_REST_Server::EDITABLE,
			'callback'            => 'sleek_p2a_route_account_profile_update',
			'permission_callback' => 'sleek_p2a_perm_jwt_auth',
		),
	) );

	register_rest_route( $ns, '/account/orders', array(
		'methods'             => WP_REST_Server::READABLE,
		'callback'            => 'sleek_p2a_route_account_orders',
		'permission_callback' => 'sleek_p2a_perm_jwt_auth',
	) );

	register_rest_route( $ns, '/account/orders/(?P<id>\d+)', array(
		'methods'             => WP_REST_Server::READABLE,
		'callback'            => 'sleek_p2a_route_account_order_detail',
		'permission_callback' => 'sleek_p2a_perm_jwt_auth',
	) );

	register_rest_route( $ns, '/account/orders/(?P<id>\d+)/cancel', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_account_order_cancel',
		'permission_callback' => 'sleek_p2a_perm_jwt_auth',
	) );

	register_rest_route( $ns, '/account/downloads', array(
		'methods'             => WP_REST_Server::READABLE,
		'callback'            => 'sleek_p2a_route_account_downloads',
		'permission_callback' => 'sleek_p2a_perm_jwt_auth',
	) );

	register_rest_route( $ns, '/products/(?P<id>\d+)/variations', array(
		'methods'             => WP_REST_Server::READABLE,
		'callback'            => 'sleek_p2a_route_product_variations',
		'permission_callback' => 'sleek_p2a_perm_public_readonly',
	) );

	register_rest_route( $ns, '/checkout/session', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_checkout_session',
		'permission_callback' => 'sleek_p2a_perm_jwt_or_cart_token',
	) );

	register_rest_route( $ns, '/cart/merge', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_cart_merge',
		'permission_callback' => 'sleek_p2a_perm_jwt_auth',
	) );

	register_rest_route( $ns, '/contact', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_contact',
		'permission_callback' => 'sleek_p2a_perm_contact_post',
	) );

	register_rest_route( $ns, '/resolve-url', array(
		'methods'             => WP_REST_Server::READABLE,
		'callback'            => 'sleek_p2a_route_resolve_url',
		'permission_callback' => 'sleek_p2a_perm_public_readonly',
	) );

	register_rest_route( $ns, '/barcode/(?P<sku>[A-Za-z0-9._\-]+)', array(
		'methods'             => WP_REST_Server::READABLE,
		'callback'            => 'sleek_p2a_route_barcode_lookup',
		'permission_callback' => 'sleek_p2a_perm_public_readonly',
	) );

	register_rest_route( $ns, '/ugc/report', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_ugc_report',
		'permission_callback' => 'sleek_p2a_perm_ugc_report',
	) );

	register_rest_route( $ns, '/push/register', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_push_register',
		'permission_callback' => 'sleek_p2a_perm_push_register',
	) );

	// Extensibility hook for optional add-ons without bloating core.
	do_action( 'sleek_register_routes', $ns );
}
add_action( 'rest_api_init', 'sleek_p2a_register_routes' );

/**
 * GET /wp-json/sleek/v1/bootstrap (ETag + 304 Not Modified)
 */
function sleek_p2a_route_bootstrap( WP_REST_Request $request ) {
	$ota_raw    = get_option( 'sleek_p2a_ota_layout', '' );
	$ota_layout = null;
	if ( is_string( $ota_raw ) && '' !== trim( $ota_raw ) ) {
		$decoded = json_decode( $ota_raw, true );
		if ( is_array( $decoded ) ) {
			$ota_layout = $decoded;
		}
	}

	$payload = array(
		'bridge_version'         => SLEEK_P2A_VERSION,
		'api_config_version'     => (string) get_option( 'sleek_p2a_api_config_version', '1' ),
		'site_name'              => get_bloginfo( 'name' ),
		'site_url'               => home_url( '/' ),
		'web_delete_account_url' => add_query_arg( array( 'sleek_delete_account' => '1' ), home_url( '/' ) ),
		'woo_active'              => sleek_p2a_woo_active(),
		'store_api_available'     => sleek_p2a_woo_active() && class_exists( '\Automattic\WooCommerce\StoreApi\StoreApi' ),
		'order_received_endpoint' => sanitize_title( (string) get_option( 'woocommerce_checkout_order_received_endpoint', 'order-received' ) ),
		'min_app_version'         => (string) get_option( 'sleek_p2a_min_app_version', '1.0.0' ),
		'ios_app_store_url'       => (string) get_option( 'sleek_p2a_ios_app_store_url', '' ),
		'app_only_mode'       => (bool) get_option( 'sleek_p2a_app_only_mode', false ),
		'ota_layout'          => $ota_layout,
		'deep_links'          => array(
			'aasa_configured'       => '' !== trim( (string) get_option( 'sleek_p2a_aasa_json', '' ) ),
			'assetlinks_configured' => '' !== trim( (string) get_option( 'sleek_p2a_assetlinks_json', '' ) ),
		),
	);

	$payload = apply_filters( 'sleek_prepare_bootstrap', $payload );
	$etag    = '"' . hash( 'sha256', wp_json_encode( $payload ) ) . '"';
	$if_none = trim( (string) $request->get_header( 'if-none-match' ) );

	if ( '' !== $if_none && $if_none === $etag ) {
		$not_mod = new WP_REST_Response( null, 304 );
		$not_mod->header( 'ETag', $etag );
		$not_mod->header( 'Cache-Control', 'public, max-age=60, must-revalidate' );
		return $not_mod;
	}

	$resp = new WP_REST_Response( $payload, 200 );
	$resp->header( 'ETag', $etag );
	$resp->header( 'Cache-Control', 'public, max-age=60, must-revalidate' );
	return $resp;
}

/**
 * Format safe user profile payload with sleek_prepare_user filter.
 */
function sleek_p2a_format_user( WP_User $user ) {
	$data = array(
		'id'           => (int) $user->ID,
		'display_name' => $user->display_name,
		'email_hash'   => hash( 'sha256', strtolower( trim( $user->user_email ) ) ),
		'roles'        => array_values( (array) $user->roles ),
	);
	return apply_filters( 'sleek_prepare_user', $data, $user );
}

/**
 * Detect whether a WordPress user has active Two-Factor authentication configured.
 * Refuses direct password-only JWT issuance for 2FA-protected accounts.
 */
function sleek_p2a_user_has_2fa_enabled( $user_id ) {
	$uid = (int) $user_id;
	if ( $uid <= 0 ) {
		return false;
	}
	$wp_two_factor = get_user_meta( $uid, '_two_factor_enabled_providers', true );
	if ( is_array( $wp_two_factor ) && ! empty( $wp_two_factor ) ) {
		return true;
	}
	if ( ! empty( get_user_meta( $uid, 'wfls-active', true ) ) ) {
		return true;
	}
	$wp2fa = get_user_meta( $uid, 'wp_2fa_enabled_methods', true );
	if ( ! empty( $wp2fa ) ) {
		return true;
	}
	$itsec = get_user_meta( $uid, 'itsec_two_factor_enabled_providers', true );
	if ( is_array( $itsec ) && ! empty( $itsec ) ) {
		return true;
	}
	return (bool) apply_filters( 'sleek_p2a_user_has_2fa', false, $uid );
}

/**
 * POST /wp-json/sleek/v1/auth/login
 */
function sleek_p2a_route_auth_login( WP_REST_Request $request ) {
	$body     = (array) $request->get_json_params();
	$username = sanitize_text_field( (string) ( $body['username'] ?? $body['email'] ?? '' ) );
	$password = (string) ( $body['password'] ?? '' );

	if ( '' === $username || '' === $password ) {
		return new WP_Error( 'sleek_missing_credentials', 'Username/email and password are required.', array( 'status' => 400 ) );
	}

	$user = wp_authenticate( $username, $password );
	if ( is_wp_error( $user ) ) {
		return new WP_Error( 'sleek_invalid_login', 'Invalid credentials.', array( 'status' => 401 ) );
	}

	if ( sleek_p2a_user_has_2fa_enabled( $user->ID ) ) {
		return new WP_Error( 'sleek_2fa_required', 'Two-factor authentication is enabled on this account. Direct password-only mobile login is disabled for 2FA accounts.', array( 'status' => 403 ) );
	}

	// Fire standard WordPress wp_login hook for security/audit plugins.
	do_action( 'wp_login', $user->user_login, $user );

	$cart_token    = sanitize_text_field( (string) $request->get_header( 'cart-token' ) );
	$guest_items   = isset( $body['items'] ) && is_array( $body['items'] ) ? sleek_p2a_sanitize_checkout_items( $body['items'] ) : array();
	$guest_coupons = isset( $body['coupons'] ) && is_array( $body['coupons'] ) ? sleek_p2a_sanitize_checkout_coupons( $body['coupons'] ) : array();
	if ( ( '' !== $cart_token || ! empty( $guest_items ) ) && sleek_p2a_woo_active() ) {
		do_action( 'sleek_merge_guest_cart', $user->ID, $cart_token, $guest_items, $guest_coupons );
	}

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'access_token'  => sleek_p2a_issue_jwt( $user->ID ),
		'refresh_token' => sleek_p2a_issue_refresh_token( $user->ID ),
		'token_type'    => 'Bearer',
		'expires_in'    => SLEEK_P2A_JWT_TTL,
		'user'          => sleek_p2a_format_user( $user ),
	), 200 ) );
}

/**
 * POST /wp-json/sleek/v1/auth/register
 */
function sleek_p2a_route_auth_register( WP_REST_Request $request ) {
	$wp_reg_enabled  = (bool) get_option( 'users_can_register' );
	$woo_reg_enabled = sleek_p2a_woo_active() && ( 'yes' === get_option( 'woocommerce_enable_myaccount_registration' ) );
	if ( ! $wp_reg_enabled && ! $woo_reg_enabled ) {
		return new WP_Error( 'sleek_registration_disabled', 'User registration is disabled on this site.', array( 'status' => 403 ) );
	}

	if ( ! apply_filters( 'sleek_p2a_register_allow', true, $request ) ) {
		return new WP_Error( 'sleek_registration_blocked', 'Registration could not be completed at this time.', array( 'status' => 403 ) );
	}

	$body     = (array) $request->get_json_params();
	$email    = sanitize_email( (string) ( $body['email'] ?? '' ) );
	$password = (string) ( $body['password'] ?? '' );
	$name     = sanitize_text_field( (string) ( $body['name'] ?? '' ) );

	if ( ! is_email( $email ) || strlen( $password ) < 8 ) {
		return new WP_Error( 'sleek_invalid_registration', 'Valid email and password (min 8 chars) are required.', array( 'status' => 400 ) );
	}
	// Anti-enumeration: never confirm whether an email already exists.
	if ( email_exists( $email ) ) {
		return new WP_Error( 'sleek_registration_failed', 'Unable to complete registration with the provided details. If you already have an account, please sign in or reset your password.', array( 'status' => 400 ) );
	}

	$role     = sleek_p2a_woo_active() ? 'customer' : 'subscriber';
	$username = sanitize_user( current( explode( '@', $email ) ) . '_' . wp_rand( 1000, 9999 ), true );
	if ( sleek_p2a_woo_active() && function_exists( 'wc_create_new_customer' ) ) {
		$user_id = wc_create_new_customer( $email, $username, $password );
		if ( ! is_wp_error( $user_id ) && '' !== $name ) {
			wp_update_user( array(
				'ID'           => (int) $user_id,
				'display_name' => $name,
			) );
		}
	} else {
		$user_id = wp_insert_user( array(
			'user_login'   => $username,
			'user_email'   => $email,
			'user_pass'    => $password,
			'display_name' => '' !== $name ? $name : $username,
			'role'         => $role,
		) );
	}
	if ( is_wp_error( $user_id ) ) {
		return new WP_Error( 'sleek_register_failed', 'Unable to complete registration with the provided details.', array( 'status' => 400 ) );
	}

	$user = get_user_by( 'id', $user_id );
	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'access_token'  => sleek_p2a_issue_jwt( $user->ID ),
		'refresh_token' => sleek_p2a_issue_refresh_token( $user->ID ),
		'token_type'    => 'Bearer',
		'expires_in'    => SLEEK_P2A_JWT_TTL,
		'user'          => sleek_p2a_format_user( $user ),
	), 201 ) );
}

/**
 * POST /wp-json/sleek/v1/auth/refresh (rotates refresh token on every verified use).
 * Security: detects replay of previously rotated refresh tokens and revokes all sessions on reuse,
 * while NEVER revoking on unauthenticated random guesses (prevents logout DoS by user_id).
 */
function sleek_p2a_route_auth_refresh( WP_REST_Request $request ) {
	$body    = (array) $request->get_json_params();
	$user_id = absint( $body['user_id'] ?? 0 );
	$raw     = (string) ( $body['refresh_token'] ?? '' );

	if ( $user_id <= 0 || strlen( $raw ) < 32 ) {
		return new WP_Error( 'sleek_invalid_refresh', 'Missing user_id or refresh_token.', array( 'status' => 400 ) );
	}
	$candidate_hash = hash( 'sha256', $raw );
	$now            = time();
	$matched_hash   = '';

	$tokens = get_user_meta( $user_id, 'sleek_p2a_refresh_tokens', true );
	if ( is_array( $tokens ) ) {
		foreach ( $tokens as $entry ) {
			if ( is_array( $entry ) && ! empty( $entry['hash'] ) && ! empty( $entry['exp'] ) && $now < (int) $entry['exp'] ) {
				if ( hash_equals( (string) $entry['hash'], $candidate_hash ) ) {
					$matched_hash = (string) $entry['hash'];
					break;
				}
			}
		}
	}
	if ( '' === $matched_hash ) {
		if ( sleek_p2a_handle_refresh_reuse( $user_id, $candidate_hash ) ) {
			return new WP_Error( 'sleek_refresh_reused', 'Refresh token reuse detected. All sessions have been revoked for security. Please log in again.', array( 'status' => 401 ) );
		}
		return new WP_Error( 'sleek_refresh_rejected', 'Refresh token invalid or expired. Please log in again.', array( 'status' => 401 ) );
	}

	$user = get_user_by( 'id', $user_id );
	if ( ! $user ) {
		return new WP_Error( 'sleek_user_missing', 'Account not found.', array( 'status' => 401 ) );
	}

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'access_token'  => sleek_p2a_issue_jwt( $user->ID ),
		'refresh_token' => sleek_p2a_issue_refresh_token( $user->ID, $matched_hash ),
		'token_type'    => 'Bearer',
		'expires_in'    => SLEEK_P2A_JWT_TTL,
	), 200 ) );
}

/**
 * POST /wp-json/sleek/v1/auth/logout
 */
function sleek_p2a_route_auth_logout( WP_REST_Request $request ) {
	$user_id = sleek_p2a_get_auth_user_id();
	if ( $user_id <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	sleek_p2a_bump_token_version( $user_id );
	sleek_p2a_revoke_refresh_token( $user_id );
	if ( class_exists( 'WP_Session_Tokens' ) ) {
		WP_Session_Tokens::get_instance( $user_id )->destroy_all();
	}
	return sleek_p2a_nocache_headers( new WP_REST_Response( array( 'logged_out' => true ), 200 ) );
}

/**
 * POST /wp-json/sleek/v1/auth/forgot-password (rate-limited, anti-enumeration)
 */
function sleek_p2a_route_auth_forgot_password( WP_REST_Request $request ) {
	$body  = (array) $request->get_json_params();
	$login = sanitize_text_field( (string) ( $body['login'] ?? $body['email'] ?? $body['username'] ?? '' ) );
	if ( '' !== $login ) {
		$rl = sleek_p2a_rate_limit_check( 'forgot_pw_' . hash( 'sha256', strtolower( $login ) ), 5, 900 );
		if ( is_wp_error( $rl ) ) {
			return $rl;
		}
		if ( function_exists( 'retrieve_password' ) ) {
			// Suppress mail/missing-user WP_Error to preserve strict anti-enumeration.
			@retrieve_password( $login );
		}
	}
	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'sent'    => true,
		'message' => 'If an account matches that email or username, password reset instructions have been sent.',
	), 200 ) );
}

/**
 * Strictly allowlisted address field keys for customer profile reads & writes.
 */
function sleek_p2a_allowed_billing_fields() {
	return array( 'first_name', 'last_name', 'company', 'address_1', 'address_2', 'city', 'state', 'postcode', 'country', 'phone', 'email' );
}

function sleek_p2a_allowed_shipping_fields() {
	return array( 'first_name', 'last_name', 'company', 'address_1', 'address_2', 'city', 'state', 'postcode', 'country', 'phone' );
}

function sleek_p2a_build_profile_payload( WP_User $user ) {
	$uid      = (int) $user->ID;
	$billing  = array();
	$shipping = array();
	foreach ( sleek_p2a_allowed_billing_fields() as $field ) {
		$billing[ $field ] = (string) get_user_meta( $uid, 'billing_' . $field, true );
	}
	if ( '' === $billing['email'] ) {
		$billing['email'] = (string) $user->user_email;
	}
	foreach ( sleek_p2a_allowed_shipping_fields() as $field ) {
		$shipping[ $field ] = (string) get_user_meta( $uid, 'shipping_' . $field, true );
	}
	return array(
		'id'           => $uid,
		'username'     => (string) $user->user_login,
		'email'        => (string) $user->user_email,
		'first_name'   => (string) get_user_meta( $uid, 'first_name', true ),
		'last_name'    => (string) get_user_meta( $uid, 'last_name', true ),
		'display_name' => (string) $user->display_name,
		'roles'        => array_values( (array) $user->roles ),
		'billing'      => $billing,
		'shipping'     => $shipping,
	);
}

/**
 * GET /wp-json/sleek/v1/account/profile (strictly owner-scoped to authenticated JWT user)
 */
function sleek_p2a_route_account_profile_get( WP_REST_Request $request ) {
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$user = get_user_by( 'id', $uid );
	if ( ! $user ) {
		return new WP_Error( 'sleek_user_missing', 'Account not found.', array( 'status' => 404 ) );
	}
	return sleek_p2a_nocache_headers( new WP_REST_Response( sleek_p2a_build_profile_payload( $user ), 200 ) );
}

/**
 * PUT /wp-json/sleek/v1/account/profile (strict field allowlist ONLY — zero role/capabilities/password/arbitrary meta writes)
 */
function sleek_p2a_route_account_profile_update( WP_REST_Request $request ) {
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$user = get_user_by( 'id', $uid );
	if ( ! $user ) {
		return new WP_Error( 'sleek_user_missing', 'Account not found.', array( 'status' => 404 ) );
	}
	$body = (array) $request->get_json_params();

	// Strict top-level allowlist: first_name, last_name, display_name ONLY.
	$user_update = array( 'ID' => $uid );
	$has_user_fields = false;
	foreach ( array( 'first_name', 'last_name', 'display_name' ) as $allowed_key ) {
		if ( array_key_exists( $allowed_key, $body ) && is_scalar( $body[ $allowed_key ] ) ) {
			$user_update[ $allowed_key ] = sanitize_text_field( (string) $body[ $allowed_key ] );
			$has_user_fields = true;
		}
	}
	if ( $has_user_fields ) {
		$updated = wp_update_user( $user_update );
		if ( is_wp_error( $updated ) ) {
			return new WP_Error( 'sleek_profile_update_failed', $updated->get_error_message(), array( 'status' => 400 ) );
		}
	}

	// Strict billing allowlist ONLY.
	if ( isset( $body['billing'] ) && is_array( $body['billing'] ) ) {
		foreach ( sleek_p2a_allowed_billing_fields() as $field ) {
			if ( array_key_exists( $field, $body['billing'] ) && is_scalar( $body['billing'][ $field ] ) ) {
				$raw_val = (string) $body['billing'][ $field ];
				$val     = ( 'email' === $field ) ? sanitize_email( $raw_val ) : sanitize_text_field( $raw_val );
				update_user_meta( $uid, 'billing_' . $field, $val );
			}
		}
	}

	// Strict shipping allowlist ONLY.
	if ( isset( $body['shipping'] ) && is_array( $body['shipping'] ) ) {
		foreach ( sleek_p2a_allowed_shipping_fields() as $field ) {
			if ( array_key_exists( $field, $body['shipping'] ) && is_scalar( $body['shipping'][ $field ] ) ) {
				$val = sanitize_text_field( (string) $body['shipping'][ $field ] );
				update_user_meta( $uid, 'shipping_' . $field, $val );
			}
		}
	}

	clean_user_cache( $uid );
	$fresh_user = get_user_by( 'id', $uid );
	return sleek_p2a_nocache_headers( new WP_REST_Response( sleek_p2a_build_profile_payload( $fresh_user ), 200 ) );
}

/**
 * Enforce WooCommerce's official cancel status rules (woocommerce_valid_order_statuses_for_cancel,
 * default pending + failed — never cancels on-hold unless filtered by the store).
 */
function sleek_p2a_order_can_cancel( $order ) {
	if ( ! is_a( $order, 'WC_Order' ) ) {
		return false;
	}
	$valid_statuses = apply_filters( 'woocommerce_valid_order_statuses_for_cancel', array( 'pending', 'failed' ), $order );
	return (bool) $order->has_status( $valid_statuses );
}

/**
 * Protect privileged & content-authoring accounts (Administrator, Shop Manager, Editor, Author,
 * or any user with edit_posts) from self-deletion so published posts are never wiped.
 */
function sleek_p2a_is_protected_from_self_delete( WP_User $user ) {
	$blocked_roles = array( 'administrator', 'shop_manager', 'editor', 'author' );
	if ( array_intersect( $blocked_roles, (array) $user->roles ) ) {
		return true;
	}
	return user_can( $user, 'manage_options' ) || user_can( $user, 'manage_woocommerce' ) || user_can( $user, 'edit_posts' );
}

/**
 * GET /wp-json/sleek/v1/account/orders (paginated with X-WP-Total / X-WP-TotalPages + allowlisted status filter)
 */
function sleek_p2a_route_account_orders( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_orders' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}

	$page     = max( 1, absint( $request->get_param( 'page' ) ?: 1 ) );
	$per_page = min( 50, max( 1, absint( $request->get_param( 'per_page' ) ?: 10 ) ) );
	$status   = sanitize_key( (string) ( $request->get_param( 'status' ) ?: 'any' ) );
	$allowed_statuses = array( 'any', 'pending', 'processing', 'on-hold', 'completed', 'cancelled', 'refunded', 'failed' );
	if ( ! in_array( $status, $allowed_statuses, true ) ) {
		$status = 'any';
	}

	$args = array(
		'customer_id' => $uid,
		'paginate'    => true,
		'limit'       => $per_page,
		'page'        => $page,
		'orderby'     => 'date',
		'order'       => 'DESC',
	);
	if ( 'any' !== $status ) {
		$args['status'] = $status;
	}

	$results  = wc_get_orders( $args );
	$orders   = ( is_object( $results ) && isset( $results->orders ) && is_array( $results->orders ) ) ? $results->orders : array();
	$total    = ( is_object( $results ) && isset( $results->total ) ) ? (int) $results->total : count( $orders );
	$max_page = ( is_object( $results ) && isset( $results->max_num_pages ) ) ? (int) $results->max_num_pages : 1;

	$items = array();
	foreach ( $orders as $order ) {
		if ( ! is_a( $order, 'WC_Order' ) ) {
			continue;
		}
		$first_name  = '';
		$first_image = '';
		foreach ( $order->get_items() as $line_item ) {
			if ( $line_item instanceof WC_Order_Item_Product ) {
				$first_name = sleek_p2a_decode_label( $line_item->get_name() );
				$prod       = $line_item->get_product();
				if ( $prod && $prod->get_image_id() ) {
					$img = wp_get_attachment_image_url( $prod->get_image_id(), 'woocommerce_thumbnail' );
					if ( is_string( $img ) ) {
						$first_image = $img;
					}
				}
				break;
			}
		}
		$st         = (string) $order->get_status();
		$date_obj   = $order->get_date_created();
		$currency   = (string) $order->get_currency();
		$items[]    = array(
			'id'               => (int) $order->get_id(),
			'order_number'     => (string) $order->get_order_number(),
			'status'           => $st,
			'status_label'     => function_exists( 'wc_get_order_status_name' ) ? sleek_p2a_decode_label( wc_get_order_status_name( $st ) ) : ucfirst( $st ),
			'date_created'     => $date_obj ? $date_obj->date( 'c' ) : '',
			'total'            => (string) $order->get_total(),
			'currency'         => $currency,
			'currency_symbol'  => function_exists( 'get_woocommerce_currency_symbol' ) ? sleek_p2a_decode_label( get_woocommerce_currency_symbol( $currency ) ) : '$',
			'item_count'       => (int) $order->get_item_count(),
			'first_item_name'  => $first_name,
			'first_item_image' => $first_image,
			'can_cancel'       => sleek_p2a_order_can_cancel( $order ),
		);
	}

	$res = new WP_REST_Response( $items, 200 );
	$res->header( 'X-WP-Total', (string) $total );
	$res->header( 'X-WP-TotalPages', (string) max( 1, $max_page ) );
	return sleek_p2a_nocache_headers( $res );
}

/**
 * GET /wp-json/sleek/v1/account/orders/{id} (strict owner check — zero IDOR)
 */
function sleek_p2a_route_account_order_detail( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_order' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$order_id = absint( $request['id'] );
	$order    = wc_get_order( $order_id );
	if ( ! $order || ! is_a( $order, 'WC_Order' ) || (int) $order->get_customer_id() !== $uid ) {
		return new WP_Error( 'sleek_order_not_found', 'Order not found.', array( 'status' => 404 ) );
	}

	$line_items = array();
	foreach ( $order->get_items() as $item_id => $line_item ) {
		if ( ! ( $line_item instanceof WC_Order_Item_Product ) ) {
			continue;
		}
		$image = '';
		$sku   = '';
		$prod  = $line_item->get_product();
		if ( $prod ) {
			$sku = (string) $prod->get_sku();
			if ( $prod->get_image_id() ) {
				$img_url = wp_get_attachment_image_url( $prod->get_image_id(), 'woocommerce_thumbnail' );
				if ( is_string( $img_url ) ) {
					$image = $img_url;
				}
			}
		}
		$meta_list = array();
		foreach ( $line_item->get_formatted_meta_data( '_', true ) as $meta ) {
			$meta_list[] = array(
				'key'   => (string) $meta->key,
				'label' => sleek_p2a_decode_label( wp_strip_all_tags( (string) $meta->display_key ) ),
				'value' => sleek_p2a_decode_label( wp_strip_all_tags( (string) $meta->display_value ) ),
			);
		}
		$line_items[] = array(
			'id'           => (int) $item_id,
			'product_id'   => (int) $line_item->get_product_id(),
			'variation_id' => (int) $line_item->get_variation_id(),
			'name'         => sleek_p2a_decode_label( $line_item->get_name() ),
			'quantity'     => (int) $line_item->get_quantity(),
			'subtotal'     => (string) $line_item->get_subtotal(),
			'total'        => (string) $line_item->get_total(),
			'image'        => $image,
			'sku'          => $sku,
			'meta_data'    => $meta_list,
		);
	}

	$fee_total = 0.0;
	foreach ( $order->get_fees() as $fee ) {
		$fee_total += (float) $fee->get_total();
	}

	$customer_notes = array();
	if ( function_exists( 'wc_get_order_notes' ) ) {
		$notes = wc_get_order_notes( array(
			'order_id' => $order->get_id(),
			'type'     => 'customer',
		) );
		if ( is_array( $notes ) ) {
			foreach ( $notes as $note ) {
				$note_date = ( isset( $note->date_created ) && is_object( $note->date_created ) && method_exists( $note->date_created, 'date' ) )
					? $note->date_created->date( 'c' )
					: (string) ( $note->date_created ?? '' );
				$customer_notes[] = array(
					'id'           => (int) ( $note->id ?? 0 ),
					'content'      => sleek_p2a_decode_label( wp_strip_all_tags( (string) ( $note->content ?? '' ) ) ),
					'date_created' => $note_date,
				);
			}
		}
	}

	$st       = (string) $order->get_status();
	$date_obj = $order->get_date_created();
	$currency = (string) $order->get_currency();

	$payload = array(
		'id'                   => (int) $order->get_id(),
		'order_number'         => (string) $order->get_order_number(),
		'status'               => $st,
		'status_label'         => function_exists( 'wc_get_order_status_name' ) ? sleek_p2a_decode_label( wc_get_order_status_name( $st ) ) : ucfirst( $st ),
		'date_created'         => $date_obj ? $date_obj->date( 'c' ) : '',
		'currency'             => $currency,
		'currency_symbol'      => function_exists( 'get_woocommerce_currency_symbol' ) ? sleek_p2a_decode_label( get_woocommerce_currency_symbol( $currency ) ) : '$',
		'subtotal'             => (string) $order->get_subtotal(),
		'discount_total'       => (string) $order->get_discount_total(),
		'shipping_total'       => (string) $order->get_shipping_total(),
		'total_tax'            => (string) $order->get_total_tax(),
		'fee_total'            => wc_format_decimal( $fee_total ),
		'total'                => (string) $order->get_total(),
		'payment_method_title' => sleek_p2a_decode_label( $order->get_payment_method_title() ),
		'payment_url'          => $order->needs_payment() ? (string) $order->get_checkout_payment_url() : '',
		'can_cancel'           => sleek_p2a_order_can_cancel( $order ),
		'billing'              => (array) $order->get_address( 'billing' ),
		'shipping'             => (array) $order->get_address( 'shipping' ),
		'items'                => $line_items,
		'customer_notes'       => $customer_notes,
	);

	return sleek_p2a_nocache_headers( new WP_REST_Response( $payload, 200 ) );
}

/**
 * POST /wp-json/sleek/v1/account/orders/{id}/cancel (strict owner + pending/on-hold only; 409 otherwise)
 */
function sleek_p2a_route_account_order_cancel( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_order' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$order_id = absint( $request['id'] );
	$order    = wc_get_order( $order_id );
	if ( ! $order || ! is_a( $order, 'WC_Order' ) || (int) $order->get_customer_id() !== $uid ) {
		return new WP_Error( 'sleek_order_not_found', 'Order not found.', array( 'status' => 404 ) );
	}
	if ( ! sleek_p2a_order_can_cancel( $order ) ) {
		return new WP_Error( 'sleek_order_cannot_cancel', 'This order status cannot be cancelled by the customer.', array( 'status' => 409 ) );
	}

	$order->update_status( 'cancelled', 'Order cancelled by customer via mobile app.' );
	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'id'        => (int) $order->get_id(),
		'status'    => (string) $order->get_status(),
		'cancelled' => true,
	), 200 ) );
}

/**
 * GET /wp-json/sleek/v1/account/downloads (authorized customer downloads only)
 */
function sleek_p2a_route_account_downloads( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$raw_downloads = function_exists( 'wc_get_customer_available_downloads' ) ? wc_get_customer_available_downloads( $uid ) : array();
	$items         = array();
	if ( is_array( $raw_downloads ) ) {
		foreach ( $raw_downloads as $dl ) {
			if ( ! is_array( $dl ) ) {
				continue;
			}
			$items[] = array(
				'download_id'         => (string) ( $dl['download_id'] ?? '' ),
				'product_id'          => (int) ( $dl['product_id'] ?? 0 ),
				'product_name'        => sleek_p2a_decode_label( (string) ( $dl['product_name'] ?? '' ) ),
				'download_name'       => sleek_p2a_decode_label( (string) ( $dl['download_name'] ?? ( $dl['file']['name'] ?? '' ) ) ),
				'download_url'        => (string) ( $dl['download_url'] ?? '' ),
				'downloads_remaining' => (string) ( $dl['downloads_remaining'] ?? '' ),
				'access_expires'      => ! empty( $dl['access_expires'] ) ? (string) $dl['access_expires'] : '',
				'order_id'            => (int) ( $dl['order_id'] ?? 0 ),
			);
		}
	}
	return sleek_p2a_nocache_headers( new WP_REST_Response( $items, 200 ) );
}

/**
 * GET /wp-json/sleek/v1/products/{id}/variations (public read-only, published products only)
 * Resolves manage_stock === 'parent' from parent product, preserves "Any" wildcards (""), and decodes HTML entities.
 */
function sleek_p2a_route_product_variations( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_product' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$product_id = absint( $request['id'] );
	$post       = get_post( $product_id );
	if ( ! $post || 'product' !== $post->post_type || 'publish' !== $post->post_status ) {
		return new WP_Error( 'sleek_product_not_found', 'Product not found.', array( 'status' => 404 ) );
	}
	$product = wc_get_product( $product_id );
	if ( ! $product ) {
		return new WP_Error( 'sleek_product_not_found', 'Product not found.', array( 'status' => 404 ) );
	}

	$currency_symbol = function_exists( 'get_woocommerce_currency_symbol' ) ? sleek_p2a_decode_label( get_woocommerce_currency_symbol() ) : '$';
	$attributes_out  = array();

	foreach ( $product->get_attributes() as $attr ) {
		if ( ! ( $attr instanceof WC_Product_Attribute ) ) {
			continue;
		}
		if ( 'variable' === $product->get_type() && ! $attr->get_variation() ) {
			continue;
		}
		$is_tax    = (bool) $attr->is_taxonomy();
		$attr_slug = $is_tax ? (string) $attr->get_name() : sanitize_title( (string) $attr->get_name() );
		$attr_name = sleek_p2a_decode_label( wc_attribute_label( $attr->get_name(), $product ) );
		$options   = array();

		if ( $is_tax ) {
			$terms = wc_get_product_terms( $product_id, $attr->get_name(), array( 'fields' => 'all' ) );
			if ( is_array( $terms ) ) {
				foreach ( $terms as $term ) {
					if ( is_object( $term ) && isset( $term->slug ) ) {
						$options[] = array(
							'value' => (string) $term->slug,
							'label' => sleek_p2a_decode_label( (string) $term->name ),
						);
					}
				}
			}
		} else {
			foreach ( (array) $attr->get_options() as $opt ) {
				$decoded_opt = sleek_p2a_decode_label( (string) $opt );
				$options[]   = array(
					'value' => $decoded_opt,
					'label' => $decoded_opt,
				);
			}
		}

		$attributes_out[] = array(
			'id'          => (int) $attr->get_id(),
			'name'        => $attr_name,
			'slug'        => $attr_slug,
			'is_taxonomy' => $is_tax,
			'options'     => $options,
		);
	}

	$variations_out = array();
	if ( $product->is_type( 'variable' ) ) {
		$parent_manage_stock = (bool) $product->get_manage_stock();
		$parent_stock_qty    = $product->get_stock_quantity();
		$parent_stock_status = (string) $product->get_stock_status();
		$parent_backorders   = (bool) $product->backorders_allowed();
		$parent_image        = $product->get_image_id() ? (string) wp_get_attachment_image_url( $product->get_image_id(), 'woocommerce_single' ) : '';

		foreach ( (array) $product->get_children() as $child_id ) {
			$variation = wc_get_product( $child_id );
			if ( ! $variation || ! is_a( $variation, 'WC_Product_Variation' ) ) {
				continue;
			}
			if ( 'publish' !== $variation->get_status() ) {
				continue;
			}

			// Critical edge case: resolve manage_stock === 'parent' from parent product.
			// Note: WooCommerce returns 'parent' in default 'view' context when variation inherits parent stock.
			$raw_manage_stock = $variation->get_manage_stock();
			if ( 'parent' === $raw_manage_stock ) {
				$manage_stock       = $parent_manage_stock;
				$stock_quantity     = is_null( $parent_stock_qty ) ? null : (int) $parent_stock_qty;
				$stock_status       = $parent_stock_status;
				$backorders_allowed = $parent_backorders;
			} else {
				$manage_stock       = (bool) $raw_manage_stock;
				$v_qty              = $variation->get_stock_quantity();
				$stock_quantity     = is_null( $v_qty ) ? null : (int) $v_qty;
				$stock_status       = (string) $variation->get_stock_status();
				$backorders_allowed = (bool) $variation->backorders_allowed();
			}

			// Preserve "Any" wildcard attributes as empty string "".
			$var_attrs = array();
			foreach ( (array) $variation->get_attributes() as $k => $v ) {
				$clean_key = ( 0 === strpos( (string) $k, 'attribute_' ) ) ? substr( (string) $k, 10 ) : (string) $k;
				$var_attrs[ $clean_key ] = is_null( $v ) ? '' : sleek_p2a_decode_label( (string) $v );
			}

			$var_image = $parent_image;
			if ( $variation->get_image_id() ) {
				$img_url = wp_get_attachment_image_url( $variation->get_image_id(), 'woocommerce_single' );
				if ( is_string( $img_url ) && '' !== $img_url ) {
					$var_image = $img_url;
				}
			}

			$variations_out[] = array(
				'id'                 => (int) $variation->get_id(),
				'attributes'         => $var_attrs,
				'price'              => (string) $variation->get_price(),
				'regular_price'      => (string) $variation->get_regular_price(),
				'sale_price'         => (string) $variation->get_sale_price(),
				'on_sale'            => (bool) $variation->is_on_sale(),
				'currency_symbol'    => $currency_symbol,
				'sku'                => (string) $variation->get_sku(),
				'image'              => $var_image,
				'stock_status'       => $stock_status,
				'stock_quantity'     => $stock_quantity,
				'manage_stock'       => $manage_stock,
				'backorders_allowed' => $backorders_allowed,
				'purchasable'        => (bool) $variation->is_purchasable(),
				'description'        => sleek_p2a_decode_label( wp_strip_all_tags( (string) $variation->get_description() ) ),
			);
		}
	}

	return new WP_REST_Response( array(
		'product_id'        => (int) $product->get_id(),
		'type'              => (string) $product->get_type(),
		'sold_individually' => (bool) $product->is_sold_individually(),
		'attributes'        => $attributes_out,
		'variations'        => $variations_out,
	), 200 );
}

/**
 * Anonymize a customer's WooCommerce orders in bounded batches (50 IDs per batch)
 * to avoid PHP memory exhaustion or request timeouts on repeat customers.
 */
function sleek_p2a_anonymize_customer_orders( $user_id ) {
	$uid = absint( $user_id );
	if ( $uid <= 0 || ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_orders' ) || ! function_exists( 'wc_get_order' ) ) {
		return 0;
	}
	$total_anonymized = 0;
	$batch_size       = 50;
	$max_batches      = 200;
	for ( $batch = 0; $batch < $max_batches; $batch++ ) {
		$order_ids = wc_get_orders( array(
			'customer_id' => $uid,
			'limit'       => $batch_size,
			'return'      => 'ids',
			'orderby'     => 'ID',
			'order'       => 'ASC',
		) );
		if ( ! is_array( $order_ids ) || empty( $order_ids ) ) {
			break;
		}
		$changed_in_batch = 0;
		foreach ( $order_ids as $oid ) {
			$order = wc_get_order( (int) $oid );
			if ( $order && is_a( $order, 'WC_Order' ) && (int) $order->get_customer_id() === $uid ) {
				$order->set_customer_id( 0 );
				$order->save();
				$changed_in_batch++;
				$total_anonymized++;
			}
		}
		if ( $changed_in_batch <= 0 || count( $order_ids ) < $batch_size ) {
			break;
		}
	}
	return $total_anonymized;
}

/**
 * DELETE /wp-json/sleek/v1/account (App Store Guideline 5.1.1(v) safe deletion)
 * Explicitly blocks administrator and shop_manager deletion via mobile API.
 * Strictly rate limited (max 5 attempts / 15 min per user + IP) to prevent password brute-force.
 */
function sleek_p2a_route_delete_account( WP_REST_Request $request ) {
	$user_id = sleek_p2a_get_auth_user_id();
	if ( $user_id <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$rl = sleek_p2a_rate_limit_check( 'delete_account_u_' . $user_id, 5, 900 );
	if ( is_wp_error( $rl ) ) {
		return $rl;
	}
	$user = get_user_by( 'id', $user_id );
	if ( ! $user ) {
		return new WP_Error( 'sleek_user_missing', 'Account not found.', array( 'status' => 404 ) );
	}

	if ( sleek_p2a_is_protected_from_self_delete( $user ) ) {
		return new WP_Error( 'sleek_privileged_delete_blocked', 'Accounts with publishing or store management privileges (administrator, shop_manager, editor, author) cannot be deleted via the mobile API.', array( 'status' => 403 ) );
	}

	$body     = (array) $request->get_json_params();
	$password = (string) ( $body['password'] ?? '' );
	if ( '' === $password || ! wp_check_password( $password, $user->user_pass, $user->ID ) ) {
		return new WP_Error( 'sleek_reauth_failed', 'Password re-verification failed.', array( 'status' => 403 ) );
	}

	sleek_p2a_bump_token_version( $user->ID );
	sleek_p2a_revoke_refresh_token( $user->ID );
	if ( class_exists( 'WP_Session_Tokens' ) ) {
		WP_Session_Tokens::get_instance( $user->ID )->destroy_all();
	}

	sleek_p2a_anonymize_customer_orders( $user->ID );

	require_once ABSPATH . 'wp-admin/includes/user.php';
	$deleted = wp_delete_user( $user->ID );
	if ( ! $deleted ) {
		return new WP_Error( 'sleek_delete_failed', 'Could not delete user account.', array( 'status' => 500 ) );
	}
	return sleek_p2a_nocache_headers( new WP_REST_Response( array( 'deleted' => true ), 200 ) );
}

/**
 * Sanitize and validate cart item specs passed from the mobile app's Store API cart.
 */
function sleek_p2a_sanitize_checkout_items( $raw_items ) {
	if ( ! is_array( $raw_items ) ) {
		return array();
	}
	$clean = array();
	foreach ( array_slice( $raw_items, 0, 100 ) as $entry ) {
		if ( ! is_array( $entry ) ) {
			continue;
		}
		$pid = absint( $entry['product_id'] ?? $entry['id'] ?? 0 );
		$vid = absint( $entry['variation_id'] ?? 0 );
		$qty = max( 1, min( 999, absint( $entry['quantity'] ?? 1 ) ) );
		if ( $pid <= 0 && $vid <= 0 ) {
			continue;
		}
		$vattrs = array();
		if ( isset( $entry['variation'] ) && is_array( $entry['variation'] ) ) {
			foreach ( $entry['variation'] as $k => $v ) {
				if ( is_array( $v ) && isset( $v['attribute'] ) ) {
					$ak = sanitize_text_field( (string) $v['attribute'] );
					$av = sanitize_text_field( (string) ( $v['value'] ?? '' ) );
					if ( '' !== $ak ) {
						$vattrs[ $ak ] = $av;
					}
				} elseif ( is_string( $k ) && is_scalar( $v ) ) {
					$ak = sanitize_text_field( $k );
					$av = sanitize_text_field( (string) $v );
					if ( '' !== $ak ) {
						$vattrs[ $ak ] = $av;
					}
				}
			}
		}
		$clean[] = array(
			'product_id'   => $pid,
			'variation_id' => $vid,
			'quantity'     => $qty,
			'variation'    => $vattrs,
		);
	}
	return $clean;
}

/**
 * Sanitize coupon codes passed from the mobile app's Store API cart.
 */
function sleek_p2a_sanitize_checkout_coupons( $raw_coupons ) {
	if ( ! is_array( $raw_coupons ) ) {
		return array();
	}
	$clean = array();
	foreach ( array_slice( $raw_coupons, 0, 20 ) as $entry ) {
		$code = is_array( $entry ) ? (string) ( $entry['code'] ?? '' ) : (string) $entry;
		$code = sanitize_text_field( trim( $code ) );
		if ( '' !== $code ) {
			$clean[] = $code;
		}
	}
	return array_values( array_unique( $clean ) );
}

/**
 * Hydrate WooCommerce's live WC()->cart from validated Store API cart items and coupons.
 * Handles both simple products and variations (including Store API items where id is the variation ID).
 */
function sleek_p2a_hydrate_wc_cart( $items, $coupons = array(), $replace = true ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'WC' ) ) {
		return 0;
	}
	if ( is_null( WC()->session ) && method_exists( WC(), 'initialize_session' ) ) {
		WC()->initialize_session();
	}
	if ( WC()->session && method_exists( WC()->session, 'set_customer_session_cookie' ) ) {
		WC()->session->set_customer_session_cookie( true );
	}
	if ( is_null( WC()->cart ) && function_exists( 'wc_load_cart' ) ) {
		wc_load_cart();
	}
	if ( ! WC()->cart ) {
		return 0;
	}

	if ( $replace && ! empty( $items ) ) {
		WC()->cart->empty_cart( true );
	}

	$added = 0;
	foreach ( (array) $items as $item ) {
		$pid    = absint( $item['product_id'] ?? 0 );
		$vid    = absint( $item['variation_id'] ?? 0 );
		$qty    = max( 1, min( 999, absint( $item['quantity'] ?? 1 ) ) );
		$vattrs = isset( $item['variation'] ) && is_array( $item['variation'] ) ? $item['variation'] : array();

		$target_id = $vid > 0 ? $vid : $pid;
		$prod      = function_exists( 'wc_get_product' ) ? wc_get_product( $target_id ) : null;
		if ( ! $prod || 'publish' !== $prod->get_status() || ! $prod->is_purchasable() ) {
			continue;
		}
		if ( $prod->is_type( 'variation' ) ) {
			$vid    = (int) $prod->get_id();
			$pid    = (int) $prod->get_parent_id();
			$parent = wc_get_product( $pid );
			if ( ! $parent || 'publish' !== $parent->get_status() || post_password_required( $pid ) ) {
				continue;
			}
			// Build normalized attribute_* array for WooCommerce add_to_cart.
			$normalized_attrs = array();
			$stored_attrs     = (array) $prod->get_variation_attributes();
			foreach ( $stored_attrs as $ak => $av ) {
				if ( '' !== (string) $av ) {
					$normalized_attrs[ $ak ] = (string) $av;
				}
			}
			foreach ( $vattrs as $rk => $rv ) {
				$key_norm = ( 0 === strpos( $rk, 'attribute_' ) ) ? $rk : 'attribute_' . sanitize_title( $rk );
				if ( '' !== (string) $rv ) {
					$normalized_attrs[ $key_norm ] = (string) $rv;
				}
			}
			$vattrs = $normalized_attrs;
		} else {
			if ( post_password_required( $pid ) ) {
				continue;
			}
			$vid    = 0;
			$vattrs = array();
		}

		$cart_key = WC()->cart->add_to_cart( $pid, $qty, $vid, $vattrs );
		if ( $cart_key ) {
			$added++;
		}
	}

	foreach ( (array) $coupons as $code ) {
		$clean_code = sanitize_text_field( (string) $code );
		if ( '' !== $clean_code && ! WC()->cart->has_discount( $clean_code ) ) {
			WC()->cart->apply_coupon( $clean_code );
		}
	}

	WC()->cart->calculate_totals();
	if ( WC()->session && method_exists( WC()->session, 'save_data' ) ) {
		WC()->session->save_data();
	}
	return $added;
}

/**
 * Real handler for sleek_merge_guest_cart action fired on login.
 */
function sleek_p2a_handle_merge_guest_cart( $user_id, $cart_token = '', $guest_items = array(), $guest_coupons = array() ) {
	if ( ! sleek_p2a_woo_active() || empty( $guest_items ) ) {
		return;
	}
	$uid = absint( $user_id );
	if ( $uid > 0 ) {
		wp_set_current_user( $uid );
	}
	sleek_p2a_hydrate_wc_cart( $guest_items, $guest_coupons, false );
}
add_action( 'sleek_merge_guest_cart', 'sleek_p2a_handle_merge_guest_cart', 10, 4 );

/**
 * POST /wp-json/sleek/v1/cart/merge — merges mobile guest cart items into authenticated user's WC cart.
 */
function sleek_p2a_route_cart_merge( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$body    = (array) $request->get_json_params();
	$items   = sleek_p2a_sanitize_checkout_items( $body['items'] ?? array() );
	$coupons = sleek_p2a_sanitize_checkout_coupons( $body['coupons'] ?? array() );

	wp_set_current_user( $uid );
	$added      = sleek_p2a_hydrate_wc_cart( $items, $coupons, false );
	$cart_count = ( function_exists( 'WC' ) && WC()->cart ) ? (int) WC()->cart->get_cart_contents_count() : $added;

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'merged'      => true,
		'items_added' => $added,
		'cart_count'  => $cart_count,
	), 200 ) );
}

/**
 * POST /wp-json/sleek/v1/checkout/session
 * Issues a 60-second single-use 256-bit CSPRNG handoff token carrying validated cart items & coupons.
 */
function sleek_p2a_route_checkout_session( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}

	$body      = (array) $request->get_json_params();
	$items     = sleek_p2a_sanitize_checkout_items( $body['items'] ?? array() );
	$coupons   = sleek_p2a_sanitize_checkout_coupons( $body['coupons'] ?? array() );
	$raw_token = bin2hex( random_bytes( 32 ) ); // 256-bit single-use token
	$hash      = hash( 'sha256', $raw_token );
	$user_id   = sleek_p2a_get_auth_user_id();
	$cart_tok  = sleek_p2a_get_auth_cart_token();
	$ip        = sleek_p2a_get_client_ip();

	set_transient(
		'sleek_chk_' . $hash,
		array(
			'user_id'       => $user_id,
			'auth_verified' => ( $user_id > 0 ),
			'cart_token'    => $cart_tok,
			'items'         => $items,
			'coupons'       => $coupons,
			'ip_hash'       => hash( 'sha256', $ip ),
			'created_at'    => time(),
		),
		SLEEK_P2A_CHECKOUT_TTL
	);

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'checkout_url'            => add_query_arg( array( 'sleek_checkout' => '1' ), home_url( '/' ) ),
		'handoff_token'           => $raw_token,
		'method'                  => 'POST',
		'expires_in'              => SLEEK_P2A_CHECKOUT_TTL,
		'items_count'             => count( $items ),
		'order_received_endpoint' => sanitize_title( (string) get_option( 'woocommerce_checkout_order_received_endpoint', 'order-received' ) ),
		'attribution'             => array( 'utm_source' => 'Mobile App' ),
	), 200 ) );
}

/**
 * Atomically claim and consume a single-use checkout handoff transient.
 * Returns the session payload on first valid claim, or null if missing, expired, or already claimed.
 */
function sleek_p2a_claim_checkout_session( $tkey ) {
	$session = get_transient( $tkey );
	if ( ! is_array( $session ) ) {
		return null;
	}
	$created_at = isset( $session['created_at'] ) ? (int) $session['created_at'] : 0;
	if ( $created_at <= 0 || ( time() - $created_at ) > SLEEK_P2A_CHECKOUT_TTL ) {
		delete_transient( $tkey );
		return null;
	}
	if ( wp_using_ext_object_cache() ) {
		if ( ! delete_transient( $tkey ) ) {
			return null;
		}
		return $session;
	}
	global $wpdb;
	$deleted_rows = $wpdb->delete(
		$wpdb->options,
		array( 'option_name' => '_transient_' . $tkey ),
		array( '%s' )
	);
	delete_transient( $tkey );
	if ( 1 !== (int) $deleted_rows ) {
		return null;
	}
	return $session;
}

/**
 * Render an escaped minimal HTML error page and exit immediately for invalid/replayed/forbidden checkout handoffs.
 */
function sleek_p2a_checkout_abort( $status_code, $title, $message ) {
	sleek_p2a_send_html_nocache_headers();
	status_header( (int) $status_code );
	header( 'Content-Type: text/html; charset=utf-8' );
	header( 'X-Robots-Tag: noindex, nofollow', true );
	echo '<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>' . esc_html( $title ) . '</title></head><body style="font-family:system-ui,-apple-system,sans-serif;padding:32px;background:#f8fafc;color:#0f172a"><main style="max-width:440px;margin:40px auto;background:#fff;border:1px solid #e2e8f0;border-radius:14px;padding:24px"><h1 style="margin:0 0 8px;font-size:18px">' . esc_html( $title ) . '</h1><p style="margin:0;color:#475569;font-size:14px;line-height:1.5">' . esc_html( $message ) . '</p></main></body></html>';
	exit;
}

/**
 * Issue a short-lived HMAC-SHA256 signed value for the checkout-only HttpOnly cookie sleek_app_shell.
 * Bound to the checkout_shell purpose and signed with wp_salt('auth').
 */
function sleek_p2a_sign_app_shell_cookie( $ttl = 1800 ) {
	$exp = time() + max( 60, min( 3600, (int) $ttl ) );
	$mac = hash_hmac( 'sha256', 'checkout_shell|' . $exp, wp_salt( 'auth' ) );
	return $exp . '.' . $mac;
}

/**
 * Verify the HMAC-SHA256 signed sleek_app_shell cookie value.
 */
function sleek_p2a_verify_app_shell_cookie( $raw_value = null ) {
	if ( null === $raw_value ) {
		if ( ! isset( $_COOKIE['sleek_app_shell'] ) ) {
			return false;
		}
		$raw_value = sanitize_text_field( wp_unslash( $_COOKIE['sleek_app_shell'] ) );
	}
	$raw_value = trim( (string) $raw_value );
	if ( '' === $raw_value || false === strpos( $raw_value, '.' ) ) {
		return false;
	}
	$parts = explode( '.', $raw_value, 2 );
	if ( 2 !== count( $parts ) ) {
		return false;
	}
	list( $exp_str, $mac ) = $parts;
	if ( ! ctype_digit( $exp_str ) || 64 !== strlen( $mac ) || ! ctype_xdigit( $mac ) ) {
		return false;
	}
	$exp = (int) $exp_str;
	$now = time();
	if ( $exp <= $now || $exp > ( $now + 7200 ) ) {
		return false;
	}
	$expected = hash_hmac( 'sha256', 'checkout_shell|' . $exp_str, wp_salt( 'auth' ) );
	return hash_equals( $expected, $mac );
}

/**
 * Return true when the current WordPress request targets a WooCommerce checkout, payment,
 * order-received, or wc-ajax checkout route.
 */
function sleek_p2a_is_checkout_or_payment_route() {
	if ( ! sleek_p2a_woo_active() ) {
		return false;
	}
	if ( isset( $_GET['wc-ajax'] ) ) {
		$wc_ajax = sanitize_key( wp_unslash( $_GET['wc-ajax'] ) );
		$allowed_ajax = array( 'checkout', 'update_order_review', 'apply_coupon', 'remove_coupon', 'update_shipping_method', 'get_refreshed_fragments' );
		if ( in_array( $wc_ajax, $allowed_ajax, true ) ) {
			return true;
		}
	}
	if ( function_exists( 'is_checkout' ) && is_checkout() ) {
		return true;
	}
	if ( function_exists( 'is_order_received_page' ) && is_order_received_page() ) {
		return true;
	}
	if ( function_exists( 'is_wc_endpoint_url' ) && ( is_wc_endpoint_url( 'order-received' ) || is_wc_endpoint_url( 'order-pay' ) ) ) {
		return true;
	}
	return false;
}

/**
 * True only on WooCommerce checkout/order-received/payment routes accompanied by a valid
 * HMAC-SHA256 signed sleek_app_shell cookie.
 */
function sleek_p2a_is_active_app_checkout_shell() {
	return sleek_p2a_is_checkout_or_payment_route() && sleek_p2a_verify_app_shell_cookie();
}

/**
 * Scoped 1-hour cookie expiration used for mobile checkout auth cookies.
 */
function sleek_p2a_checkout_auth_cookie_expiration() {
	return 3600;
}

/**
 * Reset in-memory WooCommerce session, customer, and cart state when switching user/guest identity
 * during a checkout handoff so a prior logged-in buyer's session cannot bleed into a guest checkout.
 */
function sleek_p2a_reset_wc_session_for_handoff( $clear_session_cookie = false ) {
	if ( ! function_exists( 'WC' ) ) {
		return;
	}
	if ( $clear_session_cookie ) {
		$wc_cookie_name = 'wp_woocommerce_session_' . COOKIEHASH;
		unset( $_COOKIE[ $wc_cookie_name ] );
		if ( ! headers_sent() && function_exists( 'wc_setcookie' ) ) {
			wc_setcookie( $wc_cookie_name, '', time() - YEAR_IN_SECONDS );
		}
	}
	WC()->session  = null;
	WC()->customer = null;
	WC()->cart     = null;
}

/**
 * Redeem single-use 60s checkout handoff token on template_redirect (before HTTP headers are sent),
 * establish or clear WordPress auth cookies, hydrate WC()->cart, issue the signed sleek_app_shell cookie,
 * and send a 303 See Other Post/Redirect/Get redirect straight onto WooCommerce's real Checkout page
 * (wc_get_checkout_url()) so Classic Shortcode Checkout, WooCommerce Block Checkout, Stripe/PayPal/WooPayments,
 * and logged-in checkout nonces all execute 100% natively.
 */
function sleek_p2a_checkout_redeem_handoff() {
	if ( ! isset( $_GET['sleek_checkout'] ) || '1' !== (string) $_GET['sleek_checkout'] ) {
		return;
	}
	if ( ! sleek_p2a_woo_active() ) {
		return;
	}

	sleek_p2a_send_html_nocache_headers();

	$req_method = strtoupper( (string) ( $_SERVER['REQUEST_METHOD'] ?? 'GET' ) );

	// Login-CSRF protection: reject cross-origin POST requests.
	if ( 'POST' === $req_method && ! empty( $_SERVER['HTTP_ORIGIN'] ) ) {
		$origin_host = strtolower( (string) wp_parse_url( sanitize_text_field( wp_unslash( $_SERVER['HTTP_ORIGIN'] ) ), PHP_URL_HOST ) );
		$site_host   = strtolower( (string) wp_parse_url( home_url( '/' ), PHP_URL_HOST ) );
		if ( '' === $origin_host || '' === $site_host || $origin_host !== $site_host ) {
			sleek_p2a_checkout_abort( 403, 'Checkout Forbidden', 'Cross-origin checkout handoff is not allowed.' );
		}
	}

	// Read single-use handoff token exclusively from POST body or short-lived HttpOnly cookie (never query string).
	$has_submitted = ( 'POST' === $req_method ) || isset( $_POST['sleek_handoff_token'] ) || isset( $_COOKIE['sleek_handoff_token'] );
	if ( ! $has_submitted ) {
		if ( sleek_p2a_verify_app_shell_cookie() && function_exists( 'wc_get_checkout_url' ) ) {
			wp_safe_redirect( add_query_arg( array( 'sleek_app_shell' => '1' ), wc_get_checkout_url() ), 303 );
			exit;
		}
		sleek_p2a_checkout_abort( 410, 'Checkout Session Expired', 'Checkout session expired or missing. Please return to the app and try again.' );
	}

	$handoff = '';
	if ( isset( $_POST['sleek_handoff_token'] ) ) {
		$handoff = sanitize_text_field( wp_unslash( $_POST['sleek_handoff_token'] ) );
	} elseif ( isset( $_COOKIE['sleek_handoff_token'] ) ) {
		$handoff = sanitize_text_field( wp_unslash( $_COOKIE['sleek_handoff_token'] ) );
	}

	if ( '' === $handoff || 64 !== strlen( $handoff ) || ! ctype_xdigit( $handoff ) ) {
		sleek_p2a_checkout_abort( 410, 'Checkout Session Expired', 'Checkout session expired or already used. Please return to the app and try again.' );
	}

	$tkey    = 'sleek_chk_' . hash( 'sha256', $handoff );
	$session = sleek_p2a_claim_checkout_session( $tkey );
	if ( ! is_array( $session ) ) {
		sleek_p2a_checkout_abort( 410, 'Checkout Session Expired', 'Checkout session expired or already used. Please return to the app and try again.' );
	}

	$prev_uid    = (int) get_current_user_id();
	$session_uid = isset( $session['user_id'] ) ? (int) $session['user_id'] : 0;
	if ( $session_uid > 0 && ! empty( $session['auth_verified'] ) ) {
		if ( $prev_uid > 0 && $prev_uid !== $session_uid ) {
			wp_clear_auth_cookie();
		}
		wp_set_current_user( $session_uid );
		add_filter( 'auth_cookie_expiration', 'sleek_p2a_checkout_auth_cookie_expiration', 99 );
		wp_set_auth_cookie( $session_uid, false, is_ssl() );
		remove_filter( 'auth_cookie_expiration', 'sleek_p2a_checkout_auth_cookie_expiration', 99 );
		if ( $prev_uid !== $session_uid ) {
			sleek_p2a_reset_wc_session_for_handoff( true );
		}
	} else {
		// Guest checkout isolation: always wipe any prior logged-in buyer's auth cookie and WC session.
		wp_clear_auth_cookie();
		wp_set_current_user( 0 );
		foreach ( array_keys( $_COOKIE ) as $ck ) {
			if ( 0 === strpos( (string) $ck, 'wordpress_logged_in_' ) || 0 === strpos( (string) $ck, 'wordpress_sec_' ) || 0 === strpos( (string) $ck, 'wordpress_' ) ) {
				unset( $_COOKIE[ $ck ] );
			}
		}
		sleek_p2a_reset_wc_session_for_handoff( true );
	}

	// Hydrate WooCommerce session & cart from handed-off Store API items & coupons.
	$items   = isset( $session['items'] ) && is_array( $session['items'] ) ? $session['items'] : array();
	$coupons = isset( $session['coupons'] ) && is_array( $session['coupons'] ) ? $session['coupons'] : array();
	if ( function_exists( 'WC' ) ) {
		if ( is_null( WC()->session ) && method_exists( WC(), 'initialize_session' ) ) {
			WC()->initialize_session();
		}
		if ( is_null( WC()->customer ) && class_exists( 'WC_Customer' ) ) {
			WC()->customer = new WC_Customer( $session_uid > 0 ? $session_uid : 0, true );
		}
		if ( WC()->session && method_exists( WC()->session, 'set_customer_session_cookie' ) ) {
			WC()->session->set_customer_session_cookie( true );
		}
		if ( is_null( WC()->cart ) && function_exists( 'wc_load_cart' ) ) {
			wc_load_cart();
		}
		if ( ! empty( $items ) ) {
			sleek_p2a_hydrate_wc_cart( $items, $coupons, true );
		} elseif ( WC()->cart ) {
			WC()->cart->calculate_totals();
		}
		if ( WC()->session ) {
			WC()->session->set( 'sleek_mobile_app_checkout', true );
			if ( method_exists( WC()->session, 'save_data' ) ) {
				WC()->session->save_data();
			}
		}
	}

	// Issue HMAC-SHA256 signed HttpOnly cookie valid 30 minutes strictly for checkout shell & payment return routes.
	if ( ! headers_sent() ) {
		setcookie(
			'sleek_app_shell',
			sleek_p2a_sign_app_shell_cookie( 1800 ),
			array(
				'expires'  => time() + 1800,
				'path'     => '/',
				'secure'   => is_ssl(),
				'httponly' => true,
				'samesite' => 'Lax',
			)
		);
		// Expire any legacy unsigned cookie if present.
		if ( isset( $_COOKIE['sleek_mobile_app_checkout'] ) ) {
			setcookie(
				'sleek_mobile_app_checkout',
				'',
				array(
					'expires'  => time() - 3600,
					'path'     => '/',
					'secure'   => is_ssl(),
					'httponly' => true,
					'samesite' => 'Lax',
				)
			);
		}
	}

	// Post/Redirect/Get (HTTP 303 See Other) onto WooCommerce's real Checkout page so is_checkout() is true,
	// Stripe/PayPal/Block Checkout scripts load natively, and logged-in nonces match the freshly set auth cookie.
	$checkout_target = function_exists( 'wc_get_checkout_url' ) ? wc_get_checkout_url() : home_url( '/checkout/' );
	$checkout_target = add_query_arg( array( 'sleek_app_shell' => '1' ), $checkout_target );
	wp_safe_redirect( $checkout_target, 303 );
	exit;
}
add_action( 'template_redirect', 'sleek_p2a_checkout_redeem_handoff', 5 );

/**
 * Send anti-cache and noindex headers on active mobile app checkout/order-received shell pages.
 */
function sleek_p2a_checkout_shell_headers() {
	if ( ! sleek_p2a_is_active_app_checkout_shell() ) {
		return;
	}
	sleek_p2a_send_html_nocache_headers();
	if ( ! headers_sent() ) {
		header( 'X-Robots-Tag: noindex, nofollow', true );
	}
}
add_action( 'template_redirect', 'sleek_p2a_checkout_shell_headers', 10 );

/**
 * Hide website theme header/nav/footer chrome on the real WooCommerce Checkout page when viewed
 * inside the mobile WebView with a valid signed sleek_app_shell cookie, leaving checkout blocks,
 * payment gateway iframes, and WooCommerce notices 100% intact.
 */
function sleek_p2a_checkout_shell_head_css() {
	if ( ! sleek_p2a_is_active_app_checkout_shell() ) {
		return;
	}
	echo '<meta name="robots" content="noindex, nofollow" />';
	echo '<style id="sleek-p2a-app-checkout-shell">'
		. 'header,nav,footer,.site-header,.site-footer,#masthead,#colophon,.wp-block-template-part,.woocommerce-breadcrumb,#wpadminbar{display:none!important;}'
		. 'html{margin-top:0!important;}'
		. 'body{margin:0;padding:12px 14px 32px;background:#f8fafc;}'
		. 'main,.woocommerce,.wp-block-woocommerce-checkout{max-width:720px;margin:0 auto!important;}'
		. '.woocommerce-error,.woocommerce-info,.woocommerce-message,.woocommerce-NoticeGroup,.woocommerce-NoticeGroup-checkout{display:block!important;visibility:visible!important;}'
		. '</style>';
}
add_action( 'wp_head', 'sleek_p2a_checkout_shell_head_css', 99 );

/**
 * Stamp WooCommerce Order Attribution (utm_source: Mobile App) on mobile checkout orders
 * for both Classic Shortcode Checkout and WooCommerce Block Checkout.
 */
function sleek_p2a_stamp_order_attribution( $order ) {
	if ( ! sleek_p2a_woo_active() || ! is_a( $order, 'WC_Order' ) ) {
		return;
	}
	$is_mobile = sleek_p2a_verify_app_shell_cookie()
		|| ( isset( $_GET['sleek_app_shell'] ) && '1' === (string) $_GET['sleek_app_shell'] )
		|| ( isset( $_GET['sleek_checkout'] ) && '1' === (string) $_GET['sleek_checkout'] );
	if ( ! $is_mobile && function_exists( 'WC' ) && WC()->session && WC()->session->get( 'sleek_mobile_app_checkout' ) ) {
		$is_mobile = true;
	}
	if ( $is_mobile ) {
		$order->update_meta_data( '_wc_order_attribution_source_type', 'utm' );
		$order->update_meta_data( '_wc_order_attribution_utm_source', 'Mobile App' );
		$order->update_meta_data( '_sleek_press2app_source', 'Mobile App' );
	}
}
add_action( 'woocommerce_checkout_create_order', 'sleek_p2a_stamp_order_attribution', 20, 1 );

/**
 * Also stamp order attribution when orders are placed via WooCommerce Store API / Block Checkout.
 */
function sleek_p2a_stamp_store_api_order_attribution( $order ) {
	if ( ! sleek_p2a_woo_active() || ! is_a( $order, 'WC_Order' ) ) {
		return;
	}
	sleek_p2a_stamp_order_attribution( $order );
	if ( 'Mobile App' === (string) $order->get_meta( '_sleek_press2app_source', true ) ) {
		$order->save();
	}
}
add_action( 'woocommerce_store_api_checkout_order_processed', 'sleek_p2a_stamp_store_api_order_attribution', 20, 1 );

/**
 * Emit SleekBridge / ReactNativeWebView postMessage on order completion (once per page load).
 */
function sleek_p2a_woocommerce_thankyou_bridge( $order_id ) {
	if ( ! sleek_p2a_woo_active() || ! $order_id ) {
		return;
	}
	$order = wc_get_order( $order_id );
	if ( ! $order ) {
		return;
	}
	$payload = array(
		'event'              => 'order_complete',
		'order_id'           => (int) $order->get_id(),
		'order_key'          => (string) $order->get_order_key(),
		'order_received_url' => function_exists( 'wc_get_endpoint_url' ) ? wc_get_endpoint_url( 'order-received', $order->get_id(), wc_get_checkout_url() ) : '',
		'utm_source'         => 'Mobile App',
	);
	echo '<script>(function(){if(window.__sleekOrderCompleteSent)return;window.__sleekOrderCompleteSent=true;var d=' . wp_json_encode( $payload ) . ';if(window.SleekBridge&&typeof window.SleekBridge.postMessage==="function"){window.SleekBridge.postMessage(JSON.stringify(d));}else if(window.ReactNativeWebView&&typeof window.ReactNativeWebView.postMessage==="function"){window.ReactNativeWebView.postMessage(JSON.stringify(d));}})();</script>';
}
add_action( 'woocommerce_thankyou', 'sleek_p2a_woocommerce_thankyou_bridge', 20, 1 );

/**
 * Fallback order-complete bridge in wp_footer for Block Checkout order-received templates.
 */
function sleek_p2a_footer_order_received_bridge() {
	if ( ! sleek_p2a_is_active_app_checkout_shell() || ! function_exists( 'is_order_received_page' ) || ! is_order_received_page() ) {
		return;
	}
	$order_id = absint( get_query_var( 'order-received' ) );
	if ( $order_id > 0 ) {
		sleek_p2a_woocommerce_thankyou_bridge( $order_id );
	}
}
add_action( 'wp_footer', 'sleek_p2a_footer_order_received_bridge', 99 );

/**
 * GET /wp-json/sleek/v1/barcode/{sku}
 * Prepared SQL lookup on _sku postmeta (zero paid barcode plugin required).
 */
function sleek_p2a_route_barcode_lookup( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active.', array( 'status' => 400 ) );
	}
	global $wpdb;
	$sku = sanitize_text_field( (string) $request['sku'] );
	$product_id = (int) $wpdb->get_var(
		$wpdb->prepare(
			"SELECT pm.post_id FROM {$wpdb->postmeta} pm INNER JOIN {$wpdb->posts} p ON p.ID = pm.post_id WHERE pm.meta_key = %s AND pm.meta_value = %s AND p.post_type IN ('product','product_variation') AND p.post_status = 'publish' LIMIT 1",
			'_sku',
			$sku
		)
	);
	if ( $product_id <= 0 ) {
		return new WP_Error( 'sleek_barcode_not_found', 'No published product found for that SKU.', array( 'status' => 404 ) );
	}
	$product = wc_get_product( $product_id );
	if ( ! $product || 'publish' !== $product->get_status() ) {
		return new WP_Error( 'sleek_barcode_not_found', 'Product unavailable.', array( 'status' => 404 ) );
	}
	// Verify both variation and parent (or simple product) are published, visible, and not password-protected.
	if ( $product->is_type( 'variation' ) ) {
		$parent_id = (int) $product->get_parent_id();
		$parent    = $parent_id > 0 ? wc_get_product( $parent_id ) : null;
		if ( ! $parent || 'publish' !== $parent->get_status() || ! $parent->is_visible() || post_password_required( $parent_id ) ) {
			return new WP_Error( 'sleek_barcode_not_found', 'No published product found for that SKU.', array( 'status' => 404 ) );
		}
	} else {
		if ( ! $product->is_visible() || post_password_required( $product->get_id() ) ) {
			return new WP_Error( 'sleek_barcode_not_found', 'No published product found for that SKU.', array( 'status' => 404 ) );
		}
	}
	$data = array(
		'id'        => (int) $product->get_id(),
		'parent_id' => $product->is_type( 'variation' ) ? (int) $product->get_parent_id() : (int) $product->get_id(),
		'sku'       => (string) $product->get_sku(),
		'title'     => sleek_p2a_decode_label( (string) $product->get_name() ),
		'slug'      => (string) $product->get_slug(),
		'price'     => (string) $product->get_price(),
		'permalink' => (string) get_permalink( $product->get_id() ),
	);
	return new WP_REST_Response( apply_filters( 'sleek_prepare_product', $data, $product ), 200 );
}

/**
 * Register private custom post type for persistent Mobile Contact Inquiries so customer leads
 * are never lost even when PHP wp_mail() / SMTP is not configured on the host.
 */
function sleek_p2a_register_inquiry_cpt() {
	register_post_type(
		'sleek_p2a_inquiry',
		array(
			'labels'          => array(
				'name'          => 'Press2App Inquiries',
				'singular_name' => 'Press2App Inquiry',
				'menu_name'     => 'Press2App Inquiries',
				'not_found'     => 'No mobile app inquiries received yet.',
			),
			'public'          => false,
			'show_ui'         => true,
			'show_in_menu'    => 'options-general.php',
			'capability_type' => 'post',
			'capabilities'    => array(
				'create_posts' => 'do_not_allow',
			),
			'map_meta_cap'    => true,
			'supports'        => array( 'title', 'editor' ),
		)
	);
}
add_action( 'init', 'sleek_p2a_register_inquiry_cpt', 5 );

function sleek_p2a_inquiry_admin_columns( $columns ) {
	return array(
		'cb'               => $columns['cb'] ?? '<input type="checkbox" />',
		'title'            => 'Subject',
		'sleek_sender'     => 'Sender',
		'sleek_email'      => 'Email',
		'sleek_mail_state' => 'Email Delivery',
		'sleek_status'     => 'Status',
		'date'             => 'Received',
	);
}
add_filter( 'manage_sleek_p2a_inquiry_posts_columns', 'sleek_p2a_inquiry_admin_columns' );

function sleek_p2a_inquiry_admin_column_content( $column, $post_id ) {
	if ( 'sleek_sender' === $column ) {
		echo esc_html( (string) get_post_meta( $post_id, '_sleek_inquiry_name', true ) ?: '(not provided)' );
	} elseif ( 'sleek_email' === $column ) {
		$em = (string) get_post_meta( $post_id, '_sleek_inquiry_email', true );
		echo '' !== $em ? '<a href="mailto:' . esc_attr( $em ) . '">' . esc_html( $em ) . '</a>' : '&mdash;';
	} elseif ( 'sleek_mail_state' === $column ) {
		$sent = '1' === (string) get_post_meta( $post_id, '_sleek_inquiry_mail_sent', true );
		echo $sent ? '<span style="color:#065f46;font-weight:600;">Email Sent</span>' : '<span style="color:#b45309;font-weight:600;">Saved Only (SMTP not configured)</span>';
	} elseif ( 'sleek_status' === $column ) {
		$st = (string) get_post_meta( $post_id, '_sleek_inquiry_status', true ) ?: 'new';
		echo esc_html( ucfirst( $st ) );
	}
}
add_action( 'manage_sleek_p2a_inquiry_posts_custom_column', 'sleek_p2a_inquiry_admin_column_content', 10, 2 );

function sleek_p2a_smtp_admin_notice() {
	if ( ! current_user_can( 'manage_options' ) ) {
		return;
	}
	$warn_at = (string) get_option( 'sleek_p2a_mail_warning', '' );
	if ( '' === $warn_at ) {
		return;
	}
	$screen = function_exists( 'get_current_screen' ) ? get_current_screen() : null;
	if ( ! $screen || ( 'settings_page_sleeklocal-press2app' !== $screen->id && 'edit-sleek_p2a_inquiry' !== $screen->id ) ) {
		return;
	}
	echo '<div class="notice notice-warning"><p><strong>SleekLocal Press2App:</strong> WordPress <code>wp_mail()</code> failed to send the latest mobile inquiry email (last failed ' . esc_html( $warn_at ) . '). All inquiries are safely stored under <strong>Settings &rarr; Press2App Inquiries</strong>, and we recommend configuring an SMTP plugin for email alerts.</p></div>';
}
add_action( 'admin_notices', 'sleek_p2a_smtp_admin_notice' );

/**
 * POST /wp-json/sleek/v1/contact (rate-limited sanitized inquiry endpoint for native Contact Form blocks).
 * Always persists the full validated inquiry into the private sleek_p2a_inquiry inbox before attempting wp_mail().
 */
function sleek_p2a_route_contact( WP_REST_Request $request ) {
	$body    = (array) $request->get_json_params();
	$name    = sanitize_text_field( (string) ( $body['name'] ?? '' ) );
	$email   = sanitize_email( (string) ( $body['email'] ?? '' ) );
	$subject = sanitize_text_field( (string) ( $body['subject'] ?? 'Mobile App Inquiry' ) );
	$message = sanitize_textarea_field( (string) ( $body['message'] ?? '' ) );

	$extra_fields = array();
	if ( isset( $body['fields'] ) && is_array( $body['fields'] ) ) {
		foreach ( array_slice( $body['fields'], 0, 20, true ) as $fk => $fv ) {
			if ( is_string( $fk ) && is_scalar( $fv ) ) {
				$clean_k = sanitize_text_field( $fk );
				$clean_v = sanitize_textarea_field( (string) $fv );
				if ( '' !== $clean_k && '' !== $clean_v ) {
					$extra_fields[ $clean_k ] = substr( $clean_v, 0, 1000 );
				}
			}
		}
	}

	if ( '' === $email && isset( $extra_fields['Email'] ) ) {
		$email = sanitize_email( $extra_fields['Email'] );
	}
	if ( '' === $name && isset( $extra_fields['Name'] ) ) {
		$name = sanitize_text_field( $extra_fields['Name'] );
	}
	if ( '' === $message && isset( $extra_fields['Message'] ) ) {
		$message = sanitize_textarea_field( $extra_fields['Message'] );
	}

	if ( '' === $email || ! is_email( $email ) ) {
		return new WP_Error( 'sleek_invalid_contact', 'A valid email address is required.', array( 'status' => 400 ) );
	}
	if ( '' === $message && empty( $extra_fields ) ) {
		return new WP_Error( 'sleek_invalid_contact', 'Please enter a message before submitting.', array( 'status' => 400 ) );
	}

	$to    = sanitize_email( (string) get_option( 'admin_email', '' ) );
	$lines = array(
		'New inquiry submitted from ' . get_bloginfo( 'name' ) . ' mobile app:',
		'Name: ' . ( '' !== $name ? $name : '(not provided)' ),
		'Email: ' . $email,
	);
	if ( '' !== $message ) {
		$lines[] = '';
		$lines[] = $message;
	}
	foreach ( $extra_fields as $fk => $fv ) {
		$lines[] = $fk . ': ' . $fv;
	}
	$mail_body    = implode( "\n", $lines );
	$inquiry_uuid = function_exists( 'wp_generate_uuid4' ) ? wp_generate_uuid4() : ( 'inq_' . bin2hex( random_bytes( 12 ) ) );
	$created_at   = gmdate( 'c' );

	// Persist full inquiry into private CPT sleek_p2a_inquiry first so leads are never lost.
	$post_id = wp_insert_post(
		array(
			'post_type'    => 'sleek_p2a_inquiry',
			'post_status'  => 'private',
			'post_title'   => substr( '' !== $subject ? $subject : 'Mobile App Inquiry', 0, 160 ),
			'post_content' => $mail_body,
		),
		true
	);
	if ( is_wp_error( $post_id ) || (int) $post_id <= 0 ) {
		return new WP_Error( 'sleek_contact_store_failed', 'Could not save your inquiry right now. Please try again later.', array( 'status' => 500 ) );
	}

	update_post_meta( (int) $post_id, '_sleek_inquiry_id', $inquiry_uuid );
	update_post_meta( (int) $post_id, '_sleek_inquiry_name', substr( $name, 0, 120 ) );
	update_post_meta( (int) $post_id, '_sleek_inquiry_email', $email );
	update_post_meta( (int) $post_id, '_sleek_inquiry_message', $message );
	update_post_meta( (int) $post_id, '_sleek_inquiry_fields', $extra_fields );
	update_post_meta( (int) $post_id, '_sleek_inquiry_created_at', $created_at );
	update_post_meta( (int) $post_id, '_sleek_inquiry_status', 'new' );

	$mailed  = false;
	$headers = array( 'Content-Type: text/plain; charset=UTF-8', 'Reply-To: ' . $email );
	if ( '' !== $to ) {
		$mailed = (bool) @wp_mail( $to, '[' . get_bloginfo( 'name' ) . '] ' . $subject, $mail_body, $headers );
	}
	update_post_meta( (int) $post_id, '_sleek_inquiry_mail_sent', $mailed ? '1' : '0' );
	if ( ! $mailed ) {
		update_option( 'sleek_p2a_mail_warning', $created_at, false );
	} else {
		delete_option( 'sleek_p2a_mail_warning' );
	}

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'sent'       => true,
		'stored'     => true,
		'mail_sent'  => $mailed,
		'inquiry_id' => $inquiry_uuid,
		'post_id'    => (int) $post_id,
		'message'    => $mailed
			? 'Thank you — your message has been sent to the store team.'
			: 'Your message has been saved for the store team.',
	), 200 ) );
}

/**
 * GET /wp-json/sleek/v1/resolve-url?url=...
 * Resolves any site WordPress permalink (/%postname%/, /YYYY/MM/slug/, localized product base) to { type, id }.
 */
function sleek_p2a_route_resolve_url( WP_REST_Request $request ) {
	$raw_url = trim( (string) $request->get_param( 'url' ) );
	if ( '' === $raw_url ) {
		return new WP_Error( 'sleek_missing_url', 'Query parameter url is required.', array( 'status' => 400 ) );
	}

	$site_host   = strtolower( (string) wp_parse_url( home_url( '/' ), PHP_URL_HOST ) );
	$target_host = strtolower( (string) wp_parse_url( $raw_url, PHP_URL_HOST ) );
	if ( '' === $target_host ) {
		$raw_url     = home_url( '/' . ltrim( $raw_url, '/' ) );
		$target_host = $site_host;
	}
	if ( '' === $site_host || $target_host !== $site_host ) {
		return new WP_Error( 'sleek_foreign_url', 'URL must belong to this WordPress site.', array( 'status' => 400 ) );
	}

	$post_id = (int) url_to_postid( $raw_url );
	if ( $post_id <= 0 ) {
		$path = trim( (string) wp_parse_url( $raw_url, PHP_URL_PATH ), '/' );
		$segs = '' !== $path ? explode( '/', $path ) : array();
		$slug = ! empty( $segs ) ? sanitize_title( end( $segs ) ) : '';
		if ( '' !== $slug ) {
			$found = get_page_by_path( $slug, OBJECT, array( 'product', 'post' ) );
			if ( $found instanceof WP_Post ) {
				$post_id = (int) $found->ID;
			}
		}
	}

	if ( $post_id <= 0 ) {
		return new WP_Error( 'sleek_url_not_found', 'No published post or product matches that URL.', array( 'status' => 404 ) );
	}
	$post = get_post( $post_id );
	if ( ! $post || 'publish' !== $post->post_status || post_password_required( $post_id ) ) {
		return new WP_Error( 'sleek_url_not_found', 'Content is not publicly available.', array( 'status' => 404 ) );
	}
	if ( ! in_array( $post->post_type, array( 'product', 'post' ), true ) ) {
		return new WP_Error( 'sleek_unsupported_type', 'URL does not resolve to a product or post.', array( 'status' => 404 ) );
	}

	return new WP_REST_Response( array(
		'type' => (string) $post->post_type,
		'id'   => (int) $post->ID,
		'slug' => (string) $post->post_name,
	), 200 );
}

/**
 * POST /wp-json/sleek/v1/ugc/report (Apple App Store Guideline 1.2 UGC moderation compliance)
 * Supports authenticated and rate-limited guest reports, keyed by immutable UUID so concurrent
 * WP-Admin moderation actions never shift onto the wrong report.
 */
function sleek_p2a_route_ugc_report( WP_REST_Request $request ) {
	$body        = (array) $request->get_json_params();
	$target_type = sanitize_key( (string) ( $body['target_type'] ?? 'comment' ) );
	$target_id   = absint( $body['target_id'] ?? 0 );
	$reason      = sanitize_textarea_field( (string) ( $body['reason'] ?? '' ) );
	$reporter_id = sleek_p2a_get_auth_user_id();

	if ( $target_id <= 0 || '' === $reason ) {
		return new WP_Error( 'sleek_invalid_report', 'target_id and reason are required.', array( 'status' => 400 ) );
	}

	$reports = get_option( 'sleek_p2a_ugc_reports', array() );
	if ( ! is_array( $reports ) ) {
		$reports = array();
	}
	$report_uuid = function_exists( 'wp_generate_uuid4' ) ? wp_generate_uuid4() : ( 'ugc_' . bin2hex( random_bytes( 12 ) ) );
	$reports[ $report_uuid ] = array(
		'id'            => $report_uuid,
		'target_type'   => $target_type,
		'target_id'     => $target_id,
		'reason'        => substr( $reason, 0, 500 ),
		'reporter_hash' => $reporter_id > 0
			? hash( 'sha256', 'u:' . $reporter_id )
			: hash( 'sha256', 'g:' . sleek_p2a_get_client_ip() ),
		'reported_at'   => gmdate( 'c' ),
		'status'        => 'pending',
	);
	if ( count( $reports ) > 200 ) {
		$reports = array_slice( $reports, -200, null, true );
	}
	update_option( 'sleek_p2a_ugc_reports', $reports, false );

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'reported'  => true,
		'report_id' => $report_uuid,
		'status'    => 'queued_for_moderation',
	), 201 ) );
}

/**
 * Validate Expo Push Token or FCM HTTP v1 registration token format.
 */
function sleek_p2a_is_valid_push_token( $token, $platform ) {
	$tok = trim( (string) $token );
	if ( 'expo' === $platform ) {
		return (bool) preg_match( '/^(ExponentPushToken|ExpoPushToken)\[[A-Za-z0-9_\-]{10,256}\]$/', $tok );
	}
	if ( 'fcm_v1' === $platform ) {
		return (bool) preg_match( '/^[A-Za-z0-9_:\-]{32,512}$/', $tok );
	}
	return false;
}

/**
 * POST /wp-json/sleek/v1/push/register (PII-safe SHA-256 hashed external ID)
 * Authenticated users are stored in per-user meta (capped at 5 devices/user); guest device_id tokens are strictly isolated,
 * format-validated, and deduplicated per device_id so junk floods cannot evict real subscribers.
 */
function sleek_p2a_route_push_register( WP_REST_Request $request ) {
	$body      = (array) $request->get_json_params();
	$token     = sanitize_text_field( (string) ( $body['push_token'] ?? '' ) );
	$platform  = sanitize_key( (string) ( $body['platform'] ?? 'expo' ) ); // expo | fcm_v1
	$device_id = sanitize_text_field( (string) ( $body['device_id'] ?? '' ) );
	$user_id   = sleek_p2a_get_auth_user_id();

	if ( ! in_array( $platform, array( 'expo', 'fcm_v1' ), true ) ) {
		return new WP_Error( 'sleek_invalid_push_platform', 'Supported push platforms are expo and fcm_v1.', array( 'status' => 400 ) );
	}
	if ( ! sleek_p2a_is_valid_push_token( $token, $platform ) ) {
		return new WP_Error( 'sleek_invalid_push_token', 'Valid Expo (ExponentPushToken[...]) or FCM push_token is required.', array( 'status' => 400 ) );
	}
	$token_hash = hash( 'sha256', $token );
	if ( $user_id > 0 ) {
		$external_hash = hash( 'sha256', 'user:' . $user_id );
		$user_tokens   = get_user_meta( $user_id, 'sleek_p2a_user_push_tokens', true );
		if ( ! is_array( $user_tokens ) ) {
			$user_tokens = array();
		}
		$user_tokens[ $token_hash ] = array(
			'token'         => $token,
			'platform'      => $platform,
			'external_hash' => $external_hash,
			'updated_at'    => gmdate( 'c' ),
		);
		$user_tokens = array_slice( $user_tokens, -5, null, true );
		update_user_meta( $user_id, 'sleek_p2a_user_push_tokens', $user_tokens );
	} else {
		if ( strlen( $device_id ) < 12 ) {
			return new WP_Error( 'sleek_push_unauthorized', 'Valid device_id (>= 12 chars) is required for guest registration.', array( 'status' => 401 ) );
		}
		$external_hash = hash( 'sha256', 'guest:' . $device_id );
		$registry      = get_option( 'sleek_p2a_guest_push_tokens', array() );
		if ( ! is_array( $registry ) ) {
			$registry = array();
		}
		// Deduplicate per device_id (replace prior token for same external_hash) and enforce 500-entry cap cleanly.
		$registry[ $external_hash ] = array(
			'token'         => $token,
			'token_hash'    => $token_hash,
			'platform'      => $platform,
			'external_hash' => $external_hash,
			'updated_at'    => gmdate( 'c' ),
		);
		if ( count( $registry ) > 500 ) {
			$registry = array_slice( $registry, -500, null, true );
		}
		update_option( 'sleek_p2a_guest_push_tokens', $registry, false );
	}

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'registered'    => true,
		'external_hash' => $external_hash,
		'transport'     => 'expo' === $platform ? 'expo_push' : 'fcm_http_v1',
	), 200 ) );
}

/**
 * Outbound Push helper supporting Expo Push API & FCM HTTP v1 (NEVER legacy FCM),
 * with bounded 5-second timeout for background workers.
 */
function sleek_p2a_send_push_notification( $push_token, $title, $body, $data = array(), $transport = 'expo' ) {
	if ( 'fcm_v1' === $transport ) {
		$project_id   = sanitize_text_field( (string) get_option( 'sleek_p2a_fcm_project_id', '' ) );
		$oauth_bearer = (string) apply_filters( 'sleek_fcm_v1_oauth_token', '' );
		if ( '' === $project_id || '' === $oauth_bearer ) {
			return new WP_Error( 'sleek_fcm_unconfigured', 'FCM HTTP v1 project_id or OAuth2 bearer token not configured.' );
		}
		return wp_remote_post(
			sprintf( 'https://fcm.googleapis.com/v1/projects/%s/messages:send', rawurlencode( $project_id ) ),
			array(
				'timeout' => 5,
				'headers' => array(
					'Authorization' => 'Bearer ' . $oauth_bearer,
					'Content-Type'  => 'application/json',
				),
				'body'    => wp_json_encode( array(
					'message' => array(
						'token'        => $push_token,
						'notification' => array( 'title' => $title, 'body' => $body ),
						'data'         => $data,
					),
				) ),
			)
		);
	}

	return wp_remote_post(
		'https://exp.host/--/api/v2/push/send',
		array(
			'timeout' => 5,
			'headers' => array( 'Content-Type' => 'application/json', 'Accept' => 'application/json' ),
			'body'    => wp_json_encode( array(
				'to'    => $push_token,
				'title' => $title,
				'body'  => $body,
				'data'  => $data,
			) ),
		)
	);
}

/**
 * Background worker that dispatches queued order-status push notifications asynchronously.
 */
function sleek_p2a_worker_send_order_push( $payload ) {
	if ( ! is_array( $payload ) ) {
		return;
	}
	$customer_id = absint( $payload['customer_id'] ?? 0 );
	$title       = sanitize_text_field( (string) ( $payload['title'] ?? '' ) );
	$body        = sanitize_text_field( (string) ( $payload['body'] ?? '' ) );
	$data        = isset( $payload['data'] ) && is_array( $payload['data'] ) ? $payload['data'] : array();
	if ( $customer_id <= 0 || '' === $title ) {
		return;
	}
	$user_tokens = get_user_meta( $customer_id, 'sleek_p2a_user_push_tokens', true );
	if ( ! is_array( $user_tokens ) || empty( $user_tokens ) ) {
		return;
	}
	foreach ( $user_tokens as $entry ) {
		if ( ! is_array( $entry ) || empty( $entry['token'] ) ) {
			continue;
		}
		$transport = ( isset( $entry['platform'] ) && 'fcm_v1' === $entry['platform'] ) ? 'fcm_v1' : 'expo';
		sleek_p2a_send_push_notification( (string) $entry['token'], $title, $body, $data, $transport );
	}
}
add_action( 'sleek_p2a_send_order_push', 'sleek_p2a_worker_send_order_push', 10, 1 );

/**
 * Enqueue order-status push notifications asynchronously via WooCommerce Action Scheduler
 * (falling back to WP-Cron single event) so checkout and admin order updates never block on outbound HTTP.
 */
function sleek_p2a_on_order_status_changed( $order_id, $old_status, $new_status, $order = null ) {
	if ( ! sleek_p2a_woo_active() || ! get_option( 'sleek_p2a_order_push_enabled', true ) ) {
		return;
	}
	if ( ! is_a( $order, 'WC_Order' ) && function_exists( 'wc_get_order' ) ) {
		$order = wc_get_order( $order_id );
	}
	if ( ! is_a( $order, 'WC_Order' ) ) {
		return;
	}
	$customer_id = (int) $order->get_customer_id();
	if ( $customer_id <= 0 ) {
		return;
	}
	$user_tokens = get_user_meta( $customer_id, 'sleek_p2a_user_push_tokens', true );
	if ( ! is_array( $user_tokens ) || empty( $user_tokens ) ) {
		return;
	}
	$status_label = function_exists( 'wc_get_order_status_name' ) ? sleek_p2a_decode_label( wc_get_order_status_name( $new_status ) ) : ucfirst( (string) $new_status );
	$payload      = array(
		'order_id'    => (int) $order->get_id(),
		'customer_id' => $customer_id,
		'title'       => sprintf( 'Order #%s Updated', $order->get_order_number() ),
		'body'        => sprintf( 'Your order status is now %s.', $status_label ),
		'data'        => array(
			'type'     => 'order_status',
			'order_id' => (int) $order->get_id(),
			'status'   => (string) $new_status,
		),
	);
	if ( function_exists( 'as_enqueue_async_action' ) ) {
		as_enqueue_async_action( 'sleek_p2a_send_order_push', array( $payload ), 'sleek-press2app' );
	} else {
		wp_schedule_single_event( time(), 'sleek_p2a_send_order_push', array( $payload ) );
	}
}
add_action( 'woocommerce_order_status_changed', 'sleek_p2a_on_order_status_changed', 20, 4 );

/**
 * Parse request path relative to home_url('/') so subdirectory WordPress installs work accurately.
 */
function sleek_p2a_relative_request_path() {
	$req_path  = isset( $_SERVER['REQUEST_URI'] ) ? (string) strtok( wp_unslash( $_SERVER['REQUEST_URI'] ), '?' ) : '';
	$home_path = (string) wp_parse_url( home_url( '/' ), PHP_URL_PATH );
	$home_path = rtrim( $home_path, '/' );
	if ( '' !== $home_path && 0 === strpos( $req_path, $home_path . '/' ) ) {
		$req_path = substr( $req_path, strlen( $home_path ) );
	} elseif ( '' !== $home_path && $req_path === $home_path ) {
		$req_path = '/';
	}
	return $req_path;
}

/**
 * Serve /.well-known/apple-app-site-association & /.well-known/assetlinks.json when configured.
 * Decodes and re-encodes via wp_json_encode() to guarantee strict valid JSON output.
 */
function sleek_p2a_serve_well_known() {
	$req_uri  = isset( $_SERVER['REQUEST_URI'] ) ? (string) strtok( wp_unslash( $_SERVER['REQUEST_URI'] ), '?' ) : '';
	$rel_path = sleek_p2a_relative_request_path();
	if ( '/.well-known/apple-app-site-association' === $req_uri || '/.well-known/apple-app-site-association' === $rel_path ) {
		$aasa = trim( (string) get_option( 'sleek_p2a_aasa_json', '' ) );
		if ( '' !== $aasa ) {
			$decoded = json_decode( $aasa, true );
			if ( JSON_ERROR_NONE === json_last_error() && is_array( $decoded ) ) {
				status_header( 200 );
				header( 'Content-Type: application/json; charset=utf-8' );
				echo wp_json_encode( $decoded );
				exit;
			}
		}
	}
	if ( '/.well-known/assetlinks.json' === $req_uri || '/.well-known/assetlinks.json' === $rel_path ) {
		$al = trim( (string) get_option( 'sleek_p2a_assetlinks_json', '' ) );
		if ( '' !== $al ) {
			$decoded = json_decode( $al, true );
			if ( JSON_ERROR_NONE === json_last_error() && is_array( $decoded ) ) {
				status_header( 200 );
				header( 'Content-Type: application/json; charset=utf-8' );
				echo wp_json_encode( $decoded );
				exit;
			}
		}
	}
}
add_action( 'init', 'sleek_p2a_serve_well_known', 1 );

/**
 * Optional App-Only Mode: block public web storefront requests with HTTP 403 + X-Robots-Tag: noindex, nofollow, noarchive
 * while keeping /wp-admin, /wp-json/, /.well-known/, account deletion, gateway webhooks, and active HMAC-verified
 * mobile checkout/order-received/payment routes accessible.
 */
function sleek_p2a_app_only_gate() {
	if ( ! get_option( 'sleek_p2a_app_only_mode', false ) ) {
		return;
	}
	if ( is_admin() || wp_doing_ajax() || ( defined( 'REST_REQUEST' ) && REST_REQUEST ) ) {
		return;
	}
	if ( sleek_p2a_woo_active() && isset( $_GET['sleek_checkout'] ) && '1' === (string) $_GET['sleek_checkout'] ) {
		return;
	}
	if ( isset( $_GET['sleek_delete_account'] ) && '1' === (string) $_GET['sleek_delete_account'] ) {
		return;
	}
	$rel_path = sleek_p2a_relative_request_path();
	if ( sleek_p2a_woo_active() ) {
		if ( isset( $_GET['wc-api'] ) || 0 === strpos( $rel_path, '/wc-api/' ) ) {
			return;
		}
		// Strictly scope mobile checkout exemptions to actual checkout / order-pay / order-received / wc-ajax checkout routes.
		if ( sleek_p2a_is_checkout_or_payment_route() ) {
			if ( sleek_p2a_verify_app_shell_cookie() || ( function_exists( 'WC' ) && WC()->session && WC()->session->get( 'sleek_mobile_app_checkout' ) ) ) {
				return;
			}
			// Allow WooCommerce gateway returns to order-pay / order-received when valid order key is present.
			if ( isset( $_GET['key'] ) && function_exists( 'is_wc_endpoint_url' ) && ( is_wc_endpoint_url( 'order-received' ) || is_wc_endpoint_url( 'order-pay' ) ) ) {
				return;
			}
		}
	}
	if ( 0 === strpos( $rel_path, '/wp-json/' ) || 0 === strpos( $rel_path, '/.well-known/' ) || 0 === strpos( $rel_path, '/wp-login.php' ) ) {
		return;
	}

	sleek_p2a_send_html_nocache_headers();
	status_header( 403 );
	header( 'Content-Type: text/html; charset=utf-8' );
	header( 'X-Robots-Tag: noindex, nofollow, noarchive', true );
	$site_name = esc_html( get_bloginfo( 'name' ) );
	$entity    = sleek_p2a_woo_active() ? 'store' : 'app';
	echo '<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex, nofollow, noarchive"><title>' . $site_name . ' — Mobile App</title><style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#08090c;color:#f1f2f6;font-family:system-ui,-apple-system,sans-serif}.card{max-width:420px;padding:32px;border-radius:18px;background:#12141b;border:1px solid rgba(255,255,255,.1);text-align:center}h1{margin:0 0 10px;font-size:22px}p{margin:0;color:#9ca3af;font-size:14px;line-height:1.5}</style></head><body><div class="card"><h1>' . $site_name . '</h1><p>This ' . $entity . ' is available exclusively inside our native mobile app.</p></div></body></html>';
	exit;
}
add_action( 'template_redirect', 'sleek_p2a_app_only_gate', 1 );

/**
 * Public Web Account-Deletion Page: /?sleek_delete_account=1
 * Gives every WordPress site a live, compliant Web Account Deletion URL for Google Play Data Safety
 * and Apple App Store 5.1.1(v). Verifies password + CSRF nonce, blocks administrator/shop_manager,
 * anonymizes WooCommerce order ownership, and permanently deletes the user account.
 */
function sleek_p2a_render_web_delete_account_page() {
	if ( ! isset( $_GET['sleek_delete_account'] ) || '1' !== (string) $_GET['sleek_delete_account'] ) {
		return;
	}

	sleek_p2a_send_html_nocache_headers();

	$site_name = esc_html( get_bloginfo( 'name' ) );
	$message   = '';
	$is_error  = false;
	$deleted   = false;

	if ( 'POST' === ( $_SERVER['REQUEST_METHOD'] ?? 'GET' ) && isset( $_POST['sleek_web_delete_submit'] ) ) {
		$rl = sleek_p2a_rate_limit_check( 'web_delete_account', 10, 300 );
		if ( is_wp_error( $rl ) ) {
			$is_error = true;
			$message  = $rl->get_error_message();
		} elseif ( ! isset( $_POST['sleek_delete_nonce'] ) || ! wp_verify_nonce( sanitize_text_field( wp_unslash( $_POST['sleek_delete_nonce'] ) ), 'sleek_p2a_web_delete_account' ) ) {
			$is_error = true;
			$message  = 'Security check failed. Please reload the page and try again.';
		} else {
			$login    = sanitize_text_field( wp_unslash( $_POST['sleek_account_login'] ?? '' ) );
			$password = (string) wp_unslash( $_POST['sleek_account_password'] ?? '' );
			$confirm  = ! empty( $_POST['sleek_confirm_permanent'] );

			if ( '' === $login || '' === $password || ! $confirm ) {
				$is_error = true;
				$message  = 'Please enter your email or username, your password, and confirm permanent deletion.';
			} else {
				$user = wp_authenticate( $login, $password );
				if ( is_wp_error( $user ) ) {
					$is_error = true;
					$message  = 'Invalid credentials. Account was not deleted.';
				} else {
					if ( sleek_p2a_is_protected_from_self_delete( $user ) ) {
						$is_error = true;
						$message  = 'Accounts with publishing or store management privileges (Administrator, Shop Manager, Editor, Author) cannot be deleted from the public web form.';
					} else {
						sleek_p2a_bump_token_version( $user->ID );
						sleek_p2a_revoke_refresh_token( $user->ID );
						if ( class_exists( 'WP_Session_Tokens' ) ) {
							WP_Session_Tokens::get_instance( $user->ID )->destroy_all();
						}
						sleek_p2a_anonymize_customer_orders( $user->ID );
						require_once ABSPATH . 'wp-admin/includes/user.php';
						if ( wp_delete_user( $user->ID ) ) {
							$deleted = true;
							$message = 'Your account and saved mobile tokens have been permanently deleted. Any past orders have been anonymized per legal accounting requirements.';
						} else {
							$is_error = true;
							$message  = 'Could not delete your account right now. Please contact store support.';
						}
					}
				}
			}
		}
	}

	status_header( 200 );
	header( 'Content-Type: text/html; charset=utf-8' );
	header( 'X-Robots-Tag: noindex, nofollow', true );
	$nonce_html = wp_nonce_field( 'sleek_p2a_web_delete_account', 'sleek_delete_nonce', true, false );
	echo '<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">';
	echo '<title>Delete Account — ' . $site_name . '</title>';
	echo '<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#f8fafc;color:#111318;font-family:system-ui,-apple-system,sans-serif;padding:20px}';
	echo '.card{width:100%;max-width:440px;background:#fff;border:1px solid #e2e8f0;border-radius:16px;padding:28px;box-shadow:0 12px 32px rgba(15,23,42,.08)}';
	echo 'h1{margin:0 0 8px;font-size:20px}p{margin:0 0 16px;color:#525b6c;font-size:14px;line-height:1.55}';
	echo 'label{display:block;font-size:13px;font-weight:600;margin:12px 0 6px}input[type=text],input[type=password]{width:100%;box-sizing:border-box;padding:10px 12px;border:1px solid #cbd5e1;border-radius:10px;font-size:14px}';
	echo '.chk{display:flex;align-items:flex-start;gap:8px;margin:14px 0;font-weight:400;font-size:13px;color:#334155}';
	echo 'button{width:100%;padding:12px;border:0;border-radius:10px;background:#dc2626;color:#fff;font-size:14px;font-weight:700;cursor:pointer}';
	echo '.msg{padding:12px 14px;border-radius:10px;font-size:13px;margin-bottom:14px}.err{background:#fef2f2;color:#b91c1c;border:1px solid #fecaca}.ok{background:#ecfdf5;color:#065f46;border:1px solid #a7f3d0}';
	echo '</style></head><body><main class="card"><h1>Delete Your ' . $site_name . ' Account</h1>';
	echo '<p>Use this self-service page to permanently delete your mobile &amp; website customer account. All active mobile tokens are revoked immediately and past order records are anonymized.</p>';
	if ( '' !== $message ) {
		echo '<div class="msg ' . ( $is_error ? 'err' : 'ok' ) . '">' . esc_html( $message ) . '</div>';
	}
	if ( ! $deleted ) {
		echo '<form method="post">' . $nonce_html;
		echo '<label for="sleek_account_login">Account Email or Username</label><input id="sleek_account_login" name="sleek_account_login" type="text" required autocomplete="username">';
		echo '<label for="sleek_account_password">Confirm Password</label><input id="sleek_account_password" name="sleek_account_password" type="password" required autocomplete="current-password">';
		echo '<label class="chk"><input type="checkbox" name="sleek_confirm_permanent" value="1" required><span>I understand this permanently deletes my account and cannot be undone.</span></label>';
		echo '<button type="submit" name="sleek_web_delete_submit" value="1">Permanently Delete Account</button></form>';
	}
	echo '</main></body></html>';
	exit;
}
add_action( 'template_redirect', 'sleek_p2a_render_web_delete_account_page', 2 );

/**
 * Admin Settings Page: Settings -> SleekLocal Press2App
 */
function sleek_p2a_admin_menu() {
	add_options_page(
		'SleekLocal Press2App',
		'SleekLocal Press2App',
		'manage_options',
		'sleeklocal-press2app',
		'sleek_p2a_render_settings_page'
	);
}
add_action( 'admin_menu', 'sleek_p2a_admin_menu' );

function sleek_p2a_validate_optional_json( $raw, $label ) {
	$trimmed = trim( (string) $raw );
	if ( '' === $trimmed ) {
		return array( true, '' );
	}
	$decoded = json_decode( $trimmed, true );
	if ( JSON_ERROR_NONE !== json_last_error() || ! is_array( $decoded ) ) {
		return array( false, sprintf( '%s must be valid JSON (object or array).', $label ) );
	}
	return array( true, wp_json_encode( $decoded, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES ) );
}

function sleek_p2a_render_settings_page() {
	if ( ! current_user_can( 'manage_options' ) ) {
		return;
	}
	if ( isset( $_POST['sleek_p2a_ugc_action'] ) && check_admin_referer( 'sleek_p2a_ugc_moderate' ) ) {
		$action_val = sanitize_key( wp_unslash( $_POST['sleek_p2a_ugc_action'] ) );
		$report_id  = sanitize_text_field( wp_unslash( $_POST['sleek_p2a_ugc_report_id'] ?? '' ) );
		$reports    = get_option( 'sleek_p2a_ugc_reports', array() );
		if ( is_array( $reports ) && '' !== $report_id ) {
			$matched_key = null;
			if ( isset( $reports[ $report_id ] ) ) {
				$matched_key = $report_id;
			} else {
				foreach ( $reports as $rk => $rv ) {
					if ( is_array( $rv ) && isset( $rv['id'] ) && (string) $rv['id'] === $report_id ) {
						$matched_key = $rk;
						break;
					}
				}
			}
			if ( null !== $matched_key && isset( $reports[ $matched_key ] ) ) {
				if ( 'hold_resolve' === $action_val ) {
					$t_type = (string) ( $reports[ $matched_key ]['target_type'] ?? '' );
					$t_id   = absint( $reports[ $matched_key ]['target_id'] ?? 0 );
					if ( 'comment' === $t_type && $t_id > 0 && function_exists( 'wp_set_comment_status' ) ) {
						wp_set_comment_status( $t_id, 'hold' );
					}
					$reports[ $matched_key ]['status'] = 'resolved';
					update_option( 'sleek_p2a_ugc_reports', $reports, false );
					echo '<div class="notice notice-success"><p>Comment held for moderation and UGC report resolved.</p></div>';
				} elseif ( 'resolve' === $action_val ) {
					$reports[ $matched_key ]['status'] = 'resolved';
					update_option( 'sleek_p2a_ugc_reports', $reports, false );
					echo '<div class="notice notice-success"><p>UGC report marked as resolved.</p></div>';
				} elseif ( 'dismiss' === $action_val ) {
					$reports[ $matched_key ]['status'] = 'dismissed';
					update_option( 'sleek_p2a_ugc_reports', $reports, false );
					echo '<div class="notice notice-info"><p>UGC report dismissed.</p></div>';
				}
			}
		}
	}

	if ( isset( $_POST['sleek_p2a_save'] ) && check_admin_referer( 'sleek_p2a_settings_save' ) ) {
		$errors = array();
		list( $aasa_ok, $aasa_val ) = sleek_p2a_validate_optional_json( wp_unslash( $_POST['sleek_p2a_aasa_json'] ?? '' ), 'apple-app-site-association' );
		if ( ! $aasa_ok ) {
			$errors[] = $aasa_val;
		}
		list( $al_ok, $al_val ) = sleek_p2a_validate_optional_json( wp_unslash( $_POST['sleek_p2a_assetlinks_json'] ?? '' ), 'assetlinks.json' );
		if ( ! $al_ok ) {
			$errors[] = $al_val;
		}
		list( $ota_ok, $ota_val ) = sleek_p2a_validate_optional_json( wp_unslash( $_POST['sleek_p2a_ota_layout'] ?? '' ), 'OTA Layout Override JSON' );
		if ( ! $ota_ok ) {
			$errors[] = $ota_val;
		}

		$next_min_ver = sanitize_text_field( wp_unslash( $_POST['sleek_p2a_min_app_version'] ?? '1.0.0' ) );
		$prev_min_ver = (string) get_option( 'sleek_p2a_min_app_version', '1.0.0' );
		if ( '' === $next_min_ver || ! preg_match( '/^\d+\.\d+\.\d+$/', $next_min_ver ) ) {
			$errors[] = 'Minimum App Version must use semantic versioning (e.g., 1.0.0).';
		} elseif ( version_compare( $next_min_ver, $prev_min_ver, '>' ) && empty( $_POST['sleek_p2a_confirm_min_ver'] ) ) {
			$errors[] = 'Please check the confirmation box before raising Minimum App Version (older installed apps will be prompted to update).';
		}

		$proxy_mode = sanitize_key( wp_unslash( $_POST['sleek_p2a_proxy_mode'] ?? 'direct' ) );
		if ( ! in_array( $proxy_mode, array( 'direct', 'cloudflare', 'xff' ), true ) ) {
			$proxy_mode = 'direct';
		}
		$trusted_proxies = sanitize_textarea_field( wp_unslash( $_POST['sleek_p2a_trusted_proxies'] ?? '' ) );

		$ios_store_url = esc_url_raw( trim( (string) wp_unslash( $_POST['sleek_p2a_ios_app_store_url'] ?? '' ) ) );
		if ( '' !== $ios_store_url && 0 !== strpos( $ios_store_url, 'https://apps.apple.com/' ) ) {
			$errors[] = 'iOS App Store URL must start with https://apps.apple.com/.';
		}

		if ( ! empty( $errors ) ) {
			foreach ( $errors as $err_msg ) {
				echo '<div class="notice notice-error"><p>' . esc_html( $err_msg ) . '</p></div>';
			}
		} else {
			update_option( 'sleek_p2a_app_only_mode', ! empty( $_POST['sleek_p2a_app_only_mode'] ), false );
			update_option( 'sleek_p2a_order_push_enabled', ! empty( $_POST['sleek_p2a_order_push_enabled'] ), false );
			update_option( 'sleek_p2a_min_app_version', $next_min_ver, false );
			update_option( 'sleek_p2a_ios_app_store_url', $ios_store_url, false );
			update_option( 'sleek_p2a_proxy_mode', $proxy_mode, false );
			update_option( 'sleek_p2a_trusted_proxies', $trusted_proxies, false );
			update_option( 'sleek_p2a_aasa_json', $aasa_val, false );
			update_option( 'sleek_p2a_assetlinks_json', $al_val, false );
			update_option( 'sleek_p2a_ota_layout', $ota_val, false );
			update_option( 'sleek_p2a_api_config_version', (string) time(), false );
			echo '<div class="notice notice-success"><p>SleekLocal Press2App settings saved.</p></div>';
		}
	}
	$app_only        = (bool) get_option( 'sleek_p2a_app_only_mode', false );
	$order_push      = (bool) get_option( 'sleek_p2a_order_push_enabled', true );
	$min_ver         = (string) get_option( 'sleek_p2a_min_app_version', '1.0.0' );
	$ios_store_url   = (string) get_option( 'sleek_p2a_ios_app_store_url', '' );
	$proxy_mode      = (string) get_option( 'sleek_p2a_proxy_mode', 'direct' );
	$trusted_proxies = (string) get_option( 'sleek_p2a_trusted_proxies', '' );
	$aasa            = (string) get_option( 'sleek_p2a_aasa_json', '' );
	$al              = (string) get_option( 'sleek_p2a_assetlinks_json', '' );
	$ota             = (string) get_option( 'sleek_p2a_ota_layout', '' );
	$ugc_reports     = get_option( 'sleek_p2a_ugc_reports', array() );
	if ( ! is_array( $ugc_reports ) ) {
		$ugc_reports = array();
	}
	?>
	<div class="wrap">
		<h1>SleekLocal Press2App Bridge</h1>
		<p>MIT Companion Bridge v<?php echo esc_html( SLEEK_P2A_VERSION ); ?> &middot; Zero embedded admin keys &middot; Bootstrap endpoint: <code><?php echo esc_html( rest_url( 'sleek/v1/bootstrap' ) ); ?></code></p>
		<form method="post">
			<?php wp_nonce_field( 'sleek_p2a_settings_save' ); ?>
			<table class="form-table" role="presentation">
				<tr>
					<th scope="row">App-Only Mode</th>
					<td>
						<label>
							<input type="checkbox" name="sleek_p2a_app_only_mode" value="1" <?php checked( $app_only ); ?> />
							Hide public website behind an App Download card (keeps <code>/wp-admin</code>, <code>/wp-json/</code>, checkout, thank-you, and payment callbacks active)
						</label>
					</td>
				</tr>
				<tr>
					<th scope="row">Order Status Push Alerts</th>
					<td>
						<label>
							<input type="checkbox" name="sleek_p2a_order_push_enabled" value="1" <?php checked( $order_push ); ?> />
							Automatically notify customers via Expo Push / FCM HTTP v1 when their WooCommerce order status changes
						</label>
					</td>
				</tr>
				<tr>
					<th scope="row"><label for="sleek_p2a_proxy_mode">Trusted Reverse Proxy Mode</label></th>
					<td>
						<select id="sleek_p2a_proxy_mode" name="sleek_p2a_proxy_mode">
							<option value="direct" <?php selected( $proxy_mode, 'direct' ); ?>>Direct (REMOTE_ADDR)</option>
							<option value="cloudflare" <?php selected( $proxy_mode, 'cloudflare' ); ?>>Cloudflare (CF-Connecting-IP)</option>
							<option value="xff" <?php selected( $proxy_mode, 'xff' ); ?>>Reverse Proxy (X-Forwarded-For)</option>
						</select>
						<p class="description">Choose Cloudflare or Reverse Proxy when behind a CDN/proxy so rate limiting tracks real shopper IPs instead of the edge IP.</p>
					</td>
				</tr>
				<tr>
					<th scope="row"><label for="sleek_p2a_trusted_proxies">Trusted Proxy IP Allowlist (optional)</label></th>
					<td>
						<textarea id="sleek_p2a_trusted_proxies" name="sleek_p2a_trusted_proxies" rows="3" class="large-text code" placeholder="173.245.48.0/20&#10;10.0.0.1"><?php echo esc_textarea( $trusted_proxies ); ?></textarea>
						<p class="description">Optional comma- or newline-separated proxy IPs/CIDRs allowed to supply forwarded client IP headers.</p>
					</td>
				</tr>
				<tr>
					<th scope="row"><label for="sleek_p2a_min_app_version">Minimum App Version</label></th>
					<td>
						<input id="sleek_p2a_min_app_version" name="sleek_p2a_min_app_version" type="text" value="<?php echo esc_attr( $min_ver ); ?>" class="regular-text" />
						<p class="description">Apps older than this semver will display a force-update prompt pointing to your App Store / Google Play listing.</p>
						<label style="display:inline-block;margin-top:6px;">
							<input type="checkbox" name="sleek_p2a_confirm_min_ver" value="1" />
							Confirm raising Minimum App Version (verify your new app binary is already live in the stores first)
						</label>
					</td>
				</tr>
				<tr>
					<th scope="row"><label for="sleek_p2a_ios_app_store_url">iOS App Store Listing URL</label></th>
					<td>
						<input id="sleek_p2a_ios_app_store_url" name="sleek_p2a_ios_app_store_url" type="url" value="<?php echo esc_attr( $ios_store_url ); ?>" placeholder="https://apps.apple.com/app/id1234567890" class="regular-text" />
						<p class="description">Optional direct Apple App Store link used by the Force Update prompt on iOS devices.</p>
					</td>
				</tr>
				<tr>
					<th scope="row"><label for="sleek_p2a_aasa_json">apple-app-site-association JSON</label></th>
					<td><textarea id="sleek_p2a_aasa_json" name="sleek_p2a_aasa_json" rows="5" class="large-text code"><?php echo esc_textarea( $aasa ); ?></textarea></td>
				</tr>
				<tr>
					<th scope="row"><label for="sleek_p2a_assetlinks_json">assetlinks.json</label></th>
					<td><textarea id="sleek_p2a_assetlinks_json" name="sleek_p2a_assetlinks_json" rows="5" class="large-text code"><?php echo esc_textarea( $al ); ?></textarea></td>
				</tr>
				<tr>
					<th scope="row"><label for="sleek_p2a_ota_layout">Optional OTA Layout Override JSON</label></th>
					<td><textarea id="sleek_p2a_ota_layout" name="sleek_p2a_ota_layout" rows="4" class="large-text code"><?php echo esc_textarea( $ota ); ?></textarea></td>
				</tr>
			</table>
			<?php submit_button( 'Save Bridge Settings', 'primary', 'sleek_p2a_save' ); ?>
		</form>

		<hr />
		<h2>UGC Moderation Queue (Apple Guideline 1.2)</h2>
		<p>User-submitted content reports from the mobile app appear here for moderation.</p>
		<?php if ( empty( $ugc_reports ) ) : ?>
			<p><em>No user content reports in queue.</em></p>
		<?php else : ?>
			<table class="widefat fixed striped">
				<thead>
					<tr>
						<th>Type</th>
						<th>Target ID</th>
						<th>Reason</th>
						<th>Reported At</th>
						<th>Status</th>
						<th>Actions</th>
					</tr>
				</thead>
				<tbody>
					<?php foreach ( array_reverse( $ugc_reports, true ) as $rep_key => $rep ) : ?>
						<?php
						$rep_status = isset( $rep['status'] ) ? (string) $rep['status'] : 'pending';
						$rep_uuid   = isset( $rep['id'] ) && '' !== (string) $rep['id'] ? (string) $rep['id'] : (string) $rep_key;
						?>
						<tr>
							<td><?php echo esc_html( (string) ( $rep['target_type'] ?? 'comment' ) ); ?></td>
							<td>#<?php echo esc_html( (string) ( $rep['target_id'] ?? 0 ) ); ?></td>
							<td><?php echo esc_html( (string) ( $rep['reason'] ?? '' ) ); ?></td>
							<td><?php echo esc_html( (string) ( $rep['reported_at'] ?? '' ) ); ?></td>
							<td><strong><?php echo esc_html( ucfirst( $rep_status ) ); ?></strong></td>
							<td>
								<form method="post" style="display:inline-flex;gap:6px;flex-wrap:wrap;">
									<?php wp_nonce_field( 'sleek_p2a_ugc_moderate' ); ?>
									<input type="hidden" name="sleek_p2a_ugc_report_id" value="<?php echo esc_attr( $rep_uuid ); ?>" />
									<?php if ( 'comment' === (string) ( $rep['target_type'] ?? 'comment' ) ) : ?>
										<button type="submit" name="sleek_p2a_ugc_action" value="hold_resolve" class="button button-small button-primary">Hold &amp; Resolve</button>
									<?php endif; ?>
									<button type="submit" name="sleek_p2a_ugc_action" value="resolve" class="button button-small">Resolve</button>
									<button type="submit" name="sleek_p2a_ugc_action" value="dismiss" class="button button-small">Dismiss</button>
								</form>
							</td>
						</tr>
					<?php endforeach; ?>
				</tbody>
			</table>
		<?php endif; ?>
	</div>
	<?php
}
