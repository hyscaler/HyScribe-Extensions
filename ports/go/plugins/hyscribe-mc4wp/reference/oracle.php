<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Must-use plugin of the PHP oracle for case.php: activates MC4WP 4.15.1,
// sets the case's user and options by filter, sends MC4WP's requests to the
// fake Mailchimp server with its authority's certificate, and records what
// the port's host is asked (the answers of wp_hash, wp_kses, home_url and
// the rest), every request with its answer, and MC4WP's actions. Acts only
// under case.php; each case runs in a transaction rolled back at shutdown.

if ( empty( $GLOBALS['mc_case'] ) ) {
	return;
}

$GLOBALS['mc_rec'] = [ 'calls' => [], 'requests' => [], 'actions' => [], 'kses' => [], 'hashes' => [] ];

function mc_call( $fn, $key, $value ) {
	$GLOBALS['mc_rec']['calls'][ $fn ][ (string) $key ] = $value;
}

// wp_hash() is pluggable: core's, recorded.
function wp_hash( $data, $scheme = 'auth', $algo = 'md5' ) {
	$hash = hash_hmac( $algo, $data, wp_salt( $scheme ) );
	mc_call( 'wp_hash', $data, $hash );
	return $hash;
}

global $wpdb;
$wpdb->query( 'START TRANSACTION' );
$wpdb->query( "DELETE FROM {$wpdb->options} WHERE option_name LIKE '\\_transient\\_%mc4wp%' OR option_name LIKE '\\_transient\\_timeout\\_%mc4wp%'" );

add_filter( 'option_active_plugins', function ( $plugins ) {
	$plugins   = (array) $plugins;
	$plugins[] = 'mailchimp-for-wp/mailchimp-for-wp.php';
	return array_values( array_unique( $plugins ) );
} );

$case = $GLOBALS['mc_case'];
// A page view must not spawn wp-cron.php: its request would reach the site, not the fake server.
define( 'DISABLE_WP_CRON', true );
add_filter( 'determine_current_user', function () use ( $case ) {
	return (int) ( $case['user'] ?? 0 );
}, 99 );
foreach ( [ 'mc4wp' => $case['mc4wp'], 'mc4wp_integrations' => $case['integrations'] ?? [],
	'mc4wp_form_stylesheets' => $case['stylesheets'] ?? [] ] as $name => $value ) {
	add_filter( "pre_option_$name", function () use ( $value ) {
		return $value;
	} );
}

// A signature a case asks for ("@sign:<data>"), made with the site's salt,
// and the POST as MC4WP's listener reads it.
add_action( 'init', function () {
	foreach ( $_POST as $k => $v ) {
		if ( is_string( $v ) && strpos( $v, '@sign:' ) === 0 ) {
			$_POST[ $k ] = wp_hash( substr( $v, 6 ) );
		}
	}
	$GLOBALS['mc_post'] = wp_unslash( $_POST );
}, 1 );

add_filter( 'http_request_args', function ( $args ) {
	$args['sslcertificates'] = '/tmp/mc/ca.pem';
	return $args;
}, 99 );

add_action( 'http_api_debug', function ( $response, $context, $class, $args, $url ) {
	$headers = [];
	foreach ( (array) $args['headers'] as $name => $value ) {
		$headers[ $name ] = strtolower( $name ) === 'authorization' ? 'Basic <redacted>' : $value;
	}
	ksort( $headers );
	$row = [ 'method' => $args['method'], 'url' => $url, 'headers' => $headers, 'body' => (string) ( $args['body'] ?? '' ),
		'timeout' => $args['timeout'] ];
	if ( is_wp_error( $response ) ) {
		$row['error'] = $response->get_error_message();
	} else {
		if ( wp_remote_retrieve_header( $response, 'x-fake-mailchimp' ) !== '1' ) {
			fwrite( STDERR, "an answer not from the fake server: $url\n" );
			exit( 3 );
		}
		$row['status'] = wp_remote_retrieve_response_code( $response );
		$row['answer'] = wp_remote_retrieve_body( $response );
	}
	$GLOBALS['mc_rec']['requests'][] = $row;
}, 10, 5 );

// MC4WP's actions, in order: a hook whose did_action() count rose.
add_action( 'all', function ( $hook ) {
	static $seen = [];
	if ( strpos( $hook, 'mc4wp_' ) !== 0 ) {
		return;
	}
	$count = $GLOBALS['wp_actions'][ $hook ] ?? 0;
	if ( $count > ( $seen[ $hook ] ?? 0 ) ) {
		$GLOBALS['mc_rec']['actions'][] = $hook;
	}
	$seen[ $hook ] = $count;
} );

add_filter( 'home_url', function ( $url, $path ) {
	mc_call( 'home_url', $path, $url );
	return $url;
}, 99, 2 );
add_filter( 'admin_url', function ( $url, $path ) {
	mc_call( 'admin_url', $path, $url );
	return $url;
}, 99, 2 );
add_filter( 'sanitize_email', function ( $out, $in ) {
	mc_call( 'sanitize_email', $in, $out );
	return $out;
}, 99, 2 );
add_filter( 'sanitize_text_field', function ( $out, $in ) {
	mc_call( 'sanitize_text_field', $in, $out );
	return $out;
}, 99, 2 );
add_filter( 'clean_url', function ( $out, $in, $context ) {
	if ( $context === 'display' ) {
		mc_call( 'esc_url', $in, $out );
	}
	return $out;
}, 99, 3 );
add_filter( 'date_i18n', function ( $out, $format, $ts ) {
	mc_call( 'date_i18n', $format . '|' . $ts, $out );
	return $out;
}, 99, 3 );
add_filter( 'pre_kses', function ( $string, $allowed ) {
	if ( empty( $GLOBALS['mc_kses_off'] ) ) {
		$GLOBALS['mc_rec']['kses'][] = [ $string, $allowed ];
	}
	return $string;
}, 1, 2 );
add_filter( 'wp_redirect', function ( $location, $status ) {
	$GLOBALS['mc_rec']['redirect'] = [ $location, $status ];
	return $location;
}, 99, 2 );
