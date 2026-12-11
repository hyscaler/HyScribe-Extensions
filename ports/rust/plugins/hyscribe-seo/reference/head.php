<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The front end head of each path on stdin as a visitor gets it: its
// status, core's robots tag (wp_robots(), which Yoast filters), its
// <title> and Yoast's block, one TSV line each, with tabs,
// newlines and backslashes escaped. The whole head goes to argv[1]/<n>.html.

$out = $argv[1];
$n   = 0;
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
	$body   = file_get_contents( 'http://127.0.0.1' . $path, false, $context );
	$status = explode( ' ', $http_response_header[0] )[1];
	$head   = preg_match( '#<head>.*?</head>#s', $body, $m ) ? $m[0] : '';
	file_put_contents( sprintf( '%s/%02d.html', $out, ++$n ), $path . "\n" . $head );
	$robots = preg_match( "#<meta name='robots' [^>]*>#", $head, $m ) ? $m[0] : '';
	$title  = preg_match( '#<title>.*?</title>#s', $head, $m ) ? $m[0] : '';
	$block  = preg_match( '#<!-- This site is optimized with the Yoast SEO plugin.*?<!-- / Yoast SEO plugin\. -->\n#s', $head, $m ) ? $m[0] : '';
	echo implode( "\t", array_map( fn( $f ) => addcslashes( $f, "\\\t\n\r" ), array( $path, $status, $robots, $title, $block ) ) ), "\n";
}
