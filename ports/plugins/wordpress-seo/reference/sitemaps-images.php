<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Yoast's image parser over the contents of sitemaps-images.list on stdin,
// with a post (9001), its image attachments (9002 to 9004, the post's
// featured image 9004) and a PDF (9005) made in a transaction rolled back
// after: the uploads folder, the attachments, each URL esc_url() checked
// in the attribute context and, for each content, the img tags DOMDocument
// finds (src and class), the galleries' attributes and the images of
// parse_html_images(), of the content as a term's description and as the
// post's, as TSV with the fields escaped as head.php escapes them.

require '/var/www/html/wp-load.php';

global $wpdb;
$line = function ( array $fields ) {
	echo implode( "\t", array_map( fn( $f ) => addcslashes( (string) $f, "\\\t\n\r" ), $fields ) ), "\n";
};
$seen = array();
add_filter(
	'clean_url',
	function ( $good, $original, $context ) use ( &$seen, $line ) {
		if ( 'attribute' === $context && ! isset( $seen[ $original ] ) ) {
			$seen[ $original ] = true;
			$line( array( 'esc', $original, $good ) );
		}
		return $good;
	},
	10,
	3
);

$wpdb->query( 'START TRANSACTION' );
$uploads = wp_upload_dir();
$line( array( 'uploads', $uploads['basedir'], $uploads['baseurl'] ) );
$line( array( 'home', home_url() ) );
$post = wp_insert_post( array( 'import_id' => 9001, 'post_title' => 'Gallery', 'post_status' => 'publish' ) );
$attachments = array(
	array( 9002, 'image/jpeg', '2026/12/a.jpg', '2026-01-03 00:00:00' ),
	array( 9003, 'image/png', $uploads['basedir'] . '/2026/12/b.png', '2026-01-02 00:00:00' ),
	array( 9004, 'image/gif', '/srv/elsewhere/wp-content/uploads/2026/12/c.gif', '2026-01-01 00:00:00' ),
	array( 9005, 'application/pdf', '2026/12/d.pdf', '2026-01-04 00:00:00' ),
);
foreach ( $attachments as list( $id, $mime, $file, $date ) ) {
	wp_insert_attachment(
		array( 'import_id' => $id, 'post_mime_type' => $mime, 'post_title' => "a$id", 'post_date' => $date ),
		false,
		$post
	);
	update_post_meta( $id, '_wp_attached_file', $file );
	$line( array( 'attachment', $id, $mime, $file, $date, $post ) );
}
set_post_thumbnail( $post, 9004 );

$parser = new WPSEO_Sitemap_Image_Parser();
$call   = function ( $name, ...$args ) use ( $parser ) {
	return ( new ReflectionMethod( $parser, $name ) )->invoke( $parser, ...$args );
};
$srcs   = fn( $images ) => implode( "\x1f", wp_list_pluck( $images, 'src' ) );
$ids    = array( '%P%' => 9001, '%A%' => 9002, '%B%' => 9003, '%C%' => 9004, '%D%' => 9005 );
$n      = 0;
while ( false !== ( $text = fgets( STDIN ) ) ) {
	$text = rtrim( $text, "\n" );
	if ( '' === $text || '#' === $text[0] ) {
		continue;
	}
	$content = strtr( stripcslashes( explode( "\t", $text, 2 )[1] ), $ids );
	libxml_use_internal_errors( true );
	$dom = new DOMDocument();
	$dom->loadHTML( '<?xml encoding="UTF-8">' . $content );
	libxml_clear_errors();
	$found = array();
	foreach ( $dom->getElementsByTagName( 'img' ) as $img ) {
		$found[] = $img->getAttribute( 'src' ) . "\x1f" . $img->getAttribute( 'class' );
	}
	$copy               = clone get_post( $post );
	$copy->post_content = $content;
	$term               = (object) array( 'term_id' => 0, 'description' => $content );
	$line(
		array(
			'case',
			$n++,
			implode( "\x1e", $found ),
			wp_json_encode( $call( 'get_content_galleries', $content ) ),
			$srcs( $call( 'parse_html_images', $content ) ),
			$srcs( $parser->get_term_images( $term ) ),
			$srcs( $parser->get_images( $copy ) ),
		)
	);
}
$wpdb->query( 'ROLLBACK' );
