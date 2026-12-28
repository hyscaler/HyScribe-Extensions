<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes gb/shapes_gen.go: generateblocks_get_svg_shapes() unfiltered, the
// shape dividers a legacy Container prints. Reads the function from the
// plugin's includes/functions.php given as the argument:
//   php reference/shapes.php <plugin>/includes/functions.php > gb/shapes_gen.go
function __( $s ) { return $s; }
function esc_attr__( $s ) { return $s; }
function apply_filters( $hook, $value ) { return $value; }
$src = file_get_contents( $argv[1] );
$at  = strpos( $src, 'function generateblocks_get_svg_shapes()' );
$end = strpos( $src, "\n}\n", $at );
eval( substr( $src, $at, $end - $at + 2 ) );
echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n// Written by reference/shapes.php.\n\npackage gb\n\n";
echo "// svgShapes are the shape dividers by key, as generateblocks_get_svg_shapes() lists them.\nvar svgShapes = []struct{ key, svg string }{\n";
foreach ( generateblocks_get_svg_shapes() as $group ) {
	foreach ( $group['svgs'] as $key => $shape ) {
		echo "\t{", json_encode( $key ), ', ', json_encode( $shape['icon'], JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "},\n";
	}
}
echo "}\n";
