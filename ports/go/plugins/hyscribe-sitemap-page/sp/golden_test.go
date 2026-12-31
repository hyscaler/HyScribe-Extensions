// SPDX-License-Identifier: AGPL-3.0-or-later

package sp

import (
	"os"
	"strings"
	"testing"
)

func TestGoldenActivate(t *testing.T) {
	rows, err := readTSV("../tests/golden/activate.tsv")
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	if len(rows) == 0 {
		t.Error("activate.tsv is empty")
	}
}

func TestGoldenDefaults(t *testing.T) {
	rows, err := readTSV("../tests/golden/defaults.tsv")
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	if len(rows) == 0 {
		t.Error("defaults.tsv is empty")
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
		if row[1] == "output" {
			data := row[2]
			settingsIdx := strings.Index(data, `"settings"`)
			if settingsIdx < 0 {
				settingsIdx = strings.Index(data, `"0"`)
			}
			deactivateIdx := strings.Index(data, `"deactivate"`)
			if settingsIdx >= 0 && deactivateIdx >= 0 && settingsIdx > deactivateIdx {
				t.Errorf("golden link: settings should come before deactivate: %s", data)
			}
		}
	}
}

func TestGoldenShortcode(t *testing.T) {
	rows, err := readTSV("../tests/golden/shortcode.tsv")
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	if len(rows) == 0 {
		t.Error("shortcode.tsv is empty")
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
