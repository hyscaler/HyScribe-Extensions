<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// CookieYes 3.5.10's first install for install.sh. Run in the PHP container
// as www-data: `install.php reset` removes the plugin's tables and options,
// and `install.php dump <site url>` prints what its first install stored as
// tab separated rows: the three tables' rows (dates written as @date@),
// the options the port stores (the site's address written as @site@, the
// install time as @time@) and the template's markup and styles.
require '/var/www/html/wp-load.php';
global $wpdb;
$tables = array( 'cky_banners', 'cky_cookie_categories', 'cky_cookies' );

if ( 'reset' === $argv[1] ) {
	update_option( 'active_plugins', array() );
	foreach ( $tables as $table ) {
		$wpdb->query( "DROP TABLE IF EXISTS {$wpdb->prefix}$table" );
	}
	$wpdb->query( "DELETE FROM {$wpdb->options} WHERE option_name LIKE 'cky\_%' OR option_name LIKE '\_transient\_%cky%' OR option_name LIKE '\_transient\_timeout\_%cky%' OR option_name = 'wt_cli_version'" );
	wp_cache_flush();
	return;
}

$site = $argv[2];
$mask = function ( $value ) use ( $site ) {
	array_walk_recursive(
		$value,
		function ( &$text ) use ( $site ) {
			$text = is_string( $text ) ? str_replace( $site, '@site@', $text ) : $text;
		}
	);
	return wp_json_encode( $value );
};
foreach ( $tables as $table ) {
	$schema = $wpdb->get_row( "SHOW CREATE TABLE {$wpdb->prefix}$table", ARRAY_N );
	echo 'schema', "\t", $table, "\t", str_replace( array( "\n", "\t" ), array( '\n', '\t' ), preg_replace( '/ AUTO_INCREMENT=\d+/', '', $schema[1] ) ), "\n";
	foreach ( $wpdb->get_results( "SELECT * FROM {$wpdb->prefix}$table ORDER BY 1", ARRAY_A ) as $row ) {
		$row['date_created']  = '@date@';
		$row['date_modified'] = '@date@';
		echo 'row', "\t", $table, "\t", wp_json_encode( $row ), "\n";
	}
}
$settings                     = get_option( 'cky_settings' );
$settings['site']['installed'] = '@time@';
echo 'option', "\t", 'cky_settings', "\t", $mask( $settings ), "\n";
$template = get_option( 'cky_banner_template' );
foreach ( $template as $lang => $entry ) {
	echo 'option', "\t", 'cky_banner_template', "\t", $lang, "\t", $mask( $entry ), "\n";
}
