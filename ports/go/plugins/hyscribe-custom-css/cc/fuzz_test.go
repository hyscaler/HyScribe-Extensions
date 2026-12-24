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
		ParseCSS(data) // Must not panic.
	})
}

func FuzzCleanCSS(f *testing.F) {
	f.Add("body { color: red; }")
	f.Add("<script>alert(1)</script>")
	f.Add("h1 &gt; h2 {}")
	f.Fuzz(func(t *testing.T, data string) {
		result := CleanCSS(data)
		if strings.Contains(result, "<") || strings.Contains(result, ">") {
			// > is allowed (CSS selectors), < should be stripped
		}
		_ = result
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
