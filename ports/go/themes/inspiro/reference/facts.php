<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh. X-INSP-Variant names a state of
// variants/*.php: theme mods added to the stored ones, options, post meta,
// comment cookies and filters, all answered by filters so that nothing is written. After a
// page Inspiro printed, it appends what the port asks of WordPress on it as
// a comment, <!--inspiro-facts {json}-->: the answer of every call of
// calls/*.list, once for the page and once for each post of the main query,
// and what the theme handed WordPress (its inline CSS, styles, scripts,
// classes, its head).

$insp_variants = array();
foreach ( glob( __DIR__ . '/inspiro/variants-*.php' ) as $insp_file ) {
	$insp_variants = array_merge( $insp_variants, require $insp_file );
}
$insp_name    = $_SERVER['HTTP_X_INSP_VARIANT'] ?? 'default';
$insp_variant = $insp_variants[ $insp_name ] ?? array();

add_filter(
	'option_theme_mods_inspiro',
	fn( $mods ) => array_merge( is_array( $mods ) ? $mods : array(), $GLOBALS['insp_variant']['mods'] ?? array() ),
	1
);
add_filter(
	'default_option_theme_mods_inspiro',
	fn( $mods ) => empty( $GLOBALS['insp_variant']['mods'] ) ? $mods : $GLOBALS['insp_variant']['mods'],
	1
);
// A returning commenter's cookies, set as a browser's before core reads them.
add_action(
	'sanitize_comment_cookies',
	function () {
		foreach ( $GLOBALS['insp_variant']['cookies'] ?? array() as $name => $value ) {
			$_COOKIE[ $name . '_' . COOKIEHASH ] = $value;
		}
	},
	1
);
foreach ( $insp_variant['options'] ?? array() as $insp_option => $insp_value ) {
	add_filter( "pre_option_$insp_option", fn() => $insp_value, 20 );
}
foreach ( $insp_variant['filters'] ?? array() as $insp_hook => $insp_value ) {
	add_filter( $insp_hook, fn() => $insp_value, 20 );
}
foreach ( $insp_variant['meta'] ?? array() as $insp_key => $insp_value ) {
	add_filter(
		'default_post_metadata',
		fn( $value, $id, $key, $single ) => $key === $insp_key ? ( $single ? $insp_value : array( $insp_value ) ) : $value,
		20,
		4
	);
}

// What would write: the fresh site's mods, the local copy of Google's fonts
// (and its download), the cron event that deletes it, and the resizing of
// images on request. No request leaves the oracle.
add_filter( 'pre_option_fresh_site', fn() => '0' );
add_filter( 'wptt_get_local_fonts_base_path', fn() => '/proc/inspiro-no-fonts' );
add_filter( 'wptt_get_local_fonts_base_url', fn() => 'http://127.0.0.1/no-fonts' );
add_filter( 'pre_http_request', fn() => new WP_Error( 'insp_offline', 'offline' ), 1 );
add_filter( 'pre_schedule_event', fn( $r, $event ) => 'delete_fonts_folder' === $event->hook ? false : $r, 1, 2 );
add_action( 'after_setup_theme', fn() => remove_filter( 'image_downsize', 'inspiro_media_downsize' ), 1000 );
// Inspiro keeps its category count in a transient: counted on each request
// instead, as the port does.
add_filter( 'pre_transient_inspiro_categories', fn() => count( get_categories( array( 'fields' => 'ids', 'hide_empty' => 1, 'number' => 2 ) ) ) );

// The template file WordPress picked, by its path in the theme.
add_filter(
	'template_include',
	function ( $template ) {
		$GLOBALS['insp_template'] = str_replace( get_template_directory() . '/', '', $template );
		return $template;
	},
	1000
);

// The body classes before Inspiro's filter.
add_filter(
	'body_class',
	function ( $classes ) {
		$GLOBALS['insp_core_body'] = $classes;
		return $classes;
	},
	-1000
);

// The head as wp_head() prints it.
add_action( 'wp_head', fn() => ob_start(), PHP_INT_MIN );
add_action(
	'wp_head',
	function () {
		$GLOBALS['insp_head'] = ob_get_contents();
		ob_end_flush();
	},
	PHP_INT_MAX
);

// One call of calls.list: what PHP answers.
function insp_fact( $kind, $name, $args ) {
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

function insp_facts( $scope ) {
	$out   = array();
	$lines = array();
	foreach ( glob( __DIR__ . '/inspiro/calls-*.list' ) as $file ) {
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
		$text = insp_expand( $c[3] ?? '', $scope );
		$args = '' !== $text ? json_decode( $text, true ) : array();
		$out[ $c[1] . ' ' . $c[2] . ' ' . $text ] = insp_fact( $c[1], $c[2], $args );
	}
	// The previous post's featured image, which single.php reads.
	if ( 'post' === $scope && is_single() ) {
		$previous = get_previous_post();
		if ( $previous ) {
			$thumb = get_post_thumbnail_id( $previous->ID );
			$out[ 'get get_post_thumbnail_id [' . $previous->ID . ']' ] = $thumb;
			$out[ 'get wp_get_attachment_image_src [' . wp_json_encode( $thumb ) . ',"inspiro-featured-image"]' ] = wp_get_attachment_image_src( $thumb, 'inspiro-featured-image' );
		}
	}
	// comment_form() as the host prints it for the theme, the title its one
	// argument: the form comments.php's arguments are put into.
	if ( 'post' === $scope && is_singular() ) {
		$args = array( 'title_reply' => 'Leave a Comment' );
		$out[ 'print comment_form [' . wp_json_encode( $args ) . ']' ] = insp_fact( 'print', 'comment_form', array( $args ) );
	}
	return $out;
}

// The arguments of a calls line with its tokens put in: "%id%" is the
// post's ID (post scope) or the queried object's (page scope), "%author%"
// the post's author's.
function insp_expand( $text, $scope ) {
	$id   = 'post' === $scope ? get_the_ID() : get_queried_object_id();
	$text = str_replace( '"%id%"', (string) (int) $id, $text );
	return str_replace( '"%author%"', wp_json_encode( get_the_author_meta( 'ID' ) ), $text );
}

add_action(
	'shutdown',
	function () {
		global $wp_query, $post;
		if ( ! did_action( 'wp_footer' ) || 'inspiro' !== get_template() ) {
			return;
		}
		$page  = insp_facts( 'page' );
		$posts = array();
		foreach ( $wp_query->posts as $p ) {
			$post = $p;
			setup_postdata( $p );
			$posts[] = array(
				'id'    => $p->ID,
				'facts' => insp_facts( 'post' ),
			);
		}
		wp_reset_postdata();
		$meta = array();
		$ids  = array_merge( array( get_queried_object_id() ), wp_list_pluck( $wp_query->posts, 'ID' ) );
		foreach ( array_unique( array_map( 'intval', $ids ) ) as $id ) {
			if ( $id > 0 ) {
				$meta[ $id ] = (object) ( get_post_meta( $id ) + array_map( fn( $v ) => array( $v ), $GLOBALS['insp_variant']['meta'] ?? array() ) );
			}
		}
		$styles  = wp_styles();
		$scripts = wp_scripts();
		$own     = fn( $h ) => str_starts_with( $h, 'inspiro' ) || 'wp-custom-header-vimeo' === $h;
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
		$fonts = $styles->registered['inspiro-google-fonts'] ?? null;
		$facts = array(
			'page'      => $page,
			'posts'     => $posts,
			'mods'      => get_option( 'theme_mods_inspiro', null ),
			'meta'      => (object) $meta,
			'body_core' => $GLOBALS['insp_core_body'] ?? null,
			'body'      => get_body_class(),
			'assets'    => $assets,
			'width'     => $GLOBALS['content_width'] ?? null,
			'features'  => $GLOBALS['_wp_theme_features'],
			'menus'     => get_registered_nav_menus(),
			'sidebars'  => array_values( $GLOBALS['wp_registered_sidebars'] ),
			'sizes'     => wp_get_additional_image_sizes(),
			'css'       => $styles->get_data( 'inspiro-style', 'after' ),
			'template'  => $GLOBALS['insp_template'] ?? null,
			'filters'   => (object) ( $GLOBALS['insp_variant']['filters'] ?? array() ),
			'time'      => time(),
			'head'      => $GLOBALS['insp_head'] ?? '',
			'fonts'     => $fonts ? $fonts->src : '',
		);
		echo '<!--inspiro-facts ', wp_json_encode( $facts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PARTIAL_OUTPUT_ON_ERROR ), '-->';
	},
	0
);
