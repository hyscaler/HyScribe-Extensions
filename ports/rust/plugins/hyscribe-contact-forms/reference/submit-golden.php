<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Submissions to the feedback route over HTTP, as the front end script
// sends them (multipart, from 127.0.0.1), to forms saved for the run and
// deleted after, with the mail oracle.php keeps instead of sending, into
// tests/golden/submit.tsv: first the forms and the site's options the
// submissions read, then for each case its form, user agent and fields
// as JSON, the status, the answer as JSON, the mail as JSON, what
// wp_hash() signed under `wpcf7_submission` as JSON and the hooks the
// test add-on of oracle.php logged as JSON, texts in hex. Each signed
// text is checked against the answer's posted data hash.

require '/var/www/html/wp-load.php';

const MAIL_LOG = '/tmp/cf7-golden/mail.log';
const HASH_LOG = '/tmp/cf7-golden/hash.log';
const HOOKS_LOG = '/tmp/cf7-golden/hooks.log';
$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );

$rich = <<<'FORM'
<p>[text* name minlength:2 maxlength:10 id:nm]</p>
[email em] [url site id:wpcf7x] [tel* phone]
[textarea msg maxlength:20]
[select* color "Red" "Green|green@example.com"]
[checkbox* fruits "Apple" "Pear" "Other"]
[radio size "S" "M"]
[checkbox extra exclusive "x" "y"]
[acceptance terms]Agree[/acceptance]
[hidden ref "h1"]
[submit "Send"]
FORM;
$rich_mail = array(
	'subject' => '[_site_title] "[name]"',
	'sender' => 'Site <[_site_admin_email]>',
	'body' => "Name: [name]\nColor: [color] / [_raw_color]\nFruits: [fruits]\nSize: [size] [extra]\nIP: [_remote_ip]\nAgent: [_user_agent]\nSite: [_site_url] [_site_domain] [_site_description]\nForm: [_contact_form_title] [_invalid_fields]\nKept: [[name]] [unknown-tag] [name \"x\"]\nMessage:\n[msg]",
	'recipient' => '[_site_admin_email], [em]',
	'additional_headers' => "Reply-To: [em]\nX-Color: [color]\nno colon here",
	'attachments' => '',
	'use_html' => 0,
	'exclude_blank' => 0,
);
$rich_mail_2 = array(
	'active' => true,
	'subject' => 'Copy: [name]',
	'sender' => '[_site_title] <[_site_admin_email]>',
	'body' => "Site: [site]\nPhone: [phone]\nFixed line\n[ref]",
	'recipient' => '[em]',
	'additional_headers' => '',
	'attachments' => '',
	'use_html' => 0,
	'exclude_blank' => 1,
);
$pipes = <<<'FORM'
[text* your-name]
[email* your-email]
[select menu "One|one@example.com" "Two|two@example.com"]
[checkbox opts free_text "A" "Other"]
[textarea note]
FORM;
$pipes_mail = array(
	'subject' => 'Order from [your-name]',
	'sender' => '[_site_title] <[_site_admin_email]>',
	'body' => "Menu: [menu] ([_raw_menu])\nOptions: [opts]\nNote: [note]\n\n[_site_title]",
	'recipient' => '[menu]',
	'additional_headers' => "Cc: [your-email]\nX-Menu: [_raw_menu]",
	'attachments' => '',
	'use_html' => 0,
	'exclude_blank' => 1,
);
$types = <<<'FORM'
<p>[golden g placeholder "Hi"]</p>
[golden* req class:x]
[golden_list pick "A|a@example.com" "B"]
[golden_note note]
[golden_block "v1" "v2"]Some <b>inner</b>
text[/golden_block]
<p>[golden_one] [golden_one]</p>
[golden_odd odd]
[text t]
[submit "Send"]
FORM;
$types_mail = array(
	'subject' => 'Types [g]',
	'sender' => '[_site_title] <[_site_admin_email]>',
	'body' => "G: [g]\nReq: [req]\nPick: [pick] / [_raw_pick]\nNote: [note]\nOdd: [odd]\nAdded: [added]\nT: [t]",
	'recipient' => '[_site_admin_email]',
	'additional_headers' => '',
	'attachments' => '',
	'use_html' => 0,
	'exclude_blank' => 0,
);
$forms = array(
	'default' => array(),
	'rich' => array( 'form' => $rich, 'mail' => $rich_mail, 'mail_2' => $rich_mail_2 ),
	'demo' => array( 'additional_settings' => 'demo_mode: on' ),
	'subscribers' => array( 'additional_settings' => 'subscribers_only: true' ),
	'skip' => array( 'additional_settings' => "skip_mail: on\nacceptance_as_validation: off" ),
	'pipes' => array( 'form' => $pipes, 'mail' => $pipes_mail ),
	'addon' => array(),
	'types' => array( 'form' => $types, 'mail' => $types_mail ),
);
$ids = array();
foreach ( $forms as $key => $properties ) {
	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => "Golden $key", 'locale' => 'en_US' ) );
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
$disallowed = get_option( 'disallowed_keys' );
update_option( 'disallowed_keys', "a\nviagra\n" );
foreach ( array( 'blogname', 'blogdescription', 'home', 'admin_email', 'disallowed_keys' ) as $option ) {
	echo "option\t$option\t", bin2hex( get_option( $option ) ), "\n";
}

$default = array( 'your-name' => 'Ann', 'your-email' => 'ann@example.com', 'your-subject' => 'Hello', 'your-message' => "Line one\nLine two" );
$rich_ok = array(
	'name' => 'Bob', 'em' => 'bob@example.org', 'site' => 'https://example.net/x', 'phone' => '+81 (3) 1234-5678',
	'msg' => 'Short', 'color' => 'Green', 'fruits[0]' => 'Apple', 'fruits[1]' => 'Pear', 'size' => 'M',
	'terms' => '1', 'ref' => 'h1',
);
$types_ok = array( 'g' => 'hello', 'req' => 'yes', 'pick' => 'A', 'note' => 'n', 'odd' => 'o', 't' => 'plain' );
$ua = 'Mozilla/5.0 (golden)';
$cases = array(
	array( 'default', $ua, array() ),
	array( 'default', $ua, array( 'your-email' => 'not-an-email' ) + $default ),
	array( 'default', $ua, $default ),
	array( 'default', 'x', $default ),
	array( 'default', $ua, array( 'your-message' => 'Buy VIAGRA now' ) + $default ),
	array( 'default', $ua, array( 'your-name' => "  B\x01ob\x7f \u{3000}", '_wpcf7_extra' => 'kept out', 'more' => 'not a field' ) + $default ),
	array( 'rich', $ua, array( 'name' => 'B', 'em' => 'bob@', 'site' => 'ftp://example.net', 'phone' => '12', 'msg' => str_repeat( 'é', 21 ), 'color' => 'Blue', 'size' => '', 'terms' => '1' ) ),
	array( 'rich', $ua, array( 'name' => 'Bobby Tables Jr', 'size' => array( 'S', 'M' ), 'extra[0]' => 'x', 'extra[1]' => 'y' ) + $rich_ok ),
	array( 'rich', $ua, array( 'terms' => '' ) + $rich_ok ),
	array( 'rich', $ua, $rich_ok ),
	array( 'rich', $ua, array( 'site' => '', 'phone' => '0312345678', 'color' => 'Red', 'extra[0]' => 'y' ) + $rich_ok ),
	array( 'demo', $ua, $default ),
	array( 'subscribers', $ua, $default ),
	array( 'skip', $ua, $default ),
	array( 'default', $ua, array( 'your-name' => 'Zoë 名前', 'your-subject' => 'Re: [your-name] [[x]]', 'your-message' => '' ) + $default ),
	array( 'rich', $ua, array( 'site' => '', 'phone' => '0312345678', 'msg' => '', 'fruits[0]' => 'Other' ) + $rich_ok ),
	array( 'pipes', $ua, array( 'your-name' => 'Cy', 'your-email' => 'cy@example.com', 'menu' => 'Two', 'opts[0]' => 'A', 'opts[1]' => 'Other', '_wpcf7_free_text_opts' => ' typed ', 'note' => '' ) ),
	array( 'pipes', $ua, array( 'your-name' => 'Di', 'your-email' => 'di@example.com', 'menu' => 'One', 'note' => "Two\nlines" ) ),
	array( 'default', $ua, array( 'your-subject' => 'addon-invalid' ) + $default ),
	array( 'default', $ua, array( 'your-subject' => 'addon-invalid', 'your-name' => '' ) + $default ),
	array( 'default', $ua, array( 'your-subject' => 'addon-valid', 'your-email' => 'not-an-email' ) + $default ),
	array( 'default', $ua, array( 'your-subject' => 'addon-skip' ) + $default ),
	array( 'skip', $ua, array( 'your-subject' => 'addon-send' ) + $default ),
	array( 'demo', $ua, array( 'your-subject' => 'addon-skip' ) + $default ),
	array( 'subscribers', $ua, array( 'your-subject' => 'addon-invalid' ) + $default ),
	array( 'default', $ua, array( 'your-subject' => 'addon-blank' ) + $default ),
	array( 'default', $ua, array( 'your-subject' => 'addon-components' ) + $default ),
	array( 'rich', $ua, array( 'your-subject' => 'addon-blank' ) + $rich_ok ),
	array( 'addon', $ua, array( 'extra' => 'More' ) + $default ),
	array( 'addon', $ua, array( 'your-email' => 'nope' ) + $default ),
	array( 'default', $ua, array( 'your-subject' => 'addon-result' ) + $default ),
	array( 'demo', $ua, array( 'your-subject' => 'addon-result' ) + $default ),
	array( 'types', $ua, $types_ok ),
	array( 'types', $ua, array( 'g' => 'bad', 'req' => '' ) + $types_ok ),
	array( 'types', $ua, array( 'g' => 'spam' ) + $types_ok ),
	array( 'types', $ua, array( 'g' => 'change', 'pick' => array( 'A', 'B' ) ) + $types_ok ),
	array( 'types', 'x', $types_ok ),
	array( 'types', 'x', array( 'g' => 'ham' ) + $types_ok ),
	array( 'types', $ua, array( 'g' => 'ham', 't' => 'Buy viagra' ) + $types_ok ),
);
@mkdir( dirname( MAIL_LOG ), 0777, true );
chmod( dirname( MAIL_LOG ), 0777 );
foreach ( $cases as list( $key, $agent, $fields ) ) {
	$id = $ids[ $key ];
	$post = array( '_wpcf7' => $id, '_wpcf7_version' => WPCF7_VERSION, '_wpcf7_locale' => 'en_US', '_wpcf7_unit_tag' => "wpcf7-f$id-o1", '_wpcf7_container_post' => '0', '_wpcf7_posted_data_hash' => '' );
	foreach ( $fields as $name => $value ) {
		if ( is_array( $value ) ) {
			foreach ( $value as $n => $item ) {
				$post[ "{$name}[$n]" ] = $item;
			}
		} else {
			$post[ $name ] = $value;
		}
	}
	@unlink( MAIL_LOG );
	@unlink( HASH_LOG );
	@unlink( HOOKS_LOG );
	$curl = curl_init( "http://127.0.0.1/?rest_route=/contact-form-7/v1/contact-forms/$id/feedback" );
	curl_setopt_array( $curl, array( CURLOPT_POST => true, CURLOPT_POSTFIELDS => $post, CURLOPT_USERAGENT => $agent, CURLOPT_RETURNTRANSFER => true ) );
	$body = curl_exec( $curl );
	$status = curl_getinfo( $curl, CURLINFO_RESPONSE_CODE );
	$answer = json_decode( $body, true );
	$mail = file_exists( MAIL_LOG ) ? array_map( 'json_decode', file( MAIL_LOG, FILE_IGNORE_NEW_LINES ) ) : array();
	$signed = file_exists( HASH_LOG ) ? array_map( 'json_decode', file( HASH_LOG, FILE_IGNORE_NEW_LINES ) ) : array();
	$hooks = file_exists( HOOKS_LOG ) ? file( HOOKS_LOG, FILE_IGNORE_NEW_LINES ) : array();
	foreach ( $signed as $data ) {
		if ( ! empty( $answer['posted_data_hash'] ) && wp_hash( $data, 'wpcf7_submission' ) !== $answer['posted_data_hash'] ) {
			fwrite( STDERR, "the posted data hash is not wp_hash() of $data\n" );
			exit( 1 );
		}
	}
	echo "case\t$key\t", bin2hex( $agent ), "\t", bin2hex( $json( $post ) ), "\t", $status, "\t",
		bin2hex( $json( $answer ) ), "\t", bin2hex( $json( $mail ) ), "\t", bin2hex( $json( $signed ) ), "\t",
		bin2hex( implode( "\n", $hooks ) ), "\n";
}
@unlink( MAIL_LOG );
@unlink( HASH_LOG );
@unlink( HOOKS_LOG );
update_option( 'disallowed_keys', $disallowed );
foreach ( $ids as $id ) {
	wp_delete_post( $id, true );
}
