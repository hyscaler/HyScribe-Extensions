// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import "testing"

func TestOwnFilterEmpty(t *testing.T) {
	Bind(nilHost{})
	v := OwnFilter("nonexistent_hook", S("input"))
	if v.String() != "input" {
		t.Errorf("OwnFilter should return input for unknown hook, got %q", v.String())
	}
}

func TestOwnActionEmpty(t *testing.T) {
	Bind(nilHost{})
	out := OwnAction("nonexistent_hook")
	if out != "" {
		t.Errorf("OwnAction should return empty for unknown hook, got %q", out)
	}
}

func TestCall(t *testing.T) {
	Bind(nilHost{})
	if len(Hooks) == 0 {
		t.Skip("no hooks registered")
	}
	// Call the first hook (after_setup_theme at priority 2).
	v, err := Call(0, nil)
	_ = v
	_ = err
}

func TestCallOutOfRange(t *testing.T) {
	Bind(nilHost{})
	defer func() {
		if r := recover(); r == nil {
			t.Error("Call out of range should panic")
		}
	}()
	Call(99999, nil)
}

func TestOnce(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	calls := 0
	v1 := once("test-key", func() V {
		calls++
		return S("computed")
	})
	v2 := once("test-key", func() V {
		calls++
		return S("should not run")
	})
	if v1.String() != "computed" {
		t.Errorf("once first call: %q", v1.String())
	}
	if v2.String() != "computed" {
		t.Errorf("once second call: %q", v2.String())
	}
	if calls != 1 {
		t.Errorf("once should compute once, computed %d times", calls)
	}
}

func TestArg(t *testing.T) {
	args := []V{S("a"), S("b"), S("c")}
	if arg(args, 0).String() != "a" {
		t.Error("arg(0) failed")
	}
	if arg(args, 2).String() != "c" {
		t.Error("arg(2) failed")
	}
	if arg(args, 5).K != Null {
		t.Error("arg out of range should be null")
	}
}

func TestNFunction(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	s := n("one item", "many items", 1)
	if s != "one item" {
		t.Errorf("n(1) = %q", s)
	}
	s = n("one item", "many items", 5)
	if s != "many items" {
		t.Errorf("n(5) = %q", s)
	}
}

func TestEscHTML__(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	s := escHTML__("Test & <script>")
	if s != "Test &amp; &lt;script&gt;" {
		t.Errorf("escHTML__ = %q", s)
	}
}

func TestHomeURL(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	u := homeURL()
	if u != "http://example.com/" {
		t.Errorf("homeURL = %q", u)
	}
}

func TestTemplateURI(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	u := templateURI()
	if u != "http://example.com/wp-content/themes/astra" {
		t.Errorf("templateURI = %q", u)
	}
}

func TestAstraGetOptionMeta(t *testing.T) {
	h := newFakeHost()
	h.posts = []fakePost{{id: 42, title: "Test", typ: "post"}}
	h.meta["42:site-sidebar-layout"] = S("left-sidebar")
	Bind(h)
	// astraGetOptionMeta reads the current post's meta.
	v := astraGetOptionMeta("site-sidebar-layout")
	// With fakeHost, get_the_ID returns 42 since there's a post.
	if v.String() != "left-sidebar" {
		t.Errorf("astraGetOptionMeta = %q", v.String())
	}
}

func TestPostMeta(t *testing.T) {
	h := newFakeHost()
	h.meta["10:custom-key"] = S("custom-value")
	Bind(h)
	v := postMeta(10, "custom-key")
	if v.String() != "custom-value" {
		t.Errorf("postMeta = %q", v.String())
	}
	// Zero ID.
	v = postMeta(0, "any")
	if v.String() != "" {
		t.Error("postMeta(0) should return empty")
	}
}

func TestSettings(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("key1", "val1", "key2", 42)
	Bind(h)
	s := settings()
	if s.Get("key1").String() != "val1" {
		t.Error("settings key1 failed")
	}
	if s.Get("key2").Int() != 42 {
		t.Error("settings key2 failed")
	}
	// Second call returns cached.
	s2 := settings()
	if s2.Get("key1").String() != "val1" {
		t.Error("cached settings failed")
	}
}

func TestAstraGetOptionDefault(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	// Not in settings, should fall back to defaults map.
	v := astraGetOption("site-content-width")
	if v.Int() != 1200 {
		t.Errorf("default site-content-width = %d", v.Int())
	}
}

func TestAstraGetOptionStored(t *testing.T) {
	h := newFakeHost()
	h.options["astra-settings"] = Map("site-content-width", 960)
	Bind(h)
	v := astraGetOption("site-content-width")
	if v.Int() != 960 {
		t.Errorf("stored site-content-width = %d", v.Int())
	}
}

func TestFailUnserved(t *testing.T) {
	h := newFakeHost()
	Bind(h)
	s := &Site{h: h, values: map[string]V{}}
	site = s
	// Simulate unserved error.
	s.fail("test_fn", nil) // no error
	if len(s.Unserved) != 0 {
		t.Error("nil error should not add unserved")
	}
}
