<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The PHP rules the port reads Elementor's settings by, as PHP 8.4 answers
// them: `php reference/php-golden.php > tests/golden/php.tsv`. Each line
// is `<rule>\t<input>\t<answer>`, the input JSON encoded: `string` is
// `(string) $float` and `json` `json_encode( $float )` of a JSON number,
// `numeric` `is_numeric()` and `empty` `empty()` of a JSON value, `key` the
// type of an array key made from a string, `decode`
// `wp_json_encode( json_decode( $json, true ) )` (`error` for none), and
// `loose` and `compare` `$a == $b` and `$a <=> $b` of a JSON pair, and
// `float`, `floor` and `ceil` `json_encode()` of `(float)`, `floor()` and
// `ceil()` of a JSON value.

function out( $rule, $input, $answer ) {
	echo $rule, "\t", json_encode( $input ), "\t", $answer, "\n";
}

$floats = array(
	'0.1', '0.5', '40.5', '0.3333333333333333', '1e15', '1e14', '123456789012345.0', '1e-5', '0.0001',
	'-2.5', '1e25', '-0.0', '1.0', '100.0', '0.30000000000000004', '1.5e-7', '99999999999999.99',
	'1e400', '-1e400', '12345678901234567890', '2.5e-4', '1e16', '1e17', '0.00001234',
);
foreach ( $floats as $number ) {
	$float = (float) $number;
	out( 'string', $number, (string) $float );
	$json = json_encode( $float );
	out( 'json', $number, false === $json ? 'error' : $json );
}

$strings = array(
	'', ' 1', '1 ', '1.', '.5', '.', '-', '+1', '1e5', '1e', 'e5', '0x1A', ' ', '1 1', "\t2\n", "\v3", "\f4",
	'-.5e-3', '1e+2', '++1', '1.2.3', 'abc', '0', '00', "1\0",
);
foreach ( $strings as $string ) {
	out( 'numeric', $string, is_numeric( $string ) ? 'true' : 'false' );
	$array = array( $string => true );
	out( 'key', $string, is_int( array_key_first( $array ) ) ? 'int' : 'string' );
}
foreach ( array( '0', '01', '-0', '-1', '9223372036854775807', '9223372036854775808', '1.5', '-', '123' ) as $string ) {
	$array = array( $string => true );
	out( 'key', $string, is_int( array_key_first( $array ) ) ? 'int' : 'string' );
}

$values = array(
	'null', 'false', 'true', '0', '1', '0.0', '-0.0', '0.5', '""', '"0"', '"00"', '"0.0"', '" "', '"a"',
	'[]', '{}', '[0]', '{"a":null}',
);
foreach ( $values as $json ) {
	out( 'empty', $json, empty( json_decode( $json, true ) ) ? 'true' : 'false' );
}

$texts = array(
	'[]', '{}', '[1,2]', '{"a":1,"a":2,"b":3}', '{"1":"x","0":"y"}', '{"01":1,"-0":2,"-5":3}', '"\u00e9\ud83d\ude00/"',
	'"a\"b\\\\c\/d\b\f\n\r\t"', '1.0', '-0', '1E2', '12345678901234567890', '[1.5,0.1,-0.0]', ' [ ] ', '[1,]', '{"a"}',
	'01', '1.', '.5', '-', '"\ud800"', '"\udc00"', '"\ud800\u0041"', '"\x"', 'tru', 'nul', '"\u004"', '[1 2]', '{"a":1 "b":2}',
	'{1:2}', '"' . "\x01" . '"', "\"\x7f\"", '[true,false,null]', '1e400', '"\u0000"', '{"":1}',
);
foreach ( $texts as $json ) {
	$value = json_decode( $json, true );
	$answer = null === $value && 'null' !== trim( $json ) ? 'error' : encoded( $value );
	out( 'decode', $json, $answer );
}

// wp_json_encode() with its default flags: json_encode() for these values.
function encoded( $value ) {
	$json = json_encode( $value );
	return false === $json ? 'false' : $json;
}

$pairs = array(
	array( 'null', '""' ), array( 'null', '0' ), array( 'null', '[]' ), array( 'null', '"a"' ), array( 'false', '""' ),
	array( 'true', '"a"' ), array( '0', '""' ), array( '0', '"a"' ), array( '0', '"0"' ), array( '1', '"1.0"' ),
	array( '"1"', '"01"' ), array( '"10"', '"1e1"' ), array( '"abc"', '"abd"' ), array( '1.5', '"1.5"' ),
	array( '[]', '""' ), array( '[1]', '[1]' ), array( '{"a":1}', '{"a":"1"}' ), array( '[1,2]', '[2,1]' ),
	array( '"2"', '1' ), array( '""', '1' ), array( '"a"', '1' ), array( '2', '1.5' ), array( '[]', 'false' ),
	array( '"1"', 'true' ), array( '[1]', 'true' ), array( '"b"', 'null' ), array( '" 1"', '1' ), array( '"1 "', '"1"' ),
);
foreach ( $pairs as $pair ) {
	list( $a, $b ) = array( json_decode( $pair[0], true ), json_decode( $pair[1], true ) );
	out( 'loose', $pair[0] . ' ' . $pair[1], $a == $b ? 'true' : 'false' );
	if ( ! is_array( $a ) && ! is_array( $b ) ) {
		out( 'compare', $pair[0] . ' ' . $pair[1], (string) ( $a <=> $b ) );
	}
}

$casts = array(
	'""', '" 12abc"', '"1e3x"', '"-.5"', '"+1.5e+2"', '"1e"', '"1e+"', '"1.e2"', '"."', '"-"', '"abc"', '"\\t3"',
	'"1.5.5"', '"\\n-4x"', '"0x1A"', 'true', 'false', 'null', '[]', '[0]', '7', '2.5', '"7"',
);
foreach ( $casts as $json ) {
	out( 'float', $json, json_encode( (float) json_decode( $json, true ) ) );
}
foreach ( array( '-2.5', '2.5', '-0.5', '3', '-3', '0.5', '1e20', '-1e20', '4503599627370495.5' ) as $number ) {
	$float = (float) $number;
	out( 'floor', $number, json_encode( floor( $float ) ) );
	out( 'ceil', $number, json_encode( ceil( $float ) ) );
}
