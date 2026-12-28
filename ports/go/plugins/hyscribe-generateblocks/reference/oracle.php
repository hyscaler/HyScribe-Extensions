<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: GenerateBlocks active for the run without
// writing `active_plugins`. With the cookie gb_golden_state the options are
// that state's of states.json (`_media_query` is what the filter
// generateblocks_media_query adds), and at the end of the page a
// comment holds what the port is given and what PHP printed: each block of
// the plugin rendered outside another of its blocks, the page's inline CSS,
// the queries the blocks ran and the answers of the host functions the port
// calls for the posts of the site.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'generateblocks/plugin.php';
		return array_values( array_unique( $plugins ) );
	}
);

if ( empty( $_COOKIE['gb_golden_state'] ) ) {
	return;
}

$GLOBALS['gb_golden'] = array(
	'state'   => preg_replace( '/[^a-z0-9_]/', '', $_COOKIE['gb_golden_state'] ),
	'blocks'  => array(),
	'queries' => array(),
);
$gb_states = json_decode( file_get_contents( '/tmp/gb-states.json' ), true );
$gb_state  = $gb_states[ $GLOBALS['gb_golden']['state'] ] ?? array();
foreach ( $gb_state as $gb_option => $gb_value ) {
	if ( '_media_query' === $gb_option ) {
		add_filter( 'generateblocks_media_query', fn( $q ) => array_merge( $q, $gb_value ) );
		continue;
	}
	add_filter( "pre_option_$gb_option", fn() => $gb_value );
}

// The plugin's blocks rendered outside another of its blocks.
add_filter(
	'render_block',
	function ( $content, $block ) {
		if ( ! str_starts_with( $block['blockName'] ?? '', 'generateblocks/' ) ) {
			return $content;
		}
		$depth = 0;
		foreach ( debug_backtrace( DEBUG_BACKTRACE_PROVIDE_OBJECT ) as $frame ) {
			if ( 'render' === ( $frame['function'] ?? '' ) && ( $frame['object'] ?? null ) instanceof WP_Block && str_starts_with( (string) $frame['object']->name, 'generateblocks/' ) ) {
				++$depth;
			}
		}
		if ( 1 === $depth ) {
			$GLOBALS['gb_golden']['blocks'][] = array(
				'post'   => get_the_ID(),
				'head'   => did_action( 'wp_head' ),
				'block'  => $block,
				'output' => $content,
			);
		}
		return $content;
	},
	PHP_INT_MAX,
	2
);

add_filter(
	'generateblocks_query_wp_query_args',
	function ( $args ) {
		$GLOBALS['gb_golden']['args'] = $args;
		return $args;
	},
	PHP_INT_MAX
);
add_filter(
	'generateblocks_query_data',
	function ( $data ) {
		if ( $data['data'] instanceof WP_Query ) {
			$GLOBALS['gb_golden']['queries'][] = array(
				'args'  => $GLOBALS['gb_golden']['args'] ?? null,
				'posts' => wp_list_pluck( $data['data']->posts, 'ID' ),
				'total' => (int) $data['data']->found_posts,
				'max'   => (int) $data['data']->max_num_pages,
			);
		}
		return $data;
	},
	PHP_INT_MAX
);

// What print_inline_css() reads, at its own priority.
add_action(
	'wp_enqueue_scripts',
	function () {
		global $post;
		$GLOBALS['gb_golden']['print'] = array(
			'post'    => get_the_ID(),
			'content' => is_object( $post ) ? $post->post_content : '',
			'head'    => did_action( 'wp_head' ),
		);
	},
	24
);

add_action(
	'wp_footer',
	function () {
		$golden = $GLOBALS['gb_golden'];
		$styles = wp_styles();
		$golden['css']     = isset( $styles->registered['generateblocks'] ) ? implode( "\n", (array) $styles->get_data( 'generateblocks', 'after' ) ) : null;
		$golden['scripts'] = array_values( array_filter( wp_scripts()->queue, fn( $h ) => str_starts_with( $h, 'generateblocks' ) ) );
		$golden['get']     = $_GET;
		$golden['media']   = $GLOBALS['gb_state']['_media_query'] ?? null;
		$golden['uri']     = $_SERVER['REQUEST_URI'];
		$golden['site']    = require '/tmp/gb-site.php';
		echo "\n<!--gb-golden ", base64_encode( wp_json_encode( $golden ) ), " -->\n";
	},
	PHP_INT_MAX
);
