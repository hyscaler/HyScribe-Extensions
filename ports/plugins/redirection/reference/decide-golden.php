<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// The front end's redirect decision, WordPress_Module::init() up to the
// action: the request's match URLs, the rows they find (as the items
// query finds them, case blind as the table's collation is), sorted, and
// the first get_match(). Rows: rows <id> <json of the row>, then
// <options> <rest url> <request> <id action code target>, or - when no
// redirect matches.
require __DIR__ . '/pure.php';

$rows = [];
function item( $id, $url, $type, $code, $data, $extra = [] ) {
	global $rows;
	$row = array_merge( [ 'id' => (string) $id, 'url' => $url, 'match_url' => null, 'match_data' => null, 'regex' => '0', 'position' => '0', 'last_count' => '0', 'last_access' => '1970-01-01 00:00:00', 'group_id' => '1', 'status' => 'enabled', 'action_type' => $type, 'action_code' => (string) $code, 'action_data' => $data, 'match_type' => 'url', 'title' => null ], $extra );
	$source = $row['match_data'] ? json_decode( $row['match_data'], true ) : null;
	$order = is_array( $source ) && isset( $source['source']['flag_query'] ) && $source['source']['flag_query'] === 'exactorder';
	$match = new Red_Url_Match( $url );
	$row['match_url'] = $row['match_url'] ?? ( $row['regex'] === '1' ? 'regex' : ( $order ? $match->get_url_with_params() : $match->get_url() ) );
	$rows[] = $row;
}
item( 1, '/old', 'url', 301, '/new' );
item( 2, '/Old/Case', 'url', 302, '/case', [ 'match_data' => '{"source":{"flag_case":false}}' ] );
item( 3, '/trail/', 'url', 307, '/t', [ 'match_data' => '{"source":{"flag_trailing":false}}' ] );
item( 4, '/q?a=1', 'url', 301, '/q-exact' );
item( 5, '/qi?a=1', 'url', 301, '/qi', [ 'match_data' => '{"source":{"flag_query":"ignore"}}' ] );
item( 6, '/qp?a=1', 'url', 308, '/qp-target?z=9', [ 'match_data' => '{"source":{"flag_query":"pass"}}' ] );
item( 7, '^/blog/(\d+)/(.*)$', 'url', 301, '/post/$2?id=$1&t=$2', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true}}', 'position' => '2' ] );
item( 8, '^/cat/(.*)', 'url', 301, '/$1', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true}}', 'position' => '3' ] );
item( 9, '(?i)^/X/(.*)', 'url', 302, 'https://other.test/$1', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true,"flag_case":false}}', 'position' => '4' ] );
item( 10, '/gone', 'error', 410, '' );
item( 11, '/missing', 'error', 404, null );
item( 12, '/ignore', 'nothing', 0, '' );
item( 13, '/pass', 'pass', 0, '/target?p=1' );
item( 14, '/random', 'random', 302, '' );
item( 15, '/disabled', 'url', 301, '/no', [ 'status' => 'disabled' ] );
item( 16, '(', 'url', 301, '/bad', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true}}', 'position' => '5' ] );
item( 17, '/ref', 'url', 301, '/r', [ 'match_type' => 'bogus' ] );
item( 18, '/act', 'bogus', 301, '/a' );
item( 19, '/empty', 'url', 301, '' );
item( 20, '/zero', 'url', 301, '0' );
item( 30, '/dup', 'url', 301, '/dup-30', [ 'position' => '5' ] );
item( 31, '/dup', 'url', 302, '/dup-31', [ 'position' => '1' ] );
item( 32, '/dup', 'url', 303, '/dup-32', [ 'position' => '1' ] );
item( 33, '^/listy', 'url', 301, '/listy-target', [ 'regex' => '1', 'match_url' => 'regex', 'match_data' => '{"source":[]}', 'position' => '6' ] );
item( 34, '/broken', 'url', 301, '/broken-target', [ 'match_data' => '{"source":' ] );
item( 35, '/eo?b=2&a=1', 'url', 301, '/eo-target', [ 'match_data' => '{"source":{"flag_query":"exactorder"}}' ] );
item( 36, '/hello%20world', 'url', 301, '/hi' );
item( 37, "/caf\xc3\xa9", 'url', 301, '/coffee' );
item( 38, '^/s/(.*)$', 'url', 301, '/space $1?q=$1', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true}}', 'position' => '7' ] );
item( 39, '^/up/(.*)', 'url', 301, '/$1', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true,"flag_query":"pass"}}', 'position' => '8' ] );
item( 40, '/frag?a=1', 'url', 301, '/f#top', [ 'match_data' => '{"source":{"flag_query":"pass"}}' ] );
item( 41, '/num', 'url', 301, '/n', [ 'match_data' => '{"source":{"flag_case":1,"flag_trailing":"yes","flag_query":"nope"}}' ] );
item( 42, '/null', 'url', 301, '/nl', [ 'match_data' => '{"source":null}' ] );
item( 43, '/listy2', 'url', 301, '/l2', [ 'match_data' => '[1,2]' ] );
item( 44, '^/abs/(.*)', 'url', 301, '$1', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true}}', 'position' => '9' ] );
item( 45, '^/proto/(.*)', 'url', 301, '//$1', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true}}', 'position' => '9' ] );
item( 46, '^$', 'url', 301, '/nothing', [ 'regex' => '1', 'match_data' => '{"source":{"flag_regex":true}}', 'position' => '9' ] );
item( 47, '/qe?a=1', 'url', 301, '/qe-target', [ 'match_url' => 'regex', 'match_data' => '{"source":{"flag_query":"exact"}}' ] );
item( 48, '/eo2?a=1&b=2', 'url', 301, '/eo2-target', [ 'match_url' => 'regex', 'match_data' => '{"source":{"flag_query":"exactorder"}}' ] );
foreach ( $rows as $row ) {
	row( 'rows', $row['id'], e( json_encode( $row ) ) );
}

$requests = [ '', '/', '/old', '/OLD', '/old/', '/old?x=1', '/Old/Case', '/old/case', '/trail', '/trail/', '/TRAIL/', '/q?a=1', '/q?a=1&b=2', '/q?A=1', '/q', '/qi', '/qi?a=1', '/qi?a=1&b=2', '/qi?b=2', '/qp?a=1', '/qp?a=1&b=2&z=3', '/qp?a=2', '/blog/12/hello-world', '/blog/12/hello%20world?x=1', '/BLOG/12/x', '/cat//evil.com', '/cat/%2F%2Fevil.com', '/cat/a', "/cat/\\\\evil", '/x/abc', '/X/abc', '/gone', '/missing', '/ignore', '/pass', '/random', '/disabled', '/ref', '/act', '/empty', '/zero', '/dup', '/listy', '/listy/x', '/broken', '/eo?b=2&a=1', '/eo?a=1&b=2', '/eo', '/hello world', '/hello%20world', '/Hello%20World/', "/caf\xc3\xa9", '/caf%C3%A9', '/CAF%C3%89', '/s/a%20b', '/s/x?y', '/up/a?k=v', '/frag?a=1&b=2', '/num', '/NUM/', '/null', '/listy2', '/wp-json/wp/v2/posts', '/wp-json', '/?rest_route=/', '/%2Fold', '/old%3Fx=1', '/old?', '/old#x', '/dup?x', '/blog/1/2/3', '/abs//evil.com', '/abs/x', '/proto/x', "/cat/\x01/evil.com", "/cat/\x7f/evil.com", "/cat/\t/evil.com", '/qe?a=1', '/qe?a=1&b=2', '/eo2?b=2&a=1', '/eo2?a=1&b=2', '/eo2?a=1&b=2&c=3' ];
mt_srand( 20261207 );
$pieces = [ '/old', '/q', '?a=1', '&b=2', '/', '/blog/7/', 'x', '%20', '/cat/', '/X/', '?', '#f', '/dup', 'A' ];
for ( $n = 0; $n < 400; $n++ ) {
	$request = '';
	for ( $i = mt_rand( 1, 4 ); $i > 0; $i-- ) {
		$request .= $pieces[ mt_rand( 0, count( $pieces ) - 1 ) ];
	}
	$requests[] = $request;
}

$variants = [
	'fresh' => false,
	'saved' => [ 'flag_case' => false, 'flag_trailing' => false, 'flag_query' => 'exact', 'flag_regex' => false ],
	'ignore' => [ 'flag_case' => true, 'flag_trailing' => false, 'flag_query' => 'ignore' ],
	'pass' => [ 'flag_case' => false, 'flag_trailing' => true, 'flag_query' => 'pass', 'flag_regex' => true ],
];
foreach ( $variants as $name => $option ) {
	$GLOBALS['red_option'] = $option;
	Red_Options::reset();
	foreach ( [ 'http://example.org/wp-json/', 'http://example.org/index.php?rest_route=/' ] as $rest ) {
		$GLOBALS['red_rest'] = $rest;
		foreach ( $requests as $url ) {
			$result = '-';
			$request = new Red_Url_Request( $url );
			if ( $request->is_valid() && ! $request->is_protected_url() ) {
				$match = new Red_Url_Match( $request->get_decoded_url() );
				$without = $match->get_url();
				$with = $match->get_url_with_params();
				$items = [];
				foreach ( $rows as $row ) {
					if ( $row['status'] === 'enabled' && ( strcasecmp( $row['match_url'], $without ) === 0 || strcasecmp( $row['match_url'], $with ) === 0 || $row['match_url'] === 'regex' ) ) {
						$items[] = new Red_Item( (object) $row );
					}
				}
				usort( $items, [ 'Red_Item', 'sort_urls' ] );
				foreach ( $items as $item ) {
					$action = $item->get_match( $request->get_decoded_url(), $request->get_original_url() );
					if ( $action !== false ) {
						$result = $item->get_id() . ' ' . $action->get_type() . ' ' . $action->get_code() . ' ' . e( $action->get_target() );
						break;
					}
				}
			}
			row( $name, e( $rest ), e( $url ), $result );
		}
	}
}
