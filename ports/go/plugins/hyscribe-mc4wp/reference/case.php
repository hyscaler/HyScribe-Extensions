<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Runs one golden case of cases.php in the PHP oracle, as a request would:
// the case's superglobals set, WordPress loaded with oracle.php (which
// records), then what the case renders or calls. Prints one JSON line: the
// inputs the port is given, what the host answered and what MC4WP did. The
// test key and its obfuscated form are masked.
//   MC_TEST_KEY=<key> php case.php <name>

$name  = $argv[1];
$cases = require __DIR__ . '/cases.php';
if ( ! isset( $cases[ $name ] ) ) {
	fwrite( STDERR, "no case $name\n" );
	exit( 2 );
}
$case = $cases[ $name ] + [ 'user' => 0, 'agent' => 'Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0',
	'uri' => '/sample-page/', 'get' => [], 'post' => null ];
$key  = getenv( 'MC_TEST_KEY' );
$now  = time();

$case['name']  = $name;
$case['mc4wp'] = array_merge( [ 'api_key' => $key, 'debug_log_level' => 'warning' ], $case['options'] ?? [] );
$resolve       = function ( $fields ) use ( &$resolve, $now ) {
	$out = [];
	foreach ( $fields as $k => $v ) {
		if ( $v === null ) {
			continue;
		}
		if ( is_array( $v ) ) {
			$out[ $k ] = $resolve( $v );
		} elseif ( preg_match( '/^@now-(\d+)$/', $v, $m ) ) {
			$out[ $k ] = (string) ( $now - (int) $m[1] );
		} else {
			$out[ $k ] = $v;
		}
	}
	return $out;
};
$uri = $case['uri'];
if ( $case['get'] ) {
	$uri .= ( strpos( $uri, '?' ) === false ? '?' : '&' ) . http_build_query( $case['get'] );
}
$_GET     = $case['get'];
$_POST    = $case['post'] === null ? [] : $resolve( $case['post'] );
$_REQUEST = array_merge( $_GET, $_POST );
$_SERVER  = array_merge( $_SERVER, [ 'REQUEST_METHOD' => $case['post'] === null ? 'GET' : 'POST', 'REQUEST_URI' => $uri,
	'HTTP_HOST' => '127.0.0.1:8081', 'SERVER_NAME' => '127.0.0.1', 'REMOTE_ADDR' => '203.0.113.9' ] );
if ( $case['agent'] !== '' ) {
	$_SERVER['HTTP_USER_AGENT'] = $case['agent'];
}
if ( isset( $case['accept'] ) ) {
	$_SERVER['HTTP_ACCEPT'] = $case['accept'];
}
if ( isset( $case['language'] ) ) {
	$_SERVER['HTTP_ACCEPT_LANGUAGE'] = $case['language'];
}
$_COOKIE = $case['cookie'] ?? [];
$GLOBALS['mc_case'] = $case;

register_shutdown_function( function () use ( $case, $key, $now, $uri ) {
	global $wpdb;
	$rec                   = $GLOBALS['mc_rec'];
	$GLOBALS['mc_kses_off'] = true;
	foreach ( $rec['kses'] as [ $string, $allowed ] ) {
		if ( $allowed === 'post' ) {
			mc_call( 'wp_kses_post', $string, wp_kses_post( $string ) );
		} elseif ( is_array( $allowed ) ) {
			mc_call( 'wp_kses', $string, wp_kses( $string, $allowed ) );
		}
	}
	$rec = $GLOBALS['mc_rec'];
	unset( $rec['kses'], $rec['hashes'] );
	$call = function ( $fn, $k, $v ) use ( &$rec ) {
		$rec['calls'][ $fn ][ (string) $k ] = $v;
	};
	$call( 'get_bloginfo', 'version', get_bloginfo( 'version' ) );
	$call( 'get_locale', '', get_locale() );
	foreach ( [ 'Y/m/d', 'H:i:s', 'timestamp' ] as $f ) {
		$call( 'current_time', $f, current_time( $f ) );
	}
	$call( 'current_user_can', 'manage_options', current_user_can( 'manage_options' ) );
	$user = wp_get_current_user();
	foreach ( [ 'user_email', 'ID', 'display_name', 'user_login' ] as $p ) {
		$call( 'user_property', $p, isset( $user->{$p} ) ? $user->{$p} : null );
	}
	$post = $GLOBALS['post'] ?? null;
	foreach ( [ 'ID', 'post_title', 'post_name' ] as $p ) {
		$call( 'post_property', $p, $post instanceof WP_Post && isset( $post->{$p} ) ? $post->{$p} : null );
	}
	foreach ( [ 'mc4wp', 'mc4wp_integrations', 'mc4wp_form_stylesheets', 'mc4wp_groupings_map', 'date_format' ] as $o ) {
		$call( 'get_option', $o, get_option( $o, null ) );
	}
	$forms = [];
	foreach ( range( 9001, 9009 ) as $id ) {
		$p = get_post( $id );
		$text = [];
		foreach ( get_post_meta( $id ) as $k => $values ) {
			if ( strpos( $k, 'text_' ) === 0 ) {
				$text[ substr( $k, 5 ) ] = $values[0];
			}
		}
		$forms[ $id ] = [ 'type' => $p->post_type, 'status' => $p->post_status, 'title' => $p->post_title,
			'content' => $p->post_content, 'settings' => get_post_meta( $id, '_mc4wp_settings', true ), 'text' => (object) $text ];
	}
	$wpdb->query( 'ROLLBACK' );
	$row = [ 'name' => $case['name'], 'kind' => $case['kind'], 'now' => $now, 'end' => time(), 'user' => (int) $case['user'],
		'uri' => $uri, 'agent' => $case['agent'], 'accept' => $case['accept'] ?? '', 'language' => $case['language'] ?? '',
		'cookie' => (object) ( $case['cookie'] ?? [] ), 'remote' => '203.0.113.9',
		'get' => (object) $case['get'], 'post' => (object) ( $GLOBALS['mc_post'] ?? [] ), 'shortcode' => $case['shortcode'] ?? '',
		'block' => $case['block'] ?? '', 'save' => $case['save'] ?? null, 'queue' => $case['queue'] ?? null,
		'forms' => $forms, 'calls' => $rec['calls'], 'out' => $GLOBALS['mc_out'] ?? [],
		'requests' => $rec['requests'], 'actions' => $rec['actions'], 'redirect' => $rec['redirect'] ?? null ];
	$json = wp_json_encode( $row, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
	$rand = substr( $key, 0, strrpos( $key, '-' ) );
	$json = str_replace( [ mc4wp_obfuscate_string( $key ), $rand ], [ '%obfuscated%', '%key%' ], $json );
	echo $json, "\n";
} );

require '/var/www/html/wp-load.php';

$GLOBALS['wp']->request = trim( (string) parse_url( $uri, PHP_URL_PATH ), '/' );
$GLOBALS['post'] = get_post( 2 );
$out = [];

$form = mc4wp_get_submitted_form();
if ( $form instanceof MC4WP_Form ) {
	$out['listener'] = [ 'errors' => $form->errors, 'event' => $form->last_event,
		'notices' => array_map( function ( $n ) {
			return [ $n->text, $n->type ];
		}, $form->notices ) ];
}

switch ( $case['kind'] ) {
	case 'render':
	case 'post':
	case 'campaigns':
		$out['html'] = isset( $case['block'] ) ? do_blocks( $case['block'] ) : do_shortcode( $case['shortcode'] ?? '' );
		break;
	case 'rest':
		$r = mc4wp( 'forms' )->handle_endpoint();
		$out['rest'] = is_wp_error( $r )
			? [ 'code' => $r->get_error_code(), 'message' => $r->get_error_message(), 'status' => $r->get_error_data()['status'] ]
			: [ 'status' => $r->get_status(), 'data' => $r->get_data() ];
		break;
	case 'comment':
		$submit = '<p class="form-submit"><input name="submit" type="submit" id="submit" class="submit" value="Post Comment" /></p>';
		$out['submit_field'] = apply_filters( 'comment_form_submit_field', $submit, [] );
		try {
			$i = mc4wp( 'integrations' )->get( 'wp-comment-form' );
			ob_start();
			if ( has_action( 'comment_form', [ $i, 'maybe_output_checkbox' ] ) ) {
				$i->maybe_output_checkbox();
			}
			$out['comment_form'] = ob_get_clean();
			ob_start();
			if ( has_action( 'wp_head', [ $i, 'print_css_reset' ] ) ) {
				$i->print_css_reset();
			}
			$out['head'] = ob_get_clean();
		} catch ( Exception $e ) {
			$out['error'] = $e->getMessage();
		}
		break;
	case 'admin':
		require_once ABSPATH . 'wp-admin/includes/admin.php';
		ob_start();
		( new MC4WP_Admin( new MC4WP_Admin_Tools(), new MC4WP_Admin_Messages() ) )->show_generals_setting_page();
		$page = ob_get_clean();
		preg_match( '/<span class="mc4wp-status[^"]*">[^<]*<\/span>/', $page, $status );
		preg_match( '/<input[^>]*id="mailchimp_api_key"[^>]*>/', $page, $input );
		preg_match( '/<table class="widefat striped" id="mc4wp-mailchimp-lists-overview">.*?<\/table>/s', $page, $table );
		preg_match( '/<div class="notice notice-error is-dismissible"><p>.*?<\/p><\/div>/s', $page, $notice );
		$out['admin'] = [ 'status' => $status[0] ?? '', 'input' => $input[0] ?? '', 'lists' => $table[0] ?? '', 'notice' => $notice[0] ?? '' ];
		break;
	case 'save':
		$out['saved'] = ( new MC4WP_Admin( new MC4WP_Admin_Tools(), new MC4WP_Admin_Messages() ) )->save_general_settings( $case['save'] );
		break;
	case 'refresh':
		mc4wp_refresh_mailchimp_lists();
		break;
	case 'queue':
		mc4wp( 'integrations' )->process_subscribe( $case['queue'] );
		break;
}

if ( in_array( $case['kind'], [ 'render', 'post' ], true ) ) {
	$prop   = new ReflectionProperty( MC4WP_Form_Manager::class, 'assets' );
	$assets = $prop->getValue( mc4wp( 'forms' ) );
	ob_start();
	$assets->load_stylesheets();
	$assets->load_scripts();
	$echo    = ob_get_clean();
	$scripts = wp_scripts();
	$styles  = wp_styles();
	$queue   = function ( $deps ) {
		return array_values( array_filter( $deps->queue, function ( $h ) {
			return strpos( $h, 'mc4wp' ) === 0;
		} ) );
	};
	$out['footer'] = [ 'echo' => $echo, 'scripts' => $queue( $scripts ), 'styles' => $queue( $styles ),
		'typo' => $scripts->get_data( 'mc4wp-email-typo-checker', 'data' ) ?: '',
		'submitted' => $scripts->get_data( 'mc4wp-forms-submitted', 'before' ) ?: [] ];
}
$GLOBALS['mc_out'] = $out;
