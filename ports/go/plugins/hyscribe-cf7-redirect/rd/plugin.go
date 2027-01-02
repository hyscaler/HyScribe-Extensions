// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"sort"
	"strconv"
	"strings"
)

// Version is the original's version, which the package keeps.
const Version = "3.2.21"

// PostType is the post type the actions are stored as.
const PostType = "wpcf7r_action"

// Fields are the action meta keys the port reads, get_post_custom()'s
// first values.
var Fields = []string{
	"action_type", "action_status", "wpcf7_id", "wpcf7_rule_id",
	"page_id", "external_url", "use_external_url", "url_encode", "delay_redirect_seconds",
	"redirect_as_x_form_encoded_url", "http_build_query", "http_build_query_selectively",
	"http_build_query_selectively_fields", "after_sent_script", "open_in_new_tab",
}

// Action is a stored action: its post, its title and its meta.
type Action struct {
	ID, MenuOrder int64
	Title         string
	Fields        map[string]string
}

// Get is WPCF7R_Action::get(): the field, "" when it is not set.
func (a Action) Get(key string) string { return a.Fields[key] }

// Type is get_action_type(): the stored type, the two legacy names as
// they are migrated (the migration's write is not made).
func (a Action) Type() string {
	switch t := a.Get("action_type"); t {
	case "send_mail":
		return "SendMail"
	case "fire_script":
		return "FireScript"
	default:
		return t
	}
}

// classes are the action classes of the free plugin by their lower case
// names; get_action() finds one in any letter case, spaces in the type
// standing for underscores.
var classes = map[string]bool{
	"redirect": true, "firescript": true, "honeypot": true, "save_lead": true,
	"sendmail": true, "erasedatarequest": true, "send_to_api": true,
}

func class(t string) string {
	c := strings.ToLower(strings.ReplaceAll(t, " ", "_"))
	if !classes[c] {
		return ""
	}
	return c
}

// Host is what the plugin asks of WordPress. The component answers it
// through the SDK; go test answers it from what PHP recorded.
type Host interface {
	// Call answers a WordPress function by its name: get_permalink,
	// add_query_arg, wp_kses and sanitize_text_field.
	Call(name string, args ...Value) Value
	// Actions is wpcf7r_get_actions() of a form's active actions of the
	// default rule, in the query's order.
	Actions(form int64) []Action
	// GMDate is gmdate( $format, time() ).
	GMDate(format string) string
}

// Plugin is the request's Redirection: a fresh instance serves each
// request, so what a submission's actions answered lasts until the
// feedback response takes it.
type Plugin struct {
	Host     Host
	response *Array
	// rendered are the honeypots the form showed, styled their order.
	rendered map[int64]bool
	styled   []int64
}

// Ordered is get_actions()'s order: keyed "{priority}_{counter}", each
// action of a class counted, and sorted by key as ksort() compares those
// strings.
func Ordered(actions []Action) []Action {
	type keyed struct {
		key    string
		action Action
	}
	var list []keyed
	for _, a := range actions {
		c := class(a.Type())
		if c == "" {
			continue
		}
		priority := "2"
		if c == "save_lead" {
			priority = "1"
		}
		list = append(list, keyed{priority + "_" + strconv.Itoa(len(list)), a})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].key < list[j].key })
	out := make([]Action, len(list))
	for i, k := range list {
		out[i] = k.action
	}
	return out
}

// BeforeSendMail is handle_valid_actions() on wpcf7_before_send_mail, the
// form and the submission as the Contact Form 7 port passes them: each
// active action the free plugin registers is processed in order and its
// result kept by type. Of those, the redirect is ported and the honeypot
// answers what it answers there, nothing; the rest are left out.
func (p *Plugin) BeforeSendMail(form, submission string) {
	f, _ := DecodeJSON(form)
	s, _ := DecodeJSON(submission)
	id := Intval(field(f, "id"))
	actions := p.Host.Actions(id)
	if len(actions) == 0 {
		return
	}
	posted := NewArray()
	if v := field(s, "posted_data"); v.K == Arr {
		posted = v.A
	}
	results := NewArray()
	for _, a := range Ordered(actions) {
		var result Value
		switch class(a.Type()) {
		case "redirect":
			result = p.redirect(a, posted)
		case "honeypot":
		default:
			continue
		}
		list := NewArray()
		if v, ok := results.Get(a.Type()); ok {
			list = v.A
		}
		list.Append(result)
		results.Set(a.Type(), ArrV(list))
	}
	p.response = results
}

// FeedbackResponse is manipulate_cf7_response_object() on
// wpcf7_feedback_response: the actions' results merged before the
// response's keys, as array_merge() merges them.
func (p *Plugin) FeedbackResponse(response string) string {
	if p.response == nil {
		return response
	}
	r, ok := DecodeJSON(response)
	if !ok || r.K != Arr {
		return response
	}
	merged, _ := EncodeJSON(ArrV(ArrayMerge(p.response, r.A)))
	return merged
}

func field(v Value, key string) Value {
	if v.K != Arr {
		return Value{}
	}
	x, _ := v.A.Get(key)
	return x
}

// ArrayMerge is array_merge( $a, $b ): integer keys renumbered, a string
// key of b replacing a's value in its place.
func ArrayMerge(a, b *Array) *Array {
	out := NewArray()
	for _, arr := range []*Array{a, b} {
		for i := 0; i < arr.Len(); i++ {
			k, v := arr.At(i)
			if k.IsInt {
				out.Append(v)
			} else {
				out.SetKey(k, v)
			}
		}
	}
	return out
}
