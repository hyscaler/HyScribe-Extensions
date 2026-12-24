<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh. X-BH-Variant names a state of
// variants/*.php: theme mods added to the stored ones, options, post meta
// and filters, all answered by filters. After a page BlogHash printed, it
// appends what the port asks of WordPress on it as a comment,
// <!--bloghash-facts {json}-->: the answer of every call of calls/*.list,
// once for the page, once for each post of the main query and once for
// each post another query found, the output of the tags whose second call
// would print otherwise (the head, the footer, the sidebars, the content,
// the excerpts, the menus and the comment form) as the page printed it,
// what kses made of the theme's text, and what the theme handed WordPress
// (its inline CSS, styles, scripts, supports, menus, sidebars, classes).
// The calls of calls/keys.tsv.gz (fixture, variant, URL, the post of the main
// query or 0 for the page, kind, function and arguments, by tabs) are the
// port's own calls the test named as not recorded, answered for that page.

$bh_variants = array();
foreach ( glob( __DIR__ . '/bloghash/variants-*.php' ) as $bh_file ) {
	$bh_variants = array_merge( $bh_variants, require $bh_file );
}
$bh_name    = $_SERVER['HTTP_X_BH_VARIANT'] ?? 'default';
// Keys are JSON as the port writes it.
const BH_JSON = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE;
$bh_variant = $bh_variants[ $bh_name ] ?? array();

// WordPress 7.2 prints the block styles a page used in place of a marker
// once the page is done; the head is recorded as printed, so it prints
// them at once.
add_filter( 'wp_should_output_buffer_template_for_enhancement', '__return_false' );

add_filter(
	'option_theme_mods_bloghash',
	fn( $mods ) => array_merge( is_array( $mods ) ? $mods : array(), $GLOBALS['bh_variant']['mods'] ?? array() ),
	1
);
add_filter(
	'default_option_theme_mods_bloghash',
	fn( $mods ) => empty( $GLOBALS['bh_variant']['mods'] ) ? $mods : $GLOBALS['bh_variant']['mods'],
	1
);
foreach ( $bh_variant['options'] ?? array() as $bh_option => $bh_value ) {
	add_filter( "pre_option_$bh_option", fn() => $bh_value, 20 );
}
foreach ( $bh_variant['filters'] ?? array() as $bh_hook => $bh_value ) {
	add_filter( $bh_hook, fn() => $bh_value, 20 );
}
// A variant's post type and taxonomy arguments ('types', 'taxonomies', by
// name) are merged into those WordPress registers.
foreach ( array( 'types' => 'register_post_type_args', 'taxonomies' => 'register_taxonomy_args' ) as $bh_key => $bh_hook ) {
	add_filter( $bh_hook, fn( $args, $name ) => array_merge( $args, $GLOBALS['bh_variant'][ $bh_key ][ $name ] ?? array() ), 20, 2 );
}
// A variant's meta stands in for every post's own.
foreach ( $bh_variant['meta'] ?? array() as $bh_key => $bh_value ) {
	add_filter(
		'get_post_metadata',
		fn( $value, $id, $key, $single ) => $key === $bh_key ? ( $single ? $bh_value : array( $bh_value ) ) : $value,
		20,
		4
	);
}

// What would write or leave the oracle: the fresh site's mods and every
// request. The uploads folder is not writable, so BlogHash prints its
// dynamic styles inline, as the port does, and builds them early so that
// the fonts transient holds this request's fonts.
add_filter( 'pre_option_fresh_site', fn() => '0' );
add_filter( 'pre_http_request', fn() => new WP_Error( 'bh_offline', 'offline' ), 1 );
add_filter(
	'upload_dir',
	function ( $dir ) {
		$dir['basedir'] = '/proc/bloghash-not-writable';
		return $dir;
	},
	PHP_INT_MAX
);
add_action( 'wp', fn() => class_exists( 'Bloghash_Dynamic_Styles' ) && Bloghash_Dynamic_Styles::instance()->get_css(), 1 );

$GLOBALS['bh_print']   = array();
$GLOBALS['bh_queries'] = array();
$GLOBALS['bh_ids']     = array();
$GLOBALS['bh_kses']    = array();

// The template file WordPress picked, by its path in the theme.
add_filter(
	'template_include',
	function ( $template ) {
		$GLOBALS['bh_template'] = str_replace( get_template_directory() . '/', '', $template );
		return $template;
	},
	1000
);

// The body classes before BlogHash's filters.
add_filter(
	'body_class',
	function ( $classes ) {
		$GLOBALS['bh_core_body'] = $classes;
		return $classes;
	},
	-1000
);

// What a tag prints the first time, by its fact key.
function bh_buffer( $hook, $key_fn ) {
	add_action( $hook, fn() => ob_start(), PHP_INT_MIN );
	add_action(
		$hook,
		function ( ...$args ) use ( $key_fn ) {
			$out = ob_get_contents();
			ob_end_flush();
			$GLOBALS['bh_print'][ $key_fn( ...$args ) ] ??= $out;
		},
		PHP_INT_MAX
	);
}
bh_buffer( 'wp_head', fn() => 'print wp_head ' );
bh_buffer( 'wp_footer', fn() => 'print wp_footer ' );
add_action( 'dynamic_sidebar_before', fn() => ob_start(), PHP_INT_MIN );
add_action(
	'dynamic_sidebar_after',
	function ( $index ) {
		$out = ob_get_contents();
		ob_end_flush();
		$GLOBALS['bh_print'][ 'print dynamic_sidebar ' . wp_json_encode( array( $index ) ) ] ??= $out;
	},
	PHP_INT_MAX
);
add_action( 'comment_form_before', fn() => ob_start(), PHP_INT_MIN );
add_action(
	'comment_form_after',
	function () {
		$out = ob_get_contents();
		ob_end_flush();
		$GLOBALS['bh_print']['print comment_form '] ??= $out;
	},
	PHP_INT_MAX
);
// the_content() and the_excerpt() as each post printed them.
foreach ( array( 'the_content', 'the_excerpt' ) as $bh_tag ) {
	add_filter(
		$bh_tag,
		function ( $out ) use ( $bh_tag ) {
			// Only the call the tag itself made, not one a block makes inside it.
			$frames = debug_backtrace( DEBUG_BACKTRACE_IGNORE_ARGS );
			foreach ( $frames as $i => $frame ) {
				if ( 'apply_filters' !== $frame['function'] || isset( $frame['class'] ) ) {
					continue;
				}
				$caller = $frames[ $i + 1 ] ?? array();
				$fn     = $caller['function'] ?? '';
				if ( $fn === $bh_tag && ! isset( $caller['class'] ) ) {
					$GLOBALS['bh_print'][ get_the_ID() . ' print ' . $bh_tag . ' ' ] ??= 'the_content' === $bh_tag ? str_replace( ']]>', ']]&gt;', $out ) : $out;
				} elseif ( in_array( $fn, array( 'bloghash_get_video_from_post', 'bloghash_get_audio_from_post', 'bloghash_excerpt' ), true ) ) {
					// As the page rendered it, its instance counters where they were,
					// for the main loop's post or a theme loop's; the theme's
					// do_shortcode() after the_content finds nothing more.
					$pseudo = 'bloghash_excerpt' === $fn ? 'bh_the_content_more' : 'bh_post_content';
					$at     = $GLOBALS['wp_query']->in_the_loop ? get_the_ID() . ' ' : '';
					$GLOBALS['bh_print'][ $at . 'get ' . $pseudo . ' [' . get_the_ID() . ']' ] ??= $out;
				}
				break;
			}
			return $out;
		},
		PHP_INT_MAX
	);
}

// Core's filters BlogHash adds to: the first few values each was called with
// as the page printed, the post it was at and what the filter answered,
// for the port's own callbacks to answer the same.
$GLOBALS['bh_hooked'] = array();
foreach ( array( 'excerpt_length', 'excerpt_more', 'comment_form_submit_button', 'the_content_more_link', 'wp_list_categories', 'get_archives_link', 'walker_nav_menu_start_el', 'nav_menu_item_args', 'body_class', 'wp_headers' ) as $bh_hook ) {
	add_filter(
		$bh_hook,
		function ( $value ) use ( $bh_hook ) {
			$GLOBALS['bh_hook_in'][ $bh_hook ] = array( $value, (int) get_the_ID() );
			return $value;
		},
		PHP_INT_MIN
	);
	add_filter(
		$bh_hook,
		function ( $value ) use ( $bh_hook ) {
			list( $in, $id ) = $GLOBALS['bh_hook_in'][ $bh_hook ];
			$entry = array(
				'in'  => $in,
				'id'  => $id,
				'out' => $value,
			);
			$seen  = &$GLOBALS['bh_hooked'][ $bh_hook ];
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
			if ( $made && str_contains( $frame['file'] ?? '', '/themes/bloghash/' ) ) {
				$ours = true;
				break;
			}
		}
		if ( $ours && ! $query->is_main_query() ) {
			$ids                       = array_map( fn( $p ) => (int) ( is_object( $p ) ? $p->ID : $p ), $posts );
			$GLOBALS['bh_queries'][] = array(
				'query' => $query->query,
				'ids'   => $ids,
			);
			$GLOBALS['bh_ids']       = array_merge( $GLOBALS['bh_ids'], $ids );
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
			if ( str_contains( $frame['file'] ?? '', '/themes/bloghash/' ) ) {
				$ours = true;
				break;
			}
		}
		if ( $ours ) {
			$inside = true;
			$out    = wp_kses( $content, $allowed );
			$inside = false;
			// A long list of allowed tags is keyed by its SHA-256, as the port's test keys it.
			$list = wp_json_encode( $allowed, BH_JSON );
			$list = strlen( $list ) > 256 ? 'sha256:' . hash( 'sha256', $list ) : $list;
			$key  = 'post' === $allowed ? 'context wp_kses_post ' . wp_json_encode( array( $content ), BH_JSON ) : 'context wp_kses ' . wp_json_encode( array( $content, $list ), BH_JSON );
			$GLOBALS['bh_kses'][ $key ] = $out;
		}
		return $content;
	},
	PHP_INT_MAX,
	2
);

// Pseudo functions the port asks for: the content BlogHash reads its
// embeds from, the content of an excerpt with a more tag, and the main
// query's counts.
function bh_post_content( $id ) {
	return do_shortcode( apply_filters( 'the_content', get_post( $id )->post_content ) );
}
function bh_the_content_more( $id ) {
	return apply_filters( 'the_content', get_the_content( null, false, $id ) );
}
function bh_found_posts() {
	return (int) $GLOBALS['wp_query']->found_posts;
}
function bh_post_count() {
	return (int) $GLOBALS['wp_query']->post_count;
}
function max_num_pages() {
	return (int) $GLOBALS['wp_query']->max_num_pages;
}

// One call of calls.list: what PHP answers; a call PHP stops on with an
// error answers null (the port asked it with arguments of its own).
function bh_fact( $kind, $name, $args ) {
	$level = ob_get_level();
	try {
		return bh_fact_of( $kind, $name, $args );
	} catch ( Throwable $e ) {
		while ( ob_get_level() > $level ) {
			ob_end_clean();
		}
		return null;
	}
}

function bh_fact_of( $kind, $name, $args ) {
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
// n-th post of the main query. The file lists each page's scopes with the
// numbers of their calls first, then each call once after "=" and its
// number (reference/compact.py).
function bh_keys( $scope ) {
	static $rows = null;
	if ( null === $rows ) {
		$rows   = array();
		$uri    = $_SERVER['REQUEST_URI'] ?? '';
		$prefix = ( $_SERVER['HTTP_X_BH_FIXTURE'] ?? '' ) . "\t" . $GLOBALS['bh_name'] . "\t" . $uri . "\t";
		foreach ( glob( __DIR__ . '/bloghash/keys*.tsv.gz' ) as $file ) {
			// Line by line, keeping only this page's calls: gzfile() breaks
			// lines past 8 KiB.
			$scopes = array();
			$calls  = array();
			$h      = fopen( 'compress.zlib://' . $file, 'r' );
			while ( false !== ( $line = fgets( $h ) ) ) {
				$line = rtrim( $line, "\n" );
				if ( '=' === ( $line[0] ?? '' ) ) {
					$c = explode( "\t", substr( $line, 1 ), 4 );
					if ( array_key_exists( $c[0], $calls ) && count( $c ) > 2 ) {
						$calls[ $c[0] ] = array( $c[1], $c[2], $c[3] ?? '' );
					}
				} elseif ( 0 === strncmp( $line, $prefix, strlen( $prefix ) ) ) {
					$c = explode( "\t", $line );
					if ( 5 === count( $c ) ) {
						$scopes[ (int) $c[3] ] = explode( ',', $c[4] );
						$calls                += array_fill_keys( $scopes[ (int) $c[3] ], null );
					}
				}
			}
			fclose( $h );
			foreach ( $scopes as $n => $ids ) {
				foreach ( $ids as $id ) {
					if ( null !== $calls[ $id ] ) {
						$rows[ $n ][] = $calls[ $id ];
					}
				}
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
				$text = wp_json_encode( array( $args[0], 'sha256:' . hash( 'sha256', $list ) ), BH_JSON );
			}
		}
		$out[ $kind . ' ' . $name . ' ' . $text ] = bh_fact( $kind, $name, $args );
	}
	return $out;
}

function bh_facts( $scope, $id = 0 ) {
	static $lines = null;
	if ( null === $lines ) {
		$lines = array();
		foreach ( glob( __DIR__ . '/bloghash/calls-*.list' ) as $file ) {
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
		$text = bh_expand( $c[3] ?? '', $scope, $id );
		$args = '' !== $text ? json_decode( $text, true ) : array();
		$out[ $c[1] . ' ' . $c[2] . ' ' . $text ] = bh_fact( $c[1], $c[2], $args );
	}
	return $out;
}

// The arguments of a calls line with its tokens put in: "%id%" is the
// post's ID (post and id scopes) or the queried object's (page scope),
// "%author%" the post's author's, "%thumb%" its featured image's.
function bh_expand( $text, $scope, $id ) {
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
		if ( ! did_action( 'wp_footer' ) || 'bloghash' !== get_template() ) {
			return;
		}
		// What the page printed, before the calls below print the tags again.
		$print = $GLOBALS['bh_print'];
		$page  = bh_facts( 'page' ) + $GLOBALS['bh_kses'] + bh_keys( 0 );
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
				'facts'   => $own_posts( $p->ID ) + bh_facts( 'post' ) + bh_keys( $n + 1 ),
				'classes' => get_post_class(),
			);
		}
		wp_reset_postdata();
		$others = array();
		// Each in its own loop, as the theme's loops set it up.
		foreach ( array_unique( $GLOBALS['bh_ids'] ) as $id ) {
			$post = get_post( $id );
			setup_postdata( $post );
			$others[ $id ] = (object) ( $own_posts( $id ) + bh_facts( 'id', $id ) );
		}
		wp_reset_postdata();
		$meta = array();
		$logos = array( get_theme_mod( 'custom_logo' ) );
		$ids   = array_merge( array( get_queried_object_id() ), wp_list_pluck( $wp_query->posts, 'ID' ), $GLOBALS['bh_ids'], $logos );
		if ( is_single() ) {
			// The posts the post navigation shows.
			$post = get_queried_object();
			setup_postdata( $post );
			$ids[] = get_previous_post()->ID ?? 0;
			$ids[] = get_next_post()->ID ?? 0;
			wp_reset_postdata();
		}
		// The featured images' alt text.
		$ids = array_merge( $ids, array_map( 'get_post_thumbnail_id', array_filter( array_map( 'intval', $ids ) ) ) );
		foreach ( array_unique( array_map( 'intval', $ids ) ) as $id ) {
			if ( $id > 0 ) {
				$meta[ $id ] = (object) array_merge( get_post_meta( $id ), array_map( fn( $v ) => array( $v ), $GLOBALS['bh_variant']['meta'] ?? array() ) );
			}
		}
		$styles  = wp_styles();
		$scripts = wp_scripts();
		$own     = fn( $h ) => str_starts_with( $h, 'bloghash' ) || in_array( $h, array( 'swiper', 'FontAwesome' ), true );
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
			'queries'   => $GLOBALS['bh_queries'],
			'mods'      => get_option( 'theme_mods_bloghash', null ),
			'meta'      => (object) $meta,
			'body_core' => $GLOBALS['bh_core_body'] ?? null,
			'body'      => get_body_class(),
			'assets'    => $assets,
			'width'     => $GLOBALS['content_width'] ?? null,
			'features'  => $GLOBALS['_wp_theme_features'],
			'menus'     => get_registered_nav_menus(),
			'sidebars'  => array_values( $GLOBALS['wp_registered_sidebars'] ),
			'sizes'     => wp_get_additional_image_sizes(),
			'css'       => $styles->get_data( 'bloghash-styles', 'after' ),
			'template'  => $GLOBALS['bh_template'] ?? null,
			'filters'   => (object) ( $GLOBALS['bh_variant']['filters'] ?? array() ),
			'hooked'    => (object) array_map( 'array_values', $GLOBALS['bh_hooked'] ),
			'time'      => time(),
		);
		echo '<!--bloghash-facts ', wp_json_encode( $facts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PARTIAL_OUTPUT_ON_ERROR ), '-->';
	},
	0
);
