<?php
if ( ! defined( 'ABSPATH' ) ) {
	exit;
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

	// Always expire and discard any legacy sleek_handoff_token cookie immediately.
	if ( isset( $_COOKIE['sleek_handoff_token'] ) ) {
		unset( $_COOKIE['sleek_handoff_token'] );
		if ( ! headers_sent() ) {
			setcookie(
				'sleek_handoff_token',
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

	// Strict POST-only handoff redemption (rejects unverified GET cookie bypasses).
	if ( 'POST' !== $req_method ) {
		if ( sleek_p2a_verify_app_shell_cookie() && function_exists( 'wc_get_checkout_url' ) ) {
			wp_safe_redirect( add_query_arg( array( 'sleek_app_shell' => '1' ), wc_get_checkout_url() ), 303 );
			exit;
		}
		sleek_p2a_checkout_abort( 410, 'Checkout Session Expired', 'Checkout session expired or missing. Please return to the app and try again.' );
	}

	// Rate-limit checkout handoff POST attempts to protect token redemption against brute force.
	$handoff_rl = sleek_p2a_rate_limit_check( 'checkout_handoff', 30, 60 );
	if ( is_wp_error( $handoff_rl ) ) {
		sleek_p2a_checkout_abort( 429, 'Too Many Requests', 'Too many checkout attempts. Please wait a moment and try again.' );
	}

	// Read single-use 256-bit handoff token strictly from POST body (never GET or cookie).
	$handoff = isset( $_POST['sleek_handoff_token'] ) ? sanitize_text_field( wp_unslash( $_POST['sleek_handoff_token'] ) ) : '';
	if ( '' === $handoff || 64 !== strlen( $handoff ) || ! ctype_xdigit( $handoff ) ) {
		sleek_p2a_checkout_abort( 410, 'Checkout Session Expired', 'Checkout session expired or already used. Please return to the app and try again.' );
	}

	// Login-CSRF protection: authorize absent Origin, "null" (Android WebView postUrl),
	// matching site host, local Expo Web preview origins, or configured WordPress/Bridge CORS origins.
	$raw_origin = isset( $_SERVER['HTTP_ORIGIN'] ) ? trim( sanitize_text_field( wp_unslash( $_SERVER['HTTP_ORIGIN'] ) ) ) : '';
	if ( '' !== $raw_origin && 'null' !== strtolower( $raw_origin ) ) {
		$origin_host     = strtolower( (string) wp_parse_url( $raw_origin, PHP_URL_HOST ) );
		$site_host       = strtolower( (string) wp_parse_url( home_url( '/' ), PHP_URL_HOST ) );
		$origin_norm     = strtolower( rtrim( $raw_origin, '/' ) );
		$allowed_origins = array();
		if ( function_exists( 'get_allowed_http_origins' ) ) {
			foreach ( (array) get_allowed_http_origins() as $allowed_origin ) {
				$allowed_origins[] = strtolower( rtrim( trim( (string) $allowed_origin ), '/' ) );
			}
		}
		$filtered_origins = apply_filters( 'sleek_p2a_allowed_checkout_origins', array() );
		if ( is_array( $filtered_origins ) ) {
			foreach ( $filtered_origins as $allowed_origin ) {
				$allowed_origins[] = strtolower( rtrim( trim( (string) $allowed_origin ), '/' ) );
			}
		}
		$origin_allowed = ( '' !== $origin_host && '' !== $site_host && $origin_host === $site_host )
			|| in_array( $origin_norm, $allowed_origins, true )
			|| in_array( $origin_host, array( 'localhost', '127.0.0.1' ), true );
		if ( ! $origin_allowed ) {
			sleek_p2a_checkout_abort( 403, 'Checkout Forbidden', 'Cross-origin checkout handoff is not allowed.' );
		}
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
	$is_mobile = sleek_p2a_verify_app_shell_cookie();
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
 * Verifies WooCommerce order_key and customer ownership before emitting order_key into HTML.
 */
function sleek_p2a_woocommerce_thankyou_bridge( $order_id ) {
	if ( ! sleek_p2a_woo_active() || ! $order_id || ! function_exists( 'wc_get_order' ) ) {
		return;
	}
	$order = wc_get_order( absint( $order_id ) );
	if ( ! $order || ! is_a( $order, 'WC_Order' ) ) {
		return;
	}
	$raw_key      = isset( $_GET['key'] ) ? wp_unslash( $_GET['key'] ) : '';
	$provided_key = is_scalar( $raw_key )
		? ( function_exists( 'wc_clean' ) ? (string) wc_clean( (string) $raw_key ) : sanitize_text_field( (string) $raw_key ) )
		: '';
	if ( '' === $provided_key || ! method_exists( $order, 'key_is_valid' ) || ! $order->key_is_valid( $provided_key ) ) {
		return;
	}
	$customer_id = (int) $order->get_customer_id();
	if ( $customer_id > 0 && $customer_id !== (int) get_current_user_id() && ! current_user_can( 'view_order', $order->get_id() ) ) {
		return;
	}
	$checkout_url = function_exists( 'wc_get_checkout_url' ) ? wc_get_checkout_url() : home_url( '/checkout/' );
	$payload      = array(
		'event'              => 'order_complete',
		'order_id'           => (int) $order->get_id(),
		'order_key'          => (string) $order->get_order_key(),
		'order_received_url' => function_exists( 'wc_get_endpoint_url' ) ? wc_get_endpoint_url( 'order-received', $order->get_id(), $checkout_url ) : '',
		'utm_source'         => 'Mobile App',
	);
	echo '<script>(function(){if(window.__sleekOrderCompleteSent)return;window.__sleekOrderCompleteSent=true;var d=' . wp_json_encode( $payload, JSON_HEX_TAG | JSON_HEX_AMP ) . ';if(window.SleekBridge&&typeof window.SleekBridge.postMessage==="function"){window.SleekBridge.postMessage(JSON.stringify(d));}else if(window.ReactNativeWebView&&typeof window.ReactNativeWebView.postMessage==="function"){window.ReactNativeWebView.postMessage(JSON.stringify(d));}})();</script>';
}
add_action( 'woocommerce_thankyou', 'sleek_p2a_woocommerce_thankyou_bridge', 20, 1 );

/**
 * Fallback order-complete bridge in wp_footer for Block Checkout order-received templates.
 */
function sleek_p2a_footer_order_received_bridge() {
	if ( ! sleek_p2a_is_active_app_checkout_shell() || ! function_exists( 'is_order_received_page' ) || ! is_order_received_page() || ! function_exists( 'wc_get_order' ) ) {
		return;
	}
	$order_id = absint( get_query_var( 'order-received' ) );
	if ( $order_id <= 0 ) {
		return;
	}
	$order = wc_get_order( $order_id );
	if ( ! $order || ! is_a( $order, 'WC_Order' ) ) {
		return;
	}
	$raw_key      = isset( $_GET['key'] ) ? wp_unslash( $_GET['key'] ) : '';
	$provided_key = is_scalar( $raw_key )
		? ( function_exists( 'wc_clean' ) ? (string) wc_clean( (string) $raw_key ) : sanitize_text_field( (string) $raw_key ) )
		: '';
	if ( '' === $provided_key || ! method_exists( $order, 'key_is_valid' ) || ! $order->key_is_valid( $provided_key ) ) {
		return;
	}
	$customer_id = (int) $order->get_customer_id();
	if ( $customer_id > 0 && $customer_id !== (int) get_current_user_id() && ! current_user_can( 'view_order', $order->get_id() ) ) {
		return;
	}
	sleek_p2a_woocommerce_thankyou_bridge( $order_id );
}
add_action( 'wp_footer', 'sleek_p2a_footer_order_received_bridge', 99 );
