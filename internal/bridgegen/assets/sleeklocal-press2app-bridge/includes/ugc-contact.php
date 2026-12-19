<?php
if ( ! defined( 'ABSPATH' ) ) {
	exit;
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
