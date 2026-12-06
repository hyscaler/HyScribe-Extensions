<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The ISO 8601 week count of the years 1600 to 2800 (the week of December
// 28, which is always in the year's last week), 2 for 52 and 3 for 53, as
// one line into tests/golden/iso-weeks.tsv. Run with `count`, or 0.

if ( ( $argv[1] ?? 'count' ) === 'count' ) {
	echo "1\n";
	exit;
}
$weeks = '';
for ( $year = 1600; $year <= 2800; $year++ ) {
	$weeks .= 53 === (int) gmdate( 'W', gmmktime( 0, 0, 0, 12, 28, $year ) ) ? '3' : '2';
}
echo $weeks, "\n";
