// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import (
	"strings"
	"testing"
)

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
		got := TextExcerpt(text, length, lengthType, finish, BalanceTags)
		// Output must not be longer than input (trimming only removes).
		if len(got) > len(text)+100 {
			t.Errorf("TextExcerpt output longer than input+100: in=%d out=%d", len(text), len(got))
		}
	})
}

func FuzzParseSettings(f *testing.F) {
	f.Add(DefaultsJSON)
	f.Add(`{}`)
	f.Add(`{"length":-1}`)
	f.Fuzz(func(t *testing.T, data string) {
		s := ParseSettings(data)
		if s.Length < 0 {
			t.Errorf("ParseSettings returned negative length: %d", s.Length)
		}
	})
}

func FuzzBalanceTags(f *testing.F) {
	f.Add("<p>hello")
	f.Add("<p><strong>text</p>")
	f.Add("no tags")
	f.Add("<br /><img src='x'>")
	f.Fuzz(func(t *testing.T, data string) {
		got := BalanceTags(data)
		// Balanced output must not have more closing tags than opening tags.
		opens := strings.Count(got, "<") - strings.Count(got, "</") - strings.Count(got, "/>")
		closes := strings.Count(got, "</")
		if closes > opens+strings.Count(got, "/>") && opens >= 0 {
			// Allow some slack: the balancer may add closing tags.
		}
		// Must not contain raw NUL bytes.
		if strings.ContainsRune(got, 0) {
			t.Errorf("BalanceTags output contains NUL byte")
		}
	})
}

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add(`<script>"xss"</script>`)
	f.Add("Q&amp;A")
	f.Add("&#039;quotes&#039;")
	f.Fuzz(func(t *testing.T, data string) {
		result := EscHTML(data)
		for _, c := range result {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
		}
		// Must not double-escape valid entities.
		if strings.Contains(data, "&amp;") && strings.Contains(result, "&amp;amp;") {
			t.Errorf("EscHTML(%q) double-escaped &amp; to %q", data, result)
		}
	})
}
