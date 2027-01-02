<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records Simple Custom CSS 4.0.7 over WordPress, run inside the site's PHP:
//   php golden.php <wp-path> <plugin-dir> <mode>
// Modes: activate, clean, link.

error_reporting( E_ERROR );
ini_set( 'display_errors', '0' );

$wp_path    = rtrim( $argv[1], '/' );
$plugin_dir = rtrim( $argv[2], '/' );
$mode       = $argv[3];

$_SERVER['HTTP_HOST']      = 'wordpress.test';
$_SERVER['REQUEST_URI']    = '/wp-admin/themes.php?page=simple-custom-css';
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

$plugin_file = 'simple-custom-css/simple-custom-css.php';

// === activate: run the activation hook and record what it stores ===
if ( 'activate' === $mode ) {
	// Fresh activation (no option).
	delete_option( 'sccss_settings' );
	activate_plugin( $plugin_file );
	out( 'fresh', 'option', get_option( 'sccss_settings' ) );
	deactivate_plugins( $plugin_file, true );

	// Activation when the option already exists (should not overwrite).
	update_option( 'sccss_settings', array( 'sccss-content' => 'body { color: red; }' ) );
	activate_plugin( $plugin_file );
	out( 'kept', 'option', get_option( 'sccss_settings' ) );
	deactivate_plugins( $plugin_file, true );

	delete_option( 'sccss_settings' );
}

// === clean: sccss_the_css() on various CSS inputs ===
if ( 'clean' === $mode ) {
	require_once $plugin_dir . '/simple-custom-css.php';

	$cases = array(
		'plain'       => 'body { color: red; }',
		'selector'    => 'h1 > h2 { margin: 0; }',
		'entity'      => 'h1 &gt; h2 { margin: 0; }',
		'script'      => '<script>alert(1)</script>body{}',
		'style_close' => '</style><script>alert(1)</script>',
		'nested'      => '<<b>/style><script>alert(1)</script>',
		'entity_xss'  => '</style&gt;<script&gt;alert(1)</script&gt;',
		'empty'       => '',
		'multiline'   => "h1 {\n  color: red;\n}\n.test {\n  margin: 0;\n}",
		'quotes'      => 'h1 { content: "hello"; }',
		'backslash'   => 'h1 { content: "a\\b"; }',
		'media_query' => '@media (width < 600px) { nav > a { color: red; } }',
		'split_inject' => '</st</styleyle>alert(1)',
	);

	foreach ( $cases as $name => $css ) {
		update_option( 'sccss_settings', array( 'sccss-content' => $css ) );
		// Record what the original's own function returns, not reimplemented logic.
		ob_start();
		sccss_the_css();
		$output = ob_get_clean();
		// Extract the CSS from between the <style> tags if present.
		if ( preg_match( '/<style[^>]*>(.*?)<\/style>/s', $output, $m ) ) {
			$cleaned = $m[1];
		} else {
			$cleaned = $output;
		}
		out( $name, 'input', $css );
		out( $name, 'output', $cleaned );
	}

	delete_option( 'sccss_settings' );
}

// === link: plugin_action_links filter ===
if ( 'link' === $mode ) {
	define( 'SCCSS_FILE', $plugin_dir . '/simple-custom-css.php' );
	require_once $plugin_dir . '/includes/admin.php';

	// The host sends an associative array (object).
	$existing = array( 'deactivate' => '<a href="x">Deactivate</a>' );
	$result   = sccss_settings_link( $existing );
	out( 'object', 'links', $result );

	// Empty input.
	$result = sccss_settings_link( array() );
	out( 'empty', 'links', $result );
}
