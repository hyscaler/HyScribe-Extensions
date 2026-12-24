// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import (
	"os"
	"strings"
	"testing"
)

// TestEscGolden checks EscHTML against PHP's esc_html() rows, when the
// golden file exists (recorded by reference/esc-golden.php).
func TestEscGolden(t *testing.T) {
	data, err := os.ReadFile("../tests/golden/esc.tsv")
	if err != nil {
		t.Skip("no esc.tsv golden file; record it with reference/esc-golden.php")
	}
	for i, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 2 {
			continue
		}
		input := fromHex(parts[0])
		want := fromHex(parts[1])
		got := EscHTML(input)
		if got != want {
			t.Errorf("row %d: EscHTML(%q)\n  got  %q\n  want %q", i+1, input, got, want)
		}
	}
}

// TestPHPGolden checks the V type's conversions against PHP's rows, when
// the golden file exists (recorded by reference/php-golden.php).
func TestPHPGolden(t *testing.T) {
	data, err := os.ReadFile("../tests/golden/php.tsv")
	if err != nil {
		t.Skip("no php.tsv golden file; record it with reference/php-golden.php")
	}
	for i, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		if strings.HasPrefix(line, "loose\t") {
			// Loose comparison rows.
			parts := strings.SplitN(line, "\t", 4)
			if len(parts) < 4 {
				continue
			}
			a, aOK := DecodeJSON(parts[1])
			b, bOK := DecodeJSON(parts[2])
			if !aOK || !bOK {
				continue
			}
			want := parts[3] == "1"
			got := Loose(a, b)
			if got != want {
				t.Errorf("row %d: Loose(%s, %s) = %v, want %v", i+1, parts[1], parts[2], got, want)
			}
			continue
		}
		parts := strings.SplitN(line, "\t", 7)
		if len(parts) < 6 {
			continue
		}
		v, ok := DecodeJSON(parts[0])
		if !ok {
			continue
		}
		wantStr := fromHex(parts[1])
		gotStr := v.String()
		if gotStr != wantStr {
			t.Errorf("row %d: %s String() = %q, want %q", i+1, parts[0], gotStr, wantStr)
		}
		wantEmpty := parts[5] == "1"
		gotEmpty := Empty(v)
		if gotEmpty != wantEmpty {
			t.Errorf("row %d: %s Empty() = %v, want %v", i+1, parts[0], gotEmpty, wantEmpty)
		}
	}
}

// fromHex decodes a hex-encoded string.
func fromHex(s string) string {
	var b []byte
	for i := 0; i+1 < len(s); i += 2 {
		hi := unhex(s[i])
		lo := unhex(s[i+1])
		if hi < 0 || lo < 0 {
			return s
		}
		b = append(b, byte(hi<<4|lo))
	}
	return string(b)
}

func unhex(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	}
	return -1
}
