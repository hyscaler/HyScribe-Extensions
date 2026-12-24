// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe Website Redirect: drop-in port of Simple Website Redirect 1.3.2
// (https://wordpress.org/plugins/simple-website-redirect/) by Micah Wood (https://wpscholar.com).
//
// Ported by Dushmanta (https://dush.in/).
//
// Every front end request is sent to the configured destination, keeping
// its path and query unless "redirect to root" is set, except the admin,
// login, REST and cron paths, the excluded paths and the excluded query
// parameters.
//
// A destination on the site's own host gets a real 301 or 302 through
// `rewrite.redirect`. SDK 0.8 keeps that call on the site's host (as
// `wp_safe_redirect` does) and refuses a 3xx from `rewrite.respond`, so a
// destination on another host is answered with a page that redirects at
// once: `<meta refresh>` with a zero delay, a `location.replace` script, a
// canonical `Link` header and a plain link.
//
// Settings > Website Redirect in hs-admin is the PHP plugin's screen: the
// same fields, saved through `options.php` to the same options with the
// same sanitizing, so PHP WordPress reads what HyScribe saved.
package main

import (
	"strconv"

	"hyscribe-website-redirect/hs"
	"hyscribe-website-redirect/redirect"
)

// The callbacks' numbers, the same in every instance.
const (
	cbRedirect uint32 = iota
	cbSettingsPage
	cbAdvancedSection
	cbURLField
	cbTypeField
	cbStatusField
	cbExcludeQueryField
	cbExcludePathsField
	cbToRootField
	cbSanitizeURL
	cbSanitizeType
	cbSanitizeBool
	cbSanitizeText
	cbSanitizeQuery
)

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbRedirect:        templateRedirect,
			cbSettingsPage:    settingsPage,
			cbAdvancedSection: text(func() string { return redirect.AdvancedSection }),
			cbURLField:        field(redirect.OptURL, func(v string) string { return redirect.Input(redirect.OptURL, "url", v, "https://", "") }),
			cbTypeField: field(redirect.OptType, func(v string) string {
				return redirect.Select(redirect.OptType, redirect.TypeChoices, v, redirect.TypeHelp)
			}),
			cbStatusField: field(redirect.OptStatus, func(v string) string { return redirect.Select(redirect.OptStatus, redirect.StatusChoices, v, "") }),
			cbExcludeQueryField: field(redirect.OptExcludeQuery, func(v string) string {
				return redirect.Input(redirect.OptExcludeQuery, "text", v, "", redirect.ExcludeQueryHelp)
			}),
			cbExcludePathsField: field(redirect.OptExcludePaths, func(v string) string {
				return redirect.Input(redirect.OptExcludePaths, "text", v, "", redirect.ExcludePathsHelp)
			}),
			cbToRootField:   field(redirect.OptToRoot, func(v string) string { return redirect.Select(redirect.OptToRoot, redirect.ToRootChoices, v, "") }),
			cbSanitizeURL:   sanitize(redirect.SanitizeDestination),
			cbSanitizeType:  sanitize(func(s string) string { return strconv.Itoa(redirect.RedirectStatus(s)) }),
			cbSanitizeBool:  sanitize(redirect.SanitizeBool),
			cbSanitizeText:  sanitize(redirect.SanitizeTextField),
			cbSanitizeQuery: sanitize(redirect.SanitizeQueryParams),
		},
	})
}

func main() {}

// register is the PHP plugin's `template_redirect`, `admin_menu` and
// `admin_init`.
func register() error {
	if err := hs.AddAction("template_redirect", cbRedirect, 10, 0); err != nil {
		return err
	}
	page := redirect.PageSlug
	if err := hs.AddSubmenuPage("options-general.php", "Simple Website Redirect", "Website Redirect",
		"manage_options", page, cbSettingsPage); err != nil {
		return err
	}
	for _, s := range []struct {
		option, kind string
		sanitize     uint32
	}{
		{redirect.OptURL, "string", cbSanitizeURL},
		{redirect.OptType, "integer", cbSanitizeType},
		{redirect.OptStatus, "boolean", cbSanitizeBool},
		{redirect.OptToRoot, "boolean", cbSanitizeBool},
		{redirect.OptExcludePaths, "string", cbSanitizeText},
		{redirect.OptExcludeQuery, "string", cbSanitizeQuery},
	} {
		if err := hs.RegisterSetting(page, s.option, `{"type":"`+s.kind+`"}`, s.sanitize); err != nil {
			return err
		}
	}
	if err := hs.AddSettingsSection("settings", "Settings", 0, false, page); err != nil {
		return err
	}
	if err := hs.AddSettingsSection("advanced-settings", "Advanced Settings", cbAdvancedSection, true, page); err != nil {
		return err
	}
	for _, f := range []struct {
		option, title string
		cb            uint32
		section       string
	}{
		{redirect.OptURL, "Redirect URL", cbURLField, "settings"},
		{redirect.OptType, "Redirect Type", cbTypeField, "settings"},
		{redirect.OptStatus, "Redirect Status", cbStatusField, "settings"},
		{redirect.OptExcludeQuery, "Exclude Query Parameters", cbExcludeQueryField, "advanced-settings"},
		{redirect.OptExcludePaths, "Exclude Paths", cbExcludePathsField, "advanced-settings"},
		{redirect.OptToRoot, "Preserve URL Paths", cbToRootField, "advanced-settings"},
	} {
		if err := hs.AddSettingsField(f.option, f.title, f.cb, page, f.section, "{}"); err != nil {
			return err
		}
	}
	return nil
}

// templateRedirect sends the request on when the settings say so.
func templateRedirect([]hs.Value) (hs.Value, error) {
	var s redirect.Settings
	for _, o := range []struct {
		name string
		into *string
	}{
		{redirect.OptStatus, &s.Status},
		{redirect.OptURL, &s.URL},
		{redirect.OptType, &s.Type},
		{redirect.OptToRoot, &s.ToRoot},
		{redirect.OptExcludePaths, &s.ExcludePaths},
		{redirect.OptExcludeQuery, &s.ExcludeQuery},
	} {
		v, err := hs.OptionText(o.name)
		if err != nil {
			return hs.Null(), err
		}
		*o.into = v
	}
	if !redirect.ValidateBoolean(s.Status) {
		return hs.Null(), nil
	}
	uri, err := hs.Get("REQUEST_URI")
	if err != nil {
		return hs.Null(), err
	}
	home, _ := hs.Get("home_url", hs.Text("/"))
	plan, ok := redirect.Decide(s, uri, home)
	if !ok {
		return hs.Null(), nil
	}
	if plan.OnSite {
		return hs.Null(), hs.Redirect(plan.Destination, plan.Status, redirect.RedirectBy)
	}
	var headers [][2]string
	for _, h := range redirect.PageHeaders(plan.Destination, plan.Status) {
		headers = append(headers, [2]string{h.Name, h.Value})
	}
	return hs.Null(), hs.Respond(200, headers, redirect.Page(plan.Destination))
}

// settingsPage is Settings > Website Redirect.
func settingsPage([]hs.Value) (hs.Value, error) {
	fields, err := hs.SettingsFields(redirect.PageSlug)
	if err != nil {
		return hs.Null(), err
	}
	return hs.Text(`<div class="wrap"><h1>Simple Website Redirect</h1><form action="options.php" method="post">` +
		hs.DoSettingsSections(redirect.PageSlug) + fields + redirect.SubmitButton + `</form></div>`), nil
}

// text is a callback answering fixed markup.
func text(markup func() string) hs.Callback {
	return func([]hs.Value) (hs.Value, error) { return hs.Text(markup()), nil }
}

// field is a settings field's callback: its markup over the stored value.
func field(option string, markup func(value string) string) hs.Callback {
	return func([]hs.Value) (hs.Value, error) {
		v, err := hs.OptionText(option)
		if err != nil {
			return hs.Null(), err
		}
		return hs.Text(markup(v)), nil
	}
}

// sanitize is a `sanitize_callback` over the submitted value as text.
func sanitize(clean func(string) string) hs.Callback {
	return func(args []hs.Value) (hs.Value, error) {
		submitted := ""
		if len(args) > 0 {
			submitted = hs.AsText(args[0])
		}
		return hs.Text(clean(submitted)), nil
	}
}
