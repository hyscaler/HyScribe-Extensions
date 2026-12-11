<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// A must-use plugin for the recording: a request with `hs_rtl` is answered
// as a right to left site, and one with `hs_inherit` as a site whose
// buttons inherit the theme's style (the `uag_btn_inherit_from_theme` setting).
add_action(
	'init',
	function () {
		global $wp_locale;
		if ( isset( $_GET['hs_rtl'] ) ) {
			$wp_locale->text_direction = 'rtl';
		}
	},
	0
);
if ( isset( $_GET['hs_inherit'] ) ) {
	add_filter(
		'pre_option_uag_btn_inherit_from_theme',
		function () {
			return 'enabled';
		}
	);
}
