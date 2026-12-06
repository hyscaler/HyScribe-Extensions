<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Custom Post Type UI 1.19.3's import does for each case of
// import-cases.tsv (the texts of the two import boxes, `-` for one left
// out), as TSV: the case, the notice its answer adds (`-` for none), the SHA-256
// of the two options afterwards (`absent` for none; the text with RAW=1) and
// whether the rewrite flush was asked for. A stored post type and taxonomy
// are there before each case. The nonce check is the one wp-cli skips.
// Run in the oracle with the plugin active: php import-golden.php <cases>

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';
define( 'WP_CLI', true );
wp_set_current_user( 1 );

function ct_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION );
}

function ct_show( $name ) {
	$value = get_option( $name, null );
	if ( null === $value ) {
		return 'absent';
	}
	return getenv( 'RAW' ) ? ct_json( $value ) : hash( 'sha256', ct_json( $value ) );
}

foreach ( file( $argv[1], FILE_IGNORE_NEW_LINES ) as $line ) {
	list( $label, $post, $tax ) = explode( "\t", $line );
	update_option( 'cptui_post_types', array( 'movie' => array( 'name' => 'movie' ) ) );
	update_option( 'cptui_taxonomies', array( 'genre' => array( 'name' => 'genre' ) ) );
	delete_transient( 'cptui_flush_rewrite_rules' );
	$_POST = array();
	if ( '-' !== $post ) {
		$_POST['cptui_post_import'] = $post;
	}
	if ( '-' !== $tax ) {
		$_POST['cptui_tax_import'] = $tax;
	}
	$_POST = wp_slash( $_POST );
	try {
		cptui_do_import_types_taxes();
	} catch ( Throwable $e ) {
		echo $label, "\tfatal\n";
		continue;
	}
	$notice = '-';
	foreach ( array( 'import_success', 'import_fail', 'nonce_fail' ) as $name ) {
		if ( has_action( 'admin_notices', "cptui_{$name}_admin_notice" ) ) {
			$notice = $name;
		}
	}
	echo $label, "\t", $notice, "\t", ct_show( 'cptui_post_types' ), "\t", ct_show( 'cptui_taxonomies' ), "\t",
		get_transient( 'cptui_flush_rewrite_rules' ) ? 'flush' : '-', "\n";
	remove_all_actions( 'admin_notices' );
	delete_option( 'cptui_post_types' );
	delete_option( 'cptui_taxonomies' );
	delete_transient( 'cptui_flush_rewrite_rules' );
}
