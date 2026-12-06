<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Each path on stdin fetched as a visitor gets it, one TSV line each
// (fields escaped as head.php escapes): the path, the status, the
// Content-Type, X-Robots-Tag, Location, Pragma, Cache-Control and Expires
// headers, the time the Expires header is a month after (0 without one)
// and the body.

while ( false !== ( $path = fgets( STDIN ) ) ) {
	$path = rtrim( $path, "\n" );
	if ( '' === $path || '#' === $path[0] ) {
		continue;
	}
	$context = stream_context_create(
		array(
			'http' => array(
				'header'          => "Host: 127.0.0.1:8081\r\n",
				'follow_location' => 0,
				'ignore_errors'   => true,
			),
		)
	);
	$body    = file_get_contents( 'http://127.0.0.1' . $path, false, $context );
	$status  = explode( ' ', $http_response_header[0] )[1];
	$headers = array();
	foreach ( $http_response_header as $header ) {
		if ( false !== strpos( $header, ':' ) ) {
			list( $name, $value )                 = explode( ':', $header, 2 );
			$headers[ strtolower( $name ) ] = trim( $value );
		}
	}
	$expires = $headers['expires'] ?? '';
	$fields  = array(
		$path,
		$status,
		$headers['content-type'] ?? '',
		$headers['x-robots-tag'] ?? '',
		$headers['location'] ?? '',
		$headers['pragma'] ?? '',
		$headers['cache-control'] ?? '',
		$expires,
		$expires ? strtotime( $expires ) - 2592000 : 0,
		$body,
	);
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
}
