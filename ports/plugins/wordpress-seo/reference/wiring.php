<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Each path on stdin fetched as a visitor gets it, one TSV line each
// (fields escaped as head.php escapes): the path, the status, the
// Content-Type, X-Robots-Tag, Location and X-Redirect-By headers, and the
// body, or `-` for an HTML page WordPress rendered.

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
			list( $name, $value )           = explode( ':', $header, 2 );
			$headers[ strtolower( $name ) ] = trim( $value );
		}
	}
	$fields = array(
		$path,
		$status,
		$headers['content-type'] ?? '',
		$headers['x-robots-tag'] ?? '',
		$headers['location'] ?? '',
		$headers['x-redirect-by'] ?? '',
		str_starts_with( $body, '<!DOCTYPE' ) ? '-' : $body,
	);
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
}
