<?php
if ( ! defined( 'ABSPATH' ) ) {
	exit;
}

/**
 * Retrieve signing secret safely (never falls back to static hardcoded secret).
 */
function sleek_p2a_get_jwt_secret() {
	$secret = get_option( 'sleek_p2a_jwt_secret', '' );
	if ( ! is_string( $secret ) || strlen( $secret ) < 32 ) {
		$secret = bin2hex( random_bytes( 32 ) );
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
	$method = strtoupper( (string) $request->get_method() );
	if ( 'GET' !== $method && 'HEAD' !== $method ) {
		return sleek_p2a_nocache_headers( $result );
	}
	foreach ( array( '/sleek/v1/auth/', '/sleek/v1/account', '/sleek/v1/checkout/', '/sleek/v1/cart/', '/sleek/v1/push/', '/sleek/v1/ugc/', '/sleek/v1/contact', '/sleek/v1/comments' ) as $dyn_prefix ) {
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
	$query          = (array) $request->get_query_params();
	$forbidden_keys = array( 'token', 'jwt', 'woo_cookie', 'app-builder-token', 'consumer_key', 'consumer_secret', '_sleek_user_id', '_sleek_cart_token' );
	foreach ( $query as $qk => $qv ) {
		$norm_k = strtolower( (string) $qk );
		if ( in_array( $norm_k, $forbidden_keys, true ) ) {
			if ( is_array( $qv ) ) {
				if ( ! empty( $qv ) ) {
					return true;
				}
			} elseif ( '' !== (string) $qv ) {
				return true;
			}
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
 * Check whether an IP address matches a required comma/newline-separated allowlist (exact IP or IPv4/IPv6 CIDR).
 * Fails closed (returns false) whenever the allowlist is empty so forwarded headers are never blindly trusted.
 */
function sleek_p2a_ip_in_allowlist( $ip, $raw_list ) {
	$entries = preg_split( '/[\r\n,]+/', trim( (string) $raw_list ) );
	if ( ! is_array( $entries ) ) {
		return false;
	}
	$clean = array();
	foreach ( $entries as $e ) {
		$e = trim( (string) $e );
		if ( '' !== $e ) {
			$clean[] = $e;
		}
	}
	if ( empty( $clean ) ) {
		return false;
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
			foreach ( array_reverse( $xff_parts ) as $raw_hop ) {
				$hop = trim( (string) $raw_hop );
				if ( '' === $hop || false === filter_var( $hop, FILTER_VALIDATE_IP ) ) {
					continue;
				}
				if ( sleek_p2a_ip_in_allowlist( $hop, $trusted_proxies ) ) {
					continue;
				}
				$candidate = $hop;
				break;
			}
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
 * Prune expired rate-limit transient pairs from wp_options in bounded batches to prevent table bloat.
 */
function sleek_p2a_cleanup_expired_rate_limits() {
	if ( wp_using_ext_object_cache() ) {
		return;
	}
	global $wpdb;
	$now           = time();
	$timeout_like  = $wpdb->esc_like( '_transient_timeout_sleek_rl_' ) . '%';
	$expired_names = $wpdb->get_col(
		$wpdb->prepare(
			"SELECT option_name FROM {$wpdb->options} WHERE option_name LIKE %s AND CAST(option_value AS UNSIGNED) < %d LIMIT 200",
			$timeout_like,
			$now
		)
	);
	if ( ! is_array( $expired_names ) || empty( $expired_names ) ) {
		return;
	}
	$to_delete = array();
	foreach ( $expired_names as $timeout_opt ) {
		$timeout_opt = (string) $timeout_opt;
		if ( 0 !== strpos( $timeout_opt, '_transient_timeout_sleek_rl_' ) ) {
			continue;
		}
		$to_delete[] = $timeout_opt;
		$to_delete[] = '_transient_' . substr( $timeout_opt, strlen( '_transient_timeout_' ) );
	}
	if ( ! empty( $to_delete ) ) {
		$placeholders = implode( ', ', array_fill( 0, count( $to_delete ), '%s' ) );
		$wpdb->query( $wpdb->prepare( "DELETE FROM {$wpdb->options} WHERE option_name IN ({$placeholders})", ...$to_delete ) );
	}
}
add_action( 'sleek_p2a_cleanup_rl_cron', 'sleek_p2a_cleanup_expired_rate_limits' );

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
		if ( 1 === wp_rand( 1, 50 ) ) {
			sleek_p2a_cleanup_expired_rate_limits();
		}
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
 * Dual-bucket rate limit for POST /sleek/v1/auth/refresh:
 * enforces both a per-IP ceiling (preventing random-string option-flood DoS) and a per-token SHA-256 ceiling.
 */
function sleek_p2a_perm_auth_refresh( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	$ip_rl = sleek_p2a_rate_limit_check( 'auth_refresh_ip', 120, 60 );
	if ( is_wp_error( $ip_rl ) ) {
		return $ip_rl;
	}
	$body = (array) $request->get_json_params();
	$raw  = (string) ( $body['refresh_token'] ?? '' );
	if ( strlen( $raw ) >= 32 ) {
		return sleek_p2a_rate_limit_check( 'auth_refresh_tok', 60, 60, hash( 'sha256', $raw ) );
	}
	return sleek_p2a_rate_limit_check( 'auth_refresh_short_ip', 30, 60 );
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
 * Supports Apache/cPanel REDIRECT_HTTP_AUTHORIZATION fallback when HTTP_AUTHORIZATION is stripped.
 */
function sleek_p2a_request_has_bearer_header( WP_REST_Request $request ) {
	$auth = $request->get_header( 'authorization' );
	if ( empty( $auth ) && isset( $_SERVER['HTTP_AUTHORIZATION'] ) ) {
		$auth = sanitize_text_field( wp_unslash( $_SERVER['HTTP_AUTHORIZATION'] ) );
	}
	if ( empty( $auth ) && isset( $_SERVER['REDIRECT_HTTP_AUTHORIZATION'] ) ) {
		$auth = sanitize_text_field( wp_unslash( $_SERVER['REDIRECT_HTTP_AUTHORIZATION'] ) );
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
		$rl = sleek_p2a_rate_limit_check( 'auth_checkout', 30, 60, 'u:' . (int) $user->ID );
		if ( is_wp_error( $rl ) ) {
			return $rl;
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
		$rl = sleek_p2a_rate_limit_check( 'auth_checkout', 30, 60, 'u:' . (int) $user->ID );
		if ( is_wp_error( $rl ) ) {
			return $rl;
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
		return sleek_p2a_rate_limit_check( 'ugc_report_u_' . (int) $user->ID, 15, 60, 'u:' . (int) $user->ID );
	}
	$nonce = $request->get_header( 'x-wp-nonce' );
	if ( is_user_logged_in() && $nonce && wp_verify_nonce( $nonce, 'wp_rest' ) ) {
		$uid = (int) get_current_user_id();
		if ( $uid > 0 ) {
			sleek_p2a_set_auth_user_id( $uid );
			return sleek_p2a_rate_limit_check( 'ugc_report_u_' . $uid, 15, 60, 'u:' . $uid );
		}
	}
	// Allow strictly rate-limited guest UGC reports so unauthenticated readers can flag abusive content (Apple Guideline 1.2).
	sleek_p2a_set_auth_user_id( 0 );
	return sleek_p2a_rate_limit_check( 'ugc_report_guest', 8, 300 );
}

function sleek_p2a_perm_comment_post( WP_REST_Request $request ) {
	sleek_p2a_reset_request_auth_state();
	if ( sleek_p2a_has_forbidden_query_auth( $request ) ) {
		return new WP_Error( 'sleek_query_token_forbidden', 'Auth secrets in query strings or internal parameter overrides are forbidden.', array( 'status' => 400 ) );
	}
	$user = sleek_p2a_verify_bearer_jwt( $request );
	if ( is_wp_error( $user ) ) {
		return $user;
	}
	sleek_p2a_set_auth_user_id( (int) $user->ID );
	return sleek_p2a_rate_limit_check( 'comment_post_u_' . (int) $user->ID, 10, 60, 'u:' . (int) $user->ID );
}

function sleek_p2a_perm_review_post( WP_REST_Request $request ) {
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
		return sleek_p2a_rate_limit_check( 'review_post_u_' . (int) $user->ID, 5, 3600, 'u:' . (int) $user->ID );
	}
	sleek_p2a_set_auth_user_id( 0 );
	return sleek_p2a_rate_limit_check( 'review_post_guest', 5, 3600 );
}
