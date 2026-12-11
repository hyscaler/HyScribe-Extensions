<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The IndexNow requests the plugin sends on `sm_ping` in argv[1]'s state,
// one TSV line each, fields escaped with addcslashes: the state, the
// request's index (the sitemap's first, then the first post's), the
// permalink mode (1 for rewrites), the sitemap name, the post's type and
// dates, the home URL, the URL, the `X-Source-Info` and `Content-Type`
// headers and the body. The request is caught before it is sent.

require '/var/www/html/wp-load.php';

update_option( 'gsg_indexnow-admin_api_key', base64_encode( '0123456789abcdef0123456789abcdef' ) );
$sent = array();
add_filter(
	'pre_http_request',
	function ( $pre, $args, $url ) use ( &$sent ) {
		$sent[] = array( $url, $args['headers'], $args['body'] );
		return array( 'headers' => array(), 'body' => '', 'response' => array( 'code' => 200, 'message' => 'OK' ), 'cookies' => array(), 'http_response' => null );
	},
	10,
	3
);
$posts = get_posts( array( 'post_type' => 'post', 'orderby' => 'ID', 'order' => 'ASC', 'numberposts' => 1 ) );
set_transient( 'sm_ping_post_id', $posts[0]->ID, 120 );
do_action( 'sm_ping' );
$options = get_option( 'sm_options' );
$name    = is_array( $options ) && isset( $options['sm_b_sitemap_name'] ) ? $options['sm_b_sitemap_name'] : 'sitemap';
foreach ( $sent as $i => $request ) {
	$fields = array(
		$argv[1],
		$i,
		$GLOBALS['wp_rewrite']->using_mod_rewrite_permalinks() ? 1 : 0,
		$name,
		$posts[0]->post_type,
		$posts[0]->post_modified_gmt,
		$posts[0]->post_date_gmt,
		get_bloginfo( 'url' ),
		$request[0],
		$request[1]['X-Source-Info'] ?? '',
		$request[1]['Content-Type'] ?? '',
		$request[2],
	);
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
}
