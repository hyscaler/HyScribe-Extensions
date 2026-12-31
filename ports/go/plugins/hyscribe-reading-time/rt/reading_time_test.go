// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import "testing"

func TestCalculateReadingTimeBasic(t *testing.T) {
	// 300 words at 300 WPM = 1 minute
	content := words(300)
	got := CalculateReadingTime(content, 300, false, StripShortcodes, StripTags)
	if got != "1" {
		t.Errorf("300 words at 300 WPM = %q, want 1", got)
	}
}

func TestCalculateReadingTimeCeil(t *testing.T) {
	// 350 words at 300 WPM = 1.167, ceil = 2
	content := words(350)
	got := CalculateReadingTime(content, 300, false, StripShortcodes, StripTags)
	if got != "2" {
		t.Errorf("350 words at 300 WPM = %q, want 2", got)
	}
}

func TestCalculateReadingTimeLessThanOne(t *testing.T) {
	content := words(10)
	got := CalculateReadingTime(content, 300, false, StripShortcodes, StripTags)
	if got != "< 1" {
		t.Errorf("10 words at 300 WPM = %q, want < 1", got)
	}
}

func TestCalculateReadingTimeEmpty(t *testing.T) {
	got := CalculateReadingTime("", 300, false, StripShortcodes, StripTags)
	if got != "< 1" {
		t.Errorf("empty content = %q, want < 1", got)
	}
}

func TestCalculateReadingTimeWithImages(t *testing.T) {
	// Content with images: 300 words + 1 image (12 seconds = 12*300/60 = 60 words)
	content := words(300) + ` <img src="test.jpg" /> `
	got := CalculateReadingTime(content, 300, false, StripShortcodes, StripTags)
	// 300 + 60 = 360 words at 300 WPM = 1.2, ceil = 2
	if got != "2" {
		t.Errorf("300 words + 1 image = %q, want 2", got)
	}
}

func TestCalculateReadingTimeExcludeImages(t *testing.T) {
	content := words(300) + ` <img src="test.jpg" /> `
	got := CalculateReadingTime(content, 300, true, StripShortcodes, StripTags)
	// Images excluded, 300 words at 300 WPM = 1
	if got != "1" {
		t.Errorf("300 words, images excluded = %q, want 1", got)
	}
}

func TestCalculateReadingTimeWithShortcodes(t *testing.T) {
	// Without includeShortcodes, shortcodes are stripped
	content := words(280) + " [gallery ids='1,2,3'] " + words(20)
	got := CalculateReadingTime(content, 300, true, StripShortcodes, StripTags)
	// Shortcodes stripped, ~300 words remain
	if got != "1" {
		t.Errorf("with shortcodes stripped = %q, want 1", got)
	}
}

func TestCalculateReadingTimeIncludeShortcodes(t *testing.T) {
	content := words(280) + " [gallery ids='1,2,3'] " + words(20)
	got := CalculateReadingTime(content, 300, true, nil, StripTags)
	// Shortcodes included: 280 + shortcode words + 20 > 300, so ceil > 1
	if got != "2" {
		t.Errorf("with shortcodes included = %q, want 2", got)
	}
}

func TestCalculateReadingTimeCustomWPM(t *testing.T) {
	content := words(600)
	got := CalculateReadingTime(content, 200, true, StripShortcodes, StripTags)
	// 600 / 200 = 3
	if got != "3" {
		t.Errorf("600 words at 200 WPM = %q, want 3", got)
	}
}

func TestCalculateReadingTimeZeroWPM(t *testing.T) {
	content := words(300)
	got := CalculateReadingTime(content, 0, true, StripShortcodes, StripTags)
	// Should default to 300 WPM
	if got != "1" {
		t.Errorf("300 words at 0 WPM (default 300) = %q, want 1", got)
	}
}

func TestCalculateImages(t *testing.T) {
	tests := []struct {
		images int
		wpm    float64
		want   int
	}{
		{0, 300, 0},
		{1, 300, 60},   // 12 * 300/60 = 60
		{2, 300, 115},  // 60 + 11*300/60 = 60 + 55 = 115
		{10, 300, 375}, // 60+55+50+45+40+35+30+25+20+15
		{11, 300, 390}, // 375 + 3*300/60 = 375 + 15 = 390
	}
	for _, tc := range tests {
		got := CalculateImages(tc.images, tc.wpm)
		if got != tc.want {
			t.Errorf("CalculateImages(%d, %.0f) = %d, want %d", tc.images, tc.wpm, got, tc.want)
		}
	}
}

func TestCountWords(t *testing.T) {
	tests := []struct {
		text string
		want int
	}{
		{"", 0},
		{"hello", 1},
		{"hello world", 2},
		{"  hello   world  ", 2},
		{"one\ntwo\tthree", 3},
	}
	for _, tc := range tests {
		got := CountWords(tc.text)
		if got != tc.want {
			t.Errorf("CountWords(%q) = %d, want %d", tc.text, got, tc.want)
		}
	}
}

func TestStripTags(t *testing.T) {
	tests := []struct {
		html string
		want string
	}{
		{"hello", "hello"},
		{"<p>hello</p>", " hello "},
		{"<a href='x'>link</a> text", " link  text"},
		{"no tags here", "no tags here"},
		{"<img src='x' />", " "},
	}
	for _, tc := range tests {
		got := StripTags(tc.html)
		if got != tc.want {
			t.Errorf("StripTags(%q) = %q, want %q", tc.html, got, tc.want)
		}
	}
}

func TestStripShortcodes(t *testing.T) {
	tests := []struct {
		content string
		want    string
	}{
		{"hello", "hello"},
		{"before [gallery] after", "before  after"},
		{"before [gallery ids='1,2'] after", "before  after"},
		{"before [caption]text[/caption] after", "before  after"},
		{"no shortcodes", "no shortcodes"},
		{"[sc]", ""},
		{"[sc /]", ""},
	}
	for _, tc := range tests {
		got := StripShortcodes(tc.content)
		if got != tc.want {
			t.Errorf("StripShortcodes(%q) = %q, want %q", tc.content, got, tc.want)
		}
	}
}

func TestAddPostfix(t *testing.T) {
	tests := []struct {
		time, singular, multiple, want string
	}{
		{"< 1", "minute", "minutes", "minute"},
		{"1", "minute", "minutes", "minute"},
		{"2", "minute", "minutes", "minutes"},
		{"5", "minute", "minutes", "minutes"},
		{"10", "minute", "minutes", "minutes"},
	}
	for _, tc := range tests {
		got := AddPostfix(tc.time, tc.singular, tc.multiple)
		if got != tc.want {
			t.Errorf("AddPostfix(%q, %q, %q) = %q, want %q", tc.time, tc.singular, tc.multiple, got, tc.want)
		}
	}
}

func TestGenerateOutput(t *testing.T) {
	got := GenerateOutput("Reading Time: ", "5", "minutes", "")
	for _, want := range []string{
		`class="span-reading-time rt-reading-time"`,
		`class="rt-label rt-prefix"`,
		`class="rt-time"`,
		`class="rt-label rt-postfix"`,
		"Reading Time: ",
		"5",
		"minutes",
	} {
		if !contains(got, want) {
			t.Errorf("GenerateOutput missing %q in:\n%s", want, got)
		}
	}
}

func TestGenerateOutputWithStyle(t *testing.T) {
	got := GenerateOutput("", "3", "", "block")
	if !contains(got, `style="display: block;"`) {
		t.Errorf("missing style in:\n%s", got)
	}
}

func TestGenerateOutputNoStyle(t *testing.T) {
	got := GenerateOutput("", "3", "", "")
	if contains(got, "style=") {
		t.Errorf("unexpected style in:\n%s", got)
	}
}

func TestCountImages(t *testing.T) {
	tests := []struct {
		content string
		want    int
	}{
		{"", 0},
		{`<img src="a.jpg" />`, 1},
		{`<IMG SRC="a.jpg" />`, 1},
		{`<img src="a.jpg" /><p>text</p><img src="b.jpg" />`, 2},
		{"no images here", 0},
	}
	for _, tc := range tests {
		got := countImages(tc.content)
		if got != tc.want {
			t.Errorf("countImages(%q) = %d, want %d", tc.content, got, tc.want)
		}
	}
}

func TestHTMLContentReadingTime(t *testing.T) {
	// Content with HTML tags should be stripped before counting
	content := "<p>" + words(300) + "</p>"
	got := CalculateReadingTime(content, 300, true, StripShortcodes, StripTags)
	if got != "1" {
		t.Errorf("HTML content = %q, want 1", got)
	}
}

// words generates n space-separated words.
func words(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			s += " "
		}
		s += "word"
	}
	return s
}

func contains(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
