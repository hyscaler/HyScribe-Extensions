<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// Red_Regex over hand written and generated patterns: whether PCRE compiles
// the regex Redirection builds, is_match() and replace() for each subject.
// Columns: pattern, ignore case, subject, replacement, compiled, matched,
// replaced (- when not matched).
require __DIR__ . '/pure.php';

$build = new ReflectionMethod( 'Red_Regex', 'get_regex' );
function golden( $pattern, $case, $subject, $replacement ) {
	global $build;
	$regex = new Red_Regex( $pattern, $case );
	$compiled = @preg_match( $build->invoke( $regex ), '' ) !== false;
	$matched = $regex->is_match( $subject );
	row( e( $pattern ), $case ? 1 : 0, e( $subject ), e( $replacement ), $compiled ? 'ok' : 'error', $matched ? 1 : 0, $matched ? e( $regex->replace( $replacement, $subject ) ) : '-' );
}

$hand = array_values( array_filter( array_map( 'rtrim', file( __DIR__ . '/regex-patterns.list' ) ), function ( $line ) {
	return $line !== '' && $line[0] !== '#';
} ) );
$subjects = [ '', '/', '/old/page', '/OLD/Page/', '/old/page?x=1&y=2', "/a\nb\n", 'ab@c', "a\tb c", "\xc3\xa9t\xc3\xa9", 'aaa', '/blog/2024/05/post-name', 'a.b', '/x/1/2/3', "\x00a", "A7\x07\x089" ];
$replacements = [ '/new/$1', '\\1-\\2', '${1}x$0', '/$12/$9', '\\\\$1\\$2', '/p?q=$1 r', 'x' ];
foreach ( $hand as $i => $pattern ) {
	$pattern = stripcslashes( $pattern );
	foreach ( $subjects as $j => $subject ) {
		golden( $pattern, ( $i + $j ) % 3 === 0, $subject, $replacements[ ( $i + $j ) % count( $replacements ) ] );
	}
}

// Generated: seeded, so the corpus is the same at every recording.
mt_srand( 20261204 );
$tokens = [ 'a', 'b', 'A', '/', '.', '-', '1', ' ', '\\.', '\\/', '\\d', '\\w', '\\s', '\\D', '\\W', '\\b', '\\B', '[a-c]', '[^/]', '[\\d.]', '[ab]', '[^a]', '(', '(', '(?:', '(?i)', ')', ')', '|', '*', '+', '?', '*?', '+?', '??', '{2}', '{1,2}', '{0,}', '{2,}?', '^', '$', '\\A', '\\z', '\\Z', '[[:alpha:]]', '\\x41', '\\n', '{', '}', ']', '@' ];
$alphabet = [ 'a', 'b', 'A', 'B', '/', '.', '-', '1', '2', ' ', "\n", '?', '=', '&' ];
for ( $n = 0; $n < 4000; $n++ ) {
	$pattern = '';
	$length = mt_rand( 1, 8 );
	for ( $t = 0; $t < $length; $t++ ) {
		$pattern .= $tokens[ mt_rand( 0, count( $tokens ) - 1 ) ];
	}
	for ( $s = 0; $s < 3; $s++ ) {
		$subject = '';
		$length = mt_rand( 0, 10 );
		for ( $c = 0; $c < $length; $c++ ) {
			$subject .= $alphabet[ mt_rand( 0, count( $alphabet ) - 1 ) ];
		}
		golden( $pattern, mt_rand( 0, 1 ) === 1, $subject, $replacements[ mt_rand( 0, count( $replacements ) - 1 ) ] );
	}
}
