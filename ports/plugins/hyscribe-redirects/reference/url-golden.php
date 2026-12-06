<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Redirection's URL models over hand written and generated URLs. Rows:
// url: <url> <path> <path without trailing slash> <match url> <match url
// with params> <request original> <request decoded> <valid>
// match: <source> <request> <flags> <Red_Url::is_match()>
// target: <target> <request> <flags> <add_to_target()>
// Flags are query mode, then c for case and t for trailing.
require __DIR__ . '/pure.php';

$hand = [ '', '/', '//', '/a', '/a/', '/A/b/', '/a?', '/a?b', '/a?b=', '/a?b=1', '/a?b=1&c=2', '/a/?c=2&b=1', '/a?b[]=1&b[]=2', '/a?b[x]=1', '/a?0', '/a?0=', '/a\\?b=1', '/a\\?b?c', '/a?b\\?c', 'http://example.com/a/b?c=1', 'https://example.com', 'https://x.com/a://b/c', 'http:/x/y', '/hello%20world/', '/caf%C3%A9', '/CAF%C3%89/', '/%E9t%E9', "/a/\n", "/a\n", '/%0A', '/a b+c', '/a?b c=d e', '/a?b.c=1', '/a?b%20c=1', '/a?b+c=1', '/a?[x]=1', '/a?x[=1', '/a?x[y=1', '/a?x]=1', '/a?b=1&b=2', '/a?B=1&b=2', '/a?b=%26', '/a?b=1#frag', '/a#x?b=1', '/a?b=1?c=2', '/a%3Fb=1', '/a?b%3D1', '/a?%5B%5D=1', '/a?b%5B%5D=1', '/a?b[1]=x&b[0]=y', '/a?x=&y', '/a?&&x=1&', '/a/(b)/[c]/@d~e,f;g:h', '/ΣΑΣ/', '/wp-json/wp/v2/posts', '/?rest_route=/wp/v2', '/index.php?rest_route=/', "/a\x00b", '/a?b=1%2B2', '/a?b=1+2', '/a?b=%252B' ];

$alphabet = [ '/', '/', 'a', 'B', 'z', '?', '?', '&', '=', '=', '%20', '%2F', '%3F', '%3D', '%26', '+', '[', ']', '.', ' ', '#', '\\', "\xc3\xa9", '%C3%A9', '%E9', '%5B', '%5D', '0', '1', '%0A', '%25', '~', 'Σ', "\xff" ];
mt_srand( 20261205 );
$generated = [];
for ( $n = 0; $n < 1500; $n++ ) {
	$url = mt_rand( 0, 9 ) === 0 ? 'http://h.test' : '';
	$length = mt_rand( 1, 9 );
	for ( $i = 0; $i < $length; $i++ ) {
		$url .= $alphabet[ mt_rand( 0, count( $alphabet ) - 1 ) ];
	}
	$generated[] = $url;
}
$urls = array_merge( $hand, $generated );

foreach ( $urls as $url ) {
	$path = new Red_Url_Path( $url );
	$match = new Red_Url_Match( $url );
	$request = new Red_Url_Request( $url );
	row( 'url', e( $url ), e( $path->get() ), e( $path->get_without_trailing_slash() ), e( $match->get_url() ), e( $match->get_url_with_params() ), e( $request->get_original_url() ), e( $request->get_decoded_url() ), $request->is_valid() ? 1 : 0 );
}

$modes = [ 'exact', 'ignore', 'pass', 'exactorder' ];
function flags( $mode, $case, $trailing ) {
	return new Red_Source_Flags( [ 'flag_query' => $mode, 'flag_case' => $case, 'flag_trailing' => $trailing ] );
}
function name( $mode, $case, $trailing ) {
	return $mode . ( $case ? 'c' : '' ) . ( $trailing ? 't' : '' );
}
$sources = array_values( array_filter( $urls, function ( $url ) {
	return strpos( $url, 'http' ) !== 0;
} ) );
$deep = '/a?' . 'x' . str_repeat( '[a]', 12 ) . '=1';
$d10 = '/a?x' . str_repeat( '[a]', 10 ) . '=1';
$d11 = '/a?x' . str_repeat( '[a]', 11 ) . '=1';
$pairs = [ [ '/f?a=1#x y', '/f?a=1&b=2' ], [ str_replace( '=1', '=a', $d10 ), str_replace( '=1', '=A', $d10 ) ], [ $d10, $d10 ], [ $d11, $d11 ], [ $d10, $d10 . '&y=2' ], [ $d11, $d11 . '&y=2' ], [ $deep, $deep ], [ $deep, $deep . '&y=2' ], [ '/a?x[b]=1&x[c]=2', '/a?x[b]=1&x[c]=3' ], [ '/a?x[b]=1&x[c]=2', '/a?x[c]=2&x[b]=1' ], [ '/a?x[b][c]=1', '/a?x[b][c]=2' ], [ '/a?x[]=1', '/a?x=1' ], [ '/a?x', '/a?x=' ], [ '/a?X=1', '/a?x=1' ] ];
foreach ( $pairs as $pair ) {
	foreach ( [ 'exact', 'ignore' ] as $mode ) {
		foreach ( [ false, true ] as $case ) {
			$url = new Red_Url( $pair[0] );
			row( 'match', e( $pair[0] ), e( $pair[1] ), name( $mode, $case, false ), $url->is_match( $pair[1], flags( $mode, $case, false ) ) ? 1 : 0 );
		}
	}
	foreach ( [ $pair, array_reverse( $pair ) ] as $both ) {
		row( 'target', e( $both[0] ), e( $both[1] ), 'pass', e( Red_Url_Query::add_to_target( $both[0], $both[1], flags( 'pass', false, false ) ) ) );
	}
}
for ( $n = 0; $n < 6000; $n++ ) {
	$source = $sources[ mt_rand( 0, count( $sources ) - 1 ) ];
	// Requests near their source: the same, or with case, slashes or query changed.
	$request = $source;
	switch ( mt_rand( 0, 5 ) ) {
		case 0:
			$request = strtoupper( $source );
			break;
		case 1:
			$request = rtrim( $source, '/' ) . '/' . ( mt_rand( 0, 1 ) ? '?b=1' : '' );
			break;
		case 2:
			$request = $sources[ mt_rand( 0, count( $sources ) - 1 ) ];
			break;
		case 3:
			$request = $source . ( strpos( $source, '?' ) === false ? '?' : '&' ) . 'x=' . mt_rand( 0, 1 );
			break;
		case 4:
			$parts = explode( '?', $source, 2 );
			$request = $parts[0] . '?' . implode( '&', array_reverse( explode( '&', $parts[1] ?? '' ) ) );
			break;
	}
	$mode = $modes[ mt_rand( 0, 3 ) ];
	$case = mt_rand( 0, 1 ) === 1;
	$trailing = mt_rand( 0, 1 ) === 1;
	$url = new Red_Url( $source );
	row( 'match', e( $source ), e( $request ), name( $mode, $case, $trailing ), $url->is_match( $request, flags( $mode, $case, $trailing ) ) ? 1 : 0 );
	$target = mt_rand( 0, 3 ) === 0 ? 'https://other.test/p?q=1#top' : $sources[ mt_rand( 0, count( $sources ) - 1 ) ];
	row( 'target', e( $target ), e( $request ), name( 'pass', $case, $trailing ), e( Red_Url_Query::add_to_target( $target, $request, flags( 'pass', $case, $trailing ) ) ) );
}
