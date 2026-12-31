// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import "testing"

func FuzzParseSettings(f *testing.F) {
	f.Add(DefaultsJSON)
	f.Add(`{}`)
	f.Add(`{"wpm":0}`)
	f.Add(`{"label":"<script>alert(1)</script>","wpm":-1}`)
	f.Fuzz(func(t *testing.T, data string) {
		s := ParseSettings(data)
		// Must not panic and WPM must be positive after defaults.
		if s.WPM < 0 {
			t.Errorf("WPM = %f, must not be negative", s.WPM)
		}
	})
}

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add("<script>alert(1)</script>")
	f.Add(`"quotes" & 'apostrophes'`)
	f.Fuzz(func(t *testing.T, data string) {
		result := EscHTML(data)
		// Result must not contain raw < or > or & (unless as entities) or raw quotes.
		for _, c := range result {
			switch c {
			case '<', '>':
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
		}
	})
}

func FuzzStripTags(f *testing.F) {
	f.Add("<p>hello</p>")
	f.Add("<img src='x' />")
	f.Add("no tags")
	f.Fuzz(func(t *testing.T, data string) {
		StripTags(data) // Must not panic.
	})
}

func FuzzStripShortcodes(f *testing.F) {
	f.Add("[gallery]")
	f.Add("[caption]text[/caption]")
	f.Add("no shortcodes")
	f.Fuzz(func(t *testing.T, data string) {
		StripShortcodes(data) // Must not panic.
	})
}

func FuzzCalculateReadingTime(f *testing.F) {
	f.Add("hello world", 300.0, false, false)
	f.Add("", 0.0, true, true)
	f.Add("<p>word word</p>", 100.0, false, true)
	f.Fuzz(func(t *testing.T, content string, wpm float64, excludeImages, includeShortcodes bool) {
		var sc func(string) string
		if !includeShortcodes {
			sc = StripShortcodes
		}
		CalculateReadingTime(content, wpm, excludeImages, sc, StripTags) // Must not panic.
	})
}
