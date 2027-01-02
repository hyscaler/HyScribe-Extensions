<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// Prints lbx/options.json: Firelight Lightbox 2.3.27's array of options
// (inc/fancybox-options.php) as PHP builds it with none of the options it
// reads stored, each closure replaced by what it prints; for each option
// the array reads, the values that change when that option is set; and the
// options uninstall.php deletes. Run in the PHP oracle with the plugin
// active: php export.php

require '/var/www/html/wp-load.php';

function lbx_plain( $value ) {
	if ( $value instanceof Closure ) {
		ob_start();
		$value();
		return ob_get_clean();
	}
	if ( is_array( $value ) ) {
		$out = array();
		foreach ( $value as $key => $item ) {
			$out[ $key ] = lbx_plain( $item );
		}
		return $out;
	}
	return $value;
}

function lbx_tree() {
	include EASY_FANCYBOX_DIR . '/inc/fancybox-options.php';
	return lbx_plain( $efb_options );
}

// The paths where two trees differ, with the second tree's value.
function lbx_diff( $a, $b, $path, &$out ) {
	if ( is_array( $a ) && is_array( $b ) ) {
		foreach ( $b as $key => $value ) {
			lbx_diff( $a[ $key ] ?? null, $value, array_merge( $path, array( (string) $key ) ), $out );
		}
		return;
	}
	if ( $a !== $b ) {
		$out[] = array(
			'path'  => $path,
			'value' => $b,
		);
	}
}

$read = array( 'fancybox_overlaySpotlight', 'fancybox_metaData', 'fancybox_enableInline', 'fancybox_YoutubenoCookie' );
foreach ( $read as $name ) {
	delete_option( $name );
}
$base    = lbx_tree();
$dynamic = array();
foreach ( $read as $name ) {
	$filter = function () {
		return '1';
	};
	add_filter( "pre_option_$name", $filter );
	$changes = array();
	lbx_diff( $base, lbx_tree(), array(), $changes );
	remove_filter( "pre_option_$name", $filter );
	foreach ( $changes as $change ) {
		$dynamic[] = array( 'option' => $name ) + $change;
	}
}

preg_match_all( "/delete_option\\( '([^']+)' \\)/", file_get_contents( EASY_FANCYBOX_DIR . '/uninstall.php' ), $deleted );

echo json_encode(
	array(
		'tree'      => $base,
		'dynamic'   => $dynamic,
		'uninstall' => $deleted[1],
	),
	JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE
), "\n";
