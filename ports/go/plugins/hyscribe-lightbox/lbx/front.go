// SPDX-License-Identifier: GPL-3.0-only

package lbx

import "strings"

// The front end: easyFancyBox::extend() on init, the chosen lightbox's
// prepare_scripts_styles() and easyFancyBox::enqueue_scripts() on
// wp_enqueue_scripts.

// Versions of the bundled scripts, the plugin's constants.
const (
	Version           = "2.3.27"
	mousewheelVersion = "3.1.13"
	easingVersion     = "1.4.1"
	metadataVersion   = "2.22.1"
)

var fancyboxVersions = map[string]string{"legacy": "1.3.28", "classic": "1.5.4", "fancyBox2": "2.2.0"}

// Asset is a wp_register_script() or wp_enqueue_style() call: Src a path
// inside the package's public/, Ver nil for WordPress's version (PHP's
// false) and "" for none (null).
type Asset struct {
	Style       bool
	Handle      string
	Src         string
	Deps        []string
	Ver         *string
	Footer      bool
	Media       string
	After       []string
	L10nName    string // wp_localize_script()'s object name, "" for none
	L10n        string // and the object, as JSON
	Conditional string
	Queued      bool
}

// Print is what one of the plugin's own wp_head or wp_footer callbacks
// prints, the way the original prints its inline code with
// fancybox_pre45Compat.
type Print struct {
	Footer   bool
	Priority int64
	HTML     string
}

// Plan is what a page view gets: the assets in the order PHP registers
// them, the queue in its order, and what wp_head and wp_footer print.
type Plan struct {
	Assets []*Asset
	Queue  []string
	Prints []Print
}

// Filters runs apply_filters() of the plugin's own hooks over the other
// extensions' callbacks, with mine, when set, the plugin's own callback at
// its place in the chain (priority 10).
type Filters interface {
	Filter(hook string, v Value, mine func(Value) Value) Value
}

// Site is what the front end reads of the request.
type Site struct {
	Opts      Opts
	PluginURL string // plugins_url( '/', the plugin's file ), ending in /
	Debug     bool   // WP_DEBUG
	Time      int64  // time(), for WP_DEBUG's versions
	Filters   Filters
}

func (s *Site) filter(hook string, v Value) Value {
	if s.Filters == nil {
		return v
	}
	return s.Filters.Filter(hook, v, nil)
}

func (s *Site) filterText(hook, v string) string { return s.filter(hook, Str(v)).String() }

// front is the request's easyFancyBox state.
type front struct {
	site          *Site
	options       *Array
	version       string
	add           bool
	styles        []*Asset
	scripts       []*Asset
	inlineStyles  []inline
	inlineScripts []inline
	styleURL      string
	styleIEURL    string
	scriptURL     string
	inlineScript  string
	inlineStyle   string
	inlineStyleIE string
	easingURL     string
	mousewheelURL string
	metadataURL   string
	onreadyAuto   bool
	priority      int64
	media, thumbs *bool
}

type inline struct {
	handle string
	data   string
}

// addScripts is easyFancyBox::$add_scripts as extend() sets it: whether a
// media type is enabled ('1' as stored).
func addScripts(o Opts, options *Array) bool {
	for _, v := range Path(ArrV(options), "Global", "options", "Enable", "options").A.Values() {
		if !Isset(v, "id") {
			continue
		}
		if got := o.Get(Path(v, "id").String(), Path(v, "default")); got.K == String && got.S == "1" {
			return true
		}
	}
	return false
}

// Priority is easyFancyBox::priority(): fancybox_scriptPriority when it is
// numeric, else 10.
func Priority(o Opts) int64 {
	p := o.GetNoDefault("fancybox_scriptPriority")
	if IsNumeric(p) {
		return Intval(p)
	}
	return 10
}

// Front is the plugin's front end for a page view.
func Front(s *Site) Plan {
	f := &front{site: s, priority: Priority(s.Opts)}
	f.version = s.Opts.GetText("fancybox_scriptVersion", "classic").String()
	f.options = Tree(s.Opts)
	f.add = addScripts(s.Opts, f.options)
	switch f.version {
	case "legacy":
		f.prepareLegacy()
	case "fancyBox2":
		f.options = RenameFB2(f.options)
		f.prepareFB2()
	case "classic":
		f.prepareClassic()
	}
	return f.enqueue()
}

func (f *front) ver() *string {
	if f.site.Debug {
		return sp(IntV(f.site.Time).String())
	}
	return nil
}

func (f *front) min() string {
	if f.site.Debug {
		return ""
	}
	return ".min"
}

func (f *front) dep() []string {
	if f.site.Opts.Get("fancybox_nojQuery", Value{K: Bool}).Truthy() {
		return []string{"fancybox-purify"}
	}
	return []string{"fancybox-purify", "jquery"}
}

func (f *front) footer() bool {
	return !f.site.Opts.Get("fancybox_noFooter", Value{K: Bool}).Truthy()
}

func (f *front) pre45() bool {
	return f.site.Opts.Get("fancybox_pre45Compat", Value{K: Bool}).Truthy()
}

func sp(s string) *string { return &s }

// enqueue is easyFancyBox::enqueue_scripts().
func (f *front) enqueue() Plan {
	var p Plan
	if !f.add {
		return p
	}
	ver, footer, dep := f.ver(), f.footer(), f.dep()
	register := func(a *Asset) *Asset {
		for _, b := range p.Assets {
			if b.Style == a.Style && b.Handle == a.Handle {
				// wp_register_*() keeps the first registration.
				return b
			}
		}
		p.Assets = append(p.Assets, a)
		return a
	}
	queue := func(a *Asset) {
		if a.Src == "" {
			// wp_enqueue_*() registers nothing without a file, and
			// enqueues no handle that is not registered.
			return
		}
		a = register(a)
		kind := "script:"
		if a.Style {
			kind = "style:"
		}
		for _, q := range p.Queue {
			if q == kind+a.Handle {
				return
			}
		}
		a.Queued = true
		p.Queue = append(p.Queue, kind+a.Handle)
	}
	find := func(style bool, handle string) *Asset {
		for _, a := range p.Assets {
			if a.Style == style && a.Handle == handle {
				return a
			}
		}
		return nil
	}
	register(&Asset{Handle: "fancybox-purify", Src: "vendor/purify.min.js", Deps: []string{}, Ver: ver, Footer: footer})

	if len(f.styles) > 0 {
		for _, a := range f.styles {
			queue(a)
		}
	} else {
		queue(&Asset{Style: true, Handle: "fancybox", Src: f.styleURL, Deps: []string{}, Ver: ver, Media: "screen"})
		if f.inlineStyleIE != "" {
			queue(&Asset{Style: true, Handle: "fancybox-ie", Src: f.styleIEURL, Deps: []string{}, Ver: sp(""), Media: "screen", Conditional: "lt IE 9"})
		}
	}
	if len(f.scripts) > 0 {
		for _, a := range f.scripts {
			queue(a)
		}
	} else {
		queue(&Asset{Handle: "jquery-fancybox", Src: f.scriptURL, Deps: dep, Ver: ver, Footer: footer})
		if f.metadataURL != "" {
			queue(&Asset{Handle: "jquery-metadata", Src: f.metadataURL, Deps: dep, Ver: sp(metadataVersion), Footer: footer})
		}
	}
	// jquery-effects-core and jquery-ui-mouse, which would make these two
	// unneeded, are core scripts no extension queues before this.
	if f.easingURL != "" {
		queue(&Asset{Handle: "jquery-easing", Src: f.easingURL, Deps: dep, Ver: sp(easingVersion), Footer: footer})
	}
	if f.mousewheelURL != "" {
		queue(&Asset{Handle: "jquery-mousewheel", Src: f.mousewheelURL, Deps: dep, Ver: sp(mousewheelVersion), Footer: footer})
	}

	pre45 := f.pre45()
	headPrint := func(html string, priority int64) {
		p.Prints = append(p.Prints, Print{Priority: priority, HTML: html})
	}
	if len(f.inlineStyles) > 0 {
		for _, in := range f.inlineStyles {
			if !pre45 {
				// wp_add_inline_style() adds no empty code.
				if a := find(true, in.handle); a != nil && in.data != "" {
					a.After = append(a.After, in.data)
				}
			} else {
				headPrint(`<style id="fancybox-inline-css" type="text/css">`+in.data+`</style>`, f.priority)
			}
		}
	} else if !pre45 {
		if f.inlineStyle != "" {
			if a := find(true, "fancybox"); a != nil {
				a.After = append(a.After, f.inlineStyle)
			}
		}
		if f.inlineStyleIE != "" {
			if a := find(true, "fancybox-ie"); a != nil {
				a.After = append(a.After, f.inlineStyleIE)
			}
		}
	} else {
		if f.inlineStyle != "" {
			headPrint(`<style id="fancybox-inline-css" type="text/css">`+f.inlineStyle+`</style>`, f.priority)
		}
		if f.inlineStyleIE != "" {
			headPrint(`<!--[if lt IE 9]><style id="fancybox-inline-css-ie" type="text/css">`+f.inlineStyleIE+`</style><![endif]-->`, f.priority)
		}
	}

	scriptPrint := func(html string, priority int64) {
		p.Prints = append(p.Prints, Print{Footer: footer, Priority: priority, HTML: `<script type="text/javascript">` + html + `</script>`})
	}
	if len(f.inlineScripts) > 0 {
		for _, in := range f.inlineScripts {
			if !pre45 {
				if a := find(false, in.handle); a != nil && in.data != "" {
					a.After = append(a.After, in.data)
				}
			} else {
				scriptPrint(in.data, f.priority)
			}
		}
	} else if f.inlineScript != "" {
		if !pre45 {
			if a := find(false, "jquery-fancybox"); a != nil {
				a.After = append(a.After, f.inlineScript)
			}
		} else {
			scriptPrint(f.inlineScript, f.priority)
		}
	}

	for _, handle := range []string{"jquery-fancybox", "jquery-fancybox-buttons"} {
		if a := find(false, handle); a != nil {
			a.L10nName, a.L10n = "efb_i18n", `{"close":"Close","next":"Next","prev":"Previous","startSlideshow":"Start slideshow","toggleSize":"Toggle size"}`
		}
	}
	return p
}

// pluginURL is easyFancyBox::$plugin_url.
func (f *front) pluginURL() string { return f.site.PluginURL }

// selectors are the gallery containers of NextGEN and Jetpack the
// original adds to the default ones.
const nextgenSelectors = ".ngg-galleryoverview,.ngg-imagebrowser,.nextgen_pro_blog_gallery,.nextgen_pro_film,.nextgen_pro_horizontal_filmstrip,.ngg-pro-masonry-wrapper,.ngg-pro-mosaic-container,.nextgen_pro_sidescroll,.nextgen_pro_slideshow,.nextgen_pro_thumbnail_grid,.tiled-gallery"

// opt is get_option( $id, $default ) of an option of the tree, PHP's
// warnings for a missing key answered with null as PHP does.
func (f *front) opt(v Value) Value {
	return f.site.Opts.Get(Path(v, "id").String(), Path(v, "default"))
}

// exclude is the line that marks the excluded selectors, "" for none.
func (f *front) exclude() string {
	def := Path(ArrV(f.options), "Global", "options", "Miscellaneous", "options", "autoExclude", "default")
	ex := f.site.Opts.Get("fancybox_autoExclude", def)
	if !ex.Truthy() {
		return ""
	}
	list := NewArray()
	for _, part := range strings.Split(ex.String(), ",") {
		list.Append(Str(part))
	}
	enc, ok := EncodeJSON(ArrV(list))
	if !ok {
		// wp_json_encode() of text that is not UTF-8 is false.
		return ""
	}
	return "jQuery(" + enc + ".join(',')).addClass('nofancybox');"
}

// detect is the auto-detection routine of one media type, the same in
// the three lightboxes but for the attribute that groups a gallery.
func (f *front) detect(key string, value Value, rel string) string {
	var b strings.Builder
	options := Path(value, "options")
	autoAttribute := Value{K: String}
	if Isset(options, "autoAttribute") {
		autoAttribute = f.opt(Path(options, "autoAttribute"))
	}
	if Empty(autoAttribute) {
		return ""
	}
	selector := Path(options, "autoAttribute", "selector").String()
	class := Path(options, "class", "default").String()
	if IsNumeric(autoAttribute) {
		b.WriteString("\njQuery(" + selector + ").not('.nofancybox,li.nofancybox>a').addClass('" + class + "');")
		return b.String()
	}
	limit := f.opt(Path(options, "autoAttributeLimit"))
	if key == "IMG" && (limit.K == String && (limit.S == "all" || limit.S == "")) {
		b.WriteString("\n\t\t\t\t\t\tvar unlinkedImageBlocks=jQuery(\".wp-block-image > img:not(.nofancybox,figure.nofancybox>img)\");\n\t\t\t\t\t\tunlinkedImageBlocks.wrap(function() {\n\t\t\t\t\t\t\tvar href = jQuery( this ).attr( \"src\" );\n\t\t\t\t\t\t\treturn jQuery( \"<a></a>\" ).attr( \"href\", href );\n\t\t\t\t\t\t});")
	}
	b.WriteString("\nvar fb_" + key + "_select=jQuery('")
	more := 0
	for _, t := range strings.Split(strings.ReplaceAll(autoAttribute.String(), " ", ","), ",") {
		if !Str(t).Truthy() {
			continue
		}
		switch t {
		case "jpg", "jpeg", "png", "webp", "gif":
			t = "." + t
		}
		if more > 0 {
			b.WriteByte(',')
		}
		b.WriteString("a[" + selector + "\"" + t + "\" i]:not(.nofancybox,li.nofancybox>a,figure.nofancybox>a),area[" + selector + "\"" + t + "\" i]:not(.nofancybox)")
		more++
	}
	b.WriteString("');")

	defaultSelector := Path(options, "autoSelector", "default").String() + "," + nextgenSelectors
	custom := f.opt(Path(options, "autoSelector"))
	pick := func() string {
		if custom.K == String && custom.S == "" {
			return defaultSelector
		}
		return custom.String()
	}
	gallery := f.opt(Path(options, "autoGallery"))
	sections := "\nvar fb_" + key + "_sections=jQuery('"
	each := "fb_" + key + "_sections.each(function(){jQuery(this).find(fb_" + key + "_select)"
	index := ".attr('" + rel + "','gallery-'+fb_" + key + "_sections.index(this));});"
	all := ".attr('" + rel + "','gallery')"
	if limit.K == String && (limit.S == "1" || limit.S == "sections") {
		b.WriteString(sections + pick() + "');\n" + each + ".addClass('" + class + "')")
		switch {
		case LooseEq(gallery, "") || LooseEq(gallery, "disabled"):
			b.WriteString(";});")
		case LooseEq(gallery, "1") || LooseEq(gallery, "galleries") || LooseEq(gallery, "custom"):
			b.WriteString(index)
		case LooseEq(gallery, "2") || LooseEq(gallery, "all"):
			b.WriteString(all + ";});")
		default:
			b.WriteString(index)
		}
		return b.String()
	}
	b.WriteString("\nfb_" + key + "_select.addClass('" + class + "')")
	switch {
	case LooseEq(gallery, "") || LooseEq(gallery, "disabled"):
		b.WriteString(";")
	case LooseEq(gallery, "1") || LooseEq(gallery, "galleries"):
		b.WriteString(";" + sections + defaultSelector + "');\n" + each + index)
	case LooseEq(gallery, "custom"):
		b.WriteString(";" + sections + pick() + "');\n" + each + index)
	case LooseEq(gallery, "2") || LooseEq(gallery, "all"):
		b.WriteString(all + ";")
	default:
		b.WriteString(";" + sections + defaultSelector + "');\n" + each + index)
	}
	return b.String()
}

// enabled is whether a media type of the tree is on: a section of
// Global's Enable with an id whose option is set.
func (f *front) enabled(key string, value Value) bool {
	if Isset(value, "hide") {
		return false
	}
	enable := Path(ArrV(f.options), "Global", "options", "Enable", "options", key)
	if !Isset(enable, "id") {
		return false
	}
	return f.opt(enable).Truthy()
}

// autoClick is the script of the fancybox_autoClick choice.
func (f *front) autoClick(autoClick Value, delay, trigger string) string {
	start := "\nvar easy_fancybox_auto=function(){setTimeout(function(){"
	end := "}," + delay + ");};"
	switch {
	case LooseEq(autoClick, "none"):
		return ""
	case LooseEq(autoClick, "link"):
		f.onreadyAuto = true
		return start + "jQuery('a#fancybox-auto,#fancybox-auto>a').first().trigger('click')" + end
	case LooseEq(autoClick, "hash"):
		f.onreadyAuto = true
		return start + "if(location.hash){jQuery(location.hash).trigger('click');}" + end
	case LooseEq(autoClick, "first"):
		f.onreadyAuto = true
		return start + "jQuery('a[class|=\"fancybox\"]').filter(':first').trigger('click')" + end
	case Str(trigger).Truthy():
		f.onreadyAuto = true
		return start + "jQuery('a[class*=\"" + trigger + "\"]').filter(':first').trigger('click')" + end
	}
	return ""
}

// onready is the plugin's own easy_fancybox_inline_script callback of the
// legacy and classic lightboxes, onready_callback().
func (f *front) onready(content string) string {
	content += "jQuery(easy_fancybox_handler);jQuery(document).on('post-load',easy_fancybox_handler);\n"
	if f.onreadyAuto {
		content += f.site.filterText("easy_fancybox_onready_auto", "jQuery(easy_fancybox_auto);")
	}
	return content
}
