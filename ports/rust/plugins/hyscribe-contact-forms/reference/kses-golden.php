<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The lists of elements and attributes Contact Form 7's admin formatters
// hand wp_kses(), into tests/golden/kses.tsv: `screen`, a name and the
// list as JSON, in hex: wpcf7_kses_allowed_html() and each screen's
// array_merge() over it.

require '/var/www/html/wp-load.php';

$screens = array(
	'default'     => array(),
	'list'        => array( 'form' => array( 'method' => true ) ),
	'editor'      => array( 'form' => array( 'method' => true, 'action' => true, 'id' => true, 'class' => true, 'disabled' => true ) ),
	'panels'      => array(
		'dialog' => array( 'id' => true, 'class' => true ),
		'form'   => array( 'method' => true, 'class' => true, 'data-*' => true ),
	),
	'integration' => array( 'form' => array( 'action' => true, 'method' => true ) ),
);
foreach ( $screens as $name => $screen ) {
	echo "screen\t$name\t", bin2hex( wp_json_encode( array_merge( wpcf7_kses_allowed_html(), $screen ) ) ), "\n";
}
