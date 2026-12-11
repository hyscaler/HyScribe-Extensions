<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The front end head of each `state<TAB>path` line on stdin as a visitor
// gets it, the site at argv[2] being the Host: its status, core's robots
// tag, its <title> and All in One SEO's printed block, one TSV line each,
// with tabs, newlines and backslashes escaped. The whole head goes to
// argv[1]/<n>.html.

$out  = $argv[1];
$host = $argv[2];
$n    = 0;
while ( false !== ( $line = fgets( STDIN ) ) ) {
	$line = rtrim( $line, "\n" );
	if ( '' === $line || '#' === $line[0] ) {
		continue;
	}
	list( $state, $path ) = explode( "\t", $line );
	$context              = stream_context_create(
		array(
			'http' => array(
				'header'          => "Host: $host\r\n",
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
	$block  = preg_match( '#\n\t\t<!-- All in One SEO 5.*?<!-- All in One SEO -->\n\n#s', $head, $m ) ? $m[0] : '';
	echo implode( "\t", array_map( fn( $f ) => addcslashes( $f, "\\\t\n\r" ), array( $state, $path, $status, $robots, $title, $block ) ) ), "\n";
}
