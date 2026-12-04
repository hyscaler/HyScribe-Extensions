<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// mb_strtolower( $text, 'UTF-8' ): each code point it changes, then texts
// with invalid sequences and final sigmas. Rows: <text> <lower>.
require __DIR__ . '/pure.php';

for ( $cp = 0; $cp <= 0x10ffff; $cp++ ) {
	if ( $cp >= 0xd800 && $cp <= 0xdfff ) {
		continue;
	}
	$char = mb_chr( $cp, 'UTF-8' );
	$lower = mb_strtolower( $char, 'UTF-8' );
	if ( $lower !== $char ) {
		row( e( $char ), e( $lower ) );
	}
}
foreach ( [ "\xff", "a\xc3", "\xc3\x28", "\xe2\x82", "\xe2\x82\x28", "\xf0\x9f\x98", "\xf4\x90\x80\x80", "\xed\xa0\x80", "\xc0\xaf", "\x80\x80", "A\xffB", 'ΣΑΣ', 'ΑΣ.', 'Σ', 'aΣ', 'aΣb', 'Σa', "aΣ\xff", "aΣ'", "a'Σ", 'İ', 'ẞ', 'ǅ' ] as $text ) {
	row( e( $text ), e( mb_strtolower( $text, 'UTF-8' ) ) );
}
