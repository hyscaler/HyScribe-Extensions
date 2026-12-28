// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import (
	"encoding/base64"
	"strconv"
	"strings"
)

// APIError is MC4WP_API_Exception and its two kinds.
type APIError struct {
	Message  string
	Code     int64
	NotFound bool
	// Connection is MC4WP_API_Connection_Exception: no answer, or
	// Akamai's error page.
	Connection bool
	Data       Value
	// The request and the answer, which the settings page shows.
	Request  Request
	Status   int
	Body     string
	answered bool
}

func (e *APIError) Error() string { return e.Message }

// Client is MC4WP_API_V3_Client.
type Client struct {
	p    *Plugin
	key  string
	base string
}

// apiHost is the API's host for a key: <dc>.api.mailchimp.com for a key
// ending in -<dc>.
func apiBase(key string) string {
	base := "https://api.mailchimp.com/3.0/"
	if dash := strings.IndexByte(key, '-'); dash >= 0 {
		base = strings.Replace(base, "//api.", "//"+key[dash+1:]+".api.", 1)
	}
	return base
}

// Client is mc4wp_get_api_v3()'s client for the stored key.
func (p *Plugin) Client() *Client {
	if p.client == nil {
		key := APIKey(p.H)
		p.client = &Client{p: p, key: key, base: apiBase(key)}
	}
	return p.client
}

// statusText is the reason phrase Requests reads from the status line.
func statusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 204:
		return "No Content"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 429:
		return "Too Many Requests"
	case 500:
		return "Internal Server Error"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	case 504:
		return "Gateway Timeout"
	}
	return ""
}

// Do is request(): the decoded answer, objects kept as objects.
func (c *Client) Do(method, resource string, data *Array) (Value, error) {
	if c.key == "" || c.key == "0" {
		return Value{}, &APIError{Message: "Missing API key", Code: 1}
	}
	url := c.base + strings.TrimLeft(resource, "/")
	req := Request{Method: method, Timeout: 20, Headers: c.headers()}
	if data.Len() > 0 {
		if method == "GET" || method == "DELETE" {
			url = BuildQuery(url, data)
		} else {
			body, ok := EncodeJSON(ArrV(data))
			if !ok {
				return Value{}, &APIError{Message: "Unable to encode request body", Code: 1}
			}
			req.Headers = append(req.Headers, [2]string{"Content-Type", "application/json"})
			req.Body = body
		}
	}
	req.URL = url
	if c.p.timeout > 0 {
		req.Timeout = c.p.timeout
	}
	resp, err := c.p.H.Send(req)
	if err != nil {
		return Value{}, &APIError{Message: err.Error(), Connection: true, Request: req}
	}
	got, err := parseResponse(resp)
	if e, ok := err.(*APIError); ok {
		e.Request, e.Status, e.Body, e.answered = req, resp.Status, resp.Body, true
	}
	return got, err
}

func (c *Client) headers() [][2]string {
	h := [][2]string{
		{"Authorization", "Basic " + base64.StdEncoding.EncodeToString([]byte("mc4wp:"+c.key))},
		{"User-Agent", "mc4wp/" + Version + "; WordPress/" + c.p.H.Call("get_bloginfo", Str("version")).String() + "; " + c.p.H.Call("home_url").String()},
	}
	if al := c.p.R.Server.AcceptLanguage; al != "" && al != "0" {
		h = append(h, [2]string{"Accept-Language", al})
	}
	return h
}

// parseResponse is parse_response().
func parseResponse(r Response) (Value, error) {
	body := r.Body
	if r.Status < 300 && (body == "" || body == "0") {
		body = "true"
	}
	data, ok := DecodeJSON(body, false)
	message := statusText(r.Status)
	if r.Status >= 400 {
		e := &APIError{Message: message, Code: int64(r.Status), Data: data}
		if ok && data.K == Arr && data.A.Object {
			if t, _ := data.A.Get("type"); t.K == String && t.S == "akamai_error_message" {
				e.Connection = true
				return Value{}, e
			}
		}
		e.NotFound = r.Status == 404
		return Value{}, e
	}
	if !ok || data.K == Null {
		return Value{}, &APIError{Message: message, Code: int64(r.Status)}
	}
	return data, nil
}

// prop is $object->name, null when unset.
func prop(v Value, name string) Value {
	if v.K != Arr {
		return Value{}
	}
	x, _ := v.A.Get(name)
	return x
}

// resource is the API's resource path, each argument rawurlencoded.
func resource(format string, args ...string) string {
	for _, a := range args {
		format = strings.Replace(format, "%s", Rawurlencode(a), 1)
	}
	return format
}

// SubscriberHash is get_subscriber_hash().
func SubscriberHash(email string) string { return Md5(strings.ToLower(Trim(email))) }

// asObject is (object) $array: an array as a JSON object.
func asObject(v Value) Value {
	a := castArray(v)
	a.Object = true
	return ArrV(a)
}

func memberArgs(args *Array) *Array {
	out := args.Copy()
	for _, k := range []string{"merge_fields", "interests"} {
		if v, ok := out.Get(k); ok && v.K != Null {
			out.Set(k, asObject(v))
		}
	}
	if v, ok := out.Get("marketing_permissions"); ok && v.K != Null {
		out.Set("marketing_permissions", ArrV(castArray(v)))
	}
	return out
}

func listField(v Value, name string) []Value {
	x := prop(v, name)
	if x.K != Arr {
		return nil
	}
	return x.A.Values()
}

// Tag is a subscriber tag and its status.
type Tag struct{ Name, Status string }

// Result is a list_subscribe() success: the member's status, and whether
// it was on the list before.
type Result struct {
	Status         string
	WasAlreadyOn   bool
	HasID          bool
	ErrorCode      Value
	ErrorMessage   string
	APIErrorObject *APIError
}

// ListSubscribe is MC4WP_MailChimp::list_subscribe(): ok false on failure,
// with PHP's error code (214 for a subscriber already on the list).
func (p *Plugin) ListSubscribe(listID, email string, args *Array, update, replace, onlyEmpty bool) (Result, bool) {
	c := p.Client()
	merged := NewArray()
	merged.Set("status", Str("pending"))
	merged.Set("email_address", Str(email))
	args = ArrayMerge(merged, args)
	hash := SubscriberHash(email)
	member := resource("/lists/%s/members/%s", listID, hash)
	var existing Value
	found := false
	got, err := c.Do("GET", member, NewArray())
	if err == nil {
		existing, found = got, true
		status := prop(existing, "status").String()
		if status == "subscribed" {
			if !update {
				return Result{ErrorCode: IntV(214), ErrorMessage: "That subscriber already exists."}, false
			}
			args.Set("status", Str("subscribed"))
			if interests := prop(existing, "interests"); interests.K != Null {
				current := castArray(interests)
				if replace {
					for i := 0; i < current.Len(); i++ {
						k, _ := current.At(i)
						current.SetKey(k, Value{K: Bool})
					}
				}
				wanted, _ := args.Get("interests")
				for i := 0; i < castArray(wanted).Len(); i++ {
					k, v := castArray(wanted).At(i)
					current.SetKey(k, v)
				}
				args.Set("interests", ArrV(current))
			}
		} else if st, _ := args.Get("status"); st.String() == "pending" && status == "pending" {
			if _, err := c.Do("PATCH", member, pairs("status", "unsubscribed")); err != nil && !err.(*APIError).NotFound {
				return failure(err), false
			}
		}
		mf, has := args.Get("merge_fields")
		if update && onlyEmpty && prop(existing, "merge_fields").K != Null && has && mf.K == Arr {
			kept := onlyEmptyFields(castArray(prop(existing, "merge_fields")), mf.A)
			if kept.Len() == 0 {
				args.Delete("merge_fields")
			} else {
				args.Set("merge_fields", ArrV(kept))
			}
		}
	} else if e := err.(*APIError); !e.NotFound {
		return failure(err), false
	}
	var tags []Value
	if t, ok := args.Get("tags"); ok && t.K == Arr {
		tags = t.A.Values()
		args.Delete("tags")
	}
	var data Value
	result := Result{}
	if found {
		data, err = c.Do("PATCH", member, memberArgs(args))
		result.WasAlreadyOn = prop(existing, "status").String() == "subscribed"
	} else {
		data, err = c.Do("POST", resource("/lists/%s/members", listID), memberArgs(args))
	}
	if err != nil {
		return failure(err), false
	}
	if len(tags) > 0 {
		formatted := NewArray()
		for _, t := range tags {
			tag := NewArray()
			switch {
			case t.K == String:
				tag.Set("name", t)
				tag.Set("status", Str("active"))
			case t.K == Arr && t.A.Isset("name"):
				name, _ := t.A.Get("name")
				tag.Set("name", name)
				status := Str("active")
				if s, ok := t.A.Get("status"); ok && s.K != Null {
					status = s
				}
				tag.Set("status", status)
			default:
				continue
			}
			formatted.Append(ArrV(tag))
		}
		body := NewArray()
		body.Set("tags", ArrV(formatted))
		_, _ = c.Do("POST", resource("/lists/%s/members/%s/tags", listID, hash), body)
	}
	result.Status = prop(data, "status").String()
	result.HasID = prop(data, "id").Truthy()
	return result, true
}

func failure(err error) Result {
	e := err.(*APIError)
	code := IntV(e.Code)
	return Result{ErrorCode: code, ErrorMessage: e.Message, APIErrorObject: e}
}

// onlyEmptyFields is update_only_empty_fields().
func onlyEmptyFields(existing, incoming *Array) *Array {
	out := incoming.Copy()
	for i := 0; i < incoming.Len(); i++ {
		k, v := incoming.At(i)
		old, ok := existing.Get(k.String())
		if !ok {
			continue
		}
		// A nested stdClass is no array to PHP: never empty, never merged into.
		if v.K == Arr && old.K == Arr && !old.A.Object {
			kept := onlyEmptyFields(castArray(old), v.A)
			if kept.Len() == 0 {
				out.Delete(k.String())
			} else {
				out.SetKey(k, ArrV(kept))
			}
			continue
		}
		if !emptyMailchimpValue(old) || emptyMailchimpValue(v) {
			out.Delete(k.String())
		}
	}
	return out
}

func emptyMailchimpValue(v Value) bool {
	if v.K == Arr && v.A.Object {
		return false
	}
	if v.K == Arr {
		for _, x := range v.A.Values() {
			if !emptyMailchimpValue(x) {
				return false
			}
		}
		return true
	}
	return v.K == Null || v.K == String && v.S == ""
}

// The transients the port writes: PHP's caches hold stdClass objects,
// which a component cannot store, so it keeps its own beside them.
const (
	ownPrefix = "mc4wp_hs_"
	ownLists  = ownPrefix + "mailchimp_lists"
)

// cached reads PHP's transient, then the port's own.
func (p *Plugin) cached(name string) (Value, bool) {
	for _, n := range []string{name, ownPrefix + strings.TrimPrefix(name, "mc4wp_")} {
		if v, ok := p.H.Transient(n); ok && v.K == Arr && !v.A.Object {
			return v, true
		}
	}
	return Value{}, false
}

// cache stores the port's own copy and drops PHP's, which would
// otherwise be read first and be stale.
func (p *Plugin) cache(name string, v Value, ttl int64) {
	p.H.DeleteTransient(name)
	p.H.SetTransient(ownPrefix+strings.TrimPrefix(name, "mc4wp_"), v, ttl)
}

// MergeFields is get_list_merge_fields().
func (p *Plugin) MergeFields(listID string) []Value {
	key := "mc4wp_list_" + listID + "_mf"
	if v, ok := p.cached(key); ok {
		return v.A.Values()
	}
	got, err := p.Client().Do("GET", resource("/lists/%s/merge-fields", listID), pairs("count", 100,
		"fields", "merge_fields.name,merge_fields.tag,merge_fields.type,merge_fields.required,merge_fields.default_value,merge_fields.options,merge_fields.public"))
	if err != nil {
		return nil
	}
	email := pairs("tag", "EMAIL", "name", "Email address", "required", true, "type", "email", "options", NewArray(), "public", true)
	email.Object = true
	fields := append([]Value{ArrV(email)}, listField(got, "merge_fields")...)
	p.cache(key, valuesArray(fields), 86400)
	return fields
}

func valuesArray(list []Value) Value {
	a := NewArray()
	for _, v := range list {
		a.Append(v)
	}
	return ArrV(a)
}

// InterestCategories is get_list_interest_categories(): each category
// with its interests by ID.
func (p *Plugin) InterestCategories(listID string) []Value {
	key := "mc4wp_list_" + listID + "_ic"
	if v, ok := p.cached(key); ok {
		return v.A.Values()
	}
	c := p.Client()
	got, err := c.Do("GET", resource("/lists/%s/interest-categories", listID), pairs("count", 100, "fields", "categories.id,categories.title,categories.type"))
	if err != nil {
		return nil
	}
	cats := listField(got, "categories")
	for i, cat := range cats {
		cat = ArrV(cat.A.Copy())
		interests := NewArray()
		interests.Object = false
		data, err := c.Do("GET", resource("/lists/%s/interest-categories/%s/interests", listID, prop(cat, "id").String()),
			pairs("count", 100, "fields", "interests.id,interests.name"))
		if err == nil {
			for _, in := range listField(data, "interests") {
				interests.Set(prop(in, "id").String(), prop(in, "name"))
			}
		}
		cat.A.Set("interests", ArrV(interests))
		cats[i] = cat
	}
	p.cache(key, valuesArray(cats), 86400)
	return cats
}

// MarketingPermissions is get_list_marketing_permissions().
func (p *Plugin) MarketingPermissions(listID string) []Value {
	key := "mc4wp_list_" + listID + "_mp"
	if v, ok := p.cached(key); ok {
		return v.A.Values()
	}
	fields := NewArray()
	fields.Append(Str("members.marketing_permissions"))
	args := NewArray()
	args.Set("fields", ArrV(fields))
	args.Set("count", IntV(1))
	got, err := p.Client().Do("GET", resource("/lists/%s/members", listID), args)
	if err != nil {
		return nil
	}
	var out []Value
	if members := listField(got, "members"); len(members) > 0 && prop(members[0], "marketing_permissions").K != Null {
		for _, mp := range listField(members[0], "marketing_permissions") {
			o := pairs("marketing_permission_id", "", "text", "")
			o.Set("marketing_permission_id", prop(mp, "marketing_permission_id"))
			o.Set("text", prop(mp, "text"))
			o.Object = true
			out = append(out, ArrV(o))
		}
	}
	p.cache(key, valuesArray(out), 86400)
	return out
}

// GetLists is get_lists(): the lists by ID.
func (p *Plugin) GetLists(skipCache bool) *Array {
	if !skipCache {
		if v, ok := p.cached("mc4wp_mailchimp_lists"); ok {
			return v.A
		}
	}
	lists := p.fetchLists()
	ttl := Intval(p.H.Filter("mc4wp_lists_count_cache_time", IntV(86400)))
	p.cache("mc4wp_mailchimp_lists", ArrV(lists), max(60, ttl))
	return lists
}

func (p *Plugin) fetchLists() *Array {
	c := p.Client()
	var all []Value
	// PHP raises the timeout for the rest of the request.
	p.timeout = 30
	for offset := 0; ; offset += 10 {
		data, err := c.Do("GET", "/lists", pairs("count", 10, "offset", offset,
			"fields", "total_items,lists.id,lists.name,lists.web_id,lists.stats.member_count,lists.marketing_permissions"))
		// A connection error's `continue` reaches the loop's condition
		// with no data, which ends it as any other error does.
		if err != nil {
			break
		}
		all = append(all, listField(data, "lists")...)
		if Intval(prop(data, "total_items")) < int64(offset+10) {
			break
		}
	}
	out := NewArray()
	for _, l := range all {
		out.Set(prop(l, "id").String(), l)
	}
	return out
}

// RefreshLists is refresh_lists(), the daily mc4wp_refresh_mailchimp_lists
// job: the lists fetched again and each list's caches dropped.
func (p *Plugin) RefreshLists() {
	lists := p.GetLists(true)
	for i := 0; i < lists.Len(); i++ {
		k, _ := lists.At(i)
		for _, suffix := range []string{"_mf", "_ic", "_mp"} {
			p.H.DeleteTransient("mc4wp_list_" + k.String() + suffix)
			p.H.DeleteTransient(ownPrefix + "list_" + k.String() + suffix)
		}
	}
}

// SubscriberCount is get_subscriber_count().
func (p *Plugin) SubscriberCount(ids []string) int64 {
	if len(ids) == 0 {
		return 0
	}
	lists := p.GetLists(false)
	var count int64
	for _, id := range ids {
		if l, ok := lists.Get(id); ok {
			count += Intval(prop(prop(l, "stats"), "member_count"))
		}
	}
	idList := NewArray()
	for _, id := range ids {
		idList.Append(Str(id))
	}
	return Intval(p.H.Filter("mc4wp_subscriber_count", IntV(count), ArrV(idList)))
}

// IsConnected is is_connected().
func (p *Plugin) IsConnected() (bool, error) {
	data, err := p.Client().Do("GET", "/", pairs("fields", "account_id"))
	if err != nil {
		return false, err
	}
	return data.K == Arr && data.A.Object && data.A.Isset("account_id"), nil
}

// ErrorString is the API exception's __toString() without the request
// and response it carries in PHP, as shown on the settings page.
func (e *APIError) ErrorString() string {
	s := e.Message + "."
	if e.Data.K == Arr {
		title := prop(e.Data, "title")
		if title.Truthy() && title.String() != e.Message {
			s += " " + title.String() + "."
		}
		if detail := prop(e.Data, "detail"); detail.Truthy() {
			s += " " + detail.String()
		}
		errs := listField(e.Data, "errors")
		if len(errs) > 0 && prop(errs[0], "field").K != Null {
			s = strings.ReplaceAll(s, "For field-specific details, see the 'errors' array.", "")
			var lines []string
			for _, fe := range errs {
				if prop(fe, "field").Truthy() {
					lines = append(lines, "- "+prop(fe, "field").String()+" : "+prop(fe, "message").String())
				} else {
					lines = append(lines, "- "+prop(fe, "message").String())
				}
			}
			s += " \n" + strings.Join(lines, "\n")
		}
	}
	if e.Request.Method != "" {
		s += "\n\nRequest: \n" + e.Request.Method + " " + e.Request.URL + "\n"
		if e.Request.Body != "" && e.Request.Body != "0" {
			s += "\n" + e.Request.Body
		}
	}
	if e.answered {
		s += "\n\nResponse: \n" + strconv.Itoa(e.Status) + " " + statusText(e.Status) + "\n" + e.Body
	}
	return s
}
