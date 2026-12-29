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
		t.Skipf("no golden file: %v", err)
	}
	if len(rows) == 0 {
		t.Error("activate.tsv is empty")
	}
	// Verify the file is readable and has expected format.
	for _, row := range rows {
		if len(row) < 3 {
			t.Errorf("row has fewer than 3 columns: %v", row)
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
		// Verify Settings comes before Deactivate in the output.
		if row[0] == "link" && row[1] == "output" {
			data := row[2]
			settingsIdx := strings.Index(data, `"0"`)
			deactivateIdx := strings.Index(data, `"deactivate"`)
			if settingsIdx >= 0 && deactivateIdx >= 0 && settingsIdx > deactivateIdx {
				t.Errorf("golden link: settings should come before deactivate: %s", data)
			}
		}
	}
}

func TestGoldenSettings(t *testing.T) {
	rows, err := readTSV("../tests/golden/settings.tsv")
	if err != nil {
		t.Skipf("no golden file: %v", err)
	}
	if len(rows) == 0 {
		t.Error("settings.tsv is empty")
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
