<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records pages in, by the name a request sends in
// X-BH-Variant: theme mods added to the stored ones ('mods'), options
// answered by pre_option_ ('options'), filters at priority 20 returning
// their value ('filters'), post meta each post lacks ('meta') and
// arguments merged into those of a post type ('types') or a taxonomy
// ('taxonomies'). The menu
// term ids are the Theme Test Data's (Testing Menu 183), as is the image
// 611; the default install has neither.

$bh_ad = fn( $areas ) => array(
	array(
		'classname' => 'bloghash_customizer_widget_advertisements',
		'type'      => 'advertisements',
		'values'    => array(
			'image_id'     => 611,
			'url'          => 'https://example.com/ad',
			'target'       => '_blank',
			'display_area' => $areas,
			'visibility'   => 'all',
		),
	),
);

$bh_widgets = array(
	'sidebars_widgets' => array(
		'wp_inactive_widgets' => array(),
		'sidebar-1'           => array( 'block-2', 'block-3' ),
		'bloghash-footer-1'   => array( 'block-4' ),
		'bloghash-footer-2'   => array( 'block-5' ),
		'bloghash-footer-3'   => array( 'block-6' ),
		'bloghash-footer-4'   => array( 'block-2' ),
		'array_version'       => 3,
	),
);

$bh_nav_widgets = array(
	'bloghash_top_bar_enable'     => true,
	'bloghash_top_bar_widgets'    => array(
		array( 'classname' => 'bloghash_customizer_widget_nav', 'type' => 'nav', 'values' => array( 'menu' => 183, 'location' => 'left', 'visibility' => 'all' ) ),
		array( 'classname' => 'bloghash_customizer_widget_socials', 'type' => 'socials', 'values' => array( 'menu' => 183, 'style' => 'rounded-border', 'size' => 'small', 'location' => 'right', 'visibility' => 'hide-mobile' ) ),
	),
	'bloghash_copyright_widgets'  => array(
		array( 'classname' => 'bloghash_customizer_widget_nav', 'type' => 'nav', 'values' => array( 'menu' => 183, 'location' => 'start', 'visibility' => 'all' ) ),
		array( 'classname' => 'bloghash_customizer_widget_socials', 'type' => 'socials', 'values' => array( 'style' => 'minimal-fill', 'size' => 'large', 'location' => 'end', 'visibility' => 'all' ) ),
		array( 'classname' => 'bloghash_customizer_widget_text', 'type' => 'text', 'values' => array( 'content' => '{{the_year}} <b>{{site_title}}</b> {{current_user}}', 'location' => 'end', 'visibility' => 'hide-tablet' ) ),
	),
	'bloghash_main_nav_sub_indicators' => true,
);

return array(
	'default'        => array(),
	'dark'           => array( 'mods' => array( 'bloghash_dark_mode' => true ) ),
	'fonts'          => array(
		'mods' => array(
			'bloghash_body_font'     => array( 'font-family' => 'Lato', 'font-subsets' => array( 'latin-ext' ), 'font-weight' => 400, 'font-style' => 'inherit', 'text-transform' => 'inherit', 'text-decoration' => 'inherit', 'font-size-desktop' => '1.7', 'font-size-unit' => 'rem', 'line-height-desktop' => '1.75' ),
			'bloghash_headings_font' => array( 'font-family' => 'Georgia, serif', 'font-subsets' => array(), 'font-weight' => 700, 'font-style' => 'normal', 'text-transform' => 'none', 'text-decoration' => 'none' ),
		),
	),
	'colors'         => array(
		'mods' => array(
			'bloghash_accent_color'       => '#2196f3',
			'bloghash_content_text_color' => '#222222',
			'bloghash_headings_color'     => '#111111',
			'background_color'            => 'f0f0f0',
		),
	),
	'sidebar-left'   => array( 'mods' => array( 'bloghash_sidebar_position' => 'left-sidebar', 'bloghash_sidebar_width' => 25 ) ),
	'no-sidebar'     => array( 'mods' => array( 'bloghash_sidebar_position' => 'no-sidebar', 'bloghash_single_post_sidebar_position' => 'no-sidebar' ) ),
	'boxed'          => array( 'mods' => array( 'bloghash_site_layout' => 'boxed', 'bloghash_container_width' => 1200 ) ),
	'top-bar'        => array( 'mods' => array( 'bloghash_top_bar_enable' => true ) ),
	'sections-off'   => array(
		'mods' => array(
			'bloghash_enable_hero'   => false,
			'bloghash_enable_ticker' => false,
			'bloghash_enable_pyml'   => false,
		),
	),
	'featured-links' => array(
		'mods' => array(
			'bloghash_enable_featured_links' => true,
			'bloghash_featured_links'        => array(
				array( 'link' => array( 'url' => 'https://example.com/a', 'title' => 'First & one', 'target' => '_blank' ), 'image' => array( 'id' => 611 ) ),
				array( 'link' => array( 'url' => 'https://example.com/b', 'title' => 'Second', 'target' => '' ), 'image' => array( 'id' => 611 ) ),
				array( 'link' => '', 'image' => array() ),
			),
		),
	),
	'ad-banner'      => array( 'mods' => array( 'bloghash_ad_widgets' => $bh_ad( array( 'before_header', 'after_footer', 'before_post_content' ) ) ) ),
	'related'        => array( 'mods' => array( 'bloghash_related_posts_enable' => true, 'bloghash_related_posts' => true ) ),
	'single-off'     => array(
		'mods' => array(
			'bloghash_single_post_elements'      => array( 'thumb' => false, 'category' => false, 'tags' => false, 'last-updated' => false, 'about-author' => false, 'prev-next-post' => false ),
			'bloghash_single_post_meta_elements' => array( 'author' => false, 'date' => true, 'comments' => false, 'category' => true ),
			'bloghash_single_title_position'     => 'in-page-header',
			'bloghash_single_toggle_comments'    => true,
		),
	),
	'blog-meta'      => array(
		'mods' => array(
			'bloghash_blog_entry_meta_elements'  => array( 'author' => true, 'date' => true, 'category' => true, 'tag' => true, 'comments' => true ),
			'bloghash_excerpt_length'            => 10,
			'bloghash_excerpt_more'              => ' [more]',
			'bloghash_blog_horizontal_read_more' => true,
			'bloghash_blog_heading'              => 'Latest <em>posts</em>',
		),
	),
	'misc'           => array(
		'mods' => array(
			'bloghash_preloader'        => true,
			'bloghash_cursor_dot'       => true,
			'bloghash_scroll_top'       => false,
			'bloghash_display_tagline'  => true,
			'bloghash_body_animation'   => '0',
			'bloghash_sticky_header'    => true,
			'bloghash_enable_copyright' => false,
		),
	),
	'footer-off'     => array( 'mods' => array( 'bloghash_enable_footer' => false, 'bloghash_page_header_enable' => false, 'bloghash_breadcrumbs_enable' => false ) ),
	'breadcrumbs'    => array( 'mods' => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_alignment' => 'center' ) ),
	'widgets'        => array( 'options' => $bh_widgets ),
	'logo'           => array( 'mods' => array( 'custom_logo' => 611 ) ),
	'menus'          => array( 'mods' => array( 'nav_menu_locations' => array( 'bloghash-primary' => 183 ) ) ),
	'front-crumbs'   => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'show_on_front' => 'page', 'page_on_front' => 146, 'page_for_posts' => 155 ),
	),
	'crumbs-pretty'  => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'permalink_structure' => '/%category%/%postname%/' ),
		'filters' => array( 'redirect_canonical' => false ),
	),
	'admin'          => array(
		'mods'    => array(
			'bloghash_top_bar_enable'    => true,
			'bloghash_top_bar_widgets'   => array( array( 'classname' => 'bloghash_customizer_widget_nav', 'type' => 'nav', 'values' => array( 'menu' => '', 'location' => 'left', 'visibility' => 'all' ) ) ),
			'bloghash_copyright_widgets' => array( array( 'classname' => 'bloghash_customizer_widget_nav', 'type' => 'nav', 'values' => array( 'menu' => '', 'location' => 'start', 'visibility' => 'all' ) ) ),
		),
		'options' => array( 'sidebars_widgets' => array( 'wp_inactive_widgets' => array(), 'array_version' => 3 ) ),
		'filters' => array( 'determine_current_user' => 1, 'show_admin_bar' => false ),
	),
	'css-more'       => array(
		'mods' => array(
			'bloghash_blog_zig_zag'                  => true,
			'bloghash_header_layout'                 => 'layout-3',
			'bloghash_header_text_color'             => array( 'text-color' => '#333333', 'link-color' => '#111111', 'link-hover-color' => '#ff0000' ),
			'bloghash_main_nav_font_color'           => array( 'link-color' => '#222222', 'link-hover-color' => '#00ff00' ),
			'bloghash_footer_border'                 => array( 'border-top-width' => 2, 'border-bottom-width' => 3, 'border-color' => '#cccccc', 'border-style' => 'dashed' ),
			'bloghash_page_header_text_color'        => array( 'text-color' => '#101010', 'link-color' => '#202020', 'link-hover-color' => '#303030' ),
			'bloghash_page_header_background'        => array( 'background-type' => 'gradient', 'gradient-color-1' => '#ff0000', 'gradient-color-1-location' => 10, 'gradient-color-2' => '#0000ff', 'gradient-color-2-location' => 90, 'gradient-type' => 'radial', 'gradient-position' => 'center center', 'gradient-linear-angle' => 45 ),
			'bloghash_single_content_width'          => 'narrow',
			'bloghash_primary_button_bg_color'       => '#123456',
			'bloghash_primary_button_hover_bg_color' => '#654321',
			'bloghash_text_button_hover_text_color'  => '#abcdef',
			'background_color'                       => '222222',
			'bloghash_body_font'                     => array( 'font-family' => 'default', 'font-weight' => 400, 'font-style' => 'italic', 'text-transform' => 'uppercase', 'text-decoration' => 'underline', 'letter-spacing' => '0.5', 'letter-spacing-unit' => 'px', 'font-size-desktop' => '1.6', 'font-size-tablet' => '1.5', 'font-size-mobile' => '1.4', 'font-size-unit' => 'rem', 'line-height-desktop' => '1.7', 'line-height-tablet' => '1.6', 'line-height-mobile' => '1.5' ),
		),
	),
	'css-image'      => array(
		'mods' => array(
			'bloghash_header_layout'          => 'layout-4',
			'bloghash_page_header_background' => array( 'background-type' => 'image', 'background-image' => 'http://example.com/a.jpg', 'background-color-overlay' => 'rgba(0,0,0,0.5)', 'background-size' => 'cover', 'background-attachment' => 'fixed', 'background-position-x' => 50, 'background-position-y' => 40, 'background-repeat' => 'no-repeat' ),
			'bloghash_tsp_header'             => true,
		),
	),
	'css-l6'         => array(
		'mods' => array(
			'bloghash_header_layout'          => 'layout-6',
			'bloghash_page_header_background' => array( 'background-type' => 'gradient', 'gradient-color-1' => '#ff0000', 'gradient-color-1-location' => 0, 'gradient-color-2' => '#0000ff', 'gradient-color-2-location' => 100, 'gradient-type' => 'linear', 'gradient-linear-angle' => 45 ),
		),
	),
	'archive-ads'    => array( 'mods' => array( 'bloghash_ad_widgets' => $bh_ad( array( 'random_post_archives' ) ) ) ),
	'slugs'          => array(
		'mods' => array(
			'bloghash_ticker_category'       => 'uncategorized',
			'bloghash_hero_slider_category'  => 'Uncategorized, 1',
			'bloghash_pyml_category'         => array( 'uncategorized', 'no-such-category' ),
			'bloghash_popular_post_post'     => 'sample-page',
			'bloghash_popular_post_category' => '1',
		),
	),
	'nav-widgets'    => array( 'mods' => $bh_nav_widgets ),
	'nav-admin'      => array(
		'mods'    => $bh_nav_widgets,
		'filters' => array( 'determine_current_user' => 1, 'show_admin_bar' => false ),
	),
	'layout-more'    => array(
		'mods'    => array(
			'bloghash_header_container_width'      => 'full-width',
			'bloghash_top_bar_enable'              => true,
			'bloghash_top_bar_container_width'     => 'full-width',
			'bloghash_top_bar_visibility'          => 'hide-mobile',
			'bloghash_copyright_visibility'        => 'hide-tablet',
			'bloghash_footer_widgets_align_center' => true,
			'bloghash_enable_cursor_dot'           => true,
			'bloghash_pyml_container'              => 'full-width',
			'bloghash_blog_masonry'                => true,
			'bloghash_blog_layout'                 => 'blog-vertical',
			'bloghash_blog_layout_column'          => 4,
			'bloghash_blog_card_border'            => false,
			'background_color'                     => '1a1a1a',
			'bloghash_main_nav_mobile_label'       => 'Open <b>menu</b>',
			'bloghash_main_nav_sub_indicators'     => false,
			'bloghash_related_posts_enable'        => true,
			'bloghash_related_post_number'         => 0,
			'bloghash_scroll_top_visibility'       => 'hide-mobile',
			'bloghash_footer_visibility'           => 'hide-tablet',
			'bloghash_preloader'                   => true,
			'bloghash_preloader_visibility'        => 'hide-mobile',
			'bloghash_display_tagline'             => true,
			'nav_menu_locations'                   => array( 'bloghash-primary' => 183 ),
			'bloghash_header_widgets'              => array(
				array( 'classname' => 'bloghash_customizer_widget_button', 'type' => 'button', 'values' => array( 'text' => '', 'url' => 'https://example.com/?a=1&b=2', 'target' => '_blank', 'location' => 'right', 'visibility' => 'all' ) ),
				array( 'classname' => 'bloghash_customizer_widget_darkmode', 'type' => 'darkmode', 'values' => array( 'location' => 'right', 'visibility' => 'hide-mobile' ) ),
				array( 'classname' => 'bloghash_customizer_widget_none', 'type' => 'none', 'values' => array( 'location' => 'left', 'visibility' => 'all' ) ),
				array( 'classname' => 'bloghash_customizer_widget_button', 'type' => 'button', 'values' => array( 'text' => 'Go <b>now</b>', 'url' => '#', 'style' => 'btn-outline', 'location' => 'left', 'visibility' => 'all' ) ),
			),
			'bloghash_tsp_header'                  => true,
			'bloghash_tsp_header_disable_on'       => array( 'search', 'archive', 404 ),
			'bloghash_tsp_header_font_color'       => array( 'text-color' => '#eeeeee', 'link-color' => '#dddddd', 'link-hover-color' => '#cccccc' ),
			'bloghash_breadcrumbs_position'        => 'below-header',
			'bloghash_breadcrumbs_spacing'         => array( 'top' => 5, 'bottom' => 0, 'unit' => 'em' ),
			'bloghash_breadcrumbs_text_color'      => array( 'text-color' => '#111111', 'link-color' => '#222222', 'link-hover-color' => '#333333' ),
		),
		'options' => $bh_widgets + array( 'blogdescription' => 'Just a <b>test</b> & site' ),
		'filters' => array( 'wp_is_mobile' => true ),
	),
	'logo-more'      => array( 'mods' => array( 'custom_logo' => 616, 'bloghash_logo_default_retina' => array( 'background-image-id' => 611 ) ) ),
	'title-filter'   => array( 'filters' => array( 'bloghash_page_header_title' => '' ) ),
	'fullwidth'      => array( 'meta' => array( '_wp_page_template' => 'page-templates/template-bloghash-fullwidth.php' ) ),
	'meta-off'       => array(
		'mods' => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'meta' => array( 'bloghash_disable_breadcrumbs' => '1', 'bloghash_disable_thumbnail' => '1', 'bloghash_disable_page_title' => '1', 'bloghash_transparent_header' => 'enable' ),
	),
	'tsp-off'        => array(
		'mods' => array( 'bloghash_tsp_header' => true ),
		'meta' => array( 'bloghash_transparent_header' => 'disable' ),
	),
	'paged'          => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'posts_per_page' => 1 ),
	),
	'paged-pretty'   => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'posts_per_page' => 1, 'permalink_structure' => '/%year%/%monthnum%/%day%/%postname%/' ),
		'filters' => array( 'redirect_canonical' => false ),
	),
	'front-paged'    => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'show_on_front' => 'page', 'page_on_front' => 146, 'page_for_posts' => 155, 'posts_per_page' => 1 ),
	),
	'attachment'     => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'wp_attachment_pages_enabled' => '1' ),
	),
	'attachment-pretty' => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'wp_attachment_pages_enabled' => '1', 'permalink_structure' => '/%category%/%postname%/' ),
		'filters' => array( 'redirect_canonical' => false ),
	),
	'page-archive'   => array(
		'mods'       => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'types'      => array(
			'page' => array(
				'has_archive'        => 'pages-archive',
				'publicly_queryable' => true,
				'rewrite'            => array( 'slug' => 'p/%year%/%monthnum%/%day%/%author%', 'with_front' => true ),
				'labels'             => array( 'name' => 'Pages', 'archive_title' => 'All the pages' ),
			),
		),
		'taxonomies' => array( 'post_format' => array( 'rewrite' => array( 'slug' => 'pages-archive/type', 'with_front' => true ) ) ),
	),
	'page-archive-2' => array(
		'mods'       => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'taxonomies' => array( 'post_format' => array( 'rewrite' => array( 'slug' => 'level-1', 'with_front' => false ) ) ),
	),
	'page-archive-3' => array(
		'mods'       => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'taxonomies' => array( 'post_format' => array( 'rewrite' => array( 'slug' => 'level-1/type', 'with_front' => false ) ) ),
	),
	'archive-ads-more' => array(
		'mods' => array(
			'bloghash_ad_widgets' => array(
				array( 'classname' => 'bloghash_customizer_widget_advertisements', 'type' => 'advertisements', 'values' => array( 'image_id' => 611, 'url' => '', 'target' => '_self', 'display_area' => array( 'random_post_archives' ), 'visibility' => 'all' ) ),
				array( 'classname' => 'bloghash_customizer_widget_advertisements', 'type' => 'advertisements', 'values' => array( 'image_id' => 611, 'url' => 'https://example.com/b', 'target' => '_self', 'display_area' => array( 'random_post_archives', 'before_header' ), 'visibility' => 'hide-mobile' ) ),
				array( 'classname' => 'bloghash_customizer_widget_advertisements', 'type' => 'advertisements', 'values' => array( 'image_id' => 611, 'url' => 'https://example.com/c', 'target' => '_blank', 'display_area' => array( 'random_post_archives' ), 'visibility' => '' ) ),
				array( 'classname' => 'bloghash_customizer_widget_text', 'type' => 'text', 'values' => array( 'content' => 'Not an ad', 'display_area' => array( 'before_header' ) ) ),
			),
		),
	),
	'crumbs-postname' => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'permalink_structure' => '/%postname%/' ),
		'filters' => array( 'redirect_canonical' => false ),
	),
	'comments-paged' => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'options' => array( 'page_comments' => '1', 'comments_per_page' => 5 ),
	),
	'empty'          => array(
		'mods'    => array( 'bloghash_breadcrumbs_position' => 'below-header', 'bloghash_breadcrumbs_hide_on' => array() ),
		'filters' => array( 'posts_pre_query' => array(), 'determine_current_user' => 1, 'show_admin_bar' => false ),
	),
);
