<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The sign-up forms of the goldens, stored as MC4WP stores them: posts of
// type mc4wp-form with their settings and messages as meta. Run in the PHP
// oracle's container, from WordPress's folder: `php forms.php add` writes
// them (IDs 9001 to 9009), `php forms.php delete` removes them.

require '/var/www/html/wp-load.php';
// The form editor saves as an administrator: no KSES on the markup.
wp_set_current_user( 1 );
kses_remove_filters();

$email = '<p><label>Email address: <input type="email" name="EMAIL" placeholder="Your email address" required /></label></p>';
$submit = '<p><input type="submit" value="Sign up" /></p>';

$forms = [
	9001 => [ 'Basic', 'publish',
		$email . "\n" . '<p><label>First name <input type="text" name="FNAME"></label></p>' . "\n" . $submit,
		[ 'lists' => [ 'list1' ], 'double_optin' => '1' ], [] ],
	9002 => [ 'Every field', 'publish',
		$email . "\n"
		. '<p><label>First name <input type="text" name="FNAME" placeholder="First name" required=""></label></p>' . "\n"
		. '<p><label>Phone <input type="tel" name="PHONE"></label></p>' . "\n"
		. '<p><label>Website <input type="url" name="WEBSITE" placeholder="http://"></label></p>' . "\n"
		. '<p><label>Age <input type="number" name="AGE" min="0" step="1"></label></p>' . "\n"
		. '<p><label>Date <input type="date" name="DATE"></label></p>' . "\n"
		. '<p><label>Birthday <input type="text" name="BIRTHDAY" placeholder="MM/DD"></label></p>' . "\n"
		. '<p><label>Address</label><input type="text" name="ADDRESS[addr1]"><input type="text" name="ADDRESS[city]"><input type="text" name="ADDRESS[state]"><input type="text" name="ADDRESS[zip]"><select name="ADDRESS[country]"><option value="NL">Netherlands</option></select></p>' . "\n"
		. '<p><label>Choice</label><select name="CHOICE"><option value="A">A</option><option value="B">B</option></select></p>' . "\n"
		. '<p><label>Colours</label><label><input name="INTERESTS[cat1][]" type="checkbox" value="i1"> <span>Red</span></label><label><input name="INTERESTS[cat1][]" type="checkbox" value="i2"> <span>Blue</span></label></p>' . "\n"
		. '<p><label>Size</label><label><input name="INTERESTS[cat2]" type="radio" value="Small"> <span>Small</span></label></p>' . "\n"
		. '<p><label>Language</label><input type="hidden" name="MC_LANGUAGE" value="fr_FR"></p>' . "\n"
		. '<p><label><input type="checkbox" name="_mc4wp_lists[]" value="list1"> Newsletter</label><label><input type="checkbox" name="_mc4wp_lists[]" value="list2"> Customers</label></p>' . "\n"
		. '<p><label><input name="AGREE_TO_TERMS" type="checkbox" value="1" required=""> <a href="https://example.org/terms" target="_blank">I have read and agree to the terms &amp; conditions</a></label></p>' . "\n"
		. '<p><textarea name="MESSAGE" placeholder="{data key=&quot;MESSAGE&quot;}"></textarea></p>' . "\n"
		. '<input type="hidden" name="SOURCE" value="post {post}" />' . "\n"
		. $submit,
		[ 'lists' => [ 'list1', 'list2' ], 'double_optin' => '0', 'update_existing' => '1', 'replace_interests' => '0',
			'required_fields' => 'EMAIL,FNAME', 'subscriber_tags' => 'web, test', 'css' => 'theme-blue',
			'email_typo_check' => '1', 'hide_after_success' => '0', 'redirect' => '', 'update_only_empty_fields' => '0' ], [] ],
	9003 => [ 'Redirect', 'publish', $email . "\n" . $submit,
		[ 'lists' => [ 'list1' ], 'double_optin' => '1', 'redirect' => '/sample-page/?thanks={email}' ], [] ],
	9004 => [ 'Draft', 'draft', $email . "\n" . $submit, [ 'lists' => [ 'list1' ] ], [] ],
	9005 => [ 'Tags', 'publish',
		'<p>Hello {data key="FNAME" default="friend"}, it is {date} at {time}, {language}.</p>' . "\n"
		. '<p>From {ip} on <a href="{current_url}">{current_path}</a>, post {post property="post_title"}, user {user property="ID" default="none"}.</p>' . "\n"
		. '<p><a href="javascript:{email}" onclick="{email}" data-x="{data key=&quot;FNAME&quot;}">x</a> {unknown} {response}</p>' . "\n"
		. $email . "\n" . '<p><input type="text" name="FNAME" value="{data key=&quot;FNAME&quot;}"></p>' . "\n" . $submit,
		[ 'lists' => [ 'list1' ], 'double_optin' => '1', 'hide_after_success' => '1', 'css' => 'basic' ],
		[ 'subscribed' => 'You are <strong>in</strong>, {data key="FNAME"}! <script>alert(1)</script>',
			'error' => 'Sorry <em class="x" onclick="y">failed</em>.' ] ],
	9006 => [ 'Counts', 'publish', '<p>{subscriber_count} readers</p>' . "\n" . $email . "\n" . $submit,
		[ 'lists' => [ 'list1', 'list2' ], 'double_optin' => '0', 'update_existing' => '1', 'update_only_empty_fields' => '1' ], [] ],
	9009 => [ 'More tags', 'publish',
		'<!-- {email} stays in a comment --><p>Seen {cookie name="seen" default="never"}, {cookie name="other" default="no"}, picks {data key="PICK" default="none"}, {data key="MISSING" default="dflt"}.</p>' . "\n"
		. '<p title="a&amp;b {email} &quot;q&quot;" class=\'x {data key="PICK"}\' hidden data-y=z{email}>{email}</p><script>var e = "{email}";</script><style>p:after{content:"{email}"}</style>' . "\n"
		. '<textarea name="MESSAGE">{email}</textarea><title>{email}</title><![CDATA[ {email} ]]><?pi {email} ?><a href="http://example.org/?e={email}&amp;x=1">l</a><a href="mailto:{email}">m</a><a href="data:text/html,{email}">d</a><img srcdoc="{email}" src="{data key=&quot;PICK&quot;}">' . "\n"
		. '<a href="?{email}">q</a><a href="#{email}">f</a><a href="//{email}">s</a><a href="{email}:x">p</a><a href="a&amp;b:{email}">amp</a><p bad=">"{email}</p></b><br/><x-y z=1 z=2 Z=3>dup</x-y><!--unterminated' . "\n"
		. $email . "\n" . $submit,
		[ 'lists' => [ 'list1' ], 'double_optin' => '1' ], [] ],
	9007 => [ 'No lists', 'publish', $email . "\n" . $submit, [ 'lists' => [] ], [] ],
	9008 => [ 'Broken list', 'publish', $email . "\n" . $submit, [ 'lists' => [ 'listerr' ] ], [] ],
];

if ( ( $argv[1] ?? '' ) === 'delete' ) {
	foreach ( array_keys( $forms ) as $id ) {
		wp_delete_post( $id, true );
	}
	exit;
}
foreach ( $forms as $id => [ $title, $status, $content, $settings, $messages ] ) {
	wp_delete_post( $id, true );
	$got = wp_insert_post( [ 'import_id' => $id, 'post_type' => 'mc4wp-form', 'post_status' => $status,
		'post_title' => $title, 'post_content' => $content, 'post_date' => '2026-12-01 10:00:00',
		'post_date_gmt' => '2026-12-01 10:00:00' ], true );
	if ( $got !== $id ) {
		fwrite( STDERR, "form $id: " . ( is_wp_error( $got ) ? $got->get_error_message() : $got ) . "\n" );
		exit( 1 );
	}
	update_post_meta( $id, '_mc4wp_settings', $settings );
	foreach ( $messages as $key => $text ) {
		update_post_meta( $id, 'text_' . $key, $text );
	}
}
