<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// CF7 to Webhook's goldens, one JSON object a line into
// tests/golden/cases.jsonl, each with its kind: the WordPress and PHP
// functions the port reimplements (FILTER_VALIDATE_EMAIL, status texts,
// wp_http_validate_url() over literal addresses, http_build_query(),
// Requests' GET query, wp_specialchars_decode(), sanitize_textarea_field()
// and esc_url_raw() with what the host answers inside them), the request
// pull_the_trigger() builds for each case and its exception, the error
// mail, and the Webhook tab's markup. Nothing is sent: pre_http_request
// answers each request and pre_wp_mail keeps each mail. What it saves is
// rolled back.

require '/var/www/html/wp-load.php';

$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$emit = static function ( $kind, $case ) use ( $json ) {
	echo $json( array( 'kind' => $kind ) + $case ), "\n";
};
$call = static function ( $object, $method, ...$args ) {
	$m = new ReflectionMethod( $object, $method );
	$m->setAccessible( true );
	return $m->invoke( is_object( $object ) ? $object : null, ...$args );
};
$modules = ( new ReflectionProperty( $GLOBALS['ctz_core'], 'modules' ) );
$modules->setAccessible( true );
$modules = $modules->getValue( $GLOBALS['ctz_core'] );

global $wpdb;
$wpdb->query( 'START TRANSACTION' );
wp_set_current_user( 1 );

$emails = array(
	'a@example.test', 'a.b+c@example.test', 'a..b@example.test', '.a@example.test', 'a.@example.test', 'a@b',
	'a@b.c', 'a@-b.test', 'a@b-.test', 'a@b.test-', 'a@b.1test', 'a@b.xn--p1ai', 'a@xn--80ak6aa92e.com', '"a b"@example.test',
	'"a\\"b"@example.test', '"a@b"@example.test', 'a b@example.test', 'a@[127.0.0.1]', 'a@[256.0.0.1]',
	'a@[IPv6:2001:db8::1]', 'a@[IPv6:2001:db8:0:0:0:0:0:1]', 'a@[IPv6:1:2:3:4:5:6:7::]', 'a@[IPv6:::ffff:1.2.3.4]',
	'a@[IPv6:1:2:3:4:5:6:1.2.3.4]', 'a@[IPv6:1:2:3:4:5::1.2.3.4]', 'a@[ipv6:::1]', 'a@[1.2.3]', 'A@EXAMPLE.TEST',
	str_repeat( 'a', 64 ) . '@example.test', str_repeat( 'a', 65 ) . '@example.test',
	'a@' . str_repeat( 'b', 63 ) . '.test', 'a@' . str_repeat( 'b', 64 ) . '.test',
	'a@' . str_repeat( 'b.', 130 ) . 'test', str_repeat( 'a', 60 ) . '@' . str_repeat( 'b', 60 ) . '.' . str_repeat( 'c', 60 ) . '.' . str_repeat( 'd', 60 ) . '.' . str_repeat( 'e', 60 ) . '.test',
	"a\n@example.test", "a@example.test\n", 'a@exa_mple.test', 'é@example.test', 'a@例え.test', '', '@', 'a@',
	'a"b"@example.test', '"""@example.test', '"\\\\"@example.test', 'a!#$%&\'*+/=?^_`{|}~-@example.test',
	'a(b)@example.test', 'a@b..test', 'a@.b.test', 'a@b.test.', '"' . str_repeat( 'a', 70 ) . '"@example.test',
);
foreach ( $emails as $email ) {
	$emit( 'email', array( 'in' => $email, 'ok' => false !== filter_var( $email, FILTER_VALIDATE_EMAIL ) ) );
}

for ( $code = 100; $code < 600; $code++ ) {
	$desc = get_status_header_desc( $code );
	if ( '' !== $desc ) {
		$emit( 'status', array( 'code' => $code, 'desc' => $desc ) );
	}
}

$homes = array( 'http://wp.test', 'http://10.0.0.5:8081', 'https://192.168.1.2' );
$urls  = array(
	'http://11.200.0.10/x', 'https://11.200.0.10/x', 'ftp://11.200.0.10/', 'http://11.200.0.10:8080/', 'http://11.200.0.10:8081/',
	'http://11.200.0.10:443/', 'http://11.200.0.10:0/', 'http://11.200.0.10:22/', 'http://user:pw@11.200.0.10/', 'http://user@11.200.0.10/',
	'http://127.0.0.1/', 'http://10.1.2.3/', 'http://172.16.0.1/', 'http://172.31.255.255/', 'http://172.32.0.1/', 'http://192.168.0.1/',
	'http://169.254.1.1/', 'http://0.0.0.0/', 'http://100.64.0.1/', 'http://198.18.0.1/', 'http://224.0.0.1/', 'http://255.255.255.255/',
	'http://10.0.0.5:8081/', 'http://10.0.0.5/', 'https://192.168.1.2/', 'http://192.168.1.2:8080/', 'http://11.200.0.10./', 'http://.11.200.0.10/',
	'http:///x', 'http://', 'x', '', 'http://[::1]/', 'http://11.200.0.10#frag', 'http://11.200.0.10?q', 'HTTP://11.200.0.10/',
	'http://011.200.0.10/', 'http://11.200.0.10:80/', 'http://11.200.0.10:/',
);
foreach ( $homes as $home ) {
	$use = static fn () => $home;
	add_filter( 'pre_option_home', $use );
	foreach ( $urls as $url ) {
		$emit( 'validurl', array( 'url' => $url, 'home' => $home, 'ok' => false !== wp_http_validate_url( $url ) ) );
	}
	remove_filter( 'pre_option_home', $use );
}

$queries = array(
	array( 'a' => 'b', 'c' => 'd e' ),
	array( 'q' => 'Ada "the first"', 'list' => array( 'x', 'y' ), 'nested' => array( 'a' => 'M', 'b' => array( 'c' => 1 ) ) ),
	array( 'none' => null, 't' => true, 'f' => false, 'n' => 12, 'x' => 1.5, 'e' => '' ),
	array( 'ñ' => '✓&=?#', '0' => 'zero', 5 => 'five' ),
	array(),
	array( 'a' => array() ),
);
$format_get = new ReflectionMethod( 'WpOrg\Requests\Transport\Curl', 'format_get' );
$format_get->setAccessible( true );
foreach ( $queries as $query ) {
	$emit( 'query', array( 'data' => (object) $query, 'query' => http_build_query( $query, '', '&' ) ) );
	foreach ( array( 'http://h.test/p', 'http://h.test/p?keep=1', 'http://h.test/p?keep=1#part', 'http://h.test/p#part', 'http://h.test/p?', 'http://h.test/p?0', 'http://h.test/p?a=1&a=2' ) as $url ) {
		$emit( 'formatget', array( 'url' => $url, 'data' => (object) $query, 'out' => $format_get->invoke( null, $url, $query ) ) );
	}
}

foreach ( array( 'Tom &amp; Jerry', '&lt;b&gt; &quot;q&quot; &#039;s&#039; &#39;t&#39; &#x27;u&#x27;', '&amp;amp; &#038; &#x26; &#0038;', 'no entities', '&copy; &eacute; &#8217;', '&lt', 'a&b', '&#60;&#062;&#x3c;&#x3E;' ) as $text ) {
	$emit( 'decode', array( 'in' => $text, 'out' => wp_specialchars_decode( $text, ENT_QUOTES ) ) );
}

// The host's functions inside the two sanitizers the port finishes itself.
$textareas = array(
	"plain\ntext", "  <b>bold</b> and <i>it</i>  ", "a < b > c", "1 < 2\n3 <\n4", "<script>x</script>y", "%41%4a%zz % 20 100%", "a  %41  b",
	"\t x \r\n y \0", "tag <a href=\"x\">link</a>", "<", "<<b>>", "unclosed <b", "\xff\xfe", "é ✓ <br/>", " %AB%cd ", "x\n<\ny",
	"<!-- c -->z", "a<b c=\">\">d",
);
foreach ( $textareas as $text ) {
	$checked = wp_check_invalid_utf8( $text );
	$strip   = array();
	if ( str_contains( $checked, '<' ) ) {
		$less = wp_pre_kses_less_than( $checked );
		$strip[ $less ] = wp_strip_all_tags( $less, false );
	}
	$emit( 'textarea', array( 'in64' => base64_encode( $text ), 'out' => sanitize_textarea_field( $text ), 'strip' => (object) $strip ) );
}
$urls = array(
	'http://hooks.test/a?x=1&y=2', 'hooks.test/a', 'javascript:alert(1)', 'http://hooks.test/b c\\d', "http://h.test/'q'", 'http://h.test/&amp;',
	'http://h.test/_____name_____', 'https://h.test/%20', '//h.test/x', '/relative', 'http://h.test/<b>', 'mailto:a@b.test', 'http://h.test/~38~38~',
	'', ' http://h.test/ ', 'http://h.test/a&#038;b', 'ftp://h.test/', 'http://h.test/ü',
);
foreach ( $urls as $url ) {
	$token = str_contains( $url, '&' ) ? str_replace( '&', '~38~38~', $url ) : $url;
	$emit( 'escurlraw', array( 'in' => $url, 'out' => esc_url_raw( $url ), 'esc' => array( $token => esc_url( $token ) ) ) );
}

// The requests and exceptions of pull_the_trigger(), and the mails.
$template = '[text* your-name] [email your-email] [checkbox fruits "apple" "pear"] [acceptance ok] [checkbox empty "x"] [text n]';
$form     = WPCF7_ContactForm::get_template();
$form->set_title( 'Golden' );
$props          = $form->get_properties();
$props['form']  = $template;
$form->set_properties( $props );
$form_id = $form->save();
$form    = wpcf7_contact_form( $form_id );
$data    = array(
	'your-name' => 'Ada "the first" <Lovelace>',
	'your-email' => 'ada@example.test',
	'fruits' => array( 'apple', 'pear' ),
	'ok' => '',
	'empty' => '',
	'n' => "line\r\nbreak\ttab\x7f",
	'map' => array( 'a' => 1, 'b' => 'two' ),
	'deep' => array( array( 'x' ) ),
	'num' => 12,
	'u' => 'ñ ✓',
);
$base = CFTZ_Module_CF7::get_form_properties( null );
$requests = array(
	'default' => array(),
	'put' => array( 'custom_method' => 'put' ),
	'head' => array( 'custom_method' => 'HEAD' ),
	'none' => array( 'custom_method' => null ),
	'headers' => array( 'custom_headers' => "X-Name: [your-name]\nX-Fruits: [fruits]\n X-N : [n]\nbroken\nX-Site: [_site_title]\nX-Missing: [missing]\nX-Map: [map]\nX-Two: a:b\nX-Num: [num]" ),
	'body' => array( 'custom_body' => '{"name": "[your-name]", "fruits": [fruits], "text": "[fruits]", "ok": [ok], "empty": [empty], "e": "[empty]", "map": [map], "mt": "[map]", "deep": [deep], "dt": "[deep]", "n": "[n]", "num": [num], "q": "say \"[u]\"", "x": "[your-email] [unknown]"}' ),
	'text body' => array( 'custom_body' => "Name: [your-name]\nFruits: [fruits]\n\"[fruits]\" [ok]" ),
	'escaped' => array( 'custom_body' => '{"a": "\\"[your-name]\\"", "b": "[[your-name]]", "c": "\\\\[n]"}' ),
	'get json' => array( 'custom_method' => 'GET', 'custom_body' => '{"q": "[your-name]", "list": [fruits], "nested": {"a": "[u]"}, "none": null, "t": true}' ),
	'get scalar' => array( 'custom_method' => 'GET', 'custom_body' => '"[your-name]"' ),
	'get text' => array( 'custom_method' => 'GET', 'custom_body' => 'plain [your-name]' ),
	'get default' => array( 'custom_method' => 'GET' ),
	'null body' => array( 'custom_body' => 'null' ),
);
$answers = array(
	'ok' => array( 'code' => 200, 'statuses' => array( 200, 201 ) ),
	'refused' => array( 'code' => 500, 'statuses' => array( 200 ) ),
	'loose' => array( 'code' => 201, 'statuses' => array( '201' ) ),
);
$sent = null;
add_filter(
	'ctz_post_request_args',
	function ( $args ) use ( &$sent ) {
		$sent = $args;
		return $args;
	},
	PHP_INT_MAX
);
$answer = null;
add_filter(
	'pre_http_request',
	function () use ( &$answer ) {
		return array(
			'headers' => new WpOrg\Requests\Utility\CaseInsensitiveDictionary( array( 'x-receiver' => 'kept' ) ),
			'body' => '{"received":true}',
			'response' => array( 'code' => $answer, 'message' => get_status_header_desc( $answer ) ),
			'cookies' => array(),
			'filename' => null,
		);
	}
);
$mails = array();
add_filter(
	'pre_wp_mail',
	function ( $null, $atts ) use ( &$mails ) {
		$mails[] = array( 'to' => $atts['to'], 'subject' => $atts['subject'], 'body' => $atts['message'] );
		return true;
	},
	10,
	2
);
foreach ( $requests as $name => $over ) {
	foreach ( $answers as $how => $a ) {
		$props_now = array_merge( $base, $over, array( 'accepted_statuses' => $a['statuses'] ) );
		$sent      = null;
		$answer    = $a['code'];
		$mails     = array();
		$failure   = null;
		try {
			$modules['zapier']->pull_the_trigger( $data, 'http://hooks.test/x?keep=1', $props_now, $form );
		} catch ( CFTZ_Exception $e ) {
			$error   = new ReflectionProperty( $e, 'error' );
			$error->setAccessible( true );
			$error   = $error->getValue( $e );
			$failure = array( 'code' => $error->get_error_code(), 'message' => $e->getMessage() );
			$call( $modules['cf7'], 'trigger_error_notification', array( 'ops@example.test', 'two@example.test' ), $form, 'http://hooks.test/x?keep=1', $e, $data );
		}
		$emit( 'request', array( 'name' => $name, 'answer' => $how, 'data' => $data, 'props' => $props_now, 'template' => $template, 'charset' => get_option( 'blog_charset' ), 'blogname' => get_bloginfo( 'name' ), 'form_id' => $form_id, 'args' => $sent, 'failure' => $failure, 'mails' => $mails ) );
	}
}

// The error mail of a failure that has no request: data the port cannot read.
$mails = array();
$error = new WP_Error();
$error->add( '0', 'Form data could not be encoded as JSON: Inf and NaN cannot be JSON encoded' );
$call( $modules['cf7'], 'trigger_error_notification', 'ops@example.test', $form, 'http://hooks.test/x', new CFTZ_Exception( $error ), $data );
$error = new WP_Error( 'http_request_failed', 'A valid URL was not provided.' );
$error->add_data( array( 'request' => array( 'method' => 'POST', 'headers' => array( 'Authorization' => 'x', 'X-API-KEY' => 'y', 'Cookie' => 'z', 'Api-Key' => 'k', 'X-Auth-Token' => 't', 'X-Other' => 'o' ), 'body' => '{"a":1}' ) ) );
$call( $modules['cf7'], 'trigger_error_notification', array( 'ops@example.test' ), $form, 'http://hooks.test/y', new CFTZ_Exception( $error ), $data );
update_option( 'blogname', 'Tom &amp; Jerry&#039;s <Site>' );
$call( $modules['cf7'], 'trigger_error_notification', array( 'ops@example.test' ), $form, 'http://hooks.test/z', new CFTZ_Exception( $error ), $data );
$emit( 'notify', array( 'form_id' => $form_id, 'mails' => $mails ) );

// The Webhook tab, as webhook_panel_html() prints it.
$panels = array(
	'defaults' => array( 'props' => null, 'admin' => true ),
	'saved' => array(
		'props' => array( 'activate' => '1', 'hook_url' => array( 'http://hooks.test/a?x=[your-name]', 'http://hooks.test/<b>"' ), 'send_mail' => '1', 'special_mail_tags' => "[_site_title site]\n[_raw_fruits]", 'custom_headers' => "X-A: \"q\" <b>\nX-B: 'r'", 'custom_method' => 'PUT', 'custom_body' => '{"name": "[your-name]", "site": "[site]", "f": [fruits]}', 'error_mails' => array( 'a@example.test', 'b@example.test' ), 'accepted_statuses' => array( 200, 201 ), 'files_send_content' => '1', 'add_to_library' => '1', 'delete_files_after' => '3' ),
		'admin' => true,
	),
	'text body' => array( 'props' => array( 'activate' => '1', 'hook_url' => array(), 'custom_body' => 'not json [your-name] </pre>' ), 'admin' => true ),
	'no url' => array( 'props' => array( 'activate' => '1', 'hook_url' => array() ), 'admin' => false ),
	'editor' => array( 'props' => array( 'activate' => '0', 'hook_url' => array( 'http://hooks.test/' ), 'delete_files_after' => '9', 'custom_method' => 'DELETE' ), 'admin' => false ),
	'no donation' => array( 'props' => array( 'custom_body' => '[1, "[your-name]", {"x": null}]', 'hook_url' => 'http://hooks.test/single' ), 'admin' => true, 'donate' => false ),
);
$editor = wp_insert_user( array( 'user_login' => 'golden-editor', 'user_pass' => wp_generate_password(), 'role' => 'editor', 'user_email' => 'golden-editor@example.test' ) );
foreach ( $panels as $name => $case ) {
	wp_set_current_user( $case['admin'] ? 1 : $editor );
	$hide = static fn () => true;
	if ( false === ( $case['donate'] ?? true ) ) {
		add_filter( 'ctz_remove_donation_alert', $hide );
	}
	$panel_form = $form;
	$id         = $form_id;
	if ( null === $case['props'] ) {
		$panel_form = WPCF7_ContactForm::get_template();
		$id         = 0;
	} else {
		$panel_props                = $panel_form->get_properties();
		$panel_props['ctz_zapier']  = array_merge( $base, $case['props'] );
		$panel_form->set_properties( $panel_props );
	}
	wp_scripts()->remove( 'ctz-admin-script' );
	wp_register_script( 'ctz-admin-script', 'x.js' );
	ob_start();
	$modules['cf7']->webhook_panel_html( $panel_form );
	$html = ob_get_clean();
	remove_filter( 'ctz_remove_donation_alert', $hide );
	$emit(
		'panel',
		array(
			'name' => $name,
			'props' => null === $case['props'] ? null : array_merge( $base, $case['props'] ),
			'template' => $panel_form->prop( 'form' ),
			'id' => $id,
			'admin' => $case['admin'],
			'donate' => $case['donate'] ?? true,
			'nonce' => wp_create_nonce( 'ctz_delete_uploads_' . $id ),
			'admin_email' => get_option( 'admin_email' ),
			'html' => $html,
			'inline' => wp_scripts()->get_data( 'ctz-admin-script', 'before' ),
		)
	);
}

$wpdb->query( 'ROLLBACK' );
