<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The [wpforms] shortcode over forms saved in a transaction rolled back
// after, as a visitor: the form's JSON, the shortcode's attributes, the
// `wpforms_settings` option, the page (0 for the blog's front page, else a
// page's id), the render engine, the seed of PHP's generator for the
// honeypot's random choices, the time the markup was made at, and the
// markup, the texts in hex, into tests/golden/form.tsv. Run with `count`
// for the number of cases, or a case's number: each case is a process of
// its own, as the render engine's hooks stay once added.

$_SERVER['REQUEST_URI'] = '/sample-page/?a=1&b=2';
require '/var/www/html/wp-load.php';

function f( $id, $type, $extra = array() ) {
	return array_merge( array( 'id' => (string) $id, 'type' => $type, 'label' => ucfirst( $type ) . " $id", 'description' => '', 'required' => '', 'size' => 'medium', 'css' => '' ), $extra );
}

function choices( $labels, $extra = array() ) {
	$out = array();
	foreach ( $labels as $i => $label ) {
		$out[ $i + 1 ] = array_merge( array( 'label' => $label, 'value' => '' ), $extra[ $i ] ?? array() );
	}
	return $out;
}

$settings = array( 'form_title' => 'Golden', 'submit_text' => 'Submit', 'submit_text_processing' => 'Sending...', 'ajax_submit' => '1' );
$simple = array(
	1 => f( 1, 'name', array( 'format' => 'first-last', 'required' => '1' ) ),
	2 => f( 2, 'email', array( 'required' => '1', 'confirmation' => '' ) ),
	3 => f( 3, 'textarea', array( 'label' => 'Comment or Message', 'description' => 'Say it' ) ),
);
$engine = 'classic';
$cases = array(
	array( $simple, $settings ),
	array( $simple, $settings + array( 'antispam_v3' => '1' ), array(), array(), 'classic', 1 ),
	array( $simple, $settings + array( 'antispam_v3' => '1' ), array(), array(), 'classic', 7 ),
	array( $simple, $settings + array( 'antispam_v3' => '1' ), array(), array(), 'modern', 7 ),
	array( $simple, $settings + array( 'form_desc' => 'A plain desc', 'form_class' => 'my cls', 'submit_class' => 'btn big', 'ajax_submit' => '' ), array( 'title' => 'true', 'description' => '1' ) ),
	array( $simple, $settings, array( 'title' => 'false', 'description' => 'yes' ) ),
	array( $simple, $settings, array(), array(), 'classic', 1, 2 ),
	array( $simple, $settings, array(), array(), 'modern', 1, 2 ),
	array( array(), $settings ),
	array( $simple, $settings, array(), array( 'disable-css' => '2' ) ),
	array( $simple, $settings, array(), array( 'disable-css' => '3' ) ),
	array( array(
		1 => f( 1, 'name', array( 'format' => 'simple', 'simple_placeholder' => 'Your name', 'simple_default' => 'Ann', 'required' => '1' ) ),
		2 => f( 2, 'name', array( 'format' => 'first-middle-last', 'sublabel_hide' => '1', 'first_default' => 'F', 'middle_placeholder' => 'M', 'last_default' => 'L&L' ) ),
		3 => f( 3, 'name', array( 'format' => 'first-last', 'css' => 'a b a', 'label_hide' => '1', 'size' => 'large', 'description' => 'Full name' ) ),
		4 => f( 4, 'name', array( 'label' => '', 'size' => 'small' ) ),
	), $settings ),
	array( array(
		1 => f( 1, 'text', array( 'placeholder' => 'Type "here"', 'default_value' => 'x&y', 'required' => '1', 'css' => 'big' ) ),
		2 => f( 2, 'text', array( 'limit_enabled' => '1', 'limit_count' => '10', 'limit_mode' => 'characters' ) ),
		3 => f( 3, 'text', array( 'limit_enabled' => '1', 'limit_count' => '5', 'limit_min' => '2', 'limit_mode' => 'words' ) ),
		4 => f( 4, 'text', array( 'limit_enabled' => '1', 'limit_min' => '3', 'limit_mode' => 'characters' ) ),
		5 => f( 5, 'text', array( 'limit_enabled' => '1', 'limit_min' => '9', 'limit_count' => '4' ) ),
		6 => f( 6, 'text', array( 'input_mask' => '(999) 999-9999' ) ),
		7 => f( 7, 'text', array( 'input_mask' => 'alias:currency' ) ),
		8 => f( 8, 'text', array( 'input_mask' => 'regex:[a-z]+' ) ),
		9 => f( 9, 'text', array( 'input_mask' => 'date:mm/dd/yyyy' ) ),
		10 => f( 10, 'text', array( 'input_mask' => 'date:yyyy-mm-dd HH:MM tt' ) ),
		11 => f( 11, 'text', array( 'label_hide' => '1', 'label' => 'Hidden label' ) ),
	), $settings ),
	array( array(
		1 => f( 1, 'textarea', array( 'default_value' => "Line <b>1</b>\n& \"two\" [wpforms id=1] &amp;", 'placeholder' => 'Msg' ) ),
		2 => f( 2, 'textarea', array( 'limit_enabled' => '1', 'limit_count' => '50', 'limit_mode' => 'words', 'required' => '1' ) ),
		3 => f( 3, 'textarea' ),
	), $settings ),
	array( array(
		1 => f( 1, 'email', array( 'placeholder' => 'you@x', 'default_value' => 'a@b.c', 'required' => '1', 'disable_suggestions' => '1' ) ),
		2 => f( 2, 'email', array( 'confirmation' => '1', 'confirmation_placeholder' => 'again', 'required' => '1', 'sublabel_hide' => '1' ) ),
		3 => f( 3, 'email', array( 'confirmation' => '1', 'size' => 'small', 'css' => 'k' ) ),
	), $settings ),
	array( array(
		1 => f( 1, 'number', array( 'placeholder' => '0', 'default_value' => '5', 'min' => '1', 'max' => '10', 'required' => '1' ) ),
		2 => f( 2, 'number', array( 'min' => '-2.5', 'max' => 'x' ) ),
		3 => f( 3, 'number-slider', array( 'min' => '0', 'max' => '100', 'step' => '5', 'default_value' => '30', 'value_display' => 'Now: {value}' ) ),
		4 => f( 4, 'number-slider', array() ),
		5 => f( 5, 'number-slider', array( 'min' => '5', 'default_value' => 'abc', 'required' => '1', 'value_display' => 'It is {value} now' ) ),
	), $settings ),
	array( array(
		1 => f( 1, 'select', array( 'choices' => choices( array( 'One', 'Two', 'Three' ), array( 1 => array( 'default' => '1' ) ) ) ) ),
		2 => f( 2, 'select', array( 'placeholder' => 'Pick', 'required' => '1', 'choices' => choices( array( 'A', '', 'C' ), array( 0 => array( 'value' => 'a1' ) ) ), 'show_values' => '1' ) ),
		3 => f( 3, 'select', array( 'multiple' => '1', 'style' => 'modern', 'choices' => choices( array( 'X', 'Y' ), array( 0 => array( 'default' => '1' ) ) ) ) ),
		4 => f( 4, 'select', array( 'style' => 'classic', 'choices' => choices( array( 'Q' ) ) ) ),
		5 => f( 5, 'select', array() ),
		6 => f( 6, 'select', array( 'placeholder' => 'Pick', 'choices' => choices( array( 'M', 'N' ), array( 1 => array( 'default' => '1' ) ) ) ) ),
	), $settings ),
	array( array(
		1 => f( 1, 'radio', array( 'choices' => choices( array( 'Yes', 'No' ), array( 0 => array( 'default' => '1' ) ) ), 'required' => '1' ) ),
		2 => f( 2, 'radio', array( 'choices' => choices( array( 'A', '', 'C' ), array( 0 => array( 'value' => 'a1' ) ) ), 'show_values' => '1', 'input_columns' => '2', 'random' => '1' ) ),
		3 => f( 3, 'radio', array( 'choices' => choices( array( 'A', 'B' ) ), 'input_columns' => 'inline', 'description' => 'Pick one' ) ),
		4 => f( 4, 'radio', array( 'choices' => choices( array( 'A' ) ), 'input_columns' => '3', 'label_hide' => '1' ) ),
		5 => f( 5, 'radio', array() ),
	), $settings ),
	array( array(
		1 => f( 1, 'checkbox', array( 'choices' => choices( array( 'Yes', 'No' ), array( 1 => array( 'default' => '1' ) ) ), 'required' => '1' ) ),
		2 => f( 2, 'checkbox', array( 'choices' => choices( array( 'A', '', 'C' ), array( 0 => array( 'value' => 'a1' ) ) ), 'show_values' => '1', 'input_columns' => '2' ) ),
		3 => f( 3, 'checkbox', array( 'choices' => choices( array( 'A', 'B', 'C' ) ), 'choice_limit' => '2' ) ),
		4 => f( 4, 'checkbox', array() ),
	), $settings ),
	array( array(
		1 => f( 1, 'text', array( 'label' => 'Name' ) ),
		2 => f( 2, 'text', array( 'label' => 'Phone number here' ) ),
		5 => f( 5, 'text', array( 'label' => 'Gap id' ) ),
	), $settings + array( 'antispam_v3' => '1' ), array(), array(), 'classic', 3 ),
	array( array(
		1 => f( 1, 'text', array( 'label' => 'One' ) ),
		2 => f( 2, 'text', array( 'label' => '' ) ),
	), $settings + array( 'antispam_v3' => '1' ), array(), array(), 'classic', 5 ),
	array( array(
		1 => f( 1, 'text', array( 'label' => 'Single' ) ),
	), $settings + array( 'antispam_v3' => '1' ), array(), array(), 'modern', 2 ),
	array( array(
		1 => f( 1, 'text', array( 'label' => 'Legacy' ) ),
	), $settings + array( 'honeypot' => '1' ), array(), array(), 'classic', 4 ),
	array( array(
		1 => f( 1, 'name', array( 'description' => 'Desc x and y', 'required' => '1' ) ),
		2 => f( 2, 'checkbox', array( 'choices' => choices( array( 'A' ) ), 'description' => 'Check', 'required' => '1' ) ),
		3 => f( 3, 'radio', array( 'choices' => choices( array( 'A' ) ), 'required' => '1' ) ),
		4 => f( 4, 'email', array( 'confirmation' => '1', 'required' => '1', 'description' => 'D' ) ),
		5 => f( 5, 'select', array( 'choices' => choices( array( 'A' ) ), 'description' => 'S' ) ),
	), $settings, array(), array(), 'modern' ),
	array( $simple, $settings, array(), array( 'modern-markup' => '1' ), 'modern' ),	array( array(
		1 => f( 1, 'text', array( 'limit_enabled' => '1', 'limit_min' => '3', 'limit_count' => '10', 'read_only' => '1' ) ),
		2 => f( 2, 'email', array( 'confirmation' => '1', 'disable_suggestions' => '1', 'required' => '1' ) ),
	), $settings ),
	array( array(
		1 => f( 1, 'select', array( 'choices' => choices( array( 'A', 'B', 'C' ), array( 1 => array( 'depth' => '2' ) ) ) ) ),
		2 => f( 2, 'radio', array( 'choices' => choices( array( 'A', 'B' ), array( 0 => array( 'depth' => '3' ) ) ) ) ),
		3 => f( 3, 'checkbox', array( 'choices' => choices( array( 'A', 'B' ), array( 1 => array( 'depth' => '2' ) ) ) ) ),
		4 => f( 4, 'select', array( 'choices' => array() ) ),
		5 => f( 5, 'radio', array( 'choices' => array() ) ),
		6 => f( 6, 'checkbox', array( 'choices' => array() ) ),
		7 => f( 7, 'checkbox', array( 'choices' => choices( array( '' ) ), 'show_values' => '1' ) ),
		8 => f( 8, 'radio', array( 'choices' => choices( array( '' ) ), 'show_values' => '1' ) ),
	), $settings ),
	array( array(
		1 => f( 1, 'text', array( 'label_hide' => '1', 'label' => 'Hidden' ) ),
		2 => f( 2, 'text' ),
	), $settings, array(), array(), 'modern' ),
	array( $simple, array_diff_key( $settings, array( 'submit_text' => 1 ) ) ),
	array( array(
		1 => f( 1, 'select', array( 'style' => 'modern', 'size' => '', 'required' => '1', 'choices' => choices( array( 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H' ) ) ) ),
		2 => f( 2, 'select', array( 'style' => 'modern', 'choices' => choices( array( 'A', 'B' ) ) ) ),
	), $settings, array(), array(), 'modern' ),
	array( array(
		1 => f( 1, 'number-slider', array( 'max' => 'abc', 'min' => '-5', 'step' => 'x' ) ),
		2 => f( 2, 'checkbox', array( 'choices' => choices( array( 'A', 'B', 'C' ) ), 'choice_limit' => 'abc' ) ),
		3 => f( 3, 'radio', array( 'choices' => choices( array( 'A', 'B' ) ), 'choice_limit' => '2' ) ),
	), $settings ),
);

if ( ( $argv[1] ?? 'count' ) === 'count' ) {
	echo count( $cases ), "\n";
	exit;
}
@mkdir( '/tmp/wpforms-golden' );
$frontend = wpforms()->obj( 'frontend' );
$wpdb->query( 'START TRANSACTION' );
foreach ( array( $cases[ (int) $argv[1] ] ) as $case ) {
	[ $fields, $form_settings ] = $case;
	$atts = $case[2] ?? array();
	$options = $case[3] ?? array();
	$engine = $case[4] ?? 'classic';
	$seed = $case[5] ?? 0;
	$page = $case[6] ?? 0;
	$status = $case[7] ?? 'publish';

	if ( 'modern' === $engine ) {
		$options['modern-markup'] = '1';
	}
	file_put_contents( '/tmp/wpforms-golden/settings.json', wp_json_encode( $options ) );
	$frontend->init_render_engine( $engine );

	$data = array( 'fields' => $fields, 'field_id' => count( $fields ) + 1, 'settings' => $form_settings );
	$id = wp_insert_post( array( 'post_title' => 'Golden', 'post_status' => $status, 'post_type' => 'wpforms', 'post_content' => '{}' ) );
	$data['id'] = (string) $id;
	wp_update_post( array( 'ID' => $id, 'post_content' => wpforms_encode( $data ) ) );
	$json = get_post_field( 'post_content', $id );

	$atts['id'] = $atts['id'] ?? (string) $id;
	$html = '';
	for ( $try = 0; $try < 20; $try++ ) {
		$GLOBALS['wp_query'] = new WP_Query();
		if ( $page ) {
			$GLOBALS['wp_query']->query( array( 'page_id' => $page ) );
			$GLOBALS['post'] = get_post( $page );
		} else {
			$GLOBALS['wp_query']->query( array() );
			$GLOBALS['post'] = null;
		}
		mt_srand( $seed );
		$html = $frontend->shortcode( $atts );
		if ( ! preg_match( '/data-token-time="([0-9]+)"/', $html, $a ) ) {
			$time = 0;
			break;
		}
		preg_match( '/name="wpforms\[time_token\]" value="([0-9]+)\./', $html, $b );
		if ( $a[1] === $b[1] ) {
			$time = $a[1];
			break;
		}
	}
	echo $id, "\t", bin2hex( $json ), "\t", bin2hex( wp_json_encode( $atts ) ), "\t", bin2hex( wp_json_encode( $options ) ), "\t",
		$page, "\t", $engine, "\t", $seed, "\t", $time, "\t", bin2hex( $html ), "\n";
}
$wpdb->query( 'ROLLBACK' );
@unlink( '/tmp/wpforms-golden/settings.json' );
