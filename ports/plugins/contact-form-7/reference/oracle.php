<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Contact Form 7 active for the run
// without writing `active_plugins`, and wp_mail() keeping its arguments,
// after its `wp_mail` filter, instead of sending; over HTTP it appends
// them to /tmp/cf7-golden/mail.log, which submit-golden.php reads. It
// also defines wp_hash() as pluggable.php does, logging what it signs
// under `wpcf7_submission` to /tmp/cf7-golden/hash.log the same way.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins = (array) $plugins;
		$plugins[] = 'contact-form-7/wp-contact-form-7.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter(
	'pre_wp_mail',
	function ( $sent, $atts ) {
		$GLOBALS['cf7_golden_mail'][] = $atts;
		if ( is_dir( '/tmp/cf7-golden' ) && 'cli' !== PHP_SAPI ) {
			file_put_contents( '/tmp/cf7-golden/mail.log', wp_json_encode( $atts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
		}
		return true;
	},
	10,
	2
);

function wp_hash( $data, $scheme = 'auth', $algo = 'md5' ) {
	if ( 'wpcf7_submission' === $scheme && is_dir( '/tmp/cf7-golden' ) && 'cli' !== PHP_SAPI ) {
		file_put_contents( '/tmp/cf7-golden/hash.log', wp_json_encode( $data, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) . "\n", FILE_APPEND );
	}
	if ( ! in_array( $algo, hash_hmac_algos(), true ) ) {
		throw new InvalidArgumentException( $algo );
	}
	return hash_hmac( $algo, $data, wp_salt( $scheme ) );
}
