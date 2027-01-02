// SPDX-License-Identifier: GPL-3.0-only

package lbx

import "testing"

// The parsers of the port: none may panic or loop on any input.

func fuzz(f *testing.F, run func(string)) {
	for _, s := range []string{"", "1", " 1e3 ", "-.5", "1e-400", `{"a":[1,2.5,"\u00e9"]}`, "[", "<p>a</p><?x ?><!-- c -->",
		"<script>x</style>", "rgb(1, 2, 3)", "#abc", "a < b &amp; c", "\xff<", "false"} {
		f.Add(s)
	}
	f.Fuzz(func(_ *testing.T, s string) { run(s) })
}

func FuzzJSON(f *testing.F) {
	fuzz(f, func(s string) {
		if v, ok := DecodeJSON(s, true); ok {
			EncodeJSON(v)
			encodeNumeric(v)
		}
		DecodeJSON(s, false)
	})
}

func FuzzNumeric(f *testing.F) {
	fuzz(f, func(s string) {
		numeric(s)
		Intval(Str(s))
		Floatval(Str(s))
		Greater(Str(s), Str("10"))
		LooseEq(Str(s), "1")
	})
}

func FuzzStripTags(f *testing.F) {
	fuzz(f, func(s string) { StripAllTags(s); StripAllTagsBreaks(s); EscHTML(s); EscAttr(s) })
}

func FuzzSanitize(f *testing.F) {
	fuzz(f, func(s string) {
		for k := None; k <= ColorVal; k++ {
			Sanitize(k, Str(s))
		}
	})
}

// FuzzFront runs the front end over one option set to the input.
func FuzzFront(f *testing.F) {
	fuzz(f, func(s string) {
		for _, version := range []string{"legacy", "classic", "fancyBox2"} {
			o := func(name string) (Value, bool) {
				switch name {
				case "fancybox_scriptVersion":
					return Str(version), true
				case "fancybox_enableImg", "fancybox_enableYoutube":
					return Str("1"), true
				case "fancybox_autoSelector", "fancybox_classType", "fancybox_overlayColor", "fancybox_autoClick", "fancybox_PDFonStart":
					return Str(s), true
				}
				return Value{}, false
			}
			Front(&Site{Opts: o, PluginURL: "http://x/"})
		}
	})
}
