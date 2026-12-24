// SPDX-License-Identifier: AGPL-3.0-or-later

// The settings page under Settings > Post Duplicator, matching the PHP
// plugin's 5-tab layout: General, Defaults, Post Types, Permissions and
// Advanced. Every field reads and writes the same JSON keys in the
// mtphr_post_duplicator_settings option so that a site switching between
// the PHP plugin and this port keeps its settings.

package pc

import "strings"

// PageSlug is the settings page slug, the same as PHP's.
const PageSlug = "mtphr_post_duplicator"

// NonceName is the nonce action for the settings form.
const NonceName = "mtphr_post_duplicator_save"

// Version shown on the page header.
const version = "3.0.20"

// SaveSettings reads the posted form fields and returns the updated settings
// as JSON for update_option, or "" when the form was not submitted.
func SaveSettings(post map[string]string) string {
	if _, ok := post["mtphr_pd_save"]; !ok {
		return ""
	}
	b := &jsonBuilder{}
	b.open()
	// General tab.
	b.field("mode", stringOr(post, "mode", "advanced"))
	b.field("single_after_duplication_action", stringOr(post, "single_after_duplication_action", "notice"))
	b.field("list_single_after_duplication_action", stringOr(post, "list_single_after_duplication_action", "notice"))
	b.field("list_multiple_after_duplication_action", stringOr(post, "list_multiple_after_duplication_action", "notice"))
	// Defaults tab.
	b.field("status", stringOr(post, "status", "draft"))
	b.field("type", stringOr(post, "type", "same"))
	b.field("post_author", stringOr(post, "post_author", "current_user"))
	b.field("timestamp", stringOr(post, "timestamp", "current"))
	b.field("title", stringOr(post, "title", "Copy"))
	b.field("slug", stringOr(post, "slug", "copy"))
	b.fieldBool("time_offset", post["time_offset"] == "1")
	b.fieldInt("time_offset_days", atoi(post["time_offset_days"]))
	b.fieldInt("time_offset_hours", atoi(post["time_offset_hours"]))
	b.fieldInt("time_offset_minutes", atoi(post["time_offset_minutes"]))
	b.fieldInt("time_offset_seconds", atoi(post["time_offset_seconds"]))
	b.field("time_offset_direction", stringOr(post, "time_offset_direction", "newer"))
	// Advanced tab.
	b.field("duplicate_other_draft", stringOr(post, "duplicate_other_draft", "enabled"))
	b.field("duplicate_other_pending", stringOr(post, "duplicate_other_pending", "enabled"))
	b.field("duplicate_other_private", stringOr(post, "duplicate_other_private", "enabled"))
	b.field("duplicate_other_password", stringOr(post, "duplicate_other_password", "enabled"))
	b.field("duplicate_other_future", stringOr(post, "duplicate_other_future", "enabled"))
	b.field("excluded_meta_keys", stringOr(post, "excluded_meta_keys", ""))
	b.field("additional_screens", stringOr(post, "additional_screens", ""))
	b.close()
	return b.String()
}

// RenderPage returns the HTML for the full 5-tab settings page.
func RenderPage(s *Settings, saved string, nonceField string) string {
	var p pageBuilder

	// Wrapper.
	p.w(`<div class="wrap" style="max-width:900px">`)

	// Header.
	p.w(`<div style="display:flex;justify-content:space-between;align-items:flex-start;border:1px solid #ddd;border-radius:4px;padding:20px 24px;margin-bottom:20px;background:#fff">`)
	p.w(`<div>`)
	p.w(`<h1 style="margin:0 0 4px;font-size:24px;font-weight:400">Post Duplicator Settings</h1>`)
	p.w(`<p style="margin:0;color:#666">Configure default duplication settings, manage user permissions, and set advanced options for post duplication.</p>`)
	p.w(`</div>`)
	p.w(`<span style="border:1px solid #ddd;border-radius:4px;padding:4px 12px;font-size:13px;color:#666">v` + version + `</span>`)
	p.w(`</div>`)

	if saved == "saved" {
		p.w(`<div class="notice notice-success is-dismissible"><p><strong>Settings saved.</strong></p></div>`)
	}

	p.w(`<form method="post" action="">`)
	p.w(nonceField)
	p.w(`<input type="hidden" name="mtphr_pd_save" value="1">`)
	p.w(`<input type="hidden" id="mtphr_pd_tab" name="mtphr_pd_tab" value="general">`)

	// Tab navigation.
	p.w(`<div style="border-bottom:2px solid #ddd;margin-bottom:0">`)
	tabs := []struct{ id, label string }{
		{"general", "General"},
		{"defaults", "Defaults"},
		{"posttypes", "Post Types"},
		{"permissions", "Permissions"},
		{"advanced", "Advanced"},
	}
	for _, t := range tabs {
		active := ""
		if t.id == "general" {
			active = `;border-bottom:2px solid #4f46e5;color:#4f46e5;font-weight:600`
		}
		p.w(`<button type="button" class="mtphr-tab" data-tab="` + t.id + `" style="background:none;border:none;padding:10px 16px;cursor:pointer;font-size:14px;color:#666;margin-bottom:-2px` + active + `">` + t.label + `</button>`)
	}
	p.w(`</div>`)

	// Tab panels inside a styled card.
	p.w(`<div style="border:1px solid #ddd;border-top:none;border-radius:0 0 4px 4px;background:#fff;padding:24px">`)

	// === General Tab ===
	p.w(`<div class="mtphr-panel" id="panel-general">`)
	p.renderGeneralTab(s)
	p.w(`</div>`)

	// === Defaults Tab ===
	p.w(`<div class="mtphr-panel" id="panel-defaults" style="display:none">`)
	p.renderDefaultsTab(s)
	p.w(`</div>`)

	// === Post Types Tab ===
	p.w(`<div class="mtphr-panel" id="panel-posttypes" style="display:none">`)
	p.renderPostTypesTab()
	p.w(`</div>`)

	// === Permissions Tab ===
	p.w(`<div class="mtphr-panel" id="panel-permissions" style="display:none">`)
	p.renderPermissionsTab()
	p.w(`</div>`)

	// === Advanced Tab ===
	p.w(`<div class="mtphr-panel" id="panel-advanced" style="display:none">`)
	p.renderAdvancedTab(s)
	p.w(`</div>`)

	p.w(`</div>`) // card

	// Save button.
	p.w(`<p style="margin-top:20px"><button type="submit" class="button button-primary" style="background:#4f46e5;border-color:#4f46e5;padding:8px 20px;font-size:14px">Save Settings</button></p>`)
	p.w(`</form>`)

	// Tab switching JS.
	p.w(`<script>`)
	p.w(`document.querySelectorAll('.mtphr-tab').forEach(function(btn){`)
	p.w(`btn.addEventListener('click',function(){`)
	p.w(`document.querySelectorAll('.mtphr-tab').forEach(function(b){b.style.borderBottom='2px solid transparent';b.style.color='#666';b.style.fontWeight='normal'});`)
	p.w(`this.style.borderBottom='2px solid #4f46e5';this.style.color='#4f46e5';this.style.fontWeight='600';`)
	p.w(`document.querySelectorAll('.mtphr-panel').forEach(function(p){p.style.display='none'});`)
	p.w(`document.getElementById('panel-'+this.getAttribute('data-tab')).style.display='block';`)
	p.w(`document.getElementById('mtphr_pd_tab').value=this.getAttribute('data-tab');`)
	p.w(`})})`)
	p.w(`</script>`)

	p.w(`</div>`) // wrap
	return p.String()
}

func (p *pageBuilder) renderGeneralTab(s *Settings) {
	// Mode section.
	p.section("MODE")
	p.cardRadio("mode", "basic", s.Mode == "basic", "Basic", "Quickly duplicate posts based on duplication default settings.")
	p.cardRadio("mode", "advanced", s.Mode == "advanced", "Advanced", "Open a modal to adjust duplicated settings for each post before the post is duplicated.")

	// After Duplication - Edit Post Screen.
	p.section("AFTER DUPLICATION - EDIT POST SCREEN")
	p.radio("single_after_duplication_action", "new_tab", s.SingleAfterDuplicationAction == "new_tab", "Open Duplicated Post in New Tab")
	p.radio("single_after_duplication_action", "same_tab", s.SingleAfterDuplicationAction == "same_tab", "Open Duplicated Post in Same Tab")
	p.radio("single_after_duplication_action", "notice", s.SingleAfterDuplicationAction == "notice", "Display Notice")

	// After Duplication - Post List Screen (Single Post).
	p.section("AFTER DUPLICATION - POST LIST SCREEN (SINGLE POST)")
	p.radio("list_single_after_duplication_action", "new_tab", s.ListSingleAfterDuplicationAction == "new_tab", "Open Duplicated Post in New Tab")
	p.radio("list_single_after_duplication_action", "same_tab", s.ListSingleAfterDuplicationAction == "same_tab", "Open Duplicated Post in Same Tab")
	p.radio("list_single_after_duplication_action", "notice", s.ListSingleAfterDuplicationAction == "notice", "Display Notice")
	p.radio("list_single_after_duplication_action", "refresh", s.ListSingleAfterDuplicationAction == "refresh", "Refresh Page")

	// After Duplication - Post List Screen (Multiple Posts).
	p.section("AFTER DUPLICATION - POST LIST SCREEN (MULTIPLE POSTS)")
	p.radio("list_multiple_after_duplication_action", "notice", s.ListMultipleAfterDuplicationAction == "notice", "Display Notice")
	p.radio("list_multiple_after_duplication_action", "refresh", s.ListMultipleAfterDuplicationAction == "refresh", "Refresh Page")
}

func (p *pageBuilder) renderDefaultsTab(s *Settings) {
	p.w(`<h2 style="font-size:18px;font-weight:600;margin:0 0 20px">Defaults</h2>`)

	// Post Status.
	p.section("POST STATUS")
	p.selectField("status", s.Status, []option{
		{"draft", "Draft"},
		{"publish", "Publish"},
		{"pending", "Pending"},
		{"private", "Private"},
		{"same", "Same as original"},
	})

	// Post Type.
	p.section("POST TYPE")
	p.selectField("type", s.Type, []option{
		{"same", "Same as original"},
	})

	// Post Author.
	p.section("POST AUTHOR")
	p.inlineRadio("post_author", "current_user", s.PostAuthor == "current_user", "Current User")
	p.inlineRadio("post_author", "original_user", s.PostAuthor == "original_user", "Original Post Author")

	// Post Date.
	p.section("POST DATE")
	p.inlineRadio("timestamp", "duplicate", s.Timestamp == "duplicate", "Duplicate Timestamp")
	p.inlineRadio("timestamp", "current", s.Timestamp == "current", "Current Time")

	// Duplicate Title.
	p.section("DUPLICATE TITLE")
	p.w(`<input type="text" name="title" value="` + EscAttr(s.TitleSuffix) + `" style="width:100%;padding:8px 12px;border:1px solid #ddd;border-radius:4px;font-size:14px">`)
	p.w(`<p style="color:#888;font-size:13px;margin:6px 0 0">String that should be appended to the duplicate post's title</p>`)

	// Duplicate Slug.
	p.section("DUPLICATE SLUG")
	p.w(`<input type="text" name="slug" value="` + EscAttr(s.SlugSuffix) + `" style="width:100%;padding:8px 12px;border:1px solid #ddd;border-radius:4px;font-size:14px">`)
	p.w(`<p style="color:#888;font-size:13px;margin:6px 0 0">String that should be appended to the duplicate post's slug</p>`)

	// Offset Date.
	p.section("")
	checked := ""
	if s.TimeOffset {
		checked = ` checked`
	}
	p.w(`<label><input type="checkbox" name="time_offset" value="1"` + checked + `> Offset Date</label>`)
}

func (p *pageBuilder) renderPostTypesTab() {
	p.w(`<h2 style="font-size:18px;font-weight:600;margin:0 0 8px">Post Types Configuration</h2>`)
	p.w(`<p style="color:#666;margin:0 0 20px">Configure which post types can be duplicated and which appear in the "Post Type" dropdown menu.</p>`)
	p.w(`<p style="color:#888;font-style:italic">Post type configuration requires dynamic data from the host that is not yet available in this SDK version. The stored post_types_config from the PHP plugin is preserved and used by the duplication logic.</p>`)
}

func (p *pageBuilder) renderPermissionsTab() {
	p.w(`<h2 style="font-size:18px;font-weight:600;margin:0 0 20px">Permissions</h2>`)
	p.w(`<p style="color:#888;font-style:italic">Per-role permission management requires listing roles from the host, which is not yet available in this SDK version. Capabilities set by the PHP plugin (duplicate_posts, duplicate_others_posts) are preserved and enforced.</p>`)
}

func (p *pageBuilder) renderAdvancedTab(s *Settings) {
	// Excluded Meta Keys.
	p.w(`<h2 style="font-size:18px;font-weight:600;margin:0 0 8px">Excluded Meta Keys</h2>`)
	p.w(`<p style="color:#666;margin:0 0 16px">Enter meta keys (one per line) that should never be duplicated and will not appear in the duplication modal.</p>`)
	p.section("META KEYS")
	p.w(`<textarea name="excluded_meta_keys" rows="5" style="width:100%;padding:8px 12px;border:1px solid #ddd;border-radius:4px;font-size:14px;font-family:monospace">`)
	p.w(EscHTML(s.ExcludedMetaKeys))
	p.w(`</textarea>`)
	p.w(`<p style="color:#888;font-size:13px;margin:6px 0 0">One meta key per line. These are added to the built-in exclusion list.</p>`)

	// Additional Admin Screens.
	p.w(`<h2 style="font-size:18px;font-weight:600;margin:16px 0 8px">Additional Admin Screens</h2>`)
	p.w(`<p style="color:#666;margin:0 0 16px">Enter admin page slugs (one per line) where Post Duplicator scripts should load. Use this for plugins that display post lists on non-standard admin screens so the full duplication modal is available.</p>`)
	p.section("PAGE SLUGS")
	p.w(`<textarea name="additional_screens" rows="5" style="width:100%;padding:8px 12px;border:1px solid #ddd;border-radius:4px;font-size:14px;font-family:monospace">`)
	p.w(EscHTML(s.AdditionalScreens))
	p.w(`</textarea>`)
	p.w(`<p style="color:#888;font-size:13px;margin:6px 0 0">One slug prefix per line. Scripts load when the current page slug starts with any entry here.</p>`)

	// Advanced Duplication Settings.
	p.w(`<h2 style="font-size:18px;font-weight:600;margin:16px 0 8px">Advanced Duplication Settings</h2>`)
	p.w(`<p style="color:#666;margin:0 0 16px">Advanced settings related to duplication of other user posts.</p>`)

	advFields := []struct {
		key, label, desc, value string
	}{
		{"duplicate_other_draft", "DRAFT POSTS", "Should users be able to duplicate other's draft posts?", s.DuplicateOtherDraft},
		{"duplicate_other_pending", "PENDING POSTS", "Should users be able to duplicate other's pending posts?", s.DuplicateOtherPending},
		{"duplicate_other_private", "PRIVATE POSTS", "Should users be able to duplicate other's private posts?", s.DuplicateOtherPrivate},
		{"duplicate_other_password", "PASSWORD PROTECTED POSTS", "Should users be able to duplicate other's password protected posts?", s.DuplicateOtherPassword},
		{"duplicate_other_future", "FUTURE POSTS", "Should users be able to duplicate other's future posts?", s.DuplicateOtherFuture},
	}
	for _, f := range advFields {
		p.section(f.label)
		p.inlineRadio(f.key, "disabled", f.value == "disabled", "Disabled")
		p.inlineRadio(f.key, "enabled", f.value == "enabled", "Enabled")
		p.w(`<p style="color:#888;font-size:13px;margin:6px 0 0">` + f.desc + `</p>`)
	}
}

// --- Settings field also needs AdditionalScreens ---

type option struct {
	Value, Label string
}

type pageBuilder struct {
	buf []byte
}

func (p *pageBuilder) w(s string)     { p.buf = append(p.buf, s...) }
func (p *pageBuilder) String() string { return string(p.buf) }

func (p *pageBuilder) section(label string) {
	p.w(`<div style="border-top:1px solid #eee;padding:16px 0">`)
	if label != "" {
		p.w(`<div style="font-size:11px;font-weight:700;letter-spacing:0.5px;color:#333;margin-bottom:10px">` + label + `</div>`)
	}
}

func (p *pageBuilder) cardRadio(name, value string, checked bool, title, desc string) {
	ch := ""
	border := "1px solid #ddd"
	bg := "#fff"
	if checked {
		ch = ` checked`
		border = "2px solid #4f46e5"
		bg = "#f8f8ff"
	}
	p.w(`<label style="display:block;border:` + border + `;border-radius:6px;padding:16px 20px;margin-bottom:8px;cursor:pointer;background:` + bg + `">`)
	p.w(`<input type="radio" name="` + name + `" value="` + value + `"` + ch + ` style="margin-right:10px">`)
	p.w(`<strong>` + title + `</strong>`)
	p.w(`<div style="margin-left:28px;color:#666;font-size:13px;margin-top:4px">` + desc + `</div>`)
	p.w(`</label>`)
}

func (p *pageBuilder) radio(name, value string, checked bool, label string) {
	ch := ""
	if checked {
		ch = ` checked`
	}
	id := name + "_" + value
	p.w(`<div style="margin-bottom:6px"><label for="` + id + `"><input type="radio" id="` + id + `" name="` + name + `" value="` + value + `"` + ch + ` style="margin-right:8px">` + label + `</label></div>`)
}

func (p *pageBuilder) inlineRadio(name, value string, checked bool, label string) {
	ch := ""
	if checked {
		ch = ` checked`
	}
	id := name + "_" + value
	p.w(`<label for="` + id + `" style="margin-right:16px"><input type="radio" id="` + id + `" name="` + name + `" value="` + value + `"` + ch + ` style="margin-right:6px">` + label + `</label>`)
}

func (p *pageBuilder) selectField(name, current string, opts []option) {
	p.w(`<select name="` + name + `" style="width:100%;padding:8px 12px;border:1px solid #ddd;border-radius:4px;font-size:14px">`)
	for _, o := range opts {
		sel := ""
		if o.Value == current {
			sel = ` selected`
		}
		p.w(`<option value="` + EscAttr(o.Value) + `"` + sel + `>` + EscHTML(o.Label) + `</option>`)
	}
	p.w(`</select>`)
}

func stringOr(m map[string]string, key, fallback string) string {
	if v, ok := m[key]; ok {
		return v
	}
	return fallback
}

// jsonBuilder builds a JSON object string without encoding/json.
type jsonBuilder struct {
	buf   []byte
	count int
}

func (j *jsonBuilder) open()          { j.buf = append(j.buf, '{') }
func (j *jsonBuilder) close()         { j.buf = append(j.buf, '}') }
func (j *jsonBuilder) String() string { return string(j.buf) }

func (j *jsonBuilder) sep() {
	if j.count > 0 {
		j.buf = append(j.buf, ',')
	}
	j.count++
}

func (j *jsonBuilder) field(key, value string) {
	j.sep()
	j.buf = append(j.buf, JSONString(key)...)
	j.buf = append(j.buf, ':')
	j.buf = append(j.buf, JSONString(value)...)
}

func (j *jsonBuilder) fieldBool(key string, value bool) {
	j.sep()
	j.buf = append(j.buf, JSONString(key)...)
	j.buf = append(j.buf, ':')
	if value {
		j.buf = append(j.buf, "true"...)
	} else {
		j.buf = append(j.buf, "false"...)
	}
}

func (j *jsonBuilder) fieldInt(key string, value int) {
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
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		digits[i] = '-'
	}
	return string(digits[i:])
}

// parseAdditionalScreens is unused but kept for settings read.
func parseAdditionalScreens(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		k := strings.TrimSpace(line)
		if k != "" {
			out = append(out, k)
		}
	}
	return out
}
