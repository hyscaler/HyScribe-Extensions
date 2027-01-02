// SPDX-License-Identifier: GPL-3.0-only

package lbx

import "strconv"

// easyFancyBox_Admin's styles and scripts, the editor's panel and the
// Plugins screen's link.

// ScreenID is the settings screen's $hook_suffix.
const ScreenID = "toplevel_page_firelight-settings"

// ScreenAssets is enqueue_scripts() on the settings screen, version
// time() as WP_DEBUG is always defined there, proLanding admin_url() of
// the Pro page. The opt-in and review notices' script is left out with
// the notices.
func ScreenAssets(now int64, proLanding string) []*Asset {
	ver := sp(strconv.FormatInt(now, 10))
	l, _ := EncodeJSON(object("hasLitePlan", Str(""), "proLandingUrl", Str(proLanding), "openModal", Str("")))
	return []*Asset{
		{Handle: "firelight-settings-js", Src: "inc/admin-settings.js", Deps: []string{"jquery", "wp-dom-ready"}, Ver: ver, Footer: true, L10nName: "settings", L10n: l, Queued: true},
		{Style: true, Handle: "firelight-css", Src: "inc/admin.css", Deps: []string{}, Ver: ver, Media: "all", Queued: true},
	}
}

// EditorAssets is block_editor_scripts(): the lightbox panel of the image
// blocks, nil when fancybox_enableBlockControls is off; settings is
// esc_url( admin_url( 'admin.php?page=firelight-settings' ) ).
func EditorAssets(o Opts, now int64, settings string) []*Asset {
	if v := o.GetText("fancybox_enableBlockControls", "1"); !(v.K == String && v.S == "1") {
		return nil
	}
	open := o.GetText("fancybox_openBlockControls", "1")
	active, ok := lightboxName(o.GetText("fancybox_scriptVersion", "classic").String())
	if !ok {
		active = "Fancybox"
	}
	panel := ""
	if open.K == String && open.S == "1" {
		panel = "1"
	}
	ver := sp(strconv.FormatInt(now, 10))
	l, _ := EncodeJSON(object("activeLightbox", Str(active), "settingsUrl", Str(settings), "isPayingUser", Str(""), "isProUser", Str(""), "lightboxPanelOpen", Str(panel)))
	return []*Asset{
		{Style: true, Handle: "firelight-block-css", Src: "build/index.css", Deps: []string{}, Ver: ver, Media: "all", Queued: true},
		{Handle: "firelight-block-js", Src: "build/index.js", Deps: []string{"wp-blocks", "wp-i18n", "wp-element", "wp-components", "wp-block-editor", "wp-hooks"}, Ver: ver, Footer: true, L10nName: "firelight", L10n: l, Queued: true},
	}
}

// ActionLink is add_action_link()'s link, url admin_url() of the screen.
func ActionLink(url string) string { return `<a href="` + url + `">Settings</a>` }

func object(kv ...any) Value {
	a := NewArray()
	for i := 0; i+1 < len(kv); i += 2 {
		a.Set(kv[i].(string), kv[i+1].(Value))
	}
	return ArrV(a)
}
