<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records Advanced Excerpt 4.5 over WordPress, run inside the site's PHP:
//   php golden.php <wp-path> <plugin-dir> <mode>
// Modes: activate, excerpt, link.

error_reporting( E_ERROR );
ini_set( 'display_errors', '0' );

$wp_path    = rtrim( $argv[1], '/' );
$plugin_dir = rtrim( $argv[2], '/' );
$mode       = $argv[3];

$_SERVER['HTTP_HOST']      = 'wordpress.test';
$_SERVER['REQUEST_URI']    = '/wp-admin/options-general.php?page=advanced-excerpt';
$_SERVER['REQUEST_METHOD'] = 'GET';
$_SERVER['SERVER_NAME']    = 'wordpress.test';
$_SERVER['SERVER_PORT']    = '443';
define( 'WP_USE_THEMES', false );
require $wp_path . '/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

const FLAGS = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;

function out( $case, $kind, $data ) {
	echo $case, "\t", $kind, "\t", json_encode( $data, FLAGS ), "\n";
}

$plugin_file = 'advanced-excerpt/advanced-excerpt.php';

// === activate: run the activation and record defaults ===
if ( 'activate' === $mode ) {
	// Fresh install.
	delete_option( 'advanced_excerpt' );
	activate_plugin( $plugin_file, '', false, true );
	out( 'fresh', 'option', get_option( 'advanced_excerpt' ) );
	deactivate_plugins( $plugin_file, true );

	// Activation when option already exists.
	$existing = array(
		'length'      => 55,
		'length_type' => 'characters',
		'no_custom'   => 0,
		'ellipsis'    => '...',
	);
	update_option( 'advanced_excerpt', $existing );
	activate_plugin( $plugin_file, '', false, true );
	out( 'kept', 'option', get_option( 'advanced_excerpt' ) );
	deactivate_plugins( $plugin_file, true );

	delete_option( 'advanced_excerpt' );
}

// === excerpt: text_excerpt() and text_add_more() on various inputs ===
if ( 'excerpt' === $mode ) {
	require_once $plugin_dir . '/advanced-excerpt.php';
	$ae = new Advanced_Excerpt( $plugin_dir . '/advanced-excerpt.php' );

	$cases = array(
		array( 'plain',     'Hello world this is a test of the excerpt function with enough words to trim', 10, 'words', 'exact' ),
		array( 'chars',     'Hello world this is a test', 10, 'characters', 'exact' ),
		array( 'word',      'Hello world this is a test', 10, 'characters', 'word' ),
		array( 'sentence',  'Hello world. This is second. Third here.', 5, 'words', 'sentence' ),
		array( 'html',      '<p>Hello <b>world</b> this is <em>a</em> test of the excerpt</p>', 5, 'words', 'exact' ),
		array( 'short',     'Short text.', 100, 'words', 'exact' ),
		array( 'empty',     '', 10, 'words', 'exact' ),
	);

	foreach ( $cases as $c ) {
		$result = $ae->text_excerpt( $c[1], $c[2], $c[3], $c[4] );
		out( $c[0], 'text_excerpt', array( 'input' => $c[1], 'length' => $c[2], 'type' => $c[3], 'finish' => $c[4], 'output' => $result ) );
	}

	// text_add_more
	$more_cases = array(
		array( 'with_link',  '<p>Hello World</p>', '&hellip;', 'Read more', false, false ),
		array( 'no_link',    '<p>Hello World</p>', '&hellip;', false, false, false ),
		array( 'new_tab',    '<p>Hello World</p>', '&hellip;', 'Continue', true, false ),
		array( 'sr',         '<p>Hello World</p>', '&hellip;', 'Read more', false, true ),
		array( 'no_p',       'Hello World', '&hellip;', 'Read more', false, false ),
		array( 'custom_ell', '<p>Hello</p>', '...', 'More', false, false ),
	);

	// Create a test post for permalink and title context.
	wp_set_current_user( 1 );
	$post_id = wp_insert_post( array( 'post_title' => 'Test Post', 'post_content' => 'Content', 'post_status' => 'publish' ) );
	global $post;
	$post = get_post( $post_id );
	setup_postdata( $post );

	foreach ( $more_cases as $c ) {
		$result = $ae->text_add_more( $c[1], $c[2], $c[3], $c[4], $c[5] );
		out( $c[0], 'text_add_more', array( 'text' => $c[1], 'ellipsis' => $c[2], 'read_more' => $c[3], 'new_tab' => $c[4], 'sr' => $c[5], 'output' => $result ) );
	}

	wp_delete_post( $post_id, true );
}

// === link: plugin_action_links ===
if ( 'link' === $mode ) {
	require_once $plugin_dir . '/advanced-excerpt.php';
	$ae = new Advanced_Excerpt( $plugin_dir . '/advanced-excerpt.php' );

	$existing = array( 'deactivate' => '<a href="x">Deactivate</a>' );
	$result   = $ae->plugin_action_links( $existing );
	out( 'object', 'links', $result );

	$result = $ae->plugin_action_links( array() );
	out( 'empty', 'links', $result );
}
