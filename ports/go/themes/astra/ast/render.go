// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

import (
	"errors"
	"sort"
)

var templates = map[string]func(){}

// template adds a template file of the theme: fn prints it through w().
func template(file string, fn func()) { templates[file] = fn }

// TemplateNames maps template files to their display names, for the ones
// that have one (page templates); empty for the standard hierarchy files.
var TemplateNames = map[string]string{}

// Files are the theme's template files, sorted, as the host resolves the hierarchy over them.
func Files() []string {
	out := make([]string, 0, len(templates))
	for f := range templates {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// Render prints a template file the theme listed, as PHP includes it.
func Render(file string) (string, error) {
	fn, ok := templates[file]
	if !ok {
		return "", errors.New("no template " + file)
	}
	out := capture(fn)
	return out, site.err
}

// include renders another template file in place, as PHP's require.
func include(file string) {
	if fn, ok := templates[file]; ok {
		fn()
	} else if file != "" {
		w(unknownFile(file))
	}
}

// unknownFile is what a file the host named but the theme lacks prints: nothing.
var unknownFile = func(string) string { return "" }

// templatePart is get_template_part( $slug, $name, $args ): the file the host picked, rendered.
func templatePart(slug, name string, args ...V) {
	a := NewArray()
	if len(args) > 0 {
		a = args[0]
	}
	file := site.h.Part(TemplatePart, slug, name, a)
	saved := site.args
	site.args = a
	include(file)
	site.args = saved
}

func getHeader() { include(site.h.Part(Header, "", "", NewArray())) }
func getFooter() { include(site.h.Part(Footer, "", "", NewArray())) }

// getSidebar is get_sidebar( $name ).
func getSidebar(name string) { include(site.h.Part(Sidebar, "", name, NewArray())) }
