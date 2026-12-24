// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"strings"
)

// redirect is WPCF7R_Action_Redirect::process(): the page or URL to send
// the visitor to, with the posted fields as query arguments or as a form
// to post, its delay, a script to run after and whether it opens a new
// tab. No URL answers an empty array.
func (p *Plugin) redirect(a Action, posted *Array) Value {
	data := NewArray()
	for i := 0; i < posted.Len(); i++ {
		k, v := posted.At(i)
		switch {
		case v.K == Arr:
			v = Str(implode(v.A))
		case truthy(a.Get("url_encode")):
			v = Str(Rawurlencode(v.String()))
		}
		data.SetKey(k, v)
	}
	url, ok := p.redirectURL(a, posted)
	if !ok || url == "" {
		return ArrV(NewArray())
	}
	r := NewArray()
	r.Set("type", Str("redirect"))
	r.Set("redirect_url", Str(url))
	r.Set("delay", IntV(0))
	if d := a.Get("delay_redirect_seconds"); truthy(d) {
		r.Set("delay", IntV(stringToInt(d)))
	}
	switch {
	case truthy(a.Get("redirect_as_x_form_encoded_url")):
		r.Set("form", Str(resultForm(a, url, data)))
	case a.Get("http_build_query") == "on":
		r.Set("http_build_query", Value{K: Bool, B: true})
		r.Set("redirect_url", p.Host.Call("add_query_arg", ArrV(data), Str(url)))
	case a.Get("http_build_query_selectively") == "on":
		r.Set("redirect_url", p.Host.Call("add_query_arg", ArrV(selected(a, data, NewArray())), Str(url)))
	}
	if s := a.Get("after_sent_script"); truthy(s) {
		r.Set("after_sent_script", Str(s))
	}
	if a.Get("open_in_new_tab") == "on" {
		r.Set("type", Str("new_tab"))
	}
	return ArrV(r)
}

// redirectURL is get_redirect_url(): the external URL with its mail-tags
// replaced from the submission's posted data, else the page's permalink.
// ok is false where the port cannot replace a tag as PHP would.
func (p *Plugin) redirectURL(a Action, posted *Array) (string, bool) {
	if a.Get("use_external_url") == "on" && truthy(a.Get("external_url")) {
		url, ok := ReplaceTags(a.Get("external_url"), posted)
		if !ok || !AllowedScheme(url) {
			return "", ok
		}
		return url, true
	}
	if id := a.Get("page_id"); truthy(id) {
		return p.Host.Call("get_permalink", IntV(stringToInt(id))).String(), true
	}
	return "", true
}

// selected adds the fields of http_build_query_selectively_fields to
// fields, each one posted or "".
func selected(a Action, data, fields *Array) *Array {
	for _, name := range strings.Split(a.Get("http_build_query_selectively_fields"), ",") {
		name = Trim(name)
		v, ok := data.Get(name)
		if !ok {
			v = Str("")
		}
		fields.Set(name, v)
	}
	return fields
}

// resultForm is the x-form-encoded form the front end posts: the URL's
// query as parse_str() reads it, its sum times its qty, then the
// selected or all posted fields.
func resultForm(a Action, url string, data *Array) string {
	fields := ParseStr(query(url))
	sum, hasSum := fields.Get("sum")
	qty, hasQty := fields.Get("qty")
	if hasSum && hasQty {
		if product, ok := Multiply(sum, qty); ok {
			fields.Set("sum", product)
		}
	}
	switch {
	case a.Get("http_build_query_selectively") == "on":
		fields = selected(a, data, fields)
	case a.Get("http_build_query") == "on":
		fields = ArrayMerge(data, fields)
	}
	var b strings.Builder
	b.WriteString("\t\t\t<form id=\"cf7r-result-form\" action=\"" + EscAttr(url) + "\" method=\"post\">\n\t\t\t\t")
	for i := 0; i < fields.Len(); i++ {
		k, v := fields.At(i)
		b.WriteString("\t\t\t\t\t<input type=\"hidden\" name=\"" + EscAttr(k.String()) + "\" value=\"" +
			EscAttr(v.String()) + "\">\n\t\t\t\t")
	}
	b.WriteString("\t\t\t</form>\n\t\t\t")
	return b.String()
}

// query is wp_parse_url( $url, PHP_URL_QUERY ) as a string.
func query(url string) string {
	url, _, _ = strings.Cut(url, "#")
	_, q, _ := strings.Cut(url, "?")
	return q
}

func truthy(s string) bool { return s != "" && s != "0" }

// implode is implode( ',', $values ) of a posted list.
func implode(a *Array) string {
	parts := make([]string, a.Len())
	for i := range parts {
		_, v := a.At(i)
		parts[i] = v.String()
	}
	return strings.Join(parts, ",")
}
