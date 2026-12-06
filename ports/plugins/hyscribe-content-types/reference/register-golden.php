<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Custom Post Type UI 1.19.3 passes to register_post_type() and
// register_taxonomy() for each stored option of register-cases.tsv, as TSV:
// the case, the kind, the place in the case, the name and the SHA-256 of
// the object types and the arguments as JSON (the text itself, with RAW=1).
// An entry that makes PHP stop with an error prints `skip`. Run in the
// oracle with the plugin active: php register-golden.php <cases> <base.json>

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';

$base = json_decode( file_get_contents( $argv[2] ), true );

function ct_expand( $value, $base ) {
	if ( is_array( $value ) && isset( $value['@base'] ) ) {
		$entry = $base[ $value['@base'] ];
		foreach ( $value['@set'] as $key => $new ) {
			$entry[ $key ] = $new;
		}
		foreach ( $value['@remove'] as $key ) {
			unset( $entry[ $key ] );
		}
		return $entry;
	}
	return $value;
}

function ct_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION );
}

function ct_print( $label, $kind, $n, $name, $text ) {
	echo $label, "\t", $kind, "\t", $n, "\t", bin2hex( $name ), "\t", getenv( 'RAW' ) ? $text : hash( 'sha256', $text ), "\n";
}

$captured = array();
add_filter(
	'cptui_pre_register_post_type',
	function ( $args, $name ) use ( &$captured ) {
		$captured[] = array( $name, "\n" . ct_json( $args ) );
		return $args;
	},
	999,
	2
);
add_filter(
	'cptui_pre_register_taxonomy',
	function ( $args, $name, $taxonomy, $object_type ) use ( &$captured ) {
		$captured[] = array( $name, ct_json( $object_type ) . "\n" . ct_json( $args ) );
		return $args;
	},
	999,
	4
);

foreach ( file( $argv[1], FILE_IGNORE_NEW_LINES ) as $line ) {
	list( $label, $types, $taxes ) = explode( "\t", $line );
	foreach ( array( 'post_types' => $types, 'taxonomies' => $taxes ) as $kind => $json ) {
		if ( '-' === $json ) {
			continue;
		}
		$option = json_decode( $json, true );
		$n      = 0;
		foreach ( $option as $entry ) {
			$entry    = ct_expand( $entry, $base );
			$captured = array();
			try {
				if ( 'post_types' === $kind ) {
					if ( ! is_string( $entry['name'] ) ) {
						$entry['name'] = (string) $entry['name'];
					}
					cptui_register_single_post_type( $entry );
				} else {
					if ( ! is_string( $entry['name'] ) ) {
						$entry['name'] = (string) $entry['name'];
					}
					cptui_register_single_taxonomy( $entry );
				}
			} catch ( Throwable $e ) {
				if ( ! $captured ) {
					echo $label, "\t", $kind, "\t", $n, "\t\tskip\n";
					++$n;
					continue;
				}
			}
			foreach ( $captured as $call ) {
				ct_print( $label, $kind, $n, $call[0], $call[1] );
			}
			++$n;
		}
	}
}
