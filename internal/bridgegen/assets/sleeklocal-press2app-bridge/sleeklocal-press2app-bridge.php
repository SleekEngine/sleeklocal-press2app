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
		add_option( 'sleek_p2a_jwt_secret', bin2hex( random_bytes( 32 ) ), '', 'no' );
	}
	if ( ! get_option( 'sleek_p2a_api_config_version' ) ) {
		add_option( 'sleek_p2a_api_config_version', '1', '', 'no' );
	}
}
register_activation_hook( __FILE__, 'sleek_p2a_activate' );


// Load modular Bridge subsystems.
require_once SLEEK_P2A_PLUGIN_DIR . 'includes/security.php';
require_once SLEEK_P2A_PLUGIN_DIR . 'includes/auth.php';
require_once SLEEK_P2A_PLUGIN_DIR . 'includes/catalog.php';
require_once SLEEK_P2A_PLUGIN_DIR . 'includes/checkout.php';
require_once SLEEK_P2A_PLUGIN_DIR . 'includes/ugc-contact.php';
require_once SLEEK_P2A_PLUGIN_DIR . 'includes/push-app-only.php';
require_once SLEEK_P2A_PLUGIN_DIR . 'includes/admin-ui.php';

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

	register_rest_route( $ns, '/products/(?P<id>\d+)/detail', array(
		'methods'             => WP_REST_Server::READABLE,
		'callback'            => 'sleek_p2a_route_product_detail',
		'permission_callback' => 'sleek_p2a_perm_public_readonly',
	) );

	register_rest_route( $ns, '/products/(?P<id>\d+)/reviews', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_product_review_create',
		'permission_callback' => 'sleek_p2a_perm_review_post',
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

	register_rest_route( $ns, '/comments', array(
		'methods'             => WP_REST_Server::CREATABLE,
		'callback'            => 'sleek_p2a_route_comments_create',
		'permission_callback' => 'sleek_p2a_perm_comment_post',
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
 * Expose required Store API & Bridge CORS headers for Expo Web and cross-origin REST clients.
 */
function sleek_p2a_rest_allowed_cors_headers( $allow_headers ) {
	if ( ! is_array( $allow_headers ) ) {
		$allow_headers = array();
	}
	foreach ( array( 'Cart-Token', 'If-None-Match', 'Nonce', 'Authorization' ) as $header ) {
		if ( ! in_array( $header, $allow_headers, true ) ) {
			$allow_headers[] = $header;
		}
	}
	return $allow_headers;
}
add_filter( 'rest_allowed_cors_headers', 'sleek_p2a_rest_allowed_cors_headers', 20 );

function sleek_p2a_rest_exposed_cors_headers( $expose_headers ) {
	if ( ! is_array( $expose_headers ) ) {
		$expose_headers = array();
	}
	foreach ( array( 'Cart-Token', 'ETag', 'Nonce', 'X-WP-Total', 'X-WP-TotalPages' ) as $header ) {
		if ( ! in_array( $header, $expose_headers, true ) ) {
			$expose_headers[] = $header;
		}
	}
	return $expose_headers;
}
add_filter( 'rest_exposed_cors_headers', 'sleek_p2a_rest_exposed_cors_headers', 20 );
