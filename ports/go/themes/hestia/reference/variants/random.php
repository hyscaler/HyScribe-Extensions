<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Random settings, the same on every run (a fixed seed): random-01 to
// random-24 draw each theme mod below from its choices.

$hes_choices = array(
	'hestia_header_alignment'          => array( 'left', 'center', 'right' ),
	'hestia_header_layout'             => array( 'default', 'no-content', 'classic-blog' ),
	'hestia_navbar_transparent'        => array( true, false ),
	'hestia_navbar_sticky'             => array( true, false ),
	'hestia_full_screen_menu'          => array( true, false ),
	'hestia_search_in_menu'            => array( true, false ),
	'hestia_top_bar_hide'              => array( true, false ),
	'hestia_top_bar_alignment'         => array( 'left', 'right' ),
	'accent_color'                     => array( '#e91e63', '#2196f3', '#4caf50', 'rgba(10,20,30,0.5)', '' ),
	'hestia_header_gradient_color'     => array( '#a81d84', '#ff9800', '#000000', '' ),
	'background_color'                 => array( 'E5E5E5', 'ffffff', '333333' ),
	'hestia_headings_font'             => array( false, 'Roboto Slab', 'Lato', 'Merriweather', 'Georgia, serif' ),
	'hestia_body_font'                 => array( false, 'Roboto', 'Open Sans', 'Arial, sans-serif' ),
	'hestia_font_subsets'              => array( array( 'latin' ), array( 'latin', 'latin-ext' ), array( 'cyrillic' ) ),
	'hestia_header_titles_fs'          => array( '0', '7', '{"desktop":3,"tablet":-4,"mobile":10}' ),
	'hestia_post_page_content_fs'      => array( '0', '-2', '{"desktop":5,"tablet":2,"mobile":-1}' ),
	'hestia_section_primary_headings_fs' => array( '0', '{"desktop":-10,"tablet":3,"mobile":4}' ),
	'hestia_big_title_fs'              => array( '0', '{"desktop":20,"tablet":0,"mobile":-5}' ),
	'hestia_buttons_border_radius'     => array( 0, 3, 25 ),
	'hestia_blog_sidebar_layout'       => array( 'full-width', 'sidebar-left', 'sidebar-right' ),
	'hestia_page_sidebar_layout'       => array( 'full-width', 'sidebar-left', 'sidebar-right' ),
	'hestia_sidebar_width'             => array( 25, 30, 40 ),
	'hestia_nr_footer_widgets'         => array( '1', '2', '3', '4' ),
	'hestia_copyright_alignment'       => array( 'left', 'center', 'right' ),
	'hestia_alternative_blog_layout'   => array( 'blog_normal_layout', 'blog_alternative_layout', 'blog_alternative_layout2' ),
	'hestia_grid_layout'               => array( 1, 2, 3, 4 ),
	'hestia_enable_masonry'            => array( true, false ),
	'hestia_blog_post_content_type'    => array( 'excerpt', 'content' ),
	'hestia_disable_categories'        => array( 'one', 'all', 'none' ),
	'hestia_enable_sharing_icons'      => array( true, false ),
	'hestia_enable_related_posts'      => array( true, false ),
	'hestia_enable_scroll_to_top'      => array( 0, 1 ),
	'hestia_scroll_to_top_side'        => array( 'left', 'right' ),
	'hestia_scroll_to_top_icon_type'   => array( 'icon', 'label' ),
	'hestia_scroll_to_top_label'       => array( '', 'Up' ),
	'hestia_big_title_hide'            => array( true, false ),
	'hestia_about_hide'                => array( true, false ),
	'hestia_blog_hide'                 => array( true, false ),
	'hestia_contact_hide'              => array( true, false ),
	'hestia_subscribe_hide'            => array( true, false ),
	'hestia_slider_type'               => array( 'image', 'parallax' ),
	'hestia_slider_alignment'          => array( 'left', 'center', 'right' ),
	'hestia_general_layout'            => array( 0, 1 ),
	'hestia_featured_posts_category'   => array( 0, array( 1 ) ),
);

mt_srand( 20261223 );
$hes_random = array();
for ( $hes_i = 1; $hes_i <= 24; $hes_i++ ) {
	$hes_mods = array();
	foreach ( $hes_choices as $hes_mod => $hes_values ) {
		$hes_mods[ $hes_mod ] = $hes_values[ mt_rand( 0, count( $hes_values ) - 1 ) ];
	}
	$hes_random[ sprintf( 'random-%02d', $hes_i ) ] = array( 'mods' => $hes_mods );
}
return $hes_random;
