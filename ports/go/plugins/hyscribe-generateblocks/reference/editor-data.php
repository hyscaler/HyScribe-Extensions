<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Writes gb/editor_gen.go: what GenerateBlocks 2.5.2 hands its editor
// scripts that is the plugin's own and the same on every site, read in the
// oracle's site with the plugin active and no other plugin's filters:
// its dynamic tags as the editor lists them, the font families, the 1.4.0
// legacy defaults, the shape dividers by group, the compiled scripts'
// dependencies and versions from their .asset.php files, the v2 blocks'
// editor handles from their block.json, and the modification times PHP
// versions three stylesheets by. Run in the oracle:
//   docker exec -i -w /var/www/html <php container> php /dev/stdin < reference/editor-data.php > gb/editor_gen.go

require 'wp-load.php';

$dir  = WP_PLUGIN_DIR . '/generateblocks/';
$json = fn( $v ) => wp_json_encode( $v, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$lit  = fn( $s ) => json_encode( $s, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
$list = fn( $items ) => '[]string{' . implode( ', ', array_map( $lit, $items ) ) . '}';

$tags = array();
foreach ( GenerateBlocks_Register_Dynamic_Tag::get_tags() as $data ) {
	unset( $data['return'] );
	if ( $data ) {
		$tags[] = $data;
	}
}

echo "// SPDX-License-Identifier: AGPL-3.0-or-later\n\n// Written by reference/editor-data.php.\n\npackage gb\n\n";
echo "// editorTags are the dynamic tags the editor lists, without their callbacks.\n";
echo 'const editorTags = ', $lit( $json( $tags ) ), "\n\n";
echo "// editorFonts is generateblocks_get_font_family_list() unfiltered.\n";
echo 'const editorFonts = ', $lit( $json( generateblocks_get_font_family_list() ) ), "\n\n";
echo "// editorLegacy is GenerateBlocks_Legacy_Attributes::get_defaults( '1.4.0' )\n// after the plugin's own generateblocks_defaults callbacks.\n";
echo 'const editorLegacy = ', $lit( $json( GenerateBlocks_Legacy_Attributes::get_defaults( '1.4.0' ) ) ), "\n\n";
echo "// editorShapes is generateblocks_get_svg_shapes() unfiltered, by group.\n";
echo 'const editorShapes = ', $lit( $json( generateblocks_get_svg_shapes() ) ), "\n\n";

echo "// distAssets are the compiled scripts' dependencies and versions, from dist/<name>.asset.php.\n";
echo "var distAssets = map[string]distAsset{\n";
foreach ( array( 'blocks', 'editor', 'packages', 'block-styles', 'block-styles-imported', 'components', 'components-imported', 'styles-builder', 'styles-builder-imported' ) as $name ) {
	$asset = require $dir . "dist/$name.asset.php";
	echo "\t", $lit( $name ), ': {', $list( $asset['dependencies'] ), ', ', $lit( $asset['version'] ), "},\n";
}
echo "}\n\n";

echo "// editorBlocks are the v2 blocks in the order the plugin registers them, each\n// with its editor script's dependencies and version, its block.json version\n// and whether it has an editor style.\n";
echo "var editorBlocks = []editorBlock{\n";
foreach ( array( 'text', 'element', 'media', 'shape', 'query', 'looper', 'query-no-results', 'query-page-numbers', 'loop-item' ) as $name ) {
	$asset    = require $dir . "dist/blocks/$name/index.asset.php";
	$metadata = json_decode( file_get_contents( $dir . "dist/blocks/$name/block.json" ), true );
	echo "\t{", $lit( $name ), ', ', $list( $asset['dependencies'] ), ', ', $lit( $asset['version'] ), ', ', $lit( $metadata['version'] ), ', ', isset( $metadata['editorStyle'] ) ? 'true' : 'false', "},\n";
}
echo "}\n\n";

echo "// The modification times of the stylesheets PHP versions by filemtime().\n";
echo 'const blocksCSSTime = ', $lit( (string) filemtime( $dir . 'dist/blocks.css' ) ), "\n";
echo 'const editorCSSTime = ', $lit( (string) filemtime( $dir . 'dist/editor.css' ) ), "\n";
