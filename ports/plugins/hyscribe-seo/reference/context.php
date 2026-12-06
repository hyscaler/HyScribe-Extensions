<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What WordPress answers for the default install's objects that Yoast's
// head reads, one `key<TAB>value` line each, escaped as head.php escapes:
// the values the host must give the port, recorded in the run that
// records the heads (wp_hash() follows the container's salts).

require '/var/www/html/wp-load.php';

$line = function ( $key, $value ) {
	echo $key, "\t", addcslashes( (string) $value, "\\\t\n\r" ), "\n";
};

$line( 'site.url', home_url( '/' ) );
$line( 'site.name', get_bloginfo( 'name' ) );
$line( 'site.description', get_bloginfo( 'description' ) );
$line( 'site.locale', get_locale() );
$line( 'site.language', get_bloginfo( 'language' ) );
foreach ( array( 1, 2 ) as $id ) {
	$post = get_post( $id );
	$line( "post.$id.type", $post->post_type );
	$line( "post.$id.title", $post->post_title );
	$line( "post.$id.permalink", get_permalink( $post ) );
	$line( "post.$id.excerpt", get_the_excerpt( $post ) );
	$line( "post.$id.content", $post->post_content );
	$line( "post.$id.date_gmt", $post->post_date_gmt );
	$line( "post.$id.modified_gmt", $post->post_modified_gmt );
	$line( "post.$id.comment_status", $post->comment_status );
	$line( "post.$id.comment_count", $post->comment_count );
	$line( "post.$id.author", $post->post_author );
	foreach ( array( 'categories' => 'category', 'tags' => 'post_tag' ) as $key => $taxonomy ) {
		$terms = get_the_terms( $post, $taxonomy );
		$line( "post.$id.$key", implode( ',', is_array( $terms ) ? wp_list_pluck( $terms, 'name' ) : array() ) );
	}
}
$user = get_userdata( 1 );
$line( 'user.1.display_name', $user->display_name );
$line( 'user.1.url', $user->user_url );
$line( 'user.1.hash', wp_hash( $user->user_login . $user->ID ) );
$line( 'user.1.avatar96', get_avatar_url( 1, array( 'size' => 96 ) ) );
$line( 'user.1.avatar500', get_avatar_url( 1, array( 'size' => 500 ) ) );
$line( 'user.1.posts_url', get_author_posts_url( 1 ) );
$line( 'user.1.posts', count_user_posts( 1, 'post', true ) );
foreach ( array( '1' => get_term( 1 ), 'news' => get_term_by( 'slug', 'news', 'post_tag' ) ) as $key => $term ) {
	$line( "term.$key.id", $term->term_id );
	$line( "term.$key.name", $term->name );
	$line( "term.$key.taxonomy", $term->taxonomy );
	$line( "term.$key.link", get_term_link( $term ) );
}
foreach ( array( 'hello', 'nothing' ) as $phrase ) {
	$line( "search.$phrase.link", get_search_link( $phrase ) );
}
