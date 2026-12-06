<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records Duplicate Page 4.5.9 over WordPress 7.1.5, run inside the oracle's
// PHP container: php golden.php <mode> <unpacked duplicate-page> [file]
// Modes: activate, copy <copy.list>, links, settings, intval, entities.
// The database is the caller's to put back; every mode writes to it.

error_reporting( E_ERROR );
ini_set( 'display_errors', '0' );

$qc_args = $argv;

$_SERVER['HTTP_HOST']   = '127.0.0.1:18073';
$_SERVER['REQUEST_URI'] = '/wp-admin/options-general.php?page=duplicate_page_settings';
define( 'WP_USE_THEMES', false );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-screen.php';
require_once ABSPATH . 'wp-admin/includes/screen.php';
require_once ABSPATH . 'wp-admin/includes/template.php';
require_once ABSPATH . 'wp-includes/pluggable.php';
require_once rtrim( $qc_args[2], '/' ) . '/duplicatepage.php';
$mode = $qc_args[1];
$argv = $qc_args;

const FLAGS = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;

function out( $case, $kind, $data ) {
	echo $case, "\t", $kind, "\t", json_encode( $data, FLAGS ), "\n";
}

function mask_nonce( $text, $nonce ) {
	return '' === $nonce ? $text : str_replace( $nonce, '%nonce%', $text );
}

class Stop extends Exception {}

function make_user( $key, $role ) {
	$id = wp_insert_user( array( 'user_login' => "qc_$key", 'user_pass' => 'x', 'role' => $role ) );
	return $id;
}

function users() {
	static $users = null;
	if ( null !== $users ) {
		return $users;
	}
	add_role( 'preeditor', 'Pre editor', array( 'read' => true, 'edit_posts' => true, 'edit_others_posts' => true ) );
	$users = array();
	foreach ( array(
		'adm' => 'administrator',
		'ed'  => 'editor',
		'ed2' => 'editor',
		'au'  => 'author',
		'co'  => 'contributor',
		'su'  => 'subscriber',
		'pre' => 'preeditor',
	) as $key => $role ) {
		$users[ $key ] = make_user( $key, $role );
	}
	return $users;
}

function types() {
	register_taxonomy( 'genre', array( 'book' ), array( 'public' => true, 'hierarchical' => false ) );
	register_post_type( 'book', array( 'public' => true, 'taxonomies' => array( 'genre', 'post_tag' ) ) );
	register_post_type(
		'secret',
		array(
			'public'          => true,
			'capability_type' => 'secret',
			'map_meta_cap'    => true,
			'supports'        => array( 'title', 'editor' ),
		)
	);
	register_post_type( 'hidden', array( 'public' => false, 'show_ui' => false ) );
}

function sources() {
	$u = users();
	types();
	$content = "<!-- wp:paragraph -->\n<p>It's a \"test\" \\ end \\u003c</p>\n<!-- /wp:paragraph -->";
	$make    = function ( $args, $terms = array(), $meta = array() ) {
		$id = wp_insert_post( wp_slash( $args ) );
		foreach ( $terms as $taxonomy => $slugs ) {
			wp_set_object_terms( $id, $slugs, $taxonomy );
		}
		foreach ( $meta as $key => $values ) {
			foreach ( $values as $value ) {
				add_post_meta( $id, $key, wp_slash( $value ) );
			}
		}
		return $id;
	};
	add_filter( 'wp_insert_post_empty_content', '__return_false' );
	$ids = array();
	$ids['rich']    = $make(
		array(
			'post_title'     => 'Hello <b>world</b> & more',
			'post_content'   => $content,
			'post_excerpt'   => "An excerpt\nwith lines",
			'post_status'    => 'publish',
			'post_author'    => $u['ed2'],
			'comment_status' => 'closed',
			'ping_status'    => 'closed',
			'post_password'  => 'secret',
			'menu_order'     => 3,
			'to_ping'        => "http://a.example/\nhttp://b.example/",
		),
		array( 'category' => array( 'news', 'uncategorized' ), 'post_tag' => array( 't-one', 't-two' ) ),
		array(
			'_thumbnail_id' => array( '5' ),
			'dup_key'       => array( 'first', 'second' ),
			'arr_key'       => array( array( 'a' => 1, 'b' => array( 1, 2 ), 'c' => "it's" ) ),
			'ser_obj'       => array( 'O:8:"stdClass":0:{}' ),
			'ser_inner'     => array( 'xx C:12:"ab" yy' ),
			'ser_mid'       => array( 'xO:3:"abc"' ),
			'breakdance_x'  => array( 'O:8:"stdClass":0:{}' ),
			'slash_key'     => array( 'back\\slash and "quote" and \'apos\'' ),
			'empty_key'     => array( '' ),
			'zero_key'      => array( '0' ),
		)
	);
	$ids['own_au']  = $make( array( 'post_title' => 'Author post', 'post_content' => 'Body', 'post_status' => 'publish', 'post_author' => $u['au'] ), array( 'category' => array( 'uncategorized' ) ) );
	$ids['own_co']  = $make( array( 'post_title' => 'Contributor draft', 'post_content' => 'Draft body', 'post_status' => 'draft', 'post_author' => $u['co'] ) );
	$ids['own_co_pub'] = $make( array( 'post_title' => 'Contributor pending', 'post_content' => 'Pending body', 'post_status' => 'pending', 'post_author' => $u['co'] ) );
	$ids['page']    = $make(
		array( 'post_title' => 'A page', 'post_content' => 'Page body', 'post_status' => 'publish', 'post_type' => 'page', 'post_author' => $u['adm'], 'menu_order' => -2 ),
		array(),
		array( '_wp_page_template' => array( 'default' ) )
	);
	$ids['child']   = $make( array( 'post_title' => 'Child page', 'post_content' => '', 'post_status' => 'draft', 'post_type' => 'page', 'post_author' => $u['au'], 'post_parent' => $ids['page'] ) );
	$ids['private'] = $make( array( 'post_title' => 'Private note', 'post_content' => 'Private body', 'post_status' => 'private', 'post_author' => $u['adm'] ) );
	$ids['book']    = $make( array( 'post_title' => 'A book', 'post_content' => 'Book body', 'post_status' => 'publish', 'post_type' => 'book', 'post_author' => $u['adm'] ), array( 'genre' => array( 'fiction' ), 'post_tag' => array( 't-one' ) ) );
	$ids['secret']  = $make( array( 'post_title' => 'A secret', 'post_content' => 'Secret body', 'post_status' => 'private', 'post_type' => 'secret', 'post_author' => $u['adm'] ), array(), array( 'secret_meta' => array( 'classified' ) ) );
	$ids['hidden']  = $make( array( 'post_title' => 'Hidden row', 'post_content' => 'Hidden body', 'post_status' => 'publish', 'post_type' => 'hidden', 'post_author' => $u['adm'] ) );
	$ids['empty']   = $make( array( 'post_title' => '', 'post_content' => '', 'post_status' => 'draft', 'post_author' => $u['ed'] ) );
	remove_filter( 'wp_insert_post_empty_content', '__return_false' );
	return $ids;
}

$GLOBALS['trace']     = null;
$GLOBALS['new_id']    = 0;
$GLOBALS['in_insert'] = false;

// A call of the plugin's: the insert's own term and meta writes are not.
function tr( $kind, $data ) {
	if ( null !== $GLOBALS['trace'] && ( 'call-insert' === $kind || ! $GLOBALS['in_insert'] ) ) {
		$GLOBALS['trace'][] = array( $kind, $data );
	}
}

add_filter(
	'wp_insert_post_data',
	function ( $data, $postarr, $unsanitized ) {
		tr( 'call-insert', $unsanitized );
		$GLOBALS['in_insert'] = true;
		return $data;
	},
	10,
	3
);
add_action(
	'set_object_terms',
	function ( $object_id, $terms, $tt_ids, $taxonomy, $append ) {
		tr( 'call-terms', array( $object_id === $GLOBALS['new_id'] ? '%new%' : $object_id, $terms, $taxonomy, $append ) );
	},
	10,
	5
);
add_filter(
	'update_post_metadata',
	function ( $check, $object_id, $key, $value ) {
		if ( null === $GLOBALS['trace'] ) {
			return $check;
		}
		tr( 'call-meta', array( $object_id === $GLOBALS['new_id'] ? '%new%' : $object_id, $key, $value ) );
		return true;
	},
	10,
	4
);
add_filter(
	'wp_redirect',
	function ( $location ) {
		tr( 'call-redirect', $location );
		throw new Stop();
	}
);
add_filter(
	'wp_die_handler',
	function () {
		return function ( $message ) {
			tr( 'call-die', is_string( $message ) ? $message : '?' );
			throw new Stop();
		};
	}
);
add_action(
	'wp_insert_post',
	function ( $post_id ) {
		if ( null !== $GLOBALS['trace'] ) {
			$GLOBALS['new_id']    = $post_id;
			$GLOBALS['in_insert'] = false;
		}
	},
	10,
	1
);

function intval_param( $kind ) {
	switch ( $kind ) {
		case 'array':
			return array( '7' );
		case 'empty-array':
			return array();
		default:
			return $kind;
	}
}

function setup_user( $key ) {
	$u = users();
	wp_set_current_user( $u[ $key ] );
	return $u[ $key ];
}

function dump_post( $case, $id ) {
	$post = get_post( $id );
	if ( ! $post ) {
		out( $case, 'post', null );
		$caps = array();
		foreach ( array( 'manage_options', 'edit_others_posts', 'edit_posts', 'publish_posts' ) as $cap ) {
			$caps[ $cap ] = current_user_can( $cap );
		}
		$caps[ "edit_post:$id" ] = current_user_can( 'edit_post', $id );
		$caps[ "read_post:$id" ] = current_user_can( 'read_post', $id );
		out( $case, 'caps', $caps );
		return;
	}
	out(
		$case,
		'post',
		array(
			'id'             => $post->ID,
			'author'         => (int) $post->post_author,
			'comment_status' => $post->comment_status,
			'ping_status'    => $post->ping_status,
			'content'        => $post->post_content,
			'excerpt'        => $post->post_excerpt,
			'parent'         => (int) $post->post_parent,
			'password'       => $post->post_password,
			'title'          => $post->post_title,
			'type'           => $post->post_type,
			'to_ping'        => $post->to_ping,
			'menu_order'     => (int) $post->menu_order,
		)
	);
	$type = get_post_type_object( $post->post_type );
	out(
		$case,
		'type',
		$type ? array(
			'name'    => $post->post_type,
			'show_ui' => (bool) $type->show_ui,
			'create'  => $type->cap->create_posts,
			'publish' => $type->cap->publish_posts,
		) : null
	);
	$taxonomies = get_object_taxonomies( $post->post_type );
	out( $case, 'taxonomies', $taxonomies );
	foreach ( $taxonomies as $taxonomy ) {
		out( $case, 'terms', array( $taxonomy, wp_get_object_terms( $id, $taxonomy, array( 'fields' => 'slugs' ) ) ) );
	}
	$keys = get_post_custom_keys( $id );
	out( $case, 'metakeys', $keys ? $keys : array() );
	foreach ( $keys ? $keys : array() as $key ) {
		out( $case, 'meta', array( $key, get_post_meta( $id, $key ) ) );
	}
	$caps = array();
	foreach ( array( 'manage_options', 'edit_others_posts', 'edit_posts', 'publish_posts', $type ? $type->cap->create_posts : 'edit_posts', $type ? $type->cap->publish_posts : 'publish_posts' ) as $cap ) {
		$caps[ $cap ] = current_user_can( $cap );
	}
	$caps[ "edit_post:$id" ] = current_user_can( 'edit_post', $id );
	$caps[ "read_post:$id" ] = current_user_can( 'read_post', $id );
	out( $case, 'caps', $caps );
}

if ( 'activate' === $mode ) {
	$hook = 'activate_duplicate-page/duplicatepage.php';
	foreach ( array(
		'fresh'    => null,
		'kept'     => array( 'duplicate_post_status' => 'publish', 'duplicate_post_redirect' => 'to_page', 'duplicate_post_suffix' => 'Copy', 'duplicate_post_editor' => 'all' ),
		'nostatus' => array( 'duplicate_post_redirect' => 'to_page' ),
		'empty'    => array(),
		'string'   => 'junk',
		'zero'     => array( 'duplicate_post_status' => '' ),
	) as $name => $stored ) {
		delete_option( 'duplicate_page_options' );
		if ( null !== $stored ) {
			update_option( 'duplicate_page_options', $stored );
		}
		do_action( $hook );
		out( $name, 'before', $stored );
		out( $name, 'after', get_option( 'duplicate_page_options' ) );
	}
	delete_option( 'duplicate_page_options' );
	exit;
}

if ( 'intval' === $mode ) {
	foreach ( file( $argv[3], FILE_IGNORE_NEW_LINES ) as $line ) {
		if ( '' === $line || '#' === $line[0] ) {
			continue;
		}
		$text = stripcslashes( $line );
		out( $line, 'intval', intval( $text ) );
	}
	exit;
}

if ( 'entities' === $mode ) {
	for ( $cp = 0; $cp < 0x3000; $cp++ ) {
		if ( ( $cp >= 0xD800 && $cp < 0xE000 ) || 0 === $cp ) {
			continue;
		}
		$char = mb_chr( $cp, 'UTF-8' );
		$enc  = htmlentities( $char );
		if ( $enc !== $char ) {
			echo $cp, "\t", $enc, "\n";
		}
	}
	exit;
}

if ( 'copy' === $mode ) {
	$ids = sources();
	$u   = users();
	foreach ( file( $argv[3], FILE_IGNORE_NEW_LINES ) as $line ) {
		if ( '' === $line || '#' === $line[0] ) {
			continue;
		}
		list( $case, $user, $source, $options, $nonce_mode, $request, $param ) = explode( "\t", $line );
		setup_user( $user );
		$id = $ids[ $source ];
		if ( '-' !== $options ) {
			update_option( 'duplicate_page_options', json_decode( $options, true ) );
		} else {
			delete_option( 'duplicate_page_options' );
		}
		$_GET = $_POST = array();
		$_REQUEST = array( 'action' => 'dt_duplicate_post_as_draft' );
		$given = '-' === $param ? (string) $id : intval_param( $param );
		if ( 'get' === $request || 'both' === $request ) {
			$_GET['post'] = $given;
		}
		if ( 'post' === $request ) {
			$_POST['post'] = $given;
		}
		if ( 'both' === $request ) {
			$_POST['post'] = (string) ( $id + 1 );
		}
		$post_id = isset( $_GET['post'] ) ? intval( $_GET['post'] ) : intval( $_POST['post'] ?? null );
		$action  = 'dt-duplicate-page-' . $post_id;
		switch ( $nonce_mode ) {
			case 'ok':
				$nonce = wp_create_nonce( $action );
				break;
			case 'other':
				$nonce = wp_create_nonce( 'dt-duplicate-page-' . ( $post_id + 1 ) );
				break;
			case 'bad':
				$nonce = 'abcdef0123';
				break;
			default:
				$nonce = '';
		}
		if ( 'none' !== $nonce_mode ) {
			$_REQUEST['nonce'] = $nonce;
		}
		out( $case, 'user', $u[ $user ] );
		dump_post( $case, $post_id );
		out( $case, 'option', get_option( 'duplicate_page_options' ) );
		out(
			$case,
			'req',
			array(
				'get'      => $_GET['post'] ?? null,
				'post'     => $_POST['post'] ?? null,
				'post_id'  => $post_id,
				'action'   => $action,
				'nonce'    => mask_nonce( $nonce, '' ),
				'nonce_ok' => (bool) wp_verify_nonce( sanitize_text_field( $_REQUEST['nonce'] ?? '' ), $action ),
			)
		);
		$GLOBALS['trace']  = array();
		$GLOBALS['new_id'] = 0;
		$dp                = new duplicate_page();
		try {
			$dp->dt_duplicate_post_as_draft();
		} catch ( Stop $e ) {
			// The call's end is its last trace line.
		}
		foreach ( $GLOBALS['trace'] as $row ) {
			$data = $row[1];
			if ( 'call-redirect' === $row[0] ) {
				$data = str_replace( 'post=' . $GLOBALS['new_id'], 'post=%new%', $data );
			}
			if ( 'call-insert' === $row[0] && isset( $data['post_author'] ) ) {
				$data['post_author'] = (int) $data['post_author'];
			}
			out( $case, $row[0], $data );
		}
		$GLOBALS['trace'] = null;
	}
	exit;
}

if ( 'links' === $mode ) {
	$ids = sources();
	$u   = users();
	$dp  = new duplicate_page();
	foreach ( array(
		'default'  => array( 'duplicate_post_status' => 'draft', 'duplicate_post_redirect' => 'to_list', 'duplicate_post_suffix' => '', 'duplicate_post_editor' => 'classic' ),
		'publish'  => array( 'duplicate_post_status' => 'publish', 'duplicate_post_editor' => 'all' ),
		'private'  => array( 'duplicate_post_status' => 'private', 'duplicate_post_editor' => 'gutenberg' ),
		'entities' => array( 'duplicate_post_status' => 'a&b "q" &eacute;' ),
		'none'     => null,
	) as $name => $options ) {
		if ( null === $options ) {
			delete_option( 'duplicate_page_options' );
		} else {
			update_option( 'duplicate_page_options', $options );
		}
		foreach ( array( 'adm', 'ed', 'au', 'co', 'su' ) as $user ) {
			setup_user( $user );
			foreach ( array( 'rich', 'own_au', 'page', 'book', 'empty' ) as $source ) {
				$id   = $ids[ $source ];
				$post = get_post( $id );
				$key  = "$name:$user:$source";
				$nonce = wp_create_nonce( 'dt-duplicate-page-' . $id );
				$row   = $dp->dt_duplicate_post_link( array( 'edit' => 'E' ), $post );
				out( $key, 'row', mask_nonce( json_encode( $row, FLAGS ), $nonce ) );
				$GLOBALS['post'] = $post;
				ob_start();
				$dp->duplicate_page_custom_button_classic();
				out( $key, 'classic', mask_nonce( ob_get_clean(), $nonce ) );
				unset( $GLOBALS['post'] );
			}
		}
		setup_user( 'adm' );
		$GLOBALS['post'] = get_post( $ids['page'] );
		ob_start();
		$dp->duplicate_page_custom_button_classic();
		out( "$name:global", 'classic', mask_nonce( ob_get_clean(), wp_create_nonce( 'dt-duplicate-page-' . $ids['page'] ) ) );
		unset( $GLOBALS['post'] );
		ob_start();
		$dp->duplicate_page_custom_button_classic();
		out( "$name:nopost", 'classic', ob_get_clean() );
		// The editor's script data (the status the title names).
		$GLOBALS['post'] = get_post( $ids['page'] );
		set_current_screen( 'post' );
		$dp->duplicate_page_custom_button_guten();
		$nonce = wp_create_nonce( 'dt-duplicate-page-' . $ids['page'] );
		$data  = wp_scripts()->get_data( 'dt_duplicate_post_script', 'data' );
		out( "$name:guten", 'data', mask_nonce( (string) $data, $nonce ) );
		wp_deregister_script( 'dt_duplicate_post_script' );
		wp_dequeue_style( 'dp-main-style' );
		unset( $GLOBALS['post'] );
	}
	// The admin bar item.
	require_once ABSPATH . WPINC . '/class-wp-admin-bar.php';
	$bar_cases = array(
		'post'    => array( 'rich', true ),
		'page'    => array( 'page', true ),
		'book'    => array( 'book', true ),
		'hidden'  => array( 'hidden', true ),
		'noglobal' => array( 'rich', false ),
	);
	update_option( 'duplicate_page_options', array( 'duplicate_post_status' => 'pending' ) );
	foreach ( $bar_cases as $name => $spec ) {
		setup_user( 'adm' );
		$post = get_post( $ids[ $spec[0] ] );
		global $wp_admin_bar, $wp_query;
		$wp_admin_bar = new WP_Admin_Bar();
		$wp_admin_bar->initialize();
		$wp_query              = new WP_Query();
		$wp_query->queried_object = $post;
		$GLOBALS['post']       = $spec[1] ? $post : null;
		$nonce                 = wp_create_nonce( 'dt-duplicate-page-' . $post->ID );
		$dp->duplicate_page_admin_bar_link();
		$node = $wp_admin_bar->get_node( 'duplicate_this' );
		out( "bar:$name", 'node', $node ? mask_nonce( json_encode( array( 'parent' => $node->parent, 'id' => $node->id, 'title' => $node->title, 'href' => $node->href ), FLAGS ), $nonce ) : null );
	}
	// No queried object, and a term as the queried object.
	$wp_admin_bar = new WP_Admin_Bar();
	$wp_admin_bar->initialize();
	$wp_query                 = new WP_Query();
	$wp_query->queried_object = null;
	$dp->duplicate_page_admin_bar_link();
	out( 'bar:noobject', 'node', $wp_admin_bar->get_node( 'duplicate_this' ) ? 'added' : null );
	$wp_query->queried_object = get_term_by( 'slug', 'news', 'category' );
	$dp->duplicate_page_admin_bar_link();
	out( 'bar:term', 'node', $wp_admin_bar->get_node( 'duplicate_this' ) ? 'added' : null );
	exit;
}

if ( 'settings' === $mode ) {
	users();
	update_option( 'mk_fm_close_fm_help_c', 'done' );
	$dp = new duplicate_page();
	$pro = '<a href="https://duplicatepro.com/pro/" target="_blank" class="button button-primary">Buy PRO</a>';
	$run = function ( $case, $user, $options, $get, $post, $nonce_mode ) use ( $dp, $pro ) {
		$u = users();
		wp_set_current_user( $u[ $user ] );
		if ( null === $options ) {
			delete_option( 'duplicate_page_options' );
		} else {
			update_option( 'duplicate_page_options', $options );
		}
		$_GET = $get;
		$_POST = $post;
		$nonce = wp_create_nonce( 'duplicatepage_action' );
		if ( 'ok' === $nonce_mode ) {
			$_POST['duplicatepage_nonce_field'] = $nonce;
		} elseif ( 'bad' === $nonce_mode ) {
			$_POST['duplicatepage_nonce_field'] = 'abcdef0123';
		}
		out( $case, 'option', get_option( 'duplicate_page_options' ) );
		out(
			$case,
			'request',
			array(
				'get'            => $get,
				'post'           => $_POST,
				'manage_options' => current_user_can( 'manage_options' ),
				'nonce_ok'       => (bool) wp_verify_nonce( sanitize_text_field( $_POST['duplicatepage_nonce_field'] ?? '' ), 'duplicatepage_action' ),
			)
		);
		ob_start();
		$dp->duplicate_page_settings();
		$html = ob_get_clean();
		$html = str_replace( $pro, '', $html );
		if ( 0 !== strpos( $case, 'text-' ) ) {
			out( $case, 'html', str_replace( $nonce, '%nonce%', $html ) );
		}
		out( $case, 'saved', get_option( 'duplicate_page_options' ) );
		$scripts = wp_scripts()->get_data( 'dp-setting-redirect', 'after' );
		out( $case, 'redirect', $scripts ? $scripts : null );
		wp_deregister_script( 'dp-setting-redirect' );
		wp_dequeue_script( 'dp-setting-redirect' );
	};
	$opts = array( 'duplicate_post_editor' => 'all', 'duplicate_post_status' => 'publish', 'duplicate_post_redirect' => 'to_page', 'duplicate_post_suffix' => 'Copy "x" &amp; <b>' );
	$base = array( 'submit_duplicate_page' => 'Save Changes', 'duplicate_post_editor' => 'gutenberg', 'duplicate_post_status' => 'private', 'duplicate_post_redirect' => 'to_list', 'duplicate_post_suffix' => ' Clone ' );
	$run( 'view-set', 'adm', $opts, array(), array(), 'none' );
	$run( 'view-classic', 'adm', array( 'duplicate_post_editor' => 'classic', 'duplicate_post_status' => 'draft', 'duplicate_post_redirect' => 'to_list', 'duplicate_post_suffix' => '' ), array(), array(), 'none' );
	$run( 'view-gutenberg', 'adm', array( 'duplicate_post_editor' => 'gutenberg', 'duplicate_post_status' => 'pending', 'duplicate_post_redirect' => 'to_list', 'duplicate_post_suffix' => 'A' ), array(), array(), 'none' );
	$run( 'view-msg1', 'adm', $opts, array( 'msg' => '1' ), array(), 'none' );
	$run( 'view-msg2', 'adm', $opts, array( 'msg' => '2' ), array(), 'none' );
	$run( 'view-msg3', 'adm', $opts, array( 'msg' => '3' ), array(), 'none' );
	$run( 'view-msg-text', 'adm', $opts, array( 'msg' => 'abc' ), array(), 'none' );
	$run( 'view-unknown', 'adm', array( 'duplicate_post_editor' => 'x', 'duplicate_post_status' => 'y', 'duplicate_post_redirect' => 'z' ), array(), array(), 'none' );
	$run( 'save-ok', 'adm', $opts, array(), $base, 'ok' );
	$run( 'save-same', 'adm', array( 'duplicate_post_editor' => 'gutenberg', 'duplicate_post_status' => 'private', 'duplicate_post_redirect' => 'to_list', 'duplicate_post_suffix' => 'Clone' ), array(), $base, 'ok' );
	$run( 'save-badnonce', 'adm', $opts, array(), $base, 'bad' );
	$run( 'save-nononce', 'adm', $opts, array(), $base, 'none' );
	$run( 'save-nosubmit', 'adm', $opts, array(), array_diff_key( $base, array( 'submit_duplicate_page' => 1 ) ), 'ok' );
	$run( 'save-editor', 'ed', $opts, array(), $base, 'ok' );
	$run( 'save-missing', 'adm', $opts, array(), array( 'submit_duplicate_page' => 'x', 'duplicate_post_editor' => 'all' ), 'ok' );
	$run( 'save-fresh', 'adm', null, array(), $base, 'ok' );
	foreach ( file( $argv[3], FILE_IGNORE_NEW_LINES ) as $n => $line ) {
		if ( '' === $line || '#' === $line[0] ) {
			continue;
		}
		$text = stripcslashes( $line );
		$post = array( 'submit_duplicate_page' => 'x', 'duplicate_post_editor' => $text, 'duplicate_post_status' => $text, 'duplicate_post_redirect' => $text, 'duplicate_post_suffix' => $text );
		$run( "text-$n", 'adm', array( 'duplicate_post_editor' => 'all', 'duplicate_post_status' => 'draft', 'duplicate_post_redirect' => 'to_list', 'duplicate_post_suffix' => '' ), array(), $post, 'ok' );
	}
	delete_option( 'mk_fm_close_fm_help_c' );
	delete_option( 'duplicate_page_options' );
	exit;
}
