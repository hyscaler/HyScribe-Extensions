<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Run by reference/golden.sh in the PHP oracle: what the PHP functions the
// port computes itself answer, one line each,
//   unit<TAB>function<TAB>input<TAB>output
// escaped as reference/cut.py escapes: html_entity_decode() of the site's
// tagline, the Unix time of a post's GMT date, date( 'Y' ) in UTC of a
// time, the bare number test of GeneratePress_Typography's font names, and
// PHP's casts and arithmetic of strings as the settings hold numbers.
function gp_escape( $text ) {
	return strtr( (string) $text, array( '\\' => '\\\\', "\t" => '\\t', "\n" => '\\n', "\r" => '\\r' ) );
}
function gp_unit( $name, $input, $output ) {
	echo "unit\t$name\t" . gp_escape( $input ) . "\t" . gp_escape( $output ) . "\n";
}
$gp_decode = array(
	'', 'plain', 'a &amp; b', '&lt;b&gt;', '&quot;q&quot;', '&#039;', '&#39;', '&apos;', '&#x41;&#X42;&#67;', '&#x;', '&#;',
	'&#0;', '&#9;', '&#10;', '&#13;', '&#31;', '&#127;', '&#128;', '&#159;', '&#160;', '&#xD800;', '&#xDFFF;', '&#xE000;',
	'&#xFDD0;', '&#xFDEF;', '&#xFDF0;', '&#xFFFE;', '&#x1FFFF;', '&#x10FFFF;', '&#x110000;', '&#99999999999999999999;',
	'&#-5;', '&#+5;', '&#x-5;', '&#65', '&amp', '& amp;', '&copy; &nbsp; &hellip; &rsquo; &euro; &Alpha; &thetasym;',
	'&COPY;', '&Copy;', '&unknown;', '&amp;lt;', '&&amp;;', '&#8217;s', '&#x263A;', 'caf&eacute;', '&;', '&1;', '&a1;',
	'text & more', "tab\there", 'é &eacute;', '&lang;&rang;&sup1;&frac12;&szlig;&yuml;&OElig;&Scaron;&fnof;&loz;',
);
foreach ( $gp_decode as $input ) {
	gp_unit( 'decode', $input, html_entity_decode( $input ) );
}
$gp_dates = array(
	'1970-01-01 00:00:00', '1969-12-31 23:59:59', '2026-10-27 08:08:15', '2026-02-28 23:30:00', '2024-02-29 12:00:00',
	'2000-03-01 00:00:00', '2100-03-01 00:00:00', '2400-02-29 06:07:08', '1900-01-01 00:00:01', '1600-12-31 23:59:59',
	'2026-03-01 00:00:00', '2026-12-31 23:59:59', '9999-12-31 23:59:59', '1601-01-01 00:00:00', '2026-01-15 10:20:30',
);
foreach ( $gp_dates as $date ) {
	sscanf( $date, '%d-%d-%d %d:%d:%d', $year, $month, $day, $hour, $minute, $second );
	gp_unit( 'seconds', $date, gmmktime( $hour, $minute, $second, $month, $day, $year ) );
}
$gp_times = array( 0, -1, 1, 951782400, 951868799, 1767225599, 1767225600, 1798761600, 4107542400, -2208988800, -62135596800, 253402300799, 1709251199, 1709164800, -62198755200, -62167219201, -62167219200, -62150000000, -100000000000,
	-11671041600, -11670912000, -11644473601, -11644473600, -11670955200, -8515281600, -8515238400, -8488800001, -8488800000, -2203934400, -2203891200, -2177452801, -2177452800, 951739200, 951868800, 978307199, 978307200, 951825600, 4107499200, 4107542400, 4133980799, 4133980800, 13574520000, 13574649600, 13601087999, 13601088000, 13574606400 );
foreach ( $gp_times as $time ) {
	gp_unit( 'year', $time, gmdate( 'Y', $time ) );
}
$gp_names = array( '', 'Slabo 27px', 'My 2 Font', '2', '27', 'A2 B', 'x 12', '12 x', '1.5 Font', 'Font 3a', "Tab\t5", "Line\n7", 'Open Sans', '  ', ' 9 ', '-3', "a\x0B9", "\x0C8", 'Ab 1 2' );
foreach ( $gp_names as $name ) {
	gp_unit( 'bare_number', $name, preg_match( '/(?<!\S)\d+(?!\S)/', $name ) );
}
$gp_numbers = array(
	'', '0', '12', '-12', '+12', ' 12', "\n12", "\x0B12", '12abc', '12.5', '12.', '.5', '.', '-.5', '1e3', '1E-2', '1e', '1e+', '1.5e3abc',
	'-', '+', 'abc', '0x1A', '012', ' ', '12 ', '9007199254740993', '9223372036854775807', '9223372036854775808', '-9223372036854775808',
	'-9223372036854775809', '99999999999999999999', '1e30', '-1e30', '1e999', '-0', '0.1', '1.23456789012345678',
);
foreach ( $gp_numbers as $number ) {
	gp_unit( 'intval', $number, intval( $number ) );
	gp_unit( 'floatval', $number, (string) floatval( $number ) );
	// Arithmetic over a string that is not a number warns and reads it as 0.
	try {
		gp_unit( 'plus', $number, (string) @( $number + 20 ) );
		gp_unit( 'minus', $number, (string) @( 100 - $number ) );
		gp_unit( 'double', $number, (string) @( $number + $number ) );
	} catch ( TypeError $error ) {
		gp_unit( 'refused', $number, get_class( $error ) );
	}
}
