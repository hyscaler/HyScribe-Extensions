// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import "strings"

// The editor's writes: the actions' fields saved with the form
// (WPCF7R_Form::store_meta() on wpcf7_after_save) and the Ajax actions of
// the Actions panel (WPCF7r_Utils' add, delete, duplicate and order),
// with the plugin's nonces and capability checks.

// FormType is Contact Form 7's post type.
const FormType = "wpcf7_contact_form"

// StoredPost is what get_post() answers of a post the writes read.
type StoredPost struct {
	Type, Title, Name, Status, Content, Excerpt string
	Parent, MenuOrder                           int64
}

// MetaRow is a meta row of a post: its key and its value, unserialized.
type MetaRow struct {
	Key   string
	Value Value
}

// Store is what the writes ask of WordPress. Values handed to UpdateMeta
// and the post arrays are slashed where PHP's are, as the host unslashes
// them as update_post_meta() and wp_insert_post() do.
type Store interface {
	Post(id int64) (StoredPost, bool)
	// Meta is a post's meta rows in the order they were added, of the keys
	// the port may read.
	Meta(id int64) []MetaRow
	UpdateMeta(id int64, key string, value Value) error
	DeleteMeta(id int64, key string) error
	// Insert is wp_insert_post( $postarr ): the new post's ID.
	Insert(postarr *Array) (int64, error)
	// UpdatePost is wp_update_post( $postarr ).
	UpdatePost(postarr *Array) error
	// Trash is wp_trash_post( $id ): whether it trashed the post.
	Trash(id int64) bool
	// SetMenuOrder is $wpdb->update( $wpdb->posts, array( 'menu_order' =>
	// $order ), array( 'ID' => $id ) ).
	SetMenuOrder(id, order int64) error
	// Can is current_user_can( $capability ), of the post id when id is
	// not 0.
	Can(capability string, id int64) bool
	VerifyNonce(nonce, action string) bool
	// SanitizeText is sanitize_text_field().
	SanitizeText(s string) string
}

// Answer is how an Ajax action ends: with a response, with HyScribe's 501
// page for a request the port does not handle, or, neither set, by
// returning to admin-ajax.php, which prints 0.
type Answer struct {
	Status     uint16
	Type, Body string
	NotHandled bool
}

func (a Answer) Done() bool { return a.Status != 0 || a.NotHandled }

func sendJSON(body string) Answer {
	return Answer{Status: 200, Type: "application/json; charset=UTF-8", Body: body}
}

// refused is wpcf7_validate_nonce()'s answer to a bad nonce.
var refused = Answer{Status: 403, Type: "text/html; charset=UTF-8", Body: "You are not allowed to access."}

// isNumeric is is_numeric() of a text.
func isNumeric(s string) bool {
	t := strings.TrimLeft(s, " \t\n\r\v\f")
	t = strings.TrimRight(t, " \t\n\r\v\f")
	i := 0
	if i < len(t) && (t[i] == '+' || t[i] == '-') {
		i++
	}
	digits := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
		digits++
	}
	if i < len(t) && t[i] == '.' {
		i++
		for i < len(t) && t[i] >= '0' && t[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(t) && (t[i] == 'e' || t[i] == 'E') {
		i++
		if i < len(t) && (t[i] == '+' || t[i] == '-') {
			i++
		}
		exp := i
		for i < len(t) && t[i] >= '0' && t[i] <= '9' {
			i++
		}
		if i == exp {
			return false
		}
	}
	return i == len(t)
}

// numericID is a posted ID as current_user_can_post() takes it:
// is_numeric() and (int), 0 for anything else.
func numericID(v Value) int64 {
	switch v.K {
	case Int:
		return v.I
	case String:
		if isNumeric(v.S) {
			return stringToInt(v.S)
		}
	}
	return 0
}

// canPost is current_user_can_post( $id, $types, $capability ).
func canPost(st Store, id int64, postType, capability string) bool {
	if id <= 0 {
		return false
	}
	p, ok := st.Post(id)
	return ok && p.Type == postType && st.Can(capability, id)
}

// firstMeta is get_post_meta( $id, $key, true ).
func firstMeta(st Store, id int64, key string) Value {
	for _, row := range st.Meta(id) {
		if row.Key == key {
			return row.Value
		}
	}
	return Str("")
}

// canAction is current_user_can_action( $id, $capability ): an action the
// user may act on, of a form they may edit.
func canAction(st Store, id Value, capability string) bool {
	n := numericID(id)
	return canPost(st, n, PostType, capability) &&
		canPost(st, numericID(firstMeta(st, n, "wpcf7_id")), FormType, "wpcf7_edit_contact_form")
}

// LoadAction is an action post with its meta as WPCF7R_Action reads it,
// each key's first value.
func LoadAction(st Store, id int64) (Action, bool) {
	p, ok := st.Post(id)
	if !ok || p.Type != PostType {
		return Action{}, false
	}
	a := Action{ID: id, Title: p.Title, MenuOrder: p.MenuOrder, Fields: map[string]string{}}
	for _, row := range st.Meta(id) {
		if _, set := a.Fields[row.Key]; !set {
			a.Fields[row.Key] = row.Value.String()
		}
	}
	return a, true
}

// fieldNames are the names of each drawn type's fields, which
// delete_all_fields() deletes before a save.
var fieldNames = map[string][]string{
	"redirect": {"use_external_url", "page_id", "external_url", "redirect_as_x_form_encoded_url", "open_in_new_tab",
		"open_in_new_tab_notice", "http_build_query", "http_build_query_selectively", "url_encode",
		"http_build_query_selectively_fields", "get_param_shortcode", "delay_redirect_seconds", "action_status",
		"disable_default_email", "conditional_logic_upsell", "blocks"},
	"honeypot": {"general-alert", "action_status", "conditional_logic_upsell", "blocks"},
}

// Keys are the meta keys the port writes: the fields of the types it
// draws, the title a save keeps as a field, an action's own keys and the
// form's settings. A posted key that is none of them is left out.
var Keys = func() map[string]bool {
	keys := map[string]bool{"post_title": true, "wpcf7_id": true, "wpcf7_rule_id": true, "action_type": true,
		"honeypot_names": true, "_wpcf7_redirect_redirect_type": true, "_wpcf7_redirect_blocks": true}
	for _, names := range fieldNames {
		for _, n := range names {
			keys[n] = true
		}
	}
	return keys
}()

// Slash is wp_slash() of a posted value.
func Slash(v Value) Value {
	switch v.K {
	case String:
		return Str(Addslashes(v.S))
	case Arr:
		out := NewArray()
		for i := 0; i < v.A.Len(); i++ {
			k, x := v.A.At(i)
			out.SetKey(k, Slash(x))
		}
		return ArrV(out)
	}
	return v
}

// Save is store_meta() on wpcf7_after_save of the form saved, over the
// posted fields ($_POST, unslashed): the actions the user may edit, of a
// type the port draws, each field deleted, then each posted one stored.
func Save(st Store, form int64, posted *Array) error {
	data, ok := posted.Get("wpcf7-redirect")
	if !ok || !data.Truthy() {
		return nil
	}
	nonce, _ := posted.Get("wpcf7_redirect_page_metaboxes_nonce")
	if nonce.K != String || !st.VerifyNonce(nonce.S, "wpcf7_redirect_page_metaboxes") || data.K != Arr {
		return nil
	}
	if err := saveFormFields(st, form, data.A); err != nil {
		return err
	}
	actions, _ := data.A.Get("actions")
	if actions.K != Arr {
		return nil
	}
	var titled error
	for i := 0; i < actions.A.Len(); i++ {
		key, fields := actions.A.At(i)
		id := Str(key.String())
		if !canAction(st, id, "edit_post") {
			continue
		}
		a, ok := LoadAction(st, numericID(id))
		if !ok || !Drawn(a) {
			continue
		}
		for _, name := range fieldNames[class(a.Type())] {
			if err := st.DeleteMeta(a.ID, name); err != nil {
				return err
			}
		}
		if fields.K != Arr {
			continue
		}
		for j := 0; j < fields.A.Len(); j++ {
			k, v := fields.A.At(j)
			if !Keys[k.String()] {
				continue
			}
			if err := st.UpdateMeta(a.ID, k.String(), Slash(v)); err != nil {
				return err
			}
		}
		if title, ok := fields.A.Get("post_title"); ok {
			update := NewArray()
			update.Set("ID", IntV(a.ID))
			update.Set("post_title", Slash(title))
			// A title the host does not write leaves the other actions
			// saved, as PHP's wp_update_post() failing would.
			if err := st.UpdatePost(update); err != nil && titled == nil {
				titled = err
			}
		}
	}
	return titled
}

// saveFormFields is save_meta_fields() of the form: with anything posted
// beside the actions, the redirect type sanitized and the blocks as they
// are, each kept under its _wpcf7_redirect_ key.
func saveFormFields(st Store, form int64, data *Array) error {
	rest := 0
	for i := 0; i < data.Len(); i++ {
		if k, _ := data.At(i); k.String() != "actions" {
			rest++
		}
	}
	if rest == 0 {
		return nil
	}
	kind := ""
	if v, ok := data.Get("redirect_type"); ok && v.K != Arr {
		kind = st.SanitizeText(v.String())
	}
	if err := st.UpdateMeta(form, "_wpcf7_redirect_redirect_type", Str(Addslashes(kind))); err != nil {
		return err
	}
	blocks, ok := data.Get("blocks")
	if !ok {
		blocks = Str("")
	}
	return st.UpdateMeta(form, "_wpcf7_redirect_blocks", Slash(blocks))
}

// AjaxRequest is an Ajax action's request: its posted fields, unslashed,
// and what draws a new row.
type AjaxRequest struct {
	Posted *Array
	Editor Editor
	// Tags are the mail tags of a form by its ID.
	Tags func(form int64) MailTags
}

func (r AjaxRequest) data() Value {
	v, _ := r.Posted.Get("data")
	return v
}

// allowed is current_user_can( 'wpcf7_edit_contact_form' ) &&
// wpcf7_validate_nonce(): false for the first, the refusal for the
// second.
func (r AjaxRequest) allowed(st Store) (bool, *Answer) {
	if !st.Can("wpcf7_edit_contact_form", 0) {
		return false, nil
	}
	nonce, _ := r.Posted.Get("wpcf7r_nonce")
	if nonce.K != String || nonce.S == "" || !st.VerifyNonce(nonce.S, "manage_cf7_redirect") {
		return false, &refused
	}
	return true, nil
}

// AddAction is add_action_post(): a new action of a type the port draws,
// answered with its row; a type it does not draw is left to PHP.
func AddAction(st Store, r AjaxRequest) (Answer, error) {
	empty := sendJSON(`{"action_row":""}`)
	ok, refusal := r.allowed(st)
	if refusal != nil {
		return *refusal, nil
	}
	if !ok {
		return empty, nil
	}
	data := r.data()
	get := func(key string) string { return st.SanitizeText(field(data, key).String()) }
	form := stringToInt(get("post_id"))
	rule, kind := get("rule_id"), get("action_type")
	if !canPost(st, form, FormType, "wpcf7_edit_contact_form") {
		return empty, nil
	}
	switch kind {
	case "redirect", "honeypot":
	case "migrate_from_cf7_api", "migrate_from_cf7_redirect", "SendMail", "save_lead", "erasedatarequest":
		return Answer{NotHandled: true}, nil
	default:
		return empty, nil
	}
	meta := NewArray()
	meta.Set("wpcf7_id", IntV(form))
	meta.Set("wpcf7_rule_id", Str(Addslashes(rule)))
	meta.Set("action_type", Str(Addslashes(kind)))
	meta.Set("action_status", Str("on"))
	postarr := NewArray()
	postarr.Set("post_type", Str(PostType))
	postarr.Set("post_title", Str("New Action"))
	postarr.Set("post_status", Str("private"))
	postarr.Set("menu_order", IntV(1))
	postarr.Set("meta_input", ArrV(meta))
	id, err := st.Insert(postarr)
	if err != nil {
		return Answer{}, err
	}
	return rowAnswer(st, r, id, r.Tags(form))
}

func hasKey(v Value, key string) bool {
	if v.K != Arr {
		return false
	}
	_, ok := v.A.Get(key)
	return ok
}

func rowAnswer(st Store, r AjaxRequest, id int64, tags MailTags) (Answer, error) {
	a, ok := LoadAction(st, id)
	if !ok {
		return sendJSON(`{"action_row":""}`), nil
	}
	return sendJSON(`{"action_row":` + jsonText(r.Editor.Row(a, "", tags)) + `}`), nil
}

// DeleteAction is delete_action_post(): each action named that the user
// may delete, of a form they may edit, moved to the trash.
func DeleteAction(st Store, r AjaxRequest) (Answer, error) {
	status := "failed"
	ok, refusal := r.allowed(st)
	if refusal != nil {
		return *refusal, nil
	}
	if ok {
		data := r.data()
		if data.K != Arr || data.A.Len() == 0 {
			return Answer{}, nil
		}
		for _, item := range data.A.Values() {
			id := field(item, "post_id")
			if canAction(st, id, "delete_post") && st.Trash(numericID(id)) {
				status = "deleted"
			}
		}
	}
	return sendJSON(`{"status":"` + status + `"}`), nil
}

// DuplicateAction is duplicate_action(): a copy of an action the user may
// edit, its meta with it, for a form they may edit, answered with its
// row. The copy's row has no mail tags, as no form is read there.
func DuplicateAction(st Store, r AjaxRequest) (Answer, error) {
	empty := sendJSON(`{"action_row":""}`)
	ok, refusal := r.allowed(st)
	if refusal != nil {
		return *refusal, nil
	}
	data := r.data()
	if !ok || data.K != Arr {
		return empty, nil
	}
	postID, formID := field(data, "post_id"), field(data, "form_id")
	if !canAction(st, postID, "edit_post") || !canPost(st, numericID(formID), FormType, "wpcf7_edit_contact_form") {
		return empty, nil
	}
	original, _ := LoadAction(st, numericID(postID))
	if !Drawn(original) {
		return Answer{NotHandled: true}, nil
	}
	// duplicate_post() hands wp_insert_post() the stored columns as they
	// are, which it unslashes, and update_post_meta() each stored value,
	// which unslashes it too.
	p, _ := st.Post(original.ID)
	postarr := NewArray()
	postarr.Set("post_content", Str(p.Content))
	postarr.Set("post_excerpt", Str(p.Excerpt))
	postarr.Set("post_name", Str(p.Name))
	postarr.Set("post_parent", IntV(p.Parent))
	postarr.Set("post_status", Str("private"))
	postarr.Set("post_title", Str(p.Title))
	postarr.Set("post_type", Str(PostType))
	postarr.Set("menu_order", IntV(p.MenuOrder))
	id, err := st.Insert(postarr)
	if err != nil {
		return Answer{}, err
	}
	for _, row := range st.Meta(original.ID) {
		if row.Key == "_wp_old_slug" {
			continue
		}
		if err := st.UpdateMeta(id, row.Key, row.Value); err != nil {
			return Answer{}, err
		}
	}
	if err := st.UpdateMeta(id, "wpcf7_id", Slash(formID)); err != nil {
		return Answer{}, err
	}
	return rowAnswer(st, r, id, MailTags{})
}

// SetMenuOrder is set_action_menu_order(): each action of the order
// posted that the user may edit numbered by its place in it, the others
// skipped but counted; answered 1.
func SetMenuOrder(st Store, r AjaxRequest) (Answer, error) {
	ok, refusal := r.allowed(st)
	if refusal != nil {
		return *refusal, nil
	}
	if ok {
		order := field(r.data(), "order")
		if !hasKey(r.data(), "order") {
			return Answer{}, nil
		}
		for i, id := range orderIDs(order.String()) {
			if !canAction(st, id, "edit_post") {
				continue
			}
			if err := st.SetMenuOrder(stringToInt(id.String()), int64(i+1)); err != nil {
				return Answer{}, err
			}
		}
	}
	return Answer{Status: 200, Type: "text/html; charset=UTF-8", Body: "1"}, nil
}

// orderIDs are the values parse_str() makes of an order, each top level
// name's array in order, as set_action_menu_order() lists them: a list
// item is appended, a keyed one set in its place, one of more levels an
// array (no ID).
func orderIDs(q string) []Value {
	lists := NewArray()
	for _, pair := range strings.Split(q, "&") {
		name, value, _ := strings.Cut(pair, "=")
		name, _, _ = strings.Cut(urldecode(name), "\x00")
		name = strings.TrimLeft(name, " ")
		open := strings.IndexByte(name, '[')
		if open <= 0 {
			continue
		}
		shut := strings.IndexByte(name[open:], ']')
		if shut < 0 {
			continue
		}
		base := strings.NewReplacer(" ", "_", ".", "_").Replace(name[:open])
		key, rest := name[open+1:open+shut], name[open+shut+1:]
		v := Str(urldecode(value))
		if strings.HasPrefix(rest, "[") && strings.Contains(rest, "]") {
			v = ArrV(NewArray())
		}
		list, ok := lists.Get(base)
		if !ok || list.K != Arr {
			list = ArrV(NewArray())
			lists.Set(base, list)
		}
		if key == "" {
			list.A.Append(v)
		} else {
			list.A.Set(key, v)
		}
	}
	var ids []Value
	for _, list := range lists.Values() {
		ids = append(ids, list.A.Values()...)
	}
	return ids
}

// PanelActions are the actions a form's panel draws, of those its query
// found in menu order, in get_actions()' order.
func PanelActions(actions []Action) []Action {
	var drawn []Action
	for _, a := range Ordered(actions) {
		if Drawn(a) {
			drawn = append(drawn, a)
		}
	}
	return drawn
}
