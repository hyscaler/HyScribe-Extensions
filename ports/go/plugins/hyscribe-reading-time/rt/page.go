// SPDX-License-Identifier: AGPL-3.0-or-later

package rt

import "strings"

// DefaultPostTypes is the list of built-in post types shown in settings,
// matching the public types WordPress returns minus "attachment".
var DefaultPostTypes = []PostType{
	{Name: "post", Label: "Posts"},
	{Name: "page", Label: "Pages"},
}

// PostType represents a WordPress post type for the settings page.
type PostType struct {
	Name  string
	Label string
}

// RenderPage renders the full settings page HTML, matching PHP's
// rt-reading-time-admin.php output.
func RenderPage(s *Settings, saved, nonceField string, postTypes []PostType) string {
	var b strings.Builder

	if saved != "" {
		b.WriteString(`<div class="updated"><p><strong>`)
		b.WriteString(EscHTML("Options saved."))
		b.WriteString(`</strong></p></div>`)
	}

	b.WriteString(`<div class="wrap">`)
	b.WriteString(`<h2>Reading Time WP Settings</h2>`)
	b.WriteString(`<form name="rt_reading_time_form" method="POST">`)
	b.WriteString(`<input type="hidden" name="rt_reading_time_hidden" value="Y">`)
	b.WriteString(nonceField)

	b.WriteString(`<h4>Reading Time Settings</h4>`)

	// Label
	b.WriteString(`<p>Reading time label: <input type="text" name="rt_reading_time_label" value="`)
	b.WriteString(EscAttr(s.Label))
	b.WriteString(`" size="20"> This value appears before the reading time. Leave blank for none.</p>`)

	// Postfix
	b.WriteString(`<p>Reading time postfix: <input type="text" name="rt_reading_time_postfix" value="`)
	b.WriteString(EscAttr(s.Postfix))
	b.WriteString(`" size="20"> This value appears after the reading time. Leave blank for none.</p>`)

	// Postfix singular
	b.WriteString(`<p>Reading time postfix singular: <input type="text" name="rt_reading_time_postfix_singular" value="`)
	b.WriteString(EscAttr(s.PostfixSingular))
	b.WriteString(`" size="20"> This value appears after the reading time, when lecture time is 1 minute.</p>`)

	// WPM
	b.WriteString(`<p>Words per minute: <input type="number" name="rt_reading_time_wpm" value="`)
	b.WriteString(EscAttr(formatFloat(s.WPM)))
	b.WriteString(`" size="20"> (defaults to 300, the average reading speed for adults)</p>`)

	// Before content
	b.WriteString(`<p>Insert Reading Time before content: <input type="checkbox" name="rt_reading_time_check"`)
	if s.BeforeContent {
		b.WriteString(` checked`)
	}
	b.WriteString(` size="20"></p>`)

	// Before excerpt
	b.WriteString(`<p>Insert Reading Time before excerpt: <input type="checkbox" name="rt_reading_time_check_excerpt"`)
	if s.BeforeExcerpt {
		b.WriteString(` checked`)
	}
	b.WriteString(` size="20"></p>`)

	// Exclude images
	b.WriteString(`<p>Exclude images from the reading time: <input type="checkbox" name="rt_reading_time_images"`)
	if s.ExcludeImages {
		b.WriteString(` checked`)
	}
	b.WriteString(` size="20"></p>`)

	// Include shortcodes
	b.WriteString(`<p>Include shortcodes in the reading time: <input type="checkbox" name="rt_reading_time_shortcodes"`)
	if s.IncludeShortcodes {
		b.WriteString(` checked`)
	}
	b.WriteString(` size="20"></p>`)

	// Post types
	b.WriteString(`<h3>Select Post Types to Display Reading Time On</h3>`)
	for _, pt := range postTypes {
		b.WriteString(`<p>Display on `)
		b.WriteString(EscHTML(pt.Label))
		b.WriteString(`: <input type="checkbox" name="rt_reading_time_post_types[`)
		b.WriteString(EscAttr(pt.Name))
		b.WriteString(`]"`)
		if s.PostTypes[pt.Name] {
			b.WriteString(` checked`)
		}
		b.WriteString(` size="20"></p>`)
	}

	// Submit
	b.WriteString(`<p class="submit"><input type="submit" name="Submit" value="Update Options" /></p>`)
	b.WriteString(`</form>`)

	// Shortcode documentation
	b.WriteString(`<div class="rt-shortcode-hint">`)
	b.WriteString(`<p>Shortcode: <code>[rt_reading_time label="Reading Time:" postfix="minutes" postfix_singular="minute"]</code></p>`)
	b.WriteString(`<p>Or simply use <code>[rt_reading_time]</code> to return the number with no labels.</p>`)
	b.WriteString(`<p>Want to insert the reading time into your theme? Use <code>do_shortcode('[rt_reading_time]')</code>.</p>`)
	b.WriteString(`<p>The shortcode shows the reading time for the current page/post by default. To show the reading time for another one, use the optional "post_id" attribute. For example - to show the reading time for post ID 123: <code>[rt_reading_time post_id="123"]</code>.</p>`)
	b.WriteString(`</div>`)

	b.WriteString(`</div>`)

	return b.String()
}
