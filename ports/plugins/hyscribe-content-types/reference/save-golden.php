<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Custom Post Type UI 1.19.3's saves and deletes do for each case
// of save-cases.tsv, as TSV: the case, the answer (hex), the error message
// its filters chose, whether the rename of posts or terms was asked for,
// whether the option `default_term_genre` went, whether the rewrite flush was
// asked for, the description its kses kept (hex) and the SHA-256 of the option
// afterwards (`absent` for none; the text with RAW=1). The form is filtered
// as filter_input() filters it, with filter_var(), since a command line has
// no request. Writes options and deletes them after each case.
// Run in the oracle with the plugin active: php save-golden.php <cases>

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';
wp_set_current_user( 1 );

function ct_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION );
}

function ct_filtered( $form, $arrays, $strings ) {
	$data = array();
	foreach ( $arrays as $item ) {
		$first = false;
		if ( isset( $form[ $item ] ) && is_array( $form[ $item ] ) ) {
			$first = filter_var( $form[ $item ], FILTER_SANITIZE_SPECIAL_CHARS, FILTER_REQUIRE_ARRAY );
		}
		if ( $first ) {
			$data[ $item ] = $first;
		}
	}
	foreach ( $strings as $item ) {
		$second = isset( $form[ $item ] ) && is_string( $form[ $item ] ) ? filter_var( $form[ $item ], FILTER_SANITIZE_SPECIAL_CHARS ) : false;
		if ( $second ) {
			$data[ $item ] = $second;
		}
	}
	return $data;
}

foreach ( file( $argv[1], FILE_IGNORE_NEW_LINES ) as $line ) {
	list( $label, $kind, $stored, $json ) = explode( "\t", $line );
	$form = json_decode( $json, true );
	$pt   = in_array( $kind, array( 'pt', 'ptdel' ), true );
	$opt  = $pt ? 'cptui_post_types' : 'cptui_taxonomies';
	if ( '-' !== $stored ) {
		update_option( $opt, json_decode( $stored, true ) );
	} else {
		delete_option( $opt );
	}
	update_option( 'default_term_genre', 'x' );
	delete_transient( 'cptui_flush_rewrite_rules' );
	$_POST       = wp_slash( $form );
	$description = '';
	try {
		if ( 'pt' === $kind ) {
			$data = ct_filtered( $form, array( 'cpt_custom_post_type', 'cpt_labels', 'cpt_supports', 'cpt_addon_taxes', 'update_post_types' ), array( 'cpt_original', 'cpt_type_status' ) );
			if ( ! empty( $_POST['cpt_custom_post_type']['description'] ) ) {
				$description = cptui_get_saved_description();
			}
			$result = cptui_update_post_type( $data );
		} elseif ( 'tax' === $kind ) {
			$data   = ct_filtered( $form, array( 'cpt_custom_tax', 'cpt_tax_labels', 'cpt_post_types', 'update_taxonomy' ), array( 'tax_original', 'cpt_tax_status' ) );
			$result = cptui_update_taxonomy( $data );
		} else {
			$field = $pt ? 'cpt_custom_post_type' : 'cpt_custom_tax';
			if ( isset( $form[ $field ] ) && is_array( $form[ $field ] ) ) {
				$data = filter_var( $form[ $field ], FILTER_SANITIZE_SPECIAL_CHARS, FILTER_REQUIRE_ARRAY );
			} elseif ( isset( $form[ $field ] ) ) {
				$data = $form[ $field ];
			} else {
				$data = false;
			}
			if ( $pt ) {
				$result = cptui_delete_post_type( $data );
			} else {
				$result = cptui_delete_taxonomy( $data );
			}
		}
	} catch ( Throwable $e ) {
		$result = 'fatal';
	}
	if ( is_string( $result ) && str_starts_with( $result, '<div' ) ) {
		$result = 'notice';
	}
	$error = '';
	foreach ( array( 'cptui_slug_has_quotes', 'cptui_slug_matches_post_type', 'cptui_slug_matches_taxonomy', 'cptui_slug_matches_page', 'cptui_empty_cpt_on_taxonomy' ) as $fn ) {
		if ( has_filter( 'cptui_custom_error_message', $fn ) ) {
			$error .= $fn;
		}
	}
	$convert = has_filter( 'cptui_convert_post_type_posts', '__return_true' ) || has_filter( 'cptui_convert_taxonomy_terms', '__return_true' );
	$after   = get_option( $opt, null );
	$text    = null === $after ? 'absent' : ct_json( $after );
	echo $label, "\t", bin2hex( (string) $result ), "\t", $error, "\t", $convert ? 'convert' : '-', "\t",
		false === get_option( 'default_term_genre', false ) ? 'term-deleted' : '-', "\t",
		get_transient( 'cptui_flush_rewrite_rules' ) ? 'flush' : '-', "\t", bin2hex( is_string( $description ) ? $description : "" ), "\t",
		getenv( 'RAW' ) || 'absent' === $text ? $text : hash( 'sha256', $text ), "\n";
	remove_all_filters( 'cptui_custom_error_message' );
	remove_all_filters( 'cptui_convert_post_type_posts' );
	remove_all_filters( 'cptui_convert_taxonomy_terms' );
	delete_option( $opt );
	delete_option( 'default_term_genre' );
	delete_transient( 'cptui_flush_rewrite_rules' );
}
