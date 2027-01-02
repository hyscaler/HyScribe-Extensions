// SPDX-License-Identifier: AGPL-3.0-or-later

package gb

import (
	"regexp"
	"strings"
	"testing"
)

type settingsHost struct {
	Host
	options  map[string]V
	filtered map[string]V
	get      V
}

func (h settingsHost) GetParam(name string) V { return h.get.Get(name) }

func (h settingsHost) Apply(hook string, value V, _ ...V) V {
	if v, ok := h.filtered[hook]; ok {
		return v
	}
	return value
}

func (h settingsHost) Call(_ string, args ...V) V {
	if v, ok := h.options[args[0].String()]; ok {
		return v
	}
	return B(false)
}

func stored(t *testing.T, s string) V {
	t.Helper()
	if s == "" {
		return V{}
	}
	return decode(t, s)
}

var (
	inputTag = regexp.MustCompile(`<input ([^>]*)/>`)
	attr     = regexp.MustCompile(`([a-z-]+)="([^"]*)"`)
)

// submitted is what a browser posts of the screen's generateblocks fields:
// none of a disabled one or an unchecked box, the last of each name.
func submitted(page string) V {
	out := NewArray()
	for _, tag := range inputTag.FindAllStringSubmatch(page, -1) {
		a := map[string]string{}
		for _, m := range attr.FindAllStringSubmatch(tag[1], -1) {
			a[m[1]] = m[2]
		}
		name, ok := strings.CutPrefix(a["name"], "generateblocks[")
		if !ok || a["disabled"] != "" || a["type"] == "checkbox" && a["checked"] == "" {
			continue
		}
		out.Set(strings.TrimSuffix(name, "]"), S(a["value"]))
	}
	return out
}

func screen(t *testing.T, host settingsHost, option V) string {
	t.Helper()
	return NewEnv(option, false, host).SettingsPage("http://x.test/hs-admin/options", "<hidden>")
}

// The route's saves of the golden, what the screen shows of each result, and
// that saving the screen as it is changes nothing it shows.
func TestSettingsGolden(t *testing.T) {
	saves := 0
	for _, row := range golden(t, "settings.tsv.gz") {
		kind, name, before, input, status, after, shown := row[0], row[1], row[2], row[3], row[4], row[5], row[6]
		if kind == "editor" {
			// The host refuses the screen and options.php; the route keeps
			// the option.
			if status != "403" || after != before {
				t.Errorf("an editor: %s %s", status, after)
			}
			continue
		}
		saves++
		if status != "200" {
			t.Errorf("%s: status %s", name, status)
		}
		got := SanitizeSettings(decode(t, input), stored(t, before))
		want := stored(t, after)
		if want.K == Null {
			want = NewArray()
		}
		if EncodeJSON(got) != EncodeJSON(want) {
			t.Errorf("%s: stored %s, PHP %s", name, EncodeJSON(got), EncodeJSON(want))
		}

		defaults := decode(t, shown)
		sent := submitted(screen(t, settingsHost{}, stored(t, after)))
		if value := sent.Get("container_width").String(); value != defaults.Get("container_width").String() {
			t.Errorf("%s: the width field shows %q, PHP %q", name, value, defaults.Get("container_width").String())
		}
		for _, key := range []string{"sync_responsive_previews", "disable_google_fonts"} {
			if value := sent.Get(key).String(); (value == "1") != Truthy(defaults.Get(key)) {
				t.Errorf("%s: %s shows %q, PHP %s", name, key, value, EncodeJSON(defaults.Get(key)))
			}
		}
	}
	if saves < 30 {
		t.Fatalf("%d saves", saves)
	}
}

func TestSettingsScreen(t *testing.T) {
	page := screen(t, settingsHost{}, V{})
	for _, want := range []string{
		`action="http://x.test/hs-admin/options"`, "<hidden>", ">Global max-width</label>", `value="1100"`,
		"The global max-width value you can use in your blocks.", "Version 1 blocks", "Sync responsive previews",
		"Disable Google Fonts", "hyscaler/HyScribe#71", `value="Save Changes"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %q", want)
		}
	}
	if strings.Contains(page, "Settings saved.") {
		t.Error("a notice before a save")
	}
	if !strings.Contains(screen(t, settingsHost{get: Map("settings-updated", "true")}, V{}), "Settings saved.") {
		t.Error("no notice after a save")
	}
	if got := EncodeJSON(SanitizeSettings(V{}, Map("a", 1))); got != `{"a":1}` {
		t.Errorf("no input: %s", got)
	}
	escaped := screen(t, settingsHost{}, Map("container_width", `"><b>`))
	if strings.Contains(escaped, "<b>") {
		t.Error("the width is not escaped")
	}
}

// With GeneratePress its width is shown, disabled, so a save keeps the
// stored one; the plugin's filters give the field back or take it away.
func TestSettingsScreenContainerWidth(t *testing.T) {
	gp := settingsHost{options: map[string]V{"template": S("generatepress"),
		"generate_settings": Map("container_width", "1340")}}
	page := screen(t, gp, Map("container_width", 900))
	if !strings.Contains(page, `disabled="disabled" value="1340"`) || !strings.Contains(page, "set by GeneratePress") {
		t.Error("GeneratePress's width is not shown")
	}
	if submitted(page).Isset("container_width") {
		t.Error("GeneratePress's width is sent")
	}
	gp.filtered = map[string]V{"generateblocks_use_customizer_container_width": B(false)}
	if got := submitted(screen(t, gp, Map("container_width", 900))).Get("container_width").String(); got != "900" {
		t.Errorf("the filtered width is %q", got)
	}
	off := settingsHost{filtered: map[string]V{"generateblocks_should_set_container_width": B(false)}}
	if page := screen(t, off, V{}); strings.Contains(page, "Global max-width") {
		t.Error("the Layout section is shown")
	}
}
