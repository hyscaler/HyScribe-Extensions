<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints, for each block slug named as an argument, a line `slug<TAB>json`:
// the defaults of its attributes.php as Spectra 2.20.7 gives them on a new
// site. Run in the PHP container with the plugin active.
require '/var/www/html/wp-load.php';
array_shift( $argv );
foreach ( $argv as $slug ) {
	$defaults = include WP_PLUGIN_DIR . "/ultimate-addons-for-gutenberg/includes/blocks/$slug/attributes.php";
	echo $slug, "\t", wp_json_encode( $defaults, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "\n";
}
