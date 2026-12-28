// SPDX-License-Identifier: AGPL-3.0-or-later

package hes

import (
	"errors"
	"sort"
)

var templates = map[string]func(){}

// template adds a template file of the theme: fn prints it through w().
func template(file string, fn func()) { templates[file] = fn }

// TemplateNames are the page templates' Template Name headers, by file.
var TemplateNames = map[string]string{
	"page-templates/template-pagebuilder-full-width.php": "Page Builder Full Width",
	"page-templates/template-pagebuilder-blank.php":      "Page Builder Blank",
	"page-templates/template-page-sidebar.php":           "Page with Sidebar",
	"page-templates/template-fullwidth.php":              "Fullwidth Template",
}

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

// include renders another template file in place, as PHP's require; a
// file the theme lacks prints nothing.
func include(file string) {
	if fn, ok := templates[file]; ok {
		fn()
	}
}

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

func header()  { include(site.h.Part(Header, "", "", NewArray())) }
func footer()  { include(site.h.Part(Footer, "", "", NewArray())) }
func sidebar() { include(site.h.Part(Sidebar, "", "", NewArray())) }
