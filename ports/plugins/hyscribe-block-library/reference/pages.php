<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Inserts one published page for each file of the folder named as the
// argument (its post content, saved as the administrator, whom no content filter touches) and prints `name<TAB>id` lines. Spectra's
// stylesheet files are off, as on a site whose uploads it cannot write.
require '/var/www/html/wp-load.php';
wp_set_current_user( 1 );
update_option( '_uagb_allow_file_generation', 'disabled' );
$files = glob( $argv[1] . '/*.html' );
sort( $files );
foreach ( $files as $file ) {
	$id = wp_insert_post(
		array(
			'post_title'   => basename( $file, '.html' ),
			'post_name'    => basename( $file, '.html' ),
			'post_content' => file_get_contents( $file ),
			'post_status'  => 'publish',
			'post_type'    => 'page',
		)
	);
	echo basename( $file, '.html' ), "\t", $id, "\n";
}
