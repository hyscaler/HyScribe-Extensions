<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Header and Footer Scripts 2.4.2 does, as TSV, in the oracle
// with oracle.php active and the options of the state HFS_STATE names
// (states.php): where its three printing callbacks hook, what each prints on
// a page, on a post shown on its own with each kind of `_inpost_head_script`,
// in a feed and in the admin, and its settings page with the nonce masked.
// In `empty` also each meta as read, its menu entry, the migration of the
// legacy options from each stored state and its sanitizers. A callback that
// throws is recorded as `throws <class>`. Every database write is rolled
// back.

ini_set( 'display_errors', '0' );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
require_once ABSPATH . 'wp-admin/includes/template.php';
require_once ABSPATH . 'wp-admin/includes/screen.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-screen.php';

$hfs_state = getenv( 'HFS_STATE' );
$hfs       = $GLOBALS['jamify_hfs'];

function hfs_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

function hfs_row( ...$columns ) {
	echo implode( "\t", $columns ), "\n";
}

// What a callback prints as JSON, or the class of what it throws.
function hfs_print( $callback ) {
	ob_start();
	try {
		$callback();
	} catch ( Throwable $e ) {
		ob_end_clean();
		return 'throws ' . get_class( $e );
	}
	return hfs_json( ob_get_clean() );
}

// The nonce, which changes with the clock.
function hfs_mask( $html ) {
	return preg_replace( '/name="_wpnonce" value="[0-9a-f]+"/', 'name="_wpnonce" value="%nonce%"', $html );
}

// What the three callbacks print in the request as it stands.
function hfs_prints( $context ) {
	global $hfs, $hfs_state;
	foreach ( array( 'wp_head', 'wp_body_open', 'wp_footer' ) as $action ) {
		hfs_row( 'print', $hfs_state, $context, $action, hfs_print( array( $hfs, $action ) ) );
	}
}

global $wpdb;
$wpdb->query( 'START TRANSACTION' );
wp_set_current_user( 1 );

// The state's options as get_option() answers them, null for none.
$hfs_settings = array(
	'jamify_hfs_insert_header',
	'jamify_hfs_insert_body',
	'jamify_hfs_insert_footer',
	'jamify_hfs_insert_header_priority',
	'jamify_hfs_insert_body_priority',
	'jamify_hfs_insert_footer_priority',
	'jamify_hfs_allow_author',
	'jamify_hfs_allow_contributor',
	'jamify_hfs_clean_on_uninstall',
);
foreach ( $hfs_settings as $hfs_name ) {
	hfs_row( 'option', $hfs_state, $hfs_name, hfs_json( get_option( $hfs_name, null ) ) );
}

// Where the constructor hooked them, and the number PHP sorts the priority by.
foreach ( array( 'wp_head', 'wp_body_open', 'wp_footer' ) as $hfs_action ) {
	$hfs_priority = has_action( $hfs_action, array( $hfs, $hfs_action ) );
	hfs_row( 'hook', $hfs_state, $hfs_action, hfs_json( $hfs_priority ), hfs_json( (float) $hfs_priority ) );
}

// A page that is not singular: the main query has run no query.
hfs_prints( 'home' );

// A post shown on its own, with each kind of meta.
$hfs_metas = array(
	'keyed'  => array( 'synth_header_script' => '<script>p();</script>' ),
	'blank'  => array( 'synth_header_script' => '' ),
	'other'  => array( 'other' => 'x' ),
	'nested' => array( 'synth_header_script' => array( 'x' ) ),
	'number' => array( 'synth_header_script' => 5 ),
	'text'   => 'abc',
	'none'   => null,
);
foreach ( $hfs_metas as $hfs_name => $hfs_meta ) {
	$hfs_id = wp_insert_post(
		array(
			'post_title'   => "HFS $hfs_name",
			'post_status'  => 'publish',
			'post_content' => 'x',
		)
	);
	if ( null !== $hfs_meta ) {
		add_post_meta( $hfs_id, '_inpost_head_script', $hfs_meta );
	}
	$GLOBALS['wp_query']     = new WP_Query( array( 'p' => $hfs_id ) );
	$GLOBALS['wp_the_query'] = $GLOBALS['wp_query'];
	$GLOBALS['wp_query']->the_post();
	if ( 'empty' === $hfs_state ) {
		hfs_row( 'meta', $hfs_name, hfs_json( get_post_meta( $hfs_id, '_inpost_head_script', true ) ) );
	}
	hfs_prints( "singular-$hfs_name" );
	wp_reset_postdata();
}

// A feed.
$GLOBALS['wp_query']          = new WP_Query();
$GLOBALS['wp_query']->is_feed = true;
hfs_prints( 'feed' );

// The admin.
$GLOBALS['wp_query'] = new WP_Query();
set_current_screen( 'dashboard' );
hfs_prints( 'admin' );

// The settings page, which inc/options.php prints once a process.
ob_start();
settings_fields( 'header-and-footer-scripts' );
hfs_row( 'settings_fields', $hfs_state, hfs_json( hfs_mask( ob_get_clean() ) ) );
ob_start();
$hfs->jamify_hfs_options_panel();
hfs_row( 'page', $hfs_state, hfs_json( hfs_mask( ob_get_clean() ) ) );

if ( 'empty' === $hfs_state ) {
	$GLOBALS['admin_page_hooks']['options-general.php'] = 'settings';
	$hfs->admin_menu();
	foreach ( $GLOBALS['submenu']['options-general.php'] as $hfs_entry ) {
		if ( 'header-and-footer-scripts' === $hfs_entry[2] ) {
			hfs_row( 'menu', hfs_json( $hfs_entry ), get_plugin_page_hookname( 'header-and-footer-scripts', 'options-general.php' ) );
		}
	}

	// The migration on admin_init, from each stored state, before any
	// sanitizer of this request is registered, as on the first admin_init.
	$hfs_options = array(
		'shfs_insert_header',
		'shfs_insert_body',
		'shfs_insert_footer',
		'shfs_insert_header_priority',
		'shfs_insert_body_priority',
		'shfs_insert_footer_priority',
		'shfs_allow_author',
		'shfs_allow_contributor',
		'shfs_script_access_level',
		'jamify_hfs_insert_header',
		'jamify_hfs_insert_body',
		'jamify_hfs_insert_footer',
		'jamify_hfs_insert_header_priority',
		'jamify_hfs_insert_body_priority',
		'jamify_hfs_insert_footer_priority',
		'jamify_hfs_allow_author',
		'jamify_hfs_allow_contributor',
		'jamify_hfs_clean_on_uninstall',
	);
	$hfs_held = function () use ( $hfs_options ) {
		$held = array();
		foreach ( $hfs_options as $name ) {
			$held[ $name ] = get_option( $name, null );
		}
		return $held;
	};
	$hfs_cases = array(
		'none'   => array(),
		'copy'   => array(
			'shfs_insert_header'          => '<script>old();</script>',
			'shfs_insert_body'            => '<!-- b -->',
			'shfs_insert_footer'          => '<!-- f -->',
			'shfs_insert_header_priority' => '3',
			'shfs_insert_body_priority'   => '4',
			'shfs_insert_footer_priority' => '5',
			'shfs_allow_author'           => 'yes',
			'shfs_allow_contributor'      => 'no',
			'shfs_script_access_level'    => 'manage_options',
		),
		'kept'   => array(
			'shfs_insert_footer'       => 'old',
			'jamify_hfs_insert_footer' => 'new',
			'shfs_insert_body'         => 'old',
			'jamify_hfs_insert_body'   => '',
		),
		'array'  => array( 'shfs_insert_body_priority' => array( 1 ) ),
		'spaces' => array( 'shfs_insert_header' => '  x  ' ),
	);
	foreach ( $hfs_cases as $hfs_case => $hfs_stored ) {
		foreach ( $hfs_options as $hfs_name ) {
			remove_all_filters( "sanitize_option_$hfs_name" );
			delete_option( $hfs_name );
		}
		foreach ( $hfs_stored as $hfs_name => $hfs_value ) {
			update_option( $hfs_name, $hfs_value );
		}
		$hfs_before = $hfs_held();
		$hfs->admin_init();
		hfs_row( 'migrate', $hfs_case, hfs_json( $hfs_before ), hfs_json( $hfs_held() ) );
	}

	// The sanitizers register_setting() adds, as options.php runs them.
	$hfs_inputs = array(
		'trim' => array( '', '  x  ', "\t\n<script>\n</script>\n\r ", "\0a\x0B", 'a b', null, 5, true, false, array( 'x' ) ),
		'int'  => array( '10', ' 7 ', '-3', '+4', '1e3', '12abc', 'abc', '', '0x1A', '9999999999999999999', '-9999999999999999999', '1.9', '-1.9', '3.0e-2', '.5', "\n42", '1e400', '-0', null, true, false, array( 1 ), array(), 7, 2.7 ),
		'text' => array( 'yes', ' yes ', '<b>yes</b>', "a\nb", '%41b', '', null, true, 3, array( 'yes' ) ),
	);
	$hfs_kinds  = array(
		'jamify_hfs_insert_header'          => 'trim',
		'jamify_hfs_insert_body'            => 'trim',
		'jamify_hfs_insert_footer'          => 'trim',
		'jamify_hfs_insert_header_priority' => 'int',
		'jamify_hfs_insert_body_priority'   => 'int',
		'jamify_hfs_insert_footer_priority' => 'int',
		'jamify_hfs_allow_author'           => 'text',
		'jamify_hfs_allow_contributor'      => 'text',
		'jamify_hfs_clean_on_uninstall'     => 'text',
	);
	foreach ( $hfs_kinds as $hfs_option => $hfs_kind ) {
		foreach ( $hfs_inputs[ $hfs_kind ] as $hfs_input ) {
			try {
				$hfs_out = hfs_json( sanitize_option( $hfs_option, $hfs_input ) );
			} catch ( Throwable $e ) {
				$hfs_out = 'throws ' . get_class( $e );
			}
			hfs_row( 'sanitize', $hfs_option, hfs_json( $hfs_input ), $hfs_out );
		}
	}
}

$wpdb->query( 'ROLLBACK' );
