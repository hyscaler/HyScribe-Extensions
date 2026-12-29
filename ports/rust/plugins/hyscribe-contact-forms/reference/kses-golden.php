<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// wpcf7_kses_allowed_html(), the elements and attributes the admin screens'
// formatters keep (with the `form` and `dialog` each screen adds), then
// $allowedentitynames, into tests/golden/kses.tsv: `tag`, a name and its
// attributes in order; `entity`, a name and the text the HTML API decodes
// it to in an attribute, in hex; `url`, a URL and wp_kses_bad_protocol()'s
// answer; `style`, a style attribute and what the formatter's wp_kses()
// keeps of it, in hex.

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
$styles = array(
	'color: red;',
	'color: red; ',
	' color : red ;; display:none',
	'COLOR: red',
	'colour: red; color: blue',
	'no colon; color: red',
	'--my-var_1: 3px; --: x; --a b: c',
	'--bg: url(https://e.test/a.png); --g: linear-gradient(red, blue)',
	'background: url("https://e.test/a.png") no-repeat',
	"background-image: url( 'x.png' ), url(javascript:alert(1))",
	'background: url() red',
	'background: url(0)',
	'cursor: url(a.cur), auto',
	'background-image: linear-gradient(to right, rgba(0,0,0,.5), red)',
	'background-image: repeating-radial-gradient(circle, red, blue 10%)',
	'color: linear-gradient(red, blue)',
	'width: calc(100% - var(--w, 2px)); height: min(10px, 2em)',
	'width: minmax(1px, 2px); transform: rotate3d(1, 2, 3, 4deg) scaleX(2)',
	'width: calc(1px',
	'width: expression(alert(1))',
	'color: red\\; color: blue',
	'color: a&b; color: a=b; color: a}b; color: a/*b*/',
	"color:\tred;\ncolor:\rblue",
	"color: re\x00d; color: \\0blue",
	'clip-path: polygon(0 0, 1px 1px); clip-path: url(#a)',
	'mycalc(1px); color: xcalc(1)',
	'',
	';;;',
	'width: 1px;height: 2px',
	'font: 12px/1.5 "Helvetica Neue", sans-serif',
);
foreach ( $styles as $style ) {
	$html = '<span style="' . esc_attr( $style ) . '">x</span>';
	echo "style\t", bin2hex( $style ), "\t", bin2hex( wp_kses( $html, wpcf7_kses_allowed_html() ) ), "\n";
}
