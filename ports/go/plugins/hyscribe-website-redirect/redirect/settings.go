// SPDX-License-Identifier: AGPL-3.0-or-later

package redirect

import "strings"

// The settings page's slug, also its `register_setting` group, as in PHP.
const PageSlug = "simple-website-redirect"

// The options, as the PHP plugin names them.
const (
	OptURL          = "simple_website_redirect_url"
	OptType         = "simple_website_redirect_type"
	OptStatus       = "simple_website_redirect_status"
	OptToRoot       = "simple_website_redirect_to_root"
	OptExcludePaths = "simple_website_redirect_exclude_paths"
	OptExcludeQuery = "simple_website_redirect_exclude_query_params"
)

// SubmitButton is `submit_button( 'Save Settings' )`.
const SubmitButton = `<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Settings"  /></p>`

// AdvancedSection is the text under the "Advanced Settings" heading.
const AdvancedSection = "<p>Use the exclude fields to prevent redirects in certain use cases, " +
	"such as when using a front-end page builder.</p>"

// Choice is one option of a select: its value and its label.
type Choice struct{ Value, Label string }

func help(text string) string {
	if text == "" {
		return ""
	}
	return `<p class="description">` + EscHTML(text) + `</p>`
}

// Input is the PHP plugin's text input for option, showing value.
func Input(option, kind, value, placeholder, helpText string) string {
	return `<input type="` + kind + `" class="regular-text" id="` + option + `" name="` + option +
		`" value="` + EscAttr(value) + `" placeholder="` + placeholder + `" />` + help(helpText)
}

// Select is the PHP plugin's select for option, current selected.
func Select(option string, choices []Choice, current, helpText string) string {
	var b strings.Builder
	b.WriteString(`<select id="` + option + `" name="` + option + "\">\n")
	for _, c := range choices {
		// PHP's selected() compares loosely: "" is the 0 choice.
		attr := ""
		if current == c.Value || (current == "" && c.Value == "0") {
			attr = " selected='selected'"
		}
		b.WriteString(`<option value="` + c.Value + `"` + attr + `>` + EscHTML(c.Label) + `</option>`)
	}
	b.WriteString("</select>")
	b.WriteString(help(helpText))
	return b.String()
}

// The selects' choices and help, as in PHP.
var (
	TypeChoices   = []Choice{{"301", "Permanent"}, {"302", "Temporary"}}
	StatusChoices = []Choice{{"0", "Disabled"}, {"1", "Enabled"}}
	ToRootChoices = []Choice{{"0", "Yes (Recommended)"}, {"1", "No (Redirects all pages to the homepage)"}}
)

const (
	TypeHelp         = `Always set to "Temporary" when testing.`
	ExcludeQueryHelp = "Separate query parameters with commas (e.g. fl_builder, elementor-preview)."
	ExcludePathsHelp = "Separate paths with commas (e.g. /wp-admin,/wp-login.php)."
)
