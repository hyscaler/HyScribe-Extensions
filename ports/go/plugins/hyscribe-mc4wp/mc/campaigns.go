// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"strconv"
	"strings"
	"time"
)

// Campaigns is MC4WP_Campaign_Archive::shortcode(), for [mc4wp_campaigns]
// and the mailchimp-for-wp/campaigns block.
func (p *Plugin) Campaigns(atts *Array) string {
	get := func(k, def string) string {
		if v, ok := atts.Get(k); ok {
			return v.String()
		}
		return def
	}
	count := Intval(Str(get("count", "10")))
	if count < 0 {
		count = -count
	}
	titleType := get("title_type", "title")
	if titleType != "title" && titleType != "subject_line" {
		titleType = "title"
	}
	showDate := validateBool(get("show_date", "1"))
	campaigns, comment := p.campaigns(count)
	if len(campaigns) == 0 {
		return comment
	}
	var b strings.Builder
	b.WriteString(`<ul class="mc4wp-campaign-archive">`)
	for _, c := range campaigns {
		url := prop(c, "long_archive_url").String()
		settings := prop(c, "settings")
		label := prop(settings, titleType).String()
		if label == "" || label == "0" {
			label = prop(settings, "title").String()
		}
		if url == "" || url == "0" || label == "" || label == "0" {
			continue
		}
		b.WriteString(`<li class="mc4wp-campaign-archive__item"><a class="mc4wp-campaign-archive__link" href="` +
			p.H.Call("esc_url", Str(url)).String() + `">` + EscHTML(label) + `</a>`)
		if sent := prop(c, "send_time").String(); showDate && sent != "" && sent != "0" {
			if t, err := time.Parse(time.RFC3339, sent); err == nil && t.Unix() != 0 {
				format := p.H.Call("get_option", Str("date_format")).String()
				date := p.H.Call("date_i18n", Str(format), IntV(t.Unix())).String()
				b.WriteString(` <span class="mc4wp-campaign-archive__date">(` + EscHTML(date) + `)</span>`)
			}
		}
		b.WriteString(`</li>`)
	}
	b.WriteString(`</ul>`)
	return b.String()
}

// CampaignAtts is the archive's shortcode_atts(): the given attributes over
// the defaults, a block's show_date coming as a boolean.
func CampaignAtts(given Value) *Array {
	out := pairs("count", 10, "title_type", "title", "show_date", true)
	g := castArray(given)
	for i := 0; i < g.Len(); i++ {
		if k, v := g.At(i); out.Isset(k.String()) {
			out.SetKey(k, v)
		}
	}
	if v, _ := out.Get("show_date"); v.K == Bool {
		out.Set("show_date", Str(map[bool]string{true: "1", false: ""}[v.B]))
	}
	return out
}

// validateBool is filter_var( $v, FILTER_VALIDATE_BOOLEAN ).
func validateBool(s string) bool {
	switch strings.ToLower(Trim(s)) {
	case "1", "true", "on", "yes":
		return true
	}
	return false
}

func (p *Plugin) campaigns(count int64) ([]Value, string) {
	key := "mc4wp_campaigns_v2_" + strconv.FormatInt(count, 10)
	if v, ok := p.cached(key); ok {
		return v.A.Values(), ""
	}
	admin := p.can("manage_options")
	got, err := p.Client().Do("GET", "/campaigns", pairs("status", "sent", "count", int(count), "sort_field", "send_time", "sort_dir", "DESC",
		"fields", "campaigns.id,campaigns.settings.title,campaigns.settings.subject_line,campaigns.send_time,campaigns.long_archive_url"))
	if err != nil {
		if admin {
			return nil, "<!-- MC4WP Campaign Archive Error: " + EscHTML(err.Error()) + " -->"
		}
		return nil, ""
	}
	list := prop(got, "campaigns")
	if !(got.K == Arr && got.A.Object && list.K == Arr && !list.A.Object) {
		if admin {
			return nil, "<!-- MC4WP Campaign Archive: Invalid API response format -->"
		}
		return nil, ""
	}
	if list.A.Len() == 0 {
		if admin {
			return nil, "<!-- MC4WP Campaign Archive: Zero campaigns returned from Mailchimp. -->"
		}
		return nil, ""
	}
	p.cache(key, list, 3600)
	return list.A.Values(), ""
}
