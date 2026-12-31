<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// [contact-form-7] through do_shortcode() for a visitor, out of the loop,
// with the test add-on of oracle.php on the form's properties and hidden
// fields and its form-tag types, over forms saved in a transaction rolled
// back after, into tests/golden/addon.tsv: the types the add-on added
// with their features, each form's key, id and stored properties as
// JSON, then for each form its id, the markup and the hooks the add-on
// logged, texts in hex.

define( 'CF7_GOLDEN_ADDON', true );
$_SERVER['REQUEST_URI'] = '/?page_id=2';
require '/var/www/html/wp-load.php';

const HOOKS_LOG = '/tmp/cf7-golden/hooks.log';

$wpdb->query( 'START TRANSACTION' );
$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$manager = WPCF7_FormTagsManager::get_instance();
$features = array( 'name-attr', 'display-block', 'display-hidden', 'singular', 'selectable-values', 'multiple-controls-container', 'zero-controls-container', 'not-for-mail', 'do-not-store', 'file-uploading' );
// After the 35 types of Contact Form 7, types-golden.php.
foreach ( array_slice( $manager->collect_tag_types(), 35 ) as $type ) {
	$has = array_values( array_filter( $features, fn ( $f ) => $manager->tag_type_supports( $type, $f ) ) );
	echo "type\t", $type, "\t", implode( ',', $has ), "\n";
}
$types = <<<'FORM'
<p>[golden g placeholder "Hi"]</p>
[golden* req class:x]
[golden_list pick "A|a@example.com" "B"]
[golden_note note]
[golden_block "v1" "v2"]Some <b>inner</b>
text[/golden_block]
<p>[golden_one] [golden_one]</p>
[golden_odd odd]
[text t]
[submit "Send"]
FORM;
$saved = array();
foreach ( array( 'addon', 'plain', 'types' ) as $key ) {
	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => "Golden $key", 'locale' => 'en_US' ) );
	if ( 'types' === $key ) {
		$contact_form->set_properties( array( 'form' => $types ) );
	}
	$id = $contact_form->save();
	$saved[] = $id;
	$stored = array( 'title' => get_the_title( $id ) );
	foreach ( array( 'form', 'mail', 'mail_2', 'messages', 'additional_settings' ) as $name ) {
		$stored[ $name ] = get_post_meta( $id, "_$name", true );
	}
	echo "form\t$key\t$id\t", bin2hex( $json( $stored ) ), "\n";
}
$GLOBALS['wp_query']->in_the_loop = false;
foreach ( $saved as $id ) {
	@unlink( HOOKS_LOG );
	$html = do_shortcode( "[contact-form-7 id=\"$id\"]" );
	$hooks = file_exists( HOOKS_LOG ) ? file_get_contents( HOOKS_LOG ) : '';
	echo "case\t", $id, "\t", bin2hex( $html ), "\t", bin2hex( rtrim( $hooks, "\n" ) ), "\n";
}
@unlink( HOOKS_LOG );
$wpdb->query( 'ROLLBACK' );
