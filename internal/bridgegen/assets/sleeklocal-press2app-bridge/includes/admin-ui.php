<?php
if ( ! defined( 'ABSPATH' ) ) {
	exit;
}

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

function sleek_p2a_proxy_allowlist_admin_notice() {
	if ( ! current_user_can( 'manage_options' ) ) {
		return;
	}
	$screen = function_exists( 'get_current_screen' ) ? get_current_screen() : null;
	if ( ! $screen || 'settings_page_sleeklocal-press2app' !== $screen->id ) {
		return;
	}
	$proxy_mode      = (string) get_option( 'sleek_p2a_proxy_mode', 'direct' );
	$trusted_proxies = trim( (string) get_option( 'sleek_p2a_trusted_proxies', '' ) );
	if ( in_array( $proxy_mode, array( 'cloudflare', 'xff' ), true ) && '' === $trusted_proxies ) {
		echo '<div class="notice notice-warning"><p><strong>SleekLocal Press2App:</strong> Trusted Reverse Proxy Mode is set to <code>' . esc_html( $proxy_mode ) . '</code> without any Trusted Proxy IP Allowlist entries. Forwarded IP headers are ignored (failing closed to <code>REMOTE_ADDR</code>) until you enter at least one trusted proxy IP or CIDR.</p></div>';
	}
}
add_action( 'admin_notices', 'sleek_p2a_proxy_allowlist_admin_notice' );

function sleek_p2a_validate_optional_json( $raw, $label, $max_bytes = 65536 ) {
	$trimmed = trim( (string) $raw );
	if ( '' === $trimmed ) {
		return array( true, '' );
	}
	if ( strlen( $trimmed ) > (int) $max_bytes ) {
		return array( false, sprintf( '%s exceeds the maximum allowed size (%d KB).', $label, (int) floor( $max_bytes / 1024 ) ) );
	}
	$decoded = json_decode( $trimmed, true );
	if ( JSON_ERROR_NONE !== json_last_error() || ! is_array( $decoded ) ) {
		return array( false, sprintf( '%s must be valid JSON (object or array).', $label ) );
	}
	$encoded = wp_json_encode( $decoded, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES );
	if ( ! is_string( $encoded ) || strlen( $encoded ) > (int) $max_bytes ) {
		return array( false, sprintf( '%s exceeds the maximum allowed size (%d KB).', $label, (int) floor( $max_bytes / 1024 ) ) );
	}
	return array( true, $encoded );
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
		<?php if ( in_array( $proxy_mode, array( 'cloudflare', 'xff' ), true ) && '' === trim( $trusted_proxies ) ) : ?>
			<div class="notice notice-warning inline"><p><strong>Proxy allowlist required:</strong> Forwarded IP headers are disabled in <code><?php echo esc_html( $proxy_mode ); ?></code> mode until you configure at least one trusted proxy IP or CIDR below.</p></div>
		<?php endif; ?>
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
					<th scope="row"><label for="sleek_p2a_trusted_proxies">Trusted Proxy IP Allowlist (required for Proxy Mode)</label></th>
					<td>
						<textarea id="sleek_p2a_trusted_proxies" name="sleek_p2a_trusted_proxies" rows="3" class="large-text code" placeholder="173.245.48.0/20&#10;10.0.0.1"><?php echo esc_textarea( $trusted_proxies ); ?></textarea>
						<p class="description">Comma- or newline-separated proxy IPs/CIDRs allowed to supply forwarded client IP headers. Required when Cloudflare or Reverse Proxy mode is selected (fails closed to <code>REMOTE_ADDR</code> when empty).</p>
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
					<th scope="row"><label for="sleek_p2a_ota_layout">Live Layout Sync (Instant App Updates)</label></th>
					<td>
						<textarea id="sleek_p2a_ota_layout" name="sleek_p2a_ota_layout" rows="4" class="large-text code"><?php echo esc_textarea( $ota ); ?></textarea>
						<p class="description">Optional: Paste your exported <code>src/config/app-schema.json</code> here to push banner, promotion, and section changes straight to customers&rsquo; phones on their next app launch &mdash; with no App Store or Google Play resubmission. Leave empty to use the layout built into your app.</p>
					</td>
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
