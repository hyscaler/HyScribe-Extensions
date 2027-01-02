<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The option states golden.php runs in, by name: each option as get_option()
// answers it, through the pre_option filters of oracle.php.

return array(
	'empty'      => array(),
	'boxes'      => array(
		'jamify_hfs_insert_header'      => "<script>var h = 1;</script>\n<meta name=\"hfs\" content=\"1\">",
		'jamify_hfs_insert_body'        => '<noscript><img src="/p.gif" alt=""></noscript>',
		'jamify_hfs_insert_footer'      => "<script>\nf();\n</script>",
		'jamify_hfs_clean_on_uninstall' => 'yes',
	),
	'priorities' => array(
		'jamify_hfs_insert_header'          => '<!-- h -->',
		'jamify_hfs_insert_body'            => '<!-- b -->',
		'jamify_hfs_insert_footer'          => '<!-- f -->',
		'jamify_hfs_insert_header_priority' => '1',
		'jamify_hfs_insert_body_priority'   => '-5',
		'jamify_hfs_insert_footer_priority' => '999',
	),
	'odd'        => array(
		'jamify_hfs_insert_header'          => '0',
		'jamify_hfs_insert_body'            => ' ',
		'jamify_hfs_insert_footer'          => '',
		'jamify_hfs_insert_header_priority' => 'abc',
		'jamify_hfs_insert_body_priority'   => '05',
		'jamify_hfs_insert_footer_priority' => '',
		'jamify_hfs_clean_on_uninstall'     => 'no',
	),
	'escape'     => array(
		'jamify_hfs_insert_header'          => '</textarea><script>alert(1)</script>',
		'jamify_hfs_insert_body'            => 'a & b < c > d',
		'jamify_hfs_insert_footer'          => '<b>"q" \'x\'</b>',
		'jamify_hfs_insert_header_priority' => '5"><x',
		'jamify_hfs_insert_body_priority'   => '7 ',
		'jamify_hfs_insert_footer_priority' => '12abc',
		'jamify_hfs_allow_author'           => 'yes',
		'jamify_hfs_allow_contributor'      => 'yes',
		'jamify_hfs_clean_on_uninstall'     => 'yes',
	),
	'array'      => array(
		'jamify_hfs_insert_header' => array( 'a' ),
		'jamify_hfs_insert_body'   => array(),
		'jamify_hfs_insert_footer' => '<!-- f -->',
	),
	'smiley'     => array(
		'jamify_hfs_insert_body'   => 'Hi :)',
		'jamify_hfs_insert_footer' => "Thanks :) <script>x(':)');</script>",
	),
);
