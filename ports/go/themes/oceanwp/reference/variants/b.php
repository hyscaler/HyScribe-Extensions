<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The content area's states: blog entries, single posts and their headers,
// comments and pagination.

$owp_b_meta = array( 'author', 'date', 'mod-date', 'categories', 'reading-time', 'comments', 'tags' );

return array(
	'b-meta-all'       => array(
		'mods' => array(
			'ocean_blog_entry_meta'           => $owp_b_meta,
			'ocean_blog_single_meta'          => $owp_b_meta,
			'ocean_blog_meta_separator'       => 'stylish',
			'ocean_blog_single_meta_separator' => 'modern',
			'ocean_blog_entries_heading_tag'  => 'h3',
			'ocean_single_post_heading_tag'   => 'h1',
		),
	),
	'b-excerpt-5'      => array( 'mods' => array( 'ocean_blog_entry_excerpt_length' => 5, 'ocean_blog_entry_elements_positioning' => 'title,content,meta,read_more' ) ),
	'b-full-content'   => array( 'mods' => array( 'ocean_blog_entry_excerpt_length' => 500 ) ),
	'b-thumb-right'    => array( 'mods' => array( 'ocean_blog_style' => 'thumbnail-entry', 'ocean_blog_thumbnail_image_position' => 'right', 'ocean_blog_thumbnail_vertical_position' => 'top' ) ),
	'b-next-prev'      => array( 'mods' => array( 'ocean_blog_pagination_style' => 'next_prev' ), 'options' => array( 'posts_per_page' => 3 ) ),
	'b-single-h3'      => array( 'mods' => array( 'oceanwp_single_post_header_style' => 'sph_style_3', 'oceanwp_single_post_header_meta_style' => 'spm_style_3', 'oceanwp_blog_single_header_meta' => '["author","date","mod-date","categories","tags","reading-time","comments"]' ) ),
	'b-single-h4'      => array( 'mods' => array( 'oceanwp_single_post_header_style' => 'sph_style_4', 'oceanwp_single_post_header_meta_separator' => 'classic' ) ),
	'b-single-h6'      => array( 'mods' => array( 'oceanwp_single_post_header_style' => 'sph_style_6', 'ocean_blog_single_elements_positioning' => 'title,meta,content,author_box,single_comments' ) ),
	'b-single-h7'      => array( 'mods' => array( 'oceanwp_single_post_header_style' => 'sph_style_7', 'ocean_single_post_next_prev_taxonomy' => 'pub-date' ) ),
	'b-comments-before' => array( 'mods' => array( 'ocean_comment_form_position' => 'before', 'ocean_display_comment_form_label' => true ) ),
);
