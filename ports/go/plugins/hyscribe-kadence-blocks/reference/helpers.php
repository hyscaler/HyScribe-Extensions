<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The PHP and WordPress helpers the port reimplements, over the cases of
// reference/helpers.jsonl ({"fn", "args"}): one line of TSV a case, the
// function, its arguments as JSON and PHP's answer, escaped as
// stripcslashes() reads it. Run in the oracle's container:
//   php reference/helpers.php reference/helpers.jsonl
require '/var/www/html/wp-load.php';

function kb_helper( $fn, $a ) {
	switch ( $fn ) {
		case 'esc_url':
			return esc_url( $a[0] );
		case 'esc_attr':
			return esc_attr( $a[0] );
		case 'stripcslashes':
			return stripcslashes( $a[0] );
		case 'strip_tags':
			return strip_tags( $a[0], '<a><p><strong>' );
		case 'strip_all':
			return wp_strip_all_tags( $a[0] );
		case 'safecss_filter_attr':
			return safecss_filter_attr( $a[0] );
		case 'int':
			return var_export( filter_var( $a[0], FILTER_VALIDATE_INT ), true );
		case 'string':
			return @(string) ( is_array( $a[0] ) ? 'Array' : $a[0] );
		case 'intval':
			return (string) @(int) $a[0];
		case 'floatval':
			return (string) @(float) $a[0];
		case 'is_numeric':
			return is_numeric( $a[0] ) ? '1' : '';
		case 'loose':
			return $a[0] == $a[1] ? '1' : '';
		case 'same':
			return $a[0] === $a[1] ? '1' : '';
		case 'json':
			return wp_json_encode( json_decode( $a[0], true ), JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
	}
	return '?';
}

foreach ( file( $argv[1], FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES ) as $line ) {
	$case = json_decode( $line, true );
	echo $case['fn'], "\t", addcslashes( wp_json_encode( $case['args'] ), "\\\t\n\r" ), "\t", addcslashes( (string) kb_helper( $case['fn'], $case['args'] ), "\\\t\n\r" ), "\n";
}
