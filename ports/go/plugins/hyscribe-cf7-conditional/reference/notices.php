<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The admin notices' goldens, one JSON object a line into
// tests/golden/notices.jsonl: what the plugin's admin_notices callback
// prints for each user and state of its settings, with Contact Form 7
// active or, when golden.sh runs it with CF7CF_WITHOUT_CF7 set, not. The
// plugin's admin.php is loaded as the admin loads it. The users and the
// options it saves are rolled back.

require '/var/www/html/wp-load.php';
require_once WPCF7CF_PLUGIN_DIR . '/admin.php';

$json  = static fn ( $value ) => wp_json_encode( $value, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$fresh = static function () {
	$GLOBALS['wpcf7cf_settings_glob']         = false;
	$GLOBALS['wpcf7cf_default_settings_glob'] = false;
};

$notices = null;
foreach ( $GLOBALS['wp_filter']['admin_notices']->callbacks as $callbacks ) {
	foreach ( $callbacks as $callback ) {
		$f = $callback['function'];
		if ( $f instanceof Closure && str_ends_with( ( new ReflectionFunction( $f ) )->getFileName(), '/cf7-conditional-fields/admin.php' ) ) {
			$notices = $f;
		}
	}
}

global $wpdb;
$wpdb->query( 'START TRANSACTION' );
$editor = wp_insert_user( array( 'user_login' => 'notices-editor', 'user_pass' => 'x', 'role' => 'editor', 'user_email' => 'notices-editor@example.test' ) );

$options = array(
	null,
	array( 'notice_dismissed_update-cf7-6.2.7' => true ),
	array( 'notice_dismissed_update-cf7-6.2.6' => true ),
	array( 'notice_dismissed_update-cf7-6.2.7' => '' ),
	array( 'notice_dismissed_rollback-cf7-6.2.7' => true, 'notice_dismissed' => true ),
	array( 'notice_dismissed_update-cf7-6.2.7' => 'yes' ),
);
$users   = array( 'administrator' => 1, 'editor' => $editor, 'visitor' => 0 );
foreach ( $options as $option ) {
	foreach ( $users as $role => $user ) {
		if ( null === $option ) {
			delete_option( 'wpcf7cf_options' );
		} else {
			update_option( 'wpcf7cf_options', $option );
		}
		$fresh();
		wp_set_current_user( $user );
		ob_start();
		$notices();
		$html = ob_get_clean();
		$html = str_replace( wpcf7cf_get_dismiss_notice_nonce(), '%nonce%', $html );
		echo $json(
			array(
				'kind'   => 'notices',
				'cf7'    => defined( 'WPCF7_VERSION' ),
				'user'   => $role,
				'option' => $option,
				'out'    => $html,
			)
		), "\n";
	}
}

$wpdb->query( 'ROLLBACK' );
