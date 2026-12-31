<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// For golden.sh, run by php in the oracle's site with GenerateBlocks active:
// what GenerateBlocks 2.5.2 stores in the generateblocks option when its
// settings REST route, the one its Settings screen saves through, is sent
// each of these settings over each stored option, what the screen is given
// to show, and how the route answers an editor. Tab separated JSON, an empty
// field where the option is absent. Puts the option back after.

require 'wp-load.php';

$before = get_option( 'generateblocks', null );
$full   = array(
	'container_width'          => 1100,
	'sync_responsive_previews' => true,
	'disable_google_fonts'     => true,
);
$kept   = array(
	'container_width' => 1240,
	'gbp_setting'     => 'kept',
);
$form   = array(
	'container_width'          => '1100',
	'sync_responsive_previews' => '1',
	'disable_google_fonts'     => '1',
);
$cases  = array(
	'defaults over absent'  => array( null, $form ),
	'width over absent'     => array( null, array_merge( $form, array( 'container_width' => '1320' ) ) ),
	'sync off'              => array( $full, array_merge( $form, array( 'sync_responsive_previews' => '0' ) ) ),
	'fonts on the web'      => array( $full, array_merge( $form, array( 'disable_google_fonts' => '0' ) ) ),
	'width alone'           => array( $full, array( 'container_width' => '900' ) ),
	'no width'              => array( $full, array( 'sync_responsive_previews' => '0' ) ),
	'unknown keys'          => array( $kept, array_merge( $form, array( 'pro_key' => 'x' ) ) ),
	'nothing sent'          => array( $kept, array() ),
	'typed values'          => array(
		$kept,
		array(
			'container_width'          => 1280,
			'sync_responsive_previews' => false,
			'disable_google_fonts'     => true,
		),
	),
	'string stored as sent' => array( array( 'container_width' => 'abc' ), array( 'container_width' => 'abc' ) ),
);
foreach ( array( 'abc', '-20', '12.7', '1e3', '', ' 42px', '0x1A', '0', array( '1' ), array(), true, null ) as $i => $width ) {
	$cases[ "width $i" ] = array( $full, array( 'container_width' => $width ) );
}
foreach ( array( 'false', 'FALSE', 'true', 'yes', 'no', '', '2', 0, 1, array(), array( '0' ), null ) as $i => $value ) {
	$cases[ "boolean $i" ] = array(
		$full,
		array(
			'sync_responsive_previews' => $value,
			'disable_google_fonts'     => $value,
		),
	);
}

$json = fn( $v ) => null === $v ? '' : wp_json_encode( $v, JSON_UNESCAPED_SLASHES );
$save = function ( $settings ) {
	$request = new WP_REST_Request( 'POST', '/generateblocks/v1/settings' );
	$request->set_header( 'content-type', 'application/json' );
	$request->set_body( wp_json_encode( array( 'settings' => (object) $settings ) ) );
	return rest_do_request( $request )->get_status();
};

wp_set_current_user( 1 );
foreach ( $cases as $name => list( $stored, $settings ) ) {
	delete_option( 'generateblocks' );
	if ( null !== $stored ) {
		add_option( 'generateblocks', $stored );
	}
	$status = $save( $settings );
	$after  = get_option( 'generateblocks', null );
	$shown  = wp_parse_args( get_option( 'generateblocks', array() ), generateblocks_get_option_defaults() );
	echo implode( "\t", array( 'save', $name, $json( $stored ), $json( (object) $settings ), $status, $json( $after ), $json( $shown ) ) ), "\n";
}

delete_option( 'generateblocks' );
$shown = wp_parse_args( get_option( 'generateblocks', array() ), generateblocks_get_option_defaults() );
echo implode( "\t", array( 'save', 'absent', '', '{}', 200, '', $json( $shown ) ) ), "\n";

$editor = wp_insert_user(
	array(
		'user_login' => 'gb-golden-editor',
		'user_pass'  => wp_generate_password(),
		'role'       => 'editor',
	)
);
wp_set_current_user( $editor );
add_option( 'generateblocks', $kept );
$status = $save( $form );
echo implode( "\t", array( 'editor', 'save', $json( $kept ), $json( $form ), $status, $json( get_option( 'generateblocks' ) ), '' ) ), "\n";
require_once ABSPATH . 'wp-admin/includes/user.php';
wp_delete_user( $editor );

delete_option( 'generateblocks' );
if ( null !== $before ) {
	add_option( 'generateblocks', $before );
}
