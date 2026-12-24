// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "strings"

// Atts are a shortcode's attributes as shortcode_parse_atts() gives them.
type Atts map[string]string

func (a Atts) has(key string) (string, bool) {
	v, ok := a[key]
	return v, ok
}

// set is `isset( $atts[ $key ] ) && $atts[ $key ] != ”`.
func (a Atts) set(key string) (string, bool) {
	v, ok := a[key]
	return v, ok && v != ""
}

// Shortcode is ezTOC::shortcode(), the `[ez-toc]` and `[toc]` shortcodes.
func (pl *Plugin) Shortcode(atts Atts, content string) string {
	h := pl.Host
	if pl.rendering || !pl.shortcodeSupported(atts) {
		return ""
	}
	explicit := int64(0)
	if v, ok := atts.has("post_id"); ok {
		explicit = Absint(v)
	}
	queried := h.QueriedID()
	if explicit == 0 && h.Is("in_the_loop") && queried != 0 && h.TheID() != 0 && h.TheID() != queried {
		return ""
	}
	if explicit == 0 && !h.Is("is_singular") {
		return ""
	}
	pl.enqueueScript()
	pl.enqueueStyle()
	postID := h.TheID()
	if v, ok := atts.has("post_id"); ok {
		postID = Int(v)
	}
	var override *Override
	exclude, hasExclude := atts.set("exclude")
	levels, hasLevels := atts.set("heading_levels")
	var post *Processor
	if hasExclude || hasLevels {
		override = &Override{Exclude: exclude}
		if hasLevels {
			override.HasLevels = true
			override.Levels = strs(strings.Split(levels, ",")...)
		}
		post = pl.process(postID, "", false, override)
	} else {
		post = pl.Get(postID, "", false)
	}
	if post == nil {
		return content
	}
	var o TOCOptions
	for _, key := range []string{"label", "header_label"} {
		if v, ok := atts.has(key); ok {
			o.HeaderLabel = &v
		}
	}
	if v, ok := atts.has("display_header_label"); ok && v == "no" {
		o.NoLabel = true
	}
	if v, ok := atts.has("no_label"); ok && v == "true" {
		o.NoLabel = true
	}
	if v, ok := atts.has("toggle_view"); ok && v == "no" {
		o.NoToggle = true
	}
	if v, ok := atts.has("initial_view"); ok && (v == "hide" || v == "show") {
		hide := v == "hide"
		o.HideByDefault = &hide
	}
	if v, ok := atts.has("display_counter"); ok && v == "no" {
		o.NoCounter = true
	}
	if v, ok := atts.has("view_more"); ok && Greater(v, 0) {
		o.ViewMore = v
	} else {
		o = pl.applyViewMore(o, postID)
	}
	if v, ok := atts.set("class"); ok {
		o.Class = v
	}
	if v, ok := atts.set("wrapping"); ok {
		o.Wrapping = &v
	}
	if v, ok := atts.set("columns"); ok {
		n := Absint(v)
		o.Columns = &n
	}
	if v, ok := atts.set("word_count_limit"); ok {
		o.WordCountLimit = v
	}
	if v, ok := atts.set("box_title"); ok {
		o.BoxTitle = v
	}
	return post.TOC(o)
}

// shortcodeSupported is eztoc_shortcode_enable_support_status().
func (pl *Plugin) shortcodeSupported(atts Atts) bool {
	h := pl.Host
	status := true
	listed := func(key string, in func([]string) bool) {
		v, ok := atts.has(key)
		if !ok {
			return
		}
		list := strings.Split(v, ",")
		for i := range list {
			list[i] = Trim(list[i])
		}
		status = h.Is("is_singular") && in(list)
	}
	listed("post_types", func(list []string) bool {
		post, _ := pl.globalPost()
		return InArray(post.Type, strs(list...), false)
	})
	listed("post_in", func(list []string) bool { return InArray(h.TheID(), strs(list...), false) })
	listed("post_not_in", func(list []string) bool { return !InArray(h.TheID(), strs(list...), false) })
	if target, ok := atts.set("device_target"); ok {
		if IsMobile(h) {
			status = target == "mobile"
		} else {
			status = target == "desktop"
		}
	}
	return status
}
