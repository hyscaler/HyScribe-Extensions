// SPDX-License-Identifier: AGPL-3.0-or-later

// HyScribe CF7 Conditional Fields: Conditional Fields for Contact Form 7
// 2.8.11's groups in the forms the Contact Form 7 port prints, required
// fields of hidden groups left out of validation and hidden groups left
// out of the mail, its front end script, a settings page and the
// Conditional fields tab of the port's form editor, which saves and copies
// each form's conditions, with the Conditional group tag generator. The
// plugin's own logic is in package cf; this file wires it to the host.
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
	cbPanels
	cbSaveConditions
	cbCopy
	cbCopied
	cbNotices
	cbTagGenerators
)

// The post type of the forms whose conditions the plugin keeps.
const formType = "wpcf7_contact_form"

func main() {}

func init() {
	hs.Export(hs.Plugin{
		Init: register,
		Callbacks: []hs.Callback{
			cbProperties:     properties,
			cbHiddenFields:   hiddenFields,
			cbValidate:       validate,
			cbMailTag:        mailTag,
			cbEnqueue:        enqueue,
			cbAdminStyle:     adminStyle,
			cbAdminScript:    adminScript,
			cbDismiss:        dismiss,
			cbPage:           page,
			cbPanels:         editorPanels,
			cbSaveConditions: saveConditions,
			cbCopy:           copyConditions,
			cbCopied:         copied,
			cbNotices:        notices,
			cbTagGenerators:  tagGenerators,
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
		func() error { return hs.AddAction("admin_notices", cbNotices, 10, 0) },
		func() error { return hs.RegisterSetting(cf.OptionName, cf.OptionName) },
		func() error {
			return hs.AddSubmenuPage("options-general.php", "Conditional Fields", "Conditional Fields",
				"publish_pages", "wpcf7cf", cbPage)
		},
		func() error { return hs.AddFilter("wpcf7_editor_panels", cbPanels, 10, 1) },
		func() error { return hs.AddAction("wpcf7_after_save", cbSaveConditions, 8, 1) },
		func() error { return hs.AddFilter("wpcf7_copy", cbCopy, 10, 2) },
		func() error { return hs.AddAction("wpcf7_after_save", cbCopied, 10, 1) },
		func() error { return hs.AddFilter("hyscribe_wpcf7_tag_generators", cbTagGenerators, 600, 2) },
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
// admin page, which dismisses the plugin's notices, and on Contact Form 7's
// editor of a form wpcf7cf_admin_enqueue_form_edit_scripts()'s, which
// builds the rules from the text and back where Contact Form 7's admin
// script defined `wpcf7`, as the Contact Forms port's does.
func adminScript([]hs.Value) (hs.Value, error) {
	if err := hs.Register(hs.Script, "cf7cf-scripts-admin-all-pages", "js/scripts_admin_all_pages.js",
		[]string{"jquery"}, cf.Version, "true"); err != nil {
		return hs.Null(), err
	}
	if err := hs.Enqueue(hs.Script, "cf7cf-scripts-admin-all-pages"); err != nil {
		return hs.Null(), err
	}
	if !cf.EditsForm(object(hs.GetJSON())) {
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
	return hs.Null(), hs.Localize(handle, "wpcf7cf_options_0", raw)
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

// notices is the original's admin_notices callback: Contact Form 7 is
// active where the Contact Forms port is, in the plugin file it replaces.
func notices([]hs.Value) (hs.Value, error) {
	if !hs.Can("update_plugins") {
		return hs.Null(), nil
	}
	active, _ := hs.Get("is_plugin_active", hs.Text("contact-form-7/wp-contact-form-7.php"))
	nonce := hs.CreateNonce("wpcf7cf_dismiss_notice")
	return hs.Text(cf.Notices(true, fromHost(active).Truthy(), settings(), nonce)), nil
}

// page is wpcf7cf_options_page() without its reset form.
func page([]hs.Value) (hs.Value, error) {
	_, updated := object(hs.GetJSON()).Get("settings-updated")
	nonce := hs.CreateNonce("wpcf7cf_dismiss_notice")
	return hs.Text(cf.SettingsPage(settings(), defaults(), updated, hs.SettingsFields(cf.OptionName), nonce)), nil
}

// first is get_post_meta( $id, $key, true ).
func first(id int64, key string) cf.Value {
	if values := hs.PostMeta(id, key); len(values) > 0 {
		return fromHost(values[0])
	}
	return cf.Value{}
}

// editorPanels is wpcf7cf_add_conditional_panel(), the panel's markup that
// of wpcf7cf_editor_panel_conditional() for the form ?post= names.
func editorPanels(args []hs.Value) (hs.Value, error) {
	if !hs.Can("wpcf7_edit_contact_forms") {
		return arg(args, 0), nil
	}
	conditions := cf.NewArray()
	if id, ok := object(hs.GetJSON()).Get("post"); ok {
		conditions = cf.Conditions(first(cf.Absint(id), cf.OptionName))
	}
	content := cf.PanelCallback(cf.TextOnly(settings()), cf.SerializeConditions(conditions))
	raw, _ := cf.EncodeJSON(cf.AddPanel(fromHost(arg(args, 0)), content))
	return hs.JSON(raw), nil
}

// tagGenerators is wpcf7cf_add_tag_generator_group(), at the priority the
// original adds it on wpcf7_admin_init: the Conditional group after the
// generators the Contact Forms port hands hyscribe_wpcf7_tag_generators. An
// answer that is no object is handed on as it is.
func tagGenerators(args []hs.Value) (hs.Value, error) {
	given := fromHost(arg(args, 0))
	if given.K != cf.Arr {
		return arg(args, 0), nil
	}
	cf.AddTagGenerator(given.A)
	return toJSON(given.A), nil
}

// savedForm is the ID of the form a wpcf7_after_save hands the plugin, 0
// for one it may not keep conditions of: a contact form the user may edit,
// as Contact Form 7 checked before it saved.
func savedForm(form cf.Value) int64 {
	if form.K != cf.Arr {
		return 0
	}
	id, _ := form.A.Get("id")
	n := cf.Intval(id)
	if post, ok := hs.GetPost(n); n <= 0 || !ok || post.PostType != formType {
		return 0
	}
	if !hs.Can("wpcf7_edit_contact_form", hs.Int(n)) {
		return 0
	}
	return n
}

// saveConditions is the plugin's wpcf7_after_save callback at priority 8:
// the editor's posted text parsed into the form's wpcf7cf_options meta.
func saveConditions(args []hs.Value) (hs.Value, error) {
	conditions, sent := cf.SavedConditions(posted())
	if !sent {
		return hs.Null(), nil
	}
	id := savedForm(fromHost(arg(args, 0)))
	if id == 0 {
		return hs.Null(), nil
	}
	return hs.Null(), hs.UpdatePostMeta(id, cf.OptionName, toJSON(conditions))
}

// copyConditions is wpcf7cf_copy().
func copyConditions(args []hs.Value) (hs.Value, error) {
	duplicate, original := fromHost(arg(args, 0)), fromHost(arg(args, 1))
	if duplicate.K != cf.Arr || original.K != cf.Arr {
		return arg(args, 0), nil
	}
	cf.MarkCopy(duplicate.A, original.A)
	return toJSON(duplicate.A), nil
}

// copied is wpcf7cf_after_save(): a copy takes the original's conditions.
func copied(args []hs.Value) (hs.Value, error) {
	form := fromHost(arg(args, 0))
	if form.K != cf.Arr {
		return hs.Null(), nil
	}
	original, marked := cf.CopiedFrom(form.A)
	if !marked {
		return hs.Null(), nil
	}
	id := savedForm(form)
	if id == 0 {
		return hs.Null(), nil
	}
	return hs.Null(), hs.UpdatePostMeta(id, cf.OptionName, toJSON(cf.Conditions(first(original, cf.OptionName))))
}
