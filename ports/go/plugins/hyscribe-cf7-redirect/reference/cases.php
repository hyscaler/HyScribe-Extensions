<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Redirection for Contact Form 7's goldens, one JSON object a line into
// tests/golden/cases.jsonl. For each submission case: the case's actions
// saved as Redirection saves them, as its query finds them with their
// meta, the form and submission the port is given, the feedback response
// before and after Redirection's filter, and the host's answers the port
// asks for. For each shortcode case: its attributes, $_GET, the output
// over HTTP and the host's answers. Everything it saves is deleted after.
// With `setup` as its argument it only saves the pages and the form, for
// e2e.sh, and prints their IDs.

require '/var/www/html/wp-load.php';

const LOG = '/tmp/cf7r-golden/log.jsonl';
$json = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$fields = array( 'action_type', 'action_status', 'wpcf7_id', 'wpcf7_rule_id', 'page_id', 'external_url', 'use_external_url', 'url_encode', 'delay_redirect_seconds', 'redirect_as_x_form_encoded_url', 'http_build_query', 'http_build_query_selectively', 'http_build_query_selectively_fields', 'after_sent_script', 'open_in_new_tab' );

$made = array();
$page = static function ( $title ) use ( &$made ) {
	$id     = wp_insert_post( array( 'post_type' => 'page', 'post_status' => 'publish', 'post_title' => $title ) );
	$made[] = $id;
	return $id;
};
$thanks = $page( 'Thanks' );
$other  = $page( 'Other thanks' );

$form_text = <<<'FORM'
[text* your-name] [email* your-email] [text your-subject]
[checkbox fruits "Apple" "Pear"] [select menu "One|one@example.com" "Two"]
[submit "Send"]
FORM;
$form = WPCF7_ContactForm::get_template( array( 'title' => 'Golden redirect' ) );
$form->set_properties(
	array(
		'form' => $form_text,
		'mail' => array(
			'subject'            => 'From [your-name]',
			'sender'             => '[_site_title] <wordpress@default-install.test>',
			'body'               => '[your-subject]',
			'recipient'          => '[_site_admin_email]',
			'additional_headers' => '',
			'attachments'        => '',
			'use_html'           => 0,
			'exclude_blank'      => 0,
		),
	)
);
$form_id = $form->save();
$made[]  = $form_id;
if ( 'setup' === ( $argv[1] ?? '' ) ) {
	echo $json( array( 'pages' => array( $thanks, $other ), 'form' => $form_id ) ), "\n";
	exit;
}

$base = array( 'your-name' => 'Ann Lee', 'your-email' => 'ann@example.com', 'your-subject' => 'a&b=c d/é', 'fruits' => array( 'Apple', 'Pear' ), 'menu' => 'One' );
$redirect = static fn ( $meta ) => array( 'action_type' => 'redirect' ) + $meta;
// A honeypot action with its field names saved, as its first page view saves them.
$trap = array( 'action_type' => 'honeypot', 'honeypot_names' => array( 'zuxeke', 'bodagi' ) );
$cases = array(
	'none' => array( array(), $base ),
	'page' => array( array( $redirect( array( 'page_id' => $thanks ) ) ), $base ),
	'page-options' => array( array( $redirect( array( 'page_id' => (string) $thanks, 'delay_redirect_seconds' => '3s', 'open_in_new_tab' => 'on', 'after_sent_script' => 'console.log("sent")' ) ) ), $base ),
	'page-missing' => array( array( $redirect( array( 'page_id' => '999999' ) ) ), $base ),
	'url-tags' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => 'https://example.com/thanks?name=[your-name]&f=[fruits]&m=[menu]', 'delay_redirect_seconds' => '0' ) ) ), $base ),
	'url-brackets' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => "https://example.com/?a=[[your-name]]&b=[[your-name]&c=[your-name]]&d=[nope]&e=[your-name \"v\" 'w']&f=[ menu\t]&g=[[nope]]&h=[\nmenu]", 'delay_redirect_seconds' => 'abc' ) ) ), array( 'your-name' => '  Bo [x] ' ) + $base ),
	'url-special' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => '[_site_url]/thanks' ) ), $redirect( array( 'page_id' => $thanks ) ) ), $base ),
	'url-relative' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => '/thanks/?t=10:30' ) ) ), $base ),
	'url-query-all' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => 'https://example.com/go', 'http_build_query' => 'on', 'url_encode' => 'on' ) ) ), $base ),
	'url-query-raw' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => 'https://example.com/go#top', 'http_build_query' => 'on' ) ) ), $base ),
	'url-query-some' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => 'https://example.com/go?x=1', 'http_build_query_selectively' => 'on', 'http_build_query_selectively_fields' => 'your-name, missing ,fruits' ) ) ), $base ),
	'form-all' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => 'https://example.com/pay?sum=5&qty=3&a.b=1&c[d]=2&+lead=x&e[f=y&[g]=z', 'redirect_as_x_form_encoded_url' => 'on', 'http_build_query' => 'on' ) ) ), $base ),
	'form-some' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => 'https://example.com/pay?sum=2.5&qty=4', 'redirect_as_x_form_encoded_url' => '1', 'http_build_query_selectively' => 'on', 'http_build_query_selectively_fields' => 'your-subject,fruits' ) ) ), $base ),
	'form-plain' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => 'https://example.com/pay?sum=7&qty=1x', 'redirect_as_x_form_encoded_url' => 'on' ) ) ), $base ),
	'scheme-refused' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => 'javascript:alert(1)' ) ) ), $base ),
	'scheme-from-tag' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => '[your-subject]' ) ) ), array( 'your-subject' => ' JavaScript:alert(1)' ) + $base ),
	'scheme-upper' => array( array( $redirect( array( 'use_external_url' => 'on', 'external_url' => "HT\tTPS://example.com/[your-subject]" ) ) ), $base ),
	'url-off' => array( array( $redirect( array( 'use_external_url' => '', 'external_url' => 'https://example.com/', 'page_id' => $other ) ) ), $base ),
	'honeypot' => array( array( array( 'action_type' => 'honeypot' ), $redirect( array( 'page_id' => $thanks ) ) ), $base ),
	'types' => array( array( array( 'action_type' => 'Redirect', 'page_id' => $thanks ), array( 'action_type' => 'no such', 'page_id' => $thanks ), array( 'action_type' => 'send_to_api' ), $redirect( array( 'page_id' => $other ) ) ), $base ),
	'inactive' => array( array( $redirect( array( 'page_id' => $thanks, 'action_status' => 'off' ) ), $redirect( array( 'page_id' => $other, 'wpcf7_rule_id' => 'other' ) ) ), $base ),
	'invalid' => array( array( $redirect( array( 'page_id' => $thanks ) ) ), array( 'your-email' => 'not an email' ) + $base ),
	'honeypot-empty' => array( array( $trap, $redirect( array( 'page_id' => $thanks ) ) ), array( 'zuxeke' => '', 'bodagi' => '' ) + $base ),
	'honeypot-filled' => array( array( $trap, $redirect( array( 'page_id' => $thanks ) ) ), array( 'zuxeke' => '', 'bodagi' => 'I am a bot' ) + $base ),
	'honeypot-both' => array( array( $trap, $redirect( array( 'page_id' => $thanks ) ) ), array( 'zuxeke' => 'x', 'bodagi' => 'y', 'your-email' => 'not an email' ) + $base ),
	'honeypot-one' => array( array( array( 'action_type' => 'honeypot', 'honeypot_names' => array( 'kivapo' ) ) ), array( 'kivapo' => '0' ) + $base ),
	'honeypot-off' => array( array( array( 'action_status' => 'off' ) + $trap ), array( 'zuxeke' => 'x', 'bodagi' => 'y' ) + $base ),
	'honeypot-two' => array( array( $trap, array( 'action_type' => 'honeypot', 'honeypot_names' => array( 'kivapo' ) ) ), array( 'zuxeke' => '', 'bodagi' => '', 'kivapo' => 'z' ) + $base ),
);
$many = array();
for ( $i = 0; $i < 12; $i++ ) {
	$many[] = $redirect( array( 'page_id' => $i % 2 ? $thanks : $other, 'delay_redirect_seconds' => (string) $i ) );
}
$cases['order'] = array( $many, $base );

@mkdir( dirname( LOG ), 0777, true );
chmod( dirname( LOG ), 0777 );
$query = static function () use ( $form_id, $fields ) {
	$found = array();
	foreach ( wpcf7r_get_actions( 'wpcf7r_action', -1, $form_id, 'default', array(), true ) as $post ) {
		$custom = get_post_custom( $post->ID );
		$meta   = array();
		foreach ( $fields as $key ) {
			if ( isset( $custom[ $key ][0] ) ) {
				$meta[ $key ] = $custom[ $key ][0];
			}
		}
		$entry = array( 'id' => $post->ID, 'title' => $post->post_title, 'fields' => $meta );
		$names = get_post_meta( $post->ID, 'honeypot_names', true );
		if ( $names ) {
			$entry['honeypot_names'] = $names;
		}
		$found[] = $entry;
	}
	return $found;
};
foreach ( $cases as $name => list( $actions, $posted ) ) {
	$ids = array();
	foreach ( $actions as $order => $meta ) {
		$id    = wp_insert_post( array( 'post_type' => 'wpcf7r_action', 'post_status' => 'private', 'post_title' => "Action $order", 'menu_order' => $order ) );
		$ids[] = $id;
		$meta += array( 'action_status' => 'on', 'wpcf7_id' => $form_id, 'wpcf7_rule_id' => 'default' );
		foreach ( $meta as $key => $value ) {
			update_post_meta( $id, $key, $value );
		}
	}
	$found = $query();
	$post  = array( '_wpcf7' => $form_id, '_wpcf7_version' => WPCF7_VERSION, '_wpcf7_locale' => 'en_US', '_wpcf7_unit_tag' => "wpcf7-f$form_id-o1", '_wpcf7_container_post' => '0', '_wpcf7_posted_data_hash' => '' );
	foreach ( $posted as $key => $value ) {
		if ( is_array( $value ) ) {
			foreach ( $value as $n => $item ) {
				$post[ "{$key}[$n]" ] = $item;
			}
		} else {
			$post[ $key ] = $value;
		}
	}
	@unlink( LOG );
	$curl = curl_init( "http://127.0.0.1/?rest_route=/contact-form-7/v1/contact-forms/$form_id/feedback" );
	curl_setopt_array( $curl, array( CURLOPT_POST => true, CURLOPT_POSTFIELDS => $post, CURLOPT_USERAGENT => 'golden', CURLOPT_RETURNTRANSFER => true ) );
	$body = curl_exec( $curl );
	$log  = array();
	foreach ( file_exists( LOG ) ? file( LOG, FILE_IGNORE_NEW_LINES ) : array() as $line ) {
		$log += json_decode( $line, true );
	}
	$host = array();
	foreach ( $found as $action ) {
		if ( isset( $action['fields']['page_id'] ) ) {
			$host[ 'get_permalink:' . (int) $action['fields']['page_id'] ] = get_permalink( (int) $action['fields']['page_id'] );
		}
	}
	$line = array(
		'kind'       => 'submit',
		'name'       => $name,
		'post'       => $post,
		'actions'    => $found,
		'form'       => $log['form'] ?? null,
		'submission' => $log['submission'] ?? null,
		'before'     => $log['before'] ?? null,
		'after'      => $log['after'] ?? null,
		'properties_before' => $log['properties_before'] ?? null,
		'properties_after'  => $log['properties_after'] ?? null,
		'invalid_before'    => $log['invalid_before'] ?? null,
		'invalid_after'     => $log['invalid_after'] ?? null,
		'answer'     => json_decode( $body, true ),
		'host'       => $host,
	);
	echo $json( $line ), "\n";
	foreach ( $ids as $id ) {
		wp_delete_post( $id, true );
	}
}

// The page of the form, its honeypot fields and the footer's styles,
// with the honeypot actions saved and their names, and the footer of a
// page without the form.
$form_page = wp_insert_post( array( 'post_type' => 'page', 'post_status' => 'publish', 'post_title' => 'The form', 'post_content' => "[contact-form-7 id=\"$form_id\"]" ) );
$made[]    = $form_page;
$views     = array(
	'two' => array( $trap, array( 'action_type' => 'honeypot', 'honeypot_names' => array( 'kivapo' ) ), $redirect( array( 'page_id' => $thanks ) ) ),
	'off' => array( array( 'action_status' => 'off' ) + $trap ),
	'none' => array(),
);
foreach ( $views as $name => $actions ) {
	$ids = array();
	foreach ( $actions as $order => $meta ) {
		$id    = wp_insert_post( array( 'post_type' => 'wpcf7r_action', 'post_status' => 'private', 'post_title' => "Action $order", 'menu_order' => $order ) );
		$ids[] = $id;
		$meta += array( 'action_status' => 'on', 'wpcf7_id' => $form_id, 'wpcf7_rule_id' => 'default' );
		foreach ( $meta as $key => $value ) {
			update_post_meta( $id, $key, $value );
		}
	}
	$found = $query();
	@unlink( LOG );
	$curl = curl_init( "http://127.0.0.1/?page_id=$form_page" );
	curl_setopt_array( $curl, array( CURLOPT_RETURNTRANSFER => true, CURLOPT_USERAGENT => 'golden', CURLOPT_HTTPHEADER => array( 'Host: 127.0.0.1:8081' ) ) );
	$body = curl_exec( $curl );
	$log  = array();
	foreach ( file_exists( LOG ) ? file( LOG, FILE_IGNORE_NEW_LINES ) : array() as $line ) {
		$log += json_decode( $line, true );
	}
	preg_match( '#<form .*?</form>#s', $body, $form_html );
	preg_match_all( '#<style>\.[a-z]+\{[^<]*</style>#', $body, $styles );
	echo $json(
		array(
			'kind'              => 'page',
			'name'              => $name,
			'actions'           => $found,
			'properties_before' => $log['properties_before'] ?? null,
			'properties_after'  => $log['properties_after'] ?? null,
			'form_html'         => $form_html[0] ?? '',
			'styles'            => $styles[0],
		)
	), "\n";
	foreach ( $ids as $id ) {
		wp_delete_post( $id, true );
	}
}

$shortcodes = array(
	array( '[get_param param="who"]', array( 'who' => 'Ann <b>Lee</b> & "co" \'x\'' ) ),
	array( '[wpcf7r_posted_param param=who]', array( 'who' => 'O\'Brien\\' ) ),
	array( '[get_param param="who"]', array( 'who' => '0' ) ),
	array( '[get_param param="who"]', array() ),
	array( '[get_param]', array( '' => 'x' ) ),
	array( '[get_param param="list"]', array( 'list' => array( 'a', 'b' ) ) ),
	array( '[get_param PARAM="who"]', array( 'who' => 'upper' ) ),
	array( '[qs_date]', array() ),
	array( '[qs_date format="Y-m-d"]', array() ),
	array( '[qs_date format="<b>Y</b> \\T D"]', array() ),
	array( '[qs_date format="mysql"]', array() ),
);
foreach ( $shortcodes as list( $code, $get ) ) {
	$url  = add_query_arg( 'cf7r_golden', rawurlencode( $code ), 'http://127.0.0.1/' );
	$url .= $get ? '&' . http_build_query( $get ) : '';
	$curl = curl_init( $url );
	curl_setopt_array( $curl, array( CURLOPT_RETURNTRANSFER => true ) );
	list( $out, $time ) = explode( "\n", curl_exec( $curl ) );
	preg_match( '/^\[\w+\s*(.*)\]$/s', $code, $m );
	$atts   = shortcode_parse_atts( $m[1] );
	$host   = array();
	$param  = is_array( $atts ) && isset( $atts['param'] ) ? $atts['param'] : '';
	if ( isset( $get[ $param ] ) && is_string( $get[ $param ] ) && '' !== $param ) {
		$host[ 'wp_kses:' . wp_slash( $get[ $param ] ) ] = wp_kses( wp_slash( $get[ $param ] ), array( '' ) );
	}
	$format = is_array( $atts ) && isset( $atts['format'] ) ? $atts['format'] : 'Ydm';
	$clean  = sanitize_text_field( $format );
	$host[ 'sanitize_text_field:' . $format ] = $clean;
	$host[ 'gmdate:' . $clean ]               = gmdate( $clean, (int) $time );
	parse_str( $get ? http_build_query( $get ) : '', $parsed );
	echo $json( array( 'kind' => 'shortcode', 'code' => $code, 'atts' => $atts, 'get' => (object) $parsed, 'out' => $out, 'host' => $host ) ), "\n";
}

@unlink( LOG );
foreach ( $made as $id ) {
	wp_delete_post( $id, true );
}
