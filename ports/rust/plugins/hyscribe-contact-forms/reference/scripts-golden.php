<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Contact Form 7's front end scripts and styles, as `wp_enqueue_scripts`
// leaves them for a visitor, into tests/golden/scripts.tsv: for each case
// (its filters set by `wpcf7_load_js`, `wpcf7_load_css` and
// `wpcf7_support_html5_fallback`), the plugin's scripts and styles as
// registered (handle, source below the plugin's folder, dependencies,
// version, and the footer group or the medium), the handles enqueued, the
// script translations' domain, the inline script before `contact-form-7`
// in hex, then the script tags wp_print_head_scripts() and
// wp_print_footer_scripts() print, in hex (the late styles the footer
// also prints left out). Last, json_encode() of a few strings as
// wp_json_encode() writes them with no flags. Writes nothing.

$_SERVER['REQUEST_URI'] = '/?page_id=2';
require '/var/www/html/wp-load.php';

$plugin = plugins_url( '/', WPCF7_PLUGIN_BASENAME );
$cases = array(
	'default' => array(),
	'no-js' => array( 'wpcf7_load_js' => false ),
	'no-css' => array( 'wpcf7_load_css' => false ),
	'fallback' => array( 'wpcf7_support_html5_fallback' => true ),
	'fallback-no-js' => array( 'wpcf7_support_html5_fallback' => true, 'wpcf7_load_js' => false ),
);
$ours = static function ( $dependency ) use ( $plugin ) {
	return $dependency->src && 0 === strpos( $dependency->src, $plugin );
};
foreach ( $cases as $name => $filters ) {
	$GLOBALS['wp_scripts'] = null;
	$GLOBALS['wp_styles'] = null;
	$callbacks = array();
	foreach ( $filters as $hook => $value ) {
		$callbacks[ $hook ] = static function () use ( $value ) {
			return $value;
		};
		add_filter( $hook, $callbacks[ $hook ], 99 );
	}
	do_action( 'wp_enqueue_scripts' );
	foreach ( array( 'script' => wp_scripts(), 'style' => wp_styles() ) as $kind => $deps ) {
		foreach ( $deps->registered as $handle => $dependency ) {
			if ( ! $ours( $dependency ) ) {
				continue;
			}
			$placement = 'script' === $kind ? ( 1 === $deps->get_data( $handle, 'group' ) ? 'true' : 'false' ) : $dependency->args;
			echo "registered\t$name\t$kind\t$handle\t", substr( $dependency->src, strlen( $plugin ) ), "\t", implode( ',', $dependency->deps ), "\t", $dependency->ver, "\t", $placement, "\n";
		}
		$queue = array_values( array_filter( $deps->queue, static fn ( $handle ) => isset( $deps->registered[ $handle ] ) && $ours( $deps->registered[ $handle ] ) ) );
		echo "enqueued\t$name\t$kind\t", implode( ',', $queue ), "\n";
	}
	$script = wp_scripts()->registered['contact-form-7'];
	echo "translations\t$name\t", $script->textdomain, "\t", (string) $script->translations_path, "\n";
	$before = wp_scripts()->get_data( 'contact-form-7', 'before' );
	echo "inline\t$name\t", bin2hex( is_array( $before ) ? implode( "\n", array_filter( $before ) ) : '' ), "\n";
	ob_start();
	wp_print_head_scripts();
	$head = ob_get_clean();
	ob_start();
	wp_print_footer_scripts();
	$footer = ob_get_clean();
	$tags = static function ( $html ) {
		preg_match_all( '#<script\b.*?</script>\n#s', $html, $found );
		return bin2hex( implode( '', $found[0] ) );
	};
	echo "printed\t$name\t", $tags( $head ), "\t", $tags( $footer ), "\n";
	foreach ( $callbacks as $hook => $callback ) {
		remove_filter( $hook, $callback, 99 );
	}
}
$strings = array( 'http://example.test/wp-json/', 'a"b\\c', "\x08\x0c\n\r\t\x01\x1f\x7f", "caf\u{e9} \u{1f600}", "\u{2028}" );
foreach ( $strings as $text ) {
	echo "json\t", bin2hex( $text ), "\t", bin2hex( wp_json_encode( $text ) ), "\n";
}
