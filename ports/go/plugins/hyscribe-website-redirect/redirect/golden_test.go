// SPDX-License-Identifier: AGPL-3.0-or-later

package redirect

import (
	"bufio"
	"encoding/json"
	"os"
	"strconv"
	"strings"
	"testing"
)

// golden is a row of tests/golden/oracle.jsonl, recorded from Simple Website
// Redirect 1.3.2 by reference/golden.sh.
type golden struct {
	Kind     string            `json:"kind"`
	State    string            `json:"state"`
	Options  map[string]string `json:"options"`
	URI      string            `json:"uri"`
	Home     string            `json:"home"`
	Redirect bool              `json:"redirect"`
	Location string            `json:"location"`
	Status   int               `json:"status"`
	Fn       string            `json:"fn"`
	In       string            `json:"in"`
	Out      string            `json:"out"`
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
	if len(rows) == 0 {
		t.Fatal("no golden rows")
	}
	return rows
}

// withoutPort is url with the port of home's host taken out, as PHP's
// sanitize_redirect_url() keeps only the scheme, host and path.
func withoutPort(url, home string) string {
	h, _ := ParseURL(home)
	if h.Authority == h.Host {
		return url
	}
	return strings.Replace(url, "://"+h.Authority, "://"+h.Host, 1)
}

// difference names the deliberate difference a request row falls under, or
// "" when the port must answer as PHP does. See the README.
func difference(g golden) string {
	switch {
	case g.State == "bad-url" || g.State == "js-url":
		// PHP stores a URL without an http or https scheme and sends
		// visitors to "/://host/..." or, through wp_safe_redirect()'s
		// fallback, to the admin.
		return "not-http"
	case g.State == "excludes" && strings.Contains(g.URI, "mode%5B%5D"):
		// parse_str() reads mode[]=app as mode => [app], so PHP's rule
		// "mode[]" never matches; the port matches the name as written.
		return "bracket-rule"
	case g.State == "excludes-spaced" && (g.URI == "/about" || strings.HasPrefix(g.URI, "/about/")):
		// PHP does not trim the paths split on commas, so " /about" never
		// matches; the port trims them.
		return "spaced-rule"
	case g.State == "on-site" && g.Redirect:
		// PHP drops the destination's port; the port keeps it.
		return "port"
	}
	return ""
}

func TestRedirectsMatchPHP(t *testing.T) {
	n, differ := 0, map[string]int{}
	for _, g := range goldens(t) {
		if g.Kind != "redirect" {
			continue
		}
		n++
		s := Settings{
			Status: g.Options["status"], URL: g.Options["url"], Type: g.Options["type"],
			ToRoot: g.Options["to_root"], ExcludePaths: g.Options["exclude_paths"],
			ExcludeQuery: g.Options["exclude_query_params"],
		}
		plan, ok := Decide(s, g.URI, g.Home)
		status := plan.Status
		if !ok {
			status = 0
		}
		why := difference(g)
		if why != "" && g.Redirect {
			differ[why]++
		}
		switch why {
		case "":
			if ok != g.Redirect || plan.Destination != g.Location || status != g.Status {
				t.Errorf("%s %q: got %v %q %d, PHP %v %q %d", g.State, g.URI, ok, plan.Destination, status, g.Redirect, g.Location, g.Status)
			}
		case "not-http", "bracket-rule", "spaced-rule":
			if ok {
				t.Errorf("%s %q (%s): redirected to %q", g.State, g.URI, why, plan.Destination)
			}
		case "port":
			if !ok || withoutPort(plan.Destination, g.Home) != g.Location || status != g.Status {
				t.Errorf("%s %q: got %q %d, PHP %q %d", g.State, g.URI, plan.Destination, status, g.Location, g.Status)
			}
		}
	}
	t.Logf("%d requests as PHP answers them, deliberate differences %v", n, differ)
}

func TestSanitizingMatchesPHP(t *testing.T) {
	clean := map[string]func(string) string{
		"url":   SanitizeDestination,
		"type":  func(s string) string { return strconv.Itoa(RedirectStatus(s)) },
		"bool":  SanitizeBool,
		"text":  SanitizeTextField,
		"query": SanitizeQueryParams,
	}
	for _, g := range goldens(t) {
		if g.Kind != "sanitize" {
			continue
		}
		got := clean[g.Fn](g.In)
		if g.Fn == "url" {
			// PHP keeps any scheme, or none ("://host"); the port stores
			// only http and https URLs, and keeps a port PHP drops.
			if scheme, _, _ := strings.Cut(g.Out, "://"); scheme != "http" && scheme != "https" {
				if got != "" {
					t.Errorf("url(%q): got %q, want nothing for PHP's %q", g.In, got, g.Out)
				}
				continue
			}
			if u, ok := ParseURL(got); ok && u.Authority != u.Host {
				got = strings.Replace(got, "://"+u.Authority, "://"+u.Host, 1)
			}
		}
		if got != g.Out {
			t.Errorf("%s(%q): got %q, PHP %q", g.Fn, g.In, got, g.Out)
		}
	}
}
