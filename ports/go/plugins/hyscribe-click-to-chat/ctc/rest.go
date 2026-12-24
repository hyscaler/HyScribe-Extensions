// SPDX-License-Identifier: AGPL-3.0-or-later

package ctc

import (
	"crypto/md5"
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// maxGroupsPerRequest is HT_CTC_Fields_Handler::MAX_GROUPS_PER_REQUEST.
	maxGroupsPerRequest = 25
	// maxMergeDepth is HT_CTC_Data_Processor::MAX_MERGE_DEPTH.
	maxMergeDepth = 15
	// notSet is the default seed_group_defaults() reads an option with.
	notSet = "__ht_ctc_not_set__"
)

// WPError is a WP_Error with one code.
type WPError struct {
	Code, Message string
	// Data is the error's data, Null for none.
	Data Value
}

// apiError is HT_CTC_API_Responses::error().
func apiError(code, message string, status int64) *WPError {
	data := NewArray()
	data.Set("status", IntV(status))
	return &WPError{Code: code, Message: message, Data: ArrV(data)}
}

// Response is the status and body WordPress's REST server sends for the
// error: rest_convert_error_to_response(), 500 where the data names no
// status.
func (e *WPError) Response() (int, string) {
	status := 500
	if isArray(e.Data) && e.Data.A.Isset("status") {
		v, _ := e.Data.A.Get("status")
		status = int(Intval(v))
	}
	out := NewArray()
	out.Set("code", Str(e.Code))
	out.Set("message", Str(e.Message))
	out.Set("data", e.Data)
	return status, restJSON(ArrV(out))
}

// success is HT_CTC_API_Responses::success(): the data after a `success`
// of true, unless it has its own.
func success(data *Array) (int, string) {
	if data.Isset("success") {
		return 200, restJSON(ArrV(data))
	}
	out := NewArray()
	out.Set("success", Value{K: Bool, B: true})
	for i := 0; i < data.Len(); i++ {
		k, v := data.At(i)
		if out.find(k) < 0 {
			out.SetKey(k, v)
		}
	}
	return 200, restJSON(ArrV(out))
}

// restJSON is wp_json_encode() as the REST server sends a body: where
// json_encode() refuses text that is not UTF-8, the text is converted, each
// bad sequence a `?`, and encoded again.
func restJSON(v Value) string {
	if s, ok := EncodeJSON(v); ok {
		return s
	}
	s, _ := EncodeJSON(toUTF8(v))
	return s
}

func toUTF8(v Value) Value {
	switch v.K {
	case String:
		return Str(fixUTF8(v.S))
	case Arr:
		out := &Array{Object: v.A.Object}
		for i := 0; i < v.A.Len(); i++ {
			k, el := v.A.At(i)
			if !k.IsInt {
				k.S = fixUTF8(k.S)
			}
			out.SetKey(k, toUTF8(el))
		}
		return ArrV(out)
	}
	return v
}

func fixUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		n, ok := utf8Next(s, i)
		if ok {
			b.WriteString(s[i : i+n])
		} else {
			b.WriteByte('?')
		}
		i += n
	}
	return b.String()
}

// GroupNames is HT_CTC_Settings_Data::get_group_names().
func GroupNames() []string { return append([]string(nil), groups...) }

// ListPaths is HT_CTC_Schema::list_paths() of a group's schema: each list's
// path of keys, `*` for any key; empty for a name that is not a group.
func ListPaths(group string) *Array {
	out := NewArray()
	n := schema(group)
	if n == nil {
		return out
	}
	for _, path := range listPaths(n, nil) {
		keys := NewArray()
		for _, k := range path {
			keys.Append(Str(k))
		}
		out.Append(ArrV(keys))
	}
	return out
}

// Revision is HT_CTC_Settings_Data::revision(): the md5 of the stored
// option's serialize() form.
func (p *Plugin) Revision(group string) string {
	sum := md5.Sum([]byte(Serialize(p.H.Call("get_option", Str(group), Value{}))))
	return hex.EncodeToString(sum[:])
}

func (p *Plugin) can() bool { return p.H.Call("current_user_can", Str("manage_options")).Truthy() }

func forbidden() *WPError { return apiError("forbidden", "You do not have permission.", 403) }

// HostNonce stands for the X-WP-Nonce of a request the host let through:
// it checks the wp_rest nonce of a cookie's request before any route.
const HostNonce = "\x00host"

// CheckAccess is HT_CTC_API_Permissions::check_admin_settings_access(),
// with the request's X-WP-Nonce header, "" when it has none. ok is true
// where it lets the request through; else status and body are the error.
func (p *Plugin) CheckAccess(nonce string) (ok bool, status int, body string) {
	if !p.can() {
		status, body = forbidden().Response()
		return false, status, body
	}
	if nonce == HostNonce {
		return true, 0, ""
	}
	if !Str(nonce).Truthy() || !p.H.Call("wp_verify_nonce", Str(nonce), Str("wp_rest")).Truthy() {
		status, body = apiError("invalid_nonce", "Invalid or missing nonce.", 403).Response()
		return false, status, body
	}
	return true, 0, ""
}

// ValidateSettingsGroups is HT_CTC_API_Validator::validate_settings_groups()
// of the patch parameter: nil where it answers true.
func ValidateSettingsGroups(settings Value) *WPError {
	if !isArray(settings) {
		return &WPError{Code: "invalid_data", Message: "The settings payload must be an object/array."}
	}
	for i := 0; i < settings.A.Len(); i++ {
		k, _ := settings.A.At(i)
		if k.IsInt || !isGroup(k.S) {
			return apiError("invalid_group", "Invalid settings group: "+EscHTML(k.String()), 400)
		}
	}
	return nil
}

// ValidateSaveParams is WP_REST_Request::has_valid_params() for the save
// route's arguments, which the REST server checks before the permission
// callback: patch is required and validated, base must be an array.
func ValidateSaveParams(params *Array) (ok bool, status int, body string) {
	patch, _ := params.Get("patch")
	if patch.K == Null {
		missing := NewArray()
		missing.Append(Str("patch"))
		e := apiError("rest_missing_callback_param", "Missing parameter(s): patch", 400)
		e.Data.A.Set("params", ArrV(missing))
		status, body = e.Response()
		return false, status, body
	}
	invalid, details := NewArray(), NewArray()
	if e := ValidateSettingsGroups(patch); e != nil {
		invalid.Set("patch", Str(e.Message))
		detail := NewArray()
		detail.Set("code", Str(e.Code))
		detail.Set("message", Str(e.Message))
		detail.Set("data", e.Data)
		details.Set("patch", ArrV(detail))
	}
	if base, _ := params.Get("base"); base.K != Null && !isArray(base) {
		invalid.Set("base", Str("Invalid parameter."))
	}
	if invalid.Len() == 0 {
		return true, 0, ""
	}
	names := make([]string, invalid.Len())
	for i := range names {
		k, _ := invalid.At(i)
		names[i] = k.S
	}
	e := apiError("rest_invalid_param", "Invalid parameter(s): "+strings.Join(names, ", "), 400)
	e.Data.A.Set("params", ArrV(invalid))
	e.Data.A.Set("details", ArrV(details))
	status, body = e.Response()
	return false, status, body
}

// SaveSettings is HT_CTC_Settings_Handler::save_settings(), the save
// route's callback, over the request's parameters.
func (p *Plugin) SaveSettings(params *Array) (status int, body string) {
	if !p.can() {
		return forbidden().Response()
	}
	patch, _ := params.Get("patch")
	if !isArray(patch) {
		return apiError("invalid_data", "The patch must be an object/array.", 400).Response()
	}
	base, _ := params.Get("base")
	if !isArray(base) {
		base = ArrV(NewArray())
	}
	result, err := p.save(patch, base.A)
	if err != nil {
		return err.Response()
	}
	return success(result)
}

// save is HT_CTC_Settings_Handler::save().
func (p *Plugin) save(patch Value, base *Array) (*Array, *WPError) {
	sanitized, rejected := p.SanitizePatch(patch)
	var empty []string
	kept := NewArray()
	for i := 0; i < sanitized.Len(); i++ {
		k, v := sanitized.At(i)
		if v.A.Len() == 0 {
			empty = append(empty, k.S)
			continue
		}
		kept.SetKey(k, v)
	}
	sanitized = kept
	names := make([]string, sanitized.Len())
	for i := range names {
		k, _ := sanitized.At(i)
		names[i] = k.S
	}
	if err := p.conflict(names, base); err != nil {
		return nil, err
	}
	if unseeded := p.seedGroupDefaults(names); len(unseeded) > 0 {
		return nil, apiError("save_failed", "Could not save settings for: "+strings.Join(unseeded, ", "), 500)
	}
	result, err := p.saveToDB(sanitized)
	if err == nil {
		settings, _ := result.Get("settings")
		for _, group := range empty {
			settings.A.Set(group, p.Option(group))
		}
		result.Set("rejected", ArrV(rejected))
		result.Set("revisions", ArrV(p.revisions(settings.A)))
		return result, nil
	}
	data := err.Data.A
	if settings, _ := data.Get("settings"); settings.Truthy() {
		data.Set("rejected", ArrV(rejected))
		data.Set("revisions", ArrV(p.revisions(settings.A)))
	}
	return nil, err
}

// revisions are each group's revision, for the groups settings holds.
func (p *Plugin) revisions(settings *Array) *Array {
	out := NewArray()
	for i := 0; i < settings.Len(); i++ {
		k, _ := settings.At(i)
		out.SetKey(k, Str(p.Revision(k.String())))
	}
	return out
}

// conflict is HT_CTC_Settings_Handler::conflict(): a 409 naming the groups
// whose revision has moved from the one the page loaded with.
func (p *Plugin) conflict(names []string, base *Array) *WPError {
	var moved []string
	for _, group := range names {
		if b, ok := base.Get(group); ok && b.K == String && p.Revision(group) != b.S {
			moved = append(moved, group)
		}
	}
	if len(moved) == 0 {
		return nil
	}
	conflicts, settings, revisions := NewArray(), NewArray(), NewArray()
	for _, group := range moved {
		conflicts.Append(Str(group))
		stored := p.H.Call("get_option", Str(group), ArrV(NewArray()))
		if !isArray(stored) {
			stored = ArrV(NewArray())
		}
		settings.Set(group, stored)
		revisions.Set(group, Str(p.Revision(group)))
	}
	e := apiError("settings_conflict", "These settings were changed somewhere else since this page loaded.", 409)
	e.Data.A.Set("conflicts", ArrV(conflicts))
	e.Data.A.Set("settings", ArrV(settings))
	e.Data.A.Set("revisions", ArrV(revisions))
	return e
}

// seedGroupDefaults is HT_CTC_Settings_Handler::seed_group_defaults():
// each group not stored yet is stored with its defaults first; it answers
// the groups that could not be.
func (p *Plugin) seedGroupDefaults(names []string) []string {
	var unseeded []string
	unset := func(group string) bool {
		v := p.H.Call("get_option", Str(group), Str(notSet))
		return v.K == String && v.S == notSet
	}
	for _, group := range names {
		if !isGroup(group) || !unset(group) {
			continue
		}
		defaults := p.Option(group)
		if !defaults.Truthy() {
			continue
		}
		if !p.updateOption(group, defaults) && unset(group) {
			unseeded = append(unseeded, group)
		}
	}
	return unseeded
}

// updateOption is update_option(), which also forgets the request's copy.
func (p *Plugin) updateOption(name string, v Value) bool {
	delete(p.cache, name)
	return p.H.Call("update_option", Str(name), v).Truthy()
}

// updateGroup is HT_CTC_Data_Processor::update_group(): update_option()'s
// false for a value it found unchanged counts as saved.
func (p *Plugin) updateGroup(group string, v Value) bool {
	if p.updateOption(group, v) {
		return true
	}
	old := p.H.Call("get_option", Str(group))
	return identical(v, old) || Serialize(v) == maybeSerialize(old)
}

// maybeSerialize is maybe_serialize() of an old value as update_option()
// compares it: an array's serialize() form; anything else never equals an
// array's.
func maybeSerialize(v Value) string {
	if v.K == Arr {
		return Serialize(v)
	}
	return ""
}

// saveToDB is HT_CTC_Data_Processor::save_settings_to_db().
func (p *Plugin) saveToDB(patch *Array) (*Array, *WPError) {
	var saved, errs []string
	savedData, previous, removed := NewArray(), NewArray(), NewArray()
	for i := 0; i < patch.Len(); i++ {
		k, value := patch.At(i)
		group := k.S
		existing := p.H.Call("get_option", Str(group), ArrV(NewArray()))
		if !isArray(existing) {
			existing = ArrV(NewArray())
		}
		previous.Set(group, existing)
		var applied []string
		merged := applyPatch(existing.A, value.A, listPaths(schema(group), nil), &applied)
		if len(applied) > 0 {
			paths := NewArray()
			for _, a := range applied {
				paths.Append(Str(a))
			}
			removed.Set(group, ArrV(paths))
		}
		mergedV := normalize(ArrV(merged))
		if p.updateGroup(group, mergedV) {
			saved = append(saved, group)
		} else {
			errs = append(errs, group)
		}
		stored := p.H.Call("get_option", Str(group), mergedV)
		if !isArray(stored) {
			stored = mergedV
		}
		savedData.Set(group, stored)
	}
	changed, before := NewArray(), NewArray()
	for i := 0; i < savedData.Len(); i++ {
		k, stored := savedData.At(i)
		old, _ := previous.Get(k.S)
		if !identical(stored, old) {
			changed.SetKey(k, stored)
			before.SetKey(k, old)
		}
	}
	if changed.Len() > 0 {
		p.H.Action("ht_ctc_ah_admin_after_save_settings", ArrV(changed), ArrV(before))
	}
	if len(errs) > 0 {
		e := apiError("save_failed", "Could not save settings for: "+strings.Join(errs, ", "), 500)
		settings := NewArray()
		for _, group := range saved {
			v, _ := savedData.Get(group)
			settings.Set(group, v)
		}
		e.Data.A.Set("failed", strList(errs))
		e.Data.A.Set("saved_groups", strList(saved))
		e.Data.A.Set("settings", ArrV(settings))
		return nil, e
	}
	out := NewArray()
	out.Set("message", Str("Settings saved successfully."))
	out.Set("saved_groups", strList(saved))
	out.Set("removed", ArrV(removed))
	out.Set("settings", ArrV(savedData))
	return out, nil
}

func strList(list []string) Value {
	out := NewArray()
	for _, s := range list {
		out.Append(Str(s))
	}
	return ArrV(out)
}

// applyPatch is HT_CTC_Data_Processor::apply_patch(): the patch's nulls
// delete, recording each deleted path, then the rest merges in, lists
// replaced whole.
func applyPatch(existing, patch *Array, lists [][]string, applied *[]string) *Array {
	value := applyDeletions(existing, patch, lists, nil, applied)
	return mergeRecursive(ArrV(value), withoutDeletions(patch, lists, nil), lists, nil)
}

func applyDeletions(value, patch *Array, lists [][]string, path []string, applied *[]string) *Array {
	value = value.Copy()
	if len(path) > maxMergeDepth {
		return value
	}
	for i := 0; i < patch.Len(); i++ {
		k, next := patch.At(i)
		j := value.find(k)
		if j < 0 {
			continue
		}
		at := with(path, k.String())
		if next.K == Null {
			value.entries = append(value.entries[:j:j], value.entries[j+1:]...)
			*applied = append(*applied, brackets(at))
			continue
		}
		if cur := value.entries[j].val; isArray(next) && isArray(cur) && !isListAt(lists, at) {
			value.entries[j].val = ArrV(applyDeletions(cur.A, next.A, lists, at, applied))
		}
	}
	return value
}

func withoutDeletions(patch *Array, lists [][]string, path []string) *Array {
	out := NewArray()
	if len(path) > maxMergeDepth {
		return out
	}
	for i := 0; i < patch.Len(); i++ {
		k, next := patch.At(i)
		if next.K == Null {
			continue
		}
		at := with(path, k.String())
		if !isArray(next) || isListAt(lists, at) {
			out.SetKey(k, next)
			continue
		}
		if child := withoutDeletions(next.A, lists, at); child.Len() > 0 || next.A.Len() == 0 {
			out.SetKey(k, ArrV(child))
		}
	}
	return out
}

func mergeRecursive(existing Value, values *Array, lists [][]string, path []string) *Array {
	merged := NewArray()
	if isArray(existing) {
		merged = existing.A.Copy()
	}
	if len(path) > maxMergeDepth {
		return merged
	}
	for i := 0; i < values.Len(); i++ {
		k, v := values.At(i)
		at := with(path, k.String())
		if !isArray(v) || isListAt(lists, at) {
			merged.SetKey(k, v)
			continue
		}
		var cur Value
		if j := merged.find(k); j >= 0 {
			cur = merged.entries[j].val
		}
		merged.SetKey(k, ArrV(mergeRecursive(cur, v.A, lists, at)))
	}
	return merged
}

// brackets is a path as `a[b][c]`.
func brackets(path []string) string {
	var b strings.Builder
	b.WriteString(path[0])
	for _, k := range path[1:] {
		b.WriteString("[" + k + "]")
	}
	return b.String()
}

// normalize is HT_CTC_Data_Processor::normalize_structure(): objects
// become arrays, all the way down.
func normalize(v Value) Value {
	if v.K != Arr {
		return v
	}
	out := NewArray()
	for i := 0; i < v.A.Len(); i++ {
		k, el := v.A.At(i)
		if v.A.Object {
			k = KeyOf(k.String())
		}
		out.SetKey(k, normalize(el))
	}
	return ArrV(out)
}

// identical is PHP's === of two values; objects are never the same
// instance here.
func identical(a, b Value) bool {
	if a.K != b.K {
		return false
	}
	switch a.K {
	case Bool:
		return a.B == b.B
	case Int:
		return a.I == b.I
	case Float:
		return a.F == b.F
	case String:
		return a.S == b.S
	case Arr:
		if a.A.Object || b.A.Object || a.A.Len() != b.A.Len() {
			return false
		}
		for i := 0; i < a.A.Len(); i++ {
			ka, va := a.A.At(i)
			kb, vb := b.A.At(i)
			if ka != kb || !identical(va, vb) {
				return false
			}
		}
	}
	return true
}

// Serialize is PHP's serialize().
func Serialize(v Value) string {
	var b strings.Builder
	serializeTo(&b, v)
	return b.String()
}

func serializeTo(b *strings.Builder, v Value) {
	switch v.K {
	case Null:
		b.WriteString("N;")
	case Bool:
		if v.B {
			b.WriteString("b:1;")
		} else {
			b.WriteString("b:0;")
		}
	case Int:
		b.WriteString("i:" + strconv.FormatInt(v.I, 10) + ";")
	case Float:
		b.WriteString("d:" + serializeFloat(v.F) + ";")
	case String:
		serializeString(b, v.S)
	case Arr:
		if v.A.Object {
			b.WriteString(`O:8:"stdClass":`)
		} else {
			b.WriteString("a:")
		}
		b.WriteString(strconv.Itoa(v.A.Len()) + ":{")
		for i := 0; i < v.A.Len(); i++ {
			k, el := v.A.At(i)
			if k.IsInt {
				b.WriteString("i:" + strconv.FormatInt(k.I, 10) + ";")
			} else {
				serializeString(b, k.S)
			}
			serializeTo(b, el)
		}
		b.WriteString("}")
	}
}

func serializeString(b *strings.Builder, s string) {
	b.WriteString("s:" + strconv.Itoa(len(s)) + `:"` + s + `";`)
}

// serializeFloat is a float as serialize() writes it with
// serialize_precision -1.
func serializeFloat(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NAN"
	case math.IsInf(f, 1):
		return "INF"
	case math.IsInf(f, -1):
		return "-INF"
	}
	return strings.ToUpper(jsonFloat(f))
}

// FieldsParams is the REST server's sanitize_params() for the fields
// route: group and groups through sanitize_text_field(), an array
// becoming "". GetFields takes the parameters after it.
func (p *Plugin) FieldsParams(params *Array) *Array {
	out := params.Copy()
	for _, name := range []string{"group", "groups"} {
		if v, _ := out.Get(name); v.K != Null {
			s := ""
			if v.K != Arr {
				s = p.textField(v.String())
			}
			out.Set(name, Str(s))
		}
	}
	return out
}

func isBatch(params *Array) bool {
	raw, _ := params.Get("groups")
	return raw.K != Null && !(raw.K == String && raw.S == "")
}

// RequestedGroups is HT_CTC_Fields_Handler::requested_groups(): the groups
// named, each through sanitize_key() and sanitize_file_name(), without
// repeats, at most 25.
func (p *Plugin) RequestedGroups(params *Array) []string {
	var raw Value
	if isBatch(params) {
		raw, _ = params.Get("groups")
	} else {
		g, _ := params.Get("group")
		raw = Str(g.String())
	}
	var list []Value
	if isArray(raw) {
		list = raw.A.Values()
	} else {
		for _, s := range strings.Split(raw.String(), ",") {
			list = append(list, Str(s))
		}
	}
	var clean []string
	seen := map[string]bool{}
	for _, g := range list {
		if !isScalar(g) {
			continue
		}
		name := sanitizeFileName(p.SanitizeKey(Str(g.String())))
		if name != "" && !seen[name] {
			seen[name] = true
			clean = append(clean, name)
		}
	}
	if len(clean) > maxGroupsPerRequest {
		clean = clean[:maxGroupsPerRequest]
	}
	return clean
}

// GetFields is HT_CTC_Fields_Handler::get_settings_fields(), the fields
// route's callback. fields answers a group's fields as PHP's JSON, ok false
// for a group the admin page does not have.
func (p *Plugin) GetFields(params *Array, fields func(string) (string, bool)) (status int, body string) {
	if !p.can() {
		return forbidden().Response()
	}
	invalid := apiError("invalid_group", "Invalid group", 400)
	requested := p.RequestedGroups(params)
	if len(requested) == 0 {
		return invalid.Response()
	}
	batch := isBatch(params)
	results := NewArray()
	for _, group := range requested {
		f := fieldsOf(group, fields)
		if f.Len() == 0 {
			if batch {
				continue
			}
			return invalid.Response()
		}
		results.Set(strings.ReplaceAll(group, "-", "_"), ArrV(f))
	}
	if results.Len() == 0 {
		return invalid.Response()
	}
	out := NewArray()
	if batch {
		out.Set("groups", ArrV(results))
	} else {
		_, first := results.At(0)
		out.Set("fields", first)
	}
	return success(out)
}

// fieldsOf is a group's fields as an array, nil for none.
func fieldsOf(group string, fields func(string) (string, bool)) *Array {
	raw, ok := fields(group)
	if !ok {
		return nil
	}
	if v, ok := DecodeJSON(raw, true); ok && isArray(v) {
		return v.A
	}
	return nil
}
