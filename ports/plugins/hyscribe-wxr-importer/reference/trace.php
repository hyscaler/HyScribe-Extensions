<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Runs WordPress Importer 0.9.7 in PHP's WordPress, inside the oracle's
// container:
//   php trace.php <plugin> parse <file>
//     what WXR_Parser_SimpleXML and WXR_Parser read, as path TAB value lines
//   php trace.php <plugin> import <file> <fetch 0|1> <authors JSON>
//     every WordPress call WP_Import::import() makes, with its answer
// The importer's class is loaded from its own file into the namespace
// HsTrace, unchanged but for that line, so its unqualified calls reach the
// loggers below first; each logs its arguments as passed and calls core.
// The authors JSON is a list of [login, user_map, user_new] form rows.

namespace HsTrace;

define( 'WP_LOAD_IMPORTERS', true );
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/admin.php';
require_once ABSPATH . 'wp-admin/includes/class-wp-importer.php';

$plugin = $argv[1];
require_once "$plugin/compat.php";
require_once "$plugin/php-toolkit/load.php";
foreach ( array( '', '-simplexml', '-xml', '-regex', '-xml-processor' ) as $parser ) {
	require_once "$plugin/parsers/class-wxr-parser$parser.php";
}

$trace = array();

function esc( $v ) {
	if ( null === $v ) {
		return '\N';
	}
	if ( is_bool( $v ) ) {
		return $v ? '1' : '';
	}
	return strtr( (string) $v, array( '\\' => '\\\\', "\t" => '\t', "\n" => '\n', "\r" => '\r' ) );
}

function pairs( $array ) {
	$out = array();
	foreach ( $array as $k => $v ) {
		$out[] = esc( $k ) . '=' . esc( $v );
	}
	return $out;
}

function log_call( $name, $fields, $result = null, $answers = false ) {
	$line = implode( "\t", array_merge( array( $name ), $fields ) );
	if ( $answers ) {
		$line .= "\t=>\t" . esc( $result );
	}
	$GLOBALS['trace'][] = $line;
}

function id_or_null( $r ) {
	if ( is_array( $r ) ) {
		$r = $r['term_id'];
	}
	return ( is_wp_error( $r ) || ! $r ) ? null : $r;
}

function sanitize_user( $username, $strict = false ) {
	$r = \sanitize_user( $username, $strict );
	log_call( 'sanitize_user', array( esc( $username ) ), $r, true );
	return $r;
}
function get_userdata( $id ) {
	$r = \get_userdata( $id );
	log_call( 'get_userdata', array( esc( $id ) ), $r ? $r->ID : null, true );
	return $r;
}
function wp_create_user( $login, $password, $email = '' ) {
	$r = \wp_create_user( $login, $password, $email );
	log_call( 'wp_create_user', array( esc( $login ) ), id_or_null( $r ), true );
	return $r;
}
function wp_insert_user( $data ) {
	$r    = \wp_insert_user( $data );
	$show = $data;
	unset( $show['user_pass'] );
	log_call( 'wp_insert_user', pairs( $show ), id_or_null( $r ), true );
	return $r;
}
function get_current_user_id() {
	$r = \get_current_user_id();
	log_call( 'get_current_user_id', array(), $r, true );
	return $r;
}
function term_exists( $term, $taxonomy = '', $parent = null ) {
	$r = \term_exists( $term, $taxonomy, $parent );
	log_call( 'term_exists', array( esc( $term ), esc( $taxonomy ) ), id_or_null( $r ), true );
	return $r;
}
function category_exists( $name, $parent = null ) {
	$r = \category_exists( $name, $parent );
	log_call( 'category_exists', array( esc( $name ) ), id_or_null( $r ), true );
	return $r;
}
function wp_insert_category( $data, $wp_error = false ) {
	$r = \wp_insert_category( $data, $wp_error );
	log_call( 'wp_insert_category', pairs( $data ), id_or_null( $r ), true );
	return $r;
}
function wp_insert_term( $term, $taxonomy, $args = array() ) {
	$r = \wp_insert_term( $term, $taxonomy, $args );
	log_call( 'wp_insert_term', array_merge( array( esc( $term ), esc( $taxonomy ) ), pairs( $args ) ), id_or_null( $r ), true );
	return $r;
}
function add_term_meta( $id, $key, $value, $unique = false ) {
	log_call( 'add_term_meta', array( esc( $id ), esc( $key ), esc( serialize( $value ) ) ) );
	return \add_term_meta( $id, $key, $value, $unique );
}
function post_type_exists( $type ) {
	$r = \post_type_exists( $type );
	log_call( 'post_type_exists', array( esc( $type ) ), $r, true );
	return $r;
}
function post_exists( $title, $content = '', $date = '', $type = '', $status = '' ) {
	$r = \post_exists( $title, $content, $date, $type, $status );
	log_call( 'post_exists', array( esc( $title ), esc( $content ), esc( $date ), esc( $type ) ), $r, true );
	return $r;
}
function get_post_type( $post = null ) {
	$r = \get_post_type( $post );
	log_call( 'get_post_type', array( esc( $post ) ), $r ? $r : null, true );
	return $r;
}
function wp_insert_post( $data, $wp_error = false, $fire_after_hooks = true ) {
	$r = \wp_insert_post( $data, $wp_error, $fire_after_hooks );
	log_call( 'wp_insert_post', pairs( $data ), id_or_null( $r ), true );
	return $r;
}
function stick_post( $id ) {
	log_call( 'stick_post', array( esc( $id ) ) );
	\stick_post( $id );
}
function wp_set_post_terms( $id, $terms = '', $taxonomy = 'post_tag', $append = false ) {
	log_call( 'wp_set_post_terms', array( esc( $id ), esc( implode( ',', $terms ) ), esc( $taxonomy ) ) );
	return \wp_set_post_terms( $id, $terms, $taxonomy, $append );
}
function comment_exists( $author, $date, $timezone = 'blog' ) {
	$r = \comment_exists( $author, $date, $timezone );
	log_call( 'comment_exists', array( esc( $author ), esc( $date ) ), (bool) $r, true );
	return $r;
}
function wp_filter_comment( $data ) {
	$GLOBALS['comment_data'] = $data;
	return \wp_filter_comment( $data );
}
function wp_insert_comment( $data ) {
	$r = \wp_insert_comment( $data );
	log_call( 'wp_insert_comment', pairs( $GLOBALS['comment_data'] ), id_or_null( $r ), true );
	return $r;
}
function add_comment_meta( $id, $key, $value, $unique = false ) {
	log_call( 'add_comment_meta', array( esc( $id ), esc( $key ), esc( serialize( $value ) ) ) );
	return \add_comment_meta( $id, $key, $value, $unique );
}
function add_post_meta( $id, $key, $value, $unique = false ) {
	log_call( 'add_post_meta', array( esc( $id ), esc( $key ), esc( serialize( $value ) ) ) );
	return \add_post_meta( $id, $key, $value, $unique );
}
function update_post_meta( $id, $key, $value, $prev = '' ) {
	log_call( 'update_post_meta', array( esc( $id ), esc( $key ), esc( serialize( $value ) ) ) );
	return \update_post_meta( $id, $key, $value, $prev );
}
function wp_update_nav_menu_item( $menu, $item, $args = array(), $fire_after_hooks = true ) {
	$r = \wp_update_nav_menu_item( $menu, $item, $args, $fire_after_hooks );
	log_call( 'wp_update_nav_menu_item', array_merge( array( esc( $menu ) ), pairs( $args ) ), id_or_null( $r ), true );
	return $r;
}
// backfill_parents() updates post_parent with $wpdb, then cleans the cache.
function clean_post_cache( $post ) {
	global $wpdb;
	$parent = $wpdb->get_var( $wpdb->prepare( "SELECT post_parent FROM $wpdb->posts WHERE ID = %d", $post ) );
	log_call( 'set_post_parent', array( esc( $post ), esc( $parent ) ) );
	\clean_post_cache( $post );
}

function dump( $path, $v ) {
	if ( is_array( $v ) ) {
		echo $path, "\t[", count( $v ), "]\n";
		foreach ( $v as $k => $x ) {
			dump( $path . '.' . esc( $k ), $x );
		}
	} elseif ( is_int( $v ) ) {
		echo $path, "\ti:", $v, "\n";
	} else {
		echo $path, "\ts:", esc( $v ), "\n";
	}
}

$file = $argv[3];
if ( 'parse' === $argv[2] ) {
	$simple = ( new \WXR_Parser_SimpleXML() )->parse( $file );
	echo "simplexml\t", is_wp_error( $simple ) ? $simple->get_error_code() : 'ok', "\n";
	$parsed = ( new \WXR_Parser() )->parse( $file );
	if ( is_wp_error( $parsed ) ) {
		echo "error\t", $parsed->get_error_code(), "\n";
	} else {
		foreach ( $parsed as $k => $v ) {
			dump( $k, $v );
		}
	}
	exit;
}

class_alias( 'WP_Importer', 'HsTrace\WP_Importer' );
class_alias( 'WP_Error', 'HsTrace\WP_Error' );
class_alias( 'WXR_Parser', 'HsTrace\WXR_Parser' );
$source = file_get_contents( "$plugin/class-wp-import.php" );
$copy   = '/tmp/hs-trace-import.php';
file_put_contents( $copy, preg_replace( '/^<\?php/', "<?php\nnamespace HsTrace;", $source, 1 ) );
require $copy;
unlink( $copy );

$_POST = array( 'imported_authors' => array(), 'user_map' => array(), 'user_new' => array() );
foreach ( json_decode( $argv[5], true ) as $i => $row ) {
	$_POST['imported_authors'][ $i ] = $row[0];
	$_POST['user_map'][ $i ]         = $row[1];
	$_POST['user_new'][ $i ]         = $row[2];
}
wp_set_current_user( 1 );
$importer                    = new WP_Import();
$importer->fetch_attachments = '1' === $argv[4];
ob_start();
$importer->import( $file, array( 'rewrite_urls' => false ) );
ob_end_clean();
echo implode( "\n", $trace ), "\n";
