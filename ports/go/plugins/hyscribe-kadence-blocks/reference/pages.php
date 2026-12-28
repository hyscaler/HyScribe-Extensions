<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The page oracle: Kadence Blocks 3.9.5 in PHP WordPress answers each
// document of a JSON lines file ({"id", "doc"}, "posts" its blocks refer
// to, put in the object cache only, "filters" answering a value and "rtl") as a page with that post content
// does: the head walk (frontend_css_parse()), then
// frontend_block_css()'s two inline styles, the scripts and styles the walk
// enqueued, the Google Fonts link and the FAQ schema of wp_head, then the
// rendered content (do_blocks()), what rendering enqueued and the footer's
// Google Fonts link. With --palette, each {"id", "option"} line answers the
// palette CSS wp_head prints at 8 when kadence_blocks_colors holds that
// option. One line of TSV a case, fields escaped as stripcslashes() reads
// them. KB_THEME names another theme to run under (its template and
// stylesheet options). Run in the oracle's container with the plugin in
// wp-content/plugins:
//   php reference/pages.php <pages.jsonl>
//   php reference/pages.php --palette <palettes.jsonl>
//   KB_THEME=kadence php reference/pages.php <pages.jsonl>
$_SERVER['HTTP_HOST']               = '127.0.0.1:8081';
$_SERVER['REQUEST_URI']             = '/';
$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'active_plugins[]=kadence-blocks/kadence-blocks.php';
if ( getenv( 'KB_THEME' ) ) {
	$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] .= '&template=' . getenv( 'KB_THEME' ) . '&stylesheet=' . getenv( 'KB_THEME' );
}
require '/var/www/html/wp-load.php';

function kb_page_field( $s ) {
	return addcslashes( (string) $s, "\\\t\n\r" );
}

function kb_page_out( $fields ) {
	echo implode( "\t", array_map( 'kb_page_field', $fields ) ), "\n";
}

if ( '--palette' === $argv[1] ) {
	$settings = new ReflectionMethod( 'Kadence_Blocks_Settings', 'get_color_palette_css' );
	$settings->setAccessible( true );
	foreach ( file( $argv[2], FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES ) as $line ) {
		$case   = json_decode( $line, true );
		$option = $case['option'];
		$stored = function () use ( $option ) {
			return $option;
		};
		add_filter( 'pre_option_kadence_blocks_colors', $stored );
		$css = $settings->invoke( Kadence_Blocks_Settings::get_instance() );
		remove_filter( 'pre_option_kadence_blocks_colors', $stored );
		kb_page_out( array( $case['id'], $css ? '<style id="kadence_blocks_palette_css">' . $css . '</style>' : '' ) );
	}
	exit;
}

// The handles registered and enqueued before any case.
do_action( 'wp_enqueue_scripts' );

$kb_base = array( wp_styles()->queue, wp_scripts()->queue );

function kb_page_reset() {
	global $kb_base;
	Kadence_Blocks_CSS::$styles        = array();
	Kadence_Blocks_CSS::$head_styles   = array();
	Kadence_Blocks_CSS::$custom_styles = array();
	$fonts = new ReflectionProperty( 'Kadence_Blocks_CSS', 'google_fonts' );
	$fonts->setAccessible( true );
	$fonts->setValue( null, array() );
	Kadence_Blocks_Google_Fonts::$gfonts        = array();
	Kadence_Blocks_Google_Fonts::$footer_gfonts = array();
	Kadence_Blocks_Frontend::$gfonts            = array();
	Kadence_Blocks_Frontend::$footer_gfonts     = array();
	Kadence_Blocks_Frontend::$faq_schema        = null;
	wp_styles()->queue  = $kb_base[0];
	wp_scripts()->queue = $kb_base[1];
	foreach ( array( 'kadence_blocks_css', 'kadence_blocks_custom_css' ) as $handle ) {
		wp_deregister_style( $handle );
	}
}

// The handles enqueued since the last call, styles then scripts.
function kb_page_queue() {
	global $kb_base;
	$out = array();
	foreach ( array( 'style' => wp_styles(), 'script' => wp_scripts() ) as $kind => $assets ) {
		foreach ( array_diff( $assets->queue, $kind === 'style' ? $kb_base[0] : $kb_base[1] ) as $handle ) {
			$out[] = $kind . ':' . $handle;
		}
		$kind === 'style' ? $kb_base[0] = $assets->queue : $kb_base[1] = $assets->queue;
	}
	return implode( ' ', $out );
}

function kb_page_inline( $handle ) {
	$after = wp_styles()->get_data( $handle, 'after' );
	return is_array( $after ) ? implode( "\n", $after ) : '';
}

function kb_page_print( $callback ) {
	ob_start();
	call_user_func( $callback );
	return ob_get_clean();
}

$frontend = Kadence_Blocks_Frontend::get_instance();
$fonts    = Kadence_Blocks_Google_Fonts::get_instance();
foreach ( file( $argv[1], FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES ) as $line ) {
	$case = json_decode( $line, true );
	kb_page_reset();
	$posts = isset( $case['posts'] ) ? $case['posts'] : array();
	foreach ( $posts as $post ) {
		wp_cache_set( $post['ID'], (object) array_merge( get_object_vars( new WP_Post( new stdClass() ) ), $post, array( 'filter' => 'raw' ) ), 'posts' );
	}
	$GLOBALS['wp_locale']->text_direction = empty( $case['rtl'] ) ? 'ltr' : 'rtl';
	$filters = isset( $case['filters'] ) ? $case['filters'] : array();
	foreach ( $filters as $hook => $value ) {
		add_filter( $hook, fn() => $value, 99 );
	}
	$saved = $kb_base;
	$frontend->frontend_css_parse( parse_blocks( $case['doc'] ) );
	Kadence_Blocks_CSS::get_instance()->frontend_block_css();
	$css    = kb_page_inline( 'kadence_blocks_css' );
	$custom = kb_page_inline( 'kadence_blocks_custom_css' );
	$queue  = kb_page_queue();
	$head   = kb_page_print( array( $fonts, 'frontend_gfonts' ) ) . kb_page_print( array( $frontend, 'frontend_gfonts' ) );
	$faq    = kb_page_print( array( $frontend, 'faq_schema' ) );
	$html   = do_blocks( $case['doc'] );
	$after  = kb_page_queue();
	$foot   = kb_page_print( array( $fonts, 'frontend_footer_gfonts' ) ) . kb_page_print( array( $frontend, 'frontend_footer_gfonts' ) );
	$kb_base = $saved;
	foreach ( $posts as $post ) {
		wp_cache_delete( $post['ID'], 'posts' );
	}
	foreach ( $filters as $hook => $value ) {
		remove_all_filters( $hook, 99 );
	}
	kb_page_out( array( $case['id'], $css, $custom, $queue, $head, $faq, $html, $after, $foot ) );
}
