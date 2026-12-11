<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What WordPress answers for the default install's objects that All in One
// SEO's head reads, one `key<TAB>value` line each, escaped as head.php
// escapes: the values the host must give the port. The state is argv[1].

require '/var/www/html/wp-load.php';

$state = $argv[1];
$line  = function ( $key, $value ) use ( $state ) {
	echo $state, "\t", $key, "\t", addcslashes( (string) $value, "\\\t\n\r" ), "\n";
};

$line( 'site.url', home_url( '/' ) );
$line( 'site.name', get_option( 'blogname' ) );
$line( 'site.description', get_option( 'blogdescription' ) );
$line( 'site.locale', get_locale() );
foreach ( array( 1, 2 ) as $id ) {
	$post = get_post( $id );
	$line( "post.$id.type", $post->post_type );
	$line( "post.$id.title", $post->post_title );
	$line( "post.$id.shown_title", get_the_title( $post ) );
	$line( "post.$id.permalink", get_permalink( $post ) );
	$line( "post.$id.excerpt", $post->post_excerpt );
	$line( "post.$id.content", $post->post_content );
	$line( "post.$id.date", $post->post_date );
	$line( "post.$id.date_gmt", $post->post_date_gmt );
	$line( "post.$id.modified", $post->post_modified );
	$line( "post.$id.modified_gmt", $post->post_modified_gmt );
	$line( "post.$id.comment_count", get_comment_count( $id )['approved'] );
	$line( "post.$id.author", $post->post_author );
	foreach ( array( 'category', 'post_tag', 'post_format' ) as $taxonomy ) {
		$terms = get_the_terms( $post, $taxonomy );
		$line( "post.$id.$taxonomy", implode( ',', is_array( $terms ) ? wp_list_pluck( $terms, 'name' ) : array() ) );
	}
}
$user = get_userdata( 1 );
$line( 'user.1.display_name', $user->display_name );
$line( 'user.1.description', $user->description );
$line( 'user.1.registered', $user->user_registered );
$line( 'user.1.archive', get_author_posts_url( 1 ) );
$line( 'user.1.avatar96', get_avatar_url( 1, array( 'size' => 96 ) ) );
foreach ( array( '1' => get_term( 1 ), 'news' => get_term_by( 'slug', 'news', 'post_tag' ) ) as $key => $term ) {
	$line( "term.$key.name", $term->name );
	$line( "term.$key.taxonomy", $term->taxonomy );
	$line( "term.$key.link", get_term_link( $term ) );
	$line( "term.$key.count", $term->count );
	$line( "term.$key.parent", $term->parent );
	$line( "term.$key.description", $term->description );
}
$line( 'search.hello.link', get_search_link( 'hello' ) );
