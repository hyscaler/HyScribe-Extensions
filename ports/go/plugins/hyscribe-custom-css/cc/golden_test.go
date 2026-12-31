// SPDX-License-Identifier: AGPL-3.0-or-later

package cc

import (
	"os"
	"strings"
	"testing"
)

func TestGoldenClean(t *testing.T) {
	rows, err := readTSV("../tests/golden/clean.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for i := 0; i+1 < len(rows); i += 2 {
		if len(rows[i]) < 3 || len(rows[i+1]) < 3 {
			continue
		}
		name := rows[i][0]
		if rows[i][1] != "input" || rows[i+1][1] != "output" {
			continue
		}
		input := unquote(rows[i][2])
		want := unquote(rows[i+1][2])
		got := CleanCSS(input)
		if got != want {
			t.Errorf("%s: CleanCSS(%q) = %q, want %q", name, input, got, want)
		}
		count++
	}
	if count == 0 {
		t.Fatal("clean.tsv has no input/output pairs")
	}
	t.Logf("oracle rows: %d", count)
}

func TestGoldenLink(t *testing.T) {
	rows, err := readTSV("../tests/golden/link.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, _, data := row[0], row[1], row[2]
		// Verify golden data contains the settings link.
		if !strings.Contains(data, "simple-custom-css") && !strings.Contains(data, "Add CSS") {
			t.Errorf("%s: golden link missing expected content: %s", name, data)
		}
		// Verify ordering: settings should come before deactivate.
		if name == "object" {
			settingsIdx := strings.Index(data, `"settings"`)
			if settingsIdx < 0 {
				settingsIdx = strings.Index(data, `"0"`)
			}
			deactivateIdx := strings.Index(data, `"deactivate"`)
			if settingsIdx >= 0 && deactivateIdx >= 0 && settingsIdx > deactivateIdx {
				t.Errorf("%s: settings should come before deactivate: %s", name, data)
			}
		}
		count++
	}
	if count == 0 {
		t.Fatal("link.tsv has no rows")
	}
	t.Logf("oracle rows: %d", count)
}

func TestGoldenActivate(t *testing.T) {
	rows, err := readTSV("../tests/golden/activate.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, kind, data := row[0], row[1], row[2]
		if kind != "option" {
			t.Errorf("%s: unexpected kind %q", name, kind)
		}
		if data == "" {
			t.Errorf("%s: empty golden data", name)
		}
		count++
	}
	if count == 0 {
		t.Fatal("activate.tsv has no rows")
	}
	t.Logf("oracle rows: %d", count)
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

func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
		s = strings.ReplaceAll(s, `\"`, `"`)
		s = strings.ReplaceAll(s, `\\`, `\`)
	}
	return s
}
