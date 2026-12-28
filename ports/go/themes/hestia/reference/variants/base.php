<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records pages in, by the name a request sends in
// X-HES-Variant: theme mods added to the stored ones ('mods'), options
// answered by pre_option_ ('options'), filters at priority 20 returning
// their value ('filters'), post meta each post lacks ('meta') and the
// install time the Themeisle SDK would keep ('install'). The menu term ids
// are the Theme Test Data's (Testing Menu 183, Short 182); the default
// install has none, so its pages show the fallback menus.

$hes_fs = fn( $d, $t, $m ) => wp_json_encode( array( 'desktop' => $d, 'tablet' => $t, 'mobile' => $m ) );

$hes_v = array(
	'default'          => array(),
	'header-left'      => array( 'mods' => array( 'hestia_header_alignment' => 'left' ) ),
	'header-center'    => array( 'mods' => array( 'hestia_header_alignment' => 'center' ) ),
	'header-right'     => array( 'mods' => array( 'hestia_header_alignment' => 'right', 'hestia_search_in_menu' => true ) ),
	'navbar-solid'     => array( 'mods' => array( 'hestia_navbar_transparent' => false, 'hestia_navbar_sticky' => false ) ),
	'full-screen-menu' => array( 'mods' => array( 'hestia_full_screen_menu' => true, 'hestia_mobile_menu_icon_status' => true ) ),
	'top-bar'          => array(
		'mods' => array(
			'hestia_top_bar_hide'             => false,
			'hestia_top_bar_alignment'        => 'left',
			'hestia_top_bar_background_color' => '#112233',
			'hestia_top_bar_text_color'       => '#abcdef',
			'hestia_top_bar_link_color'       => '#fedcba',
			'hestia_top_bar_link_color_hover' => '#aabbcc',
		),
	),
	'colors'           => array(
		'mods' => array(
			'accent_color'                    => '#2196f3',
			'hestia_header_gradient_color'    => '#00aa88',
			'background_color'                => 'f0f0f0',
			'hestia_footer_background_color'  => '#ffffff',
			'hestia_footer_text_color'        => '#222222',
			'hestia_footer_widget_text_color' => '#333333',
		),
	),
	'colors-empty'     => array( 'mods' => array( 'accent_color' => '', 'hestia_header_gradient_color' => '' ) ),
	'fonts'            => array(
		'mods' => array(
			'hestia_headings_font' => 'Lato',
			'hestia_body_font'     => 'Open Sans',
			'hestia_font_subsets'  => array( 'latin', 'greek' ),
		),
	),
	'fonts-system'     => array( 'mods' => array( 'hestia_headings_font' => 'Georgia, serif', 'hestia_body_font' => 'Arial, Helvetica, sans-serif' ) ),
	'font-sizes'       => array(
		'mods' => array(
			'hestia_header_titles_fs'              => $hes_fs( 5, -3, -40 ),
			'hestia_post_page_headings_fs'         => $hes_fs( 4, 2, -30 ),
			'hestia_post_page_content_fs'          => '3',
			'hestia_big_title_fs'                  => $hes_fs( 12, 8, 6 ),
			'hestia_section_primary_headings_fs'   => $hes_fs( -25, 9, 3 ),
			'hestia_section_secondary_headings_fs' => $hes_fs( 6, -20, 1 ),
			'hestia_section_content_fs'            => $hes_fs( 3, 0, -9 ),
		),
	),
	'buttons'          => array(
		'mods' => array(
			'hestia_buttons_border_radius'     => 12,
			'hestia_button_padding_dimensions' => wp_json_encode( array( 'desktop' => wp_json_encode( array( 'desktop_vertical' => 8, 'desktop_horizontal' => 20 ) ) ) ),
		),
	),
	'sidebar-left'     => array(
		'mods' => array(
			'hestia_blog_sidebar_layout' => 'sidebar-left',
			'hestia_page_sidebar_layout' => 'sidebar-left',
			'hestia_sidebar_width'       => 33,
		),
	),
	'sidebar-right'    => array(
		'mods' => array(
			'hestia_blog_sidebar_layout' => 'sidebar-right',
			'hestia_page_sidebar_layout' => 'sidebar-right',
		),
	),
	'full-width'       => array( 'mods' => array( 'hestia_blog_sidebar_layout' => 'full-width', 'hestia_general_layout' => false ) ),
	'footer-1'         => array( 'mods' => array( 'hestia_nr_footer_widgets' => '1', 'hestia_copyright_alignment' => 'left' ) ),
	'footer-4'         => array( 'mods' => array( 'hestia_nr_footer_widgets' => '4', 'hestia_copyright_alignment' => 'center', 'hestia_general_credits' => 'Made with <b>care</b> & "quotes"' ) ),
	'blog-alt-1'       => array( 'mods' => array( 'hestia_alternative_blog_layout' => 'blog_alternative_layout' ) ),
	'blog-alt-2'       => array( 'mods' => array( 'hestia_alternative_blog_layout' => 'blog_alternative_layout2', 'hestia_grid_layout' => 2, 'hestia_enable_masonry' => true ) ),
	'blog-grid-3'      => array( 'mods' => array( 'hestia_alternative_blog_layout' => 'blog_alternative_layout2', 'hestia_grid_layout' => 3, 'hestia_pagination_type' => 'infinite' ) ),
	'blog-content'     => array( 'mods' => array( 'hestia_blog_post_content_type' => 'content', 'hestia_excerpt_length' => 10, 'hestia_blog_read_more' => 'Go on' ) ),
	'featured'         => array( 'mods' => array( 'hestia_featured_posts_category' => array( 1 ) ) ),
	'header-classic'   => array( 'mods' => array( 'hestia_header_layout' => 'classic-blog' ) ),
	'header-no-content' => array( 'mods' => array( 'hestia_header_layout' => 'no-content', 'hestia_header_image_sitewide' => true ) ),
	'single-options'   => array(
		'mods' => array(
			'hestia_enable_sharing_icons'  => false,
			'hestia_enable_related_posts'  => false,
			'hestia_enable_tags'           => false,
			'hestia_enable_categories'     => false,
			'hestia_sidebar_on_single_post' => true,
		),
	),
	'scroll-top'       => array(
		'mods' => array(
			'hestia_enable_scroll_to_top'             => true,
			'hestia_scroll_to_top_side'               => 'left',
			'hestia_scroll_icon_size'                 => $hes_fs( 20, 16, 12 ),
			'hestia_scroll_button_padding_dimensions' => wp_json_encode( array( 'desktop' => wp_json_encode( array( 'desktop_vertical' => 6, 'desktop_horizontal' => 9 ) ) ) ),
			'hestia_scroll_icon_color'                => '#123123',
		),
	),
	'sections-off'     => array(
		'mods' => array(
			'hestia_big_title_hide' => true,
			'hestia_about_hide'     => true,
			'hestia_blog_hide'      => true,
			'hestia_contact_hide'   => true,
		),
	),
	'sections-on'      => array(
		'mods' => array(
			'hestia_subscribe_hide'         => false,
			'hestia_subscribe_title'        => 'Join <em>us</em>',
			'hestia_subscribe_subtitle'     => 'Weekly <a href="#" title="t" onclick="x">news</a>',
			'hestia_blog_title'             => 'From the <b>blog</b>',
			'hestia_blog_subtitle'          => 'Read <strong>more</strong> & more',
			'hestia_blog_items'             => 2,
			'hestia_contact_title'          => 'Write',
			'hestia_contact_subtitle'       => 'Any time',
			'hestia_contact_content_new'    => '<p>Call <i class="fa fa-phone"></i> us</p><iframe src="https://example.org/map" width="10" onload="x"></iframe>',
			'hestia_contact_form_shortcode' => '[gallery]',
			'hestia_big_title_title'        => 'Hello <b>there</b>',
			'hestia_big_title_text'         => 'A <i>sub</i> title',
			'hestia_big_title_button_text'  => 'Go',
			'hestia_big_title_button_link'  => 'https://example.org/go?a=1&b=2',
			'hestia_slider_alignment'       => 'left',
		),
	),
	'big-title-right'  => array( 'mods' => array( 'hestia_slider_alignment' => 'right', 'hestia_big_title_background' => '' ) ),
	'parallax'         => array( 'mods' => array( 'hestia_slider_type' => 'parallax' ) ),
	'static'           => array( 'options' => array( 'show_on_front' => 'page', 'page_on_front' => '2' ) ),
	'static-blog'      => array( 'options' => array( 'show_on_front' => 'page', 'page_on_front' => '2', 'page_for_posts' => '1' ) ),
	'shim'             => array( 'options' => array( 'hestia_load_shim' => 'yes' ) ),
	'install-old'      => array( 'install' => 1000000000 ),
	'meta-layout'      => array( 'meta' => array( 'hestia_layout_select' => 'sidebar-left', 'hestia_header_layout' => 'classic-blog' ) ),
	'meta-off'         => array( 'meta' => array( 'hestia_disable_navigation' => 'on', 'hestia_disable_footer' => 'on' ) ),
	'tpl-fullwidth'    => array( 'meta' => array( '_wp_page_template' => 'page-templates/template-fullwidth.php' ) ),
	'tpl-sidebar'      => array( 'meta' => array( '_wp_page_template' => 'page-templates/template-page-sidebar.php' ) ),
	'tpl-blank'        => array( 'meta' => array( '_wp_page_template' => 'page-templates/template-pagebuilder-blank.php' ) ),
	'tpl-builder'      => array( 'meta' => array( '_wp_page_template' => 'page-templates/template-pagebuilder-full-width.php' ) ),
	'logo'             => array( 'mods' => array( 'custom_logo' => 611, 'hestia_navbar_transparent' => false ) ),
	'logo-transparent' => array( 'mods' => array( 'custom_logo' => 611, 'hestia_transparent_header_logo' => 'http://127.0.0.1:8091/wp-content/uploads/2008/06/img_8399.jpg' ) ),
	'widgets'          => array(
		'options' => array(
			'sidebars_widgets' => array(
				'wp_inactive_widgets'  => array(),
				'sidebar-1'            => array( 'block-2' ),
				'subscribe-widgets'    => array( 'block-3' ),
				'header-sidebar'       => array( 'block-4' ),
				'sidebar-top-bar'      => array( 'block-5' ),
				'sidebar-big-title'    => array( 'block-6' ),
				'footer-one-widgets'   => array( 'block-2' ),
				'footer-two-widgets'   => array( 'block-3' ),
				'footer-three-widgets' => array( 'block-4' ),
				'footer-four-widgets'  => array( 'block-5' ),
				'array_version'        => 3,
			),
		),
		'mods'    => array( 'hestia_top_bar_hide' => false, 'hestia_subscribe_hide' => false, 'hestia_nr_footer_widgets' => '4', 'hestia_full_screen_menu' => true ),
	),
	// A visitor with the capabilities the theme's edit links and defaults ask for.
	'editor'           => array(
		'filters' => array(
			'user_has_cap' => array(
				'edit_theme_options' => true,
				'edit_posts'         => true,
				'edit_pages'         => true,
				'edit_others_posts'  => true,
				'edit_others_pages'  => true,
				'edit_published_posts' => true,
				'edit_published_pages' => true,
			),
		),
		'mods'    => array( 'hestia_top_bar_hide' => false ),
	),
	'author-bio'       => array( 'filters' => array( 'get_the_author_description' => 'Writes <b>tests</b> & more.' ) ),
	'attachments'      => array( 'options' => array( 'wp_attachment_pages_enabled' => '1' ) ),
	'attachments-full' => array(
		'options' => array( 'wp_attachment_pages_enabled' => '1' ),
		'mods'    => array( 'hestia_page_sidebar_layout' => 'sidebar-right', 'hestia_blog_sidebar_layout' => 'sidebar-left' ),
	),
	'menus'            => array( 'mods' => array( 'nav_menu_locations' => array( 'primary' => 183, 'footer' => 182, 'top-bar-menu' => 182 ), 'hestia_top_bar_hide' => false ) ),
);

// The front page's sections, on a static front page.
$hes_static = $hes_v['static']['options'];
$hes_with   = fn( ...$names ) => array(
	'options' => array_merge( $hes_static, ...array_map( fn( $n ) => $hes_v[ $n ]['options'] ?? array(), $names ) ),
	'mods'    => array_merge( ...array_map( fn( $n ) => $hes_v[ $n ]['mods'] ?? array(), $names ) ),
);
$hes_v['static-sections'] = $hes_with( 'sections-on' );
$hes_v['static-off']      = $hes_with( 'sections-off' );
$hes_v['static-parallax'] = $hes_with( 'parallax', 'big-title-right' );
$hes_v['static-widgets']  = $hes_with( 'widgets', 'sections-on' );
$hes_v['static-colors']   = $hes_with( 'colors', 'fonts', 'font-sizes', 'buttons' );
$hes_v['static-classic']  = $hes_with( 'header-classic', 'top-bar', 'navbar-solid' );
$hes_v['static-editor']   = array_merge( $hes_with( 'editor' ), array( 'filters' => $hes_v['editor']['filters'] ) );
$hes_v['static-editor-empty'] = array_merge(
	$hes_with( 'editor' ),
	array(
		'filters' => $hes_v['editor']['filters'],
		'mods'    => array(
			'hestia_contact_content_new' => '',
			'hestia_blog_subtitle'       => '',
			'hestia_contact_subtitle'    => '',
			'hestia_subscribe_subtitle'  => '',
			'hestia_subscribe_hide'      => false,
			'hestia_big_title_title'     => '',
			'hestia_big_title_text'      => '',
		),
	)
);
$hes_v['static-contact']  = array(
	'options' => $hes_static,
	'mods'    => array(
		'hestia_contact_content_new'    => '',
		'hestia_contact_form_shortcode' => '',
		'hestia_contact_background'     => '',
		'hestia_blog_categories'        => array( 1 ),
		'hestia_blog_items'             => 0,
		'hestia_big_title_background'   => 'http://127.0.0.1:8091/wp-content/uploads/2008/06/img_8399.jpg',
		'hestia_big_title_button_link'  => 'http://127.0.0.1:8091/?p=1',
		'hestia_big_title_button_text'  => 'Local',
	),
);
// Settings the composite cases reach: the header's widgets, no sidebar, odd
// columns, the legacy sidebar mods, a mega menu and the classic header's cases.
$hes_v['widgets-right']  = array(
	'options' => $hes_v['widgets']['options'],
	'mods'    => $hes_v['header-right']['mods'] + array( 'hestia_header_layout' => 'classic-blog' ),
);
$hes_v['no-sidebar']     = array(
	'options' => array( 'sidebars_widgets' => array( 'wp_inactive_widgets' => array(), 'array_version' => 3 ) ),
	'mods'    => array( 'hestia_nr_footer_widgets' => 5, 'hestia_header_layout' => 'classic-blog' ),
);
$hes_v['footer-none']    = array( 'mods' => array( 'hestia_nr_footer_widgets' => 0 ) );
$hes_v['grid-5']         = array( 'mods' => array( 'hestia_alternative_blog_layout' => 'blog_alternative_layout2', 'hestia_grid_layout' => 5 ) );
$hes_v['grid-1']         = array( 'mods' => array( 'hestia_alternative_blog_layout' => 'blog_alternative_layout2', 'hestia_grid_layout' => 1 ) );
$hes_v['legacy-sidebar'] = array( 'mods' => array( 'hestia_sidebar_on_single_post' => true, 'hestia_sidebar_on_index' => true ) );
$hes_v['mega-menu']      = array(
	'mods' => $hes_v['menus']['mods'],
	'meta' => array( '_menu_item_classes' => array( 'hestia-mega-menu', 'hestia-mm-heading' ) ),
);
$hes_v['classic-featured'] = array(
	'mods' => array( 'hestia_header_layout' => 'classic-blog', 'hestia_featured_posts_category' => array( 1 ), 'hestia_blog_sidebar_layout' => 'full-width' ),
);
return $hes_v;
