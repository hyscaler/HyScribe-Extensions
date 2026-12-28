// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import (
	"strings"
	"testing"
)

func phpBool(b bool) string {
	if b {
		return "1"
	}
	return ""
}

// helper is the port's answer for a case of reference/helpers.jsonl.
func helper(fn string, a []V) string {
	switch fn {
	case "esc_url":
		return EscURL(a[0].S)
	case "esc_attr":
		return EscAttr(a[0].S)
	case "stripcslashes":
		return Stripcslashes(a[0].S)
	case "strip_tags":
		return StripTagsAllowed(a[0].S, "<a><p><strong>")
	case "strip_all":
		return StripAllTags(a[0].S)
	case "safecss_filter_attr":
		return SafeCSSFilterAttr(a[0].S)
	case "int":
		if n, ok := validInt(a[0]); ok {
			return I(n).String()
		}
		return "false"
	case "string":
		return a[0].String()
	case "intval":
		return I(a[0].Int()).String()
	case "floatval":
		return F(a[0].Float()).String()
	case "is_numeric":
		return phpBool(a[0].IsNumeric())
	case "loose":
		return phpBool(Loose(a[0], a[1]))
	case "same":
		return phpBool(Same(a[0], a[1]))
	case "json":
		v, _ := DecodeJSON(a[0].S)
		return EncodeJSON(v)
	}
	return "?"
}

// TestHelpersGolden compares the PHP and WordPress helpers the port
// reimplements with PHP's answers.
func TestHelpersGolden(t *testing.T) {
	rows := lines(t, "../tests/golden/helpers.tsv")
	if len(rows) < 800 {
		t.Fatalf("%d rows", len(rows))
	}
	for _, row := range rows {
		cols := strings.Split(row, "\t")
		args, ok := DecodeJSON(Stripcslashes(cols[1]))
		if !ok {
			t.Fatalf("arguments %q", cols[1])
		}
		check(t, cols[0], cols[1], helper(cols[0], args.Values()), Stripcslashes(cols[2]))
	}
}
