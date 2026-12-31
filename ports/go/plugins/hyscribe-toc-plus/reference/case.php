<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Runs one golden case of cases.php in the PHP oracle as a page view: the
// case's posts, terms and options written in a transaction rolled back at
// the end, the request's query run, then the head, the loop's content, the
// widget and the footer, with oracle.php recording. Prints one JSON line:
// what the port is given and what the plugin answered.
//   php case.php <name>

$toc_name  = $argv[1];
$toc_cases = ( function () {
	return require __DIR__ . '/cases.php';
} )();
if ( ! isset( $toc_cases[ $toc_name ] ) ) {
	fwrite( STDERR, "no case $toc_name\n" );
	exit( 2 );
}
$toc_case        = $toc_cases[ $toc_name ] + [ 'options' => [], 'posts' => [], 'terms' => [], 'view' => 0, 'query' => null,
	'front' => null, 'widget' => null, 'orders' => [], 'sticky' => [], 'uri' => null, 'feed' => false, 'excerpt' => false ];
$GLOBALS['toc_case'] = $toc_case;
$_SERVER = array_merge( $_SERVER, [ 'REQUEST_METHOD' => 'GET', 'HTTP_HOST' => '127.0.0.1:8691', 'SERVER_NAME' => '127.0.0.1',
	'REMOTE_ADDR' => '203.0.113.9', 'HTTP_USER_AGENT' => 'Mozilla/5.0', 'REQUEST_URI' => '/' ] );

require './wp-load.php';

// The page view runs in a function: WordPress puts the query's variables
// ($post, $posts, $page and others) in the global scope.
function toc_run( $name, $case ) {
	global $wpdb, $wp_query;
	$wpdb->query( 'START TRANSACTION' );
	wp_set_current_user( 1 );
	kses_remove_filters();

	$terms = [];
	foreach ( $case['terms'] as $key => $t ) {
		$made = wp_insert_term( $t['name'], 'category', [ 'slug' => $key, 'parent' => isset( $t['parent'] ) ? $terms[ $t['parent'] ] : 0 ] );
		$terms[ $key ] = $made['term_id'];
	}
	$ids = [];
	foreach ( $case['posts'] as $i => $p ) {
		$p += [ 'post_status' => 'publish', 'post_title' => "Case post $i", 'post_author' => 1, 'post_type' => 'post',
			'post_date' => sprintf( '2026-01-%02d 10:00:00', 1 + count( $ids ) ) ];
		if ( isset( $p['parent'] ) ) {
			$p['post_parent'] = $ids[ $p['parent'] ];
		}
		if ( isset( $p['category'] ) ) {
			$p['post_category'] = [ $terms[ $p['category'] ] ];
		}
		unset( $p['parent'], $p['category'] );
		$ids[ $i ] = wp_insert_post( wp_slash( $p ) );
	}
	// %id<n>% in a case's content is the ID of its post n, %term<key>% of its term.
	foreach ( $ids as $i => $id ) {
		$content = get_post( $id )->post_content;
		$with    = preg_replace_callback( '/%(id|term)(\w+)%/', function ( $m ) use ( $ids, $terms ) {
			return $m[1] === 'id' ? $ids[ $m[2] ] : $terms[ $m[2] ];
		}, $content );
		if ( $with !== $content ) {
			$wpdb->update( $wpdb->posts, [ 'post_content' => $with ], [ 'ID' => $id ] );
			clean_post_cache( $id );
		}
	}
	foreach ( $case['sticky'] as $i ) {
		stick_post( $ids[ $i ] );
	}
	if ( $case['options'] === null ) {
		delete_option( 'toc-options' );
	} else {
		update_option( 'toc-options', $case['options'] );
	}
	if ( $case['front'] !== null ) {
		update_option( 'show_on_front', 'page' );
		update_option( 'page_on_front', $ids[ $case['front'] ] );
	}
	// The plugin read its options when it loaded: read the case's.
	$frontend = aioseoTableOfContents()->standalone->frontend;
	$property = new ReflectionProperty( $frontend, 'options' );
	$property->setAccessible( true );
	$property->setValue( $frontend, wp_parse_args( get_option( 'toc-options', $frontend->get_defaults() ), $frontend->get_defaults() ) );

	$id = $ids[ $case['view'] ] ?? 0;
	if ( $case['query'] !== null ) {
		$query = preg_replace_callback( '/%term(\w+)%/', function ( $m ) use ( $terms ) {
			return $terms[ $m[1] ];
		}, $case['query'] );
	} elseif ( $case['front'] !== null && $case['front'] === $case['view'] ) {
		$query = '';
	} else {
		$query = ( get_post_type( $id ) === 'page' ? 'page_id=' : 'p=' ) . $id;
	}
	$options = get_option( 'toc-options', null );
	wp_set_current_user( 0 );
	$_SERVER['REQUEST_URI'] = $case['uri'] !== null ? $case['uri'] : '/' . ( $query === '' ? '' : '?' . $query );
	parse_str( $query, $_GET );
	$_REQUEST = $_GET;

	remove_action( 'template_redirect', 'redirect_canonical' );
	remove_action( 'template_redirect', 'wp_old_slug_redirect' );
	wp();
	$GLOBALS['toc_rec']['kses'] = [];
	ob_start();
	do_action( 'template_redirect' );
	$excerpt = null;
	wp_head();
	$widget = null;
	while ( have_posts() ) {
		the_post();
		the_content();
	}
	wp_reset_postdata();
	if ( $case['widget'] !== null ) {
		$args = [ 'before_widget' => '<aside id="toc-widget-2" class="widget toc_widget">', 'after_widget' => '</aside>',
			'before_title' => '<h2 class="widget-title">', 'after_title' => '</h2>' ];
		ob_start();
		the_widget( 'AIOSEO\\TableOfContents\\Standalone\\Widget', $case['widget'], $args );
		$widget = [ 'args' => $args, 'instance' => (object) $case['widget'], 'out' => ob_get_clean(), 'conditionals' => toc_rec_conditionals() ];
		// the_widget() passes its own wrappers on.
	}
	wp_footer();
	ob_end_clean();

	$posts     = [];
	$protected = [];
	foreach ( $wpdb->get_col( "SELECT ID FROM $wpdb->posts WHERE post_type IN ('post','page','attachment') ORDER BY ID" ) as $p ) {
		$post    = get_post( $p );
		$posts[] = [ 'id' => $post->ID, 'type' => $post->post_type, 'status' => $post->post_status, 'parent' => $post->post_parent,
			'title' => $post->post_title, 'content' => $post->post_content, 'protected' => $post->post_password !== '',
			'permalink' => get_permalink( $post ) ];
	}
	$published = [];
	foreach ( array_merge( [ [ 'page', 'ASC', [ 'menu_order' => 'ASC', 'title' => 'ASC' ] ], [ 'post', 'ASC', 'title' ] ], $case['orders'] ) as list( $type, $order, $orderby ) ) {
		$q = new WP_Query( [ 'post_type' => $type, 'post_status' => 'publish', 'posts_per_page' => -1, 'order' => $order,
			'orderby' => $orderby, 'ignore_sticky_posts' => $type !== 'post' ] );
		$published[] = [ 'type' => $type, 'order' => $order, 'orderby' => $orderby, 'ids' => wp_list_pluck( $q->posts, 'ID' ) ];
	}
	$categories = [];
	foreach ( get_terms( [ 'taxonomy' => 'category', 'hide_empty' => true, 'orderby' => 'name', 'order' => 'ASC', 'number' => 1000 ] ) as $term ) {
		$categories[] = [ 'id' => $term->term_id, 'name' => $term->name, 'parent' => $term->parent, 'link' => get_term_link( $term ) ];
	}
	$rec  = $GLOBALS['toc_rec'];
	$kses = [];
	foreach ( array_keys( $rec['kses'] ) as $input ) {
		$kses[ $input ] = wp_kses_post( $input );
	}
	$record = [
		'name'       => $name,
		'options'    => $options,
		'uri'        => $_SERVER['REQUEST_URI'],
		'home'       => home_url( '/' ),
		'rest'       => strpos( rest_url(), '?' ) === false ? wp_parse_url( rest_url(), PHP_URL_PATH ) : '',
		'for_posts'  => (int) get_option( 'page_for_posts' ),
		'posts'      => $posts,
		'published'  => $published,
		'categories' => $categories,
		'steps'      => $rec['steps'],
		'widget'     => $widget,
		'assets'     => toc_rec_assets(),
		'kses'       => (object) $kses,
	];
	$wpdb->query( 'ROLLBACK' );
	echo wp_json_encode( $record, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_INVALID_UTF8_SUBSTITUTE | JSON_PRESERVE_ZERO_FRACTION ), "\n";
}

toc_run( $toc_name, $toc_case );
