<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The block oracle: Kadence Blocks 3.9.5 in PHP WordPress answers each case
// of a JSON lines file (one block: its name, attributes and saved markup, or
// a document of block markup whose first block is the case) with
// the CSS its head walk builds (output_head_data(), as on a classic theme)
// and the Google Fonts it collects, then the CSS render_block() builds (its
// render callback, with the attributes' defaults, as on a block theme) and
// the markup it prints. One line of TSV a case, its fields escaped as
// stripcslashes() reads them, "(fatal error)" where PHP stops. With --schema instead of a file, the
// attributes of the blocks named after it, as registered, in JSON; with
// --tokens, the ids of the design tokens the active library resolves and
// the Advanced Text block's preset typography, in JSON.
// Run in the oracle's container with the plugin in wp-content/plugins:
//   php reference/cases.php <cases.jsonl>
//   php reference/cases.php --schema <block> ...
//   php reference/cases.php --tokens
$_SERVER['HTTP_HOST']                = '127.0.0.1:8081';
$_SERVER['REQUEST_URI']              = '/';
$_SERVER['HTTP_X_HYSCRIBE_OPTIONS']  = 'active_plugins[]=kadence-blocks/kadence-blocks.php';
require '/var/www/html/wp-load.php';

function kb_case_reset() {
	// A case PHP stopped in leaves its rules in the builder.
	Kadence_Blocks_CSS::get_instance()->clear();
	Kadence_Blocks_CSS::$styles        = array();
	Kadence_Blocks_CSS::$head_styles   = array();
	Kadence_Blocks_CSS::$custom_styles = array();
	$fonts = new ReflectionProperty( 'Kadence_Blocks_CSS', 'google_fonts' );
	$fonts->setAccessible( true );
	$fonts->setValue( null, array() );
	Kadence_Blocks_Google_Fonts::$gfonts        = array();
	Kadence_Blocks_Google_Fonts::$footer_gfonts = array();
}

// What a field holds where PHP stopped with an error.
const KB_FATAL = '(fatal error)';

function kb_case_field( $s ) {
	return addcslashes( (string) $s, "\\\t\n\r" );
}

if ( '--schema' === $argv[1] ) {
	$out = array();
	foreach ( array_slice( $argv, 2 ) as $name ) {
		$type = WP_Block_Type_Registry::get_instance()->get_registered( 'kadence/' . $name );
		$out[ $name ] = $type->attributes;
	}
	echo wp_json_encode( $out, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE ), "\n";
	exit;
}

if ( '--tokens' === $argv[1] ) {
	$slug     = kadence_blocks()->get( KadenceWP\KadenceBlocks\Design_Tokens\Database\Active_Token_Library_Store::class )->get();
	$resolver = kadence_blocks()->get( KadenceWP\KadenceBlocks\Design_Tokens\Resolver\Token_Resolver::class );
	$presets  = kadence_blocks()->get( KadenceWP\KadenceBlocks\Design_Tokens\Resolver\Preset_Resolver::class );
	$preset   = $presets->default_preset( 'kadence/advancedheading', $slug );
	echo wp_json_encode(
		array(
			'slug'    => $slug,
			'ids'     => array_keys( $resolver->resolve( $slug )->by_id() ),
			'preset'  => $preset,
			'heading' => $presets->resolve( 'kadence/advancedheading', $preset, $slug ),
		),
		JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE
	), "\n";
	exit;
}

$classes = apply_filters( 'kadence_blocks_blocks_to_generate_post_css', array() );
$lines   = file( $argv[1], FILE_IGNORE_NEW_LINES | FILE_SKIP_EMPTY_LINES );
foreach ( $lines as $line ) {
	$case = json_decode( $line, true );
	if ( isset( $case['doc'] ) ) {
		$block = parse_blocks( $case['doc'] )[0];
		$name  = $block['blockName'];
	} else {
		$name  = 'kadence/' . $case['block'];
		$html  = isset( $case['html'] ) ? $case['html'] : '';
		$block = array(
			'blockName'    => $name,
			'attrs'        => $case['attrs'],
			'innerBlocks'  => array(),
			'innerHTML'    => $html,
			'innerContent' => array( $html ),
		);
	}
	kb_case_reset();
	$css = '';
	try {
		if ( isset( $classes[ $name ] ) ) {
			$classes[ $name ]::get_instance()->output_head_data( $block );
			$css = implode( '', Kadence_Blocks_CSS::$styles ) . implode( '', Kadence_Blocks_CSS::$custom_styles );
		}
	} catch ( Throwable $e ) {
		$css = KB_FATAL;
	}
	$fonts = wp_json_encode( Kadence_Blocks_Google_Fonts::$gfonts, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE );
	kb_case_reset();
	try {
		$rendered   = render_block( $block );
		$render_css = implode( '', Kadence_Blocks_CSS::$styles ) . implode( '', Kadence_Blocks_CSS::$custom_styles );
	} catch ( Throwable $e ) {
		$rendered   = KB_FATAL;
		$render_css = KB_FATAL;
	}
	echo kb_case_field( $case['id'] ), "\t", kb_case_field( $css ), "\t", kb_case_field( $fonts ), "\t", kb_case_field( $render_css ), "\t", kb_case_field( $rendered ), "\n";
}
