// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

// inc/customizer/css-output/selectors.php: the elements the colours target.

// oceanPrimaryColorSelector is ocean_primary_color_selector( $return ):
// null for an unknown kind. PHP builds the four lists, each through its
// filter, whatever it returns.
func oceanPrimaryColorSelector(ret V) V {
	texts := applyFilters("ocean_primary_texts", List(
		"a:hover",
		"a.light:hover",
		".theme-heading .text::before",
		".theme-heading .text::after",
		"#top-bar-content > a:hover",
		"#top-bar-social li.oceanwp-email a:hover",
		"#site-navigation-wrap .dropdown-menu > li > a:hover",
		"#site-header.medium-header #medium-searchform button:hover",
		".oceanwp-mobile-menu-icon a:hover",
		".blog-entry.post .blog-entry-header .entry-title a:hover",
		".blog-entry.post .blog-entry-readmore a:hover",
		".blog-entry.thumbnail-entry .blog-entry-category a",
		"ul.meta li a:hover",
		".dropcap",
		".single nav.post-navigation .nav-links .title",
		"body .related-post-title a:hover",
		"body #wp-calendar caption",
		"body .contact-info-widget.default i",
		"body .contact-info-widget.big-icons i",
		"body .custom-links-widget .oceanwp-custom-links li a:hover",
		"body .custom-links-widget .oceanwp-custom-links li a:hover:before",
		"body .posts-thumbnails-widget li a:hover",
		"body .social-widget li.oceanwp-email a:hover",
		".comment-author .comment-meta .comment-reply-link",
		"#respond #cancel-comment-reply-link:hover",
		"#footer-widgets .footer-box a:hover",
		"#footer-bottom a:hover",
		"#footer-bottom #footer-bottom-menu a:hover",
		".sidr a:hover",
		".sidr-class-dropdown-toggle:hover",
		".sidr-class-menu-item-has-children.active > a",
		".sidr-class-menu-item-has-children.active > a > .sidr-class-dropdown-toggle",
		"input[type=checkbox]:checked:before",
	))
	svgIcons := applyFilters("ocean_primary_svg_icons", List(
		".single nav.post-navigation .nav-links .title .owp-icon use",
		".blog-entry.post .blog-entry-readmore a:hover .owp-icon use",
		"body .contact-info-widget.default .owp-icon use",
		"body .contact-info-widget.big-icons .owp-icon use",
	))
	backgrounds := applyFilters("ocean_primary_backgrounds", List(
		`input[type="button"]`,
		`input[type="reset"]`,
		`input[type="submit"]`,
		`button[type="submit"]`,
		".button",
		"#site-navigation-wrap .dropdown-menu > li.btn > a > span",
		".thumbnail:hover i",
		".thumbnail:hover .link-post-svg-icon",
		".post-quote-content",
		".omw-modal .omw-close-modal",
		"body .contact-info-widget.big-icons li:hover i",
		"body .contact-info-widget.big-icons li:hover .owp-icon",
		"body div.wpforms-container-full .wpforms-form input[type=submit]",
		"body div.wpforms-container-full .wpforms-form button[type=submit]",
		"body div.wpforms-container-full .wpforms-form .wpforms-page-button",
		".woocommerce-cart .wp-element-button",
		".woocommerce-checkout .wp-element-button",
		".wp-block-button__link",
	))
	borders := applyFilters("ocean_primary_borders", List(
		".widget-title",
		"blockquote",
		".wp-block-quote",
		"#searchform-dropdown",
		".dropdown-menu .sub-menu",
		".blog-entry.large-entry .blog-entry-readmore a:hover",
		`.oceanwp-newsletter-form-wrap input[type="email"]:focus`,
		".social-widget li.oceanwp-email a:hover",
		"#respond #cancel-comment-reply-link:hover",
		"body .contact-info-widget.big-icons li:hover i",
		"body .contact-info-widget.big-icons li:hover .owp-icon",
		`#footer-widgets .oceanwp-newsletter-form-wrap input[type="email"]:focus`,
	))
	switch {
	case ret.Is("texts"):
		return texts
	case ret.Is("svg_icons"):
		return svgIcons
	case ret.Is("backgrounds"):
		return backgrounds
	case ret.Is("borders"):
		return borders
	}
	return none
}

// oceanPrimaryColorHoverSelector is ocean_primary_color_hover_selector( $return ).
func oceanPrimaryColorHoverSelector(ret V) V {
	hover := applyFilters("ocean_hover_primary_backgrounds", List(
		`input[type="button"]:hover`,
		`input[type="reset"]:hover`,
		`input[type="submit"]:hover`,
		`button[type="submit"]:hover`,
		`input[type="button"]:focus`,
		`input[type="reset"]:focus`,
		`input[type="submit"]:focus`,
		`button[type="submit"]:focus`,
		".button:hover",
		".button:focus",
		"#site-navigation-wrap .dropdown-menu > li.btn > a:hover > span",
		".post-quote-author",
		".omw-modal .omw-close-modal:hover",
		"body div.wpforms-container-full .wpforms-form input[type=submit]:hover",
		"body div.wpforms-container-full .wpforms-form button[type=submit]:hover",
		"body div.wpforms-container-full .wpforms-form .wpforms-page-button:hover",
		".woocommerce-cart .wp-element-button:hover",
		".woocommerce-checkout .wp-element-button:hover",
		".wp-block-button__link:hover",
	))
	if ret.Is("hover") {
		return hover
	}
	return none
}

// oceanMainBorderSelector is ocean_main_border_selector().
func oceanMainBorderSelector() V {
	return applyFilters("ocean_border_color_elements", List(
		"table th",
		"table td",
		"hr",
		".content-area",
		"body.content-left-sidebar #content-wrap .content-area,\n\t\t\t.content-left-sidebar .content-area",
		"#top-bar-wrap",
		"#site-header",
		"#site-header.top-header #search-toggle",
		".dropdown-menu ul li",
		".centered-minimal-page-header",
		".blog-entry.post",
		".blog-entry.grid-entry .blog-entry-inner",
		".blog-entry.thumbnail-entry .blog-entry-bottom",
		".single-post .entry-title",
		".single .entry-share-wrap .entry-share",
		".single .entry-share",
		".single .entry-share ul li a",
		".single nav.post-navigation",
		".single nav.post-navigation .nav-links .nav-previous",
		"#author-bio",
		"#author-bio .author-bio-avatar",
		"#author-bio .author-bio-social li a",
		"#related-posts",
		"#comments",
		".comment-body",
		"#respond #cancel-comment-reply-link",
		"#blog-entries .type-page",
		".page-numbers a,\n\t\t\t.page-numbers span:not(.elementor-screen-only),\n\t\t\t.page-links span",
		"body #wp-calendar caption,\n\t\t\tbody #wp-calendar th,\n\t\t\tbody #wp-calendar tbody",
		"body .contact-info-widget.default i,\n\t\t\tbody .contact-info-widget.big-icons i",
		"body .contact-info-widget.big-icons .owp-icon",
		"body .contact-info-widget.default .owp-icon",
		"body .posts-thumbnails-widget li",
		"body .tagcloud a",
	))
}
