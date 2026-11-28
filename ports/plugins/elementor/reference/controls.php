<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Elementor's controls of the elements the port renders, one JSON line per
// element (`{"name": ..., "controls": [...]}`), each data control with its
// value when nothing is saved and the keys the port reads. The controls
// every widget has come once, in the `widget` line, and each widget's line
// has its own controls before and after them. `render` gives
// the controls a front end page renders with (responsive ones not
// duplicated, style controls left out); `css` those its post CSS file is
// built with (duplicated for each device, style controls in), keeping only
// the controls with selectors or a global and those their conditions and
// selectors read.

$_SERVER['HTTP_HOST']   = '127.0.0.1:8081';
$_SERVER['REQUEST_URI'] = '/';
require '/var/www/html/wp-load.php';

use Elementor\Core\Frontend\Performance;
use Elementor\Plugin;

$css    = 'css' === $argv[1];
$plugin = Plugin::$instance;
$plugin->breakpoints->set_responsive_control_duplication_mode( $css ? 'on' : 'off' );
Performance::set_use_style_controls( $css );

$keys = array(
	'selectors', 'prefix_class', 'classes_dictionary', 'selectors_dictionary', 'condition',
	'conditions', 'responsive', 'global', 'groupType', 'groupPrefix', 'unit_selectors_dictionary',
	'frontend_available', 'parent',
);
if ( $css ) {
	unset( $keys[ array_search( 'frontend_available', $keys, true ) ] );
}
$lists = array();

// The control names a condition reads.
function hyscribe_condition_names( $condition, &$names ) {
	foreach ( array_keys( $condition ) as $key ) {
		preg_match( '/([a-z_\-0-9]+)(?:\[([a-z_]+)])?(!?)$/i', $key, $parts );
		$names[ $parts[1] ] = true;
	}
}

function hyscribe_conditions_names( $conditions, &$names ) {
	foreach ( $conditions['terms'] as $term ) {
		if ( isset( $term['terms'] ) ) {
			hyscribe_conditions_names( $term, $names );
		} else {
			preg_match( '/(\w+)(?:\[(\w+)])?/', $term['name'], $parts );
			$names[ $parts[1] ] = true;
		}
	}
}

$elements = array( 'container', 'section', 'column' );
$widgets  = array( 'heading', 'text-editor', 'image', 'button', 'spacer', 'divider', 'icon' );
foreach ( array_merge( $elements, $widgets ) as $name ) {
	$data = in_array( $name, $widgets, true )
		? array( 'id' => 'a', 'elType' => 'widget', 'widgetType' => $name, 'settings' => array() )
		: array( 'id' => 'a', 'elType' => $name, 'settings' => array() );
	$element  = $plugin->elements_manager->create_element_instance( $data );
	$controls = array();
	$read     = array();
	foreach ( $element->get_controls() as $control ) {
		$object = $plugin->controls_manager->get_control( $control['type'] );
		if ( ! $object instanceof \Elementor\Base_Data_Control ) {
			continue;
		}
		$merged = array_merge( $object->get_settings(), $control );
		$out    = array(
			'name'    => $control['name'],
			'type'    => $control['type'],
			'default' => $object->get_value( array_merge_recursive( $object->get_settings(), $control ), array() ),
		);
		foreach ( $keys as $key ) {
			// An empty prefix class still prints its setting as a class.
			$kept = isset( $merged[ $key ] ) && ( 'prefix_class' === $key || ! in_array( $merged[ $key ], array( array(), '', false ), true ) );
			if ( $kept ) {
				$out[ $key ] = $merged[ $key ];
			}
		}
		if ( isset( $out['global'] ) ) {
			$out['global'] = array_intersect_key( $out['global'], array( 'default' => true, 'active' => true ) );
		}
		if ( isset( $out['condition'] ) ) {
			hyscribe_condition_names( $out['condition'], $read );
		}
		if ( isset( $out['conditions'] ) ) {
			hyscribe_conditions_names( $out['conditions'], $read );
		}
		foreach ( $out['selectors'] ?? array() as $property ) {
			preg_match_all( '/{{([^.}]+)\./', $property, $external );
			foreach ( $external[1] as $other ) {
				$read[ $other ] = true;
			}
		}
		if ( isset( $out['groupPrefix'], $out['groupType'] ) ) {
			$read[ $out['groupPrefix'] . $out['groupType'] ] = true;
		}
		$controls[] = $out;
	}
	if ( $css ) {
		$controls = array_values(
			array_filter(
				$controls,
				function ( $control ) use ( $read ) {
					return isset( $control['selectors'] ) || isset( $control['global'] ) || isset( $read[ preg_replace( '/_(tablet|mobile)$/', '', $control['name'] ) ] );
				}
			)
		);
	}
	$lists[ $name ] = array_map( 'wp_json_encode', $controls );
}

// The controls every widget has (Elementor's common ones) come once, as the
// `widget` line; each widget's line gives those before and after them.
$common = $lists['heading'];
foreach ( $widgets as $name ) {
	$common = array_values( array_intersect( $common, $lists[ $name ] ) );
}
// The plugin's assets URL, in the placeholder image's URL, as a marker
// the port puts the site's in place of.
$encode = function ( $line ) {
	$json = wp_json_encode( $line, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
	return str_replace( ELEMENTOR_ASSETS_URL, '%ELEMENTOR_ASSETS_URL%', $json ) . "\n";
};
$decode = function ( $list ) {
	return array_map( 'json_decode', $list );
};
echo $encode( array( 'name' => 'widget', 'controls' => $decode( $common ) ) );
foreach ( array_merge( $elements, $widgets ) as $name ) {
	$list = $lists[ $name ];
	if ( ! in_array( $name, $widgets, true ) ) {
		echo $encode( array( 'name' => $name, 'controls' => $decode( $list ) ) );
		continue;
	}
	$at = array_search( $common[0], $list, true );
	if ( array_slice( $list, $at, count( $common ) ) !== $common ) {
		fwrite( STDERR, "$name: the common controls are not in one run\n" );
		exit( 1 );
	}
	echo $encode(
		array(
			'name'   => $name,
			'before' => $decode( array_slice( $list, 0, $at ) ),
			'after'  => $decode( array_slice( $list, $at + count( $common ) ) ),
		)
	);
}
