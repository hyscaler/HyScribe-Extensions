<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Sets sm_options to the JSON array in argv[1] (the plugin keeps the keys
// it knows over its defaults), or deletes it for an empty argument.

require '/var/www/html/wp-load.php';

if ( '' === $argv[1] ) {
	delete_option( 'sm_options' );
} else {
	update_option( 'sm_options', json_decode( $argv[1], true ) );
}
