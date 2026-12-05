<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// PHP's answers for the conversions the port makes itself, for each line
// of php.list (kind TAB input, escaped as trace.php escapes):
//   php php-golden.php <plugin> < php.list > ../tests/golden/php.tsv
// in the oracle's container. Meta values go through the importer's own
// maybe_unserialize() and menu classes through process_menu_item()'s code.

define( 'WP_LOAD_IMPORTERS', true );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/admin.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-importer.php';
require_once $argv[1] . '/compat.php';
require_once $argv[1] . '/php-toolkit/load.php';
require_once $argv[1] . '/class-wp-import.php';

function esc( $v ) {
	if ( null === $v ) {
		return '\N';
	}
	return strtr( (string) $v, array( '\\' => '\\\\', "\t" => '\t', "\n" => '\n', "\r" => '\r' ) );
}

$unserialize = new ReflectionMethod( 'WP_Import', 'maybe_unserialize' );
$importer    = new WP_Import();
while ( false !== ( $line = fgets( STDIN ) ) ) {
	$line = rtrim( $line, "\n" );
	if ( '' === $line || '#' === $line[0] ) {
		continue;
	}
	list( $kind, $escaped ) = explode( "\t", $line, 2 );
	$in = preg_replace_callback(
		'/\\\\(.)/',
		function ( $m ) {
			return array( 't' => "\t", 'n' => "\n", 'r' => "\r", '0' => "\0", 'v' => "\x0B" )[ $m[1] ] ?? $m[1];
		},
		$escaped
	);
	switch ( $kind ) {
		case 'int':
			$out = array( (int) $in );
			break;
		case 'float':
			$out = array( (int) (float) $in );
			break;
		case 'key':
			$out = array( is_int( array_key_first( array( $in => 1 ) ) ) ? 'int' : 'string' );
			break;
		case 'stub':
			$parts = pathinfo( $in );
			$out   = array( ( $parts['dirname'] ?? '' ) . '/' . basename( $parts['basename'], '.' . ( $parts['extension'] ?? '' ) ) );
			break;
		case 'addslashes':
			$out = array( addslashes( $in ) );
			break;
		case 'trim':
			$out = array( trim( $in ) );
			break;
		case 'serialized':
			$out = array( is_serialized( $in ) ? '1' : '0' );
			break;
		case 'meta':
			$v   = $unserialize->invoke( $importer, $in );
			$out = array( serialize( $v ), serialize( wp_slash_strings_only( $v ) ), @(int) $v, $v ? '1' : '0' );
			break;
		case 'classes':
			try {
				$c = $unserialize->invoke( $importer, $in );
				if ( is_array( $c ) ) {
					$c = implode( ' ', $c );
				}
				$out = array( null === $c ? null : (string) $c );
			} catch ( Throwable $e ) {
				$out = array( 'error' );
			}
			break;
	}
	echo $kind, "\t", $escaped, "\t", implode( "\t", array_map( 'esc', $out ) ), "\n";
}
