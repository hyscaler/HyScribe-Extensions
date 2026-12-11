<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Content for the sitemaps over the default install, as an administrator
// adds it: authors, categories and tags, posts and pages of every status
// with images, noindex and canonical settings, a front page and a posts
// page, a post type with an archive, and pretty permalinks. Dates are
// fixed, one modification time to each post.

define( 'WP_ADMIN', true );
$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/wp-admin/';
require '/var/www/html/wp-load.php';

global $wpdb, $wp_rewrite;
wp_set_current_user( 1 );
$uploads = 'http://127.0.0.1:8081/wp-content/uploads';

$user = function ( $login, $role ) {
	return wp_insert_user( array( 'user_login' => $login, 'user_pass' => 'x', 'user_email' => "$login@example.org", 'role' => $role ) );
};
$writer = $user( 'writer', 'author' );
$lurker = $user( 'lurker', 'subscriber' );
$hidden = $user( 'hidden', 'author' );
update_user_meta( $hidden, 'wpseo_noindex_author', 'on' );

$term = function ( $name, $args = array(), $tax = 'category' ) {
	$made = wp_insert_term( $name, $tax, $args );
	return $made['term_id'];
};
$news    = $term( 'News' );
$sub     = $term( 'Sub', array( 'parent' => $news ) );
$unicode = $term( 'Ünïcode & Co' );
$term( 'Empty' );
$noidx   = $term( 'Hidden', array( 'description' => 'noindex' ) );
$canon   = $term( 'Canon' );
$image   = $term( 'Pictured' );
// Stored as an editor with unfiltered HTML would store it.
$wpdb->update( $wpdb->term_taxonomy, array( 'description' => '<img src="' . $uploads . '/2024/03/term.png"><img src="http://other.example/x.png"><img src="/wp-content/uploads/rel.png">' ), array( 'term_id' => $image ) );
clean_term_cache( $image, 'category' );
$red     = $term( 'red', array(), 'post_tag' );
$term( 'unused', array(), 'post_tag' );
$blue    = $term( 'blue', array(), 'post_tag' );
update_option(
	'wpseo_taxonomy_meta',
	array(
		'category' => array(
			$noidx => array( 'wpseo_noindex' => 'noindex' ),
			$canon => array( 'wpseo_canonical' => 'http://elsewhere.example/canon/' ),
		),
	)
);

$wp_rewrite->set_permalink_structure( '/%postname%/' );
register_post_type( 'book', array( 'public' => true, 'has_archive' => true ) );
flush_rewrite_rules( false );

$n    = 0;
$make = function ( $title, $args = array() ) use ( &$n ) {
	++$n;
	$date = sprintf( '2024-03-%02d 10:00:00', $n );
	$id   = wp_insert_post(
		array_merge(
			array( 'post_title' => $title, 'post_content' => 'Text.', 'post_status' => 'publish', 'post_date' => $date, 'post_date_gmt' => $date ),
			$args
		)
	);
	$GLOBALS['wpdb']->update(
		$GLOBALS['wpdb']->posts,
		array( 'post_modified' => sprintf( '2024-04-%02d 12:%02d:00', $n, $n ), 'post_modified_gmt' => sprintf( '2024-04-%02d 12:%02d:00', $n, $n ) ),
		array( 'ID' => $id )
	);
	clean_post_cache( $id );
	return $id;
};
$make( 'Alpha story', array( 'post_category' => array( $news ), 'tags_input' => array( 'red' ) ) );
$make( 'Beta & gamma', array( 'post_author' => $writer, 'post_category' => array( $news, $sub ), 'post_content' => '<img src="' . $uploads . '/2024/03/a.png" class="wp-image-999"><img src="http://other.example/b.png"><img src="/wp-content/uploads/c.png"><img src="' . $uploads . '/a b.png">' ) );
$make( 'Привет мир', array( 'post_category' => array( $unicode ), 'tags_input' => array( 'red', 'blue' ) ) );
$noindexed = $make( 'Noindexed', array( 'post_category' => array( $noidx ) ) );
update_post_meta( $noindexed, '_yoast_wpseo_meta-robots-noindex', '1' );
$other = $make( 'Elsewhere', array( 'post_category' => array( $canon ) ) );
update_post_meta( $other, '_yoast_wpseo_canonical', 'http://elsewhere.example/x/' );
$same = $make( 'Itself', array( 'post_author' => $writer, 'post_category' => array( $image ) ) );
update_post_meta( $same, '_yoast_wpseo_canonical', get_permalink( $same ) );
$make( 'Secret', array( 'post_password' => 'pw' ) );
$make( 'Draft', array( 'post_status' => 'draft' ) );
$make( 'Private', array( 'post_status' => 'private' ) );
$make( 'Hidden author post', array( 'post_author' => $hidden ) );
$attachment = wp_insert_post( array( 'post_title' => 'thumb', 'post_type' => 'attachment', 'post_status' => 'inherit', 'post_mime_type' => 'image/jpeg' ) );
update_post_meta( $attachment, '_wp_attached_file', '2024/03/thumb.jpg' );
$with = $make( 'Pictured post', array( 'post_content' => '[gallery]' ) );
set_post_thumbnail( $with, $attachment );
$make( 'Book one', array( 'post_type' => 'book' ) );
$make( 'Book two', array( 'post_type' => 'book' ) );
$about = $make( 'About', array( 'post_type' => 'page' ) );
$make( 'Team', array( 'post_type' => 'page', 'post_parent' => $about ) );
$home  = $make( 'Welcome', array( 'post_type' => 'page', 'post_content' => '<img src="' . $uploads . '/2024/03/front.png">' ) );
$blog  = $make( 'Blog', array( 'post_type' => 'page' ) );
$flag  = $make( 'Flagged page', array( 'post_type' => 'page' ) );
update_post_meta( $flag, '_yoast_wpseo_meta-robots-noindex', '1' );
$make( 'Draft page', array( 'post_type' => 'page', 'post_status' => 'draft' ) );
update_option( 'show_on_front', 'page' );
update_option( 'page_on_front', $home );
update_option( 'page_for_posts', $blog );
flush_rewrite_rules( false );
