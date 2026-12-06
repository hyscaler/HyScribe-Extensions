<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What the host answers the sitemaps' queries in argv[1]'s state, one TSV
// line each with the state first and the fields escaped as head.php
// escapes them: the base and home URLs, the options, the entries to a
// page, the posts of each post type in the order Yoast's SQL gives them
// with their images, the terms with theirs, the dates of the taxonomies'
// pages and the users with the time Yoast stored for them.

require '/var/www/html/wp-load.php';

global $wpdb;
$state = $argv[1];
$line  = function ( $kind, array $fields ) use ( $state ) {
	array_unshift( $fields, $kind, $state );
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
};
$call  = function ( $object, $name, ...$args ) {
	return ( new ReflectionMethod( $object, $name ) )->invoke( $object, ...$args );
};
$max   = (int) apply_filters( 'wpseo_sitemap_entries_per_page', 1000 );
$seen  = array();
// esc_url()'s answer for a URL, once for each, as the host gives it.
$esc   = function ( $url ) use ( &$seen, $line ) {
	$url = (string) $url;
	if ( '' !== $url && ! isset( $seen[ $url ] ) ) {
		$seen[ $url ] = true;
		$line( 'esc', array( $url, esc_url( $url ) ) );
	}
	return $url;
};
$list  = function ( $images ) use ( $esc ) {
	return implode( "\x1f", array_map( $esc, wp_list_pluck( $images, 'src' ) ) );
};

$line( 'max', array( $max ) );
$line( 'base', array( WPSEO_Sitemaps_Router::get_base_url( '' ) ) );
$line( 'home', array( home_url(), $esc( YoastSEO()->helpers->url->home() ) ) );
foreach ( array( 'show_on_front', 'page_on_front', 'page_for_posts' ) as $option ) {
	$line( 'option', array( $option, get_option( $option ) ) );
}

$posts = new WPSEO_Post_Type_Sitemap_Provider();
$parser = $call( $posts, 'get_image_parser' );
$post_fields = function ( $post ) use ( $parser, $list, $esc ) {
	return array(
		$post->ID,
		$esc( get_permalink( $post ) ),
		$post->post_modified_gmt,
		$post->post_date_gmt,
		WPSEO_Meta::get_value( 'meta-robots-noindex', $post->ID ),
		WPSEO_Meta::get_value( 'canonical', $post->ID ),
		$list( $parser->get_images( $post ) ),
	);
};
$accessible = WPSEO_Post_Type::get_accessible_post_types();
$types      = array_filter( $accessible, array( $posts, 'is_valid_post_type' ) );
$last       = WPSEO_Sitemaps::get_last_modified_gmt( $types, true );
foreach ( $types as $type ) {
	$posts_page = (int) get_option( 'page_for_posts' );
	$statuses   = array_map( 'esc_sql', WPSEO_Sitemaps::get_post_statuses( $type ) );
	$modified   = $wpdb->get_col(
		$wpdb->prepare( "SELECT post_modified_gmt FROM $wpdb->posts WHERE post_type = %s AND post_status IN ('" . implode( "','", $statuses ) . "')", $type )
	);
	$line(
		'type',
		array(
			$type,
			$last[ $type ] ?? '',
			$esc( $call( $posts, 'get_post_type_archive_link', $type ) ),
			get_post_type_archive_link( $type ),
			$posts_page > 0 ? WPSEO_Meta::get_value( 'meta-robots-noindex', $posts_page ) : '',
			implode( "\x1f", $modified ),
			WPSEO_Options::get( 'noindex-ptarchive-' . $type, false ) ? '1' : '0',
		)
	);
	foreach ( $call( $posts, 'get_posts', $type, 100000, 0 ) as $post ) {
		$line( 'post', array_merge( array( $type ), $post_fields( $post ) ) );
	}
}
$front = (int) get_option( 'page_on_front' );
if ( $front > 0 ) {
	$line( 'front', $post_fields( get_post( $front ) ) );
}

$taxonomies = new WPSEO_Taxonomy_Sitemap_Provider();
$terms_for  = fn( $name, $args = array() ) => get_terms( array_merge( array( 'taxonomy' => $name, 'hide_empty' => true ), $args ) );
foreach ( get_taxonomies( array( 'public' => true ), 'objects' ) as $name => $tax ) {
	if ( ! $taxonomies->is_valid_taxonomy( $name ) ) {
		continue;
	}
	$ids = $terms_for( $name, array( 'fields' => 'ids' ) );
	if ( ! $ids ) {
		continue;
	}
	$dates = array();
	foreach ( array_chunk( $ids, $max ) as $chunk ) {
		$query   = new WP_Query(
			array(
				'post_type'      => $tax->object_type,
				'tax_query'      => array( array( 'taxonomy' => $name, 'terms' => $chunk ) ),
				'orderby'        => 'modified',
				'order'          => 'DESC',
				'posts_per_page' => 1,
			)
		);
		$dates[] = $query->have_posts() ? $query->posts[0]->post_modified_gmt : (string) WPSEO_Sitemaps::get_last_modified_gmt( $tax->object_type );
	}
	$line( 'taxonomy', array( $name, count( $ids ), implode( "\x1f", $dates ) ) );
	$statuses = array_map( 'esc_sql', WPSEO_Sitemaps::get_post_statuses() );
	foreach ( $terms_for( $name ) as $term ) {
		$mod = $wpdb->get_var(
			$wpdb->prepare(
				"SELECT MAX(p.post_modified_gmt) FROM $wpdb->posts AS p
				INNER JOIN $wpdb->term_relationships AS r ON r.object_id = p.ID
				INNER JOIN $wpdb->term_taxonomy AS t ON t.term_taxonomy_id = r.term_taxonomy_id AND t.taxonomy = %s AND t.term_id = %d
				WHERE p.post_status IN ('" . implode( "','", $statuses ) . "') AND p.post_password = ''",
				$term->taxonomy,
				$term->term_id
			)
		);
		$line(
			'term',
			array(
				$name,
				$term->term_id,
				$esc( get_term_link( $term, $name ) ),
				$mod,
				WPSEO_Taxonomy_Meta::get_term_meta( $term, $name, 'noindex' ),
				WPSEO_Taxonomy_Meta::get_term_meta( $term, $name, 'canonical' ),
				$list( $call( $posts, 'get_image_parser' )->get_term_images( $term ) ),
			)
		);
	}
}

$authors = new WPSEO_Author_Sitemap_Provider();
foreach ( $call( $authors, 'get_users', array() ) as $user ) {
	$line( 'user', array( $user->ID, $esc( get_author_posts_url( $user->ID ) ), $user->_yoast_wpseo_profile_updated ) );
}
