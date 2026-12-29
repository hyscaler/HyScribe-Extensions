<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for browser.sh: wp_mail() keeps each message's
// recipients, subject and body in /tmp/cf7cf-mail.jsonl and answers that
// it was sent, as the PHP side has no relay.

add_filter(
	'pre_wp_mail',
	function ( $sent, $atts ) {
		$mail = array(
			'to'      => (array) $atts['to'],
			'subject' => $atts['subject'],
			'body'    => $atts['message'],
		);
		file_put_contents( '/tmp/cf7cf-mail.jsonl', wp_json_encode( $mail ) . "\n", FILE_APPEND );
		return true;
	},
	10,
	2
);
