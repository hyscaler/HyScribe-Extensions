<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What the plugin's gsg_fence_all_groups() answers for robots.txt texts, one
// TSV line each (input, then output, escaped with addcslashes). It takes the
// two methods out of class-googlesitemapgeneratorloader.php (argv[1]) and runs
// them as they are. Run: php fence-golden.php <loader file> > ../tests/golden/fence.tsv

$source = file_get_contents( $argv[1] );
$take   = function ( $name ) use ( $source ) {
	$start = strpos( $source, "private static function $name(" );
	$open  = strpos( $source, '{', $start );
	for ( $depth = 0, $i = $open; $i < strlen( $source ); $i++ ) {
		$depth += '{' === $source[ $i ] ? 1 : ( '}' === $source[ $i ] ? -1 : 0 );
		if ( 0 === $depth ) {
			return substr( $source, $start, $i - $start + 1 );
		}
	}
};
eval( 'class Fence { ' . $take( 'gsg_fence_all_groups' ) . ' ' . $take( 'gsg_strip_robots_comment' ) . ' public static function run( $o, $l ) { return self::gsg_fence_all_groups( $o, $l ); } }' );

$cases = array(
	"User-agent: *\nDisallow: /wp-admin/\nAllow: /wp-admin/admin-ajax.php\n\nSitemap: http://h/wp-sitemap.xml\n",
	"User-agent: *\nDisallow: /\nAllow: /x\n",
	"User-agent: *\nAllow: /\n",
	"User-agent: *\nAllow: /*\nAllow: /?*$\nAllow: **$\nAllow: /*$*\n",
	"User-agent: *\nAllow: /\nDisallow: /a\n",
	"User-agent: Bot\nAllow: /\n\nUser-agent: *\nDisallow:\n",
	"User-agent: Bot\nUser-agent: *\n\nUser-agent: Other\nDisallow: /z\n",
	"User-agent: Bot\nDisallow: /a # note\n",
	"User-agent: Bot\nDisallow:\n",
	"User-agent: Bot\nAllow: /\n",
	"# nothing\nDisallow: /x\n",
	"User-agent:\t*  \r\nDisallow: /q\r\n",
	"USER-AGENT: *\nDISALLOW:   /\nALLOW: /y\n",
	'',
	"\n\n",
	"User-agent: x\nAllow: /a\nDisallow: /b\nAllow:\n",
	"User-agent: *\nDisallow: /a\nUser-agent: Bot\nAllow: /\n",
	"User-agent: *   # all\n  Disallow: /m   \nAllow:/\n",
	"User-agent: *\nDisallow: /wp-admin/\n\nSitemap: http://h/s.xml\nUser-agent: Bing\nDisallow: /p\n",
	"Sitemap: http://h/s.xml\n",
	"User-agent: * x\nDisallow: /a\n",
	"User-agent: *\nDisallow:/\n",
	"User-agent: *\nAllow: *\nAllow: /*\n",
);
foreach ( $cases as $input ) {
	$out = Fence::run( $input, 'Disallow: /' );
	echo addcslashes( $input, "\\\t\n\r" ), "\t", addcslashes( $out, "\\\t\n\r" ), "\n";
}
