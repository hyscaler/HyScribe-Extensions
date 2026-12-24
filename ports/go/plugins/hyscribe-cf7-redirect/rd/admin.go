// SPDX-License-Identifier: AGPL-3.0-or-later

package rd

import (
	"sort"
	"strconv"
	"strings"
)

// Form is a contact form with the actions stored for it.
type Form struct {
	ID      int64
	Title   string
	Actions []Action
}

// Forms groups actions by their form, wpcf7_id, in the order of the
// forms' IDs; title names a form by its ID.
func Forms(actions []Action, title func(int64) string) []Form {
	var forms []Form
	at := map[int64]int{}
	for _, a := range actions {
		id := stringToInt(a.Get("wpcf7_id"))
		i, ok := at[id]
		if !ok {
			i = len(forms)
			at[id] = i
			forms = append(forms, Form{ID: id, Title: title(id)})
		}
		forms[i].Actions = append(forms[i].Actions, a)
	}
	sort.SliceStable(forms, func(i, j int) bool { return forms[i].ID < forms[j].ID })
	return forms
}

// SettingsPage is the port's settings page: a section for each form with
// its actions as Redirection stores them, read only, as an extension
// cannot yet write them.
func SettingsPage(forms []Form) string {
	var b strings.Builder
	b.WriteString("<div class=\"wrap\">\n<h1>Redirection settings</h1>\n")
	b.WriteString("<p>The actions each form runs after a successful submission, as Redirection for Contact Form 7 stored them. They are kept as they are; this page shows them.</p>\n")
	if len(forms) == 0 {
		b.WriteString("<p>No form has an action.</p>\n")
	}
	for _, f := range forms {
		b.WriteString("<h2>" + EscHTML(f.Title) + " <small>(" + strconv.FormatInt(f.ID, 10) + ")</small></h2>\n")
		b.WriteString("<table class=\"widefat striped\">\n<thead><tr><th>Action</th><th>Type</th><th>Status</th><th>Settings</th></tr></thead>\n<tbody>\n")
		for _, a := range Ordered(f.Actions) {
			status := "Disabled"
			if a.Get("action_status") == "on" {
				status = "Enabled"
			}
			b.WriteString("<tr><td>" + EscHTML(a.Title) + "</td><td>" + EscHTML(a.Type()) + "</td><td>" + status +
				"</td><td>" + settings(a) + "</td></tr>\n")
		}
		b.WriteString("</tbody>\n</table>\n")
	}
	b.WriteString("</div>\n")
	return b.String()
}

// settings lists an action's stored settings that are set.
func settings(a Action) string {
	var parts []string
	for _, key := range Fields[4:] {
		if v := a.Get(key); v != "" {
			parts = append(parts, "<code>"+EscHTML(key)+"</code>: "+EscHTML(v))
		}
	}
	return strings.Join(parts, "<br>")
}
