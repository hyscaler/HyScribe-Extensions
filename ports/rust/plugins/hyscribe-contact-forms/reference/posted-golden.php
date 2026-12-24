<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Submissions without JavaScript: for each case $_POST and the client set
// as a page view gets them, wpcf7_control_init() as parse_request runs it,
// then the form's [contact-form-7] on a page out of the loop, each case in
// a PHP process of its own as a request is, over forms saved for the run
// and deleted after and the mail oracle.php keeps instead of sending,
// into tests/golden/posted.tsv: first the forms and
// the site's options the submissions read, then for each case its form,
// user agent and fields as JSON, the submission's status (empty when none
// was made), the number of mails and the markup, texts in hex.

$_SERVER['REQUEST_URI'] = '/?page_id=2';
require '/var/www/html/wp-load.php';

$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );

$rich = <<<'FORM'
<p>[text* name minlength:2 maxlength:10 id:nm]</p>
[email em] [url site id:wpcf7x] [tel* phone]
[textarea msg maxlength:20]
[select* color "Red" "Green|green@example.com"]
[select multi multiple "a" "b" "c"]
[checkbox* fruits "Apple" "Pear" "Other"]
[checkbox opts free_text "A" "Other"]
[radio size "S" "M"]
[acceptance terms]Agree[/acceptance]
[hidden ref "h1"]
[response]
[submit "Send"]
FORM;
$forms = isset( $argv[1] ) ? array() : array(
	'default' => array(),
	'rich' => array( 'form' => $rich ),
	'subscribers' => array( 'additional_settings' => 'subscribers_only: true' ),
	'number' => array( 'form' => '[number n] [submit]' ),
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
if ( ! isset( $argv[1] ) ) {
	$disallowed = get_option( 'disallowed_keys' );
	update_option( 'disallowed_keys', "a\nviagra\n" );
	foreach ( array( 'blogname', 'blogdescription', 'home', 'admin_email', 'disallowed_keys' ) as $option ) {
		echo "option\t$option\t", bin2hex( get_option( $option ) ), "\n";
	}
}

$default = array( 'your-name' => 'Ann <b>', 'your-email' => 'ann@example.com', 'your-subject' => 'Hello "there"', 'your-message' => "Line one\nLine two & more" );
$rich_ok = array(
	'name' => 'Bob', 'em' => 'bob@example.org', 'site' => 'https://example.net/x', 'phone' => '+81 (3) 1234-5678',
	'msg' => 'Short', 'color' => 'Green', 'multi[0]' => 'a', 'multi[1]' => 'c', 'fruits[0]' => 'Apple', 'fruits[1]' => 'Pear',
	'opts[0]' => 'Other', '_wpcf7_free_text_opts' => ' typed ', 'size' => 'M', 'terms' => '1', 'ref' => 'h1',
);
$ua = 'Mozilla/5.0 (golden)';
$cases = array(
	array( 'default', array() ),
	array( 'default', array( 'your-email' => 'not-an-email', 'your-name' => '' ) + $default ),
	array( 'default', $default ),
	array( 'default', array( 'your-message' => 'Buy VIAGRA now' ) + $default ),
	array( 'default', array( '_wpcf7_unit_tag' => 'wpcf7-f%id%-o2' ) + $default ),
	array( 'default', array_merge( array_diff_key( $default, array( 'your-name' => 0 ) ), array( 'your-name[0]' => 'x', 'your-email' => 'bad' ) ) ),
	array( 'default', array( '_wpcf7' => 'none' ) + $default ),
	array( 'default', array( '_wpcf7' => '1' ) + $default ),
	array( 'rich', array( 'name' => 'B', 'em' => 'bob@', 'phone' => '12', 'msg' => str_repeat( 'é', 21 ), 'color' => 'Blue', 'fruits[0]' => '', 'size' => '', 'terms' => '' ) + $rich_ok ),
	array( 'rich', array( 'terms' => '' ) + $rich_ok ),
	array( 'rich', $rich_ok ),
	array( 'rich', array_merge( array_diff_key( $rich_ok, array( '_wpcf7_free_text_opts' => 0, 'opts[0]' => 0 ) ), array( 'em' => 'bad' ) ) ),
	array( 'rich', array_merge( array_diff_key( $rich_ok, array( '_wpcf7_free_text_opts' => 0 ) ), array( '_wpcf7_free_text_opts[0]' => 'z', 'em' => 'bad' ) ) ),
	array( 'subscribers', $default ),
	array( 'number', array( 'n' => '3' ) ),
);
if ( ! isset( $argv[1] ) ) {
	foreach ( array_keys( $cases ) as $n ) {
		passthru( sprintf( 'php %s %d %s', escapeshellarg( __FILE__ ), $n, escapeshellarg( $json( $ids ) ) ), $failed );
		if ( $failed ) {
			exit( 1 );
		}
	}
	update_option( 'disallowed_keys', $disallowed );
	foreach ( $ids as $id ) {
		wp_delete_post( $id, true );
	}
	exit;
}
$ids = json_decode( $argv[2], true );
foreach ( array( $cases[ (int) $argv[1] ] ) as list( $key, $fields ) ) {
	$id = $ids[ $key ];
	$post = array( '_wpcf7' => $id, '_wpcf7_version' => WPCF7_VERSION, '_wpcf7_locale' => 'en_US', '_wpcf7_unit_tag' => "wpcf7-f$id-o1", '_wpcf7_container_post' => '0', '_wpcf7_posted_data_hash' => '' );
	foreach ( $fields as $name => $value ) {
		$post[ $name ] = str_replace( '%id%', $id, $value );
	}
	$flat = $post;
	$post = array();
	foreach ( $flat as $name => $value ) {
		if ( preg_match( '/^(.+)\[(\d+)\]$/', $name, $m ) ) {
			$post[ $m[1] ][ (int) $m[2] ] = $value;
		} else {
			$post[ $name ] = $value;
		}
	}
	$_POST = wp_slash( $post );
	$_SERVER['REMOTE_ADDR'] = '127.0.0.1';
	$_SERVER['HTTP_USER_AGENT'] = $ua;
	$GLOBALS['cf7_golden_mail'] = array();
	wpcf7_control_init();
	$submission = WPCF7_Submission::get_instance();
	$status = $submission ? $submission->get_status() : '';
	$html = do_shortcode( sprintf( '[contact-form-7 id="%d"]', $id ) );
	echo "case\t$key\t", bin2hex( $ua ), "\t", bin2hex( $json( $flat ) ), "\t", $status, "\t",
		count( $GLOBALS['cf7_golden_mail'] ), "\t", bin2hex( $html ), "\n";
}
