<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// PHP's and WordPress 7.2's answers for owp/covB_test.go, as JSON into
// tests/golden/covB.json: strip_tags(), wp_strip_all_tags(), preg_split(),
// number_format_i18n(), version_compare(), PHP's arithmetic as the CSS
// output uses it, oceanwp_minify_css() and _wp_add_global_attributes().
// Run in the PHP oracle's container, with OceanWP 4.3.0's
// oceanwp_minify_css() cut out of inc/helpers.php into the file
// OWP_MINIFY names:
//   sed -n '/function oceanwp_minify_css/,/^\t}/p' oceanwp/inc/helpers.php > minify.php
//   docker exec -i -e OWP_MINIFY=<minify.php in the container> <php container> php < reference/covB-golden.php
require '/var/www/html/wp-load.php';
eval( file_get_contents( getenv( 'OWP_MINIFY' ) ) );
$out = array();
foreach ( array( 'a < b', 'x<b>y</b>z', "<a href='>'>q</a>r", '<p a="<b>">t</p>', 'a<!-- c -->b', 'a<!x>b<?php x ?>c', '<a<b>>c</a>d', '<!a<b>c>d', 'e>f', '<?x>y?>z', '<a>>b', 'a<!-- x > y -->b', '<a "x>y">z' ) as $s ) {
	$out['strip_tags'][] = array( $s, strip_tags( $s ) );
}
foreach ( array( '<script>x</script>y', '<STYLE type=x>a</style>b<script>c', '<script>a</style>b', 'q<scri', 'q<script', '<style>a</style><script>b</script>c', ' <b>t</b> ' ) as $s ) {
	$out['strip_all'][] = array( $s, wp_strip_all_tags( $s ) );
}
foreach ( array( array( 'a b  c d', 2 ), array( 'a b ', 3 ), array( '  a', 1 ), array( "a\tb\nc", 0 ), array( 'a b', 5 ), array( 'a ', 1 ) ) as $c ) {
	$out['split'][] = array( $c[0], $c[1], preg_split( "/[\n\r\t ]+/", $c[0], $c[1] < 1 ? -1 : $c[1], PREG_SPLIT_NO_EMPTY ) );
}
foreach ( array( 0, 7, 999, 1000, 1234567, -1234, -12 ) as $n ) {
	$out['number'][] = array( $n, number_format_i18n( $n ) );
}
foreach ( array( array( '4.1.0', '4.3.0' ), array( '4.3', '4.3.0' ), array( '4.3.0', '4.3' ), array( '4.3.0-beta', '4.3.0' ), array( '4.3.0RC1', '4.3.0rc2' ), array( '1.0dev', '1.0alpha' ), array( '1.0pl', '1.0' ), array( '1.0a', '1.0b' ), array( '1.0', '1.0.x' ), array( '1.0.x', '1.0' ), array( '1.0#', '1.0' ), array( '', '1' ), array( '1', '' ), array( '1..2', '1.2' ), array( '1-2_3+4', '1.2.3.4' ), array( '1.0p1', '1.0pl1' ), array( 'abc', 'abd' ), array( '1.0zz', '1.0' ), array( '1.0', '1.0zz' ), array( '1.0', '1.0.0dev' ), array( '2', '10' ), array( '1.0', '1.0' ), array( '1.1', '1.a' ), array( '1.a', '1.1' ), array( '1.0rc', '1.0.1' ) ) as $c ) {
	$out['version'][] = array( $c[0], $c[1], version_compare( $c[0], $c[1] ) );
}
foreach ( array( array( '-', 400, 34 ), array( '-', '400.5', 34 ), array( '-', PHP_INT_MIN, 1 ), array( '-', 5, -3 ), array( '*', 25, '2' ), array( '*', '25.5', 2 ), array( '*', PHP_INT_MAX, 2 ), array( '*', 0, 7 ), array( '/', 100, 4 ), array( '/', 100, 3 ), array( '/', '7.5', 2 ), array( '/', '', 2 ) ) as $c ) {
	list( $op, $a, $b ) = $c;
	switch ( $op ) {
		case '-': $r = ( is_string( $a ) ? $a + 0 : $a ) - ( is_string( $b ) ? $b + 0 : $b ); break;
		case '*': $r = ( is_string( $a ) ? $a + 0 : $a ) * ( is_string( $b ) ? $b + 0 : $b ); break;
		case '/': $r = ( '' === $a ? 0 : ( is_string( $a ) ? $a + 0 : $a ) ) / ( is_string( $b ) ? $b + 0 : $b ); break;
	}
	$out['arith'][] = array( $op, $a, $b, (string) $r );
}
foreach ( array( "a { color : red ; }\n\n b{margin: 0.5em 0px}", '/* x */ a{b:c}', '', 'p{width:0.5%;x: .0px;y:0.25PX}', 'a > b , c{d:0 ;}', 'x:0e', 'a:0', 'q: 0.5', 'r:0.5e', 's: 0.x', 't:0.5Q', 'u:0p' ) as $s ) {
	$out['minify'][] = array( $s, oceanwp_minify_css( $s ) );
}
$out['global'] = array( _wp_add_global_attributes( true ), _wp_add_global_attributes( 'x' ), _wp_add_global_attributes( array( 'href' => true ) ) );
echo json_encode( $out, JSON_PRETTY_PRINT | JSON_UNESCAPED_SLASHES );
