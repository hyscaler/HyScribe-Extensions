<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// WPCF7_ContactForm::form_html() for a visitor, each case a form saved in
// a transaction rolled back after: its id, template, additional settings,
// locale, shortcode attributes as JSON, whether in the loop, the form's
// count on the page (0 when it prints none) and the markup, the texts in hex, into
// tests/golden/form.tsv.

$_SERVER['REQUEST_URI'] = '/sample-page/?a=1&b=2';
require '/var/www/html/wp-load.php';

$default = WPCF7_ContactFormTemplate::form();
$cases = array(
	array( $default ),
	array( "[text t]\n[email* e placeholder \"Your email\"]\n[url u class:x id:u1]\n[tel* p size:20 maxlength:15 minlength:5]" ),
	array( "[text a 10/80 readonly autocomplete:off \"Default\"]\n[text b minlength:50 maxlength:10]\n[text c id:dup][text d id:dup][text e id:wpcf7x]\n[text f list:opts tabindex:-2 autocomplete:given-name|family-name]" ),
	array( "[textarea m]\n[textarea* n 30x5/500 placeholder \"Say\"]\n[textarea o]Default <b>&amp;</b> \"q\"[/textarea]\n[textarea p cols:2 rows:3 \"0\"]" ),
	array( "[select s \"a\" \"b\" \"c\"]\n[select* t include_blank \"x\" \"y\"]\n[select u multiple default:1_3 \"1\" \"2\" \"3\"]\n[select v first_as_label \"Choose\" \"v1|after\" \"v2\"]\n[select w size]\n[select x size:3 \"&amp;\" \"<\"]" ),
	array( "[checkbox c \"one\" \"two\" \"three\"]\n[checkbox* d use_label_element label_first exclusive \"x\" \"y\"]\n[radio r default:2 \"a\" \"b\"]\n[checkbox f free_text tabindex:3 \"p\" \"Other\"]\n[radio g tabindex:0 \"m\" \"n\"]\n[checkbox h]" ),
	array( "[acceptance ok]I agree to the <a href=\"/terms\">terms</a>[/acceptance]\n[acceptance ok2 optional invert default:on class:z label_first \"Yes\"]\n[acceptance ok3]" ),
	array( "[number n min:1 max:10 step:2 \"5\"]\n[number* o placeholder \"How many\"]\n[range r]\n[range s min:1 max:2]\n[range t min:-.5 max:3]\n[range u min:10 max:1]\n[range* v min:1.5 max:2.5]" ),
	array( "[date d]\n[date* e min:2024-01-01 max:2025-12-31 step:7 \"2024-06-01\"]\n[date f placeholder \"When\"]" ),
	array( "[submit]\n[submit \"Go\" class:big id:go]\n[submit \"0\"]\n[response]\n[hidden h \"v\"]\n[hidden h2 default:shortcode_attr]\n[turnstile]" ),
	array( "<div class=\"row\">\n<p>Intro text\nsecond line</p>\n[text name]\n\n<fieldset><legend>Pick</legend>[radio r \"a\" \"b\"]</fieldset>\n<!-- note -->\n[[text escaped]]\n[text 1bad]\n</div>\n[response]" ),
	array( "[text t]", "demo_mode: on\nacceptance_as_validation: true" ),
	array( "[text t]", "subscribers_only: true" ),
	array( "[text t]", '', 'he_IL' ),
	array( "[text t]", '', 'pt_BR_formal' ),
	array( "[text t]", '', 'xx' ),
	array( "[text t]", '', 'en_US', array( 'html_id' => 'my form!', 'html_name' => 'n<a>', 'html_title' => 'Title "q"', 'html_class' => 'one two% 0 one' ) ),
	array( "[text t]", '', 'en_US', array( 'output' => 'raw_form' ) ),
	array( "<b>raw</b> [text t]", '', 'en_US', array( 'output' => 'raw_form' ) ),
	array( "[text t]", '', 'en_US', array(), true ),
	array( "[text* your-name]\n[submit \"Send\"]", '', 'en_US', array(), true ),
	array( "<svg><text>[text inside]</text></svg>\n\n[text after]" ),
	array( "[text t]", '', 'en_US', array(), false, '//evil' ),
);

$wpdb->query( 'START TRANSACTION' );
foreach ( $cases as $case ) {
	$form = $case[0];
	$settings = $case[1] ?? '';
	$locale = $case[2] ?? 'en_US';
	$atts = $case[3] ?? array();
	$loop = $case[4] ?? false;
	$action = $case[5] ?? null;

	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => 'Golden', 'locale' => 'en_US' ) );
	$contact_form->set_properties( array( 'form' => $form, 'additional_settings' => $settings ) );
	$id = $contact_form->save();
	update_post_meta( $id, '_locale', $locale );
	$contact_form = wpcf7_contact_form( $id );

	$GLOBALS['wp_query']->in_the_loop = $loop;
	$GLOBALS['post'] = $loop ? get_post( 1 ) : null;
	$filter = static fn () => $action . '#x';
	if ( $action ) {
		add_filter( 'wpcf7_form_action_url', $filter );
	}
	$options = shortcode_atts( array( 'id' => '', 'title' => '', 'html_id' => '', 'html_name' => '', 'html_title' => '', 'html_class' => '', 'output' => 'form' ), $atts, 'wpcf7' );
	$html = $contact_form->form_html( $options );
	remove_filter( 'wpcf7_form_action_url', $filter );

	$count = preg_match( '/wpcf7-f[0-9]+(?:-p[0-9]+)?-o([0-9]+)/', $html, $matches ) ? $matches[1] : 0;
	echo $id, "\t", bin2hex( $form ), "\t", bin2hex( $settings ), "\t", $locale, "\t",
		bin2hex( wp_json_encode( $options ) ), "\t", $loop ? 1 : 0, "\t", $count, "\t", bin2hex( $html ), "\n";
}
$wpdb->query( 'ROLLBACK' );
