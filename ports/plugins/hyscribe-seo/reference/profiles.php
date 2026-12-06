<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// `setup` gives the administrator a public profile, adds an author with
// none and two posts with terms; `context` prints what WordPress answers
// for them, as context.php prints the default install's.

require '/var/www/html/wp-load.php';

$profiles = array( 'facebook', 'instagram', 'linkedin', 'myspace', 'pinterest', 'soundcloud', 'tumblr', 'twitter', 'wikipedia', 'youtube' );

if ( 'setup' === $argv[1] ) {
	$meta = array(
		'description'    => 'Writes <em>about</em> WordPress & "Rust".',
		'wpseo_pronouns' => 'she/<b>her</b>',
		'facebook'       => 'https://www.facebook.com/hyscribe',
		'twitter'        => '@hyscribe',
		'instagram'      => 'http://default-install.test',
		'youtube'        => 'https://www.youtube.com/@hyscribe',
		'wikipedia'      => '0',
	);
	foreach ( $meta as $key => $value ) {
		update_user_meta( 1, $key, $value );
	}
	$jane = wp_insert_user(
		array(
			'user_login'   => 'jane',
			'user_pass'    => 'jane-password',
			'user_email'   => 'jane@default-install.test',
			'display_name' => 'Jane <b>Doe</b>',
			'role'         => 'author',
		)
	);
	$world = wp_insert_term( 'World', 'category' )['term_id'];
	wp_insert_term( 'News', 'post_tag' );
	wp_insert_term( 'Rust', 'post_tag' );
	$posts = array(
		array( 1, 'Second post', array( 1, $world ), array(), 'open', '2026-10-28 09:00:00' ),
		array( $jane, 'Notes from Jane', array( $world ), array( 'News', 'Rust' ), 'closed', '2026-10-29 10:30:00' ),
	);
	foreach ( $posts as list( $author, $title, $categories, $tags, $comments, $date ) ) {
		$id = wp_insert_post(
			array(
				'post_author'    => $author,
				'post_title'     => $title,
				'post_content'   => "<!-- wp:paragraph -->\n<p>Some words about $title, written to be read.</p>\n<!-- /wp:paragraph -->\n\n<!-- wp:paragraph -->\n<p>A second paragraph.</p>\n<!-- /wp:paragraph -->",
				'post_status'    => 'publish',
				'post_category'  => $categories,
				'tags_input'     => $tags,
				'comment_status' => $comments,
				'post_date_gmt'  => $date,
				'post_date'      => $date,
			)
		);
		// A later edit, for `article:modified_time` and `dateModified`.
		$wpdb->update( $wpdb->posts, array( 'post_modified_gmt' => '2026-11-02 12:00:00', 'post_modified' => '2026-11-02 12:00:00' ), array( 'ID' => $id ) );
		clean_post_cache( $id );
	}
	exit;
}

$line = function ( $key, $value ) {
	echo $key, "\t", addcslashes( (string) $value, "\\\t\n\r" ), "\n";
};
foreach ( array( 'hello-world', 'second-post', 'notes-from-jane' ) as $slug ) {
	$post = get_page_by_path( $slug, OBJECT, 'post' );
	$line( "post.$slug.id", $post->ID );
	$line( "post.$slug.title", $post->post_title );
	$line( "post.$slug.permalink", get_permalink( $post ) );
	$line( "post.$slug.excerpt", get_the_excerpt( $post ) );
	$line( "post.$slug.content", $post->post_content );
	$line( "post.$slug.date_gmt", $post->post_date_gmt );
	$line( "post.$slug.modified_gmt", $post->post_modified_gmt );
	$line( "post.$slug.comment_status", $post->comment_status );
	$line( "post.$slug.comment_count", $post->comment_count );
	$line( "post.$slug.author", $post->post_author );
	foreach ( array( 'categories' => 'category', 'tags' => 'post_tag' ) as $key => $taxonomy ) {
		$terms = get_the_terms( $post, $taxonomy );
		$line( "post.$slug.$key", implode( ',', is_array( $terms ) ? wp_list_pluck( $terms, 'name' ) : array() ) );
	}
}
foreach ( array( 'admin', 'jane' ) as $login ) {
	$user = get_user_by( 'login', $login );
	$id   = $user->ID;
	$line( "user.$login.id", $id );
	$line( "user.$login.display_name", $user->display_name );
	$line( "user.$login.url", $user->user_url );
	$line( "user.$login.hash", wp_hash( $user->user_login . $id ) );
	$line( "user.$login.avatar96", get_avatar_url( $id, array( 'size' => 96 ) ) );
	$line( "user.$login.avatar500", get_avatar_url( $id, array( 'size' => 500 ) ) );
	$line( "user.$login.posts_url", get_author_posts_url( $id ) );
	$line( "user.$login.posts", count_user_posts( $id, 'post', true ) );
	foreach ( array_merge( array( 'description', 'wpseo_pronouns' ), $profiles ) as $key ) {
		$line( "user.$login.$key", get_the_author_meta( $key, $id ) );
	}
}
