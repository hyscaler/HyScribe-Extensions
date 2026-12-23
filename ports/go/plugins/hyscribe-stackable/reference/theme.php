<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// What Stackable 3.20.5 reads from the active theme, with <stylesheet> and
// <template> active by filter, as one Go map entry for stk/themes_gen.go:
// the block style inheritance CSS, the preset slugs of the preset controls,
// $content_width, the theme's fonts and the body class of its compatibility.
//   php theme.php <stylesheet> <template> [none]
// With "none", the entry "" for a theme Stackable knows nothing of: core's
// presets alone.
// Run in the PHP oracle with Stackable active; it writes nothing.

$stylesheet = $argv[1];
$template   = $argv[2];
$GLOBALS['wp_filter'] = array(
	'pre_option_stylesheet' => array( 10 => array( array( 'function' => function () use ( $stylesheet ) { return $stylesheet; }, 'accepted_args' => 1 ) ) ),
	'pre_option_template'   => array( 10 => array( array( 'function' => function () use ( $template ) { return $template; }, 'accepted_args' => 1 ) ) ),
	'pre_transient_stackable_block_style_inheritance_hash' => array( 10 => array( array( 'function' => function () { return 'none'; }, 'accepted_args' => 1 ) ) ),
);
define( 'WP_USE_THEMES', false );
require '/var/www/html/wp-load.php';

// The transients it caches the CSS in are rolled back: the oracle only reads.
global $wpdb;
$wpdb->query( 'START TRANSACTION' );
remove_all_filters( 'stackable_frontend_css' );
$inheritance = ( new Stackable_Block_Style_Inheritance() )->add_block_style_inheritance( '' );
$wpdb->query( 'ROLLBACK' );

function stk_go( $s ) {
	return '"' . addcslashes( (string) $s, "\\\"\n\r\t" ) . '"';
}

$none          = 'none' === ( $argv[3] ?? '' );
$theme_presets = $none ? array() : WP_Theme_JSON_Resolver::get_theme_data()->get_settings();
$default_presets = WP_Theme_JSON_Resolver::get_core_data()->get_settings();
$mapping         = Stackable_Size_And_Spacing_Preset_Controls::PRESET_MAPPING;
$get             = function ( $array, $keys ) {
	foreach ( $keys as $key ) {
		$array = $array[ $key ] ?? null;
	}
	return $array;
};
$presets = array();
foreach ( $mapping as $key => $value ) {
	$list = $get( $theme_presets, $value['settings'] )['theme'] ?? null;
	if ( empty( $list ) ) {
		$list = $get( $default_presets, $value['settings'] )['default'] ?? null;
	}
	$slugs = array();
	foreach ( (array) $list as $preset ) {
		$slugs[] = stk_go( $preset['slug'] );
	}
	if ( $slugs ) {
		$presets[] = stk_go( $key ) . ': {' . implode( ', ', $slugs ) . '}';
	}
}

$fonts = array();
if ( ! $none && method_exists( 'WP_Font_Face_Resolver', 'get_fonts_from_theme_json' ) ) {
	foreach ( WP_Font_Face_Resolver::get_fonts_from_theme_json() as $value ) {
		$fonts[] = stk_go( $value[0]['font-family'] );
	}
}

global $content_width;
$body = ( new Stackable_Init() )->add_body_class_theme_compatibility( array() );
if ( $none ) {
	list( $stylesheet, $inheritance, $content_width, $body ) = array( '', '', 0, array() );
}

echo "\t" . stk_go( $stylesheet ) . ": {\n";
echo "\t\tInheritance: " . stk_go( $inheritance ) . ",\n";
echo "\t\tPresets: ThemePresets{" . implode( ', ', $presets ) . "},\n";
echo "\t\tContentWidth: " . (int) ( $content_width ?? 0 ) . ",\n";
echo "\t\tFonts: []string{" . implode( ', ', $fonts ) . "},\n";
echo "\t\tBodyClass: " . stk_go( $body[0] ?? '' ) . ",\n";
echo "\t},\n";
