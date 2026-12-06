<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The rows a write can touch, one line each, for golden.sh to diff: the
// options, the meta tables, and every table core does not make with its
// definition and rows. Times near now are masked as %now%.

require '/var/www/html/wp-load.php';

global $wpdb;

$now  = time();
$mask = function ( $text ) use ( $now ) {
	$text = preg_replace_callback(
		'/\b1[0-9]{9}\b/',
		fn( $m ) => abs( (int) $m[0] - $now ) < 86400 ? '%now%' : $m[0],
		$text
	);
	$text = preg_replace_callback(
		'/\b20[0-9]{2}-[01][0-9]-[0-3][0-9][ T][0-2][0-9]:[0-5][0-9]:[0-5][0-9](\+00:00)?/',
		fn( $m ) => abs( strtotime( $m[0] . ( isset( $m[1] ) ? '' : ' UTC' ) ) - $now ) < 86400 ? '%now%' : $m[0],
		$text
	);
	// A serialized string's length changes with its mask.
	return preg_replace_callback(
		'/s:[0-9]+:"([^"]*%now%[^"]*)";/',
		fn( $m ) => 's:' . strlen( $m[1] ) . ':"' . $m[1] . '";',
		$text
	);
};
$line = function ( array $fields ) use ( $mask ) {
	$fields = array_map( fn( $f ) => addcslashes( $mask( (string) $f ), "\\\t\n\r" ), $fields );
	echo implode( "\t", $fields ), "\n";
};

foreach ( $wpdb->get_results( "SELECT option_name, autoload, option_value FROM $wpdb->options ORDER BY option_name", ARRAY_N ) as $row ) {
	if ( '_transient_doing_cron' === $row[0] ) {
		continue;
	}
	$line( array_merge( array( 'option' ), $row ) );
}
foreach ( array( 'usermeta' => 'user_id', 'postmeta' => 'post_id', 'termmeta' => 'term_id' ) as $table => $id ) {
	$sql = "SELECT $id, meta_key, meta_value FROM {$wpdb->$table} ORDER BY $id, meta_key, meta_value";
	foreach ( $wpdb->get_results( $sql, ARRAY_N ) as $row ) {
		$line( array_merge( array( $table ), $row ) );
	}
}
$core = array_map( fn( $t ) => $wpdb->prefix . $t, $wpdb->tables( 'all', false ) );
foreach ( $wpdb->get_col( 'SHOW TABLES' ) as $table ) {
	if ( in_array( $table, $core, true ) ) {
		continue;
	}
	$create = $wpdb->get_row( "SHOW CREATE TABLE `$table`", ARRAY_N )[1];
	$line( array( 'table', $table, preg_replace( '/ AUTO_INCREMENT=[0-9]+/', '', $create ) ) );
	foreach ( $wpdb->get_results( "SELECT * FROM `$table` ORDER BY 1", ARRAY_N ) as $row ) {
		$line( array_merge( array( 'row', $table ), $row ) );
	}
}
