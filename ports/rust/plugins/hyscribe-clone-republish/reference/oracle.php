<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Yoast Duplicate Post active for the run
// without writing `active_plugins`, outside requests refused, and a few
// post types for the cases.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'duplicate-post/duplicate-post.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_filter( 'pre_http_request', fn() => new WP_Error( 'offline', 'No outside requests' ) );

add_action(
	'init',
	function () {
		register_post_type( 'book', array( 'public' => true ) );
		register_post_type(
			'film',
			array(
				'public'       => true,
				'hierarchical' => true,
				'supports'     => array( 'title', 'editor', 'page-attributes' ),
			)
		);
	}
);
