<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// Inserts the fixture pages of pages/ as the administrator, so Stackable's
// save_post writes their optimized CSS, and a post with an excerpt, two
// categories and a featured image for the Posts block, then the long page of
// long-page.py. Prints "<name> <id>" lines.

require '/var/www/html/wp-load.php';
wp_set_current_user( 1 );
$page = function ( $i, $name ) {
	$id = wp_insert_post(
		array(
			'post_title'   => 'Stackable ' . $name,
			'post_name'    => 'stk-' . $name,
			'post_status'  => 'publish',
			'post_type'    => 'page',
			'post_date'    => '2025-02-0' . ( $i + 1 ) . ' 10:00:00',
			'post_content' => wp_slash( file_get_contents( __DIR__ . '/stk-pages/' . $name . '.html' ) ),
		)
	);
	echo $name, ' ', $id, "\n";
};
foreach ( array( 'blocks', 'edges', 'core', 'plain' ) as $i => $name ) {
	$page( $i, $name );
}
$cat = wp_insert_term( 'News & "Views"', 'category' );
$post = wp_insert_post(
	array(
		'post_title'    => 'It\'s a "quoted" post',
		'post_status'   => 'publish',
		'post_date'     => '2025-03-01 08:30:00',
		'post_excerpt'  => 'A hand written excerpt -- with dashes...',
		'post_content'  => '<!-- wp:paragraph --><p>Body words.</p><!-- /wp:paragraph -->',
		'post_category' => array( 1, $cat['term_id'] ),
	)
);
wp_insert_post(
	array(
		'post_title'   => '',
		'post_status'  => 'publish',
		'post_date'    => '2025-01-15 12:00:00',
		'post_content' => '<!-- wp:paragraph --><p>' . str_repeat( 'Many words in a long post body that goes on. ', 12 ) . '</p><!-- /wp:paragraph -->',
	)
);
$image = wp_insert_attachment(
	array(
		'post_title'     => 'Picture',
		'post_mime_type' => 'image/jpeg',
		'post_status'    => 'inherit',
	),
	'2025/03/picture.jpg',
	$post
);
update_post_meta(
	$image,
	'_wp_attachment_metadata',
	array(
		'width'      => 800,
		'height'     => 600,
		'file'       => '2025/03/picture.jpg',
		'sizes'      => array( 'medium' => array( 'file' => 'picture-300x225.jpg', 'width' => 300, 'height' => 225, 'mime-type' => 'image/jpeg' ) ),
		'image_meta' => array(),
	)
);
set_post_thumbnail( $post, $image );
// The long page last, so that the other posts keep their IDs.
$page( 4, 'long' );
