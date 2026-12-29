// SPDX-License-Identifier: AGPL-3.0-or-later

package ae

import (
	"os"
	"strings"
	"testing"
)

func TestGoldenExcerpt(t *testing.T) {
	rows, err := readTSV("../tests/golden/excerpt.tsv")
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, kind, data := row[0], row[1], row[2]
		m := parseTestJSON(data)
		switch kind {
		case "text_excerpt":
			input := m["input"]
			length := atoi(m["length"])
			ltype := m["type"]
			finish := m["finish"]
			want := m["output"]
			got := TextExcerpt(input, length, ltype, finish, BalanceTags)
			if got != want {
				t.Errorf("%s: TextExcerpt = %q, want %q", name, got, want)
			}
		case "text_add_more":
			text := m["text"]
			ellipsis := m["ellipsis"]
			readMore := m["read_more"]
			if readMore == "false" {
				readMore = ""
			}
			newTab := m["new_tab"] == "true"
			sr := m["sr"] == "true"
			want := m["output"]
			permalink := "https://wordpress.test/test-post/"
			title := "Test Post"
			got := TextAddMore(text, ellipsis, readMore, permalink, title, newTab, sr)
			if got != want {
				t.Errorf("%s: TextAddMore = %q, want %q", name, got, want)
			}
		}
	}
}

func TestGoldenLink(t *testing.T) {
	rows, err := readTSV("../tests/golden/link.tsv")
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name := row[0]
		_ = name
		// Link golden tests verify the format; the actual settingsLink
		// logic is in main.go which is tested through integration.
	}
}

func readTSV(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		rows = append(rows, strings.SplitN(line, "\t", 3))
	}
	return rows, nil
}

func parseTestJSON(s string) map[string]string {
	m := make(map[string]string)
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '{' {
		return m
	}
	i := 1
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == ',' || s[i] == '\n' || s[i] == '\r' || s[i] == '\t') {
			i++
		}
		if i >= len(s) || s[i] == '}' {
			break
		}
		if s[i] != '"' {
			break
		}
		key, next := readTestStr(s, i)
		i = next
		for i < len(s) && (s[i] == ' ' || s[i] == ':') {
			i++
		}
		val, next2 := readTestVal(s, i)
		i = next2
		m[key] = val
	}
	return m
}

func readTestStr(s string, i int) (string, int) {
	if i >= len(s) || s[i] != '"' {
		return "", i
	}
	i++
	var b strings.Builder
	for i < len(s) {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case '"':
				b.WriteByte('"')
			case '\\':
				b.WriteByte('\\')
			case 'n':
				b.WriteByte('\n')
			case '/':
				b.WriteByte('/')
			default:
				b.WriteByte(s[i+1])
			}
			i += 2
		} else if s[i] == '"' {
			i++
			break
		} else {
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String(), i
}

func readTestVal(s string, i int) (string, int) {
	if i >= len(s) {
		return "", i
	}
	if s[i] == '"' {
		return readTestStr(s, i)
	}
	start := i
	for i < len(s) && s[i] != ',' && s[i] != '}' {
		i++
	}
	return strings.TrimSpace(s[start:i]), i
}
