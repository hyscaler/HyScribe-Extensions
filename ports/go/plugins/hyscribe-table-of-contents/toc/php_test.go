// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"encoding/json"
	"testing"
)

// The Go values the host and the port hand each other, beside those JSON
// decodes to (the PHP goldens cover those).
func TestGoValues(t *testing.T) {
	for _, c := range []struct {
		v     any
		str   string
		n     int64
		truth bool
	}{
		{float64(3), "3", 3, true},
		{2.5, "2.5", 2, true},
		{1e20, "1.0E+20", -9223372036854775808, true},
		{float64(0), "0", 0, false},
		{int64(-4), "-4", -4, true},
		{7, "7", 7, true},
		{0, "0", 0, false},
		{"9999999999999999999999", "9999999999999999999999", 0, true},
		{NewMap(), "Array", 0, false},
		{struct{}{}, "Array", 1, true},
	} {
		if got := Str(c.v); got != c.str {
			t.Errorf("Str(%#v) = %q, want %q", c.v, got, c.str)
		}
		if _, isFloat := c.v.(float64); !isFloat || c.v.(float64) < 1e19 {
			if got := Int(c.v); got != c.n {
				t.Errorf("Int(%#v) = %d, want %d", c.v, got, c.n)
			}
		}
		if got := Truthy(c.v); got != c.truth {
			t.Errorf("Truthy(%#v) = %v, want %v", c.v, got, c.truth)
		}
	}
	for _, v := range []any{nil, false, true, 2.5, int64(2), 2} {
		if _, ok := number(v); !ok {
			t.Errorf("number(%#v) is not a number", v)
		}
	}
	var m *Map
	if _, ok := m.Get("x"); ok {
		t.Error("a nil array has a key")
	}
	if DecodeJSON(`1 2`) != nil || DecodeJSON(`{"a":}`) != nil || DecodeJSON(`[1,`) != nil {
		t.Error("JSON with trailing or broken data decoded")
	}
	list := NewMap()
	list.Set("1", "a")
	for v, want := range map[any]string{7: "7", int64(8): "8", 2.5: "null", "\b\f\x01": `"\b\f\u0001"`} {
		if got := EncodeJSON(v); got != want {
			t.Errorf("EncodeJSON(%#v) = %s, want %s", v, got, want)
		}
	}
	if got := EncodeJSON(list); got != `{"1":"a"}` {
		t.Errorf("EncodeJSON of a map not a list = %s", got)
	}
	if got := EncodeJSON([]any{json.Number("1"), "x\u2028"}); got != `[1,"x\u2028"]` {
		t.Errorf("EncodeJSON of a list = %s", got)
	}
}
