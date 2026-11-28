<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for the recording: cron off, and the content Elementor
// puts in place of a page's post content (the `elementor/frontend/the_content`
// filter's last answer, which its `the_content` filter returns) written to
// /tmp/hyscribe-elementor/content/<id>.html.

define( 'DISABLE_WP_CRON', true );
add_filter(
	'elementor/frontend/the_content',
	function ( $content ) {
		file_put_contents( '/tmp/hyscribe-elementor/content/' . get_the_ID() . '.html', $content );
		return $content;
	},
	PHP_INT_MAX
);
