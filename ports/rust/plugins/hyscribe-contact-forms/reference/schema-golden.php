<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The schema and refill routes the front end script reads, through
// rest_do_request() with contact forms saved in a transaction rolled back
// after, into tests/golden/schema.tsv: first each form and the site's
// options as submit-golden.php writes them, then for each request its
// route, which post (a form by its name, `post` or `missing`), the status
// and the data as JSON.

require '/var/www/html/wp-load.php';

$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );

$rules = <<<'FORM'
<p>[text* name minlength:2 maxlength:10 id:nm]</p>
[email em] [url site] [tel* phone]
[textarea* msg minlength:3 maxlength:20]
[select* color "Red" "Green|green@example.com"]
[select menu first_as_label "Pick" "One" "One" "" "Two"]
[checkbox* fruits "Apple" "Pear" "Apple" "Other"]
[checkbox free free_text "X" "Other"]
[radio size "S" "M"]
[checkbox extra exclusive "x" "y"]
[acceptance terms]Agree[/acceptance]
[submit "Send"]
FORM;
$forms = array(
	'default' => array(),
	'rules' => array( 'form' => $rules ),
	'messages' => array( 'messages' => array( 'invalid_required' => 'Fill <b>[your-name]</b> in at [_site_title].' ) ),
	'number' => array( 'form' => '[number* count min:1]' ),
);
$ids = array();
$wpdb->query( 'START TRANSACTION' );
foreach ( $forms as $key => $properties ) {
	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => "Golden $key", 'locale' => 'en_US' ) );
	if ( isset( $properties['messages'] ) ) {
		$properties['messages'] += $contact_form->prop( 'messages' );
	}
	$contact_form->set_properties( $properties );
	$ids[ $key ] = $contact_form->save();
	$form = wpcf7_contact_form( $ids[ $key ] );
	echo "form\t$key\t", $ids[ $key ], "\t", bin2hex( $json( array(
		'title' => $form->title(),
		'form' => $form->prop( 'form' ),
		'mail' => $form->prop( 'mail' ),
		'mail_2' => $form->prop( 'mail_2' ),
		'messages' => $form->prop( 'messages' ),
		'additional_settings' => $form->prop( 'additional_settings' ),
	) ) ), "\n";
}
foreach ( array( 'blogname', 'blogdescription', 'home', 'admin_email' ) as $option ) {
	echo "option\t$option\t", bin2hex( get_option( $option ) ), "\n";
}
$ids['post'] = 1;
$ids['missing'] = 999999;
foreach ( array( 'feedback/schema', 'refill' ) as $route ) {
	foreach ( $ids as $key => $id ) {
		$request = new WP_REST_Request( 'GET', "/contact-form-7/v1/contact-forms/$id/$route" );
		$response = rest_do_request( $request );
		$data = rest_get_server()->response_to_data( $response, false );
		echo "$route\t$key\t", $response->get_status(), "\t", $json( $data ), "\n";
	}
}
$wpdb->query( 'ROLLBACK' );
