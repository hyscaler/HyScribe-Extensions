<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: WPForms Lite active for the run without
// writing `active_plugins`, its secret key and settings pinned by the
// files golden.sh writes to /tmp/wpforms-golden (settings.json holds the
// `wpforms_settings` option) and wp_mail() keeping its arguments, after its
// `wp_mail` filter, instead of sending.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins = (array) $plugins;
		$plugins[] = 'wpforms-lite/wpforms.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter(
	'pre_option_wpforms_crypto_secret_key',
	function () {
		return base64_encode( str_repeat( 'k', 32 ) );
	}
);

add_filter(
	'pre_option_wpforms_settings',
	function () {
		$file = '/tmp/wpforms-golden/settings.json';
		return is_file( $file ) ? json_decode( file_get_contents( $file ), true ) : array();
	}
);

add_filter(
	'pre_wp_mail',
	function ( $sent, $atts ) {
		$GLOBALS['wpforms_golden_mail'][] = $atts;
		if ( is_dir( '/tmp/wpforms-golden' ) && 'cli' !== PHP_SAPI ) {
			file_put_contents( '/tmp/wpforms-golden/mail.log', wp_json_encode( $atts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
		}
		return true;
	},
	10,
	2
);
