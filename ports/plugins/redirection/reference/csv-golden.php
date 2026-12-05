<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Redirection's CSV import over hand written and generated files, each read
// as Csv::load_from_file() reads it in a dry run, once per separator. Rows:
// file: <id> <contents>
// row: <id> <separator> <fgetcsv() fields, space separated>
// item: <id> <separator> <url> <target> <regex> <action type> <code> <valid>, or F
// count: <id> <separator> <load_from_file()>
require __DIR__ . '/pure.php';

// WordPress's own get_status_header_desc(), without the rest of functions.php.
$source = file_get_contents( ABSPATH . WPINC . '/functions.php' );
preg_match( '/function get_status_header_desc\(.*?\n}\n/s', $source, $found );
eval( $found[0] );
function absint( $maybeint ) {
	return abs( (int) $maybeint );
}
$GLOBALS['wpdb'] = new stdClass();

$group = new class() {
	public function get_group() {
		return new class() {
			public function get_id() {
				return 1;
			}
		};
	}
};

$long = str_repeat( 'a', 4990 );
$hand = [
	'',
	"\n",
	"source,target\n/a,/b\n",
	"Source URL , Target URL\n/a,/b,0,302\n",
	"/a,/b\n/c,/d,1,410\n/e\n",
	"/a;/b;0;307\n/c|/d|1|308\n",
	"\"/a\",\"/b\"\r\n\"/c\"\"d\",\"/e\"\n",
	"\"/a\n/b\",/c\n",
	"\"/a\r\n/b\",/c\r\n",
	"\"unterminated,/c\n/d,/e\n",
	"\"/a\"x,/b\n",
	"  \"/a\"  ,  /b  \n",
	"\t/a\t,\t/b\t\n",
	"/a\r,/b\r\n",
	"/a,/b\r",
	"/a,/b",
	"/a,/a\n",
	",/b\n",
	"/(.*),/b/\$1\n",
	"/x[y],/z\n/p,/q,2\n/r,/s,01\n",
	"/a,/b,0,-301\n/a,/b,0,0\n/a,/b,0,999\n/a,/b,0,301abc\n/a,/b,0, 302\n/a,/b,0,\n",
	"/a,/b,0,3.01e2\n/a,/b,0,1e999\n/a,/b,0,.5e3\n/a,/b,0,301.9\n/a,/b,0,1e\n/a,/b,0,-301.5\n/a,/b,0,\x0b302\n/a,/b,0,99999999999999999999\n/a,/b,0,1e3x\n/a,/b,0,+302\n/a,/b,0,30.1E+1\n/a,/b,0,3010e-1\n/a,/b,0,.\n/a,/b,0,-1e999\n/a,/b,1.9\n/a,/b,1e0\n/a,/b, 1\n/a,/b,0x1\n",
	"/a,/b,0,401\n/a,/b,0,451\n/a,/b,0,400\n/a,/b,0,500\n",
	"[FORMULA] =1,/b\n[FORMULA] [FORMULA] x,/b\n[FORMULA] /a,/b\n=1,/b\n",
	"[FORMULA] \xef\xbc\x9d1,/b\n[FORMULA] \t-1,/b\n[FORMULA] \x01@,/b\n[FORMULA] \xef\xbc,/b\n[FORMULA] \x01,/b\n[FORMULA] \x1f=1,/b\n[FORMULA] \x20=1,/b\n",
	"/caf\xc3\xa9,/\xff\n\"/\xc3\xa9\",\"\xe2\x82\xac\"\n",
	"/a\x00b,/c\n\"/d\x00\",/e\n",
	"/a,\"/b\"\"\"\n\"\",\"\"\n\"\"\"\",x\n",
	"$long\"x,y\"z,/b\n/c,/d\n",
	"\"$long" . "x\n,/b\",/c\n/e,/f\n",
	"$long$long,/b\n/c,/d\n",
	"/a,/b\n\n\n/c,/d\n",
	implode( '', array_map( function ( $hex ) {
		return "/a\r" . hex2bin( $hex ) . ",/b\r\n\"/c\r" . hex2bin( $hex ) . "\",/d\n";
	}, [ 'c3a9', 'c080', 'c1bf', 'c280', 'dfbf', 'e08080', 'e0a080', 'eda080', 'edbfbf', 'efbfbf', 'f0808080', 'f0908080', 'f48fbfbf', 'f4908080', 'f5808080', 'f888808080', 'f880808080', 'fc8480808080', 'fc8080808080', '80', 'fe', 'ff', 'c3', 'e282', 'f09f98', '00' ] ) ),
	"/a,/b\r\xff\n/c,/d\r\n\xff\n/e,/f\r\xff",
	"\"/a\r\xff",
	"   \n/a,/b\n",
	"/a , /b , 1 , 301 , extra\n",
	"source,target,regex,code,type,hits,title,status\n\"/a\",\"/b\",0,301,\"url\",0,\"\",\"active\"\n",
];

$alphabet = [ ',', ',', ';', '|', '"', '"', '""', ' ', "\t", "\r", "\n", "\n", "\r\n", '/a', '/b', 'x', '301', '410', '1', '0', '=', '[FORMULA] ', 'source', 'target', '(', '*', "\0", "\xc3\xa9", "\xff", "\xef\xbc\x8b", '\\' ];
mt_srand( 20261205 );
$generated = [];
for ( $n = 0; $n < 1200; $n++ ) {
	$file = '';
	$length = mt_rand( 1, 16 );
	for ( $i = 0; $i < $length; $i++ ) {
		$file .= $alphabet[ mt_rand( 0, count( $alphabet ) - 1 ) ];
	}
	$generated[] = $file;
}

$csv = new Redirection\ImportExport\Format\Csv();
$parser = new Redirection\ImportExport\Parser\CsvParser();
$valid = new ReflectionMethod( $csv, 'item_is_valid' );
foreach ( array_merge( $hand, $generated ) as $id => $contents ) {
	row( 'file', $id, e( $contents ) );
	foreach ( [ ',', ';', '|' ] as $separator ) {
		$stream = fopen( 'php://memory', 'w+' );
		fwrite( $stream, $contents );
		rewind( $stream );
		while ( is_array( $fields = Redirection\ImportExport\Sanitizer\CsvSanitizer::get_row( $stream, $separator ) ) ) {
			row( 'row', $id, $separator, implode( ' ', array_map( 'e', $fields ) ) );
			$item = $parser->parse_row( array_map( 'strval', $fields ) );
			if ( $item === false ) {
				row( 'item', $id, $separator, 'F' );
				continue;
			}
			row( 'item', $id, $separator, e( $item['url'] ), e( $item['action_data']['url'] ), $item['regex'] ? 1 : 0, $item['action_type'], $item['action_code'], $valid->invoke( $csv, $item ) ? 1 : 0 );
		}
		rewind( $stream );
		row( 'count', $id, $separator, $csv->load_from_file( $group, $stream, $separator, true ) );
		fclose( $stream );
	}
}
