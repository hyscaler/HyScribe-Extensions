<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Advanced Editor Tools active for the run
// without writing `active_plugins`, its three options stored from the
// TADV_USER, TADV_ADMIN and TADV_VERSION environment variables (JSON values,
// none when unset) and its old options from TADV_OLD, `tadv_allowed_buttons`
// changed when TADV_HOOKS is 1, and outside requests refused.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'tinymce-advanced/tinymce-advanced.php';
		return array_values( array_unique( $plugins ) );
	}
);

foreach ( array(
	'tadv_settings'       => 'TADV_USER',
	'tadv_admin_settings' => 'TADV_ADMIN',
	'tadv_version'        => 'TADV_VERSION',
) as $name => $variable ) {
	delete_option( $name );
	$tadv_value = getenv( $variable );
	if ( false !== $tadv_value && '' !== $tadv_value ) {
		update_option( $name, json_decode( $tadv_value, true ) );
	}
}

foreach ( array( 'tadv_options', 'tadv_toolbars', 'tadv_plugins', 'tadv_btns1', 'tadv_btns2', 'tadv_btns3', 'tadv_btns4', 'tadv_allbtns' ) as $name ) {
	delete_option( $name );
	if ( '1' === getenv( 'TADV_OLD' ) ) {
		update_option( $name, 'old' );
	}
}

if ( '1' === getenv( 'TADV_HOOKS' ) ) {
	add_filter(
		'tadv_allowed_buttons',
		function ( $buttons ) {
			unset( $buttons['hr'] );
			$buttons['tadv_extra'] = 'Extra';
			return $buttons;
		}
	);
}

add_filter( 'pre_http_request', fn() => new WP_Error( 'offline', 'No outside requests' ) );
