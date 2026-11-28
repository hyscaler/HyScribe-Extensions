<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for reference/golden.sh: where the template loader has
// picked one of Twenty Twenty-One's templates, the answers of the template
// tags the port branches on are written to /tmp/tt1-facts, one line each,
// fact<TAB>kind<TAB>name<TAB>args<TAB>value, kind `is`, `get`, `print`,
// `mod` or `option`; arguments and values as tokens: b1, b0, n, i<int>,
// s<hex>. Those of the loop are its first post's, `have_comments` is asked
// where comments_template() has queried them. The theme mods a request's
// `_mods` option names are set by filter. It only reads.
$tt1_facts   = array();
$tt1_options = array();
if ( isset( $_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] ) ) {
	parse_str( $_SERVER['HTTP_X_HYSCRIBE_OPTIONS'], $tt1_options );
}
function tt1_token( $value ) {
	if ( is_bool( $value ) ) {
		return $value ? 'b1' : 'b0';
	}
	if ( is_int( $value ) ) {
		return 'i' . $value;
	}
	if ( null === $value ) {
		return 'n';
	}
	return 's' . bin2hex( (string) $value );
}
function tt1_fact( $kind, $name, $args, $value ) {
	$GLOBALS['tt1_facts'][] = implode( "\t", array( 'fact', $kind, $name, implode( ',', array_map( 'tt1_token', $args ) ), tt1_token( $value ) ) );
}
function tt1_is( $names ) {
	foreach ( $names as $name => $args ) {
		$tag = is_int( $name ) ? $args : $name;
		tt1_fact( 'is', $tag, array(), (bool) call_user_func_array( $tag, is_int( $name ) ? array() : $args ) );
	}
}
function tt1_calls( $kind, $calls ) {
	foreach ( $calls as $call ) {
		$tag = array_shift( $call );
		tt1_fact( $kind, $tag, $call, call_user_func_array( $tag, $call ) );
	}
}
// Tags that print, as `print` facts of what they printed.
function tt1_printed( $calls ) {
	foreach ( $calls as $call ) {
		$tag = array_shift( $call );
		ob_start();
		call_user_func_array( $tag, $call );
		tt1_fact( 'print', $tag, $call, ob_get_clean() );
	}
}
if ( ! empty( $tt1_options['_mods'] ) ) {
	foreach ( explode( ',', $tt1_options['_mods'] ) as $tt1_mod ) {
		list( $tt1_name, $tt1_value ) = explode( ':', $tt1_mod, 2 );
		$tt1_value = 's' === $tt1_value[0] ? substr( $tt1_value, 1 ) : 'b1' === $tt1_value;
		add_filter( "theme_mod_$tt1_name", fn() => $tt1_value );
	}
}
add_filter(
	'template_include',
	function ( $template ) {
		if ( 0 !== strpos( $template, get_template_directory() . '/' ) ) {
			return $template;
		}
		tt1_is( array( 'is_singular', 'is_single', 'is_front_page', 'is_paged', 'is_home', 'is_search', 'is_attachment', 'is_rtl', 'is_admin', 'has_custom_logo', 'is_customize_preview', 'wp_is_json_request', 'has_nav_menu' => array( 'primary' ), 'is_active_sidebar' => array( 'sidebar-1' ) ) );
		tt1_fact( 'check', 'has_nav_menu', array( 'footer' ), has_nav_menu( 'footer' ) );
		$mods = array( 'display_title_and_tagline' => true, 'display_excerpt_or_full_post' => 'excerpt', 'background_color' => 'D1E4DD', 'respect_user_color_preference' => false );
		foreach ( $mods as $name => $default ) {
			tt1_fact( 'mod', $name, array(), get_theme_mod( $name, $default ) );
		}
		foreach ( array( 'show_avatars', 'thread_comments' ) as $name ) {
			tt1_fact( 'option', $name, array(), get_option( $name ) );
		}
		tt1_calls( 'print', array( array( 'get_bloginfo', 'name' ), array( 'get_bloginfo', 'description', 'display' ), array( 'single_post_title', '', false ), array( 'get_the_archive_description' ) ) );
		tt1_calls( 'get', array( array( 'get_query_var', 'order', 'DESC' ) ) );
		tt1_calls( 'print', array( array( 'home_url', '/' ), array( 'esc_url', home_url( '/' ) ), array( 'get_search_query', false ), array( 'get_search_query' ), array( 'wp_get_list_item_separator' ) ) );
		tt1_printed( array( array( 'language_attributes' ), array( 'bloginfo', 'charset' ), array( 'body_class' ), array( 'bloginfo', 'name' ), array( 'single_post_title' ), array( 'the_archive_title', '<h1 class="page-title">', '</h1>' ), array( 'the_privacy_policy_link', '<div class="privacy-policy">', '</div>' ) ) );
		tt1_fact( 'check', 'template', array(), substr( $template, strlen( get_template_directory() . '/' ) ) );
		global $wp_query;
		tt1_fact( 'get', 'found_posts', array(), (int) $wp_query->found_posts );
		tt1_fact( 'get', 'max_num_pages', array(), (int) $wp_query->max_num_pages );
		tt1_fact( 'check', 'post_count', array(), (int) $wp_query->post_count );
		$GLOBALS['tt1_template'] = true;
		return $template;
	},
	PHP_INT_MAX
);
add_action(
	'the_post',
	function ( $post, $query ) {
		static $done = false;
		if ( $done || empty( $GLOBALS['tt1_template'] ) || ! $query->is_main_query() ) {
			return;
		}
		$done = true;
		tt1_is( array( 'is_sticky', 'post_password_required', 'has_post_thumbnail', 'comments_open', 'pings_open', 'has_category', 'has_tag' ) );
		tt1_fact( 'is', 'post_type_supports', array(), post_type_supports( get_post_type(), 'author' ) );
		tt1_calls( 'get', array( array( 'get_post_format' ), array( 'get_post_type' ), array( 'get_comments_number' ), array( 'get_post_thumbnail_id' ) ) );
		tt1_calls( 'print', array( array( 'get_the_author_meta', 'description' ), array( 'get_edit_post_link' ), array( 'get_the_category_list', ', ' ), array( 'get_the_tag_list', '', ', ' ), array( 'wp_get_attachment_caption', get_post_thumbnail_id() ) ) );
		$link = '<h2 class="entry-title default-max-width"><a href="' . esc_url( get_permalink() ) . '">';
		tt1_calls( 'get', array( array( 'get_the_ID' ), array( 'get_the_author_meta', 'ID' ) ) );
		tt1_calls( 'print', array( array( 'get_the_title' ), array( 'get_permalink' ), array( 'esc_url', get_permalink() ), array( 'get_the_date', 'Y-m-d\TH:i:sP' ), array( 'get_the_date' ), array( 'get_the_author' ), array( 'get_author_posts_url', get_the_author_meta( 'ID' ) ), array( 'esc_url', get_author_posts_url( get_the_author_meta( 'ID' ) ) ) ) );
		tt1_printed( array( array( 'post_class' ), array( 'the_permalink' ), array( 'the_title', '<h1 class="entry-title">', '</h1>' ), array( 'the_title', '<h1 class="entry-title default-max-width">', '</h1>' ), array( 'the_title', $link, '</a></h2>' ) ) );
	},
	10,
	2
);
add_filter(
	'comments_template',
	function ( $file ) {
		tt1_is( array( 'have_comments' ) );
		// locate_template() joins the theme's path and '/comments.php' with a slash.
		tt1_fact( 'get', 'comments_template', array(), ltrim( substr( $file, strlen( get_template_directory() ) ), '/' ) );
		return $file;
	}
);
add_action(
	'shutdown',
	function () {
		if ( ! empty( $GLOBALS['tt1_template'] ) ) {
			file_put_contents( '/tmp/tt1-facts', implode( "\n", $GLOBALS['tt1_facts'] ) . "\n" );
		}
	},
	0
);
// What wp_head() and wp_footer() print is the host's, which reference/cut.py
// cuts out of the page by these marks; the theme's own callbacks on them
// print again here, as facts of kind `printed`.
add_action( 'wp_head', fn() => print( '<!--tt1:wp_head-->' ), PHP_INT_MIN );
add_action( 'wp_footer', fn() => print( '<!--tt1:wp_footer-->' ), PHP_INT_MIN );
add_action(
	'wp_head',
	function () {
		ob_start();
		twenty_twenty_one_pingback_header();
		tt1_fact( 'printed', 'twenty_twenty_one_pingback_header', array(), ob_get_clean() );
	},
	PHP_INT_MAX
);
add_action(
	'wp_footer',
	function () {
		$switch = ( new ReflectionClass( 'Twenty_Twenty_One_Dark_Mode' ) )->newInstanceWithoutConstructor();
		ob_start();
		twenty_twenty_one_supports_js();
		tt1_fact( 'printed', 'twenty_twenty_one_supports_js', array(), ob_get_clean() );
		ob_start();
		$switch->the_switch();
		tt1_fact( 'printed', 'the_switch', array(), ob_get_clean() );
		print( '<!--/tt1:wp_footer-->' );
	},
	PHP_INT_MAX
);
