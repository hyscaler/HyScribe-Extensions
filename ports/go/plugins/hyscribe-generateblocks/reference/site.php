<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// For oracle.php: the answers of the host functions the port calls, for
// every post of the site a visitor sees, keyed as the port asks them.

function gb_key( $args ) {
	return wp_json_encode( $args, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

$site  = array(
	'options' => array(),
	'calls'   => array(),
	'posts'   => array(),
	'is'      => array(
		'is_home'  => is_home(),
		'is_paged' => is_paged(),
		'is_rtl'   => is_rtl(),
	),
);
$call = function ( $name, ...$args ) use ( &$site ) {
	$key = $name . gb_key( $args );
	switch ( $name ) {
		case 'the_title_attribute':
			$value = the_title_attribute( array( 'post' => $args[0], 'echo' => false ) );
			break;
		case 'get_the_author_meta':
			$value = get_the_author_meta( $args[0], $args[1] );
			break;
		default:
			$value = $name( ...$args );
	}
	$site['calls'][ $key ] = $value;
};
foreach ( array( 'date_format', 'posts_per_page', 'sticky_posts', 'widget_block', 'generateblocks', 'template', 'generate_settings' ) as $option ) {
	$site['options'][ $option ] = get_option( $option );
}
$site['calls'][ 'home_url[]' ] = home_url();
$ids = get_posts(
	array(
		'post_type'      => 'any',
		'post_status'    => array( 'publish', 'inherit' ),
		'posts_per_page' => -1,
		'fields'         => 'ids',
	)
);
foreach ( $ids as $id ) {
	$p = get_post( $id );
	$site['posts'][ $id ] = array(
		'ID'           => $p->ID,
		'post_type'    => $p->post_type,
		'post_status'  => $p->post_status,
		'post_author'  => (int) $p->post_author,
		'post_parent'  => $p->post_parent,
		'menu_order'   => $p->menu_order,
		'post_name'    => $p->post_name,
		'post_title'   => $p->post_title,
		'post_content' => $p->post_content,
		'post_excerpt' => $p->post_excerpt,
		'post_date_gmt'     => $p->post_date_gmt,
		'post_modified_gmt' => $p->post_modified_gmt,
	);
	$call( 'get_permalink', $id );
	$call( 'the_title_attribute', $id );
	$call( 'get_the_excerpt', $id );
	$call( 'get_post_thumbnail_id', $id );
	$site['calls'][ 'get_post_meta' . gb_key( array( $id, '_generateblocks_untrusted_dynamic_content' ) ) ] = get_post_meta( $id, '_generateblocks_untrusted_dynamic_content', true );
	foreach ( array( 'comment_count', 'comment_status', 'post_excerpt', 'post_content' ) as $field ) {
		$call( 'get_post_field', $field, $id );
	}
	foreach ( array( 'category', 'post_tag', 'post_format' ) as $tax ) {
		$terms = get_the_terms( $id, $tax );
		$site['calls'][ 'get_the_terms' . gb_key( array( $id, $tax ) ) ] = is_array( $terms ) ? array_map( fn( $t ) => (array) $t, $terms ) : false;
		foreach ( (array) $terms as $t ) {
			if ( $t ) {
				$call( 'get_term_link', $t->term_id, $tax );
			}
		}
	}
	$local = get_date_from_gmt( $p->post_date_gmt );
	$site['calls'][ 'get_date_from_gmt' . gb_key( array( $p->post_date_gmt ) ) ] = $local;
	$site['calls'][ 'get_date_from_gmt' . gb_key( array( $p->post_modified_gmt ) ) ] = get_date_from_gmt( $p->post_modified_gmt );
	foreach ( array( get_option( 'date_format' ), 'Y', 'F j, Y' ) as $format ) {
		foreach ( array( $local, get_date_from_gmt( $p->post_modified_gmt ) ) as $date ) {
			$site['calls'][ 'mysql2date' . gb_key( array( $format, $date ) ) ] = mysql2date( $format, $date );
		}
	}
	if ( 'attachment' === $p->post_type ) {
		$call( 'wp_get_attachment_url', $id );
		foreach ( array( 'full', 'thumbnail', 'medium', 'medium_large', 'large' ) as $size ) {
			$call( 'wp_get_attachment_image_src', $id, $size );
		}
		$site['calls'][ 'get_post_meta' . gb_key( array( $id, '_wp_attachment_image_alt' ) ) ] = get_post_meta( $id, '_wp_attachment_image_alt', true );
	}
	$author = (int) $p->post_author;
	if ( $author ) {
		$call( 'get_author_posts_url', $author );
		$call( 'get_avatar_url', $author, array() );
		$call( 'get_avatar_url', $author, array( 'size' => '48' ) );
		foreach ( array( 'display_name', 'description', 'first_name', 'nickname', 'user_url' ) as $key ) {
			$call( 'get_the_author_meta', $key, $author );
		}
	}
}
return $site;
