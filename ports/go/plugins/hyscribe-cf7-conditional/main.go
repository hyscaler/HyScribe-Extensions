// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe CF7 Conditional Fields: Conditional Fields for Contact Form 7
// 2.8.10's groups in the forms the Contact Form 7 port prints, required
// fields of hidden groups left out of validation and hidden groups left
// out of the mail, its front end script, a settings page and the editor
// of each form's conditions. The plugin's own logic is in package cf; this
// file wires it to the host.
package main

import (
	"hyscribe-cf7-conditional/cf"
	"hyscribe-cf7-conditional/hs"
)

// The callback numbers, the same in every instance.
const (
	cbProperties uint32 = iota
	cbHiddenFields
	cbValidate
	cbMailTag
	cbEnqueue
	cbAdminStyle
	cbAdminScript
	cbDismiss
	cbPage
	cbEditor
	cbEditorLoad
)

// The conditions editor's page, its hook suffix, and the post type of the
// forms it edits.
const (
	editorSlug = "wpcf7cf-conditions"
	editorHook = "settings_page_" + editorSlug
	formType   = "wpcf7_contact_form"
)

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbProperties:   properties,
			cbHiddenFields: hiddenFields,
			cbValidate:     validate,
			cbMailTag:      mailTag,
			cbEnqueue:      enqueue,
			cbAdminStyle:   adminStyle,
			cbAdminScript:  adminScript,
			cbDismiss:      dismiss,
			cbPage:         page,
			cbEditor:       editor,
			cbEditorLoad:   editorLoad,
		},
	})
}

func register() error {
	steps := []func() error{
		func() error { return hs.AddFilter("wpcf7_contact_form_properties", cbProperties, 10, 2) },
		func() error { return hs.AddFilter("wpcf7_form_hidden_fields", cbHiddenFields, 10, 1) },
		func() error { return hs.AddFilter("wpcf7_validate", cbValidate, 2, 2) },
		func() error { return hs.AddFilter("wpcf7_mail_tag_replaced", cbMailTag, 10, 4) },
		func() error { return hs.AddAction("wp_enqueue_scripts", cbEnqueue, 20, 0) },
		func() error { return hs.AddAction("admin_enqueue_scripts", cbAdminStyle, 10, 1) },
		func() error { return hs.AddAction("admin_enqueue_scripts", cbAdminScript, 11, 1) },
		func() error { return hs.AddAction("wp_ajax_wpcf7cf_dismiss_notice", cbDismiss, 10, 0) },
		func() error { return hs.RegisterSetting(cf.OptionName, cf.OptionName) },
		func() error {
			return hs.AddSubmenuPage("options-general.php", "Conditional Fields", "Conditional Fields",
				"publish_pages", "wpcf7cf", cbPage)
		},
		func() error {
			return hs.AddSubmenuPage("options-general.php", cf.Heading, "Form Conditions",
				"wpcf7_edit_contact_forms", editorSlug, cbEditor)
		},
		func() error { return hs.AddAction("load-"+editorHook, cbEditorLoad, 10, 0) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

// A fresh instance serves each request, so these last across the hooks of
// one submission: the form Contact Form 7 last read, which it then prints
// or submits, and the fields whose errors validation dropped.
var (
	currentForm int64
	skipped     []string
)

func arg(args []hs.Value, i int) hs.Value {
	if i < len(args) {
		return args[i]
	}
	return hs.Null()
}

func fromHost(v hs.Value) cf.Value {
	switch v.F0 {
	case hs.KindBool:
		return cf.Value{K: cf.Bool, B: v.F1 != 0}
	case hs.KindInt:
		return cf.IntV(v.F1)
	case hs.KindFloat:
		return cf.Value{K: cf.Float, F: v.F2}
	case hs.KindText:
		return cf.Str(v.F3)
	case hs.KindJSON:
		x, _ := cf.DecodeJSON(v.F3)
		return x
	}
	return cf.Value{}
}

func toJSON(a *cf.Array) hs.Value {
	raw, _ := cf.EncodeJSON(cf.ArrV(a))
	return hs.JSON(raw)
}

// object is a superglobal's JSON as an array, empty where it is none.
func object(raw string) *cf.Array {
	if v, _ := cf.DecodeJSON(raw); v.K == cf.Arr {
		return v.A
	}
	return cf.NewArray()
}

func posted() *cf.Array { return object(hs.PostJSON()) }

func has(a *cf.Array, key string) bool {
	_, ok := a.Get(key)
	return ok
}

func readPosted() cf.Posted {
	template := ""
	if values := hs.PostMeta(currentForm, "_form"); len(values) > 0 {
		template = fromHost(values[0]).String()
	}
	return cf.ReadPosted(posted(), template)
}

// properties is wpcf7cf_properties(), and on a submission
// hide_hidden_mail_fields(), which PHP runs on wpcf7_before_send_mail.
func properties(args []hs.Value) (hs.Value, error) {
	props := fromHost(arg(args, 0))
	if form := fromHost(arg(args, 1)); form.K == cf.Arr {
		id, _ := form.A.Get("id")
		currentForm = cf.Intval(id)
	}
	if props.K != cf.Arr {
		return arg(args, 0), nil
	}
	if !hs.Conditional("is_admin") || hs.Conditional("wp_doing_ajax") {
		form, _ := props.A.Get("form")
		props.A.Set("form", cf.Str(cf.FormHTML(form.String())))
	}
	if submitted := posted(); has(submitted, "_wpcf7") {
		p := readPosted()
		parser := cf.MailParser{Hidden: p.Hidden, Visible: p.Visible, Repeaters: p.Repeaters,
			Posted: submitted, MaxRepeaters: maxRepeaters}
		parser.StripMails(props.A)
	}
	return toJSON(props.A), nil
}

func maxRepeaters() int64 {
	return cf.Intval(fromHost(hs.ApplyFilters("wpcf7cf_max_repeater_count", hs.Int(200))))
}

// defaults is wpcf7cf_get_default_settings(); an answer of its filter
// that is no array keeps them.
func defaults() *cf.Array {
	d := cf.DefaultSettings()
	if filtered := fromHost(hs.ApplyFilters("wpcf7cf_default_options", toJSON(d))); filtered.K == cf.Arr {
		return filtered.A
	}
	return d
}

func settings() *cf.Array {
	saved, _ := hs.Option(cf.OptionName)
	return cf.Settings(defaults(), fromHost(saved))
}

func hiddenFields(args []hs.Value) (hs.Value, error) {
	fields := cf.NewArray()
	if given := fromHost(arg(args, 0)); given.K == cf.Arr {
		fields = given.A
	}
	conditions := cf.Value{}
	if values := hs.PostMeta(currentForm, "wpcf7cf_options"); len(values) > 0 {
		conditions = fromHost(values[0])
	}
	return toJSON(cf.HiddenFields(fields, currentForm, cf.Conditions(conditions), settings())), nil
}

// validate is skip_validation_for_hidden_fields() and the wpcf7cf_validate
// filter it applies.
func validate(args []hs.Value) (hs.Value, error) {
	result := arg(args, 0)
	if invalid := fromHost(result); invalid.K == cf.Arr {
		var kept *cf.Array
		kept, skipped = cf.SkipHidden(invalid.A, readPosted().HiddenFields)
		result = toJSON(kept)
	}
	return hs.ApplyFilters("wpcf7cf_validate", result, arg(args, 1)), nil
}

// mailTag is blank_skipped_mail_tag().
func mailTag(args []hs.Value) (hs.Value, error) {
	if tag := fromHost(arg(args, 3)); tag.K == cf.Arr {
		field, _ := tag.A.Get("field_name")
		for _, name := range skipped {
			if field.K == cf.String && field.S == name {
				return hs.Text(""), nil
			}
		}
	}
	return arg(args, 0), nil
}

func truthy(v hs.Value) bool { return fromHost(v).Truthy() }

// enqueue is wpcf7cf_do_enqueue_scripts().
func enqueue([]hs.Value) (hs.Value, error) {
	if hs.Conditional("is_admin") {
		return hs.Null(), nil
	}
	if truthy(hs.ApplyFilters("wpcf7cf_load_js", hs.Bool(true))) {
		if err := hs.Register(hs.Script, "wpcf7cf-scripts", "js/scripts.js",
			[]string{"jquery", "contact-form-7"}, cf.Version, "true"); err != nil {
			return hs.Null(), err
		}
		if err := hs.Enqueue(hs.Script, "wpcf7cf-scripts"); err != nil {
			return hs.Null(), err
		}
		ajax, _ := hs.Get("admin_url", hs.Text("admin-ajax.php"))
		l10n := cf.NewArray()
		l10n.Set("ajaxurl", cf.Str(fromHost(ajax).String()))
		raw, _ := cf.EncodeJSON(cf.ArrV(l10n))
		if err := hs.Localize("wpcf7cf-scripts", "wpcf7cf_global_settings", raw); err != nil {
			return hs.Null(), err
		}
	}
	if truthy(hs.ApplyFilters("wpcf7cf_load_css", hs.Bool(true))) {
		if err := hs.Register(hs.Style, "cf7cf-style", "style.css", nil, cf.Version, "all"); err != nil {
			return hs.Null(), err
		}
		return hs.Null(), hs.Enqueue(hs.Style, "cf7cf-style")
	}
	return hs.Null(), nil
}

// adminStyle is wpcf7cf_load_page_options_wp_admin_style().
func adminStyle([]hs.Value) (hs.Value, error) {
	if err := hs.Register(hs.Style, "wpcf7cf_admin_css", "admin-style.css", nil, cf.Version, "all"); err != nil {
		return hs.Null(), err
	}
	return hs.Null(), hs.Enqueue(hs.Style, "wpcf7cf_admin_css")
}

// adminScript is wpcf7cf_admin_enqueue_scripts(): the script for every
// admin page, which dismisses the plugin's notices, and on the editor of a
// form wpcf7cf_admin_enqueue_form_edit_scripts()'s, which builds the rules
// from the text and back. That script runs where Contact Form 7's admin
// script defined `wpcf7`, so the page defines it, empty.
func adminScript(args []hs.Value) (hs.Value, error) {
	if err := hs.Register(hs.Script, "cf7cf-scripts-admin-all-pages", "js/scripts_admin_all_pages.js",
		[]string{"jquery"}, cf.Version, "true"); err != nil {
		return hs.Null(), err
	}
	if err := hs.Enqueue(hs.Script, "cf7cf-scripts-admin-all-pages"); err != nil {
		return hs.Null(), err
	}
	if fromHost(arg(args, 0)).String() != editorHook || editedForm() == 0 {
		return hs.Null(), nil
	}
	const handle = "cf7cf-scripts-admin"
	if err := hs.Register(hs.Script, handle, "js/scripts_admin.js",
		[]string{"jquery-ui-autocomplete", "jquery-ui-sortable"}, cf.Version, "true"); err != nil {
		return hs.Null(), err
	}
	if err := hs.Enqueue(hs.Script, handle); err != nil {
		return hs.Null(), err
	}
	raw, _ := cf.EncodeJSON(cf.ArrV(settings()))
	if err := hs.Localize(handle, "wpcf7cf_options_0", raw); err != nil {
		return hs.Null(), err
	}
	return hs.Null(), hs.Localize(handle, "wpcf7", "{}")
}

// sanitized is sanitize_text_field() of a posted value, the host's.
func sanitized(v cf.Value) string {
	answer, _ := hs.Get("sanitize_text_field", hs.Text(v.String()))
	return fromHost(answer).String()
}

// dismiss is wpcf7cf_dismiss_notice(), the Ajax action of the notices'
// close button.
func dismiss([]hs.Value) (hs.Value, error) {
	post := posted()
	nonce, sent := post.Get("nonce")
	if !sent || !hs.VerifyNonce(sanitized(nonce), "wpcf7cf_dismiss_notice") {
		return hs.Null(), hs.SendJSON(`{"success":false,"data":{"message":"Nonce verification failed"}}`)
	}
	id := ""
	if notice, ok := post.Get("noticeId"); ok {
		if id = sanitized(notice); id != "" {
			id = "_" + id
		}
	}
	s := settings()
	s.Set("notice_dismissed"+id, cf.Value{K: cf.Bool, B: true})
	return hs.Null(), hs.UpdateOption(cf.OptionName, toJSON(s))
}

// page is wpcf7cf_options_page() without its reset form.
func page([]hs.Value) (hs.Value, error) {
	_, updated := object(hs.GetJSON()).Get("settings-updated")
	nonce := hs.CreateNonce("wpcf7cf_dismiss_notice")
	return hs.Text(cf.SettingsPage(settings(), defaults(), updated, hs.SettingsFields(cf.OptionName), nonce)), nil
}

// editedForm is the form ?form= names, absint() of it: 0 for none.
func editedForm() int64 {
	id, _ := object(hs.GetJSON()).Get("form")
	n := cf.Intval(id)
	if n < 0 {
		n = -n
	}
	// The smallest integer has no positive form.
	return max(n, 0)
}

// adminURL is admin_url( $path ).
func adminURL(path string) string {
	url, _ := hs.Get("admin_url", hs.Text(path))
	return fromHost(url).String()
}

func editorURL(id int64) string {
	path := "options-general.php?page=" + editorSlug
	if id > 0 {
		path += "&form=" + cf.IntV(id).String()
	}
	return adminURL(path)
}

// first is get_post_meta( $id, $key, true ).
func first(id int64, key string) cf.Value {
	if values := hs.PostMeta(id, key); len(values) > 0 {
		return fromHost(values[0])
	}
	return cf.Value{}
}

// editorLoad is the editor's load- action, Contact Form 7's save of a form
// with the plugin's wpcf7_after_save callback: the nonce, the capability,
// then the posted text parsed into the form's wpcf7cf_options meta.
func editorLoad([]hs.Value) (hs.Value, error) {
	id := editedForm()
	if id == 0 {
		return hs.Null(), nil
	}
	if post, ok := hs.GetPost(id); !ok || post.PostType != formType {
		return hs.Null(), hs.WPDie("You attempted to edit an item that does not exist. Perhaps it was deleted?", "", 404)
	}
	submitted := posted()
	if submitted.Len() > 0 {
		nonce, _ := submitted.Get("_wpnonce")
		if !hs.VerifyNonce(nonce.String(), cf.NonceAction(id)) {
			return hs.Null(), hs.WPDie("The link you followed has expired.", "Something went wrong.", 403)
		}
	}
	if !hs.Can("wpcf7_edit_contact_form", hs.Int(id)) {
		return hs.Null(), hs.WPDie("You are not allowed to edit this item.", "", 403)
	}
	if submitted.Len() == 0 {
		return hs.Null(), nil
	}
	if text, sent := submitted.Get("wpcf7cf-settings-text"); sent {
		if text.K != cf.String {
			return hs.Null(), hs.WPDie("The conditions are not text.", "", 400)
		}
		if err := hs.UpdatePostMeta(id, cf.OptionName, toJSON(cf.ParseConditions(text.S))); err != nil {
			return hs.Null(), err
		}
	}
	return hs.Null(), hs.Redirect(editorURL(id) + "&message=saved")
}

// editor is the editor's page: the contact forms, or the conditions of
// the one ?form= names.
func editor([]hs.Value) (hs.Value, error) {
	id := editedForm()
	if id == 0 {
		var rows []cf.FormRow
		for _, post := range hs.Posts(`{"post_type":"wpcf7_contact_form","post_status":"any","nopaging":true,"orderby":"title","order":"ASC"}`) {
			form := int64(post.ID)
			row := cf.FormRow{Title: post.Title, Conditions: cf.Conditions(first(form, cf.OptionName)).Len()}
			if hs.Can("wpcf7_edit_contact_form", hs.Int(form)) {
				row.Link = editorURL(form)
			}
			rows = append(rows, row)
		}
		return hs.Text(cf.FormsList(rows)), nil
	}
	post, _ := hs.GetPost(id)
	message, _ := object(hs.GetJSON()).Get("message")
	e := cf.Editor{
		Title: post.Title, Template: first(id, "_form").String(),
		Text:   cf.SerializeConditions(cf.Conditions(first(id, cf.OptionName))),
		Action: editorURL(id), Back: editorURL(0), Nonce: hs.CreateNonce(cf.NonceAction(id)),
		TextOnly: cf.TextOnly(settings()), Saved: message.K == cf.String && message.S == "saved",
	}
	return hs.Text(e.Page()), nil
}
