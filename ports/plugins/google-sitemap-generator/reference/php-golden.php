<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What PHP answers the functions php.rs ports, one TSV line each:
//   round<TAB>value<TAB>round($value, 1)<TAB>number_format($value, 1)
//   date<TAB>format<TAB>time<TAB>gmdate()
//   mysql<TAB>text<TAB>the plugin's get_timestamp_from_my_sql()
//   strrpos<TAB>haystack<TAB>offset<TAB>strrpos( $haystack, '-', $offset )
// Run: php php-golden.php > ../tests/golden/php.tsv

date_default_timezone_set( 'UTC' );

$values = array( 0, 0.04, 0.05, 0.1, 0.15, 0.25, 0.35, 0.45, 0.55, 0.65, 0.75, 0.85, 0.95, 1, 0.33333, 0.666667, 2.5, 0.049999, 0.0500001, 1 / 3, 2 / 3, 1 / 7, 0.285, 1.005, 0.12345678901234567, 100 * 1 / 4 / 100, 3 * 100 / 8 / 100, 5 * 100 / 12 / 100, 7 / 9, -0.25, -0.35, 12.25, 99.95 );
for ( $n = 1; $n <= 20; $n++ ) {
	for ( $total = $n; $total <= 24; $total += 3 ) {
		$values[] = round( ( $n * 100 / $total ) / 100, 1 ) === 0.0 ? 0.0 : ( $n * 100 / $total ) / 100;
		$values[] = $n / ( $total / 7 );
	}
}
foreach ( $values as $v ) {
	echo implode( "\t", array( 'round', var_export( (float) $v, true ), var_export( round( $v, 1 ), true ), number_format( $v, 1 ) ) ), "\n";
}
$formats = array( 'Y-m-d\TH:i:sP', 'Y-m-d\TH:i:s+00:00', 'F j, Y', 'g:i a', 'F j, Y g:i a', 'd/m/Y', 'D, d M Y H:i:s O', 'l jS \of F Y h:i:s A', 'N w z t L y', 'G h H i s a A', 'e T I Z', 'U', 'c', 'r', 'jS', 'Y n', "\\Y\\m", 'Ymd', 'x-Q-q' );
$times  = array( 0, 1, 86399, 951782400, 1700000000, 1709251200, 1735689599, 1741132800, 2000000000, 4102444800, -1, -86400 * 365, 1234567890 );
foreach ( $formats as $f ) {
	foreach ( $times as $t ) {
		echo implode( "\t", array( 'date', $f, $t, gmdate( $f, $t ) ) ), "\n";
	}
}
// The plugin's get_timestamp_from_my_sql(), copied from sitemap-core.php.
function sm_ts( $mysql_date_time ) {
	$mysql_date_time = trim( (string) $mysql_date_time );
	if ( '' === $mysql_date_time || 0 === strpos( $mysql_date_time, '0000-00-00' ) ) {
		return 0;
	}
	$parts = explode( ' ', $mysql_date_time );
	$date  = explode( '-', $parts[0] );
	if ( count( $date ) < 3 ) {
		return 0;
	}
	foreach ( array( $date[0], $date[1], $date[2] ) as $date_part ) {
		if ( ! is_numeric( $date_part ) ) {
			return 0;
		}
	}
	$year  = (int) $date[0];
	$month = (int) $date[1];
	$day   = (int) $date[2];
	if ( $year <= 0 || $month < 1 || $month > 12 || $day < 1 || $day > 31 ) {
		return 0;
	}
	$time = isset( $parts[1] ) ? explode( ':', $parts[1] ) : array();
	$timestamp = mktime( (int) ( isset( $time[0] ) ? $time[0] : 0 ), (int) ( isset( $time[1] ) ? $time[1] : 0 ), (int) ( isset( $time[2] ) ? $time[2] : 0 ), $month, $day, $year );
	return false === $timestamp ? 0 : $timestamp;
}
$dates = array( '', '0000-00-00 00:00:00', '2023-11-14 22:13:20', '2024-02-29 23:59:59', '2023-02-31 10:00:00', '2023-04-31', '1970-01-01 00:00:00', '1969-12-31 23:59:59', '2023-13-01 00:00:00', '2023-00-10', '0-1-1', '2023-1-5 1:2:3', 'not-a-date', '2023-11-14 x:y:z', '2023-11', ' 2023-11-14 05:06:07 ', '2023-11-14 05', '2038-01-19 03:14:08', '9999-12-31 23:59:59', '2023-+1-05', '2023-11-14T05:06:07' );
foreach ( $dates as $d ) {
	echo implode( "\t", array( 'mysql', addcslashes( $d, "\\\t\n\r" ), sm_ts( $d ) ) ), "\n";
}
$hay = array( 'post-p1-2023-11', 'my-type-p2-2023-11', 'a-b', '-a', 'abc', 'a-b-c-d-e-f', 'category-1', '-' );
foreach ( $hay as $h ) {
	$last = strrpos( $h, '-' );
	foreach ( array( -1, -2, -4, 0, 3 ) as $o ) {
		try {
			$r = strrpos( $h, '-', $o );
		} catch ( ValueError $e ) {
			$r = 'error';
		}
		echo implode( "\t", array( 'strrpos', $h, $o, false === $r ? 'false' : $r ) ), "\n";
	}
}
