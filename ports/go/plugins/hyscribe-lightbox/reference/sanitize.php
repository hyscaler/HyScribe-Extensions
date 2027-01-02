<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// What a save of the settings form stores: for each option Firelight
// Lightbox registers and each posted value of the list, sanitize_option()
// as options.php runs it (the value trimmed, null when not posted), its
// type and the text the options table keeps, as JSON lines. Only reads.
// Run in the PHP oracle: php sanitize.php

define( 'WP_ADMIN', true );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/admin.php';
easyFancyBox_Admin::register_settings();

$lbx_inputs = array( null, '', '1', '0', 'true', 'false', 'FALSE', 'on', 'abc', ' 12px ', '3.7', '-5', '1e3', '0x1A', '.5', '#FFF', '#12345', '#a1b2c3', 'a1b2c3', 'rgb(1,2,3)', 'rgba(1, 2, 3, 0.5)', 'rgba(0,0,0)', ' #fff ', '<b>x</b> y', "a\nb\tc", 'äö', '%41', '9999999999999999999', array( 'x' ) );

global $wp_registered_settings;
foreach ( $wp_registered_settings as $lbx_name => $lbx_args ) {
	if ( 'firelight-settings-group' !== $lbx_args['group'] ) {
		continue;
	}
	foreach ( $lbx_inputs as $lbx_input ) {
		$lbx_value = is_string( $lbx_input ) ? wp_unslash( trim( $lbx_input ) ) : $lbx_input;
		try {
			$lbx_out = sanitize_option( $lbx_name, $lbx_value );
		} catch ( TypeError $e ) {
			// PHP 8 refuses an array where a callback takes a string.
			echo json_encode( array( 'name' => $lbx_name, 'input' => $lbx_input, 'type' => 'error' ) ), "\n";
			continue;
		}
		echo json_encode(
			array(
				'name'   => $lbx_name,
				'input'  => $lbx_input,
				'type'   => gettype( $lbx_out ),
				'out'    => is_float( $lbx_out ) ? var_export( $lbx_out, true ) : $lbx_out,
				'stored' => is_scalar( $lbx_out ) || null === $lbx_out ? (string) $lbx_out : maybe_serialize( $lbx_out ),
			),
			JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE
		), "\n";
	}
}
