// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe MC4WP: Mailchimp for WordPress 4.15.1's sign-up forms, their
// submission to Mailchimp, the comment form's checkbox, the campaign
// archive and the API settings page. The plugin's own logic is in package
// mc; this file wires it to the host.
package main

import (
	_ "embed"
	"strconv"

	"hyscribe-mc4wp/hs"
	"hyscribe-mc4wp/mc"
)

const (
	menuSlug = "mailchimp-for-wp"
	version  = mc.Version
	refresh  = "mc4wp_refresh_mailchimp_lists"
	queued   = "mc4wp_integration_subscribe"
	restNS   = "mc4wp/v1"
)

// The callback numbers, the same in every instance.
const (
	cbFormShortcode uint32 = iota
	cbCampaignsShortcode
	cbFormBlock
	cbCampaignsBlock
	cbRenderForm
	cbRenderCampaigns
	cbParseRequest
	cbEnqueue
	cbFooter
	cbHead
	cbCommentSubmit
	cbCommentForm
	cbRefresh
	cbQueued
	cbRest
	cbAnyone
	cbPage
	cbSanitize
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:       register,
		Activate:   activate,
		Deactivate: func() error { hs.Unschedule(refresh); return nil },
		Callbacks: []hs.Callback{
			cbFormShortcode:      formShortcode,
			cbCampaignsShortcode: campaignsShortcode,
			cbFormBlock:          formBlock,
			cbCampaignsBlock:     campaignsBlock,
			cbRenderForm:         renderForm,
			cbRenderCampaigns:    renderCampaigns,
			cbParseRequest:       parseRequest,
			cbEnqueue:            enqueue,
			cbFooter:             footer,
			cbHead:               head,
			cbCommentSubmit:      commentSubmit,
			cbCommentForm:        commentForm,
			cbRefresh:            refreshLists,
			cbQueued:             backgroundSubscribe,
			cbRest:               restForm,
			cbAnyone:             func([]hs.Value) (hs.Value, error) { return hs.Bool(true), nil },
			cbPage:               page,
			cbSanitize:           sanitize,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error {
			return hs.RegisterPostType(mc.PostType, `{"labels":{"name":"Mailchimp Sign-up Forms","singular_name":"Sign-up Form"},`+
				`"public":false,"capability_type":"mc4wp-form","map_meta_cap":true}`)
		},
		func() error { return hs.AddShortcode("mc4wp_form", cbFormShortcode) },
		func() error { return hs.AddShortcode("mc4wp_campaigns", cbCampaignsShortcode) },
		func() error { return hs.RegisterBlock("blocks/form", cbFormBlock) },
		func() error { return hs.RegisterBlock("blocks/campaigns", cbCampaignsBlock) },
		func() error { return hs.AddFilter("render_block_mailchimp-for-wp/form", cbRenderForm, 10, 2) },
		func() error { return hs.AddFilter("render_block_mailchimp-for-wp/campaigns", cbRenderCampaigns, 10, 2) },
		func() error { return hs.AddAction("parse_request", cbParseRequest, 10, 0) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 10, 0) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 10, 0) },
		func() error { return hs.AddAction("wp_head", cbHead, 10, 0) },
		func() error { return hs.AddFilter("comment_form_submit_field", cbCommentSubmit, 90, 1) },
		func() error { return hs.AddAction("comment_form", cbCommentForm, 90, 0) },
		func() error { return hs.AddAction(refresh, cbRefresh, 10, 0) },
		func() error { return hs.AddAction(queued, cbQueued, 10, 1) },
		func() error {
			return hs.RegisterRoute(restNS, "/form", []string{"POST"}, cbRest, cbAnyone, "{}")
		},
		func() error {
			return hs.AddMenuPage("", "Mailchimp for WP", "MC4WP", "manage_options", menuSlug, cbPage, "dashicons-email-alt")
		},
		func() error { return hs.RegisterSetting("mc4wp_settings", "mc4wp", cbSanitize) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// registerAssets is register_scripts(), on wp_enqueue_scripts as in PHP;
// both scripts are deferred.
func registerAssets() error {
	if err := hs.Register(hs.Script, "mc4wp-forms-api", "assets/js/forms.js", nil, version, "true"); err != nil {
		return err
	}
	if err := hs.AddData("mc4wp-forms-api", "strategy", "defer"); err != nil {
		return err
	}
	if err := hs.Register(hs.Script, "mc4wp-email-typo-checker", "assets/js/email-typo-checker.js", nil, version, "true"); err != nil {
		return err
	}
	return hs.AddData("mc4wp-email-typo-checker", "strategy", "defer")
}

// activate schedules the daily refresh of the lists, tomorrow between
// midnight and 6:59 in the site's time zone, as PHP does.
func activate() error {
	now := hs.Time()
	local := mc.Intval(fromHost(hs.CurrentTime("timestamp")))
	offset := local - now
	midnight := (local/86400 + 1) * 86400
	h, m := rand(0, 6, 3), rand(0, 59, 0)
	return hs.Schedule(midnight+h*3600+m*60-offset, "daily", refresh)
}

func rand(lo, hi, fallback int64) int64 {
	v, err := hs.Get("wp_rand", hs.Int(lo), hs.Int(hi))
	if err != nil {
		return fallback
	}
	return mc.Intval(fromHost(v))
}

// plugin is the request's MC4WP: a fresh instance serves each request.
var plugin *mc.Plugin

func current() *mc.Plugin {
	if plugin == nil {
		plugin = mc.New(host{}, request(), store{})
	}
	return plugin
}

func request() *mc.Req {
	decode := func(raw string) *mc.Array {
		v, ok := mc.DecodeJSON(raw, true)
		if !ok || v.K != mc.Arr {
			return mc.NewArray()
		}
		return v.A
	}
	return &mc.Req{
		Post: decode(hs.PostJSON()),
		Get:  decode(hs.GetJSON()),
		Server: mc.Server{
			UserAgent:  hs.Server("HTTP_USER_AGENT"),
			RemoteAddr: hs.Server("REMOTE_ADDR"),
			RequestURI: hs.Server("REQUEST_URI"),
			// v0.2.8 serves neither; empty, the form answers as to a browser.
			Accept:         hs.Server("HTTP_ACCEPT"),
			AcceptLanguage: hs.Server("HTTP_ACCEPT_LANGUAGE"),
		},
	}
}

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

// atts is a shortcode's or a block's attributes over the defaults, as
// shortcode_atts() merges them.
func atts(v hs.Value, defaults ...string) *mc.Array {
	given := castArray(fromHost(v))
	out := mc.NewArray()
	for i := 0; i < len(defaults); i += 2 {
		value := mc.Str(defaults[i+1])
		if x, ok := given.Get(defaults[i]); ok {
			value = x
		}
		out.Set(defaults[i], value)
	}
	return out
}

func castArray(v mc.Value) *mc.Array {
	if v.K == mc.Arr {
		return v.A
	}
	return mc.NewArray()
}

var formDefaults = []string{"id", "", "lists", "", "email_type", "", "element_id", "", "element_class", ""}

func formShortcode(args []hs.Value) (hs.Value, error) {
	return hs.Text(current().Shortcode(atts(arg(args, 0), formDefaults...))), nil
}

func campaignsShortcode(args []hs.Value) (hs.Value, error) {
	return hs.Text(current().Campaigns(mc.CampaignAtts(fromHost(arg(args, 0))))), nil
}

// rendered is set when the host called a block's render callback, so the
// render_block fallback (for a host that does not, v0.2.8) leaves it.
var rendered bool

func formBlock(args []hs.Value) (hs.Value, error) {
	rendered = true
	return hs.Text(current().Shortcode(atts(arg(args, 0), formDefaults...))), nil
}

func campaignsBlock(args []hs.Value) (hs.Value, error) {
	rendered = true
	return hs.Text(current().Campaigns(mc.CampaignAtts(fromHost(arg(args, 0))))), nil
}

func blockAttrs(block hs.Value) hs.Value {
	attrs, _ := castArray(fromHost(block)).Get("attrs")
	return toHost(attrs)
}

func renderForm(args []hs.Value) (hs.Value, error) {
	if rendered {
		rendered = false
		return arg(args, 0), nil
	}
	return formBlock([]hs.Value{blockAttrs(arg(args, 1))})
}

func renderCampaigns(args []hs.Value) (hs.Value, error) {
	if rendered {
		rendered = false
		return arg(args, 0), nil
	}
	return campaignsBlock([]hs.Value{blockAttrs(arg(args, 1))})
}

// parseRequest is the listener, which PHP runs on init: a form posted to
// any page is handled there, and a success with a redirect URL ends the
// request.
func parseRequest([]hs.Value) (hs.Value, error) {
	p := current()
	out, handled := p.Listen()
	if handled && out.Redirect != "" {
		_ = hs.Redirect(out.Redirect, 302)
	}
	return hs.Null(), nil
}

// restForm is handle_endpoint(), the listener run first as PHP's init
// runs it before the route.
func restForm([]hs.Value) (hs.Value, error) {
	p := current()
	if p.Submitted == nil {
		if out, _ := p.Listen(); out.Redirect != "" {
			return hs.JSON(`{"status":302,"headers":{"Location":` + quote(out.Redirect) + `},"data":null}`), nil
		}
	}
	status, code, message := p.Endpoint()
	if status == 200 {
		return hs.JSON(`{"status":200,"headers":{},"data":true}`), nil
	}
	c, _ := mc.EncodeJSON(code)
	return hs.JSON(`{"code":` + c + `,"message":` + quote(message) + `,"data":{"status":` + strconv.Itoa(status) + `}}`), nil
}

func quote(s string) string {
	q, _ := mc.EncodeJSON(mc.Str(s))
	return q
}

// enqueue is load_stylesheets().
func enqueue([]hs.Value) (hs.Value, error) {
	if err := registerAssets(); err != nil {
		return hs.Null(), err
	}
	for _, s := range current().Stylesheets() {
		if hs.Register(hs.Style, s[0], s[1], nil, version, "all") == nil {
			_ = hs.Enqueue(hs.Style, s[0])
		}
	}
	return hs.Null(), nil
}

// footer is load_scripts(): the scripts enqueued, the URL fields' script
// printed.
func footer([]hs.Value) (hs.Value, error) {
	f := current().FooterScripts()
	if !f.Load {
		return hs.Null(), nil
	}
	_ = hs.Enqueue(hs.Script, "mc4wp-forms-api")
	if f.TypoChecker != "" {
		_ = hs.Enqueue(hs.Script, "mc4wp-email-typo-checker")
		_ = hs.Localize("mc4wp-email-typo-checker", "mc4wp_email_typo_checker", f.TypoChecker)
	}
	if f.SubmittedData != "" {
		if hs.Register(hs.Script, "mc4wp-forms-submitted", "assets/js/forms-submitted.js", []string{"mc4wp-forms-api"}, version, "true") == nil {
			_ = hs.AddData("mc4wp-forms-submitted", "strategy", "defer")
			_ = hs.Enqueue(hs.Script, "mc4wp-forms-submitted")
			_ = hs.AddInline(hs.Script, "mc4wp-forms-submitted", f.SubmittedData, true)
		}
	}
	return hs.Text(f.Echo()), nil
}

//go:embed mc/checkbox-reset.css
var checkboxReset string

// head is print_css_reset() of the comment form's checkbox.
func head([]hs.Value) (hs.Value, error) {
	if i := current().Integration("wp-comment-form"); i != nil {
		return hs.Text(i.CSSReset(checkboxReset)), nil
	}
	return hs.Null(), nil
}

func commentSubmit(args []hs.Value) (hs.Value, error) {
	return hs.Text(current().CommentSubmitField(fromHost(arg(args, 0)).String())), nil
}

func commentForm([]hs.Value) (hs.Value, error) {
	return hs.Text(current().CommentForm()), nil
}

func refreshLists([]hs.Value) (hs.Value, error) {
	current().RefreshLists()
	return hs.Null(), nil
}

func backgroundSubscribe(args []hs.Value) (hs.Value, error) {
	current().BackgroundSubscribe(castArray(fromHost(arg(args, 0))))
	return hs.Null(), nil
}

func page([]hs.Value) (hs.Value, error) {
	action, _ := hs.Get("admin_url", hs.Text("options.php"))
	return hs.Text(current().SettingsPage(hs.SettingsFields("mc4wp_settings"), action.F3)), nil
}

func sanitize(args []hs.Value) (hs.Value, error) {
	return toHost(mc.ArrV(mc.SaveSettings(current().H, fromHost(arg(args, 0))))), nil
}

// fromHost is a value the host handed over as package mc reads PHP's.
func fromHost(v hs.Value) mc.Value {
	switch v.F0 {
	case hs.KindBool:
		return mc.Value{K: mc.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return mc.IntV(v.F1)
	case hs.KindFloat:
		return mc.Value{K: mc.Float, F: v.F2}
	case hs.KindText:
		return mc.Str(v.F3)
	case hs.KindJSON:
		x, _ := mc.DecodeJSON(v.F3, true)
		return x
	}
	return mc.Value{}
}

// toHost is a value of package mc as the host takes it.
func toHost(v mc.Value) hs.Value {
	switch v.K {
	case mc.Bool:
		return hs.Bool(v.B)
	case mc.Int:
		return hs.Int(v.I)
	case mc.Float:
		return hs.Float(v.F)
	case mc.String:
		return hs.Text(v.S)
	case mc.Arr:
		raw, ok := mc.EncodeJSON(v)
		if ok {
			return hs.JSON(raw)
		}
	}
	return hs.Null()
}

// host answers package mc through the SDK.
type host struct{}

func (host) Call(name string, args ...mc.Value) mc.Value {
	str := func(i int) string {
		if i < len(args) {
			return args[i].String()
		}
		return ""
	}
	switch name {
	case "get_option":
		if v, ok := hs.GetOption(str(0)); ok {
			return fromHost(v)
		}
		return mc.Value{}
	case "current_user_can":
		return mc.Value{K: mc.Bool, B: hs.Can(str(0))}
	case "current_time":
		return fromHost(hs.CurrentTime(str(0)))
	case "date_i18n":
		return fromHost(hs.DateI18n(str(0), mc.Intval(args[1])))
	case "cookie":
		if v, ok := hs.Cookie(str(0)); ok {
			return mc.Str(v)
		}
		return mc.Value{}
	case "user_property":
		return property("wp_get_current_user", str(0), str(1))
	case "post_property":
		return property("get_queried_object", str(0), str(1))
	case "wp_kses":
		v, err := hs.Get(name, hs.Text(str(0)), hs.Text(str(1)))
		if err != nil {
			return mc.Str("")
		}
		return fromHost(v)
	}
	in := make([]hs.Value, len(args))
	for i, a := range args {
		in[i] = toHost(a)
	}
	v, err := hs.Get(name, in...)
	if err != nil {
		return mc.Value{}
	}
	return fromHost(v)
}

// property is a field of the current user or the queried post, default
// when the host does not answer it. A visitor is WP_User 0: its ID is set
// to 0, its other fields are not.
func property(source, name, def string) mc.Value {
	v, err := hs.Get(source)
	if err != nil {
		return mc.Str(def)
	}
	o := castArray(fromHost(v))
	if id, _ := o.Get("ID"); source == "wp_get_current_user" && mc.Intval(id) == 0 {
		if name == "ID" {
			return mc.IntV(0)
		}
		return mc.Str(def)
	}
	if x, ok := o.Get(name); ok && x.K != mc.Null && x.K != mc.Arr {
		return x
	}
	return mc.Str(def)
}

func (host) Time() int64 { return hs.Time() }

func (host) Filter(hook string, v mc.Value, args ...mc.Value) mc.Value {
	in := make([]hs.Value, len(args))
	for i, a := range args {
		in[i] = toHost(a)
	}
	return fromHost(hs.ApplyFilters(hook, toHost(v), in...))
}

func (host) Action(hook string, args ...mc.Value) {
	in := make([]hs.Value, len(args))
	for i, a := range args {
		in[i] = toHost(a)
	}
	hs.DoAction(hook, in...)
}

func (host) Send(r mc.Request) (mc.Response, error) {
	got, err := hs.Send(r.Method, r.URL, r.Headers, r.Body, uint32(r.Timeout))
	if err != nil {
		return mc.Response{}, err
	}
	return mc.Response{Status: int(got.Status), Body: got.Body}, nil
}

func (host) Transient(name string) (mc.Value, bool) {
	v, ok := hs.GetTransient(name)
	if !ok {
		return mc.Value{}, false
	}
	return fromHost(v), true
}

func (host) SetTransient(name string, v mc.Value, ttl int64) { hs.SetTransient(name, toHost(v), ttl) }
func (host) DeleteTransient(name string)                     { hs.DeleteTransient(name) }

// store reads forms from the host's posts and meta.
type store struct{}

func (store) FormPost(id int64) (mc.Post, bool) {
	p, ok := hs.GetPost(id)
	if !ok {
		return mc.Post{}, false
	}
	post := mc.Post{ID: int64(p.ID), Type: p.PostType, Status: p.Status, Title: p.Title, Content: p.Content,
		TextMeta: map[string]string{}}
	if values := hs.PostMeta(id, "_mc4wp_settings"); len(values) > 0 {
		post.SettingsMeta, post.HasSettings = fromHost(values[0]), true
	}
	messages := mc.DefaultMessages()
	for i := 0; i < messages.Len(); i++ {
		k, _ := messages.At(i)
		if values := hs.PostMeta(id, "text_"+k.String()); len(values) > 0 {
			post.TextMeta[k.String()] = fromHost(values[0]).String()
		}
	}
	return post, true
}

func (store) FirstForm() int64 {
	found := hs.Posts(`{"post_type":"` + mc.PostType + `","post_status":"publish","posts_per_page":1,"orderby":"ID","order":"ASC","no_found_rows":true}`)
	if len(found) == 0 {
		return 0
	}
	return int64(found[0].ID)
}
