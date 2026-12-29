// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import "strings"

// Bloghash_Fonts on the front end. The Google fonts are read from the
// categories reference/data.php took from assets/fonts/google-fonts.json;
// bloghash_google_fonts and bloghash_get_fonts are not applied, as each
// would hand the whole list of fonts through the host.

var fontCategories = func() V {
	v, _ := DecodeJSON(fontCategoriesJSON)
	return v
}()

// fontList is a list of fonts: a name, its fallback.
func fontList(pairs ...string) V {
	out := NewArray()
	for i := 0; i+1 < len(pairs); i += 2 {
		out.Set(pairs[i], Map("fallback", pairs[i+1], "variants", List("300", "400", "700")))
	}
	return out
}

// systemFonts is get_system_fonts().
func systemFonts() V {
	return once("system fonts", func() V {
		return applyFilters("bloghash_system_fonts", fontList(
			"Helvetica", "Verdana, Arial, sans-serif",
			"Verdana", "Helvetica, Arial, sans-serif",
			"Arial", "Helvetica, Verdana, sans-serif",
			"Times", "Georgia, serif",
			"Georgia", "Times, serif",
			"Courier", "monospace",
		))
	})
}

// standardFonts is get_standard_fonts().
func standardFonts() V {
	return once("standard fonts", func() V {
		return applyFilters("bloghash_standard_fonts", fontList(
			"Serif", `Georgia, Times, "Times New Roman", serif`,
			"Sans Serif", "Helvetica, Arial, sans-serif",
			"Monospace", `Monaco, "Lucida Sans Typewriter", "Lucida Typewriter", "Courier New", Courier, monospace`,
		))
	})
}

// backupFonts is get_backup_fonts().
func backupFonts() V {
	return once("backup fonts", func() V {
		return applyFilters("bloghash_backup_fonts", Map(
			"sans-serif", "Helvetica, Arial, sans-serif",
			"serif", "Georgia, serif",
			"display", `"Comic Sans MS", cursive, sans-serif`,
			"handwriting", `"Comic Sans MS", cursive, sans-serif`,
			"monospace", `"Lucida Console", Monaco, monospace`,
		))
	})
}

// defaultSystemFont is get_default_system_font().
func defaultSystemFont() string {
	return applyFilters("bloghash_default_system_font", S(`-apple-system,system-ui,BlinkMacSystemFont,"Segoe UI",Roboto,Oxygen-Sans,Ubuntu,Cantarell,"Helvetica Neue",sans-serif;`)).String()
}

// isGoogleFont is is_google_font().
func isGoogleFont(family string) bool { return fontCategories.Isset(family) }

// fontFamily is get_font_family().
func fontFamily(font string) string {
	if font == "default" {
		font = defaultSystemFont()
	} else {
		backup := ""
		if f := systemFonts().Get(font); f.K != Null {
			backup = f.Get("fallback").String()
		} else if c := fontCategories.Get(font); c.K != Null {
			backup = backupFonts().Get(c.String()).String()
		} else if f := standardFonts().Get(font); f.K != Null {
			backup = f.Get("fallback").String()
			font = ""
		}
		if strings.Contains(font, " ") {
			font = `"` + font + `"`
		}
		font = strings.Trim(font+", "+backup, ", ")
	}
	return applyFilters("bloghash_font_family", S(font)).String()
}

// asList is the value as an array, (array) $value of a scalar.
func asList(v V) V {
	if v.K == Arr {
		return v
	}
	out := NewArray()
	out.Push(v)
	return out
}

// unique is array_unique() of a list, compared as strings.
func unique(list V) V {
	out := NewArray()
	seen := map[string]bool{}
	for i, k := range keysOf(list) {
		v := list.A.Vals[i]
		if s := v.String(); !seen[s] {
			seen[s] = true
			out.Set(k, v)
		}
	}
	return out
}

// enqueueGoogleFont is enqueue_google_font(): the font joins those the
// request asks for, kept in site.values for the transient PHP keeps.
func enqueueGoogleFont(family string, args V) {
	fonts := site.values["google fonts"]
	if fonts.K != Arr {
		fonts = NewArray()
		site.values["google fonts"] = fonts
	}
	args = ParseArgs(args, Map("weight", List("400"), "style", List("normal"), "subsets", List("latin")))
	for i := range keysOf(args) {
		args.A.Vals[i] = asList(args.A.Vals[i])
	}
	if InArray("italic", args.Get("style")) {
		weights := args.Get("weight").Copy()
		for _, weight := range args.Get("weight").Values() {
			weights.Push(S(weight.String() + "i"))
		}
		args.Set("weight", weights)
	}
	args.Unset("style")
	family = strings.ReplaceAll(family, " ", "+")
	font := fonts.Get(family)
	if font.K == Null {
		fonts.Set(family, args)
		return
	}
	for i, k := range keysOf(args) {
		font.Set(k, unique(Merge(asList(font.Get(k)), args.A.Vals[i])))
	}
}

// enqueueGoogleFonts is enqueue_google_fonts() over the fonts the dynamic
// CSS asks for. The host cannot queue another site's stylesheet, so the
// URL is kept for printGoogleFonts.
func enqueueGoogleFonts() {
	dynamicCSS()
	fonts := site.values["google fonts"]
	if fonts.Len() == 0 {
		return
	}
	var families []string
	subsets := NewArray()
	for i, family := range keysOf(fonts) {
		font := fonts.A.Vals[i]
		if weights := font.Get("weight"); Truthy(weights) {
			var list []string
			for _, w := range weights.Values() {
				list = append(list, w.String())
			}
			families = append(families, family+":"+strings.Join(list, ","))
		} else {
			families = append(families, family)
		}
		subsets = unique(Merge(subsets, asList(font.Get("subsets"))))
	}
	var sub []string
	for _, s := range subsets.Values() {
		sub = append(sub, s.String())
	}
	site.values["google fonts url"] = S("//fonts.googleapis.com/css?family=" + strings.Join(families, "|") + "&display=swap&subsets=" + strings.Join(sub, ","))
}

// printGoogleFonts prints the link WordPress prints for bloghash-google-fonts.
func printGoogleFonts() {
	u := site.values["google fonts url"]
	if u.K != Str {
		return
	}
	href := u.S
	sep := "?"
	if strings.Contains(href, "?") {
		sep = "&"
	}
	href += sep + "ver=" + Version
	w("<link rel='stylesheet' id='bloghash-google-fonts-css' href='", escURLValue(href), "' media='' />\n")
}
