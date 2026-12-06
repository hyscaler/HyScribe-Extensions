<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Elementor's is_control_visible() over the cases of visible.json (a
// control's condition or conditions, the settings, beside the controls
// given), one `true` or `false` per line:
// `php reference/visible.php < reference/visible.json > tests/golden/visible.txt`
// in HyScribe's PHP oracle container with Elementor in its plugins folder.

$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/';
require '/var/www/html/wp-load.php';

$input    = json_decode( stream_get_contents( STDIN ), true );
$controls = array_column( $input['controls'], null, 'name' );
$element  = \Elementor\Plugin::$instance->elements_manager->create_element_instance(
	array( 'id' => 'a', 'elType' => 'widget', 'widgetType' => 'heading', 'settings' => array() )
);
foreach ( $input['cases'] as $case ) {
	echo $element->is_control_visible( $case['control'], $case['values'], $controls ) ? 'true' : 'false', "\n";
}
