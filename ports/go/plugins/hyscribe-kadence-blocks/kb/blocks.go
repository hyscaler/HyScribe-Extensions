// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"regexp"
	"strings"
)

// Version is Kadence Blocks', the version of every asset it registers.
const Version = "3.9.5"

// Asset is a style or script the plugin registers, src a path under the
// plugin's folder, "" for a handle that only carries inline CSS.
type Asset struct {
	Script bool
	Handle string
	Src    string
	Deps   []string
	Inline string
}

// Def is one of Kadence's blocks: its stylesheet and script as
// render_scripts() enqueues them, and the parts of its render callback
// the port has, nil where it prints its saved markup.
type Def struct {
	Name   string
	Style  bool
	Script string
	CSS    func(c *CSS, a V, id, styleID string)
	// Scripts are render_scripts()'s enqueues past the block's own files.
	Scripts func(p *Page, a V)
	HTML    func(p *Page, a V, id, content string) string
}

// headingCSS is the inline style of the kadence-blocks-advancedheading
// handle, as PHP's heredocs read: the closing marker's indent removed.
const headingCSS = "\t.wp-block-kadence-advancedheading mark{background:transparent;border-style:solid;border-width:0}\n" +
	"\t.wp-block-kadence-advancedheading mark.kt-highlight{color:#f76a0c;}\n" +
	"\t.kb-adv-heading-icon{display: inline-flex;justify-content: center;align-items: center;}\n" +
	"\t.is-layout-constrained > .kb-advanced-heading-link {display: block;}"

const headingKadenceCSS = "\t.single-content .kadence-advanced-heading-wrapper h1,\n" +
	"\t.single-content .kadence-advanced-heading-wrapper h2,\n" +
	"\t.single-content .kadence-advanced-heading-wrapper h3,\n" +
	"\t.single-content .kadence-advanced-heading-wrapper h4,\n" +
	"\t.single-content .kadence-advanced-heading-wrapper h5,\n" +
	"\t.single-content .kadence-advanced-heading-wrapper h6 {margin: 1.5em 0 .5em;}\n" +
	"\t.single-content .kadence-advanced-heading-wrapper+* { margin-top:0;}"

// Localized is the wp_localize_script() register_scripts() makes of a
// script the port registers: its object's name and value, the top level
// scalars strings as WordPress makes them.
func (p *Page) Localized(handle string) (string, V, bool) {
	var object, raw string
	switch handle {
	case "kadence-blocks-parallax-js":
		object = "kadence_blocks_parallax"
		raw = `{"speed":` + EncodeJSON(p.Host.Filter("kadence_blocks_parallax_speed", F(-0.1))) + `}`
	case "kadence-blocks-splide-init":
		object = "kb_splide"
		raw = `{"i18n":{"prev":"Previous slide","next":"Next slide","first":"Go to first slide","last":"Go to last slide","slideX":"Go to slide %s","pageX":"Go to page %s","play":"Start autoplay","pause":"Pause autoplay","carousel":"carousel","slide":"slide","select":"Select a slide to show","slideLabel":"%s of %s"}}`
	case "kadence-blocks-header", "kadence-blocks-navigation":
		object = "kadenceHeaderConfig"
		if handle == "kadence-blocks-navigation" {
			object = "kadenceNavigationConfig"
		}
		offset := p.Host.Filter("kadence_scroll_to_id_additional_offset", I(0))
		raw = `{"screenReader":{"expand":"Child menu","expandOf":"Child menu of","collapse":"Child menu","collapseOf":"Child menu of"},"breakPoints":{"desktop":1024,"tablet":768},"scrollOffset":` + EncodeJSON(offset) + `}`
	case "kadence-blocks-show-more":
		object = "kbShowMore"
		raw = `{"contentCollapsed":"Content is collapsed.","contentContinues":"Content continues.","activateButton":"Activate the","buttonToReveal":"button to reveal the full content.","showMoreDefault":"Show More"}`
	default:
		return "", V{}, false
	}
	l10n, _ := DecodeJSON(raw)
	for i, v := range l10n.A.Vals {
		if v.K != Arr && v.K != Null {
			l10n.A.Vals[i] = S(v.String())
		}
	}
	return object, l10n, true
}

// scripts are the scripts the port enqueues, by handle.
var scripts = map[string]Asset{
	"kadence-blocks-accordion":          {Script: true, Src: "includes/assets/js/kt-accordion.min.js"},
	"kadence-blocks-tabs":               {Script: true, Src: "includes/assets/js/kt-tabs.min.js"},
	"kadence-blocks-search":             {Script: true, Src: "includes/assets/js/kb-search.min.js"},
	"kadence-blocks-show-more":          {Script: true, Src: "includes/assets/js/kb-show-more.min.js"},
	"kadence-countup":                   {Script: true, Src: "includes/assets/js/countUp.min.js"},
	"kadence-blocks-countup":            {Script: true, Src: "includes/assets/js/kb-countup.min.js", Deps: []string{"kadence-countup"}},
	"kadence-blocks-header":             {Script: true, Src: "includes/assets/js/kb-header-block.min.js"},
	"kadence-blocks-navigation":         {Script: true, Src: "includes/assets/js/kb-navigation-block.min.js"},
	"kadence-blocks-off-canvas-trigger": {Script: true, Src: "includes/assets/js/kb-off-canvas-trigger.min.js"},
	"kadence-blocks-tableofcontents":    {Script: true, Src: "includes/assets/js/kb-table-of-contents.min.js"},
	"kadence-blocks-typed-js":           {Script: true, Src: "includes/assets/js/typed.min.js"},
	"kadence-blocks-advancedheading":    {Script: true, Src: "includes/assets/js/kb-advanced-heading.min.js", Deps: []string{"kadence-blocks-typed-js"}},
	"kadence-blocks-popper":             {Script: true, Src: "includes/assets/js/popper.min.js"},
	"kadence-blocks-tippy":              {Script: true, Src: "includes/assets/js/kb-tippy.min.js", Deps: []string{"kadence-blocks-popper"}},
	"jarallax":                          {Script: true, Src: "includes/assets/js/jarallax.min.js"},
	"kadence-blocks-parallax-js":        {Script: true, Src: "includes/assets/js/kt-init-parallax.min.js", Deps: []string{"jarallax"}},
	"kad-splide":                        {Script: true, Src: "includes/assets/js/splide.min.js"},
	"kadence-blocks-splide-init":        {Script: true, Src: "includes/assets/js/kb-splide-init.min.js", Deps: []string{"kad-splide"}},
	"kadence-blocks-video-bg":           {Script: true, Src: "includes/assets/js/kb-init-html-bg-video.min.js"},
	"kadence-simplelightbox":            {Script: true, Src: "includes/assets/js/simplelightbox.min.js"},
	"kadence-blocks-videolight-js":      {Script: true, Src: "includes/assets/js/kb-init-video-popup.min.js", Deps: []string{"kadence-simplelightbox"}},
	"kadence-glightbox":                 {Script: true, Src: "includes/assets/js/glightbox.min.js"},
	"kadence-blocks-glight-video-init":  {Script: true, Src: "includes/assets/js/kb-glight-video-init.min.js", Deps: []string{"kadence-glightbox"}},
	"style:kadence-kb-splide":           {Src: "includes/assets/css/kadence-splide.min.css"},
	"style:kadence-blocks-splide":       {Src: "includes/assets/css/kb-blocks-splide.min.css", Deps: []string{"kadence-kb-splide"}},
	"style:kb-button-deprecated-styles": {Src: "includes/assets/css/kb-button-deprecated-style.min.css"},
	"style:kadence-simplelightbox-css":  {Src: "includes/assets/css/simplelightbox.min.css"},
	"style:kadence-glightbox":           {Src: "includes/assets/css/kb-glightbox.min.css"},
}

// Defs are Kadence's blocks by name. A script is named only where the
// port enqueues it: the scripts that read data a block's render callback
// prints (countdown, progress bars, forms, galleries, lottie) are not.
var Defs = map[string]*Def{}

func init() {
	for _, d := range []*Def{
		{Name: "accordion", Style: true, Script: "kadence-blocks-accordion"},
		{Name: "advancedbtn", Style: true, CSS: advancedbtnCSS},
		{Name: "advanced-form", Style: true},
		{Name: "advancedgallery", Style: true},
		{Name: "advancedheading", Style: true, CSS: headingCSSBuild, HTML: headingHTML},
		{Name: "column", Style: true, CSS: columnCSS, HTML: columnHTML},
		{Name: "countdown", Style: true},
		{Name: "countup"},
		{Name: "form", Style: true},
		{Name: "googlemaps"},
		{Name: "header", Style: true, Script: "kadence-blocks-header"},
		{Name: "icon", Style: true, CSS: iconCSS},
		{Name: "iconlist", Style: true, CSS: iconListCSS},
		{Name: "identity", Style: true},
		{Name: "image", Style: true},
		{Name: "infobox", Style: true},
		{Name: "listitem", CSS: listItemCSS, HTML: tooltipHTML},
		{Name: "lottie", Style: true},
		{Name: "navigation", Style: true, Script: "kadence-blocks-navigation"},
		{Name: "navigation-link"},
		{Name: "posts", Style: true},
		{Name: "progress-bar", Style: true},
		{Name: "rowlayout", Style: true, CSS: rowlayoutCSS, HTML: rowlayoutHTML, Scripts: rowScripts},
		{Name: "search", Style: true, Script: "kadence-blocks-search"},
		{Name: "show-more", Script: "kadence-blocks-show-more"},
		{Name: "singlebtn", CSS: singlebtnCSS, HTML: singlebtnHTML, Scripts: singlebtnScripts},
		{Name: "single-icon", CSS: singleIconCSS, HTML: tooltipHTML},
		{Name: "spacer", Style: true, CSS: spacerCSS},
		{Name: "table", Style: true},
		{Name: "data"},
		{Name: "tableofcontents", Style: true},
		{Name: "row"},
		{Name: "tabs", Style: true, Script: "kadence-blocks-tabs"},
		{Name: "testimonial"},
		{Name: "testimonials", Style: true},
		{Name: "vector", Style: true},
		{Name: "videopopup", Style: true},
		{Name: "header-column"},
		{Name: "header-container-desktop"},
		{Name: "header-container-tablet"},
		{Name: "header-row"},
		{Name: "header-section"},
		{Name: "off-canvas"},
		{Name: "off-canvas-trigger", Script: "kadence-blocks-off-canvas-trigger"},
	} {
		Defs[d.Name] = d
	}
	Defs["countup"].Script = "kadence-blocks-countup"
}

// mergedDefaults are the blocks whose attributes merge with their defaults.
var mergedDefaults = map[string]bool{
	"navigation": true, "navigation-link": true, "header": true, "navigation-list": true, "singlebtn": true,
	"header-row": true, "off-canvas-trigger": true, "off-canvas": true, "header-column": true, "search": true,
	"identity": true, "table": true, "vector": true, "select": true, "email": true, "text": true, "textarea": true,
	"number": true, "date": true, "time": true, "radio": true, "checkbox": true, "file": true, "telephone": true,
	"accept": true, "captcha": true, "submit": true, "single-icon": true,
}

var cptBlocks = map[string]bool{"navigation": true, "header": true, "advanced-form": true}

// StyleAsset is the stylesheet of a block, as render_scripts() registers it.
func (p *Page) StyleAsset(name string) Asset {
	if name == "advancedheading" {
		css := headingCSS + ".wp-block-kadence-advancedheading.has-background{padding: 0;}"
		if p.Host.KadenceTheme() {
			css += headingKadenceCSS
		}
		css += ".kb-screen-reader-text{position:absolute;width:1px;height:1px;padding:0;margin:-1px;overflow:hidden;clip:rect(0,0,0,0);}"
		return Asset{Handle: "kadence-blocks-advancedheading", Inline: css}
	}
	return Asset{Handle: "kadence-blocks-" + name, Src: "dist/style-blocks-" + name + ".css"}
}

// EnqueueScript is enqueue_script() of a handle the port registers; its
// dependencies are only registered (Dependencies).
func (p *Page) EnqueueScript(handle string) {
	a, ok := scripts[handle]
	if !ok {
		return
	}
	if p.enqueued["script:"+handle] {
		return
	}
	p.enqueued["script:"+handle] = true
	a.Handle = handle
	p.Host.Enqueue(a)
}

// Dependencies are the assets an asset depends on, theirs first, for the
// host to register before it.
func Dependencies(a Asset) []Asset {
	var out []Asset
	for _, handle := range a.Deps {
		key := handle
		if !a.Script {
			key = "style:" + handle
		}
		if dep, ok := scripts[key]; ok {
			dep.Handle = handle
			out = append(append(out, Dependencies(dep)...), dep)
		}
	}
	return out
}

func (p *Page) renderScripts(d *Def, a V) {
	if d.Style && !p.enqueued["style:"+d.Name] {
		p.enqueued["style:"+d.Name] = true
		p.Host.Enqueue(p.StyleAsset(d.Name))
	}
	if d.Script != "" {
		p.EnqueueScript(d.Script)
	}
	if d.Scripts != nil {
		d.Scripts(p, a)
	}
}

var uniqueIDJunk = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// SanitizeUniqueID is sanitize_unique_id().
func SanitizeUniqueID(id V) string {
	return uniqueIDJunk.ReplaceAllString(strings.ReplaceAll(id.String(), "/", "-"), "")
}

func uniqueID(d *Def, attrs V) string {
	id := ""
	if cptBlocks[d.Name] && Truthy(attrs.Get("id")) {
		id = attrs.Get("id").String() + "-cpt-id"
	}
	if id == "" && Truthy(attrs.Get("uniqueID")) {
		id = attrs.Get("uniqueID").String()
	}
	if !Truthy(S(id)) {
		return ""
	}
	return SanitizeUniqueID(S(id))
}

// siteStyleBlocks are the blocks the site styles overlay filters.
var siteStyleBlocks = map[string]bool{
	"advancedbtn": true, "singlebtn": true, "icon": true, "single-icon": true, "spacer": true, "show-more": true,
	"column": true, "rowlayout": true, "countup": true, "infobox": true, "countdown": true, "table": true,
	"posts": true, "progress-bar": true, "testimonials": true, "testimonial": true, "tableofcontents": true,
	"advancedheading": true,
}

// attributesFilter is kadence_blocks_<block>_render_block_attributes, the
// head walk's hook keeping the block's hyphens.
func (p *Page) attributesFilter(d *Def, attrs V, head bool) V {
	slug := strings.ReplaceAll(d.Name, "-", "_")
	if head {
		slug = d.Name
	}
	out := p.Host.Filter("kadence_blocks_"+slug+"_render_block_attributes", attrs)
	if !siteStyleBlocks[d.Name] {
		return out
	}
	return withoutSiteCopies(p, d.Name, out)
}

// withoutSiteCopies is the Site Styles overlay outside the Kadence
// theme's full site editing: the values a block copied from the site's
// styles go back to their defaults.
func withoutSiteCopies(p *Page, block string, attrs V) V {
	if attrs.K != Arr {
		return attrs
	}
	copies := attrs.Get("metadata").Get("kbSiteCopies")
	if copies.K != Arr || copies.Len() == 0 {
		return attrs
	}
	defaults := p.registeredFor(block)
	attrs = attrs.Copy()
	for i, name := range copies.A.Keys {
		paths := copies.A.Vals[i]
		if _, isInt := intKey(name); isInt || !attrs.Exists(name) || paths.K != Arr {
			continue
		}
		for _, path := range paths.Values() {
			if path.K != Arr {
				continue
			}
			if path.Len() > 0 {
				attrs.Set(name, defaultLeaf(attrs.Get(name), path.Values(), defaults.Get(name), defaults.Get(name).K == Arr))
				continue
			}
			if defaults.Exists(name) {
				attrs.Set(name, defaults.Get(name))
				continue
			}
			attrs.Unset(name)
			break
		}
	}
	return attrs
}

func defaultLeaf(value V, path []V, def V, hasDefault bool) V {
	if value.K != Arr || (path[0].K != Int && path[0].K != Str) || !value.Exists(path[0].String()) {
		return value
	}
	key := path[0].String()
	has := hasDefault && def.K == Arr && def.Exists(key)
	value = value.Copy()
	if len(path) > 1 {
		var sub V
		if has {
			sub = def.Get(key)
		}
		value.Set(key, defaultLeaf(value.Get(key), path[1:], sub, sub.K == Arr))
		return value
	}
	if has {
		value.Set(key, def.Get(key))
	} else {
		value.Set(key, S(""))
	}
	return value
}

// registeredFor is Supported_Blocks::registered_defaults(): every
// default the block's attributes declare.
func (p *Page) registeredFor(block string) V {
	schema := p.schema(block)
	out := NewArray()
	for i, k := range keysOf(schema) {
		if s := schema.A.Vals[i]; s.Exists("default") {
			out.Set(k, s.Get("default"))
		}
	}
	return out
}

// HeadData is output_head_data() of one block of the head walk.
func (p *Page) HeadData(d *Def, b *Block) {
	p.useTheme()
	if b.Attrs.K != Arr {
		return
	}
	attrs := b.Attrs.Copy()
	if Truthy(attrs.Get("uniqueID")) {
		attrs.Set("uniqueID", S(SanitizeUniqueID(attrs.Get("uniqueID"))))
	}
	id := uniqueID(d, attrs)
	if id == "" {
		return
	}
	if mergedDefaults[d.Name] {
		attrs = p.MergeDefaults(d.Name, attrs)
	}
	p.renderScripts(d, attrs)
	if d.CSS == nil || p.Styles.has("kb-"+d.Name+id) || !p.filterBool("kadence_blocks_render_head_css", true, S(d.Name), attrs) {
		return
	}
	attrs = p.attributesFilter(d, attrs, true)
	d.CSS(p.css, attrs, id, id)
	p.css.Output()
}

// Render is render_css(), the render callback of every block, over the
// markup the block's saved content rendered to: what the block prints.
func (p *Page) Render(d *Def, raw V, content string) string {
	p.useTheme()
	attrs := p.WithDefaults(d.Name, raw)
	p.renderScripts(d, attrs)
	if Truthy(attrs.Get("uniqueID")) {
		attrs.Set("uniqueID", S(SanitizeUniqueID(attrs.Get("uniqueID"))))
	}
	id := uniqueID(d, attrs)
	if id == "" {
		return content
	}
	styleID := p.filterString("kadence_blocks_build_render_unique_id", id, S(d.Name), attrs)
	if mergedDefaults[d.Name] {
		attrs = p.MergeDefaults(d.Name, attrs)
	}
	attrs = p.attributesFilter(d, attrs, false)
	if d.HTML != nil {
		content = d.HTML(p, attrs, id, content)
	}
	content = setPalette(d.Name, attrs, content)
	content = setPresetClass(d.Name, attrs, content)
	if d.CSS == nil {
		return content
	}
	block := p.Host.BlockTheme()
	key := "kb-" + d.Name + styleID
	inline := func() bool {
		return !p.Host.Feed() && p.filterBool("kadence_blocks_render_inline_css", true, S(d.Name), S(id))
	}
	if !p.Styles.has(key) && inline() {
		d.CSS(p.css, attrs, id, styleID)
		css := p.css.Output()
		if css != "" && !block {
			content = p.inlineStyles(d, styleID, css, content)
		}
	} else if !block && !p.HeadStyles.has(key) && inline() {
		d.CSS(p.css, attrs, id, styleID)
		if css := p.css.Output(); css != "" {
			content = p.inlineStyles(d, styleID, css, content)
		}
	}
	return content
}

// inlineStyles is do_inline_styles(): the block's CSS before its markup,
// or in the footer where the filter asks, as no ported block does itself.
func (p *Page) inlineStyles(d *Def, styleID, css, content string) string {
	if p.filterBool("kadence_blocks_render_styles_footer", false) {
		p.Footer = append(p.Footer, Asset{Handle: "kb-" + d.Name + styleID, Inline: css})
		return content
	}
	return "<style>" + css + "</style>" + content
}
