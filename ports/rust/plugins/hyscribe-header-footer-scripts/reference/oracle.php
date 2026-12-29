<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Header and Footer Scripts active for the
// run without writing `active_plugins`, its options those of the state of
// states.php that HFS_STATE names, and outside requests refused.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'header-and-footer-scripts/shfs.php';
		return array_values( array_unique( $plugins ) );
	}
);

$hfs_state = getenv( 'HFS_STATE' );
if ( $hfs_state ) {
	$hfs_states = require '/tmp/hfs-states.php';
	foreach ( $hfs_states[ $hfs_state ] as $hfs_name => $hfs_value ) {
		add_filter( "pre_option_$hfs_name", fn() => $hfs_value );
	}
}

add_filter( 'pre_http_request', fn() => new WP_Error( 'offline', 'No outside requests' ) );
