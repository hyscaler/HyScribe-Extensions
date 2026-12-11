<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// [contact-form-7] through do_shortcode() for a visitor, on a page whose
// request URI, loop and post are set, with forms saved in a transaction
// rolled back after: the shortcode, whether in the loop, then the markup
// in hex, into tests/golden/shortcode.tsv, after each form's id, hash and
// title, then the first form's in a feed; %id<n>% and %hash<n>% stand
// for the nth form's id and hash.

$_SERVER['REQUEST_URI'] = '/?page_id=2';
require '/var/www/html/wp-load.php';

$wpdb->query( 'START TRANSACTION' );
$saved = array();
foreach ( array( 'Golden one', 'Golden "two"' ) as $title ) {
	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => $title, 'locale' => 'en_US' ) );
	$saved[] = wpcf7_contact_form( $contact_form->save() );
}
foreach ( $saved as $form ) {
	echo "form\t", $form->id(), "\t", $form->hash(), "\t", bin2hex( $form->title() ), "\n";
}
$cases = array(
	array( '[contact-form-7 id="%hash0%" title="Golden one"]', true ),
	array( '[contact-form-7 id="%id1%"]', true ),
	array( '[contact-form-7 title="Golden one"]', false ),
	array( '[contact-form-7 id="%hash1%" html_class="extra" html_id="f"]', false ),
	array( '[contact-form-7 id="999999"]', false ),
	array( '[contact-form-7 title="None"]', true ),
);
foreach ( $cases as list( $shortcode, $loop ) ) {
	$given = $shortcode;
	foreach ( $saved as $n => $form ) {
		$given = str_replace( array( "%hash$n%", "%id$n%" ), array( substr( $form->hash(), 0, 7 ), $form->id() ), $given );
	}
	$GLOBALS['wp_query']->in_the_loop = $loop;
	$GLOBALS['post'] = $loop ? get_post( 2 ) : null;
	echo "case\t", $shortcode, "\t", $loop ? 1 : 0, "\t", bin2hex( do_shortcode( $given ) ), "\n";
}
$GLOBALS['wp_query']->is_feed = true;
echo "feed\t", bin2hex( do_shortcode( '[contact-form-7 title="Golden one"]' ) ), "\n";
$wpdb->query( 'ROLLBACK' );
