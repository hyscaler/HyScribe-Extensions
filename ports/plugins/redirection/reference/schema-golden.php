<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// The statements Latest::create_tables() sends for a utf8mb4 site, as
// get_all_tables() writes them and create_tables() squeezes them. Rows:
// <table> <statement>.
require __DIR__ . '/pure.php';

$GLOBALS['wpdb'] = (object) [
	'prefix' => 'wp_',
	'charset' => 'utf8mb4',
	'collate' => 'utf8mb4_unicode_520_ci',
];
$latest = new Redirection\Database\Schema\Latest();
foreach ( $latest->get_all_tables() as $table => $sql ) {
	row( $table, e( (string) preg_replace( '/[ \t]{2,}/', '', $sql ) ) );
}
