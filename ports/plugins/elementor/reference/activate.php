<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Elementor activated as the Plugins screen activates it: an admin request
// of the administrator calling activate_plugin(), which creates the default
// kit. No admin page is loaded after it, so the onboarding redirect that
// activation marks as pending never runs.

define( 'WP_ADMIN', true );
$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/wp-admin/plugins.php';
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

wp_set_current_user( 1 );
$result = activate_plugin( 'elementor/elementor.php' );
if ( is_wp_error( $result ) ) {
	fwrite( STDERR, $result->get_error_message() . "\n" );
	exit( 1 );
}
