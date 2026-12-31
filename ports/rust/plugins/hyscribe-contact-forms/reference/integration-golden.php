<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Contact Form 7's Integration page, its services' cards and the setup
// forms of reCAPTCHA and Turnstile with their saves and resets, into
// tests/golden/integration.tsv: admin-golden.php's rows (see there) for
// the cases below, each over a state of the `wpcf7` option. The keys are
// test values, never real ones. The Contact Forms list and the Dashboard
// are recorded too, for the warnings the services add there.

define( 'CF7_GOLDEN_INTEGRATION', true );

// The states of the `wpcf7` option: its entries set over the option as
// the run found it, with `version` as the plugin's so that no upgrade
// runs, as wpcf7_upgrade() would clear reCAPTCHA's keys.
function cf7_golden_states() {
	$recaptcha = array( 'test-recaptcha-site-key' => 'test-recaptcha-secret-key-0123' );
	$turnstile = array( 'test-turnstile-site-key' => 'test-turnstile-secret-key-4567' );
	return array(
		'none' => array(),
		'recaptcha' => array( 'recaptcha' => $recaptcha ),
		'turnstile' => array( 'turnstile' => $turnstile ),
		'all' => array(
			'recaptcha' => $recaptcha,
			'turnstile' => $turnstile,
			'sendinblue' => array( 'api_key' => 'test-brevo-api-key-abcdefgh' ),
			'stripe' => array( 'api_keys' => array( 'publishable' => 'pk_test_example', 'secret' => 'sk_test_example' ) ),
			'constant_contact' => array( 'client_id' => 'test-ctct-client', 'client_secret' => 'test-ctct-secret-0000' ),
		),
		'v2v3' => array( 'recaptcha' => $recaptcha, 'recaptcha_v2_v3_warning' => true ),
		'short' => array( 'turnstile' => array( 'test-short' => 'abcdefg' ), 'recaptcha' => array( 'test-eight' => 'abcdefgh' ) ),
		'long' => array( 'recaptcha' => array( 'test-long-site-key' => str_repeat( 'test', 15 ) ) ),
		'cleared' => array( 'recaptcha' => null, 'turnstile' => null, 'sendinblue' => array( 'api_key' => null ) ),
		'odd' => array( 'recaptcha' => array( 'test-site <&>"key"' => 'test-secret <&>"value"' ), 'turnstile' => 'not an array' ),
	);
}

function cf7_golden_state( $option, $state ) {
	$option = false === $option ? array() : (array) $option;
	$option = array_merge( $option, array( 'version' => WPCF7_VERSION ) );
	return array_merge( $option, cf7_golden_states()[ $state ] );
}

// The cases: name, user, page, query, posted form or null, then the
// fields admin-golden.php reads, the state last.
function cf7_golden_integration_cases() {
	$cases = array();
	$page = static function ( $name, $query, $state, $user = 1, $screen = 'wpcf7-integration' ) use ( &$cases ) {
		$cases[] = array( $name, $user, $screen, $query, null, false, 0, false, false, false, $state );
	};
	$save = static function ( $name, $service, $posted, $state, $user = 1 ) use ( &$cases ) {
		$cases[] = array( $name, $user, 'wpcf7-integration', "service=$service&action=setup", $posted, false, 0, false, false, false, $state );
	};
	foreach ( array_keys( cf7_golden_states() ) as $state ) {
		$page( "integration-$state", '', $state );
	}
	$page( 'integration-editor', '', 'all', 801 );
	$page( 'integration-author', '', 'none', 802 );
	foreach ( array( 'recaptcha', 'turnstile' ) as $service ) {
		foreach ( array( 'none', $service, 'short', 'long', 'odd', 'cleared' ) as $state ) {
			$page( "setup-$service-$state", "service=$service&action=setup", $state );
		}
		$page( "setup-$service-invalid", "service=$service&action=setup&message=invalid", 'none' );
		$page( "$service-success", "service=$service&message=success", $service );
		$page( "$service-card", "service=$service", $service );
		$page( "$service-card-other-message", "service=$service&message=unauthorized", 'none' );
	}
	foreach ( array( 'sendinblue', 'stripe', 'constant_contact', 'akismet' ) as $service ) {
		$page( "card-$service", "service=$service", 'all' );
		$page( "card-$service-none", "service=$service", 'none' );
	}
	$page( 'service-unknown', 'service=nope&action=setup', 'all' );
	$page( 'service-key', 'service=reCAPTCHA', 'all' );
	$page( 'list-all', '', 'all', 1, 'wpcf7' );
	$page( 'list-v2v3', '', 'v2v3', 1, 'wpcf7' );
	$page( 'dashboard-recaptcha', '', 'recaptcha', 1, 'wpcf7-dashboard' );
	$page( 'dashboard-editor-all', '', 'all', 801, 'wpcf7-dashboard' );
	$page( 'new-turnstile', '', 'turnstile', 1, 'wpcf7-new' );

	$recaptcha = array( 'sitekey' => 'test-recaptcha-site-key', 'secret' => 'test-recaptcha-secret-key-0123', 'submit' => 'Save Changes', '_wpnonce' => '%nonce:wpcf7-recaptcha-setup%' );
	$turnstile = array( 'sitekey' => 'test-turnstile-site-key', 'secret' => 'test-turnstile-secret-key-4567', 'submit' => 'Save Changes', '_wpnonce' => '%nonce:wpcf7-turnstile-setup%' );
	$save( 'save-recaptcha', 'recaptcha', $recaptcha, 'none' );
	$save( 'save-recaptcha-spaces', 'recaptcha', array( 'sitekey' => " \u{3000}test-spaced-site-key\t", 'secret' => "\0test-spaced\x01-secret " ) + $recaptcha, 'none' );
	$save( 'save-recaptcha-replace', 'recaptcha', array( 'sitekey' => 'test-recaptcha-site-key-2', 'secret' => 'test-recaptcha-secret-key-2' ) + $recaptcha, 'all' );
	$save( 'save-recaptcha-no-secret', 'recaptcha', array( 'secret' => '' ) + $recaptcha, 'none' );
	$save( 'save-recaptcha-zero', 'recaptcha', array( 'sitekey' => '0' ) + $recaptcha, 'recaptcha' );
	$save( 'save-recaptcha-missing', 'recaptcha', array( '_wpnonce' => '%nonce:wpcf7-recaptcha-setup%' ), 'none' );
	$save( 'save-recaptcha-bad-nonce', 'recaptcha', array( '_wpnonce' => 'bad' ) + $recaptcha, 'none' );
	$save( 'save-recaptcha-other-nonce', 'recaptcha', array( '_wpnonce' => '%nonce:wpcf7-turnstile-setup%' ) + $recaptcha, 'none' );
	$save( 'save-recaptcha-v2v3', 'recaptcha', $recaptcha, 'v2v3' );
	$save( 'save-recaptcha-v2v3-invalid', 'recaptcha', array( 'secret' => '' ) + $recaptcha, 'v2v3' );
	$save( 'reset-recaptcha', 'recaptcha', array( 'reset' => 'Remove Keys' ) + $recaptcha, 'recaptcha' );
	$save( 'reset-recaptcha-all', 'recaptcha', array( 'reset' => 'Remove Keys' ) + $recaptcha, 'all' );
	$save( 'reset-recaptcha-v2v3', 'recaptcha', array( 'reset' => 'Remove Keys' ) + $recaptcha, 'v2v3' );
	$save( 'reset-recaptcha-zero', 'recaptcha', array( 'reset' => '0' ) + $recaptcha, 'recaptcha' );
	$save( 'reset-recaptcha-none', 'recaptcha', array( 'reset' => 'Remove Keys' ) + $recaptcha, 'none' );
	$save( 'save-turnstile', 'turnstile', $turnstile, 'none' );
	$save( 'save-turnstile-replace', 'turnstile', array( 'sitekey' => 'test-turnstile-site-key-2' ) + $turnstile, 'all' );
	$save( 'save-turnstile-no-site-key', 'turnstile', array( 'sitekey' => '' ) + $turnstile, 'none' );
	$save( 'save-turnstile-odd', 'turnstile', array( 'sitekey' => 'test <&>"key"', 'secret' => "test 'secret'" ) + $turnstile, 'odd' );
	$save( 'save-turnstile-bad-nonce', 'turnstile', array( '_wpnonce' => '%nonce:wpcf7-recaptcha-setup%' ) + $turnstile, 'none' );
	$save( 'reset-turnstile', 'turnstile', array( 'reset' => 'Remove Keys' ) + $turnstile, 'turnstile' );
	$save( 'reset-turnstile-zero', 'turnstile', array( 'reset' => '0' ) + $turnstile, 'turnstile' );
	$save( 'reset-turnstile-v2v3', 'turnstile', array( 'reset' => 'Remove Keys' ) + $turnstile, 'v2v3' );
	$save( 'save-editor', 'recaptcha', $recaptcha, 'none', 801 );
	return $cases;
}

require __DIR__ . '/admin-golden.php';
