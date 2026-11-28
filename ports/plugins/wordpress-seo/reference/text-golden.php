<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// PHP's answers for the port's text helpers, from Yoast's own source in
// the unpacked archive (argv[1], its wordpress-seo folder):
//   php reference/text-golden.php target/original/x/wordpress-seo > tests/golden/text.tsv
// Each line: the function, the input in hex, the answer in hex.

$root = $argv[1];

// WordPress 7.1.3's wp_strip_all_tags().
function wp_strip_all_tags( $text, $remove_breaks = false ) {
	$text = preg_replace( '@<(script|style)[^>]*?>.*?</\\1>@si', '', $text );
	$text = strip_tags( $text );
	if ( $remove_breaks ) {
		$text = preg_replace( '/[\r\n\t ]+/', ' ', $text );
	}
	return trim( $text );
}

// A method's body from Yoast's file, as a function of the same arguments.
function yoast_function( $file, $method, $name, $fixes = array() ) {
	$source = file_get_contents( $file );
	preg_match( "/function $method\\((.*?)\\) \\{\\n(.*?)\\n\\t\\}\\n/s", $source, $m );
	eval( "function $name(" . $m[1] . ') {' . strtr( $m[2], $fixes ) . '}' );
}

yoast_function(
	"$root/src/helpers/schema/html-helper.php",
	'smart_strip_tags',
	'smart_strip_tags',
	array( '$this->is_non_empty_string_or_stringable( $html )' => '( is_string( $html ) && ! empty( $html ) )' )
);
yoast_function( "$root/src/generators/schema/article.php", 'word_count', 'article_word_count' );
yoast_function( "$root/src/helpers/string-helper.php", 'standardize_whitespace', 'standardize_whitespace' );

$cases = array(
	'',
	'0',
	'Hello world!',
	"It's a self-contained -word- test - here-",
	"-lead 'quote' trail-",
	"'",
	'-',
	"a\tb\n\nc  d   e\r\f",
	'<p>One</p><p>Two</p><br/>Three<br >Four<BR>',
	'<h2>Title</h2><div>Body</div><ul><li>A</li><li class="x">B</li></ul><link rel="x">',
	'Code <pre>a b c</pre> and <code class="x">d e</code> stay <PRE>f</pre>out',
	'Caf&eacute; &amp; cr&egrave;me &nbsp; caf' . "\u{e9}" . ' na' . "\u{ef}" . 've',
	'Entities &#8217; &hellip; [&hellip;] 100% "quoted"',
	'<script>var a = 1;</script>Visible<style>p{}</style> text',
	'Привет мир',
	'a<b>c</b>d',
	'<pre>never closed',
	'x - y -- z',
	'a <li never',
	'<pre never',
	'</h7x> </hx> </pa> <bread> <br/ > <prefix>p</prefix> <code>x</CODE> z',
	'ПРИВЕТ',
);
foreach ( $cases as $case ) {
	foreach ( array( 'smart_strip_tags', 'article_word_count', 'standardize_whitespace', 'str_word_count' ) as $function ) {
		$answer = 'article_word_count' === $function ? article_word_count( $case, 'Title' ) : $function( $case );
		echo $function, "\t", bin2hex( $case ), "\t", bin2hex( (string) $answer ), "\n";
	}
}
