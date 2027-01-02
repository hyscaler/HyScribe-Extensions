<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints, as TSV of JSON columns, Getwid's settings screen as the
// administrator sees it in the state named as the argument, which
// admin-state.php stored before this process started: the getwid options
// and the admin email as stored once Getwid loaded (`option`), each
// group's settings_fields() (`fields`), each group's do_settings_sections()
// with every field's callback marked "\x01<field id>\x01" (`sections`), the
// page for each tab asked (`page`) and the notices for each query
// (`notices`). With `sanitize` as a second argument it also prints
// rest_sanitize_boolean() of each value of sanitize.list. Nonces are
// %nonce%, the site's address %site% and the number do_settings_sections()
// gives a section in the request %n%. Run in the PHP container with
// Getwid active, as the administrator.
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
require_once ABSPATH . 'wp-admin/includes/template.php';
wp_set_current_user( 1 );
$state = $argv[1];
$page  = getwid()->settingsPage();
$page->registerSettingsGroups();
$page->registerFields();
$GLOBALS['title']   = esc_html_x( 'Getwid Settings', 'Settings page title', 'getwid' );
$GLOBALS['pagenow'] = 'options-general.php';

function hs_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

function hs_mask( $html ) {
	$nonces = array( wp_create_nonce( 'getwid_nonce_save_instagram_token' ) );
	foreach ( array( 'general', 'appearance', 'blocks' ) as $group ) {
		$nonces[] = wp_create_nonce( "getwid_$group-options" );
	}
	$html = str_replace( $nonces, '%nonce%', $html );
	// do_settings_sections() numbers the sections it prints in a request.
	$html = preg_replace( '/(id="wp-settings-section-[a-z_]+)-\d+"/', '$1-%n%"', $html );
	return str_replace( untrailingslashit( home_url() ), '%site%', $html );
}

function hs_printed( $callback ) {
	ob_start();
	$callback();
	return hs_mask( ob_get_clean() );
}

function hs_row( ...$columns ) {
	echo implode( "\t", $columns ), "\n";
}

global $wpdb;
$rows = $wpdb->get_results( "SELECT option_name, option_value FROM {$wpdb->options} WHERE option_name LIKE 'getwid\\_%' OR option_name LIKE 'getwid/%' OR option_name = 'admin_email' ORDER BY option_name" );
foreach ( $rows as $row ) {
	hs_row( 'option', $state, hs_json( $row->option_name ), hs_json( $row->option_value ) );
}

foreach ( array( 'general', 'appearance', 'blocks' ) as $group ) {
	$_SERVER['REQUEST_URI'] = "/wp-admin/options-general.php?page=getwid&active_tab=$group";
	hs_row( 'fields', $state, $group, hs_json( hs_printed( function () use ( $group ) { settings_fields( "getwid_$group" ); } ) ) );
	global $wp_settings_fields;
	$kept = $wp_settings_fields;
	foreach ( $wp_settings_fields[ "getwid_$group" ] as $section => $fields ) {
		foreach ( $fields as $id => $field ) {
			$wp_settings_fields[ "getwid_$group" ][ $section ][ $id ]['callback'] = function () use ( $id ) {
				echo "\x01$id\x01";
			};
		}
	}
	hs_row( 'sections', $state, $group, hs_json( hs_printed( function () use ( $group ) { do_settings_sections( "getwid_$group" ); } ) ) );
	$wp_settings_fields = $kept;
}

foreach ( array( 'general', 'appearance', 'blocks', 'post_templates', 'nope', '' ) as $tab ) {
	$_GET = array( 'page' => 'getwid' );
	if ( '' !== $tab ) {
		$_GET['active_tab'] = $tab;
	}
	$_SERVER['REQUEST_URI'] = '/wp-admin/options-general.php?' . http_build_query( $_GET );
	hs_row( 'page', $state, $tab, hs_json( hs_printed( array( $page, 'renderPage' ) ) ) );
}

$queries = array(
	'page=getwid',
	'page=getwid&getwid-instagram-success=1',
	'page=getwid&instagram-error=',
	'page=other&getwid-instagram-success=1&instagram-error=1',
	'',
);
foreach ( $queries as $query ) {
	parse_str( $query, $_GET );
	remove_all_actions( 'admin_notices' );
	getwid()->instagramTokenManager()->error_message();
	$page->checkInstagramQueryURL();
	hs_row( 'notices', $state, hs_json( $query ), hs_json( hs_printed( function () { do_action( 'admin_notices' ); } ) ) );
}

if ( isset( $argv[2] ) && 'sanitize' === $argv[2] ) {
	foreach ( file( __DIR__ . '/sanitize.list', FILE_IGNORE_NEW_LINES ) as $line ) {
		$value = json_decode( $line, true );
		hs_row( 'sanitize', $line, hs_json( rest_sanitize_boolean( $value ) ) );
	}
}
