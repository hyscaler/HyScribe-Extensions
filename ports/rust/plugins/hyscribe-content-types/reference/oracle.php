<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Custom Post Type UI active for the run
// without writing `active_plugins`, and one post type and one taxonomy of
// another plugin, for the checks that a slug is taken.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'custom-post-type-ui/custom-post-type-ui.php';
		return array_values( array_unique( $plugins ) );
	}
);

add_action(
	'init',
	function () {
		register_post_type( 'book', array( 'public' => true ) );
		register_post_type( 'secret', array( 'public' => false ) );
		register_taxonomy( 'shelf', 'book', array( 'public' => true ) );
		register_taxonomy( 'hidden', 'book', array( 'public' => false ) );
	},
	5
);
