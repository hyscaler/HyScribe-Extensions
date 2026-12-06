<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// parse_str() over hand written and generated queries. Rows: <query>
// <result>, the result written as {key:value,...} with i<n> or s<bytes>
// keys and s<bytes> or {...} values.
require __DIR__ . '/pure.php';

function ser( $value ) {
	if ( ! is_array( $value ) ) {
		return 's' . e( $value );
	}
	$out = [];
	foreach ( $value as $key => $item ) {
		$out[] = ( is_int( $key ) ? 'i' . $key : 's' . e( $key ) ) . ':' . ser( $item );
	}
	return '{' . implode( ',', $out ) . '}';
}
$hand = [ '', '&', 'a', 'a=', '=a', 'a=1&a=2', 'a[]=1&a[]=2', 'a[-5]=1&a[]=2', 'b[9223372036854775807]=1&b[]=2', 'a[b][c=1', 'x[=2', ' y.z=3', 'q[a]b=4', 'r[]]=5', 'a[b[c]=1', ' =1', '  a=1', 'a.b c=1', 'a[ .b]=1', '%20a=1', 'a%00b=1', "a=1\x00b=2", 'a=%00', '0=1', '01=1', '-1=1', '-0=1', '9223372036854775808=1', 'a[1]=1&a[01]=2', 'a=1&a[]=2', 'a[]=1&a=2', 'a[x]=1&a[x][y]=2', str_repeat( 'a[', 64 ) . 'b' . str_repeat( ']', 64 ) . '=1', str_repeat( 'a[', 65 ) . 'b' . str_repeat( ']', 65 ) . '=1', 'z=1&' . str_repeat( 'a[]', 65 ) . '=1', 'a+b=c+d', 'a%2Bb=%2B', 'a=%zz', 'a=%4', 'a=%41%42', '%5B%5D=1', 'a%5B%5D=1', 'a[%5D=1', 'a[]x=1', 'a[][]=1&a[][]=2', 'a[][x]=1', '__Host-a=1', '._Host-a=1', ' ._Secure-a=1', '__Secure-a[b]=1', 'a[__Host-x]=1', 'a[__Host-x][y]=1', 'a[b][__Secure-c]=1', 'b[9223372036854775807]=1&b[][x]=2', 'a[ ]=1&a[ ]=2', "a[\t]=1", 'a[  ]=1', 'a[ x]=1', 'a[ ', 'x' . str_repeat( '[a]', 64 ) . '=1', 'x' . str_repeat( '[a]', 65 ) . '=1', 'x=0&' . 'x' . str_repeat( '[]', 65 ) . '=1', implode( '&', array_map( function ( $i ) {
	return "k$i=1";
}, range( 1, 1002 ) ) ) ];
$alphabet = [ 'a', 'b', '0', '1', '-', '=', '=', '&', '&', '[', '[', ']', ']', '.', ' ', '+', '%20', '%5B', '%5D', '%00', '%zz', '%3D', '%26' ];
mt_srand( 20261206 );
for ( $n = 0; $n < 3000; $n++ ) {
	$query = '';
	$length = mt_rand( 1, 12 );
	for ( $i = 0; $i < $length; $i++ ) {
		$query .= $alphabet[ mt_rand( 0, count( $alphabet ) - 1 ) ];
	}
	$hand[] = $query;
}
foreach ( $hand as $query ) {
	$result = [];
	@parse_str( $query, $result );
	row( e( $query ), ser( $result ) );
}
