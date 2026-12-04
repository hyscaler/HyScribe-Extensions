<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What the host reads for the sitemaps in argv[1]'s state (argv[2], when
// given, is the entries to a page the plugin's filter set), one TSV line
// each with the state first and the fields escaped with addcslashes: the
// site (`site`), sm_options as stored (`opt`), the posts of each active type
// as the builder's SQL gives them page by page (`count`, `post`), the
// archives (`arch`, `archcpt`), the authors (`author`) and the terms with the
// newest post date of each (`terms`, `term`). The SQL is the plugin's own.

require '/var/www/html/wp-load.php';

global $wpdb;
$state = $argv[1];
$max   = isset( $argv[2] ) ? (int) $argv[2] : 1000;
$line  = function ( $kind, array $fields ) use ( $state ) {
	array_unshift( $fields, $kind, $state );
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
};

$opts     = get_option( 'sm_options' );
$o        = is_array( $opts ) ? $opts : array();
$get      = fn( $key, $default ) => array_key_exists( $key, $o ) ? $o[ $key ] : $default;
$home_pid = 0;
if ( 'page' === get_option( 'show_on_front' ) && get_option( 'page_on_front' ) ) {
	$p        = get_post( get_option( 'page_on_front' ) );
	$home_pid = $p ? $p->ID : 0;
}
$front = $home_pid ? get_post( $home_pid ) : null;
$line(
	'site',
	array(
		get_bloginfo( 'url' ),
		$GLOBALS['wp_rewrite']->using_mod_rewrite_permalinks() ? 1 : 0,
		get_option( 'date_format' ),
		get_option( 'time_format' ),
		$home_pid,
		$front ? $front->post_modified_gmt : '',
		$front ? $front->post_date_gmt : '',
		$max,
		get_lastpostmodified( 'gmt' ),
		get_option( 'permalink_structure' ),
	)
);
$line( 'opt', array( false === $opts ? '-' : wp_json_encode( $opts ) ) );

$types = array();
if ( $get( 'sm_in_posts', true ) ) {
	$types[] = 'post';
}
if ( $get( 'sm_in_pages', true ) ) {
	$types[] = 'page';
}
foreach ( (array) $get( 'sm_in_customtypes', array() ) as $t ) {
	if ( in_array( $t, get_post_types(), true ) ) {
		$types[] = $t;
	}
}
$excl_ids  = array_filter( array_map( 'intval', (array) $get( 'sm_b_exclude', array() ) ), fn( $i ) => $i > 0 );
$excl_cats = array_filter( array_map( 'intval', (array) $get( 'sm_b_exclude_cats', array() ) ), fn( $i ) => $i > 0 );
$ex_sql    = $excl_ids ? 'AND p.ID NOT IN (' . implode( ',', $excl_ids ) . ')' : '';
$cat_sql   = $excl_cats ? "AND ( p.ID NOT IN ( SELECT object_id FROM {$wpdb->term_relationships} WHERE term_taxonomy_id IN (" . implode( ',', $excl_cats ) . ')))' : '';
$comments  = $wpdb->get_var( "SELECT COUNT(*) FROM {$wpdb->comments} WHERE `comment_approved`='1'" );
foreach ( $types as $type ) {
	$agg = $wpdb->get_row(
		$wpdb->prepare(
			"SELECT COUNT(p.ID) AS numposts, MAX(p.post_modified_gmt) AS last_mod FROM {$wpdb->posts} p WHERE p.post_password = '' AND p.post_type = '%s' AND p.post_status = 'publish' $ex_sql $cat_sql",
			$type
		)
	);
	$line( 'count', array( $type, $agg->numposts, (string) $agg->last_mod, $comments ) );
	for ( $page = 1; $page <= max( 1, (int) ceil( $agg->numposts / $max ) ); $page++ ) {
		$rows = $wpdb->get_results(
			$wpdb->prepare(
				"SELECT p.ID, p.post_modified_gmt, p.post_date_gmt, p.comment_count FROM {$wpdb->posts} p WHERE p.post_password = '' AND p.post_type = '%s' AND p.post_status = 'publish' $ex_sql $cat_sql ORDER BY p.post_date_gmt ASC LIMIT %d, %d",
				$type,
				( $page - 1 ) * $max,
				$max
			)
		);
		foreach ( $rows as $r ) {
			$line( 'post', array( $type, $page, $r->ID, get_permalink( $r->ID ), $r->post_modified_gmt, $r->post_date_gmt, $r->comment_count ) );
		}
	}
}

$now = current_time( 'mysql', true );
foreach ( $wpdb->get_results(
	$wpdb->prepare(
		"SELECT DISTINCT YEAR(post_date_gmt) AS `year`, MONTH(post_date_gmt) AS `month`, MAX(post_date_gmt) AS last_mod, count(ID) AS posts FROM $wpdb->posts WHERE post_date_gmt < '%s' AND post_status = 'publish' AND post_type = 'post' GROUP BY YEAR(post_date_gmt), MONTH(post_date_gmt) ORDER BY post_date_gmt DESC",
		$now
	)
) as $a ) {
	$line( 'arch', array( $a->year, $a->month, $a->last_mod, get_month_link( $a->year, $a->month ) ) );
}
foreach ( array_diff( get_post_types( array( 'public' => 1 ) ), array( 'page', 'attachment', 'product', 'post' ) ) as $type ) {
	$latest = new WP_Query( array( 'post_type' => $type, 'post_status' => 'publish', 'posts_per_page' => 1, 'orderby' => 'modified', 'order' => 'DESC' ) );
	if ( $latest->have_posts() ) {
		$line( 'archcpt', array( $type, get_post_type_archive_link( $type ), $latest->posts[0]->post_modified_gmt ) );
	}
}

$authors = $wpdb->get_results(
	"SELECT DISTINCT u.ID, u.user_nicename, MAX(p.post_modified_gmt) AS last_post FROM {$wpdb->users} u, {$wpdb->posts} p WHERE p.post_author = u.ID AND p.post_status = 'publish' AND p.post_type IN(" . implode( ', ', array_map( fn( $t ) => "'$t'", $types ?: array( 'post' ) ) ) . ") AND p.post_password = '' GROUP BY u.ID, u.user_nicename"
);
foreach ( $authors as $a ) {
	$line( 'author', array( $a->ID, $a->user_nicename, $a->last_post, get_author_posts_url( $a->ID, $a->user_nicename ) ) );
}

$taxes = (array) $get( 'sm_in_tax', array() );
if ( $get( 'sm_in_tags', false ) ) {
	$taxes[] = 'post_tag';
}
if ( $get( 'sm_in_cats', false ) ) {
	$taxes[] = 'category';
}
foreach ( $taxes as $tax ) {
	$terms = $wpdb->get_results(
		$wpdb->prepare(
			"SELECT DISTINCT * FROM {$wpdb->terms} AS t INNER JOIN {$wpdb->term_taxonomy} AS tt WHERE tt.taxonomy = %s AND tt.term_id = t.term_id AND ( %d = 0 OR tt.count != 0 ) AND ( %d = 0 OR tt.parent != 0 ) AND %s NOT LIKE CONCAT( %s, tt.term_id, %s ) ORDER BY t.name ASC LIMIT %d OFFSET %d",
			$tax,
			1,
			0,
			',' . implode( ',', $excl_cats ) . ',',
			'%,',
			',%',
			PHP_INT_MAX,
			0
		)
	);
	$line( 'terms', array( $tax, count( $terms ) ) );
	foreach ( $terms as $t ) {
		$newest = $wpdb->get_var(
			$wpdb->prepare(
				"SELECT MAX(p.post_date_gmt) FROM {$wpdb->posts} p INNER JOIN {$wpdb->term_relationships} tr ON p.ID = tr.object_id INNER JOIN {$wpdb->term_taxonomy} tt ON tr.term_taxonomy_id = tt.term_taxonomy_id WHERE tt.term_id = %d AND p.post_status = 'publish' AND p.post_date_gmt > '0000-00-00 00:00:00'",
				$t->term_id
			)
		);
		$link = get_term_link( (int) $t->term_id, $tax );
		$line( 'term', array( $tax, $t->term_id, is_wp_error( $link ) ? '' : $link, (string) $newest ) );
	}
}
