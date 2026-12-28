<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh. X-HES-Variant names a state of
// variants/*.php: theme mods added to the stored ones, options, post meta
// and filters, all answered by filters. After a page Hestia printed, it
// appends what the port asks of WordPress on it as a comment,
// <!--hestia-facts {json}-->: the answer of every call of calls/*.list,
// once for the page, once for each post of the main query and once for
// each post another query found, the output of the tags whose second call
// would print otherwise (the head, the footer, the sidebars, the content,
// the excerpts, the menus and the comment form) as the page printed it,
// what kses made of the theme's text, and what the theme handed WordPress
// (its inline CSS, styles, scripts, supports, menus, sidebars, classes).
// The calls of calls/keys.tsv.gz (fixture, variant, URL, the post of the main
// query or 0 for the page, kind, function and arguments, by tabs) are the
// port's own calls the test named as not recorded, answered for that page.

$hes_variants = array();
foreach ( glob( __DIR__ . '/hestia/variants-*.php' ) as $hes_file ) {
	$hes_variants = array_merge( $hes_variants, require $hes_file );
}
$hes_name    = $_SERVER['HTTP_X_HES_VARIANT'] ?? 'default';
// Keys are JSON as the port writes it.
const HES_JSON = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE;
$hes_variant = $hes_variants[ $hes_name ] ?? array();

// WordPress 7.2 prints the block styles a page used in place of a marker
// once the page is done; the head is recorded as printed, so it prints
// them at once.
add_filter( 'wp_should_output_buffer_template_for_enhancement', '__return_false' );

add_filter(
	'option_theme_mods_hestia',
	fn( $mods ) => array_merge( is_array( $mods ) ? $mods : array(), $GLOBALS['hes_variant']['mods'] ?? array() ),
	1
);
add_filter(
	'default_option_theme_mods_hestia',
	fn( $mods ) => empty( $GLOBALS['hes_variant']['mods'] ) ? $mods : $GLOBALS['hes_variant']['mods'],
	1
);
foreach ( $hes_variant['options'] ?? array() as $hes_option => $hes_value ) {
	add_filter( "pre_option_$hes_option", fn() => $hes_value, 20 );
}
foreach ( $hes_variant['filters'] ?? array() as $hes_hook => $hes_value ) {
	add_filter( $hes_hook, fn() => $hes_value, 20 );
}
// A variant's meta stands in for every post's own.
foreach ( $hes_variant['meta'] ?? array() as $hes_key => $hes_value ) {
	add_filter(
		'get_post_metadata',
		fn( $value, $id, $key, $single ) => $key === $hes_key ? ( $single ? $hes_value : array( $hes_value ) ) : $value,
		20,
		4
	);
}

// What would write or leave the oracle: the fresh site's mods, the shim
// choice, the install time the Themeisle SDK keeps, and every request.
add_filter( 'pre_option_fresh_site', fn() => '0' );
add_filter( 'pre_update_option_hestia_load_shim', fn( $value, $old ) => $old, 1, 2 );
add_filter( 'pre_option_hestia_install', fn( $v ) => $GLOBALS['hes_variant']['install'] ?? $v, 1 );
add_filter( 'pre_http_request', fn() => new WP_Error( 'hes_offline', 'offline' ), 1 );

$GLOBALS['hes_print']   = array();
$GLOBALS['hes_queries'] = array();
$GLOBALS['hes_ids']     = array();
$GLOBALS['hes_kses']    = array();

// The template file WordPress picked, by its path in the theme.
add_filter(
	'template_include',
	function ( $template ) {
		$GLOBALS['hes_template'] = str_replace( get_template_directory() . '/', '', $template );
		return $template;
	},
	1000
);

// The body classes before Hestia's filters.
add_filter(
	'body_class',
	function ( $classes ) {
		$GLOBALS['hes_core_body'] = $classes;
		return $classes;
	},
	-1000
);

// What a tag prints the first time, by its fact key.
function hes_buffer( $hook, $key_fn ) {
	add_action( $hook, fn() => ob_start(), PHP_INT_MIN );
	add_action(
		$hook,
		function ( ...$args ) use ( $key_fn ) {
			$out = ob_get_contents();
			ob_end_flush();
			$GLOBALS['hes_print'][ $key_fn( ...$args ) ] ??= $out;
		},
		PHP_INT_MAX
	);
}
hes_buffer( 'wp_head', fn() => 'print wp_head ' );
hes_buffer( 'wp_footer', fn() => 'print wp_footer ' );
add_action( 'dynamic_sidebar_before', fn() => ob_start(), PHP_INT_MIN );
add_action(
	'dynamic_sidebar_after',
	function ( $index ) {
		$out = ob_get_contents();
		ob_end_flush();
		$GLOBALS['hes_print'][ 'print dynamic_sidebar ' . wp_json_encode( array( $index ) ) ] ??= $out;
	},
	PHP_INT_MAX
);
add_action( 'comment_form_before', fn() => ob_start(), PHP_INT_MIN );
add_action(
	'comment_form_after',
	function () {
		$out = ob_get_contents();
		ob_end_flush();
		$GLOBALS['hes_print']['print comment_form '] ??= $out;
	},
	PHP_INT_MAX
);
// the_content() and the_excerpt() as each post printed them.
foreach ( array( 'the_content', 'the_excerpt' ) as $hes_tag ) {
	add_filter(
		$hes_tag,
		function ( $out ) use ( $hes_tag ) {
			// Only the call the tag itself made, not one a block makes inside it.
			$frames = debug_backtrace( DEBUG_BACKTRACE_IGNORE_ARGS );
			foreach ( $frames as $i => $frame ) {
				if ( 'apply_filters' !== $frame['function'] || isset( $frame['class'] ) ) {
					continue;
				}
				$caller = $frames[ $i + 1 ] ?? array();
				$fn     = $caller['function'] ?? '';
				if ( $fn === $hes_tag && ! isset( $caller['class'] ) ) {
					$GLOBALS['hes_print'][ get_the_ID() . ' print ' . $hes_tag . ' ' ] ??= 'the_content' === $hes_tag ? str_replace( ']]>', ']]&gt;', $out ) : $out;
				} elseif ( 'get_post_content' === $fn && 'Hestia_Blog_Post_Layout' === ( $caller['class'] ?? '' ) ) {
					$GLOBALS['hes_print'][ get_the_ID() . ' get hes_the_content [' . get_the_ID() . ']' ] ??= $out;
				}
				break;
			}
			return $out;
		},
		PHP_INT_MAX
	);
}

// Core's filters Hestia adds to: the first few values each was called with
// as the page printed, the post it was at and what the filter answered,
// for the port's own callbacks to answer the same.
$GLOBALS['hes_hooked'] = array();
foreach ( array( 'comment_form_default_fields', 'comment_form_fields', 'excerpt_length', 'excerpt_more', 'frontpage_template', 'get_the_archive_title', 'header_video_settings', 'theme_mod_background_color', 'wp_nav_menu_args' ) as $hes_hook ) {
	add_filter(
		$hes_hook,
		function ( $value ) use ( $hes_hook ) {
			$GLOBALS['hes_hook_in'][ $hes_hook ] = array( $value, (int) get_the_ID() );
			return $value;
		},
		PHP_INT_MIN
	);
	add_filter(
		$hes_hook,
		function ( $value ) use ( $hes_hook ) {
			list( $in, $id ) = $GLOBALS['hes_hook_in'][ $hes_hook ];
			$entry = array(
				'in'  => $in,
				'id'  => $id,
				'out' => $value,
			);
			$seen  = &$GLOBALS['hes_hooked'][ $hes_hook ];
			$key   = md5( wp_json_encode( $entry ) );
			if ( ! isset( $seen[ $key ] ) && count( $seen ?? array() ) < 4 ) {
				$seen[ $key ] = $entry;
			}
			return $value;
		},
		PHP_INT_MAX
	);
}

// The posts of the theme's other queries, in order.
add_filter(
	'the_posts',
	function ( $posts, $query ) {
		// A query the theme made itself, not one of core's under its templates.
		$ours = false;
		foreach ( debug_backtrace( DEBUG_BACKTRACE_IGNORE_ARGS ) as $frame ) {
			$made = ( 'WP_Query' === ( $frame['class'] ?? '' ) && '__construct' === $frame['function'] ) || 'get_posts' === $frame['function'];
			if ( $made && str_contains( $frame['file'] ?? '', '/themes/hestia/' ) ) {
				$ours = true;
				break;
			}
		}
		if ( $ours && ! $query->is_main_query() ) {
			$ids                       = array_map( fn( $p ) => (int) ( is_object( $p ) ? $p->ID : $p ), $posts );
			$GLOBALS['hes_queries'][] = array(
				'query' => $query->query,
				'ids'   => $ids,
			);
			$GLOBALS['hes_ids']       = array_merge( $GLOBALS['hes_ids'], $ids );
		}
		return $posts;
	},
	PHP_INT_MAX,
	2
);

// What kses made of the theme's own text, keyed as the port asks it.
add_filter(
	'pre_kses',
	function ( $content, $allowed ) {
		static $inside = false;
		if ( $inside ) {
			return $content;
		}
		$ours = false;
		foreach ( debug_backtrace( DEBUG_BACKTRACE_IGNORE_ARGS ) as $frame ) {
			if ( str_contains( $frame['file'] ?? '', '/themes/hestia/' ) ) {
				$ours = true;
				break;
			}
		}
		if ( $ours ) {
			$inside = true;
			$out    = wp_kses( $content, $allowed );
			$inside = false;
			// A long list of allowed tags is keyed by its SHA-256, as the port's test keys it.
			$list = wp_json_encode( $allowed, HES_JSON );
			$list = strlen( $list ) > 256 ? 'sha256:' . hash( 'sha256', $list ) : $list;
			$key  = 'post' === $allowed ? 'context wp_kses_post ' . wp_json_encode( array( $content ), HES_JSON ) : 'context wp_kses ' . wp_json_encode( array( $content, $list ), HES_JSON );
			$GLOBALS['hes_kses'][ $key ] = $out;
		}
		return $content;
	},
	PHP_INT_MAX,
	2
);

// Pseudo functions the port asks for: the globals wp_link_pages() reads,
// and the content Hestia_Blog_Post_Layout reads.
function hes_link_pages() {
	global $page, $numpages, $multipage, $more;
	return array(
		'page'      => $page,
		'numpages'  => $numpages,
		'multipage' => $multipage,
		'more'      => $more,
	);
}
function hes_the_content( $id ) {
	return apply_filters( 'the_content', get_the_content( null, false, $id ) );
}

// One call of calls.list: what PHP answers.
function hes_fact( $kind, $name, $args ) {
	switch ( $kind ) {
		case 'is':
			return (bool) call_user_func_array( $name, $args );
		case 'context':
			if ( 'the_title_attribute' === $name ) {
				// As the host takes it: the post alone.
				return the_title_attribute( array( 'post' => $args[0], 'echo' => false ) );
			}
			// Falls through.
		case 'get':
			// A tag that also prints prints nothing into the page here.
			ob_start();
			$r = call_user_func_array( $name, $args );
			ob_end_clean();
			return $r;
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
			return wp_script_is( $name, 'enqueued' ) || wp_style_is( $name, 'enqueued' );
	}
	return null;
}

// The calls of keys.tsv.gz for this page: scope 0 for the page, n for the
// n-th post of the main query.
function hes_keys( $scope ) {
	static $rows = null;
	if ( null === $rows ) {
		$rows = array();
		$uri  = $_SERVER['REQUEST_URI'] ?? '';
		foreach ( glob( __DIR__ . '/hestia/keys*.tsv.gz' ) as $file ) {
			// gzfile() breaks lines past 8 KiB.
			foreach ( explode( "\n", gzdecode( file_get_contents( $file ) ) ) as $line ) {
				$c = explode( "\t", $line );
				if ( count( $c ) < 6 || $c[0] !== ( $_SERVER['HTTP_X_HES_FIXTURE'] ?? '' ) || $c[1] !== $GLOBALS['hes_name'] || $c[2] !== $uri ) {
					continue;
				}
				$rows[ (int) $c[3] ][] = array( $c[4], $c[5], $c[6] ?? '' );
			}
		}
	}
	$out = array();
	foreach ( $rows[ $scope ] ?? array() as list( $kind, $name, $text ) ) {
		$args = '' !== $text ? json_decode( $text, true ) : array();
		if ( ! is_array( $args ) ) {
			continue;
		}
		if ( 'wp_kses' === $name && is_string( $args[1] ?? null ) ) {
			// The port hands kses its allowed tags as JSON, and keys a long list by its SHA-256.
			$list    = $args[1];
			$args[1] = json_decode( $list, true );
			if ( strlen( $list ) > 256 ) {
				$text = wp_json_encode( array( $args[0], 'sha256:' . hash( 'sha256', $list ) ), HES_JSON );
			}
		}
		$out[ $kind . ' ' . $name . ' ' . $text ] = hes_fact( $kind, $name, $args );
	}
	return $out;
}

function hes_facts( $scope, $id = 0 ) {
	static $lines = null;
	if ( null === $lines ) {
		$lines = array();
		foreach ( glob( __DIR__ . '/hestia/calls-*.list' ) as $file ) {
			$lines = array_merge( $lines, file( $file, FILE_IGNORE_NEW_LINES ) );
		}
	}
	$out = array();
	foreach ( $lines as $line ) {
		if ( '' === $line || '#' === $line[0] ) {
			continue;
		}
		$c = explode( "\t", $line );
		if ( $c[0] !== $scope ) {
			continue;
		}
		$text = hes_expand( $c[3] ?? '', $scope, $id );
		$args = '' !== $text ? json_decode( $text, true ) : array();
		$out[ $c[1] . ' ' . $c[2] . ' ' . $text ] = hes_fact( $c[1], $c[2], $args );
	}
	return $out;
}

// The arguments of a calls line with its tokens put in: "%id%" is the
// post's ID (post and id scopes) or the queried object's (page scope),
// "%author%" the post's author's, "%thumb%" its featured image's.
function hes_expand( $text, $scope, $id ) {
	if ( 'page' === $scope ) {
		$id = get_queried_object_id();
	} elseif ( 'post' === $scope ) {
		$id = get_the_ID();
	}
	$text = str_replace( '"%id%"', (string) (int) $id, $text );
	$text = str_replace( '"%thumb%"', wp_json_encode( (int) get_post_thumbnail_id( $id ) ), $text );
	return str_replace( '"%author%"', wp_json_encode( (int) get_post_field( 'post_author', $id ) ), $text );
}

add_action(
	'shutdown',
	function () {
		global $wp_query, $post;
		if ( ! did_action( 'wp_footer' ) || 'hestia' !== get_template() ) {
			return;
		}
		// What the page printed, before the calls below print the tags again.
		$print = $GLOBALS['hes_print'];
		$page  = hes_facts( 'page' ) + $GLOBALS['hes_kses'] + hes_keys( 0 );
		foreach ( $print as $k => $v ) {
			if ( ! preg_match( '/^\d+ /', $k ) ) {
				$page[ $k ] = $v;
			}
		}
		$own_posts = function ( $id ) use ( $print ) {
			$facts = array();
			foreach ( $print as $k => $v ) {
				if ( str_starts_with( $k, $id . ' ' ) ) {
					$facts[ substr( $k, strlen( $id . ' ' ) ) ] = $v;
				}
			}
			return $facts;
		};
		$posts = array();
		foreach ( $wp_query->posts as $n => $p ) {
			$post = $p;
			setup_postdata( $p );
			$posts[] = array(
				'id'      => $p->ID,
				'facts'   => $own_posts( $p->ID ) + hes_facts( 'post' ) + hes_keys( $n + 1 ),
				'classes' => get_post_class(),
			);
		}
		wp_reset_postdata();
		$others = array();
		// Each in its own loop, as the theme's loops set it up.
		foreach ( array_unique( $GLOBALS['hes_ids'] ) as $id ) {
			$post = get_post( $id );
			setup_postdata( $post );
			$others[ $id ] = (object) hes_facts( 'id', $id );
		}
		wp_reset_postdata();
		$meta = array();
		$logos = array( get_theme_mod( 'custom_logo' ), attachment_url_to_postid( (string) get_theme_mod( 'hestia_transparent_header_logo' ) ) );
		$ids   = array_merge( array( get_queried_object_id() ), wp_list_pluck( $wp_query->posts, 'ID' ), $GLOBALS['hes_ids'], $logos );
		foreach ( array_unique( array_map( 'intval', $ids ) ) as $id ) {
			if ( $id > 0 ) {
				$meta[ $id ] = (object) array_merge( get_post_meta( $id ), array_map( fn( $v ) => array( $v ), $GLOBALS['hes_variant']['meta'] ?? array() ) );
			}
		}
		$styles  = wp_styles();
		$scripts = wp_scripts();
		$own     = fn( $h ) => str_starts_with( $h, 'hestia' ) || in_array( $h, array( 'bootstrap', 'jquery-bootstrap', 'font-awesome-5-all', 'font-awesome-4-shim' ), true );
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
					'queued' => in_array( $handle, $deps->queue, true ) || in_array( $handle, $deps->done, true ),
					'extra'  => $dep->extra,
				);
			}
		}
		$facts = array(
			'page'      => $page,
			'posts'     => $posts,
			'others'    => (object) $others,
			'queries'   => $GLOBALS['hes_queries'],
			'mods'      => get_option( 'theme_mods_hestia', null ),
			'meta'      => (object) $meta,
			'body_core' => $GLOBALS['hes_core_body'] ?? null,
			'body'      => get_body_class(),
			'assets'    => $assets,
			'width'     => $GLOBALS['content_width'] ?? null,
			'features'  => $GLOBALS['_wp_theme_features'],
			'menus'     => get_registered_nav_menus(),
			'sidebars'  => array_values( $GLOBALS['wp_registered_sidebars'] ),
			'sizes'     => wp_get_additional_image_sizes(),
			'css'       => $styles->get_data( 'hestia_style', 'after' ),
			'template'  => $GLOBALS['hes_template'] ?? null,
			'filters'   => (object) ( $GLOBALS['hes_variant']['filters'] ?? array() ),
			'hooked'    => (object) array_map( 'array_values', $GLOBALS['hes_hooked'] ),
			'time'      => time(),
		);
		echo '<!--hestia-facts ', wp_json_encode( $facts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PARTIAL_OUTPUT_ON_ERROR ), '-->';
	},
	0
);
