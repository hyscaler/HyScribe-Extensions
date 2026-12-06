<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Yoast SEO's watchers on saves, after activation: a post's primary
// category saved, cleared, saved again and deleted (`primary`, the rows of
// yoast_primary_term); under `/%postname%/`, a post linking to another,
// then deleted (`links`, the links and the target's incoming link count); an author's only post
// unpublished, and another author's only post deleted (`author`, the
// author's has_public_posts and the cleanup's event in minutes from now).
// Posts and users are named, not numbered.

$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/';
require '/var/www/html/wp-load.php';

global $wpdb;
wp_set_current_user( 1 );
$line = function ( array $fields ) {
	echo implode( "\t", array_map( fn( $f ) => null === $f ? '\N' : addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
};
$t       = fn( $name ) => $wpdb->prefix . 'yoast_' . $name;
$row_of  = fn( $id ) => $wpdb->get_row( $wpdb->prepare( "SELECT id, link_count, incoming_link_count, has_public_posts FROM {$t( 'indexable' )} WHERE object_type = 'post' AND object_id = %d", $id ), ARRAY_A );
$make    = fn( $args ) => wp_insert_post( array_merge( array( 'post_status' => 'publish', 'post_title' => 'A post', 'post_content' => 'Text.' ), $args ) );
$primary = function ( $step ) use ( $wpdb, $t, $line ) {
	$rows = $wpdb->get_results( "SELECT term_id, taxonomy, blog_id, created_at IS NOT NULL, updated_at IS NOT NULL FROM {$t( 'primary_term' )} ORDER BY id", ARRAY_N );
	$line( array( 'primary', $step, count( $rows ) ) );
	foreach ( $rows as $row ) {
		$line( array_merge( array( 'primary-row', $step ), $row ) );
	}
};

$cat = wp_insert_term( 'Second', 'category' )['term_id'];
$line( array( 'term', 'second', $cat ) );
$p = $make( array( 'post_category' => array( 1, $cat ), 'meta_input' => array( '_yoast_wpseo_primary_category' => $cat ) ) );
$primary( 'saved' );
wp_update_post( array( 'ID' => $p, 'meta_input' => array( '_yoast_wpseo_primary_category' => '' ) ) );
$primary( 'cleared' );
wp_update_post( array( 'ID' => $p, 'meta_input' => array( '_yoast_wpseo_primary_category' => '1' ) ) );
$primary( 'again' );
wp_delete_post( $p, true );
$primary( 'deleted' );

// Under plain permalinks every post's path is `/`, and Yoast drops a link to its own path.
$GLOBALS['wp_rewrite']->set_permalink_structure( '/%postname%/' );
flush_rewrite_rules();
$b = $make( array( 'post_title' => 'Target' ) );
$a = $make( array( 'post_content' => '<a href="' . get_permalink( $b ) . '">Target</a>' ) );
$links = function ( $step ) use ( $wpdb, $t, $line, $row_of, $a, $b ) {
	$target = $row_of( $b );
	$n      = $wpdb->get_var( "SELECT COUNT(*) FROM {$t( 'seo_links' )} WHERE type = 'internal'" );
	$line( array( 'links', $step, $n, $target['incoming_link_count'], $target['link_count'] ) );
};
$links( 'linked' );
$detail = $wpdb->get_row( "SELECT url, target_post_id IS NOT NULL, target_indexable_id IS NOT NULL FROM {$t( 'seo_links' )}", ARRAY_N );
$line( array_merge( array( 'link-row', get_permalink( $b ), $wpdb->get_var( $wpdb->prepare( "SELECT permalink FROM {$t( 'indexable' )} WHERE object_type = 'post' AND object_id = %d", $b ) ) ), $detail ) );
wp_delete_post( $a, true );
$links( 'deleted' );
$GLOBALS['wp_rewrite']->set_permalink_structure( '' );

$cron = function () {
	$found = array();
	foreach ( _get_cron_array() as $timestamp => $hooks ) {
		if ( isset( $hooks['wpseo_start_cleanup_indexables'] ) ) {
			$found[] = (int) round( ( $timestamp - time() ) / 60 );
		}
	}
	return implode( ',', $found );
};
$author = function ( $name, $step, $user ) use ( $wpdb, $t, $line, $cron ) {
	$public = $wpdb->get_var( $wpdb->prepare( "SELECT has_public_posts FROM {$t( 'indexable' )} WHERE object_type = 'user' AND object_id = %d", $user ) );
	$line( array( 'author', $name, $step, $public, $cron() ) );
};
$first  = wp_insert_user( array( 'user_login' => 'first', 'user_pass' => wp_generate_password(), 'role' => 'author' ) );
$second = wp_insert_user( array( 'user_login' => 'second', 'user_pass' => wp_generate_password(), 'role' => 'author' ) );
$q      = $make( array( 'post_author' => $second ) );
$author( 'second', 'published', $second );
wp_delete_post( $q, true );
$author( 'second', 'deleted', $second );
$r = $make( array( 'post_author' => $first ) );
$author( 'first', 'published', $first );
wp_update_post( array( 'ID' => $r, 'post_status' => 'draft' ) );
$author( 'first', 'unpublished', $first );
