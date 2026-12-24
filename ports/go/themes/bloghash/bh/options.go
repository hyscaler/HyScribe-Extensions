// SPDX-License-Identifier: AGPL-3.0-or-later

package bh

import "strings"

// categoryColor is the default colour of a category that has posts.
const categoryColor = "#F43676"

// defaults are Bloghash_Options::get_defaults(): the generated ones, the
// colour of every category with posts, then bloghash_default_option_values.
func defaults() V {
	return once("defaults", func() V {
		d, _ := DecodeJSON(defaultsJSON)
		for _, term := range categories().Values() {
			d.Set("bloghash_category_color_"+term.Get("term_id").String(), S(categoryColor))
		}
		return applyFilters("bloghash_default_option_values", d)
	})
}

// categories are get_categories( array( 'hide_empty' => 1 ) ), at most the
// 1000 terms the host answers in one list.
func categories() V {
	return once("categories", func() V {
		return ctx("get_terms", Map("taxonomy", "category", "hide_empty", 1, "number", 1000))
	})
}

// options are Bloghash_Options::$options after refresh(): the mods over the defaults.
func options() V {
	return once("options", func() V {
		m := mods()
		if m.K != Arr {
			m = NewArray()
		}
		return ParseArgs(m, defaults())
	})
}

// getOption is Bloghash_Options::get(): the value, else the default, else
// false, through theme_mod_{$id} as the theme's own callbacks filter it.
func getOption(id string) V {
	v := options().Get(id)
	if v.K == Null {
		v = defaults().Get(id)
		if v.K == Null {
			v = B(false)
		}
	}
	return OwnFilter("theme_mod_"+id, v)
}

// opt is bloghash_option( $id ).
func opt(id string) V { return getOption("bloghash_" + id) }

// optS is bloghash_option( $id ) as a string.
func optS(id string) string { return opt(id).String() }

// optB is bloghash_option( $id ) as a condition.
func optB(id string) bool { return Truthy(opt(id)) }

// The settings back-compat.php turns from slugs into IDs, and of what.
var migrations = [][3]string{
	{"bloghash_ticker_category", "term", "category"},
	{"bloghash_hero_slider_category", "term", "category"},
	{"bloghash_popular_post_category", "term", "category"},
	{"bloghash_popular_post_post", "post", "post"},
	{"bloghash_editors_choice_category", "term", "category"},
	{"bloghash_editors_choice_post", "post", "post"},
	{"bloghash_pyml_category", "term", "category"},
}

func init() {
	for _, m := range migrations {
		m := m
		filter("theme_mod_"+m[0], 20, 1, func(args []V) V { return maybeMigrate(args[0], m[1], m[2]) })
	}
}

// maybeMigrate is bloghash_maybe_migrate().
func maybeMigrate(value V, kind, of string) V {
	if Empty(value) {
		return value
	}
	items := normalizeToArray(value)
	if allNumeric(items) {
		return value
	}
	out := NewArray()
	seen := map[int64]bool{}
	for _, id := range convertSlugs(items, kind, of) {
		if id != 0 && !seen[id] {
			seen[id] = true
			out.Push(I(id))
		}
	}
	return out
}

// normalizeToArray is bloghash_normalize_to_array().
func normalizeToArray(value V) []V {
	switch value.K {
	case Str:
		var out []V
		for _, p := range strings.Split(value.S, ",") {
			if p = strings.Trim(p, " \t\n\r\x00\x0B"); Truthy(S(p)) {
				out = append(out, S(p))
			}
		}
		return out
	case Arr:
		return value.Values()
	}
	return []V{value}
}

func scalar(v V) string {
	if v.K == Arr || v.K == Null {
		return ""
	}
	return v.String()
}

func digits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// allNumeric is bloghash_all_numeric().
func allNumeric(items []V) bool {
	for _, item := range items {
		if s := scalar(item); s != "" && !digits(s) {
			return false
		}
	}
	return true
}

// convertSlugs is bloghash_convert_slugs_to_ids().
func convertSlugs(items []V, kind, of string) []int64 {
	var out []int64
	for _, item := range items {
		s := scalar(item)
		switch {
		case s == "":
		case digits(s):
			out = append(out, S(s).Int())
		case kind == "term":
			for _, field := range []string{"slug", "name"} {
				if term := ctx("get_term_by", S(field), S(s), S(of)); term.K == Arr {
					out = append(out, term.Get("term_id").Int())
					break
				}
			}
		default:
			if post := ctx("get_page_by_path", S(s), S("OBJECT"), S(of)); post.K == Arr {
				out = append(out, post.Get("ID").Int())
			}
		}
	}
	return out
}
