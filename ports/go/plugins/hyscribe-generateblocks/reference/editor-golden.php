<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// One row of tests/golden/editor.tsv.gz: the plugin's scripts and styles
// after enqueue_block_editor_assets as the given user, with the options of
// a state of states.json: each handle's source (under the plugin's URL),
// dependencies, version, footer group, inline code, localized data and
// text domain, and the queue in order. Then what the port's EditorSite
// reads of the site and the user. editor-golden.sh runs it for each case:
//   php /dev/stdin <case> <user ID> <options JSON> < reference/editor-golden.php

[ , $case, $user, $options ] = $argv;
// Filters set before WordPress loads, so that a theme the state names is
// the one that loads.
foreach ( json_decode( $options, true ) as $name => $value ) {
	$GLOBALS['wp_filter'][ "pre_option_$name" ][10][] = array(
		'function'      => fn() => $value,
		'accepted_args' => 1,
	);
}
// The post editor's screen, where WordPress enqueues the blocks' editor
// handles.
define( 'WP_ADMIN', true );
require 'wp-load.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-screen.php';
require_once ABSPATH . 'wp-admin/includes/screen.php';
$GLOBALS['current_screen'] = WP_Screen::get( 'post' );
$GLOBALS['current_screen']->is_block_editor( true );

wp_set_current_user( (int) $user );
do_action( 'enqueue_block_editor_assets' );

$base   = plugins_url( '/', WP_PLUGIN_DIR . '/generateblocks/plugin.php' );
$assets = array();
foreach ( array( 'script' => wp_scripts(), 'style' => wp_styles() ) as $kind => $deps ) {
	foreach ( $deps->registered as $handle => $d ) {
		if ( 0 !== strpos( $handle, 'generateblocks' ) ) {
			continue;
		}
		$assets[] = array(
			'kind'    => $kind,
			'handle'  => $handle,
			'src'     => is_string( $d->src ) ? str_replace( $base, '', $d->src ) : '',
			'deps'    => array_values( $d->deps ),
			'ver'     => is_scalar( $d->ver ) && false !== $d->ver ? (string) $d->ver : '',
			'group'   => (int) $deps->get_data( $handle, 'group' ),
			'before'  => $deps->get_data( $handle, 'before' ) ?: array(),
			'after'   => $deps->get_data( $handle, 'after' ) ?: array(),
			'data'    => (string) $deps->get_data( $handle, 'data' ),
			'domain'  => 'script' === $kind ? (string) $d->textdomain : '',
		);
	}
	$assets[] = array(
		'kind'  => $kind,
		'queue' => array_values( array_filter( $deps->queue, fn( $h ) => 0 === strpos( $h, 'generateblocks' ) ) ),
	);
}

$caps = array();
foreach ( array( 'manage_options', 'edit_posts', 'unfiltered_html' ) as $cap ) {
	$caps[ $cap ] = current_user_can( $cap );
}
$site = array(
	'plugin_url'  => $base,
	'content_url' => content_url(),
	'sizes'       => get_intermediate_image_sizes(),
	'date_format' => get_option( 'date_format' ),
	'v1'          => get_option( 'gb_use_v1_blocks', false ),
	'caps'        => $caps,
	'gp'          => defined( 'GENERATE_VERSION' ),
	// What other code answers on the core filters GenerateBlocks applies:
	// the oracle's must-use plugin and the theme.
	'filters'     => array(
		'excerpt_length' => apply_filters( 'excerpt_length', 55 ),
		'excerpt_more'   => apply_filters( 'excerpt_more', ' [&hellip;]' ),
	),
);
echo $case, "\t", wp_json_encode( $options ), "\t", wp_json_encode( $site ), "\t", wp_json_encode( $assets ), "\n";
