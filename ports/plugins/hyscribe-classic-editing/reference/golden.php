<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Classic Editor 1.7.0 answers, as TSV, in the oracle with
// oracle.php active. `filters` (CE_EDITOR and CE_ALLOW set): the answer of
// `use_block_editor_for_post_type` over true and false for each post type,
// and whether `choose_editor()` is on `use_block_editor_for_post` and at
// what priority. `activate`: the options its activation stores on a site
// with none, and on one that has them. `uninstall`: the options left after
// its uninstall. It removes the options and `uninstall_plugins` after each.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';

const CE_OPTIONS = array( 'classic-editor-replace', 'classic-editor-allow-users' );

function ce_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

function ce_options( $label ) {
	foreach ( CE_OPTIONS as $name ) {
		$value = get_option( $name, null );
		echo $label, "\t", $name, "\t", null === $value ? 'absent' : ce_json( $value ), "\n";
	}
}

function ce_clean() {
	foreach ( CE_OPTIONS as $name ) {
		delete_option( $name );
	}
	delete_option( 'uninstall_plugins' );
}

$mode = $argv[1] ?? '';
if ( 'filters' === $mode ) {
	foreach ( array( 'post', 'page', 'attachment', 'book', 'missing' ) as $type ) {
		foreach ( array( true, false ) as $input ) {
			echo $argv[2], "\t", $type, "\t", ce_json( $input ), "\t", ce_json( apply_filters( 'use_block_editor_for_post_type', $input, $type ) ), "\n";
		}
	}
	$priority = has_filter( 'use_block_editor_for_post', array( 'Classic_Editor', 'choose_editor' ) );
	echo $argv[2], "\tchoose_editor\t", false === $priority ? 'none' : $priority, "\n";
} elseif ( 'activate' === $mode ) {
	ce_clean();
	Classic_Editor::activate();
	ce_options( 'fresh' );
	update_option( 'classic-editor-replace', 'block' );
	update_option( 'classic-editor-allow-users', 'allow' );
	Classic_Editor::activate();
	ce_options( 'kept' );
	ce_clean();
} elseif ( 'uninstall' === $mode ) {
	ce_clean();
	Classic_Editor::activate();
	Classic_Editor::uninstall();
	ce_options( 'gone' );
	ce_clean();
}
