// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import "strings"

// Meta is the property a form's webhook settings are kept under: CF7
// stores it as the post meta `_ctz_zapier`, an older copy as `ctz_zapier`.
const Meta = "ctz_zapier"

// Version is CFTZ_VERSION, the version of the plugin's admin files.
const Version = "5.3.1"

type property struct{ key, kind string }

// properties is CFTZ_Module_CF7::get_properties(), in its order.
var properties = []property{
	{"activate", "checkbox"}, {"hook_url", "hookurl"}, {"send_mail", "checkbox"},
	{"custom_method", "text"}, {"files_send_content", "checkbox"}, {"add_to_library", "checkbox"},
	{"delete_files_after", "number"}, {"special_mail_tags", "textarea"}, {"custom_headers", "textarea"},
	{"custom_body", "json"}, {"error_mails", "maillist"}, {"accepted_statuses", "codelist"},
}

func list(values ...Value) *Array {
	a := NewArray()
	for _, v := range values {
		a.Append(v)
	}
	return a
}

func defaultStatuses() *Array {
	return list(IntV(200), IntV(201), IntV(202), IntV(204), IntV(205))
}

func defaultOf(key, adminEmail string) Value {
	switch key {
	case "hook_url":
		return ArrV(NewArray())
	case "custom_method":
		return Str("POST")
	case "special_mail_tags", "custom_headers", "custom_body":
		return Str("")
	case "error_mails":
		return ArrV(list(Str(adminEmail)))
	case "accepted_statuses":
		return ArrV(defaultStatuses())
	}
	return Str("0")
}

// Defaults is get_form_properties() of no form.
func Defaults(adminEmail string) *Array {
	a := NewArray()
	for _, p := range properties {
		a.Set(p.key, defaultOf(p.key, adminEmail))
	}
	return a
}

// FormProperties is get_form_properties( $form ) of the form's stored
// ctz_zapier: each key that is set and not null, the default for the rest.
func FormProperties(stored Value, adminEmail string) *Array {
	a := NewArray()
	for _, p := range properties {
		if v, ok := stored.A.Get(p.key); stored.K == Arr && ok && v.K != Null {
			a.Set(p.key, v)
			continue
		}
		a.Set(p.key, defaultOf(p.key, adminEmail))
	}
	return a
}

// CanSubmit is can_submit_to_webhook(): the webhook is on and has a URL.
func CanSubmit(props *Array) bool {
	activate, _ := props.Get("activate")
	urls, _ := props.Get("hook_url")
	return activate.Truthy() && urls.Truthy()
}

// SkipMail is the plugin's wpcf7_skip_mail callback.
func SkipMail(skip Value, props *Array) Value {
	if !CanSubmit(props) {
		return skip
	}
	send, _ := props.Get("send_mail")
	return Value{K: Bool, B: !send.Truthy()}
}

// Sanitizers are the host's WordPress functions a save runs.
type Sanitizers struct {
	// Text is sanitize_text_field(), Textarea sanitize_textarea_field()
	// and URL esc_url_raw().
	Text, Textarea, URL func(string) string
}

// Save is wpcf7_save_contact_form() over the unslashed $_POST, each text
// slashed first as PHP reads it; canManage is manage_options.
func Save(posted, current *Array, canManage bool, s Sanitizers) *Array {
	out := NewArray()
	for i := 0; i < current.Len(); i++ {
		k, v := current.At(i)
		out.SetKey(k, v)
	}
	for _, p := range properties {
		value, sent := posted.Get("ctz-webhook-" + p.key)
		if p.key == "delete_files_after" && !canManage {
			continue
		}
		text := ""
		if value.K != Arr {
			text = Slash(value.String())
		}
		switch p.kind {
		case "number":
			n := Intval(Str(text))
			if value.K == Arr && value.A.Len() > 0 {
				n = 1
			}
			out.Set(p.key, Str(Value{K: Int, I: max(0, n)}.String()))
		case "checkbox":
			on := sent && value.K == String && value.S == "1"
			out.Set(p.key, Str(map[bool]string{true: "1", false: "0"}[on]))
		case "textarea":
			out.Set(p.key, Str(s.Textarea(text)))
		case "json":
			out.Set(p.key, Str(Unslash(s.Textarea(text))))
		case "hookurl":
			out.Set(p.key, ArrV(hookURLs(text, s.URL)))
		case "maillist":
			out.Set(p.key, ArrV(mailList(s.Text(text))))
		case "codelist":
			out.Set(p.key, ArrV(codeList(s.Text(text))))
		default:
			out.Set(p.key, Str(s.Text(text)))
		}
	}
	return out
}

// hookURLs is the hookurl field: each line through esc_url_raw() with its
// placeholders kept, the empty ones dropped with their keys.
func hookURLs(text string, escape func(string) string) *Array {
	out := NewArray()
	for i, line := range strings.Split(text, "\n") {
		names := Placeholders(line)
		for _, name := range names {
			line = strings.ReplaceAll(line, "["+name+"]", "_____"+name+"_____")
		}
		line = escape(line)
		for _, name := range names {
			line = strings.ReplaceAll(line, "_____"+name+"_____", "["+name+"]")
		}
		if Str(line).Truthy() {
			out.SetKey(Key{I: int64(i), IsInt: true}, Str(line))
		}
	}
	return out
}

// mailList is the maillist field: the addresses FILTER_VALIDATE_EMAIL
// takes, untrimmed, each once, with their keys.
func mailList(text string) *Array {
	out := NewArray()
	for i, mail := range strings.Split(text, ",") {
		if ValidEmail(strings.Trim(mail, phpTrim)) && !contains(out, Str(mail)) {
			out.SetKey(Key{I: int64(i), IsInt: true}, Str(mail))
		}
	}
	return out
}

// codeList is the codelist field: the codes as integers, zeros dropped,
// each once, with their keys; the default codes where none is left.
func codeList(text string) *Array {
	out := NewArray()
	for i, code := range strings.Split(text, ",") {
		n := IntV(Intval(Str(strings.Trim(code, phpTrim))))
		if n.I != 0 && !contains(out, n) {
			out.SetKey(Key{I: int64(i), IsInt: true}, n)
		}
	}
	if out.Len() == 0 {
		return defaultStatuses()
	}
	return out
}

func contains(a *Array, v Value) bool {
	for _, held := range a.Values() {
		if held.String() == v.String() {
			return true
		}
	}
	return false
}

// Stored is what CF7's save hands update_post_meta() of the properties:
// their line breaks made "\n" and slashed, so the meta keeps them as they are.
func Stored(v Value) Value {
	switch v.K {
	case String:
		return Str(Slash(strings.ReplaceAll(strings.ReplaceAll(v.S, "\r\n", "\n"), "\r", "\n")))
	case Arr:
		out := NewArray()
		for i := 0; i < v.A.Len(); i++ {
			k, item := v.A.At(i)
			out.SetKey(k, Stored(item))
		}
		return ArrV(out)
	}
	return v
}
