// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "strings"

// choice is a select's option.
type choice struct{ value, label string }

// form draws the settings page's rows from the options.
type form struct {
	b strings.Builder
	o Options
}

func name(key string) string { return OptionName + "[" + key + "]" }

func (f *form) section(title string, rows func()) {
	f.b.WriteString("<h2>" + EscHTML(title) + "</h2>\n" + `<table class="form-table" role="presentation"><tbody>` + "\n")
	rows()
	f.b.WriteString("</tbody></table>\n")
}

func (f *form) row(label, field, note string) {
	f.b.WriteString(`<tr><th scope="row">` + EscHTML(label) + "</th><td>" + field)
	if note != "" {
		f.b.WriteString(`<p class="description">` + EscHTML(note) + "</p>")
	}
	f.b.WriteString("</td></tr>\n")
}

func checkbox(field, value, label string, on bool) string {
	checked := ""
	if on {
		checked = ` checked="checked"`
	}
	return `<label><input type="checkbox" name="` + EscAttr(field) + `" value="` + EscAttr(value) + `"` + checked + "> " +
		EscHTML(label) + "</label> "
}

func (f *form) toggle(key, label, note string) {
	f.row(label, checkbox(name(key), "1", label, f.o.On(key)), note)
}

func (f *form) input(typ, key, label, note string) {
	f.row(label, `<input type="`+typ+`" class="regular-text" id="`+key+`" name="`+name(key)+`" value="`+EscAttr(f.o.Str(key))+`">`, note)
}

// selectField is a select; a stored value outside the choices stays one of
// them, so a save keeps it.
func (f *form) selectField(key string, choices []choice) string {
	current := f.o.Str(key)
	found := false
	for _, c := range choices {
		found = found || c.value == current
	}
	if !found {
		choices = append(choices, choice{current, current})
	}
	out := `<select name="` + name(key) + `" id="` + key + `">`
	for _, c := range choices {
		selected := ""
		if c.value == current {
			selected = ` selected="selected"`
		}
		out += `<option value="` + EscAttr(c.value) + `"` + selected + ">" + EscHTML(c.label) + "</option>"
	}
	return out + "</select>"
}

func (f *form) pick(key, label, note string, choices ...choice) {
	f.row(label, f.selectField(key, choices), note)
}

// postTypes are posts, pages and the other types the option already names:
// the host lists no post types.
func (f *form) postTypes(key, label, note string) {
	types := []string{"post", "page"}
	for _, v := range f.o.List(key) {
		if t := Str(v); t != "post" && t != "page" {
			types = append(types, t)
		}
	}
	field := ""
	for _, t := range types {
		field += checkbox(name(key)+"[]", t, t, InArray(t, f.o.Get(key)))
	}
	f.row(label, field, note)
}

// Page is the settings page: its form posts to action with fields, what
// settings_fields() prints.
func Page(opts Options, fields, action string) string {
	f := &form{o: opts}
	f.b.WriteString(`<div class="wrap"><h1>Table of Contents Plus</h1>` + "\n" +
		`<form method="post" action="` + EscAttr(action) + `">` + "\n" + fields + "\n")
	f.section("Auto-insert", func() {
		f.postTypes("auto_insert_post_types", "Auto-insert for", "Automatically insert the table of contents into these post types.")
		f.toggle("show_toc_in_widget_only", "Widget only", "When enabled, the table of contents is not inserted into the content for the selected post types: it only appears where you add the widget.")
		f.postTypes("show_toc_in_widget_only_post_types", "Limit to these post types", "")
		f.pick("position", "Position", "Where in the content the table of contents is inserted.",
			choice{"1", "Before first heading (default)"}, choice{"4", "After first heading"}, choice{"5", "Before first paragraph"},
			choice{"6", "After first paragraph"}, choice{"2", "Top"}, choice{"3", "Bottom"})
		var starts []choice
		for n := int64(2); n <= 10; n++ {
			starts = append(starts, choice{itoa(n), itoa(n) + " or more headings"})
		}
		f.pick("start", "Minimum headings", "Only show the table of contents when the content has at least this many headings.", starts...)
	})
	f.section("Display Conditions", func() {
		f.toggle("include_homepage", "Show on the homepage", "Control whether the table of contents is displayed on the homepage.")
		f.input("text", "restrict_path", "Restrict to path", "Only show on URLs that begin with this path, relative to your site root (e.g. /wiki/). Leave blank to show everywhere.")
	})
	f.section("Headings", func() {
		field := ""
		for n := int64(1); n <= 6; n++ {
			field += checkbox(name("heading_levels")+"[]", itoa(n), "h"+itoa(n), InArray(Number(n), opts.Get("heading_levels")))
		}
		f.row("Heading levels", field, "Which heading levels to include in the table of contents.")
		f.input("text", "exclude", "Exclude headings", `Headings to skip, separated by a pipe ( | ). Use * as a wildcard, e.g. "Chapter *|Notes".`)
		f.toggle("show_heading_text", "Show title", "Display a title above the table of contents.")
		f.input("text", "heading_text", "Title text", "The title text. Use %PAGE_TITLE% or %PAGE_NAME% to insert the current page title.")
		f.pick("heading_alignment", "Title alignment", "", choice{"left", "Left"}, choice{"center", "Center"}, choice{"right", "Right"})
	})
	f.section("List style", func() {
		f.toggle("show_heirarchy", "Show hierarchy", "Nest sub-headings under their parent to mirror your content structure. When off, all headings are shown as a flat list.")
		f.toggle("ordered_list", "Numbered list", "Number each entry (1, 1.1, 2). When off, entries use plain bullets.")
		f.pick("numbering_style", "Numbering style", "Hierarchical shows the full path (1.1.1); decimal restarts the count at each level.",
			choice{"hierarchical", "Hierarchical (1.1.1)"}, choice{"decimal", "Decimal (1, 2, 3)"}, choice{"upper-roman", "Uppercase Roman (I, II, III)"},
			choice{"lower-roman", "Lowercase Roman (i, ii, iii)"}, choice{"upper-alpha", "Uppercase letters (A, B, C)"}, choice{"lower-alpha", "Lowercase letters (a, b, c)"})
		f.toggle("bullet_spacing", "List spacing", "Add spacing around the list markers instead of a compact list.")
	})
	f.section("Box style", func() {
		f.pick("theme", "Theme", `The color scheme for the table of contents box. Choose "Custom" to set your own colors.`,
			choice{"1", "Grey"}, choice{"2", "Light blue"}, choice{"3", "White"}, choice{"4", "Black"}, choice{"99", "Transparent"}, choice{"100", "Custom"})
		for _, c := range [][2]string{{"custom_background_colour", "Background"}, {"custom_border_colour", "Border"},
			{"custom_title_colour", "Title"}, {"custom_links_colour", "Links"}, {"custom_links_hover_colour", "Links hover"},
			{"custom_links_visited_colour", "Links visited"}} {
			f.input("text", c[0], c[1], "")
		}
		f.pick("width", "Width", "How wide the table of contents box is.", choice{"Auto", "Auto"}, choice{"User defined", "Custom"})
		f.row("Custom width", `<input type="number" step="any" name="`+name("width_custom")+`" value="`+EscAttr(opts.Str("width_custom"))+`"> `+
			f.selectField("width_custom_units", []choice{{"px", "px"}, {"%", "%"}, {"em", "em"}}), "")
		f.row("Font size", `<input type="number" step="any" name="`+name("font_size")+`" value="`+EscAttr(opts.Str("font_size"))+`"> `+
			f.selectField("font_size_units", []choice{{"%", "%"}, {"px", "px"}, {"em", "em"}}), "The font size of the table of contents text.")
		f.pick("wrapping", "Text wrapping", "Let content wrap around the table of contents by floating it left or right.",
			choice{"0", "None"}, choice{"1", "Left"}, choice{"2", "Right"})
	})
	f.section("CSS", func() {
		f.toggle("exclude_css", "Disable plugin CSS", "Do not load the plugin stylesheet, for themes that provide their own styling.")
		f.input("text", "css_container_class", "CSS container class", "Add a custom CSS class to the table of contents container for your own styling.")
	})
	f.section("Collapsing", func() {
		f.toggle("visibility", "Collapsible", "Let visitors collapse the table of contents.")
		f.pick("toggle_style", "Collapse control", "Choose how the collapse/expand control looks: a plus/minus icon, a caret, or a text link in brackets.",
			choice{"plus_minus", "Plus / minus icon"}, choice{"caret", "Caret"}, choice{"brackets", "Link in brackets"})
		f.input("text", "visibility_show", "Show label", "")
		f.input("text", "visibility_hide", "Hide label", "")
		f.toggle("visibility_hide_by_default", "Collapsed by default", "Start collapsed so visitors expand it themselves. Only applies when the table of contents is collapsible.")
	})
	f.section("Scrolling", func() {
		f.toggle("smooth_scroll", "Smooth scrolling", "Smoothly animate scrolling when a table of contents link is clicked.")
		f.input("number", "smooth_scroll_offset", "Top offset (px)", "")
	})
	f.section("Anchors", func() {
		f.input("text", "fragment_prefix", "Anchor prefix", "Fallback prefix for anchor IDs when a heading has no Latin characters.")
		f.toggle("lowercase", "Lowercase anchors", "Force anchor IDs to lowercase, e.g. #my-section.")
		f.toggle("hyphenate", "Hyphenate anchors", "Use hyphens instead of underscores between words in anchor IDs.")
	})
	f.section("Integrations", func() {
		f.toggle("rest_toc_output", "REST API output", "Include the table of contents in REST API and block editor content responses.")
	})
	f.section("Page & Category Lists", func() {
		f.toggle("sitemap_show_page_listing", "Show the page listing", "Include a list of all your pages in the [sitemap] and [sitemap_pages] shortcodes.")
		f.toggle("sitemap_show_category_listing", "Show the category listing", "Include a list of all your categories in the [sitemap] and [sitemap_categories] shortcodes.")
		var levels []choice
		for n := int64(1); n <= 6; n++ {
			levels = append(levels, choice{itoa(n), "h" + itoa(n)})
		}
		f.pick("sitemap_heading_type", "List heading tag", "The heading tag used for each list's title.", levels...)
		f.input("text", "sitemap_pages", "Pages label", "")
		f.input("text", "sitemap_categories", "Categories label", "")
	})
	f.b.WriteString(`<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"></p></form></div>` + "\n")
	return f.b.String()
}
