// SPDX-License-Identifier: AGPL-3.0-or-later

package toc

import "testing"

func seeds(f *testing.F, more ...string) {
	for _, s := range append(more, "", "<h2>a</h2>", "<h1 <h2>x</h2 </h1>", `[toc label="x"]`, `"q" -- '90s 1x2`, "<!-- <p> -->", "&#x41;&bogus;", "\xff<") {
		f.Add(s)
	}
}

func fuzz(f *testing.F, run func(string)) {
	seeds(f)
	f.Fuzz(func(_ *testing.T, s string) { run(s) })
}

func FuzzTexturize(f *testing.F)         { fuzz(f, func(s string) { TheTitle(s) }) }
func FuzzStripTags(f *testing.F)         { fuzz(f, func(s string) { StripAllTags(s) }) }
func FuzzSanitizeTextField(f *testing.F) { fuzz(f, func(s string) { SanitizeTextField(s) }) }
func FuzzDecode(f *testing.F)            { fuzz(f, func(s string) { Decode(s); SpecialcharsDecode(s); EscJS(s) }) }
func FuzzHasShortcode(f *testing.F)      { fuzz(f, func(s string) { HasShortcode(s, "toc") }) }
func FuzzJSON(f *testing.F)              { fuzz(f, func(s string) { EncodeJSON(DecodeJSON(s)); NewOptions(s) }) }

func FuzzTheContent(f *testing.F) {
	fuzz(f, func(s string) {
		host := &site{id: 1, posts: map[int64]Post{1: {ID: 1, Type: "post"}}}
		p := New(host, NewOptions(`{"start":1,"exclude":"a*|b"}`))
		p.TheContent(s)
		p.Opts.Set("exclude", s)
		p.TheContent("<h2>a</h2>")
	})
}
