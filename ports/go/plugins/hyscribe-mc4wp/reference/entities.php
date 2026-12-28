<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes mc/entities_gen.go: the HTML 4.01 entities html_entity_decode()
// knows and WordPress's HTML5 named character references. Run with the
// WordPress tree as the working folder:
//   php reference/entities.php > mc/entities_gen.go
define( 'ABSPATH', getcwd() . '/' );
require ABSPATH . 'wp-includes/class-wp-token-map.php';
require ABSPATH . 'wp-includes/html-api/html5-named-character-references.php';

function go_quote( $s ) {
	$out = '"';
	foreach ( str_split( $s ) as $c ) {
		$o = ord( $c );
		if ( '"' === $c || '\\' === $c ) {
			$out .= '\\' . $c;
		} elseif ( $o < 0x20 || $o > 0x7e ) {
			$out .= sprintf( '\\x%02x', $o );
		} else {
			$out .= $c;
		}
	}
	return $out . '"';
}

echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n// Written by reference/entities.php.\n\npackage mc\n\n";
echo "// html401 are the named entities html_entity_decode() knows for ENT_HTML401.\nvar html401 = map[string]string{\n";
$table = get_html_translation_table( HTML_ENTITIES, ENT_QUOTES | ENT_HTML401, 'UTF-8' );
ksort( $table );
foreach ( $table as $char => $entity ) {
	echo "\t", go_quote( substr( $entity, 1, -1 ) ), ': ', go_quote( $char ), ",\n";
}
echo "}\n\n// html5Refs are WordPress's HTML5 named character references, name without the ampersand.\nvar html5Refs = map[string]string{\n";
$refs = $html5_named_character_references->to_array();
ksort( $refs, SORT_STRING );
foreach ( $refs as $name => $char ) {
	echo "\t", go_quote( $name ), ': ', go_quote( $char ), ",\n";
}
echo "}\n";
