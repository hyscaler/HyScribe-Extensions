// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

// PostType is the post type forms are stored as.
const PostType = "mc4wp-form"

// Post is what the plugin reads of a form's post.
type Post struct {
	ID             int64
	Type, Status   string
	Title, Content string
	SettingsMeta   Value // the first _mc4wp_settings, unserialized
	HasSettings    bool
	TextMeta       map[string]string // text_<key> meta by key
}

// Store finds forms: the host's posts and meta, or the recorded ones.
type Store interface {
	// FormPost is get_post( $id ) with the meta the plugin reads.
	FormPost(id int64) (Post, bool)
	// FirstForm is the oldest published form's ID, 0 for none.
	FirstForm() int64
}

// Notice is MC4WP_Form_Notice.
type Notice struct{ Text, Type string }

// Config is a form's or an element's configuration.
type Config struct {
	Action    string
	Lists     []string
	EmailType string
	ElementID Value
}

// Form is MC4WP_Form.
type Form struct {
	ID          int64
	Name        string
	Content     string
	Status      string
	Settings    *Array
	Messages    *Array
	Notices     []Notice
	Errors      []Value
	IsSubmitted bool
	RawData     *Array
	data        *Array
	Config      Config
	LastEvent   string
}

// NotFound is the exception get_instance() throws.
func NotFound(id int64) error {
	return errors.New("There is no form with ID " + strconv.FormatInt(id, 10) + ", perhaps it was deleted?")
}

// GetForm is mc4wp_get_form( $id ).
func (p *Plugin) GetForm(id int64) (*Form, error) {
	if id == 0 {
		id = p.Store.FirstForm()
	}
	if id == 0 {
		return nil, NotFound(0)
	}
	if f, ok := p.forms[id]; ok {
		return f, nil
	}
	post, ok := p.Store.FormPost(id)
	if !ok || post.Type != PostType {
		return nil, NotFound(id)
	}
	f := &Form{ID: id, Name: post.Title, Content: post.Content, Status: post.Status,
		Config: Config{Action: "subscribe", ElementID: Str("")}}
	f.Settings = p.loadSettings(f, post)
	f.Messages = p.loadMessages(f, post)
	f.Config.Lists = listStrings(f.setting("lists"))
	p.forms[id] = f
	return f, nil
}

func (f *Form) setting(key string) Value {
	v, _ := f.Settings.Get(key)
	return v
}

func listStrings(v Value) []string {
	var out []string
	for _, x := range castArray(v).Values() {
		out = append(out, x.String())
	}
	return out
}

func (p *Plugin) loadSettings(f *Form, post Post) *Array {
	settings := DefaultFormSettings()
	if post.HasSettings && post.SettingsMeta.Truthy() {
		meta := castArray(post.SettingsMeta)
		if v, _ := meta.Get("lists"); !v.Truthy() {
			meta.Set("lists", ArrV(NewArray()))
		}
		settings = ArrayMerge(settings, meta)
	}
	return castArray(p.H.Filter("mc4wp_form_settings", ArrV(settings), IntV(f.ID)))
}

// messageHTML is the HTML load_messages() allows in a stored message.
const messageHTML = `{"strong":{"class":true,"id":true,"style":true,"href":true,"target":true,"src":true,"width":true,"height":true,"alt":true},` +
	`"b":{"class":true,"id":true,"style":true,"href":true,"target":true,"src":true,"width":true,"height":true,"alt":true},` +
	`"em":{"class":true,"id":true,"style":true,"href":true,"target":true,"src":true,"width":true,"height":true,"alt":true},` +
	`"i":{"class":true,"id":true,"style":true,"href":true,"target":true,"src":true,"width":true,"height":true,"alt":true},` +
	`"a":{"class":true,"id":true,"style":true,"href":true,"target":true,"src":true,"width":true,"height":true,"alt":true},` +
	`"br":{"class":true,"id":true,"style":true,"href":true,"target":true,"src":true,"width":true,"height":true,"alt":true},` +
	`"span":{"class":true,"id":true,"style":true,"href":true,"target":true,"src":true,"width":true,"height":true,"alt":true},` +
	`"img":{"class":true,"id":true,"style":true,"href":true,"target":true,"src":true,"width":true,"height":true,"alt":true}}`

func (p *Plugin) loadMessages(f *Form, post Post) *Array {
	messages := castArray(p.H.Filter("mc4wp_form_messages", ArrV(DefaultMessages()), IntV(f.ID)))
	out := NewArray()
	for i := 0; i < messages.Len(); i++ {
		k, v := messages.At(i)
		if v.K == Arr {
			if text, ok := v.A.Get("text"); ok && text.K != Null {
				v = text
			}
		}
		if text, ok := post.TextMeta[k.String()]; ok {
			v = p.H.Call("wp_kses", Str(text), Str(messageHTML))
		}
		out.SetKey(k, v)
	}
	return out
}

// HasErrors is has_errors().
func (f *Form) HasErrors() bool { return len(f.Errors) > 0 }

// AddError is add_error(), each code once.
func (f *Form) AddError(code Value) {
	for _, e := range f.Errors {
		if e.K == code.K && e.String() == code.String() {
			return
		}
	}
	f.Errors = append(f.Errors, code)
}

// AddNotice is add_notice().
func (f *Form) AddNotice(text, kind string) {
	if kind == "" {
		kind = "error"
	}
	f.Notices = append(f.Notices, Notice{text, kind})
}

func (f *Form) message(key string) string {
	v, _ := f.Messages.Get(key)
	return v.String()
}

// GetMessage is get_message( $key ).
func (p *Plugin) GetMessage(f *Form, key string) string {
	message := f.message("error")
	if dot := strings.IndexByte(key, '.'); dot >= 0 {
		key = key[:dot]
	}
	if f.Messages.Isset(key) {
		message = f.message(key)
	}
	if key == "no_lists_selected" && p.can("manage_options") {
		url := p.H.Call("admin_url", Str("admin.php?page=mailchimp-for-wp-forms&view=edit-form&form_id="+strconv.FormatInt(f.ID, 10)+"&tab=settings")).String()
		message += ` (<a href="` + url + `">edit form settings</a>)`
	}
	return message
}

func (p *Plugin) can(capability string) bool {
	return p.H.Call("current_user_can", Str(capability)).Truthy()
}

// listID is filter_requested_lists()'s pattern of a list ID.
var listID = regexp.MustCompile(`(?i)^[a-z0-9]+$`)

// HandleRequest is handle_request(): the sanitized POST bound to the form.
func (p *Plugin) HandleRequest(f *Form, data *Array) {
	f.IsSubmitted = true
	f.RawData = data
	f.data = p.parseRequestData(f, data)
	f.LastEvent = ""
	config := map[string]Value{}
	var order []string
	for _, m := range [][2]string{{"_mc4wp_lists", "lists"}, {"_mc4wp_action", "action"},
		{"_mc4wp_form_element_id", "element_id"}, {"_mc4wp_email_type", "email_type"}} {
		if v, ok := data.Get(m[0]); ok && v.K != Null {
			if v.K == Arr {
				v = ArrV(arrayFilter(v.A))
			}
			config[m[1]] = v
			order = append(order, m[1])
		}
	}
	if lists, ok := config["lists"]; ok {
		if filtered := p.filterRequestedLists(f, lists); len(filtered) > 0 {
			config["lists"] = strList(filtered)
		} else {
			delete(config, "lists")
		}
	}
	if len(config) > 0 {
		f.setConfig(config)
	}
}

func strList(list []string) Value {
	a := NewArray()
	for _, s := range list {
		a.Append(Str(s))
	}
	return ArrV(a)
}

func (f *Form) setConfig(config map[string]Value) {
	if v, ok := config["action"]; ok {
		f.Config.Action = v.String()
		if v.K != String || v.S != "subscribe" && v.S != "unsubscribe" {
			f.Config.Action = "subscribe"
		}
	}
	if v, ok := config["email_type"]; ok {
		f.Config.EmailType = ""
		if v.K == String && (v.S == "html" || v.S == "text") {
			f.Config.EmailType = v.S
		}
	}
	if v, ok := config["element_id"]; ok {
		f.Config.ElementID = v
	}
	if v, ok := config["lists"]; ok {
		f.Config.Lists = listStrings(v)
	}
}

func (p *Plugin) filterRequestedLists(f *Form, lists Value) []string {
	signature := ""
	if v, ok := f.RawData.Get("_mc4wp_lists_signature"); ok && v.K != Null {
		signature = v.String()
	}
	signed := lists.K == String && signature != "" && p.listsSignature(f, lists.S) == signature
	var ids []Value
	if lists.K == Arr {
		ids = lists.A.Values()
	} else {
		for _, s := range strings.Split(lists.String(), ",") {
			ids = append(ids, Str(Trim(s)))
		}
	}
	allowed := castArray(f.setting("lists"))
	var out []string
	for _, id := range ids {
		if id.K != String || !listID.MatchString(id.S) {
			continue
		}
		ok := signed
		for _, a := range allowed.Values() {
			if a.K == String && a.S == id.S {
				ok = true
			}
		}
		if !ok && regexp.MustCompile(`\b`+id.S+`\b`).MatchString(f.Content) {
			ok = true
		}
		if ok {
			out = append(out, id.S)
		}
	}
	return out
}

func (p *Plugin) listsSignature(f *Form, lists string) string {
	return p.H.Call("wp_hash", Str(strconv.FormatInt(f.ID, 10)+"|"+lists)).String()
}

// arrayFilter is array_filter( $a ): the truthy values, keys kept.
func arrayFilter(a *Array) *Array {
	out := NewArray()
	for i := 0; i < a.Len(); i++ {
		if k, v := a.At(i); v.Truthy() {
			out.SetKey(k, v)
		}
	}
	return out
}

func (p *Plugin) parseRequestData(f *Form, data *Array) *Array {
	ignored := castArray(p.H.Filter("mc4wp_form_ignored_field_names", ArrV(NewArray()), IntV(f.ID)))
	out := NewArray()
	for i := 0; i < data.Len(); i++ {
		k, v := data.At(i)
		if k.IsInt || len(k.S) > 191 || k.S == "" || k.S[0] == '_' {
			continue
		}
		skip := false
		for _, x := range ignored.Values() {
			if x.K == String && x.S == k.S {
				skip = true
			}
		}
		if skip {
			continue
		}
		if v.K == Arr {
			v = ArrV(arrayFilter(v.A))
		}
		out.Set(strings.ToUpper(k.S), v)
	}
	return out
}

// Data is get_data(): the parsed data through mc4wp_form_data, which
// the plugin itself hooks with the name and groupings helpers.
func (p *Plugin) Data(f *Form) *Array {
	data := AddNameData(f.data.Copy())
	data = castArray(p.H.Filter("mc4wp_form_data", ArrV(data), IntV(f.ID)))
	return p.updateGroupings(data)
}

// Lists is get_lists().
func (p *Plugin) Lists(f *Form) []string {
	lists := castArray(p.H.Filter("mc4wp_lists", strList(f.Config.Lists)))
	lists = castArray(p.H.Filter("mc4wp_form_lists", ArrV(lists), IntV(f.ID)))
	return listStrings(ArrV(arrayFilter(lists)))
}

var userAgentBot = regexp.MustCompile(`(?i)bot|crawl|spider|seo|lighthouse|facebookexternalhit|preview`)

// Validate is validate().
func (p *Plugin) Validate(f *Form) bool {
	if !f.IsSubmitted {
		return true
	}
	var errs []Value
	if len(f.Config.Lists) == 0 {
		errs = append(errs, Str("no_lists_selected"))
	}
	ua := p.R.Server.UserAgent
	now := p.H.Time()
	stamp, stampSet := f.RawData.Get("_mc4wp_timestamp")
	honey, honeySet := f.RawData.Get("_mc4wp_honeypot")
	switch {
	case ua == "" || ua == "0" || userAgentBot.MatchString(ua):
		errs = append(errs, Str("spam.user_agent"))
	case !stampSet || stamp.K == Null || compareInt(stamp, now-86400*90) < 0 || compareInt(stamp, now-2) > 0:
		errs = append(errs, Str("spam.timestamp"))
	case !honeySet || honey.K != String || honey.S != "":
		errs = append(errs, Str("spam.honeypot"))
	}
	if len(errs) == 0 {
		email, _ := f.data.Get("EMAIL")
		if email.K != String || !IsEmail(email.S) {
			errs = append(errs, Str("invalid_email"))
		}
		for _, field := range p.RequiredFields(f) {
			v := arrayGet(f.data, field)
			if v.K == String && v.S == "" || v.K == Arr && v.A.Len() == 0 {
				errs = append(errs, Str("required_field_missing"))
				break
			}
		}
	}
	list := NewArray()
	for _, e := range errs {
		list.Append(e)
	}
	filtered := castArray(p.H.Filter("mc4wp_form_errors", ArrV(list), IntV(f.ID)))
	f.Errors = nil
	for _, e := range filtered.Values() {
		if e.K == String {
			f.Errors = append(f.Errors, e)
		}
	}
	return !f.HasErrors()
}

// compareInt is PHP 8's comparison of a submitted value with an integer:
// a numeric string by its number, any other string with the integer's
// text, an array as the greater.
func compareInt(v Value, n int64) int {
	switch v.K {
	case Int:
		return cmp3(float64(v.I), float64(n))
	case String:
		if f, ok := numeric(v.S); ok {
			return cmp3(f, float64(n))
		}
		return strings.Compare(v.S, strconv.FormatInt(n, 10))
	}
	return 1
}

func cmp3(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

var numericString = regexp.MustCompile(`^[ \t\n\r\v\f]*[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?[ \t\n\r\v\f]*$`)

// numeric is is_numeric() and the number.
func numeric(s string) (float64, bool) {
	if !numericString.MatchString(s) {
		return 0, false
	}
	f, _ := strconv.ParseFloat(strings.Trim(s, " \t\n\r\v\f"), 64)
	return f, true
}

// arrayGet is mc4wp_array_get( $array, $key ).
func arrayGet(a *Array, key string) Value {
	if a.Isset(key) {
		v, _ := a.Get(key)
		return v
	}
	cur := ArrV(a)
	for _, seg := range strings.Split(key, ".") {
		if cur.K != Arr {
			return Value{}
		}
		v, ok := cur.A.Get(seg)
		if !ok {
			return Value{}
		}
		cur = v
	}
	return cur
}

var arrayField = regexp.MustCompile(`\[\w+\]`)

// RequiredFields is get_required_fields().
func (p *Plugin) RequiredFields(f *Form) []string {
	s := arrayField.ReplaceAllString(strings.ToUpper(f.setting("required_fields").String()), "")
	seen := map[string]bool{}
	list := NewArray()
	for _, field := range strings.Split(s, ",") {
		if field == "EMAIL" || seen[field] || field == "" || field == "0" {
			seen[field] = true
			continue
		}
		seen[field] = true
		if dot := strings.IndexByte(field, '.'); dot > 0 {
			field = field[:dot] + strings.ToLower(field[dot:])
		}
		list.Append(Str(field))
	}
	return listStrings(p.H.Filter("mc4wp_form_required_fields", ArrV(list), IntV(f.ID)))
}

// EmailType is get_email_type().
func (p *Plugin) EmailType(f *Form) string {
	if f.Config.EmailType != "" && f.Config.EmailType != "0" {
		return f.Config.EmailType
	}
	return p.H.Filter("mc4wp_email_type", Str("html")).String()
}

// SubscriberTags is get_subscriber_tags().
func (f *Form) SubscriberTags() []Tag {
	var tags []Tag
	for _, set := range [][2]string{{"subscriber_tags", "active"}, {"remove_subscriber_tags", "inactive"}} {
		for _, v := range strings.Split(f.setting(set[0]).String(), ",") {
			if v = Trim(v); v != "" {
				tags = append(tags, Tag{v, set[1]})
			}
		}
	}
	return tags
}

// RedirectURL is get_redirect_url(), its tags replaced for a URL.
func (p *Plugin) RedirectURL(f *Form) string {
	url := Trim(f.setting("redirect").String())
	url = p.replaceInURL(f, url)
	return p.H.Filter("mc4wp_form_redirect_url", Str(url), IntV(f.ID)).String()
}
