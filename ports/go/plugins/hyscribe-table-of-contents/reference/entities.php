<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes toc/entities_gen.go: the HTML 4.01 entities html_entity_decode()
// knows, as get_html_translation_table() lists them.
//   php reference/entities.php > toc/entities_gen.go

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

echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n// Written by reference/entities.php.\n\npackage toc\n\n";
echo "// html401 are the named entities html_entity_decode() knows for ENT_HTML401.\nvar html401 = map[string]string{\n";
$table = get_html_translation_table( HTML_ENTITIES, ENT_QUOTES | ENT_HTML401, 'UTF-8' );
ksort( $table );
foreach ( $table as $char => $entity ) {
	echo "\t", go_quote( substr( $entity, 1, -1 ) ), ': ', go_quote( $char ), ",\n";
}
echo "}\n";
