// SPDX-License-Identifier: AGPL-3.0-or-later

package ast

// headerCSS generates the dynamic CSS for header colours, site title and
// primary menu, as class-astra-dynamic-css.php's header section does.
func headerCSS() string {
	var b cssBuilder

	// Header background.
	headerBg := resolveColor(astraGetOption("header-bg-color"))
	if headerBg != "" {
		b.add(".main-header-bar", "background-color", headerBg)
	}

	// Site title colour.
	titleColor := resolveColor(astraGetOption("header-color-site-title"))
	if titleColor != "" {
		b.add(".site-title a, .site-title a:focus, .site-title a:hover, .site-title a:visited", "color", titleColor)
	}
	titleHColor := resolveColor(astraGetOption("header-color-h-site-title"))
	if titleHColor != "" {
		b.add(".site-title a:hover", "color", titleHColor)
	}

	// Site tagline colour.
	taglineColor := resolveColor(astraGetOption("header-color-site-tagline"))
	if taglineColor != "" {
		b.add(".site-description", "color", taglineColor)
	}

	// Primary menu colours.
	menuColor := resolveColor(astraGetOption("primary-menu-color"))
	if menuColor != "" {
		b.add(".main-header-menu a, .ast-header-custom-item a", "color", menuColor)
	}
	menuHColor := resolveColor(astraGetOption("primary-menu-h-color"))
	if menuHColor != "" {
		b.add(".main-header-menu a:hover, .ast-header-custom-item a:hover", "color", menuHColor)
	}
	menuAColor := resolveColor(astraGetOption("primary-menu-a-color"))
	if menuAColor != "" {
		b.add(".main-header-menu .current-menu-item > a, .main-header-menu .current-menu-ancestor > a", "color", menuAColor)
	}
	menuBg := resolveColor(astraGetOption("primary-menu-bg-color"))
	if menuBg != "" {
		b.add(".main-header-menu", "background-color", menuBg)
	}
	menuHBg := resolveColor(astraGetOption("primary-menu-h-bg-color"))
	if menuHBg != "" {
		b.add(".main-header-menu a:hover, .ast-header-custom-item a:hover", "background-color", menuHBg)
	}
	menuABg := resolveColor(astraGetOption("primary-menu-a-bg-color"))
	if menuABg != "" {
		b.add(".main-header-menu .current-menu-item > a, .main-header-menu .current-menu-ancestor > a", "background-color", menuABg)
	}

	// Submenu colours.
	subBg := resolveColor(astraGetOption("primary-submenu-bg-color"))
	if subBg != "" {
		b.add(".main-header-menu .sub-menu, .main-header-menu .sub-menu a", "background-color", subBg)
	}
	subColor := resolveColor(astraGetOption("primary-submenu-color"))
	if subColor != "" {
		b.add(".main-header-menu .sub-menu a", "color", subColor)
	}
	subHColor := resolveColor(astraGetOption("primary-submenu-h-color"))
	if subHColor != "" {
		b.add(".main-header-menu .sub-menu a:hover", "color", subHColor)
	}
	subHBg := resolveColor(astraGetOption("primary-submenu-h-bg-color"))
	if subHBg != "" {
		b.add(".main-header-menu .sub-menu a:hover", "background-color", subHBg)
	}
	subAColor := resolveColor(astraGetOption("primary-submenu-a-color"))
	if subAColor != "" {
		b.add(".main-header-menu .sub-menu .current-menu-item > a", "color", subAColor)
	}
	subABg := resolveColor(astraGetOption("primary-submenu-a-bg-color"))
	if subABg != "" {
		b.add(".main-header-menu .sub-menu .current-menu-item > a", "background-color", subABg)
	}

	return b.render("", "")
}
