// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import "strings"

// RenderBlock is what a block prints on render_block: its render callback
// over the markup its saved content rendered to, then the icons.
func (p *Page) RenderBlock(name string, attrs V, content string) string {
	if short, ok := strings.CutPrefix(name, "kadence/"); ok {
		if d := Defs[short]; d != nil {
			content = p.Render(d, attrs, content)
		}
		if short == "iconlist" {
			content = ListContext(p.WithDefaults(short, attrs), content)
		}
		if short == "rowlayout" && p.hidden(attrs) {
			return ""
		}
	}
	return p.RenderIconsDynamically(content, name == "kadence/listitem")
}

// hidden is conditionally_render_block() of a row: hidden from visitors
// logged out, or from those logged in but the roles it shows to. A role is
// asked as current_user_can() answers a role's name. Restrict Content Pro
// is not ported, so its settings do nothing, as without that plugin.
func (p *Page) hidden(a V) bool {
	if Truthy(a.Get("loggedIn")) && p.Host.LoggedIn() {
		hide := true
		if roles := a.Get("loggedInUser"); roles.K == Arr && roles.Len() > 0 {
			for _, role := range roles.Values() {
				if p.Host.UserCan(role.Get("value").String()) {
					return true
				}
				hide = false
			}
		}
		if shown := a.Get("loggedInShow"); shown.K == Arr && shown.Len() > 0 {
			match := false
			for _, rule := range shown.Values() {
				if Truthy(rule.Get("value")) && p.Host.UserCan(rule.Get("value").String()) {
					match = true
				}
			}
			if !match {
				return true
			}
			hide = false
		}
		if hide {
			return true
		}
	}
	return Truthy(a.Get("loggedOut")) && !p.Host.LoggedIn()
}

// RenderTree is render_block() of a parsed block: its inner blocks
// rendered into its saved markup, then what it prints.
func (p *Page) RenderTree(b *Block) string {
	if b.Name == "" {
		return p.RenderIconsDynamically(b.HTML, false)
	}
	var s strings.Builder
	i := 0
	for _, piece := range b.Content {
		if piece != nil {
			s.WriteString(*piece)
			continue
		}
		if i < len(b.Inner) {
			s.WriteString(p.RenderTree(b.Inner[i]))
		}
		i++
	}
	return p.RenderBlock(b.Name, b.Attrs, s.String())
}
