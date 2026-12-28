<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Puts the site in the state named by argv[1] (default puts it back), over
// the default install: the options and the post it changes are the only
// ones golden.sh's states touch. The attached states give the first post an
// image attachment, `attached-default` with the image sources of posts set
// to `default` as versions before 5.0.7 stored them.

require '/var/www/html/wp-load.php';

$state = $argv[1];
update_option( 'blogdescription', 'tagline' === $state ? 'A test tagline' : '' );
update_option( 'blogname', 'entities' === $state ? "Tom's Fish & Chips" : 'HyScribe Default Install' );
wp_update_post(
	array(
		'ID'           => 1,
		'post_excerpt' => 'excerpt' === $state ? 'Written by hand.' : '',
	)
);
if ( 'pretty' === $state ) {
	update_option( 'permalink_structure', '/%postname%/' );
	flush_rewrite_rules();
} else {
	update_option( 'permalink_structure', '' );
	delete_option( 'rewrite_rules' );
}
foreach ( get_children( array( 'post_parent' => 1, 'post_type' => 'attachment' ) ) as $child ) {
	wp_delete_post( $child->ID, true );
}
if ( 0 === strpos( $state, 'attached' ) ) {
	$id = wp_insert_attachment(
		array(
			'post_title'     => 'Pixel',
			'post_mime_type' => 'image/png',
			'post_status'    => 'inherit',
		),
		'pixel.png',
		1
	);
	wp_update_attachment_metadata( $id, array( 'width' => 1, 'height' => 1, 'file' => 'pixel.png' ) );
}
$source = 'attached-default' === $state ? 'default' : 'auto';
aioseo()->options->social->facebook->general->defaultImageSourcePosts = $source;
aioseo()->options->social->twitter->general->defaultImageSourcePosts  = $source;
aioseo()->options->save( true );
