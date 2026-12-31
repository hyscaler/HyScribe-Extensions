<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// Must-use plugin of the goldens: the options of the case being recorded,
// answered by pre_option filters so that nothing is written, and the
// filters a case adds to the plugin's own hooks.

if ( empty( $GLOBALS['lbx_case'] ) ) {
	return;
}

foreach ( $GLOBALS['lbx_case']['options'] ?? array() as $lbx_option => $lbx_value ) {
	add_filter(
		"pre_option_$lbx_option",
		function () use ( $lbx_value ) {
			return $lbx_value;
		}
	);
}

foreach ( $GLOBALS['lbx_case']['filters'] ?? array() as $lbx_hook => $lbx_add ) {
	add_filter(
		$lbx_hook,
		function ( $value ) use ( $lbx_add ) {
			return is_string( $value ) ? $value . $lbx_add : $value;
		},
		20
	);
}
