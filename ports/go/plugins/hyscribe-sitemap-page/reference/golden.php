<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records WP Sitemap Page 1.9.6 over WordPress:
//   php golden.php <wp-path> <plugin-dir> <mode>
// Modes: activate, defaults, shortcode, link.

error_reporting( E_ERROR );
ini_set( 'display_errors', '0' );

$wp_path    = rtrim( $argv[1], '/' );
$plugin_dir = rtrim( $argv[2], '/' );
$mode       = $argv[3];

$_SERVER['HTTP_HOST']      = 'wordpress.test';
$_SERVER['REQUEST_URI']    = '/wp-admin/options-general.php?page=wp_sitemap_page';
$_SERVER['REQUEST_METHOD'] = 'GET';
$_SERVER['SERVER_NAME']    = 'wordpress.test';
$_SERVER['SERVER_PORT']    = '443';
define( 'WP_USE_THEMES', false );
require $wp_path . '/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

// Load the plugin.
require_once $plugin_dir . '/wp-sitemap-page.php';

const FLAGS = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;

function out( $case, $kind, $data ) {
	echo $case, "\t", $kind, "\t", json_encode( $data, FLAGS ), "\n";
}

// === activate: what activation stores ===
if ( 'activate' === $mode ) {
	// Clean state.
	$opts = array(
		'wsp_posts_by_category', 'wsp_exclude_pages', 'wsp_exclude_cpt_page',
		'wsp_exclude_cpt_post', 'wsp_exclude_cpt_archive', 'wsp_exclude_cpt_author',
		'wsp_add_nofollow', 'wsp_is_display_copyright',
		'wsp_is_display_post_multiple_time', 'wsp_is_exclude_password_protected',
		'wsp_version_key',
	);
	foreach ( $opts as $opt ) {
		delete_option( $opt );
	}

	// Run activation.
	wsp_install();

	// Record what was stored.
	foreach ( $opts as $opt ) {
		$val = get_option( $opt );
		out( 'activate', $opt, $val );
	}

	// Clean up.
	foreach ( $opts as $opt ) {
		delete_option( $opt );
	}
	exit;
}

// === defaults: record the default option values ===
if ( 'defaults' === $mode ) {
	$opts = array(
		'wsp_posts_by_category', 'wsp_exclude_pages', 'wsp_exclude_cpt_page',
		'wsp_exclude_cpt_post', 'wsp_exclude_cpt_archive', 'wsp_exclude_cpt_author',
		'wsp_add_nofollow', 'wsp_is_display_copyright',
		'wsp_is_display_post_multiple_time', 'wsp_is_exclude_password_protected',
	);
	foreach ( $opts as $opt ) {
		$val = get_option( $opt );
		out( 'defaults', $opt, $val );
		out( 'defaults', $opt . '_type', gettype( $val ) );
	}
	exit;
}

// === shortcode: test the [wp_sitemap_page] shortcode output ===
if ( 'shortcode' === $mode ) {
	wp_set_current_user( 1 );

	// Activate defaults.
	wsp_install();

	// Default shortcode (all content types).
	$output = do_shortcode( '[wp_sitemap_page]' );
	out( 'default', 'has_container', (int) strpos( $output, 'wsp-container' ) !== false );
	out( 'default', 'length', strlen( $output ) );

	// Pages only.
	$output = do_shortcode( '[wp_sitemap_page only="page"]' );
	out( 'page_only', 'has_pages', (int)( strpos( $output, '<li' ) !== false ) );
	out( 'page_only', 'length', strlen( $output ) );

	// Posts only.
	$output = do_shortcode( '[wp_sitemap_page only="post"]' );
	out( 'post_only', 'has_posts', (int)( strpos( $output, 'wsp-posts-list' ) !== false || strpos( $output, '<li' ) !== false ) );
	out( 'post_only', 'length', strlen( $output ) );

	// Categories only.
	$output = do_shortcode( '[wp_sitemap_page only="category"]' );
	out( 'category_only', 'length', strlen( $output ) );

	// Tags only.
	$output = do_shortcode( '[wp_sitemap_page only="tag"]' );
	out( 'tag_only', 'length', strlen( $output ) );

	// Archives only.
	$output = do_shortcode( '[wp_sitemap_page only="archive"]' );
	out( 'archive_only', 'length', strlen( $output ) );

	// Authors only.
	$output = do_shortcode( '[wp_sitemap_page only="author"]' );
	out( 'author_only', 'length', strlen( $output ) );

	// With nofollow.
	update_option( 'wsp_add_nofollow', '1' );
	$output = do_shortcode( '[wp_sitemap_page only="page"]' );
	out( 'nofollow', 'has_nofollow', (int)( strpos( $output, 'nofollow' ) !== false ) );

	// Clean up.
	wsp_uninstall();
	exit;
}

// === link: the plugin_row_meta filter ===
if ( 'link' === $mode ) {
	$input = array(
		'<a href="https://wordpress.org/plugins/wp-sitemap-page/">Visit plugin site</a>',
	);
	out( 'link', 'input', $input );

	$result = apply_filters(
		'plugin_row_meta',
		$input,
		'wp-sitemap-page/wp-sitemap-page.php',
		array( 'slug' => 'wp-sitemap-page' ),
		''
	);
	out( 'link', 'output', $result );
	out( 'link', 'output_count', count( $result ) );
	exit;
}

echo "Unknown mode: $mode\n";
exit( 1 );
