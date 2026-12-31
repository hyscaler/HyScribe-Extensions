<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// Firelight Lightbox's admin side for one state of its options (oracle.php
// answers them, nothing written), as a JSON line: the settings page as its
// callback prints it for the administrator, the scripts and styles of its
// screen and of the block editor, the Plugins screen's links, the menu, the
// section on Settings > Media and the settings it registers. Run in the
// PHP oracle: php admin.php <state>

$lbx_states = array(
	'default'  => array( 'efb_opted_in' => '1' ),
	'stored'   => array(
		'efb_opted_in'                => '1',
		'fancybox_scriptVersion'      => 'fancyBox2',
		'fancybox_overlayColor'       => '',
		'fancybox_overlayOpacity'     => '0',
		'fancybox_margin'             => '-5',
		'fancybox_padding'            => '7',
		'fancybox_metaData'           => '1',
		'fancybox_overlaySpotlight'   => '1',
		'fancybox_enableInline'       => '1',
		'fancybox_enablePDF'          => '',
		'fancybox_autoAttribute'      => '"><script>x</script>',
		'fancybox_autoAttributeLimit' => 'nothing',
		'fancybox_width'              => '<b>',
		'fancybox_enableBlockControls' => '1',
		'fancybox_openBlockControls'  => '',
	),
	'legacy'   => array(
		'efb_opted_in'                 => '1',
		'fancybox_scriptVersion'       => 'legacy',
		'fancybox_enableBlockControls' => '',
	),
	'unknown'  => array(
		'efb_opted_in'           => '1',
		'fancybox_scriptVersion' => 'fancybox5',
	),
);
$lbx_state           = $argv[1];
$GLOBALS['lbx_case'] = array( 'options' => $lbx_states[ $lbx_state ] );

define( 'WP_ADMIN', true );
$_SERVER['REQUEST_URI'] = '/wp-admin/admin.php?page=firelight-settings';
$_GET['page']           = 'firelight-settings';
require '/var/www/html/wp-load.php';
require_once ABSPATH . 'wp-admin/includes/admin.php';
wp_set_current_user( 1 );

easyFancyBox_Admin::add_media_settings_section();
easyFancyBox_Admin::register_settings();
easyFancyBox_Admin::add_settings_sections();
easyFancyBox_Admin::add_settings_fields();
easyFancyBox_Admin::add_options_page();

$lbx_url = plugins_url( '/', 'easy-fancybox/easy-fancybox.php' );
function lbx_rel( $s ) {
	global $lbx_url;
	return is_string( $s ) ? str_replace( array( $lbx_url, admin_url() ), array( '%plugin_url%', '%admin_url%' ), $s ) : $s;
}

// Our scripts and styles, as front.php records them.
function lbx_assets() {
	global $lbx_url;
	$out = array();
	foreach ( array( 'script' => wp_scripts(), 'style' => wp_styles() ) as $kind => $deps ) {
		foreach ( $deps->registered as $handle => $dep ) {
			if ( ! is_string( $dep->src ) || 0 !== strpos( $dep->src, $lbx_url ) ) {
				continue;
			}
			$extra = array();
			foreach ( $dep->extra as $key => $value ) {
				$extra[ $key ] = is_array( $value ) ? array_values( array_filter( $value, 'is_string' ) ) : lbx_rel( $value );
			}
			$out[] = array(
				'kind'   => $kind,
				'handle' => $handle,
				'src'    => lbx_rel( $dep->src ),
				'deps'   => $dep->deps,
				// The admin's versions are time().
				'ver'    => is_int( $dep->ver ) && abs( $dep->ver - time() ) < 600 ? '%time%' : $dep->ver,
				'args'   => $dep->args,
				'extra'  => (object) $extra,
				'queued' => in_array( $handle, $deps->queue, true ),
			);
		}
	}
	return $out;
}

set_current_screen( 'toplevel_page_firelight-settings' );
ob_start();
easyFancyBox_Admin::options_page();
$lbx_page = preg_replace( '/name="_wpnonce" value="[^"]*"/', 'name="_wpnonce" value="%nonce%"', ob_get_clean() );
easyFancyBox_Admin::enqueue_scripts();
$lbx_screen = lbx_assets();

global $wp_scripts, $wp_styles;
$wp_scripts = new WP_Scripts();
$wp_styles  = new WP_Styles();
set_current_screen( 'post' );
easyFancyBox_Admin::block_editor_scripts();
$lbx_editor = lbx_assets();

$wp_scripts = new WP_Scripts();
$wp_styles  = new WP_Styles();
set_current_screen( 'dashboard' );
easyFancyBox_Admin::enqueue_scripts();
$lbx_dashboard = lbx_assets();

global $wp_registered_settings, $wp_filter, $wp_settings_sections, $menu, $submenu;
$lbx_settings = array();
foreach ( $wp_registered_settings as $name => $args ) {
	if ( 'firelight-settings-group' !== $args['group'] ) {
		continue;
	}
	$callback = $args['sanitize_callback'];
	$lbx_settings[] = array(
		'name'     => $name,
		'default'  => $args['default'],
		'sanitize' => is_array( $callback ) ? implode( '::', $callback ) : $callback,
		'filters'  => isset( $wp_filter[ "sanitize_option_$name" ] ) ? count( $wp_filter[ "sanitize_option_$name" ]->callbacks[10] ?? array() ) : 0,
		'rest'     => $args['show_in_rest'],
		'type'     => $args['type'],
	);
}

$lbx_media = $wp_settings_sections['media']['fancybox_section'];
ob_start();
call_user_func( $lbx_media['callback'], $lbx_media );
$lbx_media_html = lbx_rel( ob_get_clean() );

$lbx_menu = array();
foreach ( $menu as $item ) {
	if ( 'firelight-settings' === $item[2] ) {
		$lbx_menu[] = $item;
	}
}

echo json_encode(
	array(
		'state'     => $lbx_state,
		'options'   => (object) $lbx_states[ $lbx_state ],
		'page'      => lbx_rel( $lbx_page ),
		'screen'    => $lbx_screen,
		'editor'    => $lbx_editor,
		'dashboard' => $lbx_dashboard,
		'links'     => lbx_rel( apply_filters( 'plugin_action_links_easy-fancybox/easy-fancybox.php', array( 'deactivate' => '<a href="#">Deactivate</a>' ) ) ),
		'settings'  => $lbx_settings,
		'media'     => array( 'title' => $lbx_media['title'], 'html' => $lbx_media_html ),
		'menu'      => $lbx_menu,
		'submenu'   => $submenu['firelight-settings'] ?? array(),
	),
	JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE
), "\n";
