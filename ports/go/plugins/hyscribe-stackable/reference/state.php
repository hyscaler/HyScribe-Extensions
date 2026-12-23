<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// Puts one state of states.php in place: argv[1] is its name. Prints the
// state's user agent.

require '/var/www/html/wp-load.php';
$states = require __DIR__ . '/stk-states.php';
$state  = $states[ $argv[1] ];
foreach ( array( 'stackable_optimize_inline_css', 'stackable_global_colors', 'stackable_global_typography', 'stackable_global_typography_apply_to', 'stackable_global_force_typography', 'stackable_is_apply_body_to_html', 'stackable_global_spacing_and_borders', 'stackable_global_buttons_and_icons', 'stackable_global_custom_preset_controls', 'stackable_global_block_styles', 'stackable_block_default_width', 'stackable_block_wide_width', 'stackable_global_colors_native_compatibility', 'stackable_dynamic_breakpoints', 'stackable_disable_block_style_inheritance', 'stackable_google_maps_api_key' ) as $name ) {
	delete_option( $name );
}
update_option( 'gmt_offset', '0' );
update_option( 'date_format', 'F j, Y' );
foreach ( $state['options'] ?? array() as $name => $value ) {
	update_option( $name, $value );
}
$theme = $state['theme'] ?? 'twentytwentyfive';
update_option( 'template', wp_get_theme( $theme )->get_template() );
update_option( 'stylesheet', $theme );
echo $state['ua'] ?? 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36';
