<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes bh/data_gen.go: BlogHash's option defaults as get_defaults()
// holds them, less the colours of the categories (the port adds those
// from the site), its icons as get_svg() prints them with no arguments,
// split into the svg tag's own attributes and the rest, and the category
// of each Google font, and wp_kses_allowed_html( 'post' ), as JSON. In the PHP oracle with BlogHash active,
// from the port's folder:
//   docker exec -i <php container> php /dev/stdin < reference/data.php > bh/data_gen.go

// BlogHash active through HyScribe's reference/pages/options.php, which golden.sh adds.
$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=bloghash&stylesheet=bloghash';
$bh_hook  = fn( $fn, $n = 1 ) => array( 10 => array( array( 'function' => $fn, 'accepted_args' => $n ) ) );
$wp_filter = array(
	'pre_http_request' => $bh_hook( fn() => new WP_Error( 'bh_offline', 'offline' ) ),
);
require '/var/www/html/wp-load.php';

$flags    = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;
$go       = fn( $v ) => wp_json_encode( wp_json_encode( $v, $flags ), $flags );
$defaults = array();
foreach ( bloghash()->options->get_defaults() as $name => $value ) {
	if ( ! str_starts_with( $name, 'bloghash_category_color_' ) ) {
		$defaults[ $name ] = $value;
	}
}
$icons = array();
foreach ( array_keys( Bloghash_Icons::$icons ) as $name ) {
	$svg = bloghash()->icons->get_svg( $name );
	if ( null === $svg || ! preg_match( '/^<svg((?:\s+[^\s=>]+="[^"]*")*)\s*>(.*)$/s', $svg, $m ) ) {
		fwrite( STDERR, "icon $name: $svg\n" );
		exit( 1 );
	}
	preg_match_all( '/\s+([^\s=>]+)="([^"]*)"/', $m[1], $attrs, PREG_SET_ORDER );
	$own = array();
	foreach ( $attrs as $a ) {
		if ( 'class' !== $a[1] ) {
			$own[] = array( $a[1], $a[2] );
		}
	}
	$icons[ $name ] = array( $own, $m[2] );
}
$categories = array();
foreach ( bloghash()->fonts->get_google_fonts() as $name => $font ) {
	$categories[ $name ] = $font['category'];
}
echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n";
echo "// Written by reference/data.php from the PHP oracle.\n\n";
echo "package bh\n\n";
echo "// defaultsJSON are Bloghash_Options::get_defaults() but the categories' colours.\n";
echo 'const defaultsJSON = ', $go( (object) $defaults ), "\n\n";
echo "// iconsJSON are the icons get_svg() prints: the svg tag's attributes but its class, and what follows the tag.\n";
echo 'const iconsJSON = ', $go( (object) $icons ), "\n\n";
echo "// fontCategoriesJSON are the categories of the Google fonts of assets/fonts/google-fonts.json.\n";
echo 'const fontCategoriesJSON = ', $go( (object) $categories ), "\n";
echo "\n// postTagsJSON is wp_kses_allowed_html( 'post' ), for a host that does not serve it.\n";
echo 'const postTagsJSON = ', $go( wp_kses_allowed_html( 'post' ) ), "\n";
