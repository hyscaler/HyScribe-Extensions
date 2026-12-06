<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The form-tag types Contact Form 7 registers, in order, each with the
// features it is registered with, as JSON: tests/golden/types.tsv.

require '/var/www/html/wp-load.php';

$manager = WPCF7_FormTagsManager::get_instance();
$features = array( 'name-attr', 'display-block', 'display-hidden', 'singular', 'selectable-values', 'multiple-controls-container', 'zero-controls-container', 'not-for-mail', 'do-not-store', 'file-uploading' );

foreach ( $manager->collect_tag_types() as $type ) {
	$has = array_values( array_filter( $features, fn ( $f ) => $manager->tag_type_supports( $type, $f ) ) );
	echo $type, "\t", implode( ',', $has ), "\n";
}
