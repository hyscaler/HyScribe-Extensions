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
	cbDuplicate
	cbEnqueueScripts
)

const scriptHandle = "mtphr-post-duplicator"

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
			cbDuplicate:      duplicateAction,
			cbEnqueueScripts: enqueueScripts,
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
			return hs.AddAction("admin_post_mtphr_quick_duplicate", cbDuplicate, 10, 0)
		},
		// Enqueue the modal script on admin screens.
		func() error {
			return hs.AddAction("admin_enqueue_scripts", cbEnqueueScripts, 10, 0)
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
	// Check if the input already has a "settings" key to avoid duplicates.
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		if hasJSONKey(raw, "settings") {
			// Already has a settings key; return as-is.
			return hs.JSON(raw), nil
		}
		// Prepend: the original uses array_unshift, so Settings comes first.
		return hs.JSON(`{"settings":"` + link + `",` + raw[1:]), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(`["` + link + `",` + raw[1:]), nil
	}
	// Input is not valid JSON (not an object or array). Return just the
	// settings link rather than dropping the input silently.
	return hs.JSON(`{"settings":"` + link + `"}`), nil
}

// hasJSONKey does a quick check for a key in a JSON object string.
func hasJSONKey(raw, key string) bool {
	needle := `"` + key + `"`
	for i := 0; i+len(needle) <= len(raw); i++ {
		if raw[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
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
		case '\r':
			out = append(out, '\\', 'r')
		case '\t':
			out = append(out, '\\', 't')
		default:
			if s[i] < 0x20 {
				out = append(out, '\\', 'u', '0', '0',
					"0123456789abcdef"[s[i]>>4],
					"0123456789abcdef"[s[i]&0xf])
			} else {
				out = append(out, s[i])
			}
		}
	}
	return string(out)
}

// saved is what the load action stored for the page callback.
var saved string

// load handles the form submission before the settings page renders.
// It also handles duplication requests routed through the settings page.
func load([]hs.Value) (hs.Value, error) {
	// Check for a duplication request first (routed via ?mtphr_duplicate=1).
	getParams := pc.ParsePostData(hs.GetJSON())
	if getParams["mtphr_duplicate"] == "1" {
		return handleDuplicate(getParams)
	}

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
	var postStatus, postAuthorStr string
	if len(args) > 1 {
		postID, postStatus, postAuthorStr = extractPostInfo(args[1])
	}

	// Check permissions: the user needs duplicate_posts. For other users'
	// posts, also check the per-status settings.
	link := ""
	if postID > 0 && hs.Can("duplicate_posts") {
		allowed := true
		authorID := atoi64(postAuthorStr)
		uid := hs.CurrentUserID()
		if authorID > 0 && authorID != uid {
			if !hs.Can("duplicate_others_posts") {
				allowed = false
			} else {
				// Check per-status settings.
				var settings pc.Settings
				if v, ok := hs.GetOption(pc.OptionName); ok {
					settings = pc.ParseSettings(fromHost(v))
				} else {
					settings = pc.DefaultSettings()
				}
				if postStatus == "draft" && settings.DuplicateOtherDraft == "disabled" {
					allowed = false
				}
				if postStatus == "pending" && settings.DuplicateOtherPending == "disabled" {
					allowed = false
				}
				if postStatus == "private" && settings.DuplicateOtherPrivate == "disabled" {
					allowed = false
				}
				if postStatus == "future" && settings.DuplicateOtherFuture == "disabled" {
					allowed = false
				}
			}
		}
		if allowed {
			nonce := hs.CreateNonce("mtphr_post_duplicator_duplicate_" + intStr64(postID))
			dupURL := "admin-post.php?action=mtphr_quick_duplicate" +
				"&amp;post=" + intStr64(postID) +
				"&amp;_wpnonce=" + nonce
			link = `<a href="` + dupURL +
				`" class="mtphr-dup" data-id="` + intStr64(postID) +
				`" data-nonce="` + nonce + `">Duplicate Post</a>`
		}
	}

	if link == "" {
		if raw != "" {
			return hs.JSON(raw), nil
		}
		return hs.JSON("{}"), nil
	}
	escaped := jsonEsc(link)
	if raw == "" || raw == "{}" {
		return hs.JSON(`{"duplicate_post":"` + escaped + `"}`), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == '}' {
		return hs.JSON(raw[:len(raw)-1] + `,"duplicate_post":"` + escaped + `"}`), nil
	}
	if len(raw) > 1 && raw[len(raw)-1] == ']' {
		return hs.JSON(raw[:len(raw)-1] + `,"` + escaped + `"]`), nil
	}
	return hs.JSON(`{"duplicate_post":"` + escaped + `"}`), nil
}

// extractPostInfo reads the post ID, status and author from the second
// argument of the row_actions filter. The host passes the WP_Post as a
// Value; it may be an int (the ID) or JSON with "ID", "post_status" and
// "post_author" fields.
func extractPostInfo(v hs.Value) (id int64, status, author string) {
	switch v.F0 {
	case hs.KindInt:
		return v.F1, "", ""
	case hs.KindJSON, hs.KindText:
		m := pc.ParsePostData(v.F3)
		if s, ok := m["ID"]; ok {
			id = atoi64(s)
		} else if s, ok := m["id"]; ok {
			id = atoi64(s)
		}
		status = m["post_status"]
		author = m["post_author"]
		return id, status, author
	}
	return 0, "", ""
}

// handleDuplicate performs a duplication from the settings page URL,
// verifies the nonce, duplicates the post, and redirects.
func handleDuplicate(params map[string]string) (hs.Value, error) {
	postIDStr := params["post"]
	if postIDStr == "" {
		return hs.Null(), hs.WPDie("Missing post ID.", "Something went wrong.", 400)
	}
	postID := atoi64(postIDStr)
	if postID <= 0 {
		return hs.Null(), hs.WPDie("Invalid post ID.", "Something went wrong.", 400)
	}

	nonce := params["_wpnonce"]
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
		ParentID:        -1,
		FeaturedImageID: -1,
	}
	if t := params["dup_title"]; t != "" {
		req.Title = t
	}
	if s := params["dup_slug"]; s != "" {
		req.Slug = s
	}
	if s := params["dup_status"]; s != "" {
		if !validDupStatus(s) {
			return hs.Null(), hs.WPDie("Invalid post status.", "Something went wrong.", 400)
		}
		req.Status = s
	}
	result := pc.Duplicate(&wp, &settings, req)

	if result.Error != "" {
		return hs.Null(), hs.WPDie("Duplication failed: "+result.Error, "Post Duplicator", 500)
	}
	// Redirect via a meta refresh since wp_safe_redirect is not served.
	postType := post.PostType
	if postType == "" {
		postType = "post"
	}
	redirectURL := hs.AdminURL("edit.php?post_type=" + postType + "&duplicated=1")
	return hs.Null(), hs.WPDie(
		`Post duplicated. <a href="`+pc.EscAttr(redirectURL)+`">Go to posts</a>.`+
			`<script>location.replace(`+pc.EscJS(redirectURL)+`)</script>`,
		"Post Duplicated", 200)
}

// enqueueScripts runs on admin_enqueue_scripts and injects the modal JS
// for the duplication dialog when the mode is "advanced".
func enqueueScripts([]hs.Value) (hs.Value, error) {
	mode := "advanced"
	if v, ok := hs.GetOption(pc.OptionName); ok {
		s := pc.ParseSettings(fromHost(v))
		mode = s.Mode
	}
	if mode != "advanced" {
		return hs.Null(), nil
	}
	hs.RegisterScript(scriptHandle)
	hs.EnqueueScript(scriptHandle)
	hs.AddInlineScript(scriptHandle, modalJS)
	return hs.Null(), nil
}

// duplicateAction is the admin_post callback: it reads GET params and
// delegates to handleDuplicate.
func duplicateAction([]hs.Value) (hs.Value, error) {
	return handleDuplicate(pc.ParsePostData(hs.GetJSON()))
}

// validDupStatus returns true when s is an allowed post status for
// duplication requests.
func validDupStatus(s string) bool {
	return s == "draft" || s == "publish" || s == "pending" || s == "private"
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

// modalJS is the inline JavaScript that creates the duplication modal
// when the user clicks "Duplicate Post" in advanced mode.
const modalJS = `(function(){
document.addEventListener("click",function(e){
var a=e.target.closest(".mtphr-dup");
if(!a)return;
e.preventDefault();
var id=a.dataset.id,nonce=a.dataset.nonce;
var row=a.closest("tr");
var tl=row?row.querySelector(".row-title"):null;
var origTitle=tl?tl.textContent:"";
var copyTitle=origTitle?origTitle+" Copy":"";
var ov=document.createElement("div");
ov.id="mtphr-dup-overlay";
ov.style.cssText="position:fixed;top:0;left:0;right:0;bottom:0;background:rgba(0,0,0,.5);z-index:100000;display:flex;align-items:center;justify-content:center";
var m=document.createElement("div");
m.style.cssText="background:#fff;border-radius:8px;width:700px;max-height:85vh;overflow:auto;position:relative;box-shadow:0 20px 60px rgba(0,0,0,.3)";
m.innerHTML='<div style="padding:24px 28px 0"><div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:20px"><h2 style="margin:0;font-size:20px;font-weight:400">'+esc(copyTitle||"Duplicate Post")+'</h2><button type="button" class="mtphr-close" style="background:none;border:none;font-size:28px;cursor:pointer;color:#666;line-height:1">&times;</button></div></div>'+
'<form method="get" action="options-general.php" style="padding:0 28px 24px">'+
'<input type="hidden" name="page" value="mtphr_post_duplicator">'+
'<input type="hidden" name="mtphr_duplicate" value="1">'+
'<input type="hidden" name="post" value="'+id+'">'+
'<input type="hidden" name="_wpnonce" value="'+nonce+'">'+
'<div style="margin-bottom:16px"><label style="display:block;font-size:11px;font-weight:700;letter-spacing:.5px;text-transform:uppercase;margin-bottom:6px;color:#333">TITLE</label>'+
'<input type="text" name="dup_title" value="'+attr(copyTitle)+'" style="width:100%;padding:10px 12px;border:1px solid #ddd;border-radius:4px;font-size:14px"></div>'+
'<div style="margin-bottom:16px"><label style="display:block;font-size:11px;font-weight:700;letter-spacing:.5px;text-transform:uppercase;margin-bottom:6px;color:#333">SLUG</label>'+
'<input type="text" name="dup_slug" placeholder="Leave empty for auto-generated" style="width:100%;padding:10px 12px;border:1px solid #ddd;border-radius:4px;font-size:14px"></div>'+
'<div style="display:flex;gap:16px;margin-bottom:16px">'+
'<div style="flex:1"><label style="display:block;font-size:11px;font-weight:700;letter-spacing:.5px;text-transform:uppercase;margin-bottom:6px;color:#333">POST STATUS</label>'+
'<select name="dup_status" style="width:100%;padding:10px 12px;border:1px solid #ddd;border-radius:4px;font-size:14px;background:#fff">'+
'<option value="draft">Draft</option><option value="publish">Publish</option><option value="pending">Pending</option><option value="private">Private</option></select></div>'+
'</div>'+
'<div style="display:flex;justify-content:flex-end;gap:12px;margin-top:24px;padding-top:16px;border-top:1px solid #eee">'+
'<button type="button" class="mtphr-cancel" style="padding:10px 20px;border:1px solid #ddd;border-radius:4px;background:#fff;cursor:pointer;font-size:14px">Cancel</button>'+
'<button type="submit" style="padding:10px 20px;border:none;border-radius:4px;background:#4f46e5;color:#fff;cursor:pointer;font-size:14px;font-weight:500">Duplicate Post</button>'+
'</div></form>';
ov.appendChild(m);
document.body.appendChild(ov);
ov.addEventListener("click",function(ev){if(ev.target===ov)ov.remove()});
m.querySelector(".mtphr-close").addEventListener("click",function(){ov.remove()});
m.querySelector(".mtphr-cancel").addEventListener("click",function(){ov.remove()});
m.querySelector("input[name=dup_title]").focus();
});
function esc(s){return s.replace(/&/g,"&amp;").replace(/</g,"&lt;").replace(/>/g,"&gt;").replace(/"/g,"&quot;")}
function attr(s){return s.replace(/&/g,"&amp;").replace(/"/g,"&quot;").replace(/'/g,"&#39;")}
})();`
