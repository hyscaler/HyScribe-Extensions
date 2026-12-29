// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import "strings"

// BasicTags is the default tag checklist shown on the settings page.
var BasicTags = []string{
	"a", "abbr", "acronym", "address", "article", "aside", "audio", "b", "big",
	"blockquote", "br", "canvas", "center", "cite", "code", "dd", "del", "div", "dl", "dt",
	"em", "embed", "form", "footer", "h1", "h2", "h3", "h4", "h5", "h6", "header", "hr", "i", "img", "ins",
	"li", "nav", "ol", "p", "pre", "q", "s", "section", "small", "span", "strike", "strong", "sub",
	"sup", "svg", "table", "td", "template", "th", "time", "tr", "u", "ul", "video",
}

// ExcludePagesList is the list of page types that can be disabled.
var ExcludePagesList = []struct{ Key, Label string }{
	{"home", "Home Page"},
	{"feed", "Posts RSS Feed"},
	{"search", "Search Archive"},
	{"author", "Author Archive"},
	{"category", "Category Archive"},
	{"tag", "Tag Archive"},
	{"woocommerce", "WooCommerce Products"},
}

// ExcludeConditionals maps the saved exclude_pages values to the WordPress
// conditional tag that checks for each page kind.
var ExcludeConditionals = map[string]string{
	"home":     "is_home",
	"feed":     "is_feed",
	"search":   "is_search",
	"author":   "is_author",
	"category": "is_category",
	"tag":      "is_tag",
}

// RenderPage renders the settings page HTML.
func RenderPage(s *Settings, saved, nonceField string) string {
	var b strings.Builder

	if saved != "" {
		b.WriteString(`<div id="message" class="updated fade"><p>Options saved.</p></div>`)
	}

	b.WriteString(`<div class="wrap advanced-excerpt">`)
	b.WriteString(`<h2>Advanced Excerpt Options</h2>`)
	b.WriteString(`<div class="advanced-excerpt-container"><div class="advanced-excerpt-main">`)
	b.WriteString(`<form method="post" autocomplete="off">`)
	b.WriteString(`<input type="hidden" name="ae_save" value="1">`)
	b.WriteString(nonceField)

	b.WriteString(`<table class="form-table">`)

	// Length
	b.WriteString(`<tr valign="top"><th scope="row"><label for="length">Excerpt Length:</label></th><td>`)
	b.WriteString(`<input name="length" type="text" id="length" value="`)
	b.WriteString(EscAttr(intStr(s.Length)))
	b.WriteString(`" size="2" /> <select name="length_type">`)
	b.WriteString(`<option value="characters"`)
	if s.LengthType == "characters" {
		b.WriteString(` selected="selected"`)
	}
	b.WriteString(`>Characters</option>`)
	b.WriteString(`<option value="words"`)
	if s.LengthType == "words" {
		b.WriteString(` selected="selected"`)
	}
	b.WriteString(`>Words</option></select></td></tr>`)

	// Ellipsis
	b.WriteString(`<tr valign="top"><th scope="row"><label for="ellipsis">Ellipsis:</label></th><td>`)
	b.WriteString(`<input name="ellipsis" type="text" id="ellipsis" value="`)
	b.WriteString(EscAttr(s.Ellipsis))
	b.WriteString(`" size="5" /><p class="description">Will substitute the part of the post that is omitted in the excerpt.</p></td></tr>`)

	// Finish
	b.WriteString(`<tr valign="top"><th scope="row">Finish:</th><td><p>`)
	for _, opt := range []struct{ val, label string }{
		{"exact", "Exact"},
		{"exact_w_spaces", "Exact (count spaces as well)"},
		{"word", "Word"},
		{"sentence", "Sentence"},
	} {
		b.WriteString(`<label><input type="radio" name="finish" value="`)
		b.WriteString(opt.val)
		b.WriteString(`"`)
		if s.Finish == opt.val {
			b.WriteString(` checked="checked"`)
		}
		b.WriteString(` /> `)
		b.WriteString(opt.label)
		b.WriteString(`</label><br />`)
	}
	b.WriteString(`</p><p class="description">Prevents cutting a word or sentence at the end of an excerpt.</p></td></tr>`)

	// Read More Link
	b.WriteString(`<tr valign="top"><th scope="row">Read More Link:</th><td>`)
	writeCheckbox(&b, "add_link", "Add read more link to excerpt", s.AddLink)
	b.WriteString(`<input name="read_more" type="text" id="read-more" value="`)
	b.WriteString(EscAttr(s.ReadMore))
	b.WriteString(`" /><br><ul class="sub-options">`)
	writeCheckboxLi(&b, "link_new_tab", "Open read more link in new tab", s.LinkNewTab)
	writeCheckboxLi(&b, "link_screen_reader", "Screen readers compatibility", s.LinkScreenReader)
	writeCheckboxLi(&b, "link_exclude_length", "Remove link if the whole post content shown", s.LinkExcludeLength)
	writeCheckboxLi(&b, "link_on_custom_excerpt", "Add the link even if a custom excerpt is shown.", s.LinkOnCustomExcerpt)
	b.WriteString(`</ul></td></tr>`)

	// No Custom Excerpts
	b.WriteString(`<tr valign="top"><th scope="row"><label for="no-custom">No Custom Excerpts:</label></th><td>`)
	writeCheckbox(&b, "no_custom", "Generate excerpts even if a post has a custom excerpt attached.", s.NoCustom)
	b.WriteString(`<ul class="sub-options"><li>`)
	writeCheckbox(&b, "no_custom_from_custom", "Use the custom excerpt (if disabled the excerpt is generated from the content)", s.NoCustomFromCustom)
	b.WriteString(`</li></ul></td></tr>`)

	// Link Whole Excerpt
	b.WriteString(`<tr valign="top"><th scope="row"><label for="link-excerpt">Link Whole Excerpt:</label></th><td>`)
	writeCheckbox(&b, "link_excerpt", "Makes the whole excerpt be a link to the post.", s.LinkExcerpt)
	b.WriteString(`</td></tr>`)

	// Strip Shortcodes
	b.WriteString(`<tr valign="top"><th scope="row"><label for="no-shortcode">Strip Shortcodes:</label></th><td>`)
	writeCheckbox(&b, "no_shortcode", "Remove shortcodes from the excerpt. (recommended)", s.NoShortcode)
	b.WriteString(`</td></tr>`)

	// Filter
	b.WriteString(`<tr valign="top"><th scope="row">Filter:</th><td><p>`)
	writeCheckbox(&b, "the_excerpt", "the_excerpt()", s.TheExcerpt)
	writeCheckbox(&b, "the_content", "the_content()", s.TheContent)
	b.WriteString(`</p><ul class="sub-options"><li>`)
	writeCheckbox(&b, "the_content_no_break", "Only filter the_content() when there's no break tag in the post content", s.TheContentNoBreak)
	b.WriteString(`</li></ul></td></tr>`)

	// Disable On
	b.WriteString(`<tr valign="top"><th scope="row">Disable On:</th><td><p>`)
	for _, ep := range ExcludePagesList {
		checked := false
		for _, p := range s.ExcludePages {
			if p == ep.Key {
				checked = true
				break
			}
		}
		b.WriteString(`<label><input name="exclude_pages[]" type="checkbox" value="`)
		b.WriteString(EscAttr(ep.Key))
		b.WriteString(`"`)
		if checked {
			b.WriteString(` checked="checked"`)
		}
		b.WriteString(` /> `)
		b.WriteString(ep.Label)
		b.WriteString(`</label><br />`)
	}
	b.WriteString(`</p><p class="description">Disables excerpt filtering for certain page types.</p></td></tr>`)

	// Strip Tags
	b.WriteString(`<tr valign="top"><th scope="row">Strip Tags:</th><td>`)
	b.WriteString(`<label><input name="allowed_tags_option" type="radio" value="dont_remove_any"`)
	if s.AllowedTagsOption == "dont_remove_any" {
		b.WriteString(` checked="checked"`)
	}
	b.WriteString(` /> Don't remove any tags</label><br />`)
	b.WriteString(`<label><input name="allowed_tags_option" type="radio" value="remove_all_tags_except"`)
	if s.AllowedTagsOption == "remove_all_tags_except" {
		b.WriteString(` checked="checked"`)
	}
	b.WriteString(` /> Remove all tags except the following</label>`)

	// Tag checkboxes
	tagList := mergeUnique(BasicTags, s.AllowedTags)
	for _, tag := range tagList {
		checked := false
		for _, t := range s.AllowedTags {
			if t == tag {
				checked = true
				break
			}
		}
		b.WriteString(`<label><input name="allowed_tags[]" type="checkbox" value="`)
		b.WriteString(EscAttr(tag))
		b.WriteString(`"`)
		if checked {
			b.WriteString(` checked="checked"`)
		}
		b.WriteString(` /> <code>`)
		b.WriteString(EscHTML(tag))
		b.WriteString(`</code></label> `)
	}
	b.WriteString(`</td></tr>`)

	b.WriteString(`</table>`)
	b.WriteString(`<p class="submit"><input type="submit" name="Submit" class="button-primary" value="Save Changes" /></p>`)
	b.WriteString(`</form></div></div></div>`)

	return b.String()
}

func writeCheckbox(b *strings.Builder, name, label string, checked bool) {
	b.WriteString(`<label><input name="`)
	b.WriteString(EscAttr(name))
	b.WriteString(`" type="checkbox" value="on"`)
	if checked {
		b.WriteString(` checked="checked"`)
	}
	b.WriteString(` /> `)
	b.WriteString(label)
	b.WriteString(`</label><br />`)
}

func writeCheckboxLi(b *strings.Builder, name, label string, checked bool) {
	b.WriteString(`<li>`)
	writeCheckbox(b, name, label, checked)
	b.WriteString(`</li>`)
}

func mergeUnique(a, b []string) []string {
	seen := map[string]bool{}
	var result []string
	for _, s := range a {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	for _, s := range b {
		if !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}
