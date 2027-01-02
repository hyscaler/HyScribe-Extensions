<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Contact Form 7's admin screens and their saves, into tests/golden/admin.tsv.
// Without arguments it adds the users and forms of the run (deleted after),
// then runs each case of $cases in a PHP process of its own as admin.php
// runs a plugin page: the menu, `admin_init`, the page's `load-` hook, then
// the page's hook, whose output it keeps as it was made, before wp_kses().
// A save, copy or delete keeps the redirect or wp_die() message and the
// form's rows after, each case rolled back. The run's forms are posts 7001 to 7004; nonces print as
// %nonce:<action>%, a new form's ID as %new%, the time and hashes masked.
//
// Rows: `form`, a form of the run: its number, ID, title, author's display
// name, local date and properties as JSON, with its locale, hash and stored
// configuration errors; `page`, a screen: case, user,
// page, query, filtered (DISALLOW_UNFILTERED_HTML), output; `save`, a write:
// case, user, query, posted form as JSON, filtered, its answer as JSON;
// `news`, what the dashboard's News widget fetches by Ajax (below). Text
// fields are hex.
//
// Run by admin-addon-golden.php, which defines CF7_GOLDEN_ADDON, it runs
// its own cases with the test add-on of oracle.php on, each row ending in
// the entries the add-on logged on the admin's hooks.
//
// Run by admin-scripts-golden.php, which defines CF7_GOLDEN_SCRIPTS, each
// case runs the page's `load-` hook and then `admin_enqueue_scripts`, as
// admin-header.php fires it, and prints, after its `case` row (case, user,
// page, query and hook suffix), the scripts and styles the screen has as
// scripts-golden.php prints the front end's: `registered`, `enqueued`
// (core's `dashboard` kept too), `translations`, `inline` (the `before`
// script of wpcf7-admin) and `printed` (the plugin's style tags, head and
// footer script tags). Then `rest` rows: requests to
// /contact-form-7/v1/contact-forms/<id> as the editor's script sends them
// (case, user, method, ID, body params as JSON, status, answer as JSON),
// and `errors` rows: what WPCF7_ConfigValidator's restore() and
// collect_error_messages(), entities decoded, make of a stored
// `_config_validation` (case, stored value as JSON, messages as JSON).
//
// Run by integration-golden.php, which defines CF7_GOLDEN_INTEGRATION, it
// runs the Integration page's cases, each over a state of the `wpcf7`
// option that the run commits before the case's process starts, as the
// services read it when they load, and puts back after: `state` rows
// first (name, the option as JSON), then `page` and `save` rows whose
// last field is the state; a save's answer has the option as it is
// stored after it (`option`, serialized, hex) in place of the forms'
// rows. A user who may not open the page gets admin.php's refusal.

const USERS = array(
	1 => 'administrator',
	801 => 'editor',
	802 => 'author',
	803 => 'contributor',
);

function cf7_golden_forms() {
	return array_map( 'intval', explode( ',', (string) get_option( 'cf7_golden_forms' ) ) );
}

function cf7_golden_mask( $text ) {
	$new = (int) get_option( 'cf7_golden_new' );
	$ids = array_merge( array( -1, 999999 ), cf7_golden_forms(), $new ? array( $new ) : array() );
	$actions = array( 'bulk-posts', 'wpcf7-bulk-validate', 'closedpostboxes', 'meta-box-order' );
	foreach ( array( 'recaptcha', 'turnstile', 'sendinblue', 'stripe', 'constant-contact' ) as $service ) {
		$actions[] = "wpcf7-$service-setup";
	}
	foreach ( $ids as $id ) {
		foreach ( array( 'save', 'copy', 'delete' ) as $verb ) {
			$actions[] = "wpcf7-$verb-contact-form_$id";
		}
	}
	foreach ( $actions as $action ) {
		$text = str_replace( wp_create_nonce( $action ), '%nonce:' . $action . '%', $text );
	}
	if ( $new ) {
		$text = preg_replace( '/(?<![0-9])' . $new . '(?![0-9])/', '%new%', $text );
	}
	return $text;
}

// The cases: name, user, page, query, posted form (a save) or null, and
// whether the site has DISALLOW_UNFILTERED_HTML.
function cf7_golden_cases() {
	$cases = array();
	$edit = static fn ( $n, $more = '' ) => "post=%form:$n%&action=edit$more";
	foreach ( USERS as $user => $role ) {
		$cases[] = array( "list-$role", $user, 'wpcf7', '' );
		$cases[] = array( "edit-$role", $user, 'wpcf7', $edit( 0 ) );
		$cases[] = array( "edit-other-$role", $user, 'wpcf7', $edit( 1 ) );
	}
	foreach ( array( 1, 801 ) as $user ) {
		$role = USERS[ $user ];
		$cases[] = array( "new-$role", $user, 'wpcf7-new', '' );
		$cases[] = array( "edit-errors-$role", $user, 'wpcf7', $edit( 2 ) );
	}
	$cases[] = array( 'list-search', 1, 'wpcf7', 's=Feedback' );
	$cases[] = array( 'list-search-none', 1, 'wpcf7', 's=%3Cnothing%3E' );
	$cases[] = array( 'list-title-desc', 1, 'wpcf7', 'orderby=title&order=desc' );
	$cases[] = array( 'list-author-asc', 1, 'wpcf7', 'orderby=author&order=asc' );
	$cases[] = array( 'list-date-desc', 1, 'wpcf7', 'orderby=date&order=desc' );
	$cases[] = array( 'list-paged', 1, 'wpcf7', 'paged=2', null, false, 2 );
	$cases[] = array( 'list-paged-first', 1, 'wpcf7', '', null, false, 2 );
	$cases[] = array( 'list-paged-past', 1, 'wpcf7', 'paged=9', null, false, 2 );
	foreach ( array( 'created', 'saved', 'deleted', 'failed', 'other' ) as $message ) {
		$cases[] = array( "list-message-$message", 1, 'wpcf7', "message=$message" );
	}
	$cases[] = array( 'list-validated', 1, 'wpcf7', 'message=validated', null, false, 0, true );
	$cases[] = array( 'list-validate', 1, 'wpcf7', 'action=validate' );
	$cases[] = array( 'list-validate-editor', 801, 'wpcf7', 'action=validate' );
	$cases[] = array( 'list-validate-author', 802, 'wpcf7', 'action=validate' );
	$cases[] = array( 'list-validated-state', 1, 'wpcf7', '', null, false, 0, true );
	$cases[] = array( 'edit-saved', 1, 'wpcf7', $edit( 0, '&message=saved&active-tab=1' ) );
	$cases[] = array( 'edit-created', 1, 'wpcf7', $edit( 3, '&message=created&active-tab=mail-panel' ) );
	$cases[] = array( 'edit-missing', 1, 'wpcf7', 'post=999999&action=edit' );
	$cases[] = array( 'new-message', 1, 'wpcf7-new', 'message=failed' );
	$cases[] = array( 'integration', 1, 'wpcf7-integration', '' );
	foreach ( array( 1, 801, 802 ) as $user ) {
		$cases[] = array( 'dashboard-' . USERS[ $user ], $user, 'wpcf7-dashboard', '' );
	}
	$cases[] = array( 'dashboard-none', 1, 'wpcf7-dashboard', '', null, false, 0, false, true );
	$cases[] = array( 'dashboard-validated', 1, 'wpcf7-dashboard', 'message=saved', null, false, 0, true );

	$mail = array(
		'recipient' => ' [_site_admin_email] ',
		'sender' => 'Site <admin@default-install.test>',
		'subject' => 'Hello "[your-subject]"',
		'additional_headers' => "Reply-To: [your-email]\r\n\r\n  Cc: x@example.test  \n",
		'body' => "Line <b>one</b>\r\n[your-message]\n",
		'attachments' => '',
		'use_html' => '1',
		'exclude_blank' => '1',
	);
	$post = array(
		'post_title' => 'New & "quoted" <form>',
		'wpcf7-locale' => 'en_US',
		'wpcf7-form' => "  <p>[text* your-name]</p>\r\n<script>x</script>[email* your-email] [submit \"Send\"]  ",
		'wpcf7-mail' => $mail,
		'wpcf7-mail-2' => array( 'active' => '1', 'recipient' => '[your-email]', 'sender' => 'x', 'subject' => 's', 'body' => 'b' ),
		'wpcf7-messages' => array( 'mail_sent_ok' => ' Thanks! ', 'unknown_key' => 'kept out' ),
		'wpcf7-additional-settings' => "  demo_mode: on\r\n",
		'active-tab' => 'Mail Panel!',
	);
	foreach ( array( 1, 801, 802 ) as $user ) {
		$role = USERS[ $user ];
		$cases[] = array( "save-new-$role", $user, 'wpcf7', 'action=save', $post + array( 'post_ID' => '-1', '_wpnonce' => '%nonce:wpcf7-save-contact-form_-1%' ) );
		$cases[] = array( "save-$role", $user, 'wpcf7', 'action=save', $post + array( 'post_ID' => '%form:0%', '_wpnonce' => '%nonce:wpcf7-save-contact-form_%form:0%%' ) );
		$cases[] = array( "copy-$role", $user, 'wpcf7', 'action=copy&post=%form:1%&_wpnonce=%nonce:wpcf7-copy-contact-form_%form:1%%', array() );
		$cases[] = array( "delete-$role", $user, 'wpcf7', 'action=delete', array( 'post_ID' => '%form:1%', '_wpnonce' => '%nonce:wpcf7-delete-contact-form_%form:1%%' ) );
	}
	$cases[] = array( 'save-new-filtered', 1, 'wpcf7', 'action=save', $post + array( 'post_ID' => '-1', '_wpnonce' => '%nonce:wpcf7-save-contact-form_-1%' ), true );
	$cases[] = array( 'save-filtered', 801, 'wpcf7', 'action=save', $post + array( 'post_ID' => '%form:0%', '_wpnonce' => '%nonce:wpcf7-save-contact-form_%form:0%%' ), true );
	$cases[] = array( 'save-partial', 1, 'wpcf7', 'action=save', array( 'post_ID' => '%form:0%', '_wpnonce' => '%nonce:wpcf7-save-contact-form_%form:0%%', 'post_title' => '' ) );
	$cases[] = array( 'save-bad-nonce', 1, 'wpcf7', 'action=save', $post + array( 'post_ID' => '%form:0%', '_wpnonce' => 'bad' ) );
	$cases[] = array( 'save-wrong-form-nonce', 1, 'wpcf7', 'action=save', $post + array( 'post_ID' => '%form:0%', '_wpnonce' => '%nonce:wpcf7-save-contact-form_%form:1%%' ) );
	$cases[] = array( 'save-missing', 1, 'wpcf7', 'action=save', $post + array( 'post_ID' => '999999', '_wpnonce' => '%nonce:wpcf7-save-contact-form_999999%' ) );
	$cases[] = array( 'copy-post-id', 1, 'wpcf7', 'action=copy', array( 'post_ID' => '%form:0%', '_wpnonce' => '%nonce:wpcf7-copy-contact-form_%form:0%%' ) );
	$cases[] = array( 'copy-missing', 1, 'wpcf7', 'action=copy&post=999999&_wpnonce=%nonce:wpcf7-copy-contact-form_999999%', array() );
	$cases[] = array( 'copy-bad-nonce', 1, 'wpcf7', 'action=copy&post=%form:1%&_wpnonce=bad', array() );
	$cases[] = array( 'delete-get', 1, 'wpcf7', 'action=delete&post=%form:1%&_wpnonce=%nonce:wpcf7-delete-contact-form_%form:1%%', array() );
	$cases[] = array( 'delete-bulk', 1, 'wpcf7', 'action=delete&post[]=%form:1%&post[]=%form:2%&_wpnonce=%nonce:bulk-posts%', array() );
	$cases[] = array( 'delete-bulk-editor', 801, 'wpcf7', 'action=delete&post[]=%form:1%&post[]=%form:2%&_wpnonce=%nonce:bulk-posts%', array() );
	$cases[] = array( 'delete-bulk-author', 802, 'wpcf7', 'action=delete&post[]=%form:1%&_wpnonce=%nonce:bulk-posts%', array() );
	$cases[] = array( 'delete-bulk-none', 1, 'wpcf7', 'action=delete&post[]=999999&_wpnonce=%nonce:bulk-posts%', array() );
	$cases[] = array( 'delete-bad-nonce', 1, 'wpcf7', 'action=delete', array( 'post_ID' => '%form:1%', '_wpnonce' => 'bad' ) );
	if ( defined( 'CF7_GOLDEN_INTEGRATION' ) ) {
		return cf7_golden_integration_cases();
	}
	if ( defined( 'CF7_GOLDEN_SCRIPTS' ) ) {
		$cases = array();
		foreach ( array( 1, 801, 802 ) as $user ) {
			$role = USERS[ $user ];
			$cases[] = array( "list-$role", $user, 'wpcf7', '' );
			$cases[] = array( "edit-$role", $user, 'wpcf7', $edit( 0 ) );
			$cases[] = array( "edit-errors-$role", $user, 'wpcf7', $edit( 2 ) );
			$cases[] = array( "dashboard-$role", $user, 'wpcf7-dashboard', '' );
		}
		foreach ( array( 1, 801 ) as $user ) {
			$cases[] = array( 'new-' . USERS[ $user ], $user, 'wpcf7-new', '' );
		}
		$cases[] = array( 'edit-missing', 1, 'wpcf7', 'post=999999&action=edit' );
		$cases[] = array( 'edit-rtl', 1, 'wpcf7', $edit( 2 ), null, false, 0, false, false, true );
		return $cases;
	}
	if ( defined( 'CF7_GOLDEN_ADDON' ) ) {
		return array(
			array( 'addon-edit', 1, 'wpcf7', $edit( 0 ) ),
			array( 'addon-edit-tab', 1, 'wpcf7', $edit( 1, '&active-tab=addon-panel' ) ),
			array( 'addon-edit-author', 802, 'wpcf7', $edit( 0 ) ),
			array( 'addon-new', 1, 'wpcf7-new', '' ),
			array( 'addon-save', 1, 'wpcf7', 'action=save', $post + array( 'post_ID' => '%form:0%', '_wpnonce' => '%nonce:wpcf7-save-contact-form_%form:0%%', 'addon-field' => '1' ) ),
			array( 'addon-save-new', 801, 'wpcf7', 'action=save', $post + array( 'post_ID' => '-1', '_wpnonce' => '%nonce:wpcf7-save-contact-form_-1%' ) ),
			array( 'addon-copy', 1, 'wpcf7', 'action=copy&post=%form:2%&_wpnonce=%nonce:wpcf7-copy-contact-form_%form:2%%', array() ),
			array( 'addon-copy-post-id', 801, 'wpcf7', 'action=copy', array( 'post_ID' => '%form:1%', '_wpnonce' => '%nonce:wpcf7-copy-contact-form_%form:1%%' ) ),
		);
	}
	return $cases;
}

const CF7_GOLDEN_ADMIN_HOOKS = array( 'wpcf7_editor_panels', 'wpcf7_admin_footer', 'wpcf7_copy', 'wpcf7_after_create', 'wpcf7_after_update', 'wpcf7_after_save' );

// With the add-on, a tab and the entries it logged on the admin's hooks, hex.
function cf7_golden_hooks() {
	if ( ! defined( 'CF7_GOLDEN_ADDON' ) ) {
		return '';
	}
	$log = '/tmp/cf7-golden/hooks.log';
	$lines = file_exists( $log ) ? explode( "\n", rtrim( file_get_contents( $log ), "\n" ) ) : array();
	$kept = array_filter( $lines, static fn ( $line ) => in_array( json_decode( $line, true )[0] ?? null, CF7_GOLDEN_ADMIN_HOOKS, true ) );
	return "\t" . bin2hex( cf7_golden_mask( implode( "\n", $kept ) ) );
}

// %form:<n>% to the run's IDs and %nonce:<action>% to the user's nonces.
function cf7_golden_fill( $text ) {
	$forms = cf7_golden_forms();
	$text = preg_replace_callback( '/%form:([0-9]+)%/', static fn ( $m ) => (string) $forms[ (int) $m[1] ], $text );
	return preg_replace_callback( '/%nonce:([^%]+)%/', static fn ( $m ) => wp_create_nonce( $m[1] ), $text );
}

function cf7_golden_fill_deep( $value ) {
	if ( is_array( $value ) ) {
		$out = array();
		foreach ( $value as $key => $item ) {
			$out[ $key ] = cf7_golden_fill_deep( $item );
		}
		return $out;
	}
	return cf7_golden_fill( $value );
}

function cf7_golden_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

class CF7_Golden_Stop extends Exception {}

// One case's request, in this process, before the menu is built.
function cf7_golden_request( $index ) {
	global $wpdb, $plugin_page, $pagenow, $typenow;
	$case = cf7_golden_cases()[ $index ];
	list( $name, $user, $page, $query ) = $case;
	$posted = $case[4] ?? null;
	$filtered = $case[5] ?? false;
	$per_page = $case[6] ?? 0;
	$validated = $case[7] ?? false;
	$empty = $case[8] ?? false;
	if ( $case[9] ?? false ) {
		$GLOBALS['wp_locale']->text_direction = 'rtl';
	}
	if ( $filtered ) {
		define( 'DISALLOW_UNFILTERED_HTML', true );
	}
	$wpdb->query( 'START TRANSACTION' );
	wp_set_current_user( $user );
	if ( 'wpcf7-dashboard' === $page ) {
		// No update offered, as HyScribe tells an extension of none.
		add_filter( 'site_transient_update_plugins', static function ( $value ) {
			if ( is_object( $value ) ) {
				unset( $value->response[ WPCF7_PLUGIN_BASENAME ] );
			}
			return $value;
		} );
	}
	if ( $empty ) {
		$wpdb->query( "DELETE FROM $wpdb->posts WHERE post_type = 'wpcf7_contact_form'" );
	}
	if ( $per_page ) {
		update_user_meta( $user, 'wpcf7_contact_forms_per_page', $per_page );
	}
	if ( $validated ) {
		WPCF7::update_option( 'bulk_validate', array( 'timestamp' => 1, 'version' => WPCF7_VERSION, 'count_valid' => 2, 'count_invalid' => 1 ) );
	}
	$filled = cf7_golden_fill( "page=$page" . ( '' === $query ? '' : "&$query" ) );
	parse_str( $filled, $get );
	$_GET = $get;
	$_POST = null === $posted ? array() : wp_slash( cf7_golden_fill_deep( $posted ) );
	$_REQUEST = array_merge( $_GET, $_POST );
	$_GET = wp_slash( $_GET );
	$_REQUEST = wp_slash( $_REQUEST );
	$_SERVER['REQUEST_METHOD'] = null === $posted ? 'GET' : 'POST';
	$_SERVER['REQUEST_URI'] = '/wp-admin/admin.php?' . $filled;
	$pagenow = 'admin.php';
	$typenow = '';
	$plugin_page = $page;

	add_filter( 'wp_redirect', static function ( $location, $status ) {
		throw new CF7_Golden_Stop( cf7_golden_json( array( 'redirect' => $location, 'status' => $status ) ) );
	}, 10, 2 );
	add_filter( 'wp_die_handler', static fn () => static function ( $message, $die_title, $args ) {
		$text = is_wp_error( $message ) ? $message->get_error_message() : $message;
		throw new CF7_Golden_Stop( cf7_golden_json( array( 'die' => $text, 'status' => $args['response'] ?? 500 ) ) );
	} );

	return $case;
}

// A page prints its markup as it was made, before wp_kses(): the `pre_kses`
// filter keeps what each call hands it (the formatters' and the notices'
// wp_kses_post()) and lets a token through in its place, which
// cf7_golden_raw() puts back. wp_kses() took out the C0 controls before.
function cf7_golden_unsanitized( &$raw ) {
	return static function ( $content ) use ( &$raw ) {
		$raw[] = $content;
		return 'cf7raw-' . ( count( $raw ) - 1 ) . '-end';
	};
}

function cf7_golden_raw( $printed, $raw ) {
	for ( $at = count( $raw ) - 1; $at >= 0; $at-- ) {
		$printed = str_replace( "cf7raw-$at-end", $raw[ $at ], $printed );
	}
	return $printed;
}

// The case's page after the menu: prints its row.
function cf7_golden_case( $case ) {
	global $wpdb, $plugin_page;
	list( $name, $user, $page, $query ) = $case;
	$posted = $case[4] ?? null;
	$filtered = $case[5] ?? false;
	do_action( 'admin_init' );
	$hook = get_plugin_page_hook( $plugin_page, 'wpcf7-dashboard' );
	$before = (int) $wpdb->get_var( "SELECT MAX(ID) FROM $wpdb->posts" );
	$answer = null;
	@unlink( '/tmp/cf7-golden/hooks.log' );
	if ( defined( 'CF7_GOLDEN_SCRIPTS' ) ) {
		ob_start();
		try {
			set_current_screen( $hook );
			do_action( 'load-' . $hook );
		} catch ( CF7_Golden_Stop $stop ) {
		}
		do_action( 'admin_enqueue_scripts', $hook );
		ob_end_clean();
		echo "case\t$name\t$user\t$page\t", bin2hex( $query ), "\t$hook\n";
		cf7_golden_scripts( $name );
		$wpdb->query( 'ROLLBACK' );
		return;
	}
	$raw = array();
	if ( null === $posted ) {
		add_filter( 'pre_kses', cf7_golden_unsanitized( $raw ), PHP_INT_MAX );
	}
	ob_start();
	try {
		set_current_screen( $hook );
		do_action( 'load-' . $hook );
		do_action( $hook );
	} catch ( CF7_Golden_Stop $stop ) {
		$answer = json_decode( $stop->getMessage(), true );
	}
	$printed = cf7_golden_raw( ob_get_clean(), $raw );
	if ( null === $posted ) {
		$out = null === $answer ? $printed : cf7_golden_json( $answer );
		$state = isset( $case[10] ) ? "\t" . $case[10] : '';
		echo "page\t$name\t$user\t$page\t", bin2hex( $query ), "\t", $filtered ? 1 : 0, "\t", bin2hex( cf7_golden_mask( $out ) ), cf7_golden_hooks(), $state, "\n";
	} else {
		$new = (int) $wpdb->get_var( $wpdb->prepare( "SELECT MAX(ID) FROM $wpdb->posts WHERE ID > %d AND post_type = 'wpcf7_contact_form'", $before ) );
		if ( $new ) {
			update_option( 'cf7_golden_new', $new );
		}
		$answer = $answer ?? array( 'printed' => $printed );
		if ( defined( 'CF7_GOLDEN_INTEGRATION' ) ) {
			$answer['option'] = bin2hex( (string) $wpdb->get_var( "SELECT option_value FROM $wpdb->options WHERE option_name = 'wpcf7'" ) );
			echo "save\t$name\t$user\t", bin2hex( $query ), "\t", bin2hex( cf7_golden_mask( cf7_golden_json( $posted ) ) ), "\t0\t", bin2hex( cf7_golden_mask( cf7_golden_json( $answer ) ) ), "\t", $case[10], "\n";
			$wpdb->query( 'ROLLBACK' );
			return;
		}
		$answer['rows'] = array();
		foreach ( array_filter( array_merge( cf7_golden_forms(), array( $new ) ) ) as $id ) {
			$post = get_post( $id );
			if ( ! $post ) {
				$answer['rows'][ "post $id" ] = null;
				continue;
			}
			$row = array();
			foreach ( array( 'post_title', 'post_content', 'post_status', 'post_type', 'post_author', 'post_name', 'comment_status', 'ping_status' ) as $field ) {
				$row[ $field ] = (string) $post->$field;
			}
			$row['modified'] = $post->post_modified_gmt > '2026-01-01' ? '%now%' : $post->post_modified_gmt;
			$metas = $wpdb->get_results( $wpdb->prepare( "SELECT meta_key, meta_value FROM $wpdb->postmeta WHERE post_id = %d ORDER BY meta_id", $id ) );
			foreach ( $metas as $meta ) {
				$value = maybe_unserialize( $meta->meta_value );
				$row['meta'][] = array( $meta->meta_key, '_hash' === $meta->meta_key ? '%hash%' : $value );
			}
			$answer['rows'][ "post $id" ] = $row;
		}
		$json = cf7_golden_mask( cf7_golden_json( $answer ) );
		$json = preg_replace( '/"timestamp":[0-9]+/', '"timestamp":"%now%"', $json );
		echo "save\t$name\t$user\t", bin2hex( $query ), "\t", bin2hex( cf7_golden_mask( cf7_golden_json( $posted ) ) ), "\t", $filtered ? 1 : 0, "\t", bin2hex( $json ), cf7_golden_hooks(), "\n";
	}
	$wpdb->query( 'ROLLBACK' );
}

// The run's users and forms, committed for the cases' processes.
function cf7_golden_setup() {
	global $wpdb;
	foreach ( USERS as $id => $role ) {
		if ( 1 === $id ) {
			continue;
		}
		$wpdb->insert( $wpdb->users, array(
			'ID' => $id,
			'user_login' => "cf7-$role",
			'user_pass' => '',
			'user_nicename' => "cf7-$role",
			'user_email' => "cf7-$role@example.test",
			'user_registered' => '2026-11-01 00:00:00',
			'display_name' => 'The ' . ucfirst( $role ),
		) );
		update_user_meta( $id, $wpdb->prefix . 'capabilities', array( $role => true ) );
	}
	wp_set_current_user( 1 );
	$wpdb->query( "ALTER TABLE $wpdb->posts AUTO_INCREMENT = 7001" );
	$specs = array(
		array( 1, null, '', '2026-11-02 09:30:00' ),
		array( 801, 'Feedback & <More> "quoted"', "subscribers_only: true\ndemo_mode: on\nskip_mail: on\ndo_not_store: true", '2026-11-03 14:05:00' ),
		array( 1, 'Broken mail', '', '2026-11-03 14:05:00' ),
		array( 801, 'Zebra', "\n\nflamingo_email: [your-email]\n", '2026-11-05 23:59:00' ),
	);
	$ids = array();
	foreach ( $specs as $at => $spec ) {
		wp_set_current_user( $spec[0] );
		$form = WPCF7_ContactForm::get_template( array( 'title' => $spec[1] ?? 'Contact form 1', 'locale' => 'en_US' ) );
		$props = array( 'additional_settings' => $spec[2] );
		if ( 2 === $at ) {
			$mail = $form->prop( 'mail' );
			$mail['recipient'] = 'not an address';
			$mail['sender'] = 'Someone <someone@elsewhere.test>';
			$mail['body'] = '[missing-tag]';
			$props['mail'] = $mail;
			$props['messages'] = array( 'mail_sent_ok' => 'Sent <a href="x">x</a>' );
		}
		$form->set_properties( $props );
		$id = $form->save();
		$wpdb->update( $wpdb->posts, array( 'post_date' => $spec[3], 'post_date_gmt' => $spec[3], 'post_author' => $spec[0] ), array( 'ID' => $id ) );
		clean_post_cache( $id );
		$ids[] = $id;
		$config_validator = new WPCF7_ConfigValidator( wpcf7_contact_form( $id ) );
		$config_validator->validate();
		$config_validator->save();
	}
	update_option( 'cf7_golden_forms', implode( ',', $ids ) );
	foreach ( $ids as $at => $id ) {
		$form = wpcf7_contact_form( $id );
		$post = get_post( $id );
		$props = $form->get_properties();
		$props['locale'] = $form->locale();
		$props['hash'] = get_post_meta( $id, '_hash', true );
		$props['config_validation'] = get_post_meta( $id, '_config_validation', true );
		echo "form\t$at\t$id\t", bin2hex( $form->title() ), "\t", bin2hex( get_userdata( $post->post_author )->display_name ), "\t", $post->post_date, "\t", bin2hex( cf7_golden_json( $props ) ), "\n";
	}
}

function cf7_golden_teardown() {
	global $wpdb;
	foreach ( cf7_golden_forms() as $id ) {
		wp_delete_post( $id, true );
	}
	foreach ( array_keys( USERS ) as $id ) {
		if ( 1 !== $id ) {
			$wpdb->delete( $wpdb->usermeta, array( 'user_id' => $id ) );
			$wpdb->delete( $wpdb->users, array( 'ID' => $id ) );
		}
	}
	delete_option( 'cf7_golden_forms' );
	delete_option( 'cf7_golden_new' );
	$wpdb->query( "ALTER TABLE $wpdb->posts AUTO_INCREMENT = 1" );
}

// The scripts and styles of a screen, after `admin_enqueue_scripts`.
function cf7_golden_scripts( $name ) {
	$plugin = plugins_url( '/', WPCF7_PLUGIN_BASENAME );
	$ours = static function ( $dependency ) use ( $plugin ) {
		return $dependency->src && 0 === strpos( $dependency->src, $plugin );
	};
	foreach ( array( 'script' => wp_scripts(), 'style' => wp_styles() ) as $kind => $deps ) {
		foreach ( $deps->registered as $handle => $dependency ) {
			if ( ! $ours( $dependency ) ) {
				continue;
			}
			$placement = 'script' === $kind ? ( 1 === $deps->get_data( $handle, 'group' ) ? 'true' : 'false' ) : $dependency->args;
			echo "registered\t$name\t$kind\t$handle\t", substr( $dependency->src, strlen( $plugin ) ), "\t", implode( ',', $dependency->deps ), "\t", $dependency->ver, "\t", $placement, "\n";
		}
		$kept = static fn ( $handle ) => 'dashboard' === $handle || ( isset( $deps->registered[ $handle ] ) && $ours( $deps->registered[ $handle ] ) );
		echo "enqueued\t$name\t$kind\t", implode( ',', array_values( array_filter( $deps->queue, $kept ) ) ), "\n";
	}
	$script = wp_scripts()->registered['wpcf7-admin'] ?? null;
	echo "translations\t$name\t", $script ? $script->textdomain : '', "\t", $script ? (string) $script->translations_path : '', "\n";
	$before = $script ? wp_scripts()->get_data( 'wpcf7-admin', 'before' ) : array();
	echo "inline\t$name\t", bin2hex( cf7_golden_mask( is_array( $before ) ? implode( "\n", array_filter( $before ) ) : '' ) ), "\n";
	$printed = static function ( $print ) {
		ob_start();
		$print();
		return ob_get_clean();
	};
	$styles = $printed( 'wp_print_styles' );
	$head = $printed( 'wp_print_head_scripts' );
	$footer = $printed( 'wp_print_footer_scripts' );
	$tags = static function ( $html, $pattern ) {
		preg_match_all( $pattern, $html, $found );
		return bin2hex( cf7_golden_mask( implode( '', $found[0] ) ) );
	};
	$style = '#<link\b[^>]*\bid=[\'"]contact-form-7-admin(-rtl)?-css[\'"][^>]*>\n#';
	$scripts = '#<script\b[^>]*\bid=[\'"]wpcf7-admin-js(-before|-after|-translations)?[\'"][^>]*>.*?</script>\n#s';
	echo "printed\t$name\t", $tags( $styles, $style ), "\t", $tags( $head, $scripts ), "\t", $tags( $footer, $scripts ), "\n";
}

// `rest`: what /contact-form-7/v1/contact-forms/<id> answers each user for
// the editor's dry run of a form left as it is (its properties as stored),
// another method, no context, a form that is not there.
function cf7_golden_rest() {
	global $wpdb;
	$forms = cf7_golden_forms();
	$body = static function ( $id ) {
		$form = wpcf7_contact_form( $id );
		$params = array();
		foreach ( array( 'form', 'mail', 'mail_2', 'messages', 'additional_settings' ) as $name ) {
			$params[ $name ] = $form->prop( $name );
		}
		return $params + array( 'context' => 'dry-run' );
	};
	$cases = array(
		array( 'dry-run-administrator', 1, 'POST', $forms[0], $body( $forms[0] ) ),
		array( 'dry-run-errors-administrator', 1, 'POST', $forms[2], $body( $forms[2] ) ),
		array( 'dry-run-errors-editor', 801, 'POST', $forms[2], $body( $forms[2] ) ),
		array( 'dry-run-put', 1, 'PUT', $forms[3], $body( $forms[3] ) ),
		array( 'dry-run-patch', 801, 'PATCH', $forms[1], $body( $forms[1] ) ),
		array( 'dry-run-author', 802, 'POST', $forms[0], $body( $forms[0] ) ),
		array( 'dry-run-contributor', 803, 'POST', $forms[2], $body( $forms[2] ) ),
		array( 'dry-run-visitor', 0, 'POST', $forms[0], $body( $forms[0] ) ),
		array( 'dry-run-missing', 1, 'POST', 999999, array( 'context' => 'dry-run' ) ),
		array( 'no-context', 1, 'POST', $forms[2], array() ),
		array( 'dry-run-unvalidated', 1, 'POST', $forms[2], $body( $forms[2] ), 'wpcf7_validate_configuration' ),
	);
	foreach ( $cases as $case ) {
		list( $name, $user, $method, $id, $params ) = $case;
		$wpdb->query( 'START TRANSACTION' );
		if ( isset( $case[5] ) ) {
			add_filter( $case[5], '__return_false' );
		}
		wp_set_current_user( $user );
		$request = new WP_REST_Request( $method, "/contact-form-7/v1/contact-forms/$id" );
		$request->set_body_params( $params );
		$response = rest_do_request( $request );
		$data = rest_get_server()->response_to_data( $response, false );
		echo "rest\t$name\t$user\t$method\t$id\t", bin2hex( cf7_golden_json( $params ) ), "\t", $response->get_status(), "\t", bin2hex( cf7_golden_json( $data ) ), "\n";
		if ( isset( $case[5] ) ) {
			remove_filter( $case[5], '__return_false' );
		}
		$wpdb->query( 'ROLLBACK' );
	}
}

// `errors`: stored configuration errors as restore() and
// collect_error_messages() read them, with the codes' filter answering
// `codes` where a case has it.
function cf7_golden_errors() {
	global $wpdb;
	$id = cf7_golden_forms()[0];
	$entities = 'In %Name% and %NAME%: %n% %0% &amp; &AMP; &lt;b&gt; &LT;&GT; &hellip; &nbsp;x &quot;q&quot; &#39;s&#39; &#34;d&#34; &#65;&#x42;&#X43;&#00068; &#9;&#10;&#12;&#13;&#11;&#0;&#127;&#128; &#128512; &#xFFFE; &#xFDD0; &#55296; &#x110000; &#99999999999; &#x+41; &#xG; &#; &nope; &copy;&COPY;&reg;&REG; &ndash;&mdash;&lsquo;&rsquo;&sbquo;&ldquo;&rdquo;&bdquo;&laquo;&raquo;&trade;&bull;&middot;&times;&divide; & alone &amp';
	$mixed = array(
		'form.body' => array(
			array( 'code' => 'maybe_empty', 'args' => array( 'message' => $entities, 'params' => array( 'name' => 'your-name', 'a-b' => 'no', '' => 'none', 'n' => 3 ), 'link' => 'https://example.test/?a=1&b=2' ) ),
			'not an error',
			array( 'code' => '' ),
			array( 'code' => 'not_a_code' ),
			array( 'code' => 7 ),
			array( 'args' => array( 'message' => 'no code' ) ),
		),
		'mail.body' => array(),
		'messages.x' => array(
			array( 'code' => 'html_in_message', 'args' => array( 'message' => '', 'link' => '' ) ),
			array( 'code' => 'dots_in_names', 'args' => array( 'message' => 'Kept %0% %1%', 'params' => array( 'first', 'second' ) ) ),
			array( 'code' => 'colons_in_names', 'args' => array( 'message' => 'Plain', 'params' => array() ) ),
			array( 'code' => 'unavailable_names', 'args' => 'a string' ),
			array( 'code' => 'maybe_empty', 'args' => array( 'message' => '0', 'link' => '0' ) ),
		),
		'form.body2' => array( array( 'code' => 'maybe_empty' ) ),
	);
	$cases = array(
		'mixed' => array( 'stored' => $mixed ),
		'list' => array( 'stored' => array( array( array( 'code' => 'maybe_empty' ) ), array( array( 'code' => 'dots_in_names' ) ) ) ),
		'filtered-text' => array( 'stored' => $mixed, 'codes' => 'dots_in_names' ),
		'filtered-list' => array( 'stored' => $mixed, 'codes' => array( 'html_in_message', 'maybe_empty', 7 ) ),
		'filtered-null' => array( 'stored' => $mixed, 'codes' => null ),
		'none' => array( 'stored' => '' ),
	);
	foreach ( $cases as $name => $case ) {
		$wpdb->query( 'START TRANSACTION' );
		delete_post_meta( $id, '_config_validation' );
		// A rolled back case leaves its meta in the cache.
		wp_cache_delete( $id, 'post_meta' );
		if ( '' !== $case['stored'] ) {
			add_post_meta( $id, '_config_validation', $case['stored'] );
		}
		$filter = null;
		if ( array_key_exists( 'codes', $case ) ) {
			$codes = $case['codes'];
			$filter = static fn () => $codes;
			add_filter( 'wpcf7_config_validator_available_error_codes', $filter );
		}
		$validator = new WPCF7_ConfigValidator( wpcf7_contact_form( $id ) );
		$validator->restore();
		$messages = $validator->collect_error_messages( array( 'decodes_html_entities' => true ) );
		$codes = array_key_exists( 'codes', $case ) ? cf7_golden_json( $case['codes'] ) : '';
		echo "errors\t$name\t", bin2hex( cf7_golden_json( $case['stored'] ) ), "\t", bin2hex( $codes ), "\t", bin2hex( cf7_golden_json( $messages ) ), "\n";
		if ( $filter ) {
			remove_filter( 'wpcf7_config_validator_available_error_codes', $filter );
		}
		$wpdb->query( 'ROLLBACK' );
	}
}

// `news`: what the News widget's Ajax action prints for the administrator
// while the site makes no outbound request (WP_HTTP_BLOCK_EXTERNAL):
// wp_widget_rss_output() of a feed SimplePie could not fetch. Its row:
// `news`, the output.
function cf7_golden_news() {
	global $wpdb;
	$wpdb->query( 'START TRANSACTION' );
	wp_set_current_user( 1 );
	$_GET = array( 'action' => 'wpcf7-dashboard-widgets', 'widget' => 'dashboard_primary' );
	$_REQUEST = $_GET;
	add_filter( 'wp_die_ajax_handler', static fn () => static function () {
		throw new CF7_Golden_Stop( '' );
	} );
	ob_start();
	try {
		do_action( 'wp_ajax_wpcf7-dashboard-widgets' );
	} catch ( CF7_Golden_Stop $stop ) {
	}
	$printed = ob_get_clean();
	echo "news\t", bin2hex( $printed ), "\n";
	$wpdb->query( 'ROLLBACK' );
}

if ( 'news' === ( $argv[1] ?? '' ) ) {
	define( 'WP_ADMIN', true );
	define( 'DOING_AJAX', true );
	define( 'WP_HTTP_BLOCK_EXTERNAL', true );
	$_SERVER['HTTP_HOST'] = '127.0.0.1:8081';
	require '/var/www/html/wp-load.php';
	require_once ABSPATH . 'wp-admin/includes/admin.php';
	cf7_golden_news();
	return;
}
if ( 'rest' === ( $argv[1] ?? '' ) ) {
	$_SERVER['HTTP_HOST'] = '127.0.0.1:8081';
	require '/var/www/html/wp-load.php';
	cf7_golden_rest();
	cf7_golden_errors();
	return;
}
if ( isset( $argv[1] ) ) {
	define( 'WP_ADMIN', true );
	$_SERVER['HTTP_HOST'] = '127.0.0.1:8081';
	require '/var/www/html/wp-load.php';
	$cf7_golden = cf7_golden_request( (int) $argv[1] );
	require_once ABSPATH . 'wp-admin/includes/admin.php';
	try {
		require ABSPATH . 'wp-admin/menu.php';
	} catch ( CF7_Golden_Stop $stop ) {
		// admin.php's refusal of a page the user may not open.
		list( $name, $user, $page, $query ) = $cf7_golden;
		$state = isset( $cf7_golden[10] ) ? "\t" . $cf7_golden[10] : '';
		if ( null === ( $cf7_golden[4] ?? null ) ) {
			echo "page\t$name\t$user\t$page\t", bin2hex( $query ), "\t0\t", bin2hex( $stop->getMessage() ), $state, "\n";
		} else {
			echo "save\t$name\t$user\t", bin2hex( $query ), "\t", bin2hex( cf7_golden_mask( cf7_golden_json( $cf7_golden[4] ) ) ), "\t0\t", bin2hex( $stop->getMessage() ), $state, "\n";
		}
		return;
	}
	cf7_golden_case( $cf7_golden );
	return;
}
require '/var/www/html/wp-load.php';
cf7_golden_setup();
$cf7_golden_option = get_option( 'wpcf7' );
if ( defined( 'CF7_GOLDEN_INTEGRATION' ) ) {
	foreach ( cf7_golden_states() as $state => $entries ) {
		echo "state\t$state\t", bin2hex( cf7_golden_json( cf7_golden_state( $cf7_golden_option, $state ) ) ), "\n";
	}
}
foreach ( cf7_golden_cases() as $index => $case ) {
	if ( isset( $case[10] ) ) {
		update_option( 'wpcf7', cf7_golden_state( $cf7_golden_option, $case[10] ) );
	}
	passthru( 'php ' . escapeshellarg( $argv[0] ) . ' ' . $index );
	if ( isset( $case[10] ) ) {
		false === $cf7_golden_option ? delete_option( 'wpcf7' ) : update_option( 'wpcf7', $cf7_golden_option );
	}
}
if ( defined( 'CF7_GOLDEN_SCRIPTS' ) ) {
	passthru( 'php ' . escapeshellarg( $argv[0] ) . ' rest' );
} elseif ( ! defined( 'CF7_GOLDEN_ADDON' ) ) {
	passthru( 'php ' . escapeshellarg( $argv[0] ) . ' news' );
}
cf7_golden_teardown();
