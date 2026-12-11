<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The functions of CookieYes 3.5.10 and of WordPress that the port repeats,
// over a corpus of values, as `function<TAB>input<TAB>output` with both
// written as JSON. Run in the PHP container as www-data, the plugin active.
require '/var/www/html/wp-load.php';

function enc( $value ) {
	return wp_json_encode( $value, JSON_UNESCAPED_SLASHES );
}

$texts = array(
	'', ' ', 'plain', '  two   spaces  ', "tab\there", "line\nbreak", "cr\r\nlf", "\x00nul\x0b", 'a<b', 'a < b', '<b>bold</b> text',
	'<script>alert(1)</script>x', '<p>para</p>', "a<\nb", '<', '<>', '<a href="x">l</a>', 'x<y>z', 'a<b<c>d', '5 < 6 > 4',
	'%e2%82%ac euro', 'a%20b', 'a%zzb', '%41%42', '100%', 'é ü ñ', "\xc3\xa9\xc3\xa9", '&amp; &lt; &copy;', '"quoted" \'single\'',
	'back\\slash', "multi\n\nline\n text", '  %0a%0d  ', 'x%0Ay', '<!-- c -->t', '<br/>', 'a<br>b', '<?php x ?>', 'a %41 b %42 c', ' %41 x', 'x %41',
);
$colors = array(
	'', '#fff', '#FFF', '#ffffff', '#abcdef', '#abcde', '#abcdeg', 'fff', '#', '#ffff', "#fff\n", "#fff\n\n", 'transparent', 'Transparent',
	'TRANSPARENT', 'red', 'rgba(1,2,3,0.5)', 'rgba(1, 2, 3, 0.5)', 'rgba( 1,2,3,.5)', 'rgba(255,255,255,1)', 'rgba(1,2,3)', 'rgba(a,b,c,d)',
	'rgba(10,20,30,0.55)', 'rgba(-1,+2,3,1e1)', 'rgba(1,2,3,0.5', 'rgba()', 'rgba', 'xrgba(1,2,3,4)', 'rgba(1,2,3,x)', 'rgba(300,2,3,0.123456789)',
	'rgba(1,2', 'rgba(1;2;3;4)', 'rgba(007,08,09,00.50)', 'rgba(1,2,3,0)', 'rgba(1,2,3,-0)', 'rgba(1,2,3,1e25)', 'rgba(1,2,3,1e13)', 'rgba(1,2,3,1e14)', 'rgba(1,2,3,0.00001)', 'rgba(1,2,3,0.0001)', 'rgba(1,2,3,123456789012345678)', 'rgba(1,2,3,12.50)', 'rgba(1,2,3,-1.5e-7)', 'rgba(1,2,3,1.)', 'rgba(1,2,3,.)', 'rgba(1,2,3,123456789.123456789)', 'rgba(1,2,3,0.000123456789012345678)', 'rgba(1,2,3,1234567890123.5)', 'rgba(1-2,3,4,5)', 'rgba(1+,2,3,4)', 'rgba(--1,2,3,4)', 'rgba(+-1,2,3,4)', 'rgba(1,2,3,5-1)', 'rgba(1,2,3,-.5)', 'rgba(1,2,3,+.5)', 'rgba(1,2,3,.5e1)', 'rgba(1,2,3,5e)', 'rgba(1,2,3,5e+)', 'rgba(1,2,3,5e-2)', 'rgba(1,2,3,5E2)', 'rgba(-1,-2,-3,-4)', 'rgba(1,2,3,12345678901234567890)', 'rgba(1,2,3,0.1234567890123456)',
);
$bools = array( true, false, null, '', '0', '1', 'false', 'FALSE', 'False', 'true', 'yes', 'no', 0, 1, 2, -1, 0.0, 0.5, '0.0', ' ', array(), array( 0 ), array( 'a' => 1 ), 'null' );
$ints = array( 0, 1, 5, -5, '7', '-7', '7abc', 'abc', '', '1.9', 1.9, '-1.9', 1e3, '1e3', ' 12', '12 ', '0x1A', '99999999999', null, true, false, '+5', '.5', '00012', '1e999', '-1e999', '1e', '-', '--5', '.', '5.', '.5', '-.5', '+.5', '1.5e+2', '1e+', '1e-1', '.e1', '5.e1',  '1.5e2x', '  -3', '1_000', 'NaN', "\t7", "\v8" );
$entities = array(
	'plain', 'a &amp; b', '&lt;b&gt;', '&quot;q&quot;', '&apos;', '&#39;', '&#x27;', '&#X27;', '&#65;', '&#x41;', '&nbsp;', '&amp;amp;', '&bogus;', '&',
	'&#0;', '&#128512;', '&#xD800;', '&;', '&#;', '&amp', 'a&b', '&lt', '&#1114112;', '&#x110000;', '&#xzz;', '&#12345678;', "&amp;\n&lt;", 'x &AMP; y', '&#38;', '&#x26;',
);
$decodable = array(
	'plain', 'a &amp; b', '&lt;b&gt;', '&quot;q&quot;', '&apos;', '&#39;', '&#x27;', '&#X27;', '&#65;', '&#x41;', '&amp;amp;', '&', '&#0;', '&#128512;', '&#xD800;', '&;', '&#;',
	'&amp', 'a&b', '&lt', '&#1114112;', '&#x110000;', '&#xzz;', '&#12345678;', '&#38;', '&#x26;', 'x &amp;&amp; y', '&amp;lt;', '&#039;', '&#x00041;', '&#00065;', '&#65', '&#x;', '&#-5;',
);
$slugs = array( 'necessary', 'Functional', 'my slug', 'a_b-c', 'a--b', '-a-', 'a.b', '日本', 'a%b', 'A B  C', ' x ', '', '!!!', 'a/b', "a\tb", 'a+b', 'a&b', '%c3%a9', '%C3%A9', 'x%', 'Custom Slug!', 'x&copy;y', '&copy;x', 'a&nbsp;b', 'a&#38;b&lt;c', 'ab&c;d&ef;g', 'a&amp;b', 'x&y;z', '&;', 'a&b', '&#1;x', 'A/B', "a\xc2\xa0b", "a\xe2\x80\x93b", '123', 'a_', '_a' );
$kses = array( '<!--a>b-->', '<!--a<b-->', '<!---->', 'x<!---->y', '<!--a--b---c-->', '<!--<foo>x</foo>-->', '<!--&bogus;-->', '<!-- -->', '<!--a-', 'a<!-- c -->b', 'a > b', '<!-- open', 'a <foo> c', '<foo', 'x</foo>y', 'a <foo>b</foo> c', '<script>x</script>', '<style>p{}</style>', '<foo bar="1">t</foo>', '<?php echo 1; ?>', '<<foo>>', 'plain', 'a &amp; b', '&lt;b&gt;', '&copy; 2026', '&bogus;', 'a & b', "a\x00b", '&#65;', '&#x41;', '&#0;', 'x &AMP; y', '&nbsp;', 'It\'s "fine"', 'a < b', 'é', "line\nbreak", '&#xD800;', '&amp', '&#12345678;' );
$settings = array(
	null, 'junk', 5, array(), array( 'languages' => array( 'default' => 'de', 'selected' => array( 'en', 'de' ) ) ),
	array( 'languages' => array( 'default' => 'fr', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'en-us', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'EN-US', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'es-419', 'selected' => array( 'es', 'en' ) ) ),
	array( 'languages' => array( 'default' => 'es-419', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'en-usa', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'e-us', 'selected' => array( 'e' ) ) ),
	array( 'languages' => array( 'default' => 'eng-us', 'selected' => array( 'eng' ) ) ),
	array( 'languages' => array( 'default' => 'engl-us', 'selected' => array( 'engl' ) ) ),
	array( 'languages' => array( 'default' => 'en-4', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'en-1234', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'en-123', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'en-1a2', 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => 'zh-hans', 'selected' => array( 'zh' ) ) ),
	array( 'languages' => array( 'default' => 'zh-hant', 'selected' => array( 'zh' ) ) ),
	array( 'languages' => array( 'default' => 'xx-hans', 'selected' => array( 'xx' ) ) ),
	array( 'languages' => array( 'default' => 'pt-pt', 'selected' => array( 'pt', 'pt-br' ) ) ),
	array( 'languages' => array( 'default' => 'pt-pt', 'selected' => array( 'pt-pt' ) ) ),
	array( 'languages' => array( 'default' => 'pt-pt', 'selected' => array() ) ),
	array( 'languages' => array( 'default' => 'pt', 'selected' => array( 'pt-pt' ) ) ),
	array( 'languages' => array( 'default' => 7, 'selected' => array( 'en' ) ) ),
	array( 'languages' => array( 'default' => '<b>x</b>', 'selected' => array( '<i>y</i>', 5, true ) ) ),
	array( 'languages' => array( 'default' => null, 'selected' => null ) ),
	array( 'languages' => array( 'selected' => array( 'en', 'fr' ) ) ),
	array( 'languages' => 'junk' ),
	array( 'account' => array( 'connected' => true ), 'consent_logs' => array( 'status' => true ) ),
	array( 'account' => array( 'connected' => 'yes' ), 'consent_logs' => array( 'status' => 1 ) ),
	array( 'account' => array( 'connected' => 'false' ), 'consent_logs' => array( 'status' => 'true' ) ),
	array( 'account' => array( 'connected' => 0 ), 'consent_logs' => array( 'status' => false ) ),
	array( 'account' => array( 'connected' => null ), 'consent_logs' => array( 'status' => null ) ),
	array( 'account' => 'junk', 'consent_logs' => 'junk' ),
	array( 'account' => array( 'connected' => array( 1 ) ) ),
	array( 'account' => array( 'connected' => '  ' ) ),
	array( 'account' => array( 'connected' => 'TRUE' ) ),
	array( 'account' => array( 'connected' => 'False' ) ),
	array( 'account' => array( 'connected' => 1.5 ) ),
	array( 'account' => array( 'connected' => 0.0 ) ),
	array( 'account' => array( 'connected' => '0' ) ),
);
$searches = array(
	array( array(), 'tag', 'a' ),
	array( array( 'tag' => 'a', 'x' => 1 ), 'tag', 'a' ),
	array( array( 'tag' => 'b', 'x' => 1 ), 'tag', 'a' ),
	array( array( array( 'tag' => 'a', 'x' => 1 ), array( 'tag' => 'a', 'y' => 2 ) ), 'tag', 'a' ),
	array( array( array( 'tag' => 'a', 'x' => 1 ), array( 'tag' => 'a', 'x' => 2, 'z' => array( 'tag' => 'a', 'w' => 3 ) ) ), 'tag', 'a' ),
	array( array( 'k' => array( 'tag' => 'a', 0 => 'zero', 1 => 'one' ), 'j' => array( 'tag' => 'a', 0 => 'ZERO', 5 => 'five' ) ), 'tag', 'a' ),
	array( array( 'tag' => 'a', 0 => 'p', 1 => 'q', 'sub' => array( 'tag' => 'a', 0 => 'r' ) ), 'tag', 'a' ),
	array( array( 'tag' => 1, 'n' => 1 ), 'tag', 'a' ),
	array( array( 'tag' => 'a', 'k' => 'v', 'deep' => array( 'deeper' => array( 'tag' => 'a', 'k' => 'w' ) ) ), 'tag', 'a' ),
	array( array( 'uiTag' => 'u', 'content' => array( 'container' => 'c' ) ), 'uiTag', 'u' ),
	array( 'scalar', 'tag', 'a' ),
	array( array( 'tag' => 'a', '5' => 'x', '7' => 'y' ), 'tag', 'a' ),
	array( array( 'tag' => 'a', 'x' => null ), 'tag', 'a' ),
);

$saved = get_option( 'cky_settings', null );
$rows = array();
$add = function ( $name, $input, $output ) use ( &$rows ) {
	$rows[] = $name . "\t" . enc( $input ) . "\t" . enc( $output );
};
foreach ( $texts as $text ) {
	$add( 'sanitize_text_field', $text, sanitize_text_field( $text ) );
	$add( 'sanitize_textarea_field', $text, sanitize_textarea_field( $text ) );
	$add( 'cky_sanitize_text', $text, cky_sanitize_text( $text ) );
}
$add( 'cky_sanitize_text', array( 'a' => ' x ', 'b' => array( '<b>y</b>', 5, true, null, 1.5 ), 'c' => false ), cky_sanitize_text( array( 'a' => ' x ', 'b' => array( '<b>y</b>', 5, true, null, 1.5 ), 'c' => false ) ) );
foreach ( array( 5, 1.5, true, false, null, array(), array( 'k' => array( ' v ' ) ) ) as $value ) {
	$add( 'cky_sanitize_text', $value, cky_sanitize_text( $value ) );
}
foreach ( $bools as $value ) {
	$add( 'cky_sanitize_bool', $value, cky_sanitize_bool( $value ) );
}
foreach ( $colors as $color ) {
	$add( 'sanitize_hex_color', $color, sanitize_hex_color( $color ) );
	$add( 'cky_sanitize_color', $color, cky_sanitize_color( $color ) );
}
foreach ( $texts as $text ) {
	$add( 'stripslashes', $text, stripslashes( $text ) );
}
foreach ( array( 'a\\\\b', '\\', 'a\\', '\\0', 'a\\0b', '\\\\\\', "it\\'s", 'x\\ny' ) as $text ) {
	$add( 'stripslashes', $text, stripslashes( $text ) );
}
foreach ( $ints as $value ) {
	$add( 'absint', $value, absint( $value ) );
}
foreach ( $decodable as $text ) {
	$add( 'html_entity_decode', $text, html_entity_decode( $text, ENT_QUOTES, 'UTF-8' ) );
}
foreach ( $slugs as $slug ) {
	$add( 'sanitize_title', $slug, sanitize_title( $slug ) );
}
foreach ( $kses as $text ) {
	$add( 'cky_kses', $text, wp_kses( $text, cky_allowed_html() ) );
}
foreach ( $searches as $search ) {
	$add( 'cky_array_search', $search, cky_array_search( $search[0], $search[1], $search[2] ) );
}
foreach ( $settings as $value ) {
	if ( null === $value ) {
		delete_option( 'cky_settings' );
	} else {
		update_option( 'cky_settings', $value );
	}
	$add( 'cky_default_language', $value, cky_default_language() );
	$add( 'cky_selected_languages', $value, cky_selected_languages() );
	$add( 'cky_selected_languages_xx', $value, cky_selected_languages( 'xx' ) );
	$add( 'cky_current_language', $value, cky_current_language() );
	$add( 'settings_connected', $value, \CookieYes\Lite\Admin\Modules\Settings\Includes\Settings::get_instance()->get( 'account', 'connected' ) );
	$add( 'settings_status', $value, \CookieYes\Lite\Admin\Modules\Settings\Includes\Settings::get_instance()->get( 'consent_logs', 'status' ) );
	$add( 'settings_default', $value, \CookieYes\Lite\Admin\Modules\Settings\Includes\Settings::get_instance()->get( 'languages', 'default' ) );
	$add( 'settings_missing', $value, \CookieYes\Lite\Admin\Modules\Settings\Includes\Settings::get_instance()->get( 'nope', 'key' ) );
}
update_option( 'cky_settings', $saved );
echo implode( "\n", $rows ), "\n";
