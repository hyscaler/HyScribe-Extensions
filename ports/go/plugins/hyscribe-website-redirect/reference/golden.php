<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records Simple Website Redirect 1.3.2's answers, run with the PHP CLI in a
// WordPress root that has the plugin in wp-content/plugins. Nothing is
// written: each case's options are given by `pre_option_*` filters, the
// request by $_SERVER, and the redirect is caught on `x_redirect_by`, after
// `wp_safe_redirect()` and `wp_redirect()` have checked and sanitized the
// location and before any header is sent. Prints JSON lines: one per
// request case ("redirect") and one per sanitized setting ("sanitize").

define( 'WP_USE_THEMES', false );
require getcwd() . '/wp-load.php';

if ( ! class_exists( 'SimpleWebsiteRedirect' ) ) {
	require_once WP_PLUGIN_DIR . '/simple-website-redirect/SimpleWebsiteRedirect.php';
	SimpleWebsiteRedirect::initialize();
}
if ( SimpleWebsiteRedirect::VERSION !== '1.3.2' ) {
	fwrite( STDERR, 'Simple Website Redirect ' . SimpleWebsiteRedirect::VERSION . " is not 1.3.2\n" );
	exit( 1 );
}

/** The redirect `wp_redirect()` was about to send. */
class Golden_Redirect extends Exception {
	public $location;
	public $status;
	public function __construct( $location, $status ) {
		parent::__construct( 'redirect' );
		$this->location = $location;
		$this->status   = $status;
	}
}

add_filter(
	'x_redirect_by',
	function ( $by, $status, $location ) {
		throw new Golden_Redirect( $location, $status );
	},
	PHP_INT_MAX,
	3
);

// The same site address whichever WordPress records the golden.
foreach ( array( 'home', 'siteurl' ) as $golden_option ) {
	add_filter(
		"pre_option_$golden_option",
		function () {
			return 'http://example.test:8090';
		}
	);
}

$home = home_url( '/' );
$site = wp_parse_url( $home );
$host = $site['host'] . ( isset( $site['port'] ) ? ':' . $site['port'] : '' );

$options = array( 'status', 'url', 'type', 'to_root', 'exclude_paths', 'exclude_query_params' );

// Each state: the six options as stored, by their names without the prefix.
$states = array(
	'off'           => array( 'status' => '', 'url' => 'https://example.com' ),
	'off-false'     => array( 'status' => 'false', 'url' => 'https://example.com' ),
	'off-zero'      => array( 'status' => '0', 'url' => 'https://example.com' ),
	'no-url'        => array( 'status' => '1', 'url' => '' ),
	'bad-url'       => array( 'status' => '1', 'url' => 'example.com' ),
	'js-url'        => array( 'status' => '1', 'url' => 'javascript://alert(1)' ),
	'basic'         => array( 'status' => '1', 'url' => 'https://example.com' ),
	'basic-302'     => array( 'status' => '1', 'url' => 'https://example.com', 'type' => '302' ),
	'type-307'      => array( 'status' => '1', 'url' => 'https://example.com', 'type' => '307' ),
	'status-true'   => array( 'status' => 'true', 'url' => 'https://example.com' ),
	'trailing'      => array( 'status' => '1', 'url' => 'https://example.com/' ),
	'base-path'     => array( 'status' => '1', 'url' => 'https://example.com/base?ignored=1#f' ),
	'to-root'       => array( 'status' => '1', 'url' => 'https://example.com/', 'to_root' => '1' ),
	'to-root-yes'   => array( 'status' => '1', 'url' => 'https://example.com/x', 'to_root' => 'yes' ),
	'excludes'      => array(
		'status'               => '1',
		'url'                  => 'https://example.com',
		'exclude_paths'        => '/contact-us,/about,/news/',
		'exclude_query_params' => 'utm_source,mode=app,mode[]',
	),
	'excludes-spaced' => array(
		'status'        => '1',
		'url'           => 'https://example.com',
		'exclude_paths' => '/contact-us, /about',
	),
	'query-quirks'  => array(
		'status'               => '1',
		'url'                  => 'https://example.com',
		'exclude_query_params' => '0,mode=app,mode=web,lang=0,page=other',
	),
	'on-site'       => array( 'status' => '1', 'url' => untrailingslashit( $home ) . '/new', 'type' => '302' ),
	'credentials'   => array( 'status' => '1', 'url' => 'https://user:pw@Example.com/p' ),
);

$uris = array(
	'/',
	'',
	'/news/india',
	'/news/india?page=2',
	'/a?x=1&y=two',
	'/some/page/',
	'/a%20b?q=a+b',
	'/x?q=%3Cscript%3E',
	'/wp-admin/edit.php',
	'/wp-login.php?action=lostpassword',
	'/wp-json/wp/v2/posts',
	'/wp-cron.php',
	'/admin',
	'/administrator',
	'/login',
	'/loginx',
	'/contact-us',
	'/contact-us/team',
	'/about',
	'/about/team',
	'/aboutus',
	'/news',
	'/news/x',
	'/newsletter',
	'/?rest_route=/wp/v2/posts',
	'/x?preview_id=4',
	'/?customize_changeset_uuid=a',
	'/?elementor-preview=9',
	'/?utm_source=x',
	'/?mode=app',
	'/?mode=web',
	'/?mode%5B%5D=app',
	'/?page=simple-website-redirect',
	'/?page=other',
	'/x#frag',
	'/?0=1',
	'/?lang=en',
	'/?a.b=1',
);

/** Gives the state's options, every other one empty, for the next case. */
function golden_options( array $state, array $options ) {
	foreach ( $options as $name ) {
		$value = isset( $state[ $name ] ) ? $state[ $name ] : '';
		remove_all_filters( "pre_option_simple_website_redirect_$name" );
		add_filter(
			"pre_option_simple_website_redirect_$name",
			function () use ( $value ) {
				return $value;
			}
		);
	}
}

$url_property = new ReflectionProperty( 'SimpleWebsiteRedirect', 'url' );
$url_property->setAccessible( true );

foreach ( $states as $state_name => $state ) {
	golden_options( $state, $options );
	foreach ( $uris as $uri ) {
		$_SERVER['HTTP_HOST']   = $host;
		$_SERVER['REQUEST_URI'] = $uri;
		$GLOBALS['pagenow']     = 'index.php';
		$url_property->setValue( null, new wpscholar\Url() );
		$row = array(
			'kind'     => 'redirect',
			'state'    => $state_name,
			'options'  => array_merge( array_fill_keys( $options, '' ), $state ),
			'uri'      => $uri,
			'home'     => $home,
			'redirect' => false,
			'location' => '',
			'status'   => 0,
		);
		// SimpleWebsiteRedirect::init(), without its CLI check.
		if ( SimpleWebsiteRedirect::redirects_are_enabled() && SimpleWebsiteRedirect::should_redirect() ) {
			$redirect_url = SimpleWebsiteRedirect::get_redirect_url();
			if ( $redirect_url ) {
				try {
					wp_safe_redirect( $redirect_url, SimpleWebsiteRedirect::get_redirect_type(), 'Simple Website Redirect ' . SimpleWebsiteRedirect::VERSION );
				} catch ( Golden_Redirect $sent ) {
					$row['redirect'] = true;
					$row['location'] = $sent->location;
					$row['status']   = $sent->status;
				}
			}
		}
		echo wp_json_encode( $row, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "\n";
	}
}

// The settings' sanitize callbacks, as `register_setting()` runs them, and
// the value `update_option()` stores: true as "1", false as "".
$sanitizers = array(
	'url'   => array( 'SimpleWebsiteRedirect', 'sanitize_redirect_url' ),
	'type'  => array( 'SimpleWebsiteRedirect', 'sanitize_redirect_type' ),
	'bool'  => 'wp_validate_boolean',
	'text'  => 'sanitize_text_field',
	'query' => array( 'SimpleWebsiteRedirect', 'sanitize_query_params' ),
);
$inputs     = array(
	'url'   => array( 'https://example.org/a?b=1', 'https://u@example.org:444/a?b=1', 'http://Example.COM', 'not a url', '', 'ftp://x.test/y', 'https://example.com/news/', '//example.com/x' ),
	'type'  => array( '301', '302', '307', '', 'abc', ' 302', '302.0', '-302' ),
	'bool'  => array( '1', '0', '', 'true', 'false', 'FALSE', 'yes', 'no', 'off' ),
	'text'  => array( " /a,\n<b>/c</b> ", '/x,  /y', "tab\tseparated", '<script>alert(1)</script>/z', '%20/a' ),
	'query' => array( 'utm source, mode=app!,,x[]', 'a=1,b', '', ',,', 'a=b=c', ' fl_builder , elementor-preview ' ),
);
// Generated inputs, the same on every run, from the characters those
// callbacks treat specially.
mt_srand( 1767225600 );
$alphabet = array( '<', '>', '/', ' ', "\t", "\n", '%', '2', '0', 'a', 'F', '=', ',', '[', ']', '"', "'", '!', '-', 'script', 'style', '<!--', '-->', 'é', '&', ';', '+', '_', '3c' );
foreach ( array( 'text', 'query', 'type' ) as $kind ) {
	for ( $i = 0; $i < 150; $i++ ) {
		$input = '';
		for ( $n = mt_rand( 0, 12 ); $n > 0; $n-- ) {
			$input .= $alphabet[ mt_rand( 0, count( $alphabet ) - 1 ) ];
		}
		if ( 'type' === $kind ) {
			$input = substr( strtr( $input, 'aF<>/', '3e.-+' ), 0, 6 );
		}
		$inputs[ $kind ][] = $input;
	}
}
foreach ( $sanitizers as $kind => $callback ) {
	foreach ( $inputs[ $kind ] as $input ) {
		$out = call_user_func( $callback, $input );
		$out = is_bool( $out ) ? ( $out ? '1' : '' ) : (string) $out;
		echo wp_json_encode(
			array(
				'kind' => 'sanitize',
				'fn'   => $kind,
				'in'   => $input,
				'out'  => $out,
			),
			JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE
		), "\n";
	}
}
