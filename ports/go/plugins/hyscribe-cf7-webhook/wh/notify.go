// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import "strings"

// notification is the error mail's text, as the plugin's
// trigger_error_notification() writes it.
const notification = `
Hey! How are you?

"CF7 to Webhook" has a built-in feature that detects when a webhook fails and notifies you with this automated email.

- Form: [FORM]
- Webhook: [WEBHOOK]
- Error: [EXCEPTION]

Request Method:
[REQUEST_METHOD]

Request Headers:
[REQUEST_HEADERS]

Request Body:
[REQUEST_BODY]

Response Code:
[RESPONSE_CODE]

Response Message:
[RESPONSE_MESSAGE]

Response Headers:
[RESPONSE_HEADERS]

Response Body:
[RESPONSE_BODY]

--

You'll receive one notification for each webhook with errors.
Other webhooks maybe were successful.

Please, be careful sharing this data (even in WordPress official support forum).
It may contain sensitive data.
            `

// The request headers an error mail hides the values of.
var sensitive = []string{"authorization", "x-api-key", "api-key", "x-auth-token", "cookie"}

// responseHeaders is wp_json_encode() of a response's headers: Requests'
// CaseInsensitiveDictionary, an object without public properties.
const responseHeaders = "{}"

// Notification is trigger_error_notification()'s mail for a failed
// webhook: its subject and its text, blogname the option.
func Notification(formID, formTitle, blogname, webhook string, f *Failure) (string, string) {
	form := "#" + formID + " - " + formTitle
	json := func(v Value) string {
		out, _ := EncodeJSON(v)
		return out
	}
	method, headers, body := "(MAYBE) POST", "[]", "[]"
	if f.Request != nil {
		if m, ok := f.Request.Get("method"); ok {
			method = m.String()
		}
		h, _ := f.Request.Get("headers")
		headers = json(redacted(h))
		b, ok := f.Request.Get("body")
		if !ok {
			b = ArrV(NewArray())
		}
		body = json(b)
	}
	code, message, gotHeaders, gotBody := `""`, `""`, "[]", `""`
	if r := f.Response; r != nil {
		code, message, gotHeaders = json(IntV(r.Code)), json(Str(StatusDesc(r.Code))), responseHeaders
		gotBody = json(Str(validUTF8(r.Body)))
	}
	text := notification
	for _, pair := range [][2]string{
		{"[FORM]", form}, {"[WEBHOOK]", webhook}, {"[EXCEPTION]", json(Str(f.Message))},
		{"[REQUEST_METHOD]", method}, {"[REQUEST_HEADERS]", headers}, {"[REQUEST_BODY]", body},
		{"[RESPONSE_CODE]", code}, {"[RESPONSE_MESSAGE]", message}, {"[RESPONSE_HEADERS]", gotHeaders},
		{"[RESPONSE_BODY]", gotBody},
	} {
		text = strings.ReplaceAll(text, pair[0], pair[1])
	}
	subject := "[" + SpecialcharsDecode(blogname) + "] Webhook Error on Form " + form
	return subject, text
}

// redacted is the request's headers, (array) cast, the sensitive ones'
// values hidden.
func redacted(h Value) Value {
	out := NewArray()
	if h.K != Arr {
		if h.K != Null {
			out.Append(h)
		}
		return ArrV(out)
	}
	for i := 0; i < h.A.Len(); i++ {
		k, v := h.A.At(i)
		if in(strings.ToLower(k.String()), sensitive) {
			v = Str("***REDACTED***")
		}
		out.SetKey(k, v)
	}
	return ArrV(out)
}
