<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What the PHP functions the port reimplements answer over random inputs
// made of awkward fragments, one case a line: the function, the input as
// JSON, the answer as JSON. Runs in the PHP oracle with GenerateBlocks
// active: php functions.php <seed> <count>
require '/var/www/html/wp-load.php';

mt_srand( (int) ( $argv[1] ?? 1 ) );
$count = (int) ( $argv[2] ?? 300 );

function gb_pick( $list ) {
	return $list[ mt_rand( 0, count( $list ) - 1 ) ];
}

function gb_text( $fragments, $max ) {
	$s = '';
	$n = mt_rand( 0, $max );
	for ( $i = 0; $i < $n; $i++ ) {
		$s .= gb_pick( $fragments );
	}
	return $s;
}

function gb_row( $name, $input, $output ) {
	echo $name, "\t", json_encode( $input, JSON_UNESCAPED_SLASHES | JSON_INVALID_UTF8_SUBSTITUTE | JSON_PRESERVE_ZERO_FRACTION ), "\t", json_encode( $output, JSON_UNESCAPED_SLASHES | JSON_INVALID_UTF8_SUBSTITUTE | JSON_PRESERVE_ZERO_FRACTION ), "\n";
}

// Invalid UTF-8 is left out: the rows are JSON.
$html = array(
	'<p>', '</p>', '<a href="x?a=1&amp;b=2">', '</a>', '<!-- c -->', '<!--', '-->', '<script>x<p></script>', '<style>y</style>',
	'&amp;', '&lt;', '&gt;', '&quot;', '&#39;', '&#x27;', '&#039;', '&nbsp;', '&notin;', '&notit;', '&not', '&#0;', '&#xD800;',
	'&#128512;', '&#x1F600;', '&eacute;', '&eacute', '&Eacute;', '&hellip;', '&apos;', '&#8217;', '&#150;', '&#x80;', '&bogus;',
	'&AMP;', '&amp', '&#', '&#x;', '&#65', 'text', ' ', "\n", "\t", '<', '>', '"', "'", '<br/>', '<br />', '<img src="a&amp;b" alt=x title=\'q\'>',
	'<?php x ?>', '<!DOCTYPE html>', '<![CDATA[x]]>', '<textarea><b></textarea>', '<title>&amp;</title>', '<div class="gb a" id=one>',
	'</div>', 'é', '<input disabled data-x="1">', '<A HREF=Y>', '</ p>', '<b/>', '<p class="a" class="b">', '< p>', '<1>',
	'<span data-a=\'b"c\' data-b=d&amp;e>', '</>', '<!x>', '<iframe>z</iframe>', '<noscript>n</noscript>', '<xmp><i></xmp>',
	'<p title="&notin; &not;in &#x41;">', '<p onclick="a(\'b\')">', '<svg><path d="M0"/></svg>',
	'<?php echo "a>b"; ?>', '<?xml version="1.0"?>', '(', ')', '\\"', '%41', '%zz', '%', '<!-- a -- b -->', 'a<b',
	'<p class="x\'y">', "<p a='>'>", '<script>', '</script>', '<p class="gb a">', '<P CLASS=A>', '<?', '?>', '<!', '<!--x', '<p class>',
);
$blocks = array(
	'<!-- wp:paragraph -->', '<!-- /wp:paragraph -->', '<p>x</p>', '<!-- wp:generateblocks/text {"uniqueId":"a","tagName":"p"} -->',
	'<!-- /wp:generateblocks/text -->', '<!-- wp:generateblocks/media {"uniqueId":"m"} /-->', '<!-- wp:core/image {"id":1} /-->',
	'<!-- wp:my/block {"a":[1,2,{"b":null}],"c":"\\u003c!\\u002d\\u002d"} -->', '<!-- /wp:my/block -->', '<!-- wp:bad -->',
	'<!-- wp:x {"broken": } -->', '<!-- wp:Upper -->', "\n", ' text ', '<!-- not a block -->', '<!-- wp:a/b -->', '<!-- /wp:a/b -->',
	'<!-- wp:a/b {"n":1.5,"t":true,"e":{}} /-->', '<!-- wp:group {"layout":{"type":"flex"}} -->', '<!-- /wp:group -->', '<!--wp:x-->',
	'<!-- wp:a/b{"x":1} -->', '<!-- /wp:x -->', '<!-- wp:a/b {"x":"--\\u003e"} -->', '<!-- wp:a/b {"x":1}/-->', '<!-- wp:a /-->',
	'<!--', '<!-- ', '<!-- w', '<!-- wp', '<!-- wp:', '<!-- wp:a', '<!-- wp:a/', '<!-- wp:a/b', '<!-- wp:a/b {"x":1}', '<!-- wp:a/b --!>',
	'<!-- wp:A/b -->', '<!-- wp:a/B -->', '<!-- /', '<!-- /wp:a', '<!-- wp:a/b {"x":1} -', '<!-- wp:a/b -- -->', '<!-- wp:a/b {"x"} -->',
	'<!-- wp:core/x {} -->', '<!-- wp:a/b {"x":[1,{"y":"}"}]} /-->', '<!-- wp:a/b   -->', '<!-- /wp:a/b   -->', '<!-- wp:9a -->', '<!-- wp:a_b/c-d -->',
);
$json = array( '{', '}', '[', ']', '"a"', '"\\u0041"', '"\\ud83d"', '"\\u12"', '"\\x"', '"\\b\\f\\r"', '"\x01"', '01', '-', '1.', '1e', 'tru',  '"\\u00e9\\ud83d\\ude00"', '"\\/\\n\\t\\"\\\\"', '1', '-2', '1.5', '1e3', '0.1', '-0', 'true', 'false', 'null', ',', ':', ' ', '"k"', '12345678901234567890', '1.0', '"<&>\'"', '""', '"\\u0000"' );
$scalars = array( '', '0', '1', '-1', '1.5', '1e2', ' 12', '12 ', '12abc', 'abc', '0x1A', '.5', '5.', 'null', ' ', '00', '1.0', 'INF', 0, 1, -7, 2.5, 0.0, -0.0, 1e15, 1e19, -1e19, 3e19, true, false, null, array(), array( 1 ), array( 'a' => 'b' ) );
$query_parts = array( 'a=1', 'b=two+words', 'c=%41%zz', 'x[]=1', 'x[]=2', 'y[k]=v', 'y[k][j]=w', 'z[=1', 'a.b=1', 'a b=2', '=empty', 'flag', 'e=', '&', 'p=%2F%26', 'u=%E2%9C%93', 'n[0]=a', 'n[5]=b', 'm[a]b=1' );
$tag_names = array( 'post_title', 'term_list', 'post_date' );
$opts = array( 'id:1', 'tax:category', 'sep:, ', 'required:false', 'trunc:5', 'trunc:3,words', 'replace:a,b', 'replace:x\\,y,z', 'case:upper', 'case:lower', 'case:title', 'case:sentence', 'trim:3', 'trim:-2,start', 'trim:2,end', 'key:my\\|key', 'dateFormat:Y\\:m', 'pre: x', 'bad', ':x', 'a:', '|', 'length:', 'length:abc' );

for ( $i = 0; $i < $count; $i++ ) {
	$s = gb_text( $html, 12 );
	gb_row( 'wp_strip_all_tags', $s, wp_strip_all_tags( $s ) );
	gb_row( 'strip_tags', $s, strip_tags( $s ) );
	gb_row( 'html_entity_decode', $s, html_entity_decode( $s ) );
	gb_row( 'esc_html', $s, esc_html( $s ) );
	gb_row( 'sanitize_html_class', $s, sanitize_html_class( $s ) );

	$p    = new WP_HTML_Tag_Processor( $s );
	$seen = array();
	while ( $p->next_tag() ) {
		$attrs = array();
		foreach ( (array) $p->get_attribute_names_with_prefix( '' ) as $name ) {
			$attrs[] = array( $name, $p->get_attribute( $name ) );
		}
		switch ( mt_rand( 0, 4 ) ) {
			case 0:
				$op = array( 'set', 'data-x', gb_pick( array( 'a"b&c<', '&amp;', true, 'x' ) ) );
				break;
			case 1:
				$op = array( 'set', gb_pick( array( 'href', 'src', 'title' ) ), gb_pick( array( 'javascript:x', 'http://a b/?q=<1>&r', '/p?a=1&amp;b', '' ) ) );
				break;
			case 2:
				$op = array( 'remove', gb_pick( array( 'class', 'id', 'href', 'none' ) ) );
				break;
			case 3:
				$op = array( 'router' );
				break;
			default:
				$op = array();
		}
		if ( 'set' === ( $op[0] ?? '' ) ) {
			$p->set_attribute( $op[1], $op[2] );
		} elseif ( 'remove' === ( $op[0] ?? '' ) ) {
			$p->remove_attribute( $op[1] );
		} elseif ( 'router' === ( $op[0] ?? '' ) ) {
			$p->set_attribute( 'data-gb-router-target', 'q' );
			$p->set_attribute( 'data-gb-prefetch', true );
		}
		$after = array();
		foreach ( array( 'data-x', 'href', 'src', 'title', 'class', 'id', 'data-gb-prefetch' ) as $name ) {
			$after[] = $p->get_attribute( $name );
		}
		$seen[] = array( $p->get_tag(), $attrs, $op, $after );
	}
	gb_row( 'tag_processor', $s, array( $seen, $p->get_updated_html() ) );
	$query = array( gb_pick( array( '', 'p', 'a', 'div', 'img' ) ), gb_pick( array( '', 'gb', 'a', 'b', 'x' ) ) );
	$p     = new WP_HTML_Tag_Processor( $s );
	$found = array();
	while ( $p->next_tag( array_filter( array( 'tag_name' => $query[0], 'class_name' => $query[1] ) ) ) ) {
		$found[] = $p->get_tag();
	}
	gb_row( 'next_tag', array( $s, $query ), $found );

	$b = gb_text( $blocks, 8 );
	gb_row( 'parse_blocks', $b, parse_blocks( $b ) );

	$j       = gb_text( $json, 6 );
	$decoded = json_decode( $j, true );
	gb_row( 'json', $j, null === $decoded && 'null' !== trim( $j ) ? false : wp_json_encode( $decoded, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) );

	$q = implode( '&', array_map( fn() => gb_pick( $query_parts ), range( 0, mt_rand( 0, 5 ) ) ) );
	wp_parse_str( $q, $parsed_query );
	gb_row( 'parse_str', $q, array( $parsed_query, build_query( urlencode_deep( $parsed_query ) ), add_query_arg( array( 'k' => 'v' ), '/p/?' . $q ) ) );

	$name = gb_pick( $tag_names );
	$o    = implode( '|', array_map( fn() => gb_pick( $opts ), range( 0, mt_rand( 0, 4 ) ) ) );
	$parsed = GenerateBlocks_Register_Dynamic_Tag::parse_options( $o, $name );
	gb_row( 'parse_options', array( $o, $name ), $parsed );
	$text = gb_pick( array( 'Hello wonderful world of tags', 'é à ü', '  spaced  out  ', 'a,b,c', 'one', '' ) );
	gb_row( 'output', array( $text, $parsed ), GenerateBlocks_Dynamic_Tag_Callbacks::output( $text, $parsed ) );
}

foreach ( $scalars as $a ) {
	gb_row( 'cast', $a, array( (int) $a, (float) $a, is_array( $a ) ? 'Array' : (string) $a, (bool) $a, is_numeric( $a ) ) );
	foreach ( $scalars as $b ) {
		gb_row( 'loose', array( $a, $b ), $a == $b );
	}
	foreach ( array( -1, 0, 1, 10 ) as $n ) {
		gb_row( 'compare', array( $a, $n ), array( $a < $n, $a > $n ) );
	}
}
foreach ( array( 0, 1, 999, 1000, 1234567, -1000 ) as $n ) {
	gb_row( 'number_format_i18n', $n, number_format_i18n( $n ) );
}
