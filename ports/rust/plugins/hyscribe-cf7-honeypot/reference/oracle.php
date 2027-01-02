<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Contact Form 7 and CF7 Apps active for
// the run without writing `active_plugins`, no outbound request, wp_mail()
// keeping its arguments instead of sending (over HTTP appended to
// /tmp/hp-golden/mail.log), and over HTTP a log of what the submission
// leaves: the spam flag and spam log Contact Form 7 ends with, the clock,
// the posted data `wpcf7_before_send_mail` sees, into
// /tmp/hp-golden/hooks.log.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'contact-form-7/wp-contact-form-7.php';
		$plugins[] = 'contact-form-7-honeypot/honeypot.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter(
	'pre_http_request',
	function () {
		return new WP_Error( 'hp_golden', 'No outbound request in the oracle.' );
	},
	1
);

add_filter(
	'pre_wp_mail',
	function ( $sent, $atts ) {
		if ( is_dir( '/tmp/hp-golden' ) && 'cli' !== PHP_SAPI ) {
			file_put_contents( '/tmp/hp-golden/mail.log', wp_json_encode( $atts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
		}
		return true;
	},
	10,
	2
);

if ( is_dir( '/tmp/hp-golden' ) && 'cli' !== PHP_SAPI ) {
	$hp_log = static function ( ...$entry ) {
		file_put_contents( '/tmp/hp-golden/hooks.log', wp_json_encode( $entry, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
	};
	add_filter(
		'wpcf7_spam',
		function ( $spam, $submission ) use ( $hp_log ) {
			$hp_log( 'spam', $spam, $submission->get_spam_log(), time(), wp_date( 'Y-m-d N' ) );
			return $spam;
		},
		99,
		2
	);
	add_action(
		'wpcf7_before_send_mail',
		function ( $form, &$abort, $submission ) use ( $hp_log ) {
			$hp_log( 'posted', (object) $submission->get_posted_data() );
		},
		10,
		3
	);
}
