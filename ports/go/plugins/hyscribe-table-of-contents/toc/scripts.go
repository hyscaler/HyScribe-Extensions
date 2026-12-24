// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

// Modified is the version the plugin gives its assets that carry the
// file's time: the plugin's version and the files' time in the archive.
const Modified = Version + "-1795512244"

// Enqueue is the plugin's wp_enqueue_scripts callbacks in their order:
// enqueue_scripts(), ez_toc_inline_styles(), ez_toc_inline_sticky_styles()
// and enqueue_scripts_for_exclude_css().
func (pl *Plugin) Enqueue() {
	h, o := pl.Host, pl.Opts
	pl.registerStyle("eztoc", "assets/css/screen.min.css", Version)
	pl.registerStyle("eztoc-sticky", "assets/css/ez-toc-sticky.min.css", Version)
	footer := !o.Is("load_js_in", false, "header")
	pl.registerScript("eztoc-sticky", "assets/js/ez-toc-sticky.min.js", []string{"jquery"}, Modified, footer)
	pl.registerScript("eztoc-js-cookie", "vendor/js-cookie/js.cookie.min.js", nil, "2.2.1", footer)
	pl.registerScript("eztoc-jquery-sticky-kit", "vendor/sticky-kit/jquery.sticky-kit.min.js", []string{"jquery"}, "1.9.2", footer)
	pl.registerScript("eztoc-js", "assets/js/front.min.js", []string{"jquery", "eztoc-js-cookie", "eztoc-jquery-sticky-kit"}, Modified, footer)
	pl.registerScript("eztoc-scroll-scriptjs", "assets/js/smooth_scroll.min.js", []string{"jquery"}, Version, footer)
	pl.registerScript("eztoc-anchor-fix", "assets/js/toc-anchor-fix.js", nil, Version, footer)
	pl.registered = true
	pl.localize()
	eligible := pl.ScriptsEligible()
	if eligible {
		if h.PluginActive("elementor/elementor.php") {
			h.Enqueue(true, "eztoc-anchor-fix")
		}
		pl.enqueueScript()
		pl.enqueueStyle()
	}
	sticky := pl.StickyEligible()
	if sticky {
		h.Enqueue(true, "eztoc-sticky")
		if !o.Has("exclude_css") && !o.Has("inline_css") {
			h.Enqueue(false, "eztoc-sticky")
			h.InlineStyle("eztoc-sticky", pl.StickyCSS())
			h.InlineStyle("eztoc-sticky", pl.StickyCountingCSS())
		}
	}
	switch h.ThemeName() {
	case "Foodie Pro":
		h.RegisterStyle("eztoc-foodie-pro", "assets/css/foodie-pro.min.css", nil, Version)
		h.Enqueue(false, "eztoc-foodie-pro")
	case "Thrive Theme Builder":
		h.RegisterStyle("eztoc-thrive-theme-builder", "assets/css/thrive-theme-builder.min.css", nil, Version)
		h.Enqueue(false, "eztoc-thrive-theme-builder")
	}
	// The inline_css setting prints the plugin's stylesheets in the page;
	// the port links them, with the same rules after.
	if o.Has("inline_css") && eligible {
		h.RegisterStyle("eztoc-style", "assets/css/screen.min.css", nil, Version)
		h.Enqueue(false, "eztoc-style")
		h.InlineStyle("eztoc-style", pl.CountingCSS()+pl.InlineCSS())
	}
	if o.Has("inline_css") && sticky {
		h.RegisterStyle("eztoc-sticky-style", "assets/css/ez-toc-sticky.min.css", nil, Version)
		h.Enqueue(false, "eztoc-sticky-style")
		h.InlineStyle("eztoc-sticky-style", pl.StickyCountingCSS()+pl.StickyCSS())
	}
	if o.Has("exclude_css") && o.Is("toc_loading", false, "css") {
		h.RegisterStyle("eztoc-exclude-toggle-css", "", nil, Version)
		h.Enqueue(false, "eztoc-exclude-toggle-css")
		h.InlineStyle("eztoc-exclude-toggle-css", `#ez-toc-container input[type="checkbox"]:checked + nav, .ez-toc-split-section input[type="checkbox"]:checked + nav, #ez-toc-widget-container input[type="checkbox"]:checked + nav {opacity: 0;max-height: 0;border: none;display: none;}`)
	}
}

// A handle enqueued before wp_enqueue_scripts registered it, as a block
// template's shortcodes run, is enqueued when it is registered, as
// WP_Dependencies keeps it in queued_before_register.
func (pl *Plugin) enqueue(script bool, handle string) {
	if pl.registered {
		pl.Host.Enqueue(script, handle)
		return
	}
	if pl.early == nil {
		pl.early = map[string]bool{}
	}
	pl.early[kind(script)+handle] = true
}

func kind(script bool) string {
	if script {
		return "script:"
	}
	return "style:"
}

func (pl *Plugin) registerScript(handle, src string, deps []string, version string, footer bool) {
	pl.Host.RegisterScript(handle, src, deps, version, footer)
	if pl.early[kind(true)+handle] {
		pl.Host.Enqueue(true, handle)
	}
}

func (pl *Plugin) registerStyle(handle, src, version string) {
	pl.Host.RegisterStyle(handle, src, nil, version)
	if pl.early[kind(false)+handle] {
		pl.Host.Enqueue(false, handle)
	}
}

// enqueueScript is enqueue_registered_script().
func (pl *Plugin) enqueueScript() {
	if !pl.Opts.Is("toc_loading", false, "js") {
		return
	}
	if pl.Opts.Has("smooth_scroll") {
		pl.enqueue(true, "eztoc-scroll-scriptjs")
	}
	pl.enqueue(true, "eztoc-js")
}

// enqueueStyle is enqueue_registered_style() and inline_main_counting_css().
func (pl *Plugin) enqueueStyle() {
	if pl.Opts.Has("exclude_css") || pl.Opts.Has("inline_css") {
		return
	}
	pl.enqueue(false, "eztoc")
	if !pl.registered {
		// wp_add_inline_style() of a handle not registered adds nothing.
		return
	}
	pl.Host.InlineStyle("eztoc", pl.InlineCSS())
	pl.Host.InlineStyle("eztoc", pl.CountingCSS())
}

// localize is localize_scripts().
func (pl *Plugin) localize() {
	h, o := pl.Host, pl.Opts
	id := h.TheID()
	vars := NewMap()
	vars.Set("smooth_scroll", o.Has("smooth_scroll"))
	hideMeta := LooseEqual(true, h.Meta(id, "_ez-toc-visibility_hide_by_default"))
	if o.Has("show_heading_text") && o.Has("visibility") {
		vars.Set("visibility_hide_by_default", o.Has("visibility_hide_by_default"))
		if hideMeta {
			vars.Set("visibility_hide_by_default", true)
			vars.Set("width", EscJS(pl.width()))
		}
	} else if o.Has("visibility") {
		vars.Set("visibility_hide_by_default", o.Has("visibility_hide_by_default"))
		if hideMeta {
			vars.Set("visibility_hide_by_default", true)
		}
	}
	var offset any
	if IsMobile(h) {
		offset = o.Get("mobile_smooth_scroll_offset", num(0))
	} else {
		offset = o.Get("smooth_scroll_offset", num(30))
	}
	vars.Set("scroll_offset", EscJS(Str(offset)))
	if o.Has("widget_affix_selector") {
		vars.Set("affixSelector", o.Get("widget_affix_selector", false))
	}
	if !o.Is("toc_loading", false, "css") {
		vars.Set("fallbackIcon", ToggleIcon(o, ""))
	}
	if o.Has("collapsable_sub_hd") {
		vars.Set("collapseSubHd", true)
	}
	if o.Has("ajax_load_more") {
		vars.Set("ajax_toggle", true)
	}
	if v, ok := vars.Get("visibility_hide_by_default"); ok && LooseEqual(v, true) {
		devices := o.Get("visibility_hide_by_device", strs("mobile", "desktop"))
		device := "desktop"
		if IsMobile(h) {
			device = "mobile"
		}
		shown := "0"
		if InArray(device, devices, false) {
			shown = "1"
		}
		vars.Set("visibility_hide_by_device", shown)
	}
	vars.Set("chamomile_theme_is_on", h.ThemeName() == "Chamomile")
	h.Localize("eztoc-js", "ezTOC", vars)

	scroll := NewMap()
	scroll.Set("scroll_offset", EscJS(Str(offset)))
	scroll.Set("add_request_uri", o.Has("add_request_uri"))
	scroll.Set("add_self_reference_link", o.Has("add_self_reference_link"))
	if o.Has("smooth_scroll") && o.Has("avoid_anch_jump") {
		scroll.Set("JumpJsLinks", true)
	}
	h.Localize("eztoc-scroll-scriptjs", "eztoc_smooth_local", scroll)

	if o.Has("sticky-toggle") {
		sticky := NewMap()
		closeOn := func(key string) bool {
			v := o.Get(key, num(0))
			return LooseEqual(v, 1) || LooseEqual(v, "1") || LooseEqual(v, true)
		}
		sticky.Set("close_on_link_click", (closeOn("sticky-toggle-close-on-mobile") && IsMobile(h)) || closeOn("sticky-toggle-close-on-desktop"))
		sticky.Set("device_target", pl.stickyDevice())
		sticky.Set("mobile_breakpoint", num(768))
		sticky.Set("tablet_max_breakpoint", num(1024))
		h.Localize("eztoc-sticky", "eztoc_sticky_local", sticky)
	}
}

// stickyDevice is eztoc_get_sticky_device_target().
func (pl *Plugin) stickyDevice() any {
	target := pl.Opts.Get("sticky_device_target", "")
	if sameValue(target, "Select") {
		target = ""
	}
	if sameValue(target, "desktop") && pl.Opts.Has("sticky_enable_on_tablet") {
		target = "desktop_tablet"
	}
	if !InArray(target, strs("", "desktop", "tablet", "mobile", "desktop_tablet", "desktop_mobile", "tablet_mobile"), true) {
		return ""
	}
	return target
}
