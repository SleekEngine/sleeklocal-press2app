<?php
if ( ! defined( 'ABSPATH' ) ) {
	exit;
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
		$fcm_data = array();
		if ( is_array( $data ) ) {
			foreach ( $data as $dk => $dv ) {
				if ( is_scalar( $dv ) ) {
					$fcm_data[ (string) $dk ] = (string) $dv;
				}
			}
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
						'data'         => $fcm_data,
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
			'order_id' => (string) $order->get_id(),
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
 * Safely extract the URL path from REQUEST_URI (handles '?'-leading URIs cleanly unlike strtok).
 */
function sleek_p2a_current_request_path() {
	if ( ! isset( $_SERVER['REQUEST_URI'] ) ) {
		return '';
	}
	$raw_uri = (string) wp_unslash( $_SERVER['REQUEST_URI'] );
	$parsed  = wp_parse_url( $raw_uri, PHP_URL_PATH );
	return is_string( $parsed ) ? $parsed : '';
}

/**
 * Parse request path relative to home_url('/') so subdirectory WordPress installs work accurately.
 */
function sleek_p2a_relative_request_path() {
	$req_path  = sleek_p2a_current_request_path();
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
	$req_uri  = sleek_p2a_current_request_path();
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
