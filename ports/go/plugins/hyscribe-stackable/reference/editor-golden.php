<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// One row of tests/golden/editor.tsv.gz: Stackable's scripts and styles on
// the post editor's page as the given user, with the options of a case of
// editor-golden.sh, after enqueue_block_editor_assets and then after
// enqueue_block_assets, which WordPress fires on the same page: each
// handle's source (under the plugin's URL), dependencies, version, footer
// group, inline code, localized data and text domain, and the queues in
// order; of core's handles the stackable object localized on wp-blocks and
// the code editor's settings. Then what the port reads of the site and the
// user, and the answers of the plugin's REST routes the editor reads,
// stackable/v3/settings and stackable/v3/get_theme_fonts. Run in the
// oracle with HyScribe's DISALLOW_UNFILTERED_HTML:
//   php /dev/stdin <case> <user ID> <post type> <options JSON> < reference/editor-golden.php

[ , $case, $user, $type, $options ] = $argv;
define( 'DISALLOW_UNFILTERED_HTML', true );
// Filters set before WordPress loads, so that a theme the case names is
// the one that loads.
foreach ( json_decode( $options, true ) as $name => $value ) {
	$GLOBALS['wp_filter'][ "pre_option_$name" ][10][] = array(
		'function'      => fn() => $value,
		'accepted_args' => 1,
	);
}
define( 'WP_ADMIN', true );
require 'wp-load.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-screen.php';
require_once ABSPATH . 'wp-admin/includes/screen.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

// Stackable's options the site stores, under the case's.
$stored = array();
foreach ( $wpdb->get_results( "SELECT option_name, option_value FROM $wpdb->options WHERE option_name LIKE 'stackable\\_%' ORDER BY option_name" ) as $row ) {
	$stored[ $row->option_name ] = maybe_unserialize( $row->option_value );
}
// An editor for the editor's case, made in a transaction rolled back.
$wpdb->query( 'START TRANSACTION' );
if ( 'editor' === $user ) {
	$user = wp_insert_user( array( 'user_login' => 'stk-editor', 'user_pass' => 'x', 'role' => 'editor' ) );
}
wp_set_current_user( (int) $user );
// admin.php's admin_init, where Stackable registers its settings and their
// defaults, then the post editor's screen.
do_action( 'admin_init' );
$GLOBALS['current_screen'] = WP_Screen::get( $type );
$GLOBALS['current_screen']->is_block_editor( true );

$base = plugins_url( '/', WP_PLUGIN_DIR . '/stackable-ultimate-gutenberg-blocks/plugin.php' );
$own  = fn( $h ) => (bool) preg_match( '/^(ugb-|stk-|stackable)/', $h );
$code = array( 'code-editor', 'wp-codemirror', 'csslint', 'jshint', 'htmlhint', 'htmlhint-kses', 'jsonlint' );
$read = function () use ( $base, $own, $code ) {
	$assets = array();
	foreach ( array( 'script' => wp_scripts(), 'style' => wp_styles() ) as $kind => $deps ) {
		foreach ( $deps->registered as $handle => $d ) {
			if ( ! $own( $handle ) ) {
				continue;
			}
			$assets[] = array(
				'kind'   => $kind,
				'handle' => $handle,
				'src'    => is_string( $d->src ) ? str_replace( $base, '', $d->src ) : '',
				'deps'   => array_values( $d->deps ),
				'ver'    => is_scalar( $d->ver ) && false !== $d->ver ? (string) $d->ver : '',
				'group'  => (int) $deps->get_data( $handle, 'group' ),
				'before' => $deps->get_data( $handle, 'before' ) ?: array(),
				'after'  => $deps->get_data( $handle, 'after' ) ?: array(),
				'data'   => (string) $deps->get_data( $handle, 'data' ),
				'domain' => 'script' === $kind ? (string) $d->textdomain : '',
			);
		}
		$assets[] = array(
			'kind'  => $kind,
			'queue' => array_values( array_filter( $deps->queue, fn( $h ) => $own( $h ) || in_array( $h, $code, true ) ) ),
		);
	}
	$assets[] = array( 'kind' => 'script', 'handle' => 'wp-blocks', 'data' => (string) wp_scripts()->get_data( 'wp-blocks', 'data' ) );
	$assets[] = array( 'kind' => 'script', 'handle' => 'code-editor', 'after' => wp_scripts()->get_data( 'code-editor', 'after' ) ?: array() );
	return $assets;
};

do_action( 'enqueue_block_editor_assets' );
$editor = $read();
do_action( 'enqueue_block_assets' );
$blocks = $read();

$caps = array();
foreach ( array( 'edit_posts', 'install_plugins', 'activate_plugins', 'unfiltered_html' ) as $cap ) {
	$caps[ $cap ] = current_user_can( $cap );
}
global $content_width, $wp_version;
$site = array(
	'plugin_url'    => $base,
	'home_url'      => home_url(),
	'admin_url'     => admin_url(),
	'site_url'      => site_url(),
	'template'      => get_template(),
	'stylesheet'    => get_stylesheet(),
	'locale'        => get_locale(),
	'wp_version'    => $wp_version,
	'content_width' => $content_width,
	'caps'          => $caps,
	'stored'        => $stored,
);
$rest = array();
foreach ( array( '/stackable/v3/settings', '/stackable/v3/get_theme_fonts' ) as $route ) {
	$answer         = rest_do_request( new WP_REST_Request( 'GET', $route ) );
	$rest[ $route ] = array( $answer->get_status(), rest_get_server()->response_to_data( $answer, false ) );
}
$wpdb->query( 'ROLLBACK' );
echo $case, "\t", wp_json_encode( $options ), "\t", wp_json_encode( $site ), "\t", wp_json_encode( $editor ), "\t", wp_json_encode( $blocks ), "\t", wp_json_encode( $rest ), "\n";
