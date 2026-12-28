// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import "strconv"

// Plugin is MC4WP's state in one request.
type Plugin struct {
	H     Host
	R     *Req
	Store Store
	// Submitted is the form the request posted, after the listener ran.
	Submitted *Form
	// Assets collects what the forms printed ask of the footer.
	Assets  Assets
	forms   map[int64]*Form
	count   int
	client  *Client
	timeout int
	// integrations are the enabled integrations, nil for one that is not.
	integrations map[string]*Integration
}

// New is the plugin for one request.
func New(h Host, r *Req, s Store) *Plugin {
	return &Plugin{H: h, R: r, Store: s, forms: map[int64]*Form{}}
}

// Assets is what MC4WP_Form_Asset_Manager decided for the footer.
type Assets struct {
	LoadScripts, TypoChecker bool
}

// Shortcode is the [mc4wp_form] shortcode and the form block's render
// callback: the attributes as shortcode_atts() takes them.
func (p *Plugin) Shortcode(atts *Array) string {
	get := func(k string) string {
		if v, ok := atts.Get(k); ok {
			return v.String()
		}
		return ""
	}
	cfg := ElementConfig{ElementID: get("element_id"), Lists: get("lists"), EmailType: get("email_type"), ElementClass: get("element_class")}
	return p.OutputForm(Intval(Str(get("id"))), cfg)
}

// ElementConfig is the configuration a shortcode gives a form element.
type ElementConfig struct {
	ElementID, Lists, EmailType, ElementClass string
}

// OutputForm is MC4WP_Form_Output_Manager::generate_html().
func (p *Plugin) OutputForm(id int64, cfg ElementConfig) string {
	f, err := p.GetForm(id)
	if err != nil {
		if p.can("manage_options") {
			return `<p><strong style="color: indianred;">Mailchimp for WordPress error:</strong> ` + EscHTML(err.Error()) + `.</p>`
		}
		return ""
	}
	html := ""
	if APIKey(p.H) == "" {
		if !p.can("manage_options") {
			return ""
		}
		html += `<p style="color: indianred;">You need to configure your Mailchimp API key for this form to work properly.</p>`
	}
	p.count++
	if cfg.ElementID == "" || cfg.ElementID == "0" {
		cfg.ElementID = "mc4wp-form-" + strconv.Itoa(p.count)
	}
	formHTML := p.ElementHTML(f, cfg)
	html += p.beforeOutputForm(f)
	p.H.Action("mc4wp_output_form", IntV(f.ID))
	return html + formHTML
}

// dummyAPI is includes/forms/views/js/dummy-api.js, printed before each
// form so that scripts may queue listeners before forms.js loads.
const dummyAPI = "(function() {\n\twindow.mc4wp = window.mc4wp || {\n\t\tlisteners: [],\n\t\tforms: {\n\t\t\ton: function(evt, cb) {\n\t\t\t\twindow.mc4wp.listeners.push(\n\t\t\t\t\t{\n\t\t\t\t\t\tevent   : evt,\n\t\t\t\t\t\tcallback: cb\n\t\t\t\t\t}\n\t\t\t\t);\n\t\t\t}\n\t\t}\n\t}\n})();\n"

// URLFields is includes/forms/views/js/url-fields.js, which the footer
// prints wrapped in a function.
const URLFields = "function maybePrefixUrlField () {\n  const value = this.value.trim()\n  if (value !== '' && value.indexOf('http') !== 0) {\n    this.value = 'http://' + value\n  }\n}\n\nconst urlFields = document.querySelectorAll('.mc4wp-form input[type=\"url\"]')\nfor (let j = 0; j < urlFields.length; j++) {\n  urlFields[j].addEventListener('blur', maybePrefixUrlField)\n}\n"

// beforeOutputForm is before_output_form(): the dummy API printed and the
// scripts asked for.
func (p *Plugin) beforeOutputForm(f *Form) string {
	if !p.H.Filter("mc4wp_load_form_scripts", Value{K: Bool, B: true}).Truthy() {
		return ""
	}
	p.Assets.LoadScripts = true
	if f.setting("email_typo_check").Truthy() {
		p.Assets.TypoChecker = true
	}
	return "<script>" + dummyAPI + "</script>"
}

// TypoDomains is the default list of the typo checker's domains.
var TypoDomains = []string{"gmail.com", "yahoo.com", "hotmail.com", "outlook.com", "icloud.com", "aol.com", "live.com",
	"msn.com", "me.com", "mac.com", "googlemail.com", "ymail.com", "protonmail.com", "mail.com", "gmx.com", "zoho.com"}

// Footer is what load_scripts() enqueues and prints, for the host to
// carry out: whether it runs, the typo checker's localized data, and the
// submitted form's inline script.
type Footer struct {
	Load          bool
	TypoChecker   string // the l10n object as JSON, "" for none
	SubmittedData string // `var mc4wp_submitted_form = ...;`, "" for none
}

// Echo is what load_scripts() prints: the URL fields' script.
func (f Footer) Echo() string {
	if !f.Load {
		return ""
	}
	return "<script>(function() {" + URLFields + "})();</script>"
}

// FooterScripts is load_scripts().
func (p *Plugin) FooterScripts() Footer {
	var out Footer
	if !p.H.Filter("mc4wp_load_form_scripts", Value{K: Bool, B: p.Assets.LoadScripts}).Truthy() {
		return out
	}
	out.Load = true
	if p.Assets.TypoChecker {
		domains := NewArray()
		for _, d := range TypoDomains {
			domains.Append(Str(d))
		}
		l10n := NewArray()
		l10n.Set("suggestion_text", Str("Did you mean %s?"))
		l10n.Set("domains", p.H.Filter("mc4wp_email_typo_checker_domains", ArrV(domains)))
		out.TypoChecker, _ = EncodeJSON(ArrV(l10n))
	}
	if f := p.Submitted; f != nil {
		data := NewArray()
		data.Set("id", IntV(f.ID))
		data.Set("event", Str(f.LastEvent))
		data.Set("data", ArrV(p.Data(f)))
		data.Set("element_id", f.Config.ElementID)
		data.Set("auto_scroll", Value{K: Bool, B: true})
		if f.HasErrors() {
			errs := NewArray()
			for _, e := range f.Errors {
				errs.Append(e)
			}
			data.Set("errors", ArrV(errs))
		}
		data.Set("auto_scroll", p.H.Filter("mc4wp_form_auto_scroll", Value{K: Bool, B: true}))
		js, _ := EncodeJSON(ArrV(data))
		out.SubmittedData = "var mc4wp_submitted_form = " + js + ";"
	}
	p.H.Action("mc4wp_load_form_scripts")
	return out
}

// Stylesheets is load_stylesheets(): the handles and files to enqueue.
func (p *Plugin) Stylesheets() [][2]string {
	stored := castArray(p.H.Call("get_option", Str("mc4wp_form_stylesheets")))
	sheets := castArray(p.H.Filter("mc4wp_form_stylesheets", ArrV(stored)))
	var out [][2]string
	for _, s := range sheets.Values() {
		if s.K == String && (s.S == "basic" || s.S == "themes") {
			out = append(out, [2]string{"mc4wp-form-" + s.S, "assets/css/form-" + s.S + ".css"})
		}
	}
	p.H.Action("mc4wp_load_form_stylesheets", ArrV(sheets))
	return out
}
