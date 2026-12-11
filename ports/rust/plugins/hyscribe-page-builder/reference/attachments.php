<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What WordPress answers for the attachments pages.php makes (and an id
// with no post), one JSON line each, for the test host's stubs:
// wp_get_attachment_url(), wp_get_attachment_image_src() of each size,
// the post fields Elementor reads and the image's alt text.

$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/';
require '/var/www/html/wp-load.php';

foreach ( array( 900, 901, 902, 903, 999 ) as $id ) {
	$sources = array();
	foreach ( array( 'thumbnail', 'medium', 'medium_large', 'large', 'full', 'nonesuch' ) as $size ) {
		$source            = wp_get_attachment_image_src( $id, $size );
		$sources[ $size ] = $source ? $source[0] : false;
	}
	$post   = get_post( $id );
	$fields = array();
	foreach ( array( 'post_title', 'post_excerpt', 'post_content', 'post_type', 'post_mime_type' ) as $field ) {
		$fields[ $field ] = $post ? $post->$field : null;
	}
	echo wp_json_encode(
		array(
			'id'     => $id,
			'url'    => wp_get_attachment_url( $id ),
			'src'    => $sources,
			'fields' => $fields,
			'alt'    => get_post_meta( $id, '_wp_attachment_image_alt', true ),
		)
	), "\n";
}
