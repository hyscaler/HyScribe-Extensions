// SPDX-License-Identifier: AGPL-3.0-or-later

package mc

import "strings"

// Outcome is what the listener leaves for the response: a redirect to
// send, or nothing and the page renders as it would.
type Outcome struct {
	Redirect string
}

// SanitizeDeep is mc4wp_sanitize_deep(): every string stripped of tags
// and slashes, trimmed, &amp; decoded and cut at 1024 bytes.
func SanitizeDeep(v Value) Value {
	switch v.K {
	case String:
		s := Trim(Stripslashes(StripAllTags(v.S)))
		s = DecodeNoQuotes(s)
		if len(s) > 1024 {
			s = s[:1024]
		}
		return Str(s)
	case Arr:
		out := &Array{Object: v.A.Object}
		for i := 0; i < v.A.Len(); i++ {
			k, x := v.A.At(i)
			out.SetKey(k, SanitizeDeep(x))
		}
		return ArrV(out)
	}
	return v
}

// Listen is MC4WP_Form_Listener::action_init() over the request's POST:
// handled is false when the request posts no form.
func (p *Plugin) Listen() (Outcome, bool) {
	post := p.R.Post
	idv, _ := post.Get("_mc4wp_form_id")
	if !idv.Truthy() {
		return Outcome{}, false
	}
	f, err := p.GetForm(Intval(idv))
	if err != nil || f.Status != "publish" {
		return Outcome{}, false
	}
	p.HandleRequest(f, castArray(SanitizeDeep(Addslashes(ArrV(post)))))
	p.Validate(f)
	p.Submitted = f
	if !f.HasErrors() {
		if f.Config.Action == "unsubscribe" {
			f.AddError(Str("unauthorized"))
		} else {
			p.processSubscribe(f)
		}
	} else {
		for _, code := range f.Errors {
			f.AddNotice(p.GetMessage(f, code.String()), "error")
		}
	}
	return p.respond(f), true
}

func (p *Plugin) processSubscribe(f *Form) {
	emailType := p.EmailType(f)
	data := p.Data(f)
	ip := p.IP()
	entries, ok := p.Map(data, p.Lists(f))
	if !ok {
		f.AddError(Str(""))
		f.AddNotice(f.message("error"), "error")
		return
	}
	var result Result
	success := false
	var subscriber *Subscriber
	for _, e := range entries {
		subscriber = e.Subscriber
		subscriber.Status = "pending"
		if !f.setting("double_optin").Truthy() {
			subscriber.Status = "subscribed"
		}
		subscriber.EmailType = Str(emailType)
		subscriber.IPSignup = Value{}
		if ip != "" {
			subscriber.IPSignup = Str(ip)
		}
		subscriber.Tags = f.SubscriberTags()
		result, success = p.ListSubscribe(e.List, subscriber.EmailAddress, subscriber.ToArray(),
			f.setting("update_existing").Truthy(), f.setting("replace_interests").Truthy(), f.setting("update_only_empty_fields").Truthy())
		if !success {
			continue
		}
		result.ErrorCode = Str("")
	}
	if !success || !result.HasID {
		code := result.ErrorCode
		if code.K == Null {
			code = Str("")
		}
		if Intval(code) == 214 {
			f.AddError(Str("already_subscribed"))
			f.AddNotice(f.message("already_subscribed"), "notice")
			return
		}
		f.AddError(code)
		f.AddNotice(f.message("error"), "error")
		p.H.Action("mc4wp_form_api_error", IntV(f.ID), Str(result.ErrorMessage))
		return
	}
	email := Str(subscriber.EmailAddress)
	if result.Status == "subscribed" && result.WasAlreadyOn {
		f.LastEvent = "updated_subscriber"
		f.AddNotice(f.message("updated"), "success")
		p.H.Action("mc4wp_form_updated_subscriber", IntV(f.ID), email, ArrV(data))
	} else {
		f.LastEvent = "subscribed"
		f.AddNotice(f.message("subscribed"), "success")
		p.H.Action("mc4wp_form_added_subscriber", IntV(f.ID), email, ArrV(data))
	}
	p.H.Action("mc4wp_form_subscribed", IntV(f.ID), email, ArrV(data))
}

func (p *Plugin) respond(f *Form) Outcome {
	if !f.HasErrors() {
		p.H.Action("mc4wp_form_success", IntV(f.ID))
	} else {
		p.H.Action("mc4wp_form_error", IntV(f.ID))
		for _, e := range f.Errors {
			p.H.Action("mc4wp_form_error_"+e.String(), IntV(f.ID))
		}
	}
	p.H.Action("mc4wp_form_respond", IntV(f.ID))
	if !f.HasErrors() && !strings.Contains(p.R.Server.Accept, "application/json") {
		if url := p.RedirectURL(f); url != "" {
			return Outcome{Redirect: url}
		}
	}
	return Outcome{}
}

// Endpoint is the mc4wp/v1/form route's answer: the HTTP status, and
// for an error its WP_Error code, a string or an API status, and message.
func (p *Plugin) Endpoint() (int, Value, string) {
	f := p.Submitted
	if f == nil {
		return 404, Str("not_found"), "Resource does not exist."
	}
	if f.HasErrors() {
		code := f.Errors[0]
		return 400, code, p.GetMessage(f, code.String())
	}
	return 200, Value{}, ""
}
