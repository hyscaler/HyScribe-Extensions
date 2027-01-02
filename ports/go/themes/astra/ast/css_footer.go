// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// footerColorCSS generates the dynamic CSS for footer colours, as
// class-astra-dynamic-css.php's footer section does.
func footerColorCSS() string {
	var b cssBuilder

	// Small footer colours.
	footerBg := resolveColor(astraGetOption("footer-bg-color"))
	if footerBg != "" {
		b.add(".ast-small-footer", "background-color", footerBg)
	}
	footerColor := resolveColor(astraGetOption("footer-color"))
	if footerColor != "" {
		b.add(".ast-small-footer", "color", footerColor)
	}
	footerLink := resolveColor(astraGetOption("footer-link-color"))
	if footerLink != "" {
		b.add(".ast-small-footer a", "color", footerLink)
	}
	footerLinkH := resolveColor(astraGetOption("footer-link-h-color"))
	if footerLinkH != "" {
		b.add(".ast-small-footer a:hover", "color", footerLinkH)
	}

	// Advanced footer colours.
	advBg := resolveColor(astraGetOption("footer-adv-bg-color"))
	if advBg != "" {
		b.add(".footer-adv .footer-adv-overlay", "background-color", advBg)
	}
	advText := resolveColor(astraGetOption("footer-adv-text-color"))
	if advText != "" {
		b.add(".footer-adv", "color", advText)
	}
	advLink := resolveColor(astraGetOption("footer-adv-link-color"))
	if advLink != "" {
		b.add(".footer-adv a", "color", advLink)
	}
	advLinkH := resolveColor(astraGetOption("footer-adv-link-h-color"))
	if advLinkH != "" {
		b.add(".footer-adv a:hover", "color", advLinkH)
	}
	advTitle := resolveColor(astraGetOption("footer-adv-wgt-title-color"))
	if advTitle != "" {
		b.add(".footer-adv .widget-title, .footer-adv .widget-title a", "color", advTitle)
	}

	return b.render("", "")
}
