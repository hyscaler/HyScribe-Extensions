<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// States of the page header, breadcrumbs, footer, scroll top, 404 and
// search sidebar settings (area f), in the format of base.php.

return array(
	'f-header-tag'    => array( 'mods' => array( 'ocean_page_header_heading_tag' => 'h2', 'ocean_page_header_visibility' => 'hide-tablet', 'ocean_blog_single_page_header_title' => 'post-title' ) ),
	'f-title-off'     => array( 'mods' => array( 'ocean_page_title_display' => false ) ),
	'f-crumbs-text'   => array( 'mods' => array( 'ocean_breadcrumb_home_item' => 'text', 'ocean_breadcrumb_separator' => '/', 'ocean_breadcrumbs_position' => 'under-title', 'ocean_breadcrumb_translation_home' => 'Start & go' ) ),
	'f-crumbs-plain'  => array( 'mods' => array( 'ocean_breadcrumb_schema' => false, 'ocean_breadcrumb_show_title' => false, 'ocean_breadcrumb_posts_taxonomy' => 'none' ) ),
	'f-footer'        => array(
		'mods' => array(
			'ocean_footer_widgets_columns'        => 3,
			'ocean_footer_widgets_tablet_columns' => '',
			'ocean_footer_widgets_mobile_columns' => 2,
			'ocean_footer_widgets_visibility'     => 'hide-mobile',
			'ocean_add_footer_container'          => false,
			'ocean_bottom_footer_visibility'      => 'hide-tablet',
			'ocean_footer_copyright_text'         => 'Made & <b>shipped</b> by us',
			'ocean_parallax_footer'               => 'on',
		),
	),
	'f-footer-1'      => array( 'mods' => array( 'ocean_footer_widgets_columns' => 1, 'ocean_footer_copyright_text' => '' ) ),
	'f-footer-bottom' => array( 'mods' => array( 'ocean_footer_widgets' => false ) ),
	'f-scroll'        => array( 'mods' => array( 'ocean_scroll_top_visibility' => 'hide-mobile', 'ocean_scroll_top_arrow' => 'not_an_icon', 'ocean_scroll_top_position' => '' ) ),
	'f-404'           => array( 'mods' => array( 'ocean_404_logo' => 'https://example.org/404.png?a=1&b=2' ) ),
	'f-404-blank'     => array( 'mods' => array( 'ocean_error_page_blank' => 'on' ) ),
	'f-search'        => array( 'mods' => array( 'ocean_search_custom_sidebar' => false, 'ocean_menu_search_source' => 'post' ) ),
);
