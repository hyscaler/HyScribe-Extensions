<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes owp/entities.go: the entity names esc_html() keeps, those
// wp_kses_named_entities() allows that htmlspecialchars() also knows. In the
// PHP oracle, from the port's folder:
//   docker exec -i <php container> php /dev/stdin < reference/entities.php > owp/entities.go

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
echo "package owp\n\n";
echo "// entityNames are the entity names esc_html() keeps, each between spaces.\n";
echo 'const entityNames = " ', implode( ' ', $names ), " \"\n";
