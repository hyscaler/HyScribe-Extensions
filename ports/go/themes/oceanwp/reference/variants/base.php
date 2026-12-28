<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records pages in, by the name a request sends in
// X-OWP-Variant: theme mods added to the stored ones ('mods'), options
// answered by pre_option_ ('options'), filters at priority 20 returning
// their value ('filters'), post meta each post lacks ('meta') and the
// version OceanWP was first installed at ('installed', 4.3.0 by default).
// The menu term ids are the Theme Test Data's (Testing Menu 183, Short 182);
// the default install has none.

$owp_menus = array( 'nav_menu_locations' => array( 'main_menu' => 183, 'topbar_menu' => 182, 'footer_menu' => 182 ) );

return array(
	'default'            => array(),
	'old-install'        => array( 'installed' => '4.1.0' ),
	'a11y-off'           => array( 'mods' => array( 'ocean_accessibility_mode' => false ) ),
	'menus'              => array( 'mods' => $owp_menus ),
	'header-transparent' => array( 'mods' => array( 'ocean_header_style' => 'transparent' ) + $owp_menus ),
	'header-top'         => array( 'mods' => array( 'ocean_header_style' => 'top' ) + $owp_menus ),
	'header-center'      => array( 'mods' => array( 'ocean_header_style' => 'center' ) + $owp_menus ),
	'header-medium'      => array( 'mods' => array( 'ocean_header_style' => 'medium' ) + $owp_menus ),
	'header-full-screen' => array( 'mods' => array( 'ocean_header_style' => 'full_screen' ) + $owp_menus ),
	'header-vertical'    => array( 'mods' => array( 'ocean_header_style' => 'vertical' ) + $owp_menus ),
	'topbar-off'         => array( 'mods' => array( 'ocean_top_bar' => false ) ),
	'topbar-content'     => array(
		'mods' => array(
			'ocean_top_bar_style'           => 'two',
			'ocean_top_bar_content'         => 'Call us & <b>visit</b>',
			'ocean_top_bar_social_profiles' => array( 'facebook' => 'https://example.org/fb?a=1&b=2', 'twitter' => 'https://example.org/x' ),
		) + $owp_menus,
	),
	'topbar-three'       => array( 'mods' => array( 'ocean_top_bar_style' => 'three', 'ocean_top_bar_full_width' => true ) ),
	'title-centered'     => array( 'mods' => array( 'ocean_page_header_style' => 'centered' ) ),
	'title-minimal'      => array( 'mods' => array( 'ocean_page_header_style' => 'centered-minimal' ) ),
	'title-bg'           => array( 'mods' => array( 'ocean_page_header_style' => 'background-image', 'ocean_page_header_bg_image' => 'https://example.org/bg.jpg' ) ),
	'title-hidden'       => array( 'mods' => array( 'ocean_page_header_style' => 'hidden', 'ocean_breadcrumbs' => false ) ),
	'blog-grid'          => array( 'mods' => array( 'ocean_blog_style' => 'grid-entry', 'ocean_blog_grid_columns' => 3 ) ),
	'blog-masonry'       => array( 'mods' => array( 'ocean_blog_style' => 'grid-entry', 'ocean_blog_grid_style' => 'masonry', 'ocean_blog_grid_equal_heights' => true ) ),
	'blog-thumbnail'     => array( 'mods' => array( 'ocean_blog_style' => 'thumbnail-entry' ) ),
	'layout-left'        => array( 'mods' => array( 'ocean_blog_archives_layout' => 'left-sidebar', 'ocean_blog_single_layout' => 'left-sidebar', 'ocean_page_single_layout' => 'left-sidebar', 'ocean_search_layout' => 'left-sidebar' ) ),
	'layout-full'        => array( 'mods' => array( 'ocean_blog_archives_layout' => 'full-width', 'ocean_blog_single_layout' => 'full-width', 'ocean_page_single_layout' => 'full-screen', 'ocean_search_layout' => 'full-width' ) ),
	'layout-both'        => array( 'mods' => array( 'ocean_blog_archives_layout' => 'both-sidebars', 'ocean_blog_single_layout' => 'both-sidebars', 'ocean_page_single_layout' => 'both-sidebars', 'ocean_search_layout' => 'both-sidebars', 'ocean_blog_archives_sidebar_order' => 'sidebar-content' ) ),
	'boxed'              => array( 'mods' => array( 'ocean_main_layout_style' => 'boxed' ) ),
	'separate'           => array( 'mods' => array( 'ocean_main_layout_style' => 'separate' ) ),
	'single-header-2'    => array( 'mods' => array( 'oceanwp_single_post_header_style' => 'sph_style_2' ) ),
	'single-header-5'    => array( 'mods' => array( 'oceanwp_single_post_header_style' => 'sph_style_5' ) ),
	'footer-cols-2'      => array( 'mods' => array( 'ocean_footer_widgets_columns' => 2, 'ocean_footer_widgets_tablet_columns' => 1 ) ),
	'footer-off'         => array( 'mods' => array( 'ocean_footer_widgets' => false, 'ocean_footer_bottom' => false ) ),
	'scroll-left'        => array( 'mods' => array( 'ocean_scroll_top_position' => 'left', 'ocean_scroll_top_arrow' => 'chevron_up' ) ),
	'scroll-off'         => array( 'mods' => array( 'ocean_scroll_top' => false ) ),
	'mobile-sidebar'     => array( 'mods' => array( 'ocean_mobile_menu_style' => 'sidebar', 'ocean_mobile_menu_search_style' => 'overlay' ) + $owp_menus ),
	'mobile-fullscreen'  => array( 'mods' => array( 'ocean_mobile_menu_style' => 'fullscreen' ) + $owp_menus ),
	'search-overlay'     => array( 'mods' => array( 'ocean_menu_search_style' => 'overlay' ) + $owp_menus ),
	'search-replace'     => array( 'mods' => array( 'ocean_menu_search_style' => 'header_replace' ) + $owp_menus ),
	'search-off'         => array( 'mods' => array( 'ocean_menu_search_style' => 'disabled' ) + $owp_menus ),
	'colors'             => array(
		'mods' => array(
			'ocean_primary_color'       => '#c0392b',
			'ocean_hover_primary_color' => '#a03020',
			'ocean_links_color'         => '#112233',
			'ocean_links_color_hover'   => '#445566',
			'ocean_widget_link_color'   => '#ff0000',
		),
	),
	'fonts'              => array(
		'mods' => array(
			'body_typography'     => array( 'font-family' => 'Roboto', 'font-size' => '16', 'line-height' => '1.6', 'color' => '#222222' ),
			'headings_typography' => array( 'font-family' => 'Lato', 'font-weight' => '700' ),
		),
	),
);
