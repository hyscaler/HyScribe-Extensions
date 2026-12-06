<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The plugin activated as the Plugins screen activates it: an admin request
// of the administrator calling activate_plugin().

define( 'WP_ADMIN', true );
$_SERVER['HTTP_HOST']   = '127.0.0.1:' . ( getenv( 'HYSCRIBE_PHP_PORT' ) ?: '8081' );
$_SERVER['REQUEST_URI'] = '/wp-admin/plugins.php';
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

wp_set_current_user( 1 );
$result = activate_plugin( 'google-sitemap-generator/sitemap.php' );
if ( is_wp_error( $result ) ) {
	fwrite( STDERR, $result->get_error_message() . "\n" );
	exit( 1 );
}
