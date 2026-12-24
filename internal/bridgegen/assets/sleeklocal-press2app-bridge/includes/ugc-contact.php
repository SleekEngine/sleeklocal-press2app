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
			'capability_type' => 'sleek_p2a_inquiry',
			'capabilities'    => array(
				'create_posts'           => 'do_not_allow',
				'edit_post'              => 'manage_options',
				'read_post'              => 'manage_options',
				'delete_post'            => 'manage_options',
				'edit_posts'             => 'manage_options',
				'edit_others_posts'      => 'manage_options',
				'delete_posts'           => 'manage_options',
				'delete_others_posts'    => 'manage_options',
				'publish_posts'          => 'manage_options',
				'read_private_posts'     => 'manage_options',
				'edit_private_posts'     => 'manage_options',
				'delete_private_posts'   => 'manage_options',
				'edit_published_posts'   => 'manage_options',
				'delete_published_posts' => 'manage_options',
			),
			'map_meta_cap'    => false,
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
	if ( function_exists( 'mb_substr' ) ) {
		$subject = mb_substr( $subject, 0, 200, 'UTF-8' );
		$message = mb_substr( $message, 0, 5000, 'UTF-8' );
	} else {
		$subject = substr( $subject, 0, 200 );
		$message = substr( $message, 0, 5000 );
	}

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

	$subject_lower = strtolower( $subject );
	$req_type      = isset( $body['type'] ) ? sanitize_key( (string) $body['type'] ) : '';
	if ( 'newsletter' === $req_type || false !== strpos( $subject_lower, 'newsletter' ) ) {
		do_action( 'sleek_newsletter_subscribe', $email, $request );
	}
	if ( 'back_in_stock' === $req_type || false !== strpos( $subject_lower, 'back in stock' ) ) {
		do_action( 'sleek_back_in_stock_request', $email, $extra_fields, $request );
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
	$body          = (array) $request->get_json_params();
	$allowed_types = array( 'comment', 'post', 'product', 'review', 'user', 'other' );
	$target_type   = sanitize_key( (string) ( $body['target_type'] ?? 'comment' ) );
	if ( ! in_array( $target_type, $allowed_types, true ) ) {
		$target_type = 'other';
	}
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
		$pending_reports = array();
		$closed_reports  = array();
		foreach ( $reports as $rk => $rv ) {
			$st = is_array( $rv ) ? (string) ( $rv['status'] ?? 'pending' ) : 'pending';
			if ( 'resolved' === $st || 'dismissed' === $st ) {
				$closed_reports[ $rk ] = $rv;
			} else {
				$pending_reports[ $rk ] = $rv;
			}
		}
		if ( count( $pending_reports ) >= 200 ) {
			$reports = array_slice( $pending_reports, -200, null, true );
		} else {
			$keep_closed = 200 - count( $pending_reports );
			$reports     = array_slice( $closed_reports, -$keep_closed, null, true ) + $pending_reports;
		}
	}
	update_option( 'sleek_p2a_ugc_reports', $reports, false );

	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'reported'  => true,
		'report_id' => $report_uuid,
		'status'    => 'queued_for_moderation',
	), 201 ) );
}

/**
 * POST /wp-json/sleek/v1/comments (authenticated Bearer JWT comment creation).
 * Avoids forwarding Bridge JWT headers to core /wp/v2/comments (which fails with rest_comment_login_required).
 */
function sleek_p2a_route_comments_create( WP_REST_Request $request ) {
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$user = get_user_by( 'id', $uid );
	if ( ! $user ) {
		return new WP_Error( 'sleek_user_missing', 'Account not found.', array( 'status' => 401 ) );
	}

	$body      = (array) $request->get_json_params();
	$post_id   = absint( $body['post'] ?? 0 );
	$parent_id = absint( $body['parent'] ?? 0 );
	$content   = trim( sanitize_textarea_field( (string) ( $body['content'] ?? '' ) ) );

	if ( $post_id <= 0 || '' === $content ) {
		return new WP_Error( 'sleek_invalid_comment', 'Valid post ID and comment content are required.', array( 'status' => 400 ) );
	}
	if ( strlen( $content ) > 4000 ) {
		$content = substr( $content, 0, 4000 );
	}

	$post = get_post( $post_id );
	if ( ! $post || 'publish' !== $post->post_status || '' !== (string) $post->post_password || post_password_required( $post_id ) ) {
		return new WP_Error( 'sleek_post_not_found', 'Post not found or unavailable.', array( 'status' => 404 ) );
	}
	if ( function_exists( 'is_post_type_viewable' ) && ! is_post_type_viewable( $post->post_type ) ) {
		return new WP_Error( 'sleek_post_not_found', 'Post not found or unavailable.', array( 'status' => 404 ) );
	}
	if ( 'product' === $post->post_type && sleek_p2a_woo_active() && function_exists( 'wc_get_product' ) ) {
		$prod = wc_get_product( $post_id );
		if ( ! $prod || ! $prod->is_visible() ) {
			return new WP_Error( 'sleek_post_not_found', 'Post not found or unavailable.', array( 'status' => 404 ) );
		}
	}
	if ( ! comments_open( $post_id ) ) {
		return new WP_Error( 'sleek_comments_closed', 'Comments are closed for this post.', array( 'status' => 403 ) );
	}

	if ( $parent_id > 0 ) {
		$parent_comment = get_comment( $parent_id );
		if ( ! $parent_comment || (int) $parent_comment->comment_post_ID !== $post_id || '1' !== (string) $parent_comment->comment_approved ) {
			$parent_id = 0;
		}
	}

	$author_name = '' !== trim( (string) $user->display_name ) ? (string) $user->display_name : (string) $user->user_login;
	$commentdata = array(
		'comment_post_ID'      => $post_id,
		'comment_author'       => sanitize_text_field( $author_name ),
		'comment_author_email' => sanitize_email( (string) $user->user_email ),
		'comment_author_url'   => esc_url_raw( (string) $user->user_url ),
		'comment_content'      => $content,
		'comment_parent'       => $parent_id,
		'comment_type'         => 'comment',
		'user_id'              => $uid,
		'comment_author_IP'    => sleek_p2a_get_client_ip(),
		'comment_agent'        => 'SleekLocalPress2App/' . SLEEK_P2A_VERSION,
	);

	$approved = function_exists( 'wp_allow_comment' ) ? wp_allow_comment( $commentdata, true ) : 1;
	if ( is_wp_error( $approved ) ) {
		$err_code   = $approved->get_error_code();
		$err_status = 'comment_duplicate' === $err_code ? 409 : ( 'comment_flood' === $err_code ? 429 : 400 );
		return new WP_Error( $err_code, $approved->get_error_message(), array( 'status' => $err_status ) );
	}
	if ( 'spam' === $approved || 'trash' === $approved ) {
		return new WP_Error( 'sleek_comment_rejected', 'Comment could not be accepted.', array( 'status' => 400 ) );
	}
	$commentdata['comment_approved'] = $approved;

	$comment_id = wp_insert_comment( $commentdata );
	if ( ! $comment_id || (int) $comment_id <= 0 ) {
		return new WP_Error( 'sleek_comment_failed', 'Could not save comment right now.', array( 'status' => 500 ) );
	}

	$saved = get_comment( (int) $comment_id );
	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'id'          => (int) $comment_id,
		'post'        => $post_id,
		'parent'      => $parent_id,
		'author_name' => sleek_p2a_decode_label( $saved ? (string) $saved->comment_author : $commentdata['comment_author'] ),
		'date'        => $saved ? (string) $saved->comment_date : gmdate( 'Y-m-d H:i:s' ),
		'status'      => ( '1' === (string) $approved || 1 === $approved ) ? 'approved' : 'hold',
		'content'     => array(
			'rendered' => sleek_p2a_decode_label( wp_strip_all_tags( $saved ? (string) $saved->comment_content : $content ) ),
		),
	), 201 ) );
}
