// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import "testing"

func FuzzTextExcerpt(f *testing.F) {
	f.Add("<p>Hello World this is a test</p>", 5, "words", "exact")
	f.Add("plain text without tags", 10, "characters", "word")
	f.Add("<strong>bold</strong> text. Next sentence.", 2, "words", "sentence")
	f.Add("", 0, "", "")
	f.Fuzz(func(t *testing.T, text string, length int, lengthType, finish string) {
		if length < 0 {
			length = 0
		}
		if length > 10000 {
			length = 10000
		}
		TextExcerpt(text, length, lengthType, finish, BalanceTags) // Must not panic.
	})
}

func FuzzParseSettings(f *testing.F) {
	f.Add(DefaultsJSON)
	f.Add(`{}`)
	f.Add(`{"length":-1}`)
	f.Fuzz(func(t *testing.T, data string) {
		ParseSettings(data) // Must not panic.
	})
}

func FuzzBalanceTags(f *testing.F) {
	f.Add("<p>hello")
	f.Add("<p><strong>text</p>")
	f.Add("no tags")
	f.Add("<br /><img src='x'>")
	f.Fuzz(func(t *testing.T, data string) {
		BalanceTags(data) // Must not panic.
	})
}

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add(`<script>"xss"</script>`)
	f.Fuzz(func(t *testing.T, data string) {
		result := EscHTML(data)
		for _, c := range result {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
		}
	})
}
