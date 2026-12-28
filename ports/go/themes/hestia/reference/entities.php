<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes hes/entities.go: the entity names esc_html() keeps, those
// wp_kses_named_entities() allows that htmlspecialchars() also knows, and
// the named entities html_entity_decode() decodes by default (HTML 4.01,
// the double quote among them, the single one not). In the
// PHP oracle, from the port's folder:
//   docker exec -i <php container> php /dev/stdin < reference/entities.php > hes/entities.go

require '/var/www/html/wp-load.php';

global $allowedentitynames;
$php   = array();
foreach ( get_html_translation_table( HTML_ENTITIES, ENT_QUOTES | ENT_HTML401 ) as $entity ) {
	$php[ substr( $entity, 1, -1 ) ] = true;
}
$names = array();
foreach ( $allowedentitynames as $name ) {
	if ( isset( $php[ $name ] ) && preg_match( '/^[A-Za-z]{2,8}[0-9]{0,2}$/', $name ) ) {
		$names[] = $name;
	}
}
echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n";
echo "// Written by reference/entities.php from the PHP oracle.\n\n";
echo "package hes\n\n";
echo "// entityNames are the entity names esc_html() keeps, each between spaces.\n";
echo 'const entityNames = " ', implode( ' ', $names ), " \"\n";
$decode = array();
foreach ( get_html_translation_table( HTML_ENTITIES, ENT_COMPAT | ENT_HTML401, 'UTF-8' ) as $char => $entity ) {
	$decode[] = substr( $entity, 1, -1 ) . ' ' . $char;
}
echo "\n// entities401 are html_entity_decode()'s named entities and their text, a pair a line.\n";
echo 'const entities401 = ', wp_json_encode( implode( "\n", $decode ), JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES ), "\n";
