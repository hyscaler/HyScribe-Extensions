<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Contact Form 7 active for the run
// without writing `active_plugins`, and wp_mail() keeping its arguments,
// after its `wp_mail` filter, instead of sending.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins = (array) $plugins;
		$plugins[] = 'contact-form-7/wp-contact-form-7.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter(
	'pre_wp_mail',
	function ( $sent, $atts ) {
		$GLOBALS['cf7_golden_mail'][] = $atts;
		return true;
	},
	10,
	2
);
