<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// The PHP the port reimplements, over fixed and seeded random cases, as
// tests/golden/helpers.tsv rows: kind, input and output, both as JSON.
// Run in the PHP oracle with Stackable active; it writes nothing.

// Firefox's user agent, for Stackable to define its alignment polyfills.
$_SERVER['HTTP_USER_AGENT'] = 'Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0';
define( 'WP_USE_THEMES', false );
require '/var/www/html/wp-load.php';

function stk_row( $kind, $input, $output ) {
	$flags = JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE | JSON_INVALID_UTF8_SUBSTITUTE;
	echo $kind, "\t", json_encode( $input, $flags ), "\t", json_encode( $output, $flags ), "\n";
}

// parse_blocks().
$docs = array(
	'',
	'plain text',
	'<!-- wp:paragraph --><p>a</p><!-- /wp:paragraph -->',
	"before<!-- wp:stackable/text {\"uniqueId\":\"abc1234\"} -->\n<p>x</p>\n<!-- /wp:stackable/text -->after",
	'<!-- wp:stackable/columns {"a":1} --><div><!-- wp:stackable/column --><p>1</p><!-- /wp:stackable/column --> mid <!-- wp:stackable/column {"b":[1,2]} /--></div><!-- /wp:stackable/columns -->',
	'<!-- wp:spacer /-->',
	'<!-- wp:spacer {"h":"10px"} /--><!-- wp:spacer /-->',
	'<!-- wp:x {"bad":} --><p>bad json</p><!-- /wp:x -->',
	'<!-- wp:x {"s":"a}b"} --><p></p><!-- /wp:x -->',
	'<!-- wp:x ["list"] --><p></p><!-- /wp:x -->',
	'<!-- wp:x 123 --><p></p><!-- /wp:x -->',
	'<!-- wp:a --><!-- wp:b --><p>unclosed</p>',
	'<!-- /wp:orphan --><p>after orphan</p>',
	'<!-- wp:a --><p>x</p><!-- /wp:b --><p>y</p><!-- /wp:a -->',
	'<!--wp:nospace--><p>n</p><!--/wp:nospace-->',
	'<!-- wp:my-plugin/block-name {"k":"\u003cb\u003e"} --><p>ns</p><!-- /wp:my-plugin/block-name -->',
	'<!-- wp:UPPER --><p>u</p><!-- /wp:UPPER -->',
	"<!-- wp:a\t{\"x\":1}\n--><p>ws</p><!--  /wp:a  -->",
	'<!-- wp:a {"x":1}--><p>no space</p><!-- /wp:a -->',
	'<!-- wp:a {"x":{"y":{"z":[true,false,null,1.5,-2,"s"]}}} --><p>deep</p><!-- /wp:a -->',
	'text <!-- wp:a /--> text <!-- wp:b --> in <!-- wp:c /--> b <!-- /wp:b --> end',
	'<!-- wp:a {"emoji":"\ud83d\ude00","esc":"\"q\"","sl":"a\/b"} /-->',
	'<!-- wp:a {"n":1e3,"m":0.1,"big":12345678901234567890} /-->',
	'<!-- wp:a {} /-->',
	'<!-- wp:a {"":1} /-->',
);
foreach ( $docs as $doc ) {
	stk_row( 'parse', $doc, parse_blocks( $doc ) );
}

// strip_tags() with and without '<br>' allowed, and wp_strip_all_tags().
$texts = array(
	'plain',
	'<b>bold</b> and <i>italic</i>',
	'a<br>b<br/>c<BR />d',
	'<p class="x">para</p>',
	'<script>alert(1)</script>after',
	'<style>p{}</style>styled',
	'1 < 2 and 3 > 2',
	'<a href="x>y">link</a>',
	"<a href='x>y'>single</a>",
	'<!-- comment -->visible<!-- other',
	'<?php echo 1; ?>php',
	'<?xml version="1.0"?>xml',
	'<!DOCTYPE html>doc',
	'unclosed <b',
	'< b>space</b>',
	'<<b>>double',
	"line\n<br>\nbreak",
	'<img src="a.jpg" alt="<b>">img',
	'x<y>z</y>',
	'<p>a</p><p>b</p>',
	'tab<	b>t</b>',
	'<br class="x">',
	'<brx>no</brx>',
	"  spaced   text\t\n  ",
	'&amp; &lt;b&gt;',
	'<a b="c"d>e</a>',
	'<p onclick="x()">click</p>',
	'"<b>"',
	"it's <b>'quoted'</b>",
	'<textarea><b></textarea>',
);
foreach ( $texts as $text ) {
	stk_row( 'striptags-br', $text, strip_tags( $text, '<br>' ) );
	stk_row( 'striptags', $text, strip_tags( $text ) );
	stk_row( 'strip-all', $text, wp_strip_all_tags( $text ) );
	stk_row( 'strip-all-breaks', $text, wp_strip_all_tags( $text, true ) );
}

// The style engine with Stackable's safecss filter.
$rules = array(
	array( array( 'selector' => ':root', 'declarations' => array( '--a' => '1px', '--b' => 'red' ) ) ),
	array( array( 'selector' => ':root', 'declarations' => array( '--a' => 'url(https://example.org/a.png)', '--b' => 'url(javascript:alert(1))', '--c' => 'url("data:image/png;base64,xx")' ) ) ),
	array( array( 'selector' => ':root', 'declarations' => array( '--a' => 'calc(1px + 2px)', '--b' => 'color-mix(in srgb, red 50%, blue)', '--c' => 'var(--x, 2px)', '--d' => 'min(1px, max(2px, clamp(1px, 2vw, 3px)))' ) ) ),
	array( array( 'selector' => ':root', 'declarations' => array( '--a' => 'expression(alert(1))', '--b' => 'a\\b', '--c' => 'a/*b*/', '--d' => 'x & y', '--e' => 'a=b', '--f' => 'a}b', '--g' => 'a(b' ) ) ),
	array( array( 'selector' => ':root', 'declarations' => array( '--a' => '', '--b' => ' ', '--c' => 5, '--d' => array( 'x' ), '--e' => '<b>tag</b>' ) ) ),
	array(
		array( 'selector' => ':root', 'declarations' => array( '--a' => '1px' ) ),
		array( 'rules_group' => '@media (max-width:1023px)', 'selector' => ':root', 'declarations' => array( '--a' => '2px' ) ),
		array( 'rules_group' => '@media (max-width:1023px)', 'selector' => ':root', 'declarations' => array( '--b' => '3px' ) ),
		array( 'selector' => ':root', 'declarations' => array( '--c' => '4px' ) ),
	),
	array( array( 'selector' => ':root', 'declarations' => array( '--Weird Key!' => '1px', '--ok_key-2' => '2px', '-- spaced' => '3px' ) ) ),
	array( array( 'selector' => ':root', 'declarations' => array( '--a' => 'rgba(0, 0, 0, 0.5)', '--b' => 'linear-gradient(90deg, red 0%, blue 100%)', '--c' => 'translate(1px)' ) ) ),
	array( array( 'selector' => ':root', 'declarations' => array( '--a' => 'url(  /relative.png  )', '--b' => "url('https://x.org/a b.png')", '--c' => 'url(http://x.org/a.png) url(ftp://x.org)' ) ) ),
	array( array( 'selector' => ':root', 'declarations' => array() ) ),
);
foreach ( $rules as $set ) {
	stk_row( 'stylesheet', $set, wp_style_engine_get_stylesheet_from_css_rules( $set, array( 'prettify' => false ) ) );
}

// Global Spacing and Borders, and Global Buttons and Icons.
$layouts = array(
	array( 'block-margin-bottom' => array( 'desktop' => 30, 'tablet' => 20, 'mobile' => 1.5, 'mobileUnit' => 'em' ) ),
	array( 'container-padding' => array( 'desktop' => array( 'top' => 10, 'bottom' => 12 ), 'tablet' => array( 'left' => 5 ), 'mobile' => array( 'right' => '3' ), 'desktopUnit' => 'rem' ) ),
	array( 'container-border-radius' => array( 'desktop' => 8, 'desktopHover' => 12, 'desktopParentHover' => 14, 'tabletHover' => '2' ) ),
	array( 'button-box-shadow' => array( 'desktop' => '0 0 2px rgba(0, 0, 0, 0.5)', 'desktopHover' => '1px 1px 0 rgba(255, 128, 0, 1)', 'tablet' => 'inset 0 0 4px rgba(16, 32, 48, 0.25)' ) ),
	array( 'button-background-color' => array( 'desktop' => 'rgba(10, 20, 30, 0.4)', 'desktopHover' => '#222222' ) ),
	array( 'icon-size' => array( 'desktop' => 40, 'tablet' => '2', 'tabletUnit' => 'rem' ), 'button-icon-size' => array( 'mobile' => 12 ) ),
	array( 'button-padding' => array( 'desktop' => array( 'left' => 20, 'right' => 20 ) ), 'icon-button-padding' => array( 'tablet' => array( 'top' => 1 ) ) ),
	array( 'column-margin' => array( 'desktop' => array( 'top' => 1, 'right' => 2, 'bottom' => 3, 'left' => 4 ), 'mobile' => array() ) ),
	array( 'x' => array( 'desktop' => 'auto' ) ),
	array(),
	array( 'image-border-radius' => array( 'desktop' => 0, 'tablet' => '0', 'mobile' => -1 ), 'columns-column-gap' => array( 'tablet' => 2.5 ) ),
	array( 'container-box-shadow' => array( 'desktop' => 'rgba(0,0,0,.2) 0 0 1px', 'tablet' => '0 0 1px rgba(1,2,3)' ) ),
	array( 'block-margin-bottom' => array( 'desktop' => array( 'top' => 'var(--a)' ), 'tablet' => ' var(--b)' ), 'unknown-prop' => array( 'desktop' => array( 'top' => 1 ), 'tablet' => array( 'left' => 2 ) ) ),
	array( 'container-box-shadow' => array( 'desktop' => "0 0 1px rgba(1,2,3,.5)\n", 'tablet' => 'x rgba(1,2,3,.4) 0 rgba(4,5,6,.5)', 'mobile' => "a rgba(1,1,1,1)\nb" ) ),
);
foreach ( $layouts as $layout ) {
	add_filter( 'pre_option_stk_case_layout', function () use ( $layout ) { return $layout; } );
	stk_row( 'layouts', $layout, (string) Stackable_Global_Settings::generate_global_block_layouts( 'stk_case_layout', 'Case' ) );
	remove_all_filters( 'pre_option_stk_case_layout' );
}

// The optimized CSS of seeded random block content.
mt_srand( 20251 );
$selectors = array( '', ' .stk-block-heading__text', ' a', ':hover', ' .stk-button:hover', ' .x, .stk-%s .y', ':is(.a,.b) p', ' > .stk-inner-blocks', ' .stk-img' );
$props     = array( 'color:red', 'margin:0 !important', 'opacity:.5', 'transform:translate(1px,2px)', 'background:url(a.png)', 'font-family:"Open Sans"', 'color:!#stk_dynamic/x!#' );
$media     = array( '', '@media screen and (max-width:1023px)', '@media screen and (max-width:767px)', '@media screen and (min-width:768px)', '@media screen and (min-width:1024px)', '@media screen and (min-width:768px) and (max-width:1023px)', '@media print' );
$ids       = array( 'aaa1111', 'bbb2222', 'ccc3333', 'aaa1111', '1234567', 'fff0000' );
for ( $i = 0; $i < 40; $i++ ) {
	$content = '';
	$n       = mt_rand( 1, 4 );
	for ( $b = 0; $b < $n; $b++ ) {
		$id    = $ids[ mt_rand( 0, count( $ids ) - 1 ) ];
		$css   = '';
		$rules = mt_rand( 0, 4 );
		for ( $r = 0; $r < $rules; $r++ ) {
			$rule = '.stk-' . $id . sprintf( $selectors[ mt_rand( 0, count( $selectors ) - 1 ) ], $id ) . '{' . $props[ mt_rand( 0, count( $props ) - 1 ) ] . '}';
			$m    = $media[ mt_rand( 0, count( $media ) - 1 ) ];
			$css .= '' === $m ? $rule : $m . '{' . $rule . '}';
		}
		$attrs = 0 === mt_rand( 0, 6 ) ? '' : ' {"uniqueId":"' . $id . '"}';
		$style = 0 === mt_rand( 0, 5 ) ? '' : '<style>' . $css . '</style>';
		$inner = 0 === mt_rand( 0, 3 ) ? '<!-- wp:stackable/text {"uniqueId":"ddd4444"} --><div class="stk-ddd4444"><style>.stk-ddd4444{color:blue}</style></div><!-- /wp:stackable/text -->' : '';
		$name  = 0 === mt_rand( 0, 5 ) ? 'paragraph' : 'stackable/heading';
		$content .= '<!-- wp:' . $name . $attrs . ' --><div class="stk-' . $id . '">' . $style . $inner . '<p>t</p></div><!-- /wp:' . $name . ' -->';
	}
	$raw = array();
	Stackable_CSS_Optimize::parse_blocks( parse_blocks( $content ), $raw );
	$only = array();
	foreach ( $raw as $block_styles ) {
		foreach ( $block_styles as $block_style ) {
			$only[] = $block_style[1];
		}
	}
	stk_row( 'optimize', $content, array( count( $only ) ? Stackable_CSS_Optimize::generate_css( $only ) : '', $raw ) );
}

foreach ( array( '{"uniqueId":true}', '{"uniqueId":false}', '{"uniqueId":1.5}', '{"uniqueId":null}', '{"uniqueId":12}', '{"uniqueId":"x y"}' ) as $attrs ) {
	$content = '<!-- wp:stackable/text ' . $attrs . ' --><div><style>.stk-abc1234{color:red}</style></div><!-- /wp:stackable/text -->';
	$raw     = array();
	Stackable_CSS_Optimize::parse_blocks( parse_blocks( $content ), $raw );
	$only = array();
	foreach ( $raw as $block_styles ) {
		foreach ( $block_styles as $block_style ) {
			$only[] = $block_style[1];
		}
	}
	stk_row( 'optimize', $content, array( count( $only ) ? Stackable_CSS_Optimize::generate_css( $only ) : '', $raw ) );
}

// JSON.
$json = array( '{"a":1}', '[1,"2",3.5,true,null]', '{"a":{"b":[]}}', '"\u00e9\u2028"', '1e2', '-0', '0.1', '{"a":1,"a":2}', '[', '{"a":}', '"\ud83d"', '{"1":"x","0":"y"}', '  [ 1 , 2 ]  ', '"a\/b\\\\c"', '12345678901234567890', '{}', '[]' );
foreach ( $json as $j ) {
	$decoded = json_decode( $j, true );
	stk_row( 'json', $j, array( null === $decoded && 'null' !== $j ? 'invalid' : 'ok', wp_json_encode( $decoded ), json_encode( $decoded, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ) ) );
}

// The video schema's offset for the site's zone.
$video = new Stackable_Video_Popup_Schema();
foreach ( array( '0', '5.5', '-3.5', '5.75', '-0.5', '14', '', 'x', '-11' ) as $offset ) {
	add_filter( 'pre_option_gmt_offset', function () use ( $offset ) { return $offset; } );
	stk_row( 'zone', array( null, $offset ), $video->get_upload_date_timezone( null ) );
	stk_row( 'zone', array( '+05:00', $offset ), $video->get_upload_date_timezone( '+05:00' ) );
	remove_all_filters( 'pre_option_gmt_offset' );
}

// the_excerpt over plain text, as the Posts block hands it.
$excerpts = array(
	'Plain words.',
	'It\'s "quoted" -- and ... more',
	"First paragraph.\n\nSecond paragraph.\nWith a line.",
	'Rock \'n\' roll, \'90s and "nested \'quotes\'"',
	'A - B --- C',
	'Welcome to WordPress. This is your first post. Edit or delete it,&hellip;',
	'(parenthesised "quote")',
	'x...y',
	"Trailing space \n",
);
foreach ( $excerpts as $text ) {
	stk_row( 'excerpt', $text, apply_filters( 'the_excerpt', $text ) );
}

// Global typography of one tag, over seeded random styles.
$settings = new Stackable_Global_Settings();
$sizes    = array( 16, 50, 51, 72.5, '24', '1.5', 0, -3, '', 'abc', '60px', 1000000, -1000000, null, 'var(--wp--preset--font-size--large)' );
$units    = array( 'px', 'em', 'rem', '%', '', 'vw' );
$keys     = array( 'fontFamily', 'fontSize', 'tabletFontSize', 'mobileFontSize', 'fontWeight', 'textTransform', 'lineHeight', 'tabletLineHeight', 'mobileLineHeight', 'letterSpacing', 'tabletLetterSpacing', 'mobileLetterSpacing', 'fontSizeUnit', 'tabletFontSizeUnit', 'mobileFontSizeUnit', 'lineHeightUnit', 'tabletLineHeightUnit', 'mobileLineHeightUnit', 'fontStyle' );
$families = array( 'Roboto', 'serif', 'Sans-Serif', 'monospace', 'serif-alt', 'var(--wp--preset--font-family--x)', 'Open Sans' );
mt_srand( 7 );
for ( $i = 0; $i < 60; $i++ ) {
	$styles = array();
	foreach ( $keys as $key ) {
		if ( mt_rand( 0, 2 ) ) {
			continue;
		}
		if ( 'fontFamily' === $key ) {
			$styles[ $key ] = $families[ mt_rand( 0, count( $families ) - 1 ) ];
		} elseif ( str_ends_with( $key, 'Unit' ) ) {
			$styles[ $key ] = $units[ mt_rand( 0, count( $units ) - 1 ) ];
		} elseif ( in_array( $key, array( 'fontWeight', 'textTransform', 'fontStyle' ), true ) ) {
			$styles[ $key ] = array( '700', 'uppercase', 'italic', 400, '' )[ mt_rand( 0, 4 ) ];
		} else {
			$styles[ $key ] = $sizes[ mt_rand( 0, count( $sizes ) - 1 ) ];
		}
	}
	stk_row( 'typography', $styles, $settings->generate_typography_styles( '.x h2', $styles ) );
}

// intval() and the escaping functions.
foreach ( array( '12abc', '  3', '1e3', '-0x1A', '9999999999999999999', '-9999999999999999999', '1.9', '-1.9', '', 'abc', ' +4 ', "\n5", '0b11', '1e400', '.5', '5.', 7, -7, 2.5, -2.5, true, false, null, 1e18, 1e19, -1e19, 3e19, -3e19, 1.8e19, '1e19', '-1e19', '0x10', '07', array(), array( 1 ) ) as $v ) {
	stk_row( 'intval', $v, intval( $v ) );
}
foreach ( array( 'a & b', '&amp; &lt; &#039; &#39; &#x27; &#xZZ; &bogus; &nbsp; &copy &hellip;', '"double" \'single\'', '<b>', '&#0; &#65; &#x41; &#1114112;', 'caf&eacute; & cr&egrave;me', '&', '&;', '&#;' ) as $v ) {
	stk_row( 'esc_html', $v, esc_html( $v ) );
	stk_row( 'esc_attr', $v, esc_attr( $v ) );
}

// The Posts block's query.
foreach ( array(
	array(),
	array( 'taxonomy' => '3,4', 'taxonomyType' => 'category' ),
	array( 'taxonomy' => '5', 'taxonomyType' => 'post_tag', 'taxonomyFilterType' => '__not_in' ),
	array( 'taxonomy' => '6,7', 'taxonomyType' => 'genre', 'taxonomyFilterType' => '__not_in' ),
	array( 'taxonomy' => '8', 'taxonomyType' => 'genre' ),
	array( 'type' => 'page', 'numberOfItems' => '2', 'orderBy' => 'title', 'order' => 'asc', 'taxonomy' => '' ),
	array( 'type' => '', 'numberOfItems' => null ),
) as $attrs ) {
	stk_row( 'postsquery', $attrs, generate_post_query_from_stackable_posts_block( $attrs ) );
}

// Native block detection with the global typography's state.
foreach ( array(
	array( '<p>x</p>', 'core/paragraph', true, true ),
	array( '<p>x</p>', 'core/paragraph', true, false ),
	array( '<h2>x</h2>', 'core/heading', false, true ),
	array( '<h2>x</h2>', 'core/heading', true, true ),
	array( '<div>x</div>', 'core/html', true, true ),
	array( '<div>x</div>', 'core/group', true, true ),
	array( 'no tag', 'core/group', true, true ),
	array( '<!-- c -->', 'core/group', true, true ),
	array( '<div>x</div>', 'stackable/text', true, true ),
	array( '<div>x</div>', 'mine/core/x', true, true ),
) as $case ) {
	$detect = new Stackable_Global_Settings();
	$detect->generated_typography_css         = 'x';
	$detect->generated_body_typography_css    = $case[3];
	$detect->generated_heading_typography_css = $case[2];
	stk_row( 'detect', $case, $detect->typography_detect_native_blocks( $case[0], array( 'blockName' => $case[1] ) ) );
}

// The alignment polyfill of margins over seeded random block markup.
mt_srand( 11 );
$classes = array( 'stk-block-content', 'stk-inner-blocks', 'stk--column-flex', 'stk--block-margin-top-auto', 'stk--block-margin-bottom-auto', 'stk--height-100-polyfill', 'stk-column', 'x' );
$tags    = array( 'div', 'section', 'p', 'img', 'br', 'span' );
for ( $i = 0; $i < 60; $i++ ) {
	$html = '<div class="stk-block stk-a">';
	$n    = mt_rand( 1, 7 );
	for ( $t = 0; $t < $n; $t++ ) {
		$tag  = $tags[ mt_rand( 0, count( $tags ) - 1 ) ];
		$list = array();
		for ( $c = mt_rand( 0, 3 ); $c > 0; $c-- ) {
			$list[] = $classes[ mt_rand( 0, count( $classes ) - 1 ) ];
		}
		$attrs = array( '', ' data-x="1"', " title='a > b'", ' hidden', ' id=plain' )[ mt_rand( 0, 4 ) ];
		$class = array( ' class="%s"', " class='%s'", ' CLASS="%s"', ' class = "%s"', '' )[ mt_rand( 0, 4 ) ];
		$html .= '<' . $tag . $attrs . ( '' === $class ? '' : sprintf( $class, implode( ' ', $list ) ) ) . ( mt_rand( 0, 5 ) ? '' : ' /' ) . '>';
		$html .= array( 'text', '<!-- c -->', '', '<!-- <div class="stk-inner-blocks"> -->' )[ mt_rand( 0, 3 ) ];
		if ( ! in_array( $tag, array( 'img', 'br' ), true ) && mt_rand( 0, 1 ) ) {
			$html .= '</' . $tag . '>';
		}
	}
	$html .= '</div>';
	stk_row( 'margin', $html, stackable_render_block_alignment_frontend_polyfill( $html, array( 'blockName' => 'stackable/column' ) ) );
}
