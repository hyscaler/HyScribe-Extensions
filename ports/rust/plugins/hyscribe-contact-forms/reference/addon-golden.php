<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// [contact-form-7] through do_shortcode() for a visitor, out of the loop,
// with the test add-on of oracle.php on the form's properties and hidden
// fields, over forms saved in a transaction rolled back after, into
// tests/golden/addon.tsv: each form's key, id and stored properties as
// JSON, then for each form its id, the markup and the hooks the add-on
// logged, texts in hex.

define( 'CF7_GOLDEN_ADDON', true );
$_SERVER['REQUEST_URI'] = '/?page_id=2';
require '/var/www/html/wp-load.php';

const HOOKS_LOG = '/tmp/cf7-golden/hooks.log';

$wpdb->query( 'START TRANSACTION' );
$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$saved = array();
foreach ( array( 'addon', 'plain' ) as $key ) {
	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => "Golden $key", 'locale' => 'en_US' ) );
	$id = $contact_form->save();
	$saved[] = $id;
	$stored = array( 'title' => get_the_title( $id ) );
	foreach ( array( 'form', 'mail', 'mail_2', 'messages', 'additional_settings' ) as $name ) {
		$stored[ $name ] = get_post_meta( $id, "_$name", true );
	}
	echo "form\t$key\t$id\t", bin2hex( $json( $stored ) ), "\n";
}
$GLOBALS['wp_query']->in_the_loop = false;
foreach ( $saved as $id ) {
	@unlink( HOOKS_LOG );
	$html = do_shortcode( "[contact-form-7 id=\"$id\"]" );
	$hooks = file_exists( HOOKS_LOG ) ? file_get_contents( HOOKS_LOG ) : '';
	echo "case\t", $id, "\t", bin2hex( $html ), "\t", bin2hex( rtrim( $hooks, "\n" ) ), "\n";
}
@unlink( HOOKS_LOG );
$wpdb->query( 'ROLLBACK' );
