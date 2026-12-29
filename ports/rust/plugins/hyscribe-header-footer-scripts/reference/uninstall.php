<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Runs Header and Footer Scripts 2.4.2's uninstall.php in the oracle over
// every option it knows set, with `jamify_hfs_clean_on_uninstall` as the
// case HFS_UNINSTALL names, and prints the options left, as TSV. The file
// exits when the option does not say so, so the row is printed at shutdown.
// Its writes are rolled back.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';

$hfs_case  = getenv( 'HFS_UNINSTALL' );
$hfs_names = array(
	'shfs_insert_header',
	'shfs_insert_body',
	'shfs_insert_footer',
	'shfs_insert_header_priority',
	'shfs_insert_body_priority',
	'shfs_insert_footer_priority',
	'shfs_allow_author',
	'shfs_allow_contributor',
	'shfs_script_access_level',
	'jamify_hfs_insert_header',
	'jamify_hfs_insert_body',
	'jamify_hfs_insert_footer',
	'jamify_hfs_insert_header_priority',
	'jamify_hfs_insert_body_priority',
	'jamify_hfs_insert_footer_priority',
	'jamify_hfs_allow_author',
	'jamify_hfs_allow_contributor',
	'jamify_hfs_clean_on_uninstall',
);
$hfs_clean = array(
	'yes'    => 'yes',
	'Yes'    => 'Yes',
	'spaced' => ' yes',
	'no'     => null,
)[ $hfs_case ];

global $wpdb;
$wpdb->query( 'START TRANSACTION' );
foreach ( $hfs_names as $hfs_name ) {
	update_option( $hfs_name, 'v' );
}
if ( null === $hfs_clean ) {
	delete_option( 'jamify_hfs_clean_on_uninstall' );
} else {
	update_option( 'jamify_hfs_clean_on_uninstall', $hfs_clean );
}
register_shutdown_function(
	function () use ( $hfs_names, $hfs_case, $hfs_clean, $wpdb ) {
		$kept = array_values( array_filter( $hfs_names, fn( $name ) => false !== get_option( $name ) ) );
		echo "uninstall\t$hfs_case\t", wp_json_encode( $hfs_clean ), "\t", wp_json_encode( $kept ), "\n";
		$wpdb->query( 'ROLLBACK' );
	}
);
define( 'WP_UNINSTALL_PLUGIN', 'header-and-footer-scripts/shfs.php' );
include WP_PLUGIN_DIR . '/header-and-footer-scripts/uninstall.php';
