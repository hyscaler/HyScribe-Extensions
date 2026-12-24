<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for browser.sh: wp_mail() keeps each message's
// recipients in /tmp/cf7-browser-mail.log and answers that it was sent,
// as the PHP side has no relay.

add_filter(
	'pre_wp_mail',
	function ( $sent, $atts ) {
		file_put_contents( '/tmp/cf7-browser-mail.log', wp_json_encode( array( 'to' => $atts['to'] ) ) . "\n", FILE_APPEND );
		return true;
	},
	10,
	2
);
