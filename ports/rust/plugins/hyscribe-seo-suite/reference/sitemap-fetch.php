<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Each path on stdin fetched as a visitor gets it, one TSV line each (tabs,
// newlines and backslashes escaped): the path, the status, the Content-Type,
// X-Robots-Tag and Location headers and the body of a 200. argv[1] is the Host header.

while ( false !== ( $path = fgets( STDIN ) ) ) {
	$path = rtrim( $path, "\n" );
	if ( '' === $path || '#' === $path[0] ) {
		continue;
	}
	$context = stream_context_create( array( 'http' => array( 'header' => "Host: {$argv[1]}\r\n", 'follow_location' => 0, 'ignore_errors' => true ) ) );
	$body    = file_get_contents( 'http://127.0.0.1' . $path, false, $context );
	$status  = explode( ' ', $http_response_header[0] )[1];
	$headers = array();
	foreach ( $http_response_header as $header ) {
		if ( false !== strpos( $header, ':' ) ) {
			list( $name, $value )           = explode( ':', $header, 2 );
			$headers[ strtolower( $name ) ] = trim( $value );
		}
	}
	$fields = array( $path, $status, $headers['content-type'] ?? '', $headers['x-robots-tag'] ?? '', $headers['location'] ?? '', '200' === $status ? $body : '' );
	echo implode( "\t", array_map( fn( $f ) => addcslashes( $f, "\\\t\n\r" ), $fields ) ), "\n";
}
