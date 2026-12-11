<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// array_rand() of the array json_decode() builds from an object with the
// given keys, for the seeds 1 to 10 of mt_srand(), into
// tests/golden/array-rand.tsv: the keys, then the key chosen for each seed.
// Run with `count` for the number of cases, or a case's number.

$lists = array(
	array( '1', '2', '3' ),
	array( 'a', 'b' ),
	array( '1', '2', '4' ),
	array( '1', '20', '21' ),
	array( '9', '10' ),
	array( '3', '1', '2' ),
	array( '0', '1' ),
	array( '01', '2' ),
	array( '-1', '2', '3' ),
	array( '2', '5', '7' ),
	array( '1', '5', '12' ),
	array( '1', '2', '3', '4', '5', '8' ),
	array( '1', '2', '3', '4', '5', '16' ),
	array( '7', 'x', '9' ),
	range( 0, 7 ),
	array_merge( range( 0, 7 ), array( '16' ) ),
	array_merge( range( 0, 7 ), array( '17' ) ),
	array_merge( range( 0, 11 ), array( '24' ) ),
	array_merge( range( 0, 11 ), array( '25' ) ),
	array_merge( range( 0, 11 ), array( '26' ) ),
);
for ( $n = 4; $n <= 20; $n++ ) {
	$lists[] = range( 1, $n );
	$lists[] = array_merge( range( 1, $n ), array( (string) ( $n + 3 ) ) );
}
$state = 12345;
$next = function ( $n ) use ( &$state ) {
	$state = ( $state * 1103515245 + 12345 ) & 0x7fffffff;
	return ( $state >> 8 ) % $n;
};
for ( $i = 0; $i < 40; $i++ ) {
	$top = 6 + $next( 40 );
	$want = 2 + $next( 9 );
	$set = array();
	while ( count( $set ) < $want ) {
		$set[ $next( $top ) ] = true;
	}
	$keys = array_keys( $set );
	sort( $keys );
	if ( 0 === $i % 5 ) {
		$keys = array_reverse( $keys );
	}
	if ( 0 === $i % 10 ) {
		array_push( $keys, array_shift( $keys ) );
	}
	$lists[] = $keys;
}

if ( ( $argv[1] ?? 'count' ) === 'count' ) {
	echo count( $lists ), "\n";
	exit;
}
$keys = array_map( 'strval', $lists[ (int) $argv[1] ] );
$object = '{' . implode( ',', array_map( fn( $k ) => '"' . $k . '":0', $keys ) ) . '}';
$array = json_decode( $object, true );
$picks = array();
for ( $seed = 1; $seed <= 10; $seed++ ) {
	mt_srand( $seed );
	$picks[] = array_rand( $array );
}
echo implode( ',', $keys ), "\t", implode( ',', $picks ), "\n";
