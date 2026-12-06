<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Yoast SEO's six tables as the server shows them, a line each:
// `php tables.php delta <statements>` first runs dbDelta() over the port's
// statements (src/tables.sql, its first line a comment) and drops the
// tables after; `php tables.php yoast` reads those Yoast's migrations made,
// with the migrations' rows and status. AUTO_INCREMENT counters are left out.

require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/upgrade.php';

global $wpdb;

$tables = array( 'yoast_migrations', 'yoast_indexable', 'yoast_primary_term', 'yoast_indexable_hierarchy', 'yoast_seo_links', 'yoast_expiring_store' );
$line   = function ( array $fields ) {
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
};
$show   = function ( $source ) use ( $wpdb, $tables, $line ) {
	foreach ( $tables as $table ) {
		$create = $wpdb->get_row( "SHOW CREATE TABLE `{$wpdb->prefix}$table`", ARRAY_N )[1];
		$line( array( $source, $table, preg_replace( '/ AUTO_INCREMENT=[0-9]+/', '', $create ) ) );
	}
};

if ( 'delta' === $argv[1] ) {
	$text = explode( "\n", file_get_contents( $argv[2] ), 2 )[1];
	$sql  = strtr( $text, array( '{prefix}' => $wpdb->prefix, '{charset_collate}' => $wpdb->get_charset_collate() ) );
	$line( array( 'statements', $text ) );
	foreach ( dbDelta( $sql ) as $done ) {
		$line( array( 'answer', $done ) );
	}
	$show( 'delta' );
	foreach ( $tables as $table ) {
		$wpdb->query( "DROP TABLE `{$wpdb->prefix}$table`" );
	}
	exit;
}
$show( 'yoast' );
foreach ( $wpdb->get_results( "SELECT id, version FROM {$wpdb->prefix}yoast_migrations ORDER BY id", ARRAY_N ) as $row ) {
	$line( array_merge( array( 'migrated' ), $row ) );
}
$line( array( 'status', serialize( get_option( 'yoast_migrations_free' ) ) ) );
