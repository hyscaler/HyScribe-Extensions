// SPDX-License-Identifier: AGPL-3.0-or-later

package cc

import (
	"strings"
	"testing"
)

func FuzzParseCSS(f *testing.F) {
	f.Add(`{"sccss-content":"body{}"}`)
	f.Add(`{}`)
	f.Add(``)
	f.Add(`{"sccss-content":"<script>alert(1)</script>"}`)
	f.Fuzz(func(t *testing.T, data string) {
		result := ParseCSS(data)
		if strings.ContainsRune(result, 0) {
			t.Errorf("ParseCSS output contains NUL byte")
		}
	})
}

func FuzzCleanCSS(f *testing.F) {
	f.Add("body { color: red; }")
	f.Add("<script>alert(1)</script>")
	f.Add("h1 &gt; h2 {}")
	f.Add("</style><script>alert(1)</script>")
	f.Add("</st</styleyle>alert(1)")
	f.Add("<<b>/style><script>alert(1)</script>")
	f.Fuzz(func(t *testing.T, data string) {
		result := CleanCSS(data)
		// Output must never contain </ which could close the <style> element.
		if strings.Contains(result, "</") {
			t.Errorf("CleanCSS(%q) contains </: %q", data, result)
		}
	})
}

func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add(`<script>"xss"</script>`)
	f.Add("Q&amp;A")
	f.Fuzz(func(t *testing.T, data string) {
		result := EscHTML(data)
		for _, c := range result {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
		}
		if strings.Contains(data, "&amp;") && strings.Contains(result, "&amp;amp;") {
			t.Errorf("EscHTML(%q) double-escaped &amp;", data)
		}
	})
}

func FuzzEscTextarea(f *testing.F) {
	f.Add("hello")
	f.Add(`<script>"xss"</script>`)
	f.Add("Q&amp;A")
	f.Add("h1 &gt; h2 {}")
	f.Fuzz(func(t *testing.T, data string) {
		result := EscTextarea(data)
		for _, c := range result {
			if c == '<' || c == '>' {
				t.Errorf("EscTextarea(%q) contains raw %c", data, c)
			}
		}
	})
}
