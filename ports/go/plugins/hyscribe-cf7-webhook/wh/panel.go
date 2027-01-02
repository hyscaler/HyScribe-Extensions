// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import (
	"strconv"
	"strings"
)

// Panel is what the Webhook panel needs of its form and user.
type Panel struct {
	Props *Array
	Tags  []Tag
	// ID is 0 for a form not saved yet.
	ID        int64
	CanManage bool
	Nonce     string
	Donate    bool
	// DeleteDisabled and Summary are the Delete all files button's state
	// and the uploads' summary under it.
	DeleteDisabled bool
	Summary        string
}

// FormTags is the panel's $form_tags: each named form-tag's `webhook:`
// key or name, which the templates read as CTZ_ADMIN_TAGS.
func FormTags(tags []Tag) []string {
	var names []string
	for _, t := range tags {
		if !Str(t.Name).Truthy() {
			continue
		}
		if key := t.Option("webhook"); len(key) > 0 && Str(key[0]).Truthy() {
			names = append(names, key[0])
			continue
		}
		names = append(names, t.Name)
	}
	return names
}

// AdminTags is the script the panel adds before the admin script.
func AdminTags(tags []Tag) string {
	list := NewArray()
	for _, name := range FormTags(tags) {
		list.Append(Str(name))
	}
	json, _ := EncodeJSON(ArrV(list))
	return "window.CTZ_ADMIN_TAGS = " + json + ";"
}

// preview is the panel's body preview: a placeholder value for each key
// the webhook sends, or the custom body with them, and whether it is JSON.
func preview(props *Array, tags []Tag) (Value, bool) {
	keys := NewArray()
	setting, _ := props.Get("special_mail_tags")
	for _, t := range SpecialTags(setting.String()) {
		keys.Append(Str(t.Key))
	}
	for _, name := range FormTags(tags) {
		keys.Append(Str(name))
	}
	body := NewArray()
	for _, k := range keys.Values() {
		if k.Truthy() {
			body.SetKey(KeyOf(k.S), Str("??????"))
		}
	}
	custom, _ := props.Get("custom_body")
	if !custom.Truthy() {
		return ArrV(body), true
	}
	text := custom.String()
	for i := 0; i < body.Len(); i++ {
		k, _ := body.At(i)
		text = strings.ReplaceAll(text, "["+k.String()+"]", "??????")
	}
	if decoded, ok := DecodeObjects(text); ok && decoded.K != Null {
		return decoded, true
	}
	return Str(text), false
}

func joined(v Value, sep string) string {
	if v.K == Arr {
		return implode(sep, v.A)
	}
	return v.String()
}

// attribute is checked(), selected() or disabled() of a test that holds or
// not.
func attribute(holds bool, name string) string {
	if holds {
		return " " + name + "='" + name + "'"
	}
	return ""
}

// HTML is webhook_panel_html()'s markup.
func (p Panel) HTML() string {
	body, isJSON := preview(p.Props, p.Tags)
	fields := map[string]func(key string) string{
		"checkbox": func(key string) string {
			return `<input type="checkbox" id="ctz-webhook-` + key + `" name="ctz-webhook-` + key +
				`" value="1" ` + attribute(get(p.Props, key).String() == "1", "checked") + ">"
		},
		"textarea": func(key string) string {
			value := EscTextarea(joined(get(p.Props, key), "\n"))
			rows := max(strings.Count(value, "\n")+2, 4)
			return `<textarea id="ctz-webhook-` + key + `" name="ctz-webhook-` + key + `" rows="` +
				strconv.Itoa(rows) + `" class="large-text code">` + value + "</textarea>"
		},
		"text": func(key string) string {
			return `<input class="large-text" type="text" id="ctz-webhook-` + key + `" name="ctz-webhook-` + key +
				`" value="` + EscAttr(joined(get(p.Props, key), ",")) + `">`
		},
		"number": func(key string) string {
			return `<input class="small-text" type="number" min="0" step="1" id="ctz-webhook-` + key +
				`" name="ctz-webhook-` + key + `" value="` + EscAttr(get(p.Props, key).String()) + `" ` +
				attribute(!p.CanManage, "disabled") + ">"
		},
		"select": func(key string) string {
			out := `<select id="ctz-webhook-` + key + `" name="ctz-webhook-` + key + `" class="select2">`
			for _, m := range methods {
				out += `<option value="` + m + `" ` + attribute(m == get(p.Props, key).String(), "selected") + ">" + m + "</option>"
			}
			return out + "</select>"
		},
		"v": func(key string) string {
			switch key {
			case "legend":
				if isJSON {
					return "We will send your form data as JSON:"
				}
				return "We will send your form data as plain/text:"
			case "preview":
				if !isJSON {
					return EscHTML(body.String())
				}
				json, _ := EncodePretty(body)
				return EscHTML(json)
			case "id":
				return strconv.FormatInt(p.ID, 10)
			case "nonce":
				return EscAttr(p.Nonce)
			case "disabled":
				return attribute(p.DeleteDisabled, "disabled")
			}
			return EscHTML(p.Summary)
		},
	}
	conditions := map[string]bool{
		"donate":   p.Donate,
		"nourl":    get(p.Props, "activate").Truthy() && !get(p.Props, "hook_url").Truthy(),
		"notadmin": !p.CanManage,
		"id":       p.ID != 0,
	}
	var b strings.Builder
	// Each open condition and whether its branch prints.
	var shown []bool
	printing := func() bool {
		for _, s := range shown {
			if !s {
				return false
			}
		}
		return true
	}
	rest := panelTemplate
	for {
		open := strings.Index(rest, "{{")
		if open < 0 {
			b.WriteString(rest)
			return b.String()
		}
		if printing() {
			b.WriteString(rest[:open])
		}
		end := strings.Index(rest[open:], "}}") + open
		mark := rest[open+2 : end]
		rest = rest[end+2:]
		kind, key, _ := strings.Cut(mark, ":")
		switch kind {
		case "if":
			shown = append(shown, conditions[key])
		case "else":
			shown[len(shown)-1] = !shown[len(shown)-1]
		case "end":
			shown = shown[:len(shown)-1]
		default:
			if printing() {
				b.WriteString(fields[kind](key))
			}
		}
	}
}
