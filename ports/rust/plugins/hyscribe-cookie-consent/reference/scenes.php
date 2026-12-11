<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// States of the CookieYes tables and options for golden.sh. Run in the PHP
// container as www-data: `scenes.php snapshot`, then for each scene
// `scenes.php reset`, `scenes.php apply <scene>` and `scenes.php dump`.
require '/var/www/html/wp-load.php';
global $wpdb;

$tables = array( 'cky_banners', 'cky_cookie_categories', 'cky_cookies' );
$options = array( 'cky_settings', 'cky_banner_template' );
$snapshot = '/tmp/hyscribe-cookie-consent/base.json';

function table_rows( $table ) {
	global $wpdb;
	return $wpdb->get_results( "SELECT * FROM {$wpdb->prefix}$table", ARRAY_A );
}

function replace_rows( $table, $rows ) {
	global $wpdb;
	$wpdb->query( "DELETE FROM {$wpdb->prefix}$table" );
	foreach ( $rows as $row ) {
		$wpdb->insert( $wpdb->prefix . $table, $row );
	}
}

// The plugin keeps its table reads in transients that only its own writes clear.
function purge() {
	global $wpdb;
	$wpdb->query( "DELETE FROM {$wpdb->options} WHERE option_name LIKE '\_transient\_%cky%' OR option_name LIKE '\_transient\_timeout\_%cky%'" );
	wp_cache_flush();
}

function edit_banner( $id, $edit ) {
	global $wpdb;
	$row = $wpdb->get_row( $wpdb->prepare( "SELECT * FROM {$wpdb->prefix}cky_banners WHERE banner_id = %d", $id ), ARRAY_A );
	$settings = json_decode( $row['settings'], true );
	$contents = json_decode( $row['contents'], true );
	$edit( $settings, $contents, $row );
	$wpdb->update(
		$wpdb->prefix . 'cky_banners',
		array(
			'settings' => wp_json_encode( $settings ),
			'contents' => wp_json_encode( $contents ),
			'status'   => $row['status'],
		),
		array( 'banner_id' => $id )
	);
}

function edit_option( $name, $edit ) {
	$value = get_option( $name );
	$edit( $value );
	update_option( $name, $value );
}

function add_category( $slug, $names, $prior, $sell ) {
	global $wpdb;
	$wpdb->insert(
		$wpdb->prefix . 'cky_cookie_categories',
		array(
			'name'               => wp_json_encode( $names ),
			'slug'               => $slug,
			'description'        => wp_json_encode( array( 'en' => '<p>d</p>' ) ),
			'prior_consent'      => $prior,
			'visibility'         => 1,
			'priority'           => 0,
			'sell_personal_data' => $sell,
			'meta'               => '[]',
			'date_created'       => '2026-12-06 10:00:00',
			'date_modified'      => '2026-12-06 10:00:00',
		)
	);
	return $wpdb->insert_id;
}

function add_cookie( $category, $name, $domain, $pattern ) {
	global $wpdb;
	$wpdb->insert(
		$wpdb->prefix . 'cky_cookies',
		array(
			'name'          => $name,
			'slug'          => sanitize_title( $name ),
			'description'   => '{"en":"d"}',
			'duration'      => '{"en":"1 year"}',
			'domain'        => $domain,
			'category'      => $category,
			'type'          => 0,
			'discovered'    => 0,
			'url_pattern'   => $pattern,
			'meta'          => '[]',
			'date_created'  => '2026-12-06 10:00:00',
			'date_modified' => '2026-12-06 10:00:00',
		)
	);
}

$scenes = array(
	'default'       => function () {},
	'ccpa'          => function () {
		edit_banner( 1, function ( &$s, &$c, &$row ) { $row['status'] = 0; } );
		edit_banner( 2, function ( &$s, &$c, &$row ) { $row['status'] = 1; } );
	},
	'german'        => function () {
		edit_option( 'cky_settings', function ( &$o ) { $o['languages'] = array( 'selected' => array( 'en', 'de' ), 'default' => 'de' ); } );
		edit_option( 'cky_banner_template', function ( &$o ) { $o['de'] = $o['en']; } );
	},
	'portuguese'    => function () {
		edit_option( 'cky_settings', function ( &$o ) { $o['languages'] = array( 'selected' => array( 'pt', 'pt-br' ), 'default' => 'pt-pt' ); } );
		edit_option( 'cky_banner_template', function ( &$o ) { $o['pt'] = $o['en']; $o['pt-pt'] = $o['en']; } );
	},
	'no-template'   => function () {
		edit_option( 'cky_settings', function ( &$o ) { $o['languages'] = array( 'selected' => array( 'en', 'fr' ), 'default' => 'fr' ); } );
	},
	'connected'     => function () {
		edit_option( 'cky_settings', function ( &$o ) { $o['account']['connected'] = true; } );
	},
	'no-banner'     => function () {
		edit_banner( 1, function ( &$s, &$c, &$row ) { $row['status'] = 0; } );
	},
	'logs-off'      => function () {
		edit_option( 'cky_settings', function ( &$o ) { $o['consent_logs']['status'] = false; } );
	},
	'no-settings'   => function () {
		delete_option( 'cky_settings' );
	},
	'junk-settings' => function () {
		update_option( 'cky_settings', array( 'languages' => array( 'selected' => array( 'en', 5 ), 'default' => 7 ), 'account' => array( 'connected' => 'no' ), 'consent_logs' => array( 'status' => 1 ) ) );
	},
	'providers'     => function () {
		global $wpdb;
		$analytics = (int) $wpdb->get_var( "SELECT category_id FROM {$wpdb->prefix}cky_cookie_categories WHERE slug = 'analytics'" );
		$marketing = add_category( 'marketing', array( 'en' => 'Marketing & Ads', 'de' => 'Werbung' ), 0, 0 );
		add_cookie( 1, '_session', 'example.org', 'session.example' );
		add_cookie( $analytics, '_ga', '.example.org', 'google-analytics.com' );
		add_cookie( $analytics, '_gid', '.example.org', "google-analytics.com\ngoogletagmanager.com" );
		add_cookie( $analytics, '_gat', '', '' );
		add_cookie( $marketing, 'IDE', 'doubleclick.net', 'google-analytics.com' );
		add_cookie( $marketing, "<i>fb</i> \xc3\xa9", "a  b", 'facebook.net' );
		add_cookie( 99, 'orphan', 'x', 'orphan.example' );
	},
	'odd-names'     => function () {
		global $wpdb;
		$wpdb->update( $wpdb->prefix . 'cky_cookie_categories', array( 'name' => '{"en":"0"}' ), array( 'slug' => 'functional' ) );
		$wpdb->update( $wpdb->prefix . 'cky_cookie_categories', array( 'name' => '{"en":"Back\\\\\\\\slash \\u00e9 <script>x</script> &amp; &bogus;"}' ), array( 'slug' => 'analytics' ) );
		$wpdb->update( $wpdb->prefix . 'cky_cookie_categories', array( 'name' => 'not json' ), array( 'slug' => 'advertisement' ) );
		$wpdb->update( $wpdb->prefix . 'cky_cookie_categories', array( 'name' => '{"fr":"Fonct"}' ), array( 'slug' => 'performance' ) );
		add_category( 'Custom Slug!', array( 'en' => "Quote \" ' and\nline" ), 1, 0 );
		add_category( 'other', array(), 0, 1 );
	},
	'classic'       => function () {
		edit_banner( 1, function ( &$s ) { $s['settings']['type'] = 'classic'; $s['settings']['preferenceCenterType'] = 'popup'; } );
	},
	'banner-options' => function () {
		edit_banner( 1, function ( &$s ) {
			$s['settings']['position'] = 'bottom-left';
			$s['settings']['versionID'] = '6.0.0';
			$s['settings']['theme'] = '<b>dark</b>';
			$s['behaviours']['reloadBannerOnAccept']['status'] = 'yes';
			$s['behaviours']['loadAnalyticsByDefault']['status'] = '0';
			$s['config']['notice']['styles']['background-color'] = 'rgba(10, 20,30,0.55)';
			$s['config']['notice']['styles']['color'] = '#abc';
			$s['config']['preferenceCenter']['styles']['background-color'] = 'transparent';
			$s['config']['preferenceCenter']['styles']['color'] = 'red';
			$s['config']['notice']['elements']['buttons']['elements']['readMore']['status'] = true;
			$s['config']['notice']['elements']['buttons']['elements']['readMore']['meta']['noFollow'] = true;
			$s['config']['notice']['elements']['buttons']['elements']['readMore']['meta']['newTab'] = true;
		} );
	},
	'contents'      => function () {
		edit_banner( 1, function ( &$s, &$c ) {
			$c['en']['notice']['elements']['title'] = 'Hello <em>there</em> & "you"';
			$c['en']['notice']['elements']['description'] = '<p>We use <a href="https://example.org/p?a=1&b=2" class="x">cookies</a> &amp; &copy; <script>alert(1)</script></p>';
			$c['en']['notice']['elements']['privacyLink'] = 'https://example.org/my privacy?a=1&b=2';
			$c['en']['notice']['elements']['buttons']['elements']['accept'] = "It's [cky_accept_text] ok";
			$c['en']['preferenceCenter']['elements']['description'] = 'Pref <b>bold</b> text';
		} );
	},
	'empty-contents' => function () {
		edit_banner( 1, function ( &$s, &$c ) { $c = array(); } );
	},
	'junk-banner'   => function () {
		global $wpdb;
		$wpdb->update( $wpdb->prefix . 'cky_banners', array( 'settings' => 'junk', 'contents' => '[1,2]' ), array( 'banner_id' => 1 ) );
	},
	'ccpa-law'      => function () {
		edit_banner( 1, function ( &$s ) { $s['settings']['applicableLaw'] = 'ccpa'; } );
	},
);

$command = $argv[1] ?? '';
$scene = $argv[2] ?? '';
if ( 'list' === $command ) {
	echo implode( "\n", array_keys( $scenes ) ), "\n";
} elseif ( 'snapshot' === $command ) {
	$data = array( 'options' => array(), 'tables' => array() );
	foreach ( $options as $name ) {
		$data['options'][ $name ] = get_option( $name );
	}
	foreach ( $tables as $table ) {
		$data['tables'][ $table ] = table_rows( $table );
	}
	@mkdir( dirname( $snapshot ) );
	file_put_contents( $snapshot, serialize( $data ) );
} elseif ( 'reset' === $command ) {
	$data = unserialize( file_get_contents( $snapshot ) );
	foreach ( $data['options'] as $name => $value ) {
		update_option( $name, $value );
	}
	foreach ( $data['tables'] as $table => $rows ) {
		replace_rows( $table, $rows );
	}
	purge();
} elseif ( 'apply' === $command ) {
	$scenes[ $scene ]();
	purge();
} elseif ( 'dump' === $command ) {
	$out = array(
		'options'    => array(
			'cky_settings'        => get_option( 'cky_settings', null ),
			'cky_banner_template' => get_option( 'cky_banner_template', null ),
			'siteurl'             => get_option( 'siteurl' ),
		),
		'banners'    => table_rows( 'cky_banners' ),
		'categories' => table_rows( 'cky_cookie_categories' ),
		'cookies'    => table_rows( 'cky_cookies' ),
	);
	echo wp_json_encode( $out, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES ), "\n";
}
