// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// The footer, its widgets and bottom bar, and the scroll top button, from
// inc/helpers.php, and their templates.

// oceanwpDisplayFooterWidgets is oceanwp_display_footer_widgets().
func oceanwpDisplayFooterWidgets() bool {
	return Truthy(applyFilters("ocean_display_footer_widgets", B(Loose(B(true), mod("ocean_footer_widgets", true)))))
}

// oceanwpDisplayFooterBottom is oceanwp_display_footer_bottom().
func oceanwpDisplayFooterBottom() bool {
	return Truthy(applyFilters("ocean_display_footer_bottom", B(Loose(B(true), mod("ocean_footer_bottom", true)))))
}

// oceanwpDisplayScrollUpButton is oceanwp_display_scroll_up_button().
func oceanwpDisplayScrollUpButton() bool {
	return Truthy(applyFilters("ocean_display_scroll_up_button", B(Loose(B(true), mod("ocean_scroll_top", true)))))
}

// oceanwpFooterTemplate is oceanwp_footer_template().
func oceanwpFooterTemplate() {
	if oceanwpDisplayFooterWidgets() || oceanwpDisplayFooterBottom() {
		templatePart("partials/footer/layout", "")
	}
}

// oceanwpFooterClasses is oceanwp_footer_classes().
func oceanwpFooterClasses() string {
	classes := Map("site-footer", "site-footer")
	if Loose(S("on"), mod("ocean_parallax_footer", "off")) {
		classes.Set("parallax-footer", S("parallax-footer"))
	}
	classes = applyFilters("ocean_footer_classes", classes)
	return fImplode(" ", classes)
}

// fImplode is implode( $glue, $array ).
func fImplode(glue string, a V) string {
	parts := make([]string, 0, a.Len())
	for _, v := range a.Values() {
		parts = append(parts, v.String())
	}
	return strings.Join(parts, glue)
}

// oceanwpGetScrolltotopIcons is oceanwp_get_scrolltotop_icons(); $default is not read.
func oceanwpGetScrolltotopIcons(ret, _ string) V {
	icons := Map("none", "")
	if Loose(S("up_arrows"), S(ret)) {
		for _, name := range []string{"chevron_up", "caret_up", "angle_up", "double_arrows_up", "long_arrow_alt_up", "arrow_alt_circle_up", "arrow_up", "level_up_alt", "caret_square_up"} {
			icons.Set(name, S(name))
		}
	}
	return applyFilters("oceanwp_get_scrolltotop_icons", icons)
}

// oceanwpCustomFooterTemplate is oceanwp_custom_footer_template().
func oceanwpCustomFooterTemplate() V {
	return applyFilters("ocean_custom_footer_template", mod("ocean_footer_widgets_template", false))
}

// fTemplateContent is a template post's content, its ID when there is no such post.
func fTemplateContent(content V) V {
	if !Empty(content) {
		if template := get("get_post", content); template.IsArray() {
			content = template.Get("post_content")
		}
	}
	return content
}

// oceanwpFooterTemplateContent is oceanwp_footer_template_content().
func oceanwpFooterTemplateContent() V {
	if !Loose(B(true), mod("ocean_footer_widgets", true)) {
		return none
	}
	return applyFilters("ocean_footer_template_content", fTemplateContent(oceanwpCustomFooterTemplate()))
}

// oceanwpErrorPageTemplateContent is oceanwp_error_page_template_content().
func oceanwpErrorPageTemplateContent() V {
	return applyFilters("ocean_error_page_template_content", fTemplateContent(mod("ocean_error_page_template", false)))
}

// fTemplateOutput is what 404.php and partials/footer/widgets.php print of
// a template post: blocks rendered, shortcodes run.
func fTemplateOutput(id, content V, hook string) string {
	if oceanIsBlockTemplate(id) {
		c := fDoShortcode(content.String())
		return applyFilters(hook, ctx("do_blocks", S(c))).String()
	}
	return fDoShortcode(content.String())
}

// fFooterTemplates adds footer.php, the footer parts and scroll-top.php.
func fFooterTemplates() {
	template("footer.php", func() {
		w("\r\n\t</main><!-- #main -->\r\n\r\n\t")
		do("ocean_after_main")
		w("\r\n\t")
		do("ocean_before_footer")
		w("\r\n\t")
		w("\r\n\t\t")
		do("ocean_footer")
		w("\r\n\t")
		w("\r\n\t")
		do("ocean_after_footer")
		w("\r\n</div><!-- #wrap -->\r\n\r\n")
		do("ocean_after_wrap")
		w("\r\n</div><!-- #outer-wrap -->\r\n\r\n")
		do("ocean_after_outer_wrap")
		w("\r\n")
		templatePart("partials/scroll-top", "")
		w("\r\n")
		if oceanwpMenuSearchStyle() == "overlay" {
			templatePart("partials/header/search-overlay", "")
		}
		w("\r\n")
		if oceanwpMobileMenuStyle() == "sidebar" {
			if Truthy(mod("ocean_mobile_menu_close_btn", true)) {
				templatePart("partials/mobile/mobile-sidr-close", "")
			}
			w("\r\n\t")
			templatePart("partials/mobile/mobile-nav", "")
			w("\r\n\t")
			if Truthy(mod("ocean_mobile_menu_search", true)) {
				templatePart("partials/mobile/mobile-search", "")
			}
		}
		w("\r\n")
		if oceanwpMobileMenuStyle() == "fullscreen" {
			templatePart("partials/mobile/mobile-fullscreen", "")
		}
		w("\r\n")
		echo("wp_footer")
		w("</body>\r\n</html>\r\n")
	})

	template("partials/footer/layout.php", func() {
		w("\n<footer id=\"footer\" class=\"")
		w(escAttr(oceanwpFooterClasses()))
		w("\"")
		oceanwpSchemaMarkup("footer")
		w(" role=\"contentinfo\">\n\n\t")
		do("ocean_before_footer_inner")
		w("\n\t<div id=\"footer-inner\" class=\"clr\">\n\n\t\t")
		if oceanwpDisplayFooterWidgets() {
			templatePart("partials/footer/widgets", "")
		}
		if oceanwpDisplayFooterBottom() {
			templatePart("partials/footer/copyright", "")
		}
		w("\n\t</div><!-- #footer-inner -->\n\n\t")
		do("ocean_after_footer_inner")
		w("\n</footer><!-- #footer -->\n")
	})

	template("partials/footer/widgets.php", func() {
		getID := oceanwpCustomFooterTemplate()
		content := oceanwpFooterTemplateContent()
		columnsV := applyFilters("ocean_footer_widgets_columns", mod("ocean_footer_widgets_columns", 4))
		columns := int64(4)
		if !Empty(columnsV) {
			columns = columnsV.Int()
		}
		gridClass := oceanwpGridClass(itoa(columns))
		tablet := mod("ocean_footer_widgets_tablet_columns", 2)
		if Empty(tablet) {
			tablet = I(columns)
		}
		mobile := mod("ocean_footer_widgets_mobile_columns", 1)
		if Empty(mobile) {
			mobile = tablet
		}
		visibility := mod("ocean_footer_widgets_visibility", "all-devices")
		wrap := []string{"oceanwp-row", "clr"}
		if !Empty(tablet) {
			wrap = append(wrap, "tablet-"+tablet.String()+"-col")
		}
		if !Empty(mobile) {
			wrap = append(wrap, "mobile-"+mobile.String()+"-col")
		}
		if !visibility.Is("all-devices") {
			wrap = append(wrap, visibility.String())
		}
		inner := []string{"footer-widgets-inner"}
		if Same(mod("ocean_add_footer_container", true), B(true)) {
			inner = append(inner, "container")
		}
		w("\n")
		do("ocean_before_footer_widgets")
		w("\n<div id=\"footer-widgets\" class=\"")
		w(escAttr(strings.Join(wrap, " ")))
		w("\">\n\n\t")
		do("ocean_before_footer_widgets_inner")
		w("\n\t<div class=\"")
		w(escAttr(strings.Join(inner, " ")))
		w("\">\n\n\t\t")
		if !Empty(getID) {
			// Elementor, Beaver Builder and SiteOrigin are not active.
			w(fTemplateOutput(getID, content, "ocean_footer_template_content"))
		} else {
			w("\t\t\t<div class=\"footer-box ")
			w(escAttr(gridClass))
			w(" col col-1\">\n\t\t\t\t")
			w(tag("dynamic_sidebar", S("footer-one")))
			w("\t\t\t</div><!-- .footer-one-box -->\n\n\t\t\t")
			if columns > 1 {
				w("\t\t\t\t<div class=\"footer-box ")
				w(escAttr(gridClass))
				w(" col col-2\">\n\t\t\t\t\t")
				w(tag("dynamic_sidebar", S("footer-two")))
				w("\t\t\t\t</div><!-- .footer-one-box -->\n\t\t\t\t")
			}
			w("\n\t\t\t")
			if columns > 2 {
				w("\t\t\t\t<div class=\"footer-box ")
				w(escAttr(gridClass))
				w(" col col-3 \">\n\t\t\t\t\t")
				w(tag("dynamic_sidebar", S("footer-three")))
				w("\t\t\t\t</div><!-- .footer-one-box -->\n\t\t\t\t")
			}
			w("\n\t\t\t")
			if columns > 3 {
				w("\t\t\t\t<div class=\"footer-box ")
				w(escAttr(gridClass))
				w(" col col-4\">\n\t\t\t\t\t")
				w(tag("dynamic_sidebar", S("footer-four")))
				w("\t\t\t\t</div><!-- .footer-box -->\n\t\t\t\t")
			}
			w("\n\t\t\t")
		}
		w("\n\t</div><!-- .container -->\n\n\t")
		do("ocean_after_footer_widgets_inner")
		w("\n</div><!-- #footer-widgets -->\n\n")
		do("ocean_after_footer_widgets")
	})

	template("partials/footer/copyright.php", func() {
		copyText := mod("ocean_footer_copyright_text", "Copyright - WordPress Theme by OceanWP")
		copyText = oceanwpTmTranslation("ocean_footer_copyright_text", copyText)
		location := applyFilters("ocean_footer_menu_location", S("footer_menu"))
		visibility := mod("ocean_bottom_footer_visibility", "all-devices")
		wrap := []string{"clr"}
		hasMenu := is("has_nav_menu", location)
		if !hasMenu {
			wrap = append(wrap, "no-footer-nav")
		}
		if !visibility.Is("all-devices") {
			wrap = append(wrap, visibility.String())
		}
		w("\n")
		do("ocean_before_footer_bottom")
		w("\n<div id=\"footer-bottom\" class=\"")
		w(escAttr(strings.Join(wrap, " ")))
		w("\">\n\n\t")
		do("ocean_before_footer_bottom_inner")
		w("\n\t<div id=\"footer-bottom-inner\" class=\"container clr\">\n\n\t\t")
		if is("has_nav_menu", location) {
			w("\n\t\t\t<div id=\"footer-bottom-menu\" class=\"navigation clr\">\n\n\t\t\t\t")
			echo("wp_nav_menu", Map("theme_location", location, "sort_column", "menu_order", "fallback_cb", false))
			w("\n\t\t\t</div><!-- #footer-bottom-menu -->\n\n\t\t\t")
		}
		w("\n\t\t")
		if !Empty(copyText) {
			w("\n\t\t\t<div id=\"copyright\" class=\"clr\">\n\t\t\t\t")
			w(ctx("wp_kses_post", S(fDoShortcode(copyText.String()))).String())
			w("\t\t\t</div><!-- #copyright -->\n\n\t\t\t")
		}
		w("\n\t</div><!-- #footer-bottom-inner -->\n\n\t")
		do("ocean_after_footer_bottom_inner")
		w("\n</div><!-- #footer-bottom -->\n\n")
		do("ocean_after_footer_bottom")
	})

	template("partials/scroll-top.php", func() {
		if !oceanwpDisplayScrollUpButton() {
			return
		}
		position := applyFilters("ocean_scroll_top_position", mod("ocean_scroll_top_position", false))
		if !Truthy(position) {
			position = S("right")
		}
		classes := []string{"scroll-top-" + escAttr(position.String())}
		visibility := mod("ocean_scroll_top_visibility", "all-devices")
		if !visibility.Is("all-devices") {
			classes = append(classes, visibility.String())
		}
		arrow := applyFilters("ocean_scroll_top_arrow", mod("ocean_scroll_top_arrow", "angle_up"))
		if !(fInArrayStrict(arrow, oceanwpGetScrolltotopIcons("up_arrows", "none")) && Truthy(arrow)) {
			arrow = S("angle_up")
		}
		w("\n<a aria-label=\"")
		w(escAttr(oceanwpThemeStrings("owp-string-scroll-top")))
		w("\" href=\"#\" id=\"scroll-top\" class=\"")
		w(escAttr(strings.Join(classes, " ")))
		w("\">")
		w(oceanwpIcon(arrow.String(), "", "", "", true, false))
		w("</a>\n")
	})
}
