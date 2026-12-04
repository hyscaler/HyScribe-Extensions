<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Builds every indexable as `wp yoast index` builds them (posts, terms,
// post type archives, the general objects, then the posts' and terms'
// links) and prints Yoast's rows, a line each, ordered by their objects:
// `indexable` with every column but its id and timestamps, `hierarchy`
// and `link` with each indexable named by its object type and id. Dates
// near now are masked as %now%.

$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/';
require '/var/www/html/wp-load.php';

use Yoast\WP\SEO\Actions\Indexing;

global $wpdb;

$classes = YoastSEO()->classes;
$classes->get( Indexing\Indexing_Prepare_Action::class )->prepare();
foreach ( array(
	Indexing\Indexable_Post_Indexation_Action::class,
	Indexing\Indexable_Term_Indexation_Action::class,
	Indexing\Indexable_Post_Type_Archive_Indexation_Action::class,
	Indexing\Indexable_General_Indexation_Action::class,
	Indexing\Post_Link_Indexing_Action::class,
	Indexing\Term_Link_Indexing_Action::class,
) as $class ) {
	$action = $classes->get( $class );
	while ( count( $action->index() ) > 0 ) {
		continue;
	}
}
$classes->get( Indexing\Indexing_Complete_Action::class )->complete();

$now  = time();
$mask = fn( $text ) => preg_replace_callback(
	'/\b20[0-9]{2}-[01][0-9]-[0-3][0-9] [0-2][0-9]:[0-5][0-9]:[0-5][0-9]/',
	fn( $m ) => abs( strtotime( $m[0] . ' UTC' ) - $now ) < 86400 ? '%now%' : $m[0],
	$text
);
$line = function ( array $fields ) use ( $mask ) {
	$text   = fn( $f ) => null === $f ? '\N' : addcslashes( $mask( (string) $f ), "\\\t\n\r" );
	$fields = array_map( fn( $f ) => is_array( $f ) ? $f[0] . '=' . $text( $f[1] ) : $text( $f ), $fields );
	echo implode( "\t", $fields ), "\n";
};

$t    = $wpdb->prefix . 'yoast_indexable';
$rows = $wpdb->get_results( "SELECT * FROM $t ORDER BY object_type, object_sub_type, object_id", ARRAY_A );
$name = array();
foreach ( $rows as $row ) {
	$name[ $row['id'] ] = $row['object_type'] . ':' . ( $row['object_sub_type'] ?? '' ) . ':' . ( $row['object_id'] ?? '' );
}
$named = fn( $id ) => null === $id ? null : ( $name[ $id ] ?? $id );
foreach ( $rows as $row ) {
	$id = $row['id'];
	unset( $row['id'], $row['created_at'], $row['updated_at'] );
	$fields = array( 'indexable', $name[ $id ] );
	foreach ( $row as $column => $value ) {
		$fields[] = array( $column, $value );
	}
	$line( $fields );
}
$h = $wpdb->prefix . 'yoast_indexable_hierarchy';
foreach ( $wpdb->get_results( "SELECT * FROM $h", ARRAY_A ) as $row ) {
	$lines[] = array( 'hierarchy', $named( $row['indexable_id'] ), $named( $row['ancestor_id'] ), $row['depth'], $row['blog_id'] );
}
$l = $wpdb->prefix . 'yoast_seo_links';
foreach ( $wpdb->get_results( "SELECT * FROM $l ORDER BY id", ARRAY_A ) as $row ) {
	$lines[] = array( 'link', $named( $row['indexable_id'] ), $row['url'], $row['post_id'], $row['target_post_id'], $row['type'], $named( $row['target_indexable_id'] ), $row['height'], $row['width'], $row['size'], $row['language'], $row['region'] );
}
$p = $wpdb->prefix . 'yoast_primary_term';
foreach ( $wpdb->get_results( "SELECT * FROM $p ORDER BY id", ARRAY_A ) as $row ) {
	$lines[] = array( 'primary', $row['post_id'], $row['term_id'], $row['taxonomy'], $row['blog_id'] );
}
// What the builders read: the options and site of the general objects,
// and each term's fields, link, parents (nearest first), Yoast settings
// and the dates of its public posts.
$o = WPSEO_Options::get_all();
foreach ( array( 'title-home-wpseo', 'breadcrumbs-home', 'metadesc-home-wpseo', 'open_graph_frontpage_title', 'open_graph_frontpage_image', 'open_graph_frontpage_image_id', 'open_graph_frontpage_desc', 'title-search-wpseo', 'title-404-wpseo', 'breadcrumbs-404crumb', 'title-archive-wpseo', 'metadesc-archive-wpseo', 'noindex-archive-wpseo' ) as $key ) {
	$lines[] = array( 'option', $key, is_bool( $o[ $key ] ) ? (int) $o[ $key ] : $o[ $key ] );
}
$lines[] = array( 'site', 'home', home_url() );
$lines[] = array( 'site', 'blogdescription', get_option( 'blogdescription' ) );
$lines[] = array( 'site', 'blog_public', get_option( 'blog_public' ) );
$dates = function ( $join, $where ) use ( $wpdb ) {
	return $wpdb->get_row( "SELECT MAX(p.post_modified_gmt) AS m, MIN(p.post_date_gmt) AS d FROM $wpdb->posts AS p $join WHERE p.post_status IN ('publish') AND p.post_password = '' $where", ARRAY_N );
};
$lines[] = array_merge( array( 'site', 'dates' ), $dates( '', "AND p.post_type = 'post'" ) );
$meta = get_option( 'wpseo_taxonomy_meta' );
foreach ( get_terms( array( 'hide_empty' => false, 'taxonomy' => array( 'category', 'post_tag', 'post_format' ), 'orderby' => 'term_id' ) ) as $term ) {
	$parents = array();
	for ( $p = $term->parent; $p; $p = get_term( $p )->parent ) {
		$parents[] = $p;
	}
	$join = $wpdb->prepare( "INNER JOIN $wpdb->term_relationships AS r ON r.object_id = p.ID INNER JOIN $wpdb->term_taxonomy AS t ON t.term_taxonomy_id = r.term_taxonomy_id AND t.taxonomy = %s AND t.term_id = %d", $term->taxonomy, $term->term_id );
	$lines[] = array_merge(
		array( 'term', $term->taxonomy . ':' . $term->term_id, $term->name, get_term_link( $term ), implode( ',', $parents ), isset( $meta[ $term->taxonomy ][ $term->term_id ] ) ? 1 : 0, $term->description ),
		$dates( $join, '' )
	);
}
foreach ( $lines ?? array() as $fields ) {
	$line( $fields );
}
