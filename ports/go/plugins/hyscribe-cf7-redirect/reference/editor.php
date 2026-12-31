<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The actions editor's goldens, one JSON object a line into
// tests/golden/editor.jsonl, each with its kind:
// - panel: what the Actions panel's callback prints for a form in a state
//   of its actions, with the form, the actions and their meta, and the
//   pages wp_dropdown_pages() lists; and footer, what html_fregments()
//   prints on admin_footer.
// - save: a form's save through WPCF7_ContactForm::save() with the
//   panel's fields posted, as each role, with a good or a bad nonce: the
//   action posts and their meta after it.
// - ajax: each Ajax action of the panel over HTTP as each role, logged in
//   with a session of its own: the status, the body and the action posts
//   and their meta after it.
// Forms, actions, pages and users it saves are deleted after. Runs with
// the user agent of a browser without rich editing, as an editor of the
// HTML tab only.

require '/var/www/html/wp-load.php';

$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$emit = static function ( $kind, $case ) use ( $json ) {
	echo $json( array( 'kind' => $kind ) + $case ), "\n";
};
set_error_handler( static fn () => true );
$_SERVER['HTTP_USER_AGENT'] = 'golden';

global $wpdb;
$made  = array();
$users = array();
foreach ( array( 'editor', 'author' ) as $role ) {
	$id = wp_insert_user(
		array(
			'user_login' => "cf7r-$role",
			'user_pass'  => wp_generate_password(),
			'user_email' => "cf7r-$role@example.test",
			'role'       => $role,
		)
	);
	$users[ $role ] = $id;
}
$users = array( 'administrator' => 1 ) + $users;

$page = static function ( $title, $parent = 0, $order = 0 ) use ( &$made ) {
	$id     = wp_insert_post( array( 'post_type' => 'page', 'post_status' => 'publish', 'post_title' => $title, 'post_parent' => $parent, 'menu_order' => $order ) );
	$made[] = $id;
	return $id;
};
$thanks = $page( 'Thanks' );
$page( 'Thanks, again', $thanks );
$page( 'Älpha & <Omega>', 0, 2 );

$form_of = static function ( $template, $title = 'Golden editor' ) use ( &$made ) {
	$form = WPCF7_ContactForm::get_template( array( 'title' => $title ) );
	$form->set_properties( array( 'form' => $template ) );
	$id     = $form->save();
	$made[] = $id;
	return wpcf7_contact_form( $id );
};
$form  = $form_of( "[text* your-name] [email* your-email] [select menu \"One|one@example.test\" \"Two\"]\n[checkbox fruits \"Apple\" \"Pear\"] [submit \"Send\"]" );
$empty = $form_of( '[submit "Send"]', 'No fields' );

$fields = static function ( $id ) use ( $wpdb ) {
	$meta = array();
	foreach ( $wpdb->get_results( $wpdb->prepare( "SELECT meta_key, meta_value FROM $wpdb->postmeta WHERE post_id = %d ORDER BY meta_id", $id ), ARRAY_A ) as $row ) {
		// The time a post is trashed at is the request's.
		$value  = '_wp_trash_meta_time' === $row['meta_key'] ? '%now%' : $row['meta_value'];
		$meta[] = array( $row['meta_key'], $value );
	}
	return $meta;
};
// The action posts of a form (or of every form) as they are stored: the
// post's columns a save changes and its meta rows in order.
$rows = static function ( $form_id = 0 ) use ( $wpdb, $fields ) {
	$ids = $wpdb->get_col( "SELECT ID FROM $wpdb->posts WHERE post_type = 'wpcf7r_action' ORDER BY ID" );
	$out = array();
	foreach ( $ids as $id ) {
		if ( $form_id && (string) $form_id !== get_post_meta( $id, 'wpcf7_id', true ) ) {
			continue;
		}
		// Read from the table: this process's object cache does not see
		// what the Ajax requests wrote.
		$post  = $wpdb->get_row( $wpdb->prepare( "SELECT post_title, post_name, post_status, menu_order, post_author, post_parent FROM $wpdb->posts WHERE ID = %d", $id ) );
		$out[] = array(
			'id'         => (int) $id,
			'title'      => $post->post_title,
			'name'       => $post->post_name,
			'status'     => $post->post_status,
			'menu_order' => (int) $post->menu_order,
			'author'     => (int) $post->post_author,
			'parent'     => (int) $post->post_parent,
			'meta'       => $fields( $id ),
		);
	}
	return $out;
};
$clear = static function () use ( $wpdb ) {
	foreach ( $wpdb->get_col( "SELECT ID FROM $wpdb->posts WHERE post_type = 'wpcf7r_action'" ) as $id ) {
		wp_delete_post( $id, true );
	}
};
// An action as Redirection's create_action() saves it, then the meta given.
$action = static function ( $form_id, $type, $meta = array(), $title = 'New Action', $order = 1 ) {
	$id = wp_insert_post(
		array(
			'post_type'   => 'wpcf7r_action',
			'post_title'  => $title,
			'post_status' => 'private',
			'menu_order'  => $order,
			'meta_input'  => array(
				'wpcf7_id'      => $form_id,
				'wpcf7_rule_id' => 'default',
				'action_type'   => $type,
				'action_status' => 'on',
			),
		)
	);
	foreach ( $meta as $key => $value ) {
		update_post_meta( $id, $key, $value );
	}
	return $id;
};
$pages = static function () {
	$out = array();
	foreach ( get_pages() as $p ) {
		$out[] = array( 'id' => (int) $p->ID, 'title' => $p->post_title, 'parent' => (int) $p->post_parent, 'menu_order' => (int) $p->menu_order );
	}
	return $out;
};
$form_json = static function ( $form ) {
	$tags = array();
	foreach ( $form->scan_form_tags() as $tag ) {
		$tags[] = array( 'type' => $tag->type, 'basetype' => $tag->basetype, 'name' => $tag->name );
	}
	return array( 'id' => $form->id(), 'title' => $form->title(), 'template' => $form->prop( 'form' ), 'form_tags' => $tags );
};

// The panel, as the editor prints it for the administrator.
wp_set_current_user( 1 );
$states = array(
	'none'     => array( $form, array() ),
	'default'  => array( $form, array( array( 'redirect', array() ) ) ),
	'page'     => array( $form, array( array( 'redirect', array( 'page_id' => (string) $thanks, 'open_in_new_tab' => 'on', 'http_build_query_selectively' => 'on', 'http_build_query_selectively_fields' => 'your-name, menu', 'delay_redirect_seconds' => '3', 'url_encode' => 'on' ), 'To the thanks page' ) ) ),
	'external' => array( $form, array( array( 'redirect', array( 'use_external_url' => 'on', 'external_url' => 'https://example.test/?a=[your-name]&b="q"<x>\'', 'action_status' => 'off', 'redirect_as_x_form_encoded_url' => 'on', 'http_build_query' => 'on' ), '<b>Out</b> & "about"' ) ) ),
	'several'  => array( $form, array( array( 'redirect', array( 'page_id' => (string) $thanks ), 'Second', 2 ), array( 'honeypot', array( 'honeypot_names' => array( 'zuxeke', 'bodagi' ) ), 'Honeypot', 1 ), array( 'redirect', array( 'action_status' => '' ), 'Off', 3 ) ) ),
	'no-tags'  => array( $empty, array( array( 'redirect', array() ) ) ),
);
foreach ( $states as $name => list( $target, $actions ) ) {
	$clear();
	foreach ( $actions as $a ) {
		$action( $target->id(), $a[0], $a[1], $a[2] ?? 'New Action', $a[3] ?? 1 );
	}
	WPCF7R_Form::$instance = null;
	WPCF7R_Form::$cf7_form = null;
	WPCF7R_Form::$mail_tags = null;
	$cf7r = get_cf7r_form( $target->id() );
	ob_start();
	$cf7r->init();
	$out = ob_get_clean();
	ob_start();
	$cf7r->redirect_actions->html_fregments();
	$footer = ob_get_clean();
	$emit( 'panel', array( 'name' => $name, 'form' => $form_json( $target ), 'actions' => $rows( $target->id() ), 'pages' => $pages(), 'out' => $out, 'footer' => $footer ) );
}
// A new form, not saved yet.
$clear();
WPCF7R_Form::$instance  = null;
WPCF7R_Form::$cf7_form  = null;
WPCF7R_Form::$mail_tags = null;
$new = new WPCF7R_Form( 0 );
ob_start();
$new->init();
$out = ob_get_clean();
ob_start();
$new->redirect_actions->html_fregments();
$emit( 'panel', array( 'name' => 'new', 'form' => array( 'id' => 0, 'title' => '', 'template' => '', 'form_tags' => array() ), 'actions' => array(), 'pages' => $pages(), 'out' => $out, 'footer' => ob_get_clean() ) );

// Saves: the panel's fields posted with the form's save.
$saves = array(
	'all'       => array( 'administrator', true, array( 'post_title' => 'Renamed \\ "q" \'s', 'use_external_url' => 'on', 'external_url' => 'https://example.test/?n=[your-name]&x=a\\b', 'page_id' => (string) $thanks, 'redirect_as_x_form_encoded_url' => 'on', 'open_in_new_tab' => 'on', 'http_build_query' => 'on', 'http_build_query_selectively' => 'on', 'url_encode' => 'on', 'http_build_query_selectively_fields' => 'your-name,menu', 'delay_redirect_seconds' => '5', 'action_status' => 'on' ) ),
	'unchecked' => array( 'administrator', true, array( 'post_title' => 'Plain', 'page_id' => '', 'external_url' => '', 'http_build_query_selectively_fields' => '', 'delay_redirect_seconds' => '' ) ),
	'extra'     => array( 'administrator', true, array( 'post_title' => 'Extra', 'page_id' => (string) $thanks, 'action_status' => 'on', 'not_a_field' => 'kept' ) ),
	'bad-nonce' => array( 'administrator', false, array( 'post_title' => 'Refused', 'page_id' => (string) $thanks ) ),
	'editor'    => array( 'editor', true, array( 'post_title' => 'By the editor', 'page_id' => (string) $thanks, 'action_status' => 'on' ) ),
	'author'    => array( 'author', true, array( 'post_title' => 'By the author', 'page_id' => (string) $thanks, 'action_status' => 'on' ) ),
);
foreach ( $saves as $name => list( $role, $good, $fields_posted ) ) {
	$clear();
	wp_set_current_user( 1 );
	$id    = $action( $form->id(), 'redirect', array( 'page_id' => '2', 'open_in_new_tab' => 'on', 'delay_redirect_seconds' => '1' ), 'Before' );
	$other = $action( $empty->id(), 'redirect', array(), 'Of another form' );
	$page_id = $page( 'Not an action' );
	$before = $rows();
	wp_set_current_user( $users[ $role ] );
	$posted = array(
		'wpcf7_redirect_page_metaboxes_nonce' => $good ? wp_create_nonce( 'wpcf7_redirect_page_metaboxes' ) : 'bad',
		'wpcf7-redirect'                      => array(
			'actions' => array(
				$id      => $fields_posted,
				$other   => array( 'post_title' => 'Moved', 'page_id' => '2' ),
				$page_id => array( 'post_title' => 'Not changed' ),
			),
		),
	);
	$_POST = wp_slash( $posted );
	WPCF7R_Form::$instance = null;
	$form->save();
	$_POST = array();
	$emit( 'save', array( 'name' => $name, 'role' => $role, 'good_nonce' => $good, 'form' => $form->id(), 'action' => $id, 'other' => $other, 'page' => $page_id, 'post' => $posted, 'before' => $before, 'after' => $rows(), 'page_title' => get_post( $page_id )->post_title ) );
	wp_delete_post( $page_id, true );
}

// Ajax over HTTP, as each role with a session of its own.
$sessions = array();
foreach ( $users as $role => $uid ) {
	$expiration = time() + DAY_IN_SECONDS;
	$token      = WP_Session_Tokens::get_instance( $uid )->create( $expiration );
	$sessions[ $role ] = array(
		'uid'       => $uid,
		'logged_in' => wp_generate_auth_cookie( $uid, $expiration, 'logged_in', $token ),
		'auth'      => wp_generate_auth_cookie( $uid, $expiration, 'auth', $token ),
	);
}
$nonce_for = static function ( $role, $action ) use ( $sessions ) {
	$_COOKIE[ LOGGED_IN_COOKIE ] = $sessions[ $role ]['logged_in'];
	wp_set_current_user( $sessions[ $role ]['uid'] );
	$nonce = wp_create_nonce( $action );
	unset( $_COOKIE[ LOGGED_IN_COOKIE ] );
	wp_set_current_user( 1 );
	return $nonce;
};
$ajax = static function ( $role, $post ) use ( $sessions ) {
	$cookies = array( AUTH_COOKIE . '=' . rawurlencode( $sessions[ $role ]['auth'] ), LOGGED_IN_COOKIE . '=' . rawurlencode( $sessions[ $role ]['logged_in'] ) );
	$curl    = curl_init( 'http://127.0.0.1/wp-admin/admin-ajax.php' );
	curl_setopt_array(
		$curl,
		array(
			CURLOPT_POST           => true,
			CURLOPT_POSTFIELDS     => http_build_query( $post ),
			CURLOPT_COOKIE         => implode( '; ', $cookies ),
			CURLOPT_USERAGENT      => 'golden',
			CURLOPT_RETURNTRANSFER => true,
			CURLOPT_HEADER         => true,
		)
	);
	$raw    = curl_exec( $curl );
	$status = curl_getinfo( $curl, CURLINFO_HTTP_CODE );
	$size   = curl_getinfo( $curl, CURLINFO_HEADER_SIZE );
	preg_match( '/^content-type:\s*(.*?)\s*$/mi', substr( $raw, 0, $size ), $type );
	return array( $status, $type[1] ?? '', substr( $raw, $size ) );
};
$calls = array(
	array( 'add-redirect', 'administrator', 'wpcf7r_add_action', static fn ( $ids ) => array( 'post_id' => $ids['form'], 'rule_id' => 'default', 'action_type' => 'redirect' ) ),
	array( 'add-honeypot', 'administrator', 'wpcf7r_add_action', static fn ( $ids ) => array( 'post_id' => $ids['form'], 'rule_id' => 'default', 'action_type' => 'honeypot' ) ),
	array( 'add-unknown', 'administrator', 'wpcf7r_add_action', static fn ( $ids ) => array( 'post_id' => $ids['form'], 'rule_id' => 'default', 'action_type' => 'no_such' ) ),
	array( 'add-not-a-form', 'administrator', 'wpcf7r_add_action', static fn ( $ids ) => array( 'post_id' => $ids['page'], 'rule_id' => 'default', 'action_type' => 'redirect' ) ),
	array( 'add-bad-nonce', 'administrator', 'wpcf7r_add_action', static fn ( $ids ) => array( 'post_id' => $ids['form'], 'rule_id' => 'default', 'action_type' => 'redirect' ), 'bad' ),
	array( 'add-editor', 'editor', 'wpcf7r_add_action', static fn ( $ids ) => array( 'post_id' => $ids['form'], 'rule_id' => 'default', 'action_type' => 'redirect' ) ),
	array( 'add-author', 'author', 'wpcf7r_add_action', static fn ( $ids ) => array( 'post_id' => $ids['form'], 'rule_id' => 'default', 'action_type' => 'redirect' ) ),
	array( 'delete', 'administrator', 'wpcf7r_delete_action', static fn ( $ids ) => array( array( 'post_id' => $ids['first'] ), array( 'post_id' => $ids['page'] ) ) ),
	array( 'delete-none', 'administrator', 'wpcf7r_delete_action', static fn ( $ids ) => array( array( 'post_id' => $ids['page'] ) ) ),
	array( 'delete-author', 'author', 'wpcf7r_delete_action', static fn ( $ids ) => array( array( 'post_id' => $ids['first'] ) ) ),
	array( 'duplicate', 'administrator', 'wpcf7r_duplicate_action', static fn ( $ids ) => array( 'post_id' => $ids['first'], 'form_id' => $ids['form'] ) ),
	array( 'duplicate-other-form', 'administrator', 'wpcf7r_duplicate_action', static fn ( $ids ) => array( 'post_id' => $ids['first'], 'form_id' => $ids['other_form'] ) ),
	array( 'duplicate-not-an-action', 'administrator', 'wpcf7r_duplicate_action', static fn ( $ids ) => array( 'post_id' => $ids['page'], 'form_id' => $ids['form'] ) ),
	array( 'order', 'administrator', 'wpcf7r_set_action_menu_order', static fn ( $ids ) => array( 'order' => 'post[]=' . $ids['second'] . '&post[]=' . $ids['page'] . '&post[]=' . $ids['first'] ) ),
	array( 'order-author', 'author', 'wpcf7r_set_action_menu_order', static fn ( $ids ) => array( 'order' => 'post[]=' . $ids['second'] . '&post[]=' . $ids['first'] ) ),
);
foreach ( $calls as $call ) {
	list( $name, $role, $ajax_action, $data_of ) = $call;
	$clear();
	wp_set_current_user( 1 );
	$ids = array(
		'form'       => $form->id(),
		'other_form' => $empty->id(),
		'first'      => $action( $form->id(), 'redirect', array( 'page_id' => (string) $thanks, 'honeypot_names' => array( 'zuxeke' ), 'blocks' => array( 'block_1' => array( 'groups' => array() ) ) ), 'First', 1 ),
		'second'     => $action( $form->id(), 'honeypot', array(), 'Second', 2 ),
		'page'       => $page( 'Not an action' ),
	);
	$before = $rows();
	$post   = array(
		'action'       => $ajax_action,
		'wpcf7r_nonce' => $call[4] ?? $nonce_for( $role, 'manage_cf7_redirect' ),
		'data'         => $data_of( $ids ),
	);
	list( $status, $type, $body ) = $ajax( $role, $post );
	$emit( 'ajax', array( 'name' => $name, 'role' => $role, 'ids' => $ids, 'post' => $post, 'before' => $before, 'status' => $status, 'type' => $type, 'body' => $body, 'after' => $rows() ) );
	wp_delete_post( $ids['page'], true );
}

$clear();
foreach ( $sessions as $role => $session ) {
	WP_Session_Tokens::get_instance( $session['uid'] )->destroy_all();
}
foreach ( $made as $id ) {
	wp_delete_post( $id, true );
}
require_once ABSPATH . 'wp-admin/includes/user.php';
foreach ( array( 'editor', 'author' ) as $role ) {
	wp_delete_user( $users[ $role ] );
}
