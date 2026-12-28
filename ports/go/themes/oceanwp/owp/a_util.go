// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import "strings"

// aImplode is implode( $sep, $array ) of an array's values.
func aImplode(sep string, v V) string {
	parts := make([]string, 0, v.Len())
	for _, x := range v.Values() {
		parts = append(parts, x.String())
	}
	return strings.Join(parts, sep)
}

// aCombine is array_combine( $classes, $classes ).
func aCombine(classes V) V {
	out := NewArray()
	for _, c := range classes.Values() {
		out.Set(c.String(), c)
	}
	return out
}

// aMeta is get_post_meta( $id, $key, true ): false for no post, as PHP
// answers an ID that is not a positive number.
func aMeta(id V, key string) V {
	n := id.Int()
	if n <= 0 {
		return B(false)
	}
	v, err := site.h.Meta(n, key)
	if site.fail("get_post_meta", err) {
		return none
	}
	return v
}

// aTrue is `true === $v`.
func aTrue(v V) bool { return v.K == Bool && v.I != 0 }

// aPostContent is the post_content of get_post( $id ) when the post
// exists, else $id itself, as the theme's template content helpers do.
func aPostContent(id V) V {
	if Empty(id) {
		return id
	}
	if p := get("get_post", id); Truthy(p) {
		return p.Get("post_content")
	}
	return id
}

// aDoShortcode is do_shortcode().
func aDoShortcode(content V) V { return ctx("do_shortcode", content) }

// aTemplateOutput prints a template post's content as the header, top bar
// and social templates do: shortcodes first, then blocks for a block
// template, the filter named run again over the rendered blocks.
func aTemplateOutput(id, content V, hook string, stringOnly bool) {
	if oceanIsBlockTemplate(id) {
		content = aDoShortcode(content)
		if stringOnly && content.K != Str {
			content = S("")
		}
		content = applyFilters(hook, ctx("do_blocks", content))
	} else {
		content = aDoShortcode(content)
	}
	w(content.String())
}

// aNavMenu prints wp_nav_menu( $args ): the host's menu, without the
// theme's walker, which the host cannot call.
func aNavMenu(args V) {
	// wp_nav_menu() prints nothing for a location without a menu.
	if loc := args.Get("theme_location"); Empty(args.Get("menu")) && Truthy(loc) && !is("has_nav_menu", loc) {
		return
	}
	a := args.Copy()
	a.Unset("walker")
	a.Set("echo", B(false))
	w(get("wp_nav_menu", a).String())
}

// aHomeURL is esc_url( home_url( '/' ) ).
func aHomeURL() string { return escURL(get("home_url", S("/")).String()) }
