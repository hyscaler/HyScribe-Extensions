<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// One front end case of cases.php as a JSON line: the scripts and styles
// Firelight Lightbox registers and queues on wp_enqueue_scripts (relative
// to the plugin's URL, written %plugin_url% inside inline data), what its
// own wp_head and wp_footer callbacks print, and whether the core
// lightbox is taken off. Run in the PHP oracle: php front.php <case>

$lbx_cases           = require __DIR__ . '/cases.php';
$lbx_name            = $argv[1];
$GLOBALS['lbx_case'] = $lbx_cases[ $lbx_name ];

require '/var/www/html/wp-load.php';

do_action( 'wp_enqueue_scripts' );

$lbx_url = plugins_url( '/', 'easy-fancybox/easy-fancybox.php' );
function lbx_rel( $s ) {
	global $lbx_url;
	return is_string( $s ) ? str_replace( $lbx_url, '%plugin_url%', $s ) : $s;
}

// A handle of the plugin's: a file of its own, or one of the handles it
// names, which it registers with no file when no lightbox script is chosen.
function lbx_ours( $handle, $dep ) {
	global $lbx_url;
	return in_array( $handle, array( 'fancybox', 'fancybox-ie', 'jquery-fancybox' ), true ) || ( is_string( $dep->src ) && 0 === strpos( $dep->src, $lbx_url ) );
}

$lbx_out = array(
	'case'    => $lbx_name,
	'options' => (object) ( $GLOBALS['lbx_case']['options'] ?? array() ),
	'filters' => (object) ( $GLOBALS['lbx_case']['filters'] ?? array() ),
	'assets'  => array(),
	'queue'   => array(),
	'head'    => array(),
	'footer'  => array(),
);
foreach ( array( 'script' => wp_scripts(), 'style' => wp_styles() ) as $lbx_kind => $lbx_deps ) {
	foreach ( $lbx_deps->registered as $lbx_handle => $lbx_dep ) {
		if ( ! lbx_ours( $lbx_handle, $lbx_dep ) ) {
			continue;
		}
		$lbx_extra = array();
		foreach ( $lbx_dep->extra as $lbx_key => $lbx_value ) {
			$lbx_extra[ $lbx_key ] = is_array( $lbx_value ) ? array_map( 'lbx_rel', array_values( array_filter( $lbx_value, 'is_string' ) ) ) : lbx_rel( $lbx_value );
		}
		$lbx_out['assets'][] = array(
			'kind'   => $lbx_kind,
			'handle' => $lbx_handle,
			'src'    => lbx_rel( $lbx_dep->src ),
			'deps'   => $lbx_dep->deps,
			'ver'    => $lbx_dep->ver,
			'args'   => $lbx_dep->args,
			'extra'  => (object) $lbx_extra,
		);
	}
	foreach ( $lbx_deps->queue as $lbx_handle ) {
		if ( isset( $lbx_deps->registered[ $lbx_handle ] ) && lbx_ours( $lbx_handle, $lbx_deps->registered[ $lbx_handle ] ) ) {
			$lbx_out['queue'][] = $lbx_kind . ':' . $lbx_handle;
		}
	}
}

// The plugin's own wp_head and wp_footer closures (the pre-4.5 way).
global $wp_filter;
foreach ( array( 'wp_head' => 'head', 'wp_footer' => 'footer' ) as $lbx_hook => $lbx_key ) {
	if ( ! isset( $wp_filter[ $lbx_hook ] ) ) {
		continue;
	}
	foreach ( $wp_filter[ $lbx_hook ]->callbacks as $lbx_priority => $lbx_callbacks ) {
		foreach ( $lbx_callbacks as $lbx_callback ) {
			$lbx_fn = $lbx_callback['function'];
			if ( ! ( $lbx_fn instanceof Closure ) || false === strpos( ( new ReflectionFunction( $lbx_fn ) )->getFileName(), 'easy-fancybox' ) ) {
				continue;
			}
			ob_start();
			$lbx_fn();
			$lbx_out[ $lbx_key ][] = array(
				'priority' => $lbx_priority,
				'html'     => lbx_rel( ob_get_clean() ),
			);
		}
	}
}

$lbx_out['core_lightbox_off'] = false !== has_action( 'wp_enqueue_scripts', array( 'easyFancyBox', 'disable_core_lightbox_on_frontend' ) );
$lbx_out['theme_json_filter'] = false !== has_filter( 'wp_theme_json_data_user', array( 'easyFancyBox', 'hide_core_lightbox_in_editor' ) );

echo json_encode( $lbx_out, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "\n";
