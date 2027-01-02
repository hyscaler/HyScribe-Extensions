// SPDX-License-Identifier: AGPL-3.0-or-later

package cc

import "strings"

// RenderPage renders the Custom CSS admin page, matching PHP's
// sccss_render_submenu_page().
func RenderPage(css, saved, nonceField string) string {
	var b strings.Builder

	if saved != "" {
		b.WriteString(`<div id="message" class="updated"><p>Custom CSS updated successfully.</p></div>`)
	}

	b.WriteString(`<div class="wrap">`)
	b.WriteString(`<h2 style="margin-bottom: 1em;">Simple Custom CSS</h2>`)
	b.WriteString(`<form name="sccss-form" method="post">`)
	b.WriteString(`<input type="hidden" name="sccss_save" value="1">`)
	b.WriteString(nonceField)

	b.WriteString(`<div id="templateside">`)
	b.WriteString(`<p style="margin-top: 0">Simple Custom CSS allows you to add your own styles or override the default CSS of a plugin or theme.</p>`)
	b.WriteString(`<p style="margin-top: 0">The styles you save here will remain even if you switch themes.</p>`)
	b.WriteString(`<p>To use, enter your custom CSS, then click "Update Custom CSS". It's that simple!</p>`)
	b.WriteString(`<p class="submit"><input type="submit" name="submit" class="button button-primary" value="Update Custom CSS" /></p>`)
	b.WriteString(`</div>`)

	b.WriteString(`<div id="template">`)
	b.WriteString(`<div><textarea cols="70" rows="30" name="sccss_content" class="sccss-content" id="sccss_content">`)

	if css == "" {
		b.WriteString(EscTextarea("/* Enter Your Custom CSS Here */"))
	} else {
		b.WriteString(EscTextarea(css))
	}

	b.WriteString(`</textarea></div>`)
	b.WriteString(`<div><p class="submit"><input type="submit" name="submit" class="button button-primary" value="Update Custom CSS" /></p></div>`)
	b.WriteString(`</div>`)

	b.WriteString(`</form></div>`)

	return b.String()
}
