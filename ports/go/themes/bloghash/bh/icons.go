// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import (
	"sort"
	"strings"
)

// svgAttrs are the attributes of the svg tag get_svg()'s wp_kses() keeps.
var svgAttrs = []string{"class", "xmlns", "width", "height", "viewbox", "aria-hidden", "aria-label", "role", "focusable", "fill"}

var icons = func() V {
	v, _ := DecodeJSON(iconsJSON)
	return v
}()

// svg is Bloghash_Icons::get_svg( $icon, $args ): the icon's tag with the
// arguments' attributes, as wp_kses() writes it (each attribute it allows
// once, by name, in double quotes), or "" for an icon it lacks.
func svg(icon string, args ...any) string {
	data := icons.Get(icon)
	if data.K != Arr {
		return ""
	}
	given := ParseArgs(Map(args...), Map("class", ""))
	class := given.Get("class").String()
	if !strings.Contains(class, "bloghash-icon") {
		given.Set("class", S(strings.Trim("bloghash-icon "+class, " \t\n\r\x00\x0B")))
	}
	type attr struct{ name, value string }
	var attrs []attr
	seen := map[string]bool{}
	for i, k := range keysOf(given) {
		name := strings.ToLower(EscHTML(k))
		value := given.A.Vals[i]
		if !Truthy(value) || seen[name] || !contains(svgAttrs, name) {
			continue
		}
		seen[name] = true
		attrs = append(attrs, attr{name, EscHTML(value.String())})
	}
	for _, a := range data.Get("0").Values() {
		name := a.Get("0").String()
		if !seen[name] {
			seen[name] = true
			attrs = append(attrs, attr{name, a.Get("1").String()})
		}
	}
	sort.SliceStable(attrs, func(i, j int) bool { return attrs[i].name < attrs[j].name })
	var b strings.Builder
	b.WriteString("<svg")
	for _, a := range attrs {
		b.WriteString(" " + a.name + `="` + a.value + `"`)
	}
	b.WriteString(">")
	b.WriteString(data.Get("1").String())
	return b.String()
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// metaIcon is Bloghash_Icons::get_meta_icon( $slug, $icon, $post_id ).
func metaIcon(slug, icon string, postID V) string {
	ret := ""
	if is("is_single", postID) {
		if optB("single_entry_meta_icons") {
			ret = icon
		}
	} else if !is("is_single") {
		if optB("entry_meta_icons") {
			ret = icon
		}
	}
	return applyFilters("bloghash_"+slug+"_meta_icon", S(ret), postID).String()
}

// socialIcons is bloghash_social_links_icons().
func socialIcons() V {
	return applyFilters("bloghash_social_links_icons", socialLinksIcons())
}

// socialLinksIcons are bloghash_social_links_icons() before its filter: a URL part, the icon.
func socialLinksIcons() V {
	return Map(
		"500px.com", "500px",
		"amazon.com", "amazon",
		"behance.net", "behance",
		"digg.com", "digg",
		"dribbble.com", "dribbble",
		"deviantart", "deviantart",
		"etsy.com", "etsy",
		"facebook.com", "facebook",
		"flipboard.com", "flipboard",
		"flickr.com", "flickr",
		"foursquare.com", "foursquare",
		"github.com", "github",
		"plus.google.com", "google-plus",
		"instagram.com", "instagram",
		"linkedin.com", "linkedin",
		"mailto:", "mail",
		"tel:", "phone",
		"medium.com", "medium",
		"pinterest.com", "pinterest",
		"reddit.com", "reddit",
		"skype.com", "skype",
		"skype:", "skype",
		"snapchat.com", "snapchat",
		"soundcloud.com", "soundcloud",
		"spotify.com", "spotify",
		"tumblr.com", "tumblr",
		"twitch.tv", "twitch",
		"twitter.com", "twitter",
		"x.com", "twitter",
		"vimeo.com", "vimeo",
		"xing.com", "xing",
		"vk.com", "vkontakte",
		"youtube.com", "youtube",
		"yelp.com", "yelp",
		"wa.me", "whatsapp",
		"whatsapp.com", "whatsapp",
		"tiktok.com", "tiktok",
		"stackoverflow.com", "stackoverflow",
		"rss.com", "rss",
		"t.me", "telegram",
		"discord.com", "discord",
		"wechat.com", "wechat",
		"qq.com", "qq",
		"bilibili.tv", "bilibili",
		"threads.net", "threads",
		"linktr.ee", "linktree",
		"rumble.com", "rumble",
		"mastodon.social", "mastodon",
		"bsky.app", "bluesky",
		"bluesky.app", "bluesky",
		"bsky.social", "bluesky",
		"gemspace.com", "gemspace",
		"lifegroupchat.com", "lifegroupchat",
	)
}
