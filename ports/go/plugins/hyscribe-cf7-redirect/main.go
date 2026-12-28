// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe CF7 Redirect: Redirection for Contact Form 7 3.2.20's redirect
// action in the feedback the Contact Form 7 port answers, its query
// argument and date shortcodes, its front end script and a settings page
// of the stored actions. The plugin's own logic is in package rd; this
// file wires it to the host.
package main

import (
	"strconv"

	"hyscribe-cf7-redirect/hs"
	"hyscribe-cf7-redirect/rd"
)

// The callback numbers, the same in every instance.
const (
	cbBeforeSendMail uint32 = iota
	cbFeedback
	cbGetParam
	cbQsDate
	cbEnqueue
	cbPage
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbBeforeSendMail: beforeSendMail,
			cbFeedback:       feedback,
			cbGetParam:       getParam,
			cbQsDate:         qsDate,
			cbEnqueue:        enqueue,
			cbPage:           page,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error {
			return hs.RegisterPostType(rd.PostType, `{"label":"Redirection For Contact Form 7 Actions",`+
				`"description":"Actions","supports":["title","custom_fields","custom-fields"],"hierarchical":true,`+
				`"public":false,"show_ui":false,"show_in_menu":"wpcf7r-dashboard","menu_position":5,`+
				`"show_in_admin_bar":false,"show_in_nav_menus":false,"can_export":false,"has_archive":false,`+
				`"exclude_from_search":false,"publicly_queryable":false,"rewrite":false,"capability_type":"page",`+
				`"show_in_rest":false}`)
		},
		func() error { return hs.AddAction("wpcf7_before_send_mail", cbBeforeSendMail, 10, 3) },
		func() error { return hs.AddFilter("wpcf7_feedback_response", cbFeedback, 10, 2) },
		func() error { return hs.AddShortcode("get_param", cbGetParam) },
		func() error { return hs.AddShortcode("wpcf7r_posted_param", cbGetParam) },
		func() error { return hs.AddShortcode("qs_date", cbQsDate) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 20, 0) },
		func() error {
			return hs.AddMenuPage("", "Redirection settings", "Redirection", "manage_options",
				"wpc7_redirect", cbPage, "dashicons-randomize")
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// plugin is the request's Redirection: a fresh instance serves each
// request, so the actions' results last from the mail hook to the
// feedback response of one submission.
var plugin = &rd.Plugin{Host: host{}}

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

func beforeSendMail(args []hs.Value) (hs.Value, error) {
	plugin.BeforeSendMail(arg(args, 0).F3, arg(args, 2).F3)
	return hs.Null(), nil
}

func feedback(args []hs.Value) (hs.Value, error) {
	response := arg(args, 0)
	if response.F0 != hs.KindJSON {
		return response, nil
	}
	return hs.JSON(plugin.FeedbackResponse(response.F3)), nil
}

func getParam(args []hs.Value) (hs.Value, error) {
	get, _ := rd.DecodeJSON(hs.GetJSON())
	if get.K != rd.Arr {
		get = rd.ArrV(rd.NewArray())
	}
	return hs.Text(plugin.GetParam(fromHost(arg(args, 0)), get.A)), nil
}

func qsDate(args []hs.Value) (hs.Value, error) {
	return hs.Text(plugin.QsDate(fromHost(arg(args, 0)))), nil
}

// enqueue is front_end_scripts(): the script that follows a redirect,
// and its style, where Contact Form 7's script is enqueued. The style is
// registered without PHP's dependency on Contact Form 7's: the host
// enqueues no page style that needs another, and Contact Form 7's is
// enqueued before this runs, so it is printed first as in PHP.
func enqueue([]hs.Value) (hs.Value, error) {
	if !hs.ScriptIs("contact-form-7", "enqueued") || hs.ScriptIs("wpcf7-redirect-script", "enqueued") {
		return hs.Null(), nil
	}
	const version = "2c532d7e2be36f6af233"
	if err := hs.Register(hs.Style, "wpcf7-redirect-script-frontend", "build/assets/frontend-script.css",
		nil, version, "all"); err != nil {
		return hs.Null(), err
	}
	if err := hs.Enqueue(hs.Style, "wpcf7-redirect-script-frontend"); err != nil {
		return hs.Null(), err
	}
	if err := hs.Register(hs.Script, "wpcf7-redirect-script", "build/assets/frontend-script.js",
		[]string{"jquery", "contact-form-7"}, version, "true"); err != nil {
		return hs.Null(), err
	}
	if err := hs.Enqueue(hs.Script, "wpcf7-redirect-script"); err != nil {
		return hs.Null(), err
	}
	ajax := fromHost(host{}.get("admin_url", hs.Text("admin-ajax.php"))).String()
	l10n, _ := rd.EncodeJSON(rd.ArrV(object("ajax_url", ajax)))
	return hs.Null(), hs.Localize("wpcf7-redirect-script", "wpcf7r", l10n)
}

func object(key, value string) *rd.Array {
	a := rd.NewArray()
	a.Set(key, rd.Str(value))
	return a
}

// page is the settings page: each form's stored actions.
func page([]hs.Value) (hs.Value, error) {
	all := actions(`{"post_type":"` + rd.PostType + `","post_status":"private","posts_per_page":-1,` +
		`"orderby":"menu_order","order":"ASC","ignore_sticky_posts":true,"no_found_rows":true}`)
	title := func(id int64) string {
		if p, ok := hs.GetPost(id); ok {
			return p.Title
		}
		return ""
	}
	return hs.Text(rd.SettingsPage(rd.Forms(all, title))), nil
}

// actions are the posts a query finds, each with the meta the port reads.
func actions(query string) []rd.Action {
	var out []rd.Action
	for _, p := range hs.Posts(query) {
		a := rd.Action{ID: int64(p.ID), Title: p.Title, Fields: map[string]string{}}
		for _, key := range rd.Fields {
			if values := hs.PostMeta(a.ID, key); len(values) > 0 {
				a.Fields[key] = fromHost(values[0]).String()
			}
		}
		out = append(out, a)
	}
	return out
}

func fromHost(v hs.Value) rd.Value {
	switch v.F0 {
	case hs.KindBool:
		return rd.Value{K: rd.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return rd.IntV(v.F1)
	case hs.KindFloat:
		return rd.Value{K: rd.Float, F: v.F2}
	case hs.KindText:
		return rd.Str(v.F3)
	case hs.KindJSON:
		x, _ := rd.DecodeJSON(v.F3)
		return x
	}
	return rd.Value{}
}

func toHost(v rd.Value) hs.Value {
	switch v.K {
	case rd.Bool:
		return hs.Bool(v.B)
	case rd.Int:
		return hs.Int(v.I)
	case rd.Float:
		return hs.Float(v.F)
	case rd.String:
		return hs.Text(v.S)
	case rd.Arr:
		if raw, ok := rd.EncodeJSON(v); ok {
			return hs.JSON(raw)
		}
	}
	return hs.Null()
}

// host answers package rd through the SDK.
type host struct{}

func (host) get(name string, args ...hs.Value) hs.Value {
	v, err := hs.Get(name, args...)
	if err != nil {
		return hs.Null()
	}
	return v
}

func (h host) Call(name string, args ...rd.Value) rd.Value {
	in := make([]hs.Value, len(args))
	for i, a := range args {
		in[i] = toHost(a)
	}
	return fromHost(h.get(name, in...))
}

func (host) Actions(form int64) []rd.Action {
	id := strconv.FormatInt(form, 10)
	return actions(`{"post_type":"` + rd.PostType + `","post_status":"private","posts_per_page":-1,` +
		`"orderby":"menu_order","order":"ASC","ignore_sticky_posts":true,"no_found_rows":true,"meta_query":[` +
		`{"key":"wpcf7_id","value":"` + id + `"},{"key":"wpcf7_rule_id","value":"default"},` +
		`{"key":"action_status","value":"on"}]}`)
}

func (host) GMDate(format string) string { return hs.GMDate(format) }
