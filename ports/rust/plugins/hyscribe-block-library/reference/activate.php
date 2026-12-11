<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Activates Spectra as the Plugins screen does.
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
$result = activate_plugin( 'ultimate-addons-for-gutenberg/ultimate-addons-for-gutenberg.php' );
if ( is_wp_error( $result ) ) {
	fwrite( STDERR, $result->get_error_message() . "\n" );
	exit( 1 );
}
