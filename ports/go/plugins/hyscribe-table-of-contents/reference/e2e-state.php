<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The site states of e2e.py, written through PHP WordPress in the oracle:
//   php e2e-state.php setup        the test posts (IDs 9101 to 9109);
//                                  prints the pages to view
//   php e2e-state.php <state>      the plugin's settings of that state
//   php e2e-state.php teardown     the posts and settings deleted
// Run from WordPress's folder.

require './wp-load.php';

$classic = "<p>Intro one.</p>\n<p>Intro two.</p>\n<h2>First Heading</h2>\n<p>Text.</p>\n<h3>A Sub &amp; Heading</h3>\n<p>More.</p>\n"
	. "<h2>Second “Quoted” Heading</h2>\n<p>Body.</p>\n<h4>Deep \u{2014} dash</h4>\n<p>Deep.</p>\n<h2>Third: Heading?</h2>\n<p>End.</p>";
$blocks  = "<!-- wp:paragraph -->\n<p>Lead.</p>\n<!-- /wp:paragraph -->\n\n<!-- wp:heading -->\n<h2 class=\"wp-block-heading\">Block One</h2>\n<!-- /wp:heading -->\n\n"
	. "<!-- wp:image -->\n<figure class=\"wp-block-image\"><img src=\"/a.png\" alt=\"\"/></figure>\n<!-- /wp:image -->\n\n"
	. "<!-- wp:heading {\"level\":3} -->\n<h3 class=\"wp-block-heading\">Block Two</h3>\n<!-- /wp:heading -->\n\n"
	. "<!-- wp:heading -->\n<h2 class=\"wp-block-heading\">Block Three</h2>\n<!-- /wp:heading -->\n\n<!-- wp:paragraph -->\n<p>Tail.</p>\n<!-- /wp:paragraph -->";
$posts   = [
	9101 => [ 'post' => $classic ],
	9102 => [ 'post' => $blocks ],
	9103 => [ 'page' => $classic ],
	9104 => [ 'post' => "<h2>Page One A</h2>\n<p>x</p>\n<h2>Page One B</h2>\n<p>y</p>\n<!--nextpage-->\n<h2>Page Two A</h2>\n<p>z</p>\n<h3>Page Two B</h3>" ],
	9105 => [ 'post' => "<p>Before.</p>\n[ez-toc header_label=\"Custom\" display_counter=\"no\"]\n" . $classic ],
	9106 => [ 'post' => "<h2>Only One</h2>\n<p>x</p>" ],
	9107 => [ 'post' => $classic . "\n[no-ez-toc]" ],
	9108 => [ 'post' => "[ez-toc-widget-sticky]\n" . $classic ],
	9109 => [ 'post' => $classic ],
];
// A password protected post: its headings stay out of the page.
$passwords = [ 9109 => 'secret' ];
$states  = [
	'defaults' => [],
	'insert'   => [ 'position' => 'afterpara', 'counter' => 'roman', 'heading-text-direction' => 'rtl', 'lowercase' => true, 'hyphenate' => true ],
	'css'      => [ 'toc_loading' => 'css', 'visibility_hide_by_default' => true, 'theme' => 'custom', 'width' => 'custom', 'width_custom' => 410, 'wrapping' => 'right' ],
	'sticky'   => [ 'sticky-toggle' => true, 'schema_sitenav_checkbox' => true, 'position' => 'bottom' ],
	'header'   => [ 'load_js_in' => 'header', 'smooth_scroll' => false, 'visibility_on_header_text' => true, 'heading_text' => 'On %PAGE_TITLE%' ],
	'flat'     => [ 'show_hierarchy' => false, 'counter' => 'none', 'exclude_css' => true, 'start' => 1, 'heading_levels' => [ '2' ] ],
];

global $wpdb;
$action = $argv[1];
if ( 'setup' === $action ) {
	wp_set_current_user( 1 );
	kses_remove_filters();
	$pages = [ '/' ];
	foreach ( $posts as $id => $post ) {
		$type = key( $post );
		wp_insert_post( wp_slash( [ 'import_id' => $id, 'post_type' => $type, 'post_status' => 'publish', 'post_title' => "Contents $id", 'post_content' => current( $post ), 'post_author' => 1, 'post_password' => $passwords[ $id ] ?? '' ] ) );
		$pages[] = wp_make_link_relative( get_permalink( $id ) );
	}
	$pages[] = wp_make_link_relative( add_query_arg( 'page', 2, get_permalink( 9104 ) ) );
	echo wp_json_encode( [ 'pages' => $pages, 'states' => array_keys( $states ) ] );
} elseif ( 'teardown' === $action ) {
	foreach ( array_keys( $posts ) as $id ) {
		wp_delete_post( $id, true );
	}
	delete_option( 'ez-toc-settings' );
	delete_option( 'ez-toc-post-meta-content' );
	delete_option( 'ez_toc_do_activation_redirect' );
	update_option( 'active_plugins', array_values( array_diff( get_option( 'active_plugins' ), [ 'easy-table-of-contents/easy-table-of-contents.php' ] ) ) );
} else {
	$defaults = new ReflectionMethod( 'ezTOC_Option', 'getDefaults' );
	$defaults->setAccessible( true );
	update_option( 'ez-toc-settings', array_merge( $defaults->invoke( null ), $states[ $action ] ) );
}
