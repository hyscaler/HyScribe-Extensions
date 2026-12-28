// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import "strings"

// Integration is MC4WP_Integration for the integrations the port serves:
// WordPress's comment form and registration form.
type Integration struct {
	Slug, Name string
	Options    *Array
	// shown is whether the checkbox was added through the filter.
	shown bool
}

// IntegrationDefaults is get_default_options().
func IntegrationDefaults() *Array {
	return pairs("css", 0, "double_optin", 1, "enabled", 0, "implicit", 0, "label", "Sign me up for the newsletter!",
		"lists", NewArray(), "precheck", 0, "replace_interests", 0, "update_existing", 0, "update_only_empty_fields", 0, "wrap_p", 1)
}

var integrationNames = map[string]string{"wp-comment-form": "Comment Form", "wp-registration-form": "Registration Form"}

// Integration is the integration of slug with its options, nil when it
// is not enabled (or not one the port serves).
func (p *Plugin) Integration(slug string) *Integration {
	name, ok := integrationNames[slug]
	if !ok {
		return nil
	}
	if i, ok := p.integrations[slug]; ok {
		return i
	}
	all := castArray(p.H.Filter("mc4wp_integration_options", ArrV(castArray(p.H.Call("get_option", Str("mc4wp_integrations"))))))
	raw, _ := all.Get(slug)
	opts := castArray(p.H.Filter("mc4wp_integration_"+slug+"_options", ArrV(ArrayMerge(IntegrationDefaults(), castArray(raw)))))
	var i *Integration
	if enabled, _ := castArray(raw).Get("enabled"); enabled.Truthy() {
		i = &Integration{Slug: slug, Name: name, Options: opts}
	}
	if p.integrations == nil {
		p.integrations = map[string]*Integration{}
	}
	p.integrations[slug] = i
	return i
}

func (i *Integration) option(k string) Value { v, _ := i.Options.Get(k); return v }

// CSSReset is print_css_reset(): the checkbox reset stylesheet when css
// is on and the checkbox shows; "" otherwise.
func (i *Integration) CSSReset(css string) string {
	if !i.option("css").Truthy() || i.option("implicit").Truthy() {
		return ""
	}
	return "<style>" + strings.ReplaceAll(css, "__INTEGRATION_SLUG__", i.Slug) + "</style>"
}

// CheckboxHTML is get_checkbox_html().
func (p *Plugin) CheckboxHTML(i *Integration) string {
	show := !i.option("implicit").Truthy()
	if !p.H.Filter("mc4wp_integration_show_checkbox", Value{K: Bool, B: show}, Str(i.Slug)).Truthy() {
		return ""
	}
	name := "_mc4wp_subscribe_" + i.Slug
	wrapper := "span"
	if i.option("wrap_p").Truthy() {
		wrapper = "p"
	}
	attrs := NewArray()
	if i.option("precheck").Truthy() {
		attrs.Set("checked", Str("checked"))
	}
	attrs = castArray(p.H.Filter("mc4wp_integration_checkbox_attributes", ArrV(attrs), Str(i.Slug)))
	attrs = castArray(p.H.Filter("mc4wp_integration_"+i.Slug+"_checkbox_attributes", ArrV(attrs), Str(i.Slug)))
	var b strings.Builder
	b.WriteString("<!-- Mailchimp for WordPress v" + Version + " - https://www.mc4wp.com/ -->")
	b.WriteString(`<input type="hidden" name="` + EscAttr(name) + `" value="0" />`)
	b.WriteString("<" + wrapper + ` class="` + EscAttr("mc4wp-checkbox mc4wp-checkbox-"+i.Slug+" ") + `">`)
	b.WriteString("<label>")
	b.WriteString(`<input type="checkbox" name="` + EscAttr(name) + `" value="1" ` + attrString(attrs) + ">")
	b.WriteString("<span>" + p.H.Call("wp_kses_post", Str(p.labelText(i))).String() + "</span>")
	b.WriteString("</label>")
	b.WriteString("</" + wrapper + ">")
	b.WriteString("<!-- / Mailchimp for WordPress -->")
	return b.String()
}

func attrString(attrs *Array) string {
	var b strings.Builder
	for n := 0; n < attrs.Len(); n++ {
		k, v := attrs.At(n)
		b.WriteString(k.String() + `="` + EscAttr(v.String()) + `"`)
	}
	return b.String()
}

func (p *Plugin) labelText(i *Integration) string {
	label := i.option("label")
	if !label.Truthy() {
		label, _ = IntegrationDefaults().Get("label")
	}
	text := p.replaceTags(tagScope{integration: i}, label.String())
	return p.H.Filter("mc4wp_integration_checkbox_label", Str(text), Str(i.Slug)).String()
}

// CommentSubmitField is add_checkbox_before_submit_button() on
// comment_form_submit_field.
func (p *Plugin) CommentSubmitField(submit string) string {
	i := p.Integration("wp-comment-form")
	if i == nil || i.option("implicit").Truthy() {
		return submit
	}
	i.shown = true
	return p.CheckboxHTML(i) + submit
}

// CommentForm is maybe_output_checkbox() on comment_form: the checkbox
// when the filter did not add it.
func (p *Plugin) CommentForm() string {
	i := p.Integration("wp-comment-form")
	if i == nil || i.option("implicit").Truthy() || i.shown {
		return ""
	}
	return p.CheckboxHTML(i)
}

// integrationLists is the integration's get_lists().
func (p *Plugin) integrationLists(i *Integration) []string {
	lists := listStrings(i.option("lists"))
	data := p.R.Request()
	if requested, ok := data.Get("_mc4wp_lists"); ok && requested.Truthy() {
		var ids []Value
		if requested.K == Arr {
			ids = requested.A.Values()
		} else {
			for _, s := range strings.Split(requested.String(), ",") {
				ids = append(ids, Str(Trim(s)))
			}
		}
		var kept []string
		for _, id := range ids {
			if id.K == String && contains(lists, id.S) {
				kept = append(kept, id.S)
			}
		}
		if len(kept) > 0 {
			lists = kept
		}
	}
	l := castArray(p.H.Filter("mc4wp_lists", strList(lists)))
	l = castArray(p.H.Filter("mc4wp_integration_lists", ArrV(l), Str(i.Slug)))
	l = castArray(p.H.Filter("mc4wp_integration_"+i.Slug+"_lists", ArrV(l), Str(i.Slug)))
	return listStrings(ArrV(l))
}

// BackgroundSubscribe is the mc4wp_integration_subscribe job:
// process_background_subscribe() with the arguments PHP scheduled.
func (p *Plugin) BackgroundSubscribe(args *Array) bool {
	slug, _ := args.Get("integration_slug")
	if !slug.Truthy() {
		return false
	}
	i := p.integrationAnyway(slug.String())
	if i == nil {
		return false
	}
	get := func(k string) Value { v, _ := args.Get(k); return v }
	options := i.Options
	if o := get("options"); o.K == Arr && o.A.Len() > 0 {
		options = ArrayMerge(options, o.A)
	}
	opt := func(k string) bool { v, _ := options.Get(k); return v.Truthy() }
	entries, ok := p.Map(castArray(get("data")), listStrings(get("list_ids")))
	if !ok {
		return false
	}
	success := false
	var subscriber *Subscriber
	for _, e := range entries {
		subscriber = e.Subscriber
		subscriber.Status = "pending"
		if !opt("double_optin") {
			subscriber.Status = "subscribed"
		}
		subscriber.EmailType = get("email_type")
		subscriber.IPSignup = get("ip_signup")
		_, success = p.ListSubscribe(e.List, subscriber.EmailAddress, subscriber.ToArray(),
			opt("update_existing"), opt("replace_interests"), opt("update_only_empty_fields"))
	}
	if !success {
		return false
	}
	p.H.Action("mc4wp_integration_subscribed", Str(i.Slug), Str(subscriber.EmailAddress), ArrV(subscriber.MergeFields), get("related_object_id"))
	return true
}

// integrationAnyway is the integration of slug whether or not it is
// enabled, as get() answers for a job already queued.
func (p *Plugin) integrationAnyway(slug string) *Integration {
	if _, ok := integrationNames[slug]; !ok {
		return nil
	}
	if i := p.Integration(slug); i != nil {
		return i
	}
	all := castArray(p.H.Call("get_option", Str("mc4wp_integrations")))
	raw, _ := all.Get(slug)
	opts := castArray(p.H.Filter("mc4wp_integration_"+slug+"_options", ArrV(ArrayMerge(IntegrationDefaults(), castArray(raw)))))
	return &Integration{Slug: slug, Name: integrationNames[slug], Options: opts}
}
