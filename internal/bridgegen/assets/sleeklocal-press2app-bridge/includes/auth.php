<?php
if ( ! defined( 'ABSPATH' ) ) {
	exit;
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
	if ( empty( $auth ) && isset( $_SERVER['REDIRECT_HTTP_AUTHORIZATION'] ) ) {
		$auth = sanitize_text_field( wp_unslash( $_SERVER['REDIRECT_HTTP_AUTHORIZATION'] ) );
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
	delete_user_meta( $uid, '_sleek_p2a_rfg' );
}

/**
 * Derive an authenticated-encryption key for the short refresh rotation grace record
 * from the raw pre-hash previous refresh token and site JWT secret so DB dumps cannot recover tokens.
 */
function sleek_p2a_refresh_grace_key( $raw_old_token ) {
	return hash( 'sha256', (string) $raw_old_token . '|' . sleek_p2a_get_jwt_secret(), true );
}

/**
 * Record an 8-second encrypted refresh rotation grace window in overwritten per-user meta
 * (never plaintext in wp_options transients) bound to the user's token_version so parallel
 * mobile requests arriving right after 15m JWT expiry receive the freshly rotated token pair.
 */
function sleek_p2a_record_refresh_grace( $user_id, $raw_old_token, $old_hash, $access_token, $refresh_token, $ttl = 8 ) {
	$uid = (int) $user_id;
	if ( $uid <= 0 || '' === (string) $raw_old_token || '' === (string) $old_hash ) {
		return;
	}
	$window    = max( 1, min( 15, (int) $ttl ) );
	$plaintext = wp_json_encode(
		array(
			'access_token'  => (string) $access_token,
			'refresh_token' => (string) $refresh_token,
		)
	);
	if ( ! is_string( $plaintext ) || '' === $plaintext ) {
		return;
	}
	$key    = sleek_p2a_refresh_grace_key( $raw_old_token );
	$record = null;
	if ( function_exists( 'openssl_encrypt' ) ) {
		$iv  = random_bytes( 12 );
		$tag = '';
		$ct  = openssl_encrypt( $plaintext, 'aes-256-gcm', $key, OPENSSL_RAW_DATA, $iv, $tag );
		if ( false !== $ct && '' !== $tag ) {
			$record = array(
				'alg'        => 'aes-256-gcm',
				'old_hash'   => (string) $old_hash,
				'ver'        => sleek_p2a_get_token_version( $uid ),
				'expires_at' => time() + $window,
				'iv'         => base64_encode( $iv ),
				'tag'        => base64_encode( $tag ),
				'ct'         => base64_encode( $ct ),
			);
		}
	} elseif ( function_exists( 'sodium_crypto_secretbox' ) && defined( 'SODIUM_CRYPTO_SECRETBOX_NONCEBYTES' ) ) {
		$nonce = random_bytes( SODIUM_CRYPTO_SECRETBOX_NONCEBYTES );
		$ct    = sodium_crypto_secretbox( $plaintext, $nonce, $key );
		$record = array(
			'alg'        => 'secretbox',
			'old_hash'   => (string) $old_hash,
			'ver'        => sleek_p2a_get_token_version( $uid ),
			'expires_at' => time() + $window,
			'iv'         => base64_encode( $nonce ),
			'ct'         => base64_encode( $ct ),
		);
	}
	if ( is_array( $record ) ) {
		update_user_meta( $uid, '_sleek_p2a_rfg', $record );
	}
}

/**
 * Look up and decrypt a still-valid 8-second refresh rotation grace record for a just-rotated token.
 */
function sleek_p2a_find_refresh_grace( $user_id, $raw_old_token, $candidate_hash ) {
	$uid = (int) $user_id;
	if ( $uid <= 0 || '' === (string) $raw_old_token || '' === (string) $candidate_hash ) {
		return null;
	}
	$grace = get_user_meta( $uid, '_sleek_p2a_rfg', true );
	if ( ! is_array( $grace ) ) {
		return null;
	}
	if ( (int) ( $grace['ver'] ?? 0 ) !== sleek_p2a_get_token_version( $uid ) ) {
		delete_user_meta( $uid, '_sleek_p2a_rfg' );
		return null;
	}
	if ( time() > (int) ( $grace['expires_at'] ?? 0 ) ) {
		delete_user_meta( $uid, '_sleek_p2a_rfg' );
		return null;
	}
	$stored_old = (string) ( $grace['old_hash'] ?? '' );
	if ( '' === $stored_old || ! hash_equals( $stored_old, (string) $candidate_hash ) ) {
		return null;
	}
	$key       = sleek_p2a_refresh_grace_key( $raw_old_token );
	$alg       = (string) ( $grace['alg'] ?? '' );
	$plaintext = false;
	if ( 'aes-256-gcm' === $alg && function_exists( 'openssl_decrypt' ) ) {
		$iv  = base64_decode( (string) ( $grace['iv'] ?? '' ), true );
		$tag = base64_decode( (string) ( $grace['tag'] ?? '' ), true );
		$ct  = base64_decode( (string) ( $grace['ct'] ?? '' ), true );
		if ( false !== $iv && false !== $tag && false !== $ct ) {
			$plaintext = openssl_decrypt( $ct, 'aes-256-gcm', $key, OPENSSL_RAW_DATA, $iv, $tag );
		}
	} elseif ( 'secretbox' === $alg && function_exists( 'sodium_crypto_secretbox_open' ) ) {
		$nonce = base64_decode( (string) ( $grace['iv'] ?? '' ), true );
		$ct    = base64_decode( (string) ( $grace['ct'] ?? '' ), true );
		if ( false !== $nonce && false !== $ct ) {
			$plaintext = sodium_crypto_secretbox_open( $ct, $nonce, $key );
		}
	}
	if ( ! is_string( $plaintext ) || '' === $plaintext ) {
		return null;
	}
	$decoded = json_decode( $plaintext, true );
	if ( ! is_array( $decoded ) || empty( $decoded['access_token'] ) || empty( $decoded['refresh_token'] ) ) {
		return null;
	}
	return $decoded;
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

	$acct_rl = sleek_p2a_rate_limit_check( 'auth_login_acct', 10, 300, hash( 'sha256', strtolower( $username ) ) );
	if ( is_wp_error( $acct_rl ) ) {
		return $acct_rl;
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
	$cart_merged   = false;
	if ( ( '' !== $cart_token || ! empty( $guest_items ) ) && sleek_p2a_woo_active() ) {
		do_action( 'sleek_merge_guest_cart', $user->ID, $cart_token, $guest_items, $guest_coupons );
		$cart_merged = ! empty( $guest_items );
	}

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'access_token'  => sleek_p2a_issue_jwt( $user->ID ),
		'refresh_token' => sleek_p2a_issue_refresh_token( $user->ID ),
		'token_type'    => 'Bearer',
		'expires_in'    => SLEEK_P2A_JWT_TTL,
		'user'          => sleek_p2a_format_user( $user ),
		'cart_merged'   => $cart_merged,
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

	$role        = sleek_p2a_woo_active() ? 'customer' : 'subscriber';
	$email_parts = explode( '@', $email );
	$local       = isset( $email_parts[0] ) && '' !== trim( (string) $email_parts[0] ) ? (string) $email_parts[0] : 'user';
	$base_user   = sanitize_user( $local, true );
	if ( '' === $base_user ) {
		$base_user = 'user';
	}
	$username = '';
	for ( $attempt = 0; $attempt < 6; $attempt++ ) {
		$candidate_user = sanitize_user( $base_user . '_' . wp_rand( 1000, 99999 ), true );
		if ( '' !== $candidate_user && ! username_exists( $candidate_user ) ) {
			$username = $candidate_user;
			break;
		}
	}
	if ( '' === $username ) {
		$username = sanitize_user( $base_user . '_' . bin2hex( random_bytes( 4 ) ), true );
	}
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
	if ( ! ( $user instanceof WP_User ) ) {
		return new WP_Error( 'sleek_register_failed', 'Unable to complete registration with the provided details.', array( 'status' => 500 ) );
	}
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
		$grace = sleek_p2a_find_refresh_grace( $user_id, $raw, $candidate_hash );
		if ( is_array( $grace ) ) {
			if ( sleek_p2a_user_has_2fa_enabled( $user_id ) ) {
				return new WP_Error( 'sleek_2fa_required', 'Two-factor authentication is enabled on this account. Mobile token refresh is disabled for 2FA accounts.', array( 'status' => 403 ) );
			}
			return sleek_p2a_nocache_headers( new WP_REST_Response( array(
				'access_token'  => (string) $grace['access_token'],
				'refresh_token' => (string) $grace['refresh_token'],
				'token_type'    => 'Bearer',
				'expires_in'    => SLEEK_P2A_JWT_TTL,
			), 200 ) );
		}
		if ( sleek_p2a_handle_refresh_reuse( $user_id, $candidate_hash ) ) {
			return new WP_Error( 'sleek_refresh_reused', 'Refresh token reuse detected. All sessions have been revoked for security. Please log in again.', array( 'status' => 401 ) );
		}
		return new WP_Error( 'sleek_refresh_rejected', 'Refresh token invalid or expired. Please log in again.', array( 'status' => 401 ) );
	}

	$user = get_user_by( 'id', $user_id );
	if ( ! $user ) {
		return new WP_Error( 'sleek_user_missing', 'Account not found.', array( 'status' => 401 ) );
	}
	if ( sleek_p2a_user_has_2fa_enabled( $user->ID ) ) {
		return new WP_Error( 'sleek_2fa_required', 'Two-factor authentication is enabled on this account. Mobile token refresh is disabled for 2FA accounts.', array( 'status' => 403 ) );
	}

	$new_access  = sleek_p2a_issue_jwt( $user->ID );
	$new_refresh = sleek_p2a_issue_refresh_token( $user->ID, $matched_hash );
	sleek_p2a_record_refresh_grace( $user->ID, $raw, $matched_hash, $new_access, $new_refresh, 8 );

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'access_token'  => $new_access,
		'refresh_token' => $new_refresh,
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
		$rl = sleek_p2a_rate_limit_check( 'forgot_pw_acct', 5, 900, hash( 'sha256', strtolower( $login ) ) );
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

function sleek_p2a_count_completed_orders( $uid ) {
	$uid = absint( $uid );
	if ( $uid <= 0 || ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_orders' ) ) {
		return 0;
	}
	$ids = wc_get_orders(
		array(
			'customer_id' => $uid,
			'status'      => array( 'wc-completed' ),
			'return'      => 'ids',
			'limit'       => 500,
		)
	);
	return is_array( $ids ) ? count( $ids ) : 0;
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
	$payload = array(
		'id'                     => $uid,
		'username'               => (string) $user->user_login,
		'email'                  => (string) $user->user_email,
		'first_name'             => (string) get_user_meta( $uid, 'first_name', true ),
		'last_name'              => (string) get_user_meta( $uid, 'last_name', true ),
		'display_name'           => (string) $user->display_name,
		'roles'                  => array_values( (array) $user->roles ),
		'billing'                => $billing,
		'shipping'               => $shipping,
		'completed_orders_count' => sleek_p2a_count_completed_orders( $uid ),
	);
	if ( function_exists( 'sleek_p2a_read_loyalty_points' ) ) {
		$loyalty = sleek_p2a_read_loyalty_points( $uid );
		if ( is_array( $loyalty ) && isset( $loyalty['loyalty_points'] ) ) {
			$payload['loyalty_points']       = $loyalty['loyalty_points'];
			$payload['loyalty_points_label'] = (string) ( $loyalty['loyalty_points_label'] ?? 'pts' );
		}
	}
	return $payload;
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
	if ( ! ( $fresh_user instanceof WP_User ) ) {
		$fresh_user = $user;
	}
	return sleek_p2a_nocache_headers( new WP_REST_Response( sleek_p2a_build_profile_payload( $fresh_user ), 200 ) );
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
	$rl = sleek_p2a_rate_limit_check( 'delete_account_u_' . $user_id, 5, 900, 'u:' . $user_id );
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
					} elseif ( sleek_p2a_user_has_2fa_enabled( $user->ID ) ) {
						$is_error = true;
						$message  = 'Two-factor authentication is enabled on this account. Please sign in to your account dashboard or contact store support to delete this account.';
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
