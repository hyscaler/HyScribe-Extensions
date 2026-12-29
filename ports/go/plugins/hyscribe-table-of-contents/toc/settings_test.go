// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"strings"
	"testing"
)

func TestNewOptions(t *testing.T) {
	if got := NewOptions("", false).Str("heading_text", ""); got != "Table of Contents" {
		t.Errorf("absent option: heading_text %q, want the default", got)
	}
	for raw, want := range map[string]string{
		`{"start":"3"}`: `{"start":"3"}`,
		`["a","b"]`:     `["a","b"]`,
		`false`:         `[]`,
		`null`:          `[]`,
		``:              `[]`,
		`"text"`:        `["text"]`,
		`7`:             `[7]`,
		`true`:          `[true]`,
	} {
		if got := EncodeJSON(NewOptions(raw, true).Map()); got != want {
			t.Errorf("NewOptions(%q) = %s, want %s", raw, got, want)
		}
	}
}

func TestSanitizeInputNotArray(t *testing.T) {
	// Every registered setting the form leaves empty goes.
	stored := OptionsFrom(DecodeJSON(`{"heading_text":"Kept","own":"x"}`).(*Map))
	got := EncodeJSON(Sanitize("text", stored, true))
	if !strings.HasPrefix(got, `{"own":"x",`) || strings.Contains(got, `"heading_text"`) {
		t.Errorf("Sanitize of a string: %s", got)
	}
	if got := Sanitize("text", stored, false); got != "text" {
		t.Errorf("Sanitize not posted: %v", got)
	}
}

func TestPage(t *testing.T) {
	opts := OptionsFrom(Defaults())
	opts.Map().Set("heading_text", `Say "hi" <b>`)
	opts.Map().Set("theme", "white")
	opts.Map().Set("width", "300px")
	opts.Map().Set("restrict_url_text", "a\n<b>")
	opts.Map().Set("title_font_size_units", "px")
	page := Page(opts, `<input type="hidden" name="option_page" value="ez-toc-settings" />`, `/hs-admin/options?x="1"`)
	for _, want := range []string{
		`<form method="post" action="/hs-admin/options?x=&quot;1&quot;"`,
		`<input type="hidden" name="option_page" value="ez-toc-settings" />`,
		`name="ez-toc-settings[heading_text]" value="Say &quot;hi&quot; &lt;b&gt;"`,
		`<input name="ez-toc-settings[theme]" id="ez-toc-settings[theme][white]" type="radio" value="white" checked='checked' /> White</label>`,
		`<option value="300px" selected='selected'>300px</option>`,
		`<optgroup label="Fixed">`,
		`<textarea rows="10" cols="50" class="regular-text" id="ez-toc-settings[restrict_url_text]" name="ez-toc-settings[restrict_url_text]">a` + "\n" + `&lt;b&gt;</textarea>`,
		`<input type="checkbox" id="ez-toc-settings[show_heading_text]" name="ez-toc-settings[show_heading_text]" value="1" checked='checked' />`,
		`<input type="checkbox" id="ez-toc-settings[lowercase]" name="ez-toc-settings[lowercase]" value="1" />`,
		`id="ez-toc-settings[enabled_post_types][post]" type="checkbox" value="post" checked='checked' /> Posts</label>`,
		`id="ez-toc-settings[visibility_hide_by_device][mobile]" type="checkbox" value="mobile" checked='checked' /> Mobile</label>`,
		`<select id="ez-toc-settings[title_font_size_units]" name="ez-toc-settings[title_font_size_units]"><option value="pt">pt</option><option value="px" selected='selected'>px</option>`,
		`<select id="ez-toc-settings[width_custom_units]" name="ez-toc-settings[width_custom_units]"><option value="px" selected='selected'>px</option>`,
		`<input type="text" class="ez-toc-color-picker" id="ez-toc-settings[custom_background_colour]"`,
		`<input type="number" class="regular-text" id="ez-toc-settings[word_count_limit]"`,
		`<hr/>`,
		`<p class="submit">`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Contains(page, `id="eztoc-prosettings"`) {
		t.Error("an empty section has a table")
	}
}
