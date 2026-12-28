<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What the PHP functions the port redoes answer over a corpus of strings:
// one JSON line for each function and input. Run in the WordPress folder,
// with the plugin in place: php helpers.php

$GLOBALS['ctc_case'] = [ 'options' => [], 'user' => 0 ];
require './wp-load.php';
foreach ( [ 'HT_CTC_Formatting' => 'new/inc/commons/class-ht-ctc-formatting.php', 'HT_CTC_Phone_Field' => 'new/tools/phone-field/class-ht-ctc-phone-field.php',
	'HT_CTC_Chat_Shortcode' => 'new/inc/chat/class-ht-ctc-chat-shortcode.php' ] as $class => $file ) {
	if ( ! class_exists( $class ) ) {
		require_once HT_CTC_PLUGIN_DIR . $file;
	}
}

$strings = [
	'', '0', ' 12 ', '1e3', '0x1A', '.5', '5.', '-3.2E-4', 'abc', '12abc', ' 1', '1 ', "\t\n1", '+.1e+2', '- 1', '00012',
	'9223372036854775807', '9223372036854775808', '-9223372036854775809', '1e400', '-1e400', '1.9e18', '123456789012345678901',
	'&amp; &lt;b&gt; &#039; &#x27; &apos; &nbsp; &copy; &eacute; &notanentity; &#0; &#128; &#x110000; &#65; &#x41 &AMP; &hellip;',
	'&Tab;&NewLine;&excl;&quot;&QUOT;&lpar;&bigstar;&#x1F600;&#55357;&amp;amp;',
	'<b>bold</b> <script>x</script><style>y</style> <!-- c --> <?php x ?> a < b > c',
	'<SCRIPT type="a">x</script>after<style>a</STYLE>z<script>unclosed',
	"café © \u{1F600} \u{00A0}", "\xff\xfe bad \xc3", '100%', 'a/b?c=d&e=f g~h_i.j-k', '+1 (555) 000-123', '+54 (0)11 2345',
	'  spaced   out  ', "Line 1\nLine 2\r\n<i>3</i>", '%41%zz%4a x %2F', "<a href='x'>y</a>", "x<\ny", '<<b>>', 'a<b',
	'javascript:alert(1)', 'calc(1px + 2%)', '10px;', '1px}', '10px ;;', ' auto ', 'red;color:blue', 'Ab-Cd_Ef', '../x', '-_-',
	'<p>para</p><br/><div>x</div>', '<!DOCTYPE html><x', "a\x00b\x0bc", "<\x00b>", '"quoted" \'single\'',
	'<?xml version="1.0"?>x', '<!-- a -- b --> c <!--d', '<a title="x>y" b=\'<\'>z</a>', 'a <!x> b', "<a\n href=\"q\">r</a>",
	'1 < 2 and 3 > 2', '<?php echo 1; ?>after', '<br/ >', '"<b>"', "<a title='it\"s'>s</a>", '<<<>>>', '<!-- x --',
	'<a <b>>c', '<a "x<y">z', "<?x '?>' y?>z", '<!-- <b> -->k', "<a title='x\"y>'>w", '<a title="it\'s>">v', '<<a>b>c', '<!x "y>" z>q', "<?a \"b?>\" c?>d",
];

$autop = [
	'', 'one', "one\n\ntwo", "a\nb\nc", "<div>block</div>\ntext", "<pre>keep\n\nthis</pre>\n\nafter",
	"text <br /> <br/>\n\nmore", "<blockquote>q\n\nr</blockquote>", "<ul>\n<li>x</li>\n<li>y\n\nz</li>\n</ul>",
	"<object><param name=\"a\" value=\"b\"></object>\n\nx", "<video>\n<source src=\"a\">\n</video>", "<select>\n<option>a</option>\n</select>",
	"<!-- comment -->\n\ntext", "<p>already</p>\n\n<p>two</p>", "  lead\n\n\n\ntrail  ", "<figure>\n<img src=\"a\">\n<figcaption>c</figcaption>\n</figure>",
	"line\r\nwin\r\n\r\npara", "<script>\nvar a = 1;\n\nb();\n</script>", "<style>\na{}\n\nb{}\n</style>", "a <span>b\nc</span> d",
	"<hr>\n<h2>T</h2>\nx", "<textarea>\na\n\nb\n</textarea>", "<svg>\n<g>\n\n</g>\n</svg>", "x<br>\n\ny", "<table><tr><td>a\n\nb</td></tr></table>",
	"<blockquote><p>in</p></blockquote>", "<li>loose</li>\n\n<li>two</li>", "<pre class=\"a\">x\n<b>y</b>\n</pre>\n<pre>z\n</pre>",
	"<math>\n<mi>x</mi>\n</math>", "a<!--more-->b\n\nc", "<embed src=\"x\">\n\ny", "<p>\n\n</p>", "<address>a\nb</address>",
	"<blockquote>a\n<p>b</p>\nc</blockquote>", "<blockquote>\n\nx\n\n</blockquote>", "<blockquote><div>d</div></blockquote>", "<ul><li>a<p>b</p></li></ul>",
	"<li><p>x</p></li>", "<object>\n<embed>\n</object>", "<audio>\n<track src=\"t\">\n</audio>", "<p><br />\n</p>", "a\n<br />\nb", "<div>\n<br />\n</div>",
	"<pre>\n</pre><pre>a</pre>", "<![CDATA[ x\n\ny ]]>", "<pre>unclosed\n\ntext", "<blockquote cite=\"a>b\">q</blockquote>",
	"<blockquote title='a>b'>q\n\nr</blockquote>", "<p title=\"x>y\">a</p>\n\nb", "<object\n data=\"x\">\n</object>", "<pre>a</pre>\n\n<pre>b", "<option>x</option>\n\n<option>y</option>", "a\n\n<!-- c -->\n\nb", "<p>a</p><blockquote>q</blockquote>",
];

$agents = [
	'', 'Mozilla/5.0 (X11; Linux x86_64)', 'Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) Mobile/15E148',
	'Mozilla/5.0 (Linux; Android 14) Chrome/120 Mobile Safari/537.36', 'Mozilla/5.0 (iPad; CPU OS 17_0) Silk/1.0', 'Kindle/3.0',
	'BlackBerry9700', 'Opera Mini/9', 'Opera Mobi', 'Mozilla/5.0 (Linux; Android 14) Safari/537.36',
];
$hints  = [ null, '?0', '?1', 'yes' ];

$locales = [ '', 'en_US', 'de_DE', 'pt_BR', 'zh_Hant_TW', 'zh_CN', 'sr_Latn_RS', 'es_419', 'nb_NO', 'x', 'fil', 'ckb', 'de_CH_informal', 'EN', 'en-GB', '__', 'ja' ];

$offset = new ReflectionMethod( 'HT_CTC_Chat_Shortcode', 'ctc_sanitize_css_offset' );
$offset->setAccessible( true );
$shortcode = ( new ReflectionClass( 'HT_CTC_Chat_Shortcode' ) )->newInstanceWithoutConstructor();

function ctc_line( $fn, $in, $out ) {
	echo wp_json_encode( [ 'fn' => $fn, 'in' => $in, 'out' => $out ], JSON_INVALID_UTF8_SUBSTITUTE ) . "\n";
}

foreach ( $strings as $s ) {
	// Inputs are sent hex-encoded, as some are not UTF-8.
	$in = bin2hex( $s );
	ctc_line( 'intval', $in, intval( $s ) );
	ctc_line( 'is_numeric', $in, is_numeric( $s ) );
	ctc_line( 'rawurlencode', $in, bin2hex( rawurlencode( $s ) ) );
	ctc_line( 'decode', $in, bin2hex( html_entity_decode( $s, ENT_QUOTES ) ) );
	ctc_line( 'decode5', $in, bin2hex( html_entity_decode( $s, ENT_QUOTES | ENT_HTML5 ) ) );
	ctc_line( 'htmlentities', $in, bin2hex( htmlentities( $s ) ) );
	ctc_line( 'specialchars_compat', $in, bin2hex( htmlspecialchars( $s, ENT_COMPAT | ENT_SUBSTITUTE ) ) );
	ctc_line( 'esc_html', $in, bin2hex( esc_html( $s ) ) );
	ctc_line( 'strip_tags', $in, bin2hex( strip_tags( $s ) ) );
	ctc_line( 'wp_strip_all_tags', $in, bin2hex( wp_strip_all_tags( $s ) ) );
	ctc_line( 'sanitize_textarea_field', $in, bin2hex( sanitize_textarea_field( $s ) ) );
	ctc_line( 'wp_pre_kses_less_than', $in, bin2hex( wp_pre_kses_less_than( $s ) ) );
	ctc_line( 'wa_number', $in, bin2hex( HT_CTC_Formatting::wa_number( $s ) ) );
	ctc_line( 'css_offset', $in, bin2hex( $offset->invoke( $shortcode, $s ) ) );
	if ( ! str_contains( $s, '.' ) && ! preg_match( '/[\x80-\xff]/', $s ) ) {
		ctc_line( 'sanitize_file_name', $in, bin2hex( sanitize_file_name( $s ) ) );
	}
}
$json = [ '{"a":1,"b":[true,false,null],"c":{"d":"e"}}', '[1,2.5,-3e2,1E400,0.1,1e-7,12345678901234567890]', '"\u00e9\ud83d\ude00\/\b\f\n\r\t"',
	'"\ud83d"', '"\ude00x"', '{"a":1,"a":2}', '{"":1,"0":2,"-1":3,"01":4}', '[', '{"a" 1}', '"bad \x"', 'tru', ' [ 1 , 2 ] ', "\"\t\"", '[1,]', '{}', '[]', '""',
	"\"\xff\"", '1', '-0', '0.0', '-0.0', '1.0', '[[[[[[[[[[1]]]]]]]]]]', '"\u0000"', '"\u12G4"', '"\uD800\u0041"', '"\uDC00"', '"\u00"', '"\uD83D\uDE0"', '"\uD83Dx"', '"a\\"',  '{"x":{"y":[]}}', 'null', '9223372036854775808', '-9223372036854775809' ];
foreach ( $json as $s ) {
	$v = json_decode( $s, true );
	$ok = null !== $v || 'null' === trim( $s );
	foreach ( [ 'json' => 0, 'json_hex' => JSON_HEX_TAG | JSON_HEX_AMP | JSON_HEX_APOS | JSON_HEX_QUOT ] as $fn => $flags ) {
		// false where it does not decode or what it decodes to does not encode.
		$e = $ok ? json_encode( $v, $flags ) : false;
		ctc_line( $fn, bin2hex( $s ), false === $e ? false : bin2hex( $e ) );
	}
}
foreach ( $strings as $s ) {
	$e = json_encode( $s );
	ctc_line( 'json_encode', bin2hex( $s ), false === $e ? false : bin2hex( $e ) );
}
foreach ( [ 12, 0, -3, 1.5, true, false, null, [ 1 ], 1e19, -1e19, -2.5, 9.9e18, 1e300, 0.1 ] as $v ) {
	ctc_line( 'css_offset_value', $v, $offset->invoke( $shortcode, $v ) );
	ctc_line( 'intval_value', $v, intval( $v ) );
}
foreach ( $autop as $s ) {
	ctc_line( 'wpautop', bin2hex( $s ), bin2hex( wpautop( $s ) ) );
}
foreach ( $agents as $agent ) {
	foreach ( $hints as $hint ) {
		$_SERVER['HTTP_USER_AGENT'] = $agent;
		unset( $_SERVER['HTTP_SEC_CH_UA_MOBILE'] );
		if ( null !== $hint ) {
			$_SERVER['HTTP_SEC_CH_UA_MOBILE'] = $hint;
		}
		ctc_line( 'wp_is_mobile', [ $hint, $agent ], wp_is_mobile() );
	}
}
foreach ( $locales as $locale ) {
	ctc_line( 'phone_locale', $locale, HT_CTC_Phone_Field::locale( $locale ) );
}
