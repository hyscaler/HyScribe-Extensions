<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The conditions editor's goldens, one JSON object a line into
// tests/golden/editor.jsonl, each with its kind: what a form's save
// stores of the posted text (CF7CF::parse_conditions() on
// wpcf7_after_save, then update_post_meta(), with the rows the meta
// table holds after it), the text serializeConditions() gives of stored
// conditions, the panels wpcf7_editor_panels answers, what the panel's
// callback prints, the escaping of its textarea, a form's copy with the
// messages and conditions it stores, and the form-tag generators with the
// Conditional group's dialog. The plugin's admin.php and
// Contact Form 7's editor are loaded as the admin loads them. Forms and
// options it saves are rolled back.

require '/var/www/html/wp-load.php';
require_once WPCF7CF_PLUGIN_DIR . '/admin.php';
require_once WPCF7_PLUGIN_DIR . '/admin/includes/editor.php';

$json  = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$emit  = static function ( $kind, $case ) use ( $json ) {
	echo $json( array( 'kind' => $kind ) + $case ), "\n";
};
$fresh = static function () {
	$GLOBALS['wpcf7cf_settings_glob']         = false;
	$GLOBALS['wpcf7cf_default_settings_glob'] = false;
};
// PHP's notices of a missing key would print into the output.
set_error_handler( static fn () => true );

global $wpdb;
$wpdb->query( 'START TRANSACTION' );
wp_set_current_user( 1 );

$form_of = static function ( $template ) {
	$form = WPCF7_ContactForm::get_template( array( 'title' => 'Golden editor' ) );
	$form->set_properties( array( 'form' => $template ) );
	return wpcf7_contact_form( $form->save() );
};
$rows = static function ( $id ) use ( $wpdb ) {
	return $wpdb->get_col( $wpdb->prepare( "SELECT meta_value FROM $wpdb->postmeta WHERE post_id = %d AND meta_key = 'wpcf7cf_options' ORDER BY meta_id", $id ) );
};

$texts = array(
	'',
	'show [g1] if [a] equals "1"',
	"show [g1] if [a] equals \"1\"\n         and if [b] not equals \"x\"\nshow [g2] if [c] is empty\nshow [g3] if [d] not empty",
	"show [g1] if [a] equals \"1\"\r\n         and if [b] equals \"2\"\r\nshow [g2] if [c] equals \"3\"\r\n",
	"and if [lead] equals \"0\"\nand if [next] equals \"1\"\nshow [g1] if [a] equals \"1\"\nand if [b] equals \"2\"",
	"show [] if [a] equals \"x\"\nshow [g1] if [] equals \"\"",
	'show [g] if [a] equals (regex) "^\d+$"',
	'show [g] if [a] not equals (regex) "a\\\\b\'c"',
	"show [g] if [a] greater than or equals \"5\"\nshow [g] if [a] greater than \"5\"\nshow [g] if [a] less than or equals \"5\"\nshow [g] if [a] less than \"5\"",
	'show [g] if [a] function "my_fn"',
	'show [g] if [a] equals "say "hi" now" and more"',
	"show [g] if [a] equals 1\nshow [g] if [a] unknown \"1\"\nshow [g] if [a] equals\"1\"\nshow  [g] if [a] equals \"1\"",
	'  text before show [g] if [a] equals "1" show [h] if [b] equals "2"',
	"show [g\n1] if [a\nb] equals \"1\"",
	'show [g] if [a] equals "1" and if [b] equals "2"',
	'show [<b>g</b>] if [a&amp;] equals "é <i>\'x\'</i> &lt; </textarea>"',
	"show [g] if [a] equals \"x\ny\"",
	'SHOW [g] if [a] equals "1"',
	'show [g]] if [a] equals "1"',
	"show [g] if [a] is empty \"ignored?\"\nshow [g] if [a] not empty\"x\"",
);
$form = $form_of( "[text a][group g1][text b][/group]" );
foreach ( $texts as $text ) {
	delete_post_meta( $form->id(), 'wpcf7cf_options' );
	$_POST = wp_slash( array( 'wpcf7cf-settings-text' => $text ) );
	$form->save();
	$emit(
		'save',
		array(
			'in'     => $text,
			'parsed' => CF7CF::parse_conditions( $text ),
			'stored' => get_post_meta( $form->id(), 'wpcf7cf_options' ),
			'rows'   => $rows( $form->id() ),
		)
	);
}
// A save that posts no text leaves the conditions, and one that posts the
// same conditions again writes nothing.
update_post_meta( $form->id(), 'wpcf7cf_options', array( array( 'then_field' => 'kept', 'and_rules' => array() ) ) );
$_POST = array( 'other' => '1' );
$form->save();
$emit( 'save', array( 'in' => null, 'stored' => get_post_meta( $form->id(), 'wpcf7cf_options' ), 'rows' => $rows( $form->id() ) ) );
$_POST = array();

$metas = array(
	null,
	'text',
	array(),
	array( array( 'then_field' => 'g1', 'and_rules' => array( array( 'if_field' => 'a', 'operator' => 'equals', 'if_value' => '1' ), array( 'if_field' => 'b', 'operator' => 'not empty', 'if_value' => '' ) ) ), array( 'then_field' => 'group-two', 'and_rules' => array( array( 'if_field' => 'c', 'operator' => 'less than', 'if_value' => '3' ) ) ) ),
	array( array( 'then_field' => 'g1', 'if_field' => 'a', 'operator' => 'not equals', 'if_value' => 'x' ), array( 'then_field' => 'g2', 'if_field' => 'b', 'operator' => 'equals', 'if_value' => 'y' ) ),
	array( array( 'and_rules' => array( 1 => array( 'if_field' => 'a', 'operator' => 'equals', 'if_value' => 'x' ), 0 => array( 'if_field' => 'b', 'operator' => 'equals', 'if_value' => 'y' ) ) ) ),
	array( 5 => array( 'then_field' => 'g', 'and_rules' => array( array( 'if_field' => 3, 'operator' => null, 'if_value' => true ) ) ), 'x' => array( 'then_field' => 1.5, 'and_rules' => array( 'k' => array( 'if_field' => 'a', 'operator' => 'equals', 'if_value' => false ) ) ) ),
	array( array( 'then_field' => 'g', 'and_rules' => array() ), array( 'then_field' => 'h' ) ),
	array( array( 'then_field' => "g<&>\"'", 'and_rules' => array( array( 'if_field' => 'a', 'operator' => 'equals', 'if_value' => '</textarea><b>&amp;</b> é' ) ) ) ),
);
foreach ( $metas as $meta ) {
	delete_post_meta( $form->id(), 'wpcf7cf_options' );
	if ( null !== $meta ) {
		add_post_meta( $form->id(), 'wpcf7cf_options', wp_slash( $meta ) );
	}
	$emit( 'text', array( 'meta' => $meta, 'out' => CF7CF::serializeConditions( array_values( CF7CF::getConditions( $form->id() ) ) ) ) );
}

$settings = array( null, array( 'conditions_ui' => 'text_only' ), array( 'conditions_ui' => 'normal' ), array( 'conditions_ui' => true ) );
$panel_metas = array( null, $metas[3], $metas[8] );
foreach ( $settings as $option ) {
	foreach ( array( true, false ) as $with_post ) {
		foreach ( $panel_metas as $mi => $meta ) {
			if ( ( null !== $option || ! $with_post ) && $mi > 0 ) {
				continue;
			}
			if ( null === $option ) {
				delete_option( 'wpcf7cf_options' );
			} else {
				update_option( 'wpcf7cf_options', $option );
			}
			delete_post_meta( $form->id(), 'wpcf7cf_options' );
			if ( null !== $meta ) {
				add_post_meta( $form->id(), 'wpcf7cf_options', wp_slash( $meta ) );
			}
			$fresh();
			$_GET = $with_post ? array( 'post' => (string) $form->id() ) : array();
			ob_start();
			wpcf7cf_editor_panel_conditional( $form );
			$emit( 'panel', array( 'option' => $option, 'post' => $with_post, 'meta' => $meta, 'out' => ob_get_clean() ) );
		}
	}
}
// The text of the panel's textarea, as esc_textarea() and the editor's
// formatter print it, each case's text and textarea in base64.
$values = array(
	"a'b \"q\" <i> & ;",
	'&#039; &amp; &nbsp; &copy; &#x41; &#65; &bogus; &#0; &#xD800; &',
	"\u{a0}nbsp \u{2028} \u{fffd} \u{1f600}",
	"\x00null\x01ctl\x0b\x0c\x1f\x7f end",
	'\\0 \\\\00 \\0x \\ 0 \\',
	"tab\there cr\rhere",
	'<!-- c --> ]]> <?php ?> <script>x</script>',
	"\xff\xfe bad",
	"crlf\r\nlf\n\x08\x0e\x1e\u{fffe}\u{feff}",
	'`b` =e',
);
foreach ( $values as $value ) {
	delete_post_meta( $form->id(), 'wpcf7cf_options' );
	add_post_meta( $form->id(), 'wpcf7cf_options', wp_slash( array( array( 'then_field' => 'g', 'and_rules' => array( array( 'if_field' => 'a', 'operator' => 'equals', 'if_value' => $value ) ) ) ) ) );
	$fresh();
	$_GET = array( 'post' => (string) $form->id() );
	ob_start();
	wpcf7cf_editor_panel_conditional( $form );
	preg_match( '@<textarea id="wpcf7cf-settings-text" name="wpcf7cf-settings-text">(.*?)</textarea>@s', ob_get_clean(), $found );
	// As base64, since a text that is not UTF-8 would not cross in JSON.
	$emit( 'escape', array( 'text' => base64_encode( CF7CF::serializeConditions( CF7CF::getConditions( $form->id() ) ) ), 'out' => base64_encode( $found[1] ?? '' ) ) );
}
$_GET = array();

// The panels the editor's filter answers, as the administrator, starting
// from none and from Contact Form 7's own.
foreach ( array( array(), array( 'form-panel' => array( 'title' => 'Form', 'callback' => 'wpcf7_editor_panel_form' ) ) ) as $given ) {
	$emit( 'panels', array( 'given' => $given, 'out' => apply_filters( 'wpcf7_editor_panels', $given ) ) );
}

// A copy, as the list's Duplicate makes it and as the editor's form posts
// it with a text of its own, of a form with each of these conditions: its
// messages and the conditions it stores.
$copied = array( null, $metas[3], $metas[4] );
foreach ( $copied as $meta ) {
	foreach ( array( false, true ) as $with_text ) {
		delete_post_meta( $form->id(), 'wpcf7cf_options' );
		if ( null !== $meta ) {
			add_post_meta( $form->id(), 'wpcf7cf_options', wp_slash( $meta ) );
		}
		$original = wpcf7_contact_form( $form->id() );
		$_POST    = $with_text ? wp_slash( array( 'wpcf7cf-settings-text' => 'show [posted] if [a] equals "1"' ) ) : array();
		$copy     = $original->copy();
		$id       = $copy->save();
		$emit(
			'copy',
			array(
				'meta'     => $meta,
				'posted'   => $with_text,
				'original' => $form->id(),
				'messages' => $original->prop( 'messages' ),
				'stored'   => get_post_meta( $id, '_messages', true ),
				'copied'   => get_post_meta( $id, 'wpcf7cf_options' ),
			)
		);
		wp_delete_post( $id, true );
	}
}
$_POST = array();

// The form-tag generators as wpcf7_admin_init leaves them, Contact Form
// 7's and the Conditional group after them (ID, title and version), and
// what the group's callback prints in its dialog.
require_once WPCF7_PLUGIN_DIR . '/admin/includes/tag-generator.php';
do_action( 'wpcf7_admin_init' );
$generators = ( fn () => $this->panels )->call( WPCF7_TagGenerator::get_instance() );
$group      = $generators['group'];
ob_start();
call_user_func( $group['callback'], $form, array_merge( $group['options'], array( 'id' => 'group', 'title' => $group['title'], 'content' => $group['content'] ) ) );
$emit(
	'taggen',
	array(
		'generators' => array_map( static fn ( $id, $g ) => array( $id, $g['title'], $g['options']['version'] ), array_keys( $generators ), $generators ),
		'dialog'     => ob_get_clean(),
	)
);

$wpdb->query( 'ROLLBACK' );
