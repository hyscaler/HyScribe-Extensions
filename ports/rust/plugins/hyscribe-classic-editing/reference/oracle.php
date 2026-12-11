<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Classic Editor active for the run without
// writing `active_plugins`, its two options taken from the CE_EDITOR and
// CE_ALLOW environment variables (JSON values) when they are set, and
// outside requests refused.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'classic-editor/classic-editor.php';
		return array_values( array_unique( $plugins ) );
	}
);

foreach ( array(
	'classic-editor-replace'     => 'CE_EDITOR',
	'classic-editor-allow-users' => 'CE_ALLOW',
) as $name => $variable ) {
	$ce_value = getenv( $variable );
	if ( false !== $ce_value && '' !== $ce_value ) {
		$ce_decoded = json_decode( $ce_value, true );
		add_filter( 'pre_option_' . $name, fn() => $ce_decoded );
	}
}

add_filter( 'pre_http_request', fn() => new WP_Error( 'offline', 'No outside requests' ) );
