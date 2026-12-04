<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Disable Comments active for the run
// without writing `active_plugins`, its stored settings taken from the
// DC_STATE environment variable (JSON) when it is set, three more post
// types for the cases and outside requests refused.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'disable-comments/disable-comments.php';
		return array_values( array_unique( $plugins ) );
	}
);

$dc_state = getenv( 'DC_STATE' );
if ( false !== $dc_state && '' !== $dc_state ) {
	add_filter(
		'pre_option_disable_comments_options',
		function () use ( $dc_state ) {
			return json_decode( $dc_state, true );
		}
	);
	// Stored, as after any earlier load: without it the constructor asks who
	// is logged in before WordPress can say.
	add_filter( 'pre_option_disable_comment_version', fn() => '2.9.2' );
}

add_filter( 'pre_http_request', fn() => new WP_Error( 'offline', 'No outside requests' ) );

add_action(
	'init',
	function () {
		register_post_type( 'book', array( 'public' => true ) );
		register_post_type( '10', array( 'public' => true ) );
		register_post_type( 'note', array( 'public' => false ) );
	}
);
