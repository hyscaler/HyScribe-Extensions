// SPDX-License-Identifier: AGPL-3.0-or-later

// Package switcher is HyScribe Taxonomy Switcher's logic: reading the form,
// choosing the terms, the statements that move them and the page's markup.
// What it reads and writes goes through Site, which the plugin answers from
// the host and the tests from a fake, so `go test` runs it natively.
package switcher

import (
	"math"
	"strconv"
	"strings"
)

// PageSlug is the page's slug, as in PHP.
const PageSlug = "taxonomy-switcher"

// Namespace and Route are the REST route the page's form is sent to: the
// host serves an extension's admin page only when asked with `page` alone,
// so the form cannot come back to the page with its fields as PHP's does.
const (
	Namespace = "taxonomy-switcher/v1"
	Route     = "/switch"
)

// corePublic are the taxonomies WordPress registers as public, offered even
// with no terms.
var corePublic = []string{"category", "post_tag", "post_format"}

// internal are the taxonomies WordPress registers as not public: never
// offered.
var internal = []string{
	"nav_menu",
	"link_category",
	"wp_theme",
	"wp_template_part_area",
	"wp_pattern_category",
}

// Request is what the form asks for.
type Request struct {
	From string
	To   string
	// Parent is a term ID or a slug in the "from" taxonomy; empty for none.
	Parent string
	Terms  []uint64
}

// ReadRequest reads the form's fields, as the REST request's params.
func ReadRequest(q Query) Request {
	return Request{
		From:   SanitizeTaxonomy(q["from_tax"]),
		To:     SanitizeTaxonomy(q["to_tax"]),
		Parent: strings.TrimSpace(q["parent"]),
		Terms:  ParseIDList(q["terms"]),
	}
}

// SanitizeTaxonomy keeps the characters a taxonomy name can have: letters,
// digits, `_` and `-`, at most 32. Case is kept, as PHP keeps it, so
// "Category" names no taxonomy.
func SanitizeTaxonomy(raw string) string {
	var b strings.Builder
	n := 0
	for _, c := range strings.TrimSpace(raw) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' {
			if n == 32 {
				break
			}
			b.WriteRune(c)
			n++
		}
	}
	return b.String()
}

// parseID is a decimal ID: an optional `+`, then digits only.
func parseID(s string) (uint64, bool) {
	n, err := strconv.ParseUint(strings.TrimPrefix(s, "+"), 10, 64)
	return n, err == nil
}

// ParseIDList is `wp_parse_id_list()`: the parts between runs of commas and
// ASCII white space, each through `absint()`, each once. A part that is no
// number is 0, which matches no term, so "abc" switches nothing.
func ParseIDList(raw string) []uint64 {
	seen := map[uint64]bool{}
	ids := []uint64{}
	parts := strings.FieldsFunc(raw, func(c rune) bool { return strings.ContainsRune(", \t\n\r\v\f", c) })
	for _, part := range parts {
		if id := absint(part); !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return ids
}

// absint is WordPress's `absint()`: PHP's `(int)` of s, made positive.
func absint(s string) uint64 {
	n := phpInt(s)
	if n < 0 {
		return uint64(-(n + 1)) + 1
	}
	return uint64(n)
}

// phpInt is PHP 8's `(int)` of a string: leading white space, then the
// longest number at the start (a sign, digits, a fraction and an exponent),
// truncated toward zero; 0 when there is none.
func phpInt(s string) int64 {
	i := 0
	for i < len(s) && strings.IndexByte(" \t\n\r\v\f", s[i]) >= 0 {
		i++
	}
	start := i
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	whole := i > digits
	float := false
	if i < len(s) && s[i] == '.' {
		j := i + 1
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j > i+1 || whole {
			i, float = j, true
		}
	}
	if i == digits || (!whole && !float) {
		return 0
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		j := i + 1
		if j < len(s) && (s[j] == '+' || s[j] == '-') {
			j++
		}
		k := j
		for k < len(s) && s[k] >= '0' && s[k] <= '9' {
			k++
		}
		if k > j {
			i, float = k, true
		}
	}
	if !float {
		n, err := strconv.ParseInt(s[start:i], 10, 64)
		if err != nil {
			if s[start] == '-' {
				return math.MinInt64
			}
			return math.MaxInt64
		}
		return n
	}
	f, _ := strconv.ParseFloat(s[start:i], 64)
	if math.IsNaN(f) || math.IsInf(f, 0) || f >= 9.2e18 || f <= -9.2e18 {
		return 0
	}
	return int64(f)
}

// numeric is whether s starts as a number does, after white space and a
// sign: PHP reads such a parent with absint(), anything else is a slug.
func numeric(s string) bool {
	s = strings.TrimLeft(s, " \t\n\r\v\f")
	s = strings.TrimLeft(s, "+-")
	return s != "" && (s[0] >= '0' && s[0] <= '9' || s[0] == '.' && len(s) > 1 && s[1] >= '0' && s[1] <= '9')
}

// Term is a term of the "from" taxonomy and its parent.
type Term struct{ ID, Parent uint64 }

// SelectTerms are the terms to move, as `get_terms()` chooses them: every
// term of the taxonomy, kept to only when given, and to the descendants of
// parent when it is not zero. As in PHP, a listed term counts as a
// descendant only through terms that are listed too.
func SelectTerms(all []Term, only []uint64, parent uint64) []uint64 {
	if len(only) > 0 {
		var listed []Term
		for _, t := range all {
			if contains(only, t.ID) {
				listed = append(listed, t)
			}
		}
		all = listed
	}
	var below map[uint64]bool
	if parent > 0 {
		below = map[uint64]bool{}
		frontier := []uint64{parent}
		for len(frontier) > 0 {
			at := frontier[len(frontier)-1]
			frontier = frontier[:len(frontier)-1]
			for _, t := range all {
				if t.Parent == at && !below[t.ID] {
					below[t.ID] = true
					frontier = append(frontier, t.ID)
				}
			}
		}
	}
	var chosen []uint64
	for _, t := range all {
		if below != nil && !below[t.ID] {
			continue
		}
		if len(only) > 0 && !contains(only, t.ID) {
			continue
		}
		chosen = append(chosen, t.ID)
	}
	return chosen
}

func contains[T comparable](list []T, v T) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// Site is what a switch reads and writes. Query runs one statement,
// `$wpdb->prepare()`'s text and values (each a string or an int64), and
// answers its rows, each value its text ("" for NULL); ok is false when it
// failed.
type Site interface {
	Table(name string) (string, error)
	Query(sql string, args ...any) (rows [][]string, ok bool)
	MetaText(post uint64, key string) (string, error)
	UpdateMeta(post uint64, key, value, previous string) error
}

func field(row []string, i int) uint64 {
	if i >= len(row) {
		return 0
	}
	n, _ := parseID(strings.TrimSpace(row[i]))
	return n
}

// Taxonomies are the ones offered: WordPress's public ones and every other
// one holding terms, but WordPress's internal ones.
func Taxonomies(site Site) ([]string, error) {
	tt, err := site.Table("term_taxonomy")
	if err != nil {
		return nil, err
	}
	rows, _ := site.Query("SELECT DISTINCT taxonomy FROM " + tt + " ORDER BY taxonomy")
	list := append([]string{}, corePublic...)
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		if name := row[0]; !contains(internal, name) && !contains(list, name) {
			list = append(list, name)
		}
	}
	return list, nil
}

// resolveParent is the parent term the form names, in taxonomy: zero for
// none, found false when it names a term not there. A number is read with
// absint(), as in PHP, and 0 is none; anything else is a slug, which PHP
// would read as 0 and so switch every term.
func resolveParent(site Site, taxonomy, parent string) (id uint64, found bool, err error) {
	if parent == "" || numeric(parent) && absint(parent) == 0 {
		return 0, true, nil
	}
	tt, err := site.Table("term_taxonomy")
	if err != nil {
		return 0, false, err
	}
	var rows [][]string
	if numeric(parent) {
		rows, _ = site.Query("SELECT term_id FROM "+tt+" WHERE taxonomy = %s AND term_id = %d",
			taxonomy, int64(absint(parent)))
	} else {
		terms, err := site.Table("terms")
		if err != nil {
			return 0, false, err
		}
		rows, _ = site.Query("SELECT t.term_id FROM "+terms+" t INNER JOIN "+tt+
			" tt ON tt.term_id = t.term_id WHERE tt.taxonomy = %s AND t.slug = %s", taxonomy, parent)
	}
	if len(rows) > 0 {
		id = field(rows[0], 0)
	}
	return id, id > 0, nil
}

// Outcome is what a switch did, for the notices.
type Outcome struct {
	// Result is switched, none, invalid or failed.
	Result string
	Count  int
	// Parent is the parent term the switch was limited to, or zero.
	Parent  uint64
	Message string
}

func invalid(message string) Outcome { return Outcome{Result: "invalid", Message: message} }

// marks are `%d, %d, ...` and the IDs as values, for an `IN ( ... )` list.
func marks(ids []uint64, mark string) (string, []any) {
	list := make([]string, len(ids))
	values := make([]any, len(ids))
	for i, id := range ids {
		list[i] = mark
		if mark == "%s" {
			values[i] = strconv.FormatUint(id, 10)
		} else {
			values[i] = int64(id)
		}
	}
	return strings.Join(list, ", "), values
}

// Switch moves the chosen terms, their direct children's parent cleared
// when limited by a parent, and the menu items linking to them.
func Switch(site Site, r Request) (Outcome, error) {
	offered, err := Taxonomies(site)
	if err != nil {
		return Outcome{}, err
	}
	if !contains(offered, r.From) || !contains(offered, r.To) {
		return invalid("Choose taxonomies from the lists."), nil
	}
	if r.From == r.To {
		return invalid("The two taxonomies must differ."), nil
	}
	parent, found, err := resolveParent(site, r.From, r.Parent)
	if err != nil {
		return Outcome{}, err
	}
	if !found {
		// PHP's get_terms() finds no child of a term not in the taxonomy.
		return Outcome{Result: "none"}, nil
	}

	tt, err := site.Table("term_taxonomy")
	if err != nil {
		return Outcome{}, err
	}
	rows, _ := site.Query("SELECT term_id, parent FROM "+tt+" WHERE taxonomy = %s", r.From)
	all := make([]Term, 0, len(rows))
	for _, row := range rows {
		all = append(all, Term{ID: field(row, 0), Parent: field(row, 1)})
	}
	ids := SelectTerms(all, r.Terms, parent)
	if len(ids) == 0 {
		return Outcome{Result: "none"}, nil
	}

	list, values := marks(ids, "%d")
	if _, ok := site.Query("UPDATE "+tt+" SET taxonomy = %s WHERE taxonomy = %s AND term_id IN ( "+list+" )",
		append([]any{r.To, r.From}, values...)...); !ok {
		return Outcome{Result: "failed"}, nil
	}
	if parent > 0 {
		site.Query("UPDATE "+tt+" SET parent = 0 WHERE parent = %d AND term_id IN ( "+list+" )",
			append([]any{int64(parent)}, values...)...)
	}
	if err := moveMenuItems(site, ids, r.From, r.To); err != nil {
		return Outcome{}, err
	}
	return Outcome{Result: "switched", Count: len(ids), Parent: parent}, nil
}

// moveMenuItems makes menu items of type `taxonomy` that link to a moved
// term name its new taxonomy.
func moveMenuItems(site Site, ids []uint64, from, to string) error {
	postmeta, err := site.Table("postmeta")
	if err != nil {
		return err
	}
	list, values := marks(ids, "%s")
	rows, _ := site.Query("SELECT post_id FROM "+postmeta+
		" WHERE meta_key = '_menu_item_object_id' AND meta_value IN ( "+list+" )", values...)
	for _, row := range rows {
		id := field(row, 0)
		if id == 0 {
			continue
		}
		kind, err := site.MetaText(id, "_menu_item_type")
		if err != nil {
			return err
		}
		object, err := site.MetaText(id, "_menu_item_object")
		if err != nil {
			return err
		}
		if kind != "taxonomy" || object != from {
			continue
		}
		if err := site.UpdateMeta(id, "_menu_item_object", to, from); err != nil {
			return err
		}
	}
	return nil
}
