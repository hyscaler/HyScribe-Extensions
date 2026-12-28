<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records Post Duplicator 3.0.20 over WordPress, run inside the site's PHP:
//   php golden.php <wp-path> <plugin-dir> <mode>
// Modes: activate, defaults, link, caps, settings.

error_reporting( E_ERROR );
ini_set( 'display_errors', '0' );

$wp_path    = rtrim( $argv[1], '/' );
$plugin_dir = rtrim( $argv[2], '/' );
$mode       = $argv[3];

$_SERVER['HTTP_HOST']      = 'wordpress.test';
$_SERVER['REQUEST_URI']    = '/wp-admin/options-general.php?page=mtphr_post_duplicator';
$_SERVER['REQUEST_METHOD'] = 'GET';
$_SERVER['SERVER_NAME']    = 'wordpress.test';
$_SERVER['SERVER_PORT']    = '443';
define( 'WP_USE_THEMES', false );
require $wp_path . '/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/plugin.php';
require_once ABSPATH . 'wp-admin/includes/screen.php';

const FLAGS = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_PRESERVE_ZERO_FRACTION;

function out( $case, $kind, $data ) {
	echo $case, "\t", $kind, "\t", json_encode( $data, FLAGS ), "\n";
}

// === activate: run the activation hook and record what it stores ===
if ( 'activate' === $mode ) {
	$plugin_file = 'post-duplicator/m4c-postduplicator.php';

	foreach ( array(
		'fresh'  => null,
		'kept'   => array( 'mode' => 'basic', 'status' => 'publish', 'post_types_config' => array( 'post' => true ) ),
	) as $name => $stored ) {
		// Clean state.
		delete_option( 'mtphr_post_duplicator_settings' );
		delete_option( 'mtphr_postduplicator_version' );
		// Remove caps from roles.
		foreach ( array( 'administrator', 'editor', 'author', 'contributor', 'subscriber' ) as $r ) {
			$role = get_role( $r );
			if ( $role ) {
				$role->remove_cap( 'duplicate_posts' );
				$role->remove_cap( 'duplicate_others_posts' );
			}
		}

		if ( null !== $stored ) {
			update_option( 'mtphr_post_duplicator_settings', $stored );
		}
		out( $name, 'before', $stored );

		// Activate the plugin (this triggers register_activation_hook and
		// loads the plugin's init hooks).
		activate_plugin( $plugin_file, '', false, true );

		// The plugin's defaults are set via admin_init / init hooks, so fire them.
		do_action( 'admin_init' );

		out( $name, 'option_after', get_option( 'mtphr_post_duplicator_settings' ) );

		// Record capabilities.
		foreach ( array( 'administrator', 'editor', 'author', 'contributor', 'subscriber' ) as $r ) {
			$role = get_role( $r );
			$dup  = $role && ! empty( $role->capabilities['duplicate_posts'] );
			$oth  = $role && ! empty( $role->capabilities['duplicate_others_posts'] );
			out( $name, "cap:$r", array( 'duplicate_posts' => $dup, 'duplicate_others_posts' => $oth ) );
		}

		deactivate_plugins( $plugin_file, true );
	}

	// Clean up.
	delete_option( 'mtphr_post_duplicator_settings' );
	delete_option( 'mtphr_postduplicator_version' );
	foreach ( array( 'administrator', 'editor', 'author', 'contributor', 'subscriber' ) as $r ) {
		$role = get_role( $r );
		if ( $role ) {
			$role->remove_cap( 'duplicate_posts' );
			$role->remove_cap( 'duplicate_others_posts' );
		}
	}
	exit;
}

// === defaults: the default settings values the plugin uses ===
if ( 'defaults' === $mode ) {
	// Load the plugin so its defaults are registered.
	activate_plugin( 'post-duplicator/m4c-postduplicator.php', '', false, true );
	do_action( 'admin_init' );

	$option = get_option( 'mtphr_post_duplicator_settings' );
	out( 'defaults', 'option', $option );
	out( 'defaults', 'type', gettype( $option ) );

	if ( is_array( $option ) ) {
		foreach ( $option as $key => $value ) {
			out( 'defaults', "key:$key", $value );
		}
	}

	deactivate_plugins( 'post-duplicator/m4c-postduplicator.php', true );
	delete_option( 'mtphr_post_duplicator_settings' );
	exit;
}

// === link: the settings link on the plugins screen ===
if ( 'link' === $mode ) {
	// Load the plugin.
	include_once $plugin_dir . '/m4c-postduplicator.php';
	do_action( 'admin_init' );

	// Simulate what WordPress sends to plugin_action_links.
	$input_links = array(
		'deactivate' => '<a href="plugins.php?action=deactivate&amp;plugin=post-duplicator%2Fm4c-postduplicator.php">Deactivate</a>',
	);
	out( 'link', 'input', $input_links );

	// Apply the filter.
	$result = apply_filters( 'plugin_action_links_post-duplicator/m4c-postduplicator.php', $input_links );
	out( 'link', 'output', $result );
	out( 'link', 'output_keys', array_keys( $result ) );

	// Record just the settings link.
	if ( isset( $result['settings'] ) ) {
		out( 'link', 'settings_html', $result['settings'] );
	} elseif ( isset( $result[0] ) ) {
		out( 'link', 'settings_html', $result[0] );
	}
	exit;
}

// === caps: capabilities the plugin grants ===
if ( 'caps' === $mode ) {
	activate_plugin( 'post-duplicator/m4c-postduplicator.php', '', false, true );
	do_action( 'admin_init' );

	foreach ( array( 'administrator', 'editor', 'author', 'contributor', 'subscriber' ) as $r ) {
		$role = get_role( $r );
		if ( $role ) {
			out( $r, 'duplicate_posts', ! empty( $role->capabilities['duplicate_posts'] ) );
			out( $r, 'duplicate_others_posts', ! empty( $role->capabilities['duplicate_others_posts'] ) );
		}
	}

	deactivate_plugins( 'post-duplicator/m4c-postduplicator.php', true );
	exit;
}

// === settings: record settings read/write behavior ===
if ( 'settings' === $mode ) {
	activate_plugin( 'post-duplicator/m4c-postduplicator.php', '', false, true );
	do_action( 'admin_init' );

	// Record defaults.
	$defaults = get_option( 'mtphr_post_duplicator_settings' );
	out( 'stored', 'defaults', $defaults );

	// Record the sanitize rules the plugin registers.
	global $wp_settings_fields;
	if ( ! empty( $wp_settings_fields ) ) {
		foreach ( $wp_settings_fields as $page => $sections ) {
			foreach ( $sections as $section => $fields ) {
				foreach ( $fields as $id => $field ) {
					out( 'field', $id, array( 'page' => $page, 'section' => $section ) );
				}
			}
		}
	}

	// Record what register_setting registered.
	global $new_allowed_options;
	if ( ! empty( $new_allowed_options ) ) {
		foreach ( $new_allowed_options as $group => $options ) {
			out( 'registered', $group, $options );
		}
	}

	deactivate_plugins( 'post-duplicator/m4c-postduplicator.php', true );
	delete_option( 'mtphr_post_duplicator_settings' );
	exit;
}

echo "Unknown mode: $mode\n";
exit( 1 );
