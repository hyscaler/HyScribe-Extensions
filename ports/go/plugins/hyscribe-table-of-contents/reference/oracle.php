<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Must-use plugin of the goldens: while case.php runs a case it records
// what Easy Table of Contents is given and what it answers. Its filters are
// added before the plugin's, so at a priority both use they run first.

if ( empty( $GLOBALS['toc_case'] ) ) {
	return;
}

$GLOBALS['toc_rec'] = [ 'calls' => [], 'renders' => [], 'conditionals' => [], 'terms' => [] ];

$GLOBALS['toc_shortcode'] = false;

function toc_rec_depth() {
	return count( array_keys( $GLOBALS['wp_current_filter'], 'the_content', true ) );
}

// A page's own the_content: the loop's, not one the plugin runs to read a
// post (those are renders, what the host's post content call answers).
function toc_rec_own() {
	return toc_rec_depth() === 1 && $GLOBALS['toc_phase'] === 'loop' && ! $GLOBALS['toc_shortcode'];
}

function toc_rec_conditionals() {
	$out = [];
	foreach ( [ 'is_feed', 'is_front_page', 'is_home', 'is_singular', 'is_single', 'is_page', 'is_archive', 'is_category',
		'is_tag', 'is_tax', 'is_author', 'is_search', 'is_404', 'is_paged', 'in_the_loop', 'is_admin', 'is_main_query' ] as $tag ) {
		$out[ $tag ] = (bool) $tag();
	}
	$out['the_id']     = (int) get_the_ID();
	$out['queried_id'] = (int) get_queried_object_id();
	return $out;
}

add_filter( 'the_content', function ( $content ) {
	$rec = &$GLOBALS['toc_rec'];
	if ( toc_rec_own() ) {
		$rec['calls'][] = [ 'phase' => $GLOBALS['toc_phase'], 'in10' => $content, 'shortcodes' => [], 'conditionals' => toc_rec_conditionals() ];
	}
	return $content;
}, 10 );

add_filter( 'the_content', function ( $content ) {
	if ( toc_rec_own() ) {
		$GLOBALS['toc_rec']['calls'][ count( $GLOBALS['toc_rec']['calls'] ) - 1 ]['in100'] = $content;
	}
	return $content;
}, 100 );

add_filter( 'the_content', function ( $content ) {
	$rec = &$GLOBALS['toc_rec'];
	if ( toc_rec_own() ) {
		$rec['calls'][ count( $rec['calls'] ) - 1 ]['out'] = $content;
	} else {
		$rec['renders'][] = [ 'id' => (int) get_the_ID(), 'out' => $content ];
	}
	return $content;
}, PHP_INT_MAX );

$toc_tags = [ 'ez-toc', 'toc', 'ez-toc-widget-sticky', 'no-ez-toc', 'no-toc' ];
add_filter( 'pre_do_shortcode_tag', function ( $short, $tag ) use ( $toc_tags ) {
	if ( in_array( $tag, $toc_tags, true ) && toc_rec_depth() === 0 ) {
		$GLOBALS['toc_shortcode'] = toc_rec_conditionals();
	}
	return $short;
}, 10, 2 );

add_filter( 'do_shortcode_tag', function ( $output, $tag, $attr ) use ( $toc_tags ) {
	if ( in_array( $tag, $toc_tags, true ) ) {
		$rec  = &$GLOBALS['toc_rec'];
		$call = [ 'tag' => $tag, 'atts' => (object) ( is_array( $attr ) ? array_map( 'strval', $attr ) : [] ), 'out' => $output ];
		if ( toc_rec_depth() === 0 ) {
			$rec['shortcodes'][]      = $call + [ 'conditionals' => $GLOBALS['toc_shortcode'] ];
			$GLOBALS['toc_shortcode'] = false;
		} else {
			$rec['calls'][ count( $rec['calls'] ) - 1 ]['shortcodes'][] = $call;
		}
	}
	return $output;
}, 10, 3 );

add_filter( 'term_description', function ( $value ) {
	$GLOBALS['toc_rec']['terms'][] = [ 'in' => $value ];
	return $value;
}, 99 );
add_filter( 'term_description', function ( $value ) {
	$GLOBALS['toc_rec']['terms'][ count( $GLOBALS['toc_rec']['terms'] ) - 1 ]['out'] = $value;
	return $value;
}, 100 );

add_action( 'template_redirect', function () {
	$GLOBALS['toc_rec']['conditionals']['head'] = toc_rec_conditionals();
}, 0 );

add_action( 'wp_enqueue_scripts', function () {
	$GLOBALS['toc_rec']['enqueued'] = toc_rec_assets();
}, PHP_INT_MAX );

foreach ( [ 'wp_head', 'wp_footer' ] as $hook ) {
	add_action( $hook, function () {
		ob_start();
	}, 10 );
	add_action( $hook, function () use ( $hook ) {
		$GLOBALS['toc_rec'][ $hook ] = ob_get_clean();
		echo $GLOBALS['toc_rec'][ $hook ];
	}, 11 );
}

// The plugin's scripts and styles: each registered one, its source in the
// plugin's folder, and the queue.
function toc_rec_assets() {
	$base = plugins_url( '/', WP_PLUGIN_DIR . '/easy-table-of-contents/easy-table-of-contents.php' );
	$out  = [];
	foreach ( [ 'scripts' => wp_scripts(), 'styles' => wp_styles() ] as $kind => $deps ) {
		$list = [];
		foreach ( $deps->registered as $handle => $dep ) {
			if ( strpos( $handle, 'eztoc' ) !== 0 && strpos( $handle, 'ez-toc' ) !== 0 ) {
				continue;
			}
			$src = (string) $dep->src;
			if ( strpos( $src, $base ) === 0 ) {
				$src = substr( $src, strlen( $base ) );
			}
			$list[ $handle ] = [
				'src'    => $src,
				'deps'   => $dep->deps,
				'ver'    => (string) $dep->ver,
				'footer' => (int) $deps->get_data( $handle, 'group' ) === 1,
				'data'   => (string) $deps->get_data( $handle, 'data' ),
				'after'  => array_values( array_filter( (array) $deps->get_data( $handle, 'after' ) ) ),
			];
		}
		$out[ $kind ] = [ 'registered' => (object) $list, 'queue' => array_values( array_filter( $deps->queue, function ( $h ) {
			return strpos( $h, 'eztoc' ) === 0 || strpos( $h, 'ez-toc' ) === 0;
		} ) ) ];
	}
	return $out;
}
