<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints Twenty_Twenty_One_Custom_Colors::get_relative_luminance_from_hex()
// over every three digit colour, a sweep of six digit ones and odd inputs,
// as tests/golden/luminance.tsv: input<TAB>luminance. Needs the theme's
// class file, from the pinned archive:
//   php reference/luminance-golden.php <twentytwentyone>/classes/class-twenty-twenty-one-custom-colors.php > tests/golden/luminance.tsv
error_reporting( E_ALL & ~E_DEPRECATED );
require $argv[1];
$inputs = array( '', '#', '##fff', 'D1E4DD', 'd1e4dd', '#D1E4DD', '000000', 'ffffff', 'FFF', 'f', 'ff', 'ffff', 'fffff', 'fffffff', 'zzzzzz', 'g0g0g0', '-1', '1-2-3', ' fff', 'fff ', '#0', '12345', '1234567', 'ABCDEFG', 'é', 'éé', '7f7f7f', '808080', '7f8080' );
foreach ( str_split( '0123456789abcdef' ) as $r ) {
	foreach ( str_split( '0123456789abcdef' ) as $g ) {
		foreach ( str_split( '0123456789abcdef' ) as $b ) {
			$inputs[] = $r . $g . $b;
		}
	}
}
for ( $n = 0; $n < 0x1000000; $n += 0x10101 * 3 + 0x7 ) {
	$inputs[] = sprintf( '%06X', $n );
}
foreach ( $inputs as $input ) {
	echo $input, "\t", Twenty_Twenty_One_Custom_Colors::get_relative_luminance_from_hex( $input ), "\n";
}
