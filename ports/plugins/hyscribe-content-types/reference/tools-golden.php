<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints the Tools screen of Custom Post Type UI 1.19.3 as the administrator
// sees it, for each case of tools-cases.tsv (the tab, then the stored post
// types and taxonomies as JSON, `-` for none), as one line each: the case and
// the page's HTML in hex, its nonce replaced by %nonce%. Run in the oracle with
// the plugin active: php tools-golden.php <cases>

ini_set( 'display_errors', '0' );
define( 'WP_ADMIN', true );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/admin.php';
wp_set_current_user( 1 );
set_current_screen( 'toplevel_page_cptui_main_menu' );
$GLOBALS['title'] = 'Custom Post Type UI tools';

foreach ( file( $argv[1], FILE_IGNORE_NEW_LINES ) as $line ) {
	list( $label, $tab, $types, $taxes ) = explode( "\t", $line );
	foreach ( array( 'cptui_post_types' => $types, 'cptui_taxonomies' => $taxes ) as $name => $json ) {
		if ( '-' === $json ) {
			delete_option( $name );
		} else {
			update_option( $name, json_decode( $json, true ) );
		}
	}
	$_GET                   = array( 'page' => 'cptui_tools' );
	$_SERVER['REQUEST_URI'] = '/wp-admin/admin.php?page=cptui_tools';
	if ( 'post_types' !== $tab ) {
		$_GET['action']          = $tab;
		$_SERVER['REQUEST_URI'] .= '&action=' . $tab;
	}
	ob_start();
	cptui_tools();
	$html = preg_replace( '/(name="cptui_typetaximport_nonce_field" value=")[0-9a-f]+/', '$1%nonce%', ob_get_clean() );
	echo $label, "\t", bin2hex( $html ), "\n";
	delete_option( 'cptui_post_types' );
	delete_option( 'cptui_taxonomies' );
}
