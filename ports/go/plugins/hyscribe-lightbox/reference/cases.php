<?php
// SPDX-License-Identifier: GPL-3.0-only
//
// The front end cases of the goldens: the options each stores (answered by
// oracle.php, nothing written) and the strings a filter of another plugin
// appends to the plugin's own hooks.

$lbx_all = array(
	'fancybox_enableInline'      => '1',
	'fancybox_enablePDF'         => '1',
	'fancybox_enableSWF'         => '1',
	'fancybox_enableSVG'         => '1',
	'fancybox_enableYoutube'     => '1',
	'fancybox_enableVimeo'       => '1',
	'fancybox_enableDailymotion' => '1',
	'fancybox_enableiFrame'      => '1',
);

$lbx_colors = array(
	'fancybox_backgroundColor'  => '#ffeedd',
	'fancybox_paddingColor'     => '#112233',
	'fancybox_textColor'        => '#445566',
	'fancybox_titleColor'       => '#778899',
	'fancybox_borderRadius'     => '6',
	'fancybox_overlaySpotlight' => '1',
	'fancybox_compatIE8'        => '1',
);

$lbx_cases = array();
foreach ( array( 'classic', 'legacy', 'fancyBox2' ) as $lbx_version ) {
	$v = array( 'fancybox_scriptVersion' => $lbx_version );
	$lbx_cases += array(
		"$lbx_version-default"       => array( 'options' => $v ),
		"$lbx_version-all"           => array( 'options' => $v + $lbx_all ),
		"$lbx_version-gallery-off"   => array( 'options' => $v + array( 'fancybox_autoGallery' => '' ) ),
		"$lbx_version-gallery-all"   => array( 'options' => $v + array( 'fancybox_autoGallery' => 'all' ) ),
		"$lbx_version-gallery-2"     => array( 'options' => $v + array( 'fancybox_autoGallery' => '2' ) ),
		"$lbx_version-gallery-custom" => array( 'options' => $v + array( 'fancybox_autoGallery' => 'custom', 'fancybox_autoSelector' => '.entry-content,.my-gallery' ) ),
		"$lbx_version-custom-empty"  => array( 'options' => $v + array( 'fancybox_autoGallery' => 'custom', 'fancybox_autoSelector' => '' ) ),
		"$lbx_version-links"         => array( 'options' => $v + array( 'fancybox_autoAttributeLimit' => 'links' ) ),
		"$lbx_version-sections"      => array( 'options' => $v + array( 'fancybox_autoAttributeLimit' => 'sections', 'fancybox_autoGallery' => '1' ) ),
		"$lbx_version-sections-off"  => array( 'options' => $v + array( 'fancybox_autoAttributeLimit' => '1', 'fancybox_autoGallery' => 'disabled', 'fancybox_autoSelector' => '' ) ),
		"$lbx_version-sections-all"  => array( 'options' => $v + array( 'fancybox_autoAttributeLimit' => 'sections', 'fancybox_autoGallery' => 'all' ) ),
		"$lbx_version-autoclick-link" => array( 'options' => $v + array( 'fancybox_autoClick' => 'link', 'fancybox_delayClick' => '500' ) ),
		"$lbx_version-autoclick-hash" => array( 'options' => $v + array( 'fancybox_autoClick' => 'hash' ) ),
		"$lbx_version-autoclick-first" => array( 'options' => $v + array( 'fancybox_autoClick' => 'first', 'fancybox_delayClick' => '' ) ),
		"$lbx_version-autoclick-none" => array( 'options' => $v + array( 'fancybox_autoClick' => 'none' ) ),
		"$lbx_version-autoclick-img" => array( 'options' => $v + array( 'fancybox_autoClick' => 'IMG' ) ),
		"$lbx_version-autoclick-pdf" => array( 'options' => $v + $lbx_all + array( 'fancybox_autoClick' => 'PDF' ) ),
		"$lbx_version-exclude"       => array( 'options' => $v + array( 'fancybox_autoExclude' => '.no-box,#skip "x" \'y\'/z' ) ),
		"$lbx_version-exclude-empty" => array( 'options' => $v + array( 'fancybox_autoExclude' => '' ) ),
		"$lbx_version-nojquery"      => array( 'options' => $v + array( 'fancybox_nojQuery' => '1', 'fancybox_noFooter' => '1' ) ),
		"$lbx_version-pre45"         => array( 'options' => $v + $lbx_colors + array( 'fancybox_pre45Compat' => '1' ) ),
		"$lbx_version-pre45-head"    => array( 'options' => $v + array( 'fancybox_pre45Compat' => '1', 'fancybox_noFooter' => '1' ) ),
		"$lbx_version-no-wheel"      => array( 'options' => $v + array( 'fancybox_mouseWheel' => '', 'fancybox_metaData' => '1' ) ),
		"$lbx_version-colors"        => array( 'options' => $v + $lbx_colors ),
		"$lbx_version-text-only"     => array( 'options' => $v + array( 'fancybox_textColor' => '#000', 'fancybox_paddingColor' => '' ) ),
		"$lbx_version-strip"         => array( 'options' => $v + array( 'fancybox_titleColor' => '<b>red</b>', 'fancybox_borderRadius' => '0' ) ),
		"$lbx_version-pdf-embed"     => array( 'options' => $v + array( 'fancybox_enablePDF' => '1', 'fancybox_PDFonStart' => '{{embed}}' ) ),
		"$lbx_version-pdf-google"    => array( 'options' => $v + array( 'fancybox_enablePDF' => '1', 'fancybox_PDFonStart' => '{{googleviewer}}' ) ),
		"$lbx_version-pdf-none"      => array( 'options' => $v + array( 'fancybox_enablePDF' => '1', 'fancybox_PDFonStart' => '' ) ),
		"$lbx_version-nocookie"      => array( 'options' => $v + array( 'fancybox_enableYoutube' => '1', 'fancybox_YoutubenoCookie' => '1' ) ),
		"$lbx_version-easing"        => array( 'options' => $v + array( 'fancybox_transitionIn' => 'fade', 'fancybox_transitionOut' => 'none', 'fancybox_easingIn' => 'easeOutBack', 'fancybox_easingOut' => 'linear' ) ),
		"$lbx_version-easing-inline" => array( 'options' => $v + array( 'fancybox_enableImg' => '', 'fancybox_enableInline' => '1', 'fancybox_transitionInInline' => 'elastic', 'fancybox_easingInInline' => 'swing' ) ),
		"$lbx_version-no-easing"     => array( 'options' => $v + array( 'fancybox_transitionIn' => 'fade', 'fancybox_transitionOut' => 'fade', 'fancybox_easingIn' => 'linear', 'fancybox_easingOut' => '' ) ),
		"$lbx_version-off"           => array( 'options' => $v + array( 'fancybox_enableImg' => '' ) ),
		"$lbx_version-only-video"    => array( 'options' => $v + array( 'fancybox_enableImg' => '', 'fancybox_enableVimeo' => '1' ) ),
		"$lbx_version-attribute"     => array( 'options' => $v + array( 'fancybox_autoAttribute' => ' jpg  gif,.PNG, svg ', 'fancybox_autoAttributePDF' => '', 'fancybox_enablePDF' => '1' ) ),
		"$lbx_version-numeric"       => array( 'options' => $v + array( 'fancybox_autoAttribute' => '1', 'fancybox_enableSVG' => '1', 'fancybox_autoAttributeSVG' => '0' ) ),
		"$lbx_version-window"        => array( 'options' => $v + array( 'fancybox_width' => '800', 'fancybox_height' => 'abc', 'fancybox_margin' => '', 'fancybox_padding' => '1.5', 'fancybox_autoScale' => '', 'fancybox_showCloseButton' => '', 'fancybox_overlayColor' => "rgba(0,0,0,'x')", 'fancybox_overlayOpacity' => ' 0.5', 'fancybox_speedIn' => '1e3', 'fancybox_pixelRatio' => '1' ) ),
		"$lbx_version-titles"        => array( 'options' => $v + $lbx_all + array( 'fancybox_titleShow' => '', 'fancybox_titlePosition' => 'over', 'fancybox_titleFromAlt' => '1', 'fancybox_PDFtitleShow' => '1', 'fancybox_PDFtitlePosition' => 'float', 'fancybox_PDFtitleFromAlt' => '1', 'fancybox_SVGtitleShow' => '1', 'fancybox_SVGtitlePosition' => 'inside-x-y' ) ),
		"$lbx_version-fb2-only"      => array( 'options' => $v + $lbx_all + array( 'fancybox_transition' => 'fade', 'fancybox_changeSpeed' => '250', 'fancybox_enableEscapeButton' => '', 'fancybox_hideOnOverlayClick' => '', 'fancybox_overlayColor2' => 'rgba(1,2,3,0.5)"<', 'fancybox_enableKeyboardNav' => '', 'fancybox_cyclic' => '', 'fancybox_allowFullScreen' => '', 'fancybox_autoDimensions' => '1', 'fancybox_minViewportWidth' => '320', 'fancybox_autoPlay' => '1' ) ),
		"$lbx_version-no-overlay"    => array( 'options' => $v + array( 'fancybox_overlayShow' => '', 'fancybox_enableYoutube' => '1', 'fancybox_YoutubeHeight' => '' ) ),
		"$lbx_version-unicode"       => array( 'options' => $v + array( 'fancybox_autoExclude' => 'ä,😀', 'fancybox_autoSelector' => '.gallerie-ü', 'fancybox_autoGallery' => 'custom' ) ),
		"$lbx_version-filters"       => array(
			'options' => $v + array( 'fancybox_autoClick' => 'link' ),
			'filters' => array(
				'easy_fancybox_inline_script' => '/*script*/',
				'easy_fancybox_inline_style'  => '#x{}',
				'easy_fancybox_bind'          => '.y',
				'easy_fancybox_onready_auto'  => '/*auto*/',
			),
		),
		"$lbx_version-filters-style" => array(
			'options' => $v + $lbx_colors,
			'filters' => array( 'easy_fancybox_inline_style' => '<i>#z{}</i>' ),
		),
	);
}
$lbx_cases += array(
	'unknown-version' => array( 'options' => array( 'fancybox_scriptVersion' => 'fancybox5' ) ),
	'promo-version'   => array( 'options' => array( 'fancybox_scriptVersion' => 'fancybox5-promo' ) ),
	'core-lightbox-off' => array( 'options' => array( 'fancybox_disableCoreLightbox' => '' ) ),
	'numeric-enable'  => array( 'options' => array( 'fancybox_enableImg' => '1.0', 'fancybox_enableInline' => '01' ) ),
);
return $lbx_cases;
