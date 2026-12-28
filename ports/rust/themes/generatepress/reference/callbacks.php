<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Run by reference/golden.sh in the PHP oracle with GeneratePress copied in:
// what GeneratePress's filters of a menu item's title and link attributes
// and of the posts pagination template answer, for settings, layouts and
// arguments drawn at random (the seed is fixed, so the cases are the same
// each run), one line each:
//   <filter><TAB>case as JSON<TAB>answer, escaped as reference/cut.py escapes
// the link attributes as their JSON. It only reads.
$_SERVER['HTTP_X_HYSCRIBE_OPTIONS'] = 'template=generatepress&stylesheet=generatepress';
$_SERVER['HTTP_HOST']               = '127.0.0.1:8081';
define( 'WP_USE_THEMES', false );
require '/var/www/html/wp-load.php';
ini_set( 'display_errors', '0' );

$gp_case = array();
add_filter( 'pre_option_generate_settings', fn() => $GLOBALS['gp_case']['settings'] );
add_filter( 'generate_sidebar_layout', fn() => $GLOBALS['gp_case']['layout'], 1000 );
add_filter(
	'generate_menu_item_dropdown_arrow_direction',
	fn( $direction ) => null === $GLOBALS['gp_case']['arrow'] ? $direction : $GLOBALS['gp_case']['arrow'],
	1000
);

function gp_escape( $text ) {
	return strtr( $text, array( '\\' => '\\\\', "\t" => '\\t', "\n" => '\\n', "\r" => '\\r' ) );
}

function gp_pick( $pool ) {
	return $pool[ mt_rand( 0, count( $pool ) - 1 ) ];
}

mt_srand( 4343 );
for ( $n = 0; $n < 400; $n++ ) {
	$case = array(
		'settings' => array(
			'nav_dropdown_type'      => gp_pick( array( 'hover', 'click', 'click-arrow', '' ) ),
			'nav_dropdown_direction' => gp_pick( array( 'left', 'right', '' ) ),
			'nav_position_setting'   => gp_pick( array( 'nav-left-sidebar', 'nav-right-sidebar', 'nav-below-header', 'nav-float-right' ) ),
			'icons'                  => gp_pick( array( 'svg', 'svg', 'font' ) ),
		),
		'layout'   => gp_pick( array( 'both-left', 'both-right', 'right-sidebar', 'left-sidebar' ) ),
		'arrow'    => mt_rand( 0, 5 ) ? null : gp_pick( array( 'up', 'down', '' ) ),
		'title'    => gp_pick( array( 'Item', 'A &amp; B' ) ),
		'classes'  => gp_pick( array( array(), array( 'menu-item' ), array( 'menu-item', 'menu-item-has-children' ), array( 'menu-item-has-children', 'menu-item-has-children' ) ) ),
		'menu'     => gp_pick( array( array( 'theme_location' => 'primary', 'container_class' => 'main-nav' ), array( 'theme_location' => 'secondary', 'container_class' => 'main-nav' ), array( 'theme_location' => 'primary', 'container_class' => 'other' ), array( 'theme_location' => 'primary' ) ) ),
		'depth'    => gp_pick( array( 0, 1, 2 ) ),
		'atts'     => gp_pick( array( array( 'href' => '/x' ), array( 'role' => 'link', 'href' => '/' ), array( 'aria-label' => 'Old', 'title' => 'T' ) ) ),
		'template' => gp_pick( array( '<nav class="%1$s">%3$s</nav>', 'plain' ) ),
		'class'    => gp_pick( array( 'pagination', 'posts-navigation', '', 'x pagination y' ) ),
	);
	$GLOBALS['gp_case'] = $case;
	$item = (object) array( 'classes' => $case['classes'] );
	$menu = (object) $case['menu'];
	$title = generate_dropdown_icon_to_menu_link( $case['title'], $item, $menu, $case['depth'] );
	echo "nav_menu_item_title\t" . wp_json_encode( $case ) . "\t" . gp_escape( $title ) . "\n";
	$atts = generate_set_menu_item_link_attributes( $case['atts'], $item, $menu, $case['depth'] );
	echo "nav_menu_link_attributes\t" . wp_json_encode( $case ) . "\t" . gp_escape( wp_json_encode( $atts ) ) . "\n";
	$template = generate_modify_posts_pagination_template( $case['template'], $case['class'] );
	echo "navigation_markup_template\t" . wp_json_encode( $case ) . "\t" . gp_escape( $template ) . "\n";
}
