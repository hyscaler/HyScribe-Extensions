<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records settings saves: for each posted body over each stored option, the
// option TocSettings::saveSettings() leaves, one JSON line each. Rolled back.

require './wp-load.php';

$full = [
	'fragment_prefix' => 'sec', 'position' => '2', 'start' => '2', 'show_heading_text' => '1', 'heading_text' => 'On this page',
	'heading_alignment' => 'right', 'auto_insert_post_types' => [ 'page' ], 'show_heirarchy' => '1', 'ordered_list' => '1',
	'numbering_style' => 'upper-roman', 'smooth_scroll' => '1', 'smooth_scroll_offset' => '50', 'visibility' => '1',
	'visibility_show' => 'open', 'visibility_hide' => 'close', 'toggle_style' => 'caret', 'visibility_hide_by_default' => '1',
	'width' => 'User defined', 'width_custom' => '300', 'width_custom_units' => '%', 'wrapping' => '1', 'font_size' => '110.5',
	'font_size_units' => 'px', 'theme' => '100', 'custom_background_colour' => '#abc', 'custom_border_colour' => '123456789',
	'custom_title_colour' => 'ff00', 'custom_links_colour' => 'zz', 'custom_links_hover_colour' => ' #0f0f0f ',
	'custom_links_visited_colour' => '12', 'lowercase' => '1', 'hyphenate' => '1', 'bullet_spacing' => '1', 'include_homepage' => '1',
	'exclude_css' => '1', 'heading_levels' => [ '2', '3' ], 'exclude' => 'Intro*|Summary', 'restrict_path' => '/docs/',
	'css_container_class' => 'my-toc', 'sitemap_show_page_listing' => '1', 'sitemap_show_category_listing' => '1',
	'sitemap_heading_type' => '4', 'sitemap_pages' => 'All pages', 'sitemap_categories' => 'Topics', 'show_toc_in_widget_only' => '1',
	'show_toc_in_widget_only_post_types' => [ 'post', 'page' ], 'rest_toc_output' => '1',
];
$invalid = [
	'fragment_prefix' => " <b>x</b>\n%41 y ", 'position' => 'top', 'start' => '-3', 'heading_text' => 'A \\"quoted\\" <script>x</script> title',
	'heading_alignment' => 'justify', 'auto_insert_post_types' => 'page', 'numbering_style' => 'emoji', 'smooth_scroll_offset' => '1e2',
	'visibility_show' => '1 < 2', 'toggle_style' => '', 'width' => '', 'width_custom' => 'wide', 'wrapping' => '9.9',
	'font_size' => '12abc', 'theme' => 'x', 'custom_background_colour' => '', 'custom_border_colour' => '#', 'custom_title_colour' => '0',
	'custom_links_colour' => '#12345', 'heading_levels' => [ 'a', '7' ], 'restrict_path' => 'docs', 'sitemap_heading_type' => '',
	'show_toc_in_widget_only_post_types' => [ ' <i>page</i> ' ],
];
$saves = [
	'full'            => [ false, $full ],
	'invalid'         => [ false, $invalid ],
	'empty'           => [ false, [ 'position' => '1' ] ],
	'over-stored'     => [ [ 'heading_text' => 'Old', 'extra_key' => 'kept', 'theme' => 4 ], [ 'start' => '5', 'visibility' => '1' ] ],
	'booleans-zero'   => [ false, [ 'show_heading_text' => '0', 'ordered_list' => '' ] + $full ],
];
foreach ( $saves as $name => list( $stored, $body ) ) {
	global $wpdb;
	$wpdb->query( 'START TRANSACTION' );
	if ( $stored === false ) {
		delete_option( 'toc-options' );
	} else {
		update_option( 'toc-options', $stored );
	}
	$frontend = aioseoTableOfContents()->standalone->frontend;
	$property = new ReflectionProperty( $frontend, 'options' );
	$property->setAccessible( true );
	$property->setValue( $frontend, wp_parse_args( get_option( 'toc-options', $frontend->get_defaults() ), $frontend->get_defaults() ) );
	$request = new WP_REST_Request( 'POST', '/aioseo-table-of-contents/v1/settings' );
	$request->set_header( 'Content-Type', 'application/json' );
	$request->set_body( wp_json_encode( $body ) );
	\AIOSEO\TableOfContents\Api\TocSettings::saveSettings( $request );
	$result = get_option( 'toc-options' );
	$wpdb->query( 'ROLLBACK' );
	wp_cache_flush();
	echo wp_json_encode( [ 'name' => $name, 'stored' => $stored === false ? null : $stored, 'body' => $body, 'saved' => $result ],
		JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION ), "\n";
}
