// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Post Cloner: Post Duplicator 3.0.20's post duplication, its
// row actions, the quick-duplicate handler and settings page. The plugin's
// own logic is in package pc; this file wires it to the host.
//
// SDK 0.9 wires: activation (defaults + capabilities), the settings page
// under Settings > Post Duplicator, the Settings link on the Plugins
// screen, the Duplicate link in post/page row actions, and the
// admin_post handler for one-click duplication with redirect.
package main

import (
	"hyscribe-post-cloner/hs"
	"hyscribe-post-cloner/pc"
)

const (
	pluginFile = "post-duplicator/m4c-postduplicator.php"
	pageHook   = "settings_page_" + pc.PageSlug
)

// Callback numbers, the same in every instance.
const (
	cbSettingsLink uint32 = iota
	cbPage
	cbLoad
	cbPostRowActions
	cbPageRowActions
	cbQuickDuplicate
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:     register,
		Activate: activate,
		Callbacks: []hs.Callback{
			cbSettingsLink:   settingsLink,
			cbPage:           page,
			cbLoad:           load,
			cbPostRowActions: rowActions,
			cbPageRowActions: rowActions,
			cbQuickDuplicate: quickDuplicate,
		},
	})
}

func register() error {
	steps := []func() error{
		// Settings link on the Plugins screen.
		func() error {
			return hs.AddFilter("plugin_action_links_"+pluginFile, cbSettingsLink, 10, 1)
		},
		// Settings page under Settings.
		func() error {
			return hs.AddOptionsPage(
				"Post Duplicator Settings", "Post Duplicator",
				"manage_options", pc.PageSlug, cbPage,
			)
		},
		// Form save runs before the page renders.
		func() error {
			return hs.AddAction("load-"+pageHook, cbLoad, 10, 0)
		},
		// Duplicate link in post row actions.
		func() error {
			return hs.AddFilter("post_row_actions", cbPostRowActions, 10, 2)
		},
		// Duplicate link in page row actions.
		func() error {
			return hs.AddFilter("page_row_actions", cbPageRowActions, 10, 2)
		},
		// One-click duplication handler.
		func() error {
			return hs.AddAction("admin_post_mtphr_quick_duplicate", cbQuickDuplicate, 10, 0)
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// fromHost converts a host value to a string.
func fromHost(v hs.Value) string {
	switch v.F0 {
	case hs.KindText:
		return v.F3
	case hs.KindJSON:
		return v.F3
	case hs.KindInt:
		return intStr64(v.F1)
	case hs.KindBool:
		if v.F1 != 0 {
			return "1"
		}
		return ""
	case hs.KindFloat:
		return intStr64(int64(v.F2))
	}
	return ""
}

func intStr64(n int64) string {
	if n == 0 {
		return "0"
	}
	s := ""
	neg := false
	if n < 0 {
		neg = true
		n = -n
	}
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

// settingsLink appends the Settings link to the plugin's action links.
// The host sends a JSON object keyed by action name (e.g. {"deactivate":"..."}).
func settingsLink(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = trimJSON(fromHost(args[0]))
	}
	link := jsonEsc(pc.SettingsLink())
	if raw == "" || raw == "{}" {
		return hs.JSON(`{"settings":"` + link + `"}`), nil
	}
	// Prepend: the original uses array_unshift, so Settings comes first.
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(`{"settings":"` + link + `",` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`["` + link + `",` + raw[1:]), nil
	}
	return hs.JSON(`{"settings":"` + link + `"}`), nil
}

func trimJSON(s string) string {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
		i++
	}
	j := len(s)
	for j > i && (s[j-1] == ' ' || s[j-1] == '\t' || s[j-1] == '\n' || s[j-1] == '\r') {
		j--
	}
	return s[i:j]
}

func jsonEsc(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '"':
			out = append(out, '\\', '"')
		case '\\':
			out = append(out, '\\', '\\')
		case '\n':
			out = append(out, '\\', 'n')
		default:
			out = append(out, s[i])
		}
	}
	return string(out)
}

// saved is what the load action stored for the page callback.
var saved string

// load handles the form submission before the settings page renders.
func load([]hs.Value) (hs.Value, error) {
	if !hs.Can("manage_options") {
		return hs.Null(), nil
	}
	raw := hs.PostJSON()
	if raw == "" || raw == "{}" {
		return hs.Null(), nil
	}
	post := pc.ParsePostData(raw)
	if _, ok := post["mtphr_pd_save"]; !ok {
		return hs.Null(), nil
	}
	// Verify nonce: abort the save when the check fails.
	if ok, _ := hs.Get("check_admin_referer", hs.Text(pc.NonceName), hs.Text("_wpnonce")); fromHost(ok) == "" {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}
	// Read the stored option so SaveSettings can merge into it.
	storedJSON := ""
	if v, ok := hs.GetOption(pc.OptionName); ok {
		storedJSON = fromHost(v)
	}
	json := pc.SaveSettings(post, storedJSON)
	if json != "" {
		if err := hs.UpdateOption(pc.OptionName, hs.JSON(json)); err != nil {
			return hs.Null(), err
		}
		saved = "saved"
	}
	return hs.Null(), nil
}

// page renders the settings page.
func page([]hs.Value) (hs.Value, error) {
	var settings pc.Settings
	if v, ok := hs.GetOption(pc.OptionName); ok {
		settings = pc.ParseSettings(fromHost(v))
	} else {
		settings = pc.DefaultSettings()
	}
	// Read active tab from $_GET.
	tab := "general"
	getParams := pc.ParsePostData(hs.GetJSON())
	if t, ok := getParams["tab"]; ok && t != "" {
		tab = t
	}
	nonceField := hs.NonceField(pc.NonceName)
	html := pc.RenderPage(&settings, saved, nonceField, tab)
	saved = "" // clear for next request
	return hs.Text(html), nil
}

// rowActions appends or returns the "Duplicate" link in the post/page list.
// The host passes args[0] = current links (JSON), args[1] = the post (JSON
// with ID).
func rowActions(args []hs.Value) (hs.Value, error) {
	raw := ""
	if len(args) > 0 {
		raw = trimJSON(fromHost(args[0]))
	}
	var postID int64
	if len(args) > 1 {
		postID = extractPostID(args[1])
	}

	// Build the duplicate link directly using the post ID from the filter
	// argument, without calling back into the host for the post data.
	// The row actions filter runs in a context where host calls like
	// query.GetPost may not be served.
	link := ""
	if postID > 0 && hs.Can("duplicate_posts") {
		nonce := hs.CreateNonce("mtphr_post_duplicator_duplicate_" + intStr64(postID))
		link = `<a href="admin-post.php?action=mtphr_quick_duplicate&amp;post=` +
			intStr64(postID) + `&amp;_wpnonce=` + nonce + `">Duplicate</a>`
	}

	if link == "" {
		if raw != "" {
			return hs.JSON(raw), nil
		}
		return hs.JSON("{}"), nil
	}
	escaped := jsonEsc(link)
	if raw == "" || raw == "{}" {
		return hs.JSON(`{"duplicate":"` + escaped + `"}`), nil
	}
	// Append the duplicate link.
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(raw[:len(raw)-1] + `,"duplicate":"` + escaped + `"}`), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(raw[:len(raw)-1] + `,"` + escaped + `"]`), nil
	}
	return hs.JSON(`{"duplicate":"` + escaped + `"}`), nil
}

// extractPostID reads the post ID from the second argument of the
// row_actions filter. The host passes the WP_Post as a Value; it may
// be an int (the ID) or JSON with an "ID" or "id" field.
func extractPostID(v hs.Value) int64 {
	switch v.F0 {
	case hs.KindInt:
		return v.F1
	case hs.KindJSON:
		m := pc.ParsePostData(v.F3)
		if s, ok := m["ID"]; ok {
			return atoi64(s)
		}
		if s, ok := m["id"]; ok {
			return atoi64(s)
		}
	case hs.KindText:
		m := pc.ParsePostData(v.F3)
		if s, ok := m["ID"]; ok {
			return atoi64(s)
		}
		if s, ok := m["id"]; ok {
			return atoi64(s)
		}
	}
	return 0
}

// quickDuplicate handles admin_post_mtphr_quick_duplicate: the one-click
// duplication from the row actions link. It verifies the nonce, duplicates
// the post with the default settings, and redirects to the post list.
func quickDuplicate([]hs.Value) (hs.Value, error) {
	getParams := pc.ParsePostData(hs.GetJSON())
	postIDStr := getParams["post"]
	if postIDStr == "" {
		return hs.Null(), hs.WPDie("Missing post ID.", "Something went wrong.", 400)
	}
	postID := atoi64(postIDStr)
	if postID <= 0 {
		return hs.Null(), hs.WPDie("Invalid post ID.", "Something went wrong.", 400)
	}

	// Verify nonce.
	nonce := getParams["_wpnonce"]
	nonceAction := "mtphr_post_duplicator_duplicate_" + intStr64(postID)
	if hs.VerifyNonce(nonce, nonceAction) == 0 {
		return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
	}

	var wp hostWp
	var settings pc.Settings
	if v, ok := hs.GetOption(pc.OptionName); ok {
		settings = pc.ParseSettings(fromHost(v))
	} else {
		settings = pc.DefaultSettings()
	}

	post := wp.GetPost(postID)
	if post == nil {
		return hs.Null(), hs.WPDie("Post not found.", "Something went wrong.", 404)
	}

	req := &pc.DuplicateRequest{
		OriginalID:      postID,
		FeaturedImageID: -1, // copy from original
	}
	result := pc.Duplicate(&wp, &settings, req)

	// Redirect to the post list with a status parameter.
	postType := post.PostType
	if postType == "" {
		postType = "post"
	}
	redirectPath := "edit.php?post_type=" + postType
	if result.Error == "" {
		redirectPath += "&duplicated=1"
	} else {
		redirectPath += "&duplicated=0"
	}
	redirectURL := hs.AdminURL(redirectPath)
	hs.WpSafeRedirect(redirectURL, 302)
	return hs.Null(), nil
}

func activate() error {
	// Store default settings unless a status is already stored.
	v, ok := hs.GetOption(pc.OptionName)
	if ok {
		if v.F0 == hs.KindJSON && pc.HasStatus(v.F3) {
			return addCaps()
		}
	}
	if err := hs.AddOption(pc.OptionName, hs.JSON(pc.DefaultsJSON)); err != nil {
		return err
	}
	return addCaps()
}

// addCaps grants the duplication capabilities to the default roles, as PHP's
// activation does.
func addCaps() error {
	for _, role := range []string{"administrator", "editor", "author", "contributor"} {
		if err := hs.AddCap(role, "duplicate_posts"); err != nil {
			return err
		}
	}
	return hs.AddCap("administrator", "duplicate_others_posts")
}
