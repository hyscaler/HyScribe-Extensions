<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
// A must-use plugin for golden.sh: Contact Form 7 and CF7 to Webhook
// active for the run, without their activation.

add_filter(
	'option_active_plugins',
	function ( $plugins ) {
		$plugins   = (array) $plugins;
		$plugins[] = 'contact-form-7/wp-contact-form-7.php';
		$plugins[] = 'cf7-to-zapier/cf7-to-zapier.php';
		return array_values( array_unique( $plugins ) );
	}
);
