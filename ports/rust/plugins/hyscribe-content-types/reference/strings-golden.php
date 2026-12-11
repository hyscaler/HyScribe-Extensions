<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints, for each hex-encoded line of strings.tsv, the answers (hex) of
// the PHP functions Custom Post Type UI's saves and export call: the input,
// FILTER_SANITIZE_SPECIAL_CHARS, sanitize_text_field() of that, htmlspecialchars_decode(),
// htmlspecialchars( ENT_QUOTES ), html_entity_decode(), ucwords() over the
// name with its underscores as spaces, strtolower(), stripslashes(),
// wp_slash(), the (int) cast, trim(), wp_json_encode() with its defaults and
// with the flags of golden output. Run in the oracle: php strings-golden.php <file>

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';

foreach ( file( $argv[1], FILE_IGNORE_NEW_LINES ) as $line ) {
	$s    = hex2bin( $line );
	$cols = array(
		$s,
		filter_var( $s, FILTER_SANITIZE_SPECIAL_CHARS ),
		sanitize_text_field( filter_var( $s, FILTER_SANITIZE_SPECIAL_CHARS ) ),
		htmlspecialchars_decode( $s ),
		htmlspecialchars( $s, ENT_QUOTES ),
		html_entity_decode( $s ),
		ucwords( str_replace( '_', ' ', $s ) ),
		strtolower( $s ),
		stripslashes( $s ),
		wp_slash( $s ),
		(string) (int) $s,
		trim( $s ),
		wp_json_encode( $s ),
		wp_json_encode( $s, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION ),
	);
	echo implode( "\t", array_map( 'bin2hex', $cols ) ), "\n";
}
