<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Runs one golden case of cases.php in the PHP oracle as a page view: the
// case's posts, options and meta written in a transaction rolled back at
// the end, the request's query run, then the head, the loop's content, the
// term description and the footer, as a theme's templates call them, with
// oracle.php recording. Prints one JSON line: what the port is given and
// what the plugin answered. A case `ttd:<id>` views an existing post.
//   php case.php <name>

$toc_name = $argv[1];
if ( strpos( $toc_name, 'ttd:' ) === 0 ) {
	$toc_case_args = [ 'existing' => (int) substr( $toc_name, 4 ) ];
} else {
	$toc_case_argss = ( function () {
		return require __DIR__ . "/cases.php";
	} )();
	if ( ! isset( $toc_case_argss[ $toc_name ] ) ) {
		fwrite( STDERR, "no case $toc_name\n" );
		exit( 2 );
	}
	$toc_case_args = $toc_case_argss[ $toc_name ];
}
$toc_case_args += [ 'agent' => 'Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0', 'options' => [], 'meta' => [],
	'posts' => [], 'view' => 0, 'more_options' => [] ];
$GLOBALS['toc_case']  = $toc_case_args;
$GLOBALS['toc_phase'] = 'setup';
$_SERVER = array_merge( $_SERVER, [ 'REQUEST_METHOD' => 'GET', 'HTTP_HOST' => '127.0.0.1:8081', 'SERVER_NAME' => '127.0.0.1',
	'REMOTE_ADDR' => '203.0.113.9', 'HTTP_USER_AGENT' => $toc_case_args['agent'], 'REQUEST_URI' => '/' ] );

require './wp-load.php';
// The page view runs in a function: WordPress puts the query's variables
// ($post, $posts, $name, $page and others) in the global scope.
function toc_run( $name, $case ) {
	require_once ABSPATH . 'wp-admin/includes/plugin.php';
	global $wpdb, $wp_query;
	$wpdb->query( 'START TRANSACTION' );
	// The case's content is written as an administrator writes it.
	wp_set_current_user( 1 );
	kses_remove_filters();

	$ids = [];
	foreach ( $case['posts'] as $i => $p ) {
		$ids[ $i ] = wp_insert_post( wp_slash( $p + [ 'post_status' => 'publish', 'post_title' => "Case post $i", 'post_author' => 1 ] ) );
	}
	$id = isset( $case['existing'] ) ? $case['existing'] : ( $ids[0] ?? 0 );
	foreach ( $case['meta'] as $key => $value ) {
		update_post_meta( $id, $key, wp_slash( $value ) );
	}
	if ( $case['options'] !== null ) {
		$defaults = new ReflectionMethod( 'ezTOC_Option', 'getDefaults' );
		$defaults->setAccessible( true );
		update_option( 'ez-toc-settings', array_merge( $defaults->invoke( null ), $case['options'] ) );
	} else {
		delete_option( 'ez-toc-settings' );
	}
	foreach ( $case['more_options'] as $option => $value ) {
		update_option( $option, $value );
	}
	if ( ! empty( $case['front'] ) ) {
		update_option( 'show_on_front', 'page' );
		update_option( 'page_on_front', $id );
	}
	if ( isset( $case['term'] ) ) {
		$term = wp_insert_term( 'Case term', $case['term']['taxonomy'], [ 'description' => $case['term']['description'] ] );
		foreach ( $ids as $post ) {
			wp_set_object_terms( $post, $term['term_id'], $case['term']['taxonomy'] );
		}
		$query = $case['term']['taxonomy'] === 'category' ? 'cat=' . $term['term_id'] : 'tag=case-term';
	} elseif ( ! empty( $case['front'] ) ) {
		$query = '';
	} elseif ( isset( $case['query'] ) ) {
		$query = $case['query'];
	} else {
		$query = ( get_post_type( $id ) === 'page' ? 'page_id=' : 'p=' ) . $id . ( isset( $case['page'] ) ? '&page=' . $case['page'] : '' );
	}
	wp_set_current_user( 0 );
	$_SERVER['REQUEST_URI'] = '/' . ( $query === '' ? '' : '?' . $query );
	parse_str( $query, $_GET );
	$_REQUEST = $_GET;

	remove_action( 'template_redirect', 'redirect_canonical' );
	remove_action( 'template_redirect', 'wp_old_slug_redirect' );
	remove_action( 'template_redirect', 'wp_redirect_admin_locations', 1000 );
	wp();
	$GLOBALS['toc_phase'] = 'head';
	do_action( 'template_redirect' );
	ob_start();
	wp_head();
	$GLOBALS['toc_phase'] = 'loop';
	while ( have_posts() ) {
		the_post();
		the_content();
	}
	if ( isset( $case['do'] ) ) {
		// %post<n>% is the ID of the case's post n.
		echo do_shortcode( preg_replace_callback( '/%post(\d+)%/', function ( $m ) use ( $ids ) {
			return $ids[ $m[1] ];
		}, $case['do'] ) );
	}
	if ( is_category() || is_tag() || is_tax() ) {
		echo term_description();
	}
	wp_reset_postdata();
	$GLOBALS['toc_phase'] = 'footer';
	wp_footer();
	ob_end_clean();

	$rec = $GLOBALS['toc_rec'];
	$rec['done'] = toc_rec_assets();
	preg_match( '#<script type="application/ld\+json" class="ez-toc-schema-markup-output">.*?</script>#s', $rec['wp_head'] ?? '', $m );
	$rec['schema'] = $m[0] ?? '';
	unset( $rec['wp_head'] );

	$seen = array_unique( array_merge( [ $id ], $ids, wp_list_pluck( $wp_query->posts, 'ID' ) ) );
	$out  = [];
	foreach ( $seen as $p ) {
		$post = get_post( $p );
		if ( ! $post ) {
			continue;
		}
		$meta = [];
		foreach ( get_post_meta( $p ) as $key => $values ) {
			if ( strpos( $key, '_ez-toc-' ) === 0 ) {
				$meta[ $key ] = maybe_unserialize( $values[0] );
			}
		}
		$out[] = [ 'id' => $post->ID, 'type' => $post->post_type, 'title' => $post->post_title, 'content' => $post->post_content,
			'permalink' => get_permalink( $post ), 'meta' => (object) $meta ];
	}
	$given = [];
	foreach ( [ 'widget_block', 'widget_text', 'widget_custom_html', 'sidebars_widgets' ] as $option ) {
		$given[ $option ] = get_option( $option, null );
	}
	$record = [
		'name'     => $name,
		'settings' => get_option( 'ez-toc-settings', null ),
		'options'  => $given,
		'posts'    => $out,
		'uri'      => $_SERVER['REQUEST_URI'],
		'agent'    => $case['agent'],
		'page'     => (string) get_query_var( 'page' ),
		'theme'    => wp_get_theme()->get( 'Name' ),
		'plugins'  => get_option( 'active_plugins' ),
		'term'     => isset( $term ) ? get_term( $term['term_id'] )->description : '',
	] + $rec;
	$wpdb->query( 'ROLLBACK' );
	$json = wp_json_encode( $record, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_INVALID_UTF8_SUBSTITUTE );
	echo preg_replace( '/toggle-item-(count-)?[0-9a-f]{13}/', 'toggle-item-$1UNIQID', $json ), "\n";
}

toc_run( $toc_name, $toc_case_args );
