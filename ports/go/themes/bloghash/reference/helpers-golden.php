<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// BlogHash's helpers and the PHP and WordPress functions the port has its
// own copy of, over set cases and random ones (a fixed seed), with BlogHash
// active: function, the arguments as JSON and the answer as JSON, each in
// hex, by tabs. In the oracle, after golden.sh has put the theme in:
//   docker exec -i <php container> php < reference/helpers-golden.php > tests/golden/helpers.tsv

$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=bloghash&stylesheet=bloghash';
$_SERVER['HTTP_HOST']               = '127.0.0.1:8081';
$_SERVER['REQUEST_URI']             = '/';
define( 'WP_USE_THEMES', false );
require '/var/www/html/wp-load.php';
if ( ! function_exists( 'bloghash_sanitize_color' ) ) {
	require_once get_template_directory() . '/inc/customizer/customizer-callbacks.php';
}

// A call PHP stops on with an error answers "error".
function bh_row( $fn, ...$args ) {
	try {
		$out = call_user_func_array( $fn, $args );
	} catch ( Throwable $e ) {
		$out = 'error';
	}
	echo bin2hex( is_string( $fn ) ? $fn : $fn[1] ), "\t", bin2hex( wp_json_encode( $args ) ), "\t", bin2hex( wp_json_encode( $out ) ), "\n";
}

mt_srand( 20261224 );
$bh_pick = fn( $chars, $n ) => implode( '', array_map( fn() => $chars[ mt_rand( 0, strlen( $chars ) - 1 ) ], range( 1, $n ) ) );

$colors = array( '', '#fff', 'fff', '#FFFFFF', '#F43676', 'f43676', '#12345', '#1234567', 'rgba(1,2,3,0.5)', 'rgba(244, 54, 118, .1)', 'rgb(10,20,30)', 'rgba(1,2)', 'red', '#ggg', '#abc', '  #abc', '#000000', 'rgba(0,0,0,1e1000', 'rgba(0,0,0,INF)' );
for ( $i = 0; $i < 20; $i++ ) {
	$colors[] = ( mt_rand( 0, 1 ) ? '#' : '' ) . $bh_pick( '0123456789abcdefABCDEFxz', mt_rand( 0, 8 ) );
}
foreach ( $colors as $c ) {
	bh_row( 'bloghash_hex2rgba', $c );
	bh_row( 'bloghash_hex2rgba', $c, 0.27 );
	bh_row( 'bloghash_rgba2hex', $c );
	bh_row( 'bloghash_luminance', $c, 0.2 );
	bh_row( 'bloghash_luminance', $c, -0.3 );
	bh_row( 'bloghash_is_light_color', $c );
	bh_row( 'bloghash_sanitize_color', $c );
}

$minify = new ReflectionMethod( 'Bloghash_Dynamic_Styles', 'minify' );
$css    = array(
	'',
	'a { color: #ffffff; margin: 0px 0.5em; }',
	"/* note */ .a{padding:0.0px;}\n\n.b { border : 0em ; }",
	'/*! keep */ x{y:0;} /** doc */ /* drop */ z{w:#aabbcc;}',
	"@media (min-width: 769px){\n\t.x{ font-size: 0.75rem ; }\n}",
	'.a , .b > .c ~ .d + .e { top : -0.5px ; }',
);
for ( $i = 0; $i < 30; $i++ ) {
	$css[] = $bh_pick( " \t\n{};:,>~+./*!#0123456789abcdefpxem-", mt_rand( 0, 40 ) );
}
foreach ( $css as $c ) {
	try {
		$out = $minify->invoke( Bloghash_Dynamic_Styles::instance(), $c );
	} catch ( Throwable $e ) {
		$out = 'error';
	}
	echo bin2hex( 'minify' ), "\t", bin2hex( wp_json_encode( array( $c ) ) ), "\t", bin2hex( wp_json_encode( $out ) ), "\n";
}

foreach ( array( 'basic', 'button', 'span', 'icon', 'svg', 'post', 'other' ) as $type ) {
	bh_row( 'bloghash_get_allowed_html_tags', $type );
}

foreach ( array( 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, -1 ) as $n ) {
	bh_row( 'bloghash_template_part_column_classes', $n );
}

foreach ( array( 'search', 'chevron-down', 'facebook', 'external-link', 'arrow-up', 'calendar', 'no-such-icon' ) as $icon ) {
	foreach ( array( array(), array( 'aria-hidden' => 'true' ), array( 'class' => 'bottom-icon', 'aria-hidden' => 'true' ), array( 'aria-label' => 'Search' ) ) as $args ) {
		$out = bloghash()->icons->get_svg( $icon, $args );
		echo bin2hex( 'get_svg' ), "\t", bin2hex( wp_json_encode( array( $icon, (object) $args ) ) ), "\t", bin2hex( wp_json_encode( $out ) ), "\n";
	}
}

$texts = array( '', 'plain', '  two  spaces ', "tab\there\nline", '<b>bold</b> text', 'a %20 b', 'caf' . "\xc3\xa9", '<script>x</script>y', 'x < y > z' );
foreach ( $texts as $t ) {
	bh_row( 'rawurlencode', $t );
}
foreach ( array( '0', '12', '-5', '3.7', 'abc', '12px', ' 4' ) as $n ) {
	bh_row( 'absint', $n );
}
foreach ( array( array( '%s and %s', 'a', 'b' ), array( '%2$s %1$s', 'x', 'y' ), array( '%d%%', '12px' ), array( '%5$s', 'a' ), array( '%', 'a' ) ) as $args ) {
	bh_row( 'sprintf', ...$args );
}

// The menu callbacks of icon-functions.php and helpers.php, with the item
// and wp_nav_menu()'s arguments as the objects WordPress passes.
function bh_social_icons( $output, $args ) {
	return bloghash_nav_menu_social_icons( $output, null, 0, (object) $args );
}
function bh_item_args( $args, $item ) {
	return (array) bloghash_nav_menu_item_args( (object) $args, (object) $item, 0 );
}
function bh_menu_desc( $output, $item ) {
	return bloghash_header_menu_desc( $output, (object) $item, 0, null );
}
$bh_social_after = '</span>' . bloghash()->icons->get_svg( 'external-link', array( 'aria-hidden' => 'true' ) ) . '</span>';
foreach ( array( 'https://facebook.com/x', 'https://twitter.com/x', 'https://example.com/', 'mailto:a@b.c', 'https://www.youtube.com/c/x' ) as $url ) {
	$out = '<a href="' . $url . '"><span class="screen-reader-text">Me' . $bh_social_after . '</a>';
	bh_row( 'bh_social_icons', $out, array( 'menu_class' => 'bloghash-socials-menu', 'link_after' => $bh_social_after ) );
	bh_row( 'bh_social_icons', $out, array( 'menu_class' => 'menu', 'link_after' => $bh_social_after ) );
}
foreach ( array( array(), array( 'menu-item-has-children' ), array( 'menu-item' ) ) as $classes ) {
	foreach ( array( '</span>', '</span>' . bloghash()->icons->get_svg( 'chevron-down' ) ) as $after ) {
		bh_row( 'bh_item_args', array( 'link_after' => $after, 'after' => 'x' ), array( 'classes' => $classes ) );
	}
}
foreach ( array( '', 'Shop now' ) as $desc ) {
	bh_row( 'bh_menu_desc', '<a><span>Item</span></a>', array( 'description' => $desc ) );
}
