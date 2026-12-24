// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import (
	"encoding/json"
	"strings"
	"testing"
)

// A block template renders the post, and its shortcode, before
// wp_enqueue_scripts: what the shortcode enqueues is queued as the
// handles are registered, and its inline styles are lost.
func TestShortcodeBeforeRegister(t *testing.T) {
	content := "[ez-toc]<h2>One</h2><p>a</p><h2>Two</h2><h3>Three</h3>"
	rec := &record{
		Posts:   []recPost{{ID: 5, Type: "post", Title: "T", Content: content, Permalink: "http://x/?p=5"}},
		URI:     "/?p=5",
		Options: map[string]json.RawMessage{},
		Conditionals: map[string]map[string]any{"head": {
			"is_feed": false, "is_front_page": false, "is_home": false, "is_singular": true, "is_archive": false, "is_category": false,
			"is_tag": false, "is_tax": false, "is_search": false, "in_the_loop": true, "is_admin": false, "is_main_query": true,
			"is_404": false, "the_id": float64(5), "queried_id": float64(5),
		}},
	}
	for _, name := range []string{"widget_block", "widget_text", "widget_custom_html", "sidebars_widgets"} {
		rec.Options[name] = []byte("null")
	}
	f := newFake(rec)
	pl := New(f, OptionsFrom(Defaults()))
	if pl.Shortcode(Atts{}, "") == "" {
		t.Fatal("no table of contents")
	}
	if len(f.assets.Scripts.Queue)+len(f.assets.Styles.Queue) != 0 {
		t.Fatalf("enqueued before registering: %v %v", f.assets.Scripts.Queue, f.assets.Styles.Queue)
	}
	pl.Enqueue()
	if got := strings.Join(f.assets.Scripts.Queue, ","); !strings.HasPrefix(got, "eztoc-js,eztoc-scroll-scriptjs") {
		t.Errorf("scripts queued %s", got)
	}
	if got := strings.Join(f.assets.Styles.Queue, ","); got != "eztoc" {
		t.Errorf("styles queued %s", got)
	}
}
