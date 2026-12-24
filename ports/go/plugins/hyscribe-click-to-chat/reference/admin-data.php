<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes the data the port's admin page embeds, from Click to Chat 4.49 in
// the PHP oracle with the must-use plugin oracle.php: the settings page as
// HT_CTC_Admin_Settings_Page::display() prints it (page.html), the field
// definitions of each settings group as get-fields answers them
// (fields.tsv) and the phone field's strings of each locale (phone.json),
// into the folder given. Then prints one JSON line for each state of the
// page, the localized data and the theme script, for tests/golden/admin.jsonl.gz.
// PRO 2.29 is declared, as the free plugin then prints no upgrade offers.
// Run in the WordPress folder: php admin-data.php <folder>

define( 'HT_CTC_PRO_VERSION', '2.29' );
$GLOBALS['ctc_case'] = [ 'user' => 1, 'options' => [
	'ht_ctc_othersettings'      => null,
	'ht_ctc_admin_settings'     => null,
	'ht_ctc_greetings_options'  => null,
	'ht_ctc_greetings_settings' => null,
	'ht_ctc_chat_options'       => null,
] ];
require './wp-load.php';
require_once ABSPATH . 'wp-admin/includes/admin.php';
wp_set_current_user( 1 );

$out = rtrim( $argv[1], '/' );
HT_CTC_Utils::load_file( 'new/admin2/views/class-ht-ctc-admin-settings-page.php' );
HT_CTC_Utils::load_file( 'new/admin2/views/class-ht-ctc-admin-settings-fields.php' );
HT_CTC_Utils::load_file( 'new/admin2/handlers/class-ht-ctc-admin-page-scripts.php' );
HT_CTC_Utils::load_file( 'new/tools/phone-field/class-ht-ctc-phone-field.php' );

function ctc_state( $options ) {
	foreach ( $options as $name => $value ) {
		$GLOBALS['ctc_case']['options'][ $name ] = $value;
	}
}

function ctc_hash( $s ) {
	return [ 'sha256' => hash( 'sha256', $s ), 'length' => strlen( $s ) ];
}

function ctc_page() {
	ob_start();
	HT_CTC_Admin_Settings_Page::display();
	return ob_get_clean();
}

$base = [
	'ht_ctc_othersettings'      => null,
	'ht_ctc_admin_settings'     => null,
	'ht_ctc_greetings_options'  => null,
	'ht_ctc_greetings_settings' => null,
	'ht_ctc_chat_options'       => null,
];
ctc_state( $base );
file_put_contents( "$out/page.html", ctc_page() );

$lines = '';
foreach ( HT_CTC_Admin_Settings_Fields::get_group_method_map() as $group => $method ) {
	// The upgrade offers' tab is left out.
	if ( 'pro-features' === $group ) {
		continue;
	}
	$variants = [ '' => $base ];
	if ( 'general-settings' === $group ) {
		$variants['no-intl'] = [ 'ht_ctc_othersettings' => [ 'no-intl' => '1' ] ];
	}
	if ( 'advanced-settings' === $group ) {
		$variants['warning'] = [
			'ht_ctc_greetings_options'  => [ 'greetings_template' => 'greetings-1' ],
			'ht_ctc_greetings_settings' => [ 'g_init' => 'open' ],
		];
	}
	foreach ( $variants as $variant => $options ) {
		ctc_state( $base );
		ctc_state( $options );
		$fields = HT_CTC_Admin_Settings_Fields::$method();
		if ( is_array( $fields ) && ! empty( $fields ) ) {
			$lines .= $group . "\t" . $variant . "\t" . wp_json_encode( $fields ) . "\n";
		}
	}
}
file_put_contents( "$out/fields.tsv", $lines );

$phone = [];
foreach ( HT_CTC_Phone_Field::locales() as $code ) {
	$strings = HT_CTC_Phone_Field::locale_strings( $code );
	if ( ! empty( $strings ) ) {
		$phone[ $code ] = $strings;
	}
}
file_put_contents( "$out/phone.json", wp_json_encode( [ 'locales' => HT_CTC_Phone_Field::locales(), 'strings' => $phone ] ) . "\n" );

// The golden states.
$states = [
	'base'   => [],
	'dark'   => [
		'ht_ctc_admin_settings' => [ 'theme' => 'dark', 'auto_save' => '1' ],
		'ht_ctc_othersettings'  => [ 'enable_group' => '1', 'enable_share' => '1', 'no-intl' => '1' ],
	],
	'system' => [
		'ht_ctc_admin_settings' => [ 'theme' => 'system' ],
		'ht_ctc_othersettings'  => [ 'enable_share' => '1' ],
		'ht_ctc_chat_options'   => [ 'number' => '+91 61234', 'style_desktop' => '7' ],
	],
	'odd'    => [ 'ht_ctc_admin_settings' => [ 'theme' => '<b>', 'auto_save' => 'yes' ] ],
];
$scripts = new HT_CTC_Admin_Page_Scripts();
$data    = new ReflectionMethod( $scripts, 'build_localize_data' );
$data->setAccessible( true );
foreach ( $states as $name => $options ) {
	ctc_state( $base );
	ctc_state( $options );
	$page = ctc_page();
	if ( getenv( 'CTC_DUMP' ) ) {
		file_put_contents( "$out/page-$name.html", $page );
	}
	ob_start();
	$scripts->add_theme_script();
	$theme = ob_get_clean();
	$var   = $data->invoke( $scripts );
	$var['wprest_nonce'] = '%nonce:wp_rest%';
	$var['nonce']        = '%nonce:ht_ctc_admin_nonce%';
	$json                = wp_json_encode( $var, JSON_HEX_TAG | JSON_HEX_AMP | JSON_HEX_APOS | JSON_HEX_QUOT );
	if ( getenv( 'CTC_DUMP' ) ) {
		file_put_contents( "$out/var-$name.json", $json );
	}
	echo wp_json_encode( [
		'state'   => $name,
		'options' => $options,
		'page'    => ctc_hash( $page ),
		'theme'   => $theme,
		'var'     => ctc_hash( $json ),
		'site'    => [ 'gmt_offset' => get_option( 'gmt_offset' ), 'locale' => get_user_locale() ],
		'calls'   => $GLOBALS['ctc_rec']['calls'],
	] ) . "\n";
}
