<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Advanced Editor Tools 5.10.1 answers, as TSV, in the oracle with
// oracle.php active. `filters <state>`: the editor's filters as the edit post
// screen fires them for the editors `content`, `classic-block` and `other`,
// each row the state, editor, hook, input and output as JSON. `migrate
// <state>`: the options after the plugin loaded in the admin, where
// `update_settings()` runs. The options are removed after each.

ini_set( 'display_errors', '0' );
$mode = $argv[1] ?? '';
if ( 'migrate' === $mode ) {
	define( 'WP_ADMIN', true );
}
require '/var/www/html/wp-load.php';

const TADV_OPTIONS = array( 'tadv_settings', 'tadv_admin_settings', 'tadv_version', 'tadv_options', 'tadv_toolbars', 'tadv_plugins', 'tadv_btns1', 'tadv_btns2', 'tadv_btns3', 'tadv_btns4', 'tadv_allbtns' );

// The site's address is written as %site%, as it differs with the oracle's port.
function tadv_json( $value ) {
	return str_replace( get_option( 'siteurl' ), '%site%', wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) );
}

function tadv_clean() {
	foreach ( TADV_OPTIONS as $name ) {
		delete_option( $name );
	}
}

if ( 'filters' === $mode ) {
	require_once ABSPATH . 'wp-admin/includes/class-wp-screen.php';
	require_once ABSPATH . 'wp-admin/includes/screen.php';
	set_current_screen( 'post' );
	$state = $argv[2];
	$rows  = array(
		array( 'mce_buttons', array( 'formatselect', 'bold', 'italic', 'bullist', 'numlist', 'blockquote', 'alignleft', 'aligncenter', 'alignright', 'link', 'unlink', 'wp_more', 'spellchecker', 'wp_adv', 'dfw' ) ),
		array( 'mce_buttons', array() ),
		array( 'mce_buttons', array( 'custom_one', 'bold', 'custom_two' ) ),
		array( 'mce_buttons_2', array( 'strikethrough', 'hr', 'forecolor', 'pastetext', 'removeformat', 'charmap', 'outdent', 'indent', 'undo', 'redo', 'wp_help' ) ),
		array( 'mce_buttons_3', array() ),
		array( 'mce_buttons_3', array( 'custom_three', 'table' ) ),
		array( 'mce_buttons_4', array() ),
		array( 'mce_buttons_4', array( 'custom_four' ) ),
		array( 'mce_external_plugins', array() ),
		array( 'mce_external_plugins', array( 'custom' => 'http://example.org/custom.js', 'table' => 'http://example.org/table.js' ) ),
		array( 'tiny_mce_plugins', array( 'charmap', 'colorpicker', 'hr', 'lists', 'media', 'paste', 'tabfocus', 'textcolor', 'fullscreen', 'wordpress', 'wpautoresize', 'wpeditimage', 'wpemoji', 'wpgallery', 'wplink', 'wpdialogs', 'wptextpattern', 'wpview' ) ),
		array( 'tiny_mce_plugins', array( 'image', 'directionality' ) ),
		array( 'tiny_mce_before_init', array() ),
		array( 'tiny_mce_before_init', array( 'selector' => '#content', 'wpautop' => true, 'indent' => false, 'toolbar1' => 'formatselect,bold', 'toolbar2' => 'strikethrough,hr', 'toolbar3' => '', 'toolbar4' => '', 'menubar' => false, 'wordpress_adv_hidden' => true ) ),
		array( 'tiny_mce_before_init', array( 'toolbar1' => 'a', 'toolbar2' => 'b', 'toolbar3' => 'c', 'toolbar4' => 'd', 'table_grid' => true, 'menubar' => 'x' ) ),
		array( 'tiny_mce_before_init', array( 'toolbar1' => '0', 'toolbar2' => 'b', 'toolbar3' => array( 'c' ), 'toolbar4' => '0' ) ),
		array( 'tiny_mce_before_init', array( 'toolbar1' => 'a', 'toolbar2' => '', 'toolbar3' => 'c' ) ),
	);
	foreach ( array( 'content', 'classic-block', 'other' ) as $editor ) {
		apply_filters( 'wp_editor_settings', array(), $editor );
		foreach ( $rows as list( $hook, $input ) ) {
			$output = apply_filters( $hook, $input, $editor );
			echo $state, "\t", $editor, "\t", $hook, "\t", tadv_json( $input ), "\t", tadv_json( $output ), "\n";
		}
	}
	foreach ( array(
		array( 'excerpt_allowed_blocks', array( 'core/paragraph' ) ),
		array( 'excerpt_allowed_blocks', array() ),
		array( 'use_block_editor_for_post_type', true ),
		array( 'use_block_editor_for_post_type', false ),
	) as list( $hook, $input ) ) {
		$output = 'use_block_editor_for_post_type' === $hook ? apply_filters( $hook, $input, 'post' ) : apply_filters( $hook, $input );
		echo $state, "\t-\t", $hook, "\t", tadv_json( $input ), "\t", tadv_json( $output ), "\n";
	}
} elseif ( 'migrate' === $mode ) {
	foreach ( TADV_OPTIONS as $name ) {
		$value = get_option( $name, null );
		echo $argv[2], "\t", $name, "\t", null === $value ? 'absent' : tadv_json( $value ), "\n";
	}
}
tadv_clean();
