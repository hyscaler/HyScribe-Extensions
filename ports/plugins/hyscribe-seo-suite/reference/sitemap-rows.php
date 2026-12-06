<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What WordPress answers the sitemap providers' queries, one TSV line each
// (tabs, newlines and backslashes escaped): the options and home URL the
// first links read, per post type the count the index lists and the date of
// its last modification, its posts as the provider's query orders them,
// and for the category taxonomy its listed terms.

require '/var/www/html/wp-load.php';
global $wpdb;
$line = function ( ...$fields ) {
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
};
$line( 'option', 'show_on_front', get_option( 'show_on_front' ) );
$line( 'option', 'page_on_front', get_option( 'page_on_front' ) );
$line( 'option', 'page_for_posts', get_option( 'page_for_posts' ) );
$line( 'home', user_trailingslashit( get_home_url() ) );
$last = array();
foreach ( $wpdb->get_results(
	"SELECT post_type, MAX( GREATEST( p.post_modified_gmt, p.post_date_gmt ) ) AS date FROM $wpdb->posts as p
	LEFT JOIN $wpdb->postmeta AS pm ON ( p.ID = pm.post_id AND pm.meta_key = 'rank_math_robots')
	WHERE ( ( pm.meta_key = 'rank_math_robots' AND pm.meta_value NOT LIKE '%noindex%' ) OR pm.post_id IS NULL )
	AND p.post_status IN ( 'publish','inherit' ) AND p.post_type IN ('post','page') GROUP BY p.post_type"
) as $o ) {
	$last[ $o->post_type ] = $o->date;
}
foreach ( array( 'post', 'page' ) as $type ) {
	$skip  = 'page' === $type && 'page' === get_option( 'show_on_front' ) ? (int) get_option( 'page_for_posts' ) : '';
	$where = "( ( pm.meta_key = 'rank_math_robots' AND pm.meta_value NOT LIKE '%noindex%' ) OR pm.post_id IS NULL )
		AND p.post_type = '$type' AND p.post_status IN ( 'publish' ) AND p.post_password = '' AND p.ID != '$skip'";
	$count = (int) $wpdb->get_var( "SELECT COUNT( DISTINCT p.ID ) FROM $wpdb->posts as p LEFT JOIN $wpdb->postmeta AS pm ON ( p.ID = pm.post_id AND pm.meta_key = 'rank_math_robots' ) WHERE $where" );
	$line( 'count', $type, $count );
	$line( 'last', $type, $last[ $type ] ?? '' );
	$rows = $wpdb->get_results( "SELECT l.ID, post_modified_gmt, post_date_gmt FROM ( SELECT DISTINCT p.ID FROM $wpdb->posts as p LEFT JOIN $wpdb->postmeta AS pm ON ( p.ID = pm.post_id AND pm.meta_key = 'rank_math_robots' ) WHERE $where ORDER BY p.post_modified DESC LIMIT 200 OFFSET 0 ) o JOIN $wpdb->posts l ON l.ID = o.ID" );
	foreach ( $rows as $r ) {
		$line( 'post', $type, get_permalink( $r->ID ), $r->post_date_gmt, $r->post_modified_gmt, (string) get_post_meta( $r->ID, 'rank_math_canonical_url', true ) );
	}
}
$terms = get_terms( array( 'taxonomy' => 'category', 'orderby' => 'term_order', 'hide_empty' => true ) );
$line( 'termcount', 'category', count( $terms ) );
$newest = '';
foreach ( $terms as $t ) {
	$mod = $wpdb->get_var( $wpdb->prepare( "SELECT MAX(p.post_modified_gmt) FROM $wpdb->posts AS p INNER JOIN $wpdb->term_relationships AS r ON r.object_id = p.ID INNER JOIN $wpdb->term_taxonomy AS x ON x.term_taxonomy_id = r.term_taxonomy_id AND x.taxonomy = %s AND x.term_id = %d WHERE p.post_status IN ('publish','inherit') AND p.post_password = ''", 'category', $t->term_id ) );
	$newest = max( $newest, (string) $mod );
	$line( 'term', 'category', get_term_link( $t ), $mod, (string) get_term_meta( $t->term_id, 'rank_math_canonical_url', true ) );
}
$line( 'termlast', 'category', $newest );
