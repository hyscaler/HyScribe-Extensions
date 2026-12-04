<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Each `path` or `path<TAB>header` on stdin fetched as a visitor gets it,
// one TSV line each (fields escaped with addcslashes): the path, the status,
// the Content-Type and X-Robots-Tag headers, the Location header and the
// body. The sitemap's "generated-on" time is masked as %now% and its
// "Request ID" line (time, memory and query counts of the PHP process) is
// removed, as neither can be the same twice. A gzip body is recorded
// decoded after a `[gzip] ` mark, as its bytes are not text.

while ( false !== ( $line = fgets( STDIN ) ) ) {
	$line = rtrim( $line, "\n" );
	if ( '' === $line || '#' === $line[0] ) {
		continue;
	}
	$parts   = explode( "\t", $line, 2 );
	$path    = $parts[0];
	$headers = "Host: 127.0.0.1:" . ( getenv( 'HYSCRIBE_PHP_PORT' ) ?: '8081' ) . "\r\n" . ( isset( $parts[1] ) ? $parts[1] . "\r\n" : '' );
	$context = stream_context_create(
		array(
			'http' => array(
				'header'          => $headers,
				'follow_location' => 0,
				'ignore_errors'   => true,
			),
		)
	);
	$body    = file_get_contents( 'http://127.0.0.1' . $path, false, $context );
	$status  = explode( ' ', $http_response_header[0] )[1];
	$seen    = array();
	foreach ( $http_response_header as $header ) {
		if ( false !== strpos( $header, ':' ) ) {
			list( $name, $value ) = explode( ':', $header, 2 );
			$seen[ strtolower( $name ) ] = trim( $value );
		}
	}
	if ( isset( $seen['content-encoding'] ) && 'gzip' === $seen['content-encoding'] ) {
		$body = '[gzip] ' . gzdecode( $body );
	}
	$body   = preg_replace( "/<!-- generated-on='[^']*' -->/", "<!-- generated-on='%now%' -->", $body );
	$body   = preg_replace( '/<!-- Request ID: [^\n]* -->\n/', '', $body );
	$fields = array( $path, $status, $seen['content-type'] ?? '', $seen['x-robots-tag'] ?? '', $seen['location'] ?? '', $body );
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
}
