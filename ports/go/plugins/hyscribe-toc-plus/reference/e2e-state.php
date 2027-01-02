<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The site states of e2e.py, written through PHP WordPress in the oracle:
//   php e2e-state.php setup     the test posts (IDs 9201 up), an editor
//                               and a category; prints the pages to view
//   php e2e-state.php <state>   the plugin's settings of that state
//   php e2e-state.php option    the stored settings as JSON
//   php e2e-state.php teardown  what setup added deleted
// Run from WordPress's folder.

require './wp-load.php';

$classic = "<p>Intro one.</p>\n<p>Intro two.</p>\n<h2>First Heading</h2>\n<p>Text.</p>\n<h3>A Sub &amp; Heading</h3>\n<p>More.</p>\n"
	. "<h2>Second “Quoted” Heading</h2>\n<p>Body.</p>\n<h4>Deep \u{2014} dash</h4>\n<p>Deep.</p>\n<h2>Third: Heading?</h2>\n<p>End.</p>";
$blocks  = "<!-- wp:paragraph -->\n<p>Lead.</p>\n<!-- /wp:paragraph -->\n\n<!-- wp:heading -->\n<h2 class=\"wp-block-heading\">Block One</h2>\n<!-- /wp:heading -->\n\n"
	. "<!-- wp:heading {\"level\":3} -->\n<h3 class=\"wp-block-heading\">Block Two</h3>\n<!-- /wp:heading -->\n\n"
	. "<!-- wp:heading -->\n<h2 class=\"wp-block-heading\">Block Three</h2>\n<!-- /wp:heading -->\n\n<!-- wp:paragraph -->\n<p>Tail.</p>\n<!-- /wp:paragraph -->";
$posts   = [
	9201 => [ 'post', 'Classic', $classic ],
	9202 => [ 'post', 'Blocks', $blocks ],
	9203 => [ 'page', 'A page', $classic ],
	9204 => [ 'post', 'Short', "<h2>Only One</h2>\n<p>x</p>" ],
	9205 => [ 'post', 'Shortcode', "<p>Before.</p>\n[toc label=\"Custom\" label_show=\"more\" heading_levels=\"2,3\" wrapping=\"right\"]\n" . $classic ],
	9206 => [ 'post', 'None', "[no_toc]\n" . $classic ],
	9207 => [ 'page', 'Sitemap', '[sitemap]' ],
	9208 => [ 'page', 'Lists', '[sitemap_pages heading="2"][sitemap_categories][sitemap_posts]' ],
	9209 => [ 'page', 'Child', '[sitemap_pages child_of="9207"][sitemap_posts separate="no" orderby="date" order="DESC"]' ],
];
$states = [
	'defaults' => null,
	'styled'   => [ 'position' => 6, 'theme' => 100, 'custom_links_colour' => '#123456', 'width' => 'User defined', 'width_custom' => 410.0,
		'numbering_style' => 'lower-roman', 'visibility_hide_by_default' => true, 'toggle_style' => 'brackets', 'smooth_scroll_offset' => 50,
		'heading_text' => 'On %PAGE_TITLE%', 'heading_alignment' => 'center' ],
	'plain'    => [ 'show_heirarchy' => false, 'ordered_list' => false, 'exclude_css' => true, 'start' => 1, 'heading_levels' => [ 2 ], 'position' => 2 ],
];

global $wpdb;
$action = $argv[1];
if ( 'setup' === $action ) {
	wp_set_current_user( 1 );
	kses_remove_filters();
	$pages = [ '/' ];
	$n     = 0;
	foreach ( $posts as $id => list( $type, $title, $content ) ) {
		wp_insert_post( wp_slash( [ 'import_id' => $id, 'post_type' => $type, 'post_status' => 'publish', 'post_title' => $title, 'post_content' => $content,
			'post_author' => 1, 'post_parent' => $id === 9208 ? 9207 : 0, 'post_date' => sprintf( '2026-02-%02d 10:00:00', ++$n ) ] ) );
	}
	foreach ( array_keys( $posts ) as $id ) {
		$pages[] = wp_make_link_relative( get_permalink( $id ) );
	}
	$pages[] = '/?rest_route=/wp/v2/posts/9201';
	wp_insert_user( [ 'user_login' => 'toc-editor', 'user_pass' => 'reference-only-password', 'user_email' => 'toc-editor@example.test', 'role' => 'editor' ] );
	echo wp_json_encode( [ 'pages' => $pages, 'states' => array_keys( $states ) ] );
} elseif ( 'option' === $action ) {
	echo wp_json_encode( get_option( 'toc-options' ) );
} elseif ( 'classic' === $action ) {
	// The widgets the theme is compared with, set after it is activated.
	// One widget in each sidebar the theme shows beside a post or a page.
	update_option( 'widget_toc-widget', [ 2 => [ 'title' => 'On this page' ], 3 => [ 'title' => '' ], '_multiwidget' => 1 ] );
	wp_set_sidebars_widgets( [ 'wp_inactive_widgets' => [], 'blog-sidebar' => [ 'toc-widget-2' ], 'sidebar' => [ 'toc-widget-3' ] ] );
} elseif ( 'teardown' === $action ) {
	require_once ABSPATH . 'wp-admin/includes/user.php';
	foreach ( array_keys( $posts ) as $id ) {
		wp_delete_post( $id, true );
	}
	$editor = get_user_by( 'login', 'toc-editor' );
	if ( $editor ) {
		wp_delete_user( $editor->ID );
	}
	delete_option( 'toc-options' );
	update_option( 'active_plugins', array_values( array_diff( get_option( 'active_plugins' ), [ 'table-of-contents-plus/toc.php' ] ) ) );
} elseif ( $states[ $action ] === null ) {
	delete_option( 'toc-options' );
} else {
	update_option( 'toc-options', $states[ $action ] );
}
