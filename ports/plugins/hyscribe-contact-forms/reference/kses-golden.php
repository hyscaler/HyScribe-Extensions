<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// wpcf7_kses_allowed_html(), the elements and attributes the admin screens'
// formatters keep (with the `form` and `dialog` each screen adds), then
// $allowedentitynames, into tests/golden/kses.tsv: `tag`, a name and its
// attributes in order; `entity`, a name and the text the HTML API decodes
// it to in an attribute, in hex; `url`, a URL and wp_kses_bad_protocol()'s
// answer.

require '/var/www/html/wp-load.php';

$allowed = array_merge( wpcf7_kses_allowed_html(), array(
	'dialog' => array( 'id' => true, 'class' => true ),
	'form' => array( 'action' => true, 'method' => true, 'id' => true, 'class' => true, 'disabled' => true, 'data-*' => true ),
) );
ksort( $allowed );
foreach ( $allowed as $tag => $atts ) {
	echo "tag\t$tag\t", implode( ',', array_keys( $atts ) ), "\n";
}
global $allowedentitynames;
foreach ( $allowedentitynames as $name ) {
	$processor = new WP_HTML_Tag_Processor( "<p title='&$name;'>" );
	$processor->next_tag();
	echo "entity\t$name\t", bin2hex( $processor->get_attribute( 'title' ) ), "\n";
}
foreach ( array( 'javascript:x', 'JavaScript&#58;x', 'jav ascript:x', 'mailto:a@b', 'a/?b:c', 'a/b:c', ' http :x', 'data:text/plain,x', 'javascript:javascript:x', 'x', '' ) as $url ) {
	echo "url\t", bin2hex( $url ), "\t", bin2hex( wp_kses_bad_protocol( $url, wp_allowed_protocols() ) ), "\n";
}
