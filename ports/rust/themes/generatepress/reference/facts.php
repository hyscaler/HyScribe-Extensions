<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for reference/golden.sh: where the template loader has
// picked one of GeneratePress's templates, the answers of the host tags the
// port asks are written to /tmp/gp-facts, one line each,
// fact<TAB>kind<TAB>name<TAB>args<TAB>value, kind `is`, `get`, `print`,
// `option` or `printed`; arguments and values as tokens: b1, b0, n, i<int>,
// s<hex>. Those of the loop are its first post's. The `generate_settings`
// a request's `_gp` option gives (JSON) are set by filter, and the
// `generate_spacing_settings` of `_gps`. It only reads.
$gp_facts   = array();
$gp_options = array();
if ( isset( $_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] ) ) {
	parse_str( $_SERVER['HTTP_X_HYSCRIBE_OPTIONS'], $gp_options );
}
function gp_token( $value ) {
	if ( is_bool( $value ) ) {
		return $value ? 'b1' : 'b0';
	}
	if ( is_int( $value ) ) {
		return 'i' . $value;
	}
	if ( null === $value ) {
		return 'n';
	}
	if ( is_array( $value ) ) {
		$value = wp_json_encode( $value );
	}
	return 's' . bin2hex( (string) $value );
}
// An argument that is an array is its JSON as j<hex>, as it crosses.
function gp_arg( $value ) {
	return is_array( $value ) ? 'j' . bin2hex( wp_json_encode( $value ) ) : gp_token( $value );
}
function gp_fact( $kind, $name, $args, $value ) {
	$GLOBALS['gp_facts'][] = implode( "\t", array( 'fact', $kind, $name, implode( ',', array_map( 'gp_arg', $args ) ), gp_token( $value ) ) );
}
// The URLs the theme escapes, as esc_url() answers them.
function gp_urls( $urls ) {
	foreach ( $urls as $url ) {
		gp_fact( 'get', 'esc_url', array( $url ), esc_url( $url ) );
	}
}
function gp_calls( $kind, $calls ) {
	foreach ( $calls as $call ) {
		$tag = array_shift( $call );
		gp_fact( $kind, $tag, $call, 'is' === $kind ? (bool) call_user_func_array( $tag, $call ) : call_user_func_array( $tag, $call ) );
	}
}
function gp_printed( $calls ) {
	foreach ( $calls as $call ) {
		$tag = array_shift( $call );
		ob_start();
		call_user_func_array( $tag, $call );
		gp_fact( 'print', $tag, $call, ob_get_clean() );
	}
}
// Settings over the stored ones, as the Customizer would save them.
if ( ! empty( $gp_options['_gp'] ) ) {
	$gp_set = json_decode( $gp_options['_gp'], true );
	add_filter( 'option_generate_settings', fn( $stored ) => array_merge( (array) $stored, $gp_set ) );
	add_filter( 'default_option_generate_settings', fn() => $gp_set );
}
// Filters a variant adds, `_f` a JSON object of hook and answer, as other
// plugins would add them; the test adds the same.
if ( ! empty( $gp_options['_f'] ) ) {
	foreach ( json_decode( $gp_options['_f'], true ) as $gp_hook => $gp_answer ) {
		add_filter( $gp_hook, fn() => $gp_answer, 1000 );
	}
}
if ( ! empty( $gp_options['_gps'] ) ) {
	$gp_spacing = json_decode( $gp_options['_gps'], true );
	add_filter( 'option_generate_spacing_settings', fn( $stored ) => array_merge( (array) $stored, $gp_spacing ) );
	add_filter( 'default_option_generate_spacing_settings', fn() => $gp_spacing );
}
// A right to left site where a variant's `_rtl` is set.
if ( ! empty( $gp_options['_rtl'] ) ) {
	add_action(
		'after_setup_theme',
		function () {
			$GLOBALS['wp_locale']->text_direction = 'rtl';
		},
		0
	);
}
// No cached CSS, so each variant's CSS is made from its own settings.
add_filter( 'pre_option_generate_dynamic_css_output', fn() => '' );
// A current install: GeneratePress's upgrade routine, which the port does
// not carry, finds nothing to migrate.
add_filter( 'pre_option_generate_db_version', fn() => GENERATE_VERSION );
add_filter(
	'template_include',
	function ( $template ) {
		if ( 0 !== strpos( $template, get_template_directory() . '/' ) ) {
			return $template;
		}
		gp_calls( 'is', array( array( 'is_singular' ), array( 'is_single' ), array( 'is_page' ), array( 'is_front_page' ), array( 'is_home' ), array( 'is_search' ), array( 'is_archive' ), array( 'is_category' ), array( 'is_tag' ), array( 'is_author' ), array( 'is_attachment' ), array( 'is_404' ), array( 'is_tax' ), array( 'is_rtl' ), array( 'has_nav_menu', 'primary' ) ) );
		foreach ( array( 'sidebar-1', 'sidebar-2', 'header', 'footer-1', 'footer-2', 'footer-3', 'footer-4', 'footer-5', 'footer-bar', 'top-bar' ) as $area ) {
			gp_fact( 'is', 'is_active_sidebar', array( $area ), is_active_sidebar( $area ) );
		}
		foreach ( array( 'thread_comments', 'page_for_posts', 'date_format', 'time_format' ) as $name ) {
			gp_fact( 'option', $name, array(), get_option( $name ) );
		}
		gp_calls( 'get', array( array( 'get_bloginfo', 'name' ), array( 'get_bloginfo', 'description' ), array( 'get_bloginfo', 'description', 'display' ), array( 'get_bloginfo', 'name', 'display' ), array( 'get_search_query' ), array( 'home_url', '/', null ), array( 'admin_url', 'post-new.php', null ) ) );
		gp_urls( array( home_url( '/' ), admin_url( 'post-new.php' ) ) );
		gp_printed( array( array( 'language_attributes' ), array( 'bloginfo', 'charset' ), array( 'body_class' ), array( 'the_archive_description' ), array( 'wp_body_open' ), array( 'next_posts_link', 'Older posts' ), array( 'previous_posts_link', 'Newer posts' ) ) );
		// The archive title as the host prints it, without the theme's filter.
		remove_filter( 'get_the_archive_title', 'generate_filter_the_archive_title' );
		gp_printed( array( array( 'the_archive_title' ) ) );
		add_filter( 'get_the_archive_title', 'generate_filter_the_archive_title' );
		gp_fact( 'get', 'get_avatar_url', array( get_queried_object_id(), array( 'size' => 50 ) ), get_avatar_url( get_queried_object_id(), array( 'size' => 50 ) ) );
		gp_fact( 'get', 'get_avatar_url', array( get_queried_object_id(), array( 'size' => 100 ) ), get_avatar_url( get_queried_object_id(), array( 'size' => 100 ) ) );
		gp_fact( 'option', 'show_avatars', array(), get_option( 'show_avatars' ) );
		// The published pages the fallback menu lists, and their links.
		$pages = array();
		foreach ( get_pages( array( 'sort_column' => 'menu_order, post_title', 'hierarchical' => 0 ) ) as $page ) {
			$pages[] = array( $page->ID, $page->post_parent, $page->post_title );
			gp_fact( 'get', 'get_permalink', array( $page->ID ), get_permalink( $page ) );
		}
		gp_fact( 'printed', 'pages', array(), $pages );
		gp_fact( 'check', 'template', array(), substr( $template, strlen( get_template_directory() . '/' ) ) );
		gp_fact( 'check', 'time', array(), time() );
		global $_wp_theme_features, $wp_registered_sidebars;
		gp_fact( 'printed', 'supports', array(), $_wp_theme_features );
		gp_fact( 'printed', 'sidebars', array(), array_values( $wp_registered_sidebars ) );
		gp_fact( 'printed', 'menus', array(), get_registered_nav_menus() );
		gp_fact( 'printed', 'editor_styles', array(), $GLOBALS['editor_styles'] ?? array() );
		global $wp_query;
		gp_fact( 'get', 'max_num_pages', array(), (int) $wp_query->max_num_pages );
		gp_fact( 'get', 'get_queried_object_id', array(), get_queried_object_id() );
		$GLOBALS['gp_template'] = true;
		return $template;
	},
	PHP_INT_MAX
);
add_action(
	'the_post',
	function ( $post, $query ) {
		static $done = false;
		if ( $done || empty( $GLOBALS['gp_template'] ) || ! $query->is_main_query() ) {
			return;
		}
		$done = true;
		gp_calls( 'is', array( array( 'has_post_thumbnail' ), array( 'comments_open' ), array( 'pings_open' ), array( 'have_comments' ) ) );
		gp_fact( 'is', 'post_type_supports', array(), post_type_supports( get_post_type(), 'author' ) );
		gp_fact( 'is', 'post_type_supports', array( get_post_type(), 'comments' ), post_type_supports( get_post_type(), 'comments' ) );
		gp_calls( 'get', array( array( 'get_the_ID' ), array( 'get_post_type' ), array( 'get_comments_number' ), array( 'get_the_title' ), array( 'get_permalink' ), array( 'get_the_date', 'c' ), array( 'get_the_date' ), array( 'get_the_author' ), array( 'get_the_author_meta', 'ID' ), array( 'get_the_category_list', ', ' ), array( 'get_the_tag_list', '', ', ' ) ) );
		$id     = get_the_ID();
		$author = (int) get_the_author_meta( 'ID' );
		gp_fact( 'get', 'get_author_posts_url', array(), get_author_posts_url( $author ) );
		gp_fact( 'get', 'get_author_posts_url', array( $author ), get_author_posts_url( $author ) );
		gp_fact( 'get', 'get_post_field', array( 'post_password', $id ), get_post_field( 'post_password', $id ) );
		gp_fact( 'get', 'get_post_field', array( 'post_content', $id ), get_post_field( 'post_content', $id ) );
		gp_urls( array( get_permalink(), get_author_posts_url( $author ), get_permalink() . '#respond', get_permalink() . '#comments', get_comments_link() ) );
		// The post's row, its meta the theme reads and the dates of its time tags.
		$post = get_post();
		gp_fact( 'printed', 'post', array(), array( $id, $post->post_type, $post->post_status, $post->post_parent, $post->post_title, $post->post_date_gmt, $post->post_modified_gmt ) );
		foreach ( array( '_generate-footer-widget-meta', '_generate-disable-headline', '_generate-sidebar-layout-meta', '_generate-full-width-content' ) as $key ) {
			gp_fact( 'meta', $key, array( $id ), get_post_meta( $id, $key, true ) );
		}
		foreach ( array( array( $post->post_modified_gmt, 'c' ), array( $post->post_modified_gmt, get_option( 'date_format' ) ), array( $post->post_date_gmt, get_option( 'time_format' ) ) ) as $date ) {
			gp_fact( 'date', $date[1], array( $date[0] ), get_date_from_gmt( $date[0], $date[1] ) );
		}
		$title = generate_get_the_title_parameters();
		gp_printed( array( array( 'post_class' ), array( 'the_excerpt' ), array( 'the_content' ), array( 'the_title', $title['before'], $title['after'] ) ) );
		// The theme's filters over fixed input, as the test calls them.
		gp_fact( 'filter', 'excerpt_more', array(), apply_filters( 'excerpt_more', ' [&hellip;]' ) );
		gp_fact( 'filter', 'the_content_more_link', array(), apply_filters( 'the_content_more_link', '<a class="more-link">More</a>', 'More' ) );
		$parent = (object) array( 'classes' => array( 'menu-item', 'menu-item-has-children' ) );
		$leaf   = (object) array( 'classes' => array( 'menu-item' ) );
		foreach ( array( 'primary', 'other' ) as $location ) {
			$menu = (object) array( 'theme_location' => $location, 'container_class' => 'main-nav' );
			foreach ( array( 0, 1 ) as $depth ) {
				gp_fact( 'filter', 'nav_menu_item_title', array( $location, $depth ), apply_filters( 'nav_menu_item_title', 'Item', $parent, $menu, $depth ) );
			}
			gp_fact( 'filter', 'nav_menu_link_attributes', array( $location ), apply_filters( 'nav_menu_link_attributes', array( 'href' => '#' ), $parent, $menu, 0 ) );
		}
		$other = (object) array( 'theme_location' => 'primary', 'container_class' => 'other' );
		gp_fact( 'filter', 'nav_menu_item_title', array( 'other-container', 0 ), apply_filters( 'nav_menu_item_title', 'Item', $parent, $other, 0 ) );
		gp_fact( 'filter', 'nav_menu_item_title', array( 'leaf', 0 ), apply_filters( 'nav_menu_item_title', 'Item', $leaf, (object) array( 'theme_location' => 'primary', 'container_class' => 'main-nav' ), 0 ) );
		gp_fact( 'filter', 'nav_menu_link_attributes', array( 'other-container' ), apply_filters( 'nav_menu_link_attributes', array( 'href' => '#' ), $parent, $other, 0 ) );
		gp_fact( 'filter', 'navigation_markup_template', array(), apply_filters( 'navigation_markup_template', '<nav class="navigation %1$s">%3$s</nav>', 'pagination' ) );
		gp_fact( 'filter', 'img_caption_shortcode_width', array(), apply_filters( 'img_caption_shortcode_width', 310, array(), '' ) );
		if ( is_singular() ) {
			gp_fact( 'filter', 'post_class', array(), apply_filters( 'post_class', array( 'post', 'hentry', 'x' ), array(), get_the_ID() ) );
		}
	},
	10,
	2
);
// The featured image as the page printed it: printing it again would
// count it twice for lazy loading.
add_filter(
	'post_thumbnail_html',
	function ( $html, $post, $thumbnail, $size, $attr ) {
		gp_fact( 'print', 'the_post_thumbnail', array( $size, is_array( $attr ) ? $attr : array() ), $html );
		return $html;
	},
	PHP_INT_MAX,
	5
);
// have_comments() answers once comments_template() has queried them.
add_filter(
	'comments_template',
	function ( $file ) {
		gp_calls( 'is', array( array( 'have_comments' ) ) );
		return $file;
	}
);
add_action(
	'shutdown',
	function () {
		if ( ! empty( $GLOBALS['gp_template'] ) ) {
			file_put_contents( '/tmp/gp-facts', implode( "\n", $GLOBALS['gp_facts'] ) . "\n" );
		}
	},
	0
);
// What wp_head() and wp_footer() print is the host's, which reference/cut.py
// cuts out by these marks; the theme's own callbacks on them print again
// here, as facts of kind `printed`.
add_action( 'wp_head', fn() => print( '<!--gp:wp_head-->' ), PHP_INT_MIN );
add_action( 'wp_footer', fn() => print( '<!--gp:wp_footer-->' ), PHP_INT_MIN );
add_action(
	'wp_head',
	function () {
		foreach ( array( 'generate_add_viewport', 'generate_pingback_header' ) as $callback ) {
			ob_start();
			$callback();
			gp_fact( 'printed', $callback, array(), ob_get_clean() );
		}
		gp_fact( 'printed', 'generate-style-inline-css', array(), wp_styles()->get_data( 'generate-style', 'after' ) );
		// The theme's queued styles and scripts, and comment-reply: kind,
		// handle, file in the theme, version, inline data before.
		$queued = array();
		foreach ( array( 'style' => wp_styles(), 'script' => wp_scripts() ) as $kind => $deps ) {
			foreach ( $deps->queue as $handle ) {
				$item = $deps->registered[ $handle ] ?? null;
				$at   = $item ? strpos( (string) $item->src, '/themes/generatepress/' ) : false;
				if ( false === $at && 'comment-reply' !== $handle ) {
					continue;
				}
				$file     = false === $at ? '' : substr( $item->src, $at + strlen( '/themes/generatepress/' ) );
				$queued[] = array( $kind, $handle, $file, (string) $item->ver, $deps->get_data( $handle, 'before' ) );
			}
		}
		gp_fact( 'printed', 'queued', array(), $queued );
	},
	PHP_INT_MAX
);
add_action(
	'wp_footer',
	function () {
		// How often each of the theme's actions ran on the page.
		$did = array();
		foreach ( array(
			'generate_after_archive_description',
			'generate_after_archive_title',
			'generate_after_content',
			'generate_after_do_template_part',
			'generate_after_entry_content',
			'generate_after_entry_header',
			'generate_after_entry_title',
			'generate_after_footer',
			'generate_after_footer_content',
			'generate_after_footer_widgets',
			'generate_after_header',
			'generate_after_header_content',
			'generate_after_left_sidebar_content',
			'generate_after_logo',
			'generate_after_loop',
			'generate_after_main_content',
			'generate_after_mobile_menu_button',
			'generate_after_navigation',
			'generate_after_page_title',
			'generate_after_primary_content_area',
			'generate_after_primary_menu',
			'generate_after_right_sidebar_content',
			'generate_archive_title',
			'generate_before_archive_title',
			'generate_before_comments',
			'generate_before_comments_container',
			'generate_before_content',
			'generate_before_copyright',
			'generate_before_do_template_part',
			'generate_before_footer',
			'generate_before_footer_content',
			'generate_before_header',
			'generate_before_header_content',
			'generate_before_left_sidebar_content',
			'generate_before_logo',
			'generate_before_loop',
			'generate_before_main_content',
			'generate_before_navigation',
			'generate_before_right_sidebar_content',
			'generate_below_comments_title',
			'generate_credits',
			'generate_footer',
			'generate_header',
			'generate_inside_comments',
			'generate_inside_container',
			'generate_inside_mobile_menu',
			'generate_inside_mobile_menu_bar',
			'generate_inside_mobile_menu_control_wrapper',
			'generate_inside_navigation',
			'generate_inside_search_modal',
			'generate_inside_search_modal_form',
			'generate_inside_site_container',
			'generate_menu_bar_items',
			'generate_paging_navigation',
			'generate_post_meta_items',
		) as $hook ) {
			$did[ $hook ] = did_action( $hook );
		}
		gp_fact( 'printed', 'did', array(), wp_json_encode( $did ) );
		foreach ( array( 'generate_do_a11y_scripts', 'generate_clone_sidebar_navigation', 'generate_do_search_modal' ) as $callback ) {
			ob_start();
			function_exists( $callback ) && $callback();
			gp_fact( 'printed', $callback, array(), ob_get_clean() );
		}
		print( '<!--/gp:wp_footer-->' );
	},
	PHP_INT_MAX
);
