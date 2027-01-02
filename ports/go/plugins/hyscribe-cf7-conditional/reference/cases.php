<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Conditional Fields for Contact Form 7's goldens, one JSON object a line
// into tests/golden/cases.jsonl, each with its kind: the form markup of
// wpcf7cf_properties(), the field names Contact Form 7's scanner takes,
// what set_hidden_fields_arrays() reads of a posted submission, the
// errors skip_validation_for_hidden_fields() keeps, the mail
// hide_hidden_mail_fields() leaves, the hidden fields of a form and the
// settings page. Forms and options it saves are rolled back.

require '/var/www/html/wp-load.php';

$json  = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$emit  = static function ( $kind, $case ) use ( $json ) {
	echo $json( array( 'kind' => $kind ) + $case ), "\n";
};
$peek  = static function ( $object, $name ) {
	$p = new ReflectionProperty( $object, $name );
	$p->setAccessible( true );
	return $p->getValue( $object );
};
$fresh = static function () {
	$GLOBALS['wpcf7cf_settings_glob']         = false;
	$GLOBALS['wpcf7cf_default_settings_glob'] = false;
};

global $wpdb;
$wpdb->query( 'START TRANSACTION' );

$templates = array(
	'',
	'[text a]',
	"[group g1]\n[text* name]\n[/group]",
	'[group g1 inline clear_on_hide class:one class:two:x class:0 class: class]x[/group]',
	'[group g1 disable_on_hide]a[/group]',
	'[group  g1]a[/group][/group][/group x]',
	"[group\tg1]a[/group]",
	"[group g1\nclass:x]a[/group]",
	"[group\ng1]a[/group]",
	'[group]a[/group]',
	'[group <b>"x"</b> class:"&amp;<]a[/group]',
	"[group outer][group inner inline]a[/group]b[/group]",
	'[groupx a][/groupx][group a]]]',
	'[group a',
);
foreach ( $templates as $template ) {
	$emit( 'form', array( 'in' => $template, 'out' => wpcf7cf_properties( array( 'form' => $template ), null )['form'] ) );
}

$scans = array(
	'[text a][text* b "x"][email c.d][textarea e "v" \'w\'][submit "Go"][[text escaped]]',
	'[text 9bad][text][select s "a|b"][checkbox* c use_label_element "x"][text f "unclosed]',
	"[text\u{3000}u][text\u{a0}nb][text\ttab /][text x \"a\" bad][textarea t]content[/textarea]",
	'[hidden h][acceptance acc]Yes[/acceptance][response][quiz q "1+1?|2"][text 0]',
	"[text\x80bad][text ok\xff][number n][range r][date d][file f][url u][tel t]",
	'[text a][[text b][text c]][text d]]',
	"[group g][text in][/group][text out][group]",
);
foreach ( $scans as $text ) {
	$names = array();
	foreach ( WPCF7_FormTagsManager::get_instance()->scan( $text ) as $tag ) {
		if ( '' !== $tag->name ) {
			$names[] = $tag->name;
		}
	}
	$emit( 'names', array( 'in' => $text, 'out' => $names ) );
}

$form_of = static function ( $template ) {
	$form = WPCF7_ContactForm::get_template( array( 'title' => 'Golden conditional' ) );
	$form->set_properties( array( 'form' => $template ) );
	return $form->save();
};

$posted_cases = array(
	array( "[group g1][text a][/group][text b]", array( 'a', 'b' ), array( 'g1' ), array() ),
	array( "[group g1][text a][/group][group g2][text a][/group]", array( 'a' ), array( 'g1' ), array() ),
	array( "[group g1][text a][/group][group g2][text a][/group]", array( 'a' ), array( 'g1', 'g2' ), array() ),
	array( "[group g1][text a][/group]", array( 'a' ), array( 'g1' ), array( 'g1' ) ),
	array( "[group g1][group g2][text a][/group][/group]", array( 'a', 'x' ), array( 'g1' ), array( 'g2' ) ),
	array( "[group g1][checkbox c \"x\"][/group]", array( 'c[]', 'c' ), array( 'g1' ), array() ),
	array( "[repeater r][group g][text a][/group][/repeater]", array( 'a__1', 'a__2', 'a', 'a__x' ), array( 'g__1' ), array() ),
	array( "[repeater r][repeater s][group g][text a][/group][/repeater][/repeater]", array( 'a__1__2', 'a__2__1' ), array( 'g__1__2', 'g__2' ), array() ),
	array( "[group g1][text a.b][/group]", array( 'a_b', 'a.b' ), array( 'g1' ), array() ),
	array( "[group g1][text a][/group]", array( "a\n", "a[]\n", 3, null, array( 'a' ) ), array( 'g1', 7 ), array( true ) ),
	array( "[group g1][text a][/group][repeater r][/group][text b][/repeater]", array( 'a', 'b' ), array( 'g1' ), array() ),
	array( "[group\ng1][text a][/group]", array( 'a' ), array( 'g1' ), array() ),
	array( "[group g1\nclass:x][text a][/group]", array( 'a' ), array( 'g1' ), array() ),
);
foreach ( $posted_cases as $i => $c ) {
	list( $template, $fields, $hidden, $visible ) = $c;
	$id     = $form_of( $template );
	$posted = array(
		'_wpcf7'                       => (string) $id,
		'_wpcf7cf_hidden_group_fields' => wp_json_encode( $fields ),
		'_wpcf7cf_hidden_groups'       => wp_json_encode( $hidden ),
		'_wpcf7cf_visible_groups'      => wp_json_encode( $visible ),
	);
	$emit( 'posted', array( 'template' => $template, 'posted' => $posted, 'fields' => array_values( (array) ( function () use ( $posted, $peek ) {
		$cf = new CF7CF();
		$cf->set_hidden_fields_arrays( wp_slash( $posted ) );
		return $peek( $cf, 'hidden_fields' );
	} )() ) ) );
}
$raw_cases = array(
	array( '_wpcf7cf_hidden_group_fields' => '{"0":"a"}', '_wpcf7cf_hidden_groups' => '["g1"]' ),
	array( '_wpcf7cf_hidden_group_fields' => '["a"]', '_wpcf7cf_hidden_groups' => '{"x":"g1"}' ),
	array( '_wpcf7cf_hidden_group_fields' => '["a"]', '_wpcf7cf_hidden_groups' => '"g1"' ),
	array( '_wpcf7cf_hidden_group_fields' => ' ["a"]', '_wpcf7cf_hidden_groups' => 'not json' ),
	array( '_wpcf7cf_hidden_group_fields' => '["a"]' ),
	array( '_wpcf7cf_hidden_group_fields' => '["a"]', '_wpcf7cf_hidden_groups' => '["g1"]', '_wpcf7cf_visible_groups' => '"g1"' ),
);
$template = '[group g1][text a][/group]';
$id       = $form_of( $template );
foreach ( $raw_cases as $posted ) {
	$posted['_wpcf7'] = (string) $id;
	$cf               = new CF7CF();
	$cf->set_hidden_fields_arrays( wp_slash( $posted ) );
	$emit( 'posted', array( 'template' => $template, 'posted' => $posted, 'fields' => array_values( (array) $peek( $cf, 'hidden_fields' ) ) ) );
}

$template = "[group g1][text* a][email* e][/group][text* b][textarea c]";
$id       = $form_of( $template );
$form     = wpcf7_contact_form( $id );
$skips    = array(
	array( array( 'a' => 'A', 'b' => 'B', 'e' => 'E' ), array( 'g1' ) ),
	array( array( 'a' => 'A', 'b' => 'B' ), array() ),
	array( array(), array( 'g1' ) ),
	array( array( 'c' => 'C', 'a' => 'A' ), array( 'g1' ) ),
);
foreach ( $skips as $s ) {
	list( $errors, $hidden ) = $s;
	$_POST  = wp_slash(
		array(
			'_wpcf7'                       => (string) $id,
			'_wpcf7cf_hidden_group_fields' => '["a","e","b"]',
			'_wpcf7cf_hidden_groups'       => wp_json_encode( $hidden ),
		)
	);
	$result = new WPCF7_Validation();
	$tags   = $form->scan_form_tags();
	foreach ( $errors as $name => $reason ) {
		$result->invalidate( $name, $reason );
	}
	$cf  = new CF7CF();
	$out = $cf->skip_validation_for_hidden_fields( $result, $tags );
	$emit(
		'skip',
		array(
			'template' => $template,
			'posted'   => wp_unslash( $_POST ),
			'invalid'  => (object) $result->get_invalid_fields(),
			'out'      => (object) $out->get_invalid_fields(),
			'skipped'  => $peek( $cf, 'skipped_fields' ),
		)
	);
}
$_POST = array();

$mails = array(
	array( "[g1]shown[/g1] [g2]hidden[/g2]\n[/g1]  \n [g2]x[/g2]", array( 'g1' ), array( 'g2' ), array(), array() ),
	array( '[!g2]when hidden[/!g2][!g1]when shown[/!g1][ ! g2 ]sp[ / ! g2 ]', array( 'g1' ), array( 'g2' ), array(), array() ),
	array( '[g1][g2]nested[/g2] [g3]keep[/g3][/g1][unknown]u[/unknown]', array( 'g1' ), array( 'g2' ), array(), array() ),
	array( '[g1]a[/g1x] [g1]b[/g1] [/g1]', array(), array( 'g1' ), array(), array() ),
	array( "[/a]\t\n[/b] [/c]\n\n[d] [/e]x [f]", array(), array(), array(), array() ),
	array( '[r]Item [r:index]: [name] [r:index x][/r]', array(), array(), array( 'r' ), array( 'r_count' => '3' ) ),
	array( '[r__1]Item [r:index]: [a.b c] [x^y] [z][/r__1]', array(), array(), array( 'r__1' ), array( 'r__1_count' => '2abc' ) ),
	array( '[r.s]Item [rXs:index]: [a]\n[r.s:index][/r.s]', array(), array(), array( 'r.s' ), array( 'r.s_count' => '999' ) ),
	array( '[r]x[/r][!r]y[/!r]', array(), array(), array( 'r' ), array() ),
	array( '[g1]a[/g1][g2]b[/g2][INF]c[/INF]', array( true ), array(), array(), array() ),
	array( '[g1]a[/g1][_7]b[/_7]', array( 1, '_7' ), array(), null, array() ),
);
foreach ( $mails as $m ) {
	list( $body, $visible, $hidden, $repeaters, $counts ) = $m;
	$posted = array(
		'_wpcf7cf_hidden_groups'  => wp_json_encode( $hidden ),
		'_wpcf7cf_visible_groups' => wp_json_encode( $visible ),
		'_wpcf7cf_repeaters'      => null === $repeaters ? 'bad' : wp_json_encode( $repeaters ),
	) + $counts;
	$_POST  = wp_slash( $posted );
	$cf     = new CF7CF();
	$cf->set_hidden_fields_arrays();
	$form = WPCF7_ContactForm::get_template();
	$form->set_properties(
		array(
			'mail'     => array( 'body' => $body, 'subject' => 'S [g2]x[/g2]', 'use_html' => 1, 'exclude_blank' => false, 'attachments' => '' ),
			'mail_2'   => array( 'active' => true, 'body' => $body ),
			'messages' => array( 'mail_sent_ok' => 'Sent [g1]one[/g1][g2]two[/g2]' ),
		)
	);
	$cf->hide_hidden_mail_fields( $form, false, null );
	$emit(
		'mail',
		array(
			'posted' => $posted,
			'in'     => array( 'mail' => array( 'body' => $body, 'subject' => 'S [g2]x[/g2]', 'use_html' => 1, 'exclude_blank' => false, 'attachments' => '' ), 'mail_2' => array( 'active' => true, 'body' => $body ), 'messages' => array( 'mail_sent_ok' => 'Sent [g1]one[/g1][g2]two[/g2]' ) ),
			'out'    => array( 'mail' => $form->prop( 'mail' ), 'mail_2' => $form->prop( 'mail_2' ), 'messages' => $form->prop( 'messages' ) ),
		)
	);
}
$_POST = array();

$conditions = array(
	null,
	'text',
	array(),
	array( array( 'then_field' => 'g1', 'and_rules' => array( array( 'if_field' => 'a', 'operator' => 'equals', 'if_value' => '1/2 "é"' ) ) ) ),
	array( array( 'then_field' => 'g1', 'if_field' => 'a', 'operator' => 'not equals', 'if_value' => 'x' ), array( 'then_field' => 'g2', 'if_field' => 'b' ) ),
	array( 3 => array( 'if_field' => 'a' ) ),
	array( array( 'then_field' => 'g1', 'if_field' => null ) ),
);
$saved_options = array(
	null,
	array( 'animation' => 'no', 'animation_intime' => '50', 'license_key' => 'secret', 5 => 'x' ),
	array( 'notice_dismissed' => true, 'extra' => array( 'a' => 1 ) ),
);
$given = array( array(), array( '_wpcf7cf_options' => 'old', 'own' => 'kept', 7 => 'n' ) );
foreach ( $conditions as $ci => $condition ) {
	foreach ( $saved_options as $oi => $option ) {
		if ( $ci > 2 && $oi > 0 ) {
			continue;
		}
		$id = $form_of( '[text a]' );
		if ( null !== $condition ) {
			update_post_meta( $id, 'wpcf7cf_options', $condition );
		}
		if ( null === $option ) {
			delete_option( 'wpcf7cf_options' );
		} else {
			update_option( 'wpcf7cf_options', $option );
		}
		foreach ( $given as $fields ) {
			$fresh();
			wpcf7_contact_form( $id );
			$emit(
				'hidden',
				array(
					'id'     => $id,
					'meta'   => $condition,
					'option' => $option,
					'given'  => (object) $fields,
					'out'    => (object) wpcf7cf_form_hidden_fields( $fields ),
				)
			);
		}
	}
}

wp_set_current_user( 1 );
$pages = array(
	array( null, false ),
	array( null, true ),
	array( array( 'notice_dismissed' => 'true', 'animation' => 'no', 'animation_intime' => '<b>"5"</b>', 'conditions_ui' => 'text_only' ), false ),
	array( array( 'notice_dismissed' => '', 'animation' => 0, 'animation_outtime' => '', 'conditions_ui' => 'other' ), true ),
);
foreach ( $pages as $p ) {
	list( $option, $updated ) = $p;
	if ( null === $option ) {
		delete_option( 'wpcf7cf_options' );
	} else {
		update_option( 'wpcf7cf_options', $option );
	}
	$fresh();
	$_REQUEST = $updated ? array( 'settings-updated' => 'true' ) : array();
	ob_start();
	settings_fields( 'wpcf7cf_options' );
	$fields = ob_get_clean();
	ob_start();
	wpcf7cf_options_page();
	$html = ob_get_clean();
	$html = str_replace( array( $fields, wpcf7cf_get_dismiss_notice_nonce() ), array( '%fields%', '%nonce%' ), $html );
	$emit( 'page', array( 'option' => $option, 'updated' => $updated, 'out' => $html ) );
}
$_REQUEST = array();

$wpdb->query( 'ROLLBACK' );
