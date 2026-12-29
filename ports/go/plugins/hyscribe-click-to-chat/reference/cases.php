<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The cases case.php runs: a page of the default install (url), the
// visitor's browser (agent), the plugin's stored options and what to run:
// the stylesheets and scripts (scripts), the floating button (chat), the
// group and share buttons and shortcodes. An activate case runs the
// plugin's activation over the options given and records what it stores.

$mobile = 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 Mobile/15E148';
$chat   = [
	'number'          => '916123456789',
	'pre_filled'      => 'Hello {site}, about {title}: {url}',
	'call_to_action'  => 'WhatsApp us',
	'style_desktop'   => '2',
	'style_mobile'    => '3',
	'side_1'          => 'bottom',
	'side_1_value'    => '15px',
	'side_2'          => 'right',
	'side_2_value'    => '15px',
	'same_settings'   => '1',
	'display_desktop' => 'show',
	'display_mobile'  => 'show',
	'display'         => [ 'global_display' => 'show' ],
];
$os     = [ 'an_type' => 'no-animation', 'an_delay' => '0', 'an_itr' => '1', 'show_effect' => 'no-show-effects', 'amp' => '1',
	'g_an' => 'ga4', 'g_an_event_name' => 'click to chat', 'gtm' => '1', 'gtm_event_name' => 'Click to Chat', 'fb_pixel' => '1',
	'pixel_event_type' => 'trackCustom', 'pixel_custom_event_name' => 'Click to Chat by HoliThemes',
	'g_an_params' => [ [ 'key' => 'number', 'value' => '{number}' ], [ 'key' => 'title', 'value' => '{title}' ] ] ];
$with   = function ( $base, $more ) {
	return array_replace_recursive( $base, $more );
};
$run    = [ 'scripts', 'chat' ];

$cases = [
	'nothing-stored'  => [ 'url' => '/', 'run' => $run ],
	'home'            => [ 'url' => '/', 'options' => [ 'ht_ctc_chat_options' => $chat, 'ht_ctc_othersettings' => $os ], 'run' => $run ],
	'post'            => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $chat, 'ht_ctc_othersettings' => $os ], 'run' => $run ],
	'page-mobile'     => [ 'url' => '/?page_id=2', 'agent' => $mobile, 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'same_settings' => null ] ), 'ht_ctc_othersettings' => $os ], 'run' => $run ],
	'category'        => [ 'url' => '/?cat=1', 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => $run ],
	'search'          => [ 'url' => '/?s=hello', 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => $run ],
	'not-found'       => [ 'url' => '/?p=99999', 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => $run ],
	'author'          => [ 'url' => '/?author=1', 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => $run ],
	'no-number'       => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'number' => '' ] ) ], 'run' => $run ],
	'admin-preview'   => [ 'url' => '/?p=1', 'user' => 1, 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'number' => '' ] ) ], 'run' => $run ],
	'load-head'       => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $chat, 'ht_ctc_othersettings' => $with( $os, [ 'chat_load_hook' => 'wp_head', 'js_load' => 'async', 'zindex' => '99' ] ) ], 'run' => $run ],
	'badge-animation' => [ 'url' => '/', 'options' => [ 'ht_ctc_chat_options' => $chat, 'ht_ctc_othersettings' => $with( $os, [
		'notification_badge' => '1', 'notification_count' => '3', 'notification_bg_color' => '#ff0000', 'notification_time' => '2',
		'an_type' => 'bounce', 'an_delay' => '1', 'an_itr' => '2', 'show_effect' => 'From Corner' ] ) ], 'run' => $run ],
	'custom-css'      => [ 'url' => '/', 'options' => [ 'ht_ctc_chat_options' => $chat, 'ht_ctc_code_blocks' => [
		'custom_css' => "/* c */ .x{color:red;background:url(evil.png)} </style><script>alert(1)</script> a{b:expression(1)} &lt;b&gt;" ] ], 'run' => $run ],
	'hide-global'     => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'display' => [ 'global_display' => 'hide', 'list_showon_pages' => '1, 2', 'list_showon_cat' => [ 'Uncategorized' ] ] ] ) ], 'run' => $run ],
	'hide-post-id'    => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'display' => [ 'list_hideon_pages' => '1' ] ] ) ], 'run' => $run ],
	'hide-category'   => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'display' => [ 'list_hideon_cat' => [ 'Uncategorized' ] ] ] ) ], 'run' => $run ],
	'hide-posts'      => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'display' => [ 'posts' => 'hide' ] ] ) ], 'run' => $run ],
	'hide-home'       => [ 'url' => '/', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'display' => [ 'home' => 'hide' ] ] ) ], 'run' => $run ],
	'hide-mobile'     => [ 'url' => '/', 'agent' => $mobile, 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'display_mobile' => 'hide' ] ) ], 'run' => $run ],
	'page-level'      => [ 'url' => '/?p=1', 'meta' => [ 1 => [ 'ht_ctc_pagelevel' => [ 'number' => '15551234567', 'call_to_action' => 'Page CTA', 'pre_filled' => 'Page {title}', 'style_desktop' => '7' ] ] ],
		'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => $run ],
	'group-share'     => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $chat,
		'ht_ctc_othersettings' => $with( $os, [ 'enable_group' => '1', 'enable_share' => '1' ] ),
		'ht_ctc_group' => [ 'group_id' => 'AbCdEf123', 'call_to_action' => 'Join group', 'style_desktop' => '4', 'style_mobile' => '2', 'side_1' => 'bottom', 'side_1_value' => '80px', 'side_2' => 'left', 'side_2_value' => '15px', 'display_desktop' => 'show', 'display_mobile' => 'show' ],
		'ht_ctc_share' => [ 'share_text' => 'Read {title} {url}', 'call_to_action' => 'Share', 'style_desktop' => '8', 'style_mobile' => '2', 'side_1' => 'bottom', 'side_1_value' => '150px', 'side_2' => 'left', 'side_2_value' => '15px', 'display_desktop' => 'show', 'display_mobile' => 'show', 'webandapi' => '1' ] ],
		'run' => [ 'scripts', 'chat', 'group', 'share', '[ht-ctc-group]', '[ht-ctc-share style="3"]', '[ht-ctc-group group_id="Zz9" style="nope"]', '[ht-ctc-share share_text="Hi {site}" position="fixed" bottom="10px"]' ] ],
	'greetings-1'     => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $chat, 'ht_ctc_othersettings' => $os,
		'ht_ctc_greetings_options' => [ 'greetings_template' => 'greetings-1', 'header_content' => '<b>{site}</b> &amp; team', 'main_content' => "Hi there\n\nAbout {title}?\n<script>x</script>", 'bottom_content' => 'Reply in {url}', 'call_to_action' => 'Chat now',
			'g_header_image' => 'https://example.com/a.png', 'g_header_online_status' => '1', 'g_header_online_status_color' => '#06e376' ],
		'ht_ctc_greetings_settings' => [ 'g_init' => 'open', 'g_position' => 'next', 'g_size' => 'm', 'g_device' => 'all', 'is_opt_in' => '1', 'opt_in' => 'I agree' ],
		'ht_ctc_greetings_1' => [ 'header_bg_color' => '#075e54', 'main_bg_color' => '#ece5dd', 'message_box_bg_color' => '#dcf8c6', 'main_bg_image' => '1', 'cta_style' => '7_1' ] ],
		'run' => $run ],
	'greetings-2'     => [ 'url' => '/?page_id=2', 'agent' => $mobile, 'options' => [ 'ht_ctc_chat_options' => $chat,
		'ht_ctc_greetings_options' => [ 'greetings_template' => 'greetings-2', 'header_content' => 'Header', 'main_content' => 'Main [nope a="1"] &amp; <b>more</b>', 'bottom_content' => '', 'call_to_action' => 'Go' ],
		'ht_ctc_greetings_settings' => [ 'g_init' => 'default', 'g_position' => 'bottom', 'g_size' => 's', 'g_device' => 'mobile' ],
		'ht_ctc_greetings_2' => [ 'header_bg_color' => '#ffffff', 'main_bg_color' => '#ffffff', 'cta_style' => '8', 'bg_color' => '#25D366' ] ],
		'run' => $run ],
	'shortcodes'      => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => [
		'[ht-ctc-chat]', '[ht-ctc-chat number="+1 (555) 000-123" call_to_action="Talk" pre_filled="On {title} {url} {site}" style="1"]',
		'[ht-ctc-chat style="2"]', '[ht-ctc-chat style="3"]', '[ht-ctc-chat style="3_1"]', '[ht-ctc-chat style="4" call_to_action=""]',
		'[ht-ctc-chat style="5" s5_img_position="right" s5_line_2="Line two"]', '[ht-ctc-chat style="6"]', '[ht-ctc-chat style="7"]',
		'[ht-ctc-chat style="7_1"]', '[ht-ctc-chat style="8" s8_width="200px" s8_icon_position="right"]', '[ht-ctc-chat style="99"]',
		'[ht-ctc-chat style="../x"]', '[ht-ctc-chat position="FIXED " top="10px;" right="calc(1px + 2%)" bottom="1px}" left="0" home="show"]',
		'[ht-ctc-chat position="absolute" home="hide"]', '[ht-ctc-chat hide_desktop="yes"]' ] ],
	'shortcodes-home' => [ 'url' => '/', 'agent' => $mobile, 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'same_settings' => null ] ) ], 'run' => [
		'[ht-ctc-chat]', '[ht-ctc-chat position="fixed"]', '[ht-ctc-chat position="fixed" home="show"]', '[ht-ctc-chat home="hide"]', '[ht-ctc-chat hide_mobile="yes"]' ] ],
	'legacy'          => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $chat, 'ht_ctc_switch' => [ 'interface' => 'yes', 'auto_migrated' => '1' ],
		'ccw_options' => [ 'style' => '9' ] ], 'run' => [ '[chat]', '[chat num="123" val="Hi" text="Pre" style="4.1" hide_desktop="false"]', '[chat style="8.1" position="fixed" top="5px"]' ] ],
	'styles-options'  => [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'style_desktop' => '1' ] ),
		'ht_ctc_s1' => [ 's1_text_color' => '#111', 's1_bg_color' => '#eee', 's1_add_icon' => '1', 's1_icon_color' => '#25D366', 's1_icon_size' => '20' ],
		'ht_ctc_s4' => [ 's4_text_color' => '#222', 's4_bg_color' => '#fff', 's4_img_position' => 'right', 's4_img_url' => 'https://example.com/i.png', 's4_img_size' => '40px' ],
		'ht_ctc_s99' => [ 's99_dekstop_img_url' => 'https://example.com/own.png', 's99_desktop_img_height' => '60px', 's99_desktop_img_width' => '' ] ],
		'run' => [ 'scripts', 'chat', '[ht-ctc-chat style="4"]', '[ht-ctc-chat style="99"]' ] ],
	'rest-fields'     => [ 'user' => 1, 'pro' => true, 'options' => [ 'ht_ctc_othersettings' => [ 'no-intl' => '1' ] ], 'run' => [
		[ 'GET', '/click-to-chat-for-whatsapp/v1/get-fields', [ 'group' => 'general-settings' ] ],
		[ 'GET', '/click-to-chat-for-whatsapp/v1/get-fields', [ 'groups' => 'display-settings,Advanced_Settings,nope,../x,display-settings' ] ],
		[ 'GET', '/click-to-chat-for-whatsapp/v1/get-fields', [] ] ] ],
	'rest-refused'    => [ 'user' => 0, 'run' => [ [ 'GET', '/click-to-chat-for-whatsapp/v1/get-fields', [ 'group' => 'general-settings' ] ], [ 'POST', '/click-to-chat-for-whatsapp/v1/save-settings', [ 'patch' => [] ] ] ] ],
	'rest-save'       => [ 'user' => 1, 'store' => true, 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => [
		[ 'POST', '/click-to-chat-for-whatsapp/v1/save-settings', [ 'patch' => [ 'ht_ctc_chat_options' => [ 'number' => ' +91 (612) 345-6789 ', 'call_to_action' => '<b>Hi</b> there', 'pre_filled' => "Line 1\nLine <i>2</i>", 'side_1_value' => '20', 'style_desktop' => '../9', 'display' => [ 'list_hideon_pages' => '1, 2, x' ] ],
			'ht_ctc_othersettings' => [ 'enable_group' => '1', 'zindex' => '12abc', 'notification_bg_color' => 'red', 'g_an_params' => [ [ 'key' => 'k<1>', 'value' => '{url}' ] ] ],
			'ht_ctc_code_blocks' => [ 'custom_css' => 'a{color:red}</style>' ],
			'ht_ctc_s1' => 'not an array' ] ] ],
		[ 'POST', '/click-to-chat-for-whatsapp/v1/save-settings', [ 'patch' => [ 'ht_ctc_bogus' => [ 'x' => '1' ] ] ] ],
		[ 'POST', '/click-to-chat-for-whatsapp/v1/save-settings', [ 'patch' => [ 'ht_ctc_chat_options' => [ 'number' => '1' ] ], 'base' => [ 'ht_ctc_chat_options' => 'stale' ] ] ],
		[ 'POST', '/click-to-chat-for-whatsapp/v1/save-settings', [ 'patch' => 'x' ] ],
		[ 'POST', '/click-to-chat-for-whatsapp/v1/save-settings', [] ] ] ],
	'activate-fresh'  => [ 'activate' => true ],
	'activate-update' => [ 'activate' => true, 'options' => [
		'ht_ctc_plugin_details' => array_merge( [ 'version' => '4.49', 'first_version' => '3.2' ], array_fill_keys( [ 'first_install_time', 'v3', 'v3_3_3', 'v3_3_5', 'v3_23', 'v3_31', 'v4_34', 'v4_36', 'v4_41' ], 1600000000 ) ),
		'ht_ctc_chat_options'   => [ 'number' => '911', 'side_1' => 'top', 'side_1_value' => '20px' ],
		'ht_ctc_othersettings'  => [ 'an_type' => 'bounce', 'custom' => [ 1, 2 ] ] ] ],
];

$styled = [
	'ht_ctc_s1'   => [ 's1_text_color' => '#111', 's1_bg_color' => '#eee', 's1_add_icon' => '1', 's1_icon_color' => '#0f0', 's1_icon_size' => '18px', 's1_m_fullwidth' => '1' ],
	'ht_ctc_s4'   => [ 's4_img_url' => 'https://example.com/f.png', 's4_img_position' => 'left', 's4_img_size' => '36px', 's4_text_color' => '#333', 's4_bg_color' => '#ddd' ],
	'ht_ctc_s7_1' => [ 'cta_type' => 'show', 's7_icon_size' => '30px', 's7_icon_color' => '#fff', 's7_icon_color_hover' => '#000', 's7_border_size' => '10px',
		's7_bgcolor' => '#123456', 's7_bgcolor_hover' => '#654321', 'cta_font_size' => '18px', 'cta_textcolor' => '#fefefe' ],
	'ht_ctc_s3_1' => [ 's3_img_size' => '50px', 's3_box_shadow' => '1', 's3_padding' => '20px', 's3_bg_color' => '#25d366', 's3_bg_color_hover' => '#128c7e' ],
	'ht_ctc_s99'  => [ 's99_mobile_img_url' => 'https://example.com/m.png', 's99_mobile_img_height' => '40px', 's99_mobile_img_width' => '' ],
];
$styledRun = [ 'chat', '[ht-ctc-chat style="1"]', '[ht-ctc-chat style="7_1"]', '[ht-ctc-chat style="4"]', '[ht-ctc-chat style="3_1"]', '[ht-ctc-chat style="99"]' ];
$cases['styles-options-2'] = [ 'url' => '/?p=1', 'options' => $styled + [ 'ht_ctc_chat_options' => $with( $chat, [ 'style_desktop' => '7_1', 'side_2' => 'left' ] ) ], 'run' => $styledRun ];
$cases['styles-options-m'] = [ 'url' => '/?p=1', 'agent' => $mobile, 'options' => $styled + [ 'ht_ctc_chat_options' => $with( $chat, [ 'same_settings' => null, 'style_mobile' => '7_1', 'mobile_side_2' => 'left' ] ) ], 'run' => $styledRun ];
$cases['styles-issue']    = [ 'url' => '/', 'agent' => $mobile, 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'select_styles_issue' => '1', 'style_desktop' => '4', 'style_mobile' => 'nope' ] ) ], 'run' => [ 'chat' ] ];
$cases['style-unknown']   = [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'style_desktop' => '../x', 'style_mobile' => '42' ] ) ], 'run' => [ 'chat' ] ];
$paged = [ 'ht_ctc_chat_options' => $chat, 'posts_per_page' => 1 ];
$cases['archive-paged']   = [ 'url' => '/?cat=1&paged=2', 'posts' => 3, 'options' => $paged, 'run' => [ 'chat' ] ];
$cases['archive-pretty']  = [ 'url' => '/?cat=1&paged=2&x=a+b', 'posts' => 3, 'options' => $paged + [ 'permalink_structure' => '/%postname%/' ], 'run' => [ 'chat' ] ];
$cases['archive-index']   = [ 'url' => '/?author=1&paged=3', 'posts' => 3, 'options' => $paged + [ 'permalink_structure' => '/index.php/%year%/%postname%' ], 'run' => [ 'chat' ] ];
$cases['archive-date']    = [ 'url' => '/?m=2026', 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => [ 'chat' ] ];
$cases['editor-preview']  = [ 'url' => '/?p=1&elementor-preview=1', 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => [ 'scripts', 'chat' ] ];
$cases['page-level-hide'] = [ 'url' => '/?p=1', 'meta' => [ 1 => [ 'ht_ctc_pagelevel' => [ 'show_hide' => 'hide' ] ] ], 'options' => [ 'ht_ctc_chat_options' => $chat ], 'run' => [ 'chat' ] ];
$cases['page-level-show'] = [ 'url' => '/?p=1', 'meta' => [ 1 => [ 'ht_ctc_pagelevel' => [ 'show_hide' => 'show', 'style_mobile' => '8' ] ] ],
	'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'display' => [ 'global_display' => 'hide' ] ] ) ], 'run' => [ 'chat' ] ];
$cases['wrapper-a']       = [ 'url' => '/?p=1', 'rtl' => true, 'options' => [
	'ht_ctc_chat_options'       => $with( $chat, [ 'intl' => '1', 'number' => '+1 (555) 000-1234', 'url_target_d' => '_self', 'url_structure_d' => 'custom_url',
		'custom_url_d' => 'https://example.com/c?a=1&b=2', 'url_structure_m' => 'custom_url', 'custom_url_m' => 'ftp://x', 'style_desktop' => '2' ] ),
	'ht_ctc_othersettings'      => $with( $os, [ 'chat_wrapper_tag' => 'a', 'aria' => '1', 'hook_url' => 'https://hook.test/x?y=1', 'webhook_format' => 'string',
		'hook_v' => [ 'a', '{number}' ], 'g_an_params' => [], 'ga_ads' => '1' ] ),
	'ht_ctc_s2'                 => [ 'cta_type' => 'show', 's2_img_size' => '60px', 'cta_textcolor' => '#fff', 'cta_bgcolor' => '#000', 'cta_font_size' => '15px' ],
	'ht_ctc_greetings_options'  => [ 'greetings_template' => 'greetings-1', 'header_content' => 'H', 'main_content' => 'M', 'bottom_content' => 'B', 'call_to_action' => '' ],
	'ht_ctc_greetings_settings' => [ 'g_init' => 'open', 'g_position' => 'bottom', 'g_size' => 'l', 'g_device' => 'desktop', 'is_opt_in' => '1', 'opt_in' => 'Accept <a href="https://example.com/p">terms</a> of {site}' ],
	'ht_ctc_greetings_1'        => [ 'cta_style' => '1', 'header_bg_color' => '#000' ] ], 'run' => [ 'scripts', 'chat' ] ];
$cases['wrapper-button']  = [ 'url' => '/', 'agent' => $mobile, 'options' => [
	'ht_ctc_chat_options'       => $with( $chat, [ 'same_settings' => null, 'style_mobile' => '2', 'url_structure_d' => 'web', 'url_structure_m' => 'wa_colon', 'mobile_side_2' => 'left' ] ),
	'ht_ctc_othersettings'      => $with( $os, [ 'chat_wrapper_tag' => 'button', 'zindex' => 'abc', 'notification_badge' => '1' ] ),
	'ht_ctc_s1'                 => [ 's1_m_fullwidth' => '1', 's1_add_icon' => '1' ],
	'ht_ctc_s3'                 => [ 'cta_type' => 'hide' ],
	'ht_ctc_greetings_options'  => [ 'greetings_template' => 'greetings-2', 'header_content' => 'H', 'main_content' => 'M', 'call_to_action' => 'Go', 'bottom_content' => '' ],
	'ht_ctc_greetings_settings' => [ 'g_device' => 'mobile', 'g_position' => 'modal', 'g_init' => 'open' ],
	'ht_ctc_greetings_2'        => [ 'cta_style' => '7_1' ] ], 'run' => [ 'chat' ] ];
foreach ( [ '3' => 'hide', '3_1' => 'show', '6' => 'show', '7' => 'show', '7_1' => 'hide', '8' => 'hide' ] as $style => $kind ) {
	$cases[ "cta-$kind-$style" ] = [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'style_desktop' => $style, 'side_2' => 'left' ] ),
		"ht_ctc_s$style" => [ 'cta_type' => $kind, 's8_m_fullwidth' => '1', 's8_icon_position' => 'right', 's6_txt_decoration' => 'underline' ] ], 'run' => [ 'chat', "[ht-ctc-chat style=\"$style\"]" ] ];
}

foreach ( [ '1', '2', '3', '3_1', '4', '5', '6', '7', '7_1', '8', '99' ] as $style ) {
	$cases[ "style-$style" ]        = [ 'url' => '/?p=1', 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'style_desktop' => $style ] ), 'ht_ctc_othersettings' => $os ], 'run' => [ 'chat' ] ];
	$cases[ "style-$style-mobile" ] = [ 'url' => '/', 'agent' => $mobile, 'options' => [ 'ht_ctc_chat_options' => $with( $chat, [ 'same_settings' => null, 'style_mobile' => $style, 'position_type_mobile' => 'absolute', 'mobile_side_1' => 'top', 'mobile_side_1_value' => '20%', 'mobile_side_2' => 'left', 'mobile_side_2_value' => '5px' ] ) ], 'run' => [ 'chat' ] ];
}

return $cases;
