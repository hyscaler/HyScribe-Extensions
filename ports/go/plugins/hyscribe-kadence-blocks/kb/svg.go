// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"regexp"
	"sort"
	"strings"
)

// icon is one icon of Kadence's arrays: its viewBox and its elements as
// generate_svg_elements() prints them.
type icon struct{ viewBox, inner string }

var iconIndex []int

// findIcon looks a name up in icons, the sorted records of icons_gen.go.
func findIcon(name string) (icon, bool) {
	if iconIndex == nil {
		iconIndex = append(iconIndex, 0)
		for i := 0; i < len(icons); i++ {
			if icons[i] == '\n' && i+1 < len(icons) {
				iconIndex = append(iconIndex, i+1)
			}
		}
	}
	record := func(i int) string {
		start := iconIndex[i]
		end := strings.IndexByte(icons[start:], '\n')
		if end < 0 {
			return icons[start:]
		}
		return icons[start : start+end]
	}
	nameOf := func(r string) string { return r[:strings.IndexByte(r, '\t')] }
	i := sort.Search(len(iconIndex), func(i int) bool { return nameOf(record(i)) >= name })
	if i == len(iconIndex) || nameOf(record(i)) != name {
		return icon{}, false
	}
	fields := strings.SplitN(record(i), "\t", 3)
	return icon{viewBox: fields[1], inner: fields[2]}, true
}

func absint(s string) int64 {
	n := S(s).Int()
	if n < 0 {
		return -n
	}
	return n
}

// customIcon is an icon uploaded as a kadence_custom_svg post.
func (p *Page) customIcon(name string) (icon, bool) {
	id, ok := strings.CutPrefix(name, "kb-custom-")
	if !ok {
		return icon{}, false
	}
	post, found := p.Host.GetPost(S(id).Int())
	if !found || post.Type != "kadence_custom_svg" || post.Status != "publish" {
		return icon{}, false
	}
	data, _ := DecodeJSON(post.Content)
	if Empty(data) {
		return icon{}, false
	}
	vb := ""
	if Truthy(data.Get("vB")) {
		vb = data.Get("vB").String()
	}
	inner := ""
	if Truthy(data.Get("cD")) {
		inner = svgElements(data.Get("cD"))
	}
	return icon{viewBox: vb, inner: inner}, true
}

// svgElements is generate_svg_elements().
func svgElements(elements V) string {
	var b strings.Builder
	for _, e := range elements.Values() {
		attrs := e.Get("aBs")
		var parts []string
		for i, k := range keysOf(attrs) {
			if k != "fill" && k != "stroke" && k != "none" {
				parts = append(parts, k+`="`+EscAttr(attrs.A.Vals[i].String())+`"`)
			}
		}
		if attrs.Isset("fill") && attrs.Isset("stroke") && attrs.Get("fill").Is("none") {
			parts = append(parts, `stroke="currentColor"`)
		}
		name := e.Get("nE").String()
		b.WriteString("<" + name + " " + strings.Join(parts, " "))
		if children := e.Get("children"); Truthy(children) {
			b.WriteString(">" + svgElements(children) + "</" + name + ">")
		} else {
			b.WriteString("/>")
		}
	}
	return b.String()
}

// RenderSVG is Kadence_Blocks_Svg_Render::render(): "" for an icon it
// does not have.
func (p *Page) RenderSVG(name, fill, strokeWidth, title string, hidden bool) string {
	if name == "fa_facebook" {
		name = "fa_facebook-n"
	}
	ic, ok := findIcon(name)
	if !ok {
		ic, ok = p.customIcon(name)
	}
	if !ok {
		return ""
	}
	vb := ic.viewBox
	if !Truthy(S(vb)) {
		vb = "0 0 24 24"
	}
	preserve := ""
	parts := strings.Split(vb, " ")
	prefix := substr(name, 0, 3)
	if prefix != "" && prefix != "fas" && prefix != "fe_" && prefix != "ic_" &&
		(absint(parts[0]) > 0 || (len(parts) > 1 && absint(parts[1]) > 0)) {
		preserve = `preserveAspectRatio="xMinYMin meet"`
	}
	var b strings.Builder
	b.WriteString(`<svg viewBox="` + vb + `" ` + preserve + ` fill="` + EscAttr(fill) + `"`)
	if Truthy(S(strokeWidth)) {
		b.WriteString(` stroke="currentColor" stroke-width="` + EscAttr(strokeWidth) + `" stroke-linecap="round" stroke-linejoin="round"`)
	}
	b.WriteString(` xmlns="http://www.w3.org/2000/svg" `)
	if hidden {
		b.WriteString(` aria-hidden="true"`)
	} else {
		b.WriteString(` role="img"`)
	}
	b.WriteString(">")
	if Truthy(S(title)) {
		b.WriteString("<title>" + title + "</title>")
	}
	b.WriteString(ic.inner)
	b.WriteString("</svg>")
	return b.String()
}

var dynamicIcon = regexp.MustCompile(`(?U)<span\s+((?:data-[\w\-]+=["']+.*["']+[\s]+)+)class=["'].*kadence-dynamic-icon.*["']\s*>(.*)</span>`)

// RenderIconsDynamically is render_icons_dynamically() on render_block:
// each span the editor saved for an icon becomes the icon. A list item
// leaves the icon it takes from its list to the list.
func (p *Page) RenderIconsDynamically(content string, listItem bool) string {
	if !Truthy(S(content)) {
		return content
	}
	return dynamicIcon.ReplaceAllStringFunc(content, func(match string) string {
		groups := dynamicIcon.FindStringSubmatch(match)
		args := map[string]string{"title": ""}
		for _, option := range strings.Split(strings.ReplaceAll(groups[1], "data-", ""), " ") {
			option = Trim(option)
			if option == "" || option == "0" {
				continue
			}
			pair := strings.SplitN(option, "=", 2)
			if len(pair) == 2 && (pair[0] == "title" || pair[0] == "class") && Truthy(S(pair[1])) {
				pair[1] = strings.ReplaceAll(pair[1], "_", " ")
			}
			if len(pair) == 2 && Truthy(S(pair[1])) {
				args[pair[0]] = strings.ReplaceAll(pair[1], `"`, "")
			}
		}
		name := args["name"]
		if listItem && name == parentIcon {
			return match
		}
		line := substr(name, 0, 2) == "fe"
		fill, stroke := "currentColor", ""
		if line {
			fill, stroke = "none", "2"
			if Truthy(S(args["stroke"])) {
				stroke = args["stroke"]
			}
		}
		extras := ""
		if Truthy(S(args["tooltip-id"])) {
			extras = `data-tooltip-id="` + EscAttr(args["tooltip-id"]) + `"`
			if Truthy(S(args["tooltip-placement"])) {
				extras += ` data-tooltip-placement="` + EscAttr(args["tooltip-placement"]) + `"`
			}
		}
		svg := p.RenderSVG(name, fill, stroke, args["title"], !Truthy(S(args["title"])))
		class := ""
		if Truthy(S(args["class"])) {
			class = " " + EscAttr(args["class"])
		}
		return `<span class="kb-svg-icon-wrap kb-svg-icon-` + EscAttr(name) + class + `"` + extras + `>` + svg + `</span>`
	})
}
