<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Records what the PHP functions the port reimplements answer for edge
// inputs, one JSON line each: {"f": name, "in": [arguments], "out": answer}.
// Strings that are not UTF-8 travel as {"hex": "..."}. Runs in the PHP
// oracle with WordPress loaded and MC4WP's files in place, reads nothing
// from the database but mc4wp_groupings_map, which it sets by filter.
//   php helpers.php > tests/golden/helpers.jsonl

require '/var/www/html/wp-load.php';
$dir = WP_PLUGIN_DIR . '/mailchimp-for-wp/includes';
require_once $dir . '/functions.php';
require_once $dir . '/class-field-formatter.php';

function hx( $v ) {
	if ( is_string( $v ) ) {
		return preg_match( '//u', $v ) ? $v : [ 'hex' => bin2hex( $v ) ];
	}
	if ( is_array( $v ) ) {
		return array_map( 'hx', $v );
	}
	return $v;
}

function row( $f, $in, $out ) {
	echo json_encode( [ 'f' => $f, 'in' => hx( $in ), 'out' => hx( $out ) ], JSON_UNESCAPED_SLASHES | JSON_PRESERVE_ZERO_FRACTION ), "\n";
}

$strings = [ '', ' ', 'plain', "  both \t\n", "tab\x0bvt\x00", 'Tom & "Jerry" <b>bold</b>', "it's", 'a\\b', 'a\\\\b', 'a\\', "\\0x",
	'&amp; &lt; &gt; &quot; &#039; &#39; &apos;', '&copy; &nbsp; &eacute; &hellip; &euro; &bogus; &#169; &#xA9; &#x110000; &#0; &#65', '&#x22; &#34; &#X27;',
	'&#1114111; &#xD800; &#xFFFE; &#x7F; &#x9F; &#9;', '& ; &;', 'ünïcödé ✓ 𝄞', "bad \xff\xfe utf8", "\xc3", 'a  b', 'x<y>z', '<p>para</p><br />text',
	'<script>alert(1)</script>after', '<style>p{}</style>css', "<scr<script>ipt>x</script>", '<!-- comment -->left', '<a href="x>y">link</a>',
	'unterminated <b', '1 < 2 and 3 > 2', '<<>>', "<p\nclass=x>multi</p>", '<?php echo 1; ?>after', '<![CDATA[x]]>y', 'tail<', "\u{a0}nbsp\u{200b}",
	'<a title="x > y" b=\'c > d\'>q</a>', '<a title="unclosed>rest', "<a b='unclosed>rest", 'a <!-- c > d --> e', 'a <!-- unterminated', '<!---->x',
	'<!DOCTYPE html>x', '<!doctype html>y', '<?xml version="1.0"?>z', '<?php f("a>b") ?>c', '<?php f(1>0) ?>d', "<?php f('it\\'s>') ?>e", '1 <2 and 3<b',
	'<b <i>nested</i>>', 'x <= y', '<p>a</p >', '< p>space</p>', '<a href=\'"\'>q</a>', '<a b="\\"">q</a>', 'x<!y>z', '<!a "q>" b>c', '<!a \\"q>c', 'x<?y',
	'<SCRIPT>a</SCRIPT>b<Style>c</STYLE>d', '<script src=x>y</script >z<script>', "<script>a\n</script\n>b", '<script>a<script>b</script>c', '<?xml x ?><b>t</b>' ];

foreach ( $strings as $s ) {
	row( 'trim', [ $s ], trim( $s ) );
	row( 'stripslashes', [ $s ], stripslashes( $s ) );
	row( 'addslashes', [ $s ], addslashes( $s ) );
	row( 'html_entity_decode', [ $s ], html_entity_decode( $s, ENT_NOQUOTES ) );
	row( 'htmlspecialchars', [ $s ], htmlspecialchars( $s, ENT_QUOTES ) );
	row( 'esc_html', [ $s ], esc_html( $s ) );
	row( 'esc_attr', [ $s ], esc_attr( $s ) );
	row( 'urlencode', [ $s ], urlencode( $s ) );
	row( 'rawurlencode', [ $s ], rawurlencode( $s ) );
	row( 'strip_tags', [ $s ], strip_tags( $s ) );
	row( 'wp_strip_all_tags', [ $s ], wp_strip_all_tags( $s ) );
	row( 'mc4wp_sanitize_deep', [ $s ], mc4wp_sanitize_deep( $s ) );
	row( 'decode_attribute', [ $s ], WP_HTML_Decoder::decode_attribute( $s ) );
	row( 'md5', [ $s ], md5( $s ) );
	row( 'mc4wp_obfuscate_string', [ $s ], mc4wp_obfuscate_string( $s ) );
}
row( 'mc4wp_sanitize_deep', [ [ 'a' => ' <b>x</b> ', 'n' => [ 'y\\\'s', 3, true, null ] ] ], mc4wp_sanitize_deep( [ 'a' => ' <b>x</b> ', 'n' => [ 'y\\\'s', 3, true, null ] ] ) );
row( 'mc4wp_sanitize_deep', [ str_repeat( 'é', 600 ) ], mc4wp_sanitize_deep( str_repeat( 'é', 600 ) ) );
row( 'addslashes', [ [ 'q' => "o'k", 'l' => [ 'a"b', 1 ] ] ], map_deep( [ 'q' => "o'k", 'l' => [ 'a"b', 1 ] ], function ( $v ) { return is_string( $v ) ? addslashes( $v ) : $v; } ) );
foreach ( [ 'ab', 'abc', 'abcdefgh', 'abcdefghijklmnopqrstuvwxyz-us1' ] as $s ) {
	row( 'mc4wp_obfuscate_string', [ $s ], mc4wp_obfuscate_string( $s ) );
}

foreach ( [ 'a@b.co', 'User.Name+tag@Example.COM', 'a@b', 'a@localhost', '@b.co', 'a@@b.co', 'a b@c.co', '"quoted"@x.org', '"a\\"b"@x.org',
	'a@[127.0.0.1]', 'a@[IPv6:::1]', 'a@[IPv6:fe80::1%eth0]', 'a@[300.0.0.1]', 'a@[1.2.3]', 'x@-a.co', 'x@a-.co', 'x@a--b.co', 'x@xn--bcher-kva.ch',
	'x@1a.co', 'x@a.1co', 'x@a.c1', '.a@b.co', 'a.@b.co', 'a..b@c.co', "a\n@b.co", 'é@b.co', 'a@é.co', str_repeat( 'a', 64 ) . '@b.co',
	str_repeat( 'a', 63 ) . '@b.co', 'a@' . str_repeat( 'b', 63 ) . '.co', 'a@' . str_repeat( 'b', 64 ) . '.co', 'a@' . str_repeat( 'b.', 126 ) . 'co',
	str_repeat( 'a', 60 ) . '@' . str_repeat( str_repeat( 'b', 60 ) . '.', 4 ) . 'co', '"' . str_repeat( 'a', 62 ) . '"@b.co', 'A@B.CO', '' ] as $s ) {
	row( 'mc4wp_is_email', [ $s ], mc4wp_is_email( $s ) );
}
foreach ( [ '203.0.113.9', '::1', '2001:db8::1', 'fe80::1%eth0', '1.2.3', '256.1.1.1', ' 1.2.3.4', '01.2.3.4', '::ffff:1.2.3.4', '', 'x' ] as $s ) {
	row( 'is_ip', [ $s ], false !== filter_var( $s, FILTER_VALIDATE_IP ) );
}
foreach ( [ 0, 7, 999, 1000, 1234567, -1234, -999, 1000000000 ] as $n ) {
	row( 'number_format', [ $n ], number_format( $n ) );
}
foreach ( [ 'id="5"', "id='6' title=x", 'id=7 "pos" \'single\' bare', 'ID="Up" data-x="1"', 'a="x\\"y"', 'a="tab\\tnew\\nline \\x41 \\101 \\\\"',
	'a="\\a\\b\\f\\r\\v\\e\\q"', '<b>="x"', 'x="<b>" y="<i"', 'a="1"b="2"', 'a="1" ', "a=\u{a0}1", 'only', '', 'k=v=w' ] as $s ) {
	row( 'shortcode_parse_atts', [ $s ], shortcode_parse_atts( $s ) );
}
foreach ( [ null, true, false, 0, 1, -3, 3.9, -3.9, 1e30, -1e30, '12abc', ' 12', '+7', '-0', '0x1A', '1e3', '1.5e3', '9223372036854775808', '-9223372036854775809',
	'abc', '', [], [ 1 ], ' 1e400', '.5', '5.', "\n9" ] as $v ) {
	row( 'intval', [ $v ], intval( $v ) );
}
foreach ( [ 0.1, 1.0, -2.5, 1e15, 1e14, 123456789012345.678, 1e-7, 0.00001, 1e100, -1e-100 ] as $v ) {
	row( 'strval', [ $v ], (string) $v );
}

$f = new MC4WP_Field_Formatter();
foreach ( [ 'Main St 1,Town,ST,12345,NL', 'Main St 1,,0,Town', '', 'only', [ 'addr1' => 'x', 'country' => 'DE' ], [ 'city' => 'y' ], 5 ] as $v ) {
	row( 'address', [ $v ], $f->address( $v ) );
}
$now = time();
$dates = [ '2024-02-29', '2024/2/9', '12/31', '1/2/24', '1/2/99', '31-12-2024', '31.12.2024', '13/5', '25/12', '5/25', '13-02', '30.4', '00/00',
	'2024-13-01', ' 7/4 ', '', '0', 'not a date', [ 'year' => '2023', 'month' => '7', 'day' => '4' ], [ 'month' => '7', 'day' => '4' ], [ '2023', '1', '2' ], [ 'x' => '7', 'y' => '4' ] ];
foreach ( $dates as $v ) {
	row( 'birthday', [ $v, null, $now ], $f->birthday( $v ) );
	row( 'date', [ $v, $now ], $f->date( $v ) );
}
foreach ( [ '4/7', '25/12', '4.7' ] as $v ) {
	row( 'birthday', [ $v, (object) [ 'date_format' => 'DD/MM' ], $now ], $f->birthday( $v, (object) [ 'date_format' => 'DD/MM' ] ) );
	row( 'birthday_array', [ $v, [ 'date_format' => 'DD/MM' ], $now ], $f->birthday( $v, [ 'date_format' => 'DD/MM' ] ) );
}
foreach ( [ 'en_US', 'pt_PT', ' fr_CA ', 'de', 'x', '' ] as $v ) {
	row( 'language', [ $v ], $f->language( $v ) );
}
foreach ( [ 'false', '0', 'true', '1', '', 'no', 0, 1, [], [ 0 ], null ] as $v ) {
	row( 'boolean', [ $v ], $f->boolean( $v ) );
}

foreach ( [ [ 'NAME' => ' Ada  Lovelace ' ], [ 'NAME' => 'Ada' ], [ 'NAME' => 'Ada B', 'FNAME' => 'X' ], [ 'FNAME' => 'Ada', 'LNAME' => 'L' ], [ 'FNAME' => 'Ada' ], [] ] as $v ) {
	row( 'mc4wp_add_name_data', [ $v ], mc4wp_add_name_data( $v ) );
}

$map = [ 'g1' => [ 'groups' => [ 'Red' => 'i1', 'Blue' => 'i2', '7' => 'i7' ] ], 'g2' => [ 'groups' => [ 'Small' => 'i3' ] ] ];
add_filter( 'pre_option_mc4wp_groupings_map', function () use ( $map ) { return $map; } );
foreach ( [ [ 'GROUPINGS' => [ 'g1' => 'Red,Blue' ] ], [ 'GROUPINGS' => [ 'g1' => 'Red|Green' ] ], [ 'GROUPINGS' => [ 'g1' => [ 'Blue', '7' ] ], 'INTERESTS' => [ 'i2' ] ],
	[ 'GROUPINGS' => [ 'x' => [ 'id' => 'g2', 'groups' => [ 'Small' ] ] ] ], [ 'GROUPINGS' => [ 'nope' => 'Red' ] ], [ 'GROUPINGS' => [] ], [ 'EMAIL' => 'a@b.co' ],
	[ 'GROUPINGS' => [ 'g1' => 'Green' ] ] ] as $v ) {
	row( 'groupings', [ $v, $map ], _mc4wp_update_groupings_data( $v ) );
}

foreach ( [ '{"a":1,"b":[true,false,null],"c":{"d":"é\u00e9\ud83d\ude00"},"e":1.5,"f":-0.0,"g":1e2,"h":"\/<>&\'\""}', '[]', '{}', '[1,"2",3.25]', '"x"', '12345678901234567890',
	'{"0":"a","1":"b"}', '"\\u00e9\\u20ac\\ud83d\\ude00\\/\\b\\f\\n\\r\\t\\"\\\\"', '[-0, 0.0, -1.5e-3, 1E+2, 123456789012345678901234567890]', '[true,false,null]',
	'{"a":[{"b":{"c":[1,{"d":null}]}}]}', '"\u{7f}\u{80}\u{ffff}"', '{"5":1,"x":2}', '[1.0]', '0.1', '1e400', '-1e400', '{"1":"a","0":"b"}', '{"":1}', '{"a":{}}', '[{"x":[]}]', '1E-7', '"\u0000\t\n\u001f\u007f\u2028"', '{"a":1,"a":2}', ' [ 1 , 2 ] ' ] as $s ) {
	row( 'json_assoc', [ $s ], json_encode( json_decode( $s, true ) ) );
	row( 'json_object', [ $s ], json_encode( json_decode( $s, false ) ) );
}
foreach ( [ '', '[', '{"a"}', '[1,]', "\"\xff\"", '"\ud800"', 'nul', '01', '1.', '-', '"\x"', '[1] x', '"\\u12"', '"\\uZZZZ"', '"\\udc00"', '"\\ud800\\u0041"', '{"a":1,}', '{1:2}', '[1 2]', 'tru', 'nulll', '"a', "\"\t\"", '+1', '.5', '1e', '1e+', '--1', '{"a" 1}', '[', '{"a":', str_repeat( '[', 600 ) . str_repeat( ']', 600 ) ] as $s ) {
	row( 'json_invalid', [ $s ], null === json_decode( $s, true ) ? null : json_encode( json_decode( $s, true ) ) );
}

foreach ( [ '<p class="a" id=b hidden data-x=\'y\'>t</p><br/><img src="x&amp;y" alt="&lt;b&gt;">', '<!-- <a href=x> --><b title="1">', '<![CDATA[<i x=1>]]><u>',
	'<script><a b=1></script><s c=2>', '<textarea><a></textarea><title><b></title><style><c></style><xmp><d></xmp><iframe><e></iframe><noembed><f></noembed><noframes><g></noframes><h z=1>',
	'</p><p>', '<a b c=d e="f" g=\'h\' i= j>', '<a b=1 B=2 b=3>', '<a/b=1/c>', '<a =x>', '<a b="unclosed>', '<a', '<1a><a1>', '<?pi x?><x>', '<!DOCTYPE html><y>', '<!x><z>',
	'<a href="&#x6A;avascript:x">', '<a t="&amp;&lt;&gt;&quot;&apos;&#39;&#x27;&copy;&notin;&notit;&ampx &#0; &#xD800;">', '<a t="&noti &not">', '<a\tb\n=\fc>',
	'<script>x</script', '<style>x', '<title>open', '<p>text<', '<</p>', '<!---->', '<!-->', '<!--->', '<a b=c/>', '</a b=c><i>' ] as $html ) {
	$p    = new WP_HTML_Tag_Processor( $html );
	$tags = [];
	while ( $p->next_tag() ) {
		$attrs = [];
		foreach ( (array) $p->get_attribute_names_with_prefix( '' ) as $n ) {
			$attrs[] = [ $n, $p->get_attribute( $n ) ];
		}
		$tags[] = [ $p->get_tag(), $attrs ];
	}
	row( 'tag_processor', [ $html ], $tags );
}

foreach ( [ [ 'a' => 'b' ], [ 'a' => [ 'x' => '1', 'y' => [ 'z' => 2 ] ] ], [ 'n' => null, 'f' => false, 't' => true ], [] ] as $v ) {
	row( 'add_query_arg', [ 'https://example.org/page/', $v ], add_query_arg( $v, 'https://example.org/page/' ) );
}

foreach ( [ [ '1', [ 1 ] ], [ '1.0', [ '1' ] ], [ 'abc', [ 0 ] ], [ '', [ null ] ], [ '0', [ false ] ], [ 'x', [ true ] ], [ '1e1', [ 10.0 ] ], [ ' 1', [ '1' ] ],
	[ '1 ', [ 1 ] ], [ 'a', [ [ 'a' ] ] ], [ '10', [ '1e1' ] ], [ 'i1', [ 'i2', 'i1' ] ], [ '2.5', [ 2.5 ] ], [ 'x', [] ] ] as [ $needle, $hay ] ) {
	row( 'in_array', [ $needle, $hay ], in_array( $needle, $hay ) );
}
foreach ( [ [ '13', 12 ], [ '12', 12 ], [ ' 5', 12 ], [ 'abc', 12 ], [ '1e2', 12 ], [ '', 0 ], [ '12abc', 12 ], [ 7, 12 ], [ [ 1 ], 12 ], [ '0x1A', 0 ], [ '-3', -3 ] ] as [ $v, $n ] ) {
	row( 'compare', [ $v, $n ], $v <=> $n );
}
foreach ( [ [ [ 'a' => [ 'b' => [ 'c' => 1 ] ] ], 'a.b.c' ], [ [ 'a.b' => 2, 'a' => [ 'b' => 3 ] ], 'a.b' ], [ [ 'a' => 'x' ], 'a.b' ], [ [ 'a' => [] ], 'a.b' ],
	[ [ 'a' => [ 'b' => null ] ], 'a.b' ], [ [ 'x' => 1 ], 'y' ], [ [ '0' => [ '1' => 'z' ] ], '0.1' ] ] as [ $a, $k ] ) {
	row( 'mc4wp_array_get', [ $a, $k ], mc4wp_array_get( $a, $k ) );
}

require_once $dir . '/class-mailchimp.php';
$only = new ReflectionMethod( 'MC4WP_MailChimp', 'update_only_empty_fields' );
$only->setAccessible( true );
$existing = '{"merge_fields":{"FNAME":"","LNAME":"x","ADDRESS":{"addr1":"","city":""},"LIST":[],"FULL":["a"],"N":null,"S":"","Z":0}}';
foreach ( [ [ 'FNAME' => 'a', 'LNAME' => 'b', 'NEW' => 'z', 'EMPTY' => '' ], [ 'ADDRESS' => [ 'addr1' => 'm' ] ], [ 'LIST' => [ 'x' ], 'FULL' => [ 'b' ] ],
	[ 'LIST' => [], 'N' => 'n', 'S' => [ 'q' ], 'Z' => 'z' ], [ 'LIST' => [ 'p' => '' ] ], [] ] as $incoming ) {
	row( 'only_empty', [ $existing, $incoming ], $only->invoke( new MC4WP_MailChimp(), (array) json_decode( $existing )->merge_fields, $incoming ) );
}
