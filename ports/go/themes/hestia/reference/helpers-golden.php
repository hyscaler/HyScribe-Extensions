<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Hestia's helpers and the PHP and WordPress functions the port has its own
// copy of, over set cases and random ones (a fixed seed), with Hestia
// active: function, the arguments as JSON and the answer as JSON, each in
// hex, by tabs. In the oracle, after golden.sh has put the theme in:
//   docker exec -i <php container> php < reference/helpers-golden.php > tests/golden/helpers.tsv

$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=hestia&stylesheet=hestia';
$_SERVER['HTTP_HOST']               = '127.0.0.1:8081';
$_SERVER['REQUEST_URI']             = '/';
define( 'WP_USE_THEMES', false );
require '/var/www/html/wp-load.php';

// A call PHP stops on with an error answers "error".
function hes_row( $fn, ...$args ) {
	try {
		$out = call_user_func_array( $fn, $args );
	} catch ( Throwable $e ) {
		$out = 'error';
	}
	echo bin2hex( $fn ), "\t", bin2hex( wp_json_encode( $args ) ), "\t", bin2hex( wp_json_encode( $out ) ), "\n";
}

mt_srand( 20261224 );
$hes_pick = fn( $chars, $n ) => implode( '', array_map( fn() => $chars[ mt_rand( 0, strlen( $chars ) - 1 ) ], range( 1, $n ) ) );

$colors = array( '', '0', '#fff', 'fff', '#FFFFFF', '#e91e63', 'e91e63', '#12345', '#1234567', 'rgba(1,2,3,0.5)', 'red', '#ggg', '#abc', '  #abc' );
for ( $i = 0; $i < 20; $i++ ) {
	$colors[] = ( mt_rand( 0, 1 ) ? '#' : '' ) . $hes_pick( '0123456789abcdefABCDEFxz', mt_rand( 0, 8 ) );
}
foreach ( $colors as $c ) {
	hes_row( 'hestia_hex_rgba', $c );
	hes_row( 'hestia_hex_rgba', $c, '0.5' );
	hes_row( 'hestia_hex_rgba', $c, '' );
	hes_row( 'hestia_generate_gradient_color', $c );
	hes_row( 'hestia_generate_gradient_color', $c, '0.88' );
	hes_row( 'sanitize_hex_color', $c );
}

$css = array(
	'',
	'a { color: #ffffff; margin: 0px 0.5em; }',
	"/* note */ .a{padding:0.0px;}\n\n.b { border : 0em ; }",
	'/*! keep */ x{y:0;} /*| keep */ /** doc */ /* drop */ z{w:#aabbcc;}',
	"@media (min-width: 769px){\n\t.x{ font-size: 0.75rem ; }\n}",
	'p{margin:10px 0px 0px 0px;color:#AABBCC;background:url( "a.png" );}',
	'.a , .b > .c ~ .d + .e { top : -0.5px ; }',
);
for ( $i = 0; $i < 30; $i++ ) {
	$css[] = $hes_pick( " \t\n{};:,>~+./*!|#0123456789abcdefpxem-", mt_rand( 0, 40 ) );
}
foreach ( $css as $c ) {
	hes_row( 'hestia_minimize_css', $c );
}

foreach ( array( '', 'fa-facebook', 'fab fa-x', 'facebook', 'fa-', 'xfa-y' ) as $v ) {
	hes_row( 'hestia_display_fa_icon', $v );
}

$now = 1800000000;
foreach ( array( 0, 1, 59, 60, 89, 90, 3599, 3600, 5399, 5400, 86399, 86400, 129600, 604799, 604800, 2591999, 2592000, 31535999, 31536000, 47304000, 99999999 ) as $d ) {
	hes_row( 'human_time_diff', $now - $d, $now );
	hes_row( 'human_time_diff', $now + $d, $now );
}

$texts = array( '', 'a &amp; b', '&lt;b&gt; &quot;q&quot; &#039;s&#039; &#39; &#x27;', '&nbsp;&hellip;&mdash;&ndash;&rsquo;&lsquo;&ldquo;&rdquo;&copy;&reg;&trade;', '&#8217;&#8211;&#x2014;&#0;&#xD800;&#99999999;', '&amp;amp; &unknown; &amp', 'Caf&eacute; &euro;5', '&#1;&#9;&#10;&#13;&#31;&#32;&#126;&#127;&#128;&#159;&#160;&#xFFFE;&#xFFFF;&#x10FFFF;&#x110000;', '&apos;&AMP;&Eacute;&thetasym;&#x;&#;&#12a;' );
foreach ( $texts as $t ) {
	hes_row( 'html_entity_decode', $t, ENT_COMPAT, 'UTF-8' );
}

foreach ( array( '', 'a b', 'x~y_z.-', 'ä/ö?&=#', "\x00\x7f" ) as $t ) {
	hes_row( 'rawurlencode', $t );
	hes_row( 'urlencode', $t );
}

foreach ( array( 0, -5, '7', '-7.9', 'x', '3e2', 2.5, null, true ) as $n ) {
	hes_row( 'absint', $n );
}

$words = array( '', 'one', "a  b\tc\nd\re", '<p>Some <b>bold</b> words here and there</p>', str_repeat( 'word ', 205 ) );
foreach ( $words as $w ) {
	hes_row( 'wp_trim_words', $w, 200 );
	hes_row( 'wp_trim_words', $w, 3 );
}

$formats = array(
	array( '%s', 'a' ),
	array( '%1$s and %2$s', 'x', 'y' ),
	array( '%2$s then %1$s', 'x', 'y' ),
	array( '100%% %s', 'sure' ),
	array( '%d items', '12' ),
	array( '%s', '' ),
	array( 'none' ),
);
foreach ( $formats as $f ) {
	hes_row( 'sprintf', ...$f );
}
