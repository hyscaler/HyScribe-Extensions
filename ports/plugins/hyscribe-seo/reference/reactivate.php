<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Yoast SEO's activation hook run again over its own settings, as an
// activation after an earlier one runs it: the settings it resets are set
// otherwise first, `first_activated_on` ten minutes back, and the SEO
// Editor role without `upload_files` and denied `edit_posts`. Prints the
// `wpseo` option and the roles before and after, its old time as %then%,
// and Yoast's cron events after, each timestamp as its distance from now
// in minutes.

define( 'WP_ADMIN', true );
$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/wp-admin/plugins.php';
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';

wp_set_current_user( 1 );
$then   = time() - 600;
$wpseo  = get_option( 'wpseo' );
$wpseo  = array_merge(
	$wpseo,
	array(
		'first_activated_on'                 => $then,
		'tracking'                           => true,
		'indexing_reason'                    => 'permalink_settings_changed',
		'first_time_install'                 => false,
		'should_redirect_after_install_free' => false,
		'show_onboarding_notice'             => false,
	)
);
update_option( 'wpseo', $wpseo );
get_role( 'wpseo_editor' )->remove_cap( 'upload_files' );
get_role( 'wpseo_editor' )->add_cap( 'edit_posts', false );
$masked = fn() => str_replace( 'i:' . $then . ';', 'i:%then%;', serialize( get_option( 'wpseo' ) ) );
$roles  = fn() => serialize( get_option( 'wp_user_roles' ) );
echo "before\t", $masked(), "\n";
echo "roles-before\t", $roles(), "\n";
do_action( 'activate_wordpress-seo/wp-seo.php', false );
echo "after\t", $masked(), "\n";
echo "roles-after\t", $roles(), "\n";
$now = time();
foreach ( _get_cron_array() as $timestamp => $hooks ) {
	foreach ( $hooks as $hook => $events ) {
		if ( ! preg_match( '/^wpseo/', $hook ) ) {
			continue;
		}
		foreach ( $events as $event ) {
			$schedule = false === $event['schedule'] ? 'single' : $event['schedule'];
			echo "cron\t$hook\t$schedule\t", (int) round( ( $timestamp - $now ) / 60 ), "\n";
		}
	}
}
