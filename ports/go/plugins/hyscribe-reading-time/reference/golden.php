<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records Reading Time WP 2.0.18 over WordPress:
//   php golden.php <wp-path> <plugin-dir> <mode>
// Modes: defaults, link, reading_time, shortcode, settings_page.

error_reporting( E_ERROR );
ini_set( 'display_errors', '0' );

$wp_path    = rtrim( $argv[1], '/' );
$plugin_dir = rtrim( $argv[2], '/' );
$mode       = $argv[3];

$_SERVER['HTTP_HOST']      = 'wordpress.test';
$_SERVER['REQUEST_URI']    = '/wp-admin/options-general.php?page=rt-reading-time-settings';
$_SERVER['REQUEST_METHOD'] = 'GET';
$_SERVER['SERVER_NAME']    = 'wordpress.test';
$_SERVER['SERVER_PORT']    = '443';
define( 'WP_USE_THEMES', false );
require $wp_path . '/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

// Load the plugin.
require_once $plugin_dir . '/rt-reading-time.php';
rtwp_init();

const FLAGS = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;

function out( $case, $kind, $data ) {
	echo $case, "\t", $kind, "\t", json_encode( $data, FLAGS ), "\n";
}

// === defaults: the default option values ===
if ( 'defaults' === $mode ) {
	$stored = get_option( 'rt_reading_time_options' );
	out( 'defaults', 'stored', $stored );
	out( 'defaults', 'stored_type', gettype( $stored ) );
	exit;
}

// === link: the settings link filter ===
if ( 'link' === $mode ) {
	$input = array(
		'deactivate' => '<a href="plugins.php?action=deactivate&amp;plugin=reading-time-wp%2Frt-reading-time.php">Deactivate</a>',
	);
	out( 'link', 'input', $input );

	$result = apply_filters( 'plugin_action_links_reading-time-wp/rt-reading-time.php', $input );
	out( 'link', 'output', $result );
	out( 'link', 'output_keys', array_keys( $result ) );
	exit;
}

// === reading_time: test reading time calculation via posts ===
if ( 'reading_time' === $mode ) {
	wp_set_current_user( 1 );
	$rtwp = new Reading_Time_WP();

	$test_contents = array(
		'empty'       => '',
		'short'       => 'Hello world.',
		'one_minute'  => str_repeat( 'word ', 300 ),
		'two_minutes' => str_repeat( 'word ', 600 ),
		'with_html'   => '<p>Hello <strong>world</strong></p><div>Content here</div>',
		'with_images' => 'Text before <img src="a.jpg"> middle <img src="b.jpg"> <img src="c.jpg"> after.',
		'with_shortcodes' => 'Before [gallery ids="1,2,3"] middle [caption]text[/caption] after.',
		'mixed'       => '<p>Hello world</p> [gallery] <img src="a.jpg"> ' . str_repeat( 'word ', 100 ),
	);

	add_filter( 'wp_insert_post_empty_content', '__return_false' );

	foreach ( $test_contents as $name => $content ) {
		$post_id = wp_insert_post( array(
			'post_title'   => "test_$name",
			'post_content' => $content,
			'post_status'  => 'publish',
			'post_type'    => 'post',
		) );

		// Default: 300 wpm, exclude_images off, include_shortcodes off.
		update_option( 'rt_reading_time_options', array(
			'wpm' => 300,
			'exclude_images' => false,
			'include_shortcodes' => false,
		) );
		$time_default = $rtwp->rt_calculate_reading_time( $post_id, get_option( 'rt_reading_time_options' ) );
		out( $name, 'default', $time_default );

		// With images excluded.
		update_option( 'rt_reading_time_options', array(
			'wpm' => 300,
			'exclude_images' => true,
			'include_shortcodes' => false,
		) );
		$time_no_images = $rtwp->rt_calculate_reading_time( $post_id, get_option( 'rt_reading_time_options' ) );
		out( $name, 'no_images', $time_no_images );

		// With shortcodes included (not stripped).
		update_option( 'rt_reading_time_options', array(
			'wpm' => 300,
			'exclude_images' => false,
			'include_shortcodes' => true,
		) );
		$time_with_sc = $rtwp->rt_calculate_reading_time( $post_id, get_option( 'rt_reading_time_options' ) );
		out( $name, 'with_shortcodes', $time_with_sc );

		wp_delete_post( $post_id, true );
	}

	remove_filter( 'wp_insert_post_empty_content', '__return_false' );
	delete_option( 'rt_reading_time_options' );
	exit;
}

// === shortcode: test the [rt_reading_time] shortcode output ===
if ( 'shortcode' === $mode ) {
	wp_set_current_user( 1 );

	// Store default options so the shortcode works.
	update_option( 'rt_reading_time_options', array(
		'label'             => 'Reading Time: ',
		'postfix'           => 'minutes',
		'postfix_singular'  => 'minute',
		'wpm'               => 300,
		'before_content'    => true,
		'before_excerpt'    => true,
		'exclude_images'    => false,
		'include_shortcodes' => false,
	) );

	$post_id = wp_insert_post( array(
		'post_title'   => 'Test Post',
		'post_content' => str_repeat( 'word ', 600 ),
		'post_status'  => 'publish',
		'post_type'    => 'post',
	) );

	global $post;
	$post = get_post( $post_id );
	setup_postdata( $post );

	$output = do_shortcode( '[rt_reading_time]' );
	out( 'default', 'output', $output );

	$output = do_shortcode( '[rt_reading_time label="Time: " postfix="mins" postfix_singular="min"]' );
	out( 'custom', 'output', $output );

	$output = do_shortcode( '[rt_reading_time post_id="' . $post_id . '"]' );
	out( 'post_id', 'output', $output );

	// Generate output directly.
	$rtwp = new Reading_Time_WP();
	$html = $rtwp->rt_generate_reading_time_output( 'Label: ', '5', 'mins', '' );
	out( 'generate', 'output', $html );

	$html_block = $rtwp->rt_generate_reading_time_output( 'Label: ', '5', 'mins', 'block' );
	out( 'generate_block', 'output', $html_block );

	wp_delete_post( $post_id, true );
	delete_option( 'rt_reading_time_options' );
	exit;
}

// === settings_page: record the settings page option format ===
if ( 'settings_page' === $mode ) {
	wp_set_current_user( 1 );

	update_option( 'rt_reading_time_options', array(
		'label'             => 'Read Time: ',
		'postfix'           => 'mins',
		'postfix_singular'  => 'min',
		'wpm'               => 250,
		'before_content'    => true,
		'before_excerpt'    => false,
		'exclude_images'    => true,
		'include_shortcodes' => false,
	) );

	$options = get_option( 'rt_reading_time_options' );
	out( 'page', 'stored_options', $options );
	out( 'page', 'options_type', gettype( $options ) );

	delete_option( 'rt_reading_time_options' );
	exit;
}

echo "Unknown mode: $mode\n";
exit( 1 );
