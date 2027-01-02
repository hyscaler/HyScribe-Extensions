<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Stores the settings of the state named as the argument (admin-states.php)
// as rows, as the options table holds them, after deleting every getwid_*
// and getwid/* option: the next process then reads them from its start, as
// Getwid reads its disabled blocks in `init`. Run in the PHP container.
require '/var/www/html/wp-load.php';
require __DIR__ . '/admin-states.php';
global $wpdb;
$wpdb->query( "DELETE FROM {$wpdb->options} WHERE option_name LIKE 'getwid\\_%' OR option_name LIKE 'getwid/%'" );
foreach ( hs_admin_states()[ $argv[1] ] as $name => $value ) {
	$wpdb->insert(
		$wpdb->options,
		array(
			'option_name'  => $name,
			'option_value' => $value,
			'autoload'     => 'auto',
		)
	);
}
