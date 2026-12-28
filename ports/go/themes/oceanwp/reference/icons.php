<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes owp/a_icons_gen.go: OceanWP's icon table, oceanwp_theme_icons()
// before its filter, and the SVG sprite ocean_get_svg_icon() prints in the
// footer. Plain PHP over the theme's folder, without WordPress (the table
// is a literal array; nothing is read from a site and nothing is written):
//   php reference/icons.php <oceanwp folder> > owp/a_icons_gen.go

$owp_theme = $argv[1] ?? '/var/www/html/wp-content/themes/oceanwp';
define( 'ABSPATH', '/' );
function apply_filters( $hook, $value ) {
	return $value;
}
require $owp_theme . '/inc/oceanwp-theme-icons.php';

$flags = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE;
$go    = fn( $s ) => json_encode( (string) $s, $flags );

echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n";
echo "// Written by reference/icons.php from OceanWP's files.\n\n";
echo "package owp\n\n";
echo "// aIconTable is oceanwp_theme_icons() before its filter: the name, then\n";
echo "// its sili, fai and svg classes.\n";
echo "var aIconTable = [...][4]string{\n";
foreach ( oceanwp_theme_icons() as $name => $classes ) {
	echo "\t{", $go( $name ), ', ', $go( $classes['sili'] ), ', ', $go( $classes['fai'] ), ', ', $go( $classes['svg'] ), "},\n";
}
echo "}\n\n";
echo "// aSvgSprite is assets/fonts/owp-icons/owp-icons.svg, which ocean_get_svg_icon() prints.\n";
echo 'const aSvgSprite = ', $go( file_get_contents( $owp_theme . '/assets/fonts/owp-icons/owp-icons.svg' ) ), "\n";
