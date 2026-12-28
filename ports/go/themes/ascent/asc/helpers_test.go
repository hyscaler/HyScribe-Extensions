// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import (
	"encoding/json"
	"os"
	"testing"
)

// helpers are PHP's answers of reference/helpers-golden.php, row by row.
func helpers(t *testing.T) map[string]json.RawMessage {
	b, err := os.ReadFile("../tests/golden/helpers.json")
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func rows(t *testing.T, r json.RawMessage) []V {
	return raw(r).Values()
}

// onFake binds a fake host answering the page calls given, as key() names them.
func onFake(t *testing.T, page map[string]any) {
	g := &golden{list: "helpers", fixture: "unit", facts: facts{Page: rawMap{}}}
	for k, v := range page {
		b, _ := json.Marshal(v)
		g.facts.Page[k] = b
	}
	Bind(newFake(t, g))
}

func TestHelpersMatchPHP(t *testing.T) {
	h := helpers(t)
	for _, c := range rows(t, h["brightness"]) {
		if got := adjustBrightness(c.Get("0").String(), c.Get("1").Int()); got != c.Get("2").String() {
			t.Errorf("adjust %s %d: %q, PHP's %q", c.Get("0"), c.Get("1").Int(), got, c.Get("2"))
		}
	}
	for _, c := range rows(t, h["video"]) {
		u := c.Get("0").String()
		if got := youtubeEmbed(u); got != c.Get("1").String() {
			t.Errorf("youtube %q: %q, PHP's %q", u, got, c.Get("1"))
		}
		if got := vimeoEmbed(u); got != c.Get("2").String() {
			t.Errorf("vimeo %q: %q, PHP's %q", u, got, c.Get("2"))
		}
		if got := videoType(u); got != c.Get("3").String() {
			t.Errorf("type %q: %q, PHP's %q", u, got, c.Get("3"))
		}
	}
	for _, c := range rows(t, h["file_name"]) {
		if got := sanitizeFileName(c.Get("0").String()); got != c.Get("1").String() {
			t.Errorf("sanitize_file_name %q: %q, PHP's %q", c.Get("0"), got, c.Get("1"))
		}
	}
	for _, c := range rows(t, h["scheme"]) {
		if got := setURLScheme(c.Get("0").String(), "https"); got != c.Get("1").String() {
			t.Errorf("set_url_scheme %q: %q, PHP's %q", c.Get("0"), got, c.Get("1"))
		}
	}
	for _, c := range rows(t, h["strip_tags"]) {
		if got := stripTags(c.Get("0").String()); got != c.Get("1").String() {
			t.Errorf("strip_tags %q: %q, PHP's %q", c.Get("0"), got, c.Get("1"))
		}
	}
	for _, c := range rows(t, h["json"]) {
		if got := wpJSON(c.Get("0")); got != c.Get("1").String() {
			t.Errorf("wp_json_encode %s: %s, PHP's %s", EncodeJSON(c.Get("0")), got, c.Get("1"))
		}
	}
}

// TestCallbacksMatchPHP runs the callbacks only the host calls, through
// their hooks, with WordPress's answers PHP had.
func TestCallbacksMatchPHP(t *testing.T) {
	h := helpers(t)
	onFake(t, nil)
	for _, c := range rows(t, h["supports"]) {
		args := NewArray()
		args.Push(c.Get("0"))
		got := OwnFilter("current_theme_supports-ascent_hooks", B(true), args, c.Get("1"))
		if Truthy(got) != Truthy(c.Get("2")) {
			t.Errorf("ascent_hooks %s over %s: %v, PHP's %v", EncodeJSON(c.Get("0")), EncodeJSON(c.Get("1")), Truthy(got), Truthy(c.Get("2")))
		}
	}
	for _, c := range rows(t, h["legacy"]) {
		if got := OwnFilter("wp_get_attachment_metadata", c.Get("0")); !Same(got, c.Get("1")) {
			t.Errorf("legacy sizes %s: %s, PHP's %s", EncodeJSON(c.Get("0")), EncodeJSON(got), EncodeJSON(c.Get("1")))
		}
	}
	for _, c := range rows(t, h["navigation"]) {
		id := c.Get("1")
		onFake(t, map[string]any{
			key("is", "is_attachment", nil):              Truthy(c.Get("2")),
			key("is", "wp_attachment_is_image", []V{id}): Truthy(c.Get("3")),
			key("get", "wp_get_post_parent_id", []V{id}): json.RawMessage(EncodeJSON(c.Get("4"))),
		})
		if got := OwnFilter("attachment_link", c.Get("0"), id).String(); got != c.Get("5").String() {
			t.Errorf("attachment_link %s: %q, PHP's %q", EncodeJSON(id), got, c.Get("5"))
		}
	}
	// On an attachment page every link is checked for its parent.
	onFake(t, map[string]any{key("is", "is_attachment", nil): true, key("get", "wp_get_post_parent_id", []V{I(7)}): 7})
	if got := OwnFilter("attachment_link", S("u"), I(7)).String(); got != "u" {
		t.Errorf("attachment_link of an image its own parent: %q", got)
	}
	menu := raw(h["page_menu_args"])
	if got := OwnFilter("wp_page_menu_args", menu.Get("0")); !Same(got, menu.Get("1")) {
		t.Errorf("wp_page_menu_args: %s, PHP's %s", EncodeJSON(got), EncodeJSON(menu.Get("1")))
	}
	body := raw(h["body_class"])
	for _, multi := range []bool{Truthy(body.Get("1")), !Truthy(body.Get("1"))} {
		onFake(t, map[string]any{key("is", "is_multi_author", nil): multi})
		got := OwnFilter("body_class", body.Get("0"))
		want := body.Get("2")
		if multi != Truthy(body.Get("1")) {
			want = body.Get("0").Copy()
			if multi {
				want.Push(S("group-blog"))
			}
		}
		if !Same(got, want) {
			t.Errorf("body_class, multi author %v: %s, PHP's %s", multi, EncodeJSON(got), EncodeJSON(want))
		}
	}
}
