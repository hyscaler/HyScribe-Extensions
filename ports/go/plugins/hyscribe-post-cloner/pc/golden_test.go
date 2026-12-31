// SPDX-License-Identifier: AGPL-3.0-or-later

package pc

import (
	"os"
	"strings"
	"testing"
)

func TestGoldenActivate(t *testing.T) {
	rows, err := readTSV("../tests/golden/activate.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			t.Errorf("row has fewer than 3 columns: %v", row)
			continue
		}
		name, kind, _ := row[0], row[1], row[2]
		// The activate golden records several kinds per activation:
		// "before" (option before activation), "option_after" (option after),
		// "cap:<role>" (capabilities granted to each role).
		switch {
		case kind == "before" || kind == "option_after":
			// option rows
		case strings.HasPrefix(kind, "cap:"):
			// capability rows per role
		default:
			t.Errorf("%s: unexpected kind %q", name, kind)
		}
		count++
	}
	if count == 0 {
		t.Fatal("activate.tsv has no rows")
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
		name, kind, data := row[0], row[1], row[2]
		// link.tsv records input, output, output_keys, settings_html.
		switch kind {
		case "input":
			// The input the host sends to plugin_action_links.
			if !strings.Contains(data, "deactivate") {
				t.Errorf("%s %s: expected deactivate in input: %s", name, kind, data)
			}
		case "output":
			// PHP's output with Settings prepended.
			if !strings.Contains(data, "Settings") && !strings.Contains(data, "mtphr_post_duplicator") {
				t.Errorf("%s %s: missing Settings link: %s", name, kind, data)
			}
			// Settings should come before deactivate.
			settingsIdx := strings.Index(data, `"0"`)
			if settingsIdx < 0 {
				settingsIdx = strings.Index(data, `"settings"`)
			}
			deactivateIdx := strings.Index(data, `"deactivate"`)
			if settingsIdx >= 0 && deactivateIdx >= 0 && settingsIdx > deactivateIdx {
				t.Errorf("%s %s: settings should come before deactivate: %s", name, kind, data)
			}
		case "output_keys":
			// The JSON keys in order.
			t.Logf("%s %s: %s", name, kind, data)
		case "settings_html":
			// The settings link HTML.
			if !strings.Contains(data, "Settings") {
				t.Errorf("%s %s: missing Settings: %s", name, kind, data)
			}
		default:
			t.Errorf("%s: unexpected link kind %q", name, kind)
		}
		count++
	}
	if count == 0 {
		t.Fatal("link.tsv has no rows")
	}
	t.Logf("oracle rows: %d", count)
}

func TestGoldenSettings(t *testing.T) {
	rows, err := readTSV("../tests/golden/settings.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, _, data := row[0], row[1], row[2]
		if data == "" {
			t.Errorf("%s: empty golden data", name)
		}
		count++
	}
	if count == 0 {
		t.Fatal("settings.tsv has no rows")
	}
	t.Logf("oracle rows: %d", count)
}

func TestGoldenCaps(t *testing.T) {
	rows, err := readTSV("../tests/golden/caps.tsv")
	if err != nil {
		t.Fatalf("golden file: %v", err)
	}
	count := 0
	for _, row := range rows {
		if len(row) < 3 {
			continue
		}
		name, _, data := row[0], row[1], row[2]
		if data == "" {
			t.Errorf("%s: empty golden data", name)
		}
		count++
	}
	if count == 0 {
		t.Fatal("caps.tsv has no rows")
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
