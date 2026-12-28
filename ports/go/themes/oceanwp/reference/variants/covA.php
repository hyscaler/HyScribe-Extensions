<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// States of the header area's less common settings, in the format of
// base.php: logos, the header social menu, header media, template posts,
// SVG icons, the header styles' options and the breadcrumbs' rarer
// archives. The menu term ids are the Theme Test Data's; attachment 611 is
// its canola2.jpg and pages 701 and 703 its front and blog pages.

$owp_cova_menus   = array( 'nav_menu_locations' => array( 'main_menu' => 183, 'topbar_menu' => 182, 'footer_menu' => 182 ) );
$owp_cova_uploads = '//127.0.0.1:8099/wp-content/uploads/2008/06/';
$owp_cova_social  = array(
	'ocean_menu_social'                  => true,
	'ocean_menu_social_profiles'         => array(
		'twitter'  => 'https://example.org/x?a=1&b=2',
		'skype'    => 'some.one',
		'rss'      => 'https://example.org/feed',
		'facebook' => '',
	),
	'ocean_display_social_external_icon' => true,
);

return array(
	'cova-min'        => array(
		'mods' => $owp_cova_social + $owp_cova_menus + array(
			'ocean_menu_social_style'            => 'colored',
			'ocean_menu_position'                => 'left-menu',
			'ocean_menu_links_effect'            => 'one',
			'ocean_after_header_content'         => 'After &amp; <b>header</b>',
			'ocean_menu_dropdown_top_border'     => false,
			'ocean_has_header_border_bottom'     => false,
			'ocean_mobile_elements_positioning'  => 'three',
			'ocean_mobile_menu_open_hamburger'   => 'spin',
			'ocean_menu_search_source'           => 'post',
			'ocean_mobile_menu_search_style'     => 'drop_down',
			'ocean_theme_default_icons'          => 'svg',
			'ocean_blog_meta_separator'          => '',
			'ocean_blog_single_meta_separator'   => '',
			'ocean_schema_markup'                => false,
			'ocean_mobile_menu_close_btn_text'   => '',
			'ocean_fixed_footer'                 => 'on',
			'ocean_pagination_align'             => 'left',
			'ocean_performance_lightbox'         => 'disabled',
			'ocean_top_bar_visibility'           => 'hide-mobile',
			'ocean_page_single_sidebar_order'    => 'sidebar-content',
			'ocean_page_single_layout'           => '',
		),
	),
	'cova-min-a11y'   => array(
		'mods' => $owp_cova_social + $owp_cova_menus + array(
			'ocean_accessibility_mode'               => false,
			'ocean_menu_social_target'               => 'self',
			'ocean_menu_position'                    => 'center-menu',
			'ocean_mobile_menu_style'                => 'sidebar',
			'ocean_mobile_menu_search_style'         => 'overlay',
			'ocean_mobile_menu_sidr_dropdown_target' => 'nothing',
			'ocean_menu_search_style'                => 'overlay',
			'ocean_menu_search_source'               => 'page',
			'ocean_custom_header_search_form_label'  => '',
			'ocean_theme_default_icons'              => 'svg',
			'nav_menu_locations'                     => array( 'main_menu' => 183, 'mobile_menu' => 182 ),
			'ocean_page_single_sidebar_order'        => '',
			'ocean_page_single_both_sidebars_style'  => '',
		),
	),
	'cova-center'     => array(
		'mods' => $owp_cova_social + $owp_cova_menus + array(
			'ocean_header_style'                     => 'center',
			'ocean_center_header_left_menu'          => 182,
			'ocean_center_header_menu_position'      => '',
			'ocean_center_header_transparent'        => true,
			'ocean_menu_search_style'                => 'header_replace',
			'ocean_menu_search_source'               => 'post',
			'ocean_display_header_search_form_label' => true,
			'ocean_mobile_menu_style'                => 'fullscreen',
			'ocean_mobile_menu_search_style'         => 'overlay',
			'ocean_mobile_menu_fullscreen_dropdown_target' => 'icon',
			'ocean_mobile_menu_text'                 => 'Open &amp; go',
			'ocean_mobile_menu_close_text'           => 'Shut',
			'ocean_mobile_menu_search'               => false,
		),
	),
	'cova-center-a11y' => array(
		'mods' => $owp_cova_menus + array(
			'ocean_header_style'             => 'center',
			'ocean_center_header_left_menu'  => '0',
			'ocean_accessibility_mode'       => false,
			'ocean_mobile_menu_style'        => 'fullscreen',
			'ocean_menu_search_style'        => 'header_replace',
			'ocean_menu_search_source'       => 'post',
			'ocean_mobile_menu_search_style' => 'overlay',
			'ocean_mobile_menu_search'       => true,
			'ocean_menu_social'              => true,
			'ocean_mobile_menu_fullscreen_dropdown_target' => 'nothing',
		),
	),
	'cova-top'        => array(
		'mods' => $owp_cova_social + $owp_cova_menus + array(
			'ocean_header_style'             => 'top',
			'ocean_top_header_menu_position' => 'after',
			'ocean_menu_search_style'        => 'overlay',
			'ocean_menu_search_source'       => 'post',
			'ocean_accessibility_mode'       => false,
			'ocean_theme_default_icons'      => 'fai',
			'ocean_mobile_menu_search_style' => 'drop_down',
			'ocean_top_bar_style'            => 'three',
		),
	),
	'cova-top-replace' => array(
		'mods' => $owp_cova_menus + array(
			'ocean_header_style'      => 'top',
			'ocean_menu_search_style' => 'header_replace',
			'ocean_menu_search_source' => 'post',
			'ocean_theme_default_icons' => 'other',
			'ocean_mobile_menu_search_style' => '',
			'ocean_mobile_menu_style'   => '',
		),
	),
	'cova-medium'     => array(
		'mods' => $owp_cova_social + $owp_cova_menus + array(
			'ocean_header_style'                      => 'medium',
			'ocean_medium_header_top_header_elements' => '["social","logo","searchfrom"]',
			'ocean_medium_header_stick_menu'          => true,
			'ocean_medium_header_transparent'         => true,
			'ocean_menu_search_source'                => 'post',
			'ocean_accessibility_mode'                => false,
		),
	),
	'cova-medium-csv' => array(
		'mods' => $owp_cova_menus + array(
			'ocean_header_style'                      => 'medium',
			'ocean_medium_header_top_header_elements' => 'logo, social ,searchfrom',
			'ocean_display_header_search_form_label'  => true,
		),
	),
	'cova-fullscreen' => array(
		'mods' => $owp_cova_social + $owp_cova_menus + array(
			'ocean_header_style'                   => 'full_screen',
			'ocean_full_screen_header_transparent' => true,
			'custom_logo'                          => 611,
			'ocean_retina_logo'                    => 'http:' . $owp_cova_uploads . 'canola2.jpg',
			'ocean_full_screen_header_logo'        => 'http:' . $owp_cova_uploads . 'canola2-150x150.jpg',
			'ocean_full_screen_header_retina_logo' => $owp_cova_uploads . 'canola2.jpg?r=1&x=2',
			'ocean_responsive_logo'                => $owp_cova_uploads . 'canola2.jpg',
			'ocean_accessibility_mode'             => false,
		),
	),
	'cova-logo'       => array(
		'meta' => array( 'ocean_post_layout' => 'both-sidebars', 'ocean_both_sidebars_style' => 'ssc-style' ),
		'mods' => $owp_cova_menus + array(
			'ocean_page_header_style'       => 'default',
			'ocean_page_header_heading_tag' => '',
			'custom_logo'           => 611,
			'ocean_retina_logo'     => 'https://example.org/retina.png',
			'ocean_responsive_logo' => 'https://example.org/small.png',
			'ocean_full_screen_header_logo' => 'https://example.org/full.png',
			'ocean_header_style'    => 'center',
		),
	),
	'cova-vertical'   => array(
		'mods' => $owp_cova_social + $owp_cova_menus + array(
			'ocean_header_style'                   => 'vertical',
			'ocean_vertical_header_transparent'    => true,
			'ocean_vertical_header_closed'         => true,
			'ocean_vertical_header_position'       => '',
			'ocean_vertical_header_collapse_width' => '1100',
			'ocean_vertical_header_logo_position'  => '',
			'ocean_vertical_header_bottom_template' => 'Bottom text',
			'ocean_vertical_header_search_form'    => true,
			'ocean_vertical_header_dropdown_target' => 'icon',
			'ocean_display_header_search_form_label' => true,
			'ocean_menu_search_source'             => 'post',
		),
	),
	'cova-vertical-tpl' => array(
		'mods' => $owp_cova_menus + array(
			'ocean_header_style'             => 'vertical',
			'ocean_vertical_header_template' => 'Vertical text',
			'ocean_vertical_header_shadow'   => false,
			'ocean_vertical_header_dropdown_target' => '',
			'ocean_accessibility_mode'       => false,
		),
	),
	'cova-custom'     => array(
		'mods' => $owp_cova_menus + array(
			'ocean_header_style'                => 'custom',
			'ocean_header_template'             => 2,
			'ocean_add_custom_header_container' => false,
			'ocean_custom_nav_template'         => 'Nav text',
			'ocean_top_bar_template'            => 2,
			'ocean_top_bar_social_alt'          => 'Alt text',
			'ocean_top_bar_social_alt_template' => 'Alt template',
			'ocean_footer_widgets_template'     => 2,
		),
	),
	'cova-templates'  => array(
		'mods' => $owp_cova_menus + array(
			'ocean_custom_nav_template'      => 'Nav text',
			'ocean_menu_social'              => true,
			'ocean_menu_social_template'     => 'Social text',
			'ocean_top_bar_template'         => 'Top text',
			'ocean_top_bar_social_alt'       => 'Alt text',
			'ocean_footer_widgets_template'  => 'Foot text',
			'ocean_error_page_template'      => 'Error text',
			'ocean_top_bar_social_profiles'  => array( 'twitter' => 'https://example.org/x' ),
			'ocean_top_bar_social_target'    => '',
			'ocean_display_social_external_icon' => true,
			'ocean_accessible_header_video_layout' => true,
			'ocean_menu_search_style'        => '',
			'ocean_header_style'             => 'big',
		),
	),
	'cova-media'      => array(
		'mods' => $owp_cova_menus + array(
			'header_image'                            => 'https://example.org/header.jpg',
			'external_header_video'                   => 'https://www.youtube.com/watch?v=abcdefghijk',
			'ocean_accessible_header_video_layout'    => true,
			'ocean_accessible_header_video_visibility' => 'all',
			'ocean_accessible_header_video_fallback_mobile' => true,
		),
	),
	'cova-media-video' => array(
		'mods' => $owp_cova_menus + array(
			'external_header_video'                => 'https://www.youtube.com/watch?v=abcdefghijk',
			'ocean_accessible_header_video_layout' => true,
			'ocean_accessible_header_video_position' => 'above_header',
			'ocean_accessible_header_video_visibility' => 'all',
			'ocean_accessible_header_video_fallback_mobile' => false,
			'ocean_top_bar'                        => false,
		),
	),
	'cova-media-image' => array(
		'mods' => array(
			'header_image'                         => 'https://example.org/header.jpg',
			'ocean_accessible_header_video_layout' => true,
			'ocean_accessible_header_video_visibility' => 'all',
		),
	),
	'cova-media-home' => array(
		'mods' => array(
			'header_image'                         => 'https://example.org/header.jpg',
			'ocean_header_style'                   => 'vertical',
			'ocean_accessible_header_video_layout' => true,
		),
		'options' => array( 'blogdescription' => '' ),
	),
	'cova-media-old'  => array(
		'mods' => array(
			'header_image'                         => 'https://example.org/header.jpg',
			'external_header_video'                => 'https://www.youtube.com/watch?v=abcdefghijk',
			'ocean_accessible_header_video_layout' => false,
		),
	),
	'cova-front'      => array(
		'options' => array( 'show_on_front' => 'page', 'page_on_front' => 701, 'page_for_posts' => 703 ),
		'mods'    => array( 'ocean_breadcrumb_posts_taxonomy' => 'blog', 'ocean_page_header_style' => 'background-image' ),
		'filters' => array( 'redirect_canonical' => false ),
	),
	'cova-permalinks' => array(
		'options' => array( 'permalink_structure' => '/archives/%year%/%monthnum%/%day%/%author%/%category%/%post_tag%/%postname%/' ),
		'filters' => array( 'redirect_canonical' => false ),
	),
);
