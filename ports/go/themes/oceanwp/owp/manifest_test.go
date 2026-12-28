// SPDX-License-Identifier: AGPL-3.0-or-later

package owp

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// manifestList is the names of a list in the manifest's [hooks] table.
func manifestList(t *testing.T, text, key string) []string {
	m := regexp.MustCompile(`(?s)\n` + key + ` = \[(.*?)\]`).FindStringSubmatch(text)
	if m == nil {
		t.Fatalf("no %s in the manifest", key)
	}
	var names []string
	for _, n := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(m[1], -1) {
		names = append(names, n[1])
	}
	return names
}

// The manifest declares exactly the hooks the theme adds callbacks to.
func TestManifestListsEveryHook(t *testing.T) {
	b, err := os.ReadFile("../hyscribe.ext.toml")
	if err != nil {
		t.Fatal(err)
	}
	text := string(b)
	_, hooks, _ := strings.Cut(text, "\n[hooks]")
	var actions, filters []string
	for _, h := range Hooks {
		if h.Filter {
			filters = append(filters, h.Name)
		} else {
			actions = append(actions, h.Name)
		}
	}
	for _, c := range []struct {
		key  string
		want []string
	}{{"actions", actions}, {"filters", filters}} {
		slices.Sort(c.want)
		c.want = slices.Compact(c.want)
		got := manifestList(t, "\n"+hooks, c.key)
		sorted := slices.Clone(got)
		slices.Sort(sorted)
		unique := slices.Compact(sorted)
		if !slices.Equal(unique, c.want) || len(unique) != len(got) {
			t.Errorf("manifest %s %q, the theme adds %q", c.key, got, c.want)
		}
	}
}
