<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The honeypot form-tag's markup in the settings state named as the
// argument, which states.php wrote before this process loaded: the
// state as JSON, the features the honeypot type is registered with, then
// for each form-tag of TAGS the form-tag as Contact Form 7 scans it,
// honeypot4cf7_form_tag_handler()'s markup and the inline styles it adds,
// as JSON, texts in hex. uniqid()'s ids read %uniq% and the time %time%.
// In the `defaults` state the first form-tag is printed again with
// filters on the three hooks the markup goes through, as state `filters`.

require __DIR__ . '/states.php';
require '/var/www/html/wp-load.php';

const TAGS = array(
	'[honeypot hp]',
	'[honeypot website id:hp-id class:extra class:x2 wrapper-id:wrap-1 wrapper-id:wrap-2 "Your website" "Second"]',
	'[honeypot hp2 validautocomplete:true move-inline-css:true nomessage:true]',
	'[honeypot hp3 timecheck_enabled:true timecheck_value:9]',
	'[honeypot hp4 timecheck_enabled:false nomessage:false validautocomplete:false move-inline-css:false]',
	'[honeypot hp5 ID:upper id:second class:bad! timecheck_enabled:on timecheck_value:x]',
	'[honeypot hp6 timecheck_enabled:0 nomessage:yes validautocomplete:1]',
);
$state = $argv[1];
$json  = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$manager = WPCF7_FormTagsManager::get_instance();
$features = array( 'name-attr', 'display-block', 'display-hidden', 'singular', 'selectable-values', 'multiple-controls-container', 'zero-controls-container', 'not-for-mail', 'do-not-store', 'file-uploading' );
echo "state\t$state\t", bin2hex( wp_json_encode_states( $states[ $state ] ) ), "\n";
echo "type\t$state\t", implode( ',', array_values( array_filter( $features, fn ( $f ) => $manager->tag_type_supports( 'honeypot', $f ) ) ) ), "\n";
$mask = static function ( $html ) {
	$html = preg_replace( '/wpcf7-[0-9a-f]{13}/', '%uniq%', $html );
	return preg_replace( '/(-time-start" value=")[0-9]+"/', '$1%time%"', $html );
};
$print = static function ( $state, $text ) use ( $manager, $json, $mask ) {
	$tag    = $manager->scan( $text )[0];
	$before = array_keys( wp_styles()->registered );
	$html   = honeypot4cf7_form_tag_handler( $tag );
	$inline = array();
	foreach ( array_diff( array_keys( wp_styles()->registered ), $before ) as $handle ) {
		$inline[ $mask( $handle ) ] = array( wp_styles()->registered[ $handle ]->src, in_array( $handle, wp_styles()->queue, true ), $mask( implode( "\n", (array) wp_styles()->get_data( $handle, 'after' ) ) ) );
	}
	$fields = array(
		'type' => $tag->type, 'basetype' => $tag->basetype, 'name' => $tag->name, 'options' => $tag->options,
		'raw_values' => $tag->raw_values, 'values' => $tag->values, 'labels' => $tag->labels, 'attr' => $tag->attr, 'content' => $tag->content,
	);
	echo "case\t$state\t", bin2hex( $text ), "\t", bin2hex( $json( $fields ) ), "\t", bin2hex( $mask( $html ) ), "\t", bin2hex( $json( (object) $inline ) ), "\n";
};
foreach ( TAGS as $text ) {
	$print( $state, $text );
}
if ( 'defaults' === $state ) {
	add_filter( 'wpcf7_honeypot_accessibility_message', fn ( $message ) => "[$message]" );
	add_filter( 'wpcf7_honeypot_container_css', fn ( $css ) => 'display:none;' );
	add_filter( 'wpcf7_honeypot_html_output', fn ( $html, $atts ) => $html . '<!-- ' . $atts['name'] . ' ' . $atts['css'] . ' ' . $atts['placeholder'] . ' -->', 10, 2 );
	$print( 'filters', TAGS[0] );
	$print( 'filters', TAGS[1] );
}
