<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// PHP's parse_url() and FILTER_VALIDATE_URL for each line of
// sitemaps-urls.list: the URL, whether parse_url() gave an array, its
// scheme, user, pass, host, path and query (\N for none) and whether the
// URL validates, as TSV with the fields escaped as head.php escapes them:
//   php url-golden.php < sitemaps-urls.list > ../tests/golden/url.tsv

while ( false !== ( $url = fgets( STDIN ) ) ) {
	$url = rtrim( $url, "\n" );
	if ( '' === $url || '#' === $url[0] ) {
		continue;
	}
	$parts  = parse_url( $url );
	$fields = array( $url, false === $parts ? '0' : '1' );
	foreach ( array( 'scheme', 'user', 'pass', 'host', 'path', 'query' ) as $key ) {
		$fields[] = is_array( $parts ) && isset( $parts[ $key ] ) ? addcslashes( $parts[ $key ], "\\\t\n\r" ) : '\N';
	}
	$fields[0] = addcslashes( $url, "\\\t\n\r" );
	$fields[]  = filter_var( $url, FILTER_VALIDATE_URL ) ? '1' : '0';
	echo implode( "\t", $fields ), "\n";
}
