// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import "testing"

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add("<script>alert(1)</script>")
	f.Add(`"quotes" & 'apostrophes'`)
	f.Fuzz(func(t *testing.T, data string) {
		result := EscHTML(data)
		for _, c := range result {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
		}
	})
}

func FuzzKeepNumericOrComma(f *testing.F) {
	f.Add("1,2,3")
	f.Add("abc<script>")
	f.Add("")
	f.Fuzz(func(t *testing.T, data string) {
		result := keepNumericOrComma(data)
		for _, c := range result {
			if !((c >= '0' && c <= '9') || c == ',') {
				t.Errorf("keepNumericOrComma(%q) contains %c", data, c)
			}
		}
	})
}

func FuzzExpandTemplate(f *testing.F) {
	f.Add(`<a href="{permalink}">{title}</a>`)
	f.Add("{unknown}")
	f.Add("no vars")
	f.Fuzz(func(t *testing.T, template string) {
		wp := newFakeWp()
		ExpandTemplate(template, wp, 1) // Must not panic.
	})
}

func FuzzParseShortcodeAtts(f *testing.F) {
	f.Add("")
	f.Add("only")
	f.Add("page")
	f.Fuzz(func(t *testing.T, only string) {
		ParseShortcodeAtts(map[string]string{"only": only}) // Must not panic.
	})
}
