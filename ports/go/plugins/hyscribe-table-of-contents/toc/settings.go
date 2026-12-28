// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "strings"

type option struct{ value, label string }

type group struct {
	name    string
	options []option
}

type field struct {
	key, id, typ, name, desc, def, min, step, size, placeholder string
	options                                                     []option
	groups                                                      []group
}

type section struct {
	name   string
	fields []field
}

// Sanitize is ezTOC_Option::sanitize(), register_setting()'s callback: a
// save from the settings page (posted, with its referer field) is merged
// over the stored settings, each registered setting it leaves empty taken
// out and each checkbox it leaves out saved as "0".
func Sanitize(input any, stored Options, posted bool) any {
	if !posted {
		return input
	}
	in, ok := input.(*Map)
	if !ok {
		in = NewMap()
	}
	in = in.Copy()
	out := stored.Map().Copy()
	for _, s := range sections {
		for _, f := range s.fields {
			if v, _ := in.Get(f.key); !Truthy(v) {
				out.Delete(f.key)
			}
			if _, set := in.Get(f.key); f.typ == "checkbox" && !set {
				in.Set(f.key, "0")
			}
		}
	}
	for _, k := range in.Keys() {
		v, _ := in.Get(k)
		out.Set(k, v)
	}
	return out
}

// Page is the settings page as its form: each section's fields with the
// names the plugin's page gives them, so a save posts what PHP's would.
func Page(opts Options, fields, action string) string {
	var b strings.Builder
	b.WriteString(`<div class="wrap ez-toc-settings-wrap"><h1>Table of Contents</h1>` + nl)
	b.WriteString(`<form method="post" action="` + EscAttr(action) + `" enctype="multipart/form-data">` + nl + fields)
	for _, s := range sections {
		if len(s.fields) == 0 {
			continue
		}
		b.WriteString(`<div id="eztoc-` + EscAttr(s.name) + `" class="ez-toc-settings-section"><table class="form-table" role="presentation"><tbody>` + nl)
		for _, f := range s.fields {
			b.WriteString(`<tr><th scope="row">`)
			if f.typ == "checkbox" {
				b.WriteString(`<label for="ez-toc-settings[` + EscAttr(f.id) + `]">` + f.name + `</label>`)
			} else {
				b.WriteString(f.name)
			}
			b.WriteString(`</th><td>` + f.render(opts) + `</td></tr>` + nl)
		}
		b.WriteString(`</tbody></table></div>` + nl)
	}
	b.WriteString(`<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"></p></form></div>` + nl)
	return b.String()
}

func (f field) value(opts Options) any {
	return opts.Get(f.id, DecodeJSON(f.def))
}

func (f field) label() string {
	if f.desc == "" {
		return ""
	}
	return ` <label for="ez-toc-settings[` + EscAttr(f.id) + `]">` + f.desc + `</label>`
}

func (f field) description() string {
	if f.desc == "" {
		return ""
	}
	return `<p class="description">` + f.desc + `</p>`
}

func name(id string, key ...string) string {
	n := "ez-toc-settings[" + EscAttr(id) + "]"
	for _, k := range key {
		n += "[" + EscAttr(k) + "]"
	}
	return n
}

func checked(on bool) string {
	if on {
		return ` checked='checked'`
	}
	return ""
}

func (f field) render(opts Options) string {
	v := f.value(opts)
	switch f.typ {
	case "text", "color":
		class := "regular-text"
		if f.typ == "color" {
			class = "ez-toc-color-picker"
		}
		return `<input type="text" class="` + class + `" id="` + name(f.id) + `" name="` + name(f.id) + `" value="` + EscAttr(Str(v)) + `" placeholder="` + EscAttr(f.placeholder) + `" />` + f.label()
	case "number":
		min := ""
		if f.min != "" {
			min = ` min="` + EscAttr(f.min) + `"`
		}
		return `<input type="number" class="regular-text" id="` + name(f.id) + `" name="` + name(f.id) + `" value="` + EscAttr(Str(v)) + `"` + min + ` />` + f.label()
	case "textarea":
		return `<textarea rows="10" cols="50" class="regular-text" id="` + name(f.id) + `" name="` + name(f.id) + `">` + EscHTML(Str(v)) + `</textarea>` + f.label()
	case "checkbox":
		return `<input type="checkbox" id="` + name(f.id) + `" name="` + name(f.id) + `" value="1"` + checked(Truthy(v) && LooseEqual(1, v)) + ` />` + f.label()
	case "checkboxgroup", "inlinecheckboxes":
		var b strings.Builder
		for _, o := range f.options {
			b.WriteString(`<label><input name="` + name(f.id, o.value) + `" id="` + name(f.id, o.value) + `" type="checkbox" value="` + EscAttr(o.value) + `"` +
				checked(InArray(o.value, v, f.typ == "inlinecheckboxes")) + ` /> ` + EscHTML(o.label) + `</label><br/>`)
		}
		return b.String() + f.description()
	case "radio":
		var b strings.Builder
		for _, o := range f.options {
			b.WriteString(`<label><input name="` + name(f.id) + `" id="` + name(f.id, o.value) + `" type="radio" value="` + EscAttr(o.value) + `"` +
				checked(LooseEqual(o.value, v)) + ` /> ` + EscHTML(o.label) + `</label><br/>`)
		}
		return b.String() + f.description()
	case "select":
		return selectField(f.id, f.options, nil, v) + f.label()
	case "selectgroup":
		return selectField(f.id, nil, f.groups, v) + f.label()
	case "custom_width", "font_size", "child_font_size":
		units := []option{{"pt", "pt"}, {"px", "px"}, {"%", "%"}, {"em", "em"}}
		unit := any("%")
		if f.typ == "custom_width" {
			units, unit = []option{{"px", "px"}, {"%", "%"}, {"em", "em"}, {"vh", "vh"}}, "px"
		}
		return `<input type="text" class="small-text" id="` + name(f.id) + `" name="` + name(f.id) + `" value="` + EscAttr(Str(v)) + `" /> ` +
			selectField(f.id+"_units", units, nil, opts.Get(f.id+"_units", unit)) + f.label()
	case "header":
		return "<hr/>" + f.description()
	}
	return f.desc
}

func selectField(id string, options []option, groups []group, v any) string {
	list := func(options []option) string {
		var b strings.Builder
		for _, o := range options {
			sel := ""
			if Str(v) == o.value {
				sel = ` selected='selected'`
			}
			b.WriteString(`<option value="` + EscAttr(o.value) + `"` + sel + `>` + EscHTML(o.label) + `</option>`)
		}
		return b.String()
	}
	out := `<select id="` + name(id) + `" name="` + name(id) + `">` + list(options)
	for _, g := range groups {
		out += `<optgroup label="` + EscAttr(g.name) + `">` + list(g.options) + `</optgroup>`
	}
	return out + `</select>`
}
