<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Run in HyScribe's PHP oracle with Redirection in its plugins folder:
// activates it as the Plugins screen does, runs the database install its
// setup runs, and prints what they wrote. Rows: option <json, the token
// as TOKEN> <autoload>, table <name> <SHOW CREATE TABLE>, group <row as
// json>, cron <whether redirection_log_delete is scheduled>. It drops the
// tables and deletes the option after.
define( 'WP_ADMIN', true );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
global $wpdb;

function out( ...$cells ) {
	echo implode( "\t", $cells ), "\n";
}
$result = activate_plugin( 'redirection/redirection.php' );
if ( is_wp_error( $result ) ) {
	fwrite( STDERR, $result->get_error_message() . "\n" );
	exit( 1 );
}
Redirection\Database\Database::get_latest_database()->install();
$options = get_option( 'redirection_options' );
$token = $options['token'];
$options['token'] = preg_match( '/^[0-9a-f]{32}$/', $token ) ? 'TOKEN' : $token;
$autoload = $wpdb->get_var( "SELECT autoload FROM {$wpdb->options} WHERE option_name = 'redirection_options'" );
out( 'option', wp_json_encode( $options ), $autoload );
foreach ( [ 'redirection_items', 'redirection_groups', 'redirection_logs', 'redirection_404' ] as $table ) {
	$create = $wpdb->get_row( "SHOW CREATE TABLE {$wpdb->prefix}$table", ARRAY_N );
	out( 'table', $table, str_replace( "\n", '\n', $create[1] ) );
}
foreach ( $wpdb->get_results( "SELECT * FROM {$wpdb->prefix}redirection_groups ORDER BY id", ARRAY_A ) as $group ) {
	out( 'group', wp_json_encode( $group ) );
}
out( 'cron', wp_next_scheduled( 'redirection_log_delete' ) ? 1 : 0 );

deactivate_plugins( 'redirection/redirection.php' );
Redirection\Database\Database::get_latest_database()->remove();
