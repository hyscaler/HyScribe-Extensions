// SPDX-License-Identifier: AGPL-3.0-or-later

package switcher

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The rows of tests/golden/oracle.jsonl, recorded from Taxonomy Switcher
// 1.1.1 by reference/golden.sh.
type goldenTerm struct {
	ID       uint64 `json:"id"`
	Slug     string `json:"slug"`
	Taxonomy string `json:"taxonomy"`
	Parent   uint64 `json:"parent"`
}

type goldenMenu struct {
	Post     uint64 `json:"post"`
	Type     string `json:"type"`
	Object   string `json:"object"`
	ObjectID string `json:"object_id"`
}

type goldenState struct {
	Terms []goldenTerm `json:"terms"`
	Menu  []goldenMenu `json:"menu"`
}

type golden struct {
	Kind    string            `json:"kind"`
	Case    string            `json:"case"`
	Terms   []goldenTerm      `json:"terms"`
	Menu    []goldenMenu      `json:"menu"`
	Args    map[string]string `json:"args"`
	Notices []string          `json:"notices"`
	After   goldenState       `json:"after"`
	In      string            `json:"in"`
	Out     []uint64          `json:"out"`
}

func goldens(t *testing.T) []golden {
	t.Helper()
	f, err := os.Open("../tests/golden/oracle.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []golden
	s := bufio.NewScanner(f)
	s.Buffer(make([]byte, 1<<20), 1<<20)
	for s.Scan() {
		var g golden
		if err := json.Unmarshal(s.Bytes(), &g); err != nil {
			t.Fatal(err)
		}
		rows = append(rows, g)
	}
	if len(rows) == 0 || rows[0].Kind != "fixture" {
		t.Fatal("no fixture")
	}
	return rows
}

// memSite is the fixture's tables in memory, answering the statements
// Switch runs as the database would.
type memSite struct {
	t     *testing.T
	terms []goldenTerm
	menu  []goldenMenu
}

func newMemSite(t *testing.T, fixture golden) *memSite {
	return &memSite{
		t:     t,
		terms: append([]goldenTerm{}, fixture.Terms...),
		menu:  append([]goldenMenu{}, fixture.Menu...),
	}
}

func (m *memSite) Table(name string) (string, error) { return "wp_" + name, nil }

func ids(args []any) map[string]bool {
	set := map[string]bool{}
	for _, a := range args {
		set[fmt.Sprint(a)] = true
	}
	return set
}

func (m *memSite) Query(sql string, args ...any) ([][]string, bool) {
	var out [][]string
	switch {
	case strings.HasPrefix(sql, "SELECT DISTINCT taxonomy FROM wp_term_taxonomy"):
		seen := map[string]bool{}
		for _, t := range m.terms {
			seen[t.Taxonomy] = true
		}
		var list []string
		for name := range seen {
			list = append(list, name)
		}
		sort.Strings(list)
		for _, name := range list {
			out = append(out, []string{name})
		}
	case strings.HasPrefix(sql, "SELECT term_id FROM wp_term_taxonomy WHERE taxonomy = %s AND term_id = %d"):
		for _, t := range m.terms {
			if t.Taxonomy == args[0] && int64(t.ID) == args[1] {
				out = append(out, []string{strconv.FormatUint(t.ID, 10)})
			}
		}
	case strings.HasPrefix(sql, "SELECT t.term_id FROM wp_terms t INNER JOIN wp_term_taxonomy tt"):
		for _, t := range m.terms {
			if t.Taxonomy == args[0] && t.Slug == args[1] {
				out = append(out, []string{strconv.FormatUint(t.ID, 10)})
			}
		}
	case strings.HasPrefix(sql, "SELECT term_id, parent FROM wp_term_taxonomy WHERE taxonomy = %s"):
		for _, t := range m.terms {
			if t.Taxonomy == args[0] {
				out = append(out, []string{strconv.FormatUint(t.ID, 10), strconv.FormatUint(t.Parent, 10)})
			}
		}
	case strings.HasPrefix(sql, "UPDATE wp_term_taxonomy SET taxonomy = %s WHERE taxonomy = %s AND term_id IN"):
		in := ids(args[2:])
		for i, t := range m.terms {
			if t.Taxonomy == args[1] && in[strconv.FormatUint(t.ID, 10)] {
				m.terms[i].Taxonomy = args[0].(string)
			}
		}
	case strings.HasPrefix(sql, "UPDATE wp_term_taxonomy SET parent = 0 WHERE parent = %d AND term_id IN"):
		in := ids(args[1:])
		for i, t := range m.terms {
			if int64(t.Parent) == args[0] && in[strconv.FormatUint(t.ID, 10)] {
				m.terms[i].Parent = 0
			}
		}
	case strings.HasPrefix(sql, "SELECT post_id FROM wp_postmeta WHERE meta_key = '_menu_item_object_id' AND meta_value IN"):
		in := ids(args)
		for _, p := range m.menu {
			if in[p.ObjectID] {
				out = append(out, []string{strconv.FormatUint(p.Post, 10)})
			}
		}
	default:
		m.t.Fatalf("statement the fixture does not answer: %s", sql)
	}
	return out, true
}

func (m *memSite) item(post uint64) *goldenMenu {
	for i := range m.menu {
		if m.menu[i].Post == post {
			return &m.menu[i]
		}
	}
	return nil
}

func (m *memSite) MetaText(post uint64, key string) (string, error) {
	p := m.item(post)
	switch {
	case p == nil:
		return "", nil
	case key == "_menu_item_type":
		return p.Type, nil
	case key == "_menu_item_object":
		return p.Object, nil
	}
	return "", nil
}

func (m *memSite) UpdateMeta(post uint64, key, value, previous string) error {
	if p := m.item(post); p != nil && key == "_menu_item_object" && p.Object == previous {
		p.Object = value
	}
	return nil
}

func (m *memSite) state() goldenState {
	var s goldenState
	for _, t := range m.terms {
		s.Terms = append(s.Terms, goldenTerm{ID: t.ID, Taxonomy: t.Taxonomy, Parent: t.Parent})
	}
	for _, p := range m.menu {
		s.Menu = append(s.Menu, goldenMenu{Post: p.Post, Object: p.Object})
	}
	return s
}

// moved is the fixture with the terms listed moved to taxonomy to, and the
// menu items listed naming it.
func moved(fixture golden, to string, terms []uint64, menu []uint64) goldenState {
	m := newMemSite(nil, fixture)
	for i, t := range m.terms {
		if contains(terms, t.ID) {
			m.terms[i].Taxonomy = to
		}
	}
	for i, p := range m.menu {
		if contains(menu, p.Post) {
			m.menu[i].Object = to
		}
	}
	return m.state()
}

func TestSwitchesMatchPHP(t *testing.T) {
	rows := goldens(t)
	fixture := rows[0]
	unchanged := newMemSite(t, fixture).state()
	n := 0
	for _, g := range rows[1:] {
		if g.Kind != "case" {
			continue
		}
		n++
		site := newMemSite(t, fixture)
		r := ReadRequest(Query(g.Args))
		o, err := Switch(site, r)
		if err != nil {
			t.Fatalf("%s: %v", g.Case, err)
		}
		got, lines := site.state(), NoticeLines(r, o)
		switch g.Case {
		case "parent-slug":
			// PHP reads the slug with absint(), as 0, and switches every
			// term; the port finds the term the slug names, as the form's
			// help asks, and switches its descendants.
			want := moved(fixture, "label", []uint64{102, 103}, []uint64{201})
			want.Terms[1].Parent = 0
			if !reflect.DeepEqual(got, want) || o.Parent != 101 {
				t.Errorf("%s: got %+v %+v", g.Case, got, o)
			}
		case "from-orphan":
			// PHP's get_terms() knows no taxonomy that no code registers;
			// the port reads the database, so it moves those terms too.
			if want := moved(fixture, "genre", []uint64{108, 109}, []uint64{205}); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: got %+v", g.Case, got)
			}
		case "to-unknown", "same":
			// PHP moves terms to any name, or onto their own taxonomy and
			// reports a switch; the port refuses both.
			if o.Result != "invalid" || !reflect.DeepEqual(got, unchanged) {
				t.Errorf("%s: got %+v %+v", g.Case, o, got)
			}
		default:
			if !reflect.DeepEqual(got, g.After) {
				t.Errorf("%s: rows\n got %+v\n PHP %+v", g.Case, got, g.After)
			}
			// A taxonomy the lists do not offer: PHP finds no terms, the
			// port says to choose from the lists. Neither changes a row.
			if o.Result == "invalid" && reflect.DeepEqual(g.After, unchanged) {
				continue
			}
			if !reflect.DeepEqual(lines, g.Notices) {
				t.Errorf("%s: notices\n got %q\n PHP %q", g.Case, lines, g.Notices)
			}
		}
	}
	t.Logf("%d cases", n)
}

func TestReadsTermIDsAsPHPDoes(t *testing.T) {
	for _, g := range goldens(t) {
		if g.Kind != "ids" {
			continue
		}
		if got := ParseIDList(g.In); !reflect.DeepEqual(got, g.Out) && (len(got) > 0 || len(g.Out) > 0) {
			t.Errorf("%q: got %v, PHP %v", g.In, got, g.Out)
		}
	}
}
