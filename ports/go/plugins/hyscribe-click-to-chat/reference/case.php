<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Runs one case of cases.php with Click to Chat 4.49 through the must-use
// plugin oracle.php and prints one JSON line: the case, what the port's
// host is asked and answers (the conditional tags, the post's fields and
// links, the escaping functions' answers), and what the plugin prints and
// enqueues. Run in the WordPress folder: php case.php <name>

$ctc_cases = require __DIR__ . '/cases.php';
$ctc_name  = $argv[1];
$ctc_def  = $ctc_cases[ $ctc_name ];
$ctc_def += [ 'options' => [], 'user' => 0, 'url' => '/', 'agent' => 'Mozilla/5.0 (X11; Linux x86_64)', 'run' => [] ];

$_SERVER['REQUEST_URI']     = $ctc_def['url'];
$_SERVER['HTTP_HOST']       = parse_url( getenv( 'CTC_HOME' ) ?: 'http://127.0.0.1', PHP_URL_HOST );
$_SERVER['HTTP_USER_AGENT'] = $ctc_def['agent'];
$_SERVER['REQUEST_METHOD']  = 'GET';
$q = parse_url( $ctc_def['url'], PHP_URL_QUERY );
if ( $q ) {
	parse_str( $q, $_GET );
}

$ctc_names = [ 'ht_ctc_chat_options', 'ht_ctc_othersettings', 'ht_ctc_plugin_details', 'ht_ctc_admin_settings', 'ht_ctc_code_blocks',
	'ht_ctc_cs_options', 'ht_ctc_woo_options', 'ht_ctc_group', 'ht_ctc_share', 'ht_ctc_switch', 'ht_ctc_greetings_options',
	'ht_ctc_greetings_settings', 'ht_ctc_greetings_1', 'ht_ctc_greetings_2', 'ht_ctc_s1', 'ht_ctc_s2', 'ht_ctc_s3', 'ht_ctc_s3_1',
	'ht_ctc_s4', 'ht_ctc_s5', 'ht_ctc_s6', 'ht_ctc_s7', 'ht_ctc_s7_1', 'ht_ctc_s8', 'ht_ctc_s99', 'ccw_options' ];
$ctc_options = array_fill_keys( $ctc_names, null );
$ctc_store   = ! empty( $ctc_def['activate'] ) || ! empty( $ctc_def['store'] );
if ( ! $ctc_store ) {
	$ctc_options = array_merge( $ctc_options, $ctc_def['options'] );
}
$GLOBALS['ctc_case'] = [ 'options' => $ctc_options, 'user' => $ctc_def['user'] ];

if ( ! empty( $ctc_def['pro'] ) ) {
	// As admin-data.php records the settings: with the Pro add-on's
	// constant, so its upgrade offers are left out.
	define( 'HT_CTC_PRO_VERSION', '2.29' );
}
require './wp-load.php';
if ( ! empty( $ctc_def['rtl'] ) ) {
	$GLOBALS['wp_locale']->text_direction = 'rtl';
}

$ctc_out = [];
// Posts the case adds, at fixed IDs, in the transaction rolled back after.
for ( $i = 1; $i <= (int) ( $ctc_def['posts'] ?? 0 ); $i++ ) {
	wp_insert_post( [ 'import_id' => 9000 + $i, 'post_title' => "Extra $i", 'post_status' => 'publish', 'post_author' => 1,
		'post_date' => "2026-01-0$i 10:00:00", 'post_content' => 'x', 'post_category' => [ 1 ] ] );
}
foreach ( (array) ( $ctc_def['meta'] ?? [] ) as $post => $meta ) {
	foreach ( $meta as $key => $value ) {
		update_post_meta( $post, $key, $value );
	}
}

if ( $ctc_store ) {
	// The case's options written for real in the rolled back transaction,
	// for an activation or a save.
	foreach ( $ctc_def['options'] as $option => $value ) {
		unset( $GLOBALS['ctc_case']['options'][ $option ] );
		update_option( $option, $value );
	}
	foreach ( $ctc_names as $option ) {
		if ( ! array_key_exists( $option, $ctc_def['options'] ) ) {
			unset( $GLOBALS['ctc_case']['options'][ $option ] );
			delete_option( $option );
		}
	}
}

if ( ! empty( $ctc_def['activate'] ) ) {
	if ( class_exists( 'HT_CTC_DB' ) ) {
		new HT_CTC_DB();
	} else {
		include HT_CTC_PLUGIN_DIR . 'new/inc/db/class-ht-ctc-db.php';
	}
	$after = [];
	foreach ( [ 'ht_ctc_othersettings', 'ht_ctc_chat_options', 'ht_ctc_plugin_details' ] as $option ) {
		$after[ $option ] = get_option( $option );
	}
	$ctc_out['activate'] = $after;
	$ctc_out['now']      = time();
	echo wp_json_encode( [ 'name' => $ctc_name, 'case' => $ctc_def, 'out' => $ctc_out ] ) . "\n";
	exit;
}

wp();
// The theme's loop, which leaves the last post as the global one.
while ( have_posts() ) {
	the_post();
}

function ctc_instance( $hook, $method ) {
	foreach ( $GLOBALS['wp_filter'][ $hook ]->callbacks ?? [] as $callbacks ) {
		foreach ( $callbacks as $cb ) {
			if ( is_array( $cb['function'] ) && is_object( $cb['function'][0] ) && $method === $cb['function'][1] ) {
				return $cb['function'];
			}
		}
	}
	return null;
}

function ctc_capture( $callable ) {
	if ( ! $callable ) {
		return null;
	}
	ob_start();
	call_user_func( $callable );
	return ob_get_clean();
}

foreach ( $ctc_def['run'] as $what ) {
	if ( is_array( $what ) ) {
		// A REST request: [ method, route, params ], as the settings page sends it.
		[ $method, $route, $params ] = $what;
		$request = new WP_REST_Request( $method, $route );
		$request->set_header( 'X-WP-Nonce', wp_create_nonce( 'wp_rest' ) );
		if ( 'GET' === $method ) {
			$request->set_query_params( $params );
		} else {
			$request->set_header( 'Content-Type', 'application/json' );
			$request->set_body( wp_json_encode( $params ) );
		}
		$response = rest_do_request( $request );
		$after    = [];
		foreach ( $ctc_names as $option ) {
			$after[ $option ] = get_option( $option );
		}
		$ctc_out['rest'][] = [ 'status' => $response->get_status(), 'data' => rest_get_server()->response_to_data( $response, false ), 'options' => $after ];
		continue;
	}
	if ( 'scripts' === $what ) {
		do_action( 'wp_enqueue_scripts' );
		$files = [];
		foreach ( [ 'style' => wp_styles(), 'script' => wp_scripts() ] as $kind => $deps ) {
			foreach ( $deps->queue as $handle ) {
				if ( 0 !== strpos( $handle, 'ht_ctc' ) ) {
					continue;
				}
				$d       = $deps->registered[ $handle ];
				$files[] = [ $kind, $handle, $d->src, $d->deps, $d->ver, $d->extra ];
			}
		}
		$ctc_out['scripts'] = $files;
		continue;
	}
	if ( 'chat' === $what ) {
		if ( ! wp_script_is( 'ht_ctc_app_js', 'registered' ) ) {
			do_action( 'wp_enqueue_scripts' );
		}
		$hook = null;
		foreach ( [ 'wp_footer', 'get_footer', 'wp_head' ] as $h ) {
			if ( ctc_instance( $h, 'chat' ) ) {
				$hook = $h;
			}
		}
		$ctc_out['hook']     = $hook;
		$ctc_out['chat']     = $hook ? ctc_capture( ctc_instance( $hook, 'chat' ) ) : null;
		$ctc_out['localize'] = wp_scripts()->get_data( 'ht_ctc_app_js', 'data' );
		continue;
	}
	if ( 'group' === $what || 'share' === $what ) {
		$ctc_out[ $what ] = ctc_capture( ctc_instance( 'wp_footer', $what ) );
		continue;
	}
	// A shortcode.
	$ctc_out['shortcodes'][] = do_shortcode( $what );
}

// What the host answers the port.
$conds = [];
foreach ( [ 'is_admin', 'is_home', 'is_front_page', 'is_singular', 'is_single', 'is_page', 'is_archive', 'is_category', 'is_tag',
	'is_tax', 'is_author', 'is_search', 'is_404', 'is_paged', 'is_rtl', 'is_feed', 'is_attachment', 'is_date', 'is_user_logged_in' ] as $tag ) {
	$conds[ $tag ] = (bool) $tag();
}
$id     = get_the_ID();
$object = get_queried_object();
$ids    = array_values( array_unique( array_filter( [ (int) $id, $object instanceof WP_Post ? $object->ID : 0 ] ) ) );
$posts  = [];
foreach ( $ids as $post ) {
	$terms = get_the_terms( $post, 'category' );
	$posts[ $post ] = [
		'permalink' => get_permalink( $post ),
		'title'     => the_title_attribute( [ 'post' => $post, 'echo' => false ] ),
		'type'      => get_post_type( $post ),
		'author'    => (int) get_post_field( 'post_author', $post ),
		'pagelevel' => get_post_meta( $post, 'ht_ctc_pagelevel', true ),
		'terms'     => is_array( $terms ) ? array_map( function ( $t ) {
			return (array) $t;
		}, $terms ) : [],
	];
}
$queried = null;
if ( $object instanceof WP_Post || $object instanceof WP_Term ) {
	$queried = (array) $object;
} elseif ( $object instanceof WP_User ) {
	$queried = [ 'ID' => $object->ID, 'display_name' => $object->display_name ];
}

// wp_kses() of what the plugin passed, answered with the recording off.
$GLOBALS['ctc_kses_off'] = true;
$kses = [];
foreach ( $GLOBALS['ctc_rec']['kses'] as [ $string, $allowed ] ) {
	$context = 'array' === $allowed ? 'post' : $allowed;
	$kses[ $context ][ $string ] = 'post' === $context ? wp_kses_post( $string ) : wp_kses( $string, $context );
}

echo wp_json_encode( [
	'name'  => $ctc_name,
	'case'  => $ctc_def,
	'host'  => [
		'conds'     => $conds,
		'id'        => (int) $id,
		'queried'   => $queried,
		'posts'     => $posts,
		'blogname'  => get_bloginfo( 'name' ),
		'permalink' => get_option( 'permalink_structure' ),
		'calls'     => $GLOBALS['ctc_rec']['calls'],
		'kses'      => $kses,
	],
	'actions' => $GLOBALS['ctc_rec']['actions'],
	'out'   => $ctc_out,
] ) . "\n";
