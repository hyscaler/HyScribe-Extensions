// SPDX-License-Identifier: AGPL-3.0-or-later

// The settings page under Settings > Post Duplicator, matching the PHP
// plugin's 5-tab layout: General, Defaults, Post Types, Permissions and
// Advanced. Every field reads and writes the same JSON keys in the
// mtphr_post_duplicator_settings option so that a site switching between
// the PHP plugin and this port keeps its settings.

package pc

// PageSlug is the settings page slug, the same as PHP's.
const PageSlug = "mtphr_post_duplicator"

// NonceName is the nonce action for the settings form.
const NonceName = "mtphr_post_duplicator_save"

const ver = "3.0.20"
const pageURL = "options-general.php?page=" + PageSlug

// Standard WordPress roles, in display order.
var standardRoles = []string{
	"administrator", "editor", "author", "contributor", "subscriber",
}

// Standard post types excluded from duplication config (same as PHP).
var excludedPostTypes = map[string]bool{
	"attachment": true, "revision": true, "nav_menu_item": true, "wooframework": true,
}

// Default post types every WordPress install has.
var defaultPostTypes = []string{
	"post", "page", "wp_block", "wp_template", "wp_template_part",
	"wp_navigation", "wp_global_styles", "wp_font_face", "wp_font_family",
	"custom_css", "customize_changeset", "oembed_cache", "user_request",
}

// SaveSettings merges the posted form fields into the stored option JSON and
// returns the updated JSON for update_option, or "" when the form was not
// submitted. Keys in storedJSON that the form does not set (such as
// post_types_config) are preserved.
func SaveSettings(post map[string]string, storedJSON string) string {
	if _, ok := post["mtphr_pd_save"]; !ok {
		return ""
	}
	tab := post["mtphr_pd_tab"]
	// Only save the fields belonging to the submitted tab so that saving
	// one tab does not reset another tab's values.
	overlay := map[string]string{}
	switch tab {
	case "general", "":
		overlay["mode"] = stringOr(post, "mode", "advanced")
		overlay["single_after_duplication_action"] = stringOr(post, "single_after_duplication_action", "notice")
		overlay["list_single_after_duplication_action"] = stringOr(post, "list_single_after_duplication_action", "notice")
		overlay["list_multiple_after_duplication_action"] = stringOr(post, "list_multiple_after_duplication_action", "notice")
	case "defaults":
		overlay["status"] = stringOr(post, "status", "draft")
		overlay["type"] = stringOr(post, "type", "same")
		overlay["post_author"] = stringOr(post, "post_author", "current_user")
		overlay["timestamp"] = stringOr(post, "timestamp", "current")
		overlay["title"] = stringOr(post, "title", "Copy")
		overlay["slug"] = stringOr(post, "slug", "copy")
		overlay["time_offset_days"] = intToStr(atoi(post["time_offset_days"]))
		overlay["time_offset_hours"] = intToStr(atoi(post["time_offset_hours"]))
		overlay["time_offset_minutes"] = intToStr(atoi(post["time_offset_minutes"]))
		overlay["time_offset_seconds"] = intToStr(atoi(post["time_offset_seconds"]))
		overlay["time_offset_direction"] = stringOr(post, "time_offset_direction", "newer")
		if post["time_offset"] == "1" {
			overlay["time_offset"] = "true"
		} else {
			overlay["time_offset"] = "false"
		}
	case "advanced":
		overlay["duplicate_other_draft"] = stringOr(post, "duplicate_other_draft", "enabled")
		overlay["duplicate_other_pending"] = stringOr(post, "duplicate_other_pending", "enabled")
		overlay["duplicate_other_private"] = stringOr(post, "duplicate_other_private", "enabled")
		overlay["duplicate_other_password"] = stringOr(post, "duplicate_other_password", "enabled")
		overlay["duplicate_other_future"] = stringOr(post, "duplicate_other_future", "enabled")
		overlay["excluded_meta_keys"] = stringOr(post, "excluded_meta_keys", "")
		overlay["additional_screens"] = stringOr(post, "additional_screens", "")
	case "posttypes", "permissions":
		// These tabs are not saved yet (they need SDK support for
		// per-post-type configuration and role capabilities).
		return ""
	}
	return mergeJSONObject(storedJSON, overlay)
}

// RenderPage returns the HTML for the full 5-tab settings page. The active
// tab is selected via query param (?tab=general).
func RenderPage(s *Settings, saved string, nonceField string, activeTab string) string {
	if activeTab == "" {
		activeTab = "general"
	}
	var p pb

	p.s(`<div class="wrap">`)

	// Header matching PHP plugin.
	p.s(`<div style="display:flex;justify-content:space-between;align-items:flex-start;border:1px solid #ddd;border-radius:4px;padding:20px 24px;margin-bottom:20px;background:#fff">`)
	p.s(`<div><h1 style="margin:0 0 4px;font-size:24px;font-weight:400">Post Duplicator Settings</h1>`)
	p.s(`<p style="margin:0;color:#666">Configure default duplication settings, manage user permissions, and set advanced options for post duplication.</p></div>`)
	p.s(`<span style="border:1px solid #ddd;border-radius:4px;padding:4px 12px;font-size:13px;color:#666">v` + ver + `</span></div>`)

	if saved == "saved" {
		p.s(`<div class="notice notice-success is-dismissible"><p><strong>Settings saved.</strong></p></div>`)
	}

	// Tab navigation with links (no JS needed).
	p.s(`<nav class="nav-tab-wrapper">`)
	// Post Types and Permissions tabs are left out until the SDK supports
	// per-post-type configuration and role capability management.
	for _, t := range []struct{ id, label string }{
		{"general", "General"},
		{"defaults", "Defaults"},
		{"advanced", "Advanced"},
	} {
		cls := "nav-tab"
		if t.id == activeTab {
			cls += " nav-tab-active"
		}
		p.s(`<a href="` + pageURL + `&tab=` + t.id + `" class="` + cls + `">` + t.label + `</a>`)
	}
	p.s(`</nav>`)

	// Form wraps the active tab's content.
	p.s(`<div style="border:1px solid #ccd0d4;border-top:none;background:#fff;padding:20px 24px">`)
	p.s(`<form method="post" action="">`)
	p.s(nonceField)
	p.s(`<input type="hidden" name="mtphr_pd_save" value="1">`)
	p.s(`<input type="hidden" name="mtphr_pd_tab" value="` + EscAttr(activeTab) + `">`)

	switch activeTab {
	case "general":
		p.generalTab(s)
	case "defaults":
		p.defaultsTab(s)
	case "posttypes":
		p.postTypesTab(s)
	case "permissions":
		p.permissionsTab()
	case "advanced":
		p.advancedTab(s)
	default:
		p.generalTab(s)
	}

	// Save button.
	p.s(`<p class="submit"><input type="submit" name="submit" class="button button-primary" value="Save Settings" style="background:#4f46e5;border-color:#4f46e5"></p>`)
	p.s(`</form></div></div>`)

	return p.out()
}

// === General Tab ===

func (p *pb) generalTab(s *Settings) {
	// Mode.
	p.heading("MODE")
	p.cardRadio("mode", "basic", s.Mode == "basic",
		"Basic", "Quickly duplicate posts based on duplication default settings.")
	p.cardRadio("mode", "advanced", s.Mode == "advanced",
		"Advanced", "Open a modal to adjust duplicated settings for each post before the post is duplicated.")

	// After duplication - Edit Post Screen.
	p.heading("AFTER DUPLICATION - EDIT POST SCREEN")
	p.radio("single_after_duplication_action", "new_tab", s.SingleAfterDuplicationAction == "new_tab", "Open Duplicated Post in New Tab")
	p.radio("single_after_duplication_action", "same_tab", s.SingleAfterDuplicationAction == "same_tab", "Open Duplicated Post in Same Tab")
	p.radio("single_after_duplication_action", "notice", s.SingleAfterDuplicationAction == "notice", "Display Notice")

	// After duplication - Post List Screen (Single Post).
	p.heading("AFTER DUPLICATION - POST LIST SCREEN (SINGLE POST)")
	p.radio("list_single_after_duplication_action", "new_tab", s.ListSingleAfterDuplicationAction == "new_tab", "Open Duplicated Post in New Tab")
	p.radio("list_single_after_duplication_action", "same_tab", s.ListSingleAfterDuplicationAction == "same_tab", "Open Duplicated Post in Same Tab")
	p.radio("list_single_after_duplication_action", "notice", s.ListSingleAfterDuplicationAction == "notice", "Display Notice")
	p.radio("list_single_after_duplication_action", "refresh", s.ListSingleAfterDuplicationAction == "refresh", "Refresh Page")

	// After duplication - Post List Screen (Multiple Posts).
	p.heading("AFTER DUPLICATION - POST LIST SCREEN (MULTIPLE POSTS)")
	p.radio("list_multiple_after_duplication_action", "notice", s.ListMultipleAfterDuplicationAction == "notice", "Display Notice")
	p.radio("list_multiple_after_duplication_action", "refresh", s.ListMultipleAfterDuplicationAction == "refresh", "Refresh Page")
}

// === Defaults Tab ===

func (p *pb) defaultsTab(s *Settings) {
	p.s(`<h2>Defaults</h2>`)

	p.heading("POST STATUS")
	p.sel("status", s.Status, [][2]string{
		{"draft", "Draft"}, {"publish", "Publish"}, {"pending", "Pending"},
		{"private", "Private"}, {"same", "Same as original"},
	})

	p.heading("POST TYPE")
	p.sel("type", s.Type, [][2]string{{"same", "Same as original"}})

	p.heading("POST AUTHOR")
	p.iradio("post_author", "current_user", s.PostAuthor == "current_user", "Current User")
	p.iradio("post_author", "original_user", s.PostAuthor == "original_user", "Original Post Author")

	p.heading("POST DATE")
	p.iradio("timestamp", "duplicate", s.Timestamp == "duplicate", "Duplicate Timestamp")
	p.iradio("timestamp", "current", s.Timestamp == "current", "Current Time")

	p.heading("DUPLICATE TITLE")
	p.s(`<input type="text" name="title" value="` + EscAttr(s.TitleSuffix) + `" class="regular-text">`)
	p.s(`<p class="description">String that should be appended to the duplicate post's title</p>`)

	p.heading("DUPLICATE SLUG")
	p.s(`<input type="text" name="slug" value="` + EscAttr(s.SlugSuffix) + `" class="regular-text">`)
	p.s(`<p class="description">String that should be appended to the duplicate post's slug</p>`)

	p.heading("")
	ck := ""
	if s.TimeOffset {
		ck = ` checked`
	}
	p.s(`<label><input type="checkbox" name="time_offset" value="1"` + ck + `> Offset Date</label>`)
}

// === Post Types Tab ===

func (p *pb) postTypesTab(s *Settings) {
	p.s(`<h2>Post Types Configuration</h2>`)
	p.s(`<p class="description">Configure which post types can be duplicated and which appear in the "Post Type" dropdown menu.</p>`)

	p.s(`<table class="widefat striped" style="margin-top:16px"><thead><tr>`)
	p.s(`<th></th>`)
	p.s(`<th><strong>Allow Duplication</strong><br><small>Allow this post type to be duplicated.</small></th>`)
	p.s(`<th><strong>Allow Switch</strong><br><small>Allow duplicated posts to be switched to this post type.</small></th>`)
	p.s(`</tr></thead><tbody>`)

	for _, pt := range defaultPostTypes {
		if excludedPostTypes[pt] {
			continue
		}
		dupChecked := ` checked`
		swChecked := ""
		if pt == "post" || pt == "page" {
			swChecked = ` checked`
		}
		p.s(`<tr>`)
		p.s(`<td>` + EscHTML(pt) + `</td>`)
		p.s(`<td><input type="checkbox" name="pt_dup_` + pt + `" value="1"` + dupChecked + `></td>`)
		p.s(`<td><input type="checkbox" name="pt_sw_` + pt + `" value="1"` + swChecked + `></td>`)
		p.s(`</tr>`)
	}

	p.s(`</tbody></table>`)
}

// === Permissions Tab ===

func (p *pb) permissionsTab() {
	p.s(`<h2>Permissions</h2>`)

	for _, role := range standardRoles {
		title := EscHTML(upper(role)) + " PERMISSIONS"
		p.heading(title)
		dupID := "perm_dup_" + role
		othID := "perm_oth_" + role
		dupChecked := ""
		othChecked := ""
		switch role {
		case "administrator":
			dupChecked = ` checked`
			othChecked = ` checked`
		case "editor", "author", "contributor":
			dupChecked = ` checked`
		}
		p.s(`<label style="display:block;margin-bottom:4px"><input type="checkbox" id="` + dupID + `" name="` + dupID + `" value="1"` + dupChecked + `> duplicate_posts</label>`)
		p.s(`<label style="display:block"><input type="checkbox" id="` + othID + `" name="` + othID + `" value="1"` + othChecked + `> duplicate_others_posts</label>`)
	}
}

// === Advanced Tab ===

func (p *pb) advancedTab(s *Settings) {
	// Excluded Meta Keys.
	p.s(`<h2>Excluded Meta Keys</h2>`)
	p.s(`<p class="description">Enter meta keys (one per line) that should never be duplicated and will not appear in the duplication modal.</p>`)
	p.heading("META KEYS")
	p.s(`<textarea name="excluded_meta_keys" rows="5" class="large-text code">`)
	p.s(EscHTML(s.ExcludedMetaKeys))
	p.s(`</textarea>`)
	p.s(`<p class="description">One meta key per line. These are added to the built-in exclusion list.</p>`)

	// Additional Admin Screens.
	p.s(`<h2 style="margin-top:24px">Additional Admin Screens</h2>`)
	p.s(`<p class="description">Enter admin page slugs (one per line) where Post Duplicator scripts should load. Use this for plugins that display post lists on non-standard admin screens so the full duplication modal is available.</p>`)
	p.heading("PAGE SLUGS")
	p.s(`<textarea name="additional_screens" rows="5" class="large-text code">`)
	p.s(EscHTML(s.AdditionalScreens))
	p.s(`</textarea>`)
	p.s(`<p class="description">One slug prefix per line. Scripts load when the current page slug starts with any entry here.</p>`)

	// Advanced Duplication Settings.
	p.s(`<h2 style="margin-top:24px">Advanced Duplication Settings</h2>`)
	p.s(`<p class="description">Advanced settings related to duplication of other user posts.</p>`)

	for _, f := range []struct{ key, label, desc, val string }{
		{"duplicate_other_draft", "DRAFT POSTS", "Should users be able to duplicate other's draft posts?", s.DuplicateOtherDraft},
		{"duplicate_other_pending", "PENDING POSTS", "Should users be able to duplicate other's pending posts?", s.DuplicateOtherPending},
		{"duplicate_other_private", "PRIVATE POSTS", "Should users be able to duplicate other's private posts?", s.DuplicateOtherPrivate},
		{"duplicate_other_password", "PASSWORD PROTECTED POSTS", "Should users be able to duplicate other's password protected posts?", s.DuplicateOtherPassword},
		{"duplicate_other_future", "FUTURE POSTS", "Should users be able to duplicate other's future posts?", s.DuplicateOtherFuture},
	} {
		p.heading(f.label)
		p.iradio(f.key, "disabled", f.val == "disabled", "Disabled")
		p.iradio(f.key, "enabled", f.val == "enabled", "Enabled")
		p.s(`<p class="description">` + f.desc + `</p>`)
	}
}

// === HTML helpers ===

type pb struct{ buf []byte }

func (p *pb) s(text string) { p.buf = append(p.buf, text...) }
func (p *pb) out() string   { return string(p.buf) }

func (p *pb) heading(label string) {
	p.s(`<div style="border-top:1px solid #eee;padding:16px 0 8px">`)
	if label != "" {
		p.s(`<div style="font-size:11px;font-weight:700;letter-spacing:0.5px;color:#333;margin-bottom:8px;text-transform:uppercase">` + label + `</div>`)
	}
	p.s(`</div>`)
}

func (p *pb) cardRadio(name, value string, checked bool, title, desc string) {
	ch := ""
	border := "1px solid #ddd"
	bg := "#fff"
	if checked {
		ch = ` checked`
		border = "2px solid #4f46e5"
		bg = "#f8f8ff"
	}
	p.s(`<label style="display:block;border:` + border + `;border-radius:6px;padding:14px 18px;margin-bottom:8px;cursor:pointer;background:` + bg + `">`)
	p.s(`<input type="radio" name="` + name + `" value="` + value + `"` + ch + ` style="margin-right:8px">`)
	p.s(`<strong>` + title + `</strong>`)
	p.s(`<div style="margin-left:24px;color:#666;font-size:13px;margin-top:4px">` + desc + `</div>`)
	p.s(`</label>`)
}

func (p *pb) radio(name, value string, checked bool, label string) {
	ch := ""
	if checked {
		ch = ` checked`
	}
	p.s(`<div style="margin-bottom:4px"><label><input type="radio" name="` + name + `" value="` + value + `"` + ch + ` style="margin-right:6px">` + label + `</label></div>`)
}

func (p *pb) iradio(name, value string, checked bool, label string) {
	ch := ""
	if checked {
		ch = ` checked`
	}
	p.s(`<label style="margin-right:14px"><input type="radio" name="` + name + `" value="` + value + `"` + ch + ` style="margin-right:4px">` + label + `</label>`)
}

func (p *pb) sel(name, current string, opts [][2]string) {
	p.s(`<select name="` + name + `" style="width:100%;max-width:400px">`)
	for _, o := range opts {
		sel := ""
		if o[0] == current {
			sel = ` selected`
		}
		p.s(`<option value="` + EscAttr(o[0]) + `"` + sel + `>` + EscHTML(o[1]) + `</option>`)
	}
	p.s(`</select>`)
}

func stringOr(m map[string]string, key, fallback string) string {
	if v, ok := m[key]; ok {
		return v
	}
	return fallback
}

func upper(s string) string {
	if len(s) == 0 {
		return s
	}
	out := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 32
		}
		out[i] = c
	}
	return string(out)
}

// === JSON builder ===

type jb struct {
	buf []byte
	n   int
}

func (j *jb) open()       { j.buf = append(j.buf, '{') }
func (j *jb) close()      { j.buf = append(j.buf, '}') }
func (j *jb) out() string { return string(j.buf) }

func (j *jb) sep() {
	if j.n > 0 {
		j.buf = append(j.buf, ',')
	}
	j.n++
}

func (j *jb) str(key, value string) {
	j.sep()
	j.buf = append(j.buf, JSONString(key)...)
	j.buf = append(j.buf, ':')
	j.buf = append(j.buf, JSONString(value)...)
}

func (j *jb) boolean(key string, value bool) {
	j.sep()
	j.buf = append(j.buf, JSONString(key)...)
	j.buf = append(j.buf, ':')
	if value {
		j.buf = append(j.buf, "true"...)
	} else {
		j.buf = append(j.buf, "false"...)
	}
}

func (j *jb) num(key string, value int) {
	j.sep()
	j.buf = append(j.buf, JSONString(key)...)
	j.buf = append(j.buf, ':')
	j.buf = append(j.buf, intToStr(value)...)
}

func intToStr(n int) string {
	if n == 0 {
		return "0"
	}
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	var d [20]byte
	i := len(d)
	for n > 0 {
		i--
		d[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		d[i] = '-'
	}
	return string(d[i:])
}
