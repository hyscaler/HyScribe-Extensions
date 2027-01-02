// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// sidebarCSS generates the dynamic CSS for the sidebar width, as
// class-astra-dynamic-css.php's sidebar section does.
func sidebarCSS() string {
	sidebarWidth := astraGetOption("sidebar-width", I(30)).Int()
	if sidebarWidth == 30 {
		return ""
	}
	primaryWidth := 100 - sidebarWidth

	var b cssBuilder
	b.add("#primary", "width", itoa(primaryWidth)+"%")
	b.add("#secondary", "width", itoa(sidebarWidth)+"%")

	return b.render(tabletBreakpoint, "")
}
