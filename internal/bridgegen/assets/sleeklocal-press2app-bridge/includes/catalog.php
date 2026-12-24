<?php
if ( ! defined( 'ABSPATH' ) ) {
	exit;
}

/**
 * Normalize weak ETags (W/"..." -> "...") and support comma-separated If-None-Match lists
 * so Cloudflare and Nginx proxy rewrites still trigger 304 Not Modified.
 */
function sleek_p2a_etag_matches( $if_none_header, $etag ) {
	$raw = trim( (string) $if_none_header );
	if ( '' === $raw || '' === $etag ) {
		return false;
	}
	$normalize = static function ( $tag ) {
		$t = trim( (string) $tag );
		if ( 0 === stripos( $t, 'W/' ) ) {
			$t = trim( substr( $t, 2 ) );
		}
		return $t;
	};
	$target = $normalize( $etag );
	foreach ( explode( ',', $raw ) as $part ) {
		$cand = $normalize( $part );
		if ( '*' === $cand || ( '' !== $cand && hash_equals( $target, $cand ) ) ) {
			return true;
		}
	}
	return false;
}

/**
 * GET /wp-json/sleek/v1/bootstrap (ETag + 304 Not Modified)
 */
function sleek_p2a_route_bootstrap( WP_REST_Request $request ) {
	$ota_raw    = get_option( 'sleek_p2a_ota_layout', '' );
	$ota_layout = null;
	if ( is_string( $ota_raw ) && '' !== trim( $ota_raw ) ) {
		$decoded = json_decode( $ota_raw, true );
		if ( is_array( $decoded ) ) {
			$ota_layout = $decoded;
		}
	}

	$payload = array(
		'bridge_version'         => SLEEK_P2A_VERSION,
		'api_config_version'     => (string) get_option( 'sleek_p2a_api_config_version', '1' ),
		'site_name'              => get_bloginfo( 'name' ),
		'site_url'               => home_url( '/' ),
		'web_delete_account_url' => add_query_arg( array( 'sleek_delete_account' => '1' ), home_url( '/' ) ),
		'woo_active'              => sleek_p2a_woo_active(),
		'store_api_available'     => sleek_p2a_woo_active() && class_exists( '\Automattic\WooCommerce\StoreApi\StoreApi' ),
		'order_received_endpoint' => sanitize_title( (string) get_option( 'woocommerce_checkout_order_received_endpoint', 'order-received' ) ),
		'min_app_version'         => (string) get_option( 'sleek_p2a_min_app_version', '1.0.0' ),
		'ios_app_store_url'       => (string) get_option( 'sleek_p2a_ios_app_store_url', '' ),
		'app_only_mode'       => (bool) get_option( 'sleek_p2a_app_only_mode', false ),
		'ota_layout'          => $ota_layout,
		'deep_links'          => array(
			'aasa_configured'       => '' !== trim( (string) get_option( 'sleek_p2a_aasa_json', '' ) ),
			'assetlinks_configured' => '' !== trim( (string) get_option( 'sleek_p2a_assetlinks_json', '' ) ),
		),
	);

	$payload = apply_filters( 'sleek_prepare_bootstrap', $payload );
	$etag    = '"' . hash( 'sha256', wp_json_encode( $payload ) ) . '"';
	$if_none = trim( (string) $request->get_header( 'if-none-match' ) );

	if ( sleek_p2a_etag_matches( $if_none, $etag ) ) {
		$not_mod = new WP_REST_Response( null, 304 );
		$not_mod->header( 'ETag', $etag );
		$not_mod->header( 'Cache-Control', 'public, max-age=60, must-revalidate' );
		return $not_mod;
	}

	$resp = new WP_REST_Response( $payload, 200 );
	$resp->header( 'ETag', $etag );
	$resp->header( 'Cache-Control', 'public, max-age=60, must-revalidate' );
	return $resp;
}


/**
 * Enforce WooCommerce's official cancel status rules (woocommerce_valid_order_statuses_for_cancel,
 * default pending + failed — never cancels on-hold unless filtered by the store).
 */
function sleek_p2a_order_can_cancel( $order ) {
	if ( ! is_a( $order, 'WC_Order' ) ) {
		return false;
	}
	$valid_statuses = apply_filters( 'woocommerce_valid_order_statuses_for_cancel', array( 'pending', 'failed' ), $order );
	return (bool) $order->has_status( $valid_statuses );
}


/**
 * GET /wp-json/sleek/v1/account/orders (paginated with X-WP-Total / X-WP-TotalPages + allowlisted status filter)
 */
function sleek_p2a_route_account_orders( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_orders' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}

	$page     = max( 1, absint( $request->get_param( 'page' ) ?: 1 ) );
	$per_page = min( 50, max( 1, absint( $request->get_param( 'per_page' ) ?: 10 ) ) );
	$status   = sanitize_key( (string) ( $request->get_param( 'status' ) ?: 'any' ) );
	$allowed_statuses = array( 'any', 'pending', 'processing', 'on-hold', 'completed', 'cancelled', 'refunded', 'failed' );
	if ( ! in_array( $status, $allowed_statuses, true ) ) {
		$status = 'any';
	}

	$args = array(
		'customer_id' => $uid,
		'paginate'    => true,
		'limit'       => $per_page,
		'page'        => $page,
		'orderby'     => 'date',
		'order'       => 'DESC',
	);
	if ( 'any' !== $status ) {
		$args['status'] = $status;
	}

	$results  = wc_get_orders( $args );
	$orders   = ( is_object( $results ) && isset( $results->orders ) && is_array( $results->orders ) ) ? $results->orders : array();
	$total    = ( is_object( $results ) && isset( $results->total ) ) ? (int) $results->total : count( $orders );
	$max_page = ( is_object( $results ) && isset( $results->max_num_pages ) ) ? (int) $results->max_num_pages : 1;

	$items = array();
	foreach ( $orders as $order ) {
		if ( ! is_a( $order, 'WC_Order' ) ) {
			continue;
		}
		$first_name  = '';
		$first_image = '';
		foreach ( $order->get_items() as $line_item ) {
			if ( $line_item instanceof WC_Order_Item_Product ) {
				$first_name = sleek_p2a_decode_label( $line_item->get_name() );
				$prod       = $line_item->get_product();
				if ( $prod && $prod->get_image_id() ) {
					$img = wp_get_attachment_image_url( $prod->get_image_id(), 'woocommerce_thumbnail' );
					if ( is_string( $img ) ) {
						$first_image = $img;
					}
				}
				break;
			}
		}
		$st         = (string) $order->get_status();
		$date_obj   = $order->get_date_created();
		$currency   = (string) $order->get_currency();
		$items[]    = array(
			'id'               => (int) $order->get_id(),
			'order_number'     => (string) $order->get_order_number(),
			'status'           => $st,
			'status_label'     => function_exists( 'wc_get_order_status_name' ) ? sleek_p2a_decode_label( wc_get_order_status_name( $st ) ) : ucfirst( $st ),
			'date_created'     => $date_obj ? $date_obj->date( 'c' ) : '',
			'total'            => (string) $order->get_total(),
			'currency'            => $currency,
			'currency_symbol'     => function_exists( 'get_woocommerce_currency_symbol' ) ? sleek_p2a_decode_label( get_woocommerce_currency_symbol( $currency ) ) : '$',
			'currency_minor_unit' => function_exists( 'wc_get_price_decimals' ) ? (int) wc_get_price_decimals() : 2,
			'item_count'       => (int) $order->get_item_count(),
			'first_item_name'  => $first_name,
			'first_item_image' => $first_image,
			'can_cancel'       => sleek_p2a_order_can_cancel( $order ),
		);
	}

	$res = new WP_REST_Response( $items, 200 );
	$res->header( 'X-WP-Total', (string) $total );
	$res->header( 'X-WP-TotalPages', (string) max( 1, $max_page ) );
	return sleek_p2a_nocache_headers( $res );
}

/**
 * GET /wp-json/sleek/v1/account/orders/{id} (strict owner check — zero IDOR)
 */
function sleek_p2a_route_account_order_detail( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_order' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$order_id = absint( $request['id'] );
	$order    = wc_get_order( $order_id );
	if ( ! $order || ! is_a( $order, 'WC_Order' ) || (int) $order->get_customer_id() !== $uid ) {
		return new WP_Error( 'sleek_order_not_found', 'Order not found.', array( 'status' => 404 ) );
	}

	$line_items = array();
	foreach ( $order->get_items() as $item_id => $line_item ) {
		if ( ! ( $line_item instanceof WC_Order_Item_Product ) ) {
			continue;
		}
		$image = '';
		$sku   = '';
		$prod  = $line_item->get_product();
		if ( $prod ) {
			$sku = (string) $prod->get_sku();
			if ( $prod->get_image_id() ) {
				$img_url = wp_get_attachment_image_url( $prod->get_image_id(), 'woocommerce_thumbnail' );
				if ( is_string( $img_url ) ) {
					$image = $img_url;
				}
			}
		}
		$meta_list = array();
		foreach ( $line_item->get_formatted_meta_data( '_', true ) as $meta ) {
			$meta_list[] = array(
				'key'   => (string) $meta->key,
				'label' => sleek_p2a_decode_label( wp_strip_all_tags( (string) $meta->display_key ) ),
				'value' => sleek_p2a_decode_label( wp_strip_all_tags( (string) $meta->display_value ) ),
			);
		}
		$line_items[] = array(
			'id'           => (int) $item_id,
			'product_id'   => (int) $line_item->get_product_id(),
			'variation_id' => (int) $line_item->get_variation_id(),
			'name'         => sleek_p2a_decode_label( $line_item->get_name() ),
			'quantity'     => (int) $line_item->get_quantity(),
			'subtotal'     => (string) $line_item->get_subtotal(),
			'total'        => (string) $line_item->get_total(),
			'image'        => $image,
			'sku'          => $sku,
			'meta_data'    => $meta_list,
		);
	}

	$fee_total = 0.0;
	foreach ( $order->get_fees() as $fee ) {
		$fee_total += (float) $fee->get_total();
	}

	$customer_notes = array();
	if ( function_exists( 'wc_get_order_notes' ) ) {
		$notes = wc_get_order_notes( array(
			'order_id' => $order->get_id(),
			'type'     => 'customer',
		) );
		if ( is_array( $notes ) ) {
			foreach ( $notes as $note ) {
				$note_date = ( isset( $note->date_created ) && is_object( $note->date_created ) && method_exists( $note->date_created, 'date' ) )
					? $note->date_created->date( 'c' )
					: (string) ( $note->date_created ?? '' );
				$customer_notes[] = array(
					'id'           => (int) ( $note->id ?? 0 ),
					'content'      => sleek_p2a_decode_label( wp_strip_all_tags( (string) ( $note->content ?? '' ) ) ),
					'date_created' => $note_date,
				);
			}
		}
	}

	$st       = (string) $order->get_status();
	$date_obj = $order->get_date_created();
	$currency = (string) $order->get_currency();

	$payload = array(
		'id'                   => (int) $order->get_id(),
		'order_number'         => (string) $order->get_order_number(),
		'status'               => $st,
		'status_label'         => function_exists( 'wc_get_order_status_name' ) ? sleek_p2a_decode_label( wc_get_order_status_name( $st ) ) : ucfirst( $st ),
		'date_created'         => $date_obj ? $date_obj->date( 'c' ) : '',
		'currency'             => $currency,
		'currency_symbol'      => function_exists( 'get_woocommerce_currency_symbol' ) ? sleek_p2a_decode_label( get_woocommerce_currency_symbol( $currency ) ) : '$',
		'currency_minor_unit'  => function_exists( 'wc_get_price_decimals' ) ? (int) wc_get_price_decimals() : 2,
		'subtotal'             => (string) $order->get_subtotal(),
		'discount_total'       => (string) $order->get_discount_total(),
		'shipping_total'       => (string) $order->get_shipping_total(),
		'total_tax'            => (string) $order->get_total_tax(),
		'fee_total'            => function_exists( 'wc_format_decimal' ) ? wc_format_decimal( $fee_total ) : number_format( (float) $fee_total, 2, '.', '' ),
		'total'                => (string) $order->get_total(),
		'payment_method_title' => sleek_p2a_decode_label( $order->get_payment_method_title() ),
		'payment_url'          => $order->needs_payment() ? (string) $order->get_checkout_payment_url() : '',
		'can_cancel'           => sleek_p2a_order_can_cancel( $order ),
		'billing'              => (array) $order->get_address( 'billing' ),
		'shipping'             => (array) $order->get_address( 'shipping' ),
		'items'                => $line_items,
		'customer_notes'       => $customer_notes,
	);

	return sleek_p2a_nocache_headers( new WP_REST_Response( $payload, 200 ) );
}

/**
 * POST /wp-json/sleek/v1/account/orders/{id}/cancel (strict owner + pending/on-hold only; 409 otherwise)
 */
function sleek_p2a_route_account_order_cancel( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_order' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$order_id = absint( $request['id'] );
	$order    = wc_get_order( $order_id );
	if ( ! $order || ! is_a( $order, 'WC_Order' ) || (int) $order->get_customer_id() !== $uid ) {
		return new WP_Error( 'sleek_order_not_found', 'Order not found.', array( 'status' => 404 ) );
	}
	if ( ! sleek_p2a_order_can_cancel( $order ) ) {
		return new WP_Error( 'sleek_order_cannot_cancel', 'This order status cannot be cancelled by the customer.', array( 'status' => 409 ) );
	}

	$order->update_status( 'cancelled', 'Order cancelled by customer via mobile app.' );
	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'id'        => (int) $order->get_id(),
		'status'    => (string) $order->get_status(),
		'cancelled' => true,
	), 200 ) );
}

/**
 * GET /wp-json/sleek/v1/account/downloads (authorized customer downloads only)
 */
function sleek_p2a_route_account_downloads( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$uid = sleek_p2a_get_auth_user_id();
	if ( $uid <= 0 ) {
		return new WP_Error( 'sleek_unauthorized', 'Unauthorized.', array( 'status' => 401 ) );
	}
	$raw_downloads = function_exists( 'wc_get_customer_available_downloads' ) ? wc_get_customer_available_downloads( $uid ) : array();
	$items         = array();
	if ( is_array( $raw_downloads ) ) {
		foreach ( $raw_downloads as $dl ) {
			if ( ! is_array( $dl ) ) {
				continue;
			}
			$items[] = array(
				'download_id'         => (string) ( $dl['download_id'] ?? '' ),
				'product_id'          => (int) ( $dl['product_id'] ?? 0 ),
				'product_name'        => sleek_p2a_decode_label( (string) ( $dl['product_name'] ?? '' ) ),
				'download_name'       => sleek_p2a_decode_label( (string) ( $dl['download_name'] ?? ( $dl['file']['name'] ?? '' ) ) ),
				'download_url'        => (string) ( $dl['download_url'] ?? '' ),
				'downloads_remaining' => (string) ( $dl['downloads_remaining'] ?? '' ),
				'access_expires'      => ! empty( $dl['access_expires'] ) ? (string) $dl['access_expires'] : '',
				'order_id'            => (int) ( $dl['order_id'] ?? 0 ),
			);
		}
	}
	return sleek_p2a_nocache_headers( new WP_REST_Response( $items, 200 ) );
}

/**
 * GET /wp-json/sleek/v1/products/{id}/variations (public read-only, published products only)
 * Resolves manage_stock === 'parent' from parent product, preserves "Any" wildcards (""), and decodes HTML entities.
 */
function sleek_p2a_route_product_variations( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_product' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$product_id = absint( $request['id'] );
	$post       = get_post( $product_id );
	if ( ! $post || 'product' !== $post->post_type || 'publish' !== $post->post_status || '' !== (string) $post->post_password ) {
		return new WP_Error( 'sleek_product_not_found', 'Product not found.', array( 'status' => 404 ) );
	}
	$product = wc_get_product( $product_id );
	if ( ! $product || ! $product->is_visible() ) {
		return new WP_Error( 'sleek_product_not_found', 'Product not found.', array( 'status' => 404 ) );
	}

	$currency_symbol = function_exists( 'get_woocommerce_currency_symbol' ) ? sleek_p2a_decode_label( get_woocommerce_currency_symbol() ) : '$';
	$attributes_out  = array();

	foreach ( $product->get_attributes() as $attr ) {
		if ( ! ( $attr instanceof WC_Product_Attribute ) ) {
			continue;
		}
		if ( 'variable' === $product->get_type() && ! $attr->get_variation() ) {
			continue;
		}
		$is_tax    = (bool) $attr->is_taxonomy();
		$attr_slug = $is_tax ? (string) $attr->get_name() : sanitize_title( (string) $attr->get_name() );
		$attr_name = sleek_p2a_decode_label( function_exists( 'wc_attribute_label' ) ? wc_attribute_label( $attr->get_name(), $product ) : (string) $attr->get_name() );
		$options   = array();

		if ( $is_tax ) {
			$terms = function_exists( 'wc_get_product_terms' ) ? wc_get_product_terms( $product_id, $attr->get_name(), array( 'fields' => 'all' ) ) : array();
			if ( is_array( $terms ) ) {
				foreach ( $terms as $term ) {
					if ( is_object( $term ) && isset( $term->slug ) ) {
						$options[] = array(
							'value' => (string) $term->slug,
							'label' => sleek_p2a_decode_label( (string) $term->name ),
						);
					}
				}
			}
		} else {
			foreach ( (array) $attr->get_options() as $opt ) {
				$decoded_opt = sleek_p2a_decode_label( (string) $opt );
				$options[]   = array(
					'value' => $decoded_opt,
					'label' => $decoded_opt,
				);
			}
		}

		$attributes_out[] = array(
			'id'          => (int) $attr->get_id(),
			'name'        => $attr_name,
			'slug'        => $attr_slug,
			'is_taxonomy' => $is_tax,
			'options'     => $options,
		);
	}

	$variations_out = array();
	if ( $product->is_type( 'variable' ) ) {
		$parent_manage_stock = (bool) $product->get_manage_stock();
		$parent_stock_qty    = $product->get_stock_quantity();
		$parent_stock_status = (string) $product->get_stock_status();
		$parent_backorders   = (bool) $product->backorders_allowed();
		$parent_image        = $product->get_image_id() ? (string) wp_get_attachment_image_url( $product->get_image_id(), 'woocommerce_single' ) : '';

		foreach ( (array) $product->get_children() as $child_id ) {
			$variation = wc_get_product( $child_id );
			if ( ! $variation || ! is_a( $variation, 'WC_Product_Variation' ) ) {
				continue;
			}
			if ( 'publish' !== $variation->get_status() ) {
				continue;
			}

			// Critical edge case: resolve manage_stock === 'parent' from parent product.
			// Note: WooCommerce returns 'parent' in default 'view' context when variation inherits parent stock.
			$raw_manage_stock = $variation->get_manage_stock();
			if ( 'parent' === $raw_manage_stock ) {
				$manage_stock       = $parent_manage_stock;
				$stock_quantity     = is_null( $parent_stock_qty ) ? null : (int) $parent_stock_qty;
				$stock_status       = $parent_stock_status;
				$backorders_allowed = $parent_backorders;
			} else {
				$manage_stock       = (bool) $raw_manage_stock;
				$v_qty              = $variation->get_stock_quantity();
				$stock_quantity     = is_null( $v_qty ) ? null : (int) $v_qty;
				$stock_status       = (string) $variation->get_stock_status();
				$backorders_allowed = (bool) $variation->backorders_allowed();
			}

			// Preserve "Any" wildcard attributes as empty string "".
			$var_attrs = array();
			foreach ( (array) $variation->get_attributes() as $k => $v ) {
				$clean_key = ( 0 === strpos( (string) $k, 'attribute_' ) ) ? substr( (string) $k, 10 ) : (string) $k;
				$var_attrs[ $clean_key ] = is_null( $v ) ? '' : sleek_p2a_decode_label( (string) $v );
			}

			$var_image = $parent_image;
			if ( $variation->get_image_id() ) {
				$img_url = wp_get_attachment_image_url( $variation->get_image_id(), 'woocommerce_single' );
				if ( is_string( $img_url ) && '' !== $img_url ) {
					$var_image = $img_url;
				}
			}

			$variations_out[] = array(
				'id'                 => (int) $variation->get_id(),
				'attributes'         => $var_attrs,
				'price'              => (string) $variation->get_price(),
				'regular_price'      => (string) $variation->get_regular_price(),
				'sale_price'         => (string) $variation->get_sale_price(),
				'on_sale'            => (bool) $variation->is_on_sale(),
				'currency_symbol'     => $currency_symbol,
				'currency_minor_unit' => function_exists( 'wc_get_price_decimals' ) ? (int) wc_get_price_decimals() : 2,
				'sku'                => (string) $variation->get_sku(),
				'image'              => $var_image,
				'stock_status'       => $stock_status,
				'stock_quantity'     => $stock_quantity,
				'manage_stock'       => $manage_stock,
				'backorders_allowed' => $backorders_allowed,
				'purchasable'        => (bool) $variation->is_purchasable(),
				'description'        => sleek_p2a_decode_label( wp_strip_all_tags( (string) $variation->get_description() ) ),
			);
		}
	}

	return new WP_REST_Response( array(
		'product_id'        => (int) $product->get_id(),
		'type'              => (string) $product->get_type(),
		'sold_individually' => (bool) $product->is_sold_individually(),
		'attributes'        => $attributes_out,
		'variations'        => $variations_out,
	), 200 );
}

/**
 * GET /wp-json/sleek/v1/products/{id}/detail (public read-only, published/visible products only)
 * Exposes standard WooCommerce PDP fields omitted by Store API v1:
 * SKU, weight, dimensions, additional_info specs table, tags, full-catalog rating_counts,
 * upsell_ids, cross_sell_ids, related_ids, sanitized HTML descriptions, and variable price_range.
 */
function sleek_p2a_route_product_detail( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_product' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$product_id = absint( $request['id'] );
	$post       = get_post( $product_id );
	if ( ! $post || 'product' !== $post->post_type || 'publish' !== $post->post_status || '' !== (string) $post->post_password ) {
		return new WP_Error( 'sleek_product_not_found', 'Product not found.', array( 'status' => 404 ) );
	}
	$product = wc_get_product( $product_id );
	if ( ! $product || ! $product->is_visible() ) {
		return new WP_Error( 'sleek_product_not_found', 'Product not found.', array( 'status' => 404 ) );
	}

	$weight_unit = sanitize_text_field( (string) get_option( 'woocommerce_weight_unit', 'kg' ) );
	$dim_unit    = sanitize_text_field( (string) get_option( 'woocommerce_dimension_unit', 'cm' ) );
	$weight      = trim( (string) $product->get_weight() );
	$length      = trim( (string) $product->get_length() );
	$width       = trim( (string) $product->get_width() );
	$height      = trim( (string) $product->get_height() );

	$additional_info = array();
	if ( '' !== $weight ) {
		$additional_info[] = array(
			'label' => 'Weight',
			'value' => trim( $weight . ' ' . $weight_unit ),
		);
	}
	$dim_parts = array();
	foreach ( array( $length, $width, $height ) as $d ) {
		if ( '' !== $d ) {
			$dim_parts[] = $d;
		}
	}
	if ( ! empty( $dim_parts ) ) {
		$additional_info[] = array(
			'label' => 'Dimensions',
			'value' => trim( implode( ' × ', $dim_parts ) . ' ' . $dim_unit ),
		);
	}

	foreach ( $product->get_attributes() as $attr ) {
		if ( ! ( $attr instanceof WC_Product_Attribute ) || ! $attr->get_visible() ) {
			continue;
		}
		$attr_label = sleek_p2a_decode_label( function_exists( 'wc_attribute_label' ) ? wc_attribute_label( $attr->get_name(), $product ) : (string) $attr->get_name() );
		$vals       = array();
		if ( $attr->is_taxonomy() ) {
			$terms = function_exists( 'wc_get_product_terms' ) ? wc_get_product_terms( $product_id, $attr->get_name(), array( 'fields' => 'names' ) ) : array();
			if ( is_array( $terms ) ) {
				foreach ( $terms as $term_name ) {
					$decoded = trim( sleek_p2a_decode_label( (string) $term_name ) );
					if ( '' !== $decoded ) {
						$vals[] = $decoded;
					}
				}
			}
		} else {
			foreach ( (array) $attr->get_options() as $raw_opt ) {
				foreach ( explode( '|', (string) $raw_opt ) as $part ) {
					$decoded = trim( sleek_p2a_decode_label( $part ) );
					if ( '' !== $decoded ) {
						$vals[] = $decoded;
					}
				}
			}
		}
		if ( '' !== $attr_label && ! empty( $vals ) ) {
			$additional_info[] = array(
				'label' => $attr_label,
				'value' => implode( ', ', array_values( array_unique( $vals ) ) ),
			);
		}
	}

	$tags_out  = array();
	$raw_tags  = get_the_terms( $product_id, 'product_tag' );
	if ( is_array( $raw_tags ) ) {
		foreach ( $raw_tags as $tag ) {
			if ( is_object( $tag ) && isset( $tag->term_id ) ) {
				$tags_out[] = array(
					'id'   => (int) $tag->term_id,
					'name' => sleek_p2a_decode_label( (string) $tag->name ),
					'slug' => (string) $tag->slug,
				);
			}
		}
	}

	$raw_counts    = (array) $product->get_rating_counts();
	$rating_counts = array(
		'5' => isset( $raw_counts[5] ) ? (int) $raw_counts[5] : ( isset( $raw_counts['5'] ) ? (int) $raw_counts['5'] : 0 ),
		'4' => isset( $raw_counts[4] ) ? (int) $raw_counts[4] : ( isset( $raw_counts['4'] ) ? (int) $raw_counts['4'] : 0 ),
		'3' => isset( $raw_counts[3] ) ? (int) $raw_counts[3] : ( isset( $raw_counts['3'] ) ? (int) $raw_counts['3'] : 0 ),
		'2' => isset( $raw_counts[2] ) ? (int) $raw_counts[2] : ( isset( $raw_counts['2'] ) ? (int) $raw_counts['2'] : 0 ),
		'1' => isset( $raw_counts[1] ) ? (int) $raw_counts[1] : ( isset( $raw_counts['1'] ) ? (int) $raw_counts['1'] : 0 ),
	);

	$filter_visible_product_ids = static function ( $raw_ids, $limit ) {
		$out = array();
		foreach ( (array) $raw_ids as $raw_id ) {
			$cid = absint( $raw_id );
			if ( $cid <= 0 ) {
				continue;
			}
			$cpost = get_post( $cid );
			if ( ! $cpost || 'product' !== $cpost->post_type || 'publish' !== $cpost->post_status || '' !== (string) $cpost->post_password ) {
				continue;
			}
			$cprod = wc_get_product( $cid );
			if ( ! $cprod || ! $cprod->is_visible() ) {
				continue;
			}
			$out[] = $cid;
			if ( count( $out ) >= $limit ) {
				break;
			}
		}
		return $out;
	};
	$upsell_ids     = $filter_visible_product_ids( $product->get_upsell_ids(), 12 );
	$cross_sell_ids = $filter_visible_product_ids( $product->get_cross_sell_ids(), 12 );
	$related_raw    = function_exists( 'wc_get_related_products' ) ? wc_get_related_products( $product_id, 8 ) : array();
	$related_ids    = $filter_visible_product_ids( $related_raw, 8 );

	$price_range = null;
	if ( $product->is_type( 'variable' ) && ( $product instanceof WC_Product_Variable || ( method_exists( $product, 'get_variation_price' ) && method_exists( $product, 'get_variation_regular_price' ) ) ) ) {
		$currency_symbol = function_exists( 'get_woocommerce_currency_symbol' ) ? sleek_p2a_decode_label( get_woocommerce_currency_symbol() ) : '$';
		$minor_unit      = function_exists( 'wc_get_price_decimals' ) ? (int) wc_get_price_decimals() : 2;
		$price_range     = array(
			'min_price'           => (string) $product->get_variation_price( 'min', true ),
			'max_price'           => (string) $product->get_variation_price( 'max', true ),
			'min_regular_price'   => (string) $product->get_variation_regular_price( 'min', true ),
			'max_regular_price'   => (string) $product->get_variation_regular_price( 'max', true ),
			'currency_symbol'     => $currency_symbol,
			'currency_minor_unit' => $minor_unit,
		);
	}

	$global_reviews_enabled = function_exists( 'wc_reviews_enabled' )
		? (bool) wc_reviews_enabled()
		: ( 'yes' === (string) get_option( 'woocommerce_enable_reviews', 'yes' ) );

	$payload = array(
		'product_id'             => (int) $product->get_id(),
		'sku'                    => (string) $product->get_sku(),
		'weight'                 => $weight,
		'dimensions'             => array(
			'length' => $length,
			'width'  => $width,
			'height' => $height,
			'unit'   => $dim_unit,
		),
		'additional_info'        => $additional_info,
		'tags'                   => $tags_out,
		'rating_counts'          => $rating_counts,
		'review_count'           => (int) $product->get_review_count(),
		'average_rating'         => (string) $product->get_average_rating(),
		'reviews_allowed'        => $global_reviews_enabled && (bool) comments_open( $product_id ),
		'upsell_ids'             => $upsell_ids,
		'cross_sell_ids'         => $cross_sell_ids,
		'related_ids'            => $related_ids,
		'description_html'       => wp_kses_post( (string) $product->get_description() ),
		'short_description_html' => wp_kses_post( (string) $product->get_short_description() ),
		'price_range'            => $price_range,
	);

	$payload = apply_filters( 'sleek_prepare_product_detail', $payload, $product );
	return new WP_REST_Response( $payload, 200 );
}

/**
 * POST /wp-json/sleek/v1/products/{id}/reviews (text + 1-5 star rating only, rate-limited 5/hr)
 * Supports authenticated JWT customers and guest reviews when allowed by WordPress/WooCommerce settings.
 */
function sleek_p2a_route_product_review_create( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_product' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active on this site.', array( 'status' => 400 ) );
	}
	$product_id = absint( $request['id'] );
	$post       = get_post( $product_id );
	if ( ! $post || 'product' !== $post->post_type || 'publish' !== $post->post_status || '' !== (string) $post->post_password ) {
		return new WP_Error( 'sleek_product_not_found', 'Product not found.', array( 'status' => 404 ) );
	}
	$product = wc_get_product( $product_id );
	if ( ! $product || ! $product->is_visible() ) {
		return new WP_Error( 'sleek_product_not_found', 'Product not found.', array( 'status' => 404 ) );
	}
	$global_reviews_enabled = function_exists( 'wc_reviews_enabled' )
		? (bool) wc_reviews_enabled()
		: ( 'yes' === (string) get_option( 'woocommerce_enable_reviews', 'yes' ) );
	if ( ! $global_reviews_enabled || ! comments_open( $product_id ) ) {
		return new WP_Error( 'sleek_reviews_closed', 'Reviews are closed for this product.', array( 'status' => 403 ) );
	}

	$uid  = sleek_p2a_get_auth_user_id();
	$body = (array) $request->get_json_params();

	if ( '1' === (string) get_option( 'comment_registration', '0' ) && $uid <= 0 ) {
		return new WP_Error( 'sleek_review_login_required', 'Please sign in to your account to write a product review.', array( 'status' => 401 ) );
	}

	$verification_required = ( 'yes' === (string) get_option( 'woocommerce_review_rating_verification_required', 'no' ) );
	if ( $verification_required && $uid <= 0 ) {
		return new WP_Error( 'sleek_verified_buyer_required', 'Please sign in with an account that purchased this product to leave a review.', array( 'status' => 401 ) );
	}

	$rating = (int) ( $body['rating'] ?? 0 );
	if ( $rating < 1 || $rating > 5 ) {
		return new WP_Error( 'sleek_invalid_rating', 'Please select a rating between 1 and 5 stars.', array( 'status' => 400 ) );
	}

	$review_text = trim( sanitize_textarea_field( (string) ( $body['review'] ?? '' ) ) );
	$review_len  = function_exists( 'mb_strlen' ) ? mb_strlen( $review_text, 'UTF-8' ) : strlen( $review_text );
	if ( $review_len < 10 || $review_len > 2000 ) {
		return new WP_Error( 'sleek_invalid_review', 'Your review must be between 10 and 2000 characters.', array( 'status' => 400 ) );
	}

	$author_name  = '';
	$author_email = '';
	if ( $uid > 0 ) {
		$user = get_user_by( 'id', $uid );
		if ( ! $user || ! ( $user instanceof WP_User ) ) {
			return new WP_Error( 'sleek_user_missing', 'Account not found.', array( 'status' => 401 ) );
		}
		$author_name  = '' !== trim( (string) $user->display_name ) ? (string) $user->display_name : (string) $user->user_login;
		$author_email = sanitize_email( (string) $user->user_email );
	} else {
		$author_name  = trim( sanitize_text_field( (string) ( $body['author_name'] ?? $body['reviewer'] ?? '' ) ) );
		$author_email = sanitize_email( (string) ( $body['author_email'] ?? $body['reviewer_email'] ?? '' ) );
		if ( '' === $author_name ) {
			return new WP_Error( 'sleek_missing_author', 'Please enter your name.', array( 'status' => 400 ) );
		}
		if ( '' === $author_email || ! is_email( $author_email ) ) {
			return new WP_Error( 'sleek_invalid_email', 'Please enter a valid email address.', array( 'status' => 400 ) );
		}
	}

	// Never query wc_customer_bought_product() with an unauthenticated guest email (prevents forged verified=1 & purchase oracle).
	$verified = false;
	if ( $uid > 0 && function_exists( 'wc_customer_bought_product' ) ) {
		$verified = (bool) wc_customer_bought_product( $author_email, $uid, $product_id );
	}
	if ( $verification_required && ! $verified ) {
		return new WP_Error( 'sleek_verified_buyer_required', 'Only verified customers who have purchased this product can leave a review.', array( 'status' => 403 ) );
	}

	$commentdata = array(
		'comment_post_ID'      => $product_id,
		'comment_author'       => sanitize_text_field( $author_name ),
		'comment_author_email' => $author_email,
		'comment_author_url'   => '',
		'comment_content'      => $review_text,
		'comment_type'         => 'review',
		'comment_parent'       => 0,
		'user_id'              => $uid,
		'comment_author_IP'    => sleek_p2a_get_client_ip(),
		'comment_agent'        => 'SleekLocalPress2App/' . SLEEK_P2A_VERSION,
		'comment_meta'         => array(
			'rating'   => $rating,
			'verified' => $verified ? 1 : 0,
		),
	);

	$approved = function_exists( 'wp_allow_comment' ) ? wp_allow_comment( $commentdata, true ) : 1;
	if ( is_wp_error( $approved ) ) {
		$err_code   = $approved->get_error_code();
		$err_status = 'comment_duplicate' === $err_code ? 409 : ( 'comment_flood' === $err_code ? 429 : 400 );
		return new WP_Error( $err_code, $approved->get_error_message(), array( 'status' => $err_status ) );
	}
	if ( 'spam' === $approved || 'trash' === $approved ) {
		return new WP_Error( 'sleek_review_rejected', 'Review could not be accepted.', array( 'status' => 400 ) );
	}
	if ( '1' === (string) get_option( 'comment_moderation', '0' ) ) {
		$approved = 0;
	}
	if ( $uid <= 0 && function_exists( 'email_exists' ) && email_exists( $author_email ) ) {
		$approved = 0;
	}
	$commentdata['comment_approved'] = $approved;

	$comment_id = wp_insert_comment( $commentdata );
	if ( ! $comment_id || (int) $comment_id <= 0 ) {
		return new WP_Error( 'sleek_review_failed', 'Could not save your review right now. Please try again later.', array( 'status' => 500 ) );
	}

	update_comment_meta( (int) $comment_id, 'rating', $rating );
	update_comment_meta( (int) $comment_id, 'verified', $verified ? 1 : 0 );
	if ( class_exists( 'WC_Comments' ) && method_exists( 'WC_Comments', 'clear_transients' ) ) {
		WC_Comments::clear_transients( $product_id );
	}

	$is_approved = ( '1' === (string) $approved || 1 === $approved );
	return sleek_p2a_nocache_headers( new WP_REST_Response( array(
		'id'       => (int) $comment_id,
		'status'   => $is_approved ? 'approved' : 'pending',
		'verified' => $verified,
		'message'  => $is_approved
			? 'Thank you! Your review is now live.'
			: 'Thank you! Your review has been submitted and is awaiting store moderation.',
	), 201 ) );
}


/**
 * GET /wp-json/sleek/v1/barcode/{sku}
 * Prepared SQL lookup on _sku postmeta (zero paid barcode plugin required).
 */
function sleek_p2a_route_barcode_lookup( WP_REST_Request $request ) {
	if ( ! sleek_p2a_woo_active() || ! function_exists( 'wc_get_product' ) ) {
		return new WP_Error( 'sleek_woo_inactive', 'WooCommerce is not active.', array( 'status' => 400 ) );
	}
	global $wpdb;
	$sku = sanitize_text_field( (string) $request['sku'] );
	$product_id = (int) $wpdb->get_var(
		$wpdb->prepare(
			"SELECT pm.post_id FROM {$wpdb->postmeta} pm INNER JOIN {$wpdb->posts} p ON p.ID = pm.post_id WHERE pm.meta_key = %s AND pm.meta_value = %s AND p.post_type IN ('product','product_variation') AND p.post_status = 'publish' LIMIT 1",
			'_sku',
			$sku
		)
	);
	if ( $product_id <= 0 ) {
		return new WP_Error( 'sleek_barcode_not_found', 'No published product found for that SKU.', array( 'status' => 404 ) );
	}
	$product = wc_get_product( $product_id );
	if ( ! $product || 'publish' !== $product->get_status() ) {
		return new WP_Error( 'sleek_barcode_not_found', 'Product unavailable.', array( 'status' => 404 ) );
	}
	// Verify both variation and parent (or simple product) are published, visible, and statelessly non-password-protected.
	if ( $product->is_type( 'variation' ) ) {
		$parent_id   = (int) $product->get_parent_id();
		$parent      = $parent_id > 0 ? wc_get_product( $parent_id ) : null;
		$parent_post = $parent_id > 0 ? get_post( $parent_id ) : null;
		if ( ! $parent || 'publish' !== $parent->get_status() || ! $parent->is_visible() || ! $parent_post || '' !== (string) $parent_post->post_password ) {
			return new WP_Error( 'sleek_barcode_not_found', 'No published product found for that SKU.', array( 'status' => 404 ) );
		}
	} else {
		$prod_post = get_post( $product->get_id() );
		if ( ! $product->is_visible() || ! $prod_post || '' !== (string) $prod_post->post_password ) {
			return new WP_Error( 'sleek_barcode_not_found', 'No published product found for that SKU.', array( 'status' => 404 ) );
		}
	}
	$data = array(
		'id'        => (int) $product->get_id(),
		'parent_id' => $product->is_type( 'variation' ) ? (int) $product->get_parent_id() : (int) $product->get_id(),
		'sku'       => (string) $product->get_sku(),
		'title'     => sleek_p2a_decode_label( (string) $product->get_name() ),
		'slug'      => (string) $product->get_slug(),
		'price'     => (string) $product->get_price(),
		'permalink' => (string) get_permalink( $product->get_id() ),
	);
	return new WP_REST_Response( apply_filters( 'sleek_prepare_product', $data, $product ), 200 );
}


/**
 * GET /wp-json/sleek/v1/resolve-url?url=...
 * Resolves any site WordPress permalink (/%postname%/, /YYYY/MM/slug/, localized product base) to { type, id }.
 */
function sleek_p2a_route_resolve_url( WP_REST_Request $request ) {
	$raw_url = trim( (string) $request->get_param( 'url' ) );
	if ( '' === $raw_url ) {
		return new WP_Error( 'sleek_missing_url', 'Query parameter url is required.', array( 'status' => 400 ) );
	}

	$site_host   = strtolower( (string) wp_parse_url( home_url( '/' ), PHP_URL_HOST ) );
	$target_host = strtolower( (string) wp_parse_url( $raw_url, PHP_URL_HOST ) );
	if ( '' === $target_host ) {
		$raw_url     = home_url( '/' . ltrim( $raw_url, '/' ) );
		$target_host = $site_host;
	}
	if ( '' === $site_host || $target_host !== $site_host ) {
		return new WP_Error( 'sleek_foreign_url', 'URL must belong to this WordPress site.', array( 'status' => 400 ) );
	}

	$post_id = (int) url_to_postid( $raw_url );
	if ( $post_id <= 0 ) {
		$path = trim( (string) wp_parse_url( $raw_url, PHP_URL_PATH ), '/' );
		$segs = '' !== $path ? explode( '/', $path ) : array();
		$slug = ! empty( $segs ) ? sanitize_title( end( $segs ) ) : '';
		if ( '' !== $slug ) {
			$found = get_page_by_path( $slug, OBJECT, array( 'product', 'post' ) );
			if ( $found instanceof WP_Post ) {
				$post_id = (int) $found->ID;
			}
		}
	}

	if ( $post_id <= 0 ) {
		return new WP_Error( 'sleek_url_not_found', 'No published post or product matches that URL.', array( 'status' => 404 ) );
	}
	$post = get_post( $post_id );
	if ( ! $post || 'publish' !== $post->post_status || '' !== (string) $post->post_password ) {
		return new WP_Error( 'sleek_url_not_found', 'Content is not publicly available.', array( 'status' => 404 ) );
	}
	if ( ! in_array( $post->post_type, array( 'product', 'post' ), true ) ) {
		return new WP_Error( 'sleek_unsupported_type', 'URL does not resolve to a product or post.', array( 'status' => 404 ) );
	}
	if ( 'product' === $post->post_type && sleek_p2a_woo_active() && function_exists( 'wc_get_product' ) ) {
		$resolved_prod = wc_get_product( $post->ID );
		if ( ! $resolved_prod || ! $resolved_prod->is_visible() ) {
			return new WP_Error( 'sleek_url_not_found', 'Content is not publicly available.', array( 'status' => 404 ) );
		}
	}

	return new WP_REST_Response( array(
		'type' => (string) $post->post_type,
		'id'   => (int) $post->ID,
		'slug' => (string) $post->post_name,
	), 200 );
}

/**
 * Optional read-only WooCommerce Points & Rewards / TeraWallet adapter.
 * Safely auto-detects active loyalty plugins with zero hard dependencies.
 *
 * @param int $uid WordPress user ID.
 * @return array{loyalty_points?: float|int, loyalty_points_label?: string}
 */
function sleek_p2a_read_loyalty_points( $uid ) {
	$uid = absint( $uid );
	if ( $uid <= 0 || ! sleek_p2a_woo_active() ) {
		return array();
	}

	// 1. Official WooCommerce Points and Rewards
	if ( class_exists( 'WC_Points_Rewards_Manager' ) && method_exists( 'WC_Points_Rewards_Manager', 'get_users_points' ) ) {
		try {
			$raw_pts = WC_Points_Rewards_Manager::get_users_points( $uid );
			if ( ! is_wp_error( $raw_pts ) && is_numeric( $raw_pts ) ) {
				return array(
					'loyalty_points'       => max( 0, (int) $raw_pts ),
					'loyalty_points_label' => 'pts',
				);
			}
		} catch ( Throwable $e ) {
			// Ignore third-party loyalty adapter exceptions cleanly.
		}
	}

	// 2. TeraWallet (woo-wallet)
	if ( function_exists( 'woo_wallet' ) ) {
		try {
			$wallet_obj = woo_wallet();
			if ( is_object( $wallet_obj ) && isset( $wallet_obj->wallet ) && is_object( $wallet_obj->wallet ) && method_exists( $wallet_obj->wallet, 'get_wallet_balance' ) ) {
				$raw_bal = $wallet_obj->wallet->get_wallet_balance( $uid, 'edit' );
				if ( ! is_wp_error( $raw_bal ) && is_numeric( $raw_bal ) ) {
					$symbol = function_exists( 'get_woocommerce_currency_symbol' )
						? sleek_p2a_decode_label( (string) get_woocommerce_currency_symbol() )
						: '$';
					return array(
						'loyalty_points'       => round( max( 0.0, (float) $raw_bal ), 2 ),
						'loyalty_points_label' => $symbol,
					);
				}
			}
		} catch ( Throwable $e ) {
			// Ignore third-party wallet adapter exceptions cleanly.
		}
	}

	return array();
}
