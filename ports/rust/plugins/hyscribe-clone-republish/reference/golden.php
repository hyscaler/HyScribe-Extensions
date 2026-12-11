<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints what Yoast Duplicate Post 4.7 answers, as TSV, in the oracle with
// oracle.php active: `php golden.php <suite>`.
//   version      version_compare( $a, $b ) over pairs of versions
//   cast         (int), is_numeric() and empty() of strings
//   sanitize     sanitize_text_field() of strings
//   upgrade      the options and capabilities duplicate_post_admin_init()
//                leaves, from each state of $upgrades
//   clone        duplicate_post_create_duplicate() over each case of
//                $clones: the post array it hands to wp_insert_post(),
//                the meta keys and terms the copy got
//   handler      the three link handlers over each request of $handlers
//   permissions  the predicates of Permissions_Helper and
//                Post_Republisher::determine_post_status()
//   republish    create_duplicate_for_rewrite_and_republish() over each
//                case of $rewrites: its post array and the meta it writes
// Every case runs after a savepoint that is rolled back.

ini_set( 'display_errors', '0' );
define( 'WP_ADMIN', true );
require '/var/www/html/wp-load.php';

use Yoast\WP\Duplicate_Post\Permissions_Helper;
use Yoast\WP\Duplicate_Post\Post_Duplicator;
use Yoast\WP\Duplicate_Post\Post_Republisher;
use Yoast\WP\Duplicate_Post\Handlers\Link_Handler;

function dp_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

class Dp_Stop extends Exception {
}

add_filter(
	'wp_die_handler',
	function () {
		return function ( $message ) {
			if ( $message instanceof WP_Error ) {
				$message = $message->get_error_message();
			}
			throw new Dp_Stop( 'die:' . ( false !== strpos( $message, 'link you followed has expired' ) ? 'nonce' : wp_strip_all_tags( $message ) ) );
		};
	}
);
add_filter(
	'wp_redirect',
	function ( $location ) {
		throw new Dp_Stop( 'redirect:' . $location );
	}
);

global $wpdb;
$wpdb->query( 'START TRANSACTION' );

function dp_begin() {
	global $wpdb;
	$wpdb->query( 'SAVEPOINT dp_case' );
}

function dp_end() {
	global $wpdb, $wp_roles;
	$wpdb->query( 'ROLLBACK TO SAVEPOINT dp_case' );
	wp_cache_flush();
	$wp_roles = new WP_Roles();
	wp_set_current_user( 0 );
	$_GET = $_POST = $_REQUEST = array();
	unset( $_SERVER['HTTP_REFERER'] );
}

/** The plugin's first load over a fresh install, as the cases start from. */
function dp_defaults() {
	remove_all_actions( 'duplicate_post_after_duplicated' );
	duplicate_post_admin_init();
}

function dp_user( $role ) {
	if ( 'none' === $role ) {
		return 0;
	}
	if ( 'administrator' === $role ) {
		$id = 1;
	} else {
		$id = wp_insert_user(
			array(
				'user_login' => 'dp-' . $role,
				'user_pass'  => 'x',
				'role'       => $role,
			)
		);
	}
	wp_set_current_user( $id );
	return $id;
}

function dp_caps() {
	$caps = array();
	foreach ( array( 'copy_posts', 'publish_posts', 'publish_pages', 'edit_others_posts', 'edit_others_pages', 'edit_post' ) as $cap ) {
		$caps[ $cap ] = 'edit_post' === $cap ? false : current_user_can( $cap );
	}
	unset( $caps['edit_post'] );
	return $caps;
}

function dp_source( $spec, $self ) {
	$other  = $self + 1000;
	$author = ( isset( $spec['author'] ) && 'self' === $spec['author'] ) ? $self : $other;
	$fields = array_merge(
		array(
			'post_type'      => 'post',
			'post_status'    => 'publish',
			'post_title'     => 'Original',
			'post_content'   => '<p>Body</p>',
			'post_excerpt'   => 'Excerpt',
			'post_name'      => 'original',
			'post_parent'    => 0,
			'menu_order'     => 3,
			'post_password'  => '',
			'comment_status' => 'closed',
			'ping_status'    => 'closed',
			'post_date'      => '2020-01-02 03:04:05',
		),
		$spec
	);
	unset( $fields['author'] );
	$fields['post_author'] = $author;
	$id                    = wp_insert_post( wp_slash( $fields ), true );
	foreach ( $spec['meta'] ?? array() as $pair ) {
		add_post_meta( $id, $pair[0], wp_slash( $pair[1] ) );
	}
	return $id;
}

function dp_apply_options( $options ) {
	foreach ( $options as $name => $value ) {
		update_option( $name, $value );
	}
}

$mode = $argv[1] ?? '';

if ( 'version' === $mode ) {
	$versions = array(
		'', '0', '1', '1.0', '1.0.0', '1.', '.1', '3.5.2', '3.5.1', '3.5.10', '3.4.4', '3.5',
		'3.5.2.0', '3.5.2.1', '3.5.2-beta', '3.5.2beta1', '3.5.2RC1', '3.5.2rc', '3.5.2-dev',
		'3.5.2pl1', '3.5.2p', '3.5.2a', '3.5.2alpha2', '3.5.2b', '3.5.2#', '3.5.2-x', '4.0-beta',
		'4', '10', '2', 'abc', 'dev', 'pl', '#', '#1', '-1', '1--2', '1__2', '1++2', '1 2', '1..2',
		'1.a', 'a.1', '1a', 'a1', '1.0a', "3.5.2\xc3\xa9", '99999999999999999999', '3.05.2', '03.5.2',
		'1.0.0.0.0', '1.0.0.0.1', 'v3.5.2', '3.5.2 ', ' 3.5.2', 'true', 'RC', 'beta', 'alpha',
		'4.0.0', '4.0.0-beta', '4.0.0beta1', '4.0.0rc1', '4.0.0pl1', '3.9.9', '4.0.1', '4.6', '4.7',
		'#1.', '#1.0', '#1.a', '#1..', '#.1',
	);
	foreach ( $versions as $a ) {
		foreach ( $versions as $b ) {
			echo bin2hex( $a ), "\t", bin2hex( $b ), "\t", version_compare( $a, $b ), "\n";
		}
	}
	exit( 0 );
}

if ( 'cast' === $mode ) {
	$strings = array(
		'', '0', '1', '2', '-1', '+3', ' 4', "\t5", "6 ", '7abc', 'abc', '1.9', '-1.9', '2.7', '.5', '5.', '.', '1e2', '1E2', '1e', '1e-1', '-1e1', '1.5e3', '0x1A', '0b11', '012', '00', '-0',
		'9223372036854775807', '9223372036854775808', '-9223372036854775808', '-9223372036854775809', '99999999999999999999', '1e19', '1e400', ' ', '  12  ', "\n7", "7\n", "\x0b8", "\x0c9", "1\x00", '1 2', '1,5', 'true', 'null', 'INF', 'NAN', '+', '-', '+.5', '-.5e1', '1_000', '٣', "\xc3\xa9",
	);
	foreach ( $strings as $s ) {
		echo bin2hex( $s ), "\t", (int) $s, "\t", is_numeric( $s ) ? 1 : 0, "\t", empty( $s ) ? 1 : 0, "\n";
	}
	exit( 0 );
}

if ( 'sanitize' === $mode ) {
	$strings = array(
		'', '0', 'plain', '  a  b  ', "a\tb\nc\r\nd", 'a%20b', '%41', 'a%zz', '%4', 'x %41 y', 'a%2520b', '%%41%41', '%41%', ' %41 ', 'a > b', 'a>b', '&lt;', 'caf' . "\xc3\xa9", "\xe2\x9c\x93 ok", 'a/b', '"q"', "it's", 'a  %20  b', '%AA%bb', '%G1', "\n%41\n", 'a%20%20b', '%0A', 'tab%09tab',
	);
	foreach ( $strings as $s ) {
		echo bin2hex( $s ), "\t", bin2hex( sanitize_text_field( $s ) ), "\n";
	}
	exit( 0 );
}

if ( 'upgrade' === $mode ) {
	$wp_defaults = array(
		'duplicate_post_show_row'         => '1',
		'duplicate_post_show_adminbar'    => '0',
		'duplicate_post_show_submitbox'   => '1',
		'duplicate_post_show_bulkactions' => '0',
	);
	$upgrades    = array(
		'fresh'                      => array(),
		'fresh-seo-roles'            => array( '@roles' => array( 'wpseo_manager', 'wpseo_editor' ) ),
		'current'                    => array( 'duplicate_post_version' => '4.7', 'duplicate_post_copytitle' => '0' ),
		'update-4-6'                 => array( 'duplicate_post_version' => '4.6', 'duplicate_post_copytitle' => '0', 'duplicate_post_show_notice' => '1' ),
		'update-3-2-6'               => $wp_defaults + array(
			'duplicate_post_version'              => '3.2.6',
			'duplicate_post_blacklist'            => 'a,_thumbnail_id, _wp_page_template ,b',
			'duplicate_post_taxonomies_blacklist' => array( 'post_format', 'category' ),
		),
		'update-3-2-6-no-old'        => array( 'duplicate_post_version' => '3.2.6' ),
		'update-4-0-0'               => $wp_defaults + array( 'duplicate_post_version' => '4.0.0' ),
		'update-4-0-0-beta'          => $wp_defaults + array( 'duplicate_post_version' => '4.0.0-beta' ),
		'update-3-9'                 => $wp_defaults + array( 'duplicate_post_version' => '3.9' ),
		'update-empty-string'        => array( 'duplicate_post_version' => '' ),
		'update-zero'                => array( 'duplicate_post_version' => '0' ),
		'taxonomies-scalar'          => array( 'duplicate_post_version' => '4.5', 'duplicate_post_taxonomies_blacklist' => 'post_format' ),
		'taxonomies-other-scalar'    => array( 'duplicate_post_version' => '4.5', 'duplicate_post_taxonomies_blacklist' => 'category' ),
		'taxonomies-first'           => array( 'duplicate_post_version' => '4.5', 'duplicate_post_taxonomies_blacklist' => array( 'post_format', 'category', 'post_tag' ) ),
		'taxonomies-middle'          => array( 'duplicate_post_version' => '4.5', 'duplicate_post_taxonomies_blacklist' => array( 'category', 'post_format', 'post_tag', 'post_format' ) ),
		'taxonomies-only'            => array( 'duplicate_post_version' => '4.5', 'duplicate_post_taxonomies_blacklist' => array( 'post_format' ) ),
		'taxonomies-empty-string'    => array( 'duplicate_post_version' => '4.5', 'duplicate_post_taxonomies_blacklist' => '' ),
		'taxonomies-zero'            => array( 'duplicate_post_version' => '4.5', 'duplicate_post_taxonomies_blacklist' => '0' ),
		'taxonomies-keys'            => array( 'duplicate_post_version' => '4.5', 'duplicate_post_taxonomies_blacklist' => array( 'a' => 'post_format', 'b' => 'category' ) ),
		'blacklist-thumbnail'        => array( 'duplicate_post_version' => '4.5', 'duplicate_post_blacklist' => ' _thumbnail_id' ),
		'blacklist-template'         => array( 'duplicate_post_version' => '4.5', 'duplicate_post_blacklist' => '_wp_page_template' ),
		'blacklist-both-twice'       => array( 'duplicate_post_version' => '4.5', 'duplicate_post_blacklist' => "_thumbnail_id,x,_thumbnail_id,\t_wp_page_template\n,y" ),
		'blacklist-plain'            => array( 'duplicate_post_version' => '4.5', 'duplicate_post_blacklist' => 'a, b ,,c' ),
		'blacklist-wildcard'         => array( 'duplicate_post_version' => '4.5', 'duplicate_post_blacklist' => '_yoast_*,x' ),
		'blacklist-empty'            => array( 'duplicate_post_version' => '4.5', 'duplicate_post_blacklist' => '' ),
		'blacklist-unicode'          => array( 'duplicate_post_version' => '4.5', 'duplicate_post_blacklist' => "caf\xc3\xa9,\"q\",a/b" ),
		'show-links-in-partial'      => array( 'duplicate_post_version' => '3.0', 'duplicate_post_show_row' => '0' ),
	);
	foreach ( $upgrades as $name => $initial ) {
		dp_begin();
		foreach ( $initial['@roles'] ?? array() as $role ) {
			add_role( $role, $role );
		}
		unset( $initial['@roles'] );
		dp_apply_options( $initial );
		remove_all_actions( 'duplicate_post_after_duplicated' );
		duplicate_post_admin_init();
		$rows = $wpdb->get_results( "SELECT option_name, option_value FROM {$wpdb->options} WHERE option_name LIKE 'duplicate\\_post\\_%' ORDER BY option_name" );
		$out  = array();
		foreach ( $rows as $row ) {
			$out[ $row->option_name ] = maybe_unserialize( $row->option_value );
		}
		$caps = array();
		foreach ( array( 'administrator', 'editor', 'author', 'wpseo_manager', 'wpseo_editor' ) as $role ) {
			$object = get_role( $role );
			if ( $object ) {
				$caps[ $role ] = $object->has_cap( 'copy_posts' );
			}
		}
		echo $name, "\t", dp_json( $initial ), "\t", dp_json( array( 'roles' => $caps, 'options' => $out ) ), "\n";
		dp_end();
	}
	exit( 0 );
}

/** Cases of the Clone and New Draft actions, over the default options. */
$clones = array(
	'defaults'            => array(),
	'defaults-editor'     => array( 'user' => 'editor' ),
	'defaults-author'     => array( 'user' => 'author', 'options' => array( '@caps' => 1 ) ),
	'copy-all'            => array(
		'options' => array(
			'duplicate_post_copydate' => '1', 'duplicate_post_copystatus' => '1', 'duplicate_post_copyslug' => '1',
			'duplicate_post_copyauthor' => '1', 'duplicate_post_copypassword' => '1',
		),
		'post'    => array( 'post_password' => 'secret', 'post_status' => 'publish' ),
	),
	'copy-none'           => array(
		'options' => array(
			'duplicate_post_copytitle' => '0', 'duplicate_post_copyexcerpt' => '0', 'duplicate_post_copycontent' => '0',
			'duplicate_post_copymenuorder' => '0',
		),
	),
	'prefix-suffix'       => array( 'options' => array( 'duplicate_post_title_prefix' => 'Copy of', 'duplicate_post_title_suffix' => '(dup)' ) ),
	'prefix-only-no-title' => array( 'options' => array( 'duplicate_post_title_prefix' => 'Copy of', 'duplicate_post_copytitle' => '0' ) ),
	'prefix-spaces'       => array( 'options' => array( 'duplicate_post_title_prefix' => "  A \t b\n", 'duplicate_post_title_suffix' => '  ' ) ),
	'prefix-percent'      => array( 'options' => array( 'duplicate_post_title_prefix' => 'a%20b %zz', 'duplicate_post_title_suffix' => '%C3%A9' ) ),
	'prefix-gt'           => array( 'options' => array( 'duplicate_post_title_prefix' => 'a > b', 'duplicate_post_title_suffix' => '1 < 2' ) ),
	'prefix-zero'         => array( 'options' => array( 'duplicate_post_title_prefix' => '0', 'duplicate_post_title_suffix' => '0' ) ),
	'new-draft-status'    => array( 'status' => 'draft', 'options' => array( 'duplicate_post_copystatus' => '1' ) ),
	'status-pending'      => array( 'status' => 'pending', 'options' => array( 'duplicate_post_copystatus' => '1' ), 'post' => array( 'post_status' => 'pending' ) ),
	'status-future'       => array( 'options' => array( 'duplicate_post_copystatus' => '1' ), 'post' => array( 'post_status' => 'future', 'post_date' => '2099-01-01 00:00:00' ) ),
	'status-private'      => array( 'options' => array( 'duplicate_post_copystatus' => '1' ), 'post' => array( 'post_status' => 'private' ) ),
	'status-contributor'  => array( 'user' => 'contributor', 'options' => array( 'duplicate_post_copystatus' => '1', '@grant' => 'copy_posts' ) ),
	'page-contributor'    => array( 'user' => 'contributor', 'options' => array( 'duplicate_post_copystatus' => '1', '@grant' => 'copy_posts' ), 'post' => array( 'post_type' => 'page' ) ),
	'page-copy-all'       => array( 'options' => array( 'duplicate_post_copystatus' => '1', 'duplicate_post_copyauthor' => '1' ), 'post' => array( 'post_type' => 'page' ) ),
	'film-author'         => array( 'user' => 'author', 'options' => array( '@grant' => 'copy_posts', 'duplicate_post_copyauthor' => '1', 'duplicate_post_types_enabled' => array( 'film' ) ), 'post' => array( 'post_type' => 'film' ) ),
	'post-author-self'    => array( 'user' => 'editor', 'options' => array( 'duplicate_post_copyauthor' => '1' ), 'post' => array( 'author' => 'self' ) ),
	'author-editor-posts' => array( 'user' => 'editor', 'options' => array( 'duplicate_post_copyauthor' => '1' ) ),
	'author-author-post'  => array( 'user' => 'author', 'options' => array( '@grant' => 'copy_posts', 'duplicate_post_copyauthor' => '1' ) ),
	'menu-increase'       => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => '5' ) ),
	'menu-decrease'       => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => '-2' ) ),
	'menu-increase-nomenu' => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => '5', 'duplicate_post_copymenuorder' => '0' ) ),
	'menu-increase-float' => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => '2.7' ) ),
	'menu-increase-text'  => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => 'abc' ) ),
	'menu-increase-zero'  => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => '0' ) ),
	'menu-increase-space' => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => ' 4' ) ),
	'menu-increase-sign'  => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => '+3' ) ),
	'menu-increase-exp'   => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => '1e2' ) ),
	'menu-increase-hex'   => array( 'options' => array( 'duplicate_post_increase_menu_order_by' => '0x1A' ) ),
	'parent-id'           => array( 'parent_id' => 77 ),
	'parent-original'     => array( 'post' => array( 'post_parent' => 55 ) ),
	'not-enabled'         => array( 'post' => array( 'post_type' => 'book' ) ),
	'enabled-book'        => array( 'options' => array( 'duplicate_post_types_enabled' => array( 'book' ) ), 'post' => array( 'post_type' => 'book' ) ),
	'types-scalar'        => array( 'options' => array( 'duplicate_post_types_enabled' => 'post' ) ),
	'types-empty'         => array( 'options' => array( 'duplicate_post_types_enabled' => array() ) ),
	'attachment'          => array( 'post' => array( 'post_type' => 'attachment', 'post_status' => 'inherit', 'post_mime_type' => 'image/png' ) ),
	'comment-status-open' => array( 'post' => array( 'comment_status' => 'open', 'ping_status' => 'open' ) ),
	'meta-plain'          => array( 'post' => array( 'meta' => array( array( 'a', '1' ), array( 'a', '2' ), array( 'b', 'x' ), array( '_edit_lock', '1:1' ), array( '_edit_last', '1' ), array( '_dp_is_rewrite_republish_copy', '1' ), array( '_dp_has_rewrite_republish_copy', '9' ), array( '_dp_original', '4' ), array( '_dp_creation_date_gmt', '2020-01-01 00:00:00' ), array( '_dp_has_been_republished', '1' ), array( '_thumbnail_id', '5' ), array( '_wp_page_template', 'full.php' ) ) ) ),
	'meta-no-thumb'       => array( 'options' => array( 'duplicate_post_copythumbnail' => '0' ), 'post' => array( 'meta' => array( array( '_thumbnail_id', '5' ), array( '_wp_page_template', 'full.php' ), array( 'c', '1' ) ) ) ),
	'meta-no-template'    => array( 'options' => array( 'duplicate_post_copytemplate' => '0' ), 'post' => array( 'meta' => array( array( '_thumbnail_id', '5' ), array( '_wp_page_template', 'full.php' ), array( 'c', '1' ) ) ) ),
	'meta-list'           => array( 'options' => array( 'duplicate_post_blacklist' => 'b,c' ), 'post' => array( 'meta' => array( array( 'a', '1' ), array( 'b', '2' ), array( 'c', '3' ), array( 'bb', '4' ) ) ) ),
	'meta-list-spaces'    => array( 'options' => array( 'duplicate_post_blacklist' => ' b , ,0, c ' ), 'post' => array( 'meta' => array( array( 'a', '1' ), array( 'b', '2' ), array( 'c', '3' ), array( '0', '4' ), array( '', '5' ) ) ) ),
	'meta-glob'           => array( 'options' => array( 'duplicate_post_blacklist' => 'field*,_x_*_y' ), 'post' => array( 'meta' => array( array( 'field', '1' ), array( 'field1', '2' ), array( 'fields_a', '3' ), array( 'myfield', '4' ), array( '_x_a_y', '5' ), array( '_x__y', '6' ), array( '_x_a_y_z', '7' ), array( 'field-x', '8' ), array( 'keep', '9' ) ) ) ),
	'meta-glob-only'      => array( 'options' => array( 'duplicate_post_blacklist' => '*' ), 'post' => array( 'meta' => array( array( 'a', '1' ), array( '', '2' ), array( 'b-c', '3' ), array( '_edit_lock', '1' ) ) ) ),
	'meta-glob-middle'    => array( 'options' => array( 'duplicate_post_blacklist' => 'a*b' ), 'post' => array( 'meta' => array( array( 'ab', '1' ), array( 'a_b', '2' ), array( 'a-b', '3' ), array( 'xab', '4' ), array( 'abx', '5' ), array( 'a1b2b', '6' ) ) ) ),
	'meta-glob-pipe'      => array( 'options' => array( 'duplicate_post_blacklist' => 'a|b,x*' ), 'post' => array( 'meta' => array( array( 'a', '1' ), array( 'b', '2' ), array( 'a|b', '3' ), array( 'xy', '4' ) ) ) ),
	'meta-glob-dot'       => array( 'options' => array( 'duplicate_post_blacklist' => 'a.b,x*' ), 'post' => array( 'meta' => array( array( 'a.b', '1' ), array( 'aXb', '2' ), array( 'xy', '3' ) ) ) ),
	'meta-glob-hash'      => array( 'options' => array( 'duplicate_post_blacklist' => 'a#b,x*' ), 'post' => array( 'meta' => array( array( 'a#b', '1' ), array( 'xy', '2' ) ) ) ),
	'meta-literal-regexchars' => array( 'options' => array( 'duplicate_post_blacklist' => 'a.b,c(d' ), 'post' => array( 'meta' => array( array( 'a.b', '1' ), array( 'aXb', '2' ), array( 'c(d', '3' ) ) ) ),
	'meta-array'          => array( 'post' => array( 'meta' => array( array( 'arr', array( 'k' => "it's", 'n' => array( 1, "a\\b" ) ) ), array( 'num', '12' ) ) ) ),
	'meta-unicode'        => array( 'post' => array( 'meta' => array( array( 'caf' . "\xc3\xa9", 'v' ), array( 'q', "\xe2\x9c\x93" ) ) ) ),
	'terms-default'       => array( 'post' => array( 'terms' => array( 'category' => array( 'news', 'tech' ), 'post_tag' => array( 'a', 'b' ) ) ) ),
	'terms-format'        => array( 'post' => array( 'terms' => array( 'post_format' => array( 'post-format-aside' ), 'category' => array( 'news' ) ) ) ),
	'terms-format-off'    => array( 'options' => array( 'duplicate_post_copyformat' => '0' ), 'post' => array( 'terms' => array( 'post_format' => array( 'post-format-aside' ), 'category' => array( 'news' ) ) ) ),
	'terms-blacklist'     => array( 'options' => array( 'duplicate_post_taxonomies_blacklist' => array( 'post_tag' ) ), 'post' => array( 'terms' => array( 'category' => array( 'news' ), 'post_tag' => array( 'a' ) ) ) ),
	'terms-blacklist-scalar' => array( 'options' => array( 'duplicate_post_taxonomies_blacklist' => 'category' ), 'post' => array( 'terms' => array( 'category' => array( 'news' ), 'post_tag' => array( 'a' ) ) ) ),
	'terms-none'          => array(),
	'terms-page'          => array( 'post' => array( 'post_type' => 'page' ) ),
	'terms-film-formats'  => array( 'options' => array( 'duplicate_post_types_enabled' => array( 'film' ) ), 'post' => array( 'post_type' => 'film' ) ),
);
$cases = array();
foreach ( $clones as $name => $case ) {
	$cases[ $name ] = $case;
}

function dp_run_case( $name, $case ) {
	global $wpdb;
	dp_begin();
	dp_defaults();
	$options = $case['options'] ?? array();
	$grant   = $options['@grant'] ?? null;
	unset( $options['@grant'], $options['@caps'] );
	dp_apply_options( $options );
	$self = dp_user( $case['user'] ?? 'administrator' );
	if ( $grant ) {
		wp_get_current_user()->add_cap( $grant );
		wp_cache_flush();
		wp_set_current_user( $self );
	}
	$spec = $case['post'] ?? array();
	$terms = $spec['terms'] ?? array();
	unset( $spec['terms'] );
	$source = dp_source( $spec, $self );
	foreach ( $terms as $taxonomy => $slugs ) {
		foreach ( $slugs as $slug ) {
			if ( ! term_exists( $slug, $taxonomy ) ) {
				wp_insert_term( $slug, $taxonomy, array( 'slug' => $slug ) );
			}
		}
		wp_set_object_terms( $source, $slugs, $taxonomy );
	}
	$post = get_post( $source );
	$plan = null;
	add_filter(
		'duplicate_post_new_post',
		function ( $new_post ) use ( &$plan ) {
			$plan = $new_post;
			return $new_post;
		},
		9999
	);
	$source_terms = array();
	$source_type  = get_post_type( $source );
	foreach ( array_merge( get_object_taxonomies( $source_type ), array( 'post_format' ) ) as $taxonomy ) {
		$source_terms[ $taxonomy ] = wp_list_pluck( wp_get_object_terms( $source, $taxonomy ), 'slug' );
	}
	$result = array(
		'inputs' => array(
			'options' => $options,
			'user'    => $case['user'] ?? 'administrator',
			'post'    => $spec + array( 'terms' => $terms ),
			'status'  => $case['status'] ?? '',
			'parent'  => $case['parent_id'] ?? '',
		),
		'caps'   => dp_caps(),
		'source' => array(
			'meta_keys'    => get_post_custom_keys( $source ) ?: array(),
			'terms'        => array_filter( $source_terms ),
			'taxonomies'   => get_object_taxonomies( $source_type ),
			'formats'      => post_type_supports( $source_type, 'post-formats' ),
			'hierarchical' => is_post_type_hierarchical( $source_type ),
		),
	);
	try {
		$new_id = duplicate_post_create_duplicate( $post, $case['status'] ?? '', $case['parent_id'] ?? '' );
		$result['die'] = is_wp_error( $new_id ) ? $new_id->get_error_message() : null;
	} catch ( Dp_Stop $stop ) {
		$new_id        = 0;
		$result['die'] = $stop->getMessage();
	}
	if ( is_array( $plan ) ) {
		$other = $self + 1000;
		foreach ( array( 'post_author' ) as $field ) {
			$plan[ $field ] = ( (int) $plan[ $field ] === $self ) ? 'self' : ( (int) $plan[ $field ] === $other ? 'other' : $plan[ $field ] );
		}
	}
	$result['plan'] = $plan;
	if ( $new_id && ! is_wp_error( $new_id ) ) {
		$meta = get_post_custom( $new_id );
		$out  = array();
		foreach ( $meta as $key => $values ) {
			if ( in_array( $key, array( '_edit_lock', '_edit_last' ), true ) ) {
				continue;
			}
			foreach ( $values as $value ) {
				$out[] = array( $key, maybe_unserialize( $value ) );
			}
		}
		$result['meta'] = $out;
		$copy_terms     = array();
		foreach ( get_object_taxonomies( get_post_type( $new_id ) ) as $taxonomy ) {
			$copy_terms[ $taxonomy ] = wp_list_pluck( wp_get_object_terms( $new_id, $taxonomy ), 'slug' );
		}
		if ( post_type_supports( get_post_type( $new_id ), 'post-formats' ) && empty( $copy_terms['post_format'] ) ) {
			$copy_terms['post_format'] = wp_list_pluck( wp_get_object_terms( $new_id, 'post_format' ), 'slug' );
		}
		$result['terms'] = array_filter( $copy_terms );
		$row             = get_post( $new_id );
		$result['row']   = array(
			'post_title'   => $row->post_title,
			'post_status'  => $row->post_status,
			'post_name'    => $row->post_name,
			'menu_order'   => $row->menu_order,
			'post_parent'  => $row->post_parent,
			'post_excerpt' => $row->post_excerpt,
		);
	}
	echo $name, "\t", dp_json( $result ), "\n";
	dp_end();
}

if ( 'clone' === $mode ) {
	foreach ( $cases as $name => $case ) {
		dp_run_case( $name, $case );
	}
	exit( 0 );
}

if ( 'handler' === $mode ) {
	$handlers = array();
	foreach ( array( 'new_draft', 'clone', 'rewrite' ) as $action ) {
		foreach ( array( 'administrator', 'editor', 'author', 'none' ) as $user ) {
			$handlers[ "$action-$user-ok" ]          = array( $action, $user, 'valid', 'post' );
			$handlers[ "$action-$user-bad-nonce" ]   = array( $action, $user, 'bad', 'post' );
			$handlers[ "$action-$user-no-nonce" ]    = array( $action, $user, 'none', 'post' );
			$handlers[ "$action-$user-other-nonce" ] = array( $action, $user, 'other', 'post' );
		}
		$handlers[ "$action-missing" ]        = array( $action, 'administrator', 'valid', 'missing' );
		$handlers[ "$action-no-param" ]       = array( $action, 'administrator', 'valid', 'no-param' );
		$handlers[ "$action-post-param" ]     = array( $action, 'administrator', 'valid', 'post-param' );
		$handlers[ "$action-action-only" ]    = array( $action, 'administrator', 'valid', 'action-only' );
		$handlers[ "$action-rr-copy" ]        = array( $action, 'administrator', 'valid', 'rr-copy' );
		$handlers[ "$action-draft-original" ] = array( $action, 'administrator', 'valid', 'draft' );
		$handlers[ "$action-has-copy" ]       = array( $action, 'administrator', 'valid', 'has-copy' );
		$handlers[ "$action-referer-post" ]   = array( $action, 'administrator', 'valid', 'referer-post' );
		$handlers[ "$action-referer-list" ]   = array( $action, 'administrator', 'valid', 'referer-list' );
		$handlers[ "$action-page" ]           = array( $action, 'administrator', 'valid', 'page' );
		$handlers[ "$action-classic" ]        = array( $action, 'administrator', 'valid', 'classic' );
		$handlers[ "$action-attachment" ]     = array( $action, 'administrator', 'valid', 'attachment' );
		$handlers[ "$action-not-enabled" ]    = array( $action, 'administrator', 'valid', 'book' );
		$handlers[ "$action-negative" ]       = array( $action, 'administrator', 'valid', 'negative' );
		$handlers[ "$action-text-id" ]        = array( $action, 'administrator', 'valid', 'text-id' );
	}
	foreach ( $handlers as $name => $h ) {
		list( $action, $role, $nonce, $kind ) = $h;
		dp_begin();
		dp_defaults();
		$self = dp_user( $role );
		$spec = array();
		if ( 'page' === $kind ) {
			$spec = array( 'post_type' => 'page' );
		} elseif ( 'attachment' === $kind ) {
			$spec = array( 'post_type' => 'attachment', 'post_status' => 'inherit' );
		} elseif ( 'book' === $kind ) {
			$spec = array( 'post_type' => 'book' );
		} elseif ( 'draft' === $kind ) {
			$spec = array( 'post_status' => 'draft' );
		}
		$source = dp_source( $spec, 1 );
		if ( 'rr-copy' === $kind ) {
			update_post_meta( $source, '_dp_is_rewrite_republish_copy', 1 );
		}
		if ( 'has-copy' === $kind ) {
			update_post_meta( $source, '_dp_has_rewrite_republish_copy', 999 );
		}
		$id = $source;
		if ( 'missing' === $kind ) {
			$id = 999999;
		} elseif ( 'negative' === $kind ) {
			$id = -5;
		}
		$name_action = 'duplicate_post_' . $action;
		$nonce_action = $name_action . '_' . $id;
		$token = '';
		if ( 'valid' === $nonce ) {
			$token = wp_create_nonce( $nonce_action );
		} elseif ( 'bad' === $nonce ) {
			$token = 'zzzzzzzzzz';
		} elseif ( 'other' === $nonce ) {
			$token = wp_create_nonce( $name_action . '_' . ( $id + 1 ) );
		}
		$params = array( 'action' => $name_action );
		if ( 'no-param' !== $kind && 'action-only' !== $kind && 'post-param' !== $kind ) {
			$params['post'] = (string) ( 'text-id' === $kind ? $id . 'abc' : $id );
		}
		if ( '' !== $token ) {
			$params['_wpnonce'] = $token;
		}
		if ( 'classic' === $kind ) {
			$params['classic-editor'] = '';
		}
		if ( 'post-param' === $kind ) {
			$_POST['post'] = (string) $id;
			$nonce_action = $name_action . '_' . $id;
		} else {
			$_GET = $params;
		}
		if ( 'post-param' === $kind ) {
			$_GET = array( 'action' => $name_action, '_wpnonce' => $token );
		}
		$_REQUEST = array_merge( $_GET, $_POST );
		if ( 'referer-post' === $kind ) {
			$_SERVER['HTTP_REFERER'] = admin_url( 'post.php?post=' . $id . '&action=edit' );
		} elseif ( 'referer-list' === $kind ) {
			$_SERVER['HTTP_REFERER'] = admin_url( 'edit.php?post_type=post&cloned=1&ids=3&paged=2' );
		}
		$handler = new Link_Handler( new Post_Duplicator(), new Permissions_Helper() );
		$method  = $action . '_link_action_handler';
		try {
			$handler->$method();
			$outcome = 'returned';
		} catch ( Dp_Stop $stop ) {
			$outcome = $stop->getMessage();
		}
		$new = $wpdb->get_var( "SELECT MAX(ID) FROM {$wpdb->posts}" );
		$outcome = str_replace( admin_url(), '{admin}', $outcome );
		$outcome = preg_replace( '/post=' . preg_quote( (string) $new, '/' ) . '(?!\d)/', 'post={new}', $outcome );
		$outcome = preg_replace( '/ids=' . preg_quote( (string) $source, '/' ) . '(?!\d)/', 'ids={source}', $outcome );
		$outcome = preg_replace( '/post=' . preg_quote( (string) $source, '/' ) . '(?!\d)/', 'post={source}', $outcome );
		$outcome = str_replace( ': ' . $id, ': {id}', $outcome );
		echo $name, "\t", dp_json( array( 'action' => $action, 'user' => $role, 'nonce' => $nonce, 'kind' => $kind, 'outcome' => $outcome, 'caps' => dp_caps() ) ), "\n";
		dp_end();
	}
	exit( 0 );
}

if ( 'permissions' === $mode ) {
	$statuses = array( 'publish', 'draft', 'pending', 'private', 'future', 'trash', 'dp-rewrite-republish' );
	$helper   = new Permissions_Helper();
	$republisher = new Post_Republisher( new Post_Duplicator(), $helper );
	$method = new ReflectionMethod( $republisher, 'determine_post_status' );
	$method->setAccessible( true );
	foreach ( array( 'administrator', 'editor', 'author', 'none' ) as $role ) {
		foreach ( array( 'post', 'book', 'page' ) as $type ) {
			foreach ( $statuses as $status ) {
				foreach ( array( 'plain', 'rr-copy', 'has-copy' ) as $flag ) {
					foreach ( array( 'default', 'book-enabled' ) as $enabled ) {
						dp_begin();
						dp_defaults();
						if ( 'book-enabled' === $enabled ) {
							update_option( 'duplicate_post_types_enabled', array( 'post', 'book' ) );
						}
						dp_user( $role );
						$id = dp_source( array( 'post_type' => $type, 'post_status' => 'future' === $status ? 'publish' : $status ), 1 );
						global $wpdb;
						$wpdb->update( $wpdb->posts, array( 'post_status' => $status ), array( 'ID' => $id ) );
						clean_post_cache( $id );
						if ( 'rr-copy' === $flag ) {
							update_post_meta( $id, '_dp_is_rewrite_republish_copy', 1 );
						} elseif ( 'has-copy' === $flag ) {
							update_post_meta( $id, '_dp_has_rewrite_republish_copy', 999 );
						}
						$post = get_post( $id );
						$original = get_post( dp_source( array( 'post_status' => 'publish' ), 1 ) );
						$originals = array();
						foreach ( array( 'publish', 'trash', 'draft' ) as $original_status ) {
							$original->post_status = $original_status;
							$originals[]           = $method->invoke( $republisher, $post, $original );
						}
						echo dp_json( array( $role, $type, $status, $flag, $enabled ) ), "\t", dp_json(
							array(
								'links'     => $helper->should_links_be_displayed( $post ),
								'rewrite'   => $helper->should_rewrite_and_republish_be_allowed( $post ),
								'republish' => $helper->is_copy_allowed_to_be_republished( $post ),
								'is_copy'   => $helper->is_rewrite_and_republish_copy( $post ),
								'has_copy'  => $helper->has_rewrite_and_republish_copy( $post ),
								'types'     => $helper->get_enabled_post_types(),
								'next'      => $originals,
							)
						), "\n";
						dp_end();
					}
				}
			}
		}
	}
	exit( 0 );
}

if ( 'republish' === $mode ) {
	$rewrites = array(
		'defaults'      => array(),
		'editor'        => array( 'user' => 'editor' ),
		'author-field'  => array( 'post' => array( 'author' => 'self' ), 'user' => 'editor' ),
		'meta-and-terms' => array(
			'post' => array(
				'meta'  => array( array( 'a', '1' ), array( '_thumbnail_id', '5' ), array( '_wp_page_template', 't.php' ), array( '_edit_lock', 'x' ), array( '_dp_original', '4' ), array( '_dp_creation_date_gmt', 'old' ) ),
				'terms' => array( 'category' => array( 'news' ), 'post_tag' => array( 'a' ), 'post_format' => array( 'post-format-aside' ) ),
			),
		),
		'options-ignored' => array(
			'options' => array( 'duplicate_post_title_prefix' => 'Copy of', 'duplicate_post_copytitle' => '0', 'duplicate_post_copyauthor' => '0', 'duplicate_post_copyslug' => '1', 'duplicate_post_blacklist' => 'a', 'duplicate_post_taxonomies_blacklist' => array( 'category' ), 'duplicate_post_copythumbnail' => '0', 'duplicate_post_copytemplate' => '0', 'duplicate_post_increase_menu_order_by' => '4' ),
			'post'    => array( 'meta' => array( array( 'a', '1' ), array( '_thumbnail_id', '5' ), array( '_wp_page_template', 't.php' ) ), 'terms' => array( 'category' => array( 'news' ) ) ),
		),
		'page-parent'   => array( 'post' => array( 'post_type' => 'page', 'post_parent' => 9, 'menu_order' => 7 ) ),
		'password'      => array( 'post' => array( 'post_password' => 'pw' ) ),
		'wildcard-list' => array( 'options' => array( 'duplicate_post_blacklist' => 'x*' ), 'post' => array( 'meta' => array( array( 'xa', '1' ), array( 'b', '2' ) ) ) ),
	);
	foreach ( $rewrites as $name => $case ) {
		dp_begin();
		dp_defaults();
		$options = $case['options'] ?? array();
		dp_apply_options( $options );
		$self   = dp_user( $case['user'] ?? 'administrator' );
		$spec   = $case['post'] ?? array();
		$terms  = $spec['terms'] ?? array();
		unset( $spec['terms'] );
		$source = dp_source( $spec, $self );
		foreach ( $terms as $taxonomy => $slugs ) {
			foreach ( $slugs as $slug ) {
				if ( ! term_exists( $slug, $taxonomy ) ) {
					wp_insert_term( $slug, $taxonomy, array( 'slug' => $slug ) );
				}
			}
			wp_set_object_terms( $source, $slugs, $taxonomy );
		}
		$duplicator = new Post_Duplicator();
		$new_id     = $duplicator->create_duplicate_for_rewrite_and_republish( get_post( $source ) );
		$other      = $self + 1000;
		$meta       = array();
		foreach ( get_post_custom( $new_id ) as $key => $values ) {
			if ( in_array( $key, array( '_edit_lock', '_edit_last' ), true ) ) {
				continue;
			}
			foreach ( $values as $value ) {
				$meta[] = array( $key, '_dp_creation_date_gmt' === $key ? '{now}' : ( (string) $source === $value ? '{source}' : maybe_unserialize( $value ) ) );
			}
		}
		$copy_terms = array();
		foreach ( get_object_taxonomies( 'post' ) as $taxonomy ) {
			$copy_terms[ $taxonomy ] = wp_list_pluck( wp_get_object_terms( $new_id, $taxonomy ), 'slug' );
		}
		$copy_terms['post_format'] = wp_list_pluck( wp_get_object_terms( $new_id, 'post_format' ), 'slug' );
		$original_meta             = array();
		foreach ( get_post_custom( $source ) as $key => $values ) {
			if ( '_dp_has_rewrite_republish_copy' === $key ) {
				$original_meta[] = array( $key, str_replace( (string) $new_id, '{new}', $values[0] ) );
			}
		}
		$row   = get_post( $new_id );
		$stamp = get_post_meta( $new_id, '_dp_creation_date_gmt', true );
		echo $name, "\t", dp_json(
			array(
				'inputs'        => array( 'options' => $options, 'user' => $case['user'] ?? 'administrator', 'post' => $spec + array( 'terms' => $terms ) ),
				'caps'          => dp_caps(),
				'source'        => array(
					'meta_keys'    => array_values( array_diff( get_post_custom_keys( $source ) ?: array(), array( '_dp_has_rewrite_republish_copy' ) ) ),
					'taxonomies'   => get_object_taxonomies( get_post_type( $source ) ),
					'formats'      => post_type_supports( get_post_type( $source ), 'post-formats' ),
					'hierarchical' => is_post_type_hierarchical( get_post_type( $source ) ),
				),
				'row'           => array(
					'post_title' => $row->post_title, 'post_status' => $row->post_status, 'post_name' => $row->post_name,
					'post_author' => ( (int) $row->post_author === $self ) ? 'self' : ( (int) $row->post_author === $other ? 'other' : $row->post_author ),
					'post_date' => $row->post_date, 'post_password' => $row->post_password, 'post_parent' => $row->post_parent, 'menu_order' => $row->menu_order,
					'post_excerpt' => $row->post_excerpt, 'post_content' => $row->post_content, 'post_type' => $row->post_type,
				),
				'meta'          => $meta,
				'original_meta' => $original_meta,
				'terms'         => array_filter( $copy_terms ),
				'stamp_is_now'  => $stamp === gmdate( 'Y-m-d H:i:s' ) || abs( strtotime( $stamp ) - time() ) < 5,
			)
		), "\n";
		dp_end();
	}
	exit( 0 );
}

fwrite( STDERR, "usage: golden.php version|upgrade|clone|handler|permissions|republish\n" );
exit( 2 );
