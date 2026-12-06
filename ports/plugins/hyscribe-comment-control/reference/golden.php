<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Disable Comments 2.9.2 answers, as TSV, in the oracle with
// oracle.php active. `filters` (DC_STATE set): for each post, the answers of
// `comments_open` and `pings_open` over true and false and of
// `get_comments_number` over 0 and 3. `activate`: the options its first
// load stores. `uninstall`: the options left after its uninstall.php.
// It adds a post of each type (found again by title) and removes both
// options after `activate` and `uninstall`.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';

function dc_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

function dc_options() {
	foreach ( array( 'disable_comments_options', 'disable_comment_version' ) as $name ) {
		$value = get_option( $name, null );
		echo $name, "\t", null === $value ? 'absent' : dc_json( $value ), "\n";
	}
}

function dc_post( $type ) {
	$found = get_posts(
		array(
			'post_type'   => $type,
			'post_status' => 'any',
			'title'       => 'dc-golden-' . $type,
			'numberposts' => 1,
			'fields'      => 'ids',
		)
	);
	if ( $found ) {
		return $found[0];
	}
	return wp_insert_post(
		array(
			'post_type'   => $type,
			'post_title'  => 'dc-golden-' . $type,
			'post_status' => 'attachment' === $type ? 'inherit' : 'publish',
		)
	);
}

$mode = $argv[1] ?? '';
if ( 'activate' === $mode ) {
	dc_options();
	delete_option( 'disable_comments_options' );
	delete_option( 'disable_comment_version' );
} elseif ( 'uninstall' === $mode ) {
	define( 'WP_UNINSTALL_PLUGIN', 'disable-comments/disable-comments.php' );
	require WP_PLUGIN_DIR . '/disable-comments/uninstall.php';
	dc_options();
	delete_option( 'disable_comment_version' );
} elseif ( 'filters' === $mode ) {
	$posts = array(
		'post'       => 1,
		'page'       => 2,
		'attachment' => dc_post( 'attachment' ),
		'book'       => dc_post( 'book' ),
		'ten'        => dc_post( '10' ),
		'note'       => dc_post( 'note' ),
		'missing'    => 999999,
	);
	foreach ( $posts as $label => $id ) {
		foreach ( array( 'comments_open', 'pings_open' ) as $hook ) {
			foreach ( array( true, false ) as $input ) {
				echo $argv[2], "\t", $label, "\t", $hook, "\t", dc_json( $input ), "\t", dc_json( apply_filters( $hook, $input, $id ) ), "\n";
			}
		}
		foreach ( array( '0', '3' ) as $input ) {
			echo $argv[2], "\t", $label, "\tget_comments_number\t", $input, "\t", (int) apply_filters( 'get_comments_number', $input, $id ), "\n";
		}
	}
	delete_option( 'disable_comment_version' );
}
