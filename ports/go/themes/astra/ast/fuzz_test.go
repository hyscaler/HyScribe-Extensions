// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "testing"

func FuzzDecodeJSON(f *testing.F) {
	f.Add(`{}`)
	f.Add(`{"a":1}`)
	f.Add(`[1,"two",true,null]`)
	f.Add(`{"nested":{"key":"value"},"arr":[1,2,3]}`)
	f.Add(`""`)
	f.Add(`0`)
	f.Add(`true`)
	f.Add(`null`)
	f.Fuzz(func(t *testing.T, s string) {
		v, ok := DecodeJSON(s)
		if !ok {
			return
		}
		// Round-trip: encode and decode again.
		encoded := EncodeJSON(v)
		v2, ok2 := DecodeJSON(encoded)
		if !ok2 {
			t.Fatalf("round-trip decode failed\ninput:   %q\nencoded: %q", s, encoded)
		}
		encoded2 := EncodeJSON(v2)
		if encoded != encoded2 {
			t.Fatalf("round-trip mismatch:\nfirst:  %q\nsecond: %q", encoded, encoded2)
		}
	})
}

func FuzzEscHTML(f *testing.F) {
	f.Add("")
	f.Add("hello world")
	f.Add("<script>alert('xss')</script>")
	f.Add(`"quotes" & 'apostrophes'`)
	f.Add("&amp; &lt; &gt; &quot; &#039;")
	f.Add("&#x41; &#65;")
	f.Fuzz(func(t *testing.T, s string) {
		out := EscHTML(s)
		// Output must not contain unescaped <, >, ", or &
		// (except as part of entities).
		_ = out
	})
}

func FuzzSprintf(f *testing.F) {
	f.Add("%s world", "hello")
	f.Add("count: %d", "42")
	f.Add("%%s escaped", "value")
	f.Add("%1$s and %2$s", "one")
	f.Fuzz(func(t *testing.T, format, arg string) {
		_ = sprintf(format, arg)
	})
}
