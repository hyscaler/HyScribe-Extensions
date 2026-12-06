<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Content for the heads over the default install, as an administrator adds
// it: an author, categories and tags, posts and pages with and without
// hand written excerpts and Rank Math's own meta, with fixed ids and dates.

define( 'WP_ADMIN', true );
$_SERVER['HTTP_HOST']   = '127.0.0.1:' . getenv( 'HYSCRIBE_PHP_PORT' );
$_SERVER['REQUEST_URI'] = '/wp-admin/';
require '/var/www/html/wp-load.php';
wp_set_current_user( 1 );

$writer = wp_insert_user( array( 'user_login' => 'writer', 'user_pass' => 'x', 'user_email' => 'writer@example.org', 'role' => 'author', 'display_name' => 'Wendy Writer', 'user_url' => 'http://writer.example/' ) );
$news   = wp_insert_term( 'News', 'category' )['term_id'];
$empty  = wp_insert_term( 'Empty', 'category' )['term_id'];
wp_insert_term( 'news', 'post_tag' );
wp_insert_term( 'red', 'post_tag' );

$n    = 0;
$make = function ( $id, $title, $args = array() ) use ( &$n ) {
	++$n;
	$date = sprintf( '2024-03-%02d 10:00:00', $n );
	$id   = wp_insert_post(
		array_merge(
			array( 'import_id' => $id, 'post_title' => $title, 'post_content' => '<!-- wp:paragraph --><p>' . $title . ' body text.</p><!-- /wp:paragraph -->', 'post_status' => 'publish', 'post_date' => $date, 'post_date_gmt' => $date ),
			$args
		)
	);
	$GLOBALS['wpdb']->update( $GLOBALS['wpdb']->posts, array( 'post_modified' => sprintf( '2024-04-%02d 12:00:00', $n ), 'post_modified_gmt' => sprintf( '2024-04-%02d 12:00:00', $n ) ), array( 'ID' => $id ) );
	clean_post_cache( $id );
	return $id;
};
$make( 101, 'Alpha story', array( 'post_author' => $writer, 'post_category' => array( $news ), 'tags_input' => array( 'red' ) ) );
$make( 102, 'With excerpt', array( 'post_excerpt' => 'A hand written excerpt.' ) );
$custom = $make( 103, 'Custom meta' );
update_post_meta( $custom, 'rank_math_title', '%title% custom %sep% %sitename%' );
update_post_meta( $custom, 'rank_math_description', 'A description of the page itself.' );
update_post_meta( $custom, 'rank_math_facebook_title', 'Shared on Facebook' );
update_post_meta( $custom, 'rank_math_facebook_description', 'Facebook says.' );
$robots = $make( 104, 'Robots meta' );
update_post_meta( $robots, 'rank_math_robots', array( 'noindex', 'nofollow' ) );
$canon = $make( 105, 'Canonical meta' );
update_post_meta( $canon, 'rank_math_canonical_url', 'http://elsewhere.example/x/' );
$make( 106, 'Secret', array( 'post_password' => 'pw' ) );
$make( 107, 'Two paragraphs', array( 'post_content' => "<!-- wp:paragraph -->\n<p>First of two.</p>\n<!-- /wp:paragraph -->\n\n<!-- wp:paragraph -->\n<p>Second of two.</p>\n<!-- /wp:paragraph -->" ) );
$make( 108, 'Quotes & marks', array( 'post_content' => '<!-- wp:paragraph --><p>It&#8217;s a "quoted" text.</p><!-- /wp:paragraph -->' ) );
$make( 109, 'About', array( 'post_type' => 'page', 'post_excerpt' => 'About us.' ) );
$make( 110, 'Long text', array( 'post_content' => '<p>' . str_repeat( 'Word and another word go on. ', 12 ) . '</p>' ) );
$make( 111, 'Unnamed tail', array( 'post_content' => '' ) );
