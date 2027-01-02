// SPDX-License-Identifier: AGPL-3.0-or-later

package wh

import "strings"

// Failure is a CFTZ_Exception: its WP_Error's code and message, and the
// request and response the error carries, nil where it has none.
type Failure struct {
	Code     Value
	Message  string
	Request  *Array
	Response *Response
}

// Response is a request's answer.
type Response struct {
	Code    int64
	Headers [][2]string
	Body    string
}

// JSON is the answer as wp_remote_request() gives it, for the hooks that
// receive it.
func (r *Response) JSON() *Array {
	headers := NewArray()
	for _, h := range r.Headers {
		headers.Set(h[0], Str(h[1]))
	}
	status := NewArray()
	status.Set("code", IntV(r.Code))
	status.Set("message", Str(StatusDesc(r.Code)))
	out := NewArray()
	out.Set("headers", ArrV(headers))
	out.Set("body", Str(validUTF8(r.Body)))
	out.Set("response", ArrV(status))
	return out
}

func failed(message string) *Failure { return &Failure{Code: IntV(0), Message: message} }

func encodeData(v Value) (string, *Failure) {
	json, ok := EncodeJSON(v)
	if !ok {
		return "", failed("Form data could not be encoded as JSON: Inf and NaN cannot be JSON encoded")
	}
	return json, nil
}

// HookURL is a webhook's URL with each placeholder the data's urlencode()d
// value, a list's joined by `|`; filter is ctz_hook_url_placeholder.
func HookURL(url string, data *Array, filter func(value, placeholder, key string) string) string {
	for _, name := range Placeholders(url) {
		value, _ := data.Get(name)
		text := value.String()
		if value.K == Arr {
			text = implode("|", value.A)
		}
		placeholder := "[" + name + "]"
		url = strings.ReplaceAll(url, placeholder, filter(URLEncode(text), placeholder, name))
	}
	return url
}

func implode(sep string, a *Array) string {
	texts := make([]string, a.Len())
	for i, v := range a.Values() {
		texts[i] = v.String()
	}
	return strings.Join(texts, sep)
}

var methods = []string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// Args is pull_the_trigger()'s request arguments before ctz_hook_url and
// ctz_post_request_args; charset is the blog_charset option.
func Args(data *Array, props *Array, tags []Tag, charset string, special SpecialFunc) (*Array, *Failure) {
	body, fail := encodeData(ArrV(data))
	if fail != nil {
		return nil, fail
	}
	isJSON := true
	if custom, _ := props.Get("custom_body"); custom.Truthy() {
		if body, fail = ReplaceBody(custom.String(), data, tags); fail != nil {
			return nil, fail
		}
		decoded, ok := DecodeJSON(body)
		isJSON = ok && decoded.K != Null
	}
	method := "POST"
	if given, ok := props.Get("custom_method"); ok && given.K != Null {
		method = strings.ToUpper(given.String())
	}
	if !in(method, methods) {
		method = "POST"
	}
	customHeaders, _ := props.Get("custom_headers")
	headers, err := Headers(customHeaders.String(), isJSON, charset, data, special)
	if err != nil {
		return nil, failed(err.Error())
	}
	args := NewArray()
	args.Set("redirection", IntV(10))
	args.Set("timeout", IntV(30))
	args.Set("method", Str(method))
	args.Set("body", Str(body))
	args.Set("headers", ArrV(headers))
	if method != "GET" {
		return args, nil
	}
	if !isJSON {
		f := failed("Webhook has method GET but body is not a JSON to be passed as query params.")
		f.Request = args
		return nil, f
	}
	decoded, _ := DecodeJSON(body)
	args.Set("body", decoded)
	return args, nil
}

// Headers is create_headers(): the content type, then each custom line split
// at its first colon, with placeholders replaced and controls made spaces.
func Headers(custom string, isJSON bool, charset string, data *Array, special SpecialFunc) (*Array, error) {
	headers := NewArray()
	kind := "text/plain"
	if isJSON {
		kind = "application/json"
	}
	if Str(charset).Truthy() {
		kind += "; charset=" + charset
	}
	headers.Set("Content-Type", Str(kind))
	for _, line := range strings.Split(custom, "\n") {
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		name, value = strings.Trim(name, phpTrim), strings.Trim(value, phpTrim)
		for _, tag := range Placeholders(value) {
			given, _ := data.Get(tag)
			if given.K == Arr {
				given = Str(implode(", ", given.A))
			} else if given.K == Null {
				given = Str("")
			}
			replaced, err := special(tag, given)
			if err != nil {
				return nil, err
			}
			value = strings.ReplaceAll(value, "["+tag+"]", ControlsToSpace(replaced.String()))
		}
		headers.Set(name, Str(value))
	}
	return headers, nil
}

// ReplaceBody is replace_body_placeholders(): each placeholder the value as
// JSON (as text inside a string), an empty acceptance 0, a checkbox [].
func ReplaceBody(body string, data *Array, tags []Tag) (string, *Failure) {
	byName := map[string]Tag{}
	for _, t := range tags {
		if Str(t.Name).Truthy() {
			byName[t.Name] = t
		}
	}
	asJSON, asText := map[string]string{}, map[string]string{}
	for i := 0; i < data.Len(); i++ {
		k, value := data.At(i)
		if t, ok := byName[k.String()]; ok && !value.Truthy() {
			switch t.Basetype {
			case "acceptance":
				value = IntV(0)
			case "checkbox":
				value = ArrV(NewArray())
			}
		}
		placeholder := "[" + k.String() + "]"
		json, fail := fragment(value)
		if fail != nil {
			return "", fail
		}
		plain, fail := valueToText(value)
		if fail != nil {
			return "", fail
		}
		text, fail := fragment(plain)
		if fail != nil {
			return "", fail
		}
		asJSON[placeholder], asText[placeholder] = json, text
	}
	var b strings.Builder
	for i, part := range splitStrings(body) {
		table := asJSON
		if i%2 == 1 {
			table = asText
		}
		b.WriteString(Strtr(part, table))
	}
	return b.String(), nil
}

// fragment is encode_json_fragment(): a string's JSON without its quotes.
func fragment(v Value) (string, *Failure) {
	json, fail := encodeData(v)
	if fail == nil && len(json) >= 2 && json[0] == '"' && json[len(json)-1] == '"' {
		json = json[1 : len(json)-1]
	}
	return json, fail
}

func valueToText(v Value) (Value, *Failure) {
	if v.K != Arr {
		return v, nil
	}
	nested := !v.A.isList()
	for _, item := range v.A.Values() {
		nested = nested || item.K == Arr
	}
	if nested {
		json, fail := encodeData(v)
		return Str(json), fail
	}
	return Str(implode(", ", v.A)), nil
}

// splitStrings is preg_split() of the body at its JSON strings, kept: the
// strings are the odd parts.
func splitStrings(s string) []string {
	parts := []string{}
	from := 0
	for at := 0; at < len(s); at++ {
		if s[at] != '"' {
			continue
		}
		end := closingQuote(s, at)
		if end < 0 {
			break
		}
		parts = append(parts, s[from:at], s[at:end+1])
		from, at = end+1, end
	}
	return append(parts, s[from:])
}

func closingQuote(s string, at int) int {
	for i := at + 1; i < len(s); i++ {
		switch s[i] {
		case '"':
			return i
		case '\\':
			i++
		}
	}
	return -1
}

// URL is the request's URL: a GET's data in its query as Requests builds
// it; false for data http_build_query() takes no scalar of.
func URL(url string, args *Array) (string, bool) {
	method, _ := args.Get("method")
	if method.String() != "GET" {
		return url, true
	}
	body, _ := args.Get("body")
	switch {
	case body.K == Arr:
		return FormatGet(url, body.A), true
	case body.Truthy():
		return "", false
	}
	return url, true
}

// Accepted is in_array( $code, $accepted_statuses ), PHP's loose compare
// of an integer.
func Accepted(code int64, statuses Value) bool {
	for _, s := range statuses.A.Values() {
		switch s.K {
		case Int:
			if s.I == code {
				return true
			}
		case String:
			if n, ok := numeric(s.S); ok && n == float64(code) {
				return true
			}
		case Float:
			if s.F == float64(code) {
				return true
			}
		case Bool:
			if s.B == (code != 0) {
				return true
			}
		}
	}
	return false
}
