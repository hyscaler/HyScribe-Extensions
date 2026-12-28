<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh. X-OWP-Variant names a state of
// variants/*.php: theme mods added to the stored ones, options, post meta
// and filters, all answered by filters so that nothing is written. After a
// page OceanWP printed, it appends what the port asks of WordPress on it as
// a comment, <!--oceanwp-facts {json}-->: the answer of every call of
// calls/*.list, once for the page and once for each post of the main query,
// what core printed in the order OceanWP asked for it (traces), and what the
// theme handed WordPress (its CSS, styles, scripts, classes, its head).

$owp_variants = array();
foreach ( glob( __DIR__ . '/oceanwp/variants-*.php' ) as $owp_file ) {
	$owp_variants = array_merge( $owp_variants, require $owp_file );
}
$owp_name    = $_SERVER['HTTP_X_OWP_VARIANT'] ?? 'default';
$owp_variant = $owp_variants[ $owp_name ] ?? array();

add_filter(
	'option_theme_mods_oceanwp',
	fn( $mods ) => array_merge( is_array( $mods ) ? $mods : array(), $GLOBALS['owp_variant']['mods'] ?? array() ),
	1
);
add_filter(
	'default_option_theme_mods_oceanwp',
	fn( $mods ) => empty( $GLOBALS['owp_variant']['mods'] ) ? $mods : $GLOBALS['owp_variant']['mods'],
	1
);
foreach ( $owp_variant['options'] ?? array() as $owp_option => $owp_value ) {
	add_filter( "pre_option_$owp_option", fn() => $owp_value, 20 );
}
foreach ( $owp_variant['filters'] ?? array() as $owp_hook => $owp_value ) {
	add_filter( $owp_hook, fn() => $owp_value, 20 );
}
foreach ( $owp_variant['meta'] ?? array() as $owp_key => $owp_value ) {
	add_filter(
		'default_post_metadata',
		fn( $value, $id, $key, $single ) => $key === $owp_key ? ( $single ? $owp_value : array( $owp_value ) ) : $value,
		20,
		4
	);
}

// What would write: OceanWP's installed version, kept as a site that
// installed 4.3.0 has it, and core's fresh site flag. No request leaves the oracle.
add_filter( 'pre_option_oceanwp_theme_installed_version', fn() => $GLOBALS['owp_variant']['installed'] ?? '4.3.0' );
add_filter( 'pre_option_fresh_site', fn() => '0' );
add_filter( 'pre_http_request', fn() => new WP_Error( 'owp_offline', 'offline' ), 1 );

// The template file WordPress picked, by its path in the theme.
add_filter(
	'template_include',
	function ( $template ) {
		$GLOBALS['owp_template'] = str_replace( get_template_directory() . '/', '', $template );
		// The post calls before the loop: $post is the query's first post and
		// $authordata is not set yet.
		if ( isset( $GLOBALS['post'] ) && 'oceanwp' === get_template() ) {
			$GLOBALS['owp_pre'] = owp_facts( 'post' );
		}
		return $template;
	},
	1000
);

// The body classes before OceanWP's filter.
add_filter(
	'body_class',
	function ( $classes ) {
		$GLOBALS['owp_core_body'] = $classes;
		return $classes;
	},
	-1000
);

// The head, the body opening and the footer as the page sends them: between
// markers, read from the final page by the outermost buffer, after WordPress
// has moved late styles into the head.
foreach ( array( 'wp_head', 'wp_footer', 'wp_body_open' ) as $owp_hook ) {
	add_action( $owp_hook, fn() => print( "<!--owp:$owp_hook-->" ), PHP_INT_MIN );
	add_action( $owp_hook, fn() => print( "<!--/owp:$owp_hook-->" ), PHP_INT_MAX );
}
ob_start(
	function ( $html ) {
		if ( ! isset( $GLOBALS['owp_facts'] ) ) {
			return $html;
		}
		$printed = array();
		foreach ( array( 'wp_head', 'wp_footer', 'wp_body_open' ) as $hook ) {
			if ( preg_match( "#<!--owp:$hook-->(.*?)<!--/owp:$hook-->#s", $html, $m ) ) {
				$printed[ $hook ] = owp_elide( $m[1] );
			}
		}
		// The late styles WordPress moves up go right before </head>, which
		// OceanWP's header.php prints straight after wp_head().
		if ( preg_match( '#<!--/owp:wp_head-->(.*?)</head>#s', $html, $m ) && isset( $printed['wp_head'] ) ) {
			$printed['wp_head'] .= owp_elide( rtrim( $m[1], " \t" ) );
		}
		// wp_unique_id() counts every caller's IDs: OceanWP's, in the order
		// the page shows them.
		preg_match_all( '#ocean-(?:search-form|mobile-search|mobile-fs-search|search-header-replace|search-overlay)-\d+#', $html, $m );
		$GLOBALS['owp_facts']['traces']->wp_unique_id = array_values( array_unique( $m[0] ) );
		// What the_post_navigation() and paginate_links() printed, in order.
		preg_match_all( '#\n\t<nav class="navigation post-navigation".*?</nav>#s', $html, $m );
		$GLOBALS['owp_facts']['traces']->the_post_navigation = $m[0];
		preg_match_all( '#\n\t<nav class="navigation comment-navigation".*?</nav>#s', $html, $m );
		$GLOBALS['owp_facts']['traces']->the_comments_navigation = $m[0];
		// wp_list_comments(), between comments.php's own markup around it.
		preg_match_all( '#<ol class="comment-list">\n\t\t\t(.*?)\t\t</ol><!-- \.comment-list -->#s', $html, $m );
		$GLOBALS['owp_facts']['traces']->wp_list_comments = $m[1];
		preg_match_all( '#<div class="oceanwp-pagination clr">(.*?)</div>#s', $html, $m );
		$GLOBALS['owp_facts']['traces']->paginate_links = $m[1];
		$facts            = $GLOBALS['owp_facts'];
		$facts['printed'] = (object) $printed;
		$html             = preg_replace( '#<!--/?owp:(?:wp_head|wp_footer|wp_body_open)-->#', '', $html );
		return $html . '<!--oceanwp-facts ' . wp_json_encode( $facts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PARTIAL_OUTPUT_ON_ERROR ) . '-->';
	}
);

// Traces: what core functions answered, in the order the theme called them,
// for those whose answer depends on what printed before.
function owp_trace( $name, $value ) {
	if ( empty( $GLOBALS['owp_quiet'] ) ) {
		$GLOBALS['owp_traces'][ $name ][] = $value;
	}
	return $value;
}
add_filter( 'post_thumbnail_html', fn( $html ) => owp_trace( 'get_the_post_thumbnail', $html ), PHP_INT_MAX );
add_filter( 'wp_nav_menu', fn( $html ) => owp_trace( 'wp_nav_menu', $html ), PHP_INT_MAX );
add_filter( 'the_content', fn( $html ) => owp_trace( 'the_content', $html ), PHP_INT_MAX );
add_filter( 'get_avatar', fn( $html ) => owp_trace( 'get_avatar', $html ), PHP_INT_MAX );
add_filter( 'wp_get_attachment_image', fn( $html ) => owp_trace( 'wp_get_attachment_image', $html ), PHP_INT_MAX );
add_filter( 'get_custom_logo', fn( $html ) => owp_trace( 'get_custom_logo', $html ), PHP_INT_MAX );
add_filter( 'wp_link_pages', fn( $html ) => owp_trace( 'wp_link_pages', $html ), PHP_INT_MAX );
add_filter( 'comment_form_defaults', fn( $d ) => $d );
add_action( 'comment_form_before', fn() => ob_start(), PHP_INT_MAX );
add_action(
	'comment_form_after',
	function () {
		owp_trace( 'comment_form', ob_get_contents() );
		ob_end_flush();
	},
	PHP_INT_MIN
);

// One call of calls/*.list: what PHP answers.
function owp_fact( $kind, $name, $args ) {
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
function owp_facts( $scope ) {
	$GLOBALS['owp_quiet'] = true;
	$out                  = owp_scope_facts( $scope );
	$GLOBALS['owp_quiet'] = false;
	return $out;
}

function owp_scope_facts( $scope ) {
	$out     = array();
	$lines   = array();
	$related = array();
	foreach ( glob( __DIR__ . '/oceanwp/calls-*.list' ) as $file ) {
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
			$text = owp_expand( $text, $scope );
			$args = '' !== $text ? json_decode( $text, true ) : array();
			$out[ $c[1] . ' ' . $c[2] . ' ' . $text ] = owp_fact( $c[1], $c[2], $args );
			if ( 'get_posts' === $c[2] && is_array( $out[ $c[1] . ' ' . $c[2] . ' ' . $text ] ) ) {
				$related = $out[ $c[1] . ' ' . $c[2] . ' ' . $text ];
			}
		}
	}
	return $out;
}

// The arguments of a calls line with its tokens put in: "%id%" is the
// post's ID (post scope) or the queried object's (page scope), "%author%"
// the post's author's, "%permalink%" its permalink and "%category_ids%"
// its category ids, "%content%", "%content_raw%" and "%the_content%" its
// content for display, raw and from get_the_content(); a line with
// "%related%" is recorded once for each id the last get_posts line answered;
// "%icon:<name>%" is oceanwp_icon( <name>, false ).
function owp_expand( $text, $scope ) {
	$id   = 'post' === $scope ? get_the_ID() : get_queried_object_id();
	$text = str_replace( '"%id%"', (string) (int) $id, $text );
	$text = str_replace( '"%author%"', wp_json_encode( (int) get_post_field( 'post_author', get_the_ID() ) ), $text );
	if ( str_contains( $text, '"%permalink%"' ) ) {
		$text = str_replace( '"%permalink%"', wp_json_encode( get_permalink(), JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), $text );
	}
	if ( str_contains( $text, '"%category_ids%"' ) ) {
		$text = str_replace( '"%category_ids%"', wp_json_encode( wp_list_pluck( wp_get_post_terms( (int) $id, 'category' ), 'term_id' ) ), $text );
	}
	foreach ( array(
		'%content%'     => fn() => get_post_field( 'post_content', (int) $id ),
		'%content_raw%' => fn() => get_post_field( 'post_content', (int) $id, 'raw' ),
		'%the_content%' => fn() => get_the_content(),
	) as $token => $value ) {
		if ( str_contains( $text, '"' . $token . '"' ) ) {
			$text = str_replace( '"' . $token . '"', wp_json_encode( $value(), JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), $text );
		}
	}
	$text = preg_replace_callback(
		'/"%icon:(\w+)%"/',
		fn( $m ) => wp_json_encode( oceanwp_icon( $m[1], false ), JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ),
		$text
	);
	return $text;
}

// The main query's found_posts and max_num_pages, and the registered
// shortcodes, which the port asks for by these names.
function found_posts() {
	return $GLOBALS['wp_query']->found_posts;
}
function max_num_pages() {
	return (int) $GLOBALS['wp_query']->max_num_pages;
}
function shortcode_tags() {
	return array_keys( $GLOBALS['shortcode_tags'] );
}

// get_post_class() before any filter: the classes core gives a post, which
// the test host puts through the theme's filter as core does.
function owp_core_post_class( $id ) {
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

// Related posts are ordered at random: a fixed seed gives the page and its
// facts the same order.
add_filter( 'posts_orderby', fn( $orderby ) => str_replace( 'RAND()', 'RAND(1)', $orderby ) );

// The large inline blocks of core, the same on every page, as their hash.
function owp_elide( $html ) {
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
		if ( ! did_action( 'wp_footer' ) || 'oceanwp' !== get_template() ) {
			return;
		}
		$page  = owp_facts( 'page' );
		$posts = array();
		foreach ( $wp_query->posts as $p ) {
			$post = $p;
			setup_postdata( $p );
			$posts[] = array(
				'id'    => $p->ID,
				'facts' => owp_facts( 'post' ),
			);
		}
		wp_reset_postdata();
		$meta = array();
		$ids  = array_merge( array( get_queried_object_id() ), wp_list_pluck( $wp_query->posts, 'ID' ) );
		foreach ( array_unique( array_map( 'intval', $ids ) ) as $id ) {
			if ( $id > 0 ) {
				$meta[ $id ] = (object) ( get_post_meta( $id ) + array_map( fn( $v ) => array( $v ), $GLOBALS['owp_variant']['meta'] ?? array() ) );
			}
		}
		$styles  = wp_styles();
		$scripts = wp_scripts();
		$own     = fn( $h ) => (bool) preg_match( '/^(oceanwp|ow-|font-awesome$|simple-line-icons$|nicescroll$)/', $h );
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
			'pre'       => (object) ( $GLOBALS['owp_pre'] ?? array() ),
			'mods'      => get_option( 'theme_mods_oceanwp', null ),
			'meta'      => (object) $meta,
			'body_core' => $GLOBALS['owp_core_body'] ?? null,
			'body'      => get_body_class(),
			'assets'    => $assets,
			'queue'     => array( 'style' => array_values( $styles->queue ), 'script' => array_values( $scripts->queue ) ),
			'width'     => $GLOBALS['content_width'] ?? null,
			'template'  => $GLOBALS['owp_template'] ?? null,
			'filters'   => (object) ( $GLOBALS['owp_variant']['filters'] ?? array() ),
			'time'      => time(),
			'nonce'     => wp_create_nonce( 'oceanwp' ),
			'traces'    => (object) ( $GLOBALS['owp_traces'] ?? array() ),
		);
		// The setup is the same on every page of a state: kept on its front page.
		if ( is_front_page() && ! is_paged() ) {
			$facts['features'] = $GLOBALS['_wp_theme_features'];
			$facts['menus']    = get_registered_nav_menus();
			$facts['sidebars'] = array_values( $GLOBALS['wp_registered_sidebars'] );
		}
		$GLOBALS['owp_facts'] = $facts;
	},
	0
);
