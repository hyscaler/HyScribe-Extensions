<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Must-use plugin of the recording: at the start of wp_head, what WordPress
// answers for the page being rendered, one `uri<TAB>key<TAB>value` line each
// (tabs, newlines and backslashes escaped) appended to /tmp/hyscribe-facts.

add_action(
	'wp_head',
	function () {
		$f   = array();
		$esc = fn( $v ) => addcslashes( (string) $v, "\\\t\n\r" );
		$f['site.url']         = home_url( '/' );
		$f['site.home']        = home_url();
		$f['site.canonical']   = user_trailingslashit( home_url() );
		$f['site.name']        = get_bloginfo( 'name' );
		$f['site.description'] = get_bloginfo( 'description' );
		$f['site.language']    = get_bloginfo( 'language' );
		$f['site.locale']      = get_locale();
		$f['site.public']      = get_option( 'blog_public' );
		$f['site.search']      = home_url( '/?s={search_term_string}' );
		$f['paged']            = (int) get_query_var( 'paged' );
		$f['page']             = (int) get_query_var( 'page' );
		$f['replytocom']       = isset( $_GET['replytocom'] ) ? 1 : 0;
		$f['count']            = (int) $GLOBALS['wp_query']->found_posts;
		if ( is_404() ) {
			$f['type'] = '404';
		} elseif ( is_search() ) {
			$f['type']        = 'search';
			$f['search.query'] = get_search_query();
			$f['search.link']  = get_search_link();
		} elseif ( is_front_page() && is_home() ) {
			$f['type'] = 'home';
		} elseif ( is_singular() ) {
			$p                 = get_queried_object();
			$f['type']         = 'singular';
			$f['front']        = is_front_page() ? 1 : 0;
			$f['post.id']      = $p->ID;
			$f['post.type']    = $p->post_type;
			$f['post.status']  = $p->post_status;
			$f['post.title']   = $p->post_title;
			$f['post.link']    = get_permalink( $p );
			$f['post.excerpt'] = $p->post_excerpt;
			$f['post.content'] = $p->post_content;
			$f['post.date']    = mysql2date( DATE_W3C, $p->post_date, false );
			$f['post.modified'] = mysql2date( DATE_W3C, $p->post_modified, false );
			$f['post.password'] = $p->post_password;
			$f['post.protected'] = post_password_required( $p ) ? 1 : 0;
			$f['post.thumbnail'] = (int) get_post_thumbnail_id( $p );
			$f['post.comments'] = $p->comment_status;
			$u = $p->post_author;
			$f['author.id']     = $u;
			$f['author.name']   = get_the_author_meta( 'display_name', $u );
			$f['author.url']    = get_author_posts_url( $u );
			$f['author.site']   = get_the_author_meta( 'user_url', $u );
			$f['author.avatar'] = get_avatar_url( $u );
			$f['author.facebook'] = (string) get_user_meta( $u, 'facebook', true );
			$f['author.twitter']  = (string) get_user_meta( $u, 'twitter', true );
			$f['author.extra']    = (string) get_user_meta( $u, 'additional_profile_urls', true );
			$f['cats']          = implode( "\x1f", wp_list_pluck( (array) get_the_category( $p->ID ), 'name' ) );
			$tags               = get_the_tags( $p->ID );
			$f['tags']          = implode( "\x1f", $tags ? wp_list_pluck( $tags, 'name' ) : array() );
			foreach ( array( 'title', 'description', 'canonical_url', 'facebook_title', 'facebook_description', 'twitter_use_facebook', 'twitter_title', 'twitter_description', 'focus_keyword', 'advanced_robots' ) as $k ) {
				$f[ 'meta.' . $k ] = (string) get_post_meta( $p->ID, 'rank_math_' . $k, true );
			}
			$f['meta.robots'] = wp_json_encode( get_post_meta( $p->ID, 'rank_math_robots', true ) );
		} elseif ( is_category() || is_tag() || is_tax() ) {
			$t                 = get_queried_object();
			$f['type']         = 'term';
			$f['term.id']      = $t->term_id;
			$f['term.name']    = $t->name;
			$f['term.taxonomy'] = $t->taxonomy;
			$f['term.description'] = $t->description;
			$f['term.link']    = get_term_link( $t );
			$f['term.count']   = $t->count;
			$f['term.children'] = count( get_terms( array( 'taxonomy' => $t->taxonomy, 'parent' => $t->term_id, 'number' => 1, 'fields' => 'ids' ) ) );
			foreach ( array( 'title', 'description', 'canonical_url', 'robots', 'facebook_title', 'facebook_description' ) as $k ) {
				$f[ 'meta.' . $k ] = wp_json_encode( get_term_meta( $t->term_id, 'rank_math_' . $k, true ) );
			}
		} elseif ( is_author() ) {
			$f['type'] = 'author';
		} else {
			$f['type'] = 'other';
		}
		$uri = $_SERVER['REQUEST_URI'];
		$out = '';
		foreach ( $f as $k => $v ) {
			$out .= $esc( $uri ) . "\t" . $k . "\t" . $esc( $v ) . "\n";
		}
		file_put_contents( '/tmp/hyscribe-facts', $out, FILE_APPEND );
	},
	0
);
