<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Must-use plugin of the PHP oracle for case.php and admin-data.php:
// activates Click to Chat 4.49, gives it the case's options by filter and
// records what the port's host is asked (the answers of esc_url,
// plugins_url, home_url, wp_kses and the rest). Acts only when a case is
// set; each case runs in a transaction rolled back at shutdown.

if ( empty( $GLOBALS['ctc_case'] ) ) {
	return;
}

$GLOBALS['ctc_rec'] = [ 'calls' => [], 'kses' => [], 'actions' => [] ];

function ctc_call( $fn, $key, $value ) {
	$GLOBALS['ctc_rec']['calls'][ $fn ][ (string) $key ] = $value;
}

global $wpdb;
$wpdb->query( 'START TRANSACTION' );
register_shutdown_function( function () {
	$GLOBALS['wpdb']->query( 'ROLLBACK' );
} );

add_filter( 'option_active_plugins', function ( $plugins ) {
	$plugins   = (array) $plugins;
	$plugins[] = 'click-to-chat-for-whatsapp/click-to-chat.php';
	return array_values( array_unique( $plugins ) );
} );

// The case's options; a name given null reads as not stored.
foreach ( (array) ( $GLOBALS['ctc_case']['options'] ?? [] ) as $ctc_option => $ctc_value ) {
	add_filter( "pre_option_$ctc_option", function ( $pre, $name ) {
		$options = $GLOBALS['ctc_case']['options'];
		if ( ! array_key_exists( $name, $options ) ) {
			return $pre;
		}
		return null === $options[ $name ] ? false : $options[ $name ];
	}, 10, 2 );
}

add_filter( 'determine_current_user', function () {
	return (int) ( $GLOBALS['ctc_case']['user'] ?? 0 );
}, 99 );

add_filter( 'home_url', function ( $url, $path ) {
	ctc_call( 'home_url', $path, $url );
	return $url;
}, 99, 2 );
add_filter( 'admin_url', function ( $url, $path ) {
	ctc_call( 'admin_url', $path, $url );
	return $url;
}, 99, 2 );
add_filter( 'plugins_url', function ( $url, $path ) {
	ctc_call( 'plugins_url', $path, $url );
	return $url;
}, 99, 2 );
add_filter( 'rest_url', function ( $url, $path ) {
	ctc_call( 'rest_url', $path, $url );
	return $url;
}, 99, 2 );
add_filter( 'bloginfo', function ( $out, $show ) {
	ctc_call( 'get_bloginfo', $show, $out );
	return $out;
}, 99, 2 );
add_filter( 'clean_url', function ( $out, $in, $context ) {
	if ( 'display' === $context ) {
		ctc_call( 'esc_url', $in, $out );
	} elseif ( 'db' === $context ) {
		// The port makes esc_url_raw() of esc_url(), which this records.
		esc_url( $in );
	}
	return $out;
}, 99, 3 );
add_filter( 'js_escape', function ( $out, $in ) {
	ctc_call( 'esc_js', $in, $out );
	return $out;
}, 99, 2 );
add_filter( 'sanitize_text_field', function ( $filtered, $str ) {
	ctc_call( 'sanitize_text_field', $str, $filtered );
	return $filtered;
}, 99, 2 );

add_filter( 'pre_kses', function ( $string, $allowed ) {
	if ( empty( $GLOBALS['ctc_kses_off'] ) ) {
		$GLOBALS['ctc_rec']['kses'][] = [ $string, is_string( $allowed ) ? $allowed : 'array' ];
	}
	return $string;
}, 1, 2 );

// The plugin's own actions, in order.
add_action( 'all', function ( $hook ) {
	if ( 0 === strpos( $hook, 'ht_ctc_ah_' ) ) {
		$GLOBALS['ctc_rec']['actions'][] = $hook;
	}
} );
