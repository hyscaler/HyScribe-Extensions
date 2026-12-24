<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records Taxonomy Switcher 1.1.1's answers, run with the PHP CLI in a
// WordPress root that has the plugin in wp-content/plugins. WordPress loads
// with no plugin and no theme active, so nothing else hooks in. Each case
// runs in one database transaction, rolled back: a fixture of terms and menu
// items is inserted with plain statements (no hooks fire), the plugin's
// Taxonomy_Switcher switches as its admin screen does, and the fixture's
// rows are read back. Real IDs are written as fixed ones (terms from 101,
// posts from 201) so any WordPress records the same file. Prints JSON lines:
// the fixture, then one row per case.

// No plugin and no theme for this run only, through WordPress's
// preinitialized hooks.
$golden_none = array(
	array(
		'function'      => function () {
			return array();
		},
		'accepted_args' => 1,
	),
);
$golden_theme = array(
	array(
		'function'      => function () {
			return 'golden-no-theme';
		},
		'accepted_args' => 1,
	),
);
$GLOBALS['wp_filter'] = array(
	'pre_option_active_plugins' => array( 10 => $golden_none ),
	'pre_option_template'       => array( 10 => $golden_theme ),
	'pre_option_stylesheet'     => array( 10 => $golden_theme ),
);

define( 'WP_USE_THEMES', false );
require getcwd() . '/wp-load.php';
require_once WP_PLUGIN_DIR . '/taxonomy-switcher/Taxonomy_Switcher.php';

$golden_header = get_file_data( WP_PLUGIN_DIR . '/taxonomy-switcher/taxonomy-switcher.php', array( 'Version' => 'Version' ) );
if ( '1.1.1' !== $golden_header['Version'] ) {
	fwrite( STDERR, 'Taxonomy Switcher ' . $golden_header['Version'] . " is not 1.1.1\n" );
	exit( 1 );
}

register_taxonomy( 'genre', 'post', array( 'hierarchical' => true, 'public' => true ) );
register_taxonomy( 'label', 'post', array( 'public' => true ) );

global $wpdb;

// name => taxonomy, parent name. "orphan" is in the database only, as a
// taxonomy no code registers.
$terms = array(
	'A'  => array( 'genre', '' ),
	'B'  => array( 'genre', 'A' ),
	'C'  => array( 'genre', 'B' ),
	'D'  => array( 'genre', '' ),
	'E'  => array( 'genre', 'D' ),
	'L1' => array( 'label', '' ),
	'L2' => array( 'label', '' ),
	'O1' => array( 'orphan', '' ),
	'O2' => array( 'orphan', 'O1' ),
	'K1' => array( 'category', '' ),
);
// name => _menu_item_type, _menu_item_object, the term it links to.
$menu = array(
	'M1' => array( 'taxonomy', 'genre', 'B' ),
	'M2' => array( 'post_type', 'page', 'B' ),
	'M3' => array( 'taxonomy', 'category', 'B' ),
	'M4' => array( 'taxonomy', 'genre', 'D' ),
	'M5' => array( 'taxonomy', 'orphan', 'O1' ),
);

/** Inserts the fixture; answers name => real ID for terms and menu items. */
function golden_fixture( array $terms, array $menu ) {
	global $wpdb;
	$ids = array();
	foreach ( $terms as $name => list( $taxonomy, $parent ) ) {
		$wpdb->insert( $wpdb->terms, array( 'name' => "Golden $name", 'slug' => 'golden-' . strtolower( $name ), 'term_group' => 0 ) );
		$ids[ $name ] = (int) $wpdb->insert_id;
		$wpdb->insert(
			$wpdb->term_taxonomy,
			array(
				'term_id'     => $ids[ $name ],
				'taxonomy'    => $taxonomy,
				'description' => '',
				'parent'      => $parent ? $ids[ $parent ] : 0,
				'count'       => 0,
			)
		);
	}
	foreach ( $menu as $name => list( $type, $object, $term ) ) {
		$wpdb->insert(
			$wpdb->posts,
			array(
				'post_title'            => "Golden $name",
				'post_type'             => 'nav_menu_item',
				'post_status'           => 'publish',
				'post_content'          => '',
				'post_excerpt'          => '',
				'to_ping'               => '',
				'pinged'                => '',
				'post_content_filtered' => '',
			)
		);
		$ids[ $name ] = (int) $wpdb->insert_id;
		foreach ( array( '_menu_item_type' => $type, '_menu_item_object' => $object, '_menu_item_object_id' => (string) $ids[ $term ] ) as $key => $value ) {
			$wpdb->insert( $wpdb->postmeta, array( 'post_id' => $ids[ $name ], 'meta_key' => $key, 'meta_value' => $value ) );
		}
	}
	return $ids;
}

/** Real ID => fixed ID, in the order of the fixture. */
function golden_fixed( array $ids, array $terms ) {
	$fixed = array();
	$term  = 101;
	$post  = 201;
	foreach ( $ids as $name => $id ) {
		$fixed[ $id ] = isset( $terms[ $name ] ) ? $term++ : $post++;
	}
	return $fixed;
}

/** text with each `{name}` the fixture's real ID. */
function golden_real( $text, array $ids ) {
	return preg_replace_callback(
		'/\{(\w+)\}/',
		function ( $m ) use ( $ids ) {
			return (string) $ids[ $m[1] ];
		},
		$text
	);
}

/** text with each real ID of the fixture written as its fixed one. */
function golden_text( $text, array $fixed ) {
	return preg_replace_callback(
		'/\d+/',
		function ( $m ) use ( $fixed ) {
			return isset( $fixed[ (int) $m[0] ] ) ? (string) $fixed[ (int) $m[0] ] : $m[0];
		},
		$text
	);
}

/** The fixture's rows as they stand, by fixed ID. */
function golden_state( array $ids, array $fixed, array $terms, array $menu ) {
	global $wpdb;
	$state = array( 'terms' => array(), 'menu' => array() );
	foreach ( array_keys( $terms ) as $name ) {
		$row = $wpdb->get_row( $wpdb->prepare( "SELECT taxonomy, parent FROM $wpdb->term_taxonomy WHERE term_id = %d", $ids[ $name ] ) );
		$state['terms'][] = array(
			'id'       => $fixed[ $ids[ $name ] ],
			'taxonomy' => $row->taxonomy,
			'parent'   => (int) $row->parent ? $fixed[ (int) $row->parent ] : 0,
		);
	}
	foreach ( array_keys( $menu ) as $name ) {
		$state['menu'][] = array(
			'post'   => $fixed[ $ids[ $name ] ],
			'object' => $wpdb->get_var( $wpdb->prepare( "SELECT meta_value FROM $wpdb->postmeta WHERE post_id = %d AND meta_key = '_menu_item_object'", $ids[ $name ] ) ),
		);
	}
	return $state;
}

// name => from, to, parent, terms: as the form sends them, `{X}` the ID of
// the fixture's X.
$cases = array(
	'all'               => array( 'genre', 'label', '', '' ),
	'to-category'       => array( 'genre', 'category', '', '' ),
	'listed'            => array( 'genre', 'label', '', '{B},{D}' ),
	'listed-spaced'     => array( 'genre', 'label', '', " {B}, {C}\t{B},," ),
	'listed-root-child' => array( 'genre', 'label', '', '{A},{B}' ),
	'listed-word'       => array( 'genre', 'label', '', 'abc' ),
	'listed-zero'       => array( 'genre', 'label', '', '0,{B}' ),
	'listed-negative'   => array( 'genre', 'label', '', '-{B}' ),
	'listed-suffix'     => array( 'genre', 'label', '', '{B}abc' ),
	'listed-elsewhere'  => array( 'genre', 'label', '', '{L1}' ),
	'listed-category'   => array( 'category', 'genre', '', '{K1}' ),
	'parent'            => array( 'genre', 'label', '{A}', '' ),
	'parent-and-listed' => array( 'genre', 'label', '{A}', '{C},{D}' ),
	'parent-leaf'       => array( 'genre', 'label', '{E}', '' ),
	'parent-zero'       => array( 'genre', 'label', '0', '' ),
	'parent-elsewhere'  => array( 'genre', 'label', '{L1}', '' ),
	'parent-missing'    => array( 'genre', 'label', '999999999', '' ),
	'parent-slug'       => array( 'genre', 'label', 'golden-a', '' ),
	'parent-flat'       => array( 'label', 'genre', '{L1}', '' ),
	'flat-all'          => array( 'label', 'genre', '', '' ),
	'from-orphan'       => array( 'orphan', 'genre', '', '' ),
	'to-orphan'         => array( 'genre', 'orphan', '', '{D}' ),
	'to-unknown'        => array( 'genre', 'newtax', '', '{D}' ),
	'same'              => array( 'genre', 'genre', '', '{D}' ),
	'from-capital'      => array( 'Genre', 'label', '', '' ),
	'from-unknown'      => array( 'nosuch', 'label', '', '' ),
);

$_GET['page'] = 'taxonomy-switcher';
$printed      = false;
foreach ( $cases as $case => list( $from, $to, $parent, $list ) ) {
	$wpdb->query( 'START TRANSACTION' );
	wp_cache_flush();
	$ids   = golden_fixture( $terms, $menu );
	$fixed = golden_fixed( $ids, $terms );
	if ( ! $printed ) {
		$fixture = array( 'kind' => 'fixture', 'terms' => array(), 'menu' => array() );
		foreach ( $terms as $name => list( $taxonomy, $p ) ) {
			$fixture['terms'][] = array(
				'id'       => $fixed[ $ids[ $name ] ],
				'slug'     => 'golden-' . strtolower( $name ),
				'taxonomy' => $taxonomy,
				'parent'   => $p ? $fixed[ $ids[ $p ] ] : 0,
			);
		}
		foreach ( $menu as $name => list( $type, $object, $term ) ) {
			$fixture['menu'][] = array(
				'post'      => $fixed[ $ids[ $name ] ],
				'type'      => $type,
				'object'    => $object,
				'object_id' => (string) $fixed[ $ids[ $term ] ],
			);
		}
		echo wp_json_encode( $fixture, JSON_UNESCAPED_SLASHES ), "\n";
		$printed = true;
	}
	$args = array(
		'from_tax' => $from,
		'to_tax'   => $to,
		'parent'   => golden_real( $parent, $ids ),
		'terms'    => golden_real( $list, $ids ),
	);
	$switcher = new Taxonomy_Switcher( $args );
	$notices  = $switcher->admin_convert();
	echo wp_json_encode(
		array(
			'kind'    => 'case',
			'case'    => $case,
			'args'    => array_map(
				function ( $v ) use ( $fixed ) {
					return golden_text( $v, $fixed );
				},
				$args
			),
			'notices' => array_map(
				function ( $v ) use ( $fixed ) {
					return golden_text( $v, $fixed );
				},
				(array) $notices
			),
			'after'   => golden_state( $ids, $fixed, $terms, $menu ),
		),
		JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE
	), "\n";
	$wpdb->query( 'ROLLBACK' );
}

// Rolled back: no fixture term is left.
$left = (int) $wpdb->get_var( "SELECT COUNT(*) FROM $wpdb->terms WHERE slug LIKE 'golden-%'" );
$left += (int) $wpdb->get_var( "SELECT COUNT(*) FROM $wpdb->posts WHERE post_type = 'nav_menu_item' AND post_title LIKE 'Golden %'" );
if ( $left ) {
	fwrite( STDERR, "$left fixture rows were not rolled back\n" );
	exit( 1 );
}

// wp_parse_id_list(), which reads the form's term IDs.
foreach ( array( '1,2,3', ' 4 , 5 ', "6\t7\n8", '9,,9', '0', 'abc', '-3', '12abc', '+7', '1.9', '0x1A', '1e3', "\u{a0}5", '', '3,0,3' ) as $input ) {
	echo wp_json_encode( array( 'kind' => 'ids', 'in' => $input, 'out' => array_values( wp_parse_id_list( $input ) ) ), JSON_UNESCAPED_UNICODE ), "\n";
}
