// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe CF7 Redirect: Redirection for Contact Form 7 3.2.21's redirect
// and honeypot actions: the redirect in the feedback the Contact Form 7
// port answers, the honeypot's fields and their check, the Actions panel
// of the form editor with its saves and Ajax actions, its query argument
// and date shortcodes, its scripts and a page of the stored actions. The
// plugin's own logic is in package rd; this file wires it to the host.
package main

import (
	"strconv"
	"strings"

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
	cbPanels
	cbAdminFooter
	cbAfterSave
	cbProperties
	cbValidate
	cbFooter
	cbAdminEnqueue
	cbAdd
	cbDelete
	cbDuplicate
	cbOrder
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
			cbPanels:         panels,
			cbAdminFooter:    adminFooter,
			cbAfterSave:      afterSave,
			cbProperties:     properties,
			cbValidate:       validate,
			cbFooter:         footer,
			cbAdminEnqueue:   adminEnqueue,
			cbAdd:            ajax(rd.AddAction),
			cbDelete:         ajax(rd.DeleteAction),
			cbDuplicate:      ajax(rd.DuplicateAction),
			cbOrder:          ajax(rd.SetMenuOrder),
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
		func() error { return hs.AddFilter("wpcf7_editor_panels", cbPanels, 10, 2) },
		func() error { return hs.AddFilter("wpcf7_admin_footer", cbAdminFooter, 10, 2) },
		func() error { return hs.AddAction("wpcf7_after_save", cbAfterSave, 10, 1) },
		func() error { return hs.AddFilter("wpcf7_contact_form_properties", cbProperties, 10, 2) },
		func() error { return hs.AddFilter("wpcf7_validate", cbValidate, 10, 2) },
		func() error { return hs.AddAction("wp_footer", cbFooter, 10, 0) },
		func() error { return hs.AddAction("admin_enqueue_scripts", cbAdminEnqueue, 10, 1) },
		func() error { return hs.AddAction("wp_ajax_wpcf7r_add_action", cbAdd, 10, 0) },
		func() error { return hs.AddAction("wp_ajax_wpcf7r_delete_action", cbDelete, 10, 0) },
		func() error { return hs.AddAction("wp_ajax_wpcf7r_duplicate_action", cbDuplicate, 10, 0) },
		func() error { return hs.AddAction("wp_ajax_wpcf7r_set_action_menu_order", cbOrder, 10, 0) },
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

// page is the settings page: each form's stored actions, which the form
// editor's Actions panel edits.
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
		a := rd.Action{ID: int64(p.ID), Title: p.Title, MenuOrder: int64(p.MenuOrder), Fields: map[string]string{}}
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

// The form editor: the Actions panel, its templates in the footer, the
// actions' fields saved with the form and the panel's Ajax actions.

// editedForm is the form of a Contact Forms hook's JSON: its ID and its
// template.
func editedForm(v hs.Value) (int64, string) {
	form := fromHost(v)
	if form.K != rd.Arr {
		return 0, ""
	}
	id, _ := form.A.Get("id")
	props, _ := form.A.Get("properties")
	template := ""
	if props.K == rd.Arr {
		t, _ := props.A.Get("form")
		template = t.String()
	}
	return rd.Intval(id), template
}

// panelActions are a form's actions of the default rule, active or not,
// in the query's order, each with its meta.
func panelActions(form int64) []rd.Action {
	id := strconv.FormatInt(form, 10)
	found := hs.Posts(`{"post_type":"` + rd.PostType + `","post_status":"private","posts_per_page":-1,` +
		`"orderby":"menu_order","order":"ASC","ignore_sticky_posts":true,"no_found_rows":true,"meta_query":[` +
		`{"key":"wpcf7_id","value":"` + id + `"},{"key":"wpcf7_rule_id","value":"default"}]}`)
	var out []rd.Action
	for _, p := range found {
		if a, ok := rd.LoadAction(store{}, int64(p.ID)); ok {
			out = append(out, a)
		}
	}
	return out
}

// pages are get_pages(): the published pages by title.
func pages() []rd.Page {
	var out []rd.Page
	for _, p := range hs.Posts(`{"post_type":"page","post_status":"publish","posts_per_page":-1,` +
		`"orderby":"title","order":"ASC","ignore_sticky_posts":true,"no_found_rows":true}`) {
		out = append(out, rd.Page{ID: int64(p.ID), Parent: int64(p.Parent), Title: p.Title})
	}
	return out
}

// editor draws the panel's markup on a screen: Contact Form 7's edit
// screen, toplevel_page_wpcf7, or admin-ajax.
func editor(screen string) rd.Editor {
	return rd.Editor{Pages: pages(), Rand: hs.Rand, Screen: screen}
}

func text(name string, args ...hs.Value) string {
	return fromHost(host{}.get(name, args...)).String()
}

// referer is what wp_referer_field() prints: the request's URI without
// its own referer argument.
func referer() string {
	uri := hs.Server("REQUEST_URI")
	if removed := text("remove_query_arg", hs.Text("_wp_http_referer"), hs.Text(uri)); removed != "" {
		return removed
	}
	return uri
}

func mailTags(form int64, template string) rd.MailTags {
	if form <= 0 {
		return rd.MailTags{}
	}
	return rd.FormMailTags(template)
}

// panels is add_panel(): the Actions panel, its content what
// create_panel_inputs() prints.
func panels(args []hs.Value) (hs.Value, error) {
	given := fromHost(arg(args, 0))
	if given.K != rd.Arr {
		return arg(args, 0), nil
	}
	form, template := editedForm(arg(args, 1))
	content := rd.NewFormPanel
	if form > 0 {
		head := rd.PanelHead{FormID: form, MetaboxNonce: hs.CreateNonce("wpcf7_redirect_page_metaboxes"),
			ActionsNonce: hs.CreateNonce("manage_cf7_redirect"), Referer: referer(),
			AddonsURL: rd.EscAttr(text("admin_url", hs.Text("admin.php?page=wpcf7r-dashboard#addons")))}
		content = editor("toplevel_page_wpcf7").Panel(head, rd.PanelActions(panelActions(form)), mailTags(form, template))
	}
	panel := rd.NewArray()
	panel.Set("title", rd.Str("Actions"))
	panel.Set("callback", rd.Str("create_panel_inputs"))
	panel.Set("content", rd.Str(content))
	given.A.Set("redirect-panel", rd.ArrV(panel))
	return toHost(given), nil
}

// adminFooter is html_fregments() on admin_footer, after what is printed.
func adminFooter(args []hs.Value) (hs.Value, error) {
	form, template := editedForm(arg(args, 1))
	return hs.Text(fromHost(arg(args, 0)).String() + rd.Footer(mailTags(form, template))), nil
}

// afterSave is store_meta() on wpcf7_after_save.
func afterSave(args []hs.Value) (hs.Value, error) {
	form, _ := editedForm(arg(args, 0))
	if form <= 0 {
		return hs.Null(), nil
	}
	return hs.Null(), rd.Save(store{}, form, posted())
}

func posted() *rd.Array {
	v, _ := rd.DecodeJSON(hs.PostJSON())
	if v.K != rd.Arr {
		return rd.NewArray()
	}
	return v.A
}

// ajax answers one of the panel's Ajax actions.
func ajax(action func(rd.Store, rd.AjaxRequest) (rd.Answer, error)) hs.Callback {
	return func([]hs.Value) (hs.Value, error) {
		r := rd.AjaxRequest{Posted: posted(), Editor: editor("admin-ajax"), Tags: func(form int64) rd.MailTags {
			for _, v := range hs.PostMeta(form, "_form") {
				return rd.FormMailTags(fromHost(v).String())
			}
			return rd.FormMailTags("")
		}}
		answer, err := action(store{}, r)
		switch {
		case err != nil && strings.Contains(err.Error(), "Unported("):
			// A write the host does not port yet, such as a private
			// post of the action type: not handled, rather than "0".
			return hs.Null(), hs.NotHandled()
		case err != nil:
			return hs.Null(), err
		case answer.NotHandled:
			return hs.Null(), hs.NotHandled()
		case answer.Status != 0:
			return hs.Null(), hs.Respond(answer.Status, answer.Type, answer.Body)
		}
		return hs.Null(), nil
	}
}

// adminEnqueue is enqueue_backend() on Contact Form 7's edit screens.
func adminEnqueue([]hs.Value) (hs.Value, error) {
	get, _ := rd.DecodeJSON(hs.GetJSON())
	page, post := "", rd.Value{}
	if get.K == rd.Arr {
		v, _ := get.A.Get("page")
		page = v.String()
		post, _ = get.A.Get("post")
	}
	if !(page == "wpcf7" && post.Truthy()) && page != "wpcf7-new" {
		return hs.Null(), nil
	}
	const version = "1234bf03925bd5c9faf4"
	libs := []struct{ handle, src string }{
		{"wpcf7-backend-lib-select2", "assets/lib/select2/select2.min.js"},
		{"wpcf7-backend-lib-validate", "assets/lib/jquery-validate/jquery.validate.min.js"},
		{"wpcf7-backend-lib-methods", "assets/lib/jquery-validate/additional-methods.min.js"},
	}
	steps := []func() error{
		func() error {
			return hs.Register(hs.Style, "admin-build", "build/assets/backend-script.css", nil, version, "all")
		},
		func() error { return hs.Enqueue(hs.Style, "admin-build") },
	}
	deps := []string{"jquery", "jquery-ui-core", "jquery-ui-sortable", "wp-color-picker"}
	for _, lib := range libs {
		steps = append(steps,
			func() error { return hs.Register(hs.Script, lib.handle, lib.src, nil, version, "true") },
			func() error { return hs.Enqueue(hs.Script, lib.handle) })
		deps = append(deps, lib.handle)
	}
	steps = append(steps,
		func() error {
			return hs.Register(hs.Script, "admin-build-js", "build/assets/backend-script.js", deps, version, "true")
		},
		func() error { return hs.Enqueue(hs.Script, "admin-build-js") },
		func() error {
			return hs.Localize("admin-build-js", "rcf7Data", `{"labels":{"selectField":"Select Field"}}`)
		})
	for _, step := range steps {
		if err := step(); err != nil {
			return hs.Null(), err
		}
	}
	return hs.Null(), nil
}

// The honeypot on the front end.

type honeypots struct{}

func (honeypots) Names(id int64) rd.Value {
	for _, v := range hs.PostMeta(id, "honeypot_names") {
		return fromHost(v)
	}
	return rd.Str("")
}

func (honeypots) SaveNames(id int64, names []string) error {
	list := rd.NewArray()
	for _, n := range names {
		list.Append(rd.Str(n))
	}
	return hs.UpdatePostMeta(id, "honeypot_names", toHost(rd.ArrV(list)))
}

func (honeypots) Rand(min, max int64) int64 { return hs.Rand(min, max) }

// properties is render_actions_elements(), which PHP adds outside the
// admin only.
func properties(args []hs.Value) (hs.Value, error) {
	props := fromHost(arg(args, 0))
	if props.K != rd.Arr || hs.Conditional("is_admin") {
		return arg(args, 0), nil
	}
	form, _ := editedForm(arg(args, 1))
	if err := plugin.Properties(honeypots{}, props.A, form); err != nil {
		return arg(args, 0), err
	}
	return toHost(props), nil
}

// validate is handle_validation_actions() on wpcf7_validate, over the
// posted data as Contact Form 7 keeps it: each value with its white space
// stripped.
func validate(args []hs.Value) (hs.Value, error) {
	invalid := fromHost(arg(args, 0))
	form, _ := rd.DecodeJSON(hs.PostJSON())
	if invalid.K != rd.Arr || form.K != rd.Arr {
		return arg(args, 0), nil
	}
	id, _ := form.A.Get("_wpcf7")
	data := rd.NewArray()
	for i := 0; i < form.A.Len(); i++ {
		k, v := form.A.At(i)
		if strings.HasPrefix(k.String(), "_") {
			continue
		}
		if v.K == rd.String {
			v = rd.Str(rd.StripWS(v.S))
		}
		data.SetKey(k, v)
	}
	return toHost(rd.ArrV(plugin.Validate(honeypots{}, invalid.A, rd.Intval(id), data))), nil
}

// footer is render_callback_once()'s wp_footer: the honeypots' styles.
func footer([]hs.Value) (hs.Value, error) {
	return hs.Text(plugin.FooterStyles(honeypots{})), nil
}

// store answers rd.Store through the SDK.
type store struct{}

func (store) Post(id int64) (rd.StoredPost, bool) {
	p, ok := hs.GetPost(id)
	if !ok {
		return rd.StoredPost{}, false
	}
	return rd.StoredPost{Type: p.PostType, Title: p.Title, Name: p.Name, Status: p.Status, Content: p.Content,
		Excerpt: p.Excerpt, Parent: int64(p.Parent), MenuOrder: int64(p.MenuOrder)}, true
}

// Meta reads the keys of a post's rows in their order, then each key's
// values as get_post_meta() unserializes them.
func (store) Meta(id int64) []rd.MetaRow {
	rows, err := hs.Query("SELECT meta_key FROM `"+hs.Prefix()+"postmeta` WHERE post_id = %d ORDER BY meta_id",
		hs.Int(id))
	if err != nil {
		return nil
	}
	values := map[string][]hs.Value{}
	var out []rd.MetaRow
	for _, r := range rows {
		key := r[0]
		if _, read := values[key]; !read {
			values[key] = hs.PostMeta(id, key)
		}
		if list := values[key]; len(list) > 0 {
			out = append(out, rd.MetaRow{Key: key, Value: fromHost(list[0])})
			values[key] = list[1:]
		}
	}
	return out
}

func (store) UpdateMeta(id int64, key string, value rd.Value) error {
	return hs.UpdatePostMeta(id, key, toHost(value))
}

func (store) DeleteMeta(id int64, key string) error { return hs.DeletePostMeta(id, key) }

func (store) Insert(postarr *rd.Array) (int64, error) {
	raw, _ := rd.EncodeJSON(rd.ArrV(postarr))
	return hs.Insert(raw)
}

func (store) UpdatePost(postarr *rd.Array) error {
	raw, _ := rd.EncodeJSON(rd.ArrV(postarr))
	return hs.UpdatePost(raw)
}

func (store) Trash(id int64) bool { return hs.Trash(id) }

func (store) SetMenuOrder(id, order int64) error {
	_, err := hs.Query("UPDATE `"+hs.Prefix()+"posts` SET `menu_order` = %d WHERE `ID` = %d",
		hs.Int(order), hs.Int(id))
	return err
}

func (store) Can(capability string, id int64) bool {
	if id == 0 {
		return hs.Can(capability)
	}
	return hs.Can(capability, hs.Int(id))
}

func (store) VerifyNonce(nonce, action string) bool { return hs.VerifyNonce(nonce, action) }

func (store) SanitizeText(s string) string {
	return host{}.Call("sanitize_text_field", rd.Str(s)).String()
}
