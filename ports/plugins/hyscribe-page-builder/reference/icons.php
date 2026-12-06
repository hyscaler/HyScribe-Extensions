<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The icons the port carries, one per line, `<file>\t<name>\t<width>\t<height>\t<path>`:
// the Font Awesome Free 5.15.3 icons of Elementor's archive (icons CC BY 4.0,
// by Fonticons, Inc.) from assets/lib/font-awesome/json/<file>.json, and
// the eicons its widgets use by default (Elementor's own) as the file
// `eicons`, from assets/lib/eicons/eicons.json:
// `php reference/icons.php <unpacked elementor> > src/icons/icons.tsv`

foreach ( array( 'brands', 'regular', 'solid' ) as $file ) {
	$data = json_decode( file_get_contents( "$argv[1]/assets/lib/font-awesome/json/$file.json" ), true );
	foreach ( $data['icons'] as $name => $icon ) {
		if ( ! is_string( $icon[4] ) || preg_match( '/[\t\n]/', $name . $icon[4] ) ) {
			fwrite( STDERR, "$file $name: not one path\n" );
			exit( 1 );
		}
		printf( "%s\t%s\t%d\t%d\t%s\n", $file, $name, $icon[0], $icon[1], $icon[4] );
	}
}
$eicons = json_decode( file_get_contents( "$argv[1]/assets/lib/eicons/eicons.json" ), true );
foreach ( array( 'chevron-left', 'chevron-right', 'play', 'star' ) as $name ) {
	$icon = $eicons[ $name ];
	printf( "eicons\t%s\t%d\t%d\t%s\n", $name, $icon['width'], $icon['height'], $icon['path'] );
}
