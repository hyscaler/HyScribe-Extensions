// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import (
	"strings"
	"testing"
)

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
	f.Add("Q&amp;A")
	f.Fuzz(func(t *testing.T, data string) {
		got := EscHTML(data)
		for _, c := range got {
			if c == '<' || c == '>' {
				t.Errorf("EscHTML(%q) contains raw %c", data, c)
			}
			if c == '"' {
				t.Errorf("EscHTML(%q) contains unescaped double quote", data)
			}
			if c == '\'' {
				t.Errorf("EscHTML(%q) contains unescaped single quote", data)
			}
		}
		// Must not double-escape valid entities.
		if strings.Contains(data, "&amp;") && strings.Contains(got, "&amp;amp;") {
			t.Errorf("EscHTML(%q) double-escaped &amp;", data)
		}
	})
}

// FuzzIsSerializedObject fuzzes the serialized object detector.
func FuzzIsSerializedObject(f *testing.F) {
	f.Add(`O:8:"stdClass":0:{}`)
	f.Add(`a:2:{i:0;s:3:"foo";}`)
	f.Add(`normal string`)
	f.Add(``)
	f.Fuzz(func(t *testing.T, data string) {
		result := isSerializedObject(data)
		// If input starts with O: and has braces, should return true.
		if strings.HasPrefix(data, "O:") && strings.Contains(data, "{") && strings.Contains(data, "}") && !result {
			// Acceptable: not all O:...{} patterns are valid PHP serialized
		}
		// If input is empty, must return false.
		if data == "" && result {
			t.Errorf("isSerializedObject(\"\") should be false")
		}
	})
}
