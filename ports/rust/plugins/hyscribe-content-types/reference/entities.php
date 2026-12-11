<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Prints src/entities.rs: the named entities of HTML 4.01 that
// html_entity_decode() decodes, from PHP's own table. Run in the oracle:
// php entities.php > src/entities.rs

$table = get_html_translation_table( HTML_ENTITIES, ENT_QUOTES | ENT_HTML401, 'UTF-8' );
$names = array();
foreach ( $table as $char => $entity ) {
	if ( preg_match( '/^&([A-Za-z0-9]+);$/', $entity, $m ) ) {
		$names[ $m[1] ] = mb_ord( $char, 'UTF-8' );
	}
}
ksort( $names, SORT_STRING );
echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n";
echo "//! The named entities of HTML 4.01, by name, as PHP's `html_entity_decode()` knows them.\n";
echo "//! Written by `reference/entities.php`.\n\n";
printf( "pub(crate) const NAMED: [(&str, char); %d] = [\n", count( $names ) );
foreach ( $names as $name => $code ) {
	printf( "    (\"%s\", '\\u{%x}'),\n", $name, $code );
}
echo "];\n";
