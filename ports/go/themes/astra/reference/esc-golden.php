<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// esc_html() and esc_attr() over strings with markup, quotes, entities of
// every kind and invalid UTF-8. Each line: the string, esc_html() and
// esc_attr(), in hex. In the PHP oracle, from the port's folder:
//   docker exec -i <php container> php /dev/stdin < reference/esc-golden.php > tests/golden/esc.tsv

require '/var/www/html/wp-load.php';

$cases = array(
	'', 'plain', 'a & b', 'a &amp; b', '&amp;amp;', '<b>bold</b>', '"double"', "'single'",
	'&copy; &nbsp; &bogus; &apos; &hellip; &sup2; &frac12; &there4; &AElig; &aelig; &Amp; &AMP;',
	'&#65; &#065; &#0000065; &#x41; &#X41; &#x0041; &#xd800; &#0; &#9; &#10; &#13; &#31; &#32;',
	'&#1114111; &#1114112; &#x10FFFF; &#x110000; &#xFFFE; &#xFFFD; &#55296; &#12345678; &#x1234567;',
	'&#; &#x; &; &&; &a; &ab; &abcdefghij; &abcdefgh12; &abc123; &#00000000000065;',
	'no semicolon &amp and &#65 and &copy', "caf\xc3\xa9 \xe2\x80\x94 \xf0\x9f\x98\x80",
	"bad \xc3\x28 utf8", "\xed\xa0\x80", "\xf4\x90\x80\x80", "trail\xc3",
	'Search…', "It seems we can't find what you're looking for.", 'Biz <b>&amp; Co\'s</b>',
	'Tag & <i>line</i> "q"', 'width=device-width, "x" & y', '&lt;already&gt;', '& & &',
	'a&b;c', '&#x;&#;', '&notin; &not; &notit;', '&lt &gt;', "tab\there\nline",
);
foreach ( $cases as $s ) {
	echo bin2hex( $s ), "\t", bin2hex( esc_html( $s ) ), "\t", bin2hex( esc_attr( $s ) ), "\n";
}
