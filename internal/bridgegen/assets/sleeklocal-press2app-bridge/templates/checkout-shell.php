<?php
/**
 * Minimal fallback checkout error shell.
 * Active mobile checkouts redirect via HTTP 303 See Other straight onto WooCommerce's native
 * wc_get_checkout_url() so Classic Shortcode Checkout, Block Checkout, and payment gateways
 * load natively with a signed sleek_app_shell cookie.
 */
if ( ! defined( 'ABSPATH' ) ) {
	exit;
}
?><!doctype html>
<html <?php language_attributes(); ?>>
<head>
	<meta charset="<?php bloginfo( 'charset' ); ?>" />
	<meta name="viewport" content="width=device-width, initial-scale=1, maximum-scale=1" />
	<meta name="robots" content="noindex, nofollow" />
	<title><?php echo esc_html( get_bloginfo( 'name' ) ); ?> &mdash; Secure Checkout</title>
</head>
<body style="margin:0;padding:32px;background:#f8fafc;color:#0f172a;font-family:system-ui,-apple-system,sans-serif;">
	<main style="max-width:460px;margin:40px auto;background:#fff;border:1px solid #e2e8f0;border-radius:14px;padding:24px;">
		<h1 style="margin:0 0 8px;font-size:18px;">Secure Checkout</h1>
		<p style="margin:0;color:#475569;font-size:14px;line-height:1.5;">Please return to the mobile app to start a fresh checkout session.</p>
	</main>
</body>
</html>
