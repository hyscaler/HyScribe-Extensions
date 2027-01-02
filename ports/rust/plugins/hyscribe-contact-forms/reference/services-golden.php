<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// reCAPTCHA v3 and Turnstile on the front end, into
// tests/golden/services.tsv, over states of the `wpcf7` option this run
// commits in turn and puts back after (the services read it as they load):
// `state` rows (name, the option as JSON), `form` rows of the forms it
// saves for the run and deletes after (key, ID, properties as JSON hex) and
// `option` rows of the site's options the mail reads, then for
// each state and variant of filters, in a PHP process of its own, `scripts` rows (state, variant,
// then hex JSON of the service scripts as wp_enqueue_scripts leaves them:
// registered, enqueued and inline, and the script tags printed in the head
// and the footer) and `page` rows (state, variant, form key, the markup
// do_shortcode() prints for a visitor, hex); last `submit` rows of
// submissions sent over HTTP to the feedback route as the front end script
// sends them: state, form key, user agent, fields as JSON, status, answer
// as JSON, the verify requests oracle.php's test server answered as JSON,
// the hooks its services add-on logged as JSON, the mail sent as JSON and
// what wp_hash() signed as JSON, texts in hex. The keys are test values and no request leaves the
// container: oracle.php answers the verify services.

const VERIFY_LOG = '/tmp/cf7-golden/verify.log';
const HOOKS_LOG = '/tmp/cf7-golden/hooks.log';
const MAIL_LOG = '/tmp/cf7-golden/mail.log';
const HASH_LOG = '/tmp/cf7-golden/hash.log';

function cf7_services_states() {
	$recaptcha = array( 'test-recaptcha-site-key' => 'test-recaptcha-secret-key-0123' );
	$turnstile = array( 'test-turnstile-site-key' => 'test-turnstile-secret-key-4567' );
	return array(
		'none' => array(),
		'recaptcha' => array( 'recaptcha' => $recaptcha ),
		'turnstile' => array( 'turnstile' => $turnstile ),
		'both' => array( 'recaptcha' => $recaptcha, 'turnstile' => $turnstile ),
		'odd' => array( 'recaptcha' => array( 'test site&key="x"' => 'test-secret' ), 'turnstile' => array( 'test site&key="y"' => 'test-secret' ) ),
	);
}

function cf7_services_json( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
}

// The forms of the run, by key: the default template with what comes
// before it.
function cf7_services_forms() {
	return array(
		'plain' => '',
		'turnstile' => "[turnstile action:login appearance:interaction-only size:compact theme:dark language:pt-br tabindex:-3]\n",
		'turnstile-odd' => "<p>[turnstile action:no!valid appearance:never size:flexible theme:auto language:english tabindex:x]</p>\n",
		'turnstile-twice' => "[turnstile theme:light]\n[turnstile theme:dark]\n",
		'turnstile-escaped' => "[[turnstile]]\n",
		'recaptcha' => "<p>[recaptcha]</p>\n[recaptcha size:compact]\n",
	);
}

// A front end variant's filters, by name.
function cf7_services_variants() {
	return array(
		'default' => array(),
		'actions' => array( 'wpcf7_recaptcha_actions' => array( 'homepage' => 'home/page', 'contactform' => 'contact', 'extra' => array( 1, true, null ) ) ),
		'global' => array( 'wpcf7_recaptcha_sitekey' => 'test-global-site-key', 'wpcf7_recaptcha_secret' => 'test-global-secret' ),
		'global-half' => array( 'wpcf7_recaptcha_sitekey' => 'test-global-site-key' ),
		'turnstile-filtered' => array( 'wpcf7_turnstile_sitekey' => 'test-filtered-site-key', 'wpcf7_turnstile_secret' => 'test-filtered-secret' ),
		'turnstile-no-secret' => array( 'wpcf7_turnstile_secret' => '' ),
		'no-js' => array( 'wpcf7_load_js' => false ),
	);
}

// One state's front end under a variant's filters, in this process,
// whose filters were added before WordPress loaded, as a plugin's are.
function cf7_services_front( $state, $variant ) {
	$ids = array_map( 'intval', explode( ',', (string) get_option( 'cf7_services_forms' ) ) );
	$keys = array_keys( cf7_services_forms() );
	$handles = array( 'google-recaptcha', 'wpcf7-recaptcha', 'cloudflare-turnstile' );
	$printed = static function ( $hook ) {
		ob_start();
		do_action( $hook );
		return ob_get_clean();
	};
	$tags = static function ( $html ) {
		preg_match_all( '#<script\b[^>]*\bid=[\'"](google-recaptcha|wpcf7-recaptcha|cloudflare-turnstile)-js(-before|-after)?[\'"][^>]*>.*?</script>\n#s', $html, $found );
		return implode( '', $found[0] );
	};
	// wp_head enqueues on wp_enqueue_scripts first.
	$head = $tags( $printed( 'wp_head' ) );
	$footer = $tags( $printed( 'wp_footer' ) );
	$scripts = wp_scripts();
	$out = array( 'registered' => array(), 'enqueued' => array(), 'inline' => array() );
	foreach ( $handles as $handle ) {
		$dependency = $scripts->registered[ $handle ] ?? null;
		if ( ! $dependency ) {
			continue;
		}
		$out['registered'][ $handle ] = array(
			'src' => $dependency->src,
			'deps' => $dependency->deps,
			'ver' => $dependency->ver,
			'footer' => 1 === $scripts->get_data( $handle, 'group' ),
			'strategy' => (string) $scripts->get_data( $handle, 'strategy' ),
		);
		foreach ( array( 'before', 'after' ) as $position ) {
			$inline = $scripts->get_data( $handle, $position );
			if ( is_array( $inline ) && array_filter( $inline ) ) {
				$out['inline'][ "$handle-$position" ] = implode( "\n", array_filter( $inline ) );
			}
		}
	}
	$out['enqueued'] = array_values( array_filter( $scripts->queue, static fn ( $handle ) => in_array( $handle, $handles, true ) ) );
	$out['head'] = $head;
	$out['footer'] = $footer;
	echo "scripts\t$state\t$variant\t", bin2hex( cf7_services_json( $out ) ), "\n";
	if ( ! in_array( $variant, array( 'default', 'turnstile-filtered', 'global' ), true ) ) {
		return;
	}
	foreach ( $keys as $at => $key ) {
		$GLOBALS['wp_query']->in_the_loop = false;
		$GLOBALS['post'] = null;
		echo "page\t$state\t$variant\t$key\t", bin2hex( do_shortcode( '[contact-form-7 id="' . $ids[ $at ] . '"]' ) ), "\n";
	}
}

// Submissions of one state over HTTP: state, form key, agent and fields.
function cf7_services_cases() {
	$default = array( 'your-name' => 'Ann', 'your-email' => 'ann@example.com', 'your-subject' => 'Hello', 'your-message' => 'Hi there' );
	$ua = 'Mozilla/5.0 (golden)';
	$r = static fn ( $token, $more = array() ) => $more + array( '_wpcf7_recaptcha_response' => $token ) + $default;
	$t = static fn ( $token, $more = array() ) => $more + array( '_wpcf7_turnstile_response' => $token ) + $default;
	return array(
		array( 'none', 'plain', $ua, $r( 'pass' ) + $t( 'pass' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'pass' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'low' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'equal' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'strscore' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'noscore' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'http-500' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'wp-error' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'bad-json' ) ),
		array( 'recaptcha', 'plain', $ua, $r( '' ) ),
		array( 'recaptcha', 'plain', $ua, $default ),
		array( 'recaptcha', 'plain', $ua, $r( " \u{3000}pass\0 " ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'other token &=+' ) ),
		array( 'recaptcha', 'plain', $ua, $r( '0' ) ),
		array( 'recaptcha', 'plain', 'x', $r( 'pass' ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'pass', array( 'your-subject' => 'addon-threshold' ) ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'low', array( 'your-subject' => 'addon-human' ) ) ),
		array( 'recaptcha', 'plain', $ua, $r( 'pass', array( 'your-email' => 'not-an-email' ) ) ),
		array( 'recaptcha', 'recaptcha', $ua, $r( 'pass' ) ),
		array( 'turnstile', 'plain', $ua, $t( 'pass' ) ),
		array( 'turnstile', 'turnstile', $ua, $t( 'pass' ) ),
		array( 'turnstile', 'plain', $ua, $t( 'low' ) ),
		array( 'turnstile', 'plain', $ua, $t( 'strsuccess' ) ),
		array( 'turnstile', 'plain', $ua, $t( 'http-500' ) ),
		array( 'turnstile', 'plain', $ua, $t( 'wp-error' ) ),
		array( 'turnstile', 'plain', $ua, $t( '' ) ),
		array( 'turnstile', 'plain', $ua, $default ),
		array( 'turnstile', 'plain', 'x', $t( 'pass' ) ),
		array( 'both', 'plain', $ua, $r( 'pass' ) + $t( 'pass' ) ),
		array( 'both', 'plain', $ua, $r( 'low' ) + $t( 'pass' ) ),
		array( 'both', 'plain', $ua, $r( 'pass' ) + $t( 'low' ) ),
		array( 'both', 'plain', $ua, $r( '' ) + $t( '' ) ),
		array( 'odd', 'plain', $ua, $r( 'pass' ) + $t( 'pass' ) ),
	);
}

function cf7_services_submit( $state, $ids ) {
	$keys = array_keys( cf7_services_forms() );
	foreach ( cf7_services_cases() as list( $at_state, $key, $agent, $fields ) ) {
		if ( $at_state !== $state ) {
			continue;
		}
		$id = $ids[ array_search( $key, $keys, true ) ];
		$post = array( '_wpcf7' => $id, '_wpcf7_version' => WPCF7_VERSION, '_wpcf7_locale' => 'en_US', '_wpcf7_unit_tag' => "wpcf7-f$id-o1", '_wpcf7_container_post' => '0', '_wpcf7_posted_data_hash' => '' ) + $fields;
		foreach ( array( VERIFY_LOG, HOOKS_LOG, MAIL_LOG, HASH_LOG ) as $log ) {
			@unlink( $log );
		}
		$curl = curl_init( "http://127.0.0.1/?rest_route=/contact-form-7/v1/contact-forms/$id/feedback" );
		curl_setopt_array( $curl, array( CURLOPT_POST => true, CURLOPT_POSTFIELDS => $post, CURLOPT_USERAGENT => $agent, CURLOPT_RETURNTRANSFER => true ) );
		$body = curl_exec( $curl );
		$status = curl_getinfo( $curl, CURLINFO_RESPONSE_CODE );
		$read = static fn ( $log ) => file_exists( $log ) ? array_map( static fn ( $line ) => json_decode( $line, true ), file( $log, FILE_IGNORE_NEW_LINES ) ) : array();
		echo "submit\t$state\t$key\t", bin2hex( $agent ), "\t", bin2hex( cf7_services_json( $post ) ), "\t", $status, "\t",
			bin2hex( cf7_services_json( json_decode( $body, true ) ?? $body ) ), "\t", bin2hex( cf7_services_json( $read( VERIFY_LOG ) ) ), "\t",
			bin2hex( cf7_services_json( $read( HOOKS_LOG ) ) ), "\t", bin2hex( cf7_services_json( $read( MAIL_LOG ) ) ), "\t",
			bin2hex( cf7_services_json( $read( HASH_LOG ) ) ), "\n";
	}
}

if ( 'front' === ( $argv[1] ?? '' ) ) {
	$_SERVER['REQUEST_URI'] = '/?page_id=2';
	$wp_filter = array();
	foreach ( cf7_services_variants()[ $argv[3] ] as $hook => $value ) {
		$wp_filter[ $hook ][99]['cf7_services'] = array(
			'function' => static fn () => $value,
			'accepted_args' => 1,
		);
	}
	require '/var/www/html/wp-load.php';
	cf7_services_front( $argv[2], $argv[3] );
	return;
}

require '/var/www/html/wp-load.php';
$original = get_option( 'wpcf7' );
$base = array_merge( false === $original ? array() : (array) $original, array( 'version' => WPCF7_VERSION ) );
$ids = array();
foreach ( cf7_services_forms() as $key => $before ) {
	$contact_form = WPCF7_ContactForm::get_template( array( 'title' => "Golden services $key", 'locale' => 'en_US' ) );
	$contact_form->set_properties( array( 'form' => $before . $contact_form->prop( 'form' ) ) );
	$ids[] = $contact_form->save();
	$form = wpcf7_contact_form( end( $ids ) );
	echo "form\t$key\t", end( $ids ), "\t", bin2hex( cf7_services_json( array(
		'title' => $form->title(),
		'form' => $form->prop( 'form' ),
		'mail' => $form->prop( 'mail' ),
		'mail_2' => $form->prop( 'mail_2' ),
		'messages' => $form->prop( 'messages' ),
		'additional_settings' => $form->prop( 'additional_settings' ),
	) ) ), "\n";
}
foreach ( array( 'blogname', 'blogdescription', 'home', 'admin_email' ) as $name ) {
	echo "option\t$name\t", bin2hex( get_option( $name ) ), "\n";
}
update_option( 'cf7_services_forms', implode( ',', $ids ) );
@mkdir( dirname( VERIFY_LOG ), 0777, true );
chmod( dirname( VERIFY_LOG ), 0777 );
foreach ( cf7_services_states() as $state => $entries ) {
	$option = array_merge( $base, $entries );
	echo "state\t$state\t", bin2hex( cf7_services_json( $option ) ), "\n";
	update_option( 'wpcf7', $option );
	foreach ( array_keys( cf7_services_variants() ) as $variant ) {
		passthru( 'php ' . escapeshellarg( $argv[0] ) . ' front ' . escapeshellarg( $state ) . ' ' . escapeshellarg( $variant ) );
	}
	cf7_services_submit( $state, $ids );
}
foreach ( array( VERIFY_LOG, HOOKS_LOG, MAIL_LOG, HASH_LOG ) as $log ) {
	@unlink( $log );
}
false === $original ? delete_option( 'wpcf7' ) : update_option( 'wpcf7', $original );
foreach ( $ids as $id ) {
	wp_delete_post( $id, true );
}
delete_option( 'cf7_services_forms' );
