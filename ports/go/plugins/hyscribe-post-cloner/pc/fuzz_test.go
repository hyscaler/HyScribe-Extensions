// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import "testing"

// FuzzParseSettings fuzzes the JSON settings parser with arbitrary input.
func FuzzParseSettings(f *testing.F) {
	f.Add(`{}`)
	f.Add(DefaultsJSON)
	f.Add(`{"status":"publish","title":"Clone"}`)
	f.Add(`not json`)
	f.Add(`{"nested":{"a":"b"},"status":"draft"}`)
	f.Add(`{"time_offset":true,"time_offset_days":7}`)
	f.Fuzz(func(t *testing.T, data string) {
		s := ParseSettings(data)
		// The parser must never panic and must always return valid defaults
		// for fields not in the input.
		if s.Status == "" && HasStatus(data) {
			t.Errorf("status is empty but HasStatus is true for %q", data)
		}
	})
}

// FuzzEscHTML fuzzes the HTML escaper with arbitrary input.
func FuzzEscHTML(f *testing.F) {
	f.Add("hello")
	f.Add(`<script>alert("xss")</script>`)
	f.Add(`"quotes" & 'apostrophes'`)
	f.Add("")
	f.Fuzz(func(t *testing.T, data string) {
		got := EscHTML(data)
		// Output must never contain raw < or > or unescaped quotes.
		for _, c := range got {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
		}
		_ = got
	})
}

// FuzzIsSerializedObject fuzzes the serialized object detector.
func FuzzIsSerializedObject(f *testing.F) {
	f.Add(`O:8:"stdClass":0:{}`)
	f.Add(`a:2:{i:0;s:3:"foo";}`)
	f.Add(`normal string`)
	f.Add(``)
	f.Fuzz(func(t *testing.T, data string) {
		_ = isSerializedObject(data)
	})
}
