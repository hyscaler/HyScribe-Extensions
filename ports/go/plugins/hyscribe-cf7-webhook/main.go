// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe CF7 Webhook: CF7 to Webhook 5.3.1's Webhook tab and webhooks.
// The plugin's own logic is in package wh; this file wires it to the host.
package main

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"hyscribe-cf7-webhook/hs"
	"hyscribe-cf7-webhook/wh"
)

// The callback numbers, the same in every instance.
const (
	cbPanels uint32 = iota
	cbSkipMail
	cbMailSent
	cbResult
	cbCopy
	cbSaved
	cbEnqueue
	cbNotice
	cbDeleteUploads
)

const formType = "wpcf7_contact_form"

// The meta key CF7 saves the property under, and the plugin's daily job.
const (
	metaKey  = "_" + wh.Meta
	cronHook = "ctz_delete_expired_uploads"
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init:       register,
		Deactivate: func() error { hs.Unschedule(cronHook); return nil },
		Callbacks: []hs.Callback{
			cbPanels:        editorPanels,
			cbSkipMail:      skipMail,
			cbMailSent:      mailSent,
			cbResult:        submissionResult,
			cbCopy:          copyForm,
			cbSaved:         saved,
			cbEnqueue:       enqueue,
			cbNotice:        notice,
			cbDeleteUploads: deleteUploads,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddFilter("wpcf7_editor_panels", cbPanels, 10, 2) },
		func() error { return hs.AddFilter("wpcf7_skip_mail", cbSkipMail, 10, 2) },
		func() error { return hs.AddAction("wpcf7_mail_sent", cbMailSent, 10, 2) },
		// PHP sets the submission's status before CF7 builds its result.
		func() error { return hs.AddFilter("wpcf7_submission_result", cbResult, math.MinInt32, 2) },
		func() error { return hs.AddFilter("wpcf7_copy", cbCopy, 10, 2) },
		func() error { return hs.AddAction("wpcf7_after_save", cbSaved, 10, 1) },
		func() error { return hs.AddAction("admin_enqueue_scripts", cbEnqueue, 10, 1) },
		func() error { return hs.AddAction("admin_notices", cbNotice, 10, 0) },
		func() error { return hs.AddAction("wp_ajax_ctz_delete_uploads", cbDeleteUploads, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// A fresh instance serves each request, so these last across its hooks:
// a copy's original form, and a failed webhook's status and message.
var (
	copiedFrom int64
	failure    *string
)

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

func fromHost(v hs.Value) wh.Value {
	switch v.F0 {
	case hs.KindBool:
		return wh.Value{K: wh.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return wh.IntV(v.F1)
	case hs.KindFloat:
		return wh.Value{K: wh.Float, F: v.F2}
	case hs.KindText:
		return wh.Str(v.F3)
	case hs.KindJSON:
		x, _ := wh.DecodeJSON(v.F3)
		return x
	}
	return wh.Value{}
}

func toJSON(v wh.Value) hs.Value {
	raw, _ := wh.EncodeJSON(v)
	return hs.JSON(raw)
}

func object(raw string) *wh.Array {
	if v, _ := wh.DecodeJSON(raw); v.K == wh.Arr {
		return v.A
	}
	return wh.NewArray()
}

func get(a *wh.Array, key string) wh.Value {
	v, _ := a.Get(key)
	return v
}

func text(name string, args ...hs.Value) string {
	v, _ := hs.Get(name, args...)
	return fromHost(v).String()
}

// formOf is a form as the Contact Forms port hands it to a hook, its ID 0
// for one not saved.
func formOf(v hs.Value) (*wh.Array, int64) {
	form := fromHost(v)
	if form.K != wh.Arr {
		return wh.NewArray(), 0
	}
	return form.A, wh.Intval(get(form.A, "id"))
}

// stored is CF7's retrieve_property( 'ctz_zapier' ): the meta, or the
// older one without its underscore.
func stored(id int64) wh.Value {
	for _, key := range []string{metaKey, wh.Meta} {
		if values := hs.PostMeta(id, key); id > 0 && len(values) > 0 {
			return fromHost(values[0])
		}
	}
	return wh.Value{}
}

func adminEmail() string { return text("get_bloginfo", hs.Text("admin_email")) }

func properties(id int64) *wh.Array { return wh.FormProperties(stored(id), adminEmail()) }

// template is the form-tags of a form's template text.
func template(form *wh.Array, id int64) []wh.Tag {
	if props := get(form, "properties"); props.K == wh.Arr {
		return wh.Scan(get(props.A, "form").String())
	}
	if values := hs.PostMeta(id, "_form"); len(values) > 0 {
		return wh.Scan(fromHost(values[0]).String())
	}
	return nil
}

// editorPanels is wpcf7_editor_panels(): the Webhook panel, its markup as
// webhook_panel_html() prints it, and the form's tags for the templates.
func editorPanels(args []hs.Value) (hs.Value, error) {
	panels := fromHost(arg(args, 0))
	if panels.K != wh.Arr {
		panels = wh.ArrV(wh.NewArray())
	}
	form, id := formOf(arg(args, 1))
	tags := template(form, id)
	p := wh.Panel{
		Props:     properties(id),
		Tags:      tags,
		ID:        id,
		CanManage: hs.Can("manage_options"),
		Nonce:     hs.CreateNonce("ctz_delete_uploads_" + strconv.FormatInt(id, 10)),
		Donate:    !fromHost(hs.ApplyFilters("ctz_remove_donation_alert", hs.Bool(false))).Truthy(),
		// The port keeps no uploads, and cannot list or delete PHP's.
		DeleteDisabled: true,
		Summary:        "This port sends no files, so it keeps none; files kept by the PHP plugin stay where they are.",
	}
	panel := wh.NewArray()
	panel.Set("title", wh.Str("Webhook"))
	panel.Set("callback", wh.Str("CFTZ_Module_CF7::webhook_panel_html"))
	panel.Set("content", wh.Str(p.HTML()))
	panels.A.Set("webhook-panel", wh.ArrV(panel))
	return toJSON(panels), nil
}

func skipMail(args []hs.Value) (hs.Value, error) {
	_, id := formOf(arg(args, 1))
	skip := wh.SkipMail(fromHost(arg(args, 0)), properties(id))
	if skip.K == wh.Bool {
		return hs.Bool(skip.B), nil
	}
	return arg(args, 0), nil
}

// copyForm is the copy's wpcf7_copy: the form it was copied from, whose
// settings the copy's save writes, as CF7 copies its properties.
func copyForm(args []hs.Value) (hs.Value, error) {
	_, copiedFrom = formOf(arg(args, 1))
	return arg(args, 0), nil
}

// saved stores the ctz_zapier property on wpcf7_after_save: a copy's from
// its original, an editor save through wpcf7_save_contact_form().
func saved(args []hs.Value) (hs.Value, error) {
	_, id := formOf(arg(args, 0))
	if post, ok := hs.GetPost(id); id <= 0 || !ok || post.PostType != formType {
		return hs.Null(), nil
	}
	props := properties(id)
	switch {
	case copiedFrom != 0:
		props = properties(copiedFrom)
	case hs.Can("wpcf7_edit_contact_form", hs.Int(id)):
		posted, err := hs.PostJSON()
		if err != nil {
			return hs.Null(), err
		}
		props = wh.Save(object(posted), props, hs.Can("manage_options"), wh.Sanitizers{
			Text:     func(s string) string { return text("sanitize_text_field", hs.Text(s)) },
			Textarea: func(s string) string { return wh.SanitizeTextarea(s, stripTags) },
			URL:      func(s string) string { return wh.EscURLRaw(s, escURL) },
		})
	}
	return hs.Null(), hs.UpdatePostMeta(id, metaKey, toJSON(wh.Stored(wh.ArrV(props))))
}

func stripTags(s string) string { return text("wp_strip_all_tags", hs.Text(s)) }

func escURL(s string) string { return text("esc_url", hs.Text(s)) }

// enqueue is admin_enqueue_scripts() on Contact Form 7's screens, with
// select2 from the package and an empty templates list.
func enqueue(args []hs.Value) (hs.Value, error) {
	if !strings.Contains(fromHost(arg(args, 0)).String(), "wpcf7") {
		return hs.Null(), nil
	}
	steps := []func() error{
		func() error {
			return hs.Register(hs.Style, "ctz-select2-style", "select2/select2.min.css", nil, wh.Version, "all")
		},
		func() error { return hs.Enqueue(hs.Style, "ctz-select2-style") },
		// hs-admin takes no style dependencies; the order of the calls keeps select2's first.
		func() error {
			return hs.Register(hs.Style, "ctz-admin-style", "modules/cf7/admin/assets/admin.css", nil, wh.Version, "all")
		},
		func() error { return hs.Enqueue(hs.Style, "ctz-admin-style") },
		func() error {
			return hs.Register(hs.Script, "ctz-select2-script", "select2/select2.min.js", []string{"jquery"},
				wh.Version, "false")
		},
		func() error { return hs.Enqueue(hs.Script, "ctz-select2-script") },
		func() error {
			return hs.Register(hs.Script, "ctz-admin-script", "modules/cf7/admin/assets/admin.js",
				[]string{"ctz-select2-script"}, wh.Version, "true")
		},
		func() error { return hs.Enqueue(hs.Script, "ctz-admin-script") },
		func() error {
			templates := text("content_url", hs.Text("plugins/hyscribe-cf7-webhook/templates.json"))
			return hs.Localize("ctz-admin-script", "CTZ_ADMIN", wh.AdminL10n(templates))
		},
		// The panel adds these in PHP; hs-admin takes inline scripts here only.
		func() error {
			tags, ok := editorTags(object(hs.GetJSON()))
			if !ok {
				return nil
			}
			return hs.AddInline("ctz-admin-script", wh.AdminTags(tags), true)
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return hs.Null(), err
		}
	}
	return hs.Null(), nil
}

// editorTags is the form-tags of the form Contact Form 7's editor shows: the
// one ?post= names, or the default template's for a new form.
func editorTags(query *wh.Array) ([]wh.Tag, bool) {
	page := get(query, "page").String()
	if id, ok := query.Get("post"); ok && page == "wpcf7" {
		return template(wh.NewArray(), wh.Absint(id)), true
	}
	return wh.Scan(newFormTags), page == "wpcf7-new"
}

// The form-tags of WPCF7_ContactFormTemplate::form().
const newFormTags = "[text* your-name] [email* your-email] [text* your-subject] [textarea your-message] [submit]"

// notice is check_cf7_plugin().
func notice([]hs.Value) (hs.Value, error) {
	if !hs.Can("activate_plugins") {
		return hs.Null(), nil
	}
	active, _ := hs.Get("is_plugin_active", hs.Text("contact-form-7/wp-contact-form-7.php"))
	if fromHost(active).Truthy() {
		return hs.Null(), nil
	}
	link := escURL(text("admin_url", hs.Text("plugins.php")))
	return hs.Text(wh.Notice(plugins(hs.Server("REQUEST_URI")), link)), nil
}

// plugins is whether a request is for the Plugins screen.
func plugins(uri string) bool {
	path, _, _ := strings.Cut(uri, "?")
	return strings.HasSuffix(path, "/plugins.php") || strings.HasSuffix(path, "/plugins")
}

// deleteUploads is wp_ajax_ctz_delete_uploads(), its checks as PHP's; the
// port keeps no uploads and has none of PHP's to delete.
func deleteUploads([]hs.Value) (hs.Value, error) {
	posted, _ := hs.PostJSON()
	id := wh.Absint(get(object(posted), "form_id"))
	nonce := wh.AjaxNonce(object(hs.RequestJSON()), "nonce")
	if !hs.VerifyNonce(nonce, "ctz_delete_uploads_"+strconv.FormatInt(id, 10)) || !hs.Can("manage_options") {
		return hs.Null(), hs.SendJSON(403, `{"success":false}`)
	}
	if post, ok := hs.GetPost(id); id == 0 || !ok || post.PostType != formType {
		return hs.Null(), hs.SendJSON(404, `{"success":false}`)
	}
	return hs.Null(), hs.SendJSON(501, `{"success":false,"data":{"message":"This port keeps no uploaded files and cannot delete those of the PHP plugin."}}`)
}

// specials is wpcf7_special_mail_tags for the webhook: the Contact Forms
// port's answers, then other extensions' callbacks.
func specials(submission *wh.Array) wh.SpecialFunc {
	tags := get(submission, "special_mail_tags")
	sp := wh.Specials{Tags: tags.A}
	return func(name string, given wh.Value) (wh.Value, error) {
		v, err := sp.Value(name, given)
		if err != nil {
			return v, err
		}
		tag := wh.NewArray()
		tag.Set("tag", wh.Str("["+name+"]"))
		tag.Set("name", wh.Str(name))
		filtered := hs.ApplyFilters("wpcf7_special_mail_tags", toJSON(v), hs.Text(name), hs.Bool(false), toJSON(wh.ArrV(tag)))
		return fromHost(filtered), nil
	}
}

// mailSent is wpcf7_mail_sent(): each webhook sent, a failure mailed and
// the submission failed with the form's message.
func mailSent(args []hs.Value) (hs.Value, error) {
	form, id := formOf(arg(args, 0))
	props := properties(id)
	if !wh.CanSubmit(props) {
		return hs.Null(), nil
	}
	submission := fromHost(arg(args, 1))
	if submission.K != wh.Arr {
		return hs.Null(), errors.New("the submission did not cross")
	}
	formArg := arg(args, 0)
	data, dataErr := collect(form, id, props, submission.A, formArg)
	var errs []*wh.Failure
	urls := get(props, "hook_url")
	if urls.K != wh.Arr {
		list := wh.NewArray()
		list.Append(urls)
		urls = wh.ArrV(list)
	}
	for _, url := range urls.A.Values() {
		if !url.Truthy() {
			continue
		}
		hook := url.String()
		f := dataErr
		if f == nil {
			hook = wh.HookURL(hook, data, func(value, placeholder, key string) string {
				return fromHost(hs.ApplyFilters("ctz_hook_url_placeholder", hs.Text(value), hs.Text(placeholder),
					hs.Text(key), toJSON(wh.ArrV(data)))).String()
			})
			hs.DoAction("ctz_trigger_webhook", toJSON(wh.ArrV(data)), hs.Text(hook), toJSON(wh.ArrV(props)), formArg)
			f = trigger(data, hook, props, form, id, submission.A, formArg)
		}
		if f == nil {
			continue
		}
		errs = append(errs, f)
		exception := toJSON(wh.ArrV(f.JSON()))
		mails := fromHost(hs.ApplyFilters("ctz_trigger_webhook_error_mails", toJSON(get(props, "error_mails")), exception))
		notify(mails, form, id, hook, f)
		message := wh.FailureMessage(submission.A)
		message = fromHost(hs.ApplyFilters("ctz_trigger_webhook_error_message", hs.Text(message), exception)).String()
		if wh.Str(message).Truthy() {
			failure = &message
			break
		}
	}
	if len(errs) > 0 {
		list := wh.NewArray()
		for _, f := range errs {
			list.Append(wh.ArrV(f.JSON()))
		}
		hs.DoAction("ctz_trigger_webhook_errors", toJSON(wh.ArrV(list)), formArg)
	}
	return hs.Null(), nil
}

// collect is the data the webhooks send: the special mail-tags', then the
// fields', each through its filter.
func collect(form *wh.Array, id int64, props, submission *wh.Array, formArg hs.Value) (*wh.Array, *wh.Failure) {
	raw, err := hs.PostJSON()
	if err != nil {
		return nil, wh.Failed(err.Error())
	}
	post := object(raw)
	special := specials(submission)
	smt, err := wh.SpecialData(props, post, special)
	if err != nil {
		return nil, wh.Failed(err.Error())
	}
	smt = filtered("ctz_get_data_from_special_mail_tags", smt, formArg)
	fields, err := wh.FormData(template(form, id), post)
	if err != nil {
		return nil, wh.Failed(err.Error())
	}
	fields = filtered("ctz_get_data_from_contact_form", fields, formArg)
	// $_POST's invalid UTF-8 is still there and would break the JSON body.
	return wh.Scrub(wh.ArrV(wh.ArrayMerge(smt, fields))).A, nil
}

func filtered(hook string, data *wh.Array, formArg hs.Value) *wh.Array {
	if v := fromHost(hs.ApplyFilters(hook, toJSON(wh.ArrV(data)), formArg)); v.K == wh.Arr {
		return v.A
	}
	return wh.NewArray()
}

// trigger is pull_the_trigger(): the request sent and its answer checked.
func trigger(data *wh.Array, hook string, props, form *wh.Array, id int64, submission *wh.Array,
	formArg hs.Value) *wh.Failure {
	if fromHost(hs.ApplyFilters("ctz_ignore_default_webhook", hs.Bool(false))).Truthy() {
		return nil
	}
	charset := fromHost(hs.Option("blog_charset")).String()
	args, f := wh.Args(data, props, template(form, id), charset, specials(submission))
	if f != nil {
		return f
	}
	dataJSON := toJSON(wh.ArrV(data))
	hook = fromHost(hs.ApplyFilters("ctz_hook_url", hs.Text(hook), dataJSON)).String()
	if v := fromHost(hs.ApplyFilters("ctz_post_request_args", toJSON(wh.ArrV(args)), toJSON(wh.ArrV(props)),
		formArg, hs.Text(hook), dataJSON)); v.K == wh.Arr {
		args = v.A
	}
	got, f := send(hook, args)
	result := hs.Null()
	if got != nil {
		result = toJSON(wh.ArrV(got.JSON()))
	} else {
		result = toJSON(wh.ArrV(f.JSON()))
	}
	hs.DoAction("ctz_post_request_result", result, hs.Text(hook))
	if fromHost(hs.ApplyFilters("ctz_post_request_ignore_errors", hs.Bool(false), hs.Text(hook), result, formArg)).Truthy() {
		return nil
	}
	if f != nil {
		return f
	}
	return wh.Check(got, args, get(props, "accepted_statuses"))
}

// send is wp_safe_remote_request( $hook, $args ): the host's client,
// after the URL checks PHP makes before a lookup.
func send(hook string, args *wh.Array) (*wh.Response, *wh.Failure) {
	refused := func(message string) *wh.Failure { return wh.HTTPFailed(message, args) }
	url, ok := wh.URL(hook, args)
	if !ok {
		return nil, refused("A GET's body must be a JSON object or list to be sent as query params.")
	}
	if !wh.ValidURL(url, text("home_url")) {
		return nil, refused("A valid URL was not provided.")
	}
	if host, pending := hs.HostPending(url); pending {
		return nil, refused("The webhook's host " + host + " awaits the site owner's approval on the plugin's Permissions screen.")
	}
	method, headers, body, timeout := wh.Outgoing(args)
	got, err := hs.Send(method, url, headers, body, timeout)
	if err != nil {
		return nil, refused(err.Error())
	}
	return &wh.Response{Code: int64(got.Status), Headers: got.Headers, Body: got.Body}, nil
}

// notify is trigger_error_notification().
func notify(mails wh.Value, form *wh.Array, id int64, hook string, f *wh.Failure) {
	if !mails.Truthy() {
		return
	}
	var to []string
	if mails.K == wh.Arr {
		for _, m := range mails.A.Values() {
			to = append(to, m.String())
		}
	} else {
		to = strings.Split(mails.String(), ",")
	}
	subject, body := wh.Notification(strconv.FormatInt(id, 10), get(form, "title").String(),
		text("get_bloginfo", hs.Text("name")), hook, f)
	_, _ = hs.Mail(to, subject, body)
}

// submissionResult gives a submission whose webhook failed the status and
// message wpcf7_mail_sent() set.
func submissionResult(args []hs.Value) (hs.Value, error) {
	result := fromHost(arg(args, 0))
	if failure == nil || result.K != wh.Arr {
		return arg(args, 0), nil
	}
	result.A.Set("status", wh.Str("mail_failed"))
	result.A.Set("message", wh.Str(*failure))
	return toJSON(result), nil
}
