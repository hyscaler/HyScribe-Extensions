<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What the PHP functions the port reimplements answer for a corpus of
// inputs, one JSON line each: {"fn": ..., "in": ..., "out": ...}. Run in
// the PHP oracle with the plugin active (golden.sh).

require './wp-load.php';

$corpus = [
	'', ' ', 'plain', 'Two  words', "Line\nbreak\r\nCRLF\ttab", 'A & B', 'A &amp; B', '&nbsp;x&nbsp;', '&#8217;s &#x2019; &hellip;',
	'"Quoted" and \'single\'', "It's 1980's -- the--end --- ... (c) (tm) (r) 2x3", '<b>bold</b> <i>it</i>', '<script>alert(1)</script>tail',
	'<style>p{}</style>text', '<!-- c -->after', '<?php x ?>y', 'a < b > c', '%20%41encoded%zz', 'Café Crème Brûlée Ærø ß', 'Ünïcödé Ŝtuff ĳ œ',
	'日本語の見出し', 'emoji 😀 here', "\x7f\x01ctl", '<h2 id="x">Title</h2>', '[ez-toc]', '[toc foo="bar"]', '[toctoc]', '[ez-toc-widget-sticky]',
	'[no-ez-toc]', 'text [ez-toc', '`code` `tick`', '<pre>"pre"</pre> "out"', '<code>"c"</code>', 'x*y', '“curly” ‘single’', "a \u{2014} b \u{2013} c",
	'#fff', '#FFFFFF', '#abcd', 'red', 'transparent', 'var(--x)', 'rgb(1, 2, 3)', 'rgba(255,255,255,0.5)', 'rgb(300,0,0)', 'hsl(120, 50%, 50%)',
	'hsla(400,10%,10%,1)', 'px', 'em', '%', 'pt', 'rem', 'vh', 'bold', '700', '1000', 'normal', '50', "http://x/?a=1&b='2'", 'javascript:alert(1)',
	"a\\b\\'c", 'Mozilla/5.0 (iPhone; Mobile)', 'Android tablet', 'one two three four five six seven', '<p>Para</p><p>two</p>', 'a<br>b<br/>c<BR />d',
	'Ü&amp;Ö', '&shy;soft&shy;', 'Ends with -_', 'A: b? c#d[e]', '100% {braces} |pipe| ^~', "multi\n\nparagraph",
	'<a href="x>y">t</a>', "<a title='q\"'>z</a>", '<?xml version="1.0"?><b>x</b>', '<!DOCTYPE html><p>x</p>', '<!-- a > b -->c', '<p onclick="f(1)">x</p>',
	'<a (b)>c</a>', 'x <\\"y\\"> z', '1 < 2 and 3 > 2', "<a href='it\\'s'>q</a>", '<<b>>double', "<x\x00y>z", '<a b="(">)</a>', "<!doctype x>y", '<?xml?>t<?php ?>',
	"[caption]text[/caption] 'q'", "[foo /] 'x'", "[[escaped]] 'y'", "'99 and '00s", '"9" and \'9\' "9"x', "<!-- unclosed 'q'", "<b unclosed tag 'q'", "x-- y --- z",
	"'Twas 1/2 1/4 3/4 9x9", '"quote at end"', "word's dogs' (\"paren\") [\"sq\"]", '[gallery ids="1,2"]\'q\'', "[/close] 'a'", "[open <b>]'x'", "a [b <i>c</i>] 'q'",
	'&#x41;&#65;&#039;&#0;&apos;&#99999999;&bogus;&amp;&#xZZ;&quot;&lt;&#8217;&#x2014;', '&#00065; &#34; &#x22; &#x; &#; &am &AMP; &#xD800;', "&nbsp;&copy;&euro;&Uuml;",
	"-leading", "trailing-", "'apostrophe", "it's-", "a\x0bb\x0cc\x08d",
	"Latin-1 \xe9t\xe9 \x8c\x9c\xc6\xd0\xde\xdf\xe6\xf0\xfe\x80\xa0", "\xff\xfe broken \xc3",
];

// Text that is not UTF-8 is given as base64, in "in64" and "out64".
$out = function ( $fn, $in, $value ) {
	$bad   = function ( $s ) {
		return is_string( $s ) && ! mb_check_encoding( $s, 'UTF-8' );
	};
	$given = $bad( $in ) ? [ 'in64' => base64_encode( $in ) ] : [ 'in' => $in ];
	$given += $bad( $value ) ? [ 'out64' => base64_encode( $value ) ] : [ 'out' => $value ];
	echo wp_json_encode( [ 'fn' => $fn ] + $given, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_INVALID_UTF8_SUBSTITUTE ), "\n";
};
$post = new ReflectionClass( 'ezTOC_Post' );
$id   = $post->getMethod( 'generateHeadingIDFromTitle' );
$id->setAccessible( true );
$weight   = new ReflectionMethod( 'ezTOC', 'sanitize_css_font_weight' );
$weight->setAccessible( true );

foreach ( $corpus as $s ) {
	$out( 'wptexturize', $s, wptexturize( $s, true ) );
	$out( 'sanitize_text_field', $s, sanitize_text_field( $s ) );
	$out( 'esc_html', $s, esc_html( $s ) );
	$out( 'esc_js', $s, esc_js( $s ) );
	$out( 'decode', $s, html_entity_decode( $s, ENT_QUOTES, 'UTF-8' ) );
	$out( 'remove_accents', $s, remove_accents( $s ) );
	$out( 'wp_strip_all_tags', $s, wp_strip_all_tags( $s ) );
	$out( 'strip_tags', $s, strip_tags( $s ) );
	$out( 'htmlentities2', $s, htmlentities2( $s ) );
	$out( 'sanitize_html_class', $s, sanitize_html_class( $s ) );
	$out( 'convert_chars', $s, convert_chars( $s ) );
	$out( 'get_the_title', $s, apply_filters( 'the_title', $s, 0 ) );
	// A fresh post each time: a post numbers the IDs it repeats.
	$out( 'heading_id', $s, (string) $id->invoke( $post->newInstanceWithoutConstructor(), $s ) );
	$out( 'wp_trim_words', $s, wp_trim_words( $s, 3 ) );
	$out( 'str_word_count', $s, str_word_count( $s ) );
	$out( 'sanitize_css_color', $s, ezTOC::sanitize_css_color( $s ) );
	$out( 'sanitize_css_unit', $s, ezTOC::sanitize_css_unit( $s, [ '%', 'px', 'pt', 'em', 'rem', 'vw', 'vh' ], '%' ) );
	$out( 'sanitize_css_font_weight', $s, $weight->invoke( null, $s, '500' ) );
	$out( 'wp_json_encode', $s, wp_json_encode( $s ) );
	foreach ( [ 'ez-toc', 'toc', 'ez-toc-widget-sticky', 'no-ez-toc' ] as $tag ) {
		$out( 'has_shortcode:' . $tag, $s, has_shortcode( $s, $tag ) );
	}
	$_SERVER['HTTP_USER_AGENT'] = $s;
	$out( 'wp_is_mobile', $s, wp_is_mobile() );
}

// PHP's own semantics the port reimplements, over values as JSON decodes them.
$values = [ null, true, false, 0, 1, -3, 2.5, 0.0, '', '0', '1', '00', ' 1', '1 ', '2.5', '1e2', 'abc', '12abc', '-7', 'true', [], [ 1 ], [ 'a' => 1 ] ];
foreach ( $values as $a ) {
	$out( 'string', $a, is_array( $a ) ? 'Array' : (string) $a );
	$out( 'int', $a, is_array( $a ) ? ( $a ? 1 : 0 ) : (int) $a );
	$out( 'bool', $a, (bool) $a );
	$out( 'absint', $a, is_array( $a ) ? ( $a ? 1 : 0 ) : absint( $a ) );
	foreach ( [ 0, 1, 2, 3 ] as $n ) {
		$out( 'le:' . $n, $a, $n <= $a );
	}
	foreach ( $values as $b ) {
		$out( 'eq:' . wp_json_encode( $b ), $a, $a == $b );
		$out( 'gt:' . wp_json_encode( $b ), $a, is_scalar( $b ) && ! is_bool( $b ) ? $a > (float) $b : false );
	}
	$out( 'in_array', $a, [ in_array( $a, [ 'post', 1, '2' ] ), in_array( $a, [ 'post', 1, '2' ], true ) ] );
	$out( 'json', $a, wp_json_encode( $a ) );
}

// ezTOC_Option::sanitize(): each case a stored value, a saved form and
// whether it came from the settings page.
$sanitize = [
	[ 'stored' => false, 'input' => [ 'heading_text' => 'Mine' ], 'posted' => true ],
	[ 'stored' => [ 'heading_text' => 'Old', 'lowercase' => '1', 'custom' => 'kept', 'start' => 3 ], 'input' => [ 'heading_text' => '', 'start' => '4', 'unknown' => 'x' ], 'posted' => true ],
	[ 'stored' => [ 'heading_text' => 'Old' ], 'input' => [ 'heading_text' => 'New' ], 'posted' => false ],
	[ 'stored' => [ 'a' => 1 ], 'input' => '', 'posted' => true ],
	[ 'stored' => [ 'visibility' => '1', 'enabled_post_types' => [ 'post' ] ], 'input' => [ 'enabled_post_types' => [ 'page' ], 'visibility' => '1' ], 'posted' => true ],
];
foreach ( $sanitize as $case ) {
	$stored = $case['stored'];
	add_filter( 'pre_option_ez-toc-settings', $filter = function () use ( $stored ) {
		return $stored;
	} );
	$_POST = $case['posted'] ? [ '_wp_http_referer' => '/wp-admin/admin.php?page=table-of-contents' ] : [];
	$out( 'sanitize', $case, ezTOC_Option::sanitize( $case['input'] ) );
	remove_filter( 'pre_option_ez-toc-settings', $filter );
}
