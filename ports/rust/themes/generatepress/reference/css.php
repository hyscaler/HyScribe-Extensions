<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Run by reference/golden.sh in the PHP oracle with GeneratePress copied in:
// the dynamic CSS generate_enqueue_dynamic_css() adds, uncached, for
// settings drawn at random from each default's kind (the seed is fixed, so
// the cases are the same each run), with theme mods, filters, layouts and
// the text direction drawn too, one line each:
//   css<TAB>case as JSON<TAB>CSS, escaped as reference/cut.py escapes
// A case PHP throws on is left out. It only reads.
$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=generatepress&stylesheet=generatepress';
$_SERVER['HTTP_HOST']               = '127.0.0.1:8081';
define( 'WP_USE_THEMES', false );
require '/var/www/html/wp-load.php';
ini_set( 'display_errors', '0' );

$gp_case = array();
add_filter( 'pre_option_generate_settings', fn() => $GLOBALS['gp_case']['settings'] );
add_filter( 'pre_option_generate_spacing_settings', fn() => $GLOBALS['gp_case']['spacing'] );
add_filter( 'pre_option_theme_mods_generatepress', fn() => $GLOBALS['gp_case']['mods'] );
add_filter( 'generate_sidebar_layout', fn() => $GLOBALS['gp_case']['layout'], 1000 );

function gp_escape( $text ) {
	return strtr( $text, array( '\\' => '\\\\', "\t" => '\\t', "\n" => '\\n', "\r" => '\\r' ) );
}

function gp_pick( $pool ) {
	return $pool[ mt_rand( 0, count( $pool ) - 1 ) ];
}

$gp_numbers = array( '', '0', '1', '3', '16', '17', '18', '20.5', '-5', '40', '1000', '1100.5', '1e3', ' 7', '12px', 'abc', 0, 2, 40, 17.5, null, true, false );
$gp_colors  = array( '', '#fff', '#FFFFFF', '#123456', 'rgba(1,2,3,0.5)', 'var(--accent)', null, false );
$gp_words   = array(
	'', 'left-sidebar', 'right-sidebar', 'no-sidebar', 'both-sidebars', 'both-left', 'both-right', 'nav-float-left',
	'nav-float-right', 'nav-left-sidebar', 'nav-right-sidebar', 'nav-above-header', 'nav-below-header', 'center', 'left',
	'right', 'contained', 'full-width', 'enable', 'disable', 'floats', 'flexbox', 'svg', 'font', 'click', 'click-arrow',
	'hover', 'always', 'never', 'not-hover', 'one-container', 'separate-containers', 'contained-header', 'contained-nav',
	'contained-footer', 'boxes', 'uppercase', 'bold', 'italic', 'normal', '700', 'none', 'inherit', 'System Stack',
	'Arial, Helvetica, sans-serif', 'Open Sans', 'Roboto:300', 'Slabo 27px', 'Lato', 'Courier New', 'Some Font',
);
$gp_fonts   = array( '', 'System Default', 'Open Sans', 'Slabo 27px', 'My 2 Font', 'Arial', 'inherit', null );
$gp_filters = array(
	array( 'generate_mobile_media_query', '(max-width: 600px)' ),
	array( 'generate_mobile_menu_media_query', '(max-width: 900px)' ),
	array( 'generate_not_mobile_menu_media_query', '(min-width: 901px)' ),
	array( 'generate_typography_system_stack', 'Sys, sans-serif' ),
	array( 'generate_do_group_inner_container_style', false ),
	array( 'generate_do_wp_block_margin_bottom', false ),
	array( 'generate_right_sidebar_width', '20' ),
	array( 'generate_left_sidebar_width', '35' ),
	array( 'generate_right_sidebar_width', '-15' ),
	array( 'generate_navigation_location', 'nav-float-left' ),
	array( 'generate_has_inline_mobile_toggle', true ),
	array( 'generate_has_inline_mobile_toggle', false ),
	array( 'generate_enable_modal_script', true ),
	array( 'generate_typography_css_selector', 'h6' ),
	array( 'generate_base_css_output', 'base{}' ),
	array( 'generate_typography_css_output', 'type{}' ),
	array( 'generate_colors_css_output', 'colors{}' ),
	array( 'generate_spacing_css_output', 'spacing{}' ),
	array( 'generate_dynamic_css', 'all{}' ),
);
$gp_layouts = array( 'right-sidebar', 'left-sidebar', 'no-sidebar', 'both-sidebars', 'both-left', 'both-right', '' );

// Each default's kind: a number, a colour, a flag, a word or a list.
function gp_value( $key, $default ) {
	global $gp_numbers, $gp_colors, $gp_words;
	if ( is_bool( $default ) ) {
		return gp_pick( array( true, false, '', 1, '1', null ) );
	}
	if ( false !== strpos( $key, 'color' ) ) {
		return gp_pick( $gp_colors );
	}
	if ( is_numeric( $default ) || '' === $default ) {
		return gp_pick( mt_rand( 0, 3 ) ? $gp_numbers : $gp_words );
	}
	return gp_pick( mt_rand( 0, 3 ) ? $gp_words : $gp_numbers );
}

function gp_typography() {
	global $gp_fonts, $gp_numbers;
	$selectors = array( 'body', 'main-title', 'site-description', 'primary-menu-items', 'primary-sub-menu-items', 'primary-menu-toggle', 'buttons', 'all-headings', 'single-content-title', 'archive-content-title', 'top-bar', 'widget-titles', 'footer', 'h2', 'custom' );
	$fields    = array( 'fontWeight', 'textTransform', 'textDecoration', 'fontStyle', 'fontSize', 'fontSizeTablet', 'fontSizeMobile', 'fontSizeUnit', 'lineHeight', 'lineHeightTablet', 'lineHeightMobile', 'lineHeightUnit', 'letterSpacing', 'letterSpacingTablet', 'letterSpacingMobile', 'letterSpacingUnit', 'marginBottom', 'marginBottomTablet', 'marginBottomMobile', 'marginBottomUnit' );
	$list      = array();
	for ( $n = mt_rand( 0, 4 ); $n > 0; $n-- ) {
		$item = array(
			'selector'       => gp_pick( $selectors ),
			'customSelector' => '.custom',
			'module'         => gp_pick( array( 'core', 'core', 'core', 'premium' ) ),
			'fontFamily'     => gp_pick( $gp_fonts ),
		);
		foreach ( $fields as $field ) {
			if ( mt_rand( 0, 2 ) ) {
				$item[ $field ] = gp_pick( array_merge( $gp_numbers, array( 'em', 'px', 'bold', 'uppercase' ) ) );
			}
		}
		$list[] = $item;
	}
	return $list;
}

function gp_font_manager() {
	$list = array();
	for ( $n = mt_rand( 0, 3 ); $n > 0; $n-- ) {
		$list[] = array(
			'fontFamily'         => gp_pick( array( 'Open Sans', 'Slabo 27px', 'My 2 Font', 'Other' ) ),
			'googleFont'         => gp_pick( array( true, false, '' ) ),
			'googleFontCategory' => gp_pick( array( 'serif', 'sans-serif', '' ) ),
		);
	}
	return $list;
}

function gp_global_colors() {
	$list = array();
	for ( $n = mt_rand( 0, 4 ); $n > 0; $n-- ) {
		$list[] = array(
			'name'  => 'Color ' . $n,
			'slug'  => gp_pick( array( 'one', 'two', '' ) ),
			'color' => gp_pick( array( '#111111', 'rgba(0,0,0,0.5)', '' ) ),
		);
	}
	return $list;
}

$gp_main    = array_merge( generate_get_defaults(), generate_get_color_defaults(), generate_get_default_fonts() );
$gp_spacing = generate_spacing_get_defaults();
$gp_cases   = array(
	array(),
	array( 'settings' => array( 'use_dynamic_typography' => true ) ),
	array( 'settings' => array( 'structure' => 'floats' ) ),
	array( 'rtl' => true ),
	array( 'settings' => array( 'use_dynamic_typography' => false, 'font_body' => 'Roboto:400,700', 'font_site_title' => 'Open Sans:300', 'font_navigation' => 'System Stack', 'font_buttons' => 'Courier New', 'font_heading_1' => 'Comic Sans MS' ), 'mods' => array( 'font_body_category' => 'serif', 'font_buttons_category' => 'serif', 'font_site_title_category' => '' ) ),
	array( 'settings' => array( 'structure' => 'flexbox', 'nav_position_setting' => 'nav-float-left', 'header_alignment_setting' => 'center', 'nav_drop_point' => '900' ) ),
	array( 'settings' => array( 'container_width' => '9007199254740993' ) ),
	array( 'spacing' => array( 'widget_top' => '40px', 'widget_right' => '40', 'widget_bottom' => '40', 'widget_left' => '40' ) ),
	array( 'settings' => array( 'structure' => 'floats' ), 'spacing' => array( 'widget_top' => '40px', 'widget_right' => '40', 'widget_bottom' => '40', 'widget_left' => '40' ) ),
	array( 'settings' => array( 'container_width' => '9223372036854775807' ) ),
	array( 'settings' => array( 'structure' => 'floats' ), 'spacing' => array( 'widget_top' => array(), 'widget_right' => '40', 'widget_bottom' => '40', 'widget_left' => '40' ) ),
	array(
		'settings' => array(
			'use_dynamic_typography' => true,
			'typography'             => array( array( 'selector' => 'body', 'fontSize' => '17' ), array( 'selector' => 'custom', 'module' => 'core' ) ),
		),
	),
);
// Every legacy font size empty, and then null.
foreach ( array( '', null ) as $gp_empty ) {
	$gp_sizes = array();
	foreach ( array_merge( generate_get_default_fonts(), generate_get_defaults() ) as $key => $value ) {
		if ( false !== strpos( $key, 'font_size' ) ) {
			$gp_sizes[ $key ] = $gp_empty;
		}
	}
	$gp_cases[] = array( 'settings' => array( 'use_dynamic_typography' => false ) + $gp_sizes );
}
mt_srand( 4242 );
for ( $n = 0; $n < 400; $n++ ) {
	$case = array( 'settings' => array(), 'spacing' => array() );
	foreach ( array_rand( $gp_main, mt_rand( 2, 40 ) ) as $key ) {
		$case['settings'][ $key ] = is_array( $gp_main[ $key ] ) ? array() : gp_value( $key, $gp_main[ $key ] );
	}
	foreach ( array_rand( $gp_spacing, mt_rand( 2, 30 ) ) as $key ) {
		$case['spacing'][ $key ] = gp_value( $key, $gp_spacing[ $key ] );
	}
	$case['settings']['structure'] = gp_pick( array( 'flexbox', 'flexbox', 'floats' ) );
	if ( mt_rand( 0, 1 ) ) {
		$case['settings']['use_dynamic_typography'] = true;
		$case['settings']['typography']             = gp_typography();
		$case['settings']['font_manager']           = gp_font_manager();
	}
	if ( mt_rand( 0, 3 ) === 0 ) {
		$case['settings']['global_colors'] = gp_global_colors();
	}
	if ( mt_rand( 0, 3 ) === 0 ) {
		$case['mods'] = array( 'font_body_category' => 'serif', 'font_heading_1_category' => '' );
	}
	$case['layout'] = gp_pick( $gp_layouts );
	$case['rtl']    = mt_rand( 0, 5 ) === 0;
	$filters        = array();
	foreach ( $gp_filters as $filter ) {
		if ( mt_rand( 0, 9 ) === 0 ) {
			$filters[] = $filter;
		}
	}
	$case['filters'] = $filters;
	$gp_cases[]      = $case;
}

foreach ( $gp_cases as $case ) {
	$case            += array( 'settings' => array(), 'spacing' => array(), 'mods' => array(), 'filters' => array(), 'layout' => 'right-sidebar', 'rtl' => false );
	$GLOBALS['gp_case'] = $case;
	$GLOBALS['wp_locale']->text_direction = $case['rtl'] ? 'rtl' : 'ltr';
	$added = array();
	foreach ( $case['filters'] as $filter ) {
		$value   = $filter[1];
		$added[] = array( $filter[0], fn() => $value );
		add_filter( $filter[0], end( $added )[1], 1000 );
	}
	try {
		$css = wp_strip_all_tags( generate_get_dynamic_css() . generate_no_cache_dynamic_css() );
		echo "css\t" . wp_json_encode( $case ) . "\t" . gp_escape( $css ) . "\n";
	} catch ( Throwable $error ) {
		unset( $error );
	}
	foreach ( $added as $filter ) {
		remove_filter( $filter[0], $filter[1], 1000 );
	}
}
