<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh. X-ASC-Variant names a state of
// variants/*.php: theme mods added to the stored ones, options, post meta
// and filters, all answered by filters so that nothing is written. After a
// page Ascent printed, it appends what the port asks of WordPress on it as
// a comment, <!--ascent-facts {json}-->: the answer of every call of
// calls/*.list, once for the page and once for each post of the main query,
// what core printed in the order Ascent asked for it (traces), and what the
// theme handed WordPress (its CSS, styles, scripts, classes, its head).

$asc_variants = array();
foreach ( glob( __DIR__ . '/ascent/variants-*.php' ) as $asc_file ) {
	$asc_variants = array_merge( $asc_variants, require $asc_file );
}
$asc_name    = $_SERVER['HTTP_X_ASC_VARIANT'] ?? 'default';
$asc_variant = $asc_variants[ $asc_name ] ?? array();

add_filter(
	'option_theme_mods_ascent',
	fn( $mods ) => array_merge( is_array( $mods ) ? $mods : array(), $GLOBALS['asc_variant']['mods'] ?? array() ),
	1
);
add_filter(
	'default_option_theme_mods_ascent',
	fn( $mods ) => empty( $GLOBALS['asc_variant']['mods'] ) ? $mods : $GLOBALS['asc_variant']['mods'],
	1
);
foreach ( $asc_variant['options'] ?? array() as $asc_option => $asc_value ) {
	add_filter( "pre_option_$asc_option", fn() => $asc_value, 20 );
}
foreach ( $asc_variant['filters'] ?? array() as $asc_hook => $asc_value ) {
	add_filter( $asc_hook, fn() => $asc_value, 20 );
}
foreach ( $asc_variant['meta'] ?? array() as $asc_key => $asc_value ) {
	add_filter(
		'default_post_metadata',
		fn( $value, $id, $key, $single ) => $key === $asc_key ? ( $single ? $asc_value : array( $asc_value ) ) : $value,
		20,
		4
	);
}

// What would write: core's fresh site flag. No request leaves the oracle.
add_filter( 'pre_option_fresh_site', fn() => '0' );
add_filter( 'pre_http_request', fn() => new WP_Error( 'asc_offline', 'offline' ), 1 );

// The template file WordPress picked, by its path in the theme.
add_filter(
	'template_include',
	function ( $template ) {
		$GLOBALS['asc_template'] = str_replace( get_template_directory() . '/', '', $template );
		// The post calls before the loop: $post is the query's first post and
		// $authordata is not set yet.
		if ( isset( $GLOBALS['post'] ) && 'ascent' === get_template() ) {
			$GLOBALS['asc_pre'] = asc_facts( 'post' );
		}
		return $template;
	},
	1000
);

// The body classes before Ascent's filter.
add_filter(
	'body_class',
	function ( $classes ) {
		$GLOBALS['asc_core_body'] = $classes;
		return $classes;
	},
	-1000
);

// The head, the body opening and the footer as the page sends them: between
// markers, read from the final page by the outermost buffer, after WordPress
// has moved late styles into the head.
foreach ( array( 'wp_head', 'wp_footer', 'wp_body_open' ) as $asc_hook ) {
	add_action( $asc_hook, fn() => print( "<!--asc:$asc_hook-->" ), PHP_INT_MIN );
	add_action( $asc_hook, fn() => print( "<!--/asc:$asc_hook-->" ), PHP_INT_MAX );
}
ob_start(
	function ( $html ) {
		if ( ! isset( $GLOBALS['asc_facts'] ) ) {
			return $html;
		}
		$printed = array();
		foreach ( array( 'wp_head', 'wp_footer', 'wp_body_open' ) as $hook ) {
			if ( preg_match( "#<!--asc:$hook-->(.*?)<!--/asc:$hook-->#s", $html, $m ) ) {
				$printed[ $hook ] = asc_elide( $m[1] );
			}
		}
		// The late styles WordPress moves up go right before </head>, after
		// what Ascent's header.php prints after wp_head(): its body font style.
		if ( preg_match( '#<!--/asc:wp_head-->\n    (?:\s*<style>\n.*?</style>\n      )?(.*?)</head>#s', $html, $m ) ) {
			$printed['late_styles'] = asc_elide( $m[1] );
		}
		// wp_list_comments(), between comments.php's own markup around it.
		preg_match_all( '#<ol class="comment-list media-list">\n\t(.*?)\t</ol><!-- \.comment-list -->#s', $html, $m );
		$GLOBALS['asc_facts']['traces']->wp_list_comments = $m[1];
		$facts            = $GLOBALS['asc_facts'];
		$facts['printed'] = (object) $printed;
		$html             = preg_replace( '#<!--/?asc:(?:wp_head|wp_footer|wp_body_open)-->#', '', $html );
		return $html . '<!--ascent-facts ' . wp_json_encode( $facts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PARTIAL_OUTPUT_ON_ERROR ) . '-->';
	}
);

// Traces: what core functions answered, in the order the theme called them,
// for those whose answer depends on what printed before.
function asc_trace( $name, $value ) {
	if ( empty( $GLOBALS['asc_quiet'] ) ) {
		$GLOBALS['asc_traces'][ $name ][] = $value;
	}
	return $value;
}
add_filter( 'post_thumbnail_html', fn( $html ) => asc_trace( 'get_the_post_thumbnail', $html ), PHP_INT_MAX );
add_filter( 'wp_nav_menu', fn( $html ) => asc_trace( 'wp_nav_menu', $html ), PHP_INT_MAX );
// wp_nav_menu()'s fallback, which the port calls itself.
add_filter( 'wp_page_menu', fn( $html ) => asc_trace( 'wp_nav_menu', $html ), PHP_INT_MAX );
// the_content(), but not the excerpt WordPress makes of the content.
add_filter( 'get_the_excerpt', fn( $e ) => ( $GLOBALS['asc_excerpt'] = true ) ? $e : $e, PHP_INT_MIN );
add_filter( 'get_the_excerpt', fn( $e ) => ( $GLOBALS['asc_excerpt'] = false ) ? $e : $e, PHP_INT_MAX );
add_filter( 'the_content', fn( $html ) => empty( $GLOBALS['asc_excerpt'] ) ? asc_trace( 'the_content', $html ) : $html, PHP_INT_MAX );
// What each sidebar with widgets printed.
add_action( 'dynamic_sidebar_before', fn( $index, $has ) => $has && ob_start(), PHP_INT_MAX, 2 );
add_action(
	'dynamic_sidebar_after',
	function ( $index, $has ) {
		if ( $has ) {
			asc_trace( 'dynamic_sidebar', ob_get_contents() );
			ob_end_flush();
		}
	},
	PHP_INT_MIN,
	2
);
add_filter( 'wp_get_attachment_image', fn( $html ) => asc_trace( 'wp_get_attachment_image', $html ), PHP_INT_MAX );
add_filter( 'get_custom_logo', fn( $html ) => asc_trace( 'get_custom_logo', $html ), PHP_INT_MAX );
add_filter( 'wp_link_pages', fn( $html ) => asc_trace( 'wp_link_pages', $html ), PHP_INT_MAX );
add_action( 'comment_form_before', fn() => ob_start(), PHP_INT_MAX );
add_action(
	'comment_form_after',
	function () {
		asc_trace( 'comment_form', ob_get_contents() );
		ob_end_flush();
	},
	PHP_INT_MIN
);

// One call of calls/*.list: what PHP answers.
function asc_fact( $kind, $name, $args ) {
	switch ( $kind ) {
		case 'is':
			return (bool) call_user_func_array( $name, $args );
		case 'get':
		case 'context':
			return call_user_func_array( $name, $args );
		case 'print':
			ob_start();
			$r = call_user_func_array( $name, $args );
			$o = ob_get_clean();
			return '' === $o && is_string( $r ) ? $r : $o;
		case 'option':
			return get_option( $name, null );
		case 'can':
			return current_user_can( $name );
		case 'queued':
			return wp_script_is( $name, 'enqueued' );
	}
	return null;
}

// The calls of a scope, answered while no trace is kept.
function asc_facts( $scope ) {
	$GLOBALS['asc_quiet'] = true;
	$out                  = asc_scope_facts( $scope );
	$GLOBALS['asc_quiet'] = false;
	return $out;
}

function asc_scope_facts( $scope ) {
	$out     = array();
	$lines   = array();
	$related = array();
	foreach ( glob( __DIR__ . '/ascent/calls-*.list' ) as $file ) {
		$lines = array_merge( $lines, file( $file, FILE_IGNORE_NEW_LINES ) );
	}
	foreach ( $lines as $line ) {
		if ( '' === $line || '#' === $line[0] ) {
			continue;
		}
		$c = explode( "\t", $line );
		if ( $c[0] !== $scope ) {
			continue;
		}
		$texts = array( $c[3] ?? '' );
		if ( str_contains( $texts[0], '"%related%"' ) ) {
			$texts = array_map( fn( $r ) => str_replace( '"%related%"', (string) (int) $r, $c[3] ), $related );
		}
		foreach ( $texts as $text ) {
			$text = asc_expand( $text, $scope );
			$args = '' !== $text ? json_decode( $text, true ) : array();
			$out[ $c[1] . ' ' . $c[2] . ' ' . $text ] = asc_fact( $c[1], $c[2], $args );
			if ( 'get_posts' === $c[2] && is_array( $out[ $c[1] . ' ' . $c[2] . ' ' . $text ] ) ) {
				$related = $out[ $c[1] . ' ' . $c[2] . ' ' . $text ];
			}
		}
	}
	return $out;
}

// The arguments of a calls line with its tokens put in: "%id%" is the
// post's ID (post scope) or the queried object's (page scope), "%author%"
// the post's author's, "%thumbnail%" its featured image's, "%parent%" its
// parent's and "%type%" its type; a line with "%related%" is recorded once
// for each id the last get_posts line answered.
function asc_expand( $text, $scope ) {
	$id   = 'post' === $scope ? get_the_ID() : get_queried_object_id();
	$text = str_replace( '"%id%"', (string) (int) $id, $text );
	$text = str_replace( '"%author%"', wp_json_encode( (int) get_post_field( 'post_author', get_the_ID() ) ), $text );
	$text = str_replace( '"%thumbnail%"', wp_json_encode( (int) get_post_thumbnail_id() ), $text );
	$text = str_replace( '"%parent%"', wp_json_encode( (int) wp_get_post_parent_id( get_the_ID() ) ), $text );
	return str_replace( '"%type%"', wp_json_encode( get_post_type() ), $text );
}

// get_post_class() before any filter: the classes core gives a post, which
// the test host puts through the theme's filter as core does.
function asc_core_post_class( $id ) {
	$core = array();
	$keep = function ( $classes ) use ( &$core ) {
		$core = $classes;
		return $classes;
	};
	add_filter( 'post_class', $keep, PHP_INT_MIN );
	get_post_class( '', (int) $id );
	remove_filter( 'post_class', $keep, PHP_INT_MIN );
	return $core;
}

// The large inline blocks of core, the same on every page, as their hash.
function asc_elide( $html ) {
	return preg_replace_callback(
		'#(<style id="(?:global-styles|wp-block-library|wp-emoji-styles|classic-theme-styles|wp-img-auto-sizes-contain)-inline-css">)(.*?)(</style>)|(<script type="module">)(.*?)(</script>)#s',
		fn( $m ) => '' !== $m[1] ? $m[1] . 'sha256:' . hash( 'sha256', $m[2] ) . $m[3] : $m[4] . 'sha256:' . hash( 'sha256', $m[5] ) . $m[6],
		$html
	);
}

add_action(
	'shutdown',
	function () {
		global $wp_query, $post;
		if ( ! did_action( 'wp_footer' ) || 'ascent' !== get_template() ) {
			return;
		}
		$page  = asc_facts( 'page' );
		$posts = array();
		foreach ( $wp_query->posts as $p ) {
			$post = $p;
			setup_postdata( $p );
			$posts[] = array(
				'id'    => $p->ID,
				'facts' => asc_facts( 'post' ),
			);
		}
		wp_reset_postdata();
		$styles  = wp_styles();
		$scripts = wp_scripts();
		$own     = fn( $h ) => (bool) preg_match( '/^(ascent-|bootstrap$|swipebox$|owl-carousel$|owl-theme$|meanmenu$|appear$|velocity$)/', $h );
		$assets  = array();
		foreach ( array( 'style' => $styles, 'script' => $scripts ) as $kind => $deps ) {
			foreach ( $deps->registered as $handle => $dep ) {
				if ( ! $own( $handle ) ) {
					continue;
				}
				$assets[] = array(
					'kind'   => $kind,
					'handle' => $handle,
					'src'    => $dep->src,
					'deps'   => $dep->deps,
					'ver'    => $dep->ver,
					'args'   => $dep->args,
					'done'   => in_array( $handle, $deps->done, true ),
					'extra'  => $dep->extra,
				);
			}
		}
		$facts = array(
			'page'      => $page,
			'posts'     => $posts,
			'pre'       => (object) ( $GLOBALS['asc_pre'] ?? array() ),
			'mods'      => get_option( 'theme_mods_ascent', null ),
			'body_core' => $GLOBALS['asc_core_body'] ?? null,
			'body'      => get_body_class(),
			'assets'    => $assets,
			'queue'     => array( 'style' => array_values( $styles->queue ), 'script' => array_values( $scripts->queue ) ),
			'width'     => $GLOBALS['content_width'] ?? null,
			'template'  => $GLOBALS['asc_template'] ?? null,
			'filters'   => (object) ( $GLOBALS['asc_variant']['filters'] ?? array() ),
			'traces'    => (object) ( $GLOBALS['asc_traces'] ?? array() ),
		);
		// The setup is the same on every page of a state: kept on its front page.
		if ( is_front_page() && ! is_paged() ) {
			$facts['features'] = $GLOBALS['_wp_theme_features'];
			$facts['menus']    = get_registered_nav_menus();
			$facts['sidebars'] = array_values( $GLOBALS['wp_registered_sidebars'] );
		}
		$GLOBALS['asc_facts'] = $facts;
	},
	0
);
