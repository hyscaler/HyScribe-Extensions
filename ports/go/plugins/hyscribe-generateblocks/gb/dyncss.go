// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"strconv"
	"strings"
)

// The v2 blocks whose CSS is their css attribute, and the legacy blocks
// whose CSS get_css_data() builds, by short name.
var (
	v2Blocks     = []string{"text", "element", "media", "shape", "query", "looper", "query-page-numbers", "loop-item"}
	legacyBlocks = []string{"grid", "container", "button-container", "button", "headline", "image"}
)

func isV2(name string) bool     { return contains(v2Blocks, name) }
func isLegacy(name string) bool { return contains(legacyBlocks, name) }

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// BlockData is generateblocks_get_block_data(): the attributes of the
// plugin's blocks by short name, keys in the order they first appear.
func (e *Env) BlockData(blocks []*Block) V {
	return e.blockData(blocks, NewArray(), 0)
}

func (e *Env) blockData(blocks []*Block, data V, depth int) V {
	for _, b := range blocks {
		if b.Name == "" {
			continue
		}
		attrs := b.Attrs.Copy()
		short := strings.TrimPrefix(b.Name, "generateblocks/")
		switch b.Name {
		case "generateblocks/grid":
			push(data, "grid", attrs)
			depth++
			data.Set("tempGridId-"+strconv.Itoa(depth), attrs.Get("uniqueId"))
		case "generateblocks/container":
			if attrs.Isset("isGrid") && Truthy(attrs.Get("isGrid")) && data.Isset("tempGridId-"+strconv.Itoa(depth)) {
				attrs.Set("gridId", data.Get("tempGridId-"+strconv.Itoa(depth)))
			}
			push(data, short, attrs)
		case "generateblocks/headline":
			if strings.HasPrefix(trimPHP(b.InnerHTML), `<div class="gb-headline-wrapper`) {
				attrs.Set("hasWrapper", B(true))
			}
			push(data, short, attrs)
		case "generateblocks/button":
			if !attrs.Isset("hasUrl") && strings.HasPrefix(trimPHP(b.InnerHTML), "<a") {
				attrs.Set("hasUrl", B(true))
			}
			push(data, short, attrs)
		case "generateblocks/button-container", "generateblocks/image", "generateblocks/text", "generateblocks/element",
			"generateblocks/shape", "generateblocks/media", "generateblocks/query", "generateblocks/looper",
			"generateblocks/loop-item", "generateblocks/query-page-numbers":
			push(data, short, attrs)
		}
		// The block with its inner blocks is made only for a callback: on a
		// long page its copies would fill the component's memory.
		if e.Host.Hooked("generateblocks_modify_block_data") {
			withAttrs := b.PHP()
			withAttrs.Set("attrs", attrs)
			data = e.Host.Apply("generateblocks_modify_block_data", data, withAttrs)
		}
		if b.Name == "core/block" && b.Attrs.K == Arr && b.Attrs.Isset("ref") {
			ref := b.Attrs.Get("ref")
			if !inArrayLoose(ref, data.Get("reusableBlockIds")) {
				if p, ok := e.Host.Post(ref.Int()); ok && p.Type == "wp_block" && p.Status == "publish" {
					if parsed := ParseBlocks(p.Content); len(parsed) > 0 {
						push(data, "reusableBlockIds", ref)
						data = e.blockData(parsed, data, 0)
					}
				}
			}
		}
		data = e.inner(b, data, depth)
	}
	return data
}

func (e *Env) inner(b *Block, data V, depth int) V {
	if len(b.Inner) > 0 {
		return e.blockData(b.Inner, data, depth)
	}
	return data
}

func push(data V, key string, v V) {
	list := data.Get(key)
	if list.K != Arr {
		list = NewArray()
		data.Set(key, list)
	}
	list.Push(v)
}

func inArrayLoose(needle, hay V) bool {
	for _, x := range hay.Values() {
		if Loose(x, needle) {
			return true
		}
	}
	return false
}

// trimPHP is PHP's trim().
func trimPHP(s string) string { return strings.Trim(s, " \t\n\r\x00\x0b") }

// v2CSS is GenerateBlocks_Block::get_css(): the filtered css attribute,
// its block's id stored.
func (e *Env) v2CSS(short string, attrs V) string {
	id := attrs.Get("uniqueId")
	if !Truthy(id) {
		return ""
	}
	e.storeID(short, id.String())
	css := attrs.Get("css")
	if css.K == Null {
		css = S("")
	}
	return e.Host.Apply("generateblocks_block_css", css,
		Map("attributes", attrs, "block_name", "generateblocks/"+short)).String()
}

// DynamicCSS is generateblocks_get_dynamic_css() of parsed content: the CSS
// of the blocks whose ids were not stored yet, added to the page's.
func (e *Env) DynamicCSS(blocks []*Block) {
	data := e.BlockData(blocks)
	if data.Len() == 0 {
		return
	}
	for i, name := range data.A.Keys {
		if !isV2(name) && !isLegacy(name) {
			continue
		}
		for _, attrs := range data.A.Vals[i].Values() {
			id := attrs.Get("uniqueId")
			if !Truthy(id) {
				continue
			}
			e.Host.Do("generateblocks_process_block_css", Map("block_short_name", name, "attributes", attrs,
				"current_filter", e.Host.Current()))
			if e.idExists(name, id.String()) {
				continue
			}
			if isV2(name) {
				e.output = append(e.output, StripAllTags(StripAllTags(e.v2CSS(name, attrs))))
				continue
			}
			e.data.Group(e.LegacyCSS(name, attrs))
		}
	}
}

// MaybeAddBlockCSS is generateblocks_maybe_add_block_css() when the block of
// that short name renders: its CSS goes to the page's, or, once wp_head has
// run, into a <style> before its content.
func (e *Env) MaybeAddBlockCSS(content, short string, attrs V, didHead bool) string {
	// The list of the block ids so far is made only for a callback.
	override := e.Host.Hooked("generateblocks_do_inline_styles") && Truthy(e.Host.Apply("generateblocks_do_inline_styles",
		B(false), Map("content", content, "data", Map("attributes", attrs, "block_ids", ids(e.ids[short])))))
	if isLegacy(short) {
		id := attrs.Get("uniqueId")
		if !attrs.Isset("uniqueId") || e.idExists(short, id.String()) && !override {
			return content
		}
		if attrs.Isset("query") || !e.canProcess(didHead) && !override {
			return content
		}
		sheets := e.LegacyCSS(short, attrs)
		if didHead || override {
			var d Data
			d.Group(sheets)
			if css := d.Compiled(e.mediaQueries()); css != "" {
				content = "<style>" + StripAllTags(css) + "</style>" + content
			}
			return content
		}
		e.data.Group(sheets)
		return content
	}
	id := attrs.Get("uniqueId")
	if !Truthy(id) {
		return content
	}
	if e.idExists(short, id.String()) && !override || !e.canProcess(didHead) && !override {
		return content
	}
	css := e.v2CSS(short, attrs)
	if css == "" || css == "0" {
		return content
	}
	if didHead || override {
		return "<style>" + StripAllTags(css) + "</style>" + content
	}
	e.output = append(e.output, strings.Clone(StripAllTags(css)))
	return content
}

func ids(list []string) V {
	out := NewArray()
	for _, s := range list {
		out.Push(S(s))
	}
	return out
}

// canProcess is GenerateBlocks_Inline_CSS::can_process_block_css(): the
// host does not say whether the theme is a block theme, so a block that
// renders before wp_head is taken to be in a block template.
func (e *Env) canProcess(didHead bool) bool { return e.started || !didHead }

func (e *Env) mediaQueries() map[string]string {
	q := NewArray()
	for _, k := range []string{"desktop", "desktop_tablet", "tablet_only", "tablet", "mobile"} {
		q.Set(k, S(MediaQueries[k]))
	}
	q = e.Host.Apply("generateblocks_media_query", q)
	out := map[string]string{}
	for i, k := range keysOf(q) {
		out[k] = q.A.Vals[i].String()
	}
	return out
}

// generalCSS is generateblocks_add_general_css().
const generalCSS = ".gb-container .wp-block-image img{vertical-align:middle;}.gb-grid-wrapper .wp-block-image{margin-bottom:0;}" +
	".gb-highlight{background:none;}.gb-shape{line-height:0;}"

// InlineCSS is GenerateBlocks_Inline_CSS::print_inline_css() after the
// global post's content went through DynamicCSS: the code added to the
// generateblocks style, "" for none.
func (e *Env) InlineCSS() string {
	// The general CSS is the first callback on generateblocks_css_output, the
	// blocks' closures, added while rendering, the last.
	css := e.Host.Apply("generateblocks_css_output", S(e.data.Compiled(e.mediaQueries())+generalCSS)).String()
	css += strings.Join(e.output, "") + e.containerWidthCSS()
	if css == "" {
		return ""
	}
	return StripAllTags(DecodeEntities(css))
}

// Start is start_css_output().
func (e *Env) Start() { e.started = true }

// containerWidthCSS is generateblocks_get_container_width_css().
func (e *Env) containerWidthCSS() string {
	if !Truthy(e.Host.Apply("generateblocks_should_set_container_width", B(true))) {
		return ""
	}
	width := e.Host.Apply("generateblocks_global_container_width", S(e.globalContainerWidth().String()+"px"))
	if !Truthy(width) {
		return ""
	}
	return ":root{--gb-container-width:" + width.String() + ";}"
}

// ContentForCSS is generateblocks_get_parsed_content()'s text: the global
// post's content when it has blocks, then each block widget's.
func (e *Env) ContentForCSS(post string, widgets V) string {
	content := ""
	if strings.Contains(post, "<!-- wp:") {
		content = post
	}
	for _, w := range widgets.Values() {
		if w.K == Arr && w.Isset("content") {
			content += w.Get("content").String()
		}
	}
	return e.Host.Apply("generateblocks_do_content", S(content)).String()
}
