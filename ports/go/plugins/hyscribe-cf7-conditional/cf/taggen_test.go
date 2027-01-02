// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import "testing"

// row is a generator of the golden, [id, title, version], as strings.
func row(v Value) [3]string {
	var out [3]string
	for i := range out {
		_, field := v.A.At(i)
		out[i] = field.String()
	}
	return out
}

func TestTagGeneratorAsPHP(t *testing.T) {
	for _, c := range goldenOf(t, "editor", "taggen") {
		php := get(c, "generators").A.Values()
		if last := row(php[len(php)-1]); last[0] != GroupGenerator {
			t.Fatalf("PHP's last generator is %v", last)
		}
		// Contact Form 7's, as the Contact Forms port hands them on.
		given := NewArray()
		for _, g := range php[:len(php)-1] {
			r := row(g)
			entry := NewArray()
			entry.Set("title", Str(r[1]))
			entry.Set("version", Str(r[2]))
			entry.Set("callback", Str("wpcf7_tag_generator_"+r[0]))
			given.Set(r[0], ArrV(entry))
		}
		AddTagGenerator(given)
		if given.Len() != len(php) {
			t.Fatalf("%d generators, PHP has %d", given.Len(), len(php))
		}
		for i, g := range php {
			k, entry := given.At(i)
			title, _ := entry.A.Get("title")
			version, _ := entry.A.Get("version")
			if got, want := [3]string{k.S, title.S, version.S}, row(g); got != want {
				t.Errorf("generator %d: got %v, want %v", i, got, want)
			}
		}
		_, group := given.At(len(php) - 1)
		if content, _ := group.A.Get("content"); content.S != get(c, "dialog").S {
			t.Errorf("dialog:\n got %q\nwant %q", content.S, get(c, "dialog").S)
		}
	}
}

func TestTagGeneratorAddedAgainKeepsItsPlace(t *testing.T) {
	given := NewArray()
	given.Set(GroupGenerator, Str("held"))
	given.Set("text", Str("kept"))
	AddTagGenerator(given)
	if s, _ := EncodeJSON(ArrV(given)); s[:10] != `{"group":{` || given.Len() != 2 {
		t.Errorf("got %s", s)
	}
}
