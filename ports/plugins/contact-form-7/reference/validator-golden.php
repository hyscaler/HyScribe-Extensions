<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Contact Form 7's configuration validator, into tests/golden/validator.tsv.
// Each `case` is a form built from the template with some properties set,
// saved, validated and saved as the editor's save does, in a transaction
// rolled back after; `home` sets home_url() for the case. Rows: `case`,
// name, home, the form's properties as JSON, the `_config_validation` row
// as JSON (empty when deleted) and collect_error_messages() with entities
// decoded; `restore`, name, a stored value as JSON, count_errors() and the
// messages. Text fields are hex.

require '/var/www/html/wp-load.php';

function cf7_validator_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

// name, home (empty for the oracle's), and the properties set.
function cf7_validator_cases() {
	$mail = static fn ( $parts ) => array( 'mail' => $parts );
	$form = static fn ( $text ) => array( 'form' => $text );
	$tags = "[text* your-name] [email* your-email] [text* your-subject] [textarea your-message]\n";
	return array(
		array( 'template', '', array() ),
		array( 'template-domain', 'https://example.test', array() ),
		array( 'template-www', 'https://www.Example.test/blog', array() ),
		array( 'template-ip', 'http://192.0.2.7', array() ),
		array( 'template-ipv6', 'http://[2001:db8::1]:8080', array() ),
		array( 'sender-domain', 'https://example.test', $mail( array( 'sender' => 'Site <site@example.test>, other@sub.example.test' ) ) ),
		array( 'sender-elsewhere', 'https://example.test', $mail( array( 'sender' => 'Site <site@elsewhere.test>' ) ) ),
		array( 'sender-tags', 'https://example.test', $mail( array( 'sender' => '[your-name] <[your-email]>' ) ) ),
		array( 'sender-admin', 'https://example.test', $mail( array( 'sender' => '[_site_admin_email]' ) ) ),
		array( 'sender-invalid', '', $mail( array( 'sender' => 'not an address', 'recipient' => 'a@example.test, bad' ) ) ),
		array( 'sender-quoted', 'https://example.test', $mail( array( 'sender' => '"Doe, \\"J\\"" <j@example.test>', 'recipient' => '\'x <y@example.test>' ) ) ),
		array( 'sender-angle', '', $mail( array( 'sender' => '<>', 'recipient' => 'a<b@example.test>' ) ) ),
		array( 'recipient-empty', '', $mail( array( 'recipient' => '' ) ) ),
		array( 'recipient-blank-tag', '', $mail( array( 'recipient' => '[your-message]' ) ) ),
		array( 'recipient-unsafe', '', $mail( array( 'recipient' => '[your-email]' ) ) ),
		array( 'recipient-unsafe-subscribers', '', $mail( array( 'recipient' => '[your-email]' ) ) + array( 'additional_settings' => 'subscribers_only: true' ) ),
		array( 'recipient-escaped', '', $mail( array( 'recipient' => '[[your-email]]' ) ) ),
		array( 'recipient-raw', '', $form( $tags . '[select* to "Sales|sales@example.test" "Support|help@example.test"]' ) + $mail( array( 'recipient' => '[_raw_to]', 'sender' => '[to]' ) ) ),
		array( 'recipient-select', 'https://example.test', $form( $tags . '[select* to "a@example.test" "b@example.test" "0" ""]' ) + $mail( array( 'recipient' => '[to]', 'sender' => '[to]' ) ) ),
		array( 'recipient-select-text', '', $form( $tags . '[checkbox to "a@example.test" "Sales"]' ) + $mail( array( 'recipient' => '[to]', 'subject' => '[to]' ) ) ),
		array( 'recipient-free-text', '', $form( $tags . '[radio to free_text "a@example.test"]' ) + $mail( array( 'recipient' => '[to]' ) ) ),
		array( 'special-tags', '', $mail( array( 'subject' => '[_remote_ip][_user_login][_user_email][_user_agent]', 'recipient' => '[_post_author_email]', 'body' => '[_user_url]' ) ) ),
		array( 'special-tags-subscribers', '', $mail( array( 'subject' => '[_user_login]', 'body' => '[_user_email]' ) ) + array( 'additional_settings' => 'subscribers_only: on' ) ),
		array( 'maybe-empty', '', $mail( array( 'subject' => '[your-message]', 'body' => " [your-message] \n" ) ) ),
		array( 'required-fields', '', $form( "[date* d] [number* n] [range r] [url* u]" ) + $mail( array( 'subject' => '[d][n]', 'body' => '[r]', 'recipient' => '[u]' ) ) ),
		array( 'headers', '', $mail( array( 'additional_headers' => "Bogus header line\nReply-To: not-an-email\nReply-to:\nCc: [your-email]\nBcc: ok@example.test\nX-Custom: anything\nCC: bad address" ) ) ),
		array( 'headers-unsafe-bcc', '', $mail( array( 'additional_headers' => 'Bcc: "[your-name]" <[your-email]>' ) ) ),
		array( 'attachments-tags', '', $mail( array( 'attachments' => "[file-1]\n\n [file-2]" ) ) ),
		array( 'mail-2-active', '', array( 'mail_2' => array( 'active' => true, 'sender' => 'x', 'recipient' => '[your-email]', 'subject' => '', 'body' => 'b' ) ) ),
		array( 'mail-2-inactive', '', array( 'mail_2' => array( 'active' => false, 'sender' => 'x' ) ) ),
		array( 'demo-mode', '', $mail( array( 'sender' => 'x' ) ) + array( 'additional_settings' => "demo_mode: on" ) ),
		array( 'skip-mail', '', $mail( array( 'sender' => 'x' ) ) + array( 'additional_settings' => "skip_mail: true" ) ),
		array( 'labels', '', $form( "<label>[text a][text b]</label>\n<label class=\"x\">\n[checkbox c \"1\" \"2\"]</label><label>[submit] [count a] [text c]</label><label></label> [text d]</label>" ) ),
		array( 'labels-free-text', '', $form( "<label>[checkbox c free_text \"1\"]</label><labelx>[text a][text b]</label>" ) ),
		array( 'labels-single', '', $form( "<label>[text a]</label><label\t>[acceptance b]</label><label>[text c]" ) ),
		array( 'names', '', $form( "[text name] [text* page] [text name] [email author] [submit page]" ) ),
		array( 'form-element', '', $form( "<FORM\tmethod=post>[text a]" ) ),
		array( 'form-end', '', $form( "[text a]</Form>" ) ),
		array( 'form-like', '', $form( "<formx>[text a]<form" ) ),
		array( 'dots-colons', '', $form( "[text a.b] [text c:d] [submit \"a.b:c\"]" ) ),
		array( 'stripe', '', $form( "[stripe]" ) ),
		array( 'stripe-inert', '', $form( "[stripe] inert-on-payment-required" ) ),
		array( 'stripe-quiz', '', $form( "[stripe] inert-on-payment-required [quiz q \"1+1?|2\"]" ) ),
		array( 'file', '', $form( "[file f limit:10mb]" ) ),
		array( 'attachments-file', '', $mail( array( 'attachments' => 'uploads/missing.pdf' ) ) ),
		array( 'messages', '', array( 'messages' => array( 'mail_sent_ok' => 'Sent <b>ok</b>', 'mail_sent_ng' => ' padded ', 'spam' => 'a < b', 'captcha_not_match' => '<i>x</i>', 'invalid_email' => 'fine' ) ) ),
		array( 'messages-empty', '', array( 'messages' => array() ) ),
		array( 'deprecated', '', array( 'additional_settings' => "on_sent_ok: \"alert('x');\"\nskip_mail: off" ) ),
		array( 'deprecated-submit', '', array( 'additional_settings' => "on_submit :" ) ),
		array( 'everything', 'https://example.test', $form( "<label>[text a][text b]</label> [text name] <form> [text a.b:c]" ) + array(
			'mail' => array( 'subject' => '', 'sender' => 'x@elsewhere.test', 'recipient' => '[b]', 'additional_headers' => 'Nope', 'body' => '' ),
			'messages' => array( 'mail_sent_ok' => '<p>x</p>' ),
			'additional_settings' => 'on_submit: x',
		) ),
	);
}

function cf7_validator_restores() {
	$link = static fn ( $code ) => 'https://contactform7.com/configuration-errors/' . strtr( $code, '_', '-' );
	return array(
		array( 'none', '' ),
		array( 'stored', array(
			'mail.sender' => array( array( 'code' => 'invalid_mailbox_syntax', 'args' => array( 'message' => 'Invalid mailbox syntax is used.', 'params' => array(), 'link' => $link( 'invalid_mailbox_syntax' ) ) ) ),
			'form.body' => array(
				array( 'code' => 'unavailable_names', 'args' => array( 'message' => 'Unavailable names (%NAMES%) and %names% and %x-y%.', 'params' => array( 'names' => '"m", "p"', 'x-y' => 'z' ), 'link' => $link( 'unavailable_names' ) ) ),
				array( 'code' => 'upload_filesize_overlimit', 'args' => array( 'message' => 'Size exceeds PHP&#8217;s &amp; &lt;b&gt; &quot;x&quot; &#39;y&#x27; &#x2014; &#0; &#xFFFE; &#65; & a;', 'params' => array() ) ),
				array( 'code' => 'unknown_code', 'args' => array( 'message' => 'Kept out.' ) ),
				array( 'code' => '', 'args' => array() ),
				array( 'code' => 'dots_in_names' ),
				array( 'code' => 'colons_in_names', 'args' => array( 'link' => null, 'message' => '0', 'extra' => 1 ) ),
			),
			'messages.spam' => array(),
		) ),
		array( 'listed', array( array( array( 'code' => 'maybe_empty', 'args' => array( 'message' => 'There is a possible empty field.', 'params' => array(), 'link' => $link( 'maybe_empty' ) ) ) ) ) ),
	);
}

global $wpdb;
wp_set_current_user( 1 );
foreach ( cf7_validator_cases() as list( $name, $home, $props ) ) {
	$wpdb->query( 'START TRANSACTION' );
	$filter = static fn () => $home;
	if ( '' !== $home ) {
		add_filter( 'pre_option_home', $filter );
	}
	$form = WPCF7_ContactForm::get_template( array( 'title' => $name, 'locale' => 'en_US' ) );
	if ( isset( $props['mail'] ) ) {
		$props['mail'] = array_merge( $form->prop( 'mail' ), $props['mail'] );
	}
	if ( isset( $props['mail_2'] ) ) {
		$props['mail_2'] = array_merge( $form->prop( 'mail_2' ), $props['mail_2'] );
	}
	$form->set_properties( $props );
	$id = $form->save();
	$form = wpcf7_contact_form( $id );
	$validator = new WPCF7_ConfigValidator( $form );
	$validator->validate();
	$validator->save();
	$stored = $wpdb->get_var( $wpdb->prepare( "SELECT meta_value FROM $wpdb->postmeta WHERE post_id = %d AND meta_key = '_config_validation'", $id ) );
	$stored = null === $stored ? '' : cf7_validator_json( maybe_unserialize( $stored ) );
	$messages = cf7_validator_json( $validator->collect_error_messages( array( 'decodes_html_entities' => true ) ) );
	echo "case\t$name\t", bin2hex( $home ), "\t", bin2hex( cf7_validator_json( $form->get_properties() ) ), "\t", bin2hex( $stored ), "\t", bin2hex( $messages ), "\n";
	remove_filter( 'pre_option_home', $filter );
	$wpdb->query( 'ROLLBACK' );
}
foreach ( cf7_validator_restores() as list( $name, $stored ) ) {
	$wpdb->query( 'START TRANSACTION' );
	$id = WPCF7_ContactForm::get_template( array( 'title' => $name ) )->save();
	update_post_meta( $id, '_config_validation', $stored );
	$validator = new WPCF7_ConfigValidator( wpcf7_contact_form( $id ) );
	$validator->restore();
	$messages = cf7_validator_json( $validator->collect_error_messages( array( 'decodes_html_entities' => true ) ) );
	echo "restore\t$name\t", bin2hex( cf7_validator_json( $stored ) ), "\t", $validator->count_errors(), "\t", bin2hex( $messages ), "\n";
	$wpdb->query( 'ROLLBACK' );
}
