<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Random attributes for each legacy block and the CSS GenerateBlocks 2.5.2
// makes of them, one case a line: the block, the attributes as JSON, then
// the compiled CSS as JSON. Runs in the PHP oracle with the plugin active,
// the seed and the count as arguments, the generateblocks option as the
// third (JSON, empty for none), the media queries generateblocks_media_query
// gives as the fourth (JSON):
// With a sixth argument GeneratePress is the active theme, the JSON its
// generate_settings option ({} for none):
//   php css-cases.php <seed> <count> [options] [queries] [rtl] [theme]
if ( ! empty( $argv[6] ) ) {
	// Hooks set before WordPress loads, so that it loads the theme.
	$gb_theme = array( 'template' => 'generatepress', 'stylesheet' => 'generatepress' );
	$gb_set   = json_decode( $argv[6], true );
	if ( $gb_set ) {
		$gb_theme['generate_settings'] = $gb_set;
	}
	foreach ( $gb_theme as $gb_option => $gb_value ) {
		$GLOBALS['wp_filter'][ "pre_option_$gb_option" ][10][] = array(
			'function'      => fn() => $gb_value,
			'accepted_args' => 1,
		);
	}
}
require '/var/www/html/wp-load.php';
if ( ! empty( $argv[6] ) && ! function_exists( 'generate_get_option' ) ) {
	exit( 'GeneratePress did not load' );
}

$seed    = (int) ( $argv[1] ?? 1 );
$count   = (int) ( $argv[2] ?? 100 );
$options = isset( $argv[3] ) && '' !== $argv[3] ? json_decode( $argv[3], true ) : null;
if ( null !== $options ) {
	add_filter( 'pre_option_generateblocks', fn() => $options );
}
if ( ! empty( $argv[5] ) ) {
	add_filter( 'locale', fn() => 'ar' );
	$GLOBALS['wp_locale']->text_direction = 'rtl';
}
if ( ! empty( $argv[4] ) ) {
	$queries = json_decode( $argv[4], true );
	add_filter( 'generateblocks_media_query', fn( $q ) => array_merge( $q, $queries ) );
}
mt_srand( $seed );

$classes = array(
	'container'        => array( 'GenerateBlocks_Block_Container', 'container' ),
	'grid'             => array( 'GenerateBlocks_Block_Grid', 'gridContainer' ),
	'button-container' => array( 'GenerateBlocks_Block_Button_Container', 'buttonContainer' ),
	'button'           => array( 'GenerateBlocks_Block_Button', 'button' ),
	'headline'         => array( 'GenerateBlocks_Block_Headline', 'headline' ),
	'image'            => array( 'GenerateBlocks_Block_Image', 'image' ),
);

function gb_pick( $list ) {
	return $list[ mt_rand( 0, count( $list ) - 1 ) ];
}

function gb_value( $key, $default ) {
	$k = strtolower( $key );
	if ( is_bool( $default ) ) {
		return (bool) mt_rand( 0, 1 );
	}
	if ( is_array( $default ) ) {
		return $default;
	}
	if ( str_contains( $k, 'color' ) && ! str_contains( $k, 'opacity' ) ) {
		return gb_pick( array( '#fff', '#000000', '#1e73be', 'rgba(0,0,0,.5)', 'var(--accent)', '' ) );
	}
	if ( str_contains( $k, 'opacity' ) ) {
		return gb_pick( array( 1, 0.5, 0, '0.3', '' ) );
	}
	if ( str_ends_with( $k, 'unit' ) ) {
		return gb_pick( array( 'px', 'em', '%', 'rem', '' ) );
	}
	if ( str_contains( $k, 'fontweight' ) ) {
		return gb_pick( array( '', 'bold', '700', 'normal' ) );
	}
	if ( str_contains( $k, 'texttransform' ) ) {
		return gb_pick( array( '', 'uppercase', 'none' ) );
	}
	if ( str_contains( $k, 'align' ) || str_contains( $k, 'justify' ) ) {
		return gb_pick( array( '', 'left', 'center', 'right', 'flex-start', 'flex-end', 'space-between', 'stretch', 'floatLeft', 'floatRight', 'floatNone', 'top', 'bottom' ) );
	}
	if ( str_contains( $k, 'display' ) ) {
		return gb_pick( array( '', 'flex', 'block', 'inline-flex', 'none', 'grid' ) );
	}
	if ( str_contains( $k, 'direction' ) ) {
		return gb_pick( array( '', 'row', 'column', 'row-reverse' ) );
	}
	if ( str_contains( $k, 'wrap' ) ) {
		return gb_pick( array( '', 'wrap', 'nowrap' ) );
	}
	if ( str_contains( $k, 'position' ) ) {
		return gb_pick( array( '', 'relative', 'absolute' ) );
	}
	if ( str_contains( $k, 'overflow' ) ) {
		return gb_pick( array( '', 'hidden', 'auto' ) );
	}
	if ( str_contains( $k, 'style' ) ) {
		return gb_pick( array( '', 'solid', 'dashed' ) );
	}
	if ( str_contains( $k, 'family' ) ) {
		return gb_pick( array( '', 'Arial', 'Open Sans' ) );
	}
	if ( str_contains( $k, 'element' ) || 'tagname' === $k ) {
		return gb_pick( array( 'h1', 'h2', 'p', 'div', 'section' ) );
	}
	return gb_pick( array( '', '0', 0, 10, '20', 1.5, '50%', 'auto', '2em', -5, '100' ) );
}

// The object attributes of blockVersion 3 and later, with device variants.
function gb_structured( &$attrs ) {
	$sets = array(
		'sizing'     => array( 'width', 'height', 'minWidth', 'minHeight', 'maxWidth', 'maxHeight', 'flexGrow', 'flexShrink', 'flexBasis', 'order' ),
		'typography' => array( 'fontFamily', 'fontSize', 'lineHeight', 'letterSpacing', 'fontWeight', 'textTransform', 'textAlign' ),
		'spacing'    => array( 'paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft', 'marginTop', 'marginRight', 'marginBottom', 'marginLeft' ),
		'borders'    => array( 'borderTopLeftRadius', 'borderTopRightRadius', 'borderBottomRightRadius', 'borderBottomLeftRadius', 'borderTopWidth', 'borderTopStyle', 'borderTopColor', 'borderRightWidth', 'borderRightStyle', 'borderRightColor', 'borderBottomWidth', 'borderBottomStyle', 'borderBottomColor', 'borderLeftWidth', 'borderLeftStyle', 'borderLeftColor', 'borderTopColorHover', 'borderTopColorCurrent' ),
		'iconStyles' => array( 'width', 'height', 'paddingTop', 'paddingRight', 'paddingBottom', 'paddingLeft' ),
	);
	foreach ( $sets as $set => $keys ) {
		if ( ! mt_rand( 0, 2 ) ) {
			continue;
		}
		$value = array();
		$n     = mt_rand( 1, 8 );
		for ( $i = 0; $i < $n; $i++ ) {
			$key = gb_pick( $keys ) . gb_pick( array( '', '', 'Tablet', 'Mobile' ) );
			$value[ $key ] = str_contains( $key, 'Style' ) ? gb_pick( array( 'solid', 'dashed', '' ) ) : ( str_contains( $key, 'Color' ) ? gb_pick( array( '#000', '', 'red' ) ) : gb_value( $key, '' ) );
		}
		$attrs[ $set ] = $value;
	}
	if ( mt_rand( 0, 1 ) ) {
		$attrs['useGlobalMaxWidth'] = (bool) mt_rand( 0, 1 );
	}
}

$css_props = array();
foreach ( $classes as $name => $class ) {
	$defaults = generateblocks_get_block_defaults()[ $class[1] ];
	$keys     = array_keys( $defaults );
	for ( $i = 0; $i < $count; $i++ ) {
		foreach ( array_keys( $classes ) as $n ) {
			$r = new ReflectionClass( $classes[ $n ][0] );
			foreach ( $r->getProperties( ReflectionProperty::IS_STATIC ) as $p ) {
				$p->setValue( null, $p->getDefaultValue() );
			}
		}
		$attrs = array( 'uniqueId' => substr( md5( "$seed-$name-$i" ), 0, 8 ) );
		if ( mt_rand( 0, 3 ) ) {
			$attrs['blockVersion'] = mt_rand( 1, 4 );
		}
		$n = mt_rand( 1, 25 );
		for ( $j = 0; $j < $n; $j++ ) {
			$key           = gb_pick( $keys );
			$attrs[ $key ] = gb_value( $key, $defaults[ $key ] );
		}
		if ( 'container' === $name && ! mt_rand( 0, 4 ) ) {
			$attrs['bgImage'] = array( 'id' => mt_rand( 0, 1 ) ? 99999 : null, 'image' => array( 'url' => gb_pick( array( 'https://example.com/a b.jpg', 'http://example.org/x.png?y=1&z=2', '/rel/img.webp' ) ) ) );
			if ( null === $attrs['bgImage']['id'] ) {
				unset( $attrs['bgImage']['id'] );
			}
			$attrs['bgOptions'] = array( 'selector' => gb_pick( array( 'element', 'pseudo-element' ) ), 'opacity' => gb_pick( array( 1, 0.5 ) ), 'overlay' => (bool) mt_rand( 0, 1 ), 'position' => 'center center', 'size' => 'cover', 'repeat' => 'no-repeat', 'attachment' => gb_pick( array( '', 'fixed', 'local' ) ) );
		}
		if ( in_array( $name, array( 'container', 'button', 'headline' ), true ) && ! mt_rand( 0, 3 ) ) {
			$attrs['gradient']             = true;
			$attrs['gradientSelector']     = gb_pick( array( 'element', 'pseudo-element' ) );
			$attrs['gradientDirection']    = gb_pick( array( 90, '', 45 ) );
			$attrs['gradientColorOne']     = gb_pick( array( '#ff0000', '' ) );
			$attrs['gradientColorStopOne'] = gb_pick( array( 10, '' ) );
			$attrs['gradientColorTwo']     = gb_pick( array( '#0000ff', '' ) );
		}
		if ( ! mt_rand( 0, 6 ) ) {
			$attrs['blockVersion']   = 1;
			$attrs['useGlobalStyle'] = true;
			$attrs['globalStyleId']  = 'g';
		}
		if ( 'container' === $name && ! mt_rand( 0, 5 ) ) {
			$attrs['shapeDividers'] = array( array( 'shape' => 'gb-waves-1', 'location' => gb_pick( array( 'top', 'bottom' ) ), 'height' => 50, 'heightTablet' => '', 'heightMobile' => '', 'width' => 100, 'widthTablet' => '', 'widthMobile' => '', 'flipHorizontally' => (bool) mt_rand( 0, 1 ), 'zindex' => '', 'color' => '#000' ) );
		}
		if ( mt_rand( 0, 1 ) ) {
			gb_structured( $attrs );
		}
		if ( in_array( $name, array( 'headline', 'button' ), true ) && mt_rand( 0, 1 ) ) {
			$attrs['hasIcon'] = true;
			$attrs['icon']    = '<svg viewBox="0 0 10 10"></svg>';
			if ( mt_rand( 0, 1 ) ) {
				$attrs['removeText'] = (bool) mt_rand( 0, 1 );
				$attrs['iconLocation'] = gb_pick( array( 'left', 'right', 'above' ) );
			}
		}
		if ( 'headline' === $name && mt_rand( 0, 1 ) ) {
			$attrs['hasWrapper'] = true;
		}
		$data = $class[0]::get_css_data( $attrs );
		$css  = generateblocks_get_compiled_css( generateblocks_group_css_data( array(), $data ) );
		echo $name, "\t", wp_json_encode( $attrs ), "\t", wp_json_encode( $css ), "\n";
	}
}
