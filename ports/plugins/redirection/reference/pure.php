<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Loads Redirection's own models over WordPress 7.1.5's function files, with
// no database: get_option() answers $GLOBALS['red_option'] and no hook is
// added, so each golden calls the plugin's code as its front end does.
define( 'ABSPATH', '/usr/src/wordpress/' );
define( 'WPINC', 'wp-includes' );
require ABSPATH . WPINC . '/plugin.php';
require ABSPATH . WPINC . '/formatting.php';
require ABSPATH . WPINC . '/http.php';
function __( $text ) {
	return $text;
}
function get_option( $name, $default = false ) {
	return $name === 'redirection_options' && isset( $GLOBALS['red_option'] ) ? $GLOBALS['red_option'] : $default;
}
function get_rest_url() {
	return $GLOBALS['red_rest'] ?? 'http://example.org/wp-json/';
}
function is_ssl() {
	return false;
}
$red = getenv( 'RED' ) ?: '/red';
define( 'REDIRECTION_FILE', $red . '/redirection.php' );
define( 'REDIRECTION_VERSION', '5.10.1' );
define( 'REDIRECTION_DB_VERSION', '4.2' );
spl_autoload_register(
	function ( $class ) use ( $red ) {
		if ( strncmp( $class, 'Redirection\\', 12 ) !== 0 ) {
			return;
		}
		$parts = explode( '\\', substr( $class, 12 ) );
		$name = array_pop( $parts );
		$norm = function ( $v ) {
			return str_replace( '_', '-', strtolower( preg_replace( '/(?<!^)[A-Z]/', '-$0', $v ) ) );
		};
		$path = $red . '/includes/' . implode( '/', array_map( $norm, $parts ) ) . ( $parts ? '/' : '' ) . 'class-' . $norm( $name ) . '.php';
		if ( file_exists( $path ) ) {
			require_once $path;
		}
	}
);
foreach ( [ 'redirection-settings.php', 'models/options.php', 'models/redirect/redirect.php', 'models/url/url.php', 'models/regex.php', 'models/match.php', 'models/action.php', 'models/request.php' ] as $file ) {
	require_once $red . '/' . $file;
}

// Bytes as TSV text: printable ASCII kept, other bytes and the backslash as
// \xHH, null as \N and false as \F.
function e( $value ) {
	if ( $value === null ) {
		return '\N';
	}
	if ( $value === false ) {
		return '\F';
	}
	$out = '';
	$len = strlen( $value );
	for ( $i = 0; $i < $len; $i++ ) {
		$byte = ord( $value[ $i ] );
		$out .= $byte > 32 && $byte < 127 && $byte !== 92 ? $value[ $i ] : sprintf( '\\x%02x', $byte );
	}
	return $out;
}
function row( ...$cells ) {
	echo implode( "\t", $cells ), "\n";
}
