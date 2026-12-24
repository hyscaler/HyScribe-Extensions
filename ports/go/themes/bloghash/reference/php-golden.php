<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// PHP's conversions the port's value type mirrors, over values given as
// JSON: each line has the value (JSON), (string) of it, is_numeric(),
// intval(), floatval() as a string, empty(), and json_encode() of
// json_decode( $json, true ). Plain PHP, no WordPress:
//   docker exec -i <php container> php /dev/stdin < reference/php-golden.php > tests/golden/php.tsv
// Then the loose comparisons: "loose", both values and $a == $b; the
// strict ones: "strict", both values and $a === $b; and PHP 8's <=> of
// scalars: "cmp", both values and its sign.

$values = array(
	'0', '1', '-1', '1.5', '1.0', '0.1', '1e3', '1.5e-7', '123456789012345678', '1e100', '-0.0', '0.00001',
	'0.000001', '100000000000000000000', '"0"', '""', '" 1"', '"1 "', '"1abc"', '"abc"', '"1e3"', '".5"', '"5."',
	'"0x1A"', '"+1"', '"-1.5e3"', '" "', '"00"', '"1.0"', '"12px"', '"-"', '"."', '"1e"', '"\n2"', 'true',
	'false', 'null', '[]', '{}', '[1,2]', '{"a":1}', '{"0":"a","1":"b"}', '{"1":"a"}', '[[]]', '{"a":{"b":[1.5,"x"]}}',
	'"palette1"', '"#2B6CB0"', '1.25', '33.333333333333336', '0.30000000000000004', '2.5e+25', '-7',
	'"1e1000"', '"-1e1000"', '"+.5e-3"', '"1e+2"', '18446744073709551615', '-9223372036854775809', '"9223372036854775808"',
);
foreach ( $values as $json ) {
	$v = json_decode( $json, true );
	echo $json, "\t", bin2hex( is_array( $v ) ? 'Array' : (string) $v ), "\t", is_numeric( $v ) ? '1' : '0', "\t",
		is_array( $v ) ? ( $v ? 1 : 0 ) : intval( $v ), "\t", bin2hex( (string) floatval( is_array( $v ) ? ( $v ? 1 : 0 ) : $v ) ), "\t",
		empty( $v ) ? '1' : '0', "\t", json_encode( $v, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "\n";
}
$pairs = array( '0', '"0"', '""', 'null', 'false', 'true', '"a"', '"1"', '1', '1.0', '"1.0"', '"1e0"', '" 1"', '[]', '"abc"', '"10"', '"1e1"', '0.0', '[1]', '{"a":1}', '{"a":"1"}', '{"b":1}', '[1,2]' );
foreach ( $pairs as $a ) {
	foreach ( $pairs as $b ) {
		echo "loose\t", $a, "\t", $b, "\t", json_decode( $a, true ) == json_decode( $b, true ) ? '1' : '0', "\n";
		echo "strict\t", $a, "\t", $b, "\t", json_decode( $a, true ) === json_decode( $b, true ) ? '1' : '0', "\n";
	}
}
$scalars = array( '0', '"0"', '""', 'null', 'false', 'true', '"a"', '"b"', '"1"', '1', '-1', '"-1"', '1.5', '"1.0"', '"1e0"', '" 1"', '"10"', '"9"', '"abc"', '0.0' );
foreach ( $scalars as $a ) {
	foreach ( $scalars as $b ) {
		echo "cmp\t", $a, "\t", $b, "\t", json_decode( $a, true ) <=> json_decode( $b, true ), "\n";
	}
}
