=== SleekLocal Press2App Bridge ===
Contributors: sleekengine
Tags: mobile-app, woocommerce, rest-api, jwt, deep-links
Requires at least: 6.2
Tested up to: 6.8
Requires PHP: 7.4
Stable tag: 1.0.0
License: MIT
License URI: https://opensource.org/licenses/MIT

Hardened, free MIT companion bridge for SleekLocal Press2App native mobile apps.

== Description ==
* Zero embedded WooCommerce admin keys (ck_/cs_) and zero query-string auth tokens
* Strict permission_callback on every REST endpoint under /wp-json/sleek/v1/
* Short-lived HS256 JWT (15 min) + rotating refresh tokens
* ETag-cached GET /wp-json/sleek/v1/bootstrap
* 60-second single-use 256-bit headerless checkout handoff via template_include + UTM Mobile App attribution
* Safe DELETE /wp-json/sleek/v1/account (blocks administrator and shop_manager roles)
* Prepared SQL _sku barcode lookup (GET /wp-json/sleek/v1/barcode/{sku})
* UGC moderation report & PII-safe FCM HTTP v1 / Expo Push registration
* Optional .well-known Universal Links / App Links & App-Only Mode
