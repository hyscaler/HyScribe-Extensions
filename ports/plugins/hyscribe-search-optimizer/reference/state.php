<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Puts the site in the state named by argv[1] (default puts it back), over
// the default install: the options and the post it changes are the only
// ones golden.sh's states touch.

require '/var/www/html/wp-load.php';

$state = $argv[1];
update_option( 'blogdescription', 'tagline' === $state ? 'A test tagline' : '' );
update_option( 'blogname', 'entities' === $state ? "Tom's Fish & Chips" : 'HyScribe Default Install' );
wp_update_post(
	array(
		'ID'           => 1,
		'post_excerpt' => 'excerpt' === $state ? 'Written by hand.' : '',
	)
);
if ( 'pretty' === $state ) {
	update_option( 'permalink_structure', '/%postname%/' );
	flush_rewrite_rules();
} else {
	update_option( 'permalink_structure', '' );
	delete_option( 'rewrite_rules' );
}
