<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The golden cases, by name. kind is what case.php runs: render (a form's
// shortcode or block), post (a form posted to a page, then the page's
// form), rest (the mc4wp/v1/form route), comment (the comment form's
// checkbox), campaigns, admin (the API settings page), save (its
// sanitize), refresh (the daily job) and queue (an integration's
// background subscribe). In post values "@now-N" is the time N seconds
// ago. The key of every state is the fake server's test key.

$key   = getenv( 'MC_TEST_KEY' ) ?: 'missing';
$ff    = 'Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0';
$base  = [ 'api_key' => $key, 'debug_log_level' => 'warning' ];
$form  = function ( $id, $fields = [] ) {
	return array_merge( [ '_mc4wp_honeypot' => '', '_mc4wp_timestamp' => '@now-30', '_mc4wp_form_id' => (string) $id,
		'_mc4wp_form_element_id' => 'mc4wp-form-1' ], $fields );
};
$post  = function ( $id, $fields, $extra = [] ) use ( $form, $ff ) {
	return array_merge( [ 'kind' => 'post', 'post' => $form( $id, $fields ), 'agent' => $ff,
		'shortcode' => '[mc4wp_form id="' . $id . '"]' ], $extra );
};
$sc    = function ( $shortcode, $extra = [] ) {
	return array_merge( [ 'kind' => 'render', 'shortcode' => $shortcode ], $extra );
};
$comment = function ( $options, $extra = [] ) {
	return array_merge( [ 'kind' => 'comment', 'integrations' => [ 'wp-comment-form' => $options ] ], $extra );
};

return [
	// Forms as pages show them.
	'r_basic'           => $sc( '[mc4wp_form id="9001"]' ),
	'r_basic_admin'     => $sc( '[mc4wp_form id="9001"]', [ 'user' => 1 ] ),
	'r_first'           => $sc( '[mc4wp_form]' ),
	'r_missing_admin'   => $sc( '[mc4wp_form id="999"]', [ 'user' => 1 ] ),
	'r_missing_visitor' => $sc( '[mc4wp_form id="999"]' ),
	'r_nokey_admin'     => $sc( '[mc4wp_form id="9001"]', [ 'user' => 1, 'options' => [ 'api_key' => '' ] ] ),
	'r_nokey_visitor'   => $sc( '[mc4wp_form id="9001"]', [ 'options' => [ 'api_key' => '' ] ] ),
	'r_all'             => $sc( '[mc4wp_form id="9002" element_id="custom" element_class="one  two" lists="list1, list2" email_type="text"]' ),
	'r_tags'            => $sc( '[mc4wp_form id="9005"]', [ 'user' => 1, 'uri' => '/sample-page/?utm=1&x[a]=b' ] ),
	'r_tags_visitor'    => $sc( '[mc4wp_form id="9005"]', [ 'get' => [ 'FNAME' => 'Ann "the" <b>Bold</b>', 'EMAIL' => ' Ann@Example.com ' ] ] ),
	'r_draft'           => $sc( '[mc4wp_form id="9004"]' ),
	'r_block'           => [ 'kind' => 'render', 'block' => '<!-- wp:mailchimp-for-wp/form {"id":"9001"} /-->' ],
	'r_two'             => $sc( '[mc4wp_form id="9001"][mc4wp_form id="9007" element_id="second"]' ),
	'r_styles'          => $sc( '[mc4wp_form id="9001"]', [ 'stylesheets' => [ 'basic', 'themes', 'bogus' ] ] ),
	'r_count'           => $sc( '[mc4wp_form id="9006"]' ),
	'r_more_tags'       => $sc( '[mc4wp_form id="9009"]', [ 'cookie' => [ 'seen' => 'yes <b>' ], 'get' => [ 'PICK' => [ 'a', '', 'b<i>' ] ] ] ),
	'r_more_tags_plain' => $sc( '[mc4wp_form id="9009"]', [ 'get' => [ 'PICK' => 'one', 'EMAIL' => 'a@b.co' ] ] ),

	// Posted forms.
	'p_ok'              => $post( 9001, [ 'EMAIL' => 'new@example.com', 'FNAME' => 'New' ] ),
	'p_slashes'         => $post( 9001, [ 'EMAIL' => 'quote@example.com', 'FNAME' => "O'Neil \\ <i>x</i> &amp;" ] ),
	'p_spam_agent'      => $post( 9001, [ 'EMAIL' => 'new@example.com' ], [ 'agent' => '' ] ),
	'p_spam_bot'        => $post( 9001, [ 'EMAIL' => 'new@example.com' ], [ 'agent' => 'Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)' ] ),
	'p_spam_honeypot'   => $post( 9001, [ 'EMAIL' => 'new@example.com', '_mc4wp_honeypot' => 'x' ] ),
	'p_spam_fast'       => $post( 9001, [ 'EMAIL' => 'new@example.com', '_mc4wp_timestamp' => '@now-0' ] ),
	'p_spam_no_time'    => $post( 9001, [ 'EMAIL' => 'new@example.com', '_mc4wp_timestamp' => null ] ),
	'p_invalid_email'   => $post( 9001, [ 'EMAIL' => 'not-an-email' ] ),
	'p_required'        => $post( 9002, [ 'EMAIL' => 'new@example.com', 'FNAME' => '' ] ),
	'p_no_lists'        => $post( 9007, [ 'EMAIL' => 'new@example.com' ] ),
	'p_signed_lists'    => $post( 9001, [ 'EMAIL' => 'new@example.com', '_mc4wp_lists' => 'list2', '_mc4wp_lists_signature' => '@sign:9001|list2' ] ),
	'p_unsigned_lists'  => $post( 9001, [ 'EMAIL' => 'new@example.com', '_mc4wp_lists' => 'list2', '_mc4wp_lists_signature' => 'forged' ] ),
	'p_chosen_lists'    => $post( 9002, [ 'EMAIL' => 'pick@example.com', 'FNAME' => 'Pick', 'AGREE_TO_TERMS' => '1', '_mc4wp_lists' => [ 'list2', 'nope!' ] ] ),
	'p_already'         => $post( 9001, [ 'EMAIL' => 'subscribed@example.com' ] ),
	'p_update'          => $post( 9002, [ 'EMAIL' => 'Subscribed@Example.com', 'FNAME' => 'Again', 'AGREE_TO_TERMS' => '1',
		'INTERESTS' => [ 'cat1' => [ 'i2' ] ], '_mc4wp_lists' => [ 'list1' ] ] ),
	'p_pending'         => $post( 9001, [ 'EMAIL' => 'pending@example.com' ] ),
	'p_api_invalid'     => $post( 9001, [ 'EMAIL' => 'invalid@example.com' ] ),
	'p_api_error'       => $post( 9001, [ 'EMAIL' => 'error@example.com' ] ),
	'p_akamai'          => $post( 9001, [ 'EMAIL' => 'akamai@example.com' ] ),
	'p_broken_list'     => $post( 9008, [ 'EMAIL' => 'new@example.com' ] ),
	'p_all_fields'      => $post( 9002, [ 'EMAIL' => 'every@example.com', 'FNAME' => 'Every', 'PHONE' => '+31 6 1234',
		'WEBSITE' => 'example.org', 'AGE' => '42', 'DATE' => '2026-12-24', 'BIRTHDAY' => '24/12',
		'ADDRESS' => [ 'addr1' => 'Main 1', 'city' => 'Utrecht', 'state' => 'UT', 'zip' => '3511', 'country' => 'NL' ],
		'CHOICE' => 'B', 'INTERESTS' => [ 'cat1' => [ 'i1', 'i2' ], 'cat2' => 'Small' ], 'MC_LANGUAGE' => 'fr_FR',
		'AGREE_TO_TERMS' => '1', 'MESSAGE' => "Two\nlines", 'SOURCE' => 'post 2', '_mc4wp_lists' => [ 'list1' ],
		'_mc4wp_email_type' => 'text', 'ignored_' => '', '_private' => 'x' ] ),
	'p_name'            => $post( 9006, [ 'EMAIL' => 'name@example.com', 'NAME' => ' Jane Q Doe ' ] ),
	'p_redirect'        => $post( 9003, [ 'EMAIL' => 'redirect@example.com' ] ),
	'p_json_accept'     => $post( 9003, [ 'EMAIL' => 'redirect@example.com' ], [ 'accept' => 'application/json' ] ),
	'p_hide'            => $post( 9005, [ 'EMAIL' => 'hide@example.com', 'FNAME' => 'Hidden' ] ),
	'p_hide_error'      => $post( 9005, [ 'EMAIL' => 'error@example.com', 'FNAME' => 'Err' ] ),
	'p_unsubscribe'     => $post( 9001, [ 'EMAIL' => 'new@example.com', '_mc4wp_action' => 'unsubscribe' ] ),
	'p_tagfail'         => $post( 9002, [ 'EMAIL' => 'tagfail@example.com', 'FNAME' => 'Tag', 'AGREE_TO_TERMS' => '1', '_mc4wp_lists' => [ 'list1' ] ] ),
	'p_draft'           => $post( 9004, [ 'EMAIL' => 'new@example.com' ] ),
	'p_nokey'           => $post( 9001, [ 'EMAIL' => 'new@example.com' ], [ 'options' => [ 'api_key' => '' ], 'user' => 1 ] ),
	'p_permissions'     => $post( 9001, [ 'EMAIL' => 'perm@example.com', 'MARKETING_PERMISSIONS' => [ 'mp1', ' Direct Mail ' ] ] ),
	'p_permissions_csv' => $post( 9001, [ 'EMAIL' => 'perm@example.com', 'MARKETING_PERMISSIONS' => 'mp9, Email' ] ),
	'p_interest_ids'    => $post( 9002, [ 'EMAIL' => 'ids@example.com', 'FNAME' => 'Ids', 'AGREE_TO_TERMS' => '1',
		'INTERESTS' => [ 'i1' => '1', 'i2' => 'false', 0 => 'i3', 'cat2' => 'Small | i3' ], '_mc4wp_lists' => [ 'list1' ] ] ),
	'p_text_array'      => $post( 9002, [ 'EMAIL' => 'arr@example.com', 'FNAME' => [ 'A', '', 'B' ], 'AGREE_TO_TERMS' => '1', '_mc4wp_lists' => 'list1' ] ),
	'p_only_empty'      => $post( 9006, [ 'EMAIL' => 'subscribed@example.com', 'FNAME' => 'New', 'LNAME' => 'Last', 'PHONE' => '' ] ),
	'p_only_empty_none' => $post( 9006, [ 'EMAIL' => 'subscribed@example.com', 'FNAME' => 'New' ] ),
	'p_field_errors'    => $post( 9001, [ 'EMAIL' => 'fields@example.com' ], [ 'user' => 1 ] ),
	'p_403'             => $post( 9001, [ 'EMAIL' => 's403@example.com' ] ),
	'p_405'             => $post( 9001, [ 'EMAIL' => 's405@example.com' ] ),
	'p_429'             => $post( 9001, [ 'EMAIL' => 's429@example.com' ] ),
	'p_502'             => $post( 9001, [ 'EMAIL' => 's502@example.com' ] ),
	'p_504'             => $post( 9001, [ 'EMAIL' => 's504@example.com' ] ),
	'p_418'             => $post( 9001, [ 'EMAIL' => 's418@example.com' ] ),
	'p_language'        => $post( 9001, [ 'EMAIL' => 'new@example.com' ], [ 'language' => 'nl-NL,nl;q=0.9' ] ),
	'p_badkey'          => $post( 9001, [ 'EMAIL' => 'new@example.com' ], [ 'options' => [ 'api_key' => 'wrongwrongwrong-us1' ] ] ),

	// The form route.
	'rest_none'         => [ 'kind' => 'rest' ],
	'rest_ok'           => [ 'kind' => 'rest', 'post' => $form( 9001, [ 'EMAIL' => 'rest@example.com' ] ), 'agent' => $ff, 'accept' => 'application/json' ],
	'rest_error'        => [ 'kind' => 'rest', 'post' => $form( 9001, [ 'EMAIL' => 'x' ] ), 'agent' => $ff ],

	// The comment form's checkbox.
	'c_off'             => $comment( [ 'enabled' => '0' ] ),
	'c_on'              => $comment( [ 'enabled' => '1', 'lists' => [ 'list1' ], 'label' => 'Join <strong>us</strong> <script>x</script> {data key="EMAIL"}' ] ),
	'c_default'         => $comment( [ 'enabled' => '1' ] ),
	'c_precheck_css'    => $comment( [ 'enabled' => '1', 'precheck' => '1', 'css' => '1', 'label' => 'Count {subscriber_count}', 'lists' => [ 'list1', 'list2' ] ] ),
	'c_implicit'        => $comment( [ 'enabled' => '1', 'implicit' => '1', 'css' => '1' ] ),
	'c_requested'       => $comment( [ 'enabled' => '1', 'label' => '{subscriber_count} readers', 'lists' => [ 'list1', 'list2' ] ], [ 'get' => [ '_mc4wp_lists' => 'list2, list9' ] ] ),
	'c_requested_array' => $comment( [ 'enabled' => '1', 'label' => '{subscriber_count} readers', 'lists' => [ 'list1', 'list2' ] ], [ 'get' => [ '_mc4wp_lists' => [ 'list9' ] ] ] ),
	'c_empty_label'     => $comment( [ 'enabled' => '1', 'label' => '' ] ),
	'c_nowrap'          => $comment( [ 'enabled' => '1', 'wrap_p' => '0' ], [ 'user' => 1 ] ),

	// The campaign archive.
	'k_default'         => [ 'kind' => 'campaigns', 'shortcode' => '[mc4wp_campaigns]' ],
	'k_options'         => [ 'kind' => 'campaigns', 'shortcode' => '[mc4wp_campaigns count="1" title_type="subject_line" show_date="no"]' ],
	'k_subject'         => [ 'kind' => 'campaigns', 'shortcode' => '[mc4wp_campaigns count="5" title_type="subject_line"]' ],
	'k_error_admin'     => [ 'kind' => 'campaigns', 'shortcode' => '[mc4wp_campaigns]', 'user' => 1, 'options' => [ 'api_key' => 'wrongwrongwrong-us1' ] ],
	'k_error_visitor'   => [ 'kind' => 'campaigns', 'shortcode' => '[mc4wp_campaigns]', 'options' => [ 'api_key' => 'wrongwrongwrong-us1' ] ],

	// The settings page and its saves.
	'a_connected'       => [ 'kind' => 'admin', 'user' => 1 ],
	'a_nokey'           => [ 'kind' => 'admin', 'user' => 1, 'options' => [ 'api_key' => '' ] ],
	'a_badkey'          => [ 'kind' => 'admin', 'user' => 1, 'options' => [ 'api_key' => 'wrongwrongwrong-us1' ] ],
	's_new'             => [ 'kind' => 'save', 'user' => 1, 'save' => [ 'api_key' => ' newkey-us2 <b>' ] ],
	's_obfuscated'      => [ 'kind' => 'save', 'user' => 1, 'save' => [ 'api_key' => 'fa1c****-us1', 'debug_log_level' => 'error' ] ],
	's_same'            => [ 'kind' => 'save', 'user' => 1, 'save' => [ 'api_key' => $key ] ],

	// The daily job and an integration's queued sign-up.
	'f_refresh'         => [ 'kind' => 'refresh' ],
	'q_comment'         => [ 'kind' => 'queue', 'integrations' => [ 'wp-comment-form' => [ 'enabled' => '1', 'lists' => [ 'list1' ] ] ],
		'queue' => [ 'integration_slug' => 'wp-comment-form', 'data' => [ 'EMAIL' => 'commenter@example.com', 'NAME' => 'Com Menter' ],
			'related_object_id' => 5, 'list_ids' => [ 'list1' ], 'ip_signup' => '192.0.2.4', 'email_type' => 'html',
			'options' => [ 'double_optin' => 1, 'update_existing' => 0, 'update_only_empty_fields' => 0, 'replace_interests' => 0 ] ] ],
	'q_update'          => [ 'kind' => 'queue', 'queue' => [ 'integration_slug' => 'wp-registration-form', 'data' => [ 'EMAIL' => 'subscribed@example.com', 'FNAME' => 'Reg' ],
			'related_object_id' => 7, 'list_ids' => [ 'list1', 'list2' ], 'ip_signup' => '192.0.2.4', 'email_type' => 'html',
			'options' => [ 'double_optin' => 0, 'update_existing' => 1, 'update_only_empty_fields' => 1, 'replace_interests' => 1 ] ] ],
	'q_failure'         => [ 'kind' => 'queue', 'queue' => [ 'integration_slug' => 'wp-comment-form', 'data' => [ 'EMAIL' => 'invalid@example.com' ],
			'list_ids' => [ 'list1' ], 'options' => [] ] ],
	'q_no_slug'         => [ 'kind' => 'queue', 'queue' => [ 'data' => [ 'EMAIL' => 'x@example.com' ] ] ],
	'q_unknown'         => [ 'kind' => 'queue', 'queue' => [ 'integration_slug' => 'nope', 'data' => [ 'EMAIL' => 'x@example.com' ] ] ],
];
