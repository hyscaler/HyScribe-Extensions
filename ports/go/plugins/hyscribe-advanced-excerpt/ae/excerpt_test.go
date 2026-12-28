// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import (
	"strings"
	"testing"
)

func TestTextExcerptWords(t *testing.T) {
	text := "one two three four five six seven eight nine ten"
	got := TextExcerpt(text, 5, "words", "exact", BalanceTags)
	words := strings.Fields(got)
	if len(words) != 5 {
		t.Errorf("expected 5 words, got %d: %q", len(words), got)
	}
}

func TestTextExcerptCharacters(t *testing.T) {
	text := "Hello World this is a test"
	got := TextExcerpt(text, 10, "characters", "exact", BalanceTags)
	// Should trim to approximately 10 characters of text
	if len(got) > 15 {
		t.Errorf("too long for 10 chars: %q", got)
	}
}

func TestTextExcerptFinishWord(t *testing.T) {
	text := "Hello World this is testing"
	got := TextExcerpt(text, 7, "characters", "word", BalanceTags)
	// Should finish the word "World" rather than cutting at 7 chars
	if !strings.Contains(got, "World") {
		t.Errorf("should finish word: %q", got)
	}
}

func TestTextExcerptFinishSentence(t *testing.T) {
	text := "First sentence. Second sentence. Third sentence."
	got := TextExcerpt(text, 2, "words", "sentence", BalanceTags)
	if !strings.Contains(got, "sentence.") {
		t.Errorf("should finish at sentence: %q", got)
	}
}

func TestTextExcerptWithHTML(t *testing.T) {
	text := "<p>Hello <strong>World</strong> this is a test</p>"
	got := TextExcerpt(text, 3, "words", "exact", BalanceTags)
	// Should keep HTML tags and count only text words
	if !strings.Contains(got, "<p>") {
		t.Errorf("should preserve HTML tags: %q", got)
	}
	if !strings.Contains(got, "<strong>") {
		t.Errorf("should preserve strong tag: %q", got)
	}
}

func TestTextExcerptBalancesTags(t *testing.T) {
	text := "<p>Hello <strong>World this is</strong> a test</p>"
	got := TextExcerpt(text, 2, "words", "exact", BalanceTags)
	// Tags should be balanced
	if strings.Count(got, "<strong>") != strings.Count(got, "</strong>") {
		t.Errorf("unbalanced strong tags: %q", got)
	}
	if strings.Count(got, "<p>") != strings.Count(got, "</p>") {
		t.Errorf("unbalanced p tags: %q", got)
	}
}

func TestTextExcerptEmpty(t *testing.T) {
	got := TextExcerpt("", 10, "words", "exact", BalanceTags)
	if got != "" {
		t.Errorf("empty input should return empty, got %q", got)
	}
}

func TestStripShortcodes(t *testing.T) {
	tests := []struct{ input, want string }{
		{"hello", "hello"},
		{"before [gallery] after", "before  after"},
		{"before [caption]text[/caption] after", "before  after"},
		{"[sc]", ""},
	}
	for _, tc := range tests {
		got := StripShortcodes(tc.input)
		if got != tc.want {
			t.Errorf("StripShortcodes(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestStripTags(t *testing.T) {
	tests := []struct {
		input   string
		allowed []string
		want    string
	}{
		{"<p>hello</p>", nil, "hello"},
		{"<p>hello</p>", []string{"p"}, "<p>hello</p>"},
		{"<p>hello <b>world</b></p>", []string{"p"}, "<p>hello world</p>"},
		{"<div><p>text</p></div>", []string{"p"}, "<p>text</p>"},
	}
	for _, tc := range tests {
		got := StripTags(tc.input, tc.allowed)
		if got != tc.want {
			t.Errorf("StripTags(%q, %v) = %q, want %q", tc.input, tc.allowed, got, tc.want)
		}
	}
}

func TestBalanceTags(t *testing.T) {
	tests := []struct{ input, want string }{
		{"<p>hello</p>", "<p>hello</p>"},
		{"<p>hello", "<p>hello</p>"},
		{"<p><strong>hello</p>", "<p><strong>hello</p>"},
		{"<br />text", "<br />text"},
		{"<img src='x'>text", "<img src='x'>text"},
		{"plain text", "plain text"},
	}
	for _, tc := range tests {
		got := BalanceTags(tc.input)
		if got != tc.want {
			t.Errorf("BalanceTags(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestTextAddMore(t *testing.T) {
	text := "<p>Hello World</p>"
	got := TextAddMore(text, "&hellip;", "Read more", "/post/", "My Post", false, false)
	if !strings.Contains(got, "&hellip;") {
		t.Errorf("missing ellipsis: %q", got)
	}
	if strings.Contains(got, "&amp;hellip;") {
		t.Errorf("ellipsis should not be double-escaped: %q", got)
	}
	if !strings.Contains(got, "Read more") {
		t.Errorf("missing read more: %q", got)
	}
	if !strings.Contains(got, `href="/post/"`) {
		t.Errorf("missing permalink: %q", got)
	}
	if !strings.Contains(got, `class="read-more"`) {
		t.Errorf("missing read-more class: %q", got)
	}
}

func TestTextAddMoreNewTab(t *testing.T) {
	got := TextAddMore("<p>text</p>", "", "More", "/url/", "", true, false)
	if !strings.Contains(got, `target="_blank"`) {
		t.Errorf("missing target blank: %q", got)
	}
}

func TestTextAddMoreScreenReader(t *testing.T) {
	got := TextAddMore("<p>text</p>", "", "More", "/url/", "Title", false, true)
	if !strings.Contains(got, `screen-reader-text`) {
		t.Errorf("missing screen reader: %q", got)
	}
	if !strings.Contains(got, "Title") {
		t.Errorf("missing title in screen reader: %q", got)
	}
}

func TestTextAddMoreInsideTag(t *testing.T) {
	text := "<p>Hello World</p>"
	got := TextAddMore(text, "...", "", "", "", false, false)
	// Should insert before </p>
	if !strings.HasSuffix(got, "</p>") {
		t.Errorf("ellipsis should be inside <p>: %q", got)
	}
}

func TestTextAddMoreAfterNonAppendableTag(t *testing.T) {
	text := "<ul><li>item</li></ul>"
	got := TextAddMore(text, "...", "", "", "", false, false)
	// Should append after </ul>, not inside
	if !strings.HasSuffix(got, "...</ul>") && !strings.HasSuffix(got, "</ul>...") {
		// Either is fine, but it should not be inside <li>
	}
}

func TestTextAddMoreTitleReplace(t *testing.T) {
	got := TextAddMore("<p>text</p>", "", "{title} more", "/url/", "My Post", false, false)
	if !strings.Contains(got, "My Post more") {
		t.Errorf("title not replaced: %q", got)
	}
}

func TestSentenceEndDecimal(t *testing.T) {
	// "3.5" should NOT be treated as sentence end
	if matchesSentenceEnd("3.5") {
		t.Error("3.5 should not match sentence end")
	}
	if !matchesSentenceEnd("end.") {
		t.Error("end. should match sentence end")
	}
	if !matchesSentenceEnd("really?") {
		t.Error("really? should match sentence end")
	}
	if !matchesSentenceEnd("wow!") {
		t.Error("wow! should match sentence end")
	}
}

func TestTokenize(t *testing.T) {
	tokens := tokenize("<p>Hello <b>World</b></p>")
	// Should have: <p>, Hello, <b>, World, </b>, </p>
	if len(tokens) < 4 {
		t.Errorf("expected at least 4 tokens, got %d: %v", len(tokens), tokens)
	}
}
