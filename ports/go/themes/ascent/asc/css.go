// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import (
	"regexp"
	"strconv"
	"strings"
)

// cssRule is one entry of ascent_generate_dynamic_css()'s list: which of
// the theme colours it prints.
type cssRule struct {
	elements, property string
	value              int
}

// The theme colours of a rule.
const (
	color = iota
	white
	dark
	light
)

var dynamicRules = []cssRule{
	{"::selection", "background", color},
	{"::selection", "color", white},
	{"::-moz-selection", "background", color},
	{"::-moz-selection", "color", white},
	{"h1 a:hover, h2 a:hover, h3 a:hover, h4 a:hover, h5 a:hover, h6 a:hover, a, .header-top a:hover, .site-branding h1.site-title a, #colophon .widget_calendar table a:hover, .woocommerce-message::before,\n                    .woocommerce div.product p.price, \n                    .woocommerce div.product span.price,\n                    .woocommerce div.product .stock,\n                    .woocommerce ul.products li.product .price,\n                    #add_payment_method .cart-collaterals .cart_totals .discount td,\n                    .woocommerce-cart .cart-collaterals .cart_totals .discount td,\n                    .woocommerce-checkout .cart-collaterals .cart_totals .discount td", "color", color},
	{"a#scroll-top, .read-more, .read-more.black:hover, .pager li > a:hover, .pager li > a:focus, #home-slider .slide-content .btn, table thead, a#scroll-top, .post-meta-info .entry-meta .comments_count, body input[type=\"submit\"]:hover, body input[type=\"submit\"]:focus, .mean-container .mean-bar, .mean-container .mean-bar .mean-nav ul li a.meanmenu-reveal, .mean-container .mean-bar .mean-nav ul li a.mean-expand:hover, #footer-info, .woocommerce span.onsale, .woocommerce #respond input#submit, \n                .wp-calendar-table th,\n                .woocommerce a.button, \n                .woocommerce button.button, \n                .woocommerce input.button,\n                .woocommerce #respond input#submit.alt, \n                .woocommerce a.button.alt, \n                .woocommerce button.button.alt, \n                .woocommerce input.button.alt,\n                .woocommerce .woocommerce-form-login .woocommerce-form-login__submit,\n                .woocommerce .lost_reset_password button.woocommerce-Button,\n                .woocommerce .edit-account button.woocommerce-Button,\n                .woocommerce .woocommerce-address-fields button.button,\n                .wc-block-components-checkout-place-order-button,\n                .wp-block-search__button,\n                .wc-block-components-shipping-calculator-address__button,\n                .wc-block-components-totals-coupon__button,\n                .wc-block-cart__submit-button,\n                .woocommerce .cart button.button.alt,\n                .woocommerce ul.products li.product .button,\n                .woocommerce .products .add_to_cart_button,\n                .woocommerce .woocommerce-form-login .woocommerce-form-login__submit,\n                .woocommerce .lost_reset_password button.woocommerce-Button,\n                .woocommerce .edit-account button.woocommerce-Button,\n                .woocommerce .woocommerce-address-fields button.button,\n                .wc-block-components-checkout-place-order-button,\n                .wp-block-search__button,\n                .wc-block-components-shipping-calculator-address__button,\n                .wc-block-components-totals-coupon__button,\n                .wc-block-cart__submit-button,\n                .woocommerce .cart button.button.alt,\n                .woocommerce ul.products li.product .button,\n                .woocommerce .products .add_to_cart_button", "background-color", color},
	{"a#scroll-top:hover, .read-more:hover, .woocommerce #respond input#submit:hover, \n                    .woocommerce a.button:hover, \n                    .woocommerce button.button:hover, \n                    .woocommerce input.button:hover,\n                    .woocommerce #respond input#submit.alt:hover, \n                    .woocommerce a.button.alt:hover, \n                    .woocommerce button.button.alt:hover, \n                    .woocommerce input.button.alt:hover,\n                    .woocommerce .woocommerce-form-login .woocommerce-form-login__submit:hover,\n                    .woocommerce .woocommerce-form-login .woocommerce-form-login__submit:focus,\n                    .woocommerce .lost_reset_password button.woocommerce-Button:hover,\n                    .woocommerce .lost_reset_password button.woocommerce-Button:focus,\n                    .woocommerce .edit-account button.woocommerce-Button:hover,\n                    .woocommerce .edit-account button.woocommerce-Button:focus,\n                    .woocommerce .woocommerce-address-fields button.button:hover,\n                    .woocommerce .woocommerce-address-fields button.button:focus,\n                    .wc-block-components-checkout-place-order-button:hover,\n                    .wc-block-components-checkout-place-order-button:focus,\n                    .wp-block-search__button:hover,\n                    .wp-block-search__button:focus,\n                    .wc-block-components-shipping-calculator-address__button:hover,\n                    .wc-block-components-shipping-calculator-address__button:focus,\n                    .wc-block-components-totals-coupon__button:hover,\n                    .wc-block-components-totals-coupon__button:focus,\n                    .wc-block-cart__submit-button:hover,\n                    .wc-block-cart__submit-button:focus,\n                    .woocommerce .cart button.button.alt:hover,\n                    .woocommerce .cart button.button.alt:focus,\n                    .woocommerce ul.products li.product .button:hover,\n                    .woocommerce ul.products li.product .button:focus,\n                    .woocommerce .products .add_to_cart_button:hover,\n                    .woocommerce .products .add_to_cart_button:focus,\n                    .woocommerce .woocommerce-form-login .woocommerce-form-login__submit:hover,\n                    .woocommerce .woocommerce-form-login .woocommerce-form-login__submit:focus,\n                    .woocommerce .lost_reset_password button.woocommerce-Button:hover,\n                    .woocommerce .lost_reset_password button.woocommerce-Button:focus,\n                    .woocommerce .edit-account button.woocommerce-Button:hover,\n                    .woocommerce .edit-account button.woocommerce-Button:focus,\n                    .woocommerce .woocommerce-address-fields button.button:hover,\n                    .woocommerce .woocommerce-address-fields button.button:focus,\n                    .wc-block-components-checkout-place-order-button:hover,\n                    .wc-block-components-checkout-place-order-button:focus,\n                    .wp-block-search__button:hover,\n                    .wp-block-search__button:focus,\n                    .wc-block-components-shipping-calculator-address__button:hover,\n                    .wc-block-components-shipping-calculator-address__button:focus,\n                    .wc-block-components-totals-coupon__button:hover,\n                    .wc-block-components-totals-coupon__button:focus,\n                    .wc-block-cart__submit-button:hover,\n                    .wc-block-cart__submit-button:focus,\n                    .woocommerce .cart button.button.alt:hover,\n                    .woocommerce .cart button.button.alt:focus,\n                    .woocommerce ul.products li.product .button:hover,\n                    .woocommerce ul.products li.product .button:focus,\n                    .woocommerce .products .add_to_cart_button:hover,\n                    .woocommerce .products .add_to_cart_button:focus", "background-color", dark},
	{"nav.main-menu ul > li:hover > a, nav.main-menu ul > .current-menu-item > a, nav.main-menu ul .current_page_item > a, nav.main-menu ul > li:hover > a, nav.main-menu ul > .current-menu-item > a, .mean-container a.meanmenu-reveal, .comment a.btn, .error-404, .mean-container .mean-bar .meanmenu-reveal, #home-slider .owl-dots .owl-dot.active span, #home-slider .owl-dots .owl-dot:hover span ", "background", color},
	{".wp-caption, .header-top, nav.main-menu ul > li ul, .pager li > a:hover, .pager li > a:focus, #colophon, .entry-content blockquote, .post-meta-info .entry-meta, .comment a.btn, body input[type=\"text\"]:focus, body input[type=\"email\"]:focus, body input[type=\"url\"]:focus, body input[type=\"tel\"]:focus, body input[type=\"number\"]:focus, body input[type=\"date\"]:focus, body input[type=\"range\"]:focus, body input[type=\"password\"]:focus, body input[type=\"text\"]:focus, body textarea:focus, body .form-control:focus, select:focus, table thead th ", "border-color", color},
	{".woocommerce-message ", "border-top-color", color},
	{".nav > li > a:hover, .nav > li > a:focus, .post-meta-info .entry-meta, .comment-form .alert-info", "background-color", light},
	{".entry-content blockquote", "background", light},
	{".error-404 a", "color", light},
	{".comment-form .alert-info, table thead th", "border-color", light},
	{".comment-form .alert-info", "border-color", light},
	{".comment-form .alert-info", "color", dark},
}

// mediaCSS is what ascent_generate_dynamic_css() prints after the rules for a theme colour.
const mediaCSS = "@media (max-width: 991px) and (min-width: 0px) {\n                    .post-meta-info .entry-meta .comments_count,\n                    .post-meta-info .entry-meta {\n                        background: none;\n                        border-color: transparent;\n                        background-color: transparent;\n                    }\n                    .post-meta-info .entry-meta .comments_count a  {\n                        background: none;\n                    }\n                }"

// dynamicCSS is ascent_generate_dynamic_css().
func dynamicCSS() {
	theme := hexColor(opt("asc_custom_theme_color", S("")).String())
	if !on("asc_enable_custom_theme_color") {
		theme = ""
	}
	values := [4]string{}
	if theme != "" {
		values = [4]string{theme, "#FFF", adjustBrightness(theme, -60), adjustBrightness(theme, 190)}
	}
	w("<style type='text/css' id='ascent-dynamic-css'>\n\n")
	for _, r := range dynamicRules {
		if v := values[r.value]; v != "" {
			w(r.elements, "{\n", r.property, ":", EscHTML(v), ";\n}\n\n")
		}
	}
	if theme != "" {
		w(mediaCSS)
	}
	w("</style>")
}

// customStyle is ascent_theme_option_custom_style().
func customStyle() {
	rule := func(id, selector, property string) {
		if on(id) {
			w("        ", selector, " {\n            ", property, ": ", EscHTML(hexColor(text(id))), ";\n        }\n    ")
		}
	}
	w("    <style type=\"text/css\">\n    ")
	rule("asc_body_text_color", "body", "color")
	w("\n    ")
	rule("asc_body_link_color", "body a", "color")
	w("\n    ")
	rule("asc_footer_top_border_color", "#colophon", "border-color")
	w("\n    ")
	rule("asc_footer_background_color", "#colophon", "background-color")
	w("    ")
	rule("asc_footer_background_bottom_color", "#footer-info", "background-color")
	w("    </style>\n")
}

// adjustBrightness is ascent_adjust_color_brightness( $hex, $steps ) of a
// colour sanitize_hex_color() let through.
func adjustBrightness(hex string, steps int64) string {
	steps = max(-255, min(255, steps))
	hex = strings.ReplaceAll(hex, "#", "")
	if len(hex) == 3 {
		hex = strings.Repeat(hex[0:1], 2) + strings.Repeat(hex[1:2], 2) + strings.Repeat(hex[2:3], 2)
	}
	out := "#"
	for i := 0; i < len(hex); i += 2 {
		part := hex[i:min(i+2, len(hex))]
		n, _ := strconv.ParseInt(part, 16, 64)
		n = max(0, min(255, n+steps))
		s := strconv.FormatInt(n, 16)
		if len(s) < 2 {
			s = "0" + s
		}
		out += s
	}
	return out
}

var (
	youtubeShort = regexp.MustCompile(`(?i)youtu.be/([a-zA-Z0-9_-]+)\??`)
	youtubeLong  = regexp.MustCompile(`(?i)youtube.com/((?:embed)|(?:watch))((?:\?v=)|(?:/))([a-zA-Z0-9_-]+)`)
	// PCRE's $ also matches before a newline that ends the text.
	vimeoID = regexp.MustCompile(`//(www\.)?vimeo.com/(\d+)(\n?\z|/)`)
)

// youtubeEmbed is ascent_generate_youtube_embed_url( $url ).
func youtubeEmbed(u string) string {
	id := ""
	if m := youtubeLong.FindStringSubmatch(u); m != nil {
		id = m[len(m)-1]
	}
	if m := youtubeShort.FindStringSubmatch(u); m != nil {
		id = m[len(m)-1]
	}
	if id == "" {
		return ""
	}
	return "https://www.youtube.com/embed/" + id
}

// vimeoEmbed is ascent_generate_vimeo_embed_url( $url ).
func vimeoEmbed(u string) string {
	m := vimeoID.FindStringSubmatch(u)
	if m == nil || m[2] == "" || m[2] == "0" {
		return ""
	}
	return "https://player.vimeo.com/video/" + m[2] + "?title=0&byline=0&portrait=0&badge=0&color=ffffff"
}

// videoType is ascent_check_video_type( $url ).
func videoType(u string) string {
	at := func(s string) bool { return strings.Index(u, s) > 0 }
	switch {
	case at("youtube") || at("youtu.be"):
		return "youtube"
	case at("vimeo"):
		return "vimeo"
	}
	return "unknown"
}

// fileNameChars are the characters sanitize_file_name() removes.
var fileNameChars = []string{"?", "[", "]", "/", "\\", "=", "<", ">", ":", ";", ",", "'", "\"", "&", "$", "#", "*", "(", ")", "|", "~", "`", "!", "{", "}", "%", "+", "\u2019", "\u00ab", "\u00bb", "\u201d", "\u201c", "\x00"}

var (
	dots   = regexp.MustCompile(`\.{2,}`)
	dashes = regexp.MustCompile(`[\r\n\t -]+`)
)

// sanitizeFileName is sanitize_file_name() of a name without an extension
// in ASCII, as the customizer's colour schemes are.
func sanitizeFileName(name string) string {
	name = strings.ReplaceAll(name, "\u00a0", " ")
	for _, c := range fileNameChars {
		name = strings.ReplaceAll(name, c, "")
	}
	name = strings.NewReplacer("%20", "-", "+", "-").Replace(name)
	name = dots.ReplaceAllString(name, ".")
	name = dashes.ReplaceAllString(name, "-")
	return strings.Trim(name, ".-_")
}
