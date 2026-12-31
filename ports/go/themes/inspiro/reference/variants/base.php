<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records pages in, by the name a request sends in
// X-INSP-Variant: theme mods added to the stored ones ('mods'), options
// answered by pre_option_ ('options'), filters at priority 20 returning
// their value ('filters'), post meta each post lacks ('meta') and the comment
// cookies a returning commenter sends ('cookies'). The menu
// term ids are the Theme Test Data's (Testing Menu 183, Short 182); the
// default install has none, so its pages show the fallback menus.

$insp_header = wp_json_encode(
	array(
		'desktop' => array( 'left' => array( 'menu' ), 'center' => array( 'logo' ), 'right' => array( 'social', 'search', 'hamburger' ) ),
		'tablet'  => array( 'left' => array( 'logo' ), 'center' => array(), 'right' => array( 'search', 'hamburger' ) ),
		'mobile'  => array( 'left' => array(), 'center' => array( 'logo' ), 'right' => array( 'hamburger' ) ),
	)
);
$insp_row    = fn( $top, $main, $bottom ) => array( 'top' => $top, 'main' => $main, 'bottom' => $bottom );
$insp_zone   = fn( $l, $c, $r ) => array( 'left' => $l, 'center' => $c, 'right' => $r );
$insp_footer = wp_json_encode(
	array(
		'desktop' => $insp_row( $insp_zone( array(), array(), array() ), $insp_zone( array( 'logo', 'widget-1' ), array( 'menu', 'widget-2' ), array( 'widget-3', 'bogus' ) ), $insp_zone( array( 'copyright' ), array( 'custom_html' ), array( 'menu' ) ) ),
		'tablet'  => $insp_row( $insp_zone( array(), array(), array() ), $insp_zone( array( 'widget-1' ), array(), array( 'widget-3' ) ), $insp_zone( array( 'copyright' ), array(), array( 'custom_html' ) ) ),
		'mobile'  => $insp_row( $insp_zone( array( 'menu' ), array(), array() ), $insp_zone( array(), array(), array() ), $insp_zone( array(), array( 'logo' ), array( 'copyright' ) ) ),
	)
);

return array(
	'default'       => array(),
	'hero-off'      => array( 'mods' => array( 'hero_enable' => false ) ),
	'hero-full'     => array(
		'mods' => array(
			'header_button_title'     => 'Book <now> & "go"',
			'header_button_url'       => 'https://example.org/book?a=1&b=2',
			'header_button_link_open' => false,
			'overlay_show'            => false,
			'show_tagline'            => true,
			'header_site_title'       => 'Hero & title',
			'header_site_description' => 'A <b>tag</b> line',
		),
	),
	'dark'          => array( 'mods' => array( 'colorscheme' => 'dark' ) ),
	'custom-hex'    => array( 'mods' => array( 'colorscheme' => 'custom', 'colorscheme_hex' => '#c0392b' ) ),
	'palette-blue'  => array( 'mods' => array( 'color_palette' => 'blue' ) ),
	'palette-coral' => array( 'mods' => array( 'color_palette' => 'coral', 'colorscheme' => 'dark' ) ),
	'colors'        => array(
		'mods' => array(
			'color_menu_background'            => '#223344',
			'color-menu-background-scroll'     => 'rgba(10,20,30,0.5)',
			'color_header_menu_color'          => '#ff0000',
			'color_header_menu_color_hover'    => '#00ff00',
			'color_header_custom_logo_text'    => '#123456',
			'color_footer_background'          => '#fafafa',
			'color_footer_text'                => '#333',
			'color_general_h_tags'             => '#111111',
			'color_general_h2_tag'             => '#222222',
			'color_general_link_content'       => '#0000ff',
			'color_sidebar_widgets_background' => '#eeeeee',
			'hero_gradient_opacity_control'    => '0.6',
			'color_only_hero_title'            => '#abcdef',
			'header_textcolor'                 => 'blank',
		),
	),
	'colors-all'    => array(
		'mods' => array(
			'color_general_h_tags' => '#102030',
			'color_general_h1_tag' => '#152a3f',
			'color_general_h2_tag' => '#1a344e',
			'color_general_h3_tag' => '#1f3e5d',
			'color_general_h4_tag' => '#24486c',
			'color_general_h5_tag' => '#29527b',
			'color_general_h6_tag' => '#2e5c8a',
			'color_general_page_title' => '#336699',
			'color_general_post_title' => '#3870a8',
			'color_general_link_content' => '#3d7ab7',
			'color_general_link_hover_content' => '#4284c6',
			'color_general_entry_excerpt_text' => '#478ed5',
			'color_general_entry_content_text' => '#4c98e4',
			'color_header_custom_logo_text' => '#51a2f3',
			'color_header_custom_logo_hover_text' => '#56ad02',
			'color_header_tagline' => '#5bb711',
			'color_menu_search_icon_btn' => '#60c120',
			'color_menu_hamburger_btn' => '#65cb2f',
			'color_menu_background' => '#6ad53e',
			'color-menu-background-scroll' => '#6fdf4d',
			'color_header_menu_color' => '#74e95c',
			'color_header_menu_color_hover' => '#79f36b',
			'color_only_hero_title' => '#7efd7a',
			'header_button_textcolor' => '#840789',
			'header_button_textcolor_hover' => '#891198',
			'header_button_bgcolor_hover' => '#8e1ba7',
			'color_scroll_to_content_arrow' => '#9325b6',
			'color_sidebar_widgets_background' => '#982fc5',
			'color_sidebar_widgets_title' => '#9d39d4',
			'color_sidebar_widgets_text' => '#a243e3',
			'color_sidebar_widgets_link' => '#a74df2',
			'color_footer_background' => '#ac5801',
			'color_footer_text' => '#b16210',
			'color_footer_copyright_text' => '#b66c1f',
			'hero_gradient_opacity_control' => '0.8',
			'header_textcolor' => '00ff00',
			'custom_logo_text' => 'Logo & text',
		),
	),
	'fonts'         => array(
		'mods' => array(
			'body-font-family'       => 'Roboto',
			'body-font-variant'      => '300',
			'body-font-size'         => 18,
			'body-line-height'       => 1.6,
			'body-text-transform'    => 'uppercase',
			'headings-font-family'   => 'Playfair Display',
			'headings-font-variant'  => '700',
			'logo-font-family'       => 'Lato',
			'logo-font-size'         => 40,
			'logo-font-size-tablet'  => 30,
			'logo-font-size-mobile'  => 24,
			'mainmenu-font-family'   => 'Open Sans',
			'mainmenu-font-size'     => 14,
			'heading1-font-size'     => 60,
			'heading2-font-size'     => 40,
			'page-title-font-size'   => 50,
			'page-title-text-align'  => 'center',
			'slider-title-font-size' => 100,
		),
	),
	'fonts-system'  => array(
		'mods' => array(
			'body-font-family'          => 'Serif',
			'headings-font-family'      => 'System Font Stack (sans-serif)',
			'logo-font-family'          => 'Verdana',
			'mainmenu-font-family'      => 'Arial',
			'mobilemenu-font-family'    => 'Times New Roman',
			'slider-title-font-family'  => 'Georgia',
			'slider-text-font-family'   => 'Tahoma',
			'slider-button-font-family' => 'Courier New',
		),
	),
	'fonts-odd'     => array(
		'mods'    => array(
			'body-font-family'         => 'inherit',
			'logo-font-family'         => 'Roboto',
			'logo-font-variant'        => 'inherit',
			'headings-font-family'     => 'Roboto',
			'headings-font-variant'    => '700,inherit',
			'mainmenu-font-family'     => 'Open Sans',
			'mainmenu-font-variant'    => 'regular,italic,700italic',
			'mobilemenu-font-family'   => false,
			'slider-title-font-family' => 'Open Sans',
			'slider-title-font-variant' => '',
		),
		'filters' => array( 'inspiro/font_subset' => 'latin-ext' ),
	),
	'widths'        => array( 'mods' => array( 'container_width' => 1400, 'container_width_narrow' => 800, 'container_width_elementor' => true ) ),
	'sidebars'      => array( 'mods' => array( 'layout_blog_page' => 'side-right', 'layout_single_post' => 'side-right' ) ),
	'full-content'  => array( 'mods' => array( 'display_content' => 'full-content', 'blog_text_align' => 'center' ) ),
	'no-content'    => array( 'mods' => array( 'display_content' => 'none', 'blog_show_post_meta' => false, 'blog_show_excerpt' => false ) ),
	'grid'          => array( 'mods' => array( 'blog_layout' => 'grid', 'blog_grid_columns' => '2' ) ),
	'grid4'         => array( 'mods' => array( 'blog_layout' => 'grid', 'blog_grid_columns' => '4', 'blog_thumbnail_size' => 'medium' ) ),
	'featured'      => array( 'mods' => array( 'featured_image_position' => 'above_title', 'featured_image_above_size' => 'large', 'cover-size' => 'cover_fullscreen' ) ),
	'featured-off'  => array( 'mods' => array( 'display_featured_image' => false, 'display_page_featured_image' => false, 'display_post_navigation' => false ) ),
	'author-bio'    => array( 'mods' => array( 'display_author_bio' => true ) ),
	'header'        => array(
		'mods' => array(
			'header-layout-type'    => 'wpz_layout_full',
			'header-menu-style'     => 'wpz_menu_left',
			'header_search_show'    => false,
			'header_hide_main_menu' => true,
			'custom_logo_width'     => 150,
		),
	),
	'header-center' => array( 'mods' => array( 'header-menu-style' => 'wpz_menu_center_logo_center' ) ),
	'menus'         => array( 'mods' => array( 'nav_menu_locations' => array( 'primary' => 183, 'footer' => 182 ) ) ),
	'builder'       => array(
		'mods' => array(
			'inspiro_header_builder_enable'                => true,
			'inspiro_header_builder_header_main_header_row' => $insp_header,
			'inspiro_footer_builder_enable'                => true,
			'inspiro_footer_builder_settings'              => $insp_footer,
			'footer_logo_size'                             => 80,
			'nav_menu_locations'                           => array( 'primary' => 183, 'footer' => 182 ),
		),
	),
	'builder-widgets' => array(
		'mods'    => array(
			'inspiro_header_builder_enable'                 => true,
			'inspiro_header_builder_header_main_header_row' => $insp_header,
			'inspiro_footer_builder_enable'                 => true,
			'inspiro_footer_builder_settings'               => $insp_footer,
			'inspiro-footer-logo'                           => 'http://example.org/logo.png?a=1&b=2',
			'footer_logo_size'                              => '60',
			'footer-layout-type'                            => 'wpz_layout_full',
			'footer_copyright_text_setting'                 => '{copyright} {current-year} <b>{site-title}</b>',
		),
		'filters' => array(
			'sidebars_widgets' => array(
				'wp_inactive_widgets' => array(),
				'header_social'       => array( 'block-4' ),
				'footer_1'            => array( 'block-6' ),
				'footer_2'            => array( 'block-2' ),
				'footer_3'            => array( 'block-3' ),
			),
		),
	),
	'video'         => array( 'mods' => array( 'external_header_video' => 'https://vimeo.com/76979871', 'external_header_video_full_height' => false ) ),
	'video-yt'      => array( 'mods' => array( 'external_header_video' => 'https://www.youtube.com/watch?v=dQw4w9WgXcQ' ) ),
	'page-thumb'    => array( 'meta' => array( '_thumbnail_id' => '1027' ) ),
	'page-thumb-off' => array( 'meta' => array( '_thumbnail_id' => '1027', 'inspiro_hide_featured_image' => '1' ) ),
	'builder-plain' => array( 'mods' => array( 'inspiro_header_builder_enable' => true, 'inspiro_footer_builder_enable' => true ) ),
	'footer-cols'   => array( 'mods' => array( 'footer-widget-areas' => 2, 'footer_copyright_text_setting' => '&copy; {current-year} {site-title} <a href="https://example.org">link</a> {copyright}' ) ),
	'footer-none'   => array( 'mods' => array( 'footer-widget-areas' => 0, 'footer_copyright_text_setting' => '' ) ),
	'misc'          => array(
		'mods' => array(
			'back_to_top_enable'        => false,
			'preloader_enable'          => true,
			'preloader_bg_color'        => '#000000',
			'topbar_enable'             => true,
			'topbar_left_text'          => 'Call <strong>us</strong> & "talk"',
			'topbar_right_text'         => '<a href="https://example.org">Shop</a>',
			'topbar_bg_color'           => '#333333',
			'pre_footer_cta_enable'     => true,
			'pre_footer_cta_text'       => "Line one\n\nLine <em>two</em>",
			'pre_footer_cta_btn_text'   => 'Write us',
			'pre_footer_cta_btn_url'    => 'https://example.org/contact',
			'pre_footer_cta_btn_new_tab' => true,
		),
	),
	'misc-single'   => array( 'mods' => array( 'pre_footer_cta_enable' => true, 'pre_footer_cta_visibility' => 'singular', 'back_to_top_bg_color' => '#ff00ff' ) ),
	'hide-title'    => array( 'meta' => array( 'inspiro_hide_title' => true, 'inspiro_hide_featured_image' => true ) ),
	// Widgets in every area: the default install's block widgets 2 to 6.
	'widgets'       => array(
		'filters' => array(
			'sidebars_widgets' => array(
				'wp_inactive_widgets'      => array(),
				'sidebar'                  => array( 'block-2' ),
				'blog-sidebar'             => array( 'block-3' ),
				'header_social'            => array( 'block-4' ),
				'footer_instagram_section' => array( 'block-5' ),
				'footer_1'                 => array( 'block-6' ),
				'footer_2'                 => array( 'block-2' ),
				'footer_3'                 => array( 'block-3' ),
			),
		),
		'mods'    => array( 'layout_blog_page' => 'side-right', 'layout_single_post' => 'side-right' ),
	),
	// Every query empty: the templates' nothing found parts.
	'no-posts'      => array( 'filters' => array( 'posts_results' => array() ) ),
	'thread-off'    => array( 'options' => array( 'thread_comments' => '0' ) ),
	// The comment form of a returning commenter and of other discussion settings.
	'commenter'     => array(
		'cookies' => array(
			'comment_author'       => 'Ann "Q" O\'Brien & Co',
			'comment_author_email' => 'ann@example.test',
			'comment_author_url'   => 'http://example.test/?a=1&b=2',
		),
	),
	'commenter-plain' => array(
		'cookies' => array(
			'comment_author'       => 'Ann',
			'comment_author_email' => 'ann@example.test',
		),
		'options' => array( 'require_name_email' => '0', 'show_comments_cookies_opt_in' => '0' ),
	),
	'no-require'    => array( 'options' => array( 'require_name_email' => '0' ) ),
	'no-optin'      => array( 'options' => array( 'show_comments_cookies_opt_in' => '0' ) ),
	'registration'  => array( 'options' => array( 'comment_registration' => '1' ) ),
	'static'        => array( 'options' => array( 'show_on_front' => 'page', 'page_on_front' => '2' ) ),
	'static-ttd'    => array( 'options' => array( 'show_on_front' => 'page', 'page_on_front' => '703', 'page_for_posts' => '701' ) ),
	'tpl-no-title'  => array( 'meta' => array( '_wp_page_template' => 'page-templates/no-title.php' ) ),
	'tpl-full'      => array( 'meta' => array( '_wp_page_template' => 'page-templates/full-width-no-title.php' ) ),
	'tpl-full-bb'   => array( 'meta' => array( '_wp_page_template' => 'page-templates/full-width-builder-bb.php' ) ),
	'tpl-transparent' => array( 'meta' => array( '_wp_page_template' => 'page-templates/full-width-transparent.php' ) ),
	'tpl-home-bb'   => array( 'meta' => array( '_wp_page_template' => 'page-templates/homepage-builder-bb.php' ) ),
	'tpl-no-hero'   => array( 'meta' => array( '_wp_page_template' => 'page-templates/homepage-no-hero.php' ) ),
);
