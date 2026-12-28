<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records pages in, by the name a request sends in
// X-ASC-Variant: theme mods added to the stored ones ('mods'), Ascent's own
// settings among them under ascent_theme_options, options answered by
// pre_option_ ('options'), filters at priority 20 returning their value
// ('filters') and post meta each post lacks ('meta'). The menu term id is
// the Theme Test Data's (Testing Menu 183) and attachment 611 its image; the
// default install has neither.

$asc_options = fn( $options ) => array( 'ascent_theme_options' => $options );
$asc_widgets = array(
	'sidebars_widgets' => array(
		'wp_inactive_widgets' => array(),
		'sidebar-1'           => array( 'block-2', 'block-3' ),
		'sidebar-footer'      => array( 'block-4', 'block-5' ),
		'array_version'       => 3,
	),
);

return array(
	'default'          => array(),
	'slider'           => array(
		'mods' => $asc_options(
			array(
				'asc_home_page_slider'              => 1,
				'asc_enable_slider_overlay_bg'      => 1,
				'asc_enable_home_slider_pagination' => 1,
				'asc_enable_home_slider_navigation' => 1,
				'asc_home_slider_video_height'      => '450',
				'asc_slider_image_1'                => 'https://example.org/slide-1.jpg',
				'asc_slider_description_1'          => '<h2>First &amp; <b>best</b></h2><p>Read "more"</p><script>x()</script>',
				'asc_slider_video_2'                => 'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
				'asc_slider_description_2'          => 'A video',
				'asc_slider_image_3'                => 'https://example.org/slide-3.jpg',
				'asc_slider_video_3'                => 'https://vimeo.com/76979871',
				'asc_slider_video_4'                => 'https://youtu.be/abc_D-1?t=3',
				'asc_slider_video_5'                => 'https://example.org/not-a-video',
				'asc_slider_description_5'          => 'Five',
			)
		),
	),
	'slider-plain'     => array( 'mods' => $asc_options( array( 'asc_home_page_slider' => '1', 'asc_slider_image_2' => 'https://example.org/two.jpg' ) ) ),
	'scheme-dodgerblue'      => array( 'mods' => $asc_options( array( 'asc_theme_color_scheme' => 'dodgerblue' ) ) ),
	'scheme-gamboge'         => array( 'mods' => $asc_options( array( 'asc_theme_color_scheme' => 'gamboge' ) ) ),
	'scheme-green'           => array( 'mods' => $asc_options( array( 'asc_theme_color_scheme' => 'green' ) ) ),
	'scheme-mediumslateblue' => array( 'mods' => $asc_options( array( 'asc_theme_color_scheme' => 'mediumslateblue' ) ) ),
	'scheme-turquoise4'      => array( 'mods' => $asc_options( array( 'asc_theme_color_scheme' => 'turquoise4' ) ) ),
	'scheme-default'         => array( 'mods' => $asc_options( array( 'asc_theme_color_scheme' => 'default' ) ) ),
	'custom-color'     => array( 'mods' => $asc_options( array( 'asc_enable_custom_theme_color' => 1, 'asc_custom_theme_color' => '#1e73be' ) ) ),
	'custom-short'     => array( 'mods' => $asc_options( array( 'asc_enable_custom_theme_color' => true, 'asc_custom_theme_color' => '#c3f' ) ) ),
	'custom-off'       => array( 'mods' => $asc_options( array( 'asc_custom_theme_color' => '#1e73be', 'asc_theme_color_scheme' => 'green' ) ) ),
	'colors'           => array(
		'mods' => $asc_options(
			array(
				'asc_body_text_color'                => '#333333',
				'asc_body_link_color'                => '#0a0',
				'asc_footer_top_border_color'        => '#123456',
				'asc_footer_background_color'        => 'not a colour',
				'asc_footer_background_bottom_color' => '#ABCDEF',
			)
		),
	),
	'social'           => array(
		'mods' => $asc_options(
			array(
				'asc_phone_number'    => '+1 555 <0100>',
				'asc_email_id'        => 'hello@example.org',
				'asc_twitter_url'     => 'https://example.org/x?a=1&b=2',
				'asc_facebook_url'    => 'https://example.org/fb',
				'asc_linkedin_url'    => 'https://example.org/in',
				'asc_youtube_url'     => 'https://example.org/yt',
				'asc_github_url'      => 'https://example.org/gh',
				'asc_flickr_url'      => 'https://example.org/fl',
				'asc_rss_url'         => 'https://example.org/feed',
				'asc_whatsapp_number' => '15550100',
			)
		),
	),
	'options'          => array(
		'mods' => $asc_options(
			array(
				'asc_enable_swipebox'      => 1,
				'asc_enable_sticky_header' => 1,
				'asc_enable_scroll_to_top' => 1,
				'asc_copyright'            => '&copy; 2026 <a href="https://example.org/">Example</a> & <em>friends</em>',
			)
		),
	),
	'font'             => array( 'mods' => $asc_options( array( 'asc_body_font_family' => 'Raleway|||http://fonts.googleapis.com/css?family=Raleway:300,300i,400,400i,500,500i,600,600i,700,700i,800,800i' ) ) ),
	'font-name'        => array( 'mods' => $asc_options( array( 'asc_body_font_family' => 'Roboto' ) ) ),
	'logo'             => array( 'mods' => $asc_options( array( 'asc_logo' => 'https://example.org/logo.png' ) ) ),
	'custom-logo'      => array( 'mods' => array( 'custom_logo' => 611 ) + $asc_options( array( 'asc_logo' => 'https://example.org/logo.png' ) ) ),
	'banner'           => array(
		'mods' => array(
			'header_image'      => 'https://example.org/header.jpg',
			'header_image_data' => (object) array( 'url' => 'https://example.org/header.jpg', 'width' => 1600, 'height' => 400 ),
		) + $asc_options( array( 'asc_static_header_banner_image' => 1 ) ),
	),
	'banner-default'   => array( 'mods' => $asc_options( array( 'asc_static_header_banner_image' => 1 ) ) ),
	'banner-own'       => array( 'mods' => $asc_options( array( 'asc_static_header_banner_image' => 1, 'asc_default_banner_image' => 'https://example.org/own.jpg' ) ) ),
	'banner-none'      => array( 'mods' => array( 'header_image' => 'remove-header' ) + $asc_options( array( 'asc_static_header_banner_image' => 1 ) ) ),
	'header-text-off'  => array( 'mods' => array( 'header_textcolor' => 'blank' ) ),
	'menus'            => array( 'mods' => array( 'nav_menu_locations' => array( 'main-menu' => 183 ) ) ),
	'widgets'          => array( 'options' => $asc_widgets ),
	'no-widgets'       => array( 'options' => array( 'sidebars_widgets' => array( 'wp_inactive_widgets' => array(), 'array_version' => 3 ) ) ),
	'attachment-pages' => array( 'options' => array( 'wp_attachment_pages_enabled' => '1' ) ),
	'attachment-closed' => array( 'options' => array( 'wp_attachment_pages_enabled' => '1' ), 'filters' => array( 'comments_open' => false, 'pings_open' => false ) ),
	'attachment-pings' => array( 'options' => array( 'wp_attachment_pages_enabled' => '1' ), 'filters' => array( 'comments_open' => false ) ),
	'attachment-comments' => array( 'options' => array( 'wp_attachment_pages_enabled' => '1' ), 'filters' => array( 'pings_open' => false ) ),
	'comment-pages'    => array( 'options' => array( 'page_comments' => '1', 'comments_per_page' => '5' ) ),
	'comment-pages-last' => array( 'options' => array( 'page_comments' => '1', 'comments_per_page' => '5', 'default_comments_page' => 'oldest' ) ),
	'tpl-full'         => array( 'meta' => array( '_wp_page_template' => 'page-full-width.php' ) ),
	'tpl-left'         => array( 'meta' => array( '_wp_page_template' => 'page-left-sidebar.php' ) ),
);
