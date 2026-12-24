// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import (
	"os"
	"strings"
	"testing"
)

// TestManifestHooks checks that every hook registered in Hooks appears in
// the manifest's actions or filters list.
func TestManifestHooks(t *testing.T) {
	data, err := os.ReadFile("../hyscribe.ext.toml")
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(data)
	for _, h := range Hooks {
		name := h.Name
		// The hook name must appear in the manifest (quoted in the TOML).
		quoted := `"` + name + `"`
		if !strings.Contains(manifest, quoted) {
			t.Errorf("hook %q (filter=%v, priority=%d) not in manifest", name, h.Filter, h.Priority)
		}
	}
}

// TestManifestOptions checks that the astra-settings option is declared.
func TestManifestOptions(t *testing.T) {
	data, err := os.ReadFile("../hyscribe.ext.toml")
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(data)
	if !strings.Contains(manifest, `"astra-settings"`) {
		t.Error("manifest missing astra-settings option")
	}
	if !strings.Contains(manifest, `kind = "theme"`) {
		t.Error("manifest missing kind = theme")
	}
	if !strings.Contains(manifest, `id = "astra"`) {
		t.Error("manifest missing id = astra")
	}
}

// TestVersion checks the version constant matches the manifest.
func TestVersion(t *testing.T) {
	data, err := os.ReadFile("../hyscribe.ext.toml")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `version = "`+Version+`"`) {
		t.Errorf("manifest version does not match Version constant %q", Version)
	}
}
