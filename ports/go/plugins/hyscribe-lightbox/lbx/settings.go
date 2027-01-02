// SPDX-License-Identifier: GPL-3.0-only

package lbx

import "strings"

// The settings screen: easyFancyBox_Admin's sections, fields and
// options_page(), printed as do_settings_sections() prints them.

// Group and PageSlug are register_setting()'s group and the screen's page.
const (
	Group    = "firelight-settings-group"
	PageSlug = "firelight-settings"
)

// Lightboxes is easyFancyBox::$free_lightboxes.
var Lightboxes = [][2]string{
	{"legacy", "FancyBox Legacy"},
	{"classic", "FancyBox Classic Reloaded"},
	{"fancyBox2", "FancyBox V2"},
	{"fancybox5-promo", "Firelight Pro Lightbox"},
}

// lightboxName is $lightboxes[ $script_version ], ok false when not listed.
func lightboxName(version string) (string, bool) {
	for _, l := range Lightboxes {
		if l[0] == version {
			return l[1], true
		}
	}
	return "", false
}

type field struct {
	id    string
	title string
	args  Value
}

type section struct {
	id, title, before, after, callback string
	fields                             []field
}

func (s *section) add(f field) {
	for i := range s.fields {
		if s.fields[i].id == f.id {
			s.fields[i] = f
			return
		}
	}
	s.fields = append(s.fields, f)
}

// AdminTree is easyFancyBox::$options as the admin sees it: built in init
// over the stored options, renamed when FancyBox V2 is active.
func AdminTree(o Opts) *Array {
	t := Tree(o)
	if o.GetText("fancybox_scriptVersion", "classic").String() == "fancyBox2" {
		t = RenameFB2(t)
	}
	return t
}

func sections(tree *Array) []*section {
	list := []*section{{
		id: "lightbox-general-settings-section", title: "General Settings",
		before: `<div class="general-settings-section settings-section">`, after: "</div>",
		fields: []field{{id: "fancybox_version", title: "Choose Your Lighbox", args: versionArgs()}},
	}}
	var all []Value
	all = append(all, Path(ArrV(tree), "Global", "options").A.Values()...)
	for i := 1; i < tree.Len(); i++ {
		_, v := tree.At(i)
		all = append(all, v)
	}
	for _, lightbox := range []string{"legacy", "classic", "fancybox2"} {
		for _, s := range all {
			slug := Path(s, "slug").String()
			id := lightbox + "-" + slug
			title := "FancyBox " + ucfirst(lightbox) + ": " + Path(s, "title").String()
			if lightbox == "fancybox2" {
				title = "FancyBox 2: " + Path(s, "title").String()
			}
			list = append(list, &section{
				id: id, title: title, callback: Path(s, "section_description").String(),
				before: `<div class="` + lightbox + " " + slug + ` settings-section sub-settings-section" id="` + id + `">`,
				after:  "</div>",
			})
		}
	}
	byID := func(id string) *section {
		for _, s := range list {
			if s.id == id {
				return s
			}
		}
		return nil
	}
	for _, version := range []string{"legacy", "classic", "fancybox2"} {
		filtered := filterFBOptions(tree, version)
		if version == "fancybox2" {
			filtered = RenameFB2(filtered)
		}
		for i := 0; i < filtered.Len(); i++ {
			_, category := filtered.At(i)
			if !Has(category, "options") {
				continue
			}
			opts := Path(category, "options").A
			for j := 0; j < opts.Len(); j++ {
				_, option := opts.At(j)
				if option.K == Arr && Has(option, "options") && Path(option, "input").String() != "select" {
					for _, sub := range Path(option, "options").A.Values() {
						if sub.K == Arr && Has(sub, "id") {
							if s := byID(version + "-" + Path(option, "slug").String()); s != nil {
								s.add(field{id: Path(sub, "id").String(), title: Path(sub, "title").String(), args: sub})
							}
						}
					}
				} else if Has(option, "id") {
					if s := byID(version + "-" + Path(category, "slug").String()); s != nil {
						s.add(field{id: Path(option, "id").String(), title: Path(option, "title").String(), args: option})
					}
				}
			}
		}
	}
	return list
}

func versionArgs() Value {
	a := NewArray()
	a.Set("label_for", Str("fancybox_scriptVersion"))
	a.Set("input", Str("version"))
	return ArrV(a)
}

// ucfirst is ucfirst() of ASCII.
func ucfirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// inSlice is in_array( $needle, $list, true ) of a text.
func inSlice(needle string, list Value) bool {
	for _, v := range list.A.Values() {
		if v.K == String && v.S == needle {
			return true
		}
	}
	return false
}

// filterFBOptions is easyFancyBox_Admin::filter_fb_options().
func filterFBOptions(tree *Array, version string) *Array {
	t := DeepCopy(ArrV(tree)).A
	for i := 0; i < tree.Len(); i++ {
		catKey, category := tree.At(i)
		if !Has(category, "options") {
			continue
		}
		into := Path(ArrV(t), catKey.String(), "options").A
		opts := Path(category, "options").A
		for j := 0; j < opts.Len(); j++ {
			optKey, option := opts.At(j)
			if Has(option, "options") {
				subs := Path(option, "options").A
				for k := 0; k < subs.Len(); k++ {
					subKey, sub := subs.At(k)
					if sub.K == Arr && Has(sub, "exclude") && Path(sub, "exclude").K == Arr && inSlice(version, Path(sub, "exclude")) {
						if o, ok := into.Get(optKey.String()); ok && o.K == Arr {
							if so := Path(o, "options"); so.K == Arr {
								so.A.Delete(subKey.String())
							}
						}
					}
				}
			}
			if Has(option, "exclude") && Path(option, "exclude").K == Arr && inSlice(version, Path(option, "exclude")) {
				into.Delete(optKey.String())
			}
		}
	}
	return t
}

// Page is options_page(): the banner, the header, the notices
// settings_errors() prints and the form, with what settings_fields()
// prints for the group; logoDir is esc_url() of the plugin's URL.
func Page(o Opts, logoDir, errors, hidden string) string {
	var b strings.Builder
	b.WriteString(`<div class="sale-banner"><p>Try the Pro Lightbox free for 7 days! Plus lock in 20% off with coupon PRO20! <a href="https://firelightwp.com/pro-lightbox?utm_source=pro-settings&utm_medium=referral&utm_campaign=easy-fancybox" target="_blank" class="banner-button">Demos</a> <a href="https://firelightwp.com/pro-lightbox/pricing?utm_source=pro-settings&utm_medium=referral&utm_campaign=easy-fancybox" target="_blank" class="banner-button">See Pricing</a></p></div>`)
	b.WriteString("\n\t\t\t<div class=\"firelight-header\">\n\t\t\t\t<img class=\"firelight-logo\" src=\"" + logoDir + "images/firelight-logo.png\"></div>")
	b.WriteString(errors)
	b.WriteString(`<form method="post" action="options.php">`)
	b.WriteString(hidden)
	unique := 0
	for _, s := range sections(AdminTree(o)) {
		b.WriteString(s.before)
		if s.title != "" {
			unique++
			b.WriteString(`<h2 id="` + EscAttr("wp-settings-section-"+s.id+"-"+IntV(int64(unique)).String()) + `">` + s.title + "</h2>\n")
		}
		b.WriteString(s.callback)
		if len(s.fields) > 0 {
			b.WriteString(`<table class="form-table" role="presentation">`)
			for _, f := range s.fields {
				class := ""
				if c := Path(f.args, "class"); c.Truthy() {
					class = ` class="` + EscAttr(c.String()) + `"`
				}
				b.WriteString("<tr" + class + ">")
				if l := Path(f.args, "label_for"); l.Truthy() {
					b.WriteString(`<th scope="row"><label for="` + EscAttr(l.String()) + `">` + f.title + `</label></th>`)
				} else {
					b.WriteString(`<th scope="row">` + f.title + `</th>`)
				}
				b.WriteString("<td>")
				if f.id == "fancybox_version" {
					b.WriteString(versionField(o))
				} else {
					renderField(&b, o, f.args)
				}
				b.WriteString("</td></tr>")
			}
			b.WriteString("</table>")
		}
		b.WriteString(s.after)
	}
	b.WriteString(`<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"  /></p></form>`)
	return b.String()
}

// versionField is views/settings-field-version.php.
func versionField(o Opts) string {
	selected := o.GetText("fancybox_scriptVersion", "classic")
	if _, ok := lightboxName(selected.String()); !ok || selected.K != String {
		selected = Str("classic")
	}
	var b strings.Builder
	b.WriteString("<select name=\"fancybox_scriptVersion\" id=\"fancybox_scriptVersion\">\n")
	for _, l := range Lightboxes {
		b.WriteString("\t\t\t<option\n\t\t\tvalue=\"" + l[0] + "\"\n\t\t\t")
		if selected.S == l[0] {
			b.WriteString(" selected='selected'")
		}
		b.WriteString("\t\t>\n\t\t\t\t" + l[1] + "\t\t</option>\n")
	}
	b.WriteString("\t</select>\n<span class=\"description\">\n\tThis will be the active lightbox on your site. Additional settings will appear below.</span>\n")
	return b.String()
}

func disabled(args Value) string {
	if s := Path(args, "status"); s.K == String && s.S == "disabled" {
		return " disabled='disabled'"
	}
	return ""
}

// strictEq is $v === $key for an array key.
func strictEq(v Value, k Key) bool {
	if k.IsInt {
		return v.K == Int && v.I == k.I
	}
	return v.K == String && v.S == k.S
}

// renderField is easyFancyBox_Admin::render_settings_fields().
func renderField(b *strings.Builder, o Opts, args Value) {
	id := Path(args, "id").String()
	value := func() Value { return o.Get(id, Path(args, "default")) }
	description := Path(args, "description").String()
	label := func(text string) string {
		if !Path(args, "label_for").Truthy() {
			return `<label for="` + id + `">` + text + `</label> `
		}
		return Path(args, "description").String()
	}
	if !Isset(args, "input") {
		b.WriteString(description)
		return
	}
	switch Path(args, "input").String() {
	case "multiple", "deep":
		for _, sub := range Path(args, "options").A.Values() {
			renderField(b, o, sub)
		}
		b.WriteString(description)
	case "select":
		b.WriteString(`<select name="` + id + `" id="` + id + `">`)
		current := value()
		choices := Path(args, "options").A
		for i := 0; i < choices.Len(); i++ {
			k, text := choices.At(i)
			sel := ""
			if strictEq(current, k) {
				sel = " selected='selected'"
			}
			b.WriteString(`<option value="` + EscAttr(k.String()) + `"` + sel + " " + disabled(args) + " >" + text.String() + "</option>")
		}
		b.WriteString("</select> ")
		b.WriteString(label(description))
	case "checkbox":
		checked := ""
		if value().String() == "1" {
			checked = " checked='checked'"
		}
		b.WriteString(`<input type="checkbox" name="` + id + `" id="` + id + `" value="1" ` + checked + " " + disabled(args) + " /> " + description + "<br />")
	case "text", "color":
		v := value()
		if id == "fancybox_overlayColor" && v.K == String && v.S == "" {
			v = Path(args, "default")
		}
		b.WriteString(`<input type="text" name="` + id + `" id="` + id + `" value="` + EscAttr(v.String()) + `" class="` + Path(args, "class").String() + `"` + disabled(args) + " /> ")
		b.WriteString(label(description))
	case "number":
		v := value()
		if Isset(args, "min") && !Greater(v, Path(args, "min")) {
			v = Path(args, "min")
		}
		if id == "fancybox_overlayOpacity" && v.K == String && v.S == "0" {
			v = Path(args, "default")
		}
		b.WriteString(`<input type="number" step="` + Path(args, "step").String() + `" min="` + Path(args, "min").String() + `" max="` + Path(args, "max").String() + `" name="` + id + `" id="` + id + `" value="` + EscAttr(v.String()) + `" class="` + Path(args, "class").String() + `"` + disabled(args) + " /> ")
		b.WriteString(label(description))
	case "hidden":
		b.WriteString(`<input type="hidden" name="` + id + `" id="` + id + `" value="` + EscAttr(value().String()) + `" /> `)
	default:
		b.WriteString(description)
	}
}

// Greater is PHP 8's $a > $b for scalars.
func Greater(a, b Value) bool {
	num := func(v Value) (float64, bool) {
		switch v.K {
		case Int:
			return float64(v.I), true
		case Float:
			return v.F, true
		case String:
			f, ok, _ := numeric(v.S)
			return f, ok
		}
		return 0, false
	}
	switch {
	case a.K == Null && b.K == String:
		a = Str("")
	case a.K == String && b.K == Null:
		b = Str("")
	case a.K == Null || b.K == Null || a.K == Bool || b.K == Bool:
		return a.Truthy() && !b.Truthy()
	}
	fa, oka := num(a)
	fb, okb := num(b)
	if oka && okb {
		return fa > fb
	}
	if a.K == String && b.K == String {
		return a.S > b.S
	}
	// A number and a text that is not numeric compare as texts.
	return a.String() > b.String()
}
