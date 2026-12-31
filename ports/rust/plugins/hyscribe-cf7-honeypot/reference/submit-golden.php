<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Submissions to Contact Form 7's feedback route over HTTP, as its front
// end script sends them (multipart, from 127.0.0.1), to forms with a
// honeypot saved for the run and deleted after, each in a settings state
// of states.php: for each case its state, form, fields as JSON, the
// answer as JSON, the number of mails, what the oracle logged (the spam
// flag and log Contact Form 7 ends with, the clock and the day, the
// posted data before the mail) and the three options after it as JSON,
// texts in hex. Each form line has the form-tags as Contact Form 7 scans
// them and the messages it keeps.

require __DIR__ . '/states.php';
require '/var/www/html/wp-load.php';

const MAIL_LOG  = '/tmp/hp-golden/mail.log';
const HOOKS_LOG = '/tmp/hp-golden/hooks.log';
$json  = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$forms = array(
	'plain' => "[text* your-name]\n[honeypot hp]\n[submit \"Send\"]",
	'timed' => "[text* your-name]\n[honeypot hp timecheck_enabled:true timecheck_value:5]\n[submit \"Send\"]",
	'two'   => "[text* your-name]\n[honeypot hp]\n[honeypot website]\n[submit \"Send\"]",
);
$ids = array();
foreach ( $forms as $key => $template ) {
	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => "Golden $key", 'locale' => 'en_US' ) );
	$contact_form->set_properties( array( 'form' => $template ) );
	$ids[ $key ] = $contact_form->save();
	$tags = array_map(
		fn ( $tag ) => array(
			'type' => $tag->type, 'basetype' => $tag->basetype, 'name' => $tag->name, 'options' => $tag->options,
			'raw_values' => $tag->raw_values, 'values' => $tag->values, 'labels' => $tag->labels, 'attr' => $tag->attr, 'content' => $tag->content,
		),
		wpcf7_contact_form( $ids[ $key ] )->scan_form_tags()
	);
	echo "form\t$key\t", $ids[ $key ], "\t", bin2hex( $json( array( 'form' => $template, 'tags' => $tags, 'messages' => wpcf7_contact_form( $ids[ $key ] )->prop( 'messages' ) ) ) ), "\n";
}
$ok     = array( 'your-name' => 'Ann', 'hp' => '' );
$future = '4000000000';
$cases  = array(
	array( 'defaults', 'plain', $ok ),
	array( 'defaults', 'plain', array( 'hp' => 'http://spam.example' ) + $ok ),
	array( 'defaults', 'plain', array( 'hp' => " \t " ) + $ok ),
	array( 'defaults', 'plain', array( 'your-name' => 'Ann' ) ),
	array( 'timed', 'plain', array( 'hp-time-start' => $future, 'hp-time-check' => '7' ) + $ok ),
	array( 'timed', 'plain', array( 'hp-time-start' => '1', 'hp-time-check' => '7' ) + $ok ),
	array( 'timed', 'plain', $ok ),
	array( 'timed', 'plain', array( 'hp-time-start' => $future, 'hp-time-check' => '0' ) + $ok ),
	array( 'timed', 'plain', array( 'hp-time-start' => ' 12abc', 'hp-time-check' => '-3', 'hp' => 'x' ) + $ok ),
	array( 'defaults', 'timed', array( 'hp-time-start' => $future, 'hp-time-check' => '5' ) + $ok ),
	array( 'defaults', 'plain', array( 'hp-time-start' => $future ) + $ok ),
	array( 'silent', 'plain', array( 'hp' => 'x' ) + $ok ),
	array( 'silent', 'plain', $ok ),
	array( 'disabled', 'plain', array( 'hp' => 'x' ) + $ok ),
	array( 'off-text', 'plain', array( 'hp' => 'x' ) + $ok ),
	array( 'stored', 'plain', $ok ),
	array( 'stored', 'plain', array( 'hp' => 'x' ) + $ok ),
	array( 'sparse', 'plain', array( 'hp' => 'x' ) + $ok ),
	array( 'legacy', 'plain', array( 'hp-time-start' => $future ) + $ok ),
	array( 'legacy', 'plain', array( 'hp' => 'x' ) + $ok ),
	array( 'defaults', 'two', array( 'website' => 'x' ) + $ok ),
	array( 'defaults', 'plain', array( 'hp' => 'x', 'your-name' => '' ) ),
);
@mkdir( dirname( MAIL_LOG ), 0777, true );
chmod( dirname( MAIL_LOG ), 0777 );
foreach ( $cases as list( $state, $key, $fields ) ) {
	list( $settings, $legacy ) = $states[ $state ];
	foreach ( array( 'cf7apps_settings' => $settings, 'honeypot4cf7_config' => $legacy ) as $name => $value ) {
		null === $value ? delete_option( $name ) : update_option( $name, $value );
	}
	delete_option( 'cf7apps_honeypot_weekly_counts' );
	$id   = $ids[ $key ];
	$post = array( '_wpcf7' => $id, '_wpcf7_version' => WPCF7_VERSION, '_wpcf7_locale' => 'en_US', '_wpcf7_unit_tag' => "wpcf7-f$id-o1", '_wpcf7_container_post' => '0', '_wpcf7_posted_data_hash' => '' ) + $fields;
	@unlink( MAIL_LOG );
	@unlink( HOOKS_LOG );
	$curl = curl_init( "http://127.0.0.1/?rest_route=/contact-form-7/v1/contact-forms/$id/feedback" );
	curl_setopt_array( $curl, array( CURLOPT_POST => true, CURLOPT_POSTFIELDS => $post, CURLOPT_USERAGENT => 'Mozilla/5.0 (golden)', CURLOPT_RETURNTRANSFER => true ) );
	$answer = json_decode( curl_exec( $curl ), true );
	$mails  = file_exists( MAIL_LOG ) ? count( file( MAIL_LOG ) ) : 0;
	$hooks  = file_exists( HOOKS_LOG ) ? file( HOOKS_LOG, FILE_IGNORE_NEW_LINES ) : array();
	wp_cache_flush();
	$after = array();
	foreach ( array( 'cf7apps_settings', 'honeypot4cf7_config', 'cf7apps_honeypot_weekly_counts' ) as $name ) {
		$after[ $name ] = get_option( $name, null );
	}
	echo "case\t$state\t$key\t", bin2hex( $json( $post ) ), "\t", bin2hex( $json( $answer ) ), "\t$mails\t",
		bin2hex( implode( "\n", $hooks ) ), "\t", bin2hex( $json( $after ) ), "\n";
}
@unlink( MAIL_LOG );
@unlink( HOOKS_LOG );
foreach ( $ids as $id ) {
	wp_delete_post( $id, true );
}
foreach ( array( 'cf7apps_settings', 'honeypot4cf7_config', 'cf7apps_honeypot_weekly_counts' ) as $name ) {
	delete_option( $name );
}
