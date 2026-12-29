// SPDX-License-Identifier: AGPL-3.0-or-later

package cf

import "strings"

// The page is printed byte for byte as the original's template, whose
// lines end in CR LF.
const (
	crlf   = "\r\n"
	submit = `<p class="submit"><input type="submit" name="submit" id="submit" class="button button-primary" value="Save Changes"  /></p>`
	table  = `<table class="form-table" role="presentation"><tbody>`
	notice = `        <div class="wpcf7cf-admin-notice notice notice-warning is-dismissible" data-notice-id="" data-nonce="%nonce%">` + crlf +
		`            <div style="padding: 10px 0;">` + crlf +
		`                <strong>Notice</strong>: These are global settings for Conditional Fields for Contact Form 7.                <br><br>` + crlf +
		`                <strong>How to create/edit conditional fields?</strong>` + crlf +
		`                <ol>` + crlf +
		`                    <li>Create a new Contact Form or edit an existing one</li>` + crlf +
		`                    <li>Create at least one [group] inside the form</li>` + crlf +
		`                    <li>Save the Contact Form</li>` + crlf +
		`                    <li>Go to the <strong><em>Conditional Fields</em></strong> Tab</li>` + crlf +
		`                </ol>` + crlf +
		`                <a href="https://conditional-fields-cf7.bdwm.be/conditional-fields-for-contact-form-7-tutorial/" target="_blank">Show me an example</a>` + crlf +
		`            </div>` + crlf +
		`        </div>` + crlf + `        `
	pro = `                <h3>Conditional Fields  PRO</h3>` + crlf +
		`                Get Conditional Fields  PRO to unlock the full potential of CF7                <ul class="wpcf7cf-list">` + crlf +
		`                    <li><a target="_blank" href="https://conditional-fields-cf7.bdwm.be/repeater/">Repeatable fields</a></li>` + crlf +
		`                    <li><a target="_blank" href="https://conditional-fields-cf7.bdwm.be/multistep/">Multistep forms (with Summary)</a></li>` + crlf +
		`                    <li><a target="_blank" href="https://conditional-fields-cf7.bdwm.be/regular-expressions/">Define conditions with regular expression</a></li>` + crlf +
		`                    <li><a target="_blank" href="https://conditional-fields-cf7.bdwm.be/advanced-conditional-logic-with-custom-javascript-functions/">Define conditions with custom javascript functions</a></li>` + crlf +
		`                    <li><a target="_blank" href="https://conditional-fields-cf7.bdwm.be/multifile/">Multiple file upload</a></li>` + crlf +
		`                    <li><a target="_blank" href="https://conditional-fields-cf7.bdwm.be/calculated-fields/">Calculated fields</a></li>` + crlf +
		`                </ul>` + crlf +
		`                <p><a target="_blank" class="button button-primary" href="https://shop.bdwm.be/conditional-fields-pro/">Get PRO</a></p>` + crlf +
		`                `
)

// option is a choice of a select: its value and its text.
type option struct{ value, text string }

// selected is `$setting == $value` for a value that is no number.
func selected(v Value, value string) bool {
	switch v.K {
	case Bool:
		return v.B
	case Int, Float, String:
		return v.String() == value
	}
	return false
}

// empty is PHP's empty().
func empty(v Value) bool { return !v.Truthy() }

// setting is the setting of slug, its default where it has none.
func setting(settings, defaults *Array, slug string) (Value, Value) {
	d, _ := defaults.Get(slug)
	if v, ok := settings.Get(slug); ok {
		return v, d
	}
	return d, d
}

// inputSelect is wpcf7cf_input_select().
func inputSelect(settings, defaults *Array, slug, label, description string, options []option) string {
	v, d := setting(settings, defaults, slug)
	id := OptionName + "_" + slug
	var b strings.Builder
	b.WriteString(`        <tr>` + crlf + `            <th scope="row"><label for="` + id + `">` + label + `</label></th>` + crlf +
		`            <td>` + crlf + `                <select id="` + id + `" data-default-value="` + EscAttr(d.String()) +
		`" name="` + OptionName + `[` + slug + `]">` + crlf + `                    `)
	defaultText := ""
	for _, o := range options {
		chosen := ""
		if selected(v, o.value) {
			chosen = "selected"
		}
		b.WriteString(`                        <option value="` + o.value + `" ` + chosen + `>` + o.text + `</option>` + crlf + `                    `)
		if d.K == String && d.S == o.value || d.K != String && d.K != Arr && d.String() == o.value {
			defaultText = o.text
		}
	}
	b.WriteString(`                </select>` + crlf + `                <p class="description" id="` + id + `-description">` + crlf +
		`                    ` + description)
	if !empty(d) {
		b.WriteString(` (Default: ` + EscHTML(defaultText) + `)`)
	}
	b.WriteString(`                </p>` + crlf + `            </td>` + crlf + `        </tr>` + crlf + `    `)
	return b.String()
}

// inputField is wpcf7cf_input_field() of a label that is not editable.
func inputField(settings, defaults *Array, slug, label, description string) string {
	v, d := setting(settings, defaults, slug)
	id := OptionName + "_" + slug
	s := crlf + `    <tr>` + crlf + `        <th scope="row">` + crlf + crlf +
		`                            <label for="` + id + `">` + label + `</label>` + crlf + `            ` + crlf +
		`        </th>` + crlf + `        <td>` + crlf +
		`            <input type="text" data-default-value="` + EscAttr(d.String()) + `" value="` + EscAttr(v.String()) +
		`" id="` + id + `" name="` + OptionName + `[` + slug + `]">` + crlf +
		`            <p class="description" id="` + id + `-description">` + crlf + `                ` + description
	if !empty(d) {
		s += ` (Default: ` + EscHTML(d.String()) + `)`
	}
	return s + `            </p>` + crlf + `        </td>` + crlf + `    </tr>` + crlf + crlf + `    `
}

// SettingsPage is wpcf7cf_options_page() up to the end of its settings
// form, without the reset form after it: fields is settings_fields()'s markup and
// nonce the notice's dismiss nonce.
func SettingsPage(settings, defaults *Array, updated bool, fields, nonce string) string {
	var b strings.Builder
	if updated {
		b.WriteString(`<div id="message" class="updated fade"><p><strong>Settings updated</strong></p></div>`)
	}
	b.WriteString(crlf + `    <div class="wrap wpcf7cf-admin-wrap">` + crlf +
		`        <h2>Conditional Fields for Contact Form 7 Settings</h2>` + crlf + `        `)
	dismissed, _ := settings.Get("notice_dismissed")
	if !dismissed.Truthy() {
		b.WriteString(strings.Replace(notice, "%nonce%", EscAttr(nonce), 1))
	}
	b.WriteString(`        <form action="options.php" method="post">` + crlf + `            ` + fields + crlf +
		`            <input type="hidden" name="` + OptionName + `[notice_dismissed]" value="` + EscAttr(dismissed.String()) + `" />` + crlf + crlf +
		`            <h3>Default animation Settings</h3>` + table)
	b.WriteString(inputSelect(settings, defaults, "animation", "Animation", "Use animations while showing/hiding groups",
		[]option{{"yes", "Enabled"}, {"no", "Disabled"}}))
	b.WriteString(inputField(settings, defaults, "animation_intime", "Animation In time",
		"A positive integer value indicating the time, in milliseconds, it will take for each group to show."))
	b.WriteString(inputField(settings, defaults, "animation_outtime", "Animation Out Time",
		"A positive integer value indicating the time, in milliseconds, it will take for each group to hide."))
	b.WriteString(`</tbody></table>` + submit + pro + `<h3>Advanced Settings</h3>` + table)
	b.WriteString(inputSelect(settings, defaults, "conditions_ui", "Conditional Fields UI",
		"If you want to add more than 50 conditions, it's recommended to switch to <strong>Text mode</strong> mode for better performance.",
		[]option{{"normal", "Normal"}, {"text_only", "Text mode"}}))
	b.WriteString(`</tbody></table>` + submit + crlf + `        </form></div>`)
	return b.String()
}
