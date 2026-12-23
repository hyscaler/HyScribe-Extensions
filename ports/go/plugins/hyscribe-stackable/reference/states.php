<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// The states golden.sh records each fixture page in: the active theme, the
// user agent and Stackable's options, each over the plugin's defaults.

$colors = array(
	array(
		array( 'name' => 'Brand', 'slug' => 'stk-global-color-brand', 'color' => '#0055aa', 'rgb' => '0, 85, 170' ),
		array( 'name' => 'Accent Two', 'slug' => 'stk-global-color-accent', 'color' => 'rgba(255, 0, 0, 0.5)', 'rgb' => '255, 0, 0' ),
		array( 'name' => 'No slug', 'color' => '#111111', 'rgb' => '17, 17, 17' ),
		'not a color',
		array( 'name' => 'Empty', 'slug' => 'stk-global-color-empty', 'color' => '', 'rgb' => '' ),
	),
	'not a palette',
);
$typography = array(
	array(
		'h1' => array( 'fontFamily' => 'Roboto', 'fontSize' => 48, 'tabletFontSize' => 36, 'mobileFontSize' => 2.5, 'mobileFontSizeUnit' => 'em', 'fontWeight' => '700', 'lineHeight' => 1.2, 'letterSpacing' => 1, 'textTransform' => 'uppercase' ),
		'h3' => array( 'fontFamily' => 'serif', 'fontSize' => 60 ),
		'p'  => array( 'fontFamily' => 'Open Sans', 'fontSize' => 17, 'lineHeight' => 1.6, 'lineHeightUnit' => 'em', 'tabletLineHeight' => 1.5 ),
		'.stk-subtitle' => array( 'fontStyle' => 'italic', 'fontSize' => -1 ),
	),
);
$firefox = 'Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0';

return array(
	'default'    => array(),
	'tt1'        => array( 'theme' => 'twentytwentyone' ),
	'tt4'        => array( 'theme' => 'twentytwentyfour' ),
	'hello'      => array( 'theme' => 'hello-elementor' ),
	'no-optimize' => array( 'options' => array( 'stackable_optimize_inline_css' => '' ) ),
	'global'     => array(
		'options' => array(
			'stackable_global_colors'                => $colors,
			'stackable_global_typography'            => $typography,
			'stackable_global_spacing_and_borders'   => array(
				'block-margin-bottom' => array( 'desktop' => 30, 'tablet' => 20, 'mobile' => 1.5, 'mobileUnit' => 'em' ),
				'container-padding'   => array( 'desktop' => array( 'top' => 10, 'bottom' => 12 ), 'desktopUnit' => 'px' ),
				'container-border-radius' => array( 'desktop' => 8, 'desktopHover' => 12 ),
			),
			'stackable_global_buttons_and_icons'     => array(
				'button-background-color' => array( 'desktop' => 'rgba(10, 20, 30, 0.4)', 'desktopHover' => '#222222' ),
				'icon-size'               => array( 'desktop' => 40, 'tablet' => '2', 'tabletUnit' => 'rem' ),
				'button-padding'          => array( 'desktop' => array( 'left' => 20, 'right' => 20 ) ),
				'button-box-shadow'       => array( 'desktop' => '0 0 2px rgba(0, 0, 0, 0.5)' ),
			),
			'stackable_global_custom_preset_controls' => array(
				'fontSizes'    => array( array( 'name' => 'Huge', 'slug' => 'huge', 'size' => '4rem' ), array( 'name' => 'Small', 'slug' => 'small', 'size' => '12px' ) ),
				'borderRadius' => array( array( 'name' => 'Round', 'slug' => 'round', 'size' => '24px' ) ),
			),
			'stackable_global_block_styles'          => array(
				'stackable/heading' => array( array( 'slug' => 'fancy', 'name' => 'Fancy', 'saveCss' => '.stk-block-heading.is-style-fancy{color:red}' ) ),
			),
			'stackable_block_default_width'          => '640',
			'stackable_block_wide_width'             => '1100px',
		),
	),
	'typography-all' => array(
		'options' => array(
			'stackable_global_typography'          => $typography,
			'stackable_global_typography_apply_to' => 'blocks-all',
			'stackable_global_force_typography'    => '1',
			'stackable_is_apply_body_to_html'      => '1',
		),
	),
	'typography-stackable' => array(
		'options' => array(
			'stackable_global_typography'          => $typography,
			'stackable_global_typography_apply_to' => 'blocks-stackable',
		),
	),
	'native-colors' => array(
		'options' => array(
			'stackable_global_colors'                       => $colors,
			'stackable_global_colors_native_compatibility' => '1',
		),
	),
	'breakpoints' => array( 'options' => array( 'stackable_dynamic_breakpoints' => array( 'tablet' => 900, 'mobile' => 600 ) ) ),
	'no-inheritance' => array( 'options' => array( 'stackable_disable_block_style_inheritance' => '1' ) ),
	'map-key'    => array( 'options' => array( 'stackable_google_maps_api_key' => 'AIza-test-key' ) ),
	'zone'       => array( 'options' => array( 'gmt_offset' => '5.5', 'date_format' => 'Y-m-d' ) ),
	'firefox'    => array( 'ua' => $firefox ),
	'safari15'   => array( 'ua' => 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/15.2 Safari/605.1.15' ),
	'iphone'     => array( 'ua' => 'Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Mobile/15E148 Safari/604.1' ),
	'edge18'     => array( 'ua' => 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/70.0.3538.102 Safari/537.36 Edge/18.19582' ),
);
