<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// What Maintenance's wp_kses_wf() prints for each case below, as
// `<json input>\t<json output>` lines. Run inside the oracle's container
// with the plugin active, as a visitor (kses filters on).

require '/var/www/html/wp-load.php';

$cases = array(
	'plain text',
	'',
	'0',
	'a & b',
	'a &amp; b &lt; c',
	'&copy; &nbsp; &bogus; &#65; &#x41; &#xD800; &#0; &#1114112; &#X41; &frac12; &toolongentity; &a;',
	'a > b > c',
	"line one\nline two\r\n",
	"nul\0byte",
	'<p>x</p>',
	'<p class="a" id="b">x</p>',
	'<p title="a &amp; b &quot;q&quot;">x</p>',
	'<strong title="t">x</strong> <em>y</em> <b>b</b> <i>i</i> <u>u</u>',
	'<a href="https://example.test/a?b=1&c=2" target="_blank">l</a>',
	'<a href="https://example.test/?a=1&amp;b=2">l</a>',
	'<a href="/relative/path">r</a>',
	'<a href="#top">r</a>',
	'<a href="mailto:a@b.c">m</a> <a href="tel:+123">t</a>',
	'<span style="color:red;position:fixed">s</span>',
	'<span style="color:rgba(0,0,0,1)">s</span>',
	'<span style="color:#fff;background:#000">s</span>',
	'<span style="foo">s</span>',
	'<span style="">s</span>',
	'<span style="COLOR:red;margin: 0 auto ; padding : 1px">s</span>',
	'<p onclick="x()">x</p>',
	'<br />',
	'<br/>',
	'<br>',
	'<h2 style="font-family:Open Sans;font-size:47px;line-height:2em;text-align:center;">T</h2>',
	"<div style=\"font-family:'Open Sans';font-size:36px;color:rgba(255,255,255,1);line-height:1em;\">x</div>",
	'<ul><li>1</li><li style="margin:0">2</li></ul><ol><li>a</li></ol>',
	'<small>s</small><sub>2</sub><sup>3</sup><h1>h</h1><h3 title="x">h</h3>',
	'<img  style="width:120px;height:60%" src="http://127.0.0.1/logo.png" />',
	'<img title="Our logo" style="width:120px;height:60%" src="http://127.0.0.1/logo.png" />',
	'<img  style="" src="http://127.0.0.1/logo.png" />',
	'text <b>mixed</b> & more > text',
	'<a href="https://example.test/" class="c" style="color:blue" id="i">l</a>',
);

foreach ( $cases as $case ) {
	ob_start();
	MTNC::wp_kses_wf( $case );
	$out = ob_get_clean();
	echo json_encode( $case, JSON_UNESCAPED_SLASHES ), "\t", json_encode( $out, JSON_UNESCAPED_SLASHES ), "\n";
}
