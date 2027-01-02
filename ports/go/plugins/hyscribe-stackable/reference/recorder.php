<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// A must-use plugin for golden.sh: records what Stackable does to one page
// view of the post content into /tmp/stk-rec/<request>.json. Each block's
// content before Stackable's render_block callbacks at 1, 9, 10 and 11 and
// after its named ones; its assets, body classes, head and footer markup.

if ( empty( $_GET['stk_rec'] ) ) {
	return;
}

$GLOBALS['stk_rec'] = array(
	'calls' => array(),
	'in'    => 0,
);

// A stage's value: its text, or the SHA-256 of a long one, with the
// random ids Stackable gives duplicate blocks masked as %id%.
function stk_rec_value( $s ) {
	$s = str_replace( $GLOBALS['stk_rec']['masks'] ?? array(), '%id%', $s );
	return strlen( $s ) < 300 ? 't:' . $s : 'h:' . hash( 'sha256', $s );
}

add_filter( 'the_content', function ( $c ) { $GLOBALS['stk_rec']['in']++; return $c; }, 8 );
add_filter( 'the_content', function ( $c ) { $GLOBALS['stk_rec']['in']--; return $c; }, 10 );

foreach ( array( 1, 9, 10, 11, PHP_INT_MAX ) as $priority ) {
	add_filter(
		'render_block',
		function ( $content, $block ) use ( $priority ) {
			if ( $GLOBALS['stk_rec']['in'] > 0 ) {
				$GLOBALS['stk_rec']['stage'][ PHP_INT_MAX === $priority ? 'end' : $priority ] = (string) $content;
			}
			return $content;
		},
		$priority,
		2
	);
}

// The content after the render_block_{name} filters closes the call: a
// filter at PHP_INT_MAX on each block name, added when the name is first seen.
add_filter(
	'render_block_data',
	function ( $parsed ) {
		$name = $parsed['blockName'] ?? '';
		if ( $name && ! has_filter( 'render_block_' . $name, 'stk_rec_close' ) ) {
			add_filter( 'render_block_' . $name, 'stk_rec_close', PHP_INT_MAX, 2 );
		}
		return $parsed;
	}
);

function stk_rec_close( $content, $block ) {
	if ( $GLOBALS['stk_rec']['in'] <= 0 || empty( $GLOBALS['stk_rec']['stage'] ) ) {
		return $content;
	}
	$stage                    = $GLOBALS['stk_rec']['stage'];
	$GLOBALS['stk_rec']['stage'] = array();
	if ( $stage[10] !== $stage[9] && preg_match( '/data-block-id="([a-z0-9]{7})"/', $stage[10], $m ) ) {
		$GLOBALS['stk_rec']['masks'][] = $m[1];
	}
	$dynamic = WP_Block_Type_Registry::get_instance()->get_registered( $block['blockName'] ?? '' );
	$dynamic = $dynamic && $dynamic->is_dynamic();
	$call    = array(
		'name'  => $block['blockName'],
		'in'    => $dynamic ? 't:' . $stage[1] : stk_rec_value( $stage[1] ),
		'final' => stk_rec_value( $content ),
	);
	$prev = $stage[1];
	foreach ( array( 9, 10, 11, 'end' ) as $key ) {
		$call[ (string) $key ] = $stage[ $key ] === $prev ? '=' : stk_rec_value( $stage[ $key ] );
		$prev                  = $stage[ $key ];
	}
	if ( $content === $prev ) {
		$call['final'] = '=';
	}
	$GLOBALS['stk_rec']['calls'][] = $call;
	return $content;
}

// The excerpts the Posts block asks for, and what the_excerpt makes of them.
add_filter( 'the_excerpt', function ( $t ) { $GLOBALS['stk_rec']['excerpt_in'] = $t; return $t; }, PHP_INT_MIN );
add_filter(
	'the_excerpt',
	function ( $t ) {
		$GLOBALS['stk_rec']['excerpts'][ $GLOBALS['stk_rec']['excerpt_in'] ] = $t;
		return $t;
	},
	PHP_INT_MAX
);

// What the Posts block reads of each post it lists.
add_filter(
	'stackable/posts/post_query',
	function ( $query, $context ) {
		$posts = array();
		foreach ( wp_get_recent_posts( $query ) as $post ) {
			$id      = $post['ID'];
			$tz      = new DateTimeZone( wp_timezone_string() );
			$date    = new DateTime( $post['post_date'], $tz );
			$format  = get_option( 'date_format' ) ? get_option( 'date_format' ) : 'F j, Y';
			$tax     = $context['taxonomyTypeToDisplay'] ?? 'category';
			$posts[] = array(
				'id'        => $id,
				'title'     => $post['post_title'],
				'content'   => $post['post_content'],
				'excerpt'   => get_post_field( 'post_excerpt', $id, 'display' ),
				'author'    => get_the_author_meta( 'display_name', $post['post_author'] ),
				'comments'  => (int) get_comments_number( $id ),
				'datetime'  => wp_date( 'c', $date->getTimestamp() ),
				'date'      => wp_date( $format, $date->getTimestamp() ),
				'link'      => get_permalink( $id ),
				'terms'     => Stackable_Posts_Block::get_taxonomy_term_list_by_id( $id, $tax ),
				'thumbnail' => (string) get_the_post_thumbnail( $id, $context['imageSize'] ),
			);
		}
		$GLOBALS['stk_rec']['posts'][] = array( 'query' => $query, 'posts' => $posts );
		return $query;
	},
	PHP_INT_MAX,
	2
);

add_filter(
	'body_class',
	function ( $classes ) {
		$GLOBALS['stk_rec']['body'] = array_values( array_filter( $classes, function ( $c ) { return 0 === strpos( $c, 'stk' ); } ) );
		return $classes;
	},
	PHP_INT_MAX
);

add_action(
	'template_redirect',
	function () {
		ob_start(
			function ( $html ) {
				$rec = $GLOBALS['stk_rec'];
				$out = array(
					'calls'    => $rec['calls'],
					'body'     => $rec['body'] ?? array(),
					'excerpts' => $rec['excerpts'] ?? array(),
					'posts'    => $rec['posts'] ?? array(),
					'styles'   => array(),
					'scripts'  => array(),
				);
				$mine = function ( $h ) {
					return preg_match( '/^(ugb-|stk-|stackable)/', $h );
				};
				foreach ( wp_styles()->done as $h ) {
					if ( $mine( $h ) ) {
						$out['styles'][] = array( $h, implode( "\n", (array) wp_styles()->get_data( $h, 'after' ) ) );
					}
				}
				foreach ( wp_scripts()->done as $h ) {
					if ( $mine( $h ) ) {
						$out['scripts'][] = array( $h, (string) wp_scripts()->get_data( $h, 'data' ) );
					}
				}
				preg_match_all( '#<style class="stk-block-styles">.*?</style>#s', $html, $m );
				$out['head'] = implode( '', $m[0] );
				preg_match_all( '#<script type="application/ld\+json">.*?</script>|<script>requestAnimationFrame.*?</script>|<script>stackable = .*?</script>#s', $html, $m );
				$out['footer'] = implode( '', $m[0] );
				preg_match_all( "#<link rel='stylesheet' id='stackable-google-fonts-css' href='[^']*'#", $html, $m );
				$out['fonts'] = implode( '', $m[0] );
				$out['options'] = array();
				foreach ( array( 'stackable_optimize_inline_css', 'stackable_global_colors', 'stackable_global_typography', 'stackable_global_force_typography', 'stackable_global_typography_apply_to', 'stackable_is_apply_body_to_html', 'stackable_global_spacing_and_borders', 'stackable_global_buttons_and_icons', 'stackable_global_custom_preset_controls', 'stackable_global_block_styles', 'stackable_disable_block_style_inheritance', 'stackable_block_default_width', 'stackable_block_wide_width', 'stackable_dynamic_breakpoints', 'stackable_google_maps_api_key', 'stackable_global_colors_native_compatibility', 'gmt_offset', 'date_format' ) as $name ) {
					$value = get_option( $name, null );
					if ( null !== $value ) {
						$out['options'][ $name ] = $value;
					}
				}
				$out['options'] = (object) $out['options'];
				$out['theme']   = get_stylesheet();
				$out['post'] = array(
					'title' => get_the_title(),
					'date'  => get_the_date( 'c' ),
				);
				@mkdir( '/tmp/stk-rec' );
				file_put_contents( '/tmp/stk-rec/' . preg_replace( '/[^a-z0-9-]/', '', $_GET['stk_rec'] ) . '.json', wp_json_encode( $out, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRETTY_PRINT ) );
				return $html;
			}
		);
	},
	0
);
