// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// buttonCSS generates the dynamic CSS for theme buttons, as
// class-astra-dynamic-css.php's button section does.
func buttonCSS() string {
	var b cssBuilder

	btnColor := resolveColor(astraGetOption("button-color"))
	btnHColor := resolveColor(astraGetOption("button-h-color"))
	btnBg := resolveColor(astraGetOption("button-bg-color"))
	btnBgH := resolveColor(astraGetOption("button-bg-h-color"))
	btnRadius := astraGetOption("button-radius", I(2)).Int()
	themeColor := resolveColor(astraGetOption("theme-color"))

	selector := ".ast-button, .ast-custom-button, button, .button, input#submit, input[type=\"button\"], input[type=\"submit\"], input[type=\"reset\"]"
	hoverSelector := ".ast-button:hover, .ast-custom-button:hover, button:hover, .button:hover, input#submit:hover, input[type=\"button\"]:hover, input[type=\"submit\"]:hover, input[type=\"reset\"]:hover, .ast-button:focus, .ast-custom-button:focus, button:focus, .button:focus, input#submit:focus, input[type=\"button\"]:focus, input[type=\"submit\"]:focus, input[type=\"reset\"]:focus"

	if btnColor != "" {
		b.add(selector, "color", btnColor)
	}
	bg := btnBg
	if bg == "" && themeColor != "" {
		bg = themeColor
	}
	if bg != "" {
		b.add(selector, "background-color", bg)
		b.add(selector, "border-color", bg)
	}
	if btnRadius > 0 {
		b.add(selector, "border-radius", itoa(btnRadius)+"px")
	}

	if btnHColor != "" {
		b.add(hoverSelector, "color", btnHColor)
	}
	bgH := btnBgH
	if bgH == "" && themeColor != "" {
		bgH = themeColor
	}
	if bgH != "" {
		b.add(hoverSelector, "background-color", bgH)
		b.add(hoverSelector, "border-color", bgH)
	}

	// Button padding.
	vPad := astraGetOption("button-v-padding", I(10)).Int()
	hPad := astraGetOption("button-h-padding", I(40)).Int()
	if vPad != 10 || hPad != 40 {
		b.add(selector, "padding-top", itoa(vPad)+"px")
		b.add(selector, "padding-bottom", itoa(vPad)+"px")
		b.add(selector, "padding-left", itoa(hPad)+"px")
		b.add(selector, "padding-right", itoa(hPad)+"px")
	}

	return b.render("", "")
}
