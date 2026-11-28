<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The renderer's URL escaping of each line on stdin: the URL, what
// encode_url_rfc3986() makes of it, what esc_url() answers for that and
// what encode_and_escape() ends with, and whether Yoast calls it external
// to the site and to the site with a /blog path, as TSV with the fields
// escaped as head.php escapes them.

require '/var/www/html/wp-load.php';

$renderer = new WPSEO_Sitemaps_Renderer();
$call     = function ( $name, $arg ) use ( $renderer ) {
	return ( new ReflectionMethod( $renderer, $name ) )->invoke( $renderer, $arg );
};
while ( false !== ( $url = fgets( STDIN ) ) ) {
	$url = rtrim( $url, "\n" );
	if ( '' === $url || '#' === $url[0] ) {
		continue;
	}
	$rfc    = $call( 'encode_url_rfc3986', $url );
	$type   = fn( $home ) => YoastSEO()->helpers->url->get_link_type( wp_parse_url( $url ), wp_parse_url( $home ) );
	$fields = array(
		$url,
		$rfc,
		esc_url( $rfc ),
		$call( 'encode_and_escape', $url ),
		$type( 'http://127.0.0.1:8081' ),
		$type( 'http://127.0.0.1:8081/blog' ),
	);
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
}
