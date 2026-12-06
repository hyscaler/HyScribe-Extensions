<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for the recording: cron off, and the content Elementor
// puts in place of a page's post content (the `elementor/frontend/the_content`
// filter's last answer, which its `the_content` filter returns) written to
// /tmp/hyscribe-elementor/content/<id>.html. On page views it registers the
// sidebar `hs-sidebar` and logs, one JSON line each, to calls.jsonl beside
// them what the stubbed host calls answered: `dynamic_sidebar()`, and each
// `[gallery]` shortcode with its `wp_get_attachment_link` answers before and
// after Elementor's filter.

define( 'DISABLE_WP_CRON', true );
add_filter(
	'elementor/frontend/the_content',
	function ( $content ) {
		file_put_contents( '/tmp/hyscribe-elementor/content/' . get_the_ID() . '.html', $content );
		return $content;
	},
	PHP_INT_MAX
);

if ( 'cli' !== PHP_SAPI ) {
	add_action(
		'widgets_init',
		function () {
			register_sidebar( array( 'id' => 'hs-sidebar', 'name' => 'HyScribe sidebar' ) );
		}
	);
	$GLOBALS['hyscribe_links'] = array();
	$log = function ( $line ) {
		file_put_contents( '/tmp/hyscribe-elementor/content/calls.jsonl', wp_json_encode( $line ) . "\n", FILE_APPEND );
	};
	add_action( 'dynamic_sidebar_before', function () { ob_start(); } );
	add_action(
		'dynamic_sidebar_after',
		function ( $index ) use ( $log ) {
			$output = ob_get_flush();
			$log( array( 'call' => 'dynamic_sidebar', 'index' => $index, 'output' => $output ) );
		}
	);
	add_filter(
		'wp_get_attachment_link',
		function ( $html, $id ) {
			$GLOBALS['hyscribe_links'][] = array( 'id' => $id, 'raw' => $html );
			return $html;
		},
		9,
		2
	);
	add_filter(
		'wp_get_attachment_link',
		function ( $html ) {
			$last = count( $GLOBALS['hyscribe_links'] ) - 1;
			$GLOBALS['hyscribe_links'][ $last ]['filtered'] = $html;
			return $html;
		},
		11
	);
	add_filter(
		'do_shortcode_tag',
		function ( $output, $tag, $attr, $m ) use ( $log ) {
			if ( 'gallery' === $tag ) {
				$log( array( 'call' => 'gallery', 'shortcode' => $m[0], 'output' => $output, 'links' => $GLOBALS['hyscribe_links'] ) );
			}
			$GLOBALS['hyscribe_links'] = array();
			return $output;
		},
		PHP_INT_MAX,
		4
	);
}
