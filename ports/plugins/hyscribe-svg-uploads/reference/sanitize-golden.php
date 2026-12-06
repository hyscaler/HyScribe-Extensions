<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// Safe SVG's `Svg_Sanitizer::sanitize_markup()` over each case of the
// corpus, a line each: the case, the sanitized markup (`false`, `error`
// where PHP throws and the upload fails, the bytes escaped, or past 4000
// bytes their CRC-32 and length), and what
// `svg_dimensions()` reads back from a file holding that markup (`-` when
// there is none): width and height as big-endian doubles in hexadecimal,
// the orientation and the `intval()` of each, or `false`.

require '/var/www/html/wp-load.php';
require_once WP_PLUGIN_DIR . '/safe-svg/safe-svg.php';

$corpus = $argv[1];

function hyscribe_escape( string $bytes ): string {
	return preg_replace_callback(
		'/[\x00-\x1F\x5C\x7F-\xFF]/',
		static function ( $match ) {
			$map = array( '\\' => '\\\\', "\t" => '\t', "\n" => '\n', "\r" => '\r' );
			return $map[ $match[0] ] ?? sprintf( '\x%02x', ord( $match[0] ) );
		},
		$bytes
	);
}

$cases    = array();
$iterator = new RecursiveIteratorIterator( new RecursiveDirectoryIterator( $corpus, FilesystemIterator::SKIP_DOTS ) );
foreach ( $iterator as $file ) {
	$path = substr( $file->getPathname(), strlen( $corpus ) + 1 );
	if ( 'generated.tsv' !== $path ) {
		$cases[ $path ] = static fn() => file_get_contents( $file->getPathname() );
	}
}
ksort( $cases, SORT_STRING );
foreach ( file( "$corpus/generated.tsv", FILE_IGNORE_NEW_LINES ) as $line ) {
	if ( '' === $line || '#' === $line[0] ) {
		continue;
	}
	list( $name, $head, $open, $count, $middle, $close, $tail ) = array_map( 'stripcslashes', explode( "\t", $line ) );
	$cases[ "gen:$name" ] = static function () use ( $head, $open, $count, $middle, $close, $tail ) {
		$svg = $head;
		for ( $i = 0; $i < (int) $count; $i++ ) {
			$svg .= strtr( $open, array( '{i}' => $i, '{j}' => $i + 1 ) );
		}
		$svg .= $middle;
		for ( $i = (int) $count - 1; $i >= 0; $i-- ) {
			$svg .= strtr( $close, array( '{i}' => $i, '{j}' => $i + 1 ) );
		}
		return $svg . $tail;
	};
}

$file = sys_get_temp_dir() . '/hyscribe-safe-svg-dimensions.svg';
add_filter( 'get_attached_file', static fn() => $file );
$dimensions = new ReflectionMethod( \SafeSvg\safe_svg::class, 'svg_dimensions' );
$plugin     = new \SafeSvg\safe_svg();

foreach ( $cases as $name => $read ) {
	try {
		$clean = \SafeSvg\Svg_Sanitizer::sanitize_markup( $read() );
	} catch ( \Throwable $error ) {
		$clean = $error;
	}
	if ( $clean instanceof \Throwable ) {
		$out   = 'error';
		$clean = false;
	} elseif ( false === $clean ) {
		$out = 'false';
	} elseif ( strlen( $clean ) > 4000 ) {
		$out = sprintf( 'crc32:%08x:%d', crc32( $clean ), strlen( $clean ) );
	} else {
		$out = 'out:' . hyscribe_escape( $clean );
	}
	$size = '-';
	if ( false !== $clean ) {
		file_put_contents( $file, $clean );
		$found = $dimensions->invoke( $plugin, 999999 );
		$size  = false === $found ? 'false' : implode(
			' ',
			array(
				bin2hex( pack( 'E', $found['width'] ) ),
				bin2hex( pack( 'E', $found['height'] ) ),
				$found['orientation'],
				intval( $found['width'] ),
				intval( $found['height'] ),
			)
		);
	}
	echo $name, "\t", $out, "\t", $size, "\n";
}
unlink( $file );
