<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The front end head of each path on stdin as a visitor gets it, one TSV
// line each (tabs, newlines and backslashes escaped): the path, the status,
// the <title> and Rank Math's block. argv[1] is the Host header.

while ( false !== ( $path = fgets( STDIN ) ) ) {
	$path = rtrim( $path, "\n" );
	if ( '' === $path || '#' === $path[0] ) {
		continue;
	}
	$context = stream_context_create(
		array(
			'http' => array(
				'header'          => "Host: {$argv[1]}\r\n",
				'follow_location' => 0,
				'ignore_errors'   => true,
			),
		)
	);
	$body   = file_get_contents( 'http://127.0.0.1' . $path, false, $context );
	$status = explode( ' ', $http_response_header[0] )[1];
	$head   = preg_match( '#<head>.*?</head>#s', $body, $m ) ? $m[0] : '';
	$title  = preg_match( '#<title>.*?</title>#s', $head, $m ) ? $m[0] : '';
	$block  = preg_match( '#<!-- Search Engine Optimization by Rank Math.*?<!-- /Rank Math WordPress SEO plugin -->\n#s', $head, $m ) ? $m[0] : '';
	echo implode( "\t", array_map( fn( $f ) => addcslashes( $f, "\\\t\n\r" ), array( $path, $status, $title, $block ) ) ), "\n";
}
