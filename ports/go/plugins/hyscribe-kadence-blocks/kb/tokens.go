// SPDX-License-Identifier: AGPL-3.0-or-later

package kb

import "strings"

// themeData is what the design token library answers under a kind of
// theme: the tokens it resolves, a block's presets (the default first)
// with the class a theme preset paints, the bridges of the singlebtn
// presets (p padding, m margin, w, s and c the border's width, style and
// colour, h shadow) and the global variables' inline CSS.
type themeData struct {
	tokens  string
	presets map[string][][2]string
	bridges map[string]string
	globals []string
	set     map[string]bool
}

// themeOf is the data of the active theme's kind: Kadence, another block
// theme (recorded under Twenty Twenty-Five) or a classic theme.
func themeOf(h Host) *themeData {
	key := "classic"
	switch {
	case h.KadenceTheme():
		key = "kadence"
	case h.BlockTheme():
		key = "block"
	}
	t := themes[key]
	return &t
}

// active is the theme data of the request, as PHP's container holds it;
// the block theme's until a page says otherwise.
var active = themeOf(blockHost{})

type blockHost struct{ Host }

func (blockHost) KadenceTheme() bool { return false }
func (blockHost) BlockTheme() bool   { return true }

// useTheme makes the page's theme the active one.
func (p *Page) useTheme() {
	if p.theme == nil {
		p.theme = themeOf(p.Host)
	}
	active = p.theme
}

// tokenBacked reports a token the active library resolves.
func tokenBacked(id string) bool {
	if active.set == nil {
		active.set = map[string]bool{}
		for _, id := range strings.Split(active.tokens, "\n") {
			active.set[id] = true
		}
	}
	return active.set[id]
}

// GlobalCSS is the kadence-blocks-global-variables handle's inline CSS, a
// chunk each.
func GlobalCSS(h Host) []string { return themeOf(h).globals }
