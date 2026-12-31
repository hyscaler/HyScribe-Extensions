<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The stored settings of each state admin-golden.sh records the screen in,
// as option rows. The keys and tokens are test values.
function hs_admin_states() {
	return array(
		'default' => array(),
		'changed' => array(
			'getwid_section_content_width'             => '900',
			'getwid_smooth_animation'                  => '1',
			'getwid_instagram_token'                   => 'test-instagram-token',
			'getwid_instagram_cache_timeout'           => '15',
			'getwid_google_api_key'                    => 'test-google-maps-key',
			'getwid_contact_form_recipient_email'      => 'owner@example.test',
			'getwid_recaptcha_v2_site_key'             => 'test-recaptcha-site-key',
			'getwid_recaptcha_v2_secret_key'           => 'test-recaptcha-secret-key',
			'getwid_mailchimp_api_key'                 => 'test-mailchimp-key-us1',
			'getwid_instagram_token_cron_error_message' => 'Test refresh error',
			'getwid/testimonial::disabled'             => '1',
			'getwid/accordion::disabled'               => 'true',
			'getwid/map::disabled'                     => 'false',
			'getwid/section::disabled'                 => '0',
			'getwid/tabs::disabled'                    => 'yes',
			'getwid/template-post-title::disabled'     => '1',
		),
		'odd'     => array(
			'getwid_section_content_width'             => '9"><b>x</b>',
			'getwid_smooth_animation'                  => 'true',
			'getwid_instagram_token'                   => 'a"b<c>&d e\'f',
			'getwid_instagram_cache_timeout'           => '',
			'getwid_google_api_key'                    => '<script>alert(1)</script>',
			'getwid_contact_form_recipient_email'      => 'x@y.test" onmouseover="',
			'getwid_recaptcha_v2_site_key'             => '&amp; &',
			'getwid_instagram_token_cron_error_message' => '<b>bad</b> & "quoted" %s',
			'getwid/banner::disabled'                  => 'FALSE',
			'getwid/media-text-slider::disabled'       => ' 1',
			'getwid/icon::disabled'                    => 'a:1:{i:0;s:1:"1";}',
		),
		'zero'    => array(
			'getwid_section_content_width'             => '0',
			'getwid_smooth_animation'                  => '0',
			'getwid_instagram_token'                   => '0',
			'getwid_instagram_cache_timeout'           => '0',
			'getwid_instagram_token_cron_error_message' => '0',
			'getwid/counter::disabled'                 => '',
		),
	);
}
