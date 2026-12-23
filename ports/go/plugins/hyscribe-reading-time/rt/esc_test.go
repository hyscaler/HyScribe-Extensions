// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import (
	"strings"
	"testing"
)

func TestEscHTML(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hello"},
		{"<script>", "&lt;script&gt;"},
		{`"quotes"`, "&quot;quotes&quot;"},
		{"a & b", "a &amp; b"},
		{"it's", "it&#039;s"},
	}
	for _, tc := range tests {
		got := EscHTML(tc.input)
		if got != tc.want {
			t.Errorf("EscHTML(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestWPKses(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "hello"},
		{"<em>bold</em>", "<em>bold</em>"},
		{"<strong>bold</strong>", "<strong>bold</strong>"},
		{"<b>bold</b>", "<b>bold</b>"},
		{"<br>", "<br>"},
		{"<br/>", "<br/>"},
		{"<script>alert(1)</script>", "&lt;script&gt;alert(1)&lt;/script&gt;"},
		{"<div>text</div>", "&lt;div&gt;text&lt;/div&gt;"},
		{"<a href='x'>link</a>", "&lt;a href=&#039;x&#039;&gt;link&lt;/a&gt;"},
	}
	for _, tc := range tests {
		got := WPKses(tc.input)
		if got != tc.want {
			t.Errorf("WPKses(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestWPKsesNoScript(t *testing.T) {
	got := WPKses(`before <script>alert("xss")</script> after`)
	if strings.Contains(got, "<script>") {
		t.Errorf("WPKses should strip script tags, got: %q", got)
	}
}
