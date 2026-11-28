<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// wpcf7_autop() over hand written cases and generated ones (a fixed seed):
// the input and the output, each in hex, into tests/golden/autop.tsv.

require '/var/www/html/wp-load.php';

$cases = array(
	'',
	'one line',
	"one\ntwo",
	"one\n\ntwo",
	"\n\nlead and trail\n\n",
	"<label> Your name\n    [text* your-name] </label>\n\n<label> Your email\n    [email* your-email] </label>",
	"<p>para</p>\n<p>two</p>",
	"<div>in div\n\nsecond</div>",
	"<div><span>a\nb</span></div>",
	"<fieldset><legend>L</legend>x\ny</fieldset>",
	"<pre>keep\n\n  this</pre>",
	"<template><b>a\n\nb</b></template>",
	"<ul><li>one<li>two</ul>",
	"<dl><dt>t<dd>d<dt>t2</dl>",
	"<table><tr><td>a<td>b<tr><th>c</table>",
	"<table><thead><tr><td>h</td></tr><tbody><tr><td>b</td></tr><tfoot><tr><td>f</td></tr></table>",
	"<select><optgroup label=\"g\"><option>a<option>b<optgroup label=\"h\"><option>c</select>",
	"<ruby>a<rp>(</rp><rt>b<rt>c</ruby>",
	"text<br>more<br/>and<BR />end",
	"<br>",
	"a <!-- comment\n\nhere --> b",
	"<!-- unclosed comment",
	"x < y and y > z",
	"<a href=\"#\">link</a>\n\n<em>em</em>",
	"<img src=\"a.png\"><input type=\"text\">",
	"<IMG SRC=\"x\"/>",
	"<hr>\n<hr/>",
	"<svg><text>a\n\nb</text></svg> after",
	"<MATH><mi>x</mi></math>\n\nnext",
	"<svg>unclosed",
	"<div><div>nested\n\ndeep</div></div>",
	"<section>s<section>t</section></section>",
	"<p>open <p>again",
	"<h2>Head\nline</h2>body",
	"<custom-el>x</custom-el>",
	"<blockquote>q\n\nr</blockquote>",
	"</div>stray end",
	"<p>a</p>\n\n\n<p>b</p>",
	"a   b    c",
	"tab\there\n \n \nspaces",
	"\r\nwindows\r\n\r\nlines\r",
	"<span>a</span>\n\n<span>b</span>",
	"<label>x</label><label>y</label>",
	"<div>\n<label>l</label>\n</div>",
	"<p>\n</p>",
	"<placeholder:inline id=\"x\" />\n\n<placeholder:block id=\"y\" />",
	"<details><summary>S</summary>d\n\ne</details>",
	"<li>orphan<li>two",
	"<td>cell",
	"<style>a{}\n\nb{}</style>",
	"\u{a0}\n\n\u{a0}",
	"<div>\u{3000}text\u{3000}</div>",
	"<x:y>ns</x:y>",
	"< notatag>",
	"<\nfoo>",
	"<a\nhref=\"x\">l</a>",
	'<input type="checkbox" checked>',
	"<p>x<br /> \n</p>",
	"<div>x<br /></div>",
	"<option>o",
	"<select><option>a<span>b<option>c</select>",
	"<ruby>a<rp>(<b>x<rt>y<i>z<rp>)</ruby>",
	"<x:1y>t</x:1y><x:y1>u</x:y1>",
	"pre <svg>a\n\nb</svg> post <math>m</math> end",
	"< a>b\n\n<\n<\n<i>c</i>",
);

mt_srand( 11 );
$pieces = array( 'a', 'b', ' ', "\n", "\n\n", '<p>', '</p>', '<div>', '</div>', '<span>', '</span>', '<label>', '</label>', '<br>', '<br />', '<input type="text">', '<ul>', '<li>', '</ul>', '<pre>', '</pre>', '<!-- c -->', '<select>', '<option>', '</select>', '<table>', '<tr>', '<td>', '</table>', '<fieldset>', '</fieldset>', '<h3>', '</h3>', '<em>', '</em>', '<hr>', "\t", 'é', '<dl>', '<dt>', '<dd>', '</dl>' );
for ( $i = 0; $i < 500; $i++ ) {
	$input = '';
	$length = mt_rand( 1, 14 );
	for ( $j = 0; $j < $length; $j++ ) {
		$input .= $pieces[ mt_rand( 0, count( $pieces ) - 1 ) ];
	}
	$cases[] = $input;
}

foreach ( $cases as $input ) {
	echo bin2hex( $input ), "\t", bin2hex( wpcf7_autop( $input ) ), "\n";
}
