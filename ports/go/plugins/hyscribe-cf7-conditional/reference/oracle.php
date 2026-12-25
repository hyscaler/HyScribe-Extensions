<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for golden.sh: Contact Form 7 and Conditional Fields
// for Contact Form 7 active without writing `active_plugins`.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'contact-form-7/wp-contact-form-7.php';
		$plugins[] = 'cf7-conditional-fields/conditional-fields.php';
		return array_values( array_unique( $plugins ) );
	}
);
