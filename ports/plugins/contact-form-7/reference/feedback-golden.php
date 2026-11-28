<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The feedback route's answers to requests its checks refuse, through
// rest_do_request() with a contact form saved in a transaction rolled
// back after: the content type, which post (form, post or missing), the
// unit tag, then the status and the data as JSON, into
// tests/golden/feedback.tsv.

require '/var/www/html/wp-load.php';

$wpdb->query( 'START TRANSACTION' );
$contact_form = WPCF7_ContactForm::get_template( array( 'title' => 'Golden', 'locale' => 'en_US' ) );
$form = $contact_form->save();

$cases = array(
	array( 'application/json', 'form', 'wpcf7-f1-o1' ),
	array( '', 'form', 'wpcf7-f1-o1' ),
	array( 'text/plain; multipart/form-data', 'form', 'x' ),
	array( 'multipart/form-data; boundary=x', 'missing', 'wpcf7-f1-o1' ),
	array( 'multipart/form-data; boundary=x', 'post', 'wpcf7-f1-o1' ),
	array( 'multipart/form-data; boundary=x', 'form', '' ),
	array( 'multipart/form-data; boundary=x', 'form', '!@ #' ),
);

foreach ( $cases as list( $type, $which, $unit_tag ) ) {
	$id = array( 'form' => $form, 'post' => 1, 'missing' => 999999 )[ $which ];
	$request = new WP_REST_Request( 'POST', "/contact-form-7/v1/contact-forms/$id/feedback" );
	if ( '' !== $type ) {
		$request->set_header( 'Content-Type', $type );
	}
	$request->set_body_params( array( '_wpcf7_unit_tag' => $unit_tag ) );
	$response = rest_do_request( $request );
	$data = rest_get_server()->response_to_data( $response, false );
	echo $type, "\t", $which, "\t", $unit_tag, "\t", $response->get_status(), "\t",
		wp_json_encode( $data, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "\n";
}
$wpdb->query( 'ROLLBACK' );
