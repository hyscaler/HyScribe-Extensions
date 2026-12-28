// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"strconv"
	"strings"
)

// element is MC4WP_Form_Element.
type element struct {
	form      *Form
	id        string
	cfg       ElementConfig
	submitted bool
}

// ElementHTML is MC4WP_Form_Element::generate_html().
func (p *Plugin) ElementHTML(f *Form, cfg ElementConfig) string {
	e := &element{form: f, id: cfg.ElementID, cfg: cfg}
	e.submitted = f.IsSubmitted && f.Config.ElementID.K == String && f.Config.ElementID.S == e.id
	if f.Status != "publish" {
		return ""
	}
	opening := "<!-- Mailchimp for WordPress v" + Version + " - https://wordpress.org/plugins/mailchimp-for-wp/ -->"
	opening += "<form " + p.formAttributes(e) + ">"
	before := p.beforeFields(e)
	after := p.afterFields(e)
	fields := ""
	if !e.submitted || !f.setting("hide_after_success").Truthy() || f.HasErrors() {
		fields = `<div class="mc4wp-form-fields">` + p.visibleFields(e) + "</div>" + p.hiddenFields(e)
	}
	return opening + before + fields + after + "</form><!-- / Mailchimp for WordPress Plugin -->"
}

func (p *Plugin) visibleFields(e *element) string {
	content := p.replaceInHTML(e.form, e, e.form.Content)
	return p.H.Filter("mc4wp_form_content", Str(content), IntV(e.form.ID), Str(e.id)).String()
}

func (p *Plugin) hiddenFields(e *element) string {
	f := e.form
	h := `<label style="display: none !important;">Leave this field empty if you&#039;re human: <input type="text" name="_mc4wp_honeypot" value="" tabindex="-1" autocomplete="off" /></label>`
	h += `<input type="hidden" name="_mc4wp_timestamp" value="` + strconv.FormatInt(p.H.Time(), 10) + `" />`
	h += `<input type="hidden" name="_mc4wp_form_id" value="` + EscAttr(strconv.FormatInt(f.ID, 10)) + `" />`
	h += `<input type="hidden" name="_mc4wp_form_element_id" value="` + EscAttr(e.id) + `" />`
	if e.cfg.Lists != "" && e.cfg.Lists != "0" {
		h += `<input type="hidden" name="_mc4wp_lists" value="` + EscAttr(e.cfg.Lists) + `" />`
		h += `<input type="hidden" name="_mc4wp_lists_signature" value="` + EscAttr(p.listsSignature(f, e.cfg.Lists)) + `" />`
	}
	if e.cfg.EmailType != "" && e.cfg.EmailType != "0" {
		h += `<input type="hidden" name="_mc4wp_email_type" value="` + EscAttr(e.cfg.EmailType) + `" />`
	}
	return h
}

// ResponseHTML is get_response_html().
func (p *Plugin) ResponseHTML(f *Form, submitted, force bool) string {
	html := ""
	if submitted || force {
		for _, n := range f.Notices {
			if n.Text != "" {
				html += `<div class="mc4wp-alert mc4wp-` + EscAttr(n.Type) + `" role="alert"><p>` + n.Text + "</p></div>"
			}
		}
	}
	html = p.replaceInHTML(f, nil, html)
	html = p.H.Filter("mc4wp_form_response_html", Str(html), IntV(f.ID)).String()
	return `<div class="mc4wp-response">` + html + "</div>"
}

func (p *Plugin) responsePosition(f *Form) string {
	if strings.Contains(f.Content, "{response}") {
		return ""
	}
	return p.H.Filter("mc4wp_form_response_position", Str("after"), IntV(f.ID)).String()
}

func (p *Plugin) beforeFields(e *element) string {
	html := p.H.Filter("mc4wp_form_before_fields", Str(""), IntV(e.form.ID)).String()
	if p.responsePosition(e.form) == "before" {
		html += p.ResponseHTML(e.form, e.submitted, false)
	}
	return html
}

func (p *Plugin) afterFields(e *element) string {
	html := p.H.Filter("mc4wp_form_after_fields", Str(""), IntV(e.form.ID)).String()
	if p.responsePosition(e.form) == "after" {
		html = p.ResponseHTML(e.form, e.submitted, false) + html
	}
	return html
}

func (p *Plugin) formAttributes(e *element) string {
	f := e.form
	attrs := NewArray()
	attrs.Set("id", Str(e.id))
	attrs.Set("class", Str(p.cssClasses(e)))
	if action := p.H.Filter("mc4wp_form_action", Value{}, IntV(f.ID)); action.K == String {
		attrs.Set("action", action)
	}
	attrs = castArray(p.H.Filter("mc4wp_form_element_attributes", ArrV(attrs), IntV(f.ID)))
	attrs.Set("method", Str("post"))
	attrs.Set("data-id", IntV(f.ID))
	attrs.Set("data-name", Str(f.Name))
	if f.setting("email_typo_check").Truthy() {
		attrs.Set("data-typo-check", Str("1"))
	}
	var b strings.Builder
	for i := 0; i < attrs.Len(); i++ {
		k, v := attrs.At(i)
		b.WriteString(k.String() + `="` + EscAttr(v.String()) + `" `)
	}
	return b.String()
}

func (p *Plugin) cssClasses(e *element) string {
	f := e.form
	classes := NewArray()
	classes.Append(Str("mc4wp-form"))
	classes.Append(Str("mc4wp-form-" + strconv.FormatInt(f.ID, 10)))
	if e.submitted {
		classes.Append(Str("mc4wp-form-submitted"))
		if f.HasErrors() {
			classes.Append(Str("mc4wp-form-error"))
		} else {
			classes.Append(Str("mc4wp-form-success"))
		}
	}
	if css := f.setting("css"); css.Truthy() {
		if strings.HasPrefix(css.String(), "theme-") {
			classes.Append(Str("mc4wp-form-theme"))
		}
		classes.Append(Str("mc4wp-form-" + css.String()))
	}
	if e.cfg.ElementClass != "" && e.cfg.ElementClass != "0" {
		for _, c := range strings.Split(e.cfg.ElementClass, " ") {
			classes.Append(Str(c))
		}
	}
	list := castArray(p.H.Filter("mc4wp_form_css_classes", ArrV(classes), IntV(f.ID)))
	var parts []string
	for _, c := range list.Values() {
		parts = append(parts, c.String())
	}
	return strings.Join(parts, " ")
}
