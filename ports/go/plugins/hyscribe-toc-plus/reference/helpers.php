<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What the PHP functions the port reimplements answer for a corpus of
// inputs, one JSON line each: {"fn": ..., "in": ..., "out": ...}. Run in
// the PHP oracle with the plugin active (golden.sh).

require './wp-load.php';

$corpus = [
	'', ' ', '0', 'plain', 'Two  words', "Line\nbreak\r\nCRLF\ttab", 'A & B', 'A &amp; B', '&nbsp;x&nbsp;', '&#8217;s &#x2019; &hellip;',
	'"Quoted" and \'single\'', "It's 1980's -- the--end --- ... (c) (tm) (r) 2x3", '<b>bold</b> <i>it</i>', '<script>alert(1)</script>tail',
	'<style>p{}</style>text', '<!-- c -->after', '<?php x ?>y', 'a < b > c', '%20%41encoded%zz', 'Café Crème Brûlée Ærø ß', 'Ünïcödé Ŝtuff ĳ œ',
	'日本語の見出し', 'emoji 😀 here', "\x7f\x01ctl", '<h2 id="x">Title</h2>', '[toc]', '[toc foo="bar"]', '[toctoc]', '[toc-x]', 'text [toc',
	'`code` `tick`', '<pre>"pre"</pre> "out"', '<code>"c"</code>', 'x*y', '“curly” ‘single’', "a \u{2014} b \u{2013} c",
	'#fff', '#FFFFFF', '#abcd', 'abcde', '12', '1234567', 'ff00', 'zz', 'red', "http://x/?a=1&b='2'", 'javascript:alert(1)',
	"a\\b\\'c", 'one two three', 'Ü&amp;Ö', '&shy;soft&shy;', 'Ends with -_', ' - lead', 'A: b? c#d[e]', '100% {braces} |pipe| ^~',
	'<a href="x>y">t</a>', "<a title='q\"'>z</a>", '<?xml version="1.0"?><b>x</b>', '<!DOCTYPE html><p>x</p>', '<!-- a > b -->c', '<p onclick="f(1)">x</p>',
	'<a (b)>c</a>', 'x <\\"y\\"> z', '1 < 2 and 3 > 2', "<a href='it\\'s'>q</a>", '<<b>>double', "<x\x00y>z", '<a b="(">)</a>', "<!doctype x>y", '<?xml?>t<?php ?>',
	"[caption]text[/caption] 'q'", "[foo /] 'x'", "[[escaped]] 'y'", "'99 and '00s", '"9" and \'9\' "9"x', "<!-- unclosed 'q'", "<b unclosed tag 'q'", "x-- y --- z",
	"'Twas 1/2 1/4 3/4 9x9", '"quote at end"', "word's dogs' (\"paren\") [\"sq\"]", '[gallery ids="1,2"]\'q\'', "[/close] 'a'", "[open <b>]'x'", "a [b <i>c</i>] 'q'",
	'[sitemap_pages] "q"', "[[sitemap]] 'q' [no_toc] \"x\"", '<code>[toc] "a"</code> "b"', '10"x12\' 5\'', "'round 'em 'cause 'n' 'tis",
	'&#x41;&#65;&#039;&#0;&apos;&#99999999;&bogus;&amp;&#xZZ;&quot;&lt;&#8217;&#x2014;', '&#00065; &#34; &#x22; &#x; &#; &am &AMP; &#xD800;', "&nbsp;&copy;&euro;&Uuml;",
	'&#60;&#x3E;&#038;&#x26;&#0060;&#x0022;&#x027;&gt;', "-leading", "trailing-", "'apostrophe", "it's-", "a\x0bb\x0cc\x08d",
	"Latin-1 \xe9t\xe9 \x8c\x9c\xc6\xd0\xde\xdf\xe6\xf0\xfe\x80\xa0", "\xff\xfe broken \xc3", 'Wordpress Wordpress',
];

// Text that is not UTF-8 is given as base64, in "in64" and "out64".
$out = function ( $fn, $in, $value ) {
	$bad   = function ( $s ) {
		return is_string( $s ) && ! mb_check_encoding( $s, 'UTF-8' );
	};
	$given  = $bad( $in ) ? [ 'in64' => base64_encode( $in ) ] : [ 'in' => $in ];
	$given += $bad( $value ) ? [ 'out64' => base64_encode( $value ) ] : [ 'out' => $value ];
	echo wp_json_encode( [ 'fn' => $fn ] + $given, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_INVALID_UTF8_SUBSTITUTE ), "\n";
};

$frontend = aioseoTableOfContents()->standalone->frontend;
$options  = new ReflectionProperty( $frontend, 'options' );
$options->setAccessible( true );
$anchors = new ReflectionProperty( $frontend, 'collision_collector' );
$anchors->setAccessible( true );
$anchor = new ReflectionMethod( $frontend, 'url_anchor_target' );
$anchor->setAccessible( true );

foreach ( $corpus as $s ) {
	$out( 'wptexturize', $s, wptexturize( $s, true ) );
	$out( 'sanitize_text_field', $s, sanitize_text_field( $s ) );
	$out( 'esc_html', $s, esc_html( $s ) );
	$out( 'esc_js', $s, esc_js( $s ) );
	$out( 'decode', $s, html_entity_decode( $s ) );
	$out( 'htmlentities', $s, htmlentities( $s, ENT_COMPAT, 'UTF-8' ) );
	$out( 'specialchars_decode', $s, wp_specialchars_decode( $s, ENT_QUOTES ) );
	$out( 'remove_accents', $s, remove_accents( $s ) );
	$out( 'wp_strip_all_tags', $s, wp_strip_all_tags( $s ) );
	$out( 'convert_chars', $s, convert_chars( $s ) );
	$out( 'the_title', $s, apply_filters( 'the_title', $s, 0 ) );
	$out( 'widget_title', $s, apply_filters( 'widget_title', $s ) );
	$out( 'has_shortcode', $s, has_shortcode( $s, 'toc' ) );
	$out( 'hex_value', $s, $frontend->hex_value( $s, '#abcdef' ) );
	foreach ( [ 'ff', 'tf', 'ft', 'tt' ] as $flags ) {
		foreach ( [ 'i', '' ] as $prefix ) {
			$options->setValue( $frontend, [ 'lowercase' => $flags[0] === 't', 'hyphenate' => $flags[1] === 't', 'fragment_prefix' => $prefix ] + $frontend->get_defaults() );
			$anchors->setValue( $frontend, [] );
			$element = "<h2>$s</h2>";
			$out( "anchor:$flags:$prefix", $s, [ $anchor->invoke( $frontend, $element ), $anchor->invoke( $frontend, $element ) ] );
		}
	}
}

// PHP's own semantics the port reimplements, over values as JSON decodes them.
$values = [ null, true, false, 0, 1, -3, 2, 30, 2.5, 0.0, '', '0', '1', '2', '00', ' 1', '1 ', '2.5', '1e2', '.5', '+3', 'abc', '12abc', '-7', 'true', [], [ 1 ], [ 'a' => 1 ] ];
foreach ( $values as $a ) {
	$out( 'string', $a, is_array( $a ) ? 'Array' : (string) $a );
	$out( 'int', $a, is_array( $a ) ? ( $a ? 1 : 0 ) : (int) $a );
	$out( 'bool', $a, (bool) $a );
	$out( 'numeric', $a, is_numeric( $a ) );
	foreach ( [ 0, 1, 2, 100 ] as $n ) {
		$out( "eq:$n", $a, $a == $n );
		$out( "gt:$n", $a, $a > $n );
	}
	$out( 'json', $a, wp_json_encode( $a ) );
}
