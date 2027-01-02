<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The settings states the goldens run in, by name: what `cf7apps_settings`
// and `honeypot4cf7_config` hold (null for no option). Run with a state's
// name, it writes that state; run with `list`, it prints the names; run
// with `json <name>`, it prints the state as JSON. The defaults are
// cf7apps_get_default_settings() with a fixed install date.

$defaults = array(
	'is_enabled'                     => 1,
	'store_value'                    => 0,
	'global_placeholder'             => '',
	'accessibility_msg'              => '',
	'inline_css'                     => 0,
	'enable_time_check'              => 0,
	'time_check'                     => 4,
	'standard_auto_complete'         => 0,
	'accessibility_label'            => 0,
	'silent_spam_response'           => 0,
	'honeypot_count'                 => 0,
	'honeypot_install_date'          => 1767225600,
	'honeypot_cf7_req_msg_dismissed' => 0,
	'honeypot4cf7_version'           => '3.10.0',
	'enable_dynamic_honeypot'        => 0,
);
$app = static fn ( $changes ) => array( array( 'honeypot' => array_merge( $defaults, $changes ) ), null );
$states = array(
	'defaults'   => $app( array() ),
	'disabled'   => $app( array( 'is_enabled' => 0 ) ),
	'off-text'   => $app( array( 'is_enabled' => 'off' ) ),
	'texts'      => $app( array( 'global_placeholder' => 'Leave this', 'accessibility_msg' => 'Not for <b>people</b> & "bots"', 'standard_auto_complete' => '1', 'accessibility_label' => 1 ) ),
	'timed'      => $app( array( 'inline_css' => 1, 'enable_time_check' => 1, 'time_check' => 7, 'honeypot_count' => 41 ) ),
	'stored'     => $app( array( 'store_value' => 1 ) ),
	'silent'     => $app( array( 'silent_spam_response' => 1, 'honeypot_count' => '3' ) ),
	'sparse'     => array( array( 'honeypot' => array( 'is_enabled' => true, 'time_check' => '5' ) ), null ),
	'legacy'     => array(
		null,
		array(
			'store_honeypot'        => 0,
			'placeholder'           => 'Old',
			'accessibility_message' => '',
			'w3c_valid_autocomplete' => array( 'false' ),
			'move_inline_css'       => array( 'false' ),
			'nomessage'             => array( 'true' ),
			'timecheck_enabled'     => array( 'true' ),
			'timecheck_value'       => 3,
			'honeypot_count'        => 2,
			'honeypot_install_date' => 1767225600,
		),
	),
);

if ( 'cli' === PHP_SAPI && isset( $argv[1] ) && __FILE__ === realpath( $argv[0] ) ) {
	if ( 'list' === $argv[1] ) {
		echo implode( "\n", array_keys( $states ) ), "\n";
		exit;
	}
	if ( 'json' === $argv[1] ) {
		echo wp_json_encode_states( $states[ $argv[2] ] );
		exit;
	}
	require '/var/www/html/wp-load.php';
	list( $settings, $legacy ) = $states[ $argv[1] ];
	foreach ( array( 'cf7apps_settings' => $settings, 'honeypot4cf7_config' => $legacy ) as $name => $value ) {
		null === $value ? delete_option( $name ) : update_option( $name, $value );
	}
	delete_option( 'cf7apps_honeypot_weekly_counts' );
}

function wp_json_encode_states( $state ) {
	return json_encode( $state, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}
