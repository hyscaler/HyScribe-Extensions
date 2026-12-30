// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import "strings"

// Failed is a failure with no request, such as data the port cannot read.
func Failed(message string) *Failure { return failed(message) }

// HTTPFailed is wp_safe_remote_request()'s WP_Error, its request added.
func HTTPFailed(message string, args *Array) *Failure {
	return &Failure{Code: Str("http_request_failed"), Message: message, Request: args}
}

// Check is the accepted statuses' check of an answer.
func Check(got *Response, args *Array, statuses Value) *Failure {
	if Accepted(got.Code, statuses) {
		return nil
	}
	return &Failure{Code: IntV(got.Code), Message: "Webhook returned a error code.", Request: args, Response: got}
}

// JSON is the failure as the hooks that receive the exception get it: its
// code, message and data.
func (f *Failure) JSON() *Array {
	data := NewArray()
	if f.Request != nil {
		data.Set("request", ArrV(f.Request))
	}
	if f.Response != nil {
		data.Set("result", ArrV(f.Response.JSON()))
	}
	out := NewArray()
	out.Set("code", f.Code)
	out.Set("message", Str(f.Message))
	out.Set("data", ArrV(data))
	return out
}

// Outgoing is what the host's client sends: a GET without a body, an array
// body as Requests' query, and no empty header, as PHP's cURL drops it.
func Outgoing(args *Array) (method string, headers [][2]string, body string, timeout uint32) {
	method = get(args, "method").String()
	if h := get(args, "headers"); h.K == Arr {
		for i := 0; i < h.A.Len(); i++ {
			k, v := h.A.At(i)
			if value := strings.Trim(v.String(), " \t"); value != "" {
				headers = append(headers, [2]string{k.String(), value})
			}
		}
	}
	if b := get(args, "body"); method != "GET" {
		body = b.String()
		if b.K == Arr {
			body = BuildQuery(b.A)
		}
	}
	timeout = uint32(min(max(Intval(get(args, "timeout")), 0), 30))
	return method, headers, body, timeout
}

func get(a *Array, key string) Value {
	v, _ := a.Get(key)
	return v
}

// FailureMessage is $contact_form->message( 'mail_sent_ng' ), which the
// Contact Forms port hands over with a sent submission.
func FailureMessage(submission *Array) string {
	if messages := get(submission, "messages"); messages.K == Arr {
		if m, ok := messages.A.Get("mail_sent_ng"); ok {
			return m.String()
		}
	}
	return "There was an error trying to send your message. Please try again later."
}

// Absint is PHP's absint().
func Absint(v Value) int64 {
	n := Intval(v)
	if n < 0 {
		n = -n
	}
	return max(n, 0)
}

// AjaxNonce is the nonce check_ajax_referer() reads from $_REQUEST.
func AjaxNonce(request *Array, arg string) string {
	for _, name := range []string{arg, "_ajax_nonce", "_wpnonce"} {
		if v, ok := request.Get(name); ok {
			return v.String()
		}
	}
	return ""
}

// Notice is check_cf7_plugin()'s notice; onPlugins is whether the screen
// is the Plugins screen, link Plugins' URL, escaped.
func Notice(onPlugins bool, link string) string {
	out := `<div class="notice notice-error is-dismissible">` +
		`<p>You need to install/activate <a href="http://contactform7.com/" target="_blank"> Contact Form 7</a> plugin to use <strong> CF7 to Webhook </strong>`
	if onPlugins {
		return out + ".</p></div>"
	}
	return out + `. <a href="` + link + `">Do it now?</a></p></div>`
}

// AdminL10n is the CTZ_ADMIN object of the admin script.
func AdminL10n(templatesURL string) string {
	messages := NewArray()
	for _, m := range [][2]string{
		{"open_docs", "This template has documentation.<br>Open in another tab?"},
		{"confirm_all", `This action will replace "Headers" and "Body" and remove "Special Mail Tags".`},
		{"confirm_body", `This action will replace "Body" and remove "Special Mail Tags" and "Headers".`},
		{"save_to_preview", "Save to load preview."},
		{"btn_no", "No"}, {"btn_yes", "Yes"}, {"btn_cancel", "Cancel"}, {"btn_continue", "Continue"},
		{"choose_template", "Choose a template"},
		{"confirm_delete_uploads", "This action will delete all files uploaded with this form since always.<br>Links sent to webhook will stop working."},
		{"delete_uploads_error", "The files could not be deleted. Reload the page and try again."},
	} {
		messages.Set(m[0], Str(m[1]))
	}
	groups := NewArray()
	groups.Set("default", Str("Default"))
	l10n := NewArray()
	l10n.Set("templates_url", Str(templatesURL))
	l10n.Set("groups", ArrV(groups))
	l10n.Set("messages", ArrV(messages))
	json, _ := EncodeJSON(ArrV(l10n))
	return json
}
