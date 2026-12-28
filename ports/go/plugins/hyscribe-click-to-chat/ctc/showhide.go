// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"strconv"
	"strings"
)

// builtinTypes are the post types core registers, which are no custom
// post type of the display rules.
var builtinTypes = map[string]bool{"post": true, "page": true, "attachment": true, "revision": true,
	"nav_menu_item": true, "custom_css": true, "customize_changeset": true, "oembed_cache": true,
	"user_request": true, "wp_block": true, "wp_template": true, "wp_template_part": true,
	"wp_global_styles": true, "wp_navigation": true, "wp_font_family": true, "wp_font_face": true, "product": true}

// Shown is commons/show-hide.php: whether the display rules of options
// show the button on this page, for the post the caller names.
func (p *Plugin) Shown(options *Array, pageID int64) bool {
	settings := NewArray()
	settings.Set("global_display", Str("show"))
	if v, ok := options.Get("display"); ok && v.K != Null {
		settings = castArray(v)
	}
	postType := ""
	if id := Intval(p.H.Call("get_the_ID")); id > 0 {
		// The queried post's type comes with it, as the host serves no
		// get_post_field( 'post_type' ).
		object := castArray(p.H.Call("get_queried_object"))
		if Intval(valueOf(object, "ID")) == id && valueOf(object, "post_type").K == String {
			postType = valueOf(object, "post_type").S
		} else {
			postType = p.H.Call("get_post_field", Str("post_type"), IntV(id)).String()
		}
	}
	mode := "show"
	if settings.Isset("global_display") {
		mode = EscHTML(get(settings, "global_display"))
	}
	// In hide mode the rules list where to show, in show mode where to hide.
	want := "hide"
	if mode == "hide" {
		want = "show"
	}
	matches := func(key string) bool {
		v, ok := settings.Get(key)
		return ok && v.K == String && v.S == want
	}
	if (p.is("is_home") || p.is("is_front_page")) && matches("home") {
		return want == "show"
	}
	if p.is("is_singular") {
		if p.is("is_single") {
			if postType == "post" {
				if matches("posts") {
					return want == "show"
				}
			} else if !builtinTypes[postType] && postType != "" && matches(postType) {
				return want == "show"
			}
		}
		if p.is("is_page") && !p.is("is_home") && !p.is("is_front_page") && matches("pages") {
			return want == "show"
		}
		listKey, catKey := "list_hideon_pages", "list_hideon_cat"
		if want == "show" {
			listKey, catKey = "list_showon_pages", "list_showon_cat"
		}
		if want == "show" || p.is("is_single") || p.is("is_page") {
			list := ""
			if settings.Isset(listKey) {
				list = EscHTML(get(settings, listKey))
			}
			id := strconv.FormatInt(pageID, 10)
			for _, item := range strings.Split(list, ",") {
				if pageID > 0 && pageListValue(item) == id {
					return want == "show"
				}
			}
		}
		cats := ""
		if settings.Isset(catKey) {
			cats = EscHTML(get(settings, catKey))
		}
		if cats != "" {
			current := p.categoryNames()
			for _, c := range strings.Split(cats, ",") {
				if current[asciiLower(Trim(c))] {
					return want == "show"
				}
			}
		}
	} else if p.is("is_archive") {
		if p.is("is_category") && matches("category") {
			return want == "show"
		}
		if matches("archive") {
			return want == "show"
		}
	}
	if p.is("is_404") && matches("page_404") {
		return want == "show"
	}
	return mode != "hide"
}

// pageListValue is ht_ctc_process_page_list_value().
func pageListValue(v string) string {
	v = Trim(v)
	if isNumeric(v) {
		n := stringToInt(v)
		if n < 0 {
			n = -n
		}
		return strconv.FormatInt(n, 10)
	}
	return v
}

// categoryNames is the lower case names of get_the_category().
func (p *Plugin) categoryNames() map[string]bool {
	names := map[string]bool{}
	id := Intval(p.H.Call("get_the_ID"))
	if id <= 0 {
		return names
	}
	if terms := castArray(p.H.Call("get_the_terms", IntV(id), Str("category"))); terms != nil {
		for _, t := range terms.Values() {
			names[asciiLower(get(castArray(t), "name"))] = true
		}
	}
	return names
}

// asciiLower is PHP 8's strtolower().
func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

// isNumeric is is_numeric() of a string.
func isNumeric(s string) bool {
	t := strings.TrimLeft(s, " \t\n\r\v\f")
	t = strings.TrimRight(t, " \t\n\r\v\f")
	if t == "" {
		return false
	}
	i := 0
	if t[i] == '+' || t[i] == '-' {
		i++
	}
	digits := 0
	for i < len(t) && isDigit(t[i]) {
		i++
		digits++
	}
	if i < len(t) && t[i] == '.' {
		i++
		for i < len(t) && isDigit(t[i]) {
			i++
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(t) && (t[i] == 'e' || t[i] == 'E') {
		i++
		if i < len(t) && (t[i] == '+' || t[i] == '-') {
			i++
		}
		exp := 0
		for i < len(t) && isDigit(t[i]) {
			i++
			exp++
		}
		if exp == 0 {
			return false
		}
	}
	return i == len(t)
}
