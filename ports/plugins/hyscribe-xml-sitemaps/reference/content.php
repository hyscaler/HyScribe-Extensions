<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Content over the default install: authors, categories and tags, posts and
// pages of every status with fixed dates, approved comments, a post type
// with an archive (the must-use plugin registers it) and pretty permalinks.

define( 'WP_ADMIN', true );
$_SERVER['HTTP_HOST']   = '127.0.0.1:' . ( getenv( 'HYSCRIBE_PHP_PORT' ) ?: '8081' );
$_SERVER['REQUEST_URI'] = '/wp-admin/';
require '/var/www/html/wp-load.php';

global $wpdb, $wp_rewrite;
wp_set_current_user( 1 );

$mkuser = function ( $login, $role ) {
	return wp_insert_user( array( 'user_login' => $login, 'user_pass' => 'x', 'user_email' => "$login@example.org", 'role' => $role ) );
};
$writer = $mkuser( 'writer', 'author' );
$mkuser( 'lurker', 'subscriber' );

$mkterm = function ( $name, $args = array(), $tax = 'category' ) {
	$made = wp_insert_term( $name, $tax, $args );
	return $made['term_id'];
};
$news    = $mkterm( 'News' );
$sub     = $mkterm( 'Sub', array( 'parent' => $news ) );
$unicode = $mkterm( 'Ünïcode & Co' );
$mkterm( 'Empty' );
$alpha   = $mkterm( 'alpha', array(), 'post_tag' );
$beta    = $mkterm( 'beta', array(), 'post_tag' );
$mkterm( 'unused', array(), 'post_tag' );

$mk = function ( $title, $type, $status, $day, $args = array() ) use ( $wpdb ) {
	$date = gmdate( 'Y-m-d H:i:s', 1700000000 + 86400 * $day );
	$id   = wp_insert_post(
		array_merge(
			array(
				'post_title'    => $title,
				'post_content'  => 'Body',
				'post_type'     => $type,
				'post_status'   => $status,
				'post_date'     => $date,
				'post_date_gmt' => $date,
			),
			$args
		)
	);
	$wpdb->update(
		$wpdb->posts,
		array(
			'post_modified'     => gmdate( 'Y-m-d H:i:s', 1700000000 + 86400 * $day + 3600 ),
			'post_modified_gmt' => gmdate( 'Y-m-d H:i:s', 1700000000 + 86400 * $day + 3600 ),
		),
		array( 'ID' => $id )
	);
	clean_post_cache( $id );
	return $id;
};
$first  = $mk( 'First story', 'post', 'publish', 0, array( 'post_category' => array( $news ), 'tags_input' => array( 'alpha' ) ) );
$second = $mk( 'Second story', 'post', 'publish', 40, array( 'post_author' => $writer, 'post_category' => array( $sub, $unicode ), 'tags_input' => array( 'alpha', 'beta' ) ) );
$mk( 'Third story', 'post', 'publish', 80, array( 'post_author' => $writer ) );
$mk( 'Draft story', 'post', 'draft', 90 );
$mk( 'Private story', 'post', 'private', 91 );
$mk( 'Locked story', 'post', 'publish', 92, array( 'post_password' => 'secret' ) );
$mk( 'Future story', 'post', 'future', 9000 );
$about = $mk( 'About us', 'page', 'publish', 10 );
$mk( 'Team', 'page', 'publish', 20, array( 'post_parent' => $about ) );
$mk( 'Hidden page', 'page', 'draft', 30 );
$mk( 'Ünïcode & page', 'page', 'publish', 50 );
$mk( 'Book one', 'book', 'publish', 60 );
$mk( 'Book two', 'book', 'publish', 70 );
foreach ( array( $first, $second ) as $n => $id ) {
	wp_insert_comment( array( 'comment_post_ID' => $id, 'comment_content' => 'Nice', 'comment_approved' => 1, 'comment_author' => "c$n" ) );
}
wp_insert_comment( array( 'comment_post_ID' => $second, 'comment_content' => 'Again', 'comment_approved' => 1, 'comment_author' => 'c2' ) );
wp_insert_comment( array( 'comment_post_ID' => $first, 'comment_content' => 'Held', 'comment_approved' => 0, 'comment_author' => 'c3' ) );

update_option( 'permalink_structure', '/%postname%/' );
$wp_rewrite->set_permalink_structure( '/%postname%/' );
