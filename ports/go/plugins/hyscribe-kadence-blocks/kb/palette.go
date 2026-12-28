// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"regexp"
	"strings"
)

var (
	paletteSlot = regexp.MustCompile(`^palette([1-9]|1[0-5])$`)
	kebabSlot   = regexp.MustCompile(`([a-z])(\d)`)
)

// PaletteCSS is get_color_palette_css() over the kadence_blocks_colors
// option's JSON: the colour classes of each stored colour, "" for none.
func PaletteCSS(stored string) string {
	palette, ok := DecodeJSON(stored)
	items := palette.Get("palette")
	if !ok || palette.K != Arr || !numericList(items) || items.K != Arr || items.Len() == 0 {
		return ""
	}
	var b strings.Builder
	for _, item := range items.Values() {
		slug := EscAttr(item.Get("slug").String())
		color := EscAttr(item.Get("color").String())
		b.WriteString(":root .has-" + slug + "-color{color:" + color + "}:root .has-" + slug + "-background-color{background-color:" + color + "}")
		if paletteSlot.MatchString(item.Get("slug").String()) {
			kebab := EscAttr(kebabSlot.ReplaceAllString(item.Get("slug").String(), "$1-$2"))
			b.WriteString(":root{--wp--preset--color--" + kebab + ":" + color + "}" +
				":root .has-" + kebab + "-color{color:" + color + "}" +
				":root .has-" + kebab + "-background-color{background-color:" + color + "}" +
				":root .has-" + kebab + "-border-color{border-color:" + color + "}")
		}
	}
	return `<style id="kadence_blocks_palette_css">` + b.String() + `</style>`
}
