// SPDX-License-Identifier: AGPL-3.0-or-later

package switcher

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// reference is what ParseQuery answers, read with encoding/json.
func reference(getJSON string) Query {
	var raw map[string]any
	d := json.NewDecoder(bytes.NewReader([]byte(getJSON)))
	d.UseNumber()
	q := Query{}
	if !json.Valid([]byte(getJSON)) || d.Decode(&raw) != nil {
		return q
	}
	for k, v := range raw {
		switch v := v.(type) {
		case string:
			q[k] = v
		case json.Number:
			q[k] = v.String()
		}
	}
	return q
}

// FuzzParseQuery checks the `$_GET` reader against encoding/json on any
// input, and that a request read from it keeps its fields to what they allow.
func FuzzParseQuery(f *testing.F) {
	for _, seed := range []string{
		`{"taxonomy_switcher":"1","from_tax":" Category ","terms":"3, 4 4,0,x,5","n":12.5e-1}`,
		`{"a":"\u00e9\ud83d\ude00\ud800 \"q\"","b":[1,{"c":null}],"d":true,"a":false}`,
		`{}`, `[]`, `{"a":"x"} {}`, `{"a":01}`, `not json`, `{"a":"\u12"}`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, in string) {
		got, want := ParseQuery(in), reference(in)
		if strings.Count(in, "[")+strings.Count(in, "{") < maxDepth && !reflect.DeepEqual(got, want) {
			t.Fatalf("%q: got %q, want %q", in, got, want)
		}
		if p := Params(`{"method":"POST","params":` + in + `}`); strings.Count(in, "[")+strings.Count(in, "{") < maxDepth-1 && json.Valid([]byte(in)) && !reflect.DeepEqual(p, want) {
			t.Fatalf("params %q: got %q, want %q", in, p, want)
		}
		r := ReadRequest(got)
		if len(r.From) > 32 || strings.Trim(r.From, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-") != "" {
			t.Fatalf("taxonomy %q", r.From)
		}
		seen := map[uint64]bool{}
		for _, id := range r.Terms {
			if seen[id] {
				t.Fatalf("terms %v", r.Terms)
			}
			seen[id] = true
		}
	})
}
