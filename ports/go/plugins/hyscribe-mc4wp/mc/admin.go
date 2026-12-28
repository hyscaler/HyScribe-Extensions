// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"strconv"
	"strings"
)

// SettingsPage is the API settings page, show_generals_setting_page()
// with general-settings.php: the status, the key field (obfuscated) and
// the audiences of a connected account. fields is settings_fields(
// 'mc4wp_settings' ), action options.php's URL.
func (p *Plugin) SettingsPage(fields, action string) string {
	opts := Options(p.H)
	key := APIKey(p.H)
	connected := key != ""
	var lists *Array
	var notice string
	if connected {
		ok, err := p.IsConnected()
		connected = ok
		if err == nil {
			lists = p.GetLists(false)
		} else if e := err.(*APIError); e.Connection {
			notice = "<strong>Error connecting to Mailchimp:</strong> " + strconv.FormatInt(e.Code, 10) + " " + e.Message + " "
			if ref := prop(e.Data, "ref_no"); e.Data.K == Arr && ref.Truthy() {
				notice += "<br />Looks like your server is blocked by Mailchimp's firewall. Please contact Mailchimp support and include the following reference number: " + ref.String()
			}
			notice += `<br /><br /><a href="https://www.mc4wp.com/kb/solving-connectivity-issues/#utm_source=wp-plugin&utm_medium=mailchimp-for-wp&utm_campaign=settings-notice">Here's some info on solving common connectivity issues.</a>`
		} else {
			notice = "<strong>Mailchimp returned the following error:</strong><br /> " + nl2br(e.ErrorString())
		}
	}
	var b strings.Builder
	b.WriteString(`<div id="mc4wp-admin" class="wrap mc4wp-settings">`)
	b.WriteString(`<p class="mc4wp-breadcrumbs"><span class="prefix">You are here: </span><span class="current-crumb"><strong>Mailchimp for WordPress</strong></span></p>`)
	b.WriteString(`<div class="mc4wp-row"><div class="main-content mc4wp-col">`)
	b.WriteString(`<h1 class="mc4wp-page-title">Mailchimp for WordPress: API Settings</h1>`)
	b.WriteString(`<h2 style="display: none;"></h2>`)
	if notice != "" {
		notice = p.H.Call("wp_kses", Str(notice), Str(`{"a":{"href":[]},"br":[],"strong":[]}`)).String()
		b.WriteString(`<div class="notice notice-error is-dismissible"><p>` + notice + `</p></div>`)
	}
	b.WriteString(`<form action="` + EscAttr(action) + `" method="post">`)
	b.WriteString(fields)
	b.WriteString(`<table class="form-table"><tr valign="top"><th scope="row">Status</th><td>`)
	if connected {
		b.WriteString(`<span class="mc4wp-status positive">CONNECTED</span>`)
	} else {
		b.WriteString(`<span class="mc4wp-status neutral">NOT CONNECTED</span>`)
	}
	b.WriteString(`</td></tr><tr valign="top"><th scope="row"><label for="mailchimp_api_key">API Key</label></th><td>`)
	b.WriteString(`<input type="text" class="widefat" placeholder="Your Mailchimp API key" id="mailchimp_api_key" name="mc4wp[api_key]" value="` + EscAttr(Obfuscate(key)) + `"  />`)
	b.WriteString(`<p class="description">The API key for connecting with your Mailchimp account. <a target="_blank" href="https://admin.mailchimp.com/account/api">Get your API key here.</a></p>`)
	b.WriteString(`</td></tr></table>`)
	b.WriteString(`<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"  /></p>`)
	b.WriteString(`</form>`)
	if v, _ := opts.Get("api_key"); v.Truthy() {
		b.WriteString(`<hr /><h3>Your Mailchimp Account</h3><div class="mc4wp-lists-overview">`)
		b.WriteString(p.listsOverview(lists))
		b.WriteString(`</div>`)
	}
	b.WriteString(`</div></div></div>`)
	return b.String()
}

func (p *Plugin) listsOverview(lists *Array) string {
	if lists.Len() == 0 {
		return `<p>No audiences were found in your Mailchimp account.</p>`
	}
	var b strings.Builder
	b.WriteString(`<p>A total of ` + strconv.Itoa(lists.Len()) + ` audiences were found in your Mailchimp account.</p>`)
	b.WriteString(`<table class="widefat striped" id="mc4wp-mailchimp-lists-overview"><thead><tr><th>Audience name</th><th>Audience ID</th><th># of contacts</th></tr></thead><tbody>`)
	for _, l := range lists.Values() {
		id := prop(l, "id").String()
		b.WriteString(`<tr><td><a href="#" class="mc4wp-mailchimp-list" data-list-id="` + EscAttr(id) + `">` + EscHTML(prop(l, "name").String()) + `</a><span class="row-actions alignright"></span></td>`)
		b.WriteString(`<td><code>` + EscHTML(id) + `</code></td><td>` + EscHTML(prop(prop(l, "stats"), "member_count").String()) + `</td></tr>`)
		edit := p.H.Call("esc_url", Str("https://admin.mailchimp.com/audience/contacts/?id="+Rawurlencode(prop(l, "web_id").String()))).String()
		b.WriteString(`<tr class="list-details list-` + EscAttr(id) + `-details" style="display: none;"><td colspan="3" style="padding: 0 20px 40px;">`)
		b.WriteString(`<p class="alignright" style="margin: 20px 0;"><a href="` + edit + `" target="_blank"><span class="dashicons dashicons-edit"></span> Edit this audience in Mailchimp</a></p>`)
		b.WriteString(`<div><div>Loading... Please wait.</div></div></td></tr>            `)
	}
	b.WriteString(`</tbody></table>`)
	return b.String()
}

func nl2br(s string) string {
	return strings.NewReplacer("\r\n", "<br />\r\n", "\n", "<br />\n", "\r", "<br />\r").Replace(s)
}
