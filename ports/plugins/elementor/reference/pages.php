<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Inserts one published page for each `<name>.json` of the folder given,
// built with Elementor as its editor saves a page: the data in
// `_elementor_data`, with the edit mode, template type and version beside
// it. Run before Elementor is active, so no hook of its own sees the
// inserts. Prints `<name>\t<id>` for each.

require '/var/www/html/wp-load.php';

$files = glob( $argv[1] . '/*.json' );
sort( $files );
foreach ( $files as $file ) {
	$name = basename( $file, '.json' );
	$data = trim( file_get_contents( $file ) );
	$id   = wp_insert_post(
		array(
			'post_type'   => 'page',
			'post_status' => 'publish',
			'post_title'  => $name,
			'post_author' => 1,
			'meta_input'  => array(
				'_elementor_edit_mode'     => 'builder',
				'_elementor_template_type' => 'wp-page',
				'_elementor_version'       => '4.4.2',
				'_elementor_data'          => wp_slash( $data ),
			),
		),
		true
	);
	if ( is_wp_error( $id ) ) {
		fwrite( STDERR, $id->get_error_message() . "\n" );
		exit( 1 );
	}
	printf( "%s\t%d\n", $name, $id );
}
