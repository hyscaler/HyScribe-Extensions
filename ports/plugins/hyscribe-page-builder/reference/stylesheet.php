<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Elementor's Stylesheet over the default breakpoints, given rules under
// media queries in many orders, to check the port sorts the queries as
// PHP's uksort() does: one line per case, `<hashes>\t<text>`, a hash's
// query `max_tablet-min_tablet` style, `all` for none.

$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/';
require '/var/www/html/wp-load.php';

$hashes = array( 'all', 'max_mobile', 'max_tablet', 'min_mobile', 'min_tablet', 'min_desktop', 'max_tablet-min_tablet', 'min_tablet-max_tablet', 'max_mobile-min_mobile' );
$cases  = array();
foreach ( $hashes as $a ) {
	foreach ( $hashes as $b ) {
		foreach ( $hashes as $c ) {
			if ( $a !== $b && $b !== $c && $a !== $c ) {
				$cases[] = array( $a, $b, $c );
			}
		}
	}
}
mt_srand( 42 );
for ( $n = 0; $n < 300; $n++ ) {
	$pick = $hashes;
	shuffle( $pick );
	$cases[] = array_slice( $pick, 0, 4 + $n % 2 );
}
foreach ( $cases as $case ) {
	$sheet = new \Elementor\Stylesheet();
	$sheet->add_device( 'mobile', 767 )->add_device( 'tablet', 1024 );
	foreach ( $case as $n => $hash ) {
		$query = array();
		if ( 'all' !== $hash ) {
			foreach ( explode( '-', $hash ) as $part ) {
				list( $end, $device ) = explode( '_', $part );
				$query[ $end ]        = $device;
			}
		}
		$sheet->add_rules( ".r$n", "top:{$n}px", $query );
	}
	echo implode( ',', $case ), "\t", $sheet, "\n";
}
