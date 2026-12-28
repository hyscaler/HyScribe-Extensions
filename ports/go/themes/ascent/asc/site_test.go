// SPDX-License-Identifier: AGPL-3.0-or-later

package asc

import (
	"errors"
	"slices"
	"testing"
)

// failing is a host whose template tags and text helpers all fail with err.
type failing struct {
	*fake
	err error
}

func (f failing) Get(string, ...V) (V, error)     { return S("x"), f.err }
func (f failing) Context(string, ...V) (V, error) { return S("x"), f.err }
func (f failing) Is(string, ...V) (bool, error)   { return true, f.err }

func TestHostFailures(t *testing.T) {
	g := &golden{list: "site", fixture: "unit", facts: facts{Page: rawMap{}}}
	Bind(failing{newFake(t, g), errors.New("template: " + unserved)})
	if v := get("get_header_image"); !Same(v, none) || !slices.Equal(site.Unserved, []string{"get_header_image"}) {
		t.Errorf("an unserved tag answers %s and is listed in %q", EncodeJSON(v), site.Unserved)
	}
	Bind(failing{newFake(t, g), errors.New("bad")})
	if v := ctx("wp_kses_post", S("a")); !Same(v, none) || site.err == nil || site.err.Error() != "wp_kses_post: bad" {
		t.Errorf("a failing helper answers %s, error %v", EncodeJSON(v), site.err)
	}
	get("home_url")
	if site.err.Error() != "wp_kses_post: bad" {
		t.Errorf("the first error is kept, not %v", site.err)
	}
	at := slices.IndexFunc(Hooks, func(h Hook) bool { return h.Name == "body_class" })
	if _, err := Call(at, []V{NewArray()}); err == nil || err.Error() != "is_multi_author: bad" {
		t.Errorf("a callback's error: %v", err)
	}
	if _, err := Render("missing.php"); err == nil {
		t.Error("a file the theme lacks renders")
	}
}
