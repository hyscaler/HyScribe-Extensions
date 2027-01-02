<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Must-use plugin of the goldens: while case.php runs a case it records
// what Table of Contents Plus is given and what it answers.

if ( empty( $GLOBALS['toc_case'] ) ) {
	return;
}

$GLOBALS['toc_rec'] = [ 'steps' => [], 'kses' => [] ];

function toc_rec_conditionals() {
	$out = [];
	foreach ( [ 'is_feed', 'is_front_page', 'is_home', 'is_singular', 'is_page', 'is_attachment', 'is_archive', 'is_category', 'is_search' ] as $tag ) {
		$out[ $tag ] = isset( $GLOBALS['wp_query'] ) && (bool) $tag();
	}
	$out['the_id']     = (int) get_the_ID();
	$out['queried_id'] = (int) get_queried_object_id();
	$object            = get_queried_object();
	$out['taxonomy']   = $object instanceof WP_Term ? $object->taxonomy : '';
	return $out;
}

add_filter( 'pre_kses', function ( $content ) {
	$GLOBALS['toc_rec']['kses'][ $content ] = true;
	return $content;
}, 1 );

$toc_tags = [ 'toc', 'no_toc', 'sitemap', 'sitemap_pages', 'sitemap_categories', 'sitemap_posts' ];

add_filter( 'do_shortcode_tag', function ( $output, $tag, $attr ) use ( $toc_tags ) {
	if ( in_array( $tag, $toc_tags, true ) ) {
		$GLOBALS['toc_rec']['steps'][] = [ 'kind' => 'shortcode', 'tag' => $tag,
			'atts' => (object) ( is_array( $attr ) ? $attr : [] ), 'out' => $output, 'conditionals' => toc_rec_conditionals() ];
	}
	return $output;
}, 10, 3 );

add_filter( 'the_content', function ( $content ) {
	$GLOBALS['toc_in'] = $content;
	return $content;
}, 99 );

add_filter( 'the_content', function ( $content ) {
	$GLOBALS['toc_rec']['steps'][] = [ 'kind' => 'content', 'in' => $GLOBALS['toc_in'], 'out' => $content,
		'conditionals' => toc_rec_conditionals() ];
	return $content;
}, 101 );

add_action( 'wp_enqueue_scripts', function () {
	$GLOBALS['toc_rec']['steps'][] = [ 'kind' => 'enqueue', 'conditionals' => toc_rec_conditionals() ];
}, 0 );

// The plugin's script and stylesheet as they are queued at the end.
function toc_rec_assets() {
	$out = [];
	foreach ( [ 'script' => [ wp_scripts(), 'toc-front' ], 'style' => [ wp_styles(), 'toc-screen' ] ] as $kind => list( $deps, $handle ) ) {
		$dep = isset( $deps->registered[ $handle ] ) ? $deps->registered[ $handle ] : null;
		$out[ $kind ] = $dep === null ? null : [
			'src'    => str_replace( plugins_url( '/', WP_PLUGIN_DIR . '/table-of-contents-plus/toc.php' ), '', $dep->src ),
			'deps'   => $dep->deps,
			'ver'    => (string) $dep->ver,
			'footer' => (int) $deps->get_data( $handle, 'group' ) === 1,
			'data'   => (string) $deps->get_data( $handle, 'data' ),
			'after'  => implode( "\n", array_filter( (array) $deps->get_data( $handle, 'after' ) ) ),
			'queued' => in_array( $handle, array_merge( $deps->queue, $deps->done ), true ),
		];
	}
	return $out;
}
