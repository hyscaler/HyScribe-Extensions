<?php
// SPDX-License-Identifier: AGPL-3.0-or-later
//
// The states golden.sh records pages in: each is a function that sets or
// resets the theme mods and options the state needs. The first state is the
// default: no mods set. Each state's key is its name in the goldens.

return array(
	'default' => function () {},

	'left-sidebar' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array( 'site-sidebar-layout' => 'left-sidebar' )
		) );
	},

	'no-sidebar' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array( 'site-sidebar-layout' => 'no-sidebar' )
		) );
	},

	'full-width-header' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array( 'header-main-layout-width' => 'full' )
		) );
	},

	'custom-colours' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array(
				'text-color'         => '#333333',
				'theme-color'        => '#0274be',
				'link-color'         => '#0274be',
				'link-h-color'       => '#3a3a3a',
				'heading-base-color' => '#1e73be',
			)
		) );
	},

	'custom-footer' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array(
				'footer-sml-layout'    => 'footer-sml-layout-1',
				'footer-sml-section-1' => 'Copyright &copy; [current_year] [site_title]',
				'footer-sml-section-2' => 'Powered by Astra',
			)
		) );
	},

	'scroll-to-top' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array( 'scroll-to-top-enable' => true )
		) );
	},

	'comments-disabled' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array( 'enable-comments-area' => false )
		) );
	},

	'custom-typography' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array(
				'body-font-family'     => 'Roboto',
				'headings-font-family' => 'Montserrat',
				'headings-font-weight' => '700',
			)
		) );
	},

	'narrow-container' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array( 'site-content-width' => 900, 'narrow-container-max-width' => 650 )
		) );
	},

	'box-layout' => function () {
		set_theme_mod( 'astra-settings', array_merge(
			get_option( 'astra-settings', array() ),
			array( 'site-layout' => 'ast-box-layout' )
		) );
	},
);
