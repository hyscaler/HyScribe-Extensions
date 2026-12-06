<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Inserts three image attachments, a document and a sidebar's widget, then one
// published page for each `<name>.json` of the folder given,
// built with Elementor as its editor saves a page: the data in
// `_elementor_data`, with the edit mode, template type and version beside
// it. Run before Elementor is active, so no hook of its own sees the
// inserts. Prints `<name>\t<id>` for each.

require '/var/www/html/wp-load.php';

// Three image attachments the galleries and carousels show, at fixed ids,
// with the sizes a 1200 by 800 upload has; no file is written.
foreach ( array( 900 => 'one', 901 => 'two', 902 => 'three' ) as $id => $name ) {
	$file = "2026/12/$name.jpg";
	$made = wp_insert_attachment(
		array(
			'import_id'      => $id,
			'post_title'     => ucfirst( $name ),
			'post_excerpt'   => 901 === $id ? '' : "The $name caption",
			'post_content'   => 902 === $id ? '' : "The $name description",
			'post_mime_type' => 'image/jpeg',
			'post_status'    => 'inherit',
			'guid'           => content_url( "uploads/$file" ),
		),
		$file,
		0,
		true
	);
	if ( $id !== $made ) {
		fwrite( STDERR, "attachment $id not made\n" );
		exit( 1 );
	}
	$sizes = array();
	foreach ( array( 'thumbnail' => array( 150, 150 ), 'medium' => array( 300, 200 ), 'medium_large' => array( 768, 512 ), 'large' => array( 1024, 683 ) ) as $size => list( $width, $height ) ) {
		$sizes[ $size ] = array( 'file' => "$name-{$width}x{$height}.jpg", 'width' => $width, 'height' => $height, 'mime-type' => 'image/jpeg' );
	}
	update_post_meta( $id, '_wp_attachment_metadata', array( 'width' => 1200, 'height' => 800, 'file' => $file, 'sizes' => $sizes, 'image_meta' => array() ) );
	if ( 900 === $id ) {
		update_post_meta( $id, '_wp_attachment_image_alt', 'One & alt' );
	}
}

// And a document, which is no image.
$pdf = wp_insert_attachment( array( 'import_id' => 903, 'post_title' => 'Four', 'post_mime_type' => 'application/pdf', 'post_status' => 'inherit' ), '2026/12/four.pdf', 0, true );
if ( 903 !== $pdf ) {
	fwrite( STDERR, "attachment 903 not made\n" );
	exit( 1 );
}
update_post_meta( 903, '_wp_attachment_image_alt', 'Four alt' );

// A text widget in the sidebar the must-use plugin registers.
update_option( 'widget_text', array( 2 => array( 'title' => 'Side', 'text' => 'Sidebar text', 'filter' => false ), '_multiwidget' => 1 ) );
update_option( 'sidebars_widgets', array( 'wp_inactive_widgets' => array(), 'hs-sidebar' => array( 'text-2' ), 'array_version' => 3 ) );

$files = glob( $argv[1] . '/*.json' );
sort( $files );
foreach ( $files as $file ) {
	$name = basename( $file, '.json' );
	$data = trim( file_get_contents( $file ) );
	$id   = wp_insert_post(
		array(
			'post_type'   => 'page',
			'post_status' => 'publish',
			'post_title'  => $name,
			'post_author' => 1,
			'meta_input'  => array(
				'_elementor_edit_mode'     => 'builder',
				'_elementor_template_type' => 'wp-page',
				'_elementor_version'       => '4.4.2',
				'_elementor_data'          => wp_slash( $data ),
			),
		),
		true
	);
	if ( is_wp_error( $id ) ) {
		fwrite( STDERR, $id->get_error_message() . "\n" );
		exit( 1 );
	}
	printf( "%s\t%d\n", $name, $id );
}
